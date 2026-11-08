package store_test

import (
	"testing"
	"time"

	"github.com/parity/parity/services/matching/internal/domain"
)

func TestMissPenaltyBackoff(t *testing.T) {
	if domain.MissPenalty(1) != 150*time.Second {
		t.Fatalf("first miss want 2.5m got %v", domain.MissPenalty(1))
	}
	if domain.MissPenalty(2) != 300*time.Second {
		t.Fatalf("second miss want 5m got %v", domain.MissPenalty(2))
	}
	if domain.MissPenalty(8) != domain.MissPenaltyCap {
		t.Fatalf("capped miss want %v got %v", domain.MissPenaltyCap, domain.MissPenalty(8))
	}
}

func TestDeclineCooldownPolicyDefault(t *testing.T) {
	if domain.DefaultDeclineCooldownSeconds != 30 {
		t.Fatalf("default decline cooldown seconds want 30 got %d", domain.DefaultDeclineCooldownSeconds)
	}
	if domain.DeclineCooldown != 30*time.Second {
		t.Fatalf("decline cooldown duration want 30s got %v", domain.DeclineCooldown)
	}
}
