package calls

import (
	"context"
	"time"

	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	"github.com/parity/parity/pkg/service/grpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func Dial(ctx context.Context, target, privateKeyPath string) (callsv1.CallsServiceClient, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	const ttl = 2 * time.Hour
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("gateway", priv, "calls", ttl)),
		grpc.WithStreamInterceptor(grpcauth.StreamClientInterceptor("gateway", priv, "calls", ttl)),
	)
	if err != nil {
		return nil, nil, err
	}
	return callsv1.NewCallsServiceClient(conn), conn, nil
}
