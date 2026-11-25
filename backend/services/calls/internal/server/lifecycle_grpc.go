package server

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"
	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	"github.com/parity/parity/services/calls/internal/domain"
	"github.com/parity/parity/services/calls/internal/presence"
	"github.com/parity/parity/services/calls/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *Server) StartCall(ctx context.Context, req *callsv1.StartCallRequest) (*callsv1.StartCallResponse, error) {
	if s.Lifecycle == nil {
		return nil, status.Error(codes.Unimplemented, "lifecycle unavailable")
	}
	userA, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	userB, err := uuid.Parse(req.GetPartnerUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid partner_user_id")
	}
	var prop *uuid.UUID
	if req.GetProposalId() != "" {
		id, err := uuid.Parse(req.GetProposalId())
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid proposal_id")
		}
		prop = &id
	}
	c, peer, err := s.Lifecycle.StartCall(ctx, userA, userB, prop, req.GetIdempotencyKey(), req.GetCallerOffer(), req.GetPartnerOffer())
	if errors.Is(err, store.ErrCallFinished) {
		return nil, status.Error(codes.FailedPrecondition, "call already ended for this match")
	}
	if err != nil {
		return nil, err
	}
	return &callsv1.StartCallResponse{CallId: c.ID.String(), RoomId: c.RoomID, PeerId: peer}, nil
}

