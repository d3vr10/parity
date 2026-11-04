package moderation

import (
	"context"
	"time"

	moderationv1 "github.com/parity/parity/gen/go/parity/moderation/v1"
	"github.com/parity/parity/pkg/service/grpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func Dial(ctx context.Context, target, privateKeyPath string) (moderationv1.ModerationServiceClient, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("gateway", priv, "moderation", 2*time.Minute)),
	)
	if err != nil {
		return nil, nil, err
	}
	return moderationv1.NewModerationServiceClient(conn), conn, nil
}
