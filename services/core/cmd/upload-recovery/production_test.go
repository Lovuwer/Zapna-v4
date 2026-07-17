package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/authstepup"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/uploads"
)

const (
	testRecoveryActorID   = "44444444-4444-4444-8444-444444444444"
	testRecoveryRequestID = "55555555-5555-4555-8555-555555555555"
	testRecoveryApproval  = "66666666-6666-4666-8666-666666666666"
)

func TestUploadBackupAuthorizationStrictlyBindsCommandScopeAndArtifacts(t *testing.T) {
	root := t.TempDir()
	command := uploadRecoveryCommand{
		operation:          "export",
		databaseURLFile:    filepath.Join(root, "database"),
		authorizationFile:  filepath.Join(root, "authorization"),
		preEpochPolicyFile: filepath.Join(root, "pre-epoch-policy.json"),
		outputRoot:         filepath.Join(root, "staging"),
		maintenanceEpoch:   testMaintenanceEpoch,
	}
	authorization := validUploadBackupAuthorization(root, command)
	encoded, err := json.Marshal(authorization)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := parseUploadBackupAuthorization(encoded, command)
	if err != nil {
		t.Fatalf("parseUploadBackupAuthorization() error = %v", err)
	}
	if !parsed.scope().Matches(commandRecoveryScope()) ||
		parsed.ActorID != testRecoveryActorID ||
		parsed.DatabaseSHA256 != strings.Repeat("1", 64) {
		t.Fatalf("authorization = %#v", parsed)
	}

	for name, mutate := range map[string]func(*uploadBackupAuthorization){
		"wrong actor": func(value *uploadBackupAuthorization) {
			value.ActorID = "service:v2-029-upload-backup"
		},
		"wrong epoch": func(value *uploadBackupAuthorization) {
			value.MaintenanceEpoch = "77777777-7777-4777-8777-777777777777"
		},
		"wrong output": func(value *uploadBackupAuthorization) {
			value.OutputRoot = filepath.Join(root, "other")
		},
		"duplicate source path": func(value *uploadBackupAuthorization) {
			value.OpenBaoPath = value.DatabasePath
		},
		"uppercase hash": func(value *uploadBackupAuthorization) {
			value.DatabaseSHA256 = strings.Repeat("A", 64)
		},
	} {
		t.Run(name, func(t *testing.T) {
			invalid := authorization
			mutate(&invalid)
			body, marshalErr := json.Marshal(invalid)
			if marshalErr != nil {
				t.Fatal(marshalErr)
			}
			if _, parseErr := parseUploadBackupAuthorization(body, command); parseErr == nil {
				t.Fatal("invalid backup authorization accepted")
			}
		})
	}

	unknown := append(encoded[:len(encoded)-1], []byte(`,"extra":true}`)...)
	if _, err := parseUploadBackupAuthorization(unknown, command); err == nil {
		t.Fatal("unknown backup authorization field accepted")
	}
	if _, err := parseUploadBackupAuthorization(append(encoded, []byte(`{}`)...), command); err == nil {
		t.Fatal("trailing backup authorization JSON accepted")
	}
	duplicateActor := append(
		encoded[:len(encoded)-1],
		[]byte(`,"actor_id":"77777777-7777-4777-8777-777777777777"}`)...,
	)
	if _, err := parseUploadBackupAuthorization(duplicateActor, command); err == nil {
		t.Fatal("duplicate backup actor_id accepted")
	}
}

func TestUploadRestoreAuthorizationSeparatesDryRunAndApplyAuthority(t *testing.T) {
	manifest := validRecoveryManifestJSON(t)
	digest := sha256.Sum256(manifest)
	manifestSHA256 := hex.EncodeToString(digest[:])
	root := t.TempDir()
	base := uploadRestoreAuthorization{
		Schema:           uploadRecoveryRestoreAuthorizationSchema,
		Action:           uploadRecoveryRestoreAction,
		ActorID:          testRecoveryActorID,
		TenantID:         commandRecoveryScope().TenantID,
		StoreID:          commandRecoveryScope().StoreID,
		OutletID:         commandRecoveryScope().OutletID,
		RequestID:        testRecoveryRequestID,
		MaintenanceEpoch: testMaintenanceEpoch,
		ManifestSHA256:   manifestSHA256,
		TargetLeaseID:    testTargetLeaseID,
	}

	dryRun := base
	dryRun.Mode = "dry-run"
	dryRunCommand := uploadRecoveryCommand{
		operation:     "restore",
		mode:          "dry-run",
		targetLeaseID: testTargetLeaseID,
		reportFile:    filepath.Join(root, "dry-run.json"),
	}
	body, err := json.Marshal(dryRun)
	if err != nil {
		t.Fatal(err)
	}
	validDryRunBody := append([]byte(nil), body...)
	if _, err := parseUploadRestoreAuthorization(
		body,
		dryRunCommand,
		testMaintenanceEpoch,
		manifestSHA256,
	); err != nil {
		t.Fatalf("dry-run authorization error = %v", err)
	}
	dryRun.ApprovalID = stringPointer(testRecoveryApproval)
	body, _ = json.Marshal(dryRun)
	if _, err := parseUploadRestoreAuthorization(
		body,
		dryRunCommand,
		testMaintenanceEpoch,
		manifestSHA256,
	); err == nil {
		t.Fatal("dry-run accepted apply-only approval")
	}
	dryRun.ApprovalID = nil
	body, _ = json.Marshal(dryRun)
	body = append(body[:len(body)-1], []byte(`,"approval_id":null}`)...)
	if _, err := parseUploadRestoreAuthorization(
		body,
		dryRunCommand,
		testMaintenanceEpoch,
		manifestSHA256,
	); err == nil {
		t.Fatal("dry-run accepted null apply-only approval field")
	}
	for name, duplicate := range map[string]string{
		"mode":            `,"mode":"apply"}`,
		"manifest_sha256": `,"manifest_sha256":"` + strings.Repeat("b", 64) + `"}`,
	} {
		t.Run("duplicate "+name, func(t *testing.T) {
			duplicated := append(
				validDryRunBody[:len(validDryRunBody)-1],
				[]byte(duplicate)...,
			)
			if _, err := parseUploadRestoreAuthorization(
				duplicated,
				dryRunCommand,
				testMaintenanceEpoch,
				manifestSHA256,
			); err == nil {
				t.Fatalf("duplicate %s accepted", name)
			}
		})
	}

	apply := base
	apply.Mode = "apply"
	apply.ApprovalID = stringPointer(testRecoveryApproval)
	apply.IdempotencyKey = stringPointer("restore-apply-20260718")
	apply.ApprovedDryRunSHA256 = stringPointer(strings.Repeat("a", 64))
	applyCommand := uploadRecoveryCommand{
		operation:            "restore",
		mode:                 "apply",
		targetLeaseID:        testTargetLeaseID,
		approvedDryRunSHA256: strings.Repeat("a", 64),
	}
	body, _ = json.Marshal(apply)
	if _, err := parseUploadRestoreAuthorization(
		body,
		applyCommand,
		testMaintenanceEpoch,
		manifestSHA256,
	); err != nil {
		t.Fatalf("apply authorization error = %v", err)
	}
	apply.ApprovedDryRunSHA256 = stringPointer(strings.Repeat("b", 64))
	body, _ = json.Marshal(apply)
	if _, err := parseUploadRestoreAuthorization(
		body,
		applyCommand,
		testMaintenanceEpoch,
		manifestSHA256,
	); err == nil {
		t.Fatal("apply accepted mismatched approved dry-run hash")
	}
}

