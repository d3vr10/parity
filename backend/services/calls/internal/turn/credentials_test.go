package turn_test

import (
	"testing"
	"time"

	"github.com/parity/parity/services/calls/internal/turn"
)

func TestMintCredentialsDeterministicShape(t *testing.T) {
	user, cred, exp := turn.MintCredentials("secret", time.Hour)
	if user == "" || cred == "" {
		t.Fatal("expected non-empty credentials")
	}
	if exp.Before(time.Now()) {
		t.Fatal("expected future expiry")
	}
}
