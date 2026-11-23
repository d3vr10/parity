package valkey

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	StateOnline = "o"
	StateInCall = "c"
	keyPrefix   = "presence:"
)

type Store struct {
	client *redis.Client
	grace  time.Duration
}

func New(addr, username, password string, grace time.Duration) *Store {
	return &Store{
		client: redis.NewClient(&redis.Options{
			Addr:         addr,
			Username:     username,
			Password:     password,
			DB:           0,
			DialTimeout:  200 * time.Millisecond,
			ReadTimeout:  200 * time.Millisecond,
			WriteTimeout: 200 * time.Millisecond,
		}),
		grace: grace,
	}
}

func (s *Store) Close() error { return s.client.Close() }

func key(userID uuid.UUID) string { return keyPrefix + userID.String() }

func (s *Store) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	return s.client.Ping(ctx).Err()
}

func (s *Store) TouchOnline(ctx context.Context, userID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	return s.client.Set(ctx, key(userID), StateOnline, s.grace).Err()
}

func (s *Store) SetInCall(ctx context.Context, userID uuid.UUID, inCall bool) error {
	ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	if !inCall {
		return s.client.Del(ctx, key(userID)).Err()
	}
	return s.client.Set(ctx, key(userID), StateInCall, s.grace).Err()
}

func (s *Store) GraceDisconnect(ctx context.Context, userID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	k := key(userID)
	exists, err := s.client.Exists(ctx, k).Result()
	if err != nil {
		return err
	}
	if exists == 0 {
		return nil
	}
	return s.client.Expire(ctx, k, s.grace).Err()
}

// MGetStates returns raw state values; missing keys map to empty string.
func (s *Store) MGetStates(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	if len(userIDs) == 0 {
		return map[uuid.UUID]string{}, nil
	}
	keys := make([]string, len(userIDs))
	for i, id := range userIDs {
		keys[i] = key(id)
	}
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	vals, err := s.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]string, len(userIDs))
	for i, id := range userIDs {
		if vals[i] == nil {
			out[id] = ""
			continue
		}
		sv, ok := vals[i].(string)
		if !ok {
			return nil, fmt.Errorf("unexpected valkey value type")
		}
		out[id] = sv
	}
	return out, nil
}

func (s *Store) Keys(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	var cursor uint64
	var all []string
	for {
		keys, next, err := s.client.Scan(ctx, cursor, keyPrefix+"*", 100).Result()
		if err != nil {
			return nil, err
		}
		all = append(all, keys...)
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return all, nil
}

func (s *Store) DeleteKeys(ctx context.Context, keys []string) error {
	if len(keys) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	return s.client.Del(ctx, keys...).Err()
}
