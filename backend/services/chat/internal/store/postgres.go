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
	CallID    uuid.UUID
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

func canonicalPair(a, b uuid.UUID) (uuid.UUID, uuid.UUID) {
	if a.String() > b.String() {
		return b, a
	}
	return a, b
}

func (p *Postgres) EnsureThreadFromMutualLike(ctx context.Context, callID, userA, userB uuid.UUID, idempotencyKey string) (uuid.UUID, error) {
	storedA, storedB := canonicalPair(userA, userB)
	var existing uuid.UUID
	err := p.pool.QueryRow(ctx, `SELECT id FROM chat_threads WHERE call_id = $1`, callID).Scan(&existing)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, err
	}
	threadID := uuid.New()
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `
		INSERT INTO chat_threads (id, call_id, user_a, user_b, created_at)
		VALUES ($1,$2,$3,$4,now())`, threadID, callID, storedA, storedB)
	if err != nil {
		// concurrent insert for same call_id
		err2 := p.pool.QueryRow(ctx, `SELECT id FROM chat_threads WHERE call_id = $1`, callID).Scan(&existing)
		if err2 == nil {
			return existing, nil
		}
		return uuid.Nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, err
	}
	return threadID, nil
}

func (p *Postgres) ListThreads(ctx context.Context, userID uuid.UUID) ([]Thread, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, call_id, user_a, user_b, created_at FROM chat_threads
		WHERE user_a = $1 OR user_b = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Thread
	for rows.Next() {
		var t Thread
		if err := rows.Scan(&t.ID, &t.CallID, &t.UserA, &t.UserB, &t.CreatedAt); err != nil {
			return nil, err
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
		SELECT id, thread_id, sender_user_id, body, created_at FROM chat_messages
		WHERE thread_id = $1 ORDER BY created_at ASC LIMIT $2`, threadID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.ThreadID, &m.SenderUserID, &m.Body, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
