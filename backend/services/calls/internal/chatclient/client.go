package chatclient

import (
	"context"
	"time"

	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
	"github.com/parity/parity/pkg/service/grpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func Dial(ctx context.Context, target, privateKeyPath string) (chatv1.ChatServiceClient, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	const ttl = 2 * time.Hour
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("calls", priv, "chat", ttl)),
	)
	if err != nil {
		return nil, nil, err
	}
	return chatv1.NewChatServiceClient(conn), conn, nil
}
