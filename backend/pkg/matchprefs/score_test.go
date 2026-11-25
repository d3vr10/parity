package matchprefs

import "testing"

func TestPairOK_openAndLanguage(t *testing.T) {
	a := Snapshot{PrimaryIntent: IntentOpen, MatchWith: MatchAnyone, Gender: GenderUnspecified, Languages: []string{"en"}}
	b := Snapshot{PrimaryIntent: IntentChitchat, MatchWith: MatchAnyone, Gender: GenderUnspecified, Languages: []string{"es"}}
	if PairOK(a, b, 0, StageExact, StageExact) {
		t.Fatal("no shared language")
	}
	b.Languages = []string{"en"}
	if !PairOK(a, b, 0, StageExact, StageExact) {
		t.Fatal("open + shared language should pair at exact")
	}
}

func TestPairOK_noWideLeak(t *testing.T) {
	a := Snapshot{PrimaryIntent: IntentDeepTalks, MatchWith: MatchAnyone, Gender: GenderUnspecified, Languages: []string{"en"}}
	b := Snapshot{PrimaryIntent: IntentDatingRomantic, MatchWith: MatchAnyone, Gender: GenderUnspecified, Languages: []string{"en"}}
	// Dating gate fails hard.
	if PairOK(a, b, 0, StageAnyone, StageAnyone) {
		t.Fatal("dating mismatch")
	}
	b.PrimaryIntent = IntentFriendship
	// Strict A at exact should not match unrelated B even if B is at anyone.
	if PairOK(a, b, 0, StageExact, StageAnyone) {
		t.Fatal("must not widen strict user because partner waited longer")
	}
}

func TestPairRankPrefersWait(t *testing.T) {
	a := Snapshot{PrimaryIntent: IntentOpen, Languages: []string{"en"}}
	b := Snapshot{PrimaryIntent: IntentOpen, Languages: []string{"en"}}
	low := PairRankScore(a, b, 5, 5)
	high := PairRankScore(a, b, 60, 60)
	if high <= low {
		t.Fatal("longer wait should rank higher")
	}
}

func TestNormalizeStringSlice_nilIsNonempty(t *testing.T) {
	out := NormalizeStringSlice(nil)
	if out == nil {
		t.Fatal("expected non-nil empty slice")
	}
	if len(out) != 0 {
		t.Fatalf("len=%d", len(out))
	}
}