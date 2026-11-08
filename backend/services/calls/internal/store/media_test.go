package store

import (
	"testing"

	"github.com/google/uuid"
	"github.com/parity/parity/services/calls/internal/domain"
)

func TestViewportEffectiveLevels(t *testing.T) {
	ua, ub := uuid.New(), uuid.New()
	c := Call{UserA: ua, UserB: ub}
	m := MediaState{ASend: 2, ARecv: 3, BSend: 2, BRecv: 2, Version: 1}
	st := ViewportMediaState(c, ua, m)
	if st.EffectiveOut != 2 || st.EffectiveIn != 2 {
		t.Fatalf("viewer A: effOut=%d effIn=%d", st.EffectiveOut, st.EffectiveIn)
	}
	stb := ViewportMediaState(c, ub, m)
	if stb.EffectiveOut != 2 || stb.EffectiveIn != 2 {
		t.Fatalf("viewer B: effOut=%d effIn=%d", stb.EffectiveOut, stb.EffectiveIn)
	}
}

func TestProposeValidBothRaisesAllSlots(t *testing.T) {
	ua, ub := uuid.New(), uuid.New()
	c := Call{UserA: ua, UserB: ub}
	m := MediaState{ASend: 2, ARecv: 2, BSend: 2, BRecv: 2}
	if !ProposeValid(m, c, ua, domain.EscalationKindBoth, domain.MediaLevelFull) {
		t.Fatal("expected BOTH full valid from 2/2/2/2")
	}
	m = MediaState{ASend: 3, ARecv: 3, BSend: 3, BRecv: 3}
	if ProposeValid(m, c, ua, domain.EscalationKindBoth, domain.MediaLevelFull) {
		t.Fatal("expected BOTH full invalid when already full")
	}
}
