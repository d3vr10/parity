package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type Profile struct {
	UserID             uuid.UUID
	WantPreset         int
	OfferPreset        int
	CoarseArea         string
	RelaxationEnabled  bool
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

func (p *Postgres) GetProfile(ctx context.Context, userID uuid.UUID) (Profile, error) {
	var prof Profile
	err := p.pool.QueryRow(ctx, `
		SELECT user_id, want_preset, offer_preset, coarse_area, relaxation_enabled
		FROM profiles WHERE user_id = $1`, userID).Scan(
		&prof.UserID, &prof.WantPreset, &prof.OfferPreset, &prof.CoarseArea, &prof.RelaxationEnabled,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Profile{}, ErrNotFound
	}
	return prof, err
}

func (p *Postgres) UpsertProfile(ctx context.Context, prof Profile) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO profiles (user_id, want_preset, offer_preset, coarse_area, relaxation_enabled, updated_at)
		VALUES ($1, $2, $3, $4, $5, now())
		ON CONFLICT (user_id) DO UPDATE SET
			want_preset = EXCLUDED.want_preset,
			offer_preset = EXCLUDED.offer_preset,
			coarse_area = EXCLUDED.coarse_area,
			relaxation_enabled = EXCLUDED.relaxation_enabled,
			updated_at = now()`,
		prof.UserID, prof.WantPreset, prof.OfferPreset, prof.CoarseArea, prof.RelaxationEnabled,
	)
	return err
}
