package server

import (
	"context"

	commonv1 "github.com/parity/parity/gen/go/parity/common/v1"
	identityv1 "github.com/parity/parity/gen/go/parity/identity/v1"
)

type Server struct {
	identityv1.UnimplementedIdentityServiceServer
}

func (Server) Ping(_ context.Context, _ *commonv1.PingRequest) (*commonv1.PingResponse, error) {
	return &commonv1.PingResponse{Service: "identity"}, nil
}

func (Server) IsAgeVerified(_ context.Context, _ *identityv1.IsAgeVerifiedRequest) (*identityv1.IsAgeVerifiedResponse, error) {
	return &identityv1.IsAgeVerifiedResponse{Verified: false}, nil
}
