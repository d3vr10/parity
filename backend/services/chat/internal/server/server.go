package server

import (
	"context"

	commonv1 "github.com/parity/parity/gen/go/parity/common/v1"
	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
)

type Server struct {
	chatv1.UnimplementedChatServiceServer
}

func (Server) Ping(_ context.Context, _ *commonv1.PingRequest) (*commonv1.PingResponse, error) {
	return &commonv1.PingResponse{Service: "chat"}, nil
}
