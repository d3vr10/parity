package moderation

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/parity/parity/services/moderation/internal/notifier"
	"github.com/parity/parity/services/moderation/internal/safety"
	"github.com/parity/parity/services/moderation/internal/store"
)

type Service struct {
	Store    store.Repository
	Notify   notifier.Notifier
	Severe   map[string]struct{}
	Cooldown time.Duration
}

func NewService(st store.Repository, n notifier.Notifier) *Service {
	severe := parseCategories(os.Getenv("PARITY_MODERATION_SEVERE_CATEGORIES"))
	if len(severe) == 0 {
		severe = map[string]struct{}{"threats": {}, "severe": {}}
	}
	cd := 24 * time.Hour
	if v := os.Getenv("PARITY_MODERATION_COOLDOWN"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cd = d
		}
	}
	return &Service{Store: st, Notify: n, Severe: severe, Cooldown: cd}
}

func parseCategories(raw string) map[string]struct{} {
	out := make(map[string]struct{})
	for _, p := range strings.Split(raw, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out[p] = struct{}{}
		}
	}
	return out
}

func (s *Service) PairAllowed(ctx context.Context, userA, userB uuid.UUID) (bool, error) {
	if userA == uuid.Nil || userB == uuid.Nil || userA == userB {
		return false, nil
	}
	return s.Store.PairAllowed(ctx, userA, userB, time.Now())
}

func (s *Service) CreateBlock(ctx context.Context, blocker, blocked uuid.UUID) error {
	if blocker == uuid.Nil || blocked == uuid.Nil || blocker == blocked {
		return fmt.Errorf("invalid block pair")
	}
	return s.Store.CreateBlock(ctx, blocker, blocked)
}

func (s *Service) CreateReport(ctx context.Context, reporter, reported uuid.UUID, category string) (string, error) {
	if reporter == uuid.Nil || reported == uuid.Nil || reporter == reported {
		return "", fmt.Errorf("invalid report")
	}
	if category == "" {
		return "", fmt.Errorf("category required")
	}
	now := time.Now()
	if err := s.Store.InsertReport(ctx, reporter, reported, category, now); err != nil {
		return "", err
	}
	state, err := s.Store.GetSafety(ctx, reported)
	if err != nil {
		return "", err
	}
	if safety.IsSevere(category, s.Severe) {
		return s.applyExcluded(ctx, reported, "severe report category", now)
	}
	if state.State == safety.StateCooldown {
		return s.applyExcluded(ctx, reported, "repeat signal during cooldown", now)
	}
	if state.State == safety.StateExcluded {
		return safety.StateExcluded, nil
	}
	until := now.Add(s.Cooldown)
	if err := s.Store.SetSafety(ctx, reported, safety.StateCooldown, &until, now); err != nil {
		return "", err
	}
	_ = s.Notify.NotifyModerationAction(ctx, reported.String(), "entered cooldown")
	return safety.StateCooldown, nil
}

func (s *Service) applyExcluded(ctx context.Context, userID uuid.UUID, reason string, now time.Time) (string, error) {
	if err := s.Store.SetSafety(ctx, userID, safety.StateExcluded, nil, now); err != nil {
		return "", err
	}
	if err := s.Store.EnqueueUserExcluded(ctx, userID, now); err != nil {
		return "", err
	}
	_ = s.Notify.NotifyModerationAction(ctx, userID.String(), reason)
	return safety.StateExcluded, nil
}
