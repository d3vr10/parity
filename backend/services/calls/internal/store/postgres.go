package store

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	eventsv1 "github.com/parity/parity/gen/go/parity/events/v1"
	"github.com/parity/parity/services/calls/internal/domain"
	"google.golang.org/protobuf/proto"
)

var ErrNotFound = errors.New("not found")
var ErrCallFinished = errors.New("call finished for proposal")

type Call struct {
	ID               uuid.UUID
	ProposalID       *uuid.UUID
	UserA            uuid.UUID
	UserB            uuid.UUID
	RoomID           string
	State            string
	CreatedAt        time.Time
	ConnectedAt      *time.Time
	EndedAt          *time.Time
	LikeWindowEndsAt *time.Time
}

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(ctx context.Context, url string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Close() { p.pool.Close() }

func (p *Postgres) Ping(ctx context.Context) error { return p.pool.Ping(ctx) }

func (p *Postgres) Begin(ctx context.Context) (pgx.Tx, error) {
	return p.pool.Begin(ctx)
}

func canonicalPair(a, b uuid.UUID) (uuid.UUID, uuid.UUID) {
	if a.String() > b.String() {
		return b, a
	}
	return a, b
}

func idempotencyAdvisoryKey(key string) int64 {
	sum := sha256.Sum256([]byte(key))
	return int64(binary.BigEndian.Uint64(sum[:8]))
}

func (p *Postgres) callForUser(ctx context.Context, callID, caller uuid.UUID) (Call, string, error) {
	c, err := p.GetCall(ctx, callID)
	if err != nil {
		return Call{}, "", err
	}
	peer, err := p.peerID(ctx, callID, caller)
	if err != nil {
		return Call{}, "", err
	}
	_ = p.EnsureMediaState(ctx, callID, domain.MediaLevelText)
	return c, peer, nil
}

func clampMediaLevel(v int) int {
	switch {
	case v < domain.MediaLevelText:
		return domain.MediaLevelText
	case v > domain.MediaLevelFull:
		return domain.MediaLevelFull
	default:
		return v
	}
}

func (p *Postgres) StartCall(ctx context.Context, caller, partner uuid.UUID, proposalID *uuid.UUID, idempotencyKey string, startLevel int, now time.Time) (Call, string, error) {
	startLevel = clampMediaLevel(startLevel)
	if idempotencyKey != "" {
		var callID uuid.UUID
		err := p.pool.QueryRow(ctx, `SELECT call_id FROM call_idempotency WHERE idempotency_key = $1`, idempotencyKey).Scan(&callID)
		if err == nil {
			return p.callForUser(ctx, callID, caller)
		}
	}
	if proposalID != nil {
		var callID uuid.UUID
		var callState string
		err := p.pool.QueryRow(ctx, `
			SELECT id, state FROM calls
			WHERE proposal_id = $1
			ORDER BY created_at DESC
			LIMIT 1`, *proposalID).Scan(&callID, &callState)
		if err == nil {
			switch callState {
			case domain.CallPending, domain.CallActive:
				return p.callForUser(ctx, callID, caller)
			case domain.CallEnded, domain.CallClosed:
				return Call{}, "", ErrCallFinished
			}
		}
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return Call{}, "", err
		}
	}

	storedA, storedB := canonicalPair(caller, partner)
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return Call{}, "", err
	}
	defer tx.Rollback(ctx)

	if idempotencyKey != "" {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, idempotencyAdvisoryKey(idempotencyKey)); err != nil {
			return Call{}, "", err
		}
		var existing uuid.UUID
		err := tx.QueryRow(ctx, `SELECT call_id FROM call_idempotency WHERE idempotency_key = $1`, idempotencyKey).Scan(&existing)
		if err == nil {
			if err := tx.Commit(ctx); err != nil {
				return Call{}, "", err
			}
			return p.callForUser(ctx, existing, caller)
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return Call{}, "", err
		}
	}
	if proposalID != nil {
		var existing uuid.UUID
		var callState string
		err := tx.QueryRow(ctx, `
			SELECT id, state FROM calls
			WHERE proposal_id = $1
			ORDER BY created_at DESC
			LIMIT 1 FOR UPDATE`, *proposalID).Scan(&existing, &callState)
		if err == nil {
			if err := tx.Commit(ctx); err != nil {
				return Call{}, "", err
			}
			switch callState {
			case domain.CallPending, domain.CallActive:
				return p.callForUser(ctx, existing, caller)
			case domain.CallEnded, domain.CallClosed:
				return Call{}, "", ErrCallFinished
			}
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return Call{}, "", err
		}
	}

	var openID uuid.UUID
	var openState string
	err = tx.QueryRow(ctx, `
		SELECT id, state FROM calls
		WHERE user_a = $1 AND user_b = $2 AND state IN ($3, $4)
		ORDER BY created_at DESC
		LIMIT 1 FOR UPDATE`,
		storedA, storedB, domain.CallPending, domain.CallActive).Scan(&openID, &openState)
	if err == nil {
		if err := p.clearCallDecisions(ctx, openID); err != nil {
			return Call{}, "", err
		}
		if err := tx.Commit(ctx); err != nil {
			return Call{}, "", err
		}
		return p.callForUser(ctx, openID, caller)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Call{}, "", err
	}

	callID := uuid.New()
	roomID := callID.String()
	_, err = tx.Exec(ctx, `
		INSERT INTO calls (id, proposal_id, user_a, user_b, room_id, state, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		callID, proposalID, storedA, storedB, roomID, domain.CallPending, now)
	if err != nil {
		return Call{}, "", err
	}
	for _, row := range []struct {
		uid  uuid.UUID
		peer string
	}{
		{caller, caller.String()[:8]},
		{partner, partner.String()[:8]},
	} {
		_, err = tx.Exec(ctx, `INSERT INTO call_participants (call_id, user_id, peer_id) VALUES ($1,$2,$3)`, callID, row.uid, row.peer)
		if err != nil {
			return Call{}, "", err
		}
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO call_media_state (call_id, a_send, a_recv, b_send, b_recv, version)
		VALUES ($1, $2, $2, $2, $2, 0)`, callID, startLevel)
	if err != nil {
		return Call{}, "", err
	}
	if idempotencyKey != "" {
		tag, err := tx.Exec(ctx, `
			INSERT INTO call_idempotency (idempotency_key, call_id) VALUES ($1,$2)
			ON CONFLICT (idempotency_key) DO NOTHING`, idempotencyKey, callID)
		if err != nil {
			return Call{}, "", err
		}
		if tag.RowsAffected() == 0 {
			var existing uuid.UUID
			if err := tx.QueryRow(ctx, `SELECT call_id FROM call_idempotency WHERE idempotency_key = $1`, idempotencyKey).Scan(&existing); err != nil {
				return Call{}, "", err
			}
			if err := tx.Commit(ctx); err != nil {
				return Call{}, "", err
			}
			return p.callForUser(ctx, existing, caller)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return Call{}, "", err
	}
	return p.callForUser(ctx, callID, caller)
}

