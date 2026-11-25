package queue

import (
	"testing"
	"time"

	"github.com/parity/parity/pkg/matchprefs"
)

func TestSearchStageSchedule(t *testing.T) {
	if matchprefs.MatchStageFor(5*time.Second, true, false) != matchprefs.StageExact {
		t.Fatal("expected exact at 5s")
	}
	if matchprefs.MatchStageFor(20*time.Second, true, false) != matchprefs.StageRelated {
		t.Fatal("expected related at 20s")
	}
	if matchprefs.MatchStageFor(40*time.Second, true, false) != matchprefs.StageAnyone {
		t.Fatal("expected anyone at 40s")
	}
	if matchprefs.MatchStageFor(40*time.Second, false, false) != matchprefs.StageExact {
		t.Fatal("strict stays exact")
	}
}