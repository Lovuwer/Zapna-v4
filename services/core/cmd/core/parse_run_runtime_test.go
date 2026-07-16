package main

import (
	"strings"
	"testing"

	"github.com/zapna/core/internal/buildinfo"
	"github.com/zapna/core/internal/importparser"
)

func TestProductionParseRunStarterIsWiredFromUploadRuntime(t *testing.T) {
	starter := importparser.NewParseRunStarter(importparser.ParseRunStarterConfig{})
	reader := importparser.NewParseRunReadService(importparser.ParseRunReadServiceConfig{})
	runtime := productionUploadRuntime{parseRunStarter: starter, parseRunReader: reader}
	options := productionHTTPOptionsWithUploadRuntime(runtimeConfig{}, buildinfo.Default(), &runtime)
	if options.ParseRunStarter != starter {
		t.Fatal("ParseRunStarter does not use the worker runtime's shared River client")
	}
	if options.ParseRunReader != reader {
		t.Fatal("ParseRunReader does not use the configured runtime/raw database pools")
	}
}

func TestProductionParseRunReaderRequiresCursorSecretWhenUploadRuntimeIsConfigured(t *testing.T) {
	for _, test := range []struct {
		name   string
		secret string
	}{
		{name: "missing"},
		{name: "short", secret: "too-short"},
	} {
		t.Run(test.name, func(t *testing.T) {
			env := parseRunProductionEnvironmentForTest()
			env["ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET"] = test.secret
			_, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
			if err == nil || !strings.Contains(err.Error(), "ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET") {
				t.Fatalf("parse reader cursor secret error = %v", err)
			}
		})
	}

	env := parseRunProductionEnvironmentForTest()
	env["ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET"] = strings.Repeat("c", 32)
	if _, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup); err != nil {
		t.Fatalf("parse reader valid cursor secret: %v", err)
	}
}

func parseRunProductionEnvironmentForTest() testEnv {
	env := readyProductionEnv()
	for name, value := range validUploadRuntimeEnvironmentForTest() {
		env[name] = value
	}
	return env
}

func TestImportParseReadRawExecutorConfigurationIsDistinctAndValidated(t *testing.T) {
	env := testEnv{"ZAPNA_CORE_IMPORT_PARSER_RAW_EXECUTOR_DATABASE_URL": "postgres://raw:raw@localhost/zapna?sslmode=disable"}
	config, err := loadRuntimeConfig(nil, env.lookup)
	if err != nil {
		t.Fatalf("load raw executor config: %v", err)
	}
	if config.ParserRawDatabaseURL != env["ZAPNA_CORE_IMPORT_PARSER_RAW_EXECUTOR_DATABASE_URL"] {
		t.Fatalf("raw DSN was not loaded")
	}
	if _, err := loadRuntimeConfig(nil, testEnv{"ZAPNA_CORE_IMPORT_PARSER_RAW_EXECUTOR_DATABASE_URL": "://invalid"}.lookup); err == nil {
		t.Fatal("invalid raw executor DSN was accepted")
	}
}

func TestImportParseReadClosesRawPoolBeforeCorePool(t *testing.T) {
	order := []string{}
	closeImportParseReadPools(
		func() { order = append(order, "raw") },
		func() { order = append(order, "core") },
	)
	if len(order) != 2 || order[0] != "raw" || order[1] != "core" {
		t.Fatalf("pool shutdown order = %v", order)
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
