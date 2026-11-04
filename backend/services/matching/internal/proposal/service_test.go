package proposal_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/parity/parity/services/matching/internal/proposal"
)

func TestAcceptRequiresIdempotencyKey(t *testing.T) {
	svc := &proposal.Service{}
	_, err := svc.Accept(context.Background(), uuid.New(), uuid.New(), "")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDeclineRequiresIdempotencyKey(t *testing.T) {
	svc := &proposal.Service{}
	_, err := svc.Decline(context.Background(), uuid.New(), uuid.New(), "")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestTimingConstants(t *testing.T) {
	if proposal.AcceptWindow.Seconds() != 20 {
		t.Fatalf("accept window want 20s got %v", proposal.AcceptWindow)
	}
	if proposal.DeclineCooldown.Seconds() != 30 {
		t.Fatalf("decline cooldown want 30s got %v", proposal.DeclineCooldown)
	}
}
