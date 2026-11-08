package store

import (
	"context"
	"errors"
	"time"

	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/parity/parity/services/calls/internal/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func protoKind(k callsv1.EscalationKind) string {
	switch k {
	case callsv1.EscalationKind_ESCALATION_KIND_OFFER:
		return domain.EscalationKindOffer
	case callsv1.EscalationKind_ESCALATION_KIND_REQUEST:
		return domain.EscalationKindRequest
	case callsv1.EscalationKind_ESCALATION_KIND_BOTH:
		return domain.EscalationKindBoth
	default:
		return ""
	}
}

// ProposeEscalation creates a pending proposal or auto-accepts crossing same kind+level.
// The second return is true when the crossing path immediately accepted and applied media levels.
func (p *Postgres) ProposeEscalation(ctx context.Context, callID, userID uuid.UUID, k callsv1.EscalationKind, level int32, now time.Time) (uuid.UUID, bool, error) {
	kind := protoKind(k)
	if kind == "" || (level != int32(domain.MediaLevelVoice) && level != int32(domain.MediaLevelFull)) {
		return uuid.Nil, false, status.Error(codes.InvalidArgument, "invalid proposal")
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, false, err
	}
	defer tx.Rollback(ctx)

	if err := expireStale(ctx, tx, callID, now); err != nil {
		return uuid.Nil, false, err
	}
	c, err := loadCallTx(ctx, tx, callID)
	if err != nil {
		return uuid.Nil, false, err
	}
	if userID != c.UserA && userID != c.UserB {
		return uuid.Nil, false, status.Error(codes.PermissionDenied, "not a participant")
	}
	okCall, err := callOKForProposal(ctx, p.pool, c, now)
	if err != nil {
		return uuid.Nil, false, err
	}
	if !okCall {
		return uuid.Nil, false, status.Error(codes.FailedPrecondition, "not available")
	}
	m, err := scanMediaTx(ctx, tx, callID)
	if err != nil {
		return uuid.Nil, false, err
	}
	pending, err := pendingEscalationTx(ctx, tx, callID)
	if err != nil {
		return uuid.Nil, false, err
	}
	if pending != nil {
		if pending.ProposerID != userID && pending.Kind == kind && int32(pending.Level) == level {
			if _, err := tx.Exec(ctx, `
				UPDATE call_escalations SET state = $2, resolved_at = $3 WHERE id = $1 AND state = $4`,
				pending.ID, domain.EscalationAccepted, now, domain.EscalationPending); err != nil {
				return uuid.Nil, false, err
			}
			if err := ApplyEscalationAccept(ctx, tx, c, pending.ProposerID, kind, int(level)); err != nil {
				return uuid.Nil, false, err
			}
			if err := tx.Commit(ctx); err != nil {
				return uuid.Nil, false, err
			}
			return pending.ID, true, nil
		}
		return uuid.Nil, false, status.Error(codes.ResourceExhausted, "busy")
	}

	n, err := countProposalsTx(ctx, tx, callID, userID)
	if err != nil {
		return uuid.Nil, false, err
	}
	if n >= domain.EscalationMaxPerUser {
		return uuid.Nil, false, status.Error(codes.ResourceExhausted, "busy")
	}
	dn, err := countDeclinesAtLevel(ctx, tx, callID, userID, int(level))
	if err != nil {
		return uuid.Nil, false, err
	}
	if dn >= domain.EscalationDeclineBlockAt {
		return uuid.Nil, false, status.Error(codes.ResourceExhausted, "busy")
	}
	last, err := lastDeclineResolved(ctx, tx, callID, userID, int(level))
	if err != nil {
		return uuid.Nil, false, err
	}
	if last != nil && now.Sub(*last) < domain.EscalationDeclineCooldown {
		return uuid.Nil, false, status.Error(codes.ResourceExhausted, "busy")
	}
	if !ProposeValid(m, c, userID, kind, int(level)) {
		return uuid.Nil, false, status.Error(codes.InvalidArgument, "invalid proposal")
	}
	id := uuid.New()
	if _, err := tx.Exec(ctx, `
		INSERT INTO call_escalations (id, call_id, proposer_id, kind, level, state, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		id, callID, userID, kind, int(level), domain.EscalationPending, now); err != nil {
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" {
			return uuid.Nil, false, status.Error(codes.ResourceExhausted, "busy")
		}
		return uuid.Nil, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, false, err
	}
	return id, false, nil
}

func expireStale(ctx context.Context, tx pgx.Tx, callID uuid.UUID, now time.Time) error {
	ttl := int(domain.EscalationProposalTTL.Seconds())
	_, err := tx.Exec(ctx, `
		UPDATE call_escalations SET state = $2, resolved_at = $3
		WHERE call_id = $1 AND state = $4
		AND created_at + ($5 * interval '1 second') < $3`,
		callID, domain.EscalationExpired, now, domain.EscalationPending, ttl)
	return err
}

func scanMediaTx(ctx context.Context, tx pgx.Tx, callID uuid.UUID) (MediaState, error) {
	var m MediaState
	err := tx.QueryRow(ctx, `
		SELECT a_send, a_recv, b_send, b_recv, version FROM call_media_state WHERE call_id = $1 FOR UPDATE`,
		callID).Scan(&m.ASend, &m.ARecv, &m.BSend, &m.BRecv, &m.Version)
	return m, err
}

func pendingEscalationTx(ctx context.Context, tx pgx.Tx, callID uuid.UUID) (*EscalationRow, error) {
	var r EscalationRow
	err := tx.QueryRow(ctx, `
		SELECT id, call_id, proposer_id, kind, level, state, created_at FROM call_escalations
		WHERE call_id = $1 AND state = $2 LIMIT 1 FOR UPDATE`,
		callID, domain.EscalationPending).Scan(
		&r.ID, &r.CallID, &r.ProposerID, &r.Kind, &r.Level, &r.State, &r.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

type EscalationRow struct {
	ID         uuid.UUID
	CallID     uuid.UUID
	ProposerID uuid.UUID
	Kind       string
	Level      int
	State      string
	CreatedAt  time.Time
}

// RespondEscalationResult carries outcome metadata for metrics and WS payloads.
type RespondEscalationResult struct {
	Kind         string
	Level        int
	Accepted     bool
	BlockedUntil *time.Time
}

// GetEscalation returns one escalation row (for metrics after insert).
func (p *Postgres) GetEscalation(ctx context.Context, id uuid.UUID) (EscalationRow, error) {
	var r EscalationRow
	err := p.pool.QueryRow(ctx, `
		SELECT id, call_id, proposer_id, kind, level, state, created_at FROM call_escalations WHERE id = $1`,
		id).Scan(&r.ID, &r.CallID, &r.ProposerID, &r.Kind, &r.Level, &r.State, &r.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return EscalationRow{}, status.Error(codes.NotFound, "not found")
	}
	return r, err
}

func countProposalsTx(ctx context.Context, tx pgx.Tx, callID, userID uuid.UUID) (int, error) {
	var n int
	err := tx.QueryRow(ctx, `SELECT count(*) FROM call_escalations WHERE call_id = $1 AND proposer_id = $2`, callID, userID).Scan(&n)
	return n, err
}

func countDeclinesAtLevel(ctx context.Context, tx pgx.Tx, callID, userID uuid.UUID, level int) (int, error) {
	var n int
	err := tx.QueryRow(ctx, `
		SELECT count(*) FROM call_escalations
		WHERE call_id = $1 AND proposer_id = $2 AND level = $3 AND state = $4`,
		callID, userID, level, domain.EscalationDeclined).Scan(&n)
	return n, err
}

func lastDeclineResolved(ctx context.Context, tx pgx.Tx, callID, userID uuid.UUID, level int) (*time.Time, error) {
	var t *time.Time
	err := tx.QueryRow(ctx, `
		SELECT resolved_at FROM call_escalations
		WHERE call_id = $1 AND proposer_id = $2 AND level = $3 AND state = $4
		ORDER BY resolved_at DESC NULLS LAST LIMIT 1`,
		callID, userID, level, domain.EscalationDeclined).Scan(&t)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return t, err
}

// RespondEscalation accepts or declines a pending proposal.
// On decline, BlockedUntil is set when the proposer is in the 90s cooldown for that level.
func (p *Postgres) RespondEscalation(ctx context.Context, callID, userID uuid.UUID, proposalID uuid.UUID, accept bool, now time.Time) (RespondEscalationResult, error) {
	var out RespondEscalationResult
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return out, err
	}
	defer tx.Rollback(ctx)
	if err := expireStale(ctx, tx, callID, now); err != nil {
		return out, err
	}
	c, err := loadCallTx(ctx, tx, callID)
	if err != nil {
		return out, err
	}
	if userID != c.UserA && userID != c.UserB {
		return out, status.Error(codes.PermissionDenied, "not a participant")
	}
	var prop uuid.UUID
	var kind string
	var level int
	var st string
	err = tx.QueryRow(ctx, `
		SELECT proposer_id, kind, level, state FROM call_escalations WHERE id = $1 AND call_id = $2 FOR UPDATE`,
		proposalID, callID).Scan(&prop, &kind, &level, &st)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, status.Error(codes.NotFound, "not found")
	}
	if err != nil {
		return out, err
	}
	if st != domain.EscalationPending {
		return out, status.Error(codes.FailedPrecondition, "not pending")
	}
	if prop == userID {
		return out, status.Error(codes.InvalidArgument, "invalid")
	}
	out.Kind = kind
	out.Level = level
	out.Accepted = accept
	if accept {
		if _, err := tx.Exec(ctx, `
			UPDATE call_escalations SET state = $2, resolved_at = $3 WHERE id = $1`,
			proposalID, domain.EscalationAccepted, now); err != nil {
			return out, err
		}
		if err := ApplyEscalationAccept(ctx, tx, c, prop, kind, level); err != nil {
			return out, err
		}
		return out, tx.Commit(ctx)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE call_escalations SET state = $2, resolved_at = $3 WHERE id = $1`,
		proposalID, domain.EscalationDeclined, now); err != nil {
		return out, err
	}
	if err := tx.Commit(ctx); err != nil {
		return out, err
	}
	bu, err := p.DeclineCooldownEndsAt(ctx, callID, prop, level, now)
	if err != nil {
		return out, err
	}
	out.BlockedUntil = bu
	return out, nil
}

// CancelEscalation cancels own pending proposal.
func (p *Postgres) CancelEscalation(ctx context.Context, callID, userID uuid.UUID, proposalID uuid.UUID, now time.Time) error {
	var prop uuid.UUID
	err := p.pool.QueryRow(ctx, `
		SELECT proposer_id FROM call_escalations WHERE id = $1 AND call_id = $2 AND state = $3`,
		proposalID, callID, domain.EscalationPending).Scan(&prop)
	if errors.Is(err, pgx.ErrNoRows) {
		return status.Error(codes.NotFound, "not found")
	}
	if err != nil {
		return err
	}
	if prop != userID {
		return status.Error(codes.PermissionDenied, "forbidden")
	}
	_, err = p.pool.Exec(ctx, `
		UPDATE call_escalations SET state = $2, resolved_at = $3 WHERE id = $1`,
		proposalID, domain.EscalationCancelled, now)
	return err
}

// LowerMediaLevel lowers send or recv for user.
func (p *Postgres) LowerMediaLevel(ctx context.Context, callID, userID uuid.UUID, dir callsv1.LowerDirection, level int32, now time.Time) error {
	if level < int32(domain.MediaLevelText) || level > int32(domain.MediaLevelFull) {
		return status.Error(codes.InvalidArgument, "invalid level")
	}
	send := dir == callsv1.LowerDirection_LOWER_DIRECTION_SEND
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	c, err := loadCallTx(ctx, tx, callID)
	if err != nil {
		return err
	}
	if userID != c.UserA && userID != c.UserB {
		return status.Error(codes.PermissionDenied, "not a participant")
	}
	if err := ApplyLower(ctx, tx, c, userID, send, int(level)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return nil
}

// GetMediaStateProto returns viewer-relative ServerMediaState.
func (p *Postgres) GetMediaStateProto(ctx context.Context, callID, viewer uuid.UUID, now time.Time) (*callsv1.ServerMediaState, error) {
	c, err := p.GetCall(ctx, callID)
	if err != nil {
		return nil, err
	}
	if viewer != c.UserA && viewer != c.UserB {
		return nil, status.Error(codes.PermissionDenied, "not a participant")
	}
	m, err := p.GetMediaState(ctx, callID)
	if err != nil {
		return nil, err
	}
	st := ViewportMediaState(c, viewer, m)
	can, err := p.canProposeLevels(ctx, callID, viewer, c, m, now)
	if err != nil {
		return nil, err
	}
	st.CanPropose = can
	return st, nil
}
