package server

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
	"github.com/parity/parity/services/profiles/internal/avatarimg"
	"github.com/parity/parity/services/profiles/internal/blob"
	"github.com/parity/parity/services/profiles/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *GRPC) PutAvatar(ctx context.Context, req *profilesv1.PutAvatarRequest) (*profilesv1.PutAvatarResponse, error) {
	if s.Blobs == nil {
		return nil, status.Error(codes.FailedPrecondition, "object store unavailable")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	day := s.DayLimit
	if day <= 0 {
		day = 3
	}
	week := s.WeekLimit
	if week <= 0 {
		week = 10
	}
	now := time.Now().UTC()
	nDay, err := s.Store.CountAvatarChanges(ctx, userID, now.Add(-24*time.Hour))
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	if nDay >= day {
		return nil, status.Error(codes.ResourceExhausted, "avatar change limit")
	}
	nWeek, err := s.Store.CountAvatarChanges(ctx, userID, now.Add(-7*24*time.Hour))
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	if nWeek >= week {
		return nil, status.Error(codes.ResourceExhausted, "avatar change limit")
	}
	jpeg, sha, err := avatarimg.NormalizeJPEG(req.GetJpeg())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid image")
	}
	var nextVer int64 = 1
	if prev, err := s.Store.GetAvatarMeta(ctx, userID); err == nil {
		nextVer = prev.Version + 1
		_ = s.Blobs.Delete(ctx, prev.ObjectKey)
	}
	key := blob.ObjectKey(userID.String(), nextVer)
	if err := s.Blobs.PutJPEG(ctx, key, jpeg); err != nil {
		return nil, status.Error(codes.Unavailable, "storage")
	}
	if err := s.Store.RecordAvatar(ctx, store.AvatarMeta{
		UserID:    userID,
		ObjectKey: key,
		Version:   nextVer,
		ByteSize:  len(jpeg),
		SHA256:    sha,
	}); err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	return &profilesv1.PutAvatarResponse{AvatarVersion: nextVer}, nil
}

func (s *GRPC) DeleteAvatar(ctx context.Context, req *profilesv1.DeleteAvatarRequest) (*profilesv1.DeleteAvatarResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	prev, err := s.Store.DeleteAvatarMeta(ctx, userID)
	if errors.Is(err, store.ErrAvatarMissing) {
		return &profilesv1.DeleteAvatarResponse{}, nil
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	if s.Blobs != nil {
		_ = s.Blobs.Delete(ctx, prev.ObjectKey)
	}
	return &profilesv1.DeleteAvatarResponse{}, nil
}

func (s *GRPC) GetAvatar(ctx context.Context, req *profilesv1.GetAvatarRequest) (*profilesv1.GetAvatarResponse, error) {
	if s.Blobs == nil {
		return nil, status.Error(codes.NotFound, "not found")
	}
	viewer, err := uuid.Parse(req.GetViewerUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid viewer")
	}
	target, err := uuid.Parse(req.GetTargetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid target")
	}
	if viewer != target {
		ok, err := s.Visibility.CanSeeSocial(ctx, viewer, target)
		if err != nil || !ok {
			return nil, status.Error(codes.NotFound, "not found")
		}
	}
	views, err := s.Store.EvaluatePrivacy(ctx, viewer, []uuid.UUID{target})
	if err != nil || len(views) == 0 || !views[0].ShowAvatar {
		return nil, status.Error(codes.NotFound, "not found")
	}
	meta, err := s.Store.GetAvatarMeta(ctx, target)
	if err != nil {
		return nil, status.Error(codes.NotFound, "not found")
	}
	data, err := s.Blobs.GetJPEG(ctx, meta.ObjectKey)
	if err != nil {
		return nil, status.Error(codes.NotFound, "not found")
	}
	return &profilesv1.GetAvatarResponse{Jpeg: data, AvatarVersion: meta.Version}, nil
}

func (s *GRPC) GetPrivacySettings(ctx context.Context, req *profilesv1.GetPrivacySettingsRequest) (*profilesv1.GetPrivacySettingsResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	p, err := s.Store.GetPrivacy(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	return &profilesv1.GetPrivacySettingsResponse{Settings: privacyToProto(p)}, nil
}

func (s *GRPC) UpdatePrivacySettings(ctx context.Context, req *profilesv1.UpdatePrivacySettingsRequest) (*profilesv1.UpdatePrivacySettingsResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	in := req.GetSettings()
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "settings required")
	}
	st := store.PrivacySettings{
		ShowAvatar:   in.GetShowAvatar(),
		ShowLastSeen: in.GetShowLastSeen(),
		ShowOnline:   in.GetShowOnline(),
	}
	for _, h := range in.GetHides() {
		tid, err := uuid.Parse(h.GetUserId())
		if err != nil {
			continue
		}
		st.Hides = append(st.Hides, store.PrivacyHide{
			TargetUserID: tid,
			HideAvatar:   h.GetHideAvatar(),
			HideLastSeen: h.GetHideLastSeen(),
			HideOnline:   h.GetHideOnline(),
		})
	}
	saved, err := s.Store.UpsertPrivacy(ctx, userID, st)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	return &profilesv1.UpdatePrivacySettingsResponse{Settings: privacyToProto(saved)}, nil
}

func (s *GRPC) EvaluatePrivacy(ctx context.Context, req *profilesv1.EvaluatePrivacyRequest) (*profilesv1.EvaluatePrivacyResponse, error) {
	viewer, err := uuid.Parse(req.GetViewerUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid viewer")
	}
	targets := make([]uuid.UUID, 0, len(req.GetTargetUserIds()))
	for _, raw := range req.GetTargetUserIds() {
		id, err := uuid.Parse(raw)
		if err != nil {
			continue
		}
		targets = append(targets, id)
	}
	if len(targets) > 50 {
		return nil, status.Error(codes.InvalidArgument, "too many targets")
	}
	views, err := s.Store.EvaluatePrivacy(ctx, viewer, targets)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	out := make([]*profilesv1.PrivacyView, 0, len(views))
	for _, v := range views {
		out = append(out, &profilesv1.PrivacyView{
			UserId:        v.UserID.String(),
			ShowAvatar:    v.ShowAvatar,
			AvatarVersion: v.AvatarVersion,
			ShowLastSeen:  v.ShowLastSeen,
			ShowOnline:    v.ShowOnline,
		})
	}
	return &profilesv1.EvaluatePrivacyResponse{Views: out}, nil
}

func privacyToProto(p store.PrivacySettings) *profilesv1.PrivacySettings {
	out := &profilesv1.PrivacySettings{
		ShowAvatar:   p.ShowAvatar,
		ShowLastSeen: p.ShowLastSeen,
		ShowOnline:   p.ShowOnline,
	}
	for _, h := range p.Hides {
		out.Hides = append(out.Hides, &profilesv1.PrivacyHide{
			UserId:       h.TargetUserID.String(),
			HideAvatar:   h.HideAvatar,
			HideLastSeen: h.HideLastSeen,
			HideOnline:   h.HideOnline,
		})
	}
	return out
}
