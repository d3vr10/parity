package client

import (
	"context"
	"time"

	identityv1 "github.com/parity/parity/gen/go/parity/identity/v1"
	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
	"github.com/parity/parity/pkg/service/grpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Profiles struct {
	API profilesv1.ProfilesServiceClient
}

func DialProfiles(ctx context.Context, target, caller, privateKeyPath, audience string) (*Profiles, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor(caller, priv, audience, 2*time.Minute)),
	)
	if err != nil {
		return nil, nil, err
	}
	return &Profiles{API: profilesv1.NewProfilesServiceClient(conn)}, conn, nil
}

type Identity struct {
	API identityv1.IdentityServiceClient
}

func DialIdentity(ctx context.Context, target, caller, privateKeyPath, audience string) (*Identity, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor(caller, priv, audience, 2*time.Minute)),
	)
	if err != nil {
		return nil, nil, err
	}
	return &Identity{API: identityv1.NewIdentityServiceClient(conn)}, conn, nil
}

func (i *Identity) IsAgeVerified(ctx context.Context, userID string) (bool, error) {
	resp, err := i.API.IsAgeVerified(ctx, &identityv1.IsAgeVerifiedRequest{UserId: userID})
	if err != nil {
		return false, err
	}
	return resp.GetVerified(), nil
}
