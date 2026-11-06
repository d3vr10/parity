package clients

import (
	"context"
	"time"

	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
	"github.com/google/uuid"
	"github.com/parity/parity/pkg/service/grpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Chat struct {
	API chatv1.ChatServiceClient
}

func DialChat(ctx context.Context, target, privateKeyPath string) (*Chat, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	const ttl = 2 * time.Hour
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("presence", priv, "chat", ttl)),
	)
	if err != nil {
		return nil, nil, err
	}
	return &Chat{API: chatv1.NewChatServiceClient(conn)}, conn, nil
}

func (c *Chat) AreContacts(ctx context.Context, userA, userB uuid.UUID) (bool, error) {
	resp, err := c.API.AreContacts(ctx, &chatv1.AreContactsRequest{
		UserA: userA.String(),
		UserB: userB.String(),
	})
	if err != nil {
		return false, err
	}
	return resp.GetContacts(), nil
}
