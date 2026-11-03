package identity

import (
	"context"
	"time"

	identityv1 "github.com/parity/parity/gen/go/parity/identity/v1"
	"github.com/parity/parity/pkg/service/grpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func Dial(ctx context.Context, target, privateKeyPath string) (identityv1.IdentityServiceClient, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	const ttl = 2 * time.Hour
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("gateway", priv, "identity", ttl)),
	)
	if err != nil {
		return nil, nil, err
	}
	return identityv1.NewIdentityServiceClient(conn), conn, nil
}
