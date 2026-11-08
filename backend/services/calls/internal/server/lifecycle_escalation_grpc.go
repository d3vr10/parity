package server

import (
	"context"

	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) ProposeEscalation(ctx context.Context, req *callsv1.ProposeEscalationRequest) (*callsv1.ProposeEscalationResponse, error) {
	if s.Lifecycle == nil {
		return nil, status.Error(codes.Unimplemented, "lifecycle unavailable")
	}
	callID, err := uuid.Parse(req.GetCallId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid call_id")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	return s.Lifecycle.ProposeEscalation(ctx, callID, userID, req.GetKind(), req.GetLevel())
}

func (s *Server) RespondEscalation(ctx context.Context, req *callsv1.RespondEscalationRequest) (*callsv1.RespondEscalationResponse, error) {
	if s.Lifecycle == nil {
		return nil, status.Error(codes.Unimplemented, "lifecycle unavailable")
	}
	callID, err := uuid.Parse(req.GetCallId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid call_id")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	propID, err := uuid.Parse(req.GetProposalId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid proposal_id")
	}
	if err := s.Lifecycle.RespondEscalation(ctx, callID, userID, propID, req.GetAccept()); err != nil {
		return nil, err
	}
	return &callsv1.RespondEscalationResponse{}, nil
}

func (s *Server) CancelEscalation(ctx context.Context, req *callsv1.CancelEscalationRequest) (*callsv1.CancelEscalationResponse, error) {
	if s.Lifecycle == nil {
		return nil, status.Error(codes.Unimplemented, "lifecycle unavailable")
	}
	callID, err := uuid.Parse(req.GetCallId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid call_id")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	propID, err := uuid.Parse(req.GetProposalId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid proposal_id")
	}
	if err := s.Lifecycle.CancelEscalation(ctx, callID, userID, propID); err != nil {
		return nil, err
	}
	return &callsv1.CancelEscalationResponse{}, nil
}

func (s *Server) LowerMediaLevel(ctx context.Context, req *callsv1.LowerMediaLevelRequest) (*callsv1.LowerMediaLevelResponse, error) {
	if s.Lifecycle == nil {
		return nil, status.Error(codes.Unimplemented, "lifecycle unavailable")
	}
	callID, err := uuid.Parse(req.GetCallId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid call_id")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	if err := s.Lifecycle.LowerMediaLevel(ctx, callID, userID, req.GetDirection(), req.GetLevel()); err != nil {
		return nil, err
	}
	return &callsv1.LowerMediaLevelResponse{}, nil
}

func (s *Server) GetMediaState(ctx context.Context, req *callsv1.GetMediaStateRequest) (*callsv1.GetMediaStateResponse, error) {
	if s.Lifecycle == nil {
		return nil, status.Error(codes.Unimplemented, "lifecycle unavailable")
	}
	callID, err := uuid.Parse(req.GetCallId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid call_id")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	st, err := s.Lifecycle.GetMediaStateProto(ctx, callID, userID)
	if err != nil {
		return nil, err
	}
	return &callsv1.GetMediaStateResponse{State: st}, nil
}
