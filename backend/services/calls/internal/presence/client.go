package presence

import (
	"context"
	"time"

	presencev1 "github.com/parity/parity/gen/go/parity/presence/v1"
	"github.com/parity/parity/pkg/service/grpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func Dial(ctx context.Context, target, privateKeyPath string) (presencev1.PresenceServiceClient, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	const ttl = 2 * time.Hour
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("calls", priv, "presence", ttl)),
	)
	if err != nil {
		return nil, nil, err
	}
	return presencev1.NewPresenceServiceClient(conn), conn, nil
}

func SetInCall(ctx context.Context, api presencev1.PresenceServiceClient, userID string, inCall bool) {
	if api == nil || userID == "" {
		return
	}
	c, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	_, _ = api.SetInCall(c, &presencev1.SetInCallRequest{UserId: userID, InCall: inCall})
}
