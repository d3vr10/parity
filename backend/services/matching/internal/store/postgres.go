package store

import (
	"bytes"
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

	// QueuePresenceTTL is how long without a client status poll before the user is removed from matching.
	QueuePresenceTTL = 45 * time.Second
)

type QueueEntry struct {
	ID                     uuid.UUID
	UserID                 uuid.UUID
	QueueSessionID         string
	CoarseArea             string
	WantPreset             int
	OfferPreset            int
	RelaxationEnabled      bool
	PrefCatalogVersion     int32
	PrimaryIntent          string
	SecondaryIntents       []string
	Topics                 []string
	TopicsLove             []string
	TopicsInto             []string
	Languages              []string
	MatchWith              string
	Gender                 string
	PreferSoftMatch        bool
	JoinedAt               time.Time
	LastActiveAt           time.Time
	State                  string
	PartnerUserID          *uuid.UUID
	MatchedAt              *time.Time
	ProposalID             *uuid.UUID
	DeclineCooldownUntil   *time.Time
	DeclineCooldownSeconds int
	AcceptMissStreak       int
}

type Proposal struct {
	ID            uuid.UUID
	UserA         uuid.UUID
	UserB         uuid.UUID
	QueueSessionA string
	QueueSessionB string
	CreatedAt     time.Time
	ExpiresAt     time.Time
	State         string
	AcceptAAt     *time.Time
	AcceptBAt     *time.Time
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
	defaultCooldownSec := int(domain.DeclineCooldown / time.Second)
	_, err := p.pool.Exec(ctx, `
		INSERT INTO queue_entries (
			id, user_id, queue_session_id, coarse_area, want_preset, offer_preset,
			relaxation_enabled,
			pref_catalog_version, primary_intent, secondary_intents, topics, topics_love, topics_into, languages,
			match_with, gender, prefer_soft_match,
			joined_at, last_active_at, state, partner_user_id, matched_at, proposal_id,
			decline_cooldown_until, decline_cooldown_seconds
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,NULL,NULL,NULL,NULL,$21)
		ON CONFLICT (user_id) DO UPDATE SET
			queue_session_id = EXCLUDED.queue_session_id,
			coarse_area = EXCLUDED.coarse_area,
			want_preset = EXCLUDED.want_preset,
			offer_preset = EXCLUDED.offer_preset,
			relaxation_enabled = EXCLUDED.relaxation_enabled,
			pref_catalog_version = EXCLUDED.pref_catalog_version,
			primary_intent = EXCLUDED.primary_intent,
			secondary_intents = EXCLUDED.secondary_intents,
			topics = EXCLUDED.topics,
			topics_love = EXCLUDED.topics_love,
			topics_into = EXCLUDED.topics_into,
			languages = EXCLUDED.languages,
			match_with = EXCLUDED.match_with,
			gender = EXCLUDED.gender,
			prefer_soft_match = EXCLUDED.prefer_soft_match,
			joined_at = EXCLUDED.joined_at,
			last_active_at = EXCLUDED.last_active_at,
			state = 'waiting',
			partner_user_id = NULL,
			matched_at = NULL,
			proposal_id = NULL,
			decline_cooldown_until = NULL
		WHERE queue_entries.decline_cooldown_until IS NULL OR queue_entries.decline_cooldown_until <= now()`,
		id, e.UserID, e.QueueSessionID, e.CoarseArea, e.WantPreset, e.OfferPreset,
		e.RelaxationEnabled,
		e.PrefCatalogVersion, e.PrimaryIntent, e.SecondaryIntents, e.Topics, e.TopicsLove, e.TopicsInto, e.Languages,
		e.MatchWith, e.Gender, e.PreferSoftMatch,
		e.JoinedAt, e.JoinedAt, StateWaiting, defaultCooldownSec,
	)
	if err != nil {
		return id, err
	}
	return id, err
}

func (p *Postgres) TouchActive(ctx context.Context, userID uuid.UUID, now time.Time) error {
	_, err := p.pool.Exec(ctx, `
		UPDATE queue_entries SET last_active_at = $2
		WHERE user_id = $1 AND state IN ($3, $4, $5)`,
		userID, now, StateWaiting, StateProposed, StateCommitted,
	)
	return err
}

func (p *Postgres) SetWidenThisSearch(ctx context.Context, userID uuid.UUID) error {
	tag, err := p.pool.Exec(ctx, `
		UPDATE queue_entries SET prefer_soft_match = true
		WHERE user_id = $1 AND state = $2`,
		userID, StateWaiting,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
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
			relaxation_enabled, pref_catalog_version, primary_intent, secondary_intents,
			topics, topics_love, topics_into, languages, match_with, gender, prefer_soft_match,
			joined_at, last_active_at, state, partner_user_id, matched_at, proposal_id,
			decline_cooldown_until, decline_cooldown_seconds, accept_miss_streak
		FROM queue_entries WHERE user_id = $1`, userID)
}

func (p *Postgres) scanEntry(ctx context.Context, q string, args ...any) (QueueEntry, error) {
	var e QueueEntry
	var partner *uuid.UUID
	var matched *time.Time
	var prop *uuid.UUID
	var cooldown *time.Time
	var sec, topics, love, into, langs []string
	err := p.pool.QueryRow(ctx, q, args...).Scan(
		&e.ID, &e.UserID, &e.QueueSessionID, &e.CoarseArea, &e.WantPreset, &e.OfferPreset,
		&e.RelaxationEnabled, &e.PrefCatalogVersion, &e.PrimaryIntent, &sec, &topics, &love, &into, &langs,
		&e.MatchWith, &e.Gender, &e.PreferSoftMatch,
		&e.JoinedAt, &e.LastActiveAt, &e.State, &partner, &matched, &prop, &cooldown,
		&e.DeclineCooldownSeconds, &e.AcceptMissStreak,
	)
	e.SecondaryIntents = sec
	e.Topics = topics
	e.TopicsLove = love
	e.TopicsInto = into
	e.Languages = langs
	if errors.Is(err, pgx.ErrNoRows) {
		return QueueEntry{}, ErrNotFound
	}
	e.PartnerUserID = partner
	e.MatchedAt = matched
	e.ProposalID = prop
	e.DeclineCooldownUntil = cooldown
	return e, err
}

func (p *Postgres) UserInQueue(ctx context.Context, userID uuid.UUID) (bool, error) {
	var st string
	err := p.pool.QueryRow(ctx, `SELECT state FROM queue_entries WHERE user_id = $1`, userID).Scan(&st)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	switch st {
	case StateWaiting, StateProposed, StateCommitted:
		return true, nil
	default:
		return false, nil
	}
}

func orderedUserPair(a, b uuid.UUID) (low, high uuid.UUID) {
	if bytes.Compare(a[:], b[:]) < 0 {
		return a, b
	}
	return b, a
}

func upsertPairSuppressionTx(ctx context.Context, tx pgx.Tx, userA, userB uuid.UUID, now time.Time) error {
	low, high := orderedUserPair(userA, userB)
	until := now.Add(domain.PairSuppressionPeriod)
	_, err := tx.Exec(ctx, `
		INSERT INTO pair_suppressions (user_low, user_high, until_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_low, user_high) DO UPDATE SET
			until_at = GREATEST(pair_suppressions.until_at, EXCLUDED.until_at)`,
		low, high, until)
	return err
}

func pairSuppressedTx(ctx context.Context, tx pgx.Tx, userA, userB uuid.UUID, now time.Time) (bool, error) {
	low, high := orderedUserPair(userA, userB)
	var one int
	err := tx.QueryRow(ctx, `
		SELECT 1 FROM pair_suppressions
		WHERE user_low = $1 AND user_high = $2 AND until_at > $3`,
		low, high, now).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (p *Postgres) PairSuppressed(ctx context.Context, userA, userB uuid.UUID, now time.Time) (bool, error) {
	low, high := orderedUserPair(userA, userB)
	var one int
	err := p.pool.QueryRow(ctx, `
		SELECT 1 FROM pair_suppressions
		WHERE user_low = $1 AND user_high = $2 AND until_at > $3`,
		low, high, now).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// ProposeResult reports when a proposal row was created for a pair.
type ProposeResult struct {
	Created bool
	UserA   uuid.UUID
	UserB   uuid.UUID
}

// WaitingBatch returns up to limit waiting entries. When filterByLastActive is true,
// rows must have last_active_at within QueuePresenceTTL (Postgres heartbeat fallback).
func (p *Postgres) WaitingBatch(ctx context.Context, now time.Time, limit int32, filterByLastActive bool) ([]QueueEntry, error) {
	if limit <= 0 {
		limit = 64
	}
	q := `
		SELECT id, user_id, queue_session_id, coarse_area, want_preset, offer_preset,
			relaxation_enabled, pref_catalog_version, primary_intent, secondary_intents,
			topics, topics_love, topics_into, languages, match_with, gender, prefer_soft_match,
			joined_at, last_active_at, state, partner_user_id, matched_at, proposal_id,
			decline_cooldown_until, decline_cooldown_seconds, accept_miss_streak
		FROM queue_entries
		WHERE state = $1
		  AND (decline_cooldown_until IS NULL OR decline_cooldown_until <= $2)`
	args := []any{StateWaiting, now}
	if filterByLastActive {
		q += ` AND last_active_at >= $3 ORDER BY joined_at LIMIT $4`
		args = append(args, now.Add(-QueuePresenceTTL), limit)
	} else {
		q += ` ORDER BY joined_at LIMIT $3`
		args = append(args, limit)
	}
	rows, err := p.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []QueueEntry
	for rows.Next() {
		e, err := scanEntryRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func lockWaitingEntryTx(ctx context.Context, tx pgx.Tx, entryID uuid.UUID, now time.Time, filterByLastActive bool) (QueueEntry, error) {
	q := `
		SELECT id, user_id, queue_session_id, coarse_area, want_preset, offer_preset,
			relaxation_enabled, pref_catalog_version, primary_intent, secondary_intents,
			topics, topics_love, topics_into, languages, match_with, gender, prefer_soft_match,
			joined_at, last_active_at, state, partner_user_id, matched_at, proposal_id,
			decline_cooldown_until, decline_cooldown_seconds, accept_miss_streak
		FROM queue_entries
		WHERE id = $1
		  AND state = $2
		  AND (decline_cooldown_until IS NULL OR decline_cooldown_until <= $3)`
	args := []any{entryID, StateWaiting, now}
	if filterByLastActive {
		q += ` AND last_active_at >= $4 FOR UPDATE`
		args = append(args, now.Add(-QueuePresenceTTL))
	} else {
		q += ` FOR UPDATE`
	}
	rows, err := tx.Query(ctx, q, args...)
	if err != nil {
		return QueueEntry{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		return QueueEntry{}, ErrConflict
	}
	e, err := scanEntryRow(rows)
	if err != nil {
		return QueueEntry{}, err
	}
	if rows.Next() {
		return QueueEntry{}, errors.New("unexpected extra row")
	}
	return e, rows.Err()
}

func (p *Postgres) TryProposeOnce(ctx context.Context, now time.Time, filterByLastActive bool, prefetched []QueueEntry, canPair func(a, b QueueEntry) bool, pairScore func(a, b QueueEntry) float64) (ProposeResult, error) {
	batch := prefetched
	if len(batch) == 0 {
		var err error
		batch, err = p.WaitingBatch(ctx, now, 32, filterByLastActive)
		if err != nil {
			return ProposeResult{}, err
		}
	}

	var pair *[2]QueueEntry
	best := -1.0
	for i := range batch {
		for j := i + 1; j < len(batch); j++ {
			a, b := batch[i], batch[j]
			if a.CoarseArea != b.CoarseArea || !canPair(a, b) {
				continue
			}
			suppressed, err := p.PairSuppressed(ctx, a.UserID, b.UserID, now)
			if err != nil || suppressed {
				continue
			}
			blocked, err := p.ActiveContactBlocked(ctx, a.UserID, b.UserID)
			if err != nil || blocked {
				continue
			}
			s := pairScore(a, b)
			if pair == nil || s > best {
				best = s
				pair = &[2]QueueEntry{a, b}
			}
		}
	}
	if pair == nil {
		return ProposeResult{}, nil
	}

	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return ProposeResult{}, err
	}
	defer tx.Rollback(ctx)

	firstID, secondID := pair[0].ID, pair[1].ID
	if bytes.Compare(firstID[:], secondID[:]) > 0 {
		firstID, secondID = secondID, firstID
	}
	lockedA, err := lockWaitingEntryTx(ctx, tx, firstID, now, filterByLastActive)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			return ProposeResult{}, nil
		}
		return ProposeResult{}, err
	}
	lockedB, err := lockWaitingEntryTx(ctx, tx, secondID, now, filterByLastActive)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			return ProposeResult{}, nil
		}
		return ProposeResult{}, err
	}
	a, b := lockedA, lockedB
	if a.UserID != pair[0].UserID && a.UserID != pair[1].UserID {
		return ProposeResult{}, nil
	}
	if b.UserID != pair[0].UserID && b.UserID != pair[1].UserID {
		return ProposeResult{}, nil
	}
	if a.CoarseArea != b.CoarseArea || !canPair(a, b) {
		return ProposeResult{}, nil
	}
	suppressed, err := pairSuppressedTx(ctx, tx, a.UserID, b.UserID, now)
	if err != nil || suppressed {
		return ProposeResult{}, nil
	}
	blocked, err := activeContactBlockedTx(ctx, tx, a.UserID, b.UserID)
	if err != nil || blocked {
		return ProposeResult{}, nil
	}
	propID := uuid.New()
	expires := now.Add(domain.AcceptWindow)
	_, err = tx.Exec(ctx, `
		INSERT INTO proposals (id, user_a, user_b, queue_session_a, queue_session_b, created_at, expires_at, state)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		propID, a.UserID, b.UserID, a.QueueSessionID, b.QueueSessionID, now, expires, domain.ProposalPending,
	)
	if err != nil {
		return ProposeResult{}, err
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
			return ProposeResult{}, err
		}
		if tag.RowsAffected() != 1 {
			return ProposeResult{}, ErrConflict
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return ProposeResult{}, err
	}
	return ProposeResult{Created: true, UserA: a.UserID, UserB: b.UserID}, nil
}

