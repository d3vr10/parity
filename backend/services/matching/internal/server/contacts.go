package server

import (
	"context"

	matchingv1 "github.com/parity/parity/gen/go/parity/matching/v1"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *GRPC) NotifyActiveContact(ctx context.Context, req *matchingv1.NotifyActiveContactRequest) (*matchingv1.NotifyActiveContactResponse, error) {
	userA, userB, err := parseContactPair(req.GetUserA(), req.GetUserB())
	if err != nil {
		return nil, err
	}
	if s.Queue == nil || s.Queue.Store == nil {
		return nil, status.Error(codes.Unavailable, "store unavailable")
	}
	if err := s.Queue.Store.UpsertActiveContactBlock(ctx, userA, userB); err != nil {
		return nil, adminStoreErr("notify active contact", err)
	}
	return &matchingv1.NotifyActiveContactResponse{}, nil
}

func (s *GRPC) NotifyContactRemoved(ctx context.Context, req *matchingv1.NotifyContactRemovedRequest) (*matchingv1.NotifyContactRemovedResponse, error) {
	userA, userB, err := parseContactPair(req.GetUserA(), req.GetUserB())
	if err != nil {
		return nil, err
	}
	if s.Queue == nil || s.Queue.Store == nil {
		return nil, status.Error(codes.Unavailable, "store unavailable")
	}
	if err := s.Queue.Store.DeleteActiveContactBlock(ctx, userA, userB); err != nil {
		return nil, adminStoreErr("notify contact removed", err)
	}
	return &matchingv1.NotifyContactRemovedResponse{}, nil
}

func (s *GRPC) AdminReplaceActiveContactBlocks(ctx context.Context, req *matchingv1.AdminReplaceActiveContactBlocksRequest) (*matchingv1.AdminReplaceActiveContactBlocksResponse, error) {
	if s.Queue == nil || s.Queue.Store == nil {
		return nil, status.Error(codes.Unavailable, "store unavailable")
	}
	pairs := make([][2]uuid.UUID, 0, len(req.GetPairs()))
	for _, p := range req.GetPairs() {
		userA, userB, err := parseContactPair(p.GetUserA(), p.GetUserB())
		if err != nil {
			return nil, err
		}
		pairs = append(pairs, [2]uuid.UUID{userA, userB})
	}
	n, err := s.Queue.Store.ReplaceActiveContactBlocks(ctx, pairs)
	if err != nil {
		return nil, adminStoreErr("replace contact blocks", err)
	}
	return &matchingv1.AdminReplaceActiveContactBlocksResponse{RowsWritten: n}, nil
}

func parseContactPair(rawA, rawB string) (uuid.UUID, uuid.UUID, error) {
	userA, err := uuid.Parse(rawA)
	if err != nil {
		return uuid.Nil, uuid.Nil, status.Error(codes.InvalidArgument, "invalid user_a")
	}
	userB, err := uuid.Parse(rawB)
	if err != nil {
		return uuid.Nil, uuid.Nil, status.Error(codes.InvalidArgument, "invalid user_b")
	}
	if userA == userB {
		return uuid.Nil, uuid.Nil, status.Error(codes.InvalidArgument, "users must differ")
	}
	return userA, userB, nil
}