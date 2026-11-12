package telemetrytoken

import (
	"fmt"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	Audience = "otel-webrtc"
	Issuer   = "parity-gateway"
)

type Service struct {
	secret []byte
	ttl    time.Duration
	mu     sync.Mutex
	hits   map[string][]time.Time
	max    int
	window time.Duration
}

func New(secret string, ttl time.Duration) *Service {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return &Service{
		secret: []byte(secret),
		ttl:    ttl,
		hits:   make(map[string][]time.Time),
		max:    12,
		window: time.Minute,
	}
}

func (s *Service) AllowMint(userID string) bool {
	if userID == "" {
		return false
	}
	now := time.Now()
	cutoff := now.Add(-s.window)
	s.mu.Lock()
	defer s.mu.Unlock()
	stamps := s.hits[userID]
	i := 0
	for _, t := range stamps {
		if t.After(cutoff) {
			stamps[i] = t
			i++
		}
	}
	stamps = stamps[:i]
	if len(stamps) >= s.max {
		s.hits[userID] = stamps
		return false
	}
	s.hits[userID] = append(stamps, now)
	return true
}

func (s *Service) Mint() (token string, exp time.Time, err error) {
	exp = time.Now().Add(s.ttl)
	claims := jwt.RegisteredClaims{
		Issuer:    Issuer,
		Audience:  jwt.ClaimStrings{Audience},
		ExpiresAt: jwt.NewNumericDate(exp),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	raw, err := tok.SignedString(s.secret)
	return raw, exp, err
}

func (s *Service) Verify(raw string) error {
	parsed, err := jwt.ParseWithClaims(raw, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return s.secret, nil
	}, jwt.WithAudience(Audience), jwt.WithIssuer(Issuer))
	if err != nil {
		return err
	}
	if !parsed.Valid {
		return fmt.Errorf("invalid token")
	}
	return nil
}
