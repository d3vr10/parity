package server

import (
	"context"

	matchingv1 "github.com/parity/parity/gen/go/parity/matching/v1"
	"strings"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *GRPC) AdminClearPenalties(ctx context.Context, req *matchingv1.AdminClearPenaltiesRequest) (*matchingv1.AdminClearPenaltiesResponse, error) {
	var uid *uuid.UUID
	if raw := req.GetUserId(); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid user_id")
		}
		uid = &parsed
	}
	n, err := s.Queue.Store.ClearPenalties(ctx, uid)
	if err != nil {
		return nil, adminStoreErr("clear penalties", err)
	}
	return &matchingv1.AdminClearPenaltiesResponse{RowsAffected: int32(n)}, nil
}

func (s *GRPC) AdminClearSuppressions(ctx context.Context, _ *matchingv1.AdminClearSuppressionsRequest) (*matchingv1.AdminClearSuppressionsResponse, error) {
	n, err := s.Queue.Store.ClearSuppressions(ctx)
	if err != nil {
		return nil, adminStoreErr("clear suppressions", err)
	}
	return &matchingv1.AdminClearSuppressionsResponse{RowsAffected: int32(n)}, nil
}

func (s *GRPC) AdminListQueue(ctx context.Context, req *matchingv1.AdminListQueueRequest) (*matchingv1.AdminListQueueResponse, error) {
	rows, err := s.Queue.Store.ListQueue(ctx, int(req.GetLimit()))
	if err != nil {
		return nil, adminStoreErr("list queue", err)
	}
	out := &matchingv1.AdminListQueueResponse{Entries: make([]*matchingv1.AdminQueueEntry, 0, len(rows))}
	for _, e := range rows {
		item := &matchingv1.AdminQueueEntry{
			UserId:           e.UserID.String(),
			State:            e.State,
			CoarseArea:       e.CoarseArea,
			AcceptMissStreak: int32(e.AcceptMissStreak),
			JoinedAt:         timestamppb.New(e.JoinedAt),
		}
		if e.DeclineCooldownUntil != nil {
			item.DeclineCooldownUntil = timestamppb.New(*e.DeclineCooldownUntil)
		}
		out.Entries = append(out.Entries, item)
	}
	return out, nil
}

func adminStoreErr(op string, err error) error {
	msg := op + ": " + err.Error()
	if strings.Contains(err.Error(), "connect") || strings.Contains(err.Error(), "connection refused") {
		return status.Error(codes.Unavailable, msg)
	}
	return status.Error(codes.Internal, msg)
}
