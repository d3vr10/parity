package expression

import (
	"testing"
	"time"
)

func TestOfferShortfall(t *testing.T) {
	if OfferShortfall(LevelVoice, LevelText) != 1 {
		t.Fatal("voice want vs text offer")
	}
	if OfferShortfall(LevelText, LevelFull) != 0 {
		t.Fatal("text want vs full offer")
	}
}

func TestPairCompatibleRelaxation(t *testing.T) {
	wait10 := 10 * time.Second
	wait20 := 20 * time.Second
	wait40 := 40 * time.Second

	// Strict: voice want, text offer fails at 10s.
	if PairCompatible(LevelVoice, LevelVoice, LevelText, LevelText, wait10, wait10, true, true) {
		t.Fatal("expected strict mismatch")
	}
	// At 20s, one step short allowed.
	if !PairCompatible(LevelVoice, LevelVoice, LevelText, LevelText, wait20, wait20, true, true) {
		t.Fatal("expected relaxed match at 20s")
	}
	// Relaxation off stays strict even at 40s.
	if PairCompatible(LevelVoice, LevelVoice, LevelText, LevelText, wait40, wait40, false, false) {
		t.Fatal("expected no match with relaxation disabled")
	}
}
