package server

import (
	"context"

	"github.com/google/uuid"
)

func (s *Server) pairAllowed(ctx context.Context, userID, partner uuid.UUID) (bool, error) {
	if s.Moderation == nil {
		return true, nil
	}
	return s.Moderation.PairAllowed(ctx, userID.String(), partner.String())
}
