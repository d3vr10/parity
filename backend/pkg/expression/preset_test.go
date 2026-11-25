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

func TestPairCompatiblePerPerson(t *testing.T) {
	maxExact := MaxLevelDistanceForStage(0)
	maxRel := MaxLevelDistanceForStage(1)
	// Both exact: voice vs text fails.
	if PairCompatible(LevelVoice, LevelVoice, LevelText, LevelText, maxExact, maxExact) {
		t.Fatal("expected exact mismatch")
	}
	// One related, one exact still fails for the exact user.
	if PairCompatible(LevelVoice, LevelVoice, LevelText, LevelText, maxExact, maxRel) {
		t.Fatal("strict user must not be pulled wide by partner")
	}
	// Both related: gap 1 ok.
	if !PairCompatible(LevelVoice, LevelVoice, LevelText, LevelText, maxRel, maxRel) {
		t.Fatal("expected related match")
	}
}

func TestMaxShortfallMirrorsStages(t *testing.T) {
	wait10 := 10 * time.Second
	wait20 := 20 * time.Second
	if MaxShortfallForWait(wait10, true) != 0 {
		t.Fatal("exact window")
	}
	if MaxShortfallForWait(wait20, true) != 1 {
		t.Fatal("related window")
	}
	if MaxShortfallForWait(wait20, false) != 0 {
		t.Fatal("strict off")
	}
}