package moderation

import (
	"context"
	"time"

	moderationv1 "github.com/parity/parity/gen/go/parity/moderation/v1"
	"github.com/parity/parity/pkg/service/grpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	API moderationv1.ModerationServiceClient
}

func Dial(ctx context.Context, target, privateKeyPath string) (*Client, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("chat", priv, "moderation", 2*time.Minute)),
	)
	if err != nil {
		return nil, nil, err
	}
	return &Client{API: moderationv1.NewModerationServiceClient(conn)}, conn, nil
}

func (c *Client) PairAllowed(ctx context.Context, userA, userB string) (bool, error) {
	if c == nil || c.API == nil {
		return true, nil
	}
	resp, err := c.API.PairAllowed(ctx, &moderationv1.PairAllowedRequest{UserA: userA, UserB: userB})
	if err != nil {
		return false, err
	}
	return resp.GetAllowed(), nil
}
