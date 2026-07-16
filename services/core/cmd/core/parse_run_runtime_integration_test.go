//go:build integration

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
	"github.com/zapna/core/internal/databasemigrate"
	"github.com/zapna/core/internal/uploads"
)

func TestProductionImportParseWorkerRuntimeBuildsSharedClientAndStopsBeforeClose(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("ZAPNA_TEST_DATABASE_URL"))
	migratorDSN := strings.TrimSpace(os.Getenv("ZAPNA_TEST_MIGRATOR_DATABASE_URL"))
	if dsn == "" || migratorDSN == "" || dsn == migratorDSN {
		t.Fatal("distinct ZAPNA_TEST_MIGRATOR_DATABASE_URL and ZAPNA_TEST_DATABASE_URL are required for the Plan 11 production runtime test")
	}
	ctx := context.Background()
	migrationDir, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatalf("resolve migration directory: %v", err)
	}
	if err := databasemigrate.Up(ctx, migratorDSN, migrationDir); err != nil {
		t.Fatalf("apply repository migrations: %v", err)
	}
	migratorPool, err := pgxpool.New(ctx, migratorDSN)
	if err != nil {
		t.Fatalf("open migrator database: %v", err)
	}
	migrator, err := rivermigrate.New(riverpgxv5.New(migratorPool), nil)
	if err != nil {
		migratorPool.Close()
		t.Fatalf("construct official River migrator: %v", err)
	}
	if _, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		migratorPool.Close()
		t.Fatalf("apply official River schema: %v", err)
	}
	migratorPool.Close()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("open runtime database: %v", err)
	}
	closed := false
	t.Cleanup(func() {
		if !closed {
			pool.Close()
		}
	})
	uploadStore := uploads.NewPostgresUploadStore(pool)
	runtime := productionUploadRuntime{
		pool: pool, readiness: uploads.NewUploadReadinessService(uploadStore, time.Now),
		parseRunSource: uploads.NewReadyStockSheetSourceService(uploadStore, nil, time.Now),
	}
	if err := runtime.ConfigureParseRun(ctx, "v2-033-runtime.1"); err != nil {
		t.Fatalf("configure shared parse runtime: %v", err)
	}
	if runtime.parseRunRuntime == nil || runtime.parseRunStarter == nil {
		t.Fatalf("shared runtime/starter = %#v / %#v", runtime.parseRunRuntime, runtime.parseRunStarter)
	}
	stop, err := runtime.StartParseRunWorker(ctx)
	if err != nil {
		t.Fatalf("start parse worker: %v", err)
	}
	closeParseRunBeforeSharedDependencies(stop, func() {
		pool.Close()
		closed = true
	})()
	if !closed {
		t.Fatal("shared pool was not closed after the River worker stopped")
	}
}
