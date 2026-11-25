package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/parity/parity/pkg/matchprefs"
)

var ErrNotFound = errors.New("not found")

type Profile struct {
	UserID             uuid.UUID
	WantPreset         int
	OfferPreset        int
	CoarseArea         string
	RelaxationEnabled  bool
	Username           *string
	DisplayName        *string
	Bio                *string
	UsernameChangedAt  *time.Time
}

type Postgres struct {
	pool *pgxpool.Pool
	Now  func() time.Time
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

func (p *Postgres) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now().UTC()
}

func (p *Postgres) GetProfileRow(ctx context.Context, userID uuid.UUID) (Profile, error) {
	var prof Profile
	var username, display, bio *string
	var changedAt *time.Time
	err := p.pool.QueryRow(ctx, `
		SELECT user_id, want_preset, offer_preset, coarse_area, relaxation_enabled,
			username, display_name, bio, username_changed_at
		FROM profiles WHERE user_id = $1`, userID).Scan(
		&prof.UserID, &prof.WantPreset, &prof.OfferPreset, &prof.CoarseArea, &prof.RelaxationEnabled,
		&username, &display, &bio, &changedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Profile{}, ErrNotFound
	}
	if err != nil {
		return Profile{}, err
	}
	prof.Username = username
	prof.DisplayName = display
	prof.Bio = bio
	prof.UsernameChangedAt = changedAt
	return prof, nil
}

func (p *Postgres) GetProfile(ctx context.Context, userID uuid.UUID) (Profile, error) {
	return p.GetProfileRow(ctx, userID)
}

func (p *Postgres) UpsertProfile(ctx context.Context, prof Profile) error {
	level := matchprefs.SyncCallLevel(prof.WantPreset, prof.OfferPreset)
	prof.WantPreset = level
	prof.OfferPreset = level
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
	if err != nil {
		return err
	}
	_, _ = p.pool.Exec(ctx, `
		INSERT INTO user_preferences (user_id, needs_onboarding, updated_at)
		VALUES ($1, true, now())
		ON CONFLICT (user_id) DO NOTHING`, prof.UserID)
	return nil
}

func (p *Postgres) Pool() *pgxpool.Pool { return p.pool }

func (p *Postgres) NowTime() time.Time { return p.now() }
