package moderation_test

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/parity/parity/services/moderation/internal/moderation"
	"github.com/parity/parity/services/moderation/internal/notifier"
	"github.com/parity/parity/services/moderation/internal/safety"
	"github.com/parity/parity/services/moderation/internal/store"
)

func TestBlockedPairRefusedBothDirections(t *testing.T) {
	mem := store.NewMemory()
	svc := moderation.NewService(mem, &notifier.Log{Log: slog.New(slog.NewTextHandler(os.Stderr, nil))})
	ctx := context.Background()
	a, b := uuid.New(), uuid.New()

	if err := svc.CreateBlock(ctx, a, b); err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]uuid.UUID{{a, b}, {b, a}} {
		ok, err := svc.PairAllowed(ctx, pair[0], pair[1])
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			t.Fatalf("expected pair %s %s refused", pair[0], pair[1])
		}
	}
}

func TestExcludedUserRefused(t *testing.T) {
	mem := store.NewMemory()
	svc := moderation.NewService(mem, &notifier.Log{Log: slog.New(slog.NewTextHandler(os.Stderr, nil))})
	ctx := context.Background()
	excluded := uuid.New()
	other := uuid.New()

	now := time.Now()
	if err := mem.SetSafety(ctx, excluded, safety.StateExcluded, nil, now); err != nil {
		t.Fatal(err)
	}
	ok, err := svc.PairAllowed(ctx, excluded, other)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("expected excluded user refused")
	}
}

func TestSevereReportExcludesUser(t *testing.T) {
	mem := store.NewMemory()
	svc := moderation.NewService(mem, &notifier.Log{Log: slog.New(slog.NewTextHandler(os.Stderr, nil))})
	ctx := context.Background()
	reporter, reported := uuid.New(), uuid.New()

	state, err := svc.CreateReport(ctx, reporter, reported, "threats")
	if err != nil {
		t.Fatal(err)
	}
	if state != safety.StateExcluded {
		t.Fatalf("expected excluded, got %s", state)
	}
	events := mem.Events()
	if len(events) == 0 || events[len(events)-1] != "UserExcluded" {
		t.Fatalf("expected UserExcluded outbox, got %v", events)
	}
}
