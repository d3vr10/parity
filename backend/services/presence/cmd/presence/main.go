package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"
	presencev1 "github.com/parity/parity/gen/go/parity/presence/v1"
	"github.com/parity/parity/pkg/service"
	"github.com/parity/parity/pkg/service/grpcauth"
	"github.com/parity/parity/pkg/service/health"
	"github.com/parity/parity/services/presence/internal/clients"
	"github.com/parity/parity/services/presence/internal/config"
	"github.com/parity/parity/services/presence/internal/server"
	"github.com/parity/parity/services/presence/internal/store"
	"github.com/parity/parity/services/presence/internal/valkey"
	"github.com/parity/parity/services/presence/internal/visibility"
	"google.golang.org/grpc"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := service.LoadConfig()
	if err != nil {
		panic(err)
	}
	pcfg := config.Load()
	log := service.NewLogger(cfg.LogLevel)
	shutdown, err := service.InitTracing(ctx, cfg.ServiceName, cfg.OTelEndpoint)
	if err != nil {
		panic(err)
	}
	defer func() { _ = shutdown(context.Background()) }()

	pg, err := store.NewPostgres(ctx, pcfg.DatabaseURL)
	if err != nil {
		panic(err)
	}
	defer pg.Close()

	valkeyPassword := os.Getenv("VALKEY_PRESENCE_PASSWORD")
	vk := valkey.New(pcfg.ValkeyAddr, valkeyPassword, pcfg.GracePeriod)
	defer vk.Close()

	chatAddr := envOr("PARITY_CHAT_GRPC_ADDR", "127.0.0.1:50056")
	modAddr := envOr("PARITY_MODERATION_GRPC_ADDR", "127.0.0.1:50054")

	var chatContacts visibility.Contacts = failContacts{}
	var mod visibility.Moderation = failModeration{}
	if cfg.PrivateKeyPath != "" {
		chatClient, chatConn, err := clients.DialChat(ctx, chatAddr, cfg.PrivateKeyPath)
		if err != nil {
			log.Warn("chat client unavailable", "err", err)
		} else {
			defer chatConn.Close()
			chatContacts = chatClient
		}
		modClient, modConn, err := clients.DialModeration(ctx, modAddr, cfg.PrivateKeyPath)
		if err != nil {
			log.Warn("moderation client unavailable", "err", err)
		} else {
			defer modConn.Close()
			mod = modClient
		}
	}

	metrics := &visibility.Metrics{}
	engine := &visibility.Engine{
		PG:          pg,
		VK:          vk,
		Contacts:    chatContacts,
		Moderation:  mod,
		RateLimiter: visibility.NewRateLimiter(pcfg.GetStatusesPerMin),
		Metrics:     metrics,
	}

	registry, err := grpcauth.LoadRegistry(cfg.RegistryPath)
	if err != nil {
		panic(err)
	}
	allowlist, err := grpcauth.LoadAllowlist(cfg.AllowlistPath)
	if err != nil {
		panic(err)
	}

	opts := []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(grpcauth.UnaryServerInterceptor(cfg.ServiceName, registry, allowlist)),
	}

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		panic(err)
	}
	s := grpc.NewServer(opts...)
	presencev1.RegisterPresenceServiceServer(s, &server.GRPC{
		PG:         pg,
		VK:         vk,
		Visibility: engine,
		Registry:   registry,
		Audience:   cfg.ServiceName,
	})
	health.RegisterGRPC(s)

	go sampleValkey(ctx, vk, log)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := pg.Ping(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		if err := vk.Ping(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	httpSrv := &http.Server{Addr: cfg.HTTPAddr, Handler: mux}

	errCh := make(chan error, 2)
	go func() {
		log.Info("grpc listening", "addr", cfg.GRPCAddr)
		errCh <- s.Serve(lis)
	}()
	go func() {
		log.Info("http listening", "addr", cfg.HTTPAddr)
		errCh <- httpSrv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		s.GracefulStop()
		_ = httpSrv.Shutdown(context.Background())
	case err := <-errCh:
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func sampleValkey(ctx context.Context, vk *valkey.Store, log *slog.Logger) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := vk.Ping(ctx); err != nil {
				log.Debug("valkey sample ping failed", "err", err)
			}
		}
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

type failContacts struct{}

func (failContacts) AreContacts(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return false, errDependency
}

type failModeration struct{}

func (failModeration) PairAllowed(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return false, errDependency
}

var errDependency = errors.New("dependency unavailable")
