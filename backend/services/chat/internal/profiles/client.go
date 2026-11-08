package profiles

import (
	"context"
	"time"

	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
	"github.com/parity/parity/pkg/service/grpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	API profilesv1.ProfilesServiceClient
}

func Dial(ctx context.Context, target, privateKeyPath string) (*Client, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("chat", priv, "profiles", 2*time.Minute)),
	)
	if err != nil {
		return nil, nil, err
	}
	return &Client{API: profilesv1.NewProfilesServiceClient(conn)}, conn, nil
}

func (c *Client) InviterEligible(ctx context.Context, userID string) (bool, error) {
	if c == nil || c.API == nil {
		return false, nil
	}
	resp, err := c.API.GetProfile(ctx, &profilesv1.GetProfileRequest{
		ViewerUserId: userID,
		TargetUserId: userID,
	})
	if err != nil {
		return false, err
	}
	return resp.GetProfile().GetUsernameSet(), nil
}
