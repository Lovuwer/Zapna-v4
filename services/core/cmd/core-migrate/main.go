package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/zapna/core/internal/databasemigrate"
)

type migrationRunner func(context.Context, databasemigrate.MigrationConfig) error
type baselineRunner func(context.Context, string, string) error

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	os.Exit(runCLI(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr, databasemigrate.Run, databasemigrate.PrepareLegacyBaselineForFixture))
}

func runCLI(ctx context.Context, args []string, lookup func(string) string, stdout io.Writer, stderr io.Writer, run migrationRunner, prepareBaseline baselineRunner) int {
	if lookup == nil || stdout == nil || stderr == nil || run == nil || prepareBaseline == nil {
		_, _ = io.WriteString(stderr, "migration failed\n")
		return 1
	}
	if len(args) == 1 && args[0] == "baseline-fixture" {
		databaseURL := strings.TrimSpace(lookup("ZAPNA_TEST_NOBYPASS_BASELINE_DATABASE_URL"))
		migrationDirectory := strings.TrimSpace(lookup("ZAPNA_CORE_MIGRATIONS_DIR"))
		if databaseURL == "" || migrationDirectory == "" || prepareBaseline(ctx, databaseURL, migrationDirectory) != nil {
			_, _ = io.WriteString(stderr, "migration failed\n")
			return 1
		}
		_, _ = fmt.Fprintln(stdout, "baseline prepared")
		return 0
	}
	if len(args) != 0 {
		_, _ = io.WriteString(stderr, "migration failed\n")
		return 1
	}
	config := databasemigrate.MigrationConfig{
		DatabaseURL:        strings.TrimSpace(lookup("ZAPNA_MIGRATOR_DATABASE_URL")),
		MigrationDirectory: strings.TrimSpace(lookup("ZAPNA_CORE_MIGRATIONS_DIR")),
		CandidateSHA:       strings.TrimSpace(lookup("ZAPNA_CANDIDATE_SHA")),
		ReleaseID:          strings.TrimSpace(lookup("ZAPNA_RELEASE_ID")),
		EvidenceHashSalt:   lookup("ZAPNA_EVIDENCE_HASH_SALT"),
		EvidenceOut:        strings.TrimSpace(lookup("ZAPNA_MIGRATION_EVIDENCE_OUT")),
	}
	if config.DatabaseURL == "" || config.MigrationDirectory == "" || config.CandidateSHA == "" || config.ReleaseID == "" ||
		config.EvidenceHashSalt == "" || config.EvidenceOut == "" || run(ctx, config) != nil {
		_, _ = io.WriteString(stderr, "migration failed\n")
		return 1
	}
	_, _ = fmt.Fprintln(stdout, "migrations applied")
	return 0
}
