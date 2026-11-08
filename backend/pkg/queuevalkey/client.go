package queuevalkey

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// PresenceTTL matches matching store.QueuePresenceTTL.
const PresenceTTL = 45 * time.Second

const (
	keyActivePrefix = "presence:queue:active:"
	keyWidenPrefix  = "presence:queue:widen:"
	notifyChannel   = "presence:queue:events"
)

// NotifyEvent is fan-out to gateway WS (JSON on notifyChannel).
type NotifyEvent struct {
	UserID string          `json:"user_id"`
	Kind   string          `json:"kind"`
	Status json.RawMessage `json:"status,omitempty"`
}

type Client struct {
	rdb *redis.Client
}

func Enabled() bool {
	return strings.TrimSpace(os.Getenv("PARITY_QUEUE_VALKEY_DISABLED")) != "1"
}

// ValkeySettings matches pkg/service.Valkey (avoid import cycle).
type ValkeySettings struct {
	Addr     string
	Username string
	Password string
	Disabled bool
}

func LoadFromSettings(s ValkeySettings) (*Client, error) {
	if s.Disabled {
		return nil, nil
	}
	addr := s.Addr
	if addr == "" {
		addr = "127.0.0.1:6379"
	}
	user := s.Username
	if user == "" {
		user = "presence"
	}
	return Dial(addr, user, s.Password)
}

func LoadFromEnv() (*Client, error) {
	if !Enabled() {
		return nil, nil
	}
	return LoadFromSettings(ValkeySettings{
		Addr:     envOr("VALKEY_ADDR", "127.0.0.1:6379"),
		Username: envOr("VALKEY_USERNAME", "presence"),
		Password: os.Getenv("VALKEY_PRESENCE_PASSWORD"),
	})
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func Dial(addr, username, password string) (*Client, error) {
	opts := &redis.Options{
		Addr:         addr,
		Username:     username,
		Password:     password,
		DB:           0,
		DialTimeout:  300 * time.Millisecond,
		ReadTimeout:  300 * time.Millisecond,
		WriteTimeout: 300 * time.Millisecond,
	}
	rdb := redis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		_ = rdb.Close()
		return nil, err
	}
	return &Client{rdb: rdb}, nil
}

func (c *Client) Close() error {
	if c == nil || c.rdb == nil {
		return nil
	}
	return c.rdb.Close()
}

func activeKey(userID uuid.UUID) string { return keyActivePrefix + userID.String() }
func widenKey(userID uuid.UUID) string  { return keyWidenPrefix + userID.String() }

func (c *Client) TouchActive(ctx context.Context, userID uuid.UUID) error {
	if c == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 400*time.Millisecond)
	defer cancel()
	return c.rdb.Set(ctx, activeKey(userID), "1", PresenceTTL).Err()
}

func (c *Client) ClearActive(ctx context.Context, userID uuid.UUID) error {
	if c == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 400*time.Millisecond)
	defer cancel()
	return c.rdb.Del(ctx, activeKey(userID)).Err()
}

// ActiveAmong returns which user ids currently have a queue presence key.
func (c *Client) ActiveAmong(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]struct{}, error) {
	out := make(map[uuid.UUID]struct{})
	if c == nil || len(ids) == 0 {
		return out, nil
	}
	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = activeKey(id)
	}
	ctx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
	defer cancel()
	vals, err := c.rdb.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}
	for i, v := range vals {
		if v != nil {
			out[ids[i]] = struct{}{}
		}
	}
	return out, nil
}

func (c *Client) GetWidenSuggest(ctx context.Context, userID uuid.UUID) (suggest bool, ok bool, err error) {
	if c == nil {
		return false, false, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 400*time.Millisecond)
	defer cancel()
	s, err := c.rdb.Get(ctx, widenKey(userID)).Result()
	if err == redis.Nil {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	return s == "1", true, nil
}

func (c *Client) SetWidenSuggest(ctx context.Context, userID uuid.UUID, suggest bool) error {
	if c == nil {
		return nil
	}
	v := "0"
	if suggest {
		v = "1"
	}
	ctx, cancel := context.WithTimeout(ctx, 400*time.Millisecond)
	defer cancel()
	return c.rdb.Set(ctx, widenKey(userID), v, 45*time.Second).Err()
}

func (c *Client) PublishNotify(ctx context.Context, evt NotifyEvent) error {
	if c == nil {
		return nil
	}
	b, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 400*time.Millisecond)
	defer cancel()
	return c.rdb.Publish(ctx, notifyChannel, b).Err()
}

func (c *Client) Subscribe(ctx context.Context) *redis.PubSub {
	if c == nil {
		return nil
	}
	return c.rdb.Subscribe(ctx, notifyChannel)
}

func (c *Client) Ping(ctx context.Context) error {
	if c == nil {
		return fmt.Errorf("queue valkey disabled")
	}
	ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	return c.rdb.Ping(ctx).Err()
}
