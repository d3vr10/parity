package presence_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"testing/quick"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	presencev1 "github.com/parity/parity/gen/go/parity/presence/v1"
	"github.com/parity/parity/services/presence/internal/store"
	"github.com/parity/parity/services/presence/internal/valkey"
	"github.com/parity/parity/services/presence/internal/visibility"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
)

type fixedClock struct{ t time.Time }

func (f *fixedClock) Now() time.Time { return f.t }

type stubContacts map[string]bool

func (s stubContacts) AreContacts(_ context.Context, a, b uuid.UUID) (bool, error) {
	if s == nil {
		return false, nil
	}
	return s[key(a, b)], nil
}

type stubModeration map[string]bool

func (s stubModeration) PairAllowed(_ context.Context, a, b uuid.UUID) (bool, error) {
	if s == nil {
		return true, nil
	}
	allowed, ok := s[key(a, b)]
	if !ok {
		return true, nil
	}
	return allowed, nil
}

func key(a, b uuid.UUID) string {
	if a.String() > b.String() {
		a, b = b, a
	}
	return a.String() + "|" + b.String()
}

type env struct {
	pg     *store.Postgres
	vk     *valkey.Store
	engine *visibility.Engine
	clock  *fixedClock
	logBuf *bytes.Buffer
}

var (
	sharedOnce sync.Once
	sharedPG   *store.Postgres
	sharedVK   *valkey.Store
	sharedPGURL string
	sharedAddr  string
	sharedErr   error
	sharedTerm  func()
)

func TestMain(m *testing.M) {
	code := m.Run()
	if sharedTerm != nil {
		sharedTerm()
	}
	os.Exit(code)
}

func initShared(t *testing.T) {
	t.Helper()
	sharedOnce.Do(func() {
		ctx := context.Background()
		pgC, err := postgres.Run(ctx, "postgres:16-alpine",
			postgres.WithDatabase("presence_db"),
			postgres.WithUsername("presence"),
			postgres.WithPassword("presence"),
			testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2)),
		)
		if err != nil {
			sharedErr = err
			return
		}
		redisC, err := redis.Run(ctx, "redis:7-alpine")
		if err != nil {
			sharedErr = err
			_ = pgC.Terminate(ctx)
			return
		}
		sharedTerm = func() {
			_ = redisC.Terminate(ctx)
			_ = pgC.Terminate(ctx)
		}
		sharedPGURL, err = pgC.ConnectionString(ctx, "sslmode=disable")
		if err != nil {
			sharedErr = err
			return
		}
		sharedAddr, err = redisC.Endpoint(ctx, "")
		if err != nil {
			sharedErr = err
			return
		}
		sqlBytes, err := os.ReadFile("db/migrations/20251105070000_presence_core.sql")
		if err != nil {
			sharedErr = err
			return
		}
		if err := execDDL(ctx, sharedPGURL, string(sqlBytes)); err != nil {
			sharedErr = err
			return
		}
		sharedPG, err = store.NewPostgres(ctx, sharedPGURL)
		if err != nil {
			sharedErr = err
			return
		}
		sharedVK = valkey.New(sharedAddr, "", "", 45*time.Second)
	})
	if sharedErr != nil {
		t.Fatalf("shared test infra: %v", sharedErr)
	}
}

func resetSharedState(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	if err := execDDL(ctx, sharedPGURL, `TRUNCATE presence_settings, presence_last_seen`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	keys, err := sharedVK.Keys(ctx)
	if err != nil {
		t.Fatalf("keys: %v", err)
	}
	if len(keys) > 0 {
		if err := sharedVK.DeleteKeys(ctx, keys); err != nil {
			t.Fatalf("flush valkey: %v", err)
		}
	}
}

func newEnv(t *testing.T) *env {
	t.Helper()
	initShared(t)
	resetSharedState(t)

	clock := &fixedClock{t: time.Date(2026, 11, 5, 14, 30, 0, 0, time.UTC)}
	var logBuf bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug})))

	vk := valkey.New(sharedAddr, "", "", 45*time.Second)
	engine := &visibility.Engine{
		PG:          sharedPG,
		VK:          vk,
		Contacts:    stubContacts{},
		Moderation:  stubModeration{},
		Clock:       clock.Now,
		RateLimiter: visibility.NewRateLimiter(1000),
		Metrics:     &visibility.Metrics{},
	}
	t.Cleanup(func() { _ = vk.Close() })
	return &env{pg: sharedPG, vk: vk, engine: engine, clock: clock, logBuf: &logBuf}
}

func execDDL(ctx context.Context, url, sql string) error {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()
	_, err = pool.Exec(ctx, sql)
	return err
}

