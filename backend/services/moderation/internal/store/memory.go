package store

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/parity/parity/services/moderation/internal/safety"
)

type Memory struct {
	mu      sync.Mutex
	blocks  map[uuid.UUID]map[uuid.UUID]struct{}
	safety  map[uuid.UUID]SafetyRecord
	reports []reportRow
	events  []string
}

type reportRow struct {
	reporter, reported uuid.UUID
	category           string
}

func NewMemory() *Memory {
	return &Memory{
		blocks: make(map[uuid.UUID]map[uuid.UUID]struct{}),
		safety: make(map[uuid.UUID]SafetyRecord),
	}
}

func (m *Memory) Events() []string { return append([]string(nil), m.events...) }

func (m *Memory) PairAllowed(ctx context.Context, userA, userB uuid.UUID, now time.Time) (bool, error) {
	_ = ctx
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isBlocked(userA, userB) {
		return false, nil
	}
	if !m.eligibleLocked(userA, now) || !m.eligibleLocked(userB, now) {
		return false, nil
	}
	return true, nil
}

func (m *Memory) eligibleLocked(userID uuid.UUID, now time.Time) bool {
	rec := m.safety[userID]
	if rec.State == "" {
		rec.State = safety.StateClear
	}
	if rec.State == safety.StateCooldown && rec.CooldownUntil != nil && now.After(*rec.CooldownUntil) {
		rec.State = safety.StateClear
		rec.CooldownUntil = nil
		m.safety[userID] = rec
	}
	return safety.MatchEligible(rec.State, rec.CooldownUntil, now)
}

func (m *Memory) isBlocked(a, b uuid.UUID) bool {
	if m.blocks[a] != nil {
		if _, ok := m.blocks[a][b]; ok {
			return true
		}
	}
	if m.blocks[b] != nil {
		if _, ok := m.blocks[b][a]; ok {
			return true
		}
	}
	return false
}

func (m *Memory) CreateBlock(ctx context.Context, blocker, blocked uuid.UUID) error {
	_ = ctx
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.blocks[blocker] == nil {
		m.blocks[blocker] = make(map[uuid.UUID]struct{})
	}
	m.blocks[blocker][blocked] = struct{}{}
	m.events = append(m.events, "BlockCreated")
	return nil
}

func (m *Memory) InsertReport(ctx context.Context, reporter, reported uuid.UUID, category string, at time.Time) error {
	_ = ctx
	_ = at
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reports = append(m.reports, reportRow{reporter: reporter, reported: reported, category: category})
	return nil
}

func (m *Memory) GetSafety(ctx context.Context, userID uuid.UUID) (SafetyRecord, error) {
	_ = ctx
	m.mu.Lock()
	defer m.mu.Unlock()
	rec := m.safety[userID]
	if rec.State == "" {
		rec.State = safety.StateClear
	}
	return rec, nil
}

func (m *Memory) SetSafety(ctx context.Context, userID uuid.UUID, state string, cooldownUntil *time.Time, at time.Time) error {
	_ = ctx
	_ = at
	m.mu.Lock()
	defer m.mu.Unlock()
	m.safety[userID] = SafetyRecord{State: state, CooldownUntil: cooldownUntil}
	return nil
}

func (m *Memory) EnqueueUserExcluded(ctx context.Context, userID uuid.UUID, at time.Time) error {
	_ = ctx
	_ = userID
	_ = at
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "UserExcluded")
	return nil
}
