package server

import (
	"context"
	"errors"
	"strings"
	"time"

	commonv1 "github.com/parity/parity/gen/go/parity/common/v1"
	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
	"github.com/google/uuid"
	"github.com/parity/parity/pkg/expression"
	"github.com/parity/parity/services/profiles/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type GRPC struct {
	profilesv1.UnimplementedProfilesServiceServer
	Store      *store.Postgres
	Visibility *Visibility
}

func (s *GRPC) Ping(_ context.Context, _ *commonv1.PingRequest) (*commonv1.PingResponse, error) {
	return &commonv1.PingResponse{Service: "profiles"}, nil
}

func (s *GRPC) GetQueueProfile(ctx context.Context, req *profilesv1.GetQueueProfileRequest) (*profilesv1.GetQueueProfileResponse, error) {
	uid, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	prof, err := s.Store.GetProfileRow(ctx, uid)
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	return &profilesv1.GetQueueProfileResponse{Profile: queueToProto(prof)}, nil
}

func (s *GRPC) GetProfile(ctx context.Context, req *profilesv1.GetProfileRequest) (*profilesv1.GetProfileResponse, error) {
	target, err := uuid.Parse(req.GetTargetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid target_user_id")
	}
	viewer, err := uuid.Parse(req.GetViewerUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid viewer_user_id")
	}
	prof, err := s.Store.GetProfileRow(ctx, target)
	if errors.Is(err, store.ErrNotFound) {
		return &profilesv1.GetProfileResponse{Profile: toProto(s.Visibility.RedactedProfile(target), viewer, false, nil)}, nil
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	canSocial, err := s.Visibility.CanSeeSocial(ctx, viewer, target)
	if err != nil {
		return &profilesv1.GetProfileResponse{Profile: toProto(s.Visibility.RedactedProfile(target), viewer, false, nil)}, nil
	}
	var changeAt *time.Time
	if viewer == target {
		changeAt = UsernameChangeAvailable(prof, s.Store.NowTime())
	}
	return &profilesv1.GetProfileResponse{Profile: toProto(prof, viewer, canSocial, changeAt)}, nil
}

func (s *GRPC) UpsertProfile(ctx context.Context, req *profilesv1.UpsertProfileRequest) (*profilesv1.UpsertProfileResponse, error) {
	prof, err := fromProto(req.GetProfile())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := s.Store.UpsertProfile(ctx, prof); err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	saved, err := s.Store.GetProfileRow(ctx, prof.UserID)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	return &profilesv1.UpsertProfileResponse{Profile: toProto(saved, prof.UserID, true, UsernameChangeAvailable(saved, s.Store.NowTime()))}, nil
}

func (s *GRPC) ReserveUsername(ctx context.Context, req *profilesv1.ReserveUsernameRequest) (*profilesv1.ReserveUsernameResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	err = s.Store.ReserveUsername(ctx, userID, req.GetUsername())
	if err != nil {
		return nil, mapUsernameErrSimple(err)
	}
	return &profilesv1.ReserveUsernameResponse{}, nil
}

func (s *GRPC) ConfirmUsername(ctx context.Context, req *profilesv1.ConfirmUsernameRequest) (*profilesv1.ConfirmUsernameResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	if err := s.Store.ConfirmUsername(ctx, userID, req.GetUsername()); err != nil {
		return nil, mapUsernameErrSimple(err)
	}
	return &profilesv1.ConfirmUsernameResponse{}, nil
}

func (s *GRPC) CheckUsernameAvailability(ctx context.Context, req *profilesv1.CheckUsernameAvailabilityRequest) (*profilesv1.CheckUsernameAvailabilityResponse, error) {
	err := s.Store.CheckUsernameAvailable(ctx, req.GetUsername())
	if err == nil {
		return &profilesv1.CheckUsernameAvailabilityResponse{Available: true}, nil
	}
	resp := &profilesv1.CheckUsernameAvailabilityResponse{Available: false}
	switch {
	case errors.Is(err, store.ErrUsernameTaken):
		resp.Error = profilesv1.UsernameError_USERNAME_ERROR_TAKEN
	case errors.Is(err, store.ErrUsernameReserved):
		resp.Error = profilesv1.UsernameError_USERNAME_ERROR_RESERVED
	default:
		resp.Error = profilesv1.UsernameError_USERNAME_ERROR_INVALID
	}
	return resp, nil
}

func (s *GRPC) UpdateSocialProfile(ctx context.Context, req *profilesv1.UpdateSocialProfileRequest) (*profilesv1.UpdateSocialProfileResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	patch := store.SocialPatch{
		Username:    req.Username,
		DisplayName: req.DisplayName,
		Bio:         req.Bio,
	}
	saved, err := s.Store.UpdateSocial(ctx, userID, patch)
	if err != nil {
		resp := &profilesv1.UpdateSocialProfileResponse{}
		switch {
		case errors.Is(err, store.ErrUsernameTaken):
			resp.UsernameError = profilesv1.UsernameError_USERNAME_ERROR_TAKEN
			return resp, nil
		case errors.Is(err, store.ErrUsernameReserved):
			resp.UsernameError = profilesv1.UsernameError_USERNAME_ERROR_RESERVED
			return resp, nil
		case errors.Is(err, store.ErrUsernameCooldown):
			return nil, status.Error(codes.FailedPrecondition, "username cooldown")
		case errors.Is(err, store.ErrUsernameInvalid):
			resp.UsernameError = profilesv1.UsernameError_USERNAME_ERROR_INVALID
			return resp, nil
		default:
			return nil, status.Error(codes.Internal, "internal")
		}
	}
	return &profilesv1.UpdateSocialProfileResponse{
		Profile: toProto(saved, userID, true, UsernameChangeAvailable(saved, s.Store.NowTime())),
	}, nil
}

func (s *GRPC) BatchResolveDisplayLabels(ctx context.Context, req *profilesv1.BatchResolveDisplayLabelsRequest) (*profilesv1.BatchResolveDisplayLabelsResponse, error) {
	viewer, err := uuid.Parse(req.GetViewerUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid viewer_user_id")
	}
	targets := make([]uuid.UUID, 0, len(req.GetTargetUserIds()))
	for _, raw := range req.GetTargetUserIds() {
		id, err := uuid.Parse(raw)
		if err != nil {
			continue
		}
		targets = append(targets, id)
	}
	labels, err := s.Store.BatchLabels(ctx, viewer, targets, func(v, t uuid.UUID) (bool, error) {
		return s.Visibility.CanSeeSocial(ctx, v, t)
	})
	if errors.Is(err, store.ErrTooManyTargets) {
		return nil, status.Error(codes.InvalidArgument, "too many targets")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	out := make([]*profilesv1.DisplayLabel, 0, len(labels))
	for _, l := range labels {
		out = append(out, &profilesv1.DisplayLabel{UserId: l.UserID.String(), Label: l.Label})
	}
	return &profilesv1.BatchResolveDisplayLabelsResponse{Labels: out}, nil
}

func mapUsernameErrSimple(err error) error {
	switch {
	case errors.Is(err, store.ErrUsernameTaken):
		return status.Error(codes.AlreadyExists, "username taken")
	case errors.Is(err, store.ErrUsernameReserved):
		return status.Error(codes.InvalidArgument, "username reserved")
	case errors.Is(err, store.ErrUsernameInvalid):
		return status.Error(codes.InvalidArgument, "username invalid")
	default:
		return status.Error(codes.Internal, "internal")
	}
}

func queueToProto(p store.Profile) *profilesv1.QueueProfile {
	return &profilesv1.QueueProfile{
		UserId:            p.UserID.String(),
		Want:              presetToProto(p.WantPreset),
		Offer:             presetToProto(p.OfferPreset),
		CoarseArea:        p.CoarseArea,
		RelaxationEnabled: p.RelaxationEnabled,
	}
}

func toProto(p store.Profile, viewer uuid.UUID, canSocial bool, usernameChangeAt *time.Time) *profilesv1.Profile {
	out := &profilesv1.Profile{
		UserId:            p.UserID.String(),
		Want:              presetToProto(p.WantPreset),
		Offer:             presetToProto(p.OfferPreset),
		CoarseArea:        p.CoarseArea,
		RelaxationEnabled: p.RelaxationEnabled,
	}
	if viewer == p.UserID {
		out.UsernameSet = p.Username != nil && *p.Username != ""
	}
	if viewer == p.UserID || canSocial {
		if p.Username != nil {
			out.Username = *p.Username
		}
		if p.DisplayName != nil {
			out.DisplayName = *p.DisplayName
		}
		if p.Bio != nil {
			out.Bio = *p.Bio
		}
	}
	if viewer == p.UserID && usernameChangeAt != nil {
		out.UsernameChangeAvailableAt = timestamppb.New(*usernameChangeAt)
	}
	return out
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
