package store_test

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/parity/parity/services/calls/internal/store"
)

func TestStartCallConcurrentIdempotency(t *testing.T) {
	dsn := os.Getenv("PARITY_CALLS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set PARITY_CALLS_TEST_DATABASE_URL for integration test")
	}
	ctx := context.Background()
	pg, err := store.NewPostgres(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pg.Close()

	userA, userB := uuid.New(), uuid.New()
	prop := uuid.New()
	key := "proposal:" + prop.String()
	now := time.Now()

	var wg sync.WaitGroup
	results := make([]struct {
		callID uuid.UUID
		peer   string
		err    error
	}, 2)

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			caller, partner := userA, userB
			if idx == 1 {
				caller, partner = userB, userA
			}
			c, peer, err := pg.StartCall(ctx, caller, partner, &prop, key, 2, now)
			results[idx].callID = c.ID
			results[idx].peer = peer
			results[idx].err = err
		}(i)
	}
	wg.Wait()

	for i, r := range results {
		if r.err != nil {
			t.Fatalf("goroutine %d: %v", i, r.err)
		}
		if r.callID == uuid.Nil {
			t.Fatalf("goroutine %d: empty call id", i)
		}
	}
	if results[0].callID != results[1].callID {
		t.Fatalf("expected same call, got %v and %v", results[0].callID, results[1].callID)
	}
}
