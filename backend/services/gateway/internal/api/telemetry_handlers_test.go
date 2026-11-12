package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/parity/parity/services/gateway/internal/telemetrytoken"
)

func TestVerifyTelemetryToken(t *testing.T) {
	svc := telemetrytoken.New("secret", time.Minute)
	h := &Handler{Telemetry: svc}

	raw, _, err := svc.Mint()
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/v1/telemetry/verify", nil)
	req.Header.Set("Authorization", "Bearer "+raw)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}

	unauth := httptest.NewRequest(http.MethodGet, "/v1/telemetry/verify", nil)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, unauth)
	if rec2.Code != http.StatusUnauthorized {
		t.Fatalf("unauth got %d", rec2.Code)
	}

	wrongAud, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    telemetrytoken.Issuer,
		Audience:  jwt.ClaimStrings{"nope"},
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
	}).SignedString([]byte("secret"))
	req3 := httptest.NewRequest(http.MethodGet, "/v1/telemetry/verify", nil)
	req3.Header.Set("Authorization", "Bearer "+wrongAud)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusUnauthorized {
		t.Fatalf("wrong aud got %d", rec3.Code)
	}
}

func TestMintTelemetryTokenUnauthorized(t *testing.T) {
	h := &Handler{Telemetry: telemetrytoken.New("secret", time.Minute)}
	req := httptest.NewRequest(http.MethodPost, "/v1/telemetry/token", strings.NewReader("{}"))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable && rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d", rec.Code)
	}
}
