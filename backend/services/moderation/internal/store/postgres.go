package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	eventsv1 "github.com/parity/parity/gen/go/parity/events/v1"
	"github.com/parity/parity/services/moderation/internal/safety"
	"google.golang.org/protobuf/proto"
)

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

func (p *Postgres) PairAllowed(ctx context.Context, userA, userB uuid.UUID, now time.Time) (bool, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	if err := p.expireCooldowns(ctx, tx, now); err != nil {
		return false, err
	}

	var blocked bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM blocks
			WHERE (blocker_id = $1 AND blocked_id = $2)
			   OR (blocker_id = $2 AND blocked_id = $1)
		)`, userA, userB).Scan(&blocked)
	if err != nil {
		return false, err
	}
	if blocked {
		return false, tx.Commit(ctx)
	}

	okA, err := p.userEligible(ctx, tx, userA, now)
	if err != nil {
		return false, err
	}
	okB, err := p.userEligible(ctx, tx, userB, now)
	if err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return okA && okB, nil
}

func (p *Postgres) expireCooldowns(ctx context.Context, tx pgx.Tx, now time.Time) error {
	_, err := tx.Exec(ctx, `
		UPDATE user_safety SET state = 'clear', cooldown_until = NULL, updated_at = $1
		WHERE state = 'cooldown' AND cooldown_until IS NOT NULL AND cooldown_until <= $1`, now)
	return err
}

func (p *Postgres) userEligible(ctx context.Context, tx pgx.Tx, userID uuid.UUID, now time.Time) (bool, error) {
	var state string
	var until *time.Time
	err := tx.QueryRow(ctx, `
		SELECT state, cooldown_until FROM user_safety WHERE user_id = $1`, userID).Scan(&state, &until)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return safety.MatchEligible(state, until, now), nil
}

func (p *Postgres) CreateBlock(ctx context.Context, blocker, blocked uuid.UUID) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO blocks (blocker_id, blocked_id) VALUES ($1, $2)
		ON CONFLICT DO NOTHING`, blocker, blocked)
	if err != nil {
		return err
	}
	payload, err := proto.Marshal(&eventsv1.BlockCreated{BlockerId: blocker.String(), BlockedId: blocked.String()})
	if err != nil {
		return err
	}
	key := fmt.Sprintf("block:%s:%s", blocker, blocked)
	if err := insertOutbox(ctx, tx, "BlockCreated", payload, key); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (p *Postgres) InsertReport(ctx context.Context, reporter, reported uuid.UUID, category string, at time.Time) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO reports (id, reporter_id, reported_id, category, created_at)
		VALUES ($1, $2, $3, $4, $5)`, uuid.New(), reporter, reported, category, at)
	return err
}

func (p *Postgres) GetSafety(ctx context.Context, userID uuid.UUID) (SafetyRecord, error) {
	var rec SafetyRecord
	var until *time.Time
	err := p.pool.QueryRow(ctx, `
		SELECT state, cooldown_until FROM user_safety WHERE user_id = $1`, userID).Scan(&rec.State, &until)
	if errors.Is(err, pgx.ErrNoRows) {
		return SafetyRecord{State: safety.StateClear}, nil
	}
	rec.CooldownUntil = until
	return rec, err
}

func (p *Postgres) SetSafety(ctx context.Context, userID uuid.UUID, state string, cooldownUntil *time.Time, at time.Time) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO user_safety (user_id, state, cooldown_until, updated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) DO UPDATE SET state = EXCLUDED.state, cooldown_until = EXCLUDED.cooldown_until, updated_at = EXCLUDED.updated_at`,
		userID, state, cooldownUntil, at)
	return err
}

func (p *Postgres) EnqueueUserExcluded(ctx context.Context, userID uuid.UUID, at time.Time) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	payload, err := proto.Marshal(&eventsv1.UserExcluded{UserId: userID.String()})
	if err != nil {
		return err
	}
	if err := insertOutbox(ctx, tx, "UserExcluded", payload, "exclude:"+userID.String()); err != nil {
		return err
	}
	action, err := proto.Marshal(&eventsv1.ModerationActionRequired{UserId: userID.String(), Reason: "safety state excluded"})
	if err != nil {
		return err
	}
	if err := insertOutbox(ctx, tx, "ModerationActionRequired", action, "mod-action:"+userID.String()+":"+at.Format(time.RFC3339Nano)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func insertOutbox(ctx context.Context, tx pgx.Tx, eventType string, payload []byte, idempotencyKey string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO outbox (id, event_type, payload, idempotency_key, created_at)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (idempotency_key) DO NOTHING`, uuid.New(), eventType, payload, idempotencyKey)
	return err
}
