package telemetrytoken

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestMintVerify(t *testing.T) {
	s := New("dev-secret", time.Minute)
	raw, exp, err := s.Mint()
	if err != nil {
		t.Fatal(err)
	}
	if time.Until(exp) < 30*time.Second {
		t.Fatal("expiry too soon")
	}
	if err := s.Verify(raw); err != nil {
		t.Fatal(err)
	}
}

func TestRejectsWrongAudience(t *testing.T) {
	s := New("dev-secret", time.Minute)
	claims := jwt.RegisteredClaims{
		Issuer:    Issuer,
		Audience:  jwt.ClaimStrings{"other"},
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	raw, err := tok.SignedString([]byte("dev-secret"))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(raw); err == nil {
		t.Fatal("expected audience reject")
	}
}

func TestRejectsUserAccessShape(t *testing.T) {
	s := New("dev-secret", time.Minute)
	claims := jwt.RegisteredClaims{
		Issuer:    "parity-identity",
		Subject:   "user-1",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	raw, err := tok.SignedString([]byte("dev-secret"))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(raw); err == nil {
		t.Fatal("expected identity token reject")
	}
}

func TestMintRateLimit(t *testing.T) {
	s := New("dev-secret", time.Minute)
	s.max = 2
	if !s.AllowMint("u") || !s.AllowMint("u") {
		t.Fatal("first two should pass")
	}
	if s.AllowMint("u") {
		t.Fatal("third should fail")
	}
}
