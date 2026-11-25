package callsvalkey

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const deadlinesKey = "calls:decision:deadlines"

// ResolveResult is stored in calls:result:{call_id} after resolution.
type ResolveResult struct {
	Mutual    bool   `json:"mutual"`
	UserA     string `json:"user_a"`
	UserB     string `json:"user_b"`
	AnswerA   string `json:"answer_a"`
	AnswerB   string `json:"answer_b"`
	SourceA   string `json:"source_a"`
	SourceB   string `json:"source_b"`
	Resolved  int64  `json:"resolved_at_unix"`
	UserLow   string `json:"user_low"`
	UserHigh  string `json:"user_high"`
	SourceLow string `json:"source_low"`
	SourceHigh string `json:"source_high"`
}

const (
	AnswerLike = "like"
	AnswerPass = "pass"
	SourceExplicit = "explicit"
	SourceDefault  = "default"
)

var ErrUnavailable = errors.New("calls valkey unavailable")
var ErrCancelled = errors.New("call decisions cancelled")

const resolveScript = `
local call_id = ARGV[1]
local now_unix = ARGV[2]
local resolved_key = 'calls:resolved:' .. call_id
local result_key = 'calls:result:' .. call_id
if redis.call('EXISTS', resolved_key) == 1 then
  return redis.call('HGETALL', result_key)
end
local cancel_key = 'calls:cancelled:' .. call_id
if redis.call('EXISTS', cancel_key) == 1 then
  return redis.error_reply('cancelled')
end
local meta_key = 'calls:meta:' .. call_id
local user_a = redis.call('HGET', meta_key, 'user_a')
local user_b = redis.call('HGET', meta_key, 'user_b')
if not user_a or not user_b then
  return redis.error_reply('no_meta')
end
local function answer(uid)
  local dk = 'calls:decision:' .. call_id .. ':' .. uid
  local explicit = redis.call('GET', dk)
  if explicit then
    return explicit, 'explicit'
  end
  local ek = 'calls:early:' .. call_id .. ':' .. uid
  if redis.call('GET', ek) == '1' then
    return 'like', 'default'
  end
  return 'pass', 'default'
end
local a_ans, a_src = answer(user_a)
local b_ans, b_src = answer(user_b)
local mutual = '0'
if a_ans == 'like' and b_ans == 'like' then
  mutual = '1'
end
redis.call('HSET', result_key,
  'mutual', mutual,
  'user_a', user_a,
  'user_b', user_b,
  'answer_a', a_ans,
  'answer_b', b_ans,
  'source_a', a_src,
  'source_b', b_src,
  'resolved_at_unix', now_unix)
redis.call('SET', resolved_key, '1', 'EX', 86400)
redis.call('DEL', 'calls:early:' .. call_id .. ':' .. user_a)
redis.call('DEL', 'calls:early:' .. call_id .. ':' .. user_b)
redis.call('DEL', 'calls:decision:' .. call_id .. ':' .. user_a)
redis.call('DEL', 'calls:decision:' .. call_id .. ':' .. user_b)
redis.call('DEL', meta_key)
redis.call('ZREM', 'calls:decision:deadlines', call_id)
return redis.call('HGETALL', result_key)
`

func earlyKey(callID, userID uuid.UUID) string {
	return fmt.Sprintf("calls:early:%s:%s", callID, userID)
}

func decisionKey(callID, userID uuid.UUID) string {
	return fmt.Sprintf("calls:decision:%s:%s", callID, userID)
}

func metaKey(callID uuid.UUID) string {
	return fmt.Sprintf("calls:meta:%s", callID)
}

func resultKey(callID uuid.UUID) string {
	return fmt.Sprintf("calls:result:%s", callID)
}

func cancelledKey(callID uuid.UUID) string {
	return fmt.Sprintf("calls:cancelled:%s", callID)
}

// ScheduleDecisionWindow records participants and deadline (score = unix ms).
func (c *Client) ScheduleDecisionWindow(ctx context.Context, callID, userA, userB uuid.UUID, deadline time.Time, ttl time.Duration) error {
	if c == nil || c.rdb == nil {
		return ErrUnavailable
	}
	pipe := c.rdb.Pipeline()
	pipe.HSet(ctx, metaKey(callID), "user_a", userA.String(), "user_b", userB.String())
	pipe.Expire(ctx, metaKey(callID), ttl)
	pipe.ZAdd(ctx, deadlinesKey, redis.Z{Score: float64(deadline.UnixMilli()), Member: callID.String()})
	_, err := pipe.Exec(ctx)
	return err
}

