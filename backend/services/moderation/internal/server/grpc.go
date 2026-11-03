package server

import (
	"context"

	commonv1 "github.com/parity/parity/gen/go/parity/common/v1"
	moderationv1 "github.com/parity/parity/gen/go/parity/moderation/v1"
	"github.com/google/uuid"
	"github.com/parity/parity/services/moderation/internal/moderation"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPC struct {
	moderationv1.UnimplementedModerationServiceServer
	Svc *moderation.Service
}

func (s *GRPC) Ping(_ context.Context, _ *commonv1.PingRequest) (*commonv1.PingResponse, error) {
	return &commonv1.PingResponse{Service: "moderation"}, nil
}

func (s *GRPC) PairAllowed(ctx context.Context, req *moderationv1.PairAllowedRequest) (*moderationv1.PairAllowedResponse, error) {
	a, err := uuid.Parse(req.GetUserA())
	if err != nil {
		return &moderationv1.PairAllowedResponse{Allowed: false}, nil
	}
	b, err := uuid.Parse(req.GetUserB())
	if err != nil {
		return &moderationv1.PairAllowedResponse{Allowed: false}, nil
	}
	allowed, err := s.Svc.PairAllowed(ctx, a, b)
	if err != nil {
		return nil, status.Errorf(codes.Unavailable, "moderation unavailable")
	}
	return &moderationv1.PairAllowedResponse{Allowed: allowed}, nil
}

func (s *GRPC) CreateBlock(ctx context.Context, req *moderationv1.CreateBlockRequest) (*moderationv1.CreateBlockResponse, error) {
	blocker, err := uuid.Parse(req.GetBlockerId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid blocker_id")
	}
	blocked, err := uuid.Parse(req.GetBlockedId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid blocked_id")
	}
	if err := s.Svc.CreateBlock(ctx, blocker, blocked); err != nil {
		return nil, status.Errorf(codes.Internal, "create block: %v", err)
	}
	return &moderationv1.CreateBlockResponse{}, nil
}

func (s *GRPC) CreateReport(ctx context.Context, req *moderationv1.CreateReportRequest) (*moderationv1.CreateReportResponse, error) {
	reporter, err := uuid.Parse(req.GetReporterId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid reporter_id")
	}
	reported, err := uuid.Parse(req.GetReportedId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid reported_id")
	}
	state, err := s.Svc.CreateReport(ctx, reporter, reported, req.GetCategory())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "create report: %v", err)
	}
	return &moderationv1.CreateReportResponse{SafetyState: state}, nil
}
