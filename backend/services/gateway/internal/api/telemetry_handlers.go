package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
)

func (h *Handler) mintTelemetryToken(w http.ResponseWriter, r *http.Request, userID string) {
	if h.Telemetry == nil {
		http.Error(w, "telemetry disabled", http.StatusServiceUnavailable)
		return
	}
	if !h.Telemetry.AllowMint(userID) {
		http.Error(w, "rate limited", http.StatusTooManyRequests)
		return
	}
	raw, exp, err := h.Telemetry.Mint()
	if err != nil {
		http.Error(w, "token mint failed", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token":      raw,
		"expires_at": exp.UTC().Format(time.RFC3339),
	})
}

func (h *Handler) verifyTelemetryToken(w http.ResponseWriter, r *http.Request) {
	if h.Telemetry == nil {
		http.Error(w, "telemetry disabled", http.StatusServiceUnavailable)
		return
	}
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		http.Error(w, "authorization required", http.StatusUnauthorized)
		return
	}
	raw := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
	if err := h.Telemetry.Verify(raw); err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) reportQualitySummary(w http.ResponseWriter, r *http.Request, userID, callID string) {
	var body struct {
		InterruptionCount int    `json:"interruption_count"`
		PacketLossBucket  string `json:"packet_loss_bucket"`
		IcePath           string `json:"ice_path"`
		SetupTimeBucket   string `json:"setup_time_bucket"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	_, err := h.Calls.ReportQualitySummary(r.Context(), &callsv1.ReportQualitySummaryRequest{
		CallId:            callID,
		UserId:            userID,
		InterruptionCount: int32(body.InterruptionCount),
		PacketLossBucket:  body.PacketLossBucket,
		IcePath:           body.IcePath,
		SetupTimeBucket:   body.SetupTimeBucket,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
