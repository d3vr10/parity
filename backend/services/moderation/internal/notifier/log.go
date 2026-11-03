package notifier

import (
	"context"
	"log/slog"
)

type Notifier interface {
	NotifyModerationAction(ctx context.Context, userID, reason string) error
}

type Log struct {
	Log *slog.Logger
}

func (l *Log) NotifyModerationAction(ctx context.Context, userID, reason string) error {
	_ = ctx
	l.Log.Warn("moderation action required", "user_id", userID, "reason", reason)
	return nil
}
