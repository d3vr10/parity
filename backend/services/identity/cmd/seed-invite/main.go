package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/parity/parity/services/identity/internal/store"
)

func main() {
	code := flag.String("code", "", "invite code plaintext")
	dbURL := flag.String("db", os.Getenv("PARITY_DATABASE_URL"), "postgres url")
	flag.Parse()
	if *code == "" {
		fmt.Fprintln(os.Stderr, "usage: seed-invite -code <code>")
		os.Exit(2)
	}
	if *dbURL == "" {
		*dbURL = "postgres://identity:identity@127.0.0.1:5432/identity_db?sslmode=disable"
	}
	ctx := context.Background()
	pg, err := store.NewPostgres(ctx, *dbURL)
	if err != nil {
		panic(err)
	}
	defer pg.Close()
	if err := pg.InsertInvite(ctx, *code); err != nil {
		panic(err)
	}
	fmt.Println("invite created")
}
