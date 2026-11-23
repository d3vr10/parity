package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLivenessIgnoresDependencies(t *testing.T) {
	h := HTTPHandler(func(context.Context) error { return errors.New("db down") })
	for _, path := range []string{"/healthz", "/livez"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: got %d", path, rec.Code)
		}
	}
}

func TestReadinessFailsWhenCheckFails(t *testing.T) {
	h := HTTPHandler(func(context.Context) error { return errors.New("db down") })
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestCombineStopsOnFirstError(t *testing.T) {
	fn := Combine(
		Named{Name: "postgres", Fn: func(context.Context) error { return errors.New("refused") }},
		Named{Name: "valkey", Fn: func(context.Context) error { return nil }},
	)
	err := fn(context.Background())
	if err == nil || err.Error() != "postgres: refused" {
		t.Fatalf("got %v", err)
	}
}
