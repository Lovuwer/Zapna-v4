package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/uploads"
)

const (
	testMaintenanceEpoch = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	testTargetLeaseID    = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	testSourceLeaseID    = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
)

func TestParseUploadRecoveryExportRestoreAndResumeCommands(t *testing.T) {
	root := t.TempDir()
	exportCommand, err := parseUploadRecoveryCommand([]string{
		"export",
		"--database-url-file", filepath.Join(root, "database"),
		"--output", filepath.Join(root, "staging"),
		"--authorization-file", filepath.Join(root, "authorization"),
		"--pre-epoch-policy-file", filepath.Join(root, "pre-epoch-policy.json"),
		"--maintenance-epoch", testMaintenanceEpoch,
		"--source-lease-id", testSourceLeaseID,
	})
	if err != nil {
		t.Fatalf("parseUploadRecoveryCommand(export) error = %v", err)
	}
	if exportCommand.operation != "export" || exportCommand.mode != "" ||
		exportCommand.maintenanceEpoch != testMaintenanceEpoch ||
		exportCommand.sourceLeaseID != testSourceLeaseID ||
		exportCommand.preEpochPolicyFile != filepath.Join(root, "pre-epoch-policy.json") {
		t.Fatalf("unexpected export command: %#v", exportCommand)
	}

	for _, mode := range []string{"dry-run", "apply"} {
		arguments := []string{
			"restore",
			"--mode", mode,
			"--input", filepath.Join(root, "restored"),
			"--operator-authorization-file", filepath.Join(root, "operator-authorization"),
			"--source-maintenance-epoch-from-manifest",
			"--target-lease-id", testTargetLeaseID,
			"--report", filepath.Join(root, mode+".json"),
		}
		if mode == "apply" {
			arguments = append(arguments, "--approved-dry-run-sha256", strings.Repeat("a", 64))
			arguments = removeUploadRecoveryTestFlag(arguments, "--report")
		}
		command, parseErr := parseUploadRecoveryCommand(arguments)
		if parseErr != nil {
			t.Fatalf("parseUploadRecoveryCommand(%s) error = %v", mode, parseErr)
		}
		if command.operation != "restore" || command.mode != mode ||
			!command.sourceMaintenanceEpochFromManifest ||
			command.targetLeaseID != testTargetLeaseID {
			t.Fatalf("unexpected %s command: %#v", mode, command)
		}
	}

	resumeCommand, err := parseUploadRecoveryCommand([]string{
		"resume-source",
		"--database-url-file", filepath.Join(root, "database"),
		"--authorization-file", filepath.Join(root, "authorization"),
		"--maintenance-epoch", testMaintenanceEpoch,
		"--source-lease-id", testSourceLeaseID,
		"--manifest", filepath.Join(root, "recovery-manifest.json"),
		"--backup-create-report", filepath.Join(root, "backup-create.json"),
		"--cleanup-evidence-file", filepath.Join(root, "source-cleanup.json"),
	})
	if err != nil {
		t.Fatalf("parseUploadRecoveryCommand(resume-source) error = %v", err)
	}
	if resumeCommand.operation != "resume-source" ||
		resumeCommand.maintenanceEpoch != testMaintenanceEpoch ||
		resumeCommand.sourceLeaseID != testSourceLeaseID {
		t.Fatalf("unexpected resume-source command: %#v", resumeCommand)
	}
}

func removeUploadRecoveryTestFlag(arguments []string, name string) []string {
	for index := 0; index < len(arguments)-1; index++ {
		if arguments[index] == name {
			return append(arguments[:index:index], arguments[index+2:]...)
		}
	}
	return arguments
}

