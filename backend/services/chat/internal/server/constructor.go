package server

import (
	"github.com/parity/parity/services/chat/internal/matching"
	"github.com/parity/parity/services/chat/internal/moderation"
	"github.com/parity/parity/services/chat/internal/profiles"
	"github.com/parity/parity/services/chat/internal/store"
)

// NewChatServer wires the chat gRPC service with default rate limiters.
func NewChatServer(pg *store.Postgres, mod *moderation.Client, prof *profiles.Client, match *matching.Client) *Server {
	return &Server{
		Store:                pg,
		Moderation:           mod,
		Profiles:             prof,
		Matching:             match,
		inviteCreateLimiter:  newRateLimiter(),
		invitePreviewLimiter: newRateLimiter(),
		inviteRedeemLimiter:  newRateLimiter(),
	}
}