// ToggleEarlyLike sets or clears the private early flag for an active call participant.
func (c *Client) ToggleEarlyLike(ctx context.Context, callID, userID uuid.UUID, liked bool, ttl time.Duration) (bool, error) {
	if c == nil || c.rdb == nil {
		return false, ErrUnavailable
	}
	key := earlyKey(callID, userID)
	if !liked {
		if err := c.rdb.Del(ctx, key).Err(); err != nil {
			return false, err
		}
		return false, nil
	}
	if err := c.rdb.Set(ctx, key, "1", ttl).Err(); err != nil {
		return false, err
	}
	return true, nil
}

func (c *Client) GetEarlyLike(ctx context.Context, callID, userID uuid.UUID) (bool, error) {
	if c == nil || c.rdb == nil {
		return false, ErrUnavailable
	}
	v, err := c.rdb.Get(ctx, earlyKey(callID, userID)).Result()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return v == "1", nil
}

// SetFinalDecision records an explicit post-call decision (first write wins).
func (c *Client) SetFinalDecision(ctx context.Context, callID, userID uuid.UUID, decision string, ttl time.Duration) (bool, error) {
	if c == nil || c.rdb == nil {
		return false, ErrUnavailable
	}
	if decision != AnswerLike && decision != AnswerPass {
		return false, fmt.Errorf("invalid decision")
	}
	key := decisionKey(callID, userID)
	ok, err := c.rdb.SetNX(ctx, key, decision, ttl).Result()
	if err != nil {
		return false, err
	}
	return ok, nil
}

func (c *Client) GetFinalDecision(ctx context.Context, callID, userID uuid.UUID) (string, bool, error) {
	if c == nil || c.rdb == nil {
		return "", false, ErrUnavailable
	}
	v, err := c.rdb.Get(ctx, decisionKey(callID, userID)).Result()
	if errors.Is(err, redis.Nil) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return v, true, nil
}

func (c *Client) BothFinalDecisions(ctx context.Context, callID uuid.UUID) (bool, error) {
	if c == nil || c.rdb == nil {
		return false, ErrUnavailable
	}
	meta, err := c.rdb.HGetAll(ctx, metaKey(callID)).Result()
	if err != nil {
		return false, err
	}
	if meta["user_a"] == "" || meta["user_b"] == "" {
		return false, nil
	}
	a, err := uuid.Parse(meta["user_a"])
	if err != nil {
		return false, err
	}
	b, err := uuid.Parse(meta["user_b"])
	if err != nil {
		return false, err
	}
	_, okA, err := c.GetFinalDecision(ctx, callID, a)
	if err != nil {
		return false, err
	}
	_, okB, err := c.GetFinalDecision(ctx, callID, b)
	if err != nil {
		return false, err
	}
	return okA && okB, nil
}

// ParticipantCommitted is true when the user submitted a post-call decision or set an in-call early like.
func (c *Client) ParticipantCommitted(ctx context.Context, callID, userID uuid.UUID) (bool, error) {
	if c == nil || c.rdb == nil {
		return false, ErrUnavailable
	}
	if _, ok, err := c.GetFinalDecision(ctx, callID, userID); err != nil {
		return false, err
	} else if ok {
		return true, nil
	}
	return c.GetEarlyLike(ctx, callID, userID)
}

// BothParticipantsCommitted reports whether both call participants have committed (explicit or early like).
func (c *Client) BothParticipantsCommitted(ctx context.Context, callID uuid.UUID) (bool, error) {
	if c == nil || c.rdb == nil {
		return false, ErrUnavailable
	}
	meta, err := c.rdb.HGetAll(ctx, metaKey(callID)).Result()
	if err != nil {
		return false, err
	}
	if meta["user_a"] == "" || meta["user_b"] == "" {
		return false, nil
	}
	a, err := uuid.Parse(meta["user_a"])
	if err != nil {
		return false, err
	}
	b, err := uuid.Parse(meta["user_b"])
	if err != nil {
		return false, err
	}
	okA, err := c.ParticipantCommitted(ctx, callID, a)
	if err != nil {
		return false, err
	}
	okB, err := c.ParticipantCommitted(ctx, callID, b)
	if err != nil {
		return false, err
	}
	return okA && okB, nil
}

// Resolve runs the atomic Lua script for call_id.
func (c *Client) Resolve(ctx context.Context, callID uuid.UUID, now time.Time) (ResolveResult, error) {
	if c == nil || c.rdb == nil {
		return ResolveResult{}, ErrUnavailable
	}
	raw, err := c.rdb.EvalSha(ctx, c.resolveSHA, []string{}, callID.String(), strconv.FormatInt(now.Unix(), 10)).Result()
	if err != nil {
		if strings.Contains(err.Error(), "cancelled") {
			return ResolveResult{}, ErrCancelled
		}
		if strings.Contains(err.Error(), "no_meta") {
			if cached, rerr := c.GetResult(ctx, callID); rerr == nil {
				return cached, nil
			}
			return ResolveResult{}, err
		}
		if strings.Contains(err.Error(), "NOSCRIPT") {
			sha, lerr := c.rdb.ScriptLoad(ctx, resolveScript).Result()
			if lerr != nil {
				return ResolveResult{}, lerr
			}
			c.resolveSHA = sha
			return c.Resolve(ctx, callID, now)
		}
		return ResolveResult{}, err
	}
	return parseResultHash(raw)
}

