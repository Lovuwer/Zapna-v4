package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zapna/core/internal/uploadrollback"
)

func TestRunCLIRejectsAnythingOutsideExactTypedArgumentsBeforeFactory(t *testing.T) {
	called := false
	factory := func(context.Context, uploadrollback.ProductionConfig) (*uploadrollback.ProductionExecutor, error) {
		called = true
		return nil, nil
	}
	exit := runCLI(context.Background(), []string{
		"--report", filepath.Join(t.TempDir(), "report.json"),
		"--stack-run-proof-sha256", strings.Repeat("a", 64),
	}, func(string) string { return "" }, &bytes.Buffer{}, &bytes.Buffer{}, factory)
	if exit == 0 || called {
		t.Fatalf("exit=%d called=%t", exit, called)
	}
}

func TestLoadProductionConfigRejectsSyntheticOnlyOrIncompleteConfiguration(t *testing.T) {
	_, err := uploadrollback.LoadProductionConfig(func(name string) string {
		if name == "ZAPNA_CORE_UPLOAD_SYNTHETIC_RUNTIME" {
			return "true"
		}
		return ""
	})
	if err == nil {
		t.Fatal("incomplete production configuration unexpectedly accepted")
	}
}
