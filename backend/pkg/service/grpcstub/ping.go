package grpcstub

import (
	"context"

	commonv1 "github.com/parity/parity/gen/go/parity/common/v1"
)

// PingResponder returns a Ping handler for a named service.
func PingResponder(name string) func(context.Context, *commonv1.PingRequest) (*commonv1.PingResponse, error) {
	return func(_ context.Context, _ *commonv1.PingRequest) (*commonv1.PingResponse, error) {
		return &commonv1.PingResponse{Service: name}, nil
	}
}
