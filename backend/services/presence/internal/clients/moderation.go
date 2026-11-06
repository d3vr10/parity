package clients

import (
	"context"
	"time"

	moderationv1 "github.com/parity/parity/gen/go/parity/moderation/v1"
	"github.com/google/uuid"
	"github.com/parity/parity/pkg/service/grpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Moderation struct {
	API moderationv1.ModerationServiceClient
}

func DialModeration(ctx context.Context, target, privateKeyPath string) (*Moderation, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	const ttl = 2 * time.Hour
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("presence", priv, "moderation", ttl)),
	)
	if err != nil {
		return nil, nil, err
	}
	return &Moderation{API: moderationv1.NewModerationServiceClient(conn)}, conn, nil
}

func (m *Moderation) PairAllowed(ctx context.Context, userA, userB uuid.UUID) (bool, error) {
	resp, err := m.API.PairAllowed(ctx, &moderationv1.PairAllowedRequest{
		UserA: userA.String(),
		UserB: userB.String(),
	})
	if err != nil {
		return false, err
	}
	return resp.GetAllowed(), nil
}
