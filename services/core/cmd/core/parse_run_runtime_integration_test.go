//go:build integration

package main

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/zapna/core/internal/testsupport/integrationdb"
	"github.com/zapna/core/internal/uploads"
)

func TestProductionImportParseWorkerRuntimeBuildsSharedClientAndStopsBeforeClose(t *testing.T) {
	ctx := context.Background()
	migrationDir, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatalf("resolve migration directory: %v", err)
	}
	pool, cleanup, err := integrationdb.OpenMigrated(ctx, "", migrationDir, "parse-runtime")
	if err != nil {
		t.Fatalf("allocate parse runtime database: %v", err)
	}
	closed := false
	t.Cleanup(func() {
		if !closed {
			pool.Close()
		}
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean parse runtime database: %v", err)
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
