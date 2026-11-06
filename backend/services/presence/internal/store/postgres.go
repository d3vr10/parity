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

type Settings struct {
	ShowOnline   bool
	ShowLastSeen bool
	ShareTyping  bool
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

func (p *Postgres) GetSettings(ctx context.Context, userID uuid.UUID) (Settings, error) {
	var s Settings
	err := p.pool.QueryRow(ctx, `
		SELECT show_online, show_last_seen, share_typing
		FROM presence_settings WHERE user_id = $1`, userID).Scan(&s.ShowOnline, &s.ShowLastSeen, &s.ShareTyping)
	if errors.Is(err, pgx.ErrNoRows) {
		return Settings{}, nil
	}
	return s, err
}

func (p *Postgres) UpsertSettings(ctx context.Context, userID uuid.UUID, s Settings) (Settings, error) {
	err := p.pool.QueryRow(ctx, `
		INSERT INTO presence_settings (user_id, show_online, show_last_seen, share_typing)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (user_id) DO UPDATE SET
			show_online = EXCLUDED.show_online,
			show_last_seen = EXCLUDED.show_last_seen,
			share_typing = EXCLUDED.share_typing
		RETURNING show_online, show_last_seen, share_typing`,
		userID, s.ShowOnline, s.ShowLastSeen, s.ShareTyping,
	).Scan(&s.ShowOnline, &s.ShowLastSeen, &s.ShareTyping)
	return s, err
}

func (p *Postgres) GetSettingsBatch(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]Settings, error) {
	out := make(map[uuid.UUID]Settings, len(userIDs))
	for _, id := range userIDs {
		out[id] = Settings{}
	}
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := p.pool.Query(ctx, `
		SELECT user_id, show_online, show_last_seen, share_typing
		FROM presence_settings WHERE user_id = ANY($1)`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var s Settings
		if err := rows.Scan(&id, &s.ShowOnline, &s.ShowLastSeen, &s.ShareTyping); err != nil {
			return nil, err
		}
		out[id] = s
	}
	return out, rows.Err()
}

func (p *Postgres) TouchLastSeen(ctx context.Context, userID uuid.UUID, at time.Time) error {
	hour := at.UTC().Truncate(time.Hour)
	_, err := p.pool.Exec(ctx, `
		INSERT INTO presence_last_seen (user_id, seen_at_hour)
		VALUES ($1,$2)
		ON CONFLICT (user_id) DO UPDATE SET seen_at_hour = EXCLUDED.seen_at_hour`,
		userID, hour)
	return err
}

func (p *Postgres) GetLastSeenBatch(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]time.Time, error) {
	out := make(map[uuid.UUID]time.Time, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := p.pool.Query(ctx, `
		SELECT user_id, seen_at_hour FROM presence_last_seen WHERE user_id = ANY($1)`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var t time.Time
		if err := rows.Scan(&id, &t); err != nil {
			return nil, err
		}
		out[id] = t
	}
	return out, rows.Err()
}

func (p *Postgres) DeleteAccountData(ctx context.Context, userID uuid.UUID) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM presence_settings WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM presence_last_seen WHERE user_id = $1`, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
