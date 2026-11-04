package ws

import (
	"sync"
	"time"
)

// userLimiter caps signaling frames per user (sliding window).
type userLimiter struct {
	mu      sync.Mutex
	window  time.Duration
	max     int
	entries map[string][]time.Time
}

func newUserLimiter(max int, window time.Duration) *userLimiter {
	return &userLimiter{
		window:  window,
		max:     max,
		entries: make(map[string][]time.Time),
	}
}

func (l *userLimiter) allow(userID string) bool {
	if userID == "" {
		return true
	}
	now := time.Now()
	cutoff := now.Add(-l.window)
	l.mu.Lock()
	defer l.mu.Unlock()
	stamps := l.entries[userID]
	i := 0
	for _, t := range stamps {
		if t.After(cutoff) {
			stamps[i] = t
			i++
		}
	}
	stamps = stamps[:i]
	if len(stamps) >= l.max {
		l.entries[userID] = stamps
		return false
	}
	stamps = append(stamps, now)
	l.entries[userID] = stamps
	return true
}
