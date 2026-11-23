package store

import "testing"

func TestSocialDisplayLabel(t *testing.T) {
	u := "alice"
	dn := "Alice A"
	tests := []struct {
		name string
		p    Profile
		want string
	}{
		{"display_name", Profile{DisplayName: &dn, Username: &u}, "Alice A"},
		{"username", Profile{Username: &u}, "alice"},
		{"empty", Profile{}, "Someone"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := SocialDisplayLabel(tc.p); got != tc.want {
				t.Fatalf("SocialDisplayLabel() = %q, want %q", got, tc.want)
			}
		})
	}
}