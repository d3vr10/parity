package clients

import (
	"context"
	"time"

	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	"github.com/parity/parity/pkg/service/grpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Calls struct {
	API callsv1.CallsServiceClient
}

func DialCalls(ctx context.Context, target, privateKeyPath string) (*Calls, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("profiles", priv, "calls", 2*time.Minute)),
	)
	if err != nil {
		return nil, nil, err
	}
	return &Calls{API: callsv1.NewCallsServiceClient(conn)}, conn, nil
}

func (c *Calls) HasActiveCall(ctx context.Context, userID string) (bool, error) {
	if c == nil || c.API == nil {
		return false, nil
	}
	resp, err := c.API.HasActiveCall(ctx, &callsv1.HasActiveCallRequest{UserId: userID})
	if err != nil {
		return false, err
	}
	return resp.GetActive(), nil
}
