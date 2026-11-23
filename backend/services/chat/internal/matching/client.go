package matching

import (
	"context"
	"time"

	matchingv1 "github.com/parity/parity/gen/go/parity/matching/v1"
	"github.com/parity/parity/pkg/service/grpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	API matchingv1.MatchingServiceClient
}

func Dial(ctx context.Context, target, privateKeyPath string) (*Client, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("chat", priv, "matching", 2*time.Minute)),
	)
	if err != nil {
		return nil, nil, err
	}
	return &Client{API: matchingv1.NewMatchingServiceClient(conn)}, conn, nil
}

func (c *Client) NotifyActiveContact(ctx context.Context, userA, userB string) error {
	if c == nil || c.API == nil {
		return nil
	}
	_, err := c.API.NotifyActiveContact(ctx, &matchingv1.NotifyActiveContactRequest{UserA: userA, UserB: userB})
	return err
}

func (c *Client) NotifyContactRemoved(ctx context.Context, userA, userB string) error {
	if c == nil || c.API == nil {
		return nil
	}
	_, err := c.API.NotifyContactRemoved(ctx, &matchingv1.NotifyContactRemovedRequest{UserA: userA, UserB: userB})
	return err
}