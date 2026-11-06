package server

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/parity/parity/services/chat/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func mapStoreErr(err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return status.Error(codes.NotFound, "not found")
	}
	return status.Error(codes.Internal, "internal")
}

func (s *Server) assertCanMessage(ctx context.Context, threadID, userID uuid.UUID) error {
	_, err := s.assertCanMessagePartner(ctx, threadID, userID)
	return err
}

func (s *Server) assertCanMessagePartner(ctx context.Context, threadID, userID uuid.UUID) (uuid.UUID, error) {
	partner, err := s.Store.ThreadPartner(ctx, threadID, userID)
	if err != nil {
		return uuid.Nil, mapStoreErr(err)
	}
	active, err := s.Store.IsActiveContactThread(ctx, threadID)
	if err != nil {
		return uuid.Nil, status.Error(codes.Internal, "internal")
	}
	if !active {
		return uuid.Nil, status.Error(codes.NotFound, "not found")
	}
	ok, err := s.pairAllowed(ctx, userID, partner)
	if err != nil {
		return uuid.Nil, status.Error(codes.Internal, "internal")
	}
	if !ok {
		return uuid.Nil, status.Error(codes.NotFound, "not found")
	}
	return partner, nil
}
