package refresh_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/parity/parity/services/identity/internal/refresh"
)

func TestReplayedRefreshTokenRejected(t *testing.T) {
	store := refresh.NewMemoryStore()
	svc := &refresh.Service{Store: store, TTL: time.Hour}
	ctx := context.Background()
	userID := uuid.New()

	raw, err := svc.Issue(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	rotated, gotUser, err := svc.Rotate(ctx, raw)
	if err != nil {
		t.Fatal(err)
	}
	if gotUser != userID {
		t.Fatalf("user mismatch")
	}
	_, _, err = svc.Rotate(ctx, raw)
	if !errors.Is(err, refresh.ErrReuseDetected) {
		t.Fatalf("expected reuse error, got %v", err)
	}
	_, _, err = svc.Rotate(ctx, rotated)
	if !errors.Is(err, refresh.ErrFamilyRevoked) {
		t.Fatalf("expected family revoked after reuse, got %v", err)
	}
}