func (p *Postgres) peerID(ctx context.Context, callID, userID uuid.UUID) (string, error) {
	var peer string
	err := p.pool.QueryRow(ctx, `SELECT peer_id FROM call_participants WHERE call_id = $1 AND user_id = $2`, callID, userID).Scan(&peer)
	return peer, err
}

func (p *Postgres) UserIDForPeer(ctx context.Context, callID uuid.UUID, peerID string) (uuid.UUID, error) {
	var uid uuid.UUID
	err := p.pool.QueryRow(ctx, `SELECT user_id FROM call_participants WHERE call_id = $1 AND peer_id = $2`, callID, peerID).Scan(&uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotFound
	}
	return uid, err
}

func (p *Postgres) PartnerUserID(ctx context.Context, callID, userID uuid.UUID) (uuid.UUID, error) {
	c, err := p.GetCall(ctx, callID)
	if err != nil {
		return uuid.Nil, err
	}
	if userID == c.UserA {
		return c.UserB, nil
	}
	if userID == c.UserB {
		return c.UserA, nil
	}
	return uuid.Nil, ErrNotFound
}

// HasActiveCall reports whether the user is in a pending or active call.
func (p *Postgres) HasActiveCall(ctx context.Context, userID uuid.UUID) (bool, error) {
	var one int
	err := p.pool.QueryRow(ctx, `
		SELECT 1 FROM call_participants cp
		INNER JOIN calls c ON c.id = cp.call_id
		WHERE cp.user_id = $1 AND c.state IN ($2, $3) LIMIT 1`,
		userID, domain.CallPending, domain.CallActive,
	).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (p *Postgres) GetCall(ctx context.Context, id uuid.UUID) (Call, error) {
	var c Call
	var prop *uuid.UUID
	err := p.pool.QueryRow(ctx, `
		SELECT id, proposal_id, user_a, user_b, room_id, state, created_at, connected_at, ended_at, like_window_ends_at
		FROM calls WHERE id = $1`, id).Scan(
		&c.ID, &prop, &c.UserA, &c.UserB, &c.RoomID, &c.State, &c.CreatedAt, &c.ConnectedAt, &c.EndedAt, &c.LikeWindowEndsAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Call{}, ErrNotFound
	}
	c.ProposalID = prop
	return c, err
}

func (p *Postgres) ParticipantCheck(ctx context.Context, callID, userID uuid.UUID) error {
	return p.participant(ctx, callID, userID)
}

func (p *Postgres) participant(ctx context.Context, callID, userID uuid.UUID) error {
	c, err := p.GetCall(ctx, callID)
	if err != nil {
		return err
	}
	if userID != c.UserA && userID != c.UserB {
		return ErrNotFound
	}
	return nil
}

func (p *Postgres) ReportConnected(ctx context.Context, callID, userID uuid.UUID, now time.Time) (Call, error) {
	if err := p.participant(ctx, callID, userID); err != nil {
		return Call{}, err
	}
	if _, err := p.pool.Exec(ctx, `
		UPDATE call_participants SET connected_at = COALESCE(connected_at, $3)
		WHERE call_id = $1 AND user_id = $2`,
		callID, userID, now); err != nil {
		return Call{}, err
	}
	_, err := p.pool.Exec(ctx, `
		UPDATE calls SET state = $2, connected_at = COALESCE(connected_at, $3)
		WHERE id = $1 AND state IN ($4, $5)`,
		callID, domain.CallActive, now, domain.CallPending, domain.CallActive)
	if err != nil {
		return Call{}, err
	}
	return p.GetCall(ctx, callID)
}

// EndCall transitions pending|active → ended with a like window. Returns applied=false if already ended/closed.
func (p *Postgres) EndCall(ctx context.Context, callID, userID uuid.UUID, now time.Time) (Call, bool, error) {
	if err := p.participant(ctx, callID, userID); err != nil {
		return Call{}, false, err
	}
	prev, err := p.GetCall(ctx, callID)
	if err != nil {
		return Call{}, false, err
	}
	if prev.State != domain.CallPending && prev.State != domain.CallActive {
		return prev, false, nil
	}
	windowEnd := now.Add(domain.LikeWindow)
	tag, err := p.pool.Exec(ctx, `
		UPDATE calls SET state = $2, ended_at = $3, like_window_ends_at = $4
		WHERE id = $1 AND state IN ($5, $6)`,
		callID, domain.CallEnded, now, windowEnd, domain.CallPending, domain.CallActive)
	if err != nil {
		return Call{}, false, err
	}
	if tag.RowsAffected() == 0 {
		c, err := p.GetCall(ctx, callID)
		return c, false, err
	}
	c, err := p.GetCall(ctx, callID)
	return c, true, err
}

// EndCallIfActive ends the call from a system action (e.g. peer dropped) when still pending|active.
// Sets the like window like a user End.
func (p *Postgres) EndCallIfActive(ctx context.Context, callID uuid.UUID, now time.Time) (Call, bool, error) {
	prev, err := p.GetCall(ctx, callID)
	if err != nil {
		return Call{}, false, err
	}
	if prev.State != domain.CallPending && prev.State != domain.CallActive {
		return prev, false, nil
	}
	windowEnd := now.Add(domain.LikeWindow)
	tag, err := p.pool.Exec(ctx, `
		UPDATE calls SET state = $2, ended_at = $3, like_window_ends_at = $4
		WHERE id = $1 AND state IN ($5, $6)`,
		callID, domain.CallEnded, now, windowEnd, domain.CallPending, domain.CallActive)
	if err != nil {
		return Call{}, false, err
	}
	if tag.RowsAffected() == 0 {
		c, err := p.GetCall(ctx, callID)
		return c, false, err
	}
	c, err := p.GetCall(ctx, callID)
	return c, true, err
}

func (p *Postgres) SubmitDecision(ctx context.Context, callID, userID uuid.UUID, decision string, idempotencyKey string, now time.Time) (Call, bool, error) {
	if err := p.participant(ctx, callID, userID); err != nil {
		return Call{}, false, err
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return Call{}, false, err
	}
	defer tx.Rollback(ctx)

	c, err := loadCallTx(ctx, tx, callID)
	if err != nil {
		return Call{}, false, err
	}
	if c.State != domain.CallActive && c.State != domain.CallEnded {
		return c, false, tx.Commit(ctx)
	}
	if c.State == domain.CallEnded && c.LikeWindowEndsAt != nil && now.After(*c.LikeWindowEndsAt) {
		return c, false, nil
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO call_decisions (call_id, user_id, decision) VALUES ($1,$2,$3)
		ON CONFLICT (call_id, user_id) DO UPDATE SET decision = EXCLUDED.decision`,
		callID, userID, decision)
	if err != nil {
		return Call{}, false, err
	}
	decisions, err := loadDecisionsTx(ctx, tx, callID)
	if err != nil {
		return Call{}, false, err
	}
	mutual := false
	bothLike := len(decisions) == 2 &&
		decisions[c.UserA] == domain.DecisionLike &&
		decisions[c.UserB] == domain.DecisionLike
	if bothLike {
		mutual = true
		low, high := canonicalPair(c.UserA, c.UserB)
		payload, _ := proto.Marshal(&eventsv1.MutualLikeConfirmed{
			CallId:  callID.String(),
			UserLow: low.String(),
			UserHigh: high.String(),
		})
		if err := insertOutbox(ctx, tx, "MutualLikeConfirmed", payload, "mutual:"+callID.String()); err != nil {
			return Call{}, false, err
		}
		// In-call mutual like only records the match. Close after the call has already ended
		// (post-call like window), not while both people are still connected.
		if c.State == domain.CallEnded {
			if err := closeCallTx(ctx, tx, c, now); err != nil {
				return Call{}, false, err
			}
		}
	} else if decision == domain.DecisionPass {
		if c.State == domain.CallActive {
			if err := closeCallTx(ctx, tx, c, now); err != nil {
				return Call{}, false, err
			}
			endPayload, _ := proto.Marshal(&eventsv1.CallEnded{CallId: callID.String()})
			_ = insertOutbox(ctx, tx, "CallEnded", endPayload, "ended:"+callID.String())
		} else if c.State == domain.CallEnded {
			if err := closeCallTx(ctx, tx, c, now); err != nil {
				return Call{}, false, err
			}
		}
	} else if len(decisions) == 2 && c.State == domain.CallEnded {
		if err := closeCallTx(ctx, tx, c, now); err != nil {
			return Call{}, false, err
		}
	}
	c, err = loadCallTx(ctx, tx, callID)
	if err != nil {
		return Call{}, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Call{}, false, err
	}
	return c, mutual, nil
}

// CloseFromInCallPass ends an active/pending call when a participant passes (no decision window).
func (p *Postgres) CloseFromInCallPass(ctx context.Context, callID, userID uuid.UUID, now time.Time) (Call, error) {
	if err := p.participant(ctx, callID, userID); err != nil {
		return Call{}, err
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return Call{}, err
	}
	defer tx.Rollback(ctx)
	c, err := loadCallTx(ctx, tx, callID)
	if err != nil {
		return Call{}, err
	}
	if c.State != domain.CallActive && c.State != domain.CallPending {
		return c, tx.Commit(ctx)
	}
	if err := closeCallTx(ctx, tx, c, now); err != nil {
		return Call{}, err
	}
	endPayload, _ := proto.Marshal(&eventsv1.CallEnded{CallId: callID.String()})
	_ = insertOutbox(ctx, tx, "CallEnded", endPayload, "ended:"+callID.String())
	c, err = loadCallTx(ctx, tx, callID)
	if err != nil {
		return Call{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Call{}, err
	}
	return c, nil
}

func (p *Postgres) CloseResolvedCall(ctx context.Context, callID uuid.UUID, now time.Time) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	c, err := loadCallTx(ctx, tx, callID)
	if err != nil {
		return err
	}
	if c.State == domain.CallClosed {
		return tx.Commit(ctx)
	}
	if err := closeCallTx(ctx, tx, c, now); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (p *Postgres) WriteMutualLikeOutbox(ctx context.Context, callID uuid.UUID, ev *eventsv1.MutualLikeConfirmed) error {
	if ev == nil {
		return errors.New("event required")
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	payload, err := proto.Marshal(ev)
	if err != nil {
		return err
	}
	if err := insertOutbox(ctx, tx, "MutualLikeConfirmed", payload, "mutual:"+callID.String()); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (p *Postgres) CloseExpiredLikeWindows(ctx context.Context, now time.Time) (int, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id FROM calls WHERE state = $1 AND like_window_ends_at IS NOT NULL AND like_window_ends_at <= $2`,
		domain.CallEnded, now)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return n, err
		}
		tx, err := p.pool.Begin(ctx)
		if err != nil {
			return n, err
		}
		c, err := loadCallTx(ctx, tx, id)
		if err != nil {
			tx.Rollback(ctx)
			continue
		}
		if err := closeCallTx(ctx, tx, c, now); err != nil {
			tx.Rollback(ctx)
			continue
		}
		endPayload, _ := proto.Marshal(&eventsv1.CallEnded{CallId: id.String()})
		_ = insertOutbox(ctx, tx, "CallEnded", endPayload, "ended:"+id.String())
		if err := tx.Commit(ctx); err != nil {
			continue
		}
		n++
	}
	return n, rows.Err()
}

