package store_test

import (
	"testing"
	"time"

	"github.com/parity/parity/services/matching/internal/domain"
)

func TestDeclineCooldownPolicyDefault(t *testing.T) {
	if domain.DefaultDeclineCooldownSeconds != 30 {
		t.Fatalf("default decline cooldown seconds want 30 got %d", domain.DefaultDeclineCooldownSeconds)
	}
	if domain.DeclineCooldown != 30*time.Second {
		t.Fatalf("decline cooldown duration want 30s got %v", domain.DeclineCooldown)
	}
}
