package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/zapna/core/internal/uploadrollback"
)

type productionFactory func(context.Context, uploadrollback.ProductionConfig) (*uploadrollback.ProductionExecutor, error)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	os.Exit(runCLI(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr, uploadrollback.NewProductionExecutor))
}

func runCLI(
	ctx context.Context,
	args []string,
	lookup func(string) string,
	stdout io.Writer,
	stderr io.Writer,
	factory productionFactory,
) int {
	fail := func(stage string) int {
		if stderr != nil {
			_, _ = fmt.Fprintf(stderr, "rollback drill failed: %s\n", stage)
		}
		return 1
	}
	if len(args) != 4 || args[0] != "--stack-run-proof-sha256" || args[2] != "--report" ||
		lookup == nil || stdout == nil || stderr == nil || factory == nil ||
		!filepath.IsAbs(args[3]) || !uploadrollback.ValidStackRunProofSHA256(args[1]) {
		return fail("arguments")
	}
	config, err := uploadrollback.LoadProductionConfig(lookup)
	if err != nil {
		return fail("configuration")
	}
	executor, err := factory(ctx, config)
	if err != nil {
		switch {
		case errors.Is(err, uploadrollback.ErrProductionKeyring):
			return fail("executor.keyring")
		case errors.Is(err, uploadrollback.ErrProductionDatabase):
			return fail("executor.database")
		case errors.Is(err, uploadrollback.ErrProductionStorage):
			return fail("executor.storage")
		case errors.Is(err, uploadrollback.ErrProductionVariant):
			return fail("executor.variant")
		default:
			return fail("executor")
		}
	}
	defer executor.Close()
	report := uploadrollback.Run(ctx, args[1], executor, time.Now)
	if err := uploadrollback.WriteReportExclusive(args[3], report); err != nil {
		return fail("report")
	}
	_, _ = fmt.Fprintln(stdout, "rollback drill report recorded")
	if !report.OK {
		return fail("checks")
	}
	return 0
}
