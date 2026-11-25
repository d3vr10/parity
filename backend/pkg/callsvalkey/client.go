package callsvalkey

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// Settings for the calls-owned Valkey ACL user (keys prefixed calls:*).
type Settings struct {
	Addr     string
	Username string
	Password string
	Disabled bool
}

func LoadFromEnv() (*Client, error) {
	if strings.TrimSpace(os.Getenv("PARITY_CALLS_VALKEY_DISABLED")) == "1" {
		return nil, nil
	}
	user := os.Getenv("VALKEY_CALLS_USERNAME")
	if user == "" {
		user = "calls"
	}
	addr := os.Getenv("VALKEY_ADDR")
	if addr == "" {
		addr = "127.0.0.1:6379"
	}
	pass := os.Getenv("VALKEY_CALLS_PASSWORD")
	if pass == "" {
		pass = os.Getenv("VALKEY_PRESENCE_PASSWORD")
	}
	return Dial(addr, user, pass)
}

func Dial(addr, username, password string) (*Client, error) {
	if addr == "" {
		addr = "127.0.0.1:6379"
	}
	if username == "" {
		username = "calls"
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Username: username,
		Password: password,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("calls valkey ping: %w", err)
	}
	c := &Client{rdb: rdb}
	sha, err := rdb.ScriptLoad(ctx, resolveScript).Result()
	if err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("load resolve script: %w", err)
	}
	c.resolveSHA = sha
	return c, nil
}

type Client struct {
	rdb        *redis.Client
	resolveSHA string
}

func (c *Client) Close() error {
	if c == nil || c.rdb == nil {
		return nil
	}
	return c.rdb.Close()
}

func (c *Client) Ping(ctx context.Context) error {
	if c == nil || c.rdb == nil {
		return fmt.Errorf("calls valkey disabled")
	}
	return c.rdb.Ping(ctx).Err()
}

func (c *Client) raw() *redis.Client { return c.rdb }