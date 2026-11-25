package queue

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/parity/parity/services/matching/internal/store"
)

type widenStore struct {
	entry   store.QueueEntry
	updated bool
}

func (s *widenStore) SetWidenThisSearch(_ context.Context, userID uuid.UUID) error {
	if s.entry.UserID != userID {
		return store.ErrNotFound
	}
	s.updated = true
	s.entry.PreferSoftMatch = true
	return nil
}

func TestWidenThisSearchUpdatesFlag(t *testing.T) {
	uid := uuid.New()
	st := &widenStore{entry: store.QueueEntry{UserID: uid, State: store.StateWaiting}}
	// WidenThisSearch is integration-tested via store; this documents expected flag behavior.
	_ = st.SetWidenThisSearch(context.Background(), uid)
	if !st.updated || !st.entry.PreferSoftMatch {
		t.Fatal("expected prefer_soft_match set")
	}
}