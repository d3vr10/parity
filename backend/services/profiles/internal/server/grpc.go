package server

import (
	"context"
	"errors"
	"strings"

	commonv1 "github.com/parity/parity/gen/go/parity/common/v1"
	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
	"github.com/google/uuid"
	"github.com/parity/parity/pkg/expression"
	"github.com/parity/parity/services/profiles/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPC struct {
	profilesv1.UnimplementedProfilesServiceServer
	Store *store.Postgres
}

func (s *GRPC) Ping(_ context.Context, _ *commonv1.PingRequest) (*commonv1.PingResponse, error) {
	return &commonv1.PingResponse{Service: "profiles"}, nil
}

func (s *GRPC) GetProfile(ctx context.Context, req *profilesv1.GetProfileRequest) (*profilesv1.GetProfileResponse, error) {
	uid, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	prof, err := s.Store.GetProfile(ctx, uid)
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "profile not found")
	}
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get profile: %v", err)
	}
	return &profilesv1.GetProfileResponse{Profile: toProto(prof)}, nil
}

func (s *GRPC) UpsertProfile(ctx context.Context, req *profilesv1.UpsertProfileRequest) (*profilesv1.UpsertProfileResponse, error) {
	prof, err := fromProto(req.GetProfile())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := s.Store.UpsertProfile(ctx, prof); err != nil {
		return nil, status.Errorf(codes.Internal, "upsert profile: %v", err)
	}
	saved, err := s.Store.GetProfile(ctx, prof.UserID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "reload profile: %v", err)
	}
	return &profilesv1.UpsertProfileResponse{Profile: toProto(saved)}, nil
}

func toProto(p store.Profile) *profilesv1.Profile {
	return &profilesv1.Profile{
		UserId:             p.UserID.String(),
		Want:               presetToProto(p.WantPreset),
		Offer:              presetToProto(p.OfferPreset),
		CoarseArea:         p.CoarseArea,
		RelaxationEnabled:  p.RelaxationEnabled,
	}
}

func fromProto(p *profilesv1.Profile) (store.Profile, error) {
	if p == nil || p.GetUserId() == "" {
		return store.Profile{}, errors.New("profile required")
	}
	uid, err := uuid.Parse(p.GetUserId())
	if err != nil {
		return store.Profile{}, errors.New("invalid user_id")
	}
	area := normalizeCoarseArea(p.GetCoarseArea())
	return store.Profile{
		UserID:            uid,
		WantPreset:        presetFromProto(p.GetWant()),
		OfferPreset:       presetFromProto(p.GetOffer()),
		CoarseArea:        area,
		RelaxationEnabled: p.GetRelaxationEnabled(),
	}, nil
}

func presetToProto(level int) profilesv1.ExpressionPreset {
	switch expression.LevelFromInt(level) {
	case expression.LevelVoice:
		return profilesv1.ExpressionPreset_EXPRESSION_PRESET_VOICE
	case expression.LevelFull:
		return profilesv1.ExpressionPreset_EXPRESSION_PRESET_FULL
	default:
		return profilesv1.ExpressionPreset_EXPRESSION_PRESET_TEXT
	}
}

func presetFromProto(p profilesv1.ExpressionPreset) int {
	switch p {
	case profilesv1.ExpressionPreset_EXPRESSION_PRESET_VOICE:
		return expression.LevelVoice
	case profilesv1.ExpressionPreset_EXPRESSION_PRESET_FULL:
		return expression.LevelFull
	default:
		return expression.LevelText
	}
}

func normalizeCoarseArea(area string) string {
	area = strings.TrimSpace(strings.ToLower(area))
	if area == "" {
		return "default"
	}
	return area
}