func hidden() *presencev1.TargetStatus {
	return &presencev1.TargetStatus{
		Status:   presencev1.PresenceStatus_PRESENCE_STATUS_OFFLINE_OR_HIDDEN,
		LastSeen: presencev1.LastSeenBucket_LAST_SEEN_BUCKET_UNSPECIFIED,
	}
}

func assertHiddenSame(t *testing.T, a, b *presencev1.TargetStatus) {
	t.Helper()
	if a.Status != b.Status || a.LastSeen != b.LastSeen {
		t.Fatalf("responses differ: %+v vs %+v", a, b)
	}
}

func TestDefaultsOff(t *testing.T) {
	e := newEnv(t)
	viewer := uuid.New()
	target := uuid.New()
	e.engine.Contacts = stubContacts{key(viewer, target): true}
	out := e.engine.GetStatuses(context.Background(), viewer, []uuid.UUID{target})
	if len(out) != 1 || out[0].Status != presencev1.PresenceStatus_PRESENCE_STATUS_OFFLINE_OR_HIDDEN {
		t.Fatalf("expected hidden, got %+v", out[0])
	}
}

func TestReciprocityMatrix(t *testing.T) {
	e := newEnv(t)
	viewer := uuid.New()
	target := uuid.New()
	e.engine.Contacts = stubContacts{key(viewer, target): true}
	ctx := context.Background()
	_ = e.vk.TouchOnline(ctx, target)

	cases := []struct {
		viewerOn, targetOn bool
		wantOnline         bool
	}{
		{false, false, false},
		{true, false, false},
		{false, true, false},
		{true, true, true},
	}
	for _, tc := range cases {
		_, _ = e.pg.UpsertSettings(ctx, viewer, store.Settings{ShowOnline: tc.viewerOn})
		_, _ = e.pg.UpsertSettings(ctx, target, store.Settings{ShowOnline: tc.targetOn})
		out := e.engine.GetStatuses(ctx, viewer, []uuid.UUID{target})
		online := out[0].Status == presencev1.PresenceStatus_PRESENCE_STATUS_ONLINE
		if online != tc.wantOnline {
			t.Fatalf("viewer=%v target=%v wantOnline=%v got %v", tc.viewerOn, tc.targetOn, tc.wantOnline, out[0].Status)
		}
	}
}

func TestContactsRequired(t *testing.T) {
	e := newEnv(t)
	viewer := uuid.New()
	target := uuid.New()
	ctx := context.Background()
	_, _ = e.pg.UpsertSettings(ctx, viewer, store.Settings{ShowOnline: true})
	_, _ = e.pg.UpsertSettings(ctx, target, store.Settings{ShowOnline: true})
	_ = e.vk.TouchOnline(ctx, target)
	out := e.engine.GetStatuses(ctx, viewer, []uuid.UUID{target})
	if out[0].Status != presencev1.PresenceStatus_PRESENCE_STATUS_OFFLINE_OR_HIDDEN {
		t.Fatalf("non-contact should be hidden")
	}
}

func TestBlockedPairHidden(t *testing.T) {
	e := newEnv(t)
	viewer := uuid.New()
	target := uuid.New()
	ctx := context.Background()
	e.engine.Contacts = stubContacts{key(viewer, target): true}
	e.engine.Moderation = stubModeration{key(viewer, target): false}
	_, _ = e.pg.UpsertSettings(ctx, viewer, store.Settings{ShowOnline: true, ShowLastSeen: true})
	_, _ = e.pg.UpsertSettings(ctx, target, store.Settings{ShowOnline: true, ShowLastSeen: true})
	_ = e.vk.TouchOnline(ctx, target)
	out := e.engine.GetStatuses(ctx, viewer, []uuid.UUID{target})
	if out[0].Status != presencev1.PresenceStatus_PRESENCE_STATUS_OFFLINE_OR_HIDDEN {
		t.Fatalf("blocked should be hidden")
	}
}

func TestInCallLikeOffline(t *testing.T) {
	e := newEnv(t)
	viewer := uuid.New()
	target := uuid.New()
	ctx := context.Background()
	e.engine.Contacts = stubContacts{key(viewer, target): true}
	_, _ = e.pg.UpsertSettings(ctx, viewer, store.Settings{ShowOnline: true})
	_, _ = e.pg.UpsertSettings(ctx, target, store.Settings{ShowOnline: true})
	_ = e.vk.SetInCall(ctx, target, true)
	out := e.engine.GetStatuses(ctx, viewer, []uuid.UUID{target})
	if out[0].Status != presencev1.PresenceStatus_PRESENCE_STATUS_OFFLINE_OR_HIDDEN {
		t.Fatalf("in-call must look offline")
	}
}

