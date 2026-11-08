package matchprefs

import "testing"

func TestPairOK_emptyPrefsMatch(t *testing.T) {
	a := Snapshot{PrimaryIntent: IntentChitchat, MatchWith: MatchAnyone, Gender: GenderUnspecified}
	b := Snapshot{PrimaryIntent: IntentChitchat, MatchWith: "", Gender: GenderUnspecified}
	if !PairOK(a, b, false, false) {
		t.Fatal("two unspecified users should pair immediately")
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