func (p *Postgres) clearCallDecisions(ctx context.Context, callID uuid.UUID) error {
	_, err := p.pool.Exec(ctx, `DELETE FROM call_decisions WHERE call_id = $1`, callID)
	return err
}

// ClearDecisionsBetweenUsers removes like/pass rows for every call between the pair.
func (p *Postgres) ClearDecisionsBetweenUsers(ctx context.Context, userA, userB uuid.UUID) error {
	storedA, storedB := canonicalPair(userA, userB)
	_, err := p.pool.Exec(ctx, `
		DELETE FROM call_decisions
		WHERE call_id IN (SELECT id FROM calls WHERE user_a = $1 AND user_b = $2)`,
		storedA, storedB)
	return err
}

func loadDecisionsTx(ctx context.Context, tx pgx.Tx, callID uuid.UUID) (map[uuid.UUID]string, error) {
	rows, err := tx.Query(ctx, `SELECT user_id, decision FROM call_decisions WHERE call_id = $1`, callID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[uuid.UUID]string)
	for rows.Next() {
		var uid uuid.UUID
		var d string
		if err := rows.Scan(&uid, &d); err != nil {
			return nil, err
		}
		out[uid] = d
	}
	return out, rows.Err()
}

func closeCallTx(ctx context.Context, tx pgx.Tx, c Call, now time.Time) error {
	_, err := tx.Exec(ctx, `UPDATE calls SET state = $2 WHERE id = $1`, c.ID, domain.CallClosed)
	return err
}

func loadCallTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (Call, error) {
	var c Call
	var prop *uuid.UUID
	err := tx.QueryRow(ctx, `
		SELECT id, proposal_id, user_a, user_b, room_id, state, created_at, connected_at, ended_at, like_window_ends_at
		FROM calls WHERE id = $1 FOR UPDATE`, id).Scan(
		&c.ID, &prop, &c.UserA, &c.UserB, &c.RoomID, &c.State, &c.CreatedAt, &c.ConnectedAt, &c.EndedAt, &c.LikeWindowEndsAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Call{}, ErrNotFound
	}
	c.ProposalID = prop
	return c, err
}

func insertOutbox(ctx context.Context, tx pgx.Tx, eventType string, payload []byte, idempotencyKey string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO outbox (id, event_type, payload, idempotency_key, created_at)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (idempotency_key) DO NOTHING`, uuid.New(), eventType, payload, idempotencyKey)
	return err
}

func (p *Postgres) SaveResumeToken(ctx context.Context, callID, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO resume_tokens (id, call_id, user_id, token_hash, expires_at)
		VALUES ($1,$2,$3,$4,$5)`, uuid.New(), callID, userID, tokenHash, expiresAt)
	return err
}

func (p *Postgres) RedeemResumeToken(ctx context.Context, tokenHash []byte, now time.Time) (uuid.UUID, uuid.UUID, string, string, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, uuid.Nil, "", "", err
	}
	defer tx.Rollback(ctx)
	var id, callID, userID uuid.UUID
	err = tx.QueryRow(ctx, `
		SELECT id, call_id, user_id FROM resume_tokens
		WHERE token_hash = $1 AND used_at IS NULL AND expires_at > $2 FOR UPDATE`,
		tokenHash, now).Scan(&id, &callID, &userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, uuid.Nil, "", "", ErrNotFound
	}
	if err != nil {
		return uuid.Nil, uuid.Nil, "", "", err
	}
	_, err = tx.Exec(ctx, `UPDATE resume_tokens SET used_at = $2 WHERE id = $1`, id, now)
	if err != nil {
		return uuid.Nil, uuid.Nil, "", "", err
	}
	c, err := loadCallTx(ctx, tx, callID)
	if err != nil {
		return uuid.Nil, uuid.Nil, "", "", err
	}
	if c.State != domain.CallPending && c.State != domain.CallActive {
		return uuid.Nil, uuid.Nil, "", "", ErrNotFound
	}
	var peer string
	err = tx.QueryRow(ctx, `SELECT peer_id FROM call_participants WHERE call_id = $1 AND user_id = $2`, callID, userID).Scan(&peer)
	if err != nil {
		return uuid.Nil, uuid.Nil, "", "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, uuid.Nil, "", "", err
	}
	return callID, userID, c.RoomID, peer, nil
}

