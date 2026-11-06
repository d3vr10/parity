package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	eventsv1 "github.com/parity/parity/gen/go/parity/events/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (p *Postgres) RemoveContact(ctx context.Context, userID, partnerID uuid.UUID) error {
	userLow, userHigh := canonicalPair(userID, partnerID)
	if userID == partnerID {
		return ErrNotFound
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(hashtext($1::text), hashtext($2::text))`,
		userLow.String(), userHigh.String()); err != nil {
		return err
	}

	var contactID uuid.UUID
	err = tx.QueryRow(ctx, `
		SELECT id FROM contacts
		WHERE user_low = $1 AND user_high = $2 AND status = 'active'
		FOR UPDATE`, userLow, userHigh).Scan(&contactID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	now := p.now()
	tag, err := tx.Exec(ctx, `
		UPDATE contacts
		SET status = 'removed', removed_at = $2, removed_by = $3
		WHERE id = $1 AND status = 'active'`, contactID, now, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	payload, err := proto.Marshal(&eventsv1.ContactRemoved{
		UserLow:   userLow.String(),
		UserHigh:  userHigh.String(),
		RemovedBy: userID.String(),
		RemovedAt: timestamppb.New(now),
	})
	if err != nil {
		return err
	}
	if err := insertOutbox(ctx, tx, "ContactRemoved", payload, "contact_removed:"+contactID.String()); err != nil {
		return err
	}
	incContactsRemoved()
	return tx.Commit(ctx)
}

func insertOutbox(ctx context.Context, tx pgx.Tx, eventType string, payload []byte, idempotencyKey string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO outbox (id, event_type, payload, idempotency_key, created_at)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (idempotency_key) DO NOTHING`, uuid.New(), eventType, payload, idempotencyKey)
	return err
}