func scanEntryRow(rows pgx.Rows) (QueueEntry, error) {
	var e QueueEntry
	var partner *uuid.UUID
	var matched *time.Time
	var prop *uuid.UUID
	var cooldown *time.Time
	var sec, topics, love, into, langs []string
	err := rows.Scan(
		&e.ID, &e.UserID, &e.QueueSessionID, &e.CoarseArea, &e.WantPreset, &e.OfferPreset,
		&e.RelaxationEnabled, &e.PrefCatalogVersion, &e.PrimaryIntent, &sec, &topics, &love, &into, &langs,
		&e.MatchWith, &e.Gender, &e.PreferSoftMatch,
		&e.JoinedAt, &e.LastActiveAt, &e.State, &partner, &matched, &prop, &cooldown,
		&e.DeclineCooldownSeconds, &e.AcceptMissStreak,
	)
	e.SecondaryIntents = sec
	e.Topics = topics
	e.TopicsLove = love
	e.TopicsInto = into
	e.Languages = langs
	e.PartnerUserID = partner
	e.MatchedAt = matched
	e.ProposalID = prop
	e.DeclineCooldownUntil = cooldown
	return e, err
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
		if err := releaseProposalNeutralTx(ctx, tx, pr, now); err != nil {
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
	if err := releaseProposalDeclineTx(ctx, tx, pr, now, decliner); err != nil {
		return Proposal{}, err
	}
	pr.State = domain.ProposalDeclined
	return pr, tx.Commit(ctx)
}

func (p *Postgres) ExpireDueProposals(ctx context.Context, now time.Time) (int, []uuid.UUID, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id FROM proposals WHERE state = $1 AND expires_at <= $2`, domain.ProposalPending, now)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return 0, nil, err
		}
		ids = append(ids, id)
	}
	expired := 0
	var notify []uuid.UUID
	for _, id := range ids {
		tx, err := p.pool.Begin(ctx)
		if err != nil {
			return expired, notify, err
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
		if err := releaseProposalExpireTx(ctx, tx, pr, now); err != nil {
			tx.Rollback(ctx)
			continue
		}
		if err := tx.Commit(ctx); err != nil {
			return expired, notify, err
		}
		notify = append(notify, pr.UserA, pr.UserB)
		expired++
	}
	return expired, notify, rows.Err()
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
			SET state = $2, partner_user_id = $3, matched_at = $4, accept_miss_streak = 0, decline_streak = 0
			WHERE user_id = $1 AND proposal_id = $5 AND state = $6`,
			pair.userID, StateCommitted, pair.partner, now, pr.ID, StateProposed,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func releaseProposalNeutralTx(ctx context.Context, tx pgx.Tx, pr Proposal, _ time.Time) error {
	_, err := tx.Exec(ctx, `UPDATE proposals SET state = $2 WHERE id = $1`, pr.ID, domain.ProposalDeclined)
	if err != nil {
		return err
	}
	for _, uid := range []uuid.UUID{pr.UserA, pr.UserB} {
		_, err = tx.Exec(ctx, `
			UPDATE queue_entries
			SET state = $2, partner_user_id = NULL, proposal_id = NULL, matched_at = NULL
			WHERE user_id = $1 AND proposal_id = $3 AND state = $4`,
			uid, StateWaiting, pr.ID, StateProposed,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func releaseProposalDeclineTx(ctx context.Context, tx pgx.Tx, pr Proposal, now time.Time, decliner uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE proposals SET state = $2 WHERE id = $1`, pr.ID, domain.ProposalDeclined)
	if err != nil {
		return err
	}
	partner := pr.UserB
	if decliner == pr.UserB {
		partner = pr.UserA
	}
	_, err = tx.Exec(ctx, `
		UPDATE queue_entries
		SET state = $2, partner_user_id = NULL, proposal_id = NULL, matched_at = NULL
		WHERE user_id = $1 AND proposal_id = $3 AND state = $4`,
		partner, StateWaiting, pr.ID, StateProposed,
	)
	if err != nil {
		return err
	}
	var (
		cooldownSec int
		streak      int
		lastAt      *time.Time
	)
	err = tx.QueryRow(ctx, `
		SELECT decline_cooldown_seconds, decline_streak, last_decline_at
		FROM queue_entries WHERE user_id = $1`, decliner,
	).Scan(&cooldownSec, &streak, &lastAt)
	if err != nil {
		return err
	}
	if cooldownSec <= 0 {
		cooldownSec = domain.DefaultDeclineCooldownSeconds
	}
	if lastAt == nil || now.Sub(*lastAt) > domain.DeclineStreakWindow {
		streak = 0
	}
	streak++
	flat := time.Duration(cooldownSec) * time.Second
	cooldownUntil := now.Add(domain.DeclineCooldownFor(streak, flat))
	_, err = tx.Exec(ctx, `
		UPDATE queue_entries
		SET state = $2, partner_user_id = NULL, proposal_id = NULL, matched_at = NULL,
		    decline_cooldown_until = $3, decline_streak = $6, last_decline_at = $7
		WHERE user_id = $1 AND proposal_id = $4 AND state = $5`,
		decliner, StateLeft, cooldownUntil, pr.ID, StateProposed, streak, now,
	)
	if err != nil {
		return err
	}
	return upsertPairSuppressionTx(ctx, tx, pr.UserA, pr.UserB, now)
}

func releaseProposalExpireTx(ctx context.Context, tx pgx.Tx, pr Proposal, now time.Time) error {
	_, err := tx.Exec(ctx, `UPDATE proposals SET state = $2 WHERE id = $1`, pr.ID, domain.ProposalExpired)
	if err != nil {
		return err
	}
	aAccepted := pr.AcceptAAt != nil
	bAccepted := pr.AcceptBAt != nil
	resumeWaiting := func(uid uuid.UUID) error {
		_, err := tx.Exec(ctx, `
			UPDATE queue_entries
			SET state = $2, partner_user_id = NULL, proposal_id = NULL, matched_at = NULL
			WHERE user_id = $1 AND proposal_id = $3 AND state = $4`,
			uid, StateWaiting, pr.ID, StateProposed,
		)
		return err
	}
	penalizeMiss := func(uid uuid.UUID) error {
		var streak int
		err := tx.QueryRow(ctx, `SELECT accept_miss_streak FROM queue_entries WHERE user_id = $1`, uid).Scan(&streak)
		if err != nil {
			return err
		}
		next := streak + 1
		until := now.Add(domain.MissPenalty(next))
		_, err = tx.Exec(ctx, `
			UPDATE queue_entries
			SET state = $2, partner_user_id = NULL, proposal_id = NULL, matched_at = NULL,
			    accept_miss_streak = $3, decline_cooldown_until = $4
			WHERE user_id = $1 AND proposal_id = $5 AND state = $6`,
			uid, StateLeft, next, until, pr.ID, StateProposed,
		)
		return err
	}
	switch {
	case !aAccepted && !bAccepted:
		if err := penalizeMiss(pr.UserA); err != nil {
			return err
		}
		if err := penalizeMiss(pr.UserB); err != nil {
			return err
		}
	case aAccepted && !bAccepted:
		if err := resumeWaiting(pr.UserA); err != nil {
			return err
		}
		if err := penalizeMiss(pr.UserB); err != nil {
			return err
		}
	case bAccepted && !aAccepted:
		if err := resumeWaiting(pr.UserB); err != nil {
			return err
		}
		if err := penalizeMiss(pr.UserA); err != nil {
			return err
		}
	default:
		if err := resumeWaiting(pr.UserA); err != nil {
			return err
		}
		if err := resumeWaiting(pr.UserB); err != nil {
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

// ListTrackableQueueUsers returns user ids in active queue lifecycle states.
func (p *Postgres) ListTrackableQueueUsers(ctx context.Context) ([]uuid.UUID, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT user_id FROM queue_entries
		WHERE state IN ($1, $2, $3)`,
		StateWaiting, StateProposed, StateCommitted,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// EvictInactive removes queue clients that stopped polling (closed tab, crashed browser).
func (p *Postgres) EvictInactive(ctx context.Context, now time.Time) (int, error) {
	cutoff := now.Add(-QueuePresenceTTL)
	rows, err := p.pool.Query(ctx, `
		SELECT user_id FROM queue_entries
		WHERE state = $1 AND last_active_at < $2`,
		StateWaiting, cutoff,
	)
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
	if err := rows.Err(); err != nil {
		return 0, err
	}
	evicted := 0
	for _, id := range ids {
		if err := p.removeAbsentClient(ctx, id, now, cutoff); err != nil {
			continue
		}
		evicted++
	}
	return evicted, nil
}

func (p *Postgres) removeAbsentClient(ctx context.Context, userID uuid.UUID, now, cutoff time.Time) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	e, err := p.scanEntryTx(ctx, tx, userID)
	if errors.Is(err, ErrNotFound) {
		return tx.Commit(ctx)
	}
	if err != nil {
		return err
	}
	if e.LastActiveAt.After(cutoff) || e.LastActiveAt.Equal(cutoff) {
		return tx.Commit(ctx)
	}

	if e.ProposalID != nil && (e.State == StateProposed || e.State == StateCommitted) {
		pr, err := loadProposalTx(ctx, tx, *e.ProposalID)
		if err == nil && pr.State == domain.ProposalPending {
			if err := releaseProposalExpireTx(ctx, tx, pr, now); err != nil {
				return err
			}
		}
		partnerID := e.PartnerUserID
		if _, err := tx.Exec(ctx, `
			UPDATE queue_entries
			SET state = $2, partner_user_id = NULL, proposal_id = NULL, matched_at = NULL
			WHERE user_id = $1 AND state IN ($3, $4)`,
			userID, StateLeft, StateWaiting, StateProposed, StateCommitted,
		); err != nil {
			return err
		}
		if partnerID != nil {
			_, _ = tx.Exec(ctx, `
				UPDATE queue_entries
				SET state = $2, partner_user_id = NULL, proposal_id = NULL, matched_at = NULL
				WHERE user_id = $1 AND state = $3 AND proposal_id = $4`,
				*partnerID, StateWaiting, StateCommitted, *e.ProposalID,
			)
		}
		return tx.Commit(ctx)
	}

	_, err = tx.Exec(ctx, `
		UPDATE queue_entries
		SET state = $2, partner_user_id = NULL, proposal_id = NULL, matched_at = NULL
		WHERE user_id = $1 AND state IN ($3, $4, $5)`,
		userID, StateLeft, StateWaiting, StateProposed, StateCommitted,
	)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (p *Postgres) scanEntryTx(ctx context.Context, tx pgx.Tx, userID uuid.UUID) (QueueEntry, error) {
	var e QueueEntry
	var partner *uuid.UUID
	var matched *time.Time
	var prop *uuid.UUID
	var cooldown *time.Time
	var sec, topics, love, into, langs []string
	err := tx.QueryRow(ctx, `
		SELECT id, user_id, queue_session_id, coarse_area, want_preset, offer_preset,
			relaxation_enabled, pref_catalog_version, primary_intent, secondary_intents,
			topics, topics_love, topics_into, languages, match_with, gender, prefer_soft_match,
			joined_at, last_active_at, state, partner_user_id, matched_at, proposal_id,
			decline_cooldown_until, decline_cooldown_seconds, accept_miss_streak
		FROM queue_entries WHERE user_id = $1 FOR UPDATE`, userID,
	).Scan(
		&e.ID, &e.UserID, &e.QueueSessionID, &e.CoarseArea, &e.WantPreset, &e.OfferPreset,
		&e.RelaxationEnabled, &e.PrefCatalogVersion, &e.PrimaryIntent, &sec, &topics, &love, &into, &langs,
		&e.MatchWith, &e.Gender, &e.PreferSoftMatch,
		&e.JoinedAt, &e.LastActiveAt, &e.State, &partner, &matched, &prop, &cooldown,
		&e.DeclineCooldownSeconds, &e.AcceptMissStreak,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return QueueEntry{}, ErrNotFound
	}
	e.SecondaryIntents = sec
	e.Topics = topics
	e.TopicsLove = love
	e.TopicsInto = into
	e.Languages = langs
	e.PartnerUserID = partner
	e.MatchedAt = matched
	e.ProposalID = prop
	e.DeclineCooldownUntil = cooldown
	return e, err
}

func (p *Postgres) ClearPenalties(ctx context.Context, userID *uuid.UUID) (int64, error) {
	if userID != nil {
		tag, err := p.pool.Exec(ctx, `
			UPDATE queue_entries
			SET decline_cooldown_until = NULL, accept_miss_streak = 0, decline_streak = 0, last_decline_at = NULL
			WHERE user_id = $1`, *userID)
		if err != nil {
			return 0, err
		}
		return tag.RowsAffected(), nil
	}
	tag, err := p.pool.Exec(ctx, `
		UPDATE queue_entries
		SET decline_cooldown_until = NULL, accept_miss_streak = 0, decline_streak = 0, last_decline_at = NULL`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (p *Postgres) ClearSuppressions(ctx context.Context) (int64, error) {
	tag, err := p.pool.Exec(ctx, `DELETE FROM pair_suppressions`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (p *Postgres) ListQueue(ctx context.Context, limit int) ([]QueueEntry, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := p.pool.Query(ctx, `
		SELECT user_id, state, coarse_area, accept_miss_streak, decline_cooldown_until, joined_at
		FROM queue_entries
		ORDER BY joined_at DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []QueueEntry
	for rows.Next() {
		var e QueueEntry
		if err := rows.Scan(&e.UserID, &e.State, &e.CoarseArea, &e.AcceptMissStreak, &e.DeclineCooldownUntil, &e.JoinedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
