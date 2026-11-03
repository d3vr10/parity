package refresh

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidToken   = errors.New("invalid refresh token")
	ErrReuseDetected  = errors.New("refresh token reuse detected")
	ErrFamilyRevoked  = errors.New("refresh family revoked")
)

type TokenRecord struct {
	ID        uuid.UUID
	FamilyID  uuid.UUID
	UserID    uuid.UUID
	ExpiresAt time.Time
	Replaced  bool
}

type Store interface {
	CreateFamily(ctx context.Context, userID uuid.UUID) (uuid.UUID, error)
	InsertToken(ctx context.Context, familyID, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) (uuid.UUID, error)
	LookupToken(ctx context.Context, tokenHash []byte) (TokenRecord, error)
	MarkReplaced(ctx context.Context, tokenID, replacementID uuid.UUID) error
	RevokeFamily(ctx context.Context, familyID uuid.UUID) error
	IsFamilyRevoked(ctx context.Context, familyID uuid.UUID) (bool, error)
}

type Service struct {
	Store Store
	TTL   time.Duration
}

func (s *Service) Issue(ctx context.Context, userID uuid.UUID) (raw string, err error) {
	if s.TTL <= 0 {
		s.TTL = 30 * 24 * time.Hour
	}
	familyID, err := s.Store.CreateFamily(ctx, userID)
	if err != nil {
		return "", err
	}
	return s.issueInFamily(ctx, familyID, userID)
}

func (s *Service) Rotate(ctx context.Context, raw string) (newRaw string, userID uuid.UUID, err error) {
	hash := hashToken(raw)
	rec, err := s.Store.LookupToken(ctx, hash)
	if err != nil {
		return "", uuid.Nil, ErrInvalidToken
	}
	if time.Now().After(rec.ExpiresAt) {
		return "", uuid.Nil, ErrInvalidToken
	}
	revoked, err := s.Store.IsFamilyRevoked(ctx, rec.FamilyID)
	if err != nil {
		return "", uuid.Nil, err
	}
	if revoked {
		return "", uuid.Nil, ErrFamilyRevoked
	}
	if rec.Replaced {
		_ = s.Store.RevokeFamily(ctx, rec.FamilyID)
		return "", uuid.Nil, ErrReuseDetected
	}
	newRaw, newID, err := s.issueInFamilyWithID(ctx, rec.FamilyID, rec.UserID)
	if err != nil {
		return "", uuid.Nil, err
	}
	if err := s.Store.MarkReplaced(ctx, rec.ID, newID); err != nil {
		return "", uuid.Nil, err
	}
	return newRaw, rec.UserID, nil
}

func (s *Service) issueInFamily(ctx context.Context, familyID, userID uuid.UUID) (string, error) {
	raw, _, err := s.issueInFamilyWithID(ctx, familyID, userID)
	return raw, err
}

func (s *Service) issueInFamilyWithID(ctx context.Context, familyID, userID uuid.UUID) (raw string, tokenID uuid.UUID, err error) {
	raw, hash, err := newRefreshRaw()
	if err != nil {
		return "", uuid.Nil, err
	}
	id, err := s.Store.InsertToken(ctx, familyID, userID, hash, time.Now().Add(s.TTL))
	return raw, id, err
}

func newRefreshRaw() (raw string, hash []byte, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", nil, err
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	return raw, hashToken(raw), nil
}

func hashToken(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}
