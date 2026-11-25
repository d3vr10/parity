# ADR-0009: Browser WebRTC telemetry (OpenTelemetry)

Status: accepted (Stage 0)  
Date: 2026-11-11  
Numbering: historical. Later accepted records are 0001–0003; 0004–0008 unused. Do not renumber this file.

## Context

WebRTC media is peer-to-peer. Backend services never see live jitter, loss, or frame rate. Teams already run Prometheus / Grafana / Jaeger and do not want a separate call dashboard. Browser telemetry must arrive as OpenTelemetry (OTLP).

Library code lives in the private repo [d3vr10/otel-webrtc](https://github.com/d3vr10/otel-webrtc). Parity is a consumer: it supplies `headers()` from `POST /v1/telemetry/token` and a quality summary RPC. The SDK does not know about Parity.

## Decision

Parity browsers emit `webrtc.*` metrics (and opt-in traces) over OTLP/HTTP JSON to an edge that only accepts those paths, then an OpenTelemetry Collector.

```
browser  --token-->  Nginx :4318  -->  Collector
                                      |--> Prometheus :9090  --> Grafana :3000 (folder Parity / Parity WebRTC)
                                      |--> Jaeger :16686     (traces pipeline only)
```

### Stage 0

- App depends on `otel-webrtc` (`file:../../otel-webrtc` until publish).
- Dedicated gateway JWT (`aud=otel-webrtc`, ~5 min, **no user id**), passed as `Authorization` via `headers()`.
- Collector + Prometheus + Grafana + Jaeger in compose.
- Traces on whenever metrics are enabled. Span `webrtc.peer_connection`. `webrtc.call.id` is traces-only.
- Settings toggle; default on; off means no export.
- Share the existing `getStats()` poll in `webrtc-call.ts` (do not double-poll).
- End-of-call quality summary goes to the **calls** service over the authenticated API, not OTLP.
- Metric temporality: **delta**. Prometheus scrapes the collector exporter (not browser OTLP directly).
- Alerts: `deploy/otel/alerts.yml` (ICE failures, failed-attempt ratio, interruptions).

### Privacy (hard)

Never on metrics: user IDs, call IDs, usernames, IPs, ports, SDP, location, free text.

Allowed attributes only: `webrtc.media.kind`, `webrtc.rtp.direction`, `webrtc.ice.path`, `webrtc.ice.relay.protocol`, `webrtc.rtp.codec`, `webrtc.quality_limitation.reason`, `webrtc.connection.outcome`, `error.type`, `user_agent.name` (chrome|firefox|safari|other).

`webrtc.call.id` is traces-only.

Client telemetry is advisory: not used for safety, moderation, or billing.

### Metric names

See the otel-webrtc brief section 6. Namespace `webrtc.*` is ours until official OTel conventions exist.

## Consequences

- Nginx (or equivalent) is required in front of the collector; browsers are untrusted writers.
- Quality adaptation in the call path stays independent of export; export failures must never throw into the call.
- Stage 1 (standalone npm package, OTel JS SIG) does not start until the extraction gate is met.

## Deferred

Playwright, Pion failure drills, location/ASN, ratings k-anonymity, public SDK.
