package moderationclient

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
	const ttl = 2 * time.Hour
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("calls", priv, "moderation", ttl)),
	)
	if err != nil {
		return nil, nil, err
	}
	return &Client{API: moderationv1.NewModerationServiceClient(conn)}, conn, nil
}

func (c *Client) PairAllowed(ctx context.Context, userA, userB string) (bool, error) {
	resp, err := c.API.PairAllowed(ctx, &moderationv1.PairAllowedRequest{
		UserA: userA,
		UserB: userB,
	})
	if err != nil {
		return false, err
	}
	return resp.GetAllowed(), nil
}