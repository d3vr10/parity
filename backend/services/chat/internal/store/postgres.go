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

type Thread struct {
	ID        uuid.UUID
	CallID    *uuid.UUID
	ContactID uuid.UUID
	UserA     uuid.UUID
	UserB     uuid.UUID
	CreatedAt time.Time
}

type Message struct {
	ID           uuid.UUID
	ThreadID     uuid.UUID
	SenderUserID uuid.UUID
	Body         string
	CreatedAt    time.Time
	DeliveredAt  *time.Time
	ReadAt       *time.Time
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

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func canonicalPair(a, b uuid.UUID) (uuid.UUID, uuid.UUID) {
	if a.String() > b.String() {
		return b, a
	}
	return a, b
}

func (p *Postgres) EnsureThreadFromMutualLike(ctx context.Context, callID, userA, userB uuid.UUID, idempotencyKey, sourceLow, sourceHigh string) (uuid.UUID, error) {
	storedA, storedB := canonicalPair(userA, userB)
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback(ctx)

	threadID, err := p.ensureThreadFromMutualLikeTx(ctx, tx, callID, storedA, storedB, sourceLow, sourceHigh)
	if err != nil {
		return uuid.Nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, err
	}
	return threadID, nil
}

func (p *Postgres) ensureThreadFromMutualLikeTx(ctx context.Context, tx pgx.Tx, callID, userLow, userHigh uuid.UUID, sourceLow, sourceHigh string) (uuid.UUID, error) {
	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(hashtext($1::text), hashtext($2::text))`,
		userLow.String(), userHigh.String()); err != nil {
		return uuid.Nil, err
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO processed_events (call_id, processed_at) VALUES ($1, $2)
		ON CONFLICT (call_id) DO NOTHING`, callID, p.now())
	if err != nil {
		return uuid.Nil, err
	}
	eventAlreadySeen := tag.RowsAffected() == 0

	if eventAlreadySeen {
		var threadID uuid.UUID
		err = tx.QueryRow(ctx, `SELECT id FROM chat_threads WHERE call_id = $1`, callID).Scan(&threadID)
		if err == nil {
			incDuplicateEventIgnored()
			return threadID, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, err
		}
	}

	contactID, createdContact, err := p.getOrCreateActiveContactTx(ctx, tx, userLow, userHigh, sourceLow, sourceHigh)
	if err != nil {
		return uuid.Nil, err
	}
	if createdContact {
		incContactsCreated()
	}

	var threadID uuid.UUID
	err = tx.QueryRow(ctx, `SELECT id FROM chat_threads WHERE contact_id = $1`, contactID).Scan(&threadID)
	if err == nil {
		if eventAlreadySeen || !createdContact {
			incDuplicateEventIgnored()
		}
		return threadID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, err
	}

	threadID = uuid.New()
	_, err = tx.Exec(ctx, `
		INSERT INTO chat_threads (id, call_id, user_a, user_b, contact_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (contact_id) WHERE (contact_id IS NOT NULL) DO NOTHING`,
		threadID, callID, userLow, userHigh, contactID, p.now())
	if err != nil {
		return uuid.Nil, err
	}
	err = tx.QueryRow(ctx, `SELECT id FROM chat_threads WHERE contact_id = $1`, contactID).Scan(&threadID)
	if err != nil {
		return uuid.Nil, err
	}
	return threadID, nil
}

func (p *Postgres) getOrCreateActiveContactTx(ctx context.Context, tx pgx.Tx, userLow, userHigh uuid.UUID, sourceLow, sourceHigh string) (uuid.UUID, bool, error) {
	var contactID uuid.UUID
	err := tx.QueryRow(ctx, `
		SELECT id FROM contacts
		WHERE user_low = $1 AND user_high = $2 AND status = 'active'`, userLow, userHigh).Scan(&contactID)
	if err == nil {
		return contactID, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, false, err
	}
	contactID = uuid.New()
	_, err = tx.Exec(ctx, `
		INSERT INTO contacts (id, user_low, user_high, status, source, source_low, source_high, created_at)
		VALUES ($1, $2, $3, 'active', 'mutual_like', $4, $5, $6)`,
		contactID, userLow, userHigh, nullIfEmpty(sourceLow), nullIfEmpty(sourceHigh), p.now())
	if err != nil {
		return uuid.Nil, false, err
	}
	return contactID, true, nil
}

