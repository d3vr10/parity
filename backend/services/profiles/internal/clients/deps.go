package clients

import (
	"context"
	"time"

	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
	moderationv1 "github.com/parity/parity/gen/go/parity/moderation/v1"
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
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("profiles", priv, "chat", 2*time.Minute)),
	)
	if err != nil {
		return nil, nil, err
	}
	return &Chat{API: chatv1.NewChatServiceClient(conn)}, conn, nil
}

func (c *Chat) AreContacts(ctx context.Context, a, b string) (bool, error) {
	if c == nil || c.API == nil {
		return false, nil
	}
	resp, err := c.API.AreContacts(ctx, &chatv1.AreContactsRequest{UserA: a, UserB: b})
	if err != nil {
		return false, err
	}
	return resp.GetContacts(), nil
}

type Moderation struct {
	API moderationv1.ModerationServiceClient
}

func DialModeration(ctx context.Context, target, privateKeyPath string) (*Moderation, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("profiles", priv, "moderation", 2*time.Minute)),
	)
	if err != nil {
		return nil, nil, err
	}
	return &Moderation{API: moderationv1.NewModerationServiceClient(conn)}, conn, nil
}

func (m *Moderation) PairAllowed(ctx context.Context, a, b string) (bool, error) {
	if m == nil || m.API == nil {
		return true, nil
	}
	resp, err := m.API.PairAllowed(ctx, &moderationv1.PairAllowedRequest{UserA: a, UserB: b})
	if err != nil {
		return false, err
	}
	return resp.GetAllowed(), nil
}