func TestRecoveryKeyringAuthorityMustBeTheManifestArtifact(t *testing.T) {
	root := t.TempDir()
	manifestKeyring := filepath.Join(root, uploadRecoveryStorageKeyringFilename)
	otherKeyring := filepath.Join(root, "other-keyring.json")
	for _, path := range []string{manifestKeyring, otherKeyring} {
		if err := os.WriteFile(path, []byte(`{"keyring":"test"}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := validateUploadRecoveryKeyringAuthority(
		manifestKeyring,
		manifestKeyring,
		true,
	); err != nil {
		t.Fatalf("exact manifest keyring rejected: %v", err)
	}
	if _, err := validateUploadRecoveryKeyringAuthority(
		otherKeyring,
		manifestKeyring,
		false,
	); err == nil {
		t.Fatal("different keyring file with identical bytes accepted")
	}
	alias := filepath.Join(root, "keyring-hardlink.json")
	if err := os.Link(manifestKeyring, alias); err != nil {
		t.Fatal(err)
	}
	if _, err := validateUploadRecoveryKeyringAuthority(
		alias,
		manifestKeyring,
		false,
	); err != nil {
		t.Fatalf("export same-file keyring alias rejected: %v", err)
	}
	if _, err := validateUploadRecoveryKeyringAuthority(
		alias,
		manifestKeyring,
		true,
	); err == nil {
		t.Fatal("restore accepted noncanonical keyring path")
	}
}

func TestExportArtifactsCannotAliasCredentialOrAuthorizationFiles(t *testing.T) {
	root := t.TempDir()
	command := uploadRecoveryCommand{
		databaseURLFile:    filepath.Join(root, "database"),
		authorizationFile:  filepath.Join(root, "authorization"),
		preEpochPolicyFile: filepath.Join(root, "pre-epoch-policy.json"),
	}
	authorization := validUploadBackupAuthorization(root, uploadRecoveryCommand{})
	command.outputRoot = authorization.OutputRoot
	for _, path := range []string{
		command.databaseURLFile,
		command.authorizationFile,
		command.preEpochPolicyFile,
		authorization.DatabasePath,
		authorization.OpenBaoPath,
		authorization.DeploymentInventoryPath,
		authorization.StorageKeyringEscrowPath,
	} {
		if err := os.WriteFile(path, []byte("authority\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := validateUploadRecoveryExportFiles(command, authorization); err != nil {
		t.Fatalf("distinct export inputs rejected: %v", err)
	}
	alias := filepath.Join(root, "database-alias.dump")
	if err := os.Link(command.databaseURLFile, alias); err != nil {
		t.Fatal(err)
	}
	authorization.DatabasePath = alias
	if err := validateUploadRecoveryExportFiles(command, authorization); err == nil {
		t.Fatal("database credential hardlink accepted as recovery artifact")
	}
}

func TestPreEpochPolicyStrictlyBindsNormalAPIPresignedPost(t *testing.T) {
	startedAt := time.Date(2026, 7, 18, 1, 0, 0, 0, time.UTC)
	body := []byte("x")
	policy := validPreEpochPolicy(startedAt, body)
	encoded, err := json.Marshal(policy)
	if err != nil {
		t.Fatal(err)
	}
	config := uploads.S3StorageConfig{
		Endpoint:    "https://storage.example.test",
		TransferTTL: 10 * time.Minute,
	}
	parsed, err := parseUploadRecoveryPreEpochPolicy(
		encoded,
		commandRecoveryScope(),
		startedAt,
		config,
	)
	if err != nil || !bytes.Equal(parsed.Body, body) {
		t.Fatalf("parseUploadRecoveryPreEpochPolicy() policy=%#v error=%v", parsed, err)
	}

	for name, mutate := range map[string]func(*uploadRecoveryPreEpochPolicyDocument){
		"cross scope": func(value *uploadRecoveryPreEpochPolicyDocument) {
			value.TenantID = testRecoveryActorID
		},
		"unsafe endpoint": func(value *uploadRecoveryPreEpochPolicyDocument) {
			value.URL = "http://storage.example.test/upload"
		},
		"wrong provider": func(value *uploadRecoveryPreEpochPolicyDocument) {
			value.URL = "https://other.example.test/upload"
		},
		"expired at command start": func(value *uploadRecoveryPreEpochPolicyDocument) {
			value.ExpiresAt = startedAt
		},
		"expiry exceeds ttl and skew": func(value *uploadRecoveryPreEpochPolicyDocument) {
			value.ExpiresAt = startedAt.Add(15*time.Minute + time.Nanosecond)
		},
		"wrong body checksum": func(value *uploadRecoveryPreEpochPolicyDocument) {
			value.BodySHA256 = strings.Repeat("f", 64)
		},
		"wrong signed checksum": func(value *uploadRecoveryPreEpochPolicyDocument) {
			value.Fields["x-amz-checksum-sha256"] = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0xff}, 32))
		},
		"wrong signed tenant": func(value *uploadRecoveryPreEpochPolicyDocument) {
			value.Fields["x-amz-meta-tenant-id"] = testRecoveryActorID
		},
	} {
		t.Run(name, func(t *testing.T) {
			invalid := policy
			invalid.Fields = cloneStringMap(policy.Fields)
			mutate(&invalid)
			data, marshalErr := json.Marshal(invalid)
			if marshalErr != nil {
				t.Fatal(marshalErr)
			}
			if _, parseErr := parseUploadRecoveryPreEpochPolicy(
				data,
				commandRecoveryScope(),
				startedAt,
				config,
			); parseErr == nil {
				t.Fatal("invalid pre-epoch policy accepted")
			}
		})
	}

	unknown := append(encoded[:len(encoded)-1], []byte(`,"extra":true}`)...)
	trailing := append(append([]byte(nil), encoded...), []byte(`{}`)...)
	duplicateField := bytes.Replace(
		encoded,
		[]byte(`"policy":"opaque"`),
		[]byte(`"policy":"opaque","policy":"replacement"`),
		1,
	)
	for name, data := range map[string][]byte{
		"unknown":                unknown,
		"trailing":               trailing,
		"duplicate nested field": duplicateField,
		"malformed":              []byte(`{"schema":`),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseUploadRecoveryPreEpochPolicy(
				data,
				commandRecoveryScope(),
				startedAt,
				config,
			); err == nil {
				t.Fatal("non-strict pre-epoch policy accepted")
			}
		})
	}
}

func TestPreEpochPolicyDenialSubmitsExactMultipartAndAcceptsOnlyProvider4xx(t *testing.T) {
	startedAt := time.Date(2026, 7, 18, 1, 0, 0, 0, time.UTC)
	body := []byte("expired-policy-body")
	document := validPreEpochPolicy(startedAt, body)
	policy, err := parseUploadRecoveryPreEpochPolicy(
		mustJSON(t, document),
		commandRecoveryScope(),
		startedAt,
		uploads.S3StorageConfig{
			Endpoint:    "https://storage.example.test",
			TransferTTL: 10 * time.Minute,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []int{http.StatusOK, http.StatusFound, http.StatusInternalServerError} {
		verifier := &httpUploadRecoveryPreEpochPolicyVerifier{
			client: &http.Client{Transport: roundTripperFunc(func(request *http.Request) (*http.Response, error) {
				return responseWithStatus(status), nil
			})},
		}
		if err := verifier.VerifyDenied(context.Background(), policy); err == nil {
			t.Fatalf("status %d accepted as policy denial", status)
		}
	}
	transportFailure := &httpUploadRecoveryPreEpochPolicyVerifier{
		client: &http.Client{Transport: roundTripperFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("transport unavailable")
		})},
	}
	if err := transportFailure.VerifyDenied(context.Background(), policy); err == nil {
		t.Fatal("transport failure accepted as policy denial")
	}

	var checked bool
	verifier := &httpUploadRecoveryPreEpochPolicyVerifier{
		client: &http.Client{
			CheckRedirect: rejectUploadRecoveryRedirect,
			Transport: roundTripperFunc(func(request *http.Request) (*http.Response, error) {
				if request.Method != http.MethodPost || request.URL.String() != document.URL {
					t.Fatalf("request = %s %s", request.Method, request.URL)
				}
				mediaType, parameters, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
				if err != nil || mediaType != "multipart/form-data" {
					t.Fatalf("content type = %q, error=%v", request.Header.Get("Content-Type"), err)
				}
				reader := multipart.NewReader(request.Body, parameters["boundary"])
				gotFields := map[string]string{}
				var gotBody []byte
				for {
					part, err := reader.NextPart()
					if errors.Is(err, io.EOF) {
						break
					}
					if err != nil {
						t.Fatal(err)
					}
					value, err := io.ReadAll(part)
					if err != nil {
						t.Fatal(err)
					}
					if part.FormName() == "file" {
						gotBody = value
					} else {
						gotFields[part.FormName()] = string(value)
					}
				}
				if !bytes.Equal(gotBody, body) || !maps.Equal(gotFields, document.Fields) {
					t.Fatalf("multipart fields=%#v body=%q", gotFields, gotBody)
				}
				checked = true
				return responseWithStatus(http.StatusForbidden), nil
			}),
		},
	}
	if err := verifier.VerifyDenied(context.Background(), policy); err != nil || !checked {
		t.Fatalf("VerifyDenied() checked=%t error=%v", checked, err)
	}
	if verifier.client.CheckRedirect == nil ||
		verifier.client.CheckRedirect(&http.Request{}, []*http.Request{{}}) == nil {
		t.Fatal("policy verifier permits redirects")
	}
	if _, err := newHTTPUploadRecoveryPreEpochPolicyVerifier(uploads.S3StorageConfig{
		TLSCAFile: filepath.Join(t.TempDir(), "missing-ca.pem"),
	}); err == nil {
		t.Fatal("policy verifier accepted unavailable TLS authority")
	}
}

func TestProductionExportOrdersDenialDrainExportFinalEpochAndReport(t *testing.T) {
	root := t.TempDir()
	events := []string{}
	maintenance := &orderedRecoveryMaintenance{
		recordingRecoveryMaintenance: recordingRecoveryMaintenance{},
		events:                       &events,
	}
	runner := &productionUploadRecoveryRunner{
		maintenance: maintenance,
		exporter:    orderedRecoveryExporter{events: &events},
		drain:       orderedRecoveryDrain{events: &events},
		policyDenial: orderedRecoveryPolicyVerifier{
			events: &events,
		},
		preEpochPolicy: uploadRecoveryPreEpochPolicy{Body: []byte("x")},
		backup:         validUploadBackupAuthorization(root, uploadRecoveryCommand{}),
		wait: func(context.Context, time.Duration) error {
			events = append(events, "wait")
			return nil
		},
		writeBackupInputReport: func(string) error {
			events = append(events, "report")
			return nil
		},
		newLeaseTicks: idleRecoveryLeaseTicks,
	}
	command := uploadRecoveryCommand{
		operation:        "export",
		outputRoot:       runner.backup.OutputRoot,
		maintenanceEpoch: runner.backup.MaintenanceEpoch,
	}
	if err := runner.Export(context.Background(), command); err != nil {
		t.Fatalf("Export() error = %v", err)
	}
	want := []string{"begin", "wait", "denial", "drain", "export", "validate", "report"}
	if !slices.Equal(events, want) {
		t.Fatalf("events = %#v, want %#v", events, want)
	}
}

func TestProductionExportFailureNeverPublishesBackupInputReport(t *testing.T) {
	root := t.TempDir()
	reportCalls := 0
	exporter := &recordingRecoveryExporter{}
	runner := &productionUploadRecoveryRunner{
		maintenance: &recordingRecoveryMaintenance{},
		exporter:    exporter,
		drain:       fixedRecoveryDrain(0),
		policyDenial: fixedRecoveryPolicyVerifier{
			err: errors.New("policy was accepted"),
		},
		preEpochPolicy: uploadRecoveryPreEpochPolicy{Body: []byte("x")},
		backup:         validUploadBackupAuthorization(root, uploadRecoveryCommand{}),
		wait:           func(context.Context, time.Duration) error { return nil },
		writeBackupInputReport: func(string) error {
			reportCalls++
			return nil
		},
		newLeaseTicks: idleRecoveryLeaseTicks,
	}
	if err := runner.Export(context.Background(), uploadRecoveryCommand{
		operation:        "export",
		outputRoot:       runner.backup.OutputRoot,
		maintenanceEpoch: runner.backup.MaintenanceEpoch,
	}); err == nil {
		t.Fatal("export accepted a non-denied pre-epoch policy")
	}
	if exporter.calls != 0 || reportCalls != 0 {
		t.Fatalf("export calls=%d report calls=%d", exporter.calls, reportCalls)
	}
}

func TestProductionExportFinalEpochFailureNeverPublishesBackupInputReport(t *testing.T) {
	root := t.TempDir()
	reportCalls := 0
	runner := &productionUploadRecoveryRunner{
		maintenance:  &finalValidationFailureMaintenance{},
		exporter:     &recordingRecoveryExporter{},
		drain:        fixedRecoveryDrain(0),
		policyDenial: fixedRecoveryPolicyVerifier{},
		preEpochPolicy: uploadRecoveryPreEpochPolicy{
			Body: []byte("x"),
		},
		backup: validUploadBackupAuthorization(root, uploadRecoveryCommand{}),
		wait:   func(context.Context, time.Duration) error { return nil },
		writeBackupInputReport: func(string) error {
			reportCalls++
			return nil
		},
		newLeaseTicks: idleRecoveryLeaseTicks,
	}
	if err := runner.Export(context.Background(), uploadRecoveryCommand{
		operation:        "export",
		outputRoot:       runner.backup.OutputRoot,
		maintenanceEpoch: runner.backup.MaintenanceEpoch,
	}); err == nil {
		t.Fatal("export accepted failed final epoch validation")
	}
	if reportCalls != 0 {
		t.Fatalf("report calls = %d", reportCalls)
	}
}

func TestWriteUploadBackupInputReportIsExactAtomicPrivateAndNoOverwrite(t *testing.T) {
	root := t.TempDir()
	if err := writeUploadBackupInputReport(root); err != nil {
		t.Fatalf("writeUploadBackupInputReport() error = %v", err)
	}
	path := filepath.Join(root, uploadRecoveryBackupInputReportFilename)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("report mode = %o", info.Mode().Perm())
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte(`{"schema_version":"v2-029.backup-input.v1","source_epoch_consistent":true,"transfer_window_elapsed":true,"pre_epoch_policy_denied":true,"active_writes_drained":true,"postgres_dump_complete":true,"openbao_snapshot_complete":true,"deployment_inventory_sanitized":true,"recovery_manifest_finalized":true,"final_epoch_unchanged":true,"source_resume_pending":true}` + "\n")
	if !bytes.Equal(got, want) {
		t.Fatalf("report = %q, want %q", got, want)
	}
	if err := writeUploadBackupInputReport(root); err == nil {
		t.Fatal("backup input report was overwritten")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, want) {
		t.Fatalf("report changed after overwrite attempt: %q, error=%v", after, err)
	}
	matches, err := filepath.Glob(filepath.Join(root, ".backup-input-report-*.json"))
	if err != nil || len(matches) != 0 {
		t.Fatalf("partial reports = %#v, error=%v", matches, err)
	}
}

func TestProductionExportOwnsLeaseWaitDrainAndLeavesSourceEpochActive(t *testing.T) {
	maintenance := &recordingRecoveryMaintenance{}
	exporter := &recordingRecoveryExporter{}
	waited := time.Duration(0)
	runner := &productionUploadRecoveryRunner{
		maintenance:  maintenance,
		exporter:     exporter,
		drain:        fixedRecoveryDrain(0),
		policyDenial: fixedRecoveryPolicyVerifier{},
		preEpochPolicy: uploadRecoveryPreEpochPolicy{
			Body: []byte("x"),
		},
		backup: validUploadBackupAuthorization(t.TempDir(), uploadRecoveryCommand{}),
		wait: func(_ context.Context, duration time.Duration) error {
			waited = duration
			return nil
		},
		writeBackupInputReport: func(string) error { return nil },
		newLeaseTicks:          idleRecoveryLeaseTicks,
	}
	command := uploadRecoveryCommand{
		operation:        "export",
		outputRoot:       filepath.Join(t.TempDir(), "staging"),
		maintenanceEpoch: testMaintenanceEpoch,
	}
	runner.backup.OutputRoot = command.outputRoot
	runner.backup.MaintenanceEpoch = command.maintenanceEpoch
	if err := runner.Export(context.Background(), command); err != nil {
		t.Fatalf("Export() error = %v", err)
	}
	if waited != uploadRecoveryTransferDrainWait {
		t.Fatalf("drain wait = %s", waited)
	}
	if maintenance.beginSourceCalls != 1 ||
		maintenance.finishSourceCalls != 0 ||
		maintenance.sourceRequest.LeaseID == "" ||
		maintenance.sourceRequest.LeaseID == testTargetLeaseID {
		t.Fatalf("source maintenance = %#v", maintenance)
	}
	if exporter.calls != 1 ||
		exporter.request.FencingToken != maintenance.token ||
		exporter.request.Maintenance.LeaseID != maintenance.sourceRequest.LeaseID {
		t.Fatalf("export request = %#v", exporter.request)
	}
}

func TestProductionExportFailsClosedWithoutZeroDrainSignal(t *testing.T) {
	for name, drain := range map[string]uploadRecoveryDrainVerifier{
		"missing": nil,
		"active":  fixedRecoveryDrain(1),
	} {
		t.Run(name, func(t *testing.T) {
			exporter := &recordingRecoveryExporter{}
			runner := &productionUploadRecoveryRunner{
				maintenance:  &recordingRecoveryMaintenance{},
				exporter:     exporter,
				drain:        drain,
				policyDenial: fixedRecoveryPolicyVerifier{},
				preEpochPolicy: uploadRecoveryPreEpochPolicy{
					Body: []byte("x"),
				},
				backup: validUploadBackupAuthorization(t.TempDir(), uploadRecoveryCommand{}),
				wait: func(context.Context, time.Duration) error {
					return nil
				},
				writeBackupInputReport: func(string) error { return nil },
				newLeaseTicks:          idleRecoveryLeaseTicks,
			}
			command := uploadRecoveryCommand{
				operation: "export", outputRoot: runner.backup.OutputRoot,
				maintenanceEpoch: runner.backup.MaintenanceEpoch,
			}
			if err := runner.Export(context.Background(), command); err == nil {
				t.Fatal("export accepted unavailable or active drain signal")
			}
			if exporter.calls != 0 {
				t.Fatal("export ran before drain reached zero")
			}
		})
	}
}

func TestProductionRestoreFinishesTargetOnlyAfterSuccessfulApply(t *testing.T) {
	manifest := validRecoveryManifestJSON(t)
	for _, mode := range []string{"dry-run", "apply"} {
		t.Run(mode, func(t *testing.T) {
			maintenance := &recordingRecoveryMaintenance{}
			recovery := &recordingRecoveryService{report: validRecoveryReport(mode)}
			authorization := uploadRestoreAuthorization{
				Schema:           uploadRecoveryRestoreAuthorizationSchema,
				Mode:             mode,
				Action:           uploadRecoveryRestoreAction,
				ActorID:          testRecoveryActorID,
				TenantID:         commandRecoveryScope().TenantID,
				StoreID:          commandRecoveryScope().StoreID,
				OutletID:         commandRecoveryScope().OutletID,
				RequestID:        testRecoveryRequestID,
				MaintenanceEpoch: testMaintenanceEpoch,
				TargetLeaseID:    testTargetLeaseID,
			}
			if mode == "apply" {
				authorization.ApprovalID = stringPointer(testRecoveryApproval)
				authorization.IdempotencyKey = stringPointer("restore-apply-20260718")
				authorization.ApprovedDryRunSHA256 = stringPointer(strings.Repeat("a", 64))
			}
			runner := &productionUploadRecoveryRunner{
				maintenance:   maintenance,
				recovery:      recovery,
				restore:       authorization,
				manifest:      manifest,
				newLeaseTicks: idleRecoveryLeaseTicks,
			}
			command := uploadRecoveryCommand{
				operation:            "restore",
				mode:                 mode,
				targetLeaseID:        testTargetLeaseID,
				approvedDryRunSHA256: strings.Repeat("a", 64),
			}
			report, err := runner.Restore(context.Background(), command)
			if err != nil || report.Mode != mode {
				t.Fatalf("Restore() report=%#v error=%v", report, err)
			}
			wantFinish := 0
			if mode == "apply" {
				wantFinish = 1
			}
			if maintenance.beginTargetCalls != 1 ||
				maintenance.finishTargetCalls != wantFinish ||
				maintenance.targetRequest.LeaseID != testTargetLeaseID {
				t.Fatalf("target maintenance = %#v", maintenance)
			}
		})
	}

	maintenance := &recordingRecoveryMaintenance{}
	failure := &recordingRecoveryService{err: errors.New("reseal failed")}
	approval := testRecoveryApproval
	idempotencyKey := "restore-apply-20260718"
	approvedHash := strings.Repeat("a", 64)
	runner := &productionUploadRecoveryRunner{
		maintenance: maintenance,
		recovery:    failure,
		restore: uploadRestoreAuthorization{
			Mode:    "apply",
			ActorID: testRecoveryActorID, TenantID: commandRecoveryScope().TenantID,
			StoreID: commandRecoveryScope().StoreID, OutletID: commandRecoveryScope().OutletID,
			RequestID: testRecoveryRequestID, MaintenanceEpoch: testMaintenanceEpoch,
			TargetLeaseID: testTargetLeaseID, ApprovalID: &approval,
			IdempotencyKey: &idempotencyKey, ApprovedDryRunSHA256: &approvedHash,
		},
		manifest:      manifest,
		newLeaseTicks: idleRecoveryLeaseTicks,
	}
	if _, err := runner.Restore(context.Background(), uploadRecoveryCommand{
		operation: "restore", mode: "apply", targetLeaseID: testTargetLeaseID,
		approvedDryRunSHA256: approvedHash,
	}); err == nil {
		t.Fatal("failed apply returned success")
	}
	if maintenance.finishTargetCalls != 0 {
		t.Fatal("failed apply released target restore lease")
	}
}

func TestUploadRecoveryLeaseRenewalFailureCancelsOperation(t *testing.T) {
	ticks := make(chan time.Time, 1)
	ticks <- time.Now()
	operationStopped := false
	err := runWithUploadRecoveryLease(
		context.Background(),
		ticks,
		func(context.Context) error { return errors.New("lease lost") },
		func(ctx context.Context) error {
			<-ctx.Done()
			operationStopped = true
			return ctx.Err()
		},
	)
	if !errors.Is(err, errUploadRecoveryProduction) || !operationStopped {
		t.Fatalf("runWithUploadRecoveryLease() error=%v stopped=%v", err, operationStopped)
	}
}

func TestRecoveryApprovalBridgeUsesPepperedV2026ResourceTarget(t *testing.T) {
	peppers, err := authstepup.NewDerivedPepperProvider("mounted-pepper-secret")
	if err != nil {
		t.Fatal(err)
	}
	var consumed authstepup.TwoPersonApprovalConsumeRequest
	mutated := false
	authority := &productionRecoveryApprovalAuthority{
		peppers: peppers,
		consume: func(
			ctx context.Context,
			tx coredb.Tx,
			request authstepup.TwoPersonApprovalConsumeRequest,
			mutation authstepup.TwoPersonApprovalMutation,
		) (authstepup.AuthorizationDecision, error) {
			consumed = request
			if err := mutation(ctx, tx); err != nil {
				return authstepup.AuthorizationDecision{}, err
			}
			return authstepup.AuthorizationDecision{Allowed: true}, nil
		},
	}
	scope := commandRecoveryScope()
	targetID := strings.Repeat("a", 64)
	request := uploads.RecoveryApprovalConsumeRequest{
		ApprovalID: testRecoveryApproval,
		Action:     uploadRecoveryRestoreAction,
		ActorID:    testRecoveryActorID,
		RequestID:  testRecoveryRequestID,
		Scope:      scope,
		TargetID:   targetID,
		TargetType: uploadRecoveryRestoreTargetType,
	}
	if err := authority.ConsumeRecoveryApprovalTx(
		context.Background(),
		fakeRecoveryTx{},
		request,
		func(context.Context, coredb.Tx) error {
			mutated = true
			return nil
		},
	); err != nil {
		t.Fatalf("ConsumeRecoveryApprovalTx() error = %v", err)
	}
	expected, err := authstepup.ComputeTargetHash(context.Background(), peppers, authstepup.Target{
		ActionKey:  uploadRecoveryRestoreAction,
		ActorID:    testRecoveryActorID,
		Binding:    authstepup.TargetBindingResource,
		TargetID:   targetID,
		TargetType: uploadRecoveryRestoreTargetType,
		TenantID:   scope.TenantID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !mutated ||
		consumed.RequestID != testRecoveryApproval ||
		consumed.RequestContextID != testRecoveryRequestID ||
		consumed.TargetHash != expected.Value {
		t.Fatalf("consumed request = %#v, mutated=%v", consumed, mutated)
	}
}

func TestParseUploadRecoveryActiveRequestsIsExactAndBounded(t *testing.T) {
	value, err := parseUploadRecoveryActiveRequests(strings.Join([]string{
		`# HELP caddy_http_requests_in_flight Number of requests in flight.`,
		`caddy_http_requests_in_flight{server="storage_ingress"} 2`,
		`caddy_http_requests_in_flight{handler="upload",server="storage_ingress"} 1`,
		`caddy_http_requests_in_flight{server="other"} 99`,
	}, "\n"))
	if err != nil || value != 3 {
		t.Fatalf("active requests = %d, error=%v", value, err)
	}
	for _, invalid := range []string{
		`caddy_http_requests_in_flight{server="other"} 0`,
		`caddy_http_requests_in_flight{server="storage_ingress"} -1`,
		`caddy_http_requests_in_flight{server="storage_ingress"} 0.5`,
		`caddy_http_requests_in_flight{server="storage_ingress"} NaN`,
	} {
		if _, err := parseUploadRecoveryActiveRequests(invalid); err == nil {
			t.Fatalf("invalid active-request signal accepted: %q", invalid)
		}
	}
}

func validUploadBackupAuthorization(
	root string,
	command uploadRecoveryCommand,
) uploadBackupAuthorization {
	scope := commandRecoveryScope()
	if command.maintenanceEpoch == "" {
		command.maintenanceEpoch = testMaintenanceEpoch
	}
	if command.outputRoot == "" {
		command.outputRoot = filepath.Join(root, "staging")
	}
	return uploadBackupAuthorization{
		Schema:                     uploadRecoveryBackupAuthorizationSchema,
		ActorID:                    testRecoveryActorID,
		Capability:                 uploadRecoveryBackupCapability,
		TenantID:                   scope.TenantID,
		StoreID:                    scope.StoreID,
		OutletID:                   scope.OutletID,
		RequestID:                  testRecoveryRequestID,
		MaintenanceEpoch:           command.maintenanceEpoch,
		OutputRoot:                 command.outputRoot,
		DatabaseSnapshotID:         "snapshot-20260718",
		DatabasePath:               filepath.Join(root, "postgres.dump"),
		DatabaseSHA256:             strings.Repeat("1", 64),
		OpenBaoPath:                filepath.Join(root, "openbao.snapshot"),
		OpenBaoSHA256:              strings.Repeat("2", 64),
		DeploymentInventoryPath:    filepath.Join(root, "deployment-inventory.json"),
		DeploymentInventorySHA256:  strings.Repeat("3", 64),
		StorageKeyringEscrowPath:   filepath.Join(root, "storage-keyring-escrow.json"),
		StorageKeyringEscrowSHA256: strings.Repeat("4", 64),
	}
}

func validPreEpochPolicy(
	startedAt time.Time,
	body []byte,
) uploadRecoveryPreEpochPolicyDocument {
	scope := commandRecoveryScope()
	digest := sha256.Sum256(body)
	uploadID := "77777777-7777-4777-8777-777777777777"
	return uploadRecoveryPreEpochPolicyDocument{
		Schema:    uploadRecoveryPreEpochPolicySchema,
		TenantID:  scope.TenantID,
		StoreID:   scope.StoreID,
		OutletID:  scope.OutletID,
		UploadID:  uploadID,
		URL:       "https://storage.example.test/upload",
		ExpiresAt: startedAt.Add(10 * time.Minute),
		Fields: map[string]string{
			"policy":                       "opaque",
			"x-amz-signature":              "opaque-signature",
			"Content-Type":                 "text/csv",
			"x-amz-checksum-sha256":        base64.StdEncoding.EncodeToString(digest[:]),
			"x-amz-meta-tenant-id":         scope.TenantID,
			"x-amz-meta-store-id":          scope.StoreID,
			"x-amz-meta-outlet-id":         scope.OutletID,
			"x-amz-meta-upload-id":         uploadID,
			"x-amz-meta-kind":              "stock_sheet",
			"x-amz-server-side-encryption": "aws:kms",
		},
		BodyBase64: base64.StdEncoding.EncodeToString(body),
		BodySHA256: hex.EncodeToString(digest[:]),
	}
}

func cloneStringMap(source map[string]string) map[string]string {
	clone := make(map[string]string, len(source))
	for key, value := range source {
		clone[key] = value
	}
	return clone
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (function roundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return function(request)
}

func responseWithStatus(status int) *http.Response {
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader("provider reply must not be retained")),
		Header:     make(http.Header),
	}
}

type fixedRecoveryPolicyVerifier struct {
	err error
}

func (verifier fixedRecoveryPolicyVerifier) VerifyDenied(
	context.Context,
	uploadRecoveryPreEpochPolicy,
) error {
	return verifier.err
}

type orderedRecoveryPolicyVerifier struct {
	events *[]string
}

func (verifier orderedRecoveryPolicyVerifier) VerifyDenied(
	context.Context,
	uploadRecoveryPreEpochPolicy,
) error {
	*verifier.events = append(*verifier.events, "denial")
	return nil
}

type orderedRecoveryDrain struct {
	events *[]string
}

func (drain orderedRecoveryDrain) ActiveRequests(context.Context) (int64, error) {
	*drain.events = append(*drain.events, "drain")
	return 0, nil
}

type orderedRecoveryExporter struct {
	events *[]string
}

func (exporter orderedRecoveryExporter) Export(
	context.Context,
	uploads.RecoveryExportRequest,
) (uploads.RecoveryExportResult, error) {
	*exporter.events = append(*exporter.events, "export")
	return uploads.RecoveryExportResult{Complete: true}, nil
}

type orderedRecoveryMaintenance struct {
	recordingRecoveryMaintenance
	events *[]string
}

func (maintenance *orderedRecoveryMaintenance) BeginSourceMaintenance(
	ctx context.Context,
	request uploads.UploadMaintenanceRequest,
) (uploads.UploadMaintenanceLease, error) {
	*maintenance.events = append(*maintenance.events, "begin")
	return maintenance.recordingRecoveryMaintenance.BeginSourceMaintenance(ctx, request)
}

func (maintenance *orderedRecoveryMaintenance) ValidateSourceMaintenance(
	context.Context,
	uploads.UploadMaintenanceRequest,
	int64,
) error {
	*maintenance.events = append(*maintenance.events, "validate")
	return nil
}

type finalValidationFailureMaintenance struct {
	recordingRecoveryMaintenance
}

func (maintenance *finalValidationFailureMaintenance) ValidateSourceMaintenance(
	context.Context,
	uploads.UploadMaintenanceRequest,
	int64,
) error {
	return errors.New("maintenance epoch changed")
}

func commandRecoveryScope() uploads.Scope {
	return uploads.Scope{
		TenantID: "11111111-1111-4111-8111-111111111111",
		StoreID:  "22222222-2222-4222-8222-222222222222",
		OutletID: "33333333-3333-4333-8333-333333333333",
	}
}

