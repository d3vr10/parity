package proposal

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
	"github.com/parity/parity/services/matching/internal/client"
	"github.com/parity/parity/services/matching/internal/queue"
	"github.com/parity/parity/services/matching/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	Store      *store.Postgres
	Profiles   *client.Profiles
	Moderation *client.Moderation
	Now        func() time.Time
}

type Card struct {
	ProposalID             uuid.UUID
	State                  string
	PartnerUserID          uuid.UUID
	PartnerWant            profilesv1.ExpressionPreset
	PartnerOffer           profilesv1.ExpressionPreset
	CallLevel              int32
	AcceptSecondsRemaining int32
	YouAccepted            bool
	PartnerAccepted        bool
}

func (s *Service) Accept(ctx context.Context, userID, proposalID uuid.UUID, idempotencyKey string) (store.Proposal, error) {
	if idempotencyKey == "" {
		return store.Proposal{}, status.Error(codes.InvalidArgument, "idempotency_key required")
	}
	if cached, ok, err := s.Store.GetIdempotency(ctx, proposalID, userID, ActionAccept, idempotencyKey); ok {
		if err != nil {
			return store.Proposal{}, err
		}
		return s.Store.GetProposal(ctx, proposalID)
		_ = cached
	}
	now := s.now()
	pr, err := s.Store.AcceptProposal(ctx, proposalID, userID, now, func(a, b uuid.UUID) (bool, error) {
		return s.Moderation.PairAllowed(ctx, a.String(), b.String())
	})
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return store.Proposal{}, status.Error(codes.NotFound, "proposal not found")
		}
		return store.Proposal{}, err
	}
	_ = s.Store.SaveIdempotency(ctx, proposalID, userID, ActionAccept, idempotencyKey, pr.State)
	return pr, nil
}

func (s *Service) Decline(ctx context.Context, userID, proposalID uuid.UUID, idempotencyKey string) (store.Proposal, error) {
	if idempotencyKey == "" {
		return store.Proposal{}, status.Error(codes.InvalidArgument, "idempotency_key required")
	}
	if _, ok, err := s.Store.GetIdempotency(ctx, proposalID, userID, ActionDecline, idempotencyKey); ok {
		if err != nil {
			return store.Proposal{}, err
		}
		return s.Store.GetProposal(ctx, proposalID)
	}
	pr, err := s.Store.DeclineProposal(ctx, proposalID, userID, s.now())
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return store.Proposal{}, status.Error(codes.NotFound, "proposal not found")
		}
		return store.Proposal{}, err
	}
	_ = s.Store.SaveIdempotency(ctx, proposalID, userID, ActionDecline, idempotencyKey, pr.State)
	return pr, nil
}

func (s *Service) GetCard(ctx context.Context, userID uuid.UUID) (Card, error) {
	entry, err := s.Store.GetByUser(ctx, userID)
	if err != nil {
		return Card{}, status.Error(codes.NotFound, "not in queue")
	}
	if entry.ProposalID == nil {
		return Card{}, status.Error(codes.NotFound, "no active proposal")
	}
	pr, err := s.Store.GetProposal(ctx, *entry.ProposalID)
	if err != nil {
		return Card{}, err
	}
	partnerID := pr.UserB
	if userID == pr.UserB {
		partnerID = pr.UserA
	}
	remaining := int32(pr.ExpiresAt.Sub(s.now()).Seconds())
	if remaining < 0 {
		remaining = 0
	}
	youAccepted := (userID == pr.UserA && pr.AcceptAAt != nil) || (userID == pr.UserB && pr.AcceptBAt != nil)
	partnerAccepted := (userID == pr.UserA && pr.AcceptBAt != nil) || (userID == pr.UserB && pr.AcceptAAt != nil)
	callLevel := int32(queue.PartnerCallLevel(ctx, s.Store, userID, partnerID))
	return Card{
		ProposalID:             pr.ID,
		State:                  pr.State,
		PartnerUserID:          partnerID,
		PartnerWant:            profilesv1.ExpressionPreset_EXPRESSION_PRESET_UNSPECIFIED,
		PartnerOffer:           profilesv1.ExpressionPreset_EXPRESSION_PRESET_UNSPECIFIED,
		CallLevel:              callLevel,
		AcceptSecondsRemaining: remaining,
		YouAccepted:            youAccepted,
		PartnerAccepted:        partnerAccepted,
	}, nil
}

func (s *Service) ExpireDue(ctx context.Context) (int, []uuid.UUID, error) {
	return s.Store.ExpireDueProposals(ctx, s.now())
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}
