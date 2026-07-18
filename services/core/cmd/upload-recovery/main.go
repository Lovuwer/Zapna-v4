package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/safefile"
	"github.com/zapna/core/internal/uploads"
)

const (
	uploadRecoveryManifestFilename     = "recovery-manifest.json"
	uploadRecoveryManifestMaximumBytes = 64 << 20
)

var (
	errUploadRecoveryUsage = errors.New("upload recovery command usage is invalid")
	errUploadRecoveryInput = errors.New("upload recovery mounted input is unavailable")
)

type uploadRecoveryCommand struct {
	operation                          string
	mode                               string
	databaseURLFile                    string
	outputRoot                         string
	authorizationFile                  string
	maintenanceEpoch                   string
	sourceLeaseID                      string
	preEpochPolicyFile                 string
	startedAt                          time.Time
	inputRoot                          string
	operatorAuthorizationFile          string
	sourceMaintenanceEpochFromManifest bool
	targetLeaseID                      string
	reportFile                         string
	approvedDryRunSHA256               string
	manifestFile                       string
	backupCreateReportFile             string
	cleanupEvidenceFile                string
}

type uploadRecoveryInputs struct {
	databaseURL        []byte
	authorization      []byte
	manifest           []byte
	preEpochPolicy     []byte
	backupCreateReport []byte
	cleanupEvidence    []byte
}

type uploadRecoveryRunner interface {
	Export(context.Context, uploadRecoveryCommand) error
	Restore(context.Context, uploadRecoveryCommand) (uploads.RecoveryReport, error)
	ResumeSource(context.Context, uploadRecoveryCommand) error
}

type uploadRecoveryRunnerFactory func(
	uploadRecoveryCommand,
	uploadRecoveryInputs,
) (uploadRecoveryRunner, error)

func main() {
	os.Exit(runUploadRecovery(os.Args[1:]))
}

func runUploadRecovery(arguments []string) int {
	return runUploadRecoveryWithFactory(arguments, newProductionUploadRecoveryRunner)
}

func runUploadRecoveryWithFactory(
	arguments []string,
	factory uploadRecoveryRunnerFactory,
) int {
	startedAt := time.Now().UTC()
	command, err := parseUploadRecoveryCommand(arguments)
	if err != nil || factory == nil {
		return 2
	}
	command.startedAt = startedAt
	inputs, err := loadUploadRecoveryInputs(command)
	if err != nil {
		return 1
	}
	defer inputs.clear()

	runner, err := factory(command, inputs)
	if err != nil || runner == nil {
		return 1
	}
	if closer, ok := runner.(interface{ Close() }); ok {
		defer closer.Close()
	}
	if command.operation == "export" {
		if runner.Export(context.Background(), command) != nil {
			return 1
		}
		return 0
	}
	if command.operation == "resume-source" {
		if runner.ResumeSource(context.Background(), command) != nil {
			return 1
		}
		return 0
	}

	report, err := runner.Restore(context.Background(), command)
	if err != nil || report.Mode != command.mode {
		return 1
	}
	if _, err := uploads.RecoveryReportSHA256(report); err != nil {
		return 1
	}
	if command.reportFile != "" && writeUploadRecoveryReport(command.reportFile, report) != nil {
		return 1
	}
	return 0
}

func parseUploadRecoveryCommand(arguments []string) (uploadRecoveryCommand, error) {
	if len(arguments) == 0 {
		return uploadRecoveryCommand{}, errUploadRecoveryUsage
	}
	switch arguments[0] {
	case "export":
		return parseUploadRecoveryExportCommand(arguments[1:])
	case "restore":
		return parseUploadRecoveryRestoreCommand(arguments[1:])
	case "resume-source":
		return parseUploadRecoveryResumeSourceCommand(arguments[1:])
	default:
		return uploadRecoveryCommand{}, errUploadRecoveryUsage
	}
}

