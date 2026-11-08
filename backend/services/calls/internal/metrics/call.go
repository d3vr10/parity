package metrics

import (
	"context"
	"sync"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

const meterName = "parity.calls"

var (
	meterOnce     sync.Once
	meter         metric.Meter
	escalations   metric.Int64Counter
	levelLowered  metric.Int64Counter
	sdpGuard      metric.Int64Counter
	peerExit      metric.Int64Counter
)

func initMeters() {
	meterOnce.Do(func() {
		meter = otel.Meter(meterName)
		var err error
		escalations, err = meter.Int64Counter("call_escalations_total",
			metric.WithDescription("Call escalation events by kind, level, and outcome"))
		if err != nil {
			panic(err)
		}
		levelLowered, err = meter.Int64Counter("call_level_lowered_total",
			metric.WithDescription("Call media level lower events by direction"))
		if err != nil {
			panic(err)
		}
		sdpGuard, err = meter.Int64Counter("call_sdp_guard_rejections_total",
			metric.WithDescription("SDP messages dropped by media-level guard"))
		if err != nil {
			panic(err)
		}
		peerExit, err = meter.Int64Counter("call_peer_exit_total",
			metric.WithDescription("Peer signaling exit events (explicit, dropped, recovered)"))
		if err != nil {
			panic(err)
		}
	})
}

// RecordEscalation records kind (offer|request|both), level (2|3), outcome (proposed|accepted|declined|expired|cancelled).
func RecordEscalation(ctx context.Context, kind string, level int, outcome string) {
	initMeters()
	escalations.Add(ctx, 1,
		metric.WithAttributes(
			attribute.String("kind", kind),
			attribute.Int("level", level),
			attribute.String("outcome", outcome),
		),
	)
}

func RecordLevelLowered(ctx context.Context, direction string) {
	initMeters()
	levelLowered.Add(ctx, 1, metric.WithAttributes(attribute.String("direction", direction)))
}

func RecordSDPGuardRejection(ctx context.Context) {
	initMeters()
	sdpGuard.Add(ctx, 1)
}

// RecordPeerExit records explicit|dropped|recovered (neutral; no user ids).
func RecordPeerExit(ctx context.Context, kind string) {
	initMeters()
	peerExit.Add(ctx, 1, metric.WithAttributes(attribute.String("kind", kind)))
}
