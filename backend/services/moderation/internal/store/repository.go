package store

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type SafetyRecord struct {
	State          string
	CooldownUntil  *time.Time
}

type Repository interface {
	PairAllowed(ctx context.Context, userA, userB uuid.UUID, now time.Time) (bool, error)
	CreateBlock(ctx context.Context, blocker, blocked uuid.UUID) error
	InsertReport(ctx context.Context, reporter, reported uuid.UUID, category string, at time.Time) error
	GetSafety(ctx context.Context, userID uuid.UUID) (SafetyRecord, error)
	SetSafety(ctx context.Context, userID uuid.UUID, state string, cooldownUntil *time.Time, at time.Time) error
	EnqueueUserExcluded(ctx context.Context, userID uuid.UUID, at time.Time) error
}
