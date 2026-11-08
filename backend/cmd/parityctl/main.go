package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"os"
	"time"

	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
	identityv1 "github.com/parity/parity/gen/go/parity/identity/v1"
	matchingv1 "github.com/parity/parity/gen/go/parity/matching/v1"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/parity/parity/pkg/service"
	"github.com/parity/parity/pkg/service/grpcauth"
	"github.com/parity/parity/services/chat/backfill"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const callerName = "parityctl"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	ctx := context.Background()
	switch os.Args[1] {
	case "help", "-h", "--help":
		usage()
	case "penalties":
		runPenalties(ctx, os.Args[2:])
	case "suppressions":
		runSuppressions(ctx, os.Args[2:])
	case "invite":
		runInvite(ctx, os.Args[2:])
	case "queue":
		runQueue(ctx, os.Args[2:])
	case "contacts":
		runContacts(ctx, os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Print(`parityctl — operator CLI for Parity

Talks to matching, identity, and chat over service-authenticated gRPC
(Service DNS / compose names, not pod IPs). Does not go through the user gateway.

Usage:
  parityctl penalties clear [--user UUID] [--sql]
  parityctl suppressions clear [--sql]
  parityctl invite create [--code CODE] [--sql]
  parityctl queue ls [--sql]
  parityctl contacts backfill [--dsn URL] [--sql]

--sql talks to Postgres directly (break-glass / migrations). Prefer gRPC.

Env:
  PARITY_SERVICE_PRIVATE_KEY   (default deploy/compose/service-keys/parityctl.key.pem)
  PARITY_MATCHING_GRPC_ADDR    (default 127.0.0.1:50051)
  PARITY_IDENTITY_GRPC_ADDR    (default 127.0.0.1:50052)
  PARITY_CHAT_GRPC_ADDR        (default 127.0.0.1:50056)
  PARITY_MATCHING_DATABASE_URL
  PARITY_IDENTITY_DATABASE_URL
  PARITY_CHAT_DATABASE_URL
  PARITY_CONFIG
`)
}

func ctlConfig() service.ParityctlConfig {
	cfg, err := service.Load[service.ParityctlConfig](service.OSEnv{})
	if err != nil {
		fatal("config: %v", err)
	}
	return cfg
}

func hasFlag(args []string, name string) bool {
	for _, a := range args {
		if a == name {
			return true
		}
	}
	return false
}

func flagValue(args []string, name string) string {
	for i := 0; i < len(args); i++ {
		if args[i] == name && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

func dial(target, audience string) *grpc.ClientConn {
	cfg := ctlConfig()
	priv, err := grpcauth.LoadPrivateKey(cfg.PrivateKeyPath())
	if err != nil {
		fatal("service key: %v\nset PARITY_SERVICE_PRIVATE_KEY", err)
	}
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor(callerName, priv, audience, 2*time.Minute)),
	)
	if err != nil {
		fatal("dial %s: %v", target, err)
	}
	return conn
}

func runPenalties(ctx context.Context, args []string) {
	if len(args) < 1 || args[0] != "clear" {
		fatal("usage: parityctl penalties clear [--user UUID] [--sql]")
	}
	userID := flagValue(args[1:], "--user")
	if hasFlag(args[1:], "--sql") {
		clearPenaltiesSQL(ctx, userID)
		return
	}
	cfg := ctlConfig()
	conn := dial(cfg.Peers.Matching, "matching")
	defer conn.Close()
	cli := matchingv1.NewMatchingServiceClient(conn)
	resp, err := cli.AdminClearPenalties(ctx, &matchingv1.AdminClearPenaltiesRequest{UserId: userID})
	if err != nil {
		fatal("penalties clear: %v", err)
	}
	fmt.Printf("cleared penalties on %d queue row(s)\n", resp.GetRowsAffected())
}

func clearPenaltiesSQL(ctx context.Context, userID string) {
	conn := mustConn(ctx, ctlConfig().MatchingURL(service.OSEnv{}))
	defer conn.Close(ctx)
	var n int64
	if userID != "" {
		uid, perr := uuid.Parse(userID)
		if perr != nil {
			fatal("invalid --user: %v", perr)
		}
		tag, err := conn.Exec(ctx, `
			UPDATE queue_entries
			SET decline_cooldown_until = NULL, accept_miss_streak = 0
			WHERE user_id = $1`, uid)
		if err != nil {
			fatal("clear penalties: %v", err)
		}
		n = tag.RowsAffected()
	} else {
		tag, err := conn.Exec(ctx, `
			UPDATE queue_entries
			SET decline_cooldown_until = NULL, accept_miss_streak = 0`)
		if err != nil {
			fatal("clear penalties: %v", err)
		}
		n = tag.RowsAffected()
	}
	fmt.Printf("cleared penalties on %d queue row(s) (--sql)\n", n)
}

func runSuppressions(ctx context.Context, args []string) {
	if len(args) < 1 || args[0] != "clear" {
		fatal("usage: parityctl suppressions clear [--sql]")
	}
	if hasFlag(args[1:], "--sql") {
		conn := mustConn(ctx, ctlConfig().MatchingURL(service.OSEnv{}))
		defer conn.Close(ctx)
		tag, err := conn.Exec(ctx, `DELETE FROM pair_suppressions`)
		if err != nil {
			fatal("clear suppressions: %v", err)
		}
		fmt.Printf("removed %d pair suppression(s) (--sql)\n", tag.RowsAffected())
		return
	}
	cfg := ctlConfig()
	conn := dial(cfg.Peers.Matching, "matching")
	defer conn.Close()
	cli := matchingv1.NewMatchingServiceClient(conn)
	resp, err := cli.AdminClearSuppressions(ctx, &matchingv1.AdminClearSuppressionsRequest{})
	if err != nil {
		fatal("suppressions clear: %v", err)
	}
	fmt.Printf("removed %d pair suppression(s)\n", resp.GetRowsAffected())
}

func runInvite(ctx context.Context, args []string) {
	if len(args) < 1 || args[0] != "create" {
		fatal("usage: parityctl invite create [--code CODE] [--sql]")
	}
	code := flagValue(args[1:], "--code")
	if hasFlag(args[1:], "--sql") {
		if code == "" {
			code = randomCode(10)
		}
		conn := mustConn(ctx, ctlConfig().IdentityURL())
		defer conn.Close(ctx)
		hash := sha256.Sum256([]byte(code))
		_, err := conn.Exec(ctx, `INSERT INTO invite_codes (id, code_hash) VALUES ($1, $2)`, uuid.New(), hash[:])
		if err != nil {
			fatal("create invite: %v", err)
		}
		fmt.Printf("invite code: %s (--sql)\n", code)
		return
	}
	cfg := ctlConfig()
	conn := dial(cfg.Peers.Identity, "identity")
	defer conn.Close()
	cli := identityv1.NewIdentityServiceClient(conn)
	resp, err := cli.AdminCreateInvite(ctx, &identityv1.AdminCreateInviteRequest{Code: code})
	if err != nil {
		fatal("invite create: %v", err)
	}
	fmt.Printf("invite code: %s\n", resp.GetCode())
}

func runQueue(ctx context.Context, args []string) {
	if len(args) < 1 || args[0] != "ls" {
		fatal("usage: parityctl queue ls [--sql]")
	}
	if hasFlag(args[1:], "--sql") {
		printQueueSQL(ctx)
		return
	}
	cfg := ctlConfig()
	conn := dial(cfg.Peers.Matching, "matching")
	defer conn.Close()
	cli := matchingv1.NewMatchingServiceClient(conn)
	resp, err := cli.AdminListQueue(ctx, &matchingv1.AdminListQueueRequest{Limit: 50})
	if err != nil {
		fatal("queue ls: %v", err)
	}
	fmt.Printf("%-36s  %-10s  %-8s  miss  cooldown_until\n", "user_id", "state", "area")
	for _, e := range resp.GetEntries() {
		cd := "-"
		if e.GetDeclineCooldownUntil() != nil && e.GetDeclineCooldownUntil().IsValid() {
			cd = e.GetDeclineCooldownUntil().AsTime().UTC().Format(time.RFC3339)
		}
		fmt.Printf("%s  %-10s  %-8s  %4d  %s\n", e.GetUserId(), e.GetState(), e.GetCoarseArea(), e.GetAcceptMissStreak(), cd)
	}
}

func printQueueSQL(ctx context.Context) {
	conn := mustConn(ctx, ctlConfig().MatchingURL(service.OSEnv{}))
	defer conn.Close(ctx)
	rows, err := conn.Query(ctx, `
		SELECT user_id, state, coarse_area, prefer_soft_match, accept_miss_streak,
		       decline_cooldown_until, joined_at
		FROM queue_entries
		ORDER BY joined_at DESC
		LIMIT 50`)
	if err != nil {
		fatal("queue ls: %v", err)
	}
	defer rows.Close()
	fmt.Printf("%-36s  %-10s  %-8s  miss  cooldown_until\n", "user_id", "state", "area")
	for rows.Next() {
		var uid uuid.UUID
		var state, area string
		var soft bool
		var miss int
		var until *time.Time
		var joined time.Time
		if err := rows.Scan(&uid, &state, &area, &soft, &miss, &until, &joined); err != nil {
			fatal("%v", err)
		}
		cd := "-"
		if until != nil {
			cd = until.UTC().Format(time.RFC3339)
		}
		fmt.Printf("%s  %-10s  %-8s  %4d  %s\n", uid, state, area, miss, cd)
	}
	if err := rows.Err(); err != nil {
		fatal("%v", err)
	}
}

func runContacts(ctx context.Context, args []string) {
	if len(args) < 1 || args[0] != "backfill" {
		fatal("usage: parityctl contacts backfill [--dsn URL] [--sql]")
	}
	if hasFlag(args[1:], "--sql") {
		dsn := flagValue(args[1:], "--dsn")
		if dsn == "" {
			dsn = ctlConfig().ChatURL(service.OSEnv{})
		}
		pool, err := pgxpool.New(ctx, dsn)
		if err != nil {
			fatal("chat db: %v", err)
		}
		defer pool.Close()
		rep, err := backfill.Run(ctx, pool, backfill.Options{Log: slog.Default()})
		if err != nil {
			fatal("contacts backfill: %v", err)
		}
		fmt.Printf("pairs=%d contacts_created=%d threads_merged=%d messages_moved=%d (--sql)\n",
			rep.PairsProcessed, rep.ContactsCreated, rep.ThreadsMerged, rep.MessagesMoved)
		return
	}
	cfg := ctlConfig()
	conn := dial(cfg.Peers.Chat, "chat")
	defer conn.Close()
	cli := chatv1.NewChatServiceClient(conn)
	resp, err := cli.AdminBackfillContacts(ctx, &chatv1.AdminBackfillContactsRequest{})
	if err != nil {
		fatal("contacts backfill: %v", err)
	}
	fmt.Printf("pairs=%d contacts_created=%d threads_merged=%d messages_moved=%d\n",
		resp.GetPairsProcessed(), resp.GetContactsCreated(), resp.GetThreadsMerged(), resp.GetMessagesMoved())
}

func mustConn(ctx context.Context, url string) *pgx.Conn {
	c, err := pgx.Connect(ctx, url)
	if err != nil {
		fatal("db: %v\nurl: %s", err, url)
	}
	return c
}

func randomCode(n int) string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		fatal("rand: %v", err)
	}
	out := make([]byte, n)
	for i := range b {
		out[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(out)
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
