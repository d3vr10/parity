package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
	"github.com/parity/parity/pkg/service"
	"github.com/parity/parity/pkg/service/grpcauth"
	"github.com/parity/parity/pkg/service/health"
	srv "github.com/parity/parity/services/chat/internal/server"
	"github.com/parity/parity/services/chat/internal/matching"
	"github.com/parity/parity/services/chat/internal/moderation"
	"github.com/parity/parity/services/chat/internal/profiles"
	"github.com/parity/parity/services/chat/internal/store"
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

	dbURL := service.DatabaseURLOr(cfg, "postgres://chat:chat@127.0.0.1:5432/chat_db?sslmode=disable")
	pg, err := store.NewPostgres(ctx, dbURL)
	if err != nil {
		panic(err)
	}
	defer pg.Close()

	modAddr := cfg.Peers.Moderation
	var modClient *moderation.Client
	if cfg.PrivateKeyPath != "" {
		mc, modConn, err := moderation.Dial(ctx, modAddr, cfg.PrivateKeyPath)
		if err != nil {
			log.Warn("moderation client unavailable", "err", err)
		} else {
			defer modConn.Close()
			modClient = mc
		}
	}

	profAddr := cfg.Peers.Profiles
	var profClient *profiles.Client
	if cfg.PrivateKeyPath != "" {
		pc, profConn, err := profiles.Dial(ctx, profAddr, cfg.PrivateKeyPath)
		if err != nil {
			log.Warn("profiles client unavailable", "err", err)
		} else {
			defer profConn.Close()
			profClient = pc
		}
	}

	var matchClient *matching.Client
	if cfg.PrivateKeyPath != "" {
		mc, matchConn, err := matching.Dial(ctx, cfg.Peers.Matching, cfg.PrivateKeyPath)
		if err != nil {
			log.Warn("matching client unavailable; queue may re-match contacts", "err", err)
		} else {
			defer matchConn.Close()
			matchClient = mc
		}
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
	chatv1.RegisterChatServiceServer(s, srv.NewChatServer(pg, modClient, profClient, matchClient))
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
