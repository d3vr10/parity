package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	"github.com/parity/parity/pkg/service"
	"github.com/parity/parity/pkg/service/grpcauth"
	srv "github.com/parity/parity/services/calls/internal/server"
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
		grpc.ChainUnaryInterceptor(grpcauth.UnaryServerInterceptor(cfg.ServiceName, registry, allowlist)),
		grpc.ChainStreamInterceptor(grpcauth.StreamServerInterceptor(cfg.ServiceName, registry, allowlist)),
	}
	register := func(s *grpc.Server) {
		callsv1.RegisterCallsServiceServer(s, srv.NewFromEnv())
	}
	if err := service.RunGRPC(ctx, cfg, register, log, opts...); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
