package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (p *Postgres) UpsertActiveContactBlock(ctx context.Context, userA, userB uuid.UUID) error {
	low, high := orderedUserPair(userA, userB)
	_, err := p.pool.Exec(ctx, `
		INSERT INTO active_contact_blocks (user_low, user_high, updated_at)
		VALUES ($1, $2, now())
		ON CONFLICT (user_low, user_high) DO UPDATE SET updated_at = now()`,
		low, high)
	return err
}

func (p *Postgres) DeleteActiveContactBlock(ctx context.Context, userA, userB uuid.UUID) error {
	low, high := orderedUserPair(userA, userB)
	_, err := p.pool.Exec(ctx, `DELETE FROM active_contact_blocks WHERE user_low = $1 AND user_high = $2`, low, high)
	return err
}

func (p *Postgres) ActiveContactBlocked(ctx context.Context, userA, userB uuid.UUID) (bool, error) {
	low, high := orderedUserPair(userA, userB)
	var one int
	err := p.pool.QueryRow(ctx, `
		SELECT 1 FROM active_contact_blocks WHERE user_low = $1 AND user_high = $2`,
		low, high).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func activeContactBlockedTx(ctx context.Context, tx pgx.Tx, userA, userB uuid.UUID) (bool, error) {
	low, high := orderedUserPair(userA, userB)
	var one int
	err := tx.QueryRow(ctx, `
		SELECT 1 FROM active_contact_blocks WHERE user_low = $1 AND user_high = $2`,
		low, high).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (p *Postgres) ReplaceActiveContactBlocks(ctx context.Context, pairs [][2]uuid.UUID) (int32, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM active_contact_blocks`); err != nil {
		return 0, err
	}
	n := int32(0)
	for _, pair := range pairs {
		low, high := orderedUserPair(pair[0], pair[1])
		if _, err := tx.Exec(ctx, `
			INSERT INTO active_contact_blocks (user_low, user_high, updated_at)
			VALUES ($1, $2, now())`, low, high); err != nil {
			return 0, err
		}
		n++
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return n, nil
}