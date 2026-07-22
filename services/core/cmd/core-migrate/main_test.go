package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/zapna/core/internal/databasemigrate"
)

func TestRunCLIUsesOnlyDedicatedMigrationInputs(t *testing.T) {
	values := validMigrationEnvironment()
	values["ZAPNA_DATABASE_URL"] = "postgres://runtime:must-not-be-read@example/runtime"
	values["ZAPNA_DATABASE_ADMIN_URL"] = "postgres://admin:must-not-be-read@example/admin"
	requested := map[string]bool{}
	var received databasemigrate.MigrationConfig
	var stdout, stderr strings.Builder
	code := runCLI(context.Background(), nil, func(name string) string {
		requested[name] = true
		return values[name]
	}, &stdout, &stderr, func(_ context.Context, config databasemigrate.MigrationConfig) error {
		received = config
		return nil
	}, func(context.Context, string, string) error { return nil })
	if code != 0 || received.DatabaseURL != values["ZAPNA_MIGRATOR_DATABASE_URL"] || received.EvidenceOut != values["ZAPNA_MIGRATION_EVIDENCE_OUT"] {
		t.Fatalf("runCLI code/config = %d %#v", code, received)
	}
	if requested["ZAPNA_DATABASE_URL"] || requested["ZAPNA_DATABASE_ADMIN_URL"] {
		t.Fatalf("privileged fallback requested: %#v", requested)
	}
	if stdout.String() != "migrations applied\n" || stderr.Len() != 0 || strings.Contains(stdout.String(), "postgres://") {
		t.Fatalf("bounded output stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestRunCLIFailsClosedWithoutPrintingConfiguration(t *testing.T) {
	for _, test := range []struct {
		name   string
		args   []string
		mutate func(map[string]string)
		run    migrationRunner
	}{
		{name: "arguments", args: []string{"unexpected"}},
		{name: "missing migrator URL", mutate: func(values map[string]string) { delete(values, "ZAPNA_MIGRATOR_DATABASE_URL") }},
		{name: "runtime fallback only", mutate: func(values map[string]string) {
			delete(values, "ZAPNA_MIGRATOR_DATABASE_URL")
			values["ZAPNA_DATABASE_URL"] = "postgres://runtime:secret@example/runtime"
		}},
		{name: "missing directory", mutate: func(values map[string]string) { delete(values, "ZAPNA_CORE_MIGRATIONS_DIR") }},
		{name: "missing candidate", mutate: func(values map[string]string) { delete(values, "ZAPNA_CANDIDATE_SHA") }},
		{name: "missing release", mutate: func(values map[string]string) { delete(values, "ZAPNA_RELEASE_ID") }},
		{name: "missing salt", mutate: func(values map[string]string) { delete(values, "ZAPNA_EVIDENCE_HASH_SALT") }},
		{name: "missing evidence", mutate: func(values map[string]string) { delete(values, "ZAPNA_MIGRATION_EVIDENCE_OUT") }},
		{name: "runner failure", run: func(context.Context, databasemigrate.MigrationConfig) error { return errors.New("provider detail") }},
	} {
		t.Run(test.name, func(t *testing.T) {
			values := validMigrationEnvironment()
			if test.mutate != nil {
				test.mutate(values)
			}
			run := test.run
			if run == nil {
				run = func(context.Context, databasemigrate.MigrationConfig) error { return nil }
			}
			var stdout, stderr strings.Builder
			if code := runCLI(context.Background(), test.args, func(name string) string { return values[name] }, &stdout, &stderr, run, func(context.Context, string, string) error { return nil }); code == 0 {
				t.Fatal("runCLI unexpectedly succeeded")
			}
			if stdout.Len() != 0 || stderr.String() != "migration failed\n" || strings.Contains(stderr.String(), "postgres://") || strings.Contains(stderr.String(), "provider detail") {
				t.Fatalf("unbounded failure output stdout=%q stderr=%q", stdout.String(), stderr.String())
			}
		})
	}
}

func TestRunCLIBaselineFixtureUsesOnlyExplicitNOBYPASSInput(t *testing.T) {
	values := map[string]string{
		"ZAPNA_TEST_NOBYPASS_BASELINE_DATABASE_URL": "postgres://application:opaque@postgres:5432/target?sslmode=disable",
		"ZAPNA_CORE_MIGRATIONS_DIR":                 "C:/workspace/services/core/migrations",
		"ZAPNA_MIGRATOR_DATABASE_URL":               "postgres://migrator:must-not-be-read@postgres/target",
		"ZAPNA_DATABASE_URL":                        "postgres://runtime:must-not-be-read@postgres/target",
	}
	requested := map[string]bool{}
	var gotURL, gotDirectory string
	var stdout, stderr strings.Builder
	code := runCLI(context.Background(), []string{"baseline-fixture"}, func(name string) string {
		requested[name] = true
		return values[name]
	}, &stdout, &stderr, func(context.Context, databasemigrate.MigrationConfig) error {
		t.Fatal("deployment migration runner was called")
		return nil
	}, func(_ context.Context, databaseURL, migrationDirectory string) error {
		gotURL, gotDirectory = databaseURL, migrationDirectory
		return nil
	})
	if code != 0 || gotURL != values["ZAPNA_TEST_NOBYPASS_BASELINE_DATABASE_URL"] || gotDirectory != values["ZAPNA_CORE_MIGRATIONS_DIR"] {
		t.Fatalf("baseline code=%d url=%q directory=%q", code, gotURL, gotDirectory)
	}
	if requested["ZAPNA_MIGRATOR_DATABASE_URL"] || requested["ZAPNA_DATABASE_URL"] || stdout.String() != "baseline prepared\n" || stderr.Len() != 0 {
		t.Fatalf("baseline requested=%v stdout=%q stderr=%q", requested, stdout.String(), stderr.String())
	}
}

func validMigrationEnvironment() map[string]string {
	return map[string]string{
		"ZAPNA_MIGRATOR_DATABASE_URL":  "postgres://zapna_core_migrator:opaque@postgres:5432/zapna?sslmode=disable",
		"ZAPNA_CORE_MIGRATIONS_DIR":    "C:/workspace/services/core/migrations",
		"ZAPNA_CANDIDATE_SHA":          strings.Repeat("a", 40),
		"ZAPNA_RELEASE_ID":             "release-1",
		"ZAPNA_EVIDENCE_HASH_SALT":     strings.Repeat("s", 32),
		"ZAPNA_MIGRATION_EVIDENCE_OUT": "C:/evidence/migration.json",
	}
}
