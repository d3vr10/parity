package lifecycle

import (
	"context"
	"time"

	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	"github.com/google/uuid"
	"github.com/parity/parity/services/calls/internal/domain"
	"github.com/parity/parity/services/calls/internal/metrics"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *Service) ProposeEscalation(ctx context.Context, callID, userID uuid.UUID, k callsv1.EscalationKind, level int32) (*callsv1.ProposeEscalationResponse, error) {
	if s.Store == nil {
		return nil, status.Error(codes.Unimplemented, "store unavailable")
	}
	now := s.now()
	if err := s.notifyExpiredProposals(ctx, callID, now); err != nil {
		return nil, err
	}
	id, auto, err := s.Store.ProposeEscalation(ctx, callID, userID, k, level, now)
	if err != nil {
		return nil, err
	}
	if auto {
		recordEscalation(ctx, protoKindLabel(k), "accepted", int(level))
		s.broadcastProposalResolved(ctx, callID, id, callsv1.ProposalOutcome_PROPOSAL_OUTCOME_ACCEPTED, nil)
	} else {
		recordEscalation(ctx, protoKindLabel(k), "proposed", int(level))
		s.broadcastProposalReceived(ctx, callID, userID, id, k, level)
	}
	_ = s.broadcastMediaState(ctx, callID)
	return &callsv1.ProposeEscalationResponse{ProposalId: id.String()}, nil
}

func (s *Service) RespondEscalation(ctx context.Context, callID, userID uuid.UUID, proposalID uuid.UUID, accept bool) error {
	if s.Store == nil {
		return status.Error(codes.Unimplemented, "store unavailable")
	}
	now := s.now()
	if err := s.notifyExpiredProposals(ctx, callID, now); err != nil {
		return err
	}
	res, err := s.Store.RespondEscalation(ctx, callID, userID, proposalID, accept, now)
	if err != nil {
		return err
	}
	outcome := callsv1.ProposalOutcome_PROPOSAL_OUTCOME_DECLINED
	if accept {
		outcome = callsv1.ProposalOutcome_PROPOSAL_OUTCOME_ACCEPTED
		recordEscalation(ctx, res.Kind, "accepted", res.Level)
	} else {
		recordEscalation(ctx, res.Kind, "declined", res.Level)
	}
	s.broadcastProposalResolved(ctx, callID, proposalID, outcome, res.BlockedUntil)
	return s.broadcastMediaState(ctx, callID)
}

func (s *Service) CancelEscalation(ctx context.Context, callID, userID uuid.UUID, proposalID uuid.UUID) error {
	if s.Store == nil {
		return status.Error(codes.Unimplemented, "store unavailable")
	}
	now := s.now()
	if err := s.notifyExpiredProposals(ctx, callID, now); err != nil {
		return err
	}
	row, err := s.Store.GetEscalation(ctx, proposalID)
	if err != nil {
		return err
	}
	if err := s.Store.CancelEscalation(ctx, callID, userID, proposalID, now); err != nil {
		return err
	}
	recordEscalation(ctx, row.Kind, "cancelled", row.Level)
	s.broadcastProposalResolved(ctx, callID, proposalID, callsv1.ProposalOutcome_PROPOSAL_OUTCOME_CANCELLED, nil)
	return s.broadcastMediaState(ctx, callID)
}

func (s *Service) LowerMediaLevel(ctx context.Context, callID, userID uuid.UUID, dir callsv1.LowerDirection, level int32) error {
	if s.Store == nil {
		return status.Error(codes.Unimplemented, "store unavailable")
	}
	if err := s.Store.LowerMediaLevel(ctx, callID, userID, dir, level, s.now()); err != nil {
		return err
	}
	d := "send"
	if dir == callsv1.LowerDirection_LOWER_DIRECTION_RECV {
		d = "recv"
	}
	metrics.RecordLevelLowered(ctx, d)
	return s.broadcastMediaState(ctx, callID)
}

func (s *Service) GetMediaStateProto(ctx context.Context, callID, userID uuid.UUID) (*callsv1.ServerMediaState, error) {
	if s.Store == nil {
		return nil, status.Error(codes.Unimplemented, "store unavailable")
	}
	return s.Store.GetMediaStateProto(ctx, callID, userID, s.now())
}

func (s *Service) notifyExpiredProposals(ctx context.Context, callID uuid.UUID, now time.Time) error {
	rows, err := s.Store.ExpireStaleEscalations(ctx, callID, now)
	if err != nil {
		return err
	}
	for _, row := range rows {
		recordEscalation(ctx, row.Kind, "expired", row.Level)
		s.broadcastProposalResolved(ctx, callID, row.ID, callsv1.ProposalOutcome_PROPOSAL_OUTCOME_EXPIRED, nil)
	}
	return nil
}

func (s *Service) broadcastProposalReceived(ctx context.Context, callID, proposerID, proposalID uuid.UUID, k callsv1.EscalationKind, level int32) {
	if s.Hub == nil || s.Store == nil {
		return
	}
	if _, err := s.Store.GetCall(ctx, callID); err != nil {
		return
	}
	exp := timestamppb.New(s.now().Add(domain.EscalationProposalTTL))
	body, err := proto.Marshal(&callsv1.CallControlPayload{
		Msg: &callsv1.CallControlPayload_ProposalReceived{
			ProposalReceived: &callsv1.ServerProposalReceived{
				ProposalId:     proposalID.String(),
				Kind:           k,
				Level:          level,
				ExpiresAt:      exp,
				ProposerUserId: proposerID.String(),
			},
		},
	})
	if err != nil {
		return
	}
	_ = s.broadcastRawControl(ctx, callID, body)
}

func (s *Service) broadcastProposalResolved(ctx context.Context, callID uuid.UUID, proposalID uuid.UUID, outcome callsv1.ProposalOutcome, blockedUntil *time.Time) {
	if s.Hub == nil {
		return
	}
	var bu *timestamppb.Timestamp
	if blockedUntil != nil {
		bu = timestamppb.New(*blockedUntil)
	}
	body, err := proto.Marshal(&callsv1.CallControlPayload{
		Msg: &callsv1.CallControlPayload_ProposalResolved{
			ProposalResolved: &callsv1.ServerProposalResolved{
				ProposalId:   proposalID.String(),
				Outcome:      outcome,
				BlockedUntil: bu,
			},
		},
	})
	if err != nil {
		return
	}
	_ = s.broadcastRawControl(ctx, callID, body)
}
