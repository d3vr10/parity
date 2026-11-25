package outbox

import (
	"context"
	"log/slog"

	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
	eventsv1 "github.com/parity/parity/gen/go/parity/events/v1"
	"github.com/parity/parity/services/calls/internal/store"
	"google.golang.org/protobuf/proto"
)

type Relay struct {
	Store *store.Postgres
	Chat  chatv1.ChatServiceClient
	Log   *slog.Logger
}

func (r *Relay) PublishBatch(ctx context.Context) (int, error) {
	if r.Store == nil || r.Chat == nil {
		return 0, nil
	}
	rows, err := r.Store.FetchUnpublishedOutbox(ctx, 20)
	if err != nil {
		return 0, err
	}
	published := 0
	for _, row := range rows {
		switch row.EventType {
		case "MutualLikeConfirmed":
			var ev eventsv1.MutualLikeConfirmed
			if err := proto.Unmarshal(row.Payload, &ev); err != nil {
				r.Log.Error("outbox decode", "id", row.ID, "err", err)
				continue
			}
			_, err := r.Chat.EnsureThreadFromMutualLike(ctx, &chatv1.EnsureThreadFromMutualLikeRequest{
				CallId:         ev.GetCallId(),
				UserA:          ev.GetUserLow(),
				UserB:          ev.GetUserHigh(),
				IdempotencyKey: row.IdempotencyKey,
				SourceLow:      ev.GetSourceLow(),
				SourceHigh:     ev.GetSourceHigh(),
			})
			if err != nil {
				r.Log.Error("ensure chat thread", "call_id", ev.GetCallId(), "err", err)
				continue
			}
		default:
			r.Log.Warn("unknown outbox event", "type", row.EventType)
		}
		if err := r.Store.MarkOutboxPublished(ctx, row.ID); err != nil {
			r.Log.Error("mark outbox published", "id", row.ID, "err", err)
			continue
		}
		published++
	}
	return published, nil
}