func (p *Postgres) ListThreads(ctx context.Context, userID uuid.UUID) ([]Thread, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, call_id, contact_id, user_a, user_b, created_at FROM chat_threads
		WHERE user_a = $1 OR user_b = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Thread
	for rows.Next() {
		var t Thread
		var contactID *uuid.UUID
		var callID *uuid.UUID
		if err := rows.Scan(&t.ID, &callID, &contactID, &t.UserA, &t.UserB, &t.CreatedAt); err != nil {
			return nil, err
		}
		t.CallID = callID
		if contactID != nil {
			t.ContactID = *contactID
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (p *Postgres) participant(ctx context.Context, threadID, userID uuid.UUID) error {
	var ok bool
	err := p.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM chat_threads WHERE id = $1 AND (user_a = $2 OR user_b = $2)
		)`, threadID, userID).Scan(&ok)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}

func (p *Postgres) ThreadPartner(ctx context.Context, threadID, userID uuid.UUID) (uuid.UUID, error) {
	var a, b uuid.UUID
	err := p.pool.QueryRow(ctx, `SELECT user_a, user_b FROM chat_threads WHERE id = $1`, threadID).Scan(&a, &b)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotFound
	}
	if err != nil {
		return uuid.Nil, err
	}
	if a == userID {
		return b, nil
	}
	if b == userID {
		return a, nil
	}
	return uuid.Nil, ErrNotFound
}

func (p *Postgres) SendMessage(ctx context.Context, threadID, sender uuid.UUID, body, idempotencyKey string) (uuid.UUID, error) {
	if err := p.participant(ctx, threadID, sender); err != nil {
		return uuid.Nil, err
	}
	if idempotencyKey != "" {
		var mid uuid.UUID
		err := p.pool.QueryRow(ctx, `SELECT id FROM chat_messages WHERE idempotency_key = $1`, idempotencyKey).Scan(&mid)
		if err == nil {
			return mid, nil
		}
	}
	msgID := uuid.New()
	var idem *string
	if idempotencyKey != "" {
		idem = &idempotencyKey
	}
	_, err := p.pool.Exec(ctx, `
		INSERT INTO chat_messages (id, thread_id, sender_user_id, body, idempotency_key, created_at)
		VALUES ($1,$2,$3,$4,$5,now())`, msgID, threadID, sender, body, idem)
	if err != nil {
		if idempotencyKey != "" {
			err2 := p.pool.QueryRow(ctx, `SELECT id FROM chat_messages WHERE idempotency_key = $1`, idempotencyKey).Scan(&msgID)
			if err2 == nil {
				return msgID, nil
			}
		}
		return uuid.Nil, err
	}
	return msgID, nil
}

func (p *Postgres) ListMessages(ctx context.Context, threadID, userID uuid.UUID, limit int) ([]Message, error) {
	if err := p.participant(ctx, threadID, userID); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := p.pool.Query(ctx, `
		SELECT id, thread_id, sender_user_id, body, created_at, delivered_at, read_at FROM chat_messages
	 WHERE thread_id = $1 ORDER BY created_at ASC LIMIT $2`, threadID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.ThreadID, &m.SenderUserID, &m.Body, &m.CreatedAt, &m.DeliveredAt, &m.ReadAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

type ReceiptAck struct {
	DeliveredIDs []uuid.UUID
	ReadIDs      []uuid.UUID
}

func (p *Postgres) AckReceipts(ctx context.Context, threadID, userID uuid.UUID, delivered, read bool) (ReceiptAck, error) {
	var out ReceiptAck
	if err := p.participant(ctx, threadID, userID); err != nil {
		return out, err
	}
	if !delivered && !read {
		return out, nil
	}
	now := p.now()
	if delivered || read {
		rows, err := p.pool.Query(ctx, `
			UPDATE chat_messages
			SET delivered_at = COALESCE(delivered_at, $3)
			WHERE thread_id = $1 AND sender_user_id <> $2 AND delivered_at IS NULL
			RETURNING id`, threadID, userID, now)
		if err != nil {
			return out, err
		}
		out.DeliveredIDs, err = scanIDs(rows)
		if err != nil {
			return out, err
		}
	}
	if read {
		rows, err := p.pool.Query(ctx, `
			UPDATE chat_messages
			SET read_at = COALESCE(read_at, $3),
			    delivered_at = COALESCE(delivered_at, $3)
			WHERE thread_id = $1 AND sender_user_id <> $2 AND read_at IS NULL
			RETURNING id`, threadID, userID, now)
		if err != nil {
			return out, err
		}
		out.ReadIDs, err = scanIDs(rows)
		if err != nil {
			return out, err
		}
	}
	return out, nil
}

func scanIDs(rows pgx.Rows) ([]uuid.UUID, error) {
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

func (p *Postgres) AreContacts(ctx context.Context, userA, userB uuid.UUID) (bool, error) {
	a, b := canonicalPair(userA, userB)
	var ok bool
	err := p.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM contacts WHERE user_low = $1 AND user_high = $2 AND status = 'active'
		)`, a, b).Scan(&ok)
	return ok, err
}

// Pool exposes the underlying pool for integration tests.
func (p *Postgres) Pool() *pgxpool.Pool { return p.pool }
