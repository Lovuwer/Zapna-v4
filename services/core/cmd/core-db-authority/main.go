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

type authorityRunner func(context.Context, databasemigrate.AuthorityConfig) error

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	os.Exit(runCLI(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr, databasemigrate.Cutover))
}

func runCLI(ctx context.Context, args []string, lookup func(string) string, stdout, stderr io.Writer, run authorityRunner) int {
	if len(args) != 1 || args[0] != "cutover" || lookup == nil || stdout == nil || stderr == nil || run == nil {
		_, _ = io.WriteString(stderr, "database authority failed\n")
		return 1
	}
	config := databasemigrate.AuthorityConfig{
		AdminDatabaseURL: strings.TrimSpace(lookup("ZAPNA_DATABASE_ADMIN_URL")),
		MigratorPassword: lookup("ZAPNA_MIGRATOR_PASSWORD"),
		ApplicationRole:  strings.TrimSpace(lookup("ZAPNA_APPLICATION_ROLE")),
		CandidateSHA:     strings.TrimSpace(lookup("ZAPNA_CANDIDATE_SHA")),
		ReleaseID:        strings.TrimSpace(lookup("ZAPNA_RELEASE_ID")),
		EvidenceHashSalt: lookup("ZAPNA_EVIDENCE_HASH_SALT"),
		EvidenceOut:      strings.TrimSpace(lookup("ZAPNA_AUTHORITY_EVIDENCE_OUT")),
	}
	if config.AdminDatabaseURL == "" || config.MigratorPassword == "" || config.ApplicationRole == "" || config.CandidateSHA == "" ||
		config.ReleaseID == "" || config.EvidenceHashSalt == "" || config.EvidenceOut == "" || run(ctx, config) != nil {
		_, _ = io.WriteString(stderr, "database authority failed\n")
		return 1
	}
	_, _ = fmt.Fprintln(stdout, "database authority established")
	return 0
}
