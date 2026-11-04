package store_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/parity/parity/services/matching/internal/store"
)

func TestWaitingEntriesSurviveReconnect(t *testing.T) {
	dsn := os.Getenv("PARITY_MATCHING_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set PARITY_MATCHING_TEST_DATABASE_URL for integration test")
	}
	ctx := context.Background()
	pg1, err := store.NewPostgres(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	user := uuid.New()
	_, err = pg1.UpsertWaiting(ctx, store.QueueEntry{
		UserID:            user,
		QueueSessionID:    "sess-restart",
		CoarseArea:        "default",
		WantPreset:        1,
		OfferPreset:       1,
		RelaxationEnabled: true,
		JoinedAt:          time.Now().Add(-20 * time.Second),
	})
	if err != nil {
		t.Fatal(err)
	}
	pg1.Close()

	pg2, err := store.NewPostgres(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pg2.Close()

	n, err := pg2.CountWaiting(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n < 1 {
		t.Fatalf("expected waiting entry after reconnect, count=%d", n)
	}
	_ = pg2.Leave(ctx, user)
}