func parseUploadRecoveryExportCommand(arguments []string) (uploadRecoveryCommand, error) {
	flags := flag.NewFlagSet("upload-recovery export", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	databaseURLFile := flags.String("database-url-file", "", "mounted Postgres credential file")
	outputRoot := flags.String("output", "", "new recovery staging root")
	authorizationFile := flags.String("authorization-file", "", "mounted upload.backup authorization file")
	preEpochPolicyFile := flags.String("pre-epoch-policy-file", "", "mounted pre-maintenance upload policy")
	maintenanceEpoch := flags.String("maintenance-epoch", "", "held source maintenance epoch")
	sourceLeaseID := flags.String("source-lease-id", "", "held source maintenance lease")
	if flags.Parse(arguments) != nil || flags.NArg() != 0 {
		return uploadRecoveryCommand{}, errUploadRecoveryUsage
	}
	for _, path := range []string{*databaseURLFile, *outputRoot, *authorizationFile, *preEpochPolicyFile} {
		if !validUploadRecoveryPath(path) {
			return uploadRecoveryCommand{}, errUploadRecoveryUsage
		}
	}
	if !canonicalUploadRecoveryUUID(*maintenanceEpoch) ||
		!canonicalUploadRecoveryUUID(*sourceLeaseID) {
		return uploadRecoveryCommand{}, errUploadRecoveryUsage
	}
	return uploadRecoveryCommand{
		operation:          "export",
		databaseURLFile:    *databaseURLFile,
		outputRoot:         *outputRoot,
		authorizationFile:  *authorizationFile,
		preEpochPolicyFile: *preEpochPolicyFile,
		maintenanceEpoch:   *maintenanceEpoch,
		sourceLeaseID:      *sourceLeaseID,
	}, nil
}

func parseUploadRecoveryResumeSourceCommand(arguments []string) (uploadRecoveryCommand, error) {
	flags := flag.NewFlagSet("upload-recovery resume-source", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	databaseURLFile := flags.String("database-url-file", "", "mounted Postgres credential file")
	authorizationFile := flags.String("authorization-file", "", "mounted upload.backup authorization file")
	maintenanceEpoch := flags.String("maintenance-epoch", "", "source maintenance epoch")
	sourceLeaseID := flags.String("source-lease-id", "", "source maintenance lease")
	manifestFile := flags.String("manifest", "", "finalized recovery manifest")
	backupCreateReportFile := flags.String("backup-create-report", "", "verified backup-create report")
	cleanupEvidenceFile := flags.String("cleanup-evidence-file", "", "verified source cleanup evidence")
	if flags.Parse(arguments) != nil || flags.NArg() != 0 {
		return uploadRecoveryCommand{}, errUploadRecoveryUsage
	}
	for _, path := range []string{
		*databaseURLFile,
		*authorizationFile,
		*manifestFile,
		*backupCreateReportFile,
		*cleanupEvidenceFile,
	} {
		if !validUploadRecoveryPath(path) {
			return uploadRecoveryCommand{}, errUploadRecoveryUsage
		}
	}
	if !canonicalUploadRecoveryUUID(*maintenanceEpoch) ||
		!canonicalUploadRecoveryUUID(*sourceLeaseID) {
		return uploadRecoveryCommand{}, errUploadRecoveryUsage
	}
	return uploadRecoveryCommand{
		operation:              "resume-source",
		databaseURLFile:        *databaseURLFile,
		authorizationFile:      *authorizationFile,
		outputRoot:             filepath.Dir(*manifestFile),
		maintenanceEpoch:       *maintenanceEpoch,
		sourceLeaseID:          *sourceLeaseID,
		manifestFile:           *manifestFile,
		backupCreateReportFile: *backupCreateReportFile,
		cleanupEvidenceFile:    *cleanupEvidenceFile,
	}, nil
}

func parseUploadRecoveryRestoreCommand(arguments []string) (uploadRecoveryCommand, error) {
	flags := flag.NewFlagSet("upload-recovery restore", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	mode := flags.String("mode", "", "restore mode")
	inputRoot := flags.String("input", "", "restored recovery input root")
	authorizationFile := flags.String("operator-authorization-file", "", "mounted operator authorization")
	epochFromManifest := flags.Bool("source-maintenance-epoch-from-manifest", false, "bind source epoch from manifest")
	targetLeaseID := flags.String("target-lease-id", "", "held target restore lease")
	reportFile := flags.String("report", "", "restore report output")
	approvedDryRunSHA256 := flags.String("approved-dry-run-sha256", "", "approved dry-run report hash")
	if flags.Parse(arguments) != nil || flags.NArg() != 0 {
		return uploadRecoveryCommand{}, errUploadRecoveryUsage
	}
	for _, path := range []string{*inputRoot, *authorizationFile} {
		if !validUploadRecoveryPath(path) {
			return uploadRecoveryCommand{}, errUploadRecoveryUsage
		}
	}
	if !*epochFromManifest || !canonicalUploadRecoveryUUID(*targetLeaseID) {
		return uploadRecoveryCommand{}, errUploadRecoveryUsage
	}
	switch *mode {
	case "dry-run":
		if *approvedDryRunSHA256 != "" || !validUploadRecoveryPath(*reportFile) {
			return uploadRecoveryCommand{}, errUploadRecoveryUsage
		}
	case "apply":
		if !validUploadRecoverySHA256(*approvedDryRunSHA256) ||
			(*reportFile != "" && !validUploadRecoveryPath(*reportFile)) {
			return uploadRecoveryCommand{}, errUploadRecoveryUsage
		}
	default:
		return uploadRecoveryCommand{}, errUploadRecoveryUsage
	}
	return uploadRecoveryCommand{
		operation:                          "restore",
		mode:                               *mode,
		inputRoot:                          *inputRoot,
		operatorAuthorizationFile:          *authorizationFile,
		sourceMaintenanceEpochFromManifest: *epochFromManifest,
		targetLeaseID:                      *targetLeaseID,
		reportFile:                         *reportFile,
		approvedDryRunSHA256:               *approvedDryRunSHA256,
	}, nil
}

func loadUploadRecoveryInputs(command uploadRecoveryCommand) (uploadRecoveryInputs, error) {
	switch command.operation {
	case "export":
		databaseURL, err := safefile.ReadExactLineWithinParent(command.databaseURLFile, 4096)
		if err != nil {
			return uploadRecoveryInputs{}, errUploadRecoveryInput
		}
		authorization, err := safefile.ReadExactLineWithinParent(command.authorizationFile, 64<<10)
		if err != nil {
			clear(databaseURL)
			return uploadRecoveryInputs{}, errUploadRecoveryInput
		}
		preEpochPolicy, err := safefile.ReadExactLineWithinParent(command.preEpochPolicyFile, 64<<10)
		if err != nil {
			clear(databaseURL)
			clear(authorization)
			return uploadRecoveryInputs{}, errUploadRecoveryInput
		}
		return uploadRecoveryInputs{
			databaseURL:    databaseURL,
			authorization:  authorization,
			preEpochPolicy: preEpochPolicy,
		}, nil
	case "restore":
		return loadUploadRecoveryRestoreInputs(command)
	case "resume-source":
		return loadUploadRecoveryResumeSourceInputs(command)
	default:
		return uploadRecoveryInputs{}, errUploadRecoveryInput
	}
}

func loadUploadRecoveryResumeSourceInputs(command uploadRecoveryCommand) (uploadRecoveryInputs, error) {
	databaseURL, err := safefile.ReadExactLineWithinParent(command.databaseURLFile, 4096)
	if err != nil {
		return uploadRecoveryInputs{}, errUploadRecoveryInput
	}
	authorization, err := safefile.ReadExactLineWithinParent(command.authorizationFile, 64<<10)
	if err != nil {
		clear(databaseURL)
		return uploadRecoveryInputs{}, errUploadRecoveryInput
	}
	manifest, err := readUploadRecoveryBoundedFile(command.manifestFile, uploadRecoveryManifestMaximumBytes)
	if err != nil {
		clear(databaseURL)
		clear(authorization)
		return uploadRecoveryInputs{}, errUploadRecoveryInput
	}
	if _, err := uploads.ParseRecoveryManifest(bytes.NewReader(manifest)); err != nil {
		clear(databaseURL)
		clear(authorization)
		clear(manifest)
		return uploadRecoveryInputs{}, errUploadRecoveryInput
	}
	backupCreateReport, err := safefile.ReadExactLineWithinParent(command.backupCreateReportFile, 64<<10)
	if err != nil {
		clear(databaseURL)
		clear(authorization)
		clear(manifest)
		return uploadRecoveryInputs{}, errUploadRecoveryInput
	}
	cleanupEvidence, err := safefile.ReadExactLineWithinParent(command.cleanupEvidenceFile, 64<<10)
	if err != nil {
		clear(databaseURL)
		clear(authorization)
		clear(manifest)
		clear(backupCreateReport)
		return uploadRecoveryInputs{}, errUploadRecoveryInput
	}
	return uploadRecoveryInputs{
		databaseURL:        databaseURL,
		authorization:      authorization,
		manifest:           manifest,
		backupCreateReport: backupCreateReport,
		cleanupEvidence:    cleanupEvidence,
	}, nil
}

func readUploadRecoveryBoundedFile(path string, maximum int64) ([]byte, error) {
	file, err := safefile.OpenWithinParent(path)
	if err != nil {
		return nil, errUploadRecoveryInput
	}
	data, readErr := io.ReadAll(io.LimitReader(file, maximum+1))
	closeErr := file.Close()
	if readErr != nil || closeErr != nil || len(data) == 0 || int64(len(data)) > maximum {
		clear(data)
		return nil, errUploadRecoveryInput
	}
	return data, nil
}

func loadUploadRecoveryRestoreInputs(command uploadRecoveryCommand) (uploadRecoveryInputs, error) {
	rootInfo, err := os.Lstat(command.inputRoot)
	if err != nil || !rootInfo.IsDir() || rootInfo.Mode()&os.ModeSymlink != 0 {
		return uploadRecoveryInputs{}, errUploadRecoveryInput
	}
	authorization, err := safefile.ReadExactLineWithinParent(command.operatorAuthorizationFile, 64<<10)
	if err != nil {
		return uploadRecoveryInputs{}, errUploadRecoveryInput
	}
	manifestFile, err := safefile.OpenWithinParent(filepath.Join(command.inputRoot, uploadRecoveryManifestFilename))
	if err != nil {
		clear(authorization)
		return uploadRecoveryInputs{}, errUploadRecoveryInput
	}
	manifest, readErr := io.ReadAll(io.LimitReader(manifestFile, uploadRecoveryManifestMaximumBytes+1))
	closeErr := manifestFile.Close()
	if readErr != nil || closeErr != nil || len(manifest) == 0 ||
		len(manifest) > uploadRecoveryManifestMaximumBytes {
		clear(authorization)
		clear(manifest)
		return uploadRecoveryInputs{}, errUploadRecoveryInput
	}
	if _, err := uploads.ParseRecoveryManifest(bytes.NewReader(manifest)); err != nil {
		clear(authorization)
		clear(manifest)
		return uploadRecoveryInputs{}, errUploadRecoveryInput
	}
	return uploadRecoveryInputs{
		authorization: authorization,
		manifest:      manifest,
	}, nil
}

func (inputs *uploadRecoveryInputs) clear() {
	if inputs == nil {
		return
	}
	clear(inputs.databaseURL)
	clear(inputs.authorization)
	clear(inputs.manifest)
	clear(inputs.preEpochPolicy)
	clear(inputs.backupCreateReport)
	clear(inputs.cleanupEvidence)
}

func writeUploadRecoveryReport(path string, report uploads.RecoveryReport) error {
	if _, err := uploads.RecoveryReportSHA256(report); err != nil {
		return err
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		return err
	}
	directory := filepath.Dir(path)
	info, err := os.Lstat(directory)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errUploadRecoveryInput
	}
	temporary, err := os.CreateTemp(directory, ".upload-recovery-report-*.json")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer func() { _ = os.Remove(temporaryPath) }()
	if err := temporary.Chmod(0o600); err != nil {
		_ = temporary.Close()
		return err
	}
	if _, err := temporary.Write(encoded); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return err
	}
	return nil
}

func canonicalUploadRecoveryUUID(value string) bool {
	parsed, err := uuid.Parse(value)
	return err == nil && parsed != uuid.Nil && parsed.String() == value
}

func validUploadRecoverySHA256(value string) bool {
	if len(value) != 64 {
		return false
	}
	for _, character := range value {
		if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
			return false
		}
	}
	return true
}

func validUploadRecoveryPath(value string) bool {
	return value != "" &&
		len(value) <= 4096 &&
		value == strings.TrimSpace(value) &&
		!strings.ContainsRune(value, '\x00') &&
		filepath.IsAbs(value) &&
		filepath.Clean(value) == value
}