func parseResultHash(raw any) (ResolveResult, error) {
	slice, ok := raw.([]any)
	if !ok {
		return ResolveResult{}, fmt.Errorf("unexpected resolve payload type")
	}
	m := make(map[string]string, len(slice)/2)
	for i := 0; i+1 < len(slice); i += 2 {
		k, _ := slice[i].(string)
		v, _ := slice[i+1].(string)
		m[k] = v
	}
	r := ResolveResult{
		Mutual:   m["mutual"] == "1",
		UserA:    m["user_a"],
		UserB:    m["user_b"],
		AnswerA:  m["answer_a"],
		AnswerB:  m["answer_b"],
		SourceA:  m["source_a"],
		SourceB:  m["source_b"],
	}
	if ts := m["resolved_at_unix"]; ts != "" {
		n, _ := strconv.ParseInt(ts, 10, 64)
		r.Resolved = n
	}
	low, high, srcLow, srcHigh := orderPair(r.UserA, r.UserB, r.AnswerA, r.AnswerB, r.SourceA, r.SourceB)
	r.UserLow = low
	r.UserHigh = high
	r.SourceLow = srcLow
	r.SourceHigh = srcHigh
	return r, nil
}

func orderPair(a, b, ansA, ansB, srcA, srcB string) (low, high, srcLow, srcHigh string) {
	if a < b {
		return a, b, srcA, srcB
	}
	return b, a, srcB, srcA
}

func (c *Client) GetResult(ctx context.Context, callID uuid.UUID) (ResolveResult, error) {
	if c == nil || c.rdb == nil {
		return ResolveResult{}, ErrUnavailable
	}
	m, err := c.rdb.HGetAll(ctx, resultKey(callID)).Result()
	if err != nil {
		return ResolveResult{}, err
	}
	if len(m) == 0 {
		return ResolveResult{}, redis.Nil
	}
	pairs := make([]any, 0, len(m)*2)
	for k, v := range m {
		pairs = append(pairs, k, v)
	}
	return parseResultHash(pairs)
}

func (c *Client) IsResolved(ctx context.Context, callID uuid.UUID) (bool, error) {
	if c == nil || c.rdb == nil {
		return false, ErrUnavailable
	}
	n, err := c.rdb.Exists(ctx, fmt.Sprintf("calls:resolved:%s", callID)).Result()
	return n > 0, err
}

// DueCallIDs returns call IDs at or past their decision deadline.
func (c *Client) DueCallIDs(ctx context.Context, now time.Time, limit int64) ([]uuid.UUID, error) {
	if c == nil || c.rdb == nil {
		return nil, ErrUnavailable
	}
	if limit <= 0 {
		limit = 32
	}
	ids, err := c.rdb.ZRangeByScore(ctx, deadlinesKey, &redis.ZRangeBy{
		Min:   "-inf",
		Max:   strconv.FormatInt(now.UnixMilli(), 10),
		Count: limit,
	}).Result()
	if err != nil {
		return nil, err
	}
	out := make([]uuid.UUID, 0, len(ids))
	for _, s := range ids {
		id, err := uuid.Parse(s)
		if err != nil {
			continue
		}
		out = append(out, id)
	}
	return out, nil
}

// CancelCall purges like state for a blocked/closed call.
func (c *Client) CancelCall(ctx context.Context, callID, userA, userB uuid.UUID, ttl time.Duration) error {
	if c == nil || c.rdb == nil {
		return ErrUnavailable
	}
	pipe := c.rdb.Pipeline()
	pipe.Set(ctx, cancelledKey(callID), "1", ttl)
	pipe.Del(ctx, earlyKey(callID, userA), earlyKey(callID, userB))
	pipe.Del(ctx, decisionKey(callID, userA), decisionKey(callID, userB))
	pipe.Del(ctx, metaKey(callID))
	pipe.ZRem(ctx, deadlinesKey, callID.String())
	_, err := pipe.Exec(ctx)
	return err
}

// ClearBetweenUsers removes early/final keys for all calls is not tracked; legacy PG clear only.
func (c *Client) ClearEarlyForCall(ctx context.Context, callID, userA, userB uuid.UUID) error {
	if c == nil || c.rdb == nil {
		return nil
	}
	return c.rdb.Del(ctx, earlyKey(callID, userA), earlyKey(callID, userB)).Err()
}