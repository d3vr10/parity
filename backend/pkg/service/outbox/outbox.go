package outbox

import (
	"context"
	"time"
)

// Event is a row waiting for delivery to downstream consumers.
type Event struct {
	ID        string
	Type      string
	Payload   []byte
	CreatedAt time.Time
}

// Store persists outbox events in the producer's database.
type Store interface {
	Insert(ctx context.Context, eventType string, payload []byte, idempotencyKey string) (Event, error)
	MarkPublished(ctx context.Context, id string) error
}

// Poller delivers unpublished events to a handler (one process per producer in the pilot).
type Poller struct {
	Store   Store
	Handler func(context.Context, Event) error
	Every   time.Duration
}

// Run blocks until ctx is cancelled. Store listing is implemented per service with sqlc later.
func (p *Poller) Run(ctx context.Context) error {
	if p.Every <= 0 {
		p.Every = time.Second
	}
	ticker := time.NewTicker(p.Every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			// No-op until services wire sqlc-backed listing.
		}
	}
}
