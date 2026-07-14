package main

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/uploadrc"
	"github.com/zapna/core/internal/uploads"
)

var lowercaseSHA256 = regexp.MustCompile(`^[0-9a-f]{64}$`)

type candidateSeeder func(context.Context, string, uploadrc.CandidateRuntimeConfig) (uploadrc.CandidateEvidence, error)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	os.Exit(runCLI(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr, uploadrc.SeedProductionCacheCandidate))
}

func runCLI(ctx context.Context, args []string, lookup func(string) string, stdout io.Writer, stderr io.Writer, seed candidateSeeder) int {
	fail := func() int {
		_, _ = io.WriteString(stderr, "cache candidate failed\n")
		return 1
	}
	if len(args) != 0 || lookup == nil || stdout == nil || stderr == nil || seed == nil {
		return fail()
	}
	config, err := uploadrc.LoadCandidateRuntimeConfig(lookup)
	if err != nil {
		return fail()
	}
	evidence, err := seed(ctx, uuid.NewString(), config)
	if err != nil || evidence.SchemaVersion != "v2-029.cache-candidate.v1" ||
		!lowercaseSHA256.MatchString(evidence.UploadIDHash) || evidence.State != uploads.StateScanQueued {
		return fail()
	}
	encoder := json.NewEncoder(stdout)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(evidence); err != nil {
		return fail()
	}
	return 0
}
