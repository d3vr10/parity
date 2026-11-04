package ws

import (
	"testing"
	"time"
)

func TestUserLimiter(t *testing.T) {
	lim := newUserLimiter(2, time.Second)
	if !lim.allow("u1") || !lim.allow("u1") {
		t.Fatal("expected first two")
	}
	if lim.allow("u1") {
		t.Fatal("expected third blocked")
	}
	if !lim.allow("u2") {
		t.Fatal("other user independent")
	}
}
