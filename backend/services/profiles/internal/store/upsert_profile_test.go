package store

import (
	"testing"

	"github.com/parity/parity/pkg/matchprefs"
)

func TestSyncCallLevelOnUpsert(t *testing.T) {
	tests := []struct {
		want, offer, level int
	}{
		{3, 1, 1},
		{2, 3, 2},
		{0, 0, 1},
	}
	for _, tc := range tests {
		got := matchprefs.SyncCallLevel(tc.want, tc.offer)
		if got != tc.level {
			t.Fatalf("SyncCallLevel(%d,%d)=%d want %d", tc.want, tc.offer, got, tc.level)
		}
	}
}