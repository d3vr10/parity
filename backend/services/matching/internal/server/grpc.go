package server

import (
	"context"
	"errors"

	commonv1 "github.com/parity/parity/gen/go/parity/common/v1"
	matchingv1 "github.com/parity/parity/gen/go/parity/matching/v1"
	"github.com/google/uuid"
	"github.com/parity/parity/services/matching/internal/proposal"
	"github.com/parity/parity/services/matching/internal/queue"
	"github.com/parity/parity/services/matching/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type GRPC struct {
	matchingv1.UnimplementedMatchingServiceServer
	Queue    *queue.Service
	Proposal *proposal.Service
}

func (s *GRPC) Ping(_ context.Context, _ *commonv1.PingRequest) (*commonv1.PingResponse, error) {
	return &commonv1.PingResponse{Service: "matching"}, nil
}

func (s *GRPC) UserInQueue(ctx context.Context, req *matchingv1.UserInQueueRequest) (*matchingv1.UserInQueueResponse, error) {
	uid, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	ok, err := s.Queue.Store.UserInQueue(ctx, uid)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	return &matchingv1.UserInQueueResponse{InQueue: ok}, nil
}

func (s *GRPC) JoinQueue(ctx context.Context, req *matchingv1.JoinQueueRequest) (*matchingv1.JoinQueueResponse, error) {
	uid, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	id, err := s.Queue.Join(ctx, uid, req.GetQueueSessionId(), req.GetPreferSoftMatch())
	if err != nil {
		return nil, err
	}
	return &matchingv1.JoinQueueResponse{
		EntryId: id.String(),
		State:   matchingv1.QueueState_QUEUE_STATE_WAITING,
	}, nil
}

func (s *GRPC) WidenQueueSearch(ctx context.Context, req *matchingv1.WidenQueueSearchRequest) (*matchingv1.WidenQueueSearchResponse, error) {
	uid, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	st, err := s.Queue.WidenThisSearch(ctx, uid)
	if err != nil {
		return nil, err
	}
	return &matchingv1.WidenQueueSearchResponse{
		WidenThisSearch: true,
		SearchStage:     st.SearchStage,
	}, nil
}

func (s *GRPC) LeaveQueue(ctx context.Context, req *matchingv1.LeaveQueueRequest) (*matchingv1.LeaveQueueResponse, error) {
	uid, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	if err := s.Queue.Leave(ctx, uid); err != nil {
		return nil, status.Errorf(codes.Internal, "leave: %v", err)
	}
	return &matchingv1.LeaveQueueResponse{}, nil
}

func (s *GRPC) QueueHeartbeat(ctx context.Context, req *matchingv1.QueueHeartbeatRequest) (*matchingv1.QueueHeartbeatResponse, error) {
	uid, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	if err := s.Queue.Heartbeat(ctx, uid); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "not in queue")
		}
		return nil, status.Errorf(codes.Internal, "heartbeat: %v", err)
	}
	return &matchingv1.QueueHeartbeatResponse{}, nil
}

func (s *GRPC) GetQueueStatus(ctx context.Context, req *matchingv1.GetQueueStatusRequest) (*matchingv1.GetQueueStatusResponse, error) {
	uid, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	st, err := s.Queue.Status(ctx, uid)
	if err != nil {
		return nil, err
	}
	resp := &matchingv1.GetQueueStatusResponse{
		State:                         queueStateToProto(st.State),
		WaitSeconds:                   st.WaitSeconds,
		WideningSearch:                st.WideningSearch,
		SearchStage:                   st.SearchStage,
		SecondsUntilNextStage:         st.SecondsUntilNextStage,
		StrictSearch:                  st.StrictSearch,
		NoMatchSuggestWiden:           st.NoMatchSuggestWiden,
		PreferSoftMatch:               st.PreferSoftMatch,
		PartnerUserId:                 st.PartnerUserID,
		ProposalId:                    st.ProposalID,
		DeclineCooldownRetryAfterMs:   st.DeclineCooldownRetryAfterMs,
		DeclineCooldownPolicyMs:       st.DeclineCooldownPolicyMs,
	}
	if !st.JoinedAt.IsZero() {
		resp.JoinedAt = timestamppb.New(st.JoinedAt)
	}
	if st.DeclineCooldownUntil != nil {
		resp.DeclineCooldownUntil = timestamppb.New(*st.DeclineCooldownUntil)
	}
	return resp, nil
}

