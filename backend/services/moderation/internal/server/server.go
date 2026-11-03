package server

import (
	"context"

	commonv1 "github.com/parity/parity/gen/go/parity/common/v1"
	moderationv1 "github.com/parity/parity/gen/go/parity/moderation/v1"
)

type Server struct {
	moderationv1.UnimplementedModerationServiceServer
}

func (Server) Ping(_ context.Context, _ *commonv1.PingRequest) (*commonv1.PingResponse, error) {
	return &commonv1.PingResponse{Service: "moderation"}, nil
}

func (Server) PairAllowed(_ context.Context, req *moderationv1.PairAllowedRequest) (*moderationv1.PairAllowedResponse, error) {
	if req.GetUserA() == "" || req.GetUserB() == "" || req.GetUserA() == req.GetUserB() {
		return &moderationv1.PairAllowedResponse{Allowed: false}, nil
	}
	return &moderationv1.PairAllowedResponse{Allowed: true}, nil
}
