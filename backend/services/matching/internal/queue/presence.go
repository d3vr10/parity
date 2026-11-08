package queue

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/parity/parity/services/matching/internal/store"
)

func (s *Service) Heartbeat(ctx context.Context, userID uuid.UUID) error {
	e, err := s.Store.GetByUser(ctx, userID)
	if err != nil {
		return err
	}
	switch e.State {
	case store.StateWaiting, store.StateProposed, store.StateCommitted:
		s.touchPresence(ctx, userID, s.now())
		return nil
	default:
		return store.ErrNotFound
	}
}

func (s *Service) usesValkeyPresence() bool {
	return s != nil && s.Valkey != nil
}

func (s *Service) waitingBatch(ctx context.Context, now time.Time, limit int32) ([]store.QueueEntry, error) {
	pgPresence := !s.usesValkeyPresence()
	batch, err := s.Store.WaitingBatch(ctx, now, limit, pgPresence)
	if err != nil {
		return nil, err
	}
	if !s.usesValkeyPresence() {
		return batch, nil
	}
	ids := make([]uuid.UUID, len(batch))
	for i := range batch {
		ids[i] = batch[i].UserID
	}
	active, err := s.Valkey.ActiveAmong(ctx, ids)
	if err != nil {
		return s.Store.WaitingBatch(ctx, now, limit, true)
	}
	out := make([]store.QueueEntry, 0, len(batch))
	for _, e := range batch {
		if _, ok := active[e.UserID]; ok {
			out = append(out, e)
		}
	}
	// Valkey keys missing (WS down, auth drift) while Postgres still shows waiters.
	if len(batch) >= 2 && len(out) < 2 {
		return s.Store.WaitingBatch(ctx, now, limit, true)
	}
	return out, nil
}

func (s *Service) EvictAbsent(ctx context.Context) (int, error) {
	if !s.usesValkeyPresence() {
		return s.Store.EvictInactive(ctx, s.now())
	}
	now := s.now()
	ids, err := s.Store.ListTrackableQueueUsers(ctx)
	if err != nil {
		return 0, err
	}
	active, err := s.Valkey.ActiveAmong(ctx, ids)
	if err != nil {
		return s.Store.EvictInactive(ctx, now)
	}
	evicted := 0
	cutoff := now.Add(-store.QueuePresenceTTL)
	for _, id := range ids {
		if _, ok := active[id]; ok {
			continue
		}
		e, err := s.Store.GetByUser(ctx, id)
		if err != nil {
			continue
		}
		// Keep proposed/committed until the accept window or call path finishes.
		if e.State == store.StateProposed || e.State == store.StateCommitted {
			if s.Valkey != nil {
				_ = s.Valkey.TouchActive(ctx, id)
			}
			continue
		}
		if !e.LastActiveAt.Before(cutoff) {
			if s.Valkey != nil {
				_ = s.Valkey.TouchActive(ctx, id)
			}
			continue
		}
		if err := s.Store.Leave(ctx, id); err != nil {
			continue
		}
		s.clearPresence(ctx, id)
		s.NotifyIdle(ctx, id)
		evicted++
	}
	return evicted, nil
}
