package username_test

import (
	"testing"

	"github.com/parity/parity/services/profiles/internal/username"
)

func TestNormalizeValid(t *testing.T) {
	got, err := username.Normalize("Cool_User.1")
	if err != nil || got != "cool_user.1" {
		t.Fatalf("got=%q err=%v", got, err)
	}
}

func TestNormalizeRejects(t *testing.T) {
	cases := []string{"ab", "_abc", "admin", "a..b", "a b", ".abc", "abc.", "toolongusernamethat exceeds"}
	for _, c := range cases {
		if _, err := username.Normalize(c); err == nil {
			t.Fatalf("expected error for %q", c)
		}
	}
}
