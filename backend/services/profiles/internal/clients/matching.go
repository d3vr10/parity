package clients

import (
	"context"
	"time"

	matchingv1 "github.com/parity/parity/gen/go/parity/matching/v1"
	"github.com/parity/parity/pkg/service/grpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Matching struct {
	API matchingv1.MatchingServiceClient
}

func DialMatching(ctx context.Context, target, privateKeyPath string) (*Matching, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("profiles", priv, "matching", 2*time.Minute)),
	)
	if err != nil {
		return nil, nil, err
	}
	return &Matching{API: matchingv1.NewMatchingServiceClient(conn)}, conn, nil
}

func (m *Matching) UserInQueue(ctx context.Context, userID string) (bool, error) {
	if m == nil || m.API == nil {
		return false, nil
	}
	resp, err := m.API.UserInQueue(ctx, &matchingv1.UserInQueueRequest{UserId: userID})
	if err != nil {
		return false, err
	}
	return resp.GetInQueue(), nil
}
