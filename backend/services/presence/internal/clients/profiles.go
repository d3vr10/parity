package clients

import (
	"context"
	"time"

	"github.com/google/uuid"
	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
	"github.com/parity/parity/pkg/service/grpcauth"
	"github.com/parity/parity/services/presence/internal/visibility"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Profiles struct {
	API profilesv1.ProfilesServiceClient
}

func DialProfiles(ctx context.Context, target, privateKeyPath string) (*Profiles, *grpc.ClientConn, error) {
	priv, err := grpcauth.LoadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, nil, err
	}
	const ttl = 2 * time.Hour
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("presence", priv, "profiles", ttl)),
	)
	if err != nil {
		return nil, nil, err
	}
	return &Profiles{API: profilesv1.NewProfilesServiceClient(conn)}, conn, nil
}

func (p *Profiles) Evaluate(ctx context.Context, viewer uuid.UUID, targets []uuid.UUID) (map[uuid.UUID]visibility.PrivacyFlags, error) {
	ids := make([]string, 0, len(targets))
	for _, t := range targets {
		ids = append(ids, t.String())
	}
	resp, err := p.API.EvaluatePrivacy(ctx, &profilesv1.EvaluatePrivacyRequest{
		ViewerUserId:  viewer.String(),
		TargetUserIds: ids,
	})
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]visibility.PrivacyFlags, len(resp.GetViews()))
	for _, v := range resp.GetViews() {
		id, err := uuid.Parse(v.GetUserId())
		if err != nil {
			continue
		}
		out[id] = visibility.PrivacyFlags{ShowLastSeen: v.GetShowLastSeen(), ShowOnline: v.GetShowOnline()}
	}
	return out, nil
}
