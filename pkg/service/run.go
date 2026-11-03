package service

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"

	"github.com/parity/parity/pkg/service/health"
	"google.golang.org/grpc"
)

// RunGRPC starts a gRPC server and an HTTP server for health checks.
func RunGRPC(ctx context.Context, cfg Config, register func(*grpc.Server), log *slog.Logger, opts ...grpc.ServerOption) error {
	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		return fmt.Errorf("listen grpc: %w", err)
	}
	srv := grpc.NewServer(opts...)
	register(srv)
	health.RegisterGRPC(srv)

	httpSrv := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: health.HTTPHandler(nil),
	}

	errCh := make(chan error, 2)
	go func() {
		log.Info("grpc listening", "addr", cfg.GRPCAddr)
		errCh <- srv.Serve(lis)
	}()
	go func() {
		log.Info("http listening", "addr", cfg.HTTPAddr)
		errCh <- httpSrv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		srv.GracefulStop()
		_ = httpSrv.Shutdown(context.Background())
		return nil
	case err := <-errCh:
		return err
	}
}
