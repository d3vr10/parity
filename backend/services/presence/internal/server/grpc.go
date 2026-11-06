package server

import (
	"context"

	commonv1 "github.com/parity/parity/gen/go/parity/common/v1"
	presencev1 "github.com/parity/parity/gen/go/parity/presence/v1"
	"github.com/google/uuid"
	"github.com/parity/parity/pkg/service/grpcauth"
	"github.com/parity/parity/services/presence/internal/store"
	"github.com/parity/parity/services/presence/internal/valkey"
	"github.com/parity/parity/services/presence/internal/visibility"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const metaUserID = "x-parity-user-id"

type GRPC struct {
	presencev1.UnimplementedPresenceServiceServer

	PG         *store.Postgres
	VK         *valkey.Store
	Visibility *visibility.Engine
	Registry   *grpcauth.Registry
	Audience   string
	Clock      visibility.Clock
}

func (s *GRPC) Ping(_ context.Context, _ *commonv1.PingRequest) (*commonv1.PingResponse, error) {
	return &commonv1.PingResponse{Service: "presence"}, nil
}

func (s *GRPC) Connected(ctx context.Context, req *presencev1.ConnectedRequest) (*presencev1.ConnectedResponse, error) {
	if err := requireCaller(ctx, s.Registry, s.Audience, "gateway"); err != nil {
		return nil, err
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	if err := s.VK.TouchOnline(ctx, userID); err != nil {
		return nil, status.Error(codes.Unavailable, "presence store unavailable")
	}
	return &presencev1.ConnectedResponse{}, nil
}

func (s *GRPC) Heartbeat(ctx context.Context, req *presencev1.HeartbeatRequest) (*presencev1.HeartbeatResponse, error) {
	if err := requireCaller(ctx, s.Registry, s.Audience, "gateway"); err != nil {
		return nil, err
	}
	for _, raw := range req.GetUserIds() {
		userID, err := uuid.Parse(raw)
		if err != nil {
			continue
		}
		_ = s.VK.TouchOnline(ctx, userID)
	}
	return &presencev1.HeartbeatResponse{}, nil
}

func (s *GRPC) Disconnected(ctx context.Context, req *presencev1.DisconnectedRequest) (*presencev1.DisconnectedResponse, error) {
	if err := requireCaller(ctx, s.Registry, s.Audience, "gateway"); err != nil {
		return nil, err
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	at := req.GetAt().AsTime()
	if at.IsZero() {
		if s.Clock != nil {
			at = s.Clock()
		}
	}
	if err := s.VK.GraceDisconnect(ctx, userID); err != nil {
		return nil, status.Error(codes.Unavailable, "presence store unavailable")
	}
	if err := s.PG.TouchLastSeen(ctx, userID, at); err != nil {
		return nil, status.Error(codes.Unavailable, "settings store unavailable")
	}
	return &presencev1.DisconnectedResponse{}, nil
}

func (s *GRPC) SetInCall(ctx context.Context, req *presencev1.SetInCallRequest) (*presencev1.SetInCallResponse, error) {
	if err := requireCaller(ctx, s.Registry, s.Audience, "calls"); err != nil {
		return nil, err
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	if err := s.VK.SetInCall(ctx, userID, req.GetInCall()); err != nil {
		return nil, status.Error(codes.Unavailable, "presence store unavailable")
	}
	return &presencev1.SetInCallResponse{}, nil
}

func (s *GRPC) GetSettings(ctx context.Context, _ *presencev1.GetSettingsRequest) (*presencev1.GetSettingsResponse, error) {
	if err := requireCaller(ctx, s.Registry, s.Audience, "gateway"); err != nil {
		return nil, err
	}
	viewer, err := s.viewerID(ctx)
	if err != nil {
		return nil, err
	}
	settings, err := s.PG.GetSettings(ctx, viewer)
	if err != nil {
		return nil, status.Error(codes.Unavailable, "settings unavailable")
	}
	return &presencev1.GetSettingsResponse{Settings: settingsToProto(settings)}, nil
}

func (s *GRPC) UpdateSettings(ctx context.Context, req *presencev1.UpdateSettingsRequest) (*presencev1.UpdateSettingsResponse, error) {
	if err := requireCaller(ctx, s.Registry, s.Audience, "gateway"); err != nil {
		return nil, err
	}
	viewer, err := s.viewerID(ctx)
	if err != nil {
		return nil, err
	}
	in := req.GetSettings()
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "settings required")
	}
	updated, err := s.PG.UpsertSettings(ctx, viewer, store.Settings{
		ShowOnline:   in.GetShowOnline(),
		ShowLastSeen: in.GetShowLastSeen(),
		ShareTyping:  in.GetShareTyping(),
	})
	if err != nil {
		return nil, status.Error(codes.Unavailable, "settings unavailable")
	}
	return &presencev1.UpdateSettingsResponse{Settings: settingsToProto(updated)}, nil
}

func (s *GRPC) GetStatuses(ctx context.Context, req *presencev1.GetStatusesRequest) (*presencev1.GetStatusesResponse, error) {
	if err := requireCaller(ctx, s.Registry, s.Audience, "gateway"); err != nil {
		return nil, err
	}
	viewer, err := s.viewerID(ctx)
	if err != nil {
		return nil, err
	}
	targets := make([]uuid.UUID, 0, len(req.GetTargetUserIds()))
	for _, raw := range req.GetTargetUserIds() {
		id, err := uuid.Parse(raw)
		if err != nil {
			id = uuid.Nil
		}
		targets = append(targets, id)
	}
	statuses := s.Visibility.GetStatuses(ctx, viewer, targets)
	return &presencev1.GetStatusesResponse{Statuses: statuses}, nil
}

func (s *GRPC) DeleteAccountData(ctx context.Context, req *presencev1.DeleteAccountDataRequest) (*presencev1.DeleteAccountDataResponse, error) {
	if err := requireCaller(ctx, s.Registry, s.Audience, "identity"); err != nil {
		return nil, err
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	if err := s.PG.DeleteAccountData(ctx, userID); err != nil {
		return nil, status.Error(codes.Unavailable, "delete failed")
	}
	_ = s.VK.SetInCall(ctx, userID, false)
	return &presencev1.DeleteAccountDataResponse{}, nil
}

func (s *GRPC) viewerID(ctx context.Context) (uuid.UUID, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return uuid.Nil, status.Error(codes.Unauthenticated, "missing metadata")
	}
	vals := md.Get(metaUserID)
	if len(vals) == 0 || vals[0] == "" {
		return uuid.Nil, status.Error(codes.Unauthenticated, "missing viewer")
	}
	id, err := uuid.Parse(vals[0])
	if err != nil {
		return uuid.Nil, status.Error(codes.InvalidArgument, "invalid viewer")
	}
	return id, nil
}

func settingsToProto(s store.Settings) *presencev1.PresenceSettings {
	return &presencev1.PresenceSettings{
		ShowOnline:   s.ShowOnline,
		ShowLastSeen: s.ShowLastSeen,
		ShareTyping:  s.ShareTyping,
	}
}