func (s *GRPC) GetAcceptCard(ctx context.Context, req *matchingv1.GetAcceptCardRequest) (*matchingv1.GetAcceptCardResponse, error) {
	uid, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	card, err := s.Proposal.GetCard(ctx, uid)
	if err != nil {
		return nil, err
	}
	return &matchingv1.GetAcceptCardResponse{
		Card: &matchingv1.AcceptCard{
			ProposalId:             card.ProposalID.String(),
			ProposalState:          proposalStateToProto(card.State),
			PartnerUserId:          card.PartnerUserID.String(),
			AcceptSecondsRemaining: card.AcceptSecondsRemaining,
			YouAccepted:            card.YouAccepted,
			PartnerAccepted:        card.PartnerAccepted,
			CallLevel:              card.CallLevel,
		},
	}, nil
}

func (s *GRPC) AcceptProposal(ctx context.Context, req *matchingv1.AcceptProposalRequest) (*matchingv1.AcceptProposalResponse, error) {
	uid, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	pid, err := uuid.Parse(req.GetProposalId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid proposal_id")
	}
	pr, err := s.Proposal.Accept(ctx, uid, pid, req.GetIdempotencyKey())
	if err != nil {
		return nil, err
	}
	entry, err := s.Queue.Store.GetByUser(ctx, uid)
	qState := matchingv1.QueueState_QUEUE_STATE_UNSPECIFIED
	if err == nil {
		qState = queueStateToProto(entry.State)
	}
	go s.Queue.NotifyUsers(context.WithoutCancel(ctx), pr.UserA, pr.UserB)
	return &matchingv1.AcceptProposalResponse{
		State:      proposalStateToProto(pr.State),
		QueueState: qState,
	}, nil
}

func (s *GRPC) DeclineProposal(ctx context.Context, req *matchingv1.DeclineProposalRequest) (*matchingv1.DeclineProposalResponse, error) {
	uid, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	pid, err := uuid.Parse(req.GetProposalId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid proposal_id")
	}
	pr, err := s.Proposal.Decline(ctx, uid, pid, req.GetIdempotencyKey())
	if err != nil {
		return nil, err
	}
	go s.Queue.NotifyUsers(context.WithoutCancel(ctx), pr.UserA, pr.UserB)
	entry, err := s.Queue.Store.GetByUser(ctx, uid)
	var cd *timestamppb.Timestamp
	if err == nil && entry.DeclineCooldownUntil != nil {
		cd = timestamppb.New(*entry.DeclineCooldownUntil)
	}
	return &matchingv1.DeclineProposalResponse{
		State:                matchingv1.ProposalState_PROPOSAL_STATE_DECLINED,
		DeclineCooldownUntil: cd,
	}, nil
}

func queueStateToProto(state string) matchingv1.QueueState {
	switch state {
	case store.StateWaiting:
		return matchingv1.QueueState_QUEUE_STATE_WAITING
	case store.StateProposed:
		return matchingv1.QueueState_QUEUE_STATE_PROPOSED
	case store.StateCommitted:
		return matchingv1.QueueState_QUEUE_STATE_COMMITTED
	default:
		return matchingv1.QueueState_QUEUE_STATE_UNSPECIFIED
	}
}

func proposalStateToProto(state string) matchingv1.ProposalState {
	switch state {
	case proposal.StatePending:
		return matchingv1.ProposalState_PROPOSAL_STATE_PENDING
	case proposal.StateCommitted:
		return matchingv1.ProposalState_PROPOSAL_STATE_COMMITTED
	case proposal.StateDeclined:
		return matchingv1.ProposalState_PROPOSAL_STATE_DECLINED
	case proposal.StateExpired:
		return matchingv1.ProposalState_PROPOSAL_STATE_EXPIRED
	default:
		return matchingv1.ProposalState_PROPOSAL_STATE_UNSPECIFIED
	}
}
