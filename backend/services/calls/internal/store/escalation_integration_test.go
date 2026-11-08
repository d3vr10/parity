package store_test

import (
	"context"
	"os"
	"testing"
	"time"

	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	"github.com/google/uuid"
	"github.com/parity/parity/services/calls/internal/store"
)

func TestEscalationAcceptBumpsVersionAtomically(t *testing.T) {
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

	now := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	userA, userB := uuid.New(), uuid.New()
	c, _, err := pg.StartCall(ctx, userA, userB, nil, "", 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pg.ReportConnected(ctx, c.ID, userA, now); err != nil {
		t.Fatal(err)
	}
	if _, err := pg.ReportConnected(ctx, c.ID, userB, now); err != nil {
		t.Fatal(err)
	}
	tPropose := now.Add(20 * time.Second)

	pid, auto, err := pg.ProposeEscalation(ctx, c.ID, userA, callsv1.EscalationKind_ESCALATION_KIND_BOTH, 2, tPropose)
	if err != nil {
		t.Fatal(err)
	}
	if auto {
		t.Fatal("unexpected auto-accept")
	}
	res, err := pg.RespondEscalation(ctx, c.ID, userB, pid, true, tPropose)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Accepted {
		t.Fatal("expected accepted")
	}
	m, err := pg.GetMediaState(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if m.Version != 1 {
		t.Fatalf("version=%d want 1", m.Version)
	}
	if m.ASend != 2 || m.ARecv != 2 || m.BSend != 2 || m.BRecv != 2 {
		t.Fatalf("levels=%d,%d,%d,%d", m.ASend, m.ARecv, m.BSend, m.BRecv)
	}
}
