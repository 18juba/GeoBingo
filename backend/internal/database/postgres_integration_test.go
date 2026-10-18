package database

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestPostgresStatementAndLockTimeouts(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL integration tests")
	}
	t.Setenv("DATABASE_URL", url)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := NewPostgresPool(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, "SET LOCAL statement_timeout='30ms'"); err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(ctx, "SELECT pg_sleep(1)")
	var pgError *pgconn.PgError
	if !errors.As(err, &pgError) || pgError.Code != "57014" {
		t.Fatalf("statement timeout not enforced: %v", err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}

	holder, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Rollback(context.Background())
	// Transaction advisory locks avoid creating or modifying any shared tables.
	key := time.Now().UnixNano()
	if _, err := holder.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", key); err != nil {
		t.Fatal(err)
	}
	waiter, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer waiter.Rollback(context.Background())
	if _, err := waiter.Exec(ctx, "SET LOCAL lock_timeout='30ms'"); err != nil {
		t.Fatal(err)
	}
	_, err = waiter.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", key)
	if !errors.As(err, &pgError) || pgError.Code != "55P03" {
		t.Fatalf("lock timeout not enforced: %v", err)
	}
}
