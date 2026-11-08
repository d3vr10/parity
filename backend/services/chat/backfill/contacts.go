package backfill

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const JobName = "contacts_v1"

type threadRow struct {
	id        uuid.UUID
	callID    *uuid.UUID
	userA     uuid.UUID
	userB     uuid.UUID
	contactID *uuid.UUID
	createdAt time.Time
}

type Report struct {
	PairsProcessed     int
	ContactsCreated    int
	ThreadsMerged      int
	MessagesMoved      int
	MessageCountBefore int64
	MessageCountAfter  int64
}

type Options struct {
	Now func() time.Time
	Log *slog.Logger
}

func (o Options) now() time.Time {
	if o.Now != nil {
		return o.Now()
	}
	return time.Now()
}

// Run merges duplicate chat_threads per pair, creates contacts, and records processed_events call_ids.
// Idempotent: safe to run multiple times.
func Run(ctx context.Context, pool *pgxpool.Pool, opt Options) (Report, error) {
	var rep Report
	if pool == nil {
		return rep, errors.New("pool required")
	}
	log := opt.Log
	if log == nil {
		log = slog.Default()
	}

	type pairKey struct{ low, high uuid.UUID }

	rows, err := pool.Query(ctx, `
		SELECT id, call_id, user_a, user_b, contact_id, created_at
		FROM chat_threads
		ORDER BY user_a, user_b, created_at ASC`)
	if err != nil {
		return rep, err
	}
	var all []threadRow
	for rows.Next() {
		var r threadRow
		if err := rows.Scan(&r.id, &r.callID, &r.userA, &r.userB, &r.contactID, &r.createdAt); err != nil {
			rows.Close()
			return rep, err
		}
		all = append(all, r)
	}
	if err := rows.Err(); err != nil {
		return rep, err
	}
	rows.Close()

	groups := map[pairKey][]threadRow{}
	for _, r := range all {
		k := pairKey{low: r.userA, high: r.userB}
		groups[k] = append(groups[k], r)
	}

	for k, threads := range groups {
		if err := mergePair(ctx, pool, k.low, k.high, threads, &rep, opt); err != nil {
			return rep, fmt.Errorf("pair %s/%s: %w", k.low, k.high, err)
		}
		rep.PairsProcessed++
	}

	details, _ := json.Marshal(rep)
	_, err = pool.Exec(ctx, `
		INSERT INTO chat_schema_jobs (job_name, completed_at, details)
		VALUES ($1, $2, $3::jsonb)
		ON CONFLICT (job_name) DO UPDATE SET completed_at = EXCLUDED.completed_at, details = EXCLUDED.details`,
		JobName, opt.now(), string(details))
	if err != nil {
		return rep, err
	}
	log.Info("contacts backfill complete", "pairs", rep.PairsProcessed, "merged", rep.ThreadsMerged, "messages_moved", rep.MessagesMoved)
	return rep, nil
}

func mergePair(ctx context.Context, pool *pgxpool.Pool, userLow, userHigh uuid.UUID, threads []threadRow, rep *Report, opt Options) error {
	sort.Slice(threads, func(i, j int) bool {
		return threads[i].createdAt.Before(threads[j].createdAt)
	})
	canonical := threads[0]
	dupes := threads[1:]

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var beforeCount int64
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM chat_messages m
		JOIN chat_threads t ON t.id = m.thread_id
		WHERE t.user_a = $1 AND t.user_b = $2`, userLow, userHigh).Scan(&beforeCount); err != nil {
		return err
	}
	rep.MessageCountBefore += beforeCount

	moved := int64(0)
	for _, d := range dupes {
		tag, err := tx.Exec(ctx, `
			UPDATE chat_messages SET thread_id = $1 WHERE thread_id = $2`, canonical.id, d.id)
		if err != nil {
			return err
		}
		moved += tag.RowsAffected()
		_, err = tx.Exec(ctx, `DELETE FROM chat_threads WHERE id = $1`, d.id)
		if err != nil {
			return err
		}
		rep.ThreadsMerged++
	}
	rep.MessagesMoved += int(moved)

	var afterCount int64
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM chat_messages m
		JOIN chat_threads t ON t.id = m.thread_id
		WHERE t.user_a = $1 AND t.user_b = $2`, userLow, userHigh).Scan(&afterCount); err != nil {
		return err
	}
	rep.MessageCountAfter += afterCount
	if beforeCount != afterCount {
		return fmt.Errorf("message count mismatch: before=%d after=%d", beforeCount, afterCount)
	}

	var contactID uuid.UUID
	err = tx.QueryRow(ctx, `
		SELECT id FROM contacts
		WHERE user_low = $1 AND user_high = $2 AND status = 'active'`, userLow, userHigh).Scan(&contactID)
	if errors.Is(err, pgx.ErrNoRows) {
		contactID = uuid.New()
		_, err = tx.Exec(ctx, `
			INSERT INTO contacts (id, user_low, user_high, status, source, created_at)
			VALUES ($1, $2, $3, 'active', 'mutual_like', $4)`,
			contactID, userLow, userHigh, opt.now())
		if err != nil {
			return err
		}
		rep.ContactsCreated++
	} else if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `UPDATE chat_threads SET contact_id = $1 WHERE id = $2 AND contact_id IS NULL`,
		contactID, canonical.id)
	if err != nil {
		return err
	}

	for _, th := range threads {
		if th.callID == nil {
			continue
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO processed_events (call_id, processed_at)
			VALUES ($1, $2)
			ON CONFLICT (call_id) DO NOTHING`, *th.callID, opt.now())
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}
