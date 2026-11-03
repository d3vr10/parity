package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	moderationv1 "github.com/parity/parity/gen/go/parity/moderation/v1"
	"github.com/parity/parity/pkg/service"
	"github.com/parity/parity/pkg/service/grpcauth"
	"github.com/parity/parity/pkg/service/health"
	"github.com/parity/parity/services/moderation/internal/moderation"
	"github.com/parity/parity/services/moderation/internal/notifier"
	"github.com/parity/parity/services/moderation/internal/server"
	"github.com/parity/parity/services/moderation/internal/store"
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
		dbURL = "postgres://moderation:moderation@127.0.0.1:5432/moderation_db?sslmode=disable"
	}
	pg, err := store.NewPostgres(ctx, dbURL)
	if err != nil {
		panic(err)
	}
	defer pg.Close()

	svc := moderation.NewService(pg, &notifier.Log{Log: log})
	grpcSrv := &server.GRPC{Svc: svc}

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
	moderationv1.RegisterModerationServiceServer(s, grpcSrv)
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
