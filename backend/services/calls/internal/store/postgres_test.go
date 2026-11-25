package store_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/parity/parity/services/calls/internal/domain"
	"github.com/parity/parity/services/calls/internal/store"
)

func TestCallLifecycleMutualLikeOutbox(t *testing.T) {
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

	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	userA, userB := uuid.New(), uuid.New()
	c, _, err := pg.StartCall(ctx, userA, userB, nil, "idem-"+uuid.NewString(), 2, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pg.ReportConnected(ctx, c.ID, userA, now); err != nil {
		t.Fatal(err)
	}
	if _, err := pg.ReportConnected(ctx, c.ID, userB, now); err != nil {
		t.Fatal(err)
	}
	endAt := now.Add(5 * time.Minute)
	if _, applied, err := pg.EndCall(ctx, c.ID, userA, endAt); err != nil || !applied {
		t.Fatalf("EndCall: applied=%v err=%v", applied, err)
	}
	_, mutual, err := pg.SubmitDecision(ctx, c.ID, userA, domain.DecisionLike, "like-a", endAt)
	if err != nil || mutual {
		t.Fatalf("first like: mutual=%v err=%v", mutual, err)
	}
	_, mutual, err = pg.SubmitDecision(ctx, c.ID, userB, domain.DecisionLike, "like-b", endAt)
	if err != nil || !mutual {
		t.Fatalf("second like: mutual=%v err=%v", mutual, err)
	}
	final, err := pg.GetCall(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if final.State != domain.CallClosed {
		t.Fatalf("state=%s", final.State)
	}
	n, err := pg.CountOutbox(ctx, "MutualLikeConfirmed")
	if err != nil {
		t.Fatal(err)
	}
	if n < 1 {
		t.Fatal("expected MutualLikeConfirmed outbox row")
	}
}

func TestInCallMutualLikeKeepsCallActive(t *testing.T) {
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

	now := time.Date(2026, 1, 2, 15, 0, 0, 0, time.UTC)
	userA, userB := uuid.New(), uuid.New()
	c, _, err := pg.StartCall(ctx, userA, userB, nil, "idem-live-like-"+uuid.NewString(), 3, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pg.ReportConnected(ctx, c.ID, userA, now); err != nil {
		t.Fatal(err)
	}
	if _, err := pg.ReportConnected(ctx, c.ID, userB, now); err != nil {
		t.Fatal(err)
	}
	_, mutual, err := pg.SubmitDecision(ctx, c.ID, userA, domain.DecisionLike, "like-live-a", now)
	if err != nil || mutual {
		t.Fatalf("first like: mutual=%v err=%v", mutual, err)
	}
	_, mutual, err = pg.SubmitDecision(ctx, c.ID, userB, domain.DecisionLike, "like-live-b", now)
	if err != nil || !mutual {
		t.Fatalf("second like: mutual=%v err=%v", mutual, err)
	}
	final, err := pg.GetCall(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if final.State != domain.CallActive {
		t.Fatalf("in-call mutual like should stay active, got %s", final.State)
	}
}

func TestClearDecisionsBetweenUsers(t *testing.T) {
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

	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	userA, userB := uuid.New(), uuid.New()
	c, _, err := pg.StartCall(ctx, userA, userB, nil, "idem-clear-"+uuid.NewString(), 2, now)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = pg.SubmitDecision(ctx, c.ID, userA, domain.DecisionLike, "like-a", now)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = pg.SubmitDecision(ctx, c.ID, userB, domain.DecisionLike, "like-b", now)
	if err != nil {
		t.Fatal(err)
	}
	_, ok, err := pg.GetDecision(ctx, c.ID, userA)
	if err != nil || !ok {
		t.Fatalf("expected user A like, ok=%v err=%v", ok, err)
	}
	if err := pg.ClearDecisionsBetweenUsers(ctx, userA, userB); err != nil {
		t.Fatal(err)
	}
	_, ok, err = pg.GetDecision(ctx, c.ID, userA)
	if err != nil || ok {
		t.Fatalf("expected decisions cleared, ok=%v err=%v", ok, err)
	}
}

func TestResumeTokenSurvivesReconnect(t *testing.T) {
	dsn := os.Getenv("PARITY_CALLS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set PARITY_CALLS_TEST_DATABASE_URL for integration test")
	}
	ctx := context.Background()
	pg1, err := store.NewPostgres(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	userA, userB := uuid.New(), uuid.New()
	c, peerA, err := pg1.StartCall(ctx, userA, userB, nil, "", 3, now)
	if err != nil {
		t.Fatal(err)
	}
	hash := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32}
	exp := now.Add(domain.ResumeTTL)
	if err := pg1.SaveResumeToken(ctx, c.ID, userA, hash, exp); err != nil {
		t.Fatal(err)
	}
	pg1.Close()

	pg2, err := store.NewPostgres(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pg2.Close()

	callID, userID, room, peer, err := pg2.RedeemResumeToken(ctx, hash, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if callID != c.ID || userID != userA || room != c.RoomID || peer != peerA {
		t.Fatalf("got call=%v user=%v room=%q peer=%q", callID, userID, room, peer)
	}
}

func TestEndCallIfActiveSetsLikeWindow(t *testing.T) {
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

	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	userA, userB := uuid.New(), uuid.New()
	c, _, err := pg.StartCall(ctx, userA, userB, nil, "idem-active-"+uuid.NewString(), 2, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pg.ReportConnected(ctx, c.ID, userA, now); err != nil {
		t.Fatal(err)
	}
	if _, err := pg.ReportConnected(ctx, c.ID, userB, now); err != nil {
		t.Fatal(err)
	}

	ended, applied, err := pg.EndCallIfActive(ctx, c.ID, now.Add(time.Minute))
	if err != nil || !applied {
		t.Fatalf("EndCallIfActive applied=%v err=%v", applied, err)
	}
	if ended.State != domain.CallEnded || ended.LikeWindowEndsAt == nil {
		t.Fatalf("state=%s like=%v", ended.State, ended.LikeWindowEndsAt)
	}
}

func TestPassCloseNoLikeWindow(t *testing.T) {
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

	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	userA, userB := uuid.New(), uuid.New()
	c, _, err := pg.StartCall(ctx, userA, userB, nil, "idem-pass-"+uuid.NewString(), 2, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pg.ReportConnected(ctx, c.ID, userA, now); err != nil {
		t.Fatal(err)
	}
	if _, err := pg.ReportConnected(ctx, c.ID, userB, now); err != nil {
		t.Fatal(err)
	}

	final, _, err := pg.SubmitDecision(ctx, c.ID, userA, domain.DecisionPass, "pass-a", now)
	if err != nil {
		t.Fatal(err)
	}
	if final.State != domain.CallClosed {
		t.Fatalf("state=%s", final.State)
	}
	if final.LikeWindowEndsAt != nil {
		t.Fatal("pass-close must not set like window")
	}
}
