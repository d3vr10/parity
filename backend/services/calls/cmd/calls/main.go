package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	presencev1 "github.com/parity/parity/gen/go/parity/presence/v1"
	"github.com/parity/parity/pkg/service"
	"github.com/parity/parity/pkg/service/grpcauth"
	"github.com/parity/parity/pkg/service/health"
	"github.com/parity/parity/services/calls/internal/chatclient"
	callpresence "github.com/parity/parity/services/calls/internal/presence"
	"github.com/parity/parity/services/calls/internal/lifecycle"
	"github.com/parity/parity/services/calls/internal/outbox"
	srv "github.com/parity/parity/services/calls/internal/server"
	"github.com/parity/parity/services/calls/internal/store"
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

	dbURL := os.Getenv("PARITY_DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://calls:calls@127.0.0.1:5432/calls_db?sslmode=disable"
	}
	pg, err := store.NewPostgres(ctx, dbURL)
	if err != nil {
		panic(err)
	}
	defer pg.Close()

	lc := &lifecycle.Service{Store: pg}

	presenceAddr := os.Getenv("PARITY_PRESENCE_GRPC_ADDR")
	if presenceAddr == "" {
		presenceAddr = "127.0.0.1:50057"
	}
	var presenceClient presencev1.PresenceServiceClient
	if cfg.PrivateKeyPath != "" {
		pc, presConn, err := callpresence.Dial(ctx, presenceAddr, cfg.PrivateKeyPath)
		if err != nil {
			log.Warn("presence client unavailable", "err", err)
		} else {
			defer presConn.Close()
			presenceClient = pc
		}
	}

	chatAddr := os.Getenv("PARITY_CHAT_GRPC_ADDR")
	if chatAddr == "" {
		chatAddr = "127.0.0.1:50056"
	}
	if cfg.PrivateKeyPath != "" {
		chatClient, chatConn, err := chatclient.Dial(ctx, chatAddr, cfg.PrivateKeyPath)
		if err != nil {
			log.Warn("chat client unavailable; outbox relay disabled", "err", err)
		} else {
			defer chatConn.Close()
			relay := &outbox.Relay{Store: pg, Chat: chatClient, Log: log}
			go func() {
				ticker := time.NewTicker(500 * time.Millisecond)
				defer ticker.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
						n, err := relay.PublishBatch(ctx)
						if err != nil {
							log.Error("outbox relay", "err", err)
						} else if n > 0 {
							log.Info("outbox published", "count", n)
						}
					}
				}
			}()
		}
	}

	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				n, err := lc.CloseExpiredLikeWindows(ctx)
				if err != nil {
					log.Error("close like windows", "err", err)
				} else if n > 0 {
					log.Info("like windows closed", "count", n)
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
		grpc.ChainUnaryInterceptor(grpcauth.UnaryServerInterceptor(cfg.ServiceName, registry, allowlist)),
		grpc.ChainStreamInterceptor(grpcauth.StreamServerInterceptor(cfg.ServiceName, registry, allowlist)),
	}

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		panic(err)
	}
	s := grpc.NewServer(opts...)
	srvInst := srv.NewWithLifecycle(lc)
	srvInst.Presence = presenceClient
	callsv1.RegisterCallsServiceServer(s, srvInst)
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
