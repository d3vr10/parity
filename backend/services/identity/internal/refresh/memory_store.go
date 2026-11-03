package refresh

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
)

type memoryStore struct {
	mu       sync.Mutex
	families map[uuid.UUID]familyState
	tokens   map[string]memToken
}

type familyState struct {
	userID   uuid.UUID
	revoked  bool
}

type memToken struct {
	id        uuid.UUID
	familyID  uuid.UUID
	userID    uuid.UUID
	expiresAt time.Time
	replaced  bool
}

func NewMemoryStore() Store {
	return &memoryStore{
		families: make(map[uuid.UUID]familyState),
		tokens:   make(map[string]memToken),
	}
}

func (m *memoryStore) CreateFamily(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	_ = ctx
	id := uuid.New()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.families[id] = familyState{userID: userID}
	return id, nil
}

func (m *memoryStore) InsertToken(ctx context.Context, familyID, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) (uuid.UUID, error) {
	_ = ctx
	id := uuid.New()
	key := string(tokenHash)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tokens[key] = memToken{id: id, familyID: familyID, userID: userID, expiresAt: expiresAt}
	return id, nil
}

func (m *memoryStore) LookupToken(ctx context.Context, tokenHash []byte) (TokenRecord, error) {
	_ = ctx
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tokens[string(tokenHash)]
	if !ok {
		return TokenRecord{}, ErrInvalidToken
	}
	return TokenRecord{
		ID:        t.id,
		FamilyID:  t.familyID,
		UserID:    t.userID,
		ExpiresAt: t.expiresAt,
		Replaced:  t.replaced,
	}, nil
}

func (m *memoryStore) MarkReplaced(ctx context.Context, tokenID, replacementID uuid.UUID) error {
	_ = ctx
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, t := range m.tokens {
		if t.id == tokenID {
			t.replaced = true
			m.tokens[k] = t
			return nil
		}
	}
	return ErrInvalidToken
}

func (m *memoryStore) RevokeFamily(ctx context.Context, familyID uuid.UUID) error {
	_ = ctx
	m.mu.Lock()
	defer m.mu.Unlock()
	f := m.families[familyID]
	f.revoked = true
	m.families[familyID] = f
	return nil
}

func (m *memoryStore) IsFamilyRevoked(ctx context.Context, familyID uuid.UUID) (bool, error) {
	_ = ctx
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.families[familyID].revoked, nil
}
