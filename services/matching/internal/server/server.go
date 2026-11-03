package server

import (
	"context"

	commonv1 "github.com/parity/parity/gen/go/parity/common/v1"
	matchingv1 "github.com/parity/parity/gen/go/parity/matching/v1"
)

type Server struct {
	matchingv1.UnimplementedMatchingServiceServer
}

func (Server) Ping(_ context.Context, _ *commonv1.PingRequest) (*commonv1.PingResponse, error) {
	return &commonv1.PingResponse{Service: "matching"}, nil
}
