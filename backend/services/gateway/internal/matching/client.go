package matching

import (
	"context"
	"time"

	matchingv1 "github.com/parity/parity/gen/go/parity/matching/v1"
	"github.com/parity/parity/pkg/service/grpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func Dial(ctx context.Context, target, privateKeyPath string) (matchingv1.MatchingServiceClient, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	const ttl = 2 * time.Hour
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("gateway", priv, "matching", ttl)),
	)
	if err != nil {
		return nil, nil, err
	}
	return matchingv1.NewMatchingServiceClient(conn), conn, nil
}
