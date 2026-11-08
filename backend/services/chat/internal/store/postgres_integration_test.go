package store_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/parity/parity/services/chat/backfill"
	"github.com/parity/parity/services/chat/internal/store"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

type fixedClock struct{ t time.Time }

func (f *fixedClock) Now() time.Time { return f.t }

var (
	sharedOnce sync.Once
	sharedURL  string
	sharedErr  error
	sharedTerm func()
)

func TestMain(m *testing.M) {
	code := m.Run()
	if sharedTerm != nil {
		sharedTerm()
	}
	os.Exit(code)
}

func sharedDSN(t *testing.T) string {
	t.Helper()
	sharedOnce.Do(func() {
		ctx := context.Background()
		pgC, err := postgres.Run(ctx, "postgres:16-alpine",
			postgres.WithDatabase("chat_db"),
			postgres.WithUsername("chat"),
			postgres.WithPassword("chat"),
			testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2)),
		)
		if err != nil {
			sharedErr = err
			return
		}
		sharedTerm = func() { _ = pgC.Terminate(ctx) }
		sharedURL, err = pgC.ConnectionString(ctx, "sslmode=disable")
		if err != nil {
			sharedErr = err
			return
		}
		if err := applyChatMigrations(ctx, sharedURL, false); err != nil {
			sharedErr = err
		}
	})
	if sharedErr != nil {
		t.Fatalf("shared postgres: %v", sharedErr)
	}
	return sharedURL
}

