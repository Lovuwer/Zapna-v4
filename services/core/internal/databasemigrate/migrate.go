package databasemigrate

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const advisoryLockID = 202607140029

var ErrConfiguration = errors.New("database migration configuration is invalid")

// Up applies the repository's Goose migrations under one process-independent
// advisory lock. Long-running services remain migration-free and can depend on
// this bounded one-shot operation instead.
func Up(ctx context.Context, databaseURL string, migrationDirectory string) error {
	databaseURL = strings.TrimSpace(databaseURL)
	migrationDirectory = filepath.Clean(strings.TrimSpace(migrationDirectory))
	if databaseURL == "" || migrationDirectory == "." || !filepath.IsAbs(migrationDirectory) {
		return ErrConfiguration
	}
	database, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return err
	}
	defer database.Close()
	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)
	if err := database.PingContext(ctx); err != nil {
		return err
	}
	if _, err := database.ExecContext(ctx, "SELECT pg_advisory_lock($1)", advisoryLockID); err != nil {
		return err
	}
	defer func() {
		unlockContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = database.ExecContext(unlockContext, "SELECT pg_advisory_unlock($1)", advisoryLockID)
	}()
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.UpContext(ctx, database, migrationDirectory)
}