func TestParseUploadRecoveryCommandRejectsIncompleteOrCrossModeAuthority(t *testing.T) {
	root := t.TempDir()
	restoreBase := []string{
		"restore",
		"--input", filepath.Join(root, "restored"),
		"--operator-authorization-file", filepath.Join(root, "operator-authorization"),
		"--source-maintenance-epoch-from-manifest",
		"--target-lease-id", testTargetLeaseID,
		"--report", filepath.Join(root, "report.json"),
	}
	for name, arguments := range map[string][]string{
		"missing operation": {},
		"unknown operation": {"backup"},
		"export missing authorization": {
			"export",
			"--database-url-file", filepath.Join(root, "database"),
			"--output", filepath.Join(root, "staging"),
			"--maintenance-epoch", testMaintenanceEpoch,
		},
		"export noncanonical epoch": {
			"export",
			"--database-url-file", filepath.Join(root, "database"),
			"--output", filepath.Join(root, "staging"),
			"--authorization-file", filepath.Join(root, "authorization"),
			"--pre-epoch-policy-file", filepath.Join(root, "pre-epoch-policy.json"),
			"--maintenance-epoch", strings.ToUpper(testMaintenanceEpoch),
		},
		"export missing pre-epoch policy": {
			"export",
			"--database-url-file", filepath.Join(root, "database"),
			"--output", filepath.Join(root, "staging"),
			"--authorization-file", filepath.Join(root, "authorization"),
			"--maintenance-epoch", testMaintenanceEpoch,
		},
		"export missing source lease": {
			"export",
			"--database-url-file", filepath.Join(root, "database"),
			"--output", filepath.Join(root, "staging"),
			"--authorization-file", filepath.Join(root, "authorization"),
			"--pre-epoch-policy-file", filepath.Join(root, "pre-epoch-policy.json"),
			"--maintenance-epoch", testMaintenanceEpoch,
		},
		"resume missing cleanup evidence": {
			"resume-source",
			"--database-url-file", filepath.Join(root, "database"),
			"--authorization-file", filepath.Join(root, "authorization"),
			"--maintenance-epoch", testMaintenanceEpoch,
			"--source-lease-id", testSourceLeaseID,
			"--manifest", filepath.Join(root, "recovery-manifest.json"),
			"--backup-create-report", filepath.Join(root, "backup-create.json"),
		},
		"restore missing mode": restoreBase,
		"restore missing manifest epoch switch": {
			"restore",
			"--mode", "dry-run",
			"--input", filepath.Join(root, "restored"),
			"--operator-authorization-file", filepath.Join(root, "operator-authorization"),
			"--target-lease-id", testTargetLeaseID,
			"--report", filepath.Join(root, "report.json"),
		},
		"dry run with apply hash": append(append([]string{}, restoreBase...),
			"--mode", "dry-run",
			"--approved-dry-run-sha256", strings.Repeat("a", 64),
		),
		"apply missing dry run hash": append(append([]string{}, restoreBase...), "--mode", "apply"),
		"apply uppercase dry run hash": append(append([]string{}, restoreBase...),
			"--mode", "apply",
			"--approved-dry-run-sha256", strings.Repeat("A", 64),
		),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseUploadRecoveryCommand(arguments); !errors.Is(err, errUploadRecoveryUsage) {
				t.Fatalf("parse error = %v", err)
			}
		})
	}
}

