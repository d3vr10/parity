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
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("identity", priv, "profiles", 2*time.Minute)),
	)
	if err != nil {
		return nil, nil, err
	}
	return &Client{API: profilesv1.NewProfilesServiceClient(conn)}, conn, nil
}

func (c *Client) ReserveUsername(ctx context.Context, userID, username string) error {
	if c == nil || c.API == nil {
		return nil
	}
	_, err := c.API.ReserveUsername(ctx, &profilesv1.ReserveUsernameRequest{UserId: userID, Username: username})
	return err
}

func (c *Client) ConfirmUsername(ctx context.Context, userID, username string) error {
	if c == nil || c.API == nil {
		return nil
	}
	_, err := c.API.ConfirmUsername(ctx, &profilesv1.ConfirmUsernameRequest{UserId: userID, Username: username})
	return err
}

func (c *Client) CheckUsername(ctx context.Context, username string) (bool, profilesv1.UsernameError, error) {
	if c == nil || c.API == nil {
		return true, profilesv1.UsernameError_USERNAME_ERROR_UNSPECIFIED, nil
	}
	resp, err := c.API.CheckUsernameAvailability(ctx, &profilesv1.CheckUsernameAvailabilityRequest{Username: username})
	if err != nil {
		return false, profilesv1.UsernameError_USERNAME_ERROR_UNSPECIFIED, err
	}
	return resp.GetAvailable(), resp.GetError(), nil
}