func (s *Server) ReportConnected(ctx context.Context, req *callsv1.ReportConnectedRequest) (*callsv1.ReportConnectedResponse, error) {
	callID, err := uuid.Parse(req.GetCallId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid call_id")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	c, err := s.Lifecycle.ReportConnected(ctx, callID, userID)
	if err != nil {
		return nil, err
	}
	presence.SetInCall(ctx, s.Presence, userID.String(), true)
	return &callsv1.ReportConnectedResponse{State: callStateToProto(c.State)}, nil
}

func (s *Server) EndCall(ctx context.Context, req *callsv1.EndCallRequest) (*callsv1.EndCallResponse, error) {
	callID, err := uuid.Parse(req.GetCallId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid call_id")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	c, err := s.Lifecycle.EndCall(ctx, callID, userID)
	if err != nil {
		return nil, err
	}
	presence.SetInCall(ctx, s.Presence, userID.String(), false)
	resp := &callsv1.EndCallResponse{State: callStateToProto(c.State)}
	if c.LikeWindowEndsAt != nil {
		resp.LikeWindowEndsAt = timestamppb.New(*c.LikeWindowEndsAt)
	}
	return resp, nil
}

func (s *Server) SubmitDecision(ctx context.Context, req *callsv1.SubmitDecisionRequest) (*callsv1.SubmitDecisionResponse, error) {
	callID, err := uuid.Parse(req.GetCallId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid call_id")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	decision := decisionToDomain(req.GetDecision())
	c, err := s.Lifecycle.SubmitDecision(ctx, callID, userID, decision, req.GetIdempotencyKey())
	if err != nil {
		return nil, err
	}
	return &callsv1.SubmitDecisionResponse{State: callStateToProto(c.State), Recorded: true}, nil
}

func (s *Server) SetEarlyLike(ctx context.Context, req *callsv1.SetEarlyLikeRequest) (*callsv1.SetEarlyLikeResponse, error) {
	callID, err := uuid.Parse(req.GetCallId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid call_id")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	on, err := s.Lifecycle.SetEarlyLike(ctx, callID, userID, req.GetLiked())
	if err != nil {
		return nil, err
	}
	return &callsv1.SetEarlyLikeResponse{EarlyLike: on}, nil
}

func (s *Server) GetMyEarlyLike(ctx context.Context, req *callsv1.GetMyEarlyLikeRequest) (*callsv1.GetMyEarlyLikeResponse, error) {
	callID, err := uuid.Parse(req.GetCallId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid call_id")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	on, err := s.Lifecycle.GetMyEarlyLike(ctx, callID, userID)
	if err != nil {
		return nil, err
	}
	return &callsv1.GetMyEarlyLikeResponse{EarlyLike: on}, nil
}

func (s *Server) ReportQualitySummary(_ context.Context, req *callsv1.ReportQualitySummaryRequest) (*callsv1.ReportQualitySummaryResponse, error) {
	if req.GetCallId() == "" || req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "call_id and user_id required")
	}
	loss := req.GetPacketLossBucket()
	if loss != "none" && loss != "low" && loss != "high" {
		return nil, status.Error(codes.InvalidArgument, "invalid packet_loss_bucket")
	}
	path := req.GetIcePath()
	if path != "direct" && path != "relay" && path != "unknown" {
		return nil, status.Error(codes.InvalidArgument, "invalid ice_path")
	}
	setup := req.GetSetupTimeBucket()
	if setup != "fast" && setup != "ok" && setup != "slow" {
		return nil, status.Error(codes.InvalidArgument, "invalid setup_time_bucket")
	}
	n := req.GetInterruptionCount()
	if n < 0 {
		n = 0
	}
	if n > 20 {
		n = 20
	}
	slog.Info("call quality summary",
		"interruptions", n,
		"loss", loss,
		"path", path,
		"setup", setup,
	)
	return &callsv1.ReportQualitySummaryResponse{}, nil
}

func (s *Server) HasActiveCall(ctx context.Context, req *callsv1.HasActiveCallRequest) (*callsv1.HasActiveCallResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	if s.Lifecycle == nil || s.Lifecycle.Store == nil {
		return nil, status.Error(codes.Unimplemented, "unavailable")
	}
	active, err := s.Lifecycle.Store.HasActiveCall(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	return &callsv1.HasActiveCallResponse{Active: active}, nil
}

func (s *Server) ClearLikeDecisionsForPair(ctx context.Context, req *callsv1.ClearLikeDecisionsForPairRequest) (*callsv1.ClearLikeDecisionsForPairResponse, error) {
	if s.Lifecycle == nil {
		return nil, status.Error(codes.Unimplemented, "lifecycle unavailable")
	}
	userA, err := uuid.Parse(req.GetUserA())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_a")
	}
	userB, err := uuid.Parse(req.GetUserB())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_b")
	}
	if err := s.Lifecycle.ClearDecisionsBetweenUsers(ctx, userA, userB); err != nil {
		return nil, err
	}
	return &callsv1.ClearLikeDecisionsForPairResponse{}, nil
}

func (s *Server) GetCallState(ctx context.Context, req *callsv1.GetCallStateRequest) (*callsv1.GetCallStateResponse, error) {
	callID, err := uuid.Parse(req.GetCallId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid call_id")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	c, view, err := s.Lifecycle.GetCallLikeView(ctx, callID, userID)
	if err != nil {
		return nil, err
	}
	resp := &callsv1.GetCallStateResponse{
		State:          callStateToProto(c.State),
		YourDecision:   decisionToProto(view.YourFinal),
		EarlyLike:      view.EarlyLike,
		Resolution:     view.Resolution,
		DecisionFinal:  view.DecisionFinal,
	}
	if c.LikeWindowEndsAt != nil {
		resp.LikeWindowEndsAt = timestamppb.New(*c.LikeWindowEndsAt)
	}
	return resp, nil
}

func (s *Server) MintResumeToken(ctx context.Context, req *callsv1.MintResumeTokenRequest) (*callsv1.MintResumeTokenResponse, error) {
	callID, err := uuid.Parse(req.GetCallId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid call_id")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	token, exp, err := s.Lifecycle.MintResumeToken(ctx, callID, userID)
	if err != nil {
		return nil, err
	}
	return &callsv1.MintResumeTokenResponse{Token: token, ExpiresAt: timestamppb.New(exp)}, nil
}

func (s *Server) RedeemResumeToken(ctx context.Context, req *callsv1.RedeemResumeTokenRequest) (*callsv1.RedeemResumeTokenResponse, error) {
	callID, userID, room, peer, err := s.Lifecycle.RedeemResumeToken(ctx, req.GetToken())
	if err != nil {
		return nil, err
	}
	return &callsv1.RedeemResumeTokenResponse{
		CallId: callID.String(),
		UserId: userID.String(),
		RoomId: room,
		PeerId: peer,
	}, nil
}

func callStateToProto(state string) callsv1.CallState {
	switch state {
	case domain.CallPending:
		return callsv1.CallState_CALL_STATE_PENDING
	case domain.CallActive:
		return callsv1.CallState_CALL_STATE_ACTIVE
	case domain.CallEnded:
		return callsv1.CallState_CALL_STATE_ENDED
	case domain.CallClosed:
		return callsv1.CallState_CALL_STATE_CLOSED
	default:
		return callsv1.CallState_CALL_STATE_UNSPECIFIED
	}
}

func decisionToDomain(d callsv1.Decision) string {
	switch d {
	case callsv1.Decision_DECISION_LIKE:
		return domain.DecisionLike
	case callsv1.Decision_DECISION_PASS:
		return domain.DecisionPass
	default:
		return ""
	}
}

func decisionToProto(d string) callsv1.Decision {
	switch d {
	case domain.DecisionLike:
		return callsv1.Decision_DECISION_LIKE
	case domain.DecisionPass:
		return callsv1.Decision_DECISION_PASS
	default:
		return callsv1.Decision_DECISION_UNSPECIFIED
	}
}