func TestUniformHiddenShape(t *testing.T) {
	e := newEnv(t)
	viewer := uuid.New()
	target := uuid.New()
	ctx := context.Background()
	base := hidden()
	base.TargetUserId = target.String()

	offline := e.engine.GetStatuses(ctx, viewer, []uuid.UUID{target})[0]
	assertHiddenSame(t, offline, base)

	e.engine.Contacts = stubContacts{key(viewer, target): true}
	_ = e.vk.SetInCall(ctx, target, true)
	inCall := e.engine.GetStatuses(ctx, viewer, []uuid.UUID{target})[0]
	assertHiddenSame(t, inCall, base)

	e.engine.Moderation = stubModeration{key(viewer, target): false}
	blocked := e.engine.GetStatuses(ctx, viewer, []uuid.UUID{target})[0]
	assertHiddenSame(t, blocked, base)

	bogus := e.engine.GetStatuses(ctx, viewer, []uuid.UUID{uuid.Nil})[0]
	assertHiddenSame(t, bogus, &presencev1.TargetStatus{
		TargetUserId: uuid.Nil.String(),
		Status:       presencev1.PresenceStatus_PRESENCE_STATUS_OFFLINE_OR_HIDDEN,
		LastSeen:     presencev1.LastSeenBucket_LAST_SEEN_BUCKET_UNSPECIFIED,
	})
}

func TestGracePeriod(t *testing.T) {
	e := newEnv(t)
	user := uuid.New()
	ctx := context.Background()
	_ = e.vk.TouchOnline(ctx, user)
	_ = e.vk.GraceDisconnect(ctx, user)
	_ = e.vk.TouchOnline(ctx, user)
	states, err := e.vk.MGetStates(ctx, []uuid.UUID{user})
	if err != nil {
		t.Fatal(err)
	}
	if states[user] != valkey.StateOnline {
		t.Fatalf("expected still online during grace reconnect, got %q", states[user])
	}
}

func TestFailClosedDependencies(t *testing.T) {
	e := newEnv(t)
	viewer := uuid.New()
	target := uuid.New()
	ctx := context.Background()

	e.engine.Contacts = stubContacts{key(viewer, target): true}
	failContacts := failStubContacts{err: fmt.Errorf("down")}
	e.engine.Contacts = failContacts
	out := e.engine.GetStatuses(ctx, viewer, []uuid.UUID{target})
	if out[0].Status != presencev1.PresenceStatus_PRESENCE_STATUS_OFFLINE_OR_HIDDEN {
		t.Fatalf("contacts failure should fail closed")
	}

	e.engine.Contacts = stubContacts{key(viewer, target): true}
	e.engine.Moderation = failStubMod{err: fmt.Errorf("down")}
	out = e.engine.GetStatuses(ctx, viewer, []uuid.UUID{target})
	if out[0].Status != presencev1.PresenceStatus_PRESENCE_STATUS_OFFLINE_OR_HIDDEN {
		t.Fatalf("moderation failure should fail closed")
	}
}

type failStubContacts struct{ err error }

func (f failStubContacts) AreContacts(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return false, f.err
}

type failStubMod struct{ err error }

func (f failStubMod) PairAllowed(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return false, f.err
}

