package main

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/buildinfo"
	"github.com/zapna/core/internal/uploads"
)

func TestProductionParseRunStarterIsWiredFromUploadRuntime(t *testing.T) {
	runtime := productionUploadRuntime{
		pool:      &pgxpool.Pool{},
		readiness: uploads.NewUploadReadinessService(nil, time.Now),
	}
	options := productionHTTPOptionsWithUploadRuntime(runtimeConfig{}, buildinfo.Default(), &runtime)
	if options.ParseRunStarter == nil {
		t.Fatal("ParseRunStarter is nil despite a production pool and V2-029 readiness service")
	}
}