func stringPointer(value string) *string {
	return &value
}

type fixedRecoveryDrain int64

func (value fixedRecoveryDrain) ActiveRequests(context.Context) (int64, error) {
	return int64(value), nil
}

func idleRecoveryLeaseTicks(time.Duration) (<-chan time.Time, func()) {
	return make(chan time.Time), func() {}
}

type recordingRecoveryExporter struct {
	request uploads.RecoveryExportRequest
	calls   int
}

func (exporter *recordingRecoveryExporter) Export(
	_ context.Context,
	request uploads.RecoveryExportRequest,
) (uploads.RecoveryExportResult, error) {
	exporter.calls++
	exporter.request = request
	return uploads.RecoveryExportResult{Complete: true}, nil
}

type recordingRecoveryService struct {
	report uploads.RecoveryReport
	err    error
}

func (service *recordingRecoveryService) DryRun(
	context.Context,
	uploads.RecoveryDryRunRequest,
) (uploads.RecoveryReport, error) {
	return service.report, service.err
}

func (service *recordingRecoveryService) Apply(
	context.Context,
	uploads.RecoveryApplyRequest,
) (uploads.RecoveryReport, error) {
	return service.report, service.err
}

type recordingRecoveryMaintenance struct {
	token             int64
	beginSourceCalls  int
	renewSourceCalls  int
	finishSourceCalls int
	beginTargetCalls  int
	renewTargetCalls  int
	finishTargetCalls int
	sourceRequest     uploads.UploadMaintenanceRequest
	targetRequest     uploads.UploadRestoreLeaseRequest
}

