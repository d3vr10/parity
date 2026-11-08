package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/parity/parity/services/calls/internal/domain"
)

// ExpiredEscalationRow is returned for telemetry/notifications after expiry.
type ExpiredEscalationRow struct {
	ID    uuid.UUID
	Kind  string
	Level int
}

// ExpireStaleEscalations marks pending proposals older than the TTL as expired and returns rows.
func (p *Postgres) ExpireStaleEscalations(ctx context.Context, callID uuid.UUID, now time.Time) ([]ExpiredEscalationRow, error) {
	ttl := int(domain.EscalationProposalTTL.Seconds())
	rows, err := p.pool.Query(ctx, `
		UPDATE call_escalations SET state = $2, resolved_at = $3
		WHERE call_id = $1 AND state = $4
		AND created_at + ($5 * interval '1 second') < $3
		RETURNING id, kind, level`,
		callID, domain.EscalationExpired, now, domain.EscalationPending, ttl)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ExpiredEscalationRow
	for rows.Next() {
		var r ExpiredEscalationRow
		if err := rows.Scan(&r.ID, &r.Kind, &r.Level); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
