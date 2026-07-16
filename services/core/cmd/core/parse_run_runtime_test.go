package main

import (
	"testing"

	"github.com/zapna/core/internal/buildinfo"
	"github.com/zapna/core/internal/importparser"
)

func TestProductionParseRunStarterIsWiredFromUploadRuntime(t *testing.T) {
	starter := importparser.NewParseRunStarter(importparser.ParseRunStarterConfig{})
	runtime := productionUploadRuntime{parseRunStarter: starter}
	options := productionHTTPOptionsWithUploadRuntime(runtimeConfig{}, buildinfo.Default(), &runtime)
	if options.ParseRunStarter != starter {
		t.Fatal("ParseRunStarter does not use the worker runtime's shared River client")
	}
}

func TestImportParseWorkerStopsBeforeSharedDatabaseCloses(t *testing.T) {
	order := []string{}
	closeParseRunBeforeSharedDependencies(
		func() { order = append(order, "worker") },
		func() { order = append(order, "database") },
	)()
	if len(order) != 2 || order[0] != "worker" || order[1] != "database" {
		t.Fatalf("shutdown order = %v", order)
	}
}
