package lifecycle

import (
	"context"

	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	"github.com/parity/parity/services/calls/internal/metrics"
)

func escalationKindLabel(k string) string {
	switch k {
	case "offer":
		return "offer"
	case "request":
		return "request"
	case "both":
		return "both"
	default:
		return "unspecified"
	}
}

func recordEscalation(ctx context.Context, kind, outcome string, level int) {
	metrics.RecordEscalation(ctx, escalationKindLabel(kind), level, outcome)
}

func protoKindLabel(k callsv1.EscalationKind) string {
	switch k {
	case callsv1.EscalationKind_ESCALATION_KIND_OFFER:
		return "offer"
	case callsv1.EscalationKind_ESCALATION_KIND_REQUEST:
		return "request"
	case callsv1.EscalationKind_ESCALATION_KIND_BOTH:
		return "both"
	default:
		return "unspecified"
	}
}