func TestLoadUploadRecoveryInputsReadsMountedFilesAndStrictManifestRoot(t *testing.T) {
	root := t.TempDir()
	inputRoot := filepath.Join(root, "restored")
	if err := os.Mkdir(inputRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	authorizationFile := filepath.Join(root, "operator-authorization")
	if err := os.WriteFile(authorizationFile, []byte(`{"version":"v1","action":"v2_029_upload_disaster_restore"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	manifest := validRecoveryManifestJSON(t)
	if err := os.WriteFile(filepath.Join(inputRoot, "recovery-manifest.json"), manifest, 0o600); err != nil {
		t.Fatal(err)
	}

	inputs, err := loadUploadRecoveryInputs(uploadRecoveryCommand{
		operation:                 "restore",
		inputRoot:                 inputRoot,
		operatorAuthorizationFile: authorizationFile,
	})
	if err != nil {
		t.Fatalf("loadUploadRecoveryInputs() error = %v", err)
	}
	if !bytes.Equal(inputs.authorization, []byte(`{"version":"v1","action":"v2_029_upload_disaster_restore"}`)) ||
		!bytes.Equal(inputs.manifest, manifest) {
		t.Fatal("mounted restore inputs did not match")
	}
	inputs.clear()
	for _, value := range append(inputs.authorization, inputs.manifest...) {
		if value != 0 {
			t.Fatal("mounted input was not cleared")
		}
	}

	if err := os.WriteFile(filepath.Join(inputRoot, "recovery-manifest.json"), append(manifest, []byte(`{}`)...), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadUploadRecoveryInputs(uploadRecoveryCommand{
		operation:                 "restore",
		inputRoot:                 inputRoot,
		operatorAuthorizationFile: authorizationFile,
	}); !errors.Is(err, errUploadRecoveryInput) {
		t.Fatalf("trailing manifest load error = %v", err)
	}
}

func TestRunUploadRecoveryUsesInjectedRunnerForExportDryRunAndApply(t *testing.T) {
	root := t.TempDir()
	exportRunner := &fixedUploadRecoveryRunner{}
	exportFactory := func(_ uploadRecoveryCommand, inputs uploadRecoveryInputs) (uploadRecoveryRunner, error) {
		if len(inputs.databaseURL) == 0 || len(inputs.authorization) == 0 ||
			len(inputs.preEpochPolicy) == 0 {
			t.Fatal("export factory did not receive mounted inputs")
		}
		return exportRunner, nil
	}
	databaseFile := filepath.Join(root, "database")
	exportAuthorizationFile := filepath.Join(root, "export-authorization")
	preEpochPolicyFile := filepath.Join(root, "pre-epoch-policy.json")
	if err := os.WriteFile(databaseFile, []byte("postgres://mounted-secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exportAuthorizationFile, []byte(`{"version":"v1","capability":"upload.backup"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(preEpochPolicyFile, []byte(`{"schema":"v2-029.pre-epoch-policy.v1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if exitCode := runUploadRecoveryWithFactory([]string{
		"export",
		"--database-url-file", databaseFile,
		"--output", filepath.Join(root, "staging"),
		"--authorization-file", exportAuthorizationFile,
		"--pre-epoch-policy-file", preEpochPolicyFile,
		"--maintenance-epoch", testMaintenanceEpoch,
		"--source-lease-id", testSourceLeaseID,
	}, exportFactory); exitCode != 0 {
		t.Fatalf("runUploadRecoveryWithFactory(export) = %d", exitCode)
	}
	if exportRunner.exportCalls != 1 {
		t.Fatalf("export calls = %d", exportRunner.exportCalls)
	}

	inputRoot := filepath.Join(root, "restored")
	if err := os.Mkdir(inputRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inputRoot, "recovery-manifest.json"), validRecoveryManifestJSON(t), 0o600); err != nil {
		t.Fatal(err)
	}
	operatorAuthorizationFile := filepath.Join(root, "operator-authorization")
	if err := os.WriteFile(operatorAuthorizationFile, []byte(`{"version":"v1","action":"v2_029_upload_disaster_restore"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"dry-run", "apply"} {
		report := validRecoveryReport(mode)
		runner := &fixedUploadRecoveryRunner{report: report}
		factory := func(_ uploadRecoveryCommand, inputs uploadRecoveryInputs) (uploadRecoveryRunner, error) {
			if len(inputs.authorization) == 0 || len(inputs.manifest) == 0 {
				t.Fatal("restore factory did not receive mounted inputs")
			}
			return runner, nil
		}
		reportFile := filepath.Join(root, mode+"-report.json")
		arguments := []string{
			"restore",
			"--mode", mode,
			"--input", inputRoot,
			"--operator-authorization-file", operatorAuthorizationFile,
			"--source-maintenance-epoch-from-manifest",
			"--target-lease-id", testTargetLeaseID,
			"--report", reportFile,
		}
		if mode == "apply" {
			arguments = append(arguments, "--approved-dry-run-sha256", strings.Repeat("a", 64))
			arguments = removeUploadRecoveryTestFlag(arguments, "--report")
		}
		if exitCode := runUploadRecoveryWithFactory(arguments, factory); exitCode != 0 {
			t.Fatalf("runUploadRecoveryWithFactory(%s) = %d", mode, exitCode)
		}
		if runner.restoreCalls != 1 || runner.lastCommand.mode != mode {
			t.Fatalf("%s runner calls = %d, command = %#v", mode, runner.restoreCalls, runner.lastCommand)
		}
		if mode == "apply" {
			if _, err := os.Stat(reportFile); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("apply without --report published a file: %v", err)
			}
			continue
		}
		got, err := os.ReadFile(reportFile)
		if err != nil {
			t.Fatal(err)
		}
		want, err := json.Marshal(report)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("%s report bytes = %q, want canonical %q", mode, got, want)
		}
	}
}

func TestLoadUploadRecoveryResumeInputsSafelyReadsEveryBoundFile(t *testing.T) {
	root := t.TempDir()
	command := uploadRecoveryCommand{
		operation:              "resume-source",
		databaseURLFile:        filepath.Join(root, "database"),
		authorizationFile:      filepath.Join(root, "authorization"),
		manifestFile:           filepath.Join(root, "recovery-manifest.json"),
		backupCreateReportFile: filepath.Join(root, "backup-create.json"),
		cleanupEvidenceFile:    filepath.Join(root, "source-cleanup.json"),
		maintenanceEpoch:       testMaintenanceEpoch,
		sourceLeaseID:          testSourceLeaseID,
	}
	files := map[string][]byte{
		command.databaseURLFile:        []byte("postgres://mounted-secret"),
		command.authorizationFile:      []byte(`{"schema":"authorization"}`),
		command.manifestFile:           validRecoveryManifestJSON(t),
		command.backupCreateReportFile: []byte(`{"schema_version":"v2-029.backup-create.v1"}`),
		command.cleanupEvidenceFile:    []byte(`{"schema_version":"v2-029.source-cleanup.v1"}`),
	}
	for path, body := range files {
		if err := os.WriteFile(path, body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	inputs, err := loadUploadRecoveryInputs(command)
	if err != nil {
		t.Fatalf("loadUploadRecoveryInputs(resume-source) error = %v", err)
	}
	if len(inputs.databaseURL) == 0 || len(inputs.authorization) == 0 ||
		len(inputs.manifest) == 0 || len(inputs.backupCreateReport) == 0 ||
		len(inputs.cleanupEvidence) == 0 {
		t.Fatalf("resume-source inputs = %#v", inputs)
	}
	inputs.clear()
	for _, data := range [][]byte{
		inputs.databaseURL,
		inputs.authorization,
		inputs.manifest,
		inputs.backupCreateReport,
		inputs.cleanupEvidence,
	} {
		for _, value := range data {
			if value != 0 {
				t.Fatal("resume-source mounted input was not cleared")
			}
		}
	}
}

func TestLoadUploadRecoveryExportInputsSafelyReadsAndClearsPreEpochPolicy(t *testing.T) {
	root := t.TempDir()
	databaseFile := filepath.Join(root, "database")
	authorizationFile := filepath.Join(root, "authorization")
	policyFile := filepath.Join(root, "pre-epoch-policy.json")
	for path, body := range map[string]string{
		databaseFile:      "postgres://mounted-secret",
		authorizationFile: `{"schema":"authorization"}`,
		policyFile:        `{"schema":"v2-029.pre-epoch-policy.v1"}`,
	} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	inputs, err := loadUploadRecoveryInputs(uploadRecoveryCommand{
		operation:          "export",
		databaseURLFile:    databaseFile,
		authorizationFile:  authorizationFile,
		preEpochPolicyFile: policyFile,
	})
	if err != nil {
		t.Fatalf("loadUploadRecoveryInputs() error = %v", err)
	}
	if !bytes.Equal(inputs.preEpochPolicy, []byte(`{"schema":"v2-029.pre-epoch-policy.v1"}`)) {
		t.Fatalf("pre-epoch policy = %q", inputs.preEpochPolicy)
	}
	policyBytes := inputs.preEpochPolicy
	inputs.clear()
	for _, value := range policyBytes {
		if value != 0 {
			t.Fatal("pre-epoch policy bytes were not cleared")
		}
	}

	alias := filepath.Join(root, "policy-alias.json")
	if err := os.Symlink(policyFile, alias); err == nil {
		if _, err := loadUploadRecoveryInputs(uploadRecoveryCommand{
			operation:          "export",
			databaseURLFile:    databaseFile,
			authorizationFile:  authorizationFile,
			preEpochPolicyFile: alias,
		}); !errors.Is(err, errUploadRecoveryInput) {
			t.Fatalf("symlink policy load error = %v", err)
		}
	}
}

func TestRunUploadRecoveryDoesNotPublishInvalidOrFailedReport(t *testing.T) {
	root := t.TempDir()
	inputRoot := filepath.Join(root, "restored")
	if err := os.Mkdir(inputRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inputRoot, "recovery-manifest.json"), validRecoveryManifestJSON(t), 0o600); err != nil {
		t.Fatal(err)
	}
	authorizationFile := filepath.Join(root, "operator-authorization")
	if err := os.WriteFile(authorizationFile, []byte(`{"version":"v1","action":"v2_029_upload_disaster_restore"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, runner := range map[string]*fixedUploadRecoveryRunner{
		"runner failure": {err: errors.New("denied")},
		"invalid report": {report: uploads.RecoveryReport{Mode: "dry-run"}},
	} {
		t.Run(name, func(t *testing.T) {
			reportFile := filepath.Join(root, strings.ReplaceAll(name, " ", "-")+".json")
			factory := func(uploadRecoveryCommand, uploadRecoveryInputs) (uploadRecoveryRunner, error) {
				return runner, nil
			}
			exitCode := runUploadRecoveryWithFactory([]string{
				"restore",
				"--mode", "dry-run",
				"--input", inputRoot,
				"--operator-authorization-file", authorizationFile,
				"--source-maintenance-epoch-from-manifest",
				"--target-lease-id", testTargetLeaseID,
				"--report", reportFile,
			}, factory)
			if exitCode != 1 {
				t.Fatalf("exit code = %d", exitCode)
			}
			if _, err := os.Stat(reportFile); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("failed restore published report: %v", err)
			}
		})
	}
}

type fixedUploadRecoveryRunner struct {
	report       uploads.RecoveryReport
	err          error
	exportCalls  int
	restoreCalls int
	resumeCalls  int
	lastCommand  uploadRecoveryCommand
}

func (runner *fixedUploadRecoveryRunner) ResumeSource(
	_ context.Context,
	command uploadRecoveryCommand,
) error {
	runner.resumeCalls++
	runner.lastCommand = command
	return runner.err
}

func (runner *fixedUploadRecoveryRunner) Export(context.Context, uploadRecoveryCommand) error {
	runner.exportCalls++
	return runner.err
}

func (runner *fixedUploadRecoveryRunner) Restore(
	_ context.Context,
	command uploadRecoveryCommand,
) (uploads.RecoveryReport, error) {
	runner.restoreCalls++
	runner.lastCommand = command
	return runner.report, runner.err
}

func validRecoveryManifestJSON(t *testing.T) []byte {
	t.Helper()
	value := uploads.RecoveryManifest{
		Version:                    1,
		CreatedAt:                  time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC),
		SourceSpec:                 "V2-029",
		MaintenanceEpoch:           testMaintenanceEpoch,
		DatabaseSnapshotID:         "snapshot",
		Objects:                    []uploads.RecoveryObject{},
		DatabaseSHA256:             strings.Repeat("1", 64),
		OpenBaoSHA256:              strings.Repeat("2", 64),
		DeploymentInventorySHA256:  strings.Repeat("3", 64),
		StorageKeyringEscrowSHA256: strings.Repeat("4", 64),
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

func validRecoveryReport(mode string) uploads.RecoveryReport {
	report := uploads.RecoveryReport{
		Schema:                 "v2-029.upload-recovery.v1",
		Mode:                   mode,
		InputBindingSHA256:     strings.Repeat("5", 64),
		DatabaseRestored:       true,
		KeyringAuthenticated:   true,
		ManifestVerified:       true,
		InventoryVerified:      true,
		TargetLeaseVerified:    true,
		TargetPrepared:         true,
		ProviderInputsVerified: true,
		Complete:               true,
	}
	if mode == "apply" {
		report.ObjectsResealed = true
		report.ApprovalConsumed = true
	}
	return report
}
