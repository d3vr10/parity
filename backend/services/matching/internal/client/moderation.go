package client

import (
	"context"
	"time"

	moderationv1 "github.com/parity/parity/gen/go/parity/moderation/v1"
	"github.com/parity/parity/pkg/service/grpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Moderation struct {
	API moderationv1.ModerationServiceClient
}

func DialModeration(ctx context.Context, target, registryPath, allowlistPath, caller, privateKeyPath, audience string) (*Moderation, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	_ = registryPath
	_ = allowlistPath
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor(caller, priv, audience, 2*time.Minute)),
	)
	if err != nil {
		return nil, nil, err
	}
	return &Moderation{API: moderationv1.NewModerationServiceClient(conn)}, conn, nil
}

func (m *Moderation) PairAllowed(ctx context.Context, userA, userB string) (bool, error) {
	resp, err := m.API.PairAllowed(ctx, &moderationv1.PairAllowedRequest{UserA: userA, UserB: userB})
	if err != nil {
		return false, err
	}
	return resp.GetAllowed(), nil
}