func (maintenance *recordingRecoveryMaintenance) lease(epoch string, leaseID string) uploads.UploadMaintenanceLease {
	if maintenance.token == 0 {
		maintenance.token = 7
	}
	return uploads.UploadMaintenanceLease{
		EpochID: epoch, LeaseID: leaseID, FencingToken: maintenance.token,
		LeaseExpiresAt: time.Now().Add(time.Minute),
	}
}

func (maintenance *recordingRecoveryMaintenance) BeginSourceMaintenance(
	_ context.Context,
	request uploads.UploadMaintenanceRequest,
) (uploads.UploadMaintenanceLease, error) {
	maintenance.beginSourceCalls++
	maintenance.sourceRequest = request
	return maintenance.lease(request.EpochID, request.LeaseID), nil
}

func (maintenance *recordingRecoveryMaintenance) ValidateSourceMaintenance(
	context.Context,
	uploads.UploadMaintenanceRequest,
	int64,
) error {
	return nil
}

func (maintenance *recordingRecoveryMaintenance) RenewSourceMaintenance(
	_ context.Context,
	request uploads.UploadMaintenanceRequest,
	_ int64,
) (uploads.UploadMaintenanceLease, error) {
	maintenance.renewSourceCalls++
	return maintenance.lease(request.EpochID, request.LeaseID), nil
}

func (maintenance *recordingRecoveryMaintenance) FinishSourceMaintenance(
	context.Context,
	uploads.UploadMaintenanceRequest,
	int64,
) error {
	maintenance.finishSourceCalls++
	return nil
}

func (maintenance *recordingRecoveryMaintenance) BeginTargetRestore(
	_ context.Context,
	request uploads.UploadRestoreLeaseRequest,
) (uploads.UploadMaintenanceLease, error) {
	maintenance.beginTargetCalls++
	maintenance.targetRequest = request
	return maintenance.lease(request.EpochID, request.LeaseID), nil
}

func (maintenance *recordingRecoveryMaintenance) ValidateTargetRestore(
	context.Context,
	uploads.UploadRestoreLeaseRequest,
	int64,
) error {
	return nil
}

func (maintenance *recordingRecoveryMaintenance) RenewTargetRestore(
	_ context.Context,
	request uploads.UploadRestoreLeaseRequest,
	_ int64,
) (uploads.UploadMaintenanceLease, error) {
	maintenance.renewTargetCalls++
	return maintenance.lease(request.EpochID, request.LeaseID), nil
}

func (maintenance *recordingRecoveryMaintenance) FinishTargetRestore(
	context.Context,
	uploads.UploadRestoreLeaseRequest,
	int64,
) error {
	maintenance.finishTargetCalls++
	return nil
}

type fakeRecoveryTx struct{}

func (fakeRecoveryTx) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (fakeRecoveryTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, nil
}

func (fakeRecoveryTx) QueryRow(context.Context, string, ...any) pgx.Row {
	return nil
}

func (fakeRecoveryTx) Commit(context.Context) error {
	return nil
}

func (fakeRecoveryTx) Rollback(context.Context) error {
	return nil
}

var _ coredb.Tx = fakeRecoveryTx{}
