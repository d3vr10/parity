package visibility

import (
	"context"
	"sync"
	"time"

	presencev1 "github.com/parity/parity/gen/go/parity/presence/v1"
	"github.com/google/uuid"
	"github.com/parity/parity/services/presence/internal/store"
	"github.com/parity/parity/services/presence/internal/valkey"
)

const maxTargets = 50

type Contacts interface {
	AreContacts(ctx context.Context, userA, userB uuid.UUID) (bool, error)
}

type Moderation interface {
	PairAllowed(ctx context.Context, userA, userB uuid.UUID) (bool, error)
}

type PrivacyFlags struct {
	ShowLastSeen bool
	ShowOnline   bool
}

type Privacy interface {
	Evaluate(ctx context.Context, viewer uuid.UUID, targets []uuid.UUID) (map[uuid.UUID]PrivacyFlags, error)
}

type Clock func() time.Time

type Metrics struct {
	LookupsTotal   int64
	FailClosedTotal int64
	ValkeyErrors   int64
}

type RateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	buckets map[uuid.UUID][]time.Time
}

func NewRateLimiter(perMinute int) *RateLimiter {
	if perMinute <= 0 {
		perMinute = 60
	}
	return &RateLimiter{
		limit:   perMinute,
		window:  time.Minute,
		buckets: make(map[uuid.UUID][]time.Time),
	}
}

func (r *RateLimiter) Allow(viewer uuid.UUID, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	cutoff := now.Add(-r.window)
	stamps := r.buckets[viewer]
	i := 0
	for _, t := range stamps {
		if t.After(cutoff) {
			stamps[i] = t
			i++
		}
	}
	stamps = stamps[:i]
	if len(stamps) >= r.limit {
		r.buckets[viewer] = stamps
		return false
	}
	stamps = append(stamps, now)
	r.buckets[viewer] = stamps
	return true
}

type Engine struct {
	PG          *store.Postgres
	VK          *valkey.Store
	Contacts    Contacts
	Moderation  Moderation
	Privacy     Privacy
	Clock       Clock
	RateLimiter *RateLimiter
	Metrics     *Metrics
}

func (e *Engine) hidden(target uuid.UUID) *presencev1.TargetStatus {
	return &presencev1.TargetStatus{
		TargetUserId: target.String(),
		Status:       presencev1.PresenceStatus_PRESENCE_STATUS_OFFLINE_OR_HIDDEN,
		LastSeen:     presencev1.LastSeenBucket_LAST_SEEN_BUCKET_UNSPECIFIED,
	}
}

func (e *Engine) now() time.Time {
	if e.Clock != nil {
		return e.Clock()
	}
	return time.Now()
}

func lastSeenBucket(seenAt, now time.Time) presencev1.LastSeenBucket {
	seenHour := seenAt.UTC().Truncate(time.Hour)
	nowUTC := now.UTC()
	nowHour := nowUTC.Truncate(time.Hour)
	if nowHour.Sub(seenHour) < time.Hour {
		return presencev1.LastSeenBucket_LAST_SEEN_BUCKET_RECENTLY
	}
	if seenAt.UTC().Year() == nowUTC.Year() && seenAt.UTC().YearDay() == nowUTC.YearDay() {
		return presencev1.LastSeenBucket_LAST_SEEN_BUCKET_TODAY
	}
	if nowHour.Sub(seenHour) <= 7*24*time.Hour {
		return presencev1.LastSeenBucket_LAST_SEEN_BUCKET_THIS_WEEK
	}
	return presencev1.LastSeenBucket_LAST_SEEN_BUCKET_UNSPECIFIED
}

func (e *Engine) failClosed(targets []uuid.UUID) []*presencev1.TargetStatus {
	if e.Metrics != nil {
		e.Metrics.FailClosedTotal++
	}
	out := make([]*presencev1.TargetStatus, len(targets))
	for i, t := range targets {
		out[i] = e.hidden(t)
	}
	return out
}

func (e *Engine) GetStatuses(ctx context.Context, viewer uuid.UUID, targetIDs []uuid.UUID) []*presencev1.TargetStatus {
	if e.Metrics != nil {
		e.Metrics.LookupsTotal++
	}
	if len(targetIDs) > maxTargets {
		return e.failClosed(targetIDs)
	}
	now := e.now()
	if e.RateLimiter != nil && !e.RateLimiter.Allow(viewer, now) {
		return e.failClosed(targetIDs)
	}

	viewerSettings, err := e.PG.GetSettings(ctx, viewer)
	if err != nil {
		return e.failClosed(targetIDs)
	}

	targetSettings, err := e.PG.GetSettingsBatch(ctx, targetIDs)
	if err != nil {
		return e.failClosed(targetIDs)
	}

	states, err := e.VK.MGetStates(ctx, targetIDs)
	if err != nil {
		if e.Metrics != nil {
			e.Metrics.ValkeyErrors++
		}
		return e.failClosed(targetIDs)
	}

	lastSeen, err := e.PG.GetLastSeenBatch(ctx, targetIDs)
	if err != nil {
		return e.failClosed(targetIDs)
	}

	var priv map[uuid.UUID]PrivacyFlags
	if e.Privacy != nil {
		priv, err = e.Privacy.Evaluate(ctx, viewer, targetIDs)
		if err != nil {
			return e.failClosed(targetIDs)
		}
	}

	out := make([]*presencev1.TargetStatus, len(targetIDs))
	for i, target := range targetIDs {
		out[i] = e.hidden(target)

		if target == viewer {
			continue
		}

		contact, err := e.Contacts.AreContacts(ctx, viewer, target)
		if err != nil {
			return e.failClosed(targetIDs)
		}
		if !contact {
			continue
		}

		allowed, err := e.Moderation.PairAllowed(ctx, viewer, target)
		if err != nil {
			return e.failClosed(targetIDs)
		}
		if !allowed {
			continue
		}

		ts := targetSettings[target]
		showOnline := viewerSettings.ShowOnline && ts.ShowOnline
		showLastSeen := viewerSettings.ShowLastSeen && ts.ShowLastSeen
		if priv != nil {
			if f, ok := priv[target]; ok {
				showOnline = f.ShowOnline
				showLastSeen = f.ShowLastSeen
			} else {
				showOnline, showLastSeen = false, false
			}
		}

		state := states[target]
		if showOnline && state == valkey.StateOnline {
			out[i].Status = presencev1.PresenceStatus_PRESENCE_STATUS_ONLINE
		}

		if showLastSeen {
			if seen, ok := lastSeen[target]; ok {
				if b := lastSeenBucket(seen, now); b != presencev1.LastSeenBucket_LAST_SEEN_BUCKET_UNSPECIFIED {
					out[i].LastSeen = b
				}
			}
		}
	}
	return out
}
