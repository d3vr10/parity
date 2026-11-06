package queue

import (
	"time"

	matchingv1 "github.com/parity/parity/gen/go/parity/matching/v1"
	"github.com/parity/parity/services/matching/internal/domain"
	"github.com/parity/parity/services/matching/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const cooldownActiveCode = "COOLDOWN_ACTIVE"

func cooldownActiveStatus(retryAfter time.Duration) error {
	ms := retryAfter.Milliseconds()
	if ms < 0 {
		ms = 0
	}
	st := status.New(codes.FailedPrecondition, cooldownActiveCode)
	st, err := st.WithDetails(&matchingv1.CooldownActiveError{RetryAfterMs: ms})
	if err != nil {
		return status.Errorf(codes.FailedPrecondition, "%s retry_after_ms=%d", cooldownActiveCode, ms)
	}
	return st.Err()
}

func cooldownRetryAfter(now time.Time, until *time.Time) int64 {
	if until == nil || !now.Before(*until) {
		return 0
	}
	return until.Sub(now).Milliseconds()
}

func declineCooldownDuration(entry store.QueueEntry) time.Duration {
	sec := entry.DeclineCooldownSeconds
	if sec <= 0 {
		sec = domain.DefaultDeclineCooldownSeconds
	}
	return time.Duration(sec) * time.Second
}

func declineCooldownPolicyMs(entry store.QueueEntry) int64 {
	return declineCooldownDuration(entry).Milliseconds()
}
