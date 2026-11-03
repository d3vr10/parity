package server

import (
	"context"

	commonv1 "github.com/parity/parity/gen/go/parity/common/v1"
	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
)

type Server struct {
	callsv1.UnimplementedCallsServiceServer
}

func (Server) Ping(_ context.Context, _ *commonv1.PingRequest) (*commonv1.PingResponse, error) {
	return &commonv1.PingResponse{Service: "calls"}, nil
}
