package queuerealtime

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/parity/parity/pkg/queuevalkey"
)

// RunSubscriber forwards matching queue Valkey notifications to connected browsers.
func RunSubscriber(ctx context.Context, vk *queuevalkey.Client, hub *Hub, log *slog.Logger) {
	if vk == nil || hub == nil {
		return
	}
	sub := vk.Subscribe(ctx)
	if sub == nil {
		return
	}
	defer sub.Close()
	ch := sub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			var evt queuevalkey.NotifyEvent
			if err := json.Unmarshal([]byte(msg.Payload), &evt); err != nil {
				if log != nil {
					log.Debug("queue notify decode", "err", err)
				}
				continue
			}
			if evt.UserID == "" || len(evt.Status) == 0 {
				continue
			}
			hub.NotifyRaw(evt.UserID, evt.Status)
		}
	}
}
