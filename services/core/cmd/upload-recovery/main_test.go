package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestParseUploadRecoveryExportCommandRequiresPlan13FileInputs(t *testing.T) {
	root := t.TempDir()
	command, err := parseUploadRecoveryCommand([]string{
		"export",
		"--database-url-file", filepath.Join(root, "database"),
		"--output", filepath.Join(root, "staging"),
		"--authorization-file", filepath.Join(root, "authorization"),
		"--maintenance-epoch", "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
	})
	if err != nil {
		t.Fatalf("parseUploadRecoveryCommand() error = %v", err)
	}
	if command.mode != "export" || command.maintenanceEpoch != "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" {
		t.Fatalf("unexpected command: %#v", command)
	}

	for name, arguments := range map[string][]string{
		"missing mode":                     {},
		"restore is not silently accepted": {"restore"},
		"missing authorization": {
			"export", "--database-url-file", filepath.Join(root, "database"),
			"--output", filepath.Join(root, "staging"),
			"--maintenance-epoch", "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		},
		"noncanonical epoch": {
			"export", "--database-url-file", filepath.Join(root, "database"),
			"--output", filepath.Join(root, "staging"),
			"--authorization-file", filepath.Join(root, "authorization"),
			"--maintenance-epoch", "AAAAAAAA-AAAA-4AAA-8AAA-AAAAAAAAAAAA",
		},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseUploadRecoveryCommand(arguments); !errors.Is(err, errUploadRecoveryUsage) {
				t.Fatalf("parse error = %v", err)
			}
		})
	}
}

func TestLoadUploadRecoveryExportInputsReadsMountedFilesWithoutLoggingValues(t *testing.T) {
	root := t.TempDir()
	databaseFile := filepath.Join(root, "database")
	authorizationFile := filepath.Join(root, "authorization")
	if err := os.WriteFile(databaseFile, []byte("postgres://mounted-secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(authorizationFile, []byte(`{"version":"v1","capability":"upload.backup"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	inputs, err := loadUploadRecoveryExportInputs(uploadRecoveryCommand{
		databaseURLFile:   databaseFile,
		authorizationFile: authorizationFile,
	})
	if err != nil {
		t.Fatalf("loadUploadRecoveryExportInputs() error = %v", err)
	}
	if len(inputs.databaseURL) == 0 || len(inputs.authorization) == 0 {
		t.Fatal("mounted inputs were not loaded")
	}
	inputs.clear()
	for _, value := range append(inputs.databaseURL, inputs.authorization...) {
		if value != 0 {
			t.Fatal("mounted input was not cleared")
		}
	}
}

func TestRunUploadRecoveryFailsClosedUntilProductionDependenciesAreWired(t *testing.T) {
	root := t.TempDir()
	databaseFile := filepath.Join(root, "database")
	authorizationFile := filepath.Join(root, "authorization")
	if err := os.WriteFile(databaseFile, []byte("postgres://mounted-secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(authorizationFile, []byte(`{"version":"v1","capability":"upload.backup"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	exitCode := runUploadRecovery([]string{
		"export",
		"--database-url-file", databaseFile,
		"--output", filepath.Join(root, "staging"),
		"--authorization-file", authorizationFile,
		"--maintenance-epoch", "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
	})
	if exitCode != 1 {
		t.Fatalf("runUploadRecovery() = %d, want fail-closed 1", exitCode)
	}
	if _, err := os.Stat(filepath.Join(root, "staging")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("fail-closed skeleton created output: %v", err)
	}
}