func applyChatMigrations(ctx context.Context, dsn string, includeFinalize bool) error {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()

	dir := filepath.Join("..", "..", "db", "migrations")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		if includeFinalize {
			if !strings.Contains(e.Name(), "contacts_finalize") {
				continue
			}
		} else if strings.Contains(e.Name(), "contacts_finalize") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	for _, name := range names {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, string(b)); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

func freshStore(t *testing.T) (*store.Postgres, *fixedClock) {
	t.Helper()
	dsn := sharedDSN(t)
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	tables := []string{
		"chat_messages", "conversation_user_state", "chat_threads", "processed_events", "contacts", "chat_schema_jobs", "outbox",
	}
	for _, tbl := range tables {
		if _, err := admin.Exec(ctx, "TRUNCATE "+tbl+" CASCADE"); err != nil {
			admin.Close()
			t.Fatal(err)
		}
	}
	admin.Close()

	clock := &fixedClock{t: time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)}
	pg, err := store.NewPostgres(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	pg.Now = clock.Now
	t.Cleanup(pg.Close)
	store.ResetMetricsForTest()
	return pg, clock
}

func TestEnsureThreadSameEventTwice(t *testing.T) {
	pg, _ := freshStore(t)
	ctx := context.Background()
	callID := uuid.New()
	a, b := uuid.New(), uuid.New()

	id1, err := pg.EnsureThreadFromMutualLike(ctx, callID, a, b, "")
	if err != nil {
		t.Fatal(err)
	}
	id2, err := pg.EnsureThreadFromMutualLike(ctx, callID, a, b, "")
	if err != nil {
		t.Fatal(err)
	}
	if id1 != id2 {
		t.Fatalf("thread ids differ: %s vs %s", id1, id2)
	}
	if store.ContactsCreatedTotal() != 1 {
		t.Fatalf("contacts created=%d", store.ContactsCreatedTotal())
	}
	if store.DuplicateEventIgnoredTotal() != 1 {
		t.Fatalf("duplicate ignored=%d", store.DuplicateEventIgnoredTotal())
	}
}

func TestEnsureThreadSecondMeetingSamePair(t *testing.T) {
	pg, _ := freshStore(t)
	ctx := context.Background()
	a, b := uuid.New(), uuid.New()
	call1, call2 := uuid.New(), uuid.New()

	id1, err := pg.EnsureThreadFromMutualLike(ctx, call1, a, b, "")
	if err != nil {
		t.Fatal(err)
	}
	id2, err := pg.EnsureThreadFromMutualLike(ctx, call2, a, b, "")
	if err != nil {
		t.Fatal(err)
	}
	if id1 != id2 {
		t.Fatalf("expected one thread, got %s and %s", id1, id2)
	}
	if n := threadCount(ctx, t, pg); n != 1 {
		t.Fatalf("thread count=%d", n)
	}
	if c := contactCount(ctx, t, pg); c != 1 {
		t.Fatalf("active contact count=%d", c)
	}
	if store.DuplicateEventIgnoredTotal() != 1 {
		t.Fatalf("duplicate ignored=%d", store.DuplicateEventIgnoredTotal())
	}
}

func TestEnsureThreadConcurrentSamePair(t *testing.T) {
	pg, _ := freshStore(t)
	ctx := context.Background()
	a, b := uuid.New(), uuid.New()
	call1, call2 := uuid.New(), uuid.New()

	errCh := make(chan error, 2)
	go func() {
		_, err := pg.EnsureThreadFromMutualLike(ctx, call1, a, b, "")
		errCh <- err
	}()
	go func() {
		_, err := pg.EnsureThreadFromMutualLike(ctx, call2, a, b, "")
		errCh <- err
	}()
	for i := 0; i < 2; i++ {
		if err := <-errCh; err != nil {
			t.Fatal(err)
		}
	}
	if n := threadCount(ctx, t, pg); n != 1 {
		t.Fatalf("thread count=%d", n)
	}
	if c := contactCount(ctx, t, pg); c != 1 {
		t.Fatalf("contact count=%d", c)
	}
}

func TestEnsureThreadRetryAfterProcessedEventOnly(t *testing.T) {
	pg, clock := freshStore(t)
	ctx := context.Background()
	callID := uuid.New()
	a, b := uuid.New(), uuid.New()

	_, err := pg.Pool().Exec(ctx, `
		INSERT INTO processed_events (call_id, processed_at) VALUES ($1, $2)`, callID, clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	threadID, err := pg.EnsureThreadFromMutualLike(ctx, callID, a, b, "")
	if err != nil {
		t.Fatal(err)
	}
	if threadID == uuid.Nil {
		t.Fatal("expected thread")
	}
	ok, err := pg.AreContacts(ctx, a, b)
	if err != nil || !ok {
		t.Fatalf("contacts=%v err=%v", ok, err)
	}
}

func TestBackfillDuplicateFixture(t *testing.T) {
	dsn := sharedDSN(t)
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	tables := []string{"chat_messages", "chat_threads", "processed_events", "contacts", "chat_schema_jobs"}
	for _, tbl := range tables {
		if _, err := admin.Exec(ctx, "TRUNCATE "+tbl+" CASCADE"); err != nil {
			admin.Close()
			t.Fatal(err)
		}
	}
	fixture, err := os.ReadFile("testdata/duplicate_threads_fixture.sql")
	if err != nil {
		admin.Close()
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, string(fixture)); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	admin.Close()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	clock := &fixedClock{t: time.Date(2026, 11, 6, 15, 0, 0, 0, time.UTC)}
	rep1, err := backfill.Run(ctx, pool, backfill.Options{Now: clock.Now})
	if err != nil {
		pool.Close()
		t.Fatal(err)
	}
	if rep1.MessageCountBefore != rep1.MessageCountAfter {
		t.Fatalf("message counts: before=%d after=%d", rep1.MessageCountBefore, rep1.MessageCountAfter)
	}
	if rep1.ThreadsMerged != 3 {
		t.Fatalf("merged=%d want 3", rep1.ThreadsMerged)
	}
	if rep1.ContactsCreated != 3 {
		t.Fatalf("contacts=%d want 3", rep1.ContactsCreated)
	}
	var threads, contacts int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM chat_threads`).Scan(&threads); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM contacts WHERE status='active'`).Scan(&contacts); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	if threads != 3 || contacts != 3 {
		t.Fatalf("threads=%d contacts=%d", threads, contacts)
	}
	rep2, err := backfill.Run(ctx, pool, backfill.Options{Now: clock.Now})
	pool.Close()
	if err != nil {
		t.Fatal(err)
	}
	if rep2.ThreadsMerged != 0 || rep2.MessagesMoved != 0 {
		t.Fatalf("second run changed data: %+v", rep2)
	}

	orderPool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	var bodies []string
	msgRows, err := orderPool.Query(ctx, `
		SELECT m.body FROM chat_messages m
		JOIN chat_threads t ON t.id = m.thread_id
		WHERE t.user_a = '22222222-2222-4222-8222-222222222201'
		  AND t.user_b = '44444444-4444-4444-8444-444444444401'
		ORDER BY m.created_at ASC`)
	if err != nil {
		orderPool.Close()
		t.Fatal(err)
	}
	for msgRows.Next() {
		var b string
		if err := msgRows.Scan(&b); err != nil {
			msgRows.Close()
			orderPool.Close()
			t.Fatal(err)
		}
		bodies = append(bodies, b)
	}
	msgRows.Close()
	orderPool.Close()
	if len(bodies) != 3 || bodies[0] != "t1" || bodies[1] != "t2" || bodies[2] != "t3" {
		t.Fatalf("message order=%v", bodies)
	}

	applyFinalizeIfNeeded(ctx, t, dsn)
}

func finalizeApplied(ctx context.Context, pool *pgxpool.Pool) (bool, error) {
	var nullable string
	err := pool.QueryRow(ctx, `
		SELECT is_nullable FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = 'chat_threads' AND column_name = 'contact_id'`).Scan(&nullable)
	if err != nil {
		return false, err
	}
	return nullable == "NO", nil
}

func applyFinalizeIfNeeded(ctx context.Context, t *testing.T, dsn string) {
	t.Helper()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	ok, err := finalizeApplied(ctx, pool)
	pool.Close()
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		return
	}
	if err := applyChatMigrations(ctx, dsn, true); err != nil {
		t.Fatal(err)
	}
}

