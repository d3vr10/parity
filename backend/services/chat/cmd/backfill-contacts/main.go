package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/parity/parity/services/chat/internal/backfill"
)

func main() {
	dsn := flag.String("dsn", os.Getenv("PARITY_CHAT_DATABASE_URL"), "Postgres DSN for chat_db")
	flag.Parse()
	if *dsn == "" {
		slog.Error("missing database URL: set -dsn or PARITY_CHAT_DATABASE_URL")
		os.Exit(2)
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		slog.Error("connect", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	rep, err := backfill.Run(ctx, pool, backfill.Options{Log: slog.Default()})
	if err != nil {
		slog.Error("backfill", "err", err)
		os.Exit(1)
	}
	slog.Info("done",
		"pairs", rep.PairsProcessed,
		"contacts_created", rep.ContactsCreated,
		"threads_merged", rep.ThreadsMerged,
		"messages_moved", rep.MessagesMoved,
		"msg_before", rep.MessageCountBefore,
		"msg_after", rep.MessageCountAfter,
	)
}
