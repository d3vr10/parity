package chat

import (
	"context"
	"time"

	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
	"github.com/parity/parity/pkg/service/grpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	API chatv1.ChatServiceClient
}

func Dial(ctx context.Context, target, privateKeyPath string) (*Client, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("identity", priv, "chat", 2*time.Minute)),
	)
	if err != nil {
		return nil, nil, err
	}
	return &Client{API: chatv1.NewChatServiceClient(conn)}, conn, nil
}

func (c *Client) AuthorizeSignupFromInvite(ctx context.Context, token, pendingUserID string) error {
	if c == nil || c.API == nil {
		return nil
	}
	_, err := c.API.AuthorizeSignupFromInvite(ctx, &chatv1.AuthorizeSignupFromInviteRequest{
		Token:         token,
		PendingUserId: pendingUserID,
	})
	return err
}
