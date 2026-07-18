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

type migrationRunner func(context.Context, string, string) error

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	os.Exit(runCLI(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr, databasemigrate.Up))
}

func runCLI(ctx context.Context, args []string, lookup func(string) string, stdout io.Writer, stderr io.Writer, run migrationRunner) int {
	if len(args) != 0 || lookup == nil || stdout == nil || stderr == nil || run == nil {
		_, _ = io.WriteString(stderr, "migration failed\n")
		return 1
	}
	databaseURL := strings.TrimSpace(lookup("ZAPNA_DATABASE_URL"))
	migrationDirectory := strings.TrimSpace(lookup("ZAPNA_CORE_MIGRATIONS_DIR"))
	if databaseURL == "" || migrationDirectory == "" || run(ctx, databaseURL, migrationDirectory) != nil {
		_, _ = io.WriteString(stderr, "migration failed\n")
		return 1
	}
	_, _ = fmt.Fprintln(stdout, "migrations applied")
	return 0
}
