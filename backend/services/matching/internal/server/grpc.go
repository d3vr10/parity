package server

import (
	"context"

	commonv1 "github.com/parity/parity/gen/go/parity/common/v1"
	matchingv1 "github.com/parity/parity/gen/go/parity/matching/v1"
	"github.com/google/uuid"
	"github.com/parity/parity/services/matching/internal/queue"
	"github.com/parity/parity/services/matching/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type GRPC struct {
	matchingv1.UnimplementedMatchingServiceServer
	Queue *queue.Service
}

func (s *GRPC) Ping(_ context.Context, _ *commonv1.PingRequest) (*commonv1.PingResponse, error) {
	return &commonv1.PingResponse{Service: "matching"}, nil
}

func (s *GRPC) JoinQueue(ctx context.Context, req *matchingv1.JoinQueueRequest) (*matchingv1.JoinQueueResponse, error) {
	uid, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	id, err := s.Queue.Join(ctx, uid, req.GetQueueSessionId())
	if err != nil {
		return nil, err
	}
	return &matchingv1.JoinQueueResponse{
		EntryId: id.String(),
		State:   matchingv1.QueueState_QUEUE_STATE_WAITING,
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

func (s *GRPC) GetQueueStatus(ctx context.Context, req *matchingv1.GetQueueStatusRequest) (*matchingv1.GetQueueStatusResponse, error) {
	uid, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	st, err := s.Queue.Status(ctx, uid)
	if err != nil {
		return nil, err
	}
	var state matchingv1.QueueState
	switch st.State {
	case store.StateMatched:
		state = matchingv1.QueueState_QUEUE_STATE_MATCHED
	case store.StateWaiting:
		state = matchingv1.QueueState_QUEUE_STATE_WAITING
	default:
		state = matchingv1.QueueState_QUEUE_STATE_UNSPECIFIED
	}
	return &matchingv1.GetQueueStatusResponse{
		State:           state,
		JoinedAt:        timestamppb.New(st.JoinedAt),
		WaitSeconds:     st.WaitSeconds,
		WideningSearch:  st.WideningSearch,
		PartnerUserId:   st.PartnerUserID,
	}, nil
}
