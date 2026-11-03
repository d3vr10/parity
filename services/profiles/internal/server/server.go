package server

import (
	"context"

	commonv1 "github.com/parity/parity/gen/go/parity/common/v1"
	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
)

type Server struct {
	profilesv1.UnimplementedProfilesServiceServer
}

func (Server) Ping(_ context.Context, _ *commonv1.PingRequest) (*commonv1.PingResponse, error) {
	return &commonv1.PingResponse{Service: "profiles"}, nil
}
