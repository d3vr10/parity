package store

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type ConversationState struct {
	Pinned    bool
	Muted     bool
	Archived  bool
	Hidden    bool
	ClearedAt *time.Time
}

type ContactEntry struct {
	ContactID uuid.UUID
	PartnerID uuid.UUID
	ThreadID  uuid.UUID
	CreatedAt time.Time
}

type ThreadView struct {
	Thread
	PartnerID uuid.UUID
	State     ConversationState
}

type StatePatch struct {
	Pinned       *bool
	Muted        *bool
	Archived     *bool
	Hidden       *bool
	ClearHistory bool
}

func (p *Postgres) IsActiveContactThread(ctx context.Context, threadID uuid.UUID) (bool, error) {
	var ok bool
	err := p.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM chat_threads t
			JOIN contacts c ON c.id = t.contact_id AND c.status = 'active'
			WHERE t.id = $1
		)`, threadID).Scan(&ok)
	return ok, err
}

func (p *Postgres) ListContacts(ctx context.Context, userID uuid.UUID) ([]ContactEntry, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT c.id, t.id, t.user_a, t.user_b, c.created_at
		FROM contacts c
		JOIN chat_threads t ON t.contact_id = c.id
		WHERE c.status = 'active' AND (t.user_a = $1 OR t.user_b = $1)
		ORDER BY c.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ContactEntry
	for rows.Next() {
		var e ContactEntry
		var a, b uuid.UUID
		if err := rows.Scan(&e.ContactID, &e.ThreadID, &a, &b, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.PartnerID = b
		if b == userID {
			e.PartnerID = a
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (p *Postgres) ListThreadsForUser(ctx context.Context, userID uuid.UUID) ([]ThreadView, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT t.id, t.call_id, t.contact_id, t.user_a, t.user_b, t.created_at,
			COALESCE(s.pinned, false), COALESCE(s.muted, false), COALESCE(s.archived, false),
			COALESCE(s.hidden, false), s.cleared_at
		FROM chat_threads t
		JOIN contacts c ON c.id = t.contact_id AND c.status = 'active'
		LEFT JOIN conversation_user_state s ON s.thread_id = t.id AND s.user_id = $1
		WHERE (t.user_a = $1 OR t.user_b = $1)
		  AND NOT COALESCE(s.hidden, false)
		ORDER BY COALESCE(s.pinned, false) DESC,
		         s.pinned_at ASC NULLS LAST,
		         t.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ThreadView
	for rows.Next() {
		var v ThreadView
		var contactID *uuid.UUID
		var callID *uuid.UUID
		var clearedAt *time.Time
		if err := rows.Scan(
			&v.ID, &callID, &contactID, &v.UserA, &v.UserB, &v.CreatedAt,
			&v.State.Pinned, &v.State.Muted, &v.State.Archived, &v.State.Hidden, &clearedAt,
		); err != nil {
			return nil, err
		}
		v.CallID = callID
		if contactID != nil {
			v.ContactID = *contactID
		}
		v.State.ClearedAt = clearedAt
		v.PartnerID = v.UserB
		if v.PartnerID == userID {
			v.PartnerID = v.UserA
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (p *Postgres) ListMessagesFiltered(ctx context.Context, threadID, userID uuid.UUID, limit int) ([]Message, error) {
	if err := p.participant(ctx, threadID, userID); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := p.pool.Query(ctx, `
		SELECT m.id, m.thread_id, m.sender_user_id, m.body, m.created_at, m.delivered_at, m.read_at
		FROM chat_messages m
		LEFT JOIN conversation_user_state s ON s.thread_id = m.thread_id AND s.user_id = $2
		WHERE m.thread_id = $1
		  AND (s.cleared_at IS NULL OR m.created_at > s.cleared_at)
		ORDER BY m.created_at ASC
		LIMIT $3`, threadID, userID, limit)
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

func (p *Postgres) SendMessageActive(ctx context.Context, threadID, sender uuid.UUID, body, idempotencyKey string) (uuid.UUID, error) {
	active, err := p.IsActiveContactThread(ctx, threadID)
	if err != nil {
		return uuid.Nil, err
	}
	if !active {
		return uuid.Nil, ErrNotFound
	}
	msgID, err := p.SendMessage(ctx, threadID, sender, body, idempotencyKey)
	if err != nil {
		return uuid.Nil, err
	}
	partner, err := p.ThreadPartner(ctx, threadID, sender)
	if err != nil {
		return msgID, nil
	}
	_, _ = p.pool.Exec(ctx, `
		INSERT INTO conversation_user_state (thread_id, user_id, hidden, updated_at)
		VALUES ($1, $2, false, $3), ($1, $4, false, $3)
		ON CONFLICT (thread_id, user_id) DO UPDATE SET hidden = false, updated_at = EXCLUDED.updated_at`,
		threadID, sender, p.now(), partner)
	return msgID, nil
}

func (p *Postgres) UpsertConversationState(ctx context.Context, threadID, userID uuid.UUID, patch StatePatch) (ConversationState, error) {
	if err := p.participant(ctx, threadID, userID); err != nil {
		return ConversationState{}, err
	}
	active, err := p.IsActiveContactThread(ctx, threadID)
	if err != nil {
		return ConversationState{}, err
	}
	if !active {
		return ConversationState{}, ErrNotFound
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return ConversationState{}, err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `
		INSERT INTO conversation_user_state (thread_id, user_id, updated_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (thread_id, user_id) DO NOTHING`, threadID, userID, p.now())
	if err != nil {
		return ConversationState{}, err
	}
	if patch.Pinned != nil {
		_, err = tx.Exec(ctx, `
			UPDATE conversation_user_state
			SET pinned = $3,
			    pinned_at = CASE
			      WHEN $3 THEN COALESCE(pinned_at, $4)
			      ELSE NULL
			    END,
			    updated_at = $4
			WHERE thread_id = $1 AND user_id = $2`, threadID, userID, *patch.Pinned, p.now())
		if err != nil {
			return ConversationState{}, err
		}
	}
	if patch.Muted != nil {
		_, err = tx.Exec(ctx, `
			UPDATE conversation_user_state SET muted = $3, updated_at = $4
			WHERE thread_id = $1 AND user_id = $2`, threadID, userID, *patch.Muted, p.now())
		if err != nil {
			return ConversationState{}, err
		}
	}
	if patch.Archived != nil {
		_, err = tx.Exec(ctx, `
			UPDATE conversation_user_state SET archived = $3, updated_at = $4
			WHERE thread_id = $1 AND user_id = $2`, threadID, userID, *patch.Archived, p.now())
		if err != nil {
			return ConversationState{}, err
		}
	}
	if patch.Hidden != nil {
		_, err = tx.Exec(ctx, `
			UPDATE conversation_user_state SET hidden = $3, updated_at = $4
			WHERE thread_id = $1 AND user_id = $2`, threadID, userID, *patch.Hidden, p.now())
		if err != nil {
			return ConversationState{}, err
		}
	}
	if patch.ClearHistory {
		_, err = tx.Exec(ctx, `
			UPDATE conversation_user_state SET cleared_at = $3, updated_at = $3
			WHERE thread_id = $1 AND user_id = $2`, threadID, userID, p.now())
		if err != nil {
			return ConversationState{}, err
		}
		incChatsCleared()
	}
	var st ConversationState
	var clearedAt *time.Time
	err = tx.QueryRow(ctx, `
		SELECT pinned, muted, archived, hidden, cleared_at
		FROM conversation_user_state WHERE thread_id = $1 AND user_id = $2`,
		threadID, userID).Scan(&st.Pinned, &st.Muted, &st.Archived, &st.Hidden, &clearedAt)
	if err != nil {
		return ConversationState{}, err
	}
	st.ClearedAt = clearedAt
	if err := tx.Commit(ctx); err != nil {
		return ConversationState{}, err
	}
	return st, nil
}

func (p *Postgres) OpenConversation(ctx context.Context, threadID, userID uuid.UUID) error {
	hidden := false
	_, err := p.UpsertConversationState(ctx, threadID, userID, StatePatch{Hidden: &hidden})
	return err
}

func (p *Postgres) CountOutboxByKey(ctx context.Context, idempotencyKey string) (int, error) {
	var n int
	err := p.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM outbox WHERE idempotency_key = $1`, idempotencyKey).Scan(&n)
	return n, err
}