func (p *Postgres) GetDecision(ctx context.Context, callID, userID uuid.UUID) (string, bool, error) {
	var d string
	err := p.pool.QueryRow(ctx, `SELECT decision FROM call_decisions WHERE call_id = $1 AND user_id = $2`, callID, userID).Scan(&d)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return d, true, err
}

func (p *Postgres) CountOutbox(ctx context.Context, eventType string) (int, error) {
	var n int
	err := p.pool.QueryRow(ctx, `SELECT count(*) FROM outbox WHERE event_type = $1`, eventType).Scan(&n)
	return n, err
}

type OutboxRow struct {
	ID               uuid.UUID
	EventType        string
	Payload          []byte
	IdempotencyKey   string
}

func (p *Postgres) FetchUnpublishedOutbox(ctx context.Context, limit int) ([]OutboxRow, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := p.pool.Query(ctx, `
		SELECT id, event_type, payload, idempotency_key FROM outbox
		WHERE published_at IS NULL ORDER BY created_at ASC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OutboxRow
	for rows.Next() {
		var r OutboxRow
		if err := rows.Scan(&r.ID, &r.EventType, &r.Payload, &r.IdempotencyKey); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (p *Postgres) MarkOutboxPublished(ctx context.Context, id uuid.UUID) error {
	_, err := p.pool.Exec(ctx, `UPDATE outbox SET published_at = now() WHERE id = $1`, id)
	return err
}
