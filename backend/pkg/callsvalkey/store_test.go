package callsvalkey

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

func testClient(t *testing.T) (*Client, *miniredis.Miniredis) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	c, err := Dial(mr.Addr(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	return c, mr
}

func TestEarlyLikeToggleAndResolveDefault(t *testing.T) {
	c, mr := testClient(t)
	defer mr.Close()
	defer c.Close()
	ctx := context.Background()
	callID := uuid.New()
	a, b := uuid.New(), uuid.New()
	ttl := time.Hour
	deadline := time.Now().Add(2 * time.Minute)
	if err := c.ScheduleDecisionWindow(ctx, callID, a, b, deadline, ttl); err != nil {
		t.Fatal(err)
	}
	on, err := c.ToggleEarlyLike(ctx, callID, a, true, ttl)
	if err != nil || !on {
		t.Fatalf("toggle on: on=%v err=%v", on, err)
	}
	off, err := c.ToggleEarlyLike(ctx, callID, a, false, ttl)
	if err != nil || off {
		t.Fatalf("toggle off: off=%v err=%v", off, err)
	}
	_, err = c.ToggleEarlyLike(ctx, callID, a, true, ttl)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	res, err := c.Resolve(ctx, callID, now)
	if err != nil {
		t.Fatal(err)
	}
	if res.Mutual {
		t.Fatal("expected no mutual without b liking")
	}
	if res.AnswerA != AnswerLike || res.SourceA != SourceDefault {
		t.Fatalf("a=%s src=%s", res.AnswerA, res.SourceA)
	}
	if res.AnswerB != AnswerPass {
		t.Fatalf("b=%s", res.AnswerB)
	}
}

func TestBothParticipantsCommitted(t *testing.T) {
	c, mr := testClient(t)
	defer mr.Close()
	defer c.Close()
	ctx := context.Background()
	callID := uuid.New()
	a, b := uuid.New(), uuid.New()
	ttl := time.Hour
	if err := c.ScheduleDecisionWindow(ctx, callID, a, b, time.Now().Add(time.Minute), ttl); err != nil {
		t.Fatal(err)
	}
	ok, err := c.BothParticipantsCommitted(ctx, callID)
	if err != nil || ok {
		t.Fatalf("none committed yet: ok=%v err=%v", ok, err)
	}
	if _, err := c.ToggleEarlyLike(ctx, callID, a, true, ttl); err != nil {
		t.Fatal(err)
	}
	ok, err = c.BothParticipantsCommitted(ctx, callID)
	if err != nil || ok {
		t.Fatalf("only a: ok=%v err=%v", ok, err)
	}
	if _, err := c.ToggleEarlyLike(ctx, callID, b, true, ttl); err != nil {
		t.Fatal(err)
	}
	ok, err = c.BothParticipantsCommitted(ctx, callID)
	if err != nil || !ok {
		t.Fatalf("both early: ok=%v err=%v", ok, err)
	}
}

func TestEarlyLikePrivacyPerUserKeys(t *testing.T) {
	c, mr := testClient(t)
	defer mr.Close()
	defer c.Close()
	ctx := context.Background()
	callID := uuid.New()
	a, b := uuid.New(), uuid.New()
	ttl := time.Hour
	if err := c.ScheduleDecisionWindow(ctx, callID, a, b, time.Now().Add(time.Minute), ttl); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ToggleEarlyLike(ctx, callID, b, true, ttl); err != nil {
		t.Fatal(err)
	}
	aLiked, err := c.GetEarlyLike(ctx, callID, a)
	if err != nil || aLiked {
		t.Fatalf("viewer a must not see b early flag: liked=%v err=%v", aLiked, err)
	}
	bLiked, err := c.GetEarlyLike(ctx, callID, b)
	if err != nil || !bLiked {
		t.Fatalf("b should see own early like: liked=%v err=%v", bLiked, err)
	}
}

func TestExplicitOverridesAndMutual(t *testing.T) {
	c, mr := testClient(t)
	defer mr.Close()
	defer c.Close()
	ctx := context.Background()
	callID := uuid.New()
	a, b := uuid.New(), uuid.New()
	ttl := time.Hour
	if err := c.ScheduleDecisionWindow(ctx, callID, a, b, time.Now().Add(time.Minute), ttl); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ToggleEarlyLike(ctx, callID, a, true, ttl); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SetFinalDecision(ctx, callID, a, AnswerPass, ttl); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SetFinalDecision(ctx, callID, b, AnswerLike, ttl); err != nil {
		t.Fatal(err)
	}
	res, err := c.Resolve(ctx, callID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if res.Mutual {
		t.Fatal("expected pass+like")
	}
	if res.SourceA != SourceExplicit {
		t.Fatalf("source_a=%s", res.SourceA)
	}
}

func TestMutualBothExplicit(t *testing.T) {
	c, mr := testClient(t)
	defer mr.Close()
	defer c.Close()
	ctx := context.Background()
	callID := uuid.New()
	a, b := uuid.New(), uuid.New()
	ttl := time.Hour
	if err := c.ScheduleDecisionWindow(ctx, callID, a, b, time.Now().Add(time.Minute), ttl); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SetFinalDecision(ctx, callID, a, AnswerLike, ttl); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SetFinalDecision(ctx, callID, b, AnswerLike, ttl); err != nil {
		t.Fatal(err)
	}
	res, err := c.Resolve(ctx, callID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !res.Mutual {
		t.Fatal("expected mutual")
	}
}

func TestMutualBothEarlyDefaults(t *testing.T) {
	c, mr := testClient(t)
	defer mr.Close()
	defer c.Close()
	ctx := context.Background()
	callID := uuid.New()
	a, b := uuid.New(), uuid.New()
	ttl := time.Hour
	if err := c.ScheduleDecisionWindow(ctx, callID, a, b, time.Now().Add(time.Minute), ttl); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ToggleEarlyLike(ctx, callID, a, true, ttl); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ToggleEarlyLike(ctx, callID, b, true, ttl); err != nil {
		t.Fatal(err)
	}
	res, err := c.Resolve(ctx, callID, time.Now())
	if err != nil || !res.Mutual {
		t.Fatalf("mutual early defaults: %+v err=%v", res, err)
	}
	if res.SourceLow != SourceDefault || res.SourceHigh != SourceDefault {
		t.Fatalf("sources %+v", res)
	}
}

func TestResolveIdempotentAndClearsEarlyKeys(t *testing.T) {
	c, mr := testClient(t)
	defer mr.Close()
	defer c.Close()
	ctx := context.Background()
	callID := uuid.New()
	a, b := uuid.New(), uuid.New()
	ttl := time.Hour
	if err := c.ScheduleDecisionWindow(ctx, callID, a, b, time.Now().Add(time.Minute), ttl); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	res1, err := c.Resolve(ctx, callID, now)
	if err != nil {
		t.Fatal(err)
	}
	res2, err := c.Resolve(ctx, callID, now)
	if err != nil {
		t.Fatal(err)
	}
	if res1.Mutual != res2.Mutual || res1.UserA != res2.UserA {
		t.Fatalf("second resolve should match cached result: %+v vs %+v", res1, res2)
	}
	ok, err := c.IsResolved(ctx, callID)
	if err != nil || !ok {
		t.Fatalf("resolved flag: ok=%v err=%v", ok, err)
	}
	if liked, _ := c.GetEarlyLike(ctx, callID, a); liked {
		t.Fatal("early keys cleared after resolve")
	}
}

func TestFinalDecisionSetNX(t *testing.T) {
	c, mr := testClient(t)
	defer mr.Close()
	defer c.Close()
	ctx := context.Background()
	callID := uuid.New()
	a, b := uuid.New(), uuid.New()
	ttl := time.Hour
	if err := c.ScheduleDecisionWindow(ctx, callID, a, b, time.Now().Add(time.Minute), ttl); err != nil {
		t.Fatal(err)
	}
	ok, err := c.SetFinalDecision(ctx, callID, a, AnswerLike, ttl)
	if err != nil || !ok {
		t.Fatalf("first set: ok=%v err=%v", ok, err)
	}
	ok, err = c.SetFinalDecision(ctx, callID, a, AnswerPass, ttl)
	if err != nil || ok {
		t.Fatalf("second set should not overwrite: ok=%v err=%v", ok, err)
	}
	dec, found, err := c.GetFinalDecision(ctx, callID, a)
	if err != nil || !found || dec != AnswerLike {
		t.Fatalf("decision=%q found=%v err=%v", dec, found, err)
	}
	_, _ = b, callID
}

func TestDueCallIDsPastDeadline(t *testing.T) {
	c, mr := testClient(t)
	defer mr.Close()
	defer c.Close()
	ctx := context.Background()
	callID := uuid.New()
	a, b := uuid.New(), uuid.New()
	ttl := time.Hour
	past := time.Now().Add(-time.Minute)
	if err := c.ScheduleDecisionWindow(ctx, callID, a, b, past, ttl); err != nil {
		t.Fatal(err)
	}
	ids, err := c.DueCallIDs(ctx, time.Now(), 10)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, id := range ids {
		if id == callID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected call %s in due set, got %v", callID, ids)
	}
}

func TestCancelCallPreventsResolve(t *testing.T) {
	c, mr := testClient(t)
	defer mr.Close()
	defer c.Close()
	ctx := context.Background()
	callID := uuid.New()
	a, b := uuid.New(), uuid.New()
	ttl := time.Hour
	if err := c.ScheduleDecisionWindow(ctx, callID, a, b, time.Now().Add(time.Minute), ttl); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ToggleEarlyLike(ctx, callID, a, true, ttl); err != nil {
		t.Fatal(err)
	}
	if err := c.CancelCall(ctx, callID, a, b, ttl); err != nil {
		t.Fatal(err)
	}
	_, err := c.Resolve(ctx, callID, time.Now())
	if !errors.Is(err, ErrCancelled) {
		t.Fatalf("expected cancelled, got %v", err)
	}
}

func TestGetResultAfterResolve(t *testing.T) {
	c, mr := testClient(t)
	defer mr.Close()
	defer c.Close()
	ctx := context.Background()
	callID := uuid.New()
	a, b := uuid.New(), uuid.New()
	ttl := time.Hour
	if err := c.ScheduleDecisionWindow(ctx, callID, a, b, time.Now().Add(time.Minute), ttl); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SetFinalDecision(ctx, callID, a, AnswerLike, ttl); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SetFinalDecision(ctx, callID, b, AnswerLike, ttl); err != nil {
		t.Fatal(err)
	}
	resolved, err := c.Resolve(ctx, callID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	cached, err := c.GetResult(ctx, callID)
	if err != nil {
		t.Fatal(err)
	}
	if cached.Mutual != resolved.Mutual || cached.UserLow == "" {
		t.Fatalf("cached result mismatch: %+v vs %+v", cached, resolved)
	}
}

func TestResolveAfterMetaDeletedUsesCachedResult(t *testing.T) {
	c, mr := testClient(t)
	defer mr.Close()
	defer c.Close()
	ctx := context.Background()
	callID := uuid.New()
	a, b := uuid.New(), uuid.New()
	ttl := time.Hour
	if err := c.ScheduleDecisionWindow(ctx, callID, a, b, time.Now().Add(time.Minute), ttl); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SetFinalDecision(ctx, callID, a, AnswerLike, ttl); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SetFinalDecision(ctx, callID, b, AnswerLike, ttl); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Resolve(ctx, callID, time.Now()); err != nil {
		t.Fatal(err)
	}
	// Meta is cleared by resolve; a second resolve must still succeed via result hash.
	got, err := c.Resolve(ctx, callID, time.Now())
	if err != nil || !got.Mutual {
		t.Fatalf("re-resolve: %+v err=%v", got, err)
	}
	_, _ = a, b
}

func TestGetResultMissing(t *testing.T) {
	c, mr := testClient(t)
	defer mr.Close()
	defer c.Close()
	ctx := context.Background()
	_, err := c.GetResult(ctx, uuid.New())
	if !errors.Is(err, redis.Nil) {
		t.Fatalf("expected redis.Nil, got %v", err)
	}
}