func TestLastSeenBucketAndPostgresOnly(t *testing.T) {
	e := newEnv(t)
	viewer := uuid.New()
	target := uuid.New()
	ctx := context.Background()
	e.engine.Contacts = stubContacts{key(viewer, target): true}
	_, _ = e.pg.UpsertSettings(ctx, viewer, store.Settings{ShowLastSeen: true})
	_, _ = e.pg.UpsertSettings(ctx, target, store.Settings{ShowLastSeen: true})
	at := e.clock.Now().Add(-30 * time.Minute)
	if err := e.pg.TouchLastSeen(ctx, target, at); err != nil {
		t.Fatal(err)
	}
	out := e.engine.GetStatuses(ctx, viewer, []uuid.UUID{target})
	if out[0].LastSeen != presencev1.LastSeenBucket_LAST_SEEN_BUCKET_RECENTLY {
		t.Fatalf("expected recently bucket, got %v", out[0].LastSeen)
	}
	keys, err := e.vk.Keys(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range keys {
		if !strings.HasPrefix(k, "presence:") {
			t.Fatalf("unexpected key in valkey: %s", k)
		}
	}
}

func TestBatchLimitFailClosed(t *testing.T) {
	e := newEnv(t)
	viewer := uuid.New()
	targets := make([]uuid.UUID, 51)
	for i := range targets {
		targets[i] = uuid.New()
	}
	out := e.engine.GetStatuses(context.Background(), viewer, targets)
	for _, st := range out {
		if st.Status != presencev1.PresenceStatus_PRESENCE_STATUS_OFFLINE_OR_HIDDEN {
			t.Fatalf("batch limit should fail closed")
		}
	}
}

func TestRateLimit(t *testing.T) {
	e := newEnv(t)
	e.engine.RateLimiter = visibility.NewRateLimiter(2)
	viewer := uuid.New()
	target := uuid.New()
	ctx := context.Background()
	e.engine.Contacts = stubContacts{key(viewer, target): true}
	for i := 0; i < 2; i++ {
		_ = e.engine.GetStatuses(ctx, viewer, []uuid.UUID{target})
	}
	out := e.engine.GetStatuses(ctx, viewer, []uuid.UUID{target})
	if out[0].Status != presencev1.PresenceStatus_PRESENCE_STATUS_OFFLINE_OR_HIDDEN {
		t.Fatalf("rate limit should fail closed")
	}
}

func TestDeleteAccount(t *testing.T) {
	e := newEnv(t)
	user := uuid.New()
	ctx := context.Background()
	_, _ = e.pg.UpsertSettings(ctx, user, store.Settings{ShowOnline: true})
	_ = e.pg.TouchLastSeen(ctx, user, e.clock.Now())
	if err := e.pg.DeleteAccountData(ctx, user); err != nil {
		t.Fatal(err)
	}
	s, err := e.pg.GetSettings(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if s.ShowOnline {
		t.Fatalf("settings should be gone/default")
	}
}

func TestPropertyRevealOnlyWhenAllHold(t *testing.T) {
	e := newEnv(t)
	f := func(contact, blocked, viewerOn, targetOn, online, inCall bool) bool {
		viewer := uuid.New()
		target := uuid.New()
		ctx := context.Background()
		e.engine.Contacts = stubContacts{key(viewer, target): contact}
		allowed := !blocked
		e.engine.Moderation = stubModeration{key(viewer, target): allowed}
		_, _ = e.pg.UpsertSettings(ctx, viewer, store.Settings{ShowOnline: viewerOn})
		_, _ = e.pg.UpsertSettings(ctx, target, store.Settings{ShowOnline: targetOn})
		if online {
			_ = e.vk.TouchOnline(ctx, target)
		}
		if inCall {
			_ = e.vk.SetInCall(ctx, target, true)
		}
		out := e.engine.GetStatuses(ctx, viewer, []uuid.UUID{target})
		revealed := out[0].Status == presencev1.PresenceStatus_PRESENCE_STATUS_ONLINE
		should := contact && allowed && viewerOn && targetOn && online && !inCall
		return revealed == should
	}
	if err := quick.Check(f, nil); err != nil {
		t.Fatal(err)
	}
}

func TestLogsAvoidSensitiveData(t *testing.T) {
	e := newEnv(t)
	viewer := uuid.New()
	target := uuid.New()
	e.engine.Contacts = stubContacts{key(viewer, target): true}
	_ = e.engine.GetStatuses(context.Background(), viewer, []uuid.UUID{target})
	logs := e.logBuf.String()
	uuidPat := regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	if uuidPat.MatchString(logs) {
		t.Fatalf("logs must not contain user ids")
	}
	if strings.Contains(logs, "presence:") {
		t.Fatalf("logs must not contain key names")
	}
}

func TestDisconnectedWritesHourTruncated(t *testing.T) {
	e := newEnv(t)
	user := uuid.New()
	ctx := context.Background()
	at := time.Date(2026, 11, 5, 14, 47, 11, 0, time.UTC)
	if err := e.pg.TouchLastSeen(ctx, user, at); err != nil {
		t.Fatal(err)
	}
	last, err := e.pg.GetLastSeenBatch(ctx, []uuid.UUID{user})
	if err != nil {
		t.Fatal(err)
	}
	want := at.Truncate(time.Hour)
	if !last[user].Equal(want) {
		t.Fatalf("want hour truncated %v got %v", want, last[user])
	}
}

func TestValkeyDownFailClosed(t *testing.T) {
	e := newEnv(t)
	broken := valkey.New("127.0.0.1:1", "", "", 45*time.Second)
	t.Cleanup(func() { _ = broken.Close() })
	e.engine.VK = broken
	viewer := uuid.New()
	target := uuid.New()
	e.engine.Contacts = stubContacts{key(viewer, target): true}
	out := e.engine.GetStatuses(context.Background(), viewer, []uuid.UUID{target})
	if out[0].Status != presencev1.PresenceStatus_PRESENCE_STATUS_OFFLINE_OR_HIDDEN {
		t.Fatalf("valkey down should fail closed")
	}
}