func threadCount(ctx context.Context, t *testing.T, pg *store.Postgres) int {
	t.Helper()
	var n int
	if err := pg.Pool().QueryRow(ctx, `SELECT COUNT(*) FROM chat_threads`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func contactCount(ctx context.Context, t *testing.T, pg *store.Postgres) int {
	t.Helper()
	var n int
	if err := pg.Pool().QueryRow(ctx, `SELECT COUNT(*) FROM contacts WHERE status='active'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestRemoveContactEmitsOnce(t *testing.T) {
	pg, _ := freshStore(t)
	ctx := context.Background()
	a, b := uuid.New(), uuid.New()
	threadID, err := pg.EnsureThreadFromMutualLike(ctx, uuid.New(), a, b, "")
	if err != nil {
		t.Fatal(err)
	}
	_ = threadID
	if err := pg.RemoveContact(ctx, a, b); err != nil {
		t.Fatal(err)
	}
	var contactID uuid.UUID
	low, high := a, b
	if a.String() > b.String() {
		low, high = b, a
	}
	if err := pg.Pool().QueryRow(ctx, `SELECT id FROM contacts WHERE user_low=$1 AND user_high=$2`, low, high).Scan(&contactID); err != nil {
		t.Fatal(err)
	}
	n, err := pg.CountOutboxByKey(ctx, "contact_removed:"+contactID.String())
	if err != nil || n != 1 {
		t.Fatalf("outbox count=%d err=%v", n, err)
	}
	if err := pg.RemoveContact(ctx, a, b); err == nil {
		t.Fatal("expected error on second remove")
	}
	n2, _ := pg.CountOutboxByKey(ctx, "contact_removed:"+contactID.String())
	if n2 != 1 {
		t.Fatalf("outbox duplicated: %d", n2)
	}
	if store.ContactsRemovedTotal() != 1 {
		t.Fatalf("metric=%d", store.ContactsRemovedTotal())
	}
}

func TestNewMutualLikeAfterRemove(t *testing.T) {
	pg, _ := freshStore(t)
	ctx := context.Background()
	a, b := uuid.New(), uuid.New()
	id1, err := pg.EnsureThreadFromMutualLike(ctx, uuid.New(), a, b, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := pg.RemoveContact(ctx, a, b); err != nil {
		t.Fatal(err)
	}
	id2, err := pg.EnsureThreadFromMutualLike(ctx, uuid.New(), a, b, "")
	if err != nil {
		t.Fatal(err)
	}
	if id1 == id2 {
		t.Fatal("expected new thread after remove")
	}
	if contactCount(ctx, t, pg) != 1 {
		t.Fatalf("active contacts=%d", contactCount(ctx, t, pg))
	}
}

func TestHiddenChatResurfacesOnMessage(t *testing.T) {
	pg, clock := freshStore(t)
	ctx := context.Background()
	a, b := uuid.New(), uuid.New()
	threadID, err := pg.EnsureThreadFromMutualLike(ctx, uuid.New(), a, b, "")
	if err != nil {
		t.Fatal(err)
	}
	hidden := true
	if _, err := pg.UpsertConversationState(ctx, threadID, a, store.StatePatch{Hidden: &hidden}); err != nil {
		t.Fatal(err)
	}
	rows, err := pg.ListThreadsForUser(ctx, a)
	if err != nil || len(rows) != 0 {
		t.Fatalf("hidden listed: %d err=%v", len(rows), err)
	}
	if _, err := pg.SendMessageActive(ctx, threadID, b, "ping", ""); err != nil {
		t.Fatal(err)
	}
	rows, err = pg.ListThreadsForUser(ctx, a)
	if err != nil || len(rows) != 1 {
		t.Fatalf("after message threads=%d err=%v", len(rows), err)
	}
	_ = clock
}

func TestClearHistoryPerUser(t *testing.T) {
	pg, clock := freshStore(t)
	ctx := context.Background()
	a, b := uuid.New(), uuid.New()
	threadID, err := pg.EnsureThreadFromMutualLike(ctx, uuid.New(), a, b, "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = pg.SendMessageActive(ctx, threadID, a, "old", "")
	if err != nil {
		t.Fatal(err)
	}
	clock.t = clock.t.Add(time.Minute)
	if _, err := pg.UpsertConversationState(ctx, threadID, a, store.StatePatch{ClearHistory: true}); err != nil {
		t.Fatal(err)
	}
	msgsA, _ := pg.ListMessagesFiltered(ctx, threadID, a, 50)
	if len(msgsA) != 0 {
		t.Fatalf("cleared user saw %d", len(msgsA))
	}
	msgsB, _ := pg.ListMessagesFiltered(ctx, threadID, b, 50)
	if len(msgsB) != 1 {
		t.Fatalf("peer saw %d", len(msgsB))
	}
	ok, _ := pg.AreContacts(ctx, a, b)
	if !ok {
		t.Fatal("contact removed by clear")
	}
}

func TestAreContactsRequiresActive(t *testing.T) {
	pg, _ := freshStore(t)
	ctx := context.Background()
	a, b := uuid.New(), uuid.New()
	_, err := pg.EnsureThreadFromMutualLike(ctx, uuid.New(), a, b, "")
	if err != nil {
		t.Fatal(err)
	}
	ok, err := pg.AreContacts(ctx, a, b)
	if err != nil || !ok {
		t.Fatalf("active=%v err=%v", ok, err)
	}
	if err := pg.RemoveContact(ctx, a, b); err != nil {
		t.Fatal(err)
	}
	ok, err = pg.AreContacts(ctx, a, b)
	if err != nil || ok {
		t.Fatalf("removed active=%v err=%v", ok, err)
	}
}

func TestInviteLinkCreatesContactAndThread(t *testing.T) {
	pg, _ := freshStore(t)
	ctx := context.Background()
	inviter := uuid.New()
	redeemer := uuid.New()

	raw, _, err := pg.CreateOrResetInvite(ctx, inviter, nil)
	if err != nil {
		t.Fatal(err)
	}
	prev, err := pg.PreviewInvite(ctx, raw)
	if err != nil || !prev.Valid {
		t.Fatalf("preview valid=%v err=%v", prev.Valid, err)
	}
	res, err := pg.RedeemInvite(ctx, raw, redeemer)
	if err != nil {
		t.Fatal(err)
	}
	if res.InviterID != inviter {
		t.Fatalf("inviter=%s", res.InviterID)
	}
	if contactCount(ctx, t, pg) != 1 {
		t.Fatalf("contacts=%d", contactCount(ctx, t, pg))
	}
	if n := threadCount(ctx, t, pg); n != 1 {
		t.Fatalf("threads=%d", n)
	}
	ok, err := pg.AreContacts(ctx, inviter, redeemer)
	if err != nil || !ok {
		t.Fatalf("are contacts=%v err=%v", ok, err)
	}
}

func TestInviteSelfRedeemRejected(t *testing.T) {
	pg, _ := freshStore(t)
	ctx := context.Background()
	user := uuid.New()
	raw, _, err := pg.CreateOrResetInvite(ctx, user, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pg.RedeemInvite(ctx, raw, user); err != store.ErrInviteUnavailable {
		t.Fatalf("err=%v", err)
	}
}
