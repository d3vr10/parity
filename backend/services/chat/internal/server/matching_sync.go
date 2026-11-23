package server

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
)

// ContactMatching receives contact lifecycle events for queue exclusion (optional).
type ContactMatching interface {
	NotifyActiveContact(ctx context.Context, userA, userB string) error
	NotifyContactRemoved(ctx context.Context, userA, userB string) error
}

func (s *Server) syncActiveContact(ctx context.Context, userA, userB uuid.UUID) {
	if s == nil || s.Matching == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	if err := s.Matching.NotifyActiveContact(ctx, userA.String(), userB.String()); err != nil {
		slog.Warn("matching active contact sync", "err", err)
	}
}

func (s *Server) syncContactRemoved(ctx context.Context, userA, userB uuid.UUID) {
	if s == nil || s.Matching == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	if err := s.Matching.NotifyContactRemoved(ctx, userA.String(), userB.String()); err != nil {
		slog.Warn("matching contact removed sync", "err", err)
	}
}