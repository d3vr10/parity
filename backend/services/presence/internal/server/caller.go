package server

import (
	"context"

	"github.com/parity/parity/pkg/service/grpcauth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func CallerFromContext(ctx context.Context, registry *grpcauth.Registry, audience string) (string, error) {
	return grpcauth.CallerFromContext(ctx, registry, audience)
}

func requireCaller(ctx context.Context, registry *grpcauth.Registry, audience, want string) error {
	caller, err := CallerFromContext(ctx, registry, audience)
	if err != nil {
		return err
	}
	if caller != want {
		return status.Error(codes.PermissionDenied, "caller not allowed")
	}
	return nil
}
