package signaling_test

import (
	"testing"
	"time"

	"github.com/parity/parity/services/calls/internal/signaling"
)

func TestHubRelaysBetweenPeers(t *testing.T) {
	hub := signaling.NewHub()
	aIn, aLeave := hub.Register("room-1", "a")
	defer aLeave()
	bIn, bLeave := hub.Register("room-1", "b")
	defer bLeave()

	hub.Relay("room-1", "a", []byte("offer"))

	select {
	case got := <-bIn:
		if string(got) != "offer" {
			t.Fatalf("expected offer, got %q", got)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for relay")
	}

	select {
	case <-aIn:
		t.Fatal("sender should not receive own relay")
	case <-time.After(50 * time.Millisecond):
	}
}
