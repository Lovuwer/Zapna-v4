package orderlifecycle_test

import (
	"encoding/json"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestOrderLifecycleHasNoRuntimeAuthorityImports(t *testing.T) {
	t.Parallel()

	allowed := map[string]bool{
		"errors":  true,
		"fmt":     true,
		"sort":    true,
		"strings": true,
		"time":    true,
	}
	packages, err := parser.ParseDir(token.NewFileSet(), ".", func(info fs.FileInfo) bool {
		return !strings.HasSuffix(info.Name(), "_test.go")
	}, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range packages {
		for _, file := range pkg.Files {
			for _, imp := range file.Imports {
				path, err := strconv.Unquote(imp.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				if !allowed[path] {
					t.Errorf("non-stdlib or unreviewed production import %q", path)
				}
			}
		}
	}
}

type verificationLedger struct {
	SchemaVersion string                `json:"schema_version"`
	Commands      []verificationCommand `json:"commands"`
}

type verificationCommand struct {
	Command          string   `json:"command"`
	WorkingDirectory string   `json:"working_directory"`
	StartedAt        string   `json:"started_at"`
	CompletedAt      string   `json:"completed_at"`
	ExitCode         *int     `json:"exit_code"`
	Summary          string   `json:"summary"`
	Artifacts        []string `json:"artifacts"`
}

func TestV2003VerificationLedgersUseExecutableSchema(t *testing.T) {
	t.Parallel()

	root := filepath.Clean(filepath.Join("..", "..", "..", ".."))
	for _, review := range []string{"01-contract", "03-payment", "05-picking", "07-fulfilment", "09-handoff"} {
		review := review
		t.Run(review, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(root, "docs", "release", "production-readiness", "v2-003", "reviews", review, "verification-commands.json")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var ledger verificationLedger
			if err := json.Unmarshal(data, &ledger); err != nil {
				t.Fatal(err)
			}
			if ledger.SchemaVersion != "verification-commands.v1" || len(ledger.Commands) == 0 {
				t.Fatalf("invalid ledger header: %#v", ledger)
			}
			for i, command := range ledger.Commands {
				startedAt, startErr := time.Parse(time.RFC3339Nano, command.StartedAt)
				completedAt, completeErr := time.Parse(time.RFC3339Nano, command.CompletedAt)
				if strings.TrimSpace(command.Command) == "" ||
					strings.TrimSpace(command.WorkingDirectory) == "" ||
					startErr != nil || completeErr != nil ||
					completedAt.Before(startedAt) ||
					command.ExitCode == nil ||
					strings.TrimSpace(command.Summary) == "" ||
					command.Artifacts == nil {
					t.Fatalf("command %d does not satisfy verification-commands.v1: %#v", i, command)
				}
			}
		})
	}
}
