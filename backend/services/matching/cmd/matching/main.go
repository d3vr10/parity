package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	matchingv1 "github.com/parity/parity/gen/go/parity/matching/v1"
	"github.com/parity/parity/pkg/queuevalkey"
	"github.com/parity/parity/pkg/service"
	"github.com/parity/parity/pkg/service/grpcauth"
	"github.com/parity/parity/pkg/service/health"
	"github.com/parity/parity/services/matching/internal/client"
	"github.com/parity/parity/services/matching/internal/proposal"
	"github.com/parity/parity/services/matching/internal/queue"
	"github.com/parity/parity/services/matching/internal/server"
	"github.com/parity/parity/services/matching/internal/store"
	"google.golang.org/grpc"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := service.LoadConfig()
	if err != nil {
		panic(err)
	}
	log := service.NewLogger(cfg.LogLevel)
	shutdown, err := service.InitTracing(ctx, cfg.ServiceName, cfg.OTelEndpoint)
	if err != nil {
		panic(err)
	}
	defer func() { _ = shutdown(context.Background()) }()

	dbURL := service.DatabaseURLOr(cfg, "postgres://matching:matching@127.0.0.1:5432/matching_db?sslmode=disable")
	pg, err := store.NewPostgres(ctx, dbURL)
	if err != nil {
		panic(err)
	}
	defer pg.Close()

	modAddr := cfg.Peers.Moderation
	profAddr := cfg.Peers.Profiles
	idAddr := cfg.Peers.Identity

	mod, modConn, err := client.DialModeration(ctx, modAddr, cfg.RegistryPath, cfg.AllowlistPath, cfg.ServiceName, cfg.PrivateKeyPath, "moderation")
	if err != nil {
		panic(err)
	}
	defer modConn.Close()

	prof, profConn, err := client.DialProfiles(ctx, profAddr, cfg.ServiceName, cfg.PrivateKeyPath, "profiles")
	if err != nil {
		panic(err)
	}
	defer profConn.Close()

	ident, idConn, err := client.DialIdentity(ctx, idAddr, cfg.ServiceName, cfg.PrivateKeyPath, "identity")
	if err != nil {
		panic(err)
	}
	defer idConn.Close()

	var valkeyClient *queuevalkey.Client
	if vk, err := queuevalkey.LoadFromSettings(queuevalkey.ValkeySettings{
		Addr:     cfg.Valkey.Addr,
		Username: cfg.Valkey.Username,
		Password: cfg.Valkey.Password,
		Disabled: cfg.Valkey.Disabled,
	}); err != nil {
		log.Warn("queue valkey unavailable; postgres presence fallback", "err", err)
	} else {
		valkeyClient = vk
		defer func() { _ = valkeyClient.Close() }()
	}

	q := &queue.Service{
		Store:      pg,
		Profiles:   prof,
		Moderation: mod,
		Identity:   ident,
		Valkey:     valkeyClient,
	}
	prop := &proposal.Service{
		Store:      pg,
		Profiles:   prof,
		Moderation: mod,
	}

	go func() {
		matchTicker := time.NewTicker(2 * time.Second)
		expireTicker := time.NewTicker(1 * time.Second)
		presenceTicker := time.NewTicker(5 * time.Second)
		defer matchTicker.Stop()
		defer expireTicker.Stop()
		defer presenceTicker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-matchTicker.C:
				n, err := q.RunMatchCycle(ctx)
				if err != nil {
					log.Error("match cycle", "err", err)
					continue
				}
				if n > 0 {
					log.Info("proposals created", "count", n)
				}
			case <-expireTicker.C:
				n, users, err := prop.ExpireDue(ctx)
				if err != nil {
					log.Error("expire proposals", "err", err)
				} else if n > 0 {
					log.Info("proposals expired", "count", n)
					go q.NotifyUsers(context.WithoutCancel(ctx), users...)
					go func() {
						_, _ = q.RunMatchCycle(context.WithoutCancel(ctx))
					}()
				}
			case <-presenceTicker.C:
				n, err := q.EvictAbsent(ctx)
				if err != nil {
					log.Error("evict inactive queue clients", "err", err)
				} else if n > 0 {
					log.Info("evicted inactive queue clients", "count", n)
				}
			}
		}
	}()

	registry, err := grpcauth.LoadRegistry(cfg.RegistryPath)
	if err != nil {
		panic(err)
	}
	allowlist, err := grpcauth.LoadAllowlist(cfg.AllowlistPath)
	if err != nil {
		panic(err)
	}
	opts := []grpc.ServerOption{
		grpc.UnaryInterceptor(grpcauth.UnaryServerInterceptor(cfg.ServiceName, registry, allowlist)),
	}

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		panic(err)
	}
	s := grpc.NewServer(opts...)
	matchingv1.RegisterMatchingServiceServer(s, &server.GRPC{Queue: q, Proposal: prop})
	health.RegisterGRPC(s)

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

