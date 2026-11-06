package store_test

import (
	"testing"
	"time"

	"github.com/parity/parity/services/matching/internal/domain"
)

func TestPairSuppressionPeriodPlaceholder(t *testing.T) {
	if domain.PairSuppressionPeriod != 30*time.Minute {
		t.Fatalf("pair suppression placeholder want 30m got %v", domain.PairSuppressionPeriod)
	}
}
