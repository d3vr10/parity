package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

const (
	StateWaiting = "waiting"
	StateMatched = "matched"
	StateLeft    = "left"
)

type QueueEntry struct {
	ID                 uuid.UUID
	UserID             uuid.UUID
	QueueSessionID     string
	CoarseArea         string
	WantPreset         int
	OfferPreset        int
	RelaxationEnabled  bool
	JoinedAt           time.Time
	State              string
	PartnerUserID      *uuid.UUID
	MatchedAt          *time.Time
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
			relaxation_enabled, joined_at, state, partner_user_id, matched_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NULL,NULL)
		ON CONFLICT (user_id) DO UPDATE SET
			queue_session_id = EXCLUDED.queue_session_id,
			coarse_area = EXCLUDED.coarse_area,
			want_preset = EXCLUDED.want_preset,
			offer_preset = EXCLUDED.offer_preset,
			relaxation_enabled = EXCLUDED.relaxation_enabled,
			joined_at = EXCLUDED.joined_at,
			state = 'waiting',
			partner_user_id = NULL,
			matched_at = NULL`,
		id, e.UserID, e.QueueSessionID, e.CoarseArea, e.WantPreset, e.OfferPreset,
		e.RelaxationEnabled, e.JoinedAt, StateWaiting,
	)
	return id, err
}

func (p *Postgres) Leave(ctx context.Context, userID uuid.UUID) error {
	tag, err := p.pool.Exec(ctx, `
		UPDATE queue_entries SET state = $2 WHERE user_id = $1 AND state = $3`,
		userID, StateLeft, StateWaiting,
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
	var e QueueEntry
	var partner *uuid.UUID
	var matched *time.Time
	err := p.pool.QueryRow(ctx, `
		SELECT id, user_id, queue_session_id, coarse_area, want_preset, offer_preset,
			relaxation_enabled, joined_at, state, partner_user_id, matched_at
		FROM queue_entries WHERE user_id = $1`, userID).Scan(
		&e.ID, &e.UserID, &e.QueueSessionID, &e.CoarseArea, &e.WantPreset, &e.OfferPreset,
		&e.RelaxationEnabled, &e.JoinedAt, &e.State, &partner, &matched,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return QueueEntry{}, ErrNotFound
	}
	e.PartnerUserID = partner
	e.MatchedAt = matched
	return e, err
}

func (p *Postgres) TryMatchOnce(ctx context.Context, now time.Time, compatible func(a, b QueueEntry) bool) (bool, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		SELECT id, user_id, queue_session_id, coarse_area, want_preset, offer_preset,
			relaxation_enabled, joined_at, state, partner_user_id, matched_at
		FROM queue_entries
		WHERE state = $1
		ORDER BY joined_at
		FOR UPDATE SKIP LOCKED
		LIMIT 32`, StateWaiting)
	if err != nil {
		return false, err
	}
	defer rows.Close()

	var batch []QueueEntry
	for rows.Next() {
		var e QueueEntry
		var partner *uuid.UUID
		var matched *time.Time
		if err := rows.Scan(
			&e.ID, &e.UserID, &e.QueueSessionID, &e.CoarseArea, &e.WantPreset, &e.OfferPreset,
			&e.RelaxationEnabled, &e.JoinedAt, &e.State, &partner, &matched,
		); err != nil {
			return false, err
		}
		e.PartnerUserID = partner
		e.MatchedAt = matched
		batch = append(batch, e)
	}
	if err := rows.Err(); err != nil {
		return false, err
	}

	var pair *[2]QueueEntry
	used := make(map[uuid.UUID]struct{})
	for i := range batch {
		if _, ok := used[batch[i].ID]; ok {
			continue
		}
		for j := i + 1; j < len(batch); j++ {
			if _, ok := used[batch[j].ID]; ok {
				continue
			}
			a, b := batch[i], batch[j]
			if a.CoarseArea != b.CoarseArea || !compatible(a, b) {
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
	for _, upd := range []struct {
		id, partner uuid.UUID
	}{
		{a.ID, b.UserID},
		{b.ID, a.UserID},
	} {
		if _, err := tx.Exec(ctx, `
			UPDATE queue_entries
			SET state = $2, partner_user_id = $3, matched_at = $4
			WHERE id = $1 AND state = $5`,
			upd.id, StateMatched, upd.partner, now, StateWaiting,
		); err != nil {
			return false, err
		}
	}
	return true, tx.Commit(ctx)
}

func (p *Postgres) CountWaiting(ctx context.Context) (int, error) {
	var n int
	err := p.pool.QueryRow(ctx, `SELECT count(*) FROM queue_entries WHERE state = $1`, StateWaiting).Scan(&n)
	return n, err
}
