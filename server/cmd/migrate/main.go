package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"examprep/server/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	_ = config.LoadDotEnv(".env")
	_ = config.LoadDotEnv(filepath.Join("..", ".env"))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second); defer cancel()
	url := os.Getenv("DATABASE_URL"); if url == "" { log.Fatal("DATABASE_URL is required") }
	pool, err := pgxpool.New(ctx, url); if err != nil { log.Fatal(err) }; defer pool.Close()
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil { log.Fatal(err) }
	dir := "migrations"
	if _, err := os.Stat(dir); err != nil { dir = filepath.Join("server", "migrations") }
	files, err := filepath.Glob(filepath.Join(dir, "*.sql")); if err != nil { log.Fatal(err) }
	for _, migrationPath := range files {
		version := filepath.Base(migrationPath)
		var applied bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version=$1)`, version).Scan(&applied); err != nil { log.Fatal(err) }
		if applied { continue }
		migration, err := os.ReadFile(migrationPath); if err != nil { log.Fatal(err) }
		if _, err := pool.Exec(ctx, string(migration)); err != nil { log.Fatalf("migration %s: %v", version, err) }
		if _, err := pool.Exec(ctx, `INSERT INTO schema_migrations(version) VALUES($1)`, version); err != nil { log.Fatal(err) }
		fmt.Printf("Applied %s to Neon successfully.\n", version)
	}
}
