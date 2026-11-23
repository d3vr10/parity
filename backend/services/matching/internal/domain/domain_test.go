package domain

import (
	"testing"
	"time"
)

func TestDeclineCooldownFor(t *testing.T) {
	flat := 30 * time.Second
	cases := []struct {
		streak int
		want   time.Duration
	}{
		{1, flat},
		{DeclineFreePasses, flat},
		{DeclineFreePasses + 1, 2 * time.Minute},
		{DeclineFreePasses + 2, 4 * time.Minute},
		{DeclineFreePasses + 3, 8 * time.Minute},
		{DeclineFreePasses + 10, DeclineBackoffCap},
	}
	for _, c := range cases {
		if got := DeclineCooldownFor(c.streak, flat); got != c.want {
			t.Fatalf("streak %d: got %v want %v", c.streak, got, c.want)
		}
	}
}
