package main

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestRunCLIExecutesOnlyTheConfiguredMigrationDirectory(t *testing.T) {
	var databaseURL, migrationDirectory string
	var stdout, stderr strings.Builder
	code := runCLI(context.Background(), nil, func(name string) string {
		return map[string]string{
			"ZAPNA_DATABASE_URL":        "postgres://app:opaque@postgres:5432/zapna",
			"ZAPNA_CORE_MIGRATIONS_DIR": "/workspace/services/core/migrations",
		}[name]
	}, &stdout, &stderr, func(_ context.Context, receivedURL string, receivedDirectory string) error {
		databaseURL, migrationDirectory = receivedURL, receivedDirectory
		return nil
	})

	if code != 0 || databaseURL != "postgres://app:opaque@postgres:5432/zapna" || migrationDirectory != "/workspace/services/core/migrations" {
		t.Fatalf("runCLI code/config = %d %q %q", code, databaseURL, migrationDirectory)
	}
	if stdout.String() != "migrations applied\n" || stderr.Len() != 0 || strings.Contains(stdout.String(), "postgres://") {
		t.Fatalf("bounded output stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestRunCLIFailsClosedWithoutPrintingConfiguration(t *testing.T) {
	for _, test := range []struct {
		name   string
		args   []string
		lookup func(string) string
		run    migrationRunner
	}{
		{name: "arguments", args: []string{"unexpected"}, lookup: func(string) string { return "configured" }, run: func(context.Context, string, string) error { return nil }},
		{name: "missing database", lookup: func(name string) string {
			if name == "ZAPNA_CORE_MIGRATIONS_DIR" {
				return "/migrations"
			}
			return ""
		}, run: func(context.Context, string, string) error { return nil }},
		{name: "missing directory", lookup: func(name string) string {
			if name == "ZAPNA_DATABASE_URL" {
				return "postgres://opaque"
			}
			return ""
		}, run: func(context.Context, string, string) error { return nil }},
		{name: "runner failure", lookup: func(name string) string {
			return map[string]string{"ZAPNA_DATABASE_URL": "postgres://opaque", "ZAPNA_CORE_MIGRATIONS_DIR": "/migrations"}[name]
		}, run: func(context.Context, string, string) error { return errors.New("provider detail") }},
	} {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			if code := runCLI(context.Background(), test.args, test.lookup, &stdout, &stderr, test.run); code == 0 {
				t.Fatal("runCLI unexpectedly succeeded")
			}
			if stdout.Len() != 0 || stderr.String() != "migration failed\n" || strings.Contains(stderr.String(), "postgres://") || strings.Contains(stderr.String(), "provider detail") {
				t.Fatalf("unbounded failure output stdout=%q stderr=%q", stdout.String(), stderr.String())
			}
		})
	}
}
