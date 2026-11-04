package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/parity/parity/services/matching/internal/domain"
)

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

const (
	StateWaiting   = "waiting"
	StateProposed  = "proposed"
	StateCommitted = "committed"
	StateLeft      = "left"
)

type QueueEntry struct {
	ID                    uuid.UUID
	UserID                uuid.UUID
	QueueSessionID        string
	CoarseArea            string
	WantPreset            int
	OfferPreset           int
	RelaxationEnabled     bool
	JoinedAt              time.Time
	State                 string
	PartnerUserID         *uuid.UUID
	MatchedAt             *time.Time
	ProposalID            *uuid.UUID
	DeclineCooldownUntil  *time.Time
}

type Proposal struct {
	ID             uuid.UUID
	UserA          uuid.UUID
	UserB          uuid.UUID
	QueueSessionA  string
	QueueSessionB  string
	CreatedAt      time.Time
	ExpiresAt      time.Time
	State          string
	AcceptAAt      *time.Time
	AcceptBAt      *time.Time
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

func (p *Postgres) UpsertWaiting(ctx context.Context, e QueueEntry) (uuid.UUID, error) {
	id := e.ID
	if id == uuid.Nil {
		id = uuid.New()
	}
	_, err := p.pool.Exec(ctx, `
		INSERT INTO queue_entries (
			id, user_id, queue_session_id, coarse_area, want_preset, offer_preset,
			relaxation_enabled, joined_at, state, partner_user_id, matched_at, proposal_id, decline_cooldown_until
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NULL,NULL,NULL,NULL)
		ON CONFLICT (user_id) DO UPDATE SET
			queue_session_id = EXCLUDED.queue_session_id,
			coarse_area = EXCLUDED.coarse_area,
			want_preset = EXCLUDED.want_preset,
			offer_preset = EXCLUDED.offer_preset,
			relaxation_enabled = EXCLUDED.relaxation_enabled,
			joined_at = EXCLUDED.joined_at,
			state = 'waiting',
			partner_user_id = NULL,
			matched_at = NULL,
			proposal_id = NULL
		WHERE queue_entries.decline_cooldown_until IS NULL OR queue_entries.decline_cooldown_until <= now()`,
		id, e.UserID, e.QueueSessionID, e.CoarseArea, e.WantPreset, e.OfferPreset,
		e.RelaxationEnabled, e.JoinedAt, StateWaiting,
	)
	return id, err
}

func (p *Postgres) Leave(ctx context.Context, userID uuid.UUID) error {
	tag, err := p.pool.Exec(ctx, `
		UPDATE queue_entries SET state = $2, partner_user_id = NULL, proposal_id = NULL
		WHERE user_id = $1 AND state IN ($3, $4, $5)`,
		userID, StateLeft, StateWaiting, StateProposed, StateCommitted,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		_, _ = p.pool.Exec(ctx, `DELETE FROM queue_entries WHERE user_id = $1`, userID)
	}
	return nil
}

func (p *Postgres) GetByUser(ctx context.Context, userID uuid.UUID) (QueueEntry, error) {
	return p.scanEntry(ctx, `
		SELECT id, user_id, queue_session_id, coarse_area, want_preset, offer_preset,
			relaxation_enabled, joined_at, state, partner_user_id, matched_at, proposal_id, decline_cooldown_until
		FROM queue_entries WHERE user_id = $1`, userID)
}

func (p *Postgres) scanEntry(ctx context.Context, q string, args ...any) (QueueEntry, error) {
	var e QueueEntry
	var partner *uuid.UUID
	var matched *time.Time
	var prop *uuid.UUID
	var cooldown *time.Time
	err := p.pool.QueryRow(ctx, q, args...).Scan(
		&e.ID, &e.UserID, &e.QueueSessionID, &e.CoarseArea, &e.WantPreset, &e.OfferPreset,
		&e.RelaxationEnabled, &e.JoinedAt, &e.State, &partner, &matched, &prop, &cooldown,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return QueueEntry{}, ErrNotFound
	}
	e.PartnerUserID = partner
	e.MatchedAt = matched
	e.ProposalID = prop
	e.DeclineCooldownUntil = cooldown
	return e, err
}

func (p *Postgres) SessionBlocked(ctx context.Context, queueSessionID string, otherUserID uuid.UUID) (bool, error) {
	var one int
	err := p.pool.QueryRow(ctx, `
		SELECT 1 FROM queue_session_blocks
		WHERE queue_session_id = $1 AND blocked_user_id = $2`, queueSessionID, otherUserID).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (p *Postgres) BlockSessionPair(ctx context.Context, sessionA string, userB uuid.UUID, sessionB string, userA uuid.UUID) error {
	for _, pair := range [][2]any{{sessionA, userB}, {sessionB, userA}} {
		_, err := p.pool.Exec(ctx, `
			INSERT INTO queue_session_blocks (queue_session_id, blocked_user_id)
			VALUES ($1, $2) ON CONFLICT DO NOTHING`, pair[0], pair[1])
		if err != nil {
			return err
		}
	}
	return nil
}

func (p *Postgres) TryProposeOnce(ctx context.Context, now time.Time, compatible func(a, b QueueEntry) bool) (bool, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		SELECT id, user_id, queue_session_id, coarse_area, want_preset, offer_preset,
			relaxation_enabled, joined_at, state, partner_user_id, matched_at, proposal_id, decline_cooldown_until
		FROM queue_entries
		WHERE state = $1
		  AND (decline_cooldown_until IS NULL OR decline_cooldown_until <= $2)
		ORDER BY joined_at
		FOR UPDATE SKIP LOCKED
		LIMIT 32`, StateWaiting, now)
	if err != nil {
		return false, err
	}
	defer rows.Close()

	var batch []QueueEntry
	for rows.Next() {
		e, err := scanEntryRow(rows)
		if err != nil {
			return false, err
		}
		batch = append(batch, e)
	}
	if err := rows.Err(); err != nil {
		return false, err
	}

	var pair *[2]QueueEntry
	for i := range batch {
		for j := i + 1; j < len(batch); j++ {
			a, b := batch[i], batch[j]
			if a.CoarseArea != b.CoarseArea || !compatible(a, b) {
				continue
			}
			blockedA, err := sessionBlockedTx(ctx, tx, a.QueueSessionID, b.UserID)
			if err != nil || blockedA {
				continue
			}
			blockedB, err := sessionBlockedTx(ctx, tx, b.QueueSessionID, a.UserID)
			if err != nil || blockedB {
				continue
			}
			pair = &[2]QueueEntry{a, b}
			break
		}
		if pair != nil {
			break
		}
	}
	if pair == nil {
		return false, tx.Commit(ctx)
	}
	a, b := pair[0], pair[1]
	propID := uuid.New()
	expires := now.Add(domain.AcceptWindow)
	_, err = tx.Exec(ctx, `
		INSERT INTO proposals (id, user_a, user_b, queue_session_a, queue_session_b, created_at, expires_at, state)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		propID, a.UserID, b.UserID, a.QueueSessionID, b.QueueSessionID, now, expires, domain.ProposalPending,
	)
	if err != nil {
		return false, err
	}
	for _, upd := range []struct {
		entryID, partner uuid.UUID
	}{
		{a.ID, b.UserID},
		{b.ID, a.UserID},
	} {
		tag, err := tx.Exec(ctx, `
			UPDATE queue_entries
			SET state = $2, partner_user_id = $3, proposal_id = $4, matched_at = NULL
			WHERE id = $1 AND state = $5`,
			upd.entryID, StateProposed, upd.partner, propID, StateWaiting,
		)
		if err != nil {
			return false, err
		}
		if tag.RowsAffected() != 1 {
			return false, ErrConflict
		}
	}
	return true, tx.Commit(ctx)
}

func scanEntryRow(rows pgx.Rows) (QueueEntry, error) {
	var e QueueEntry
	var partner *uuid.UUID
	var matched *time.Time
	var prop *uuid.UUID
	var cooldown *time.Time
	err := rows.Scan(
		&e.ID, &e.UserID, &e.QueueSessionID, &e.CoarseArea, &e.WantPreset, &e.OfferPreset,
		&e.RelaxationEnabled, &e.JoinedAt, &e.State, &partner, &matched, &prop, &cooldown,
	)
	e.PartnerUserID = partner
	e.MatchedAt = matched
	e.ProposalID = prop
	e.DeclineCooldownUntil = cooldown
	return e, err
}

func sessionBlockedTx(ctx context.Context, tx pgx.Tx, sessionID string, userID uuid.UUID) (bool, error) {
	var one int
	err := tx.QueryRow(ctx, `
		SELECT 1 FROM queue_session_blocks WHERE queue_session_id = $1 AND blocked_user_id = $2`,
		sessionID, userID).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (p *Postgres) GetProposal(ctx context.Context, id uuid.UUID) (Proposal, error) {
	var pr Proposal
	var acceptA, acceptB *time.Time
	err := p.pool.QueryRow(ctx, `
		SELECT id, user_a, user_b, queue_session_a, queue_session_b, created_at, expires_at, state, accept_a_at, accept_b_at
		FROM proposals WHERE id = $1`, id).Scan(
		&pr.ID, &pr.UserA, &pr.UserB, &pr.QueueSessionA, &pr.QueueSessionB,
		&pr.CreatedAt, &pr.ExpiresAt, &pr.State, &acceptA, &acceptB,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Proposal{}, ErrNotFound
	}
	pr.AcceptAAt = acceptA
	pr.AcceptBAt = acceptB
	return pr, err
}

func (p *Postgres) GetIdempotency(ctx context.Context, proposalID, userID uuid.UUID, action, key string) (string, bool, error) {
	var result string
	err := p.pool.QueryRow(ctx, `
		SELECT result_state FROM proposal_idempotency
		WHERE proposal_id = $1 AND user_id = $2 AND action = $3 AND idempotency_key = $4`,
		proposalID, userID, action, key).Scan(&result)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return result, true, err
}

func (p *Postgres) SaveIdempotency(ctx context.Context, proposalID, userID uuid.UUID, action, key, result string) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO proposal_idempotency (proposal_id, user_id, action, idempotency_key, result_state)
		VALUES ($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`,
		proposalID, userID, action, key, result)
	return err
}

func (p *Postgres) AcceptProposal(ctx context.Context, proposalID, userID uuid.UUID, now time.Time, pairAllowed func(a, b uuid.UUID) (bool, error)) (Proposal, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return Proposal{}, err
	}
	defer tx.Rollback(ctx)

	pr, err := loadProposalTx(ctx, tx, proposalID)
	if err != nil {
		return Proposal{}, err
	}
	if pr.State != domain.ProposalPending {
		return pr, tx.Commit(ctx)
	}
	if now.After(pr.ExpiresAt) {
		return Proposal{}, ErrConflict
	}
	if userID != pr.UserA && userID != pr.UserB {
		return Proposal{}, ErrNotFound
	}
	if userID == pr.UserA && pr.AcceptAAt == nil {
		pr.AcceptAAt = &now
	} else if userID == pr.UserB && pr.AcceptBAt == nil {
		pr.AcceptBAt = &now
	}
	if err := saveAcceptTx(ctx, tx, pr); err != nil {
		return Proposal{}, err
	}
	if pr.AcceptAAt == nil || pr.AcceptBAt == nil {
		return pr, tx.Commit(ctx)
	}
	allowed, err := pairAllowed(pr.UserA, pr.UserB)
	if err != nil {
		return Proposal{}, err
	}
	if !allowed {
		if err := releaseProposalTx(ctx, tx, pr, domain.ProposalDeclined, now, uuid.Nil); err != nil {
			return Proposal{}, err
		}
		pr.State = domain.ProposalDeclined
		return pr, tx.Commit(ctx)
	}
	pr.State = domain.ProposalCommitted
	if err := commitProposalTx(ctx, tx, pr, now); err != nil {
		return Proposal{}, err
	}
	return pr, tx.Commit(ctx)
}

func (p *Postgres) DeclineProposal(ctx context.Context, proposalID, decliner uuid.UUID, now time.Time) (Proposal, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return Proposal{}, err
	}
	defer tx.Rollback(ctx)

	pr, err := loadProposalTx(ctx, tx, proposalID)
	if err != nil {
		return Proposal{}, err
	}
	if pr.State != domain.ProposalPending {
		return pr, tx.Commit(ctx)
	}
	if decliner != pr.UserA && decliner != pr.UserB {
		return Proposal{}, ErrNotFound
	}
	if err := releaseProposalTx(ctx, tx, pr, domain.ProposalDeclined, now, decliner); err != nil {
		return Proposal{}, err
	}
	pr.State = domain.ProposalDeclined
	return pr, tx.Commit(ctx)
}

func (p *Postgres) ExpireDueProposals(ctx context.Context, now time.Time) (int, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id FROM proposals WHERE state = $1 AND expires_at <= $2`, domain.ProposalPending, now)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return 0, err
		}
		ids = append(ids, id)
	}
	expired := 0
	for _, id := range ids {
		tx, err := p.pool.Begin(ctx)
		if err != nil {
			return expired, err
		}
		pr, err := loadProposalTx(ctx, tx, id)
		if err != nil {
			tx.Rollback(ctx)
			continue
		}
		if pr.State != domain.ProposalPending || now.Before(pr.ExpiresAt) {
			tx.Rollback(ctx)
			continue
		}
		if err := releaseProposalTx(ctx, tx, pr, domain.ProposalExpired, now, uuid.Nil); err != nil {
			tx.Rollback(ctx)
			continue
		}
		if err := tx.Commit(ctx); err != nil {
			return expired, err
		}
		expired++
	}
	return expired, rows.Err()
}

func loadProposalTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (Proposal, error) {
	var pr Proposal
	var acceptA, acceptB *time.Time
	err := tx.QueryRow(ctx, `
		SELECT id, user_a, user_b, queue_session_a, queue_session_b, created_at, expires_at, state, accept_a_at, accept_b_at
		FROM proposals WHERE id = $1 FOR UPDATE`, id).Scan(
		&pr.ID, &pr.UserA, &pr.UserB, &pr.QueueSessionA, &pr.QueueSessionB,
		&pr.CreatedAt, &pr.ExpiresAt, &pr.State, &acceptA, &acceptB,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Proposal{}, ErrNotFound
	}
	pr.AcceptAAt = acceptA
	pr.AcceptBAt = acceptB
	return pr, err
}

func saveAcceptTx(ctx context.Context, tx pgx.Tx, pr Proposal) error {
	_, err := tx.Exec(ctx, `
		UPDATE proposals SET accept_a_at = $2, accept_b_at = $3 WHERE id = $1`,
		pr.ID, pr.AcceptAAt, pr.AcceptBAt)
	return err
}

func commitProposalTx(ctx context.Context, tx pgx.Tx, pr Proposal, now time.Time) error {
	_, err := tx.Exec(ctx, `UPDATE proposals SET state = $2 WHERE id = $1`, pr.ID, domain.ProposalCommitted)
	if err != nil {
		return err
	}
	for _, pair := range []struct{ userID, partner uuid.UUID }{
		{pr.UserA, pr.UserB},
		{pr.UserB, pr.UserA},
	} {
		_, err = tx.Exec(ctx, `
			UPDATE queue_entries
			SET state = $2, partner_user_id = $3, matched_at = $4
			WHERE user_id = $1 AND proposal_id = $5 AND state = $6`,
			pair.userID, StateCommitted, pair.partner, now, pr.ID, StateProposed,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func releaseProposalTx(ctx context.Context, tx pgx.Tx, pr Proposal, state string, now time.Time, decliner uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE proposals SET state = $2 WHERE id = $1`, pr.ID, state)
	if err != nil {
		return err
	}
	if err := blockSessionPairTx(ctx, tx, pr.QueueSessionA, pr.UserB, pr.QueueSessionB, pr.UserA); err != nil {
		return err
	}
	var cooldown *time.Time
	if decliner != uuid.Nil {
		t := now.Add(domain.DeclineCooldown)
		cooldown = &t
	}
	for _, uid := range []uuid.UUID{pr.UserA, pr.UserB} {
		var cd *time.Time
		if decliner != uuid.Nil && uid == decliner {
			cd = cooldown
		}
		_, err = tx.Exec(ctx, `
			UPDATE queue_entries
			SET state = $2, partner_user_id = NULL, proposal_id = NULL, matched_at = NULL, decline_cooldown_until = COALESCE($3, decline_cooldown_until)
			WHERE user_id = $1 AND proposal_id = $4 AND state = $5`,
			uid, StateWaiting, cd, pr.ID, StateProposed,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func blockSessionPairTx(ctx context.Context, tx pgx.Tx, sessionA string, userB uuid.UUID, sessionB string, userA uuid.UUID) error {
	for _, pair := range [][2]any{{sessionA, userB}, {sessionB, userA}} {
		_, err := tx.Exec(ctx, `
			INSERT INTO queue_session_blocks (queue_session_id, blocked_user_id)
			VALUES ($1, $2) ON CONFLICT DO NOTHING`, pair[0], pair[1])
		if err != nil {
			return err
		}
	}
	return nil
}

func (p *Postgres) CountWaiting(ctx context.Context) (int, error) {
	var n int
	err := p.pool.QueryRow(ctx, `SELECT count(*) FROM queue_entries WHERE state = $1`, StateWaiting).Scan(&n)
	return n, err
}
