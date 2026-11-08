package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	"github.com/parity/parity/services/calls/internal/domain"
)

type poolQuery interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func bothParticipantsMinConnectedAt(ctx context.Context, q poolQuery, callID uuid.UUID) (*time.Time, error) {
	rows, err := q.Query(ctx, `SELECT connected_at FROM call_participants WHERE call_id = $1`, callID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var times []time.Time
	for rows.Next() {
		var t *time.Time
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		if t != nil {
			times = append(times, *t)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(times) != 2 {
		return nil, nil
	}
	minT := times[0]
	if times[1].Before(minT) {
		minT = times[1]
	}
	return &minT, nil
}

func callOKForProposal(ctx context.Context, q poolQuery, c Call, now time.Time) (bool, error) {
	if c.State != domain.CallPending && c.State != domain.CallActive {
		return false, nil
	}
	minConn, err := bothParticipantsMinConnectedAt(ctx, q, c.ID)
	if err != nil {
		return false, err
	}
	if minConn == nil {
		return false, nil
	}
	return now.Sub(*minConn) >= domain.EscalationMinConnected, nil
}

func pendingEscalationPool(ctx context.Context, p *Postgres, callID uuid.UUID) (*EscalationRow, error) {
	var r EscalationRow
	err := p.pool.QueryRow(ctx, `
		SELECT id, call_id, proposer_id, kind, level, state, created_at FROM call_escalations
		WHERE call_id = $1 AND state = $2 LIMIT 1`,
		callID, domain.EscalationPending).Scan(
		&r.ID, &r.CallID, &r.ProposerID, &r.Kind, &r.Level, &r.State, &r.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func countProposalsPool(ctx context.Context, p *Postgres, callID, userID uuid.UUID) (int, error) {
	var n int
	err := p.pool.QueryRow(ctx, `SELECT count(*) FROM call_escalations WHERE call_id = $1 AND proposer_id = $2`, callID, userID).Scan(&n)
	return n, err
}

func countDeclinesAtLevelPool(ctx context.Context, p *Postgres, callID, userID uuid.UUID, level int) (int, error) {
	var n int
	err := p.pool.QueryRow(ctx, `
		SELECT count(*) FROM call_escalations
		WHERE call_id = $1 AND proposer_id = $2 AND level = $3 AND state = $4`,
		callID, userID, level, domain.EscalationDeclined).Scan(&n)
	return n, err
}

func lastDeclineResolvedPool(ctx context.Context, p *Postgres, callID, userID uuid.UUID, level int) (*time.Time, error) {
	var t *time.Time
	err := p.pool.QueryRow(ctx, `
		SELECT resolved_at FROM call_escalations
		WHERE call_id = $1 AND proposer_id = $2 AND level = $3 AND state = $4
		ORDER BY resolved_at DESC NULLS LAST LIMIT 1`,
		callID, userID, level, domain.EscalationDeclined).Scan(&t)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

// proposeAllowedReason mirrors ProposeEscalation eligibility for can_propose hints (best-effort).
func (p *Postgres) proposeAllowedReason(ctx context.Context, callID, userID uuid.UUID, c Call, m MediaState, k callsv1.EscalationKind, level int32, now time.Time) (bool, string, error) {
	kind := protoKind(k)
	if kind == "" || (level != int32(domain.MediaLevelVoice) && level != int32(domain.MediaLevelFull)) {
		return false, "invalid", nil
	}
	if userID != c.UserA && userID != c.UserB {
		return false, "not_participant", nil
	}
	ok, err := callOKForProposal(ctx, p.pool, c, now)
	if err != nil {
		return false, "", err
	}
	if !ok {
		return false, "not_available", nil
	}
	pending, err := pendingEscalationPool(ctx, p, callID)
	if err != nil {
		return false, "", err
	}
	if pending != nil {
		return false, "busy", nil
	}
	n, err := countProposalsPool(ctx, p, callID, userID)
	if err != nil {
		return false, "", err
	}
	if n >= domain.EscalationMaxPerUser {
		return false, "cap_reached", nil
	}
	dn, err := countDeclinesAtLevelPool(ctx, p, callID, userID, int(level))
	if err != nil {
		return false, "", err
	}
	if dn >= domain.EscalationDeclineBlockAt {
		return false, "blocked", nil
	}
	last, err := lastDeclineResolvedPool(ctx, p, callID, userID, int(level))
	if err != nil {
		return false, "", err
	}
	if last != nil && now.Sub(*last) < domain.EscalationDeclineCooldown {
		return false, "cooldown", nil
	}
	if !ProposeValid(m, c, userID, kind, int(level)) {
		return false, "invalid_level", nil
	}
	return true, "", nil
}

func (p *Postgres) proposeMaxAllowed(ctx context.Context, callID, viewer uuid.UUID, c Call, m MediaState, lv int32, now time.Time) (bool, string, error) {
	var lastReason string
	for _, k := range []callsv1.EscalationKind{
		callsv1.EscalationKind_ESCALATION_KIND_OFFER,
		callsv1.EscalationKind_ESCALATION_KIND_REQUEST,
		callsv1.EscalationKind_ESCALATION_KIND_BOTH,
	} {
		a, r, err := p.proposeAllowedReason(ctx, callID, viewer, c, m, k, lv, now)
		if err != nil {
			return false, "", err
		}
		if a {
			return true, "", nil
		}
		if r != "invalid" && r != "invalid_level" {
			lastReason = r
		}
	}
	if lastReason != "" {
		return false, lastReason, nil
	}
	return false, "invalid_level", nil
}

func (p *Postgres) canProposeLevels(ctx context.Context, callID, viewer uuid.UUID, c Call, m MediaState, now time.Time) (map[int32]*callsv1.ProposeAllowance, error) {
	out := make(map[int32]*callsv1.ProposeAllowance)
	for _, lv := range []int32{int32(domain.MediaLevelVoice), int32(domain.MediaLevelFull)} {
		allowed, reason, err := p.proposeMaxAllowed(ctx, callID, viewer, c, m, lv, now)
		if err != nil {
			return nil, err
		}
		out[lv] = &callsv1.ProposeAllowance{Allowed: allowed, ReasonCode: reason}
	}
	return out, nil
}

// DeclineCooldownEndsAt returns when the proposer's cooldown for this level ends, if active.
func (p *Postgres) DeclineCooldownEndsAt(ctx context.Context, callID, proposer uuid.UUID, level int, now time.Time) (*time.Time, error) {
	last, err := lastDeclineResolvedPool(ctx, p, callID, proposer, level)
	if err != nil || last == nil {
		return nil, err
	}
	until := last.Add(domain.EscalationDeclineCooldown)
	if !until.After(now) {
		return nil, nil
	}
	return &until, nil
}
