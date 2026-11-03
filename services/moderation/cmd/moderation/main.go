package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/parity/parity/pkg/service"
	"github.com/parity/parity/pkg/service/grpcauth"
	moderationv1 "github.com/parity/parity/gen/go/parity/moderation/v1"
	srv "github.com/parity/parity/services/moderation/internal/server"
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
	register := func(s *grpc.Server) {
		moderationv1.RegisterModerationServiceServer(s, srv.Server{})
	}
	if err := service.RunGRPC(ctx, cfg, register, log, opts...); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
