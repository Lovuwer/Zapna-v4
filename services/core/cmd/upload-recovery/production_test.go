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
		sourceLeaseID:      testSourceLeaseID,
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
		parsed.SourceLeaseID != testSourceLeaseID {
		t.Fatalf("authorization = %#v", parsed)
	}

	for name, mutate := range map[string]func(*uploadBackupAuthorization){
		"wrong actor": func(value *uploadBackupAuthorization) {
			value.ActorID = "service:v2-029-upload-backup"
		},
		"wrong epoch": func(value *uploadBackupAuthorization) {
			value.MaintenanceEpoch = "77777777-7777-4777-8777-777777777777"
		},
		"wrong source lease": func(value *uploadBackupAuthorization) {
			value.SourceLeaseID = testTargetLeaseID
		},
		"wrong output": func(value *uploadBackupAuthorization) {
			value.OutputRoot = filepath.Join(root, "other")
		},
		"duplicate source path": func(value *uploadBackupAuthorization) {
			value.OpenBaoPath = value.DatabasePath
		},
		"uppercase inventory hash": func(value *uploadBackupAuthorization) {
			value.DeploymentInventorySHA256 = strings.Repeat("A", 64)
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

func TestFixedArgvSnapshotProducerCreatesPrivateNoOverwriteSnapshots(t *testing.T) {
	root := t.TempDir()
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	commands := []uploadRecoveryFixedCommand{}
	producer := &fixedArgvUploadRecoverySnapshotProducer{
		databaseURL:    []byte("postgres://mounted-secret"),
		openBaoToken:   []byte("mounted-token"),
		openBaoAddress: "https://openbao:8200",
		openBaoCAFile:  "/run/secrets/internal-ca.pem",
		run: func(_ context.Context, command uploadRecoveryFixedCommand) error {
			commands = append(commands, command)
			outputPath := command.Arguments[len(command.Arguments)-1]
			outputParent := filepath.Dir(outputPath)
			if outputParent == root {
				t.Fatal("provider output path was not isolated in a private staging directory")
			}
			parentInfo, err := os.Stat(outputParent)
			if err != nil {
				t.Fatalf("stat provider output parent: %v", err)
			}
			if !parentInfo.IsDir() || parentInfo.Mode().Perm() != 0o700 {
				t.Fatalf("provider output parent mode=%v", parentInfo.Mode())
			}
			if _, err := os.Lstat(outputPath); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("provider output path must start absent: %v", err)
			}
			return os.WriteFile(outputPath, []byte(command.Executable), 0o644)
		},
	}
	request := uploadRecoverySnapshotRequest{
		DatabasePath: filepath.Join(root, "postgres.dump"),
		OpenBaoPath:  filepath.Join(root, "openbao.snapshot"),
	}
	result, err := producer.Create(context.Background(), request)
	if err != nil {
		entries, _ := os.ReadDir(root)
		rootInfo, _ := os.Stat(root)
		t.Fatalf("Create() error = %v; commands=%#v; root mode=%v; root entries=%#v", err, commands, rootInfo.Mode(), entries)
	}
	if len(commands) != 2 ||
		commands[0].Executable != uploadRecoveryPGDumpExecutable ||
		!slices.Equal(commands[0].Arguments[:4], []string{"--format=custom", "--no-owner", "--no-acl", "--file"}) ||
		commands[1].Executable != uploadRecoveryOpenBaoExecutable ||
		!slices.Equal(commands[1].Arguments[:4], []string{"operator", "raft", "snapshot", "save"}) {
		t.Fatalf("snapshot commands = %#v", commands)
	}
	for _, command := range commands {
		if strings.Contains(strings.Join(command.Arguments, " "), "mounted-") {
			t.Fatalf("secret was placed in argv: %#v", command.Arguments)
		}
	}
	for _, path := range []string{request.DatabasePath, request.OpenBaoPath} {
		info, statErr := os.Stat(path)
		if statErr != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("snapshot %s mode=%v error=%v", path, info.Mode().Perm(), statErr)
		}
	}
	if !validUploadRecoverySHA256(result.DatabaseSHA256) ||
		!validUploadRecoverySHA256(result.OpenBaoSHA256) {
		t.Fatalf("snapshot result = %#v", result)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("private snapshot staging directories were not removed: %#v", entries)
	}
	if _, err := producer.Create(context.Background(), request); err == nil {
		t.Fatal("snapshot producer overwrote existing outputs")
	}
}

func TestFixedArgvSnapshotProducerRemovesPartialOutputOnFailure(t *testing.T) {
	root := t.TempDir()
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	calls := 0
	producer := &fixedArgvUploadRecoverySnapshotProducer{
		databaseURL:    []byte("postgres://mounted-secret"),
		openBaoToken:   []byte("mounted-token"),
		openBaoAddress: "https://openbao:8200",
		run: func(_ context.Context, command uploadRecoveryFixedCommand) error {
			calls++
			if err := os.WriteFile(command.Arguments[len(command.Arguments)-1], []byte("partial"), 0o600); err != nil {
				return err
			}
			if calls == 2 {
				return errors.New("snapshot failed with sensitive provider output")
			}
			return nil
		},
	}
	request := uploadRecoverySnapshotRequest{
		DatabasePath: filepath.Join(root, "postgres.dump"),
		OpenBaoPath:  filepath.Join(root, "openbao.snapshot"),
	}
	if _, err := producer.Create(context.Background(), request); err == nil {
		t.Fatal("snapshot producer accepted command failure")
	}
	for _, path := range []string{request.DatabasePath, request.OpenBaoPath} {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("partial snapshot retained at %s: %v", path, err)
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("failed snapshot retained private staging data: %#v", entries)
	}
}

func TestFixedArgvSnapshotProducerRejectsSharedWritableParent(t *testing.T) {
	root := t.TempDir()
	if err := os.Chmod(root, 0o777); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(root, 0o700) })
	called := false
	producer := &fixedArgvUploadRecoverySnapshotProducer{
		databaseURL:    []byte("postgres://mounted-secret"),
		openBaoToken:   []byte("mounted-token"),
		openBaoAddress: "https://openbao:8200",
		run: func(context.Context, uploadRecoveryFixedCommand) error {
			called = true
			return nil
		},
	}
	_, err := producer.Create(context.Background(), uploadRecoverySnapshotRequest{
		DatabasePath: filepath.Join(root, "postgres.dump"),
		OpenBaoPath:  filepath.Join(root, "openbao.snapshot"),
	})
	if err == nil || called {
		t.Fatalf("shared-writable parent accepted: error=%v called=%t", err, called)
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
	fresh := policy
	fresh.Fields = cloneStringMap(policy.Fields)
	fresh.Fields["x-amz-meta-kind"] = string(uploads.KindFreshProduceSheet)
	if _, err := parseUploadRecoveryPreEpochPolicy(
		mustJSON(t, fresh),
		commandRecoveryScope(),
		startedAt,
		config,
	); err != nil {
		t.Fatalf("fresh produce pre-epoch policy rejected: %v", err)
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
		"unknown upload kind": func(value *uploadRecoveryPreEpochPolicyDocument) {
			value.Fields["x-amz-meta-kind"] = "unknown"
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
		snapshots:   orderedRecoverySnapshots{events: &events},
		cleanupSnapshots: func(string, string) error {
			events = append(events, "cleanup")
			return nil
		},
		drain: orderedRecoveryDrain{events: &events},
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
		sourceLeaseID:    runner.backup.SourceLeaseID,
	}
	if err := runner.Export(context.Background(), command); err != nil {
		t.Fatalf("Export() error = %v", err)
	}
	want := []string{"begin", "wait", "denial", "drain", "snapshot", "export", "cleanup", "validate", "report"}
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
		snapshots:   fixedRecoverySnapshots{},
		cleanupSnapshots: func(string, string) error {
			return nil
		},
		drain: fixedRecoveryDrain(0),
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
		sourceLeaseID:    runner.backup.SourceLeaseID,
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
		maintenance: &finalValidationFailureMaintenance{},
		exporter:    &recordingRecoveryExporter{},
		snapshots:   fixedRecoverySnapshots{},
		cleanupSnapshots: func(string, string) error {
			return nil
		},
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
		sourceLeaseID:    runner.backup.SourceLeaseID,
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
		maintenance: maintenance,
		exporter:    exporter,
		snapshots:   fixedRecoverySnapshots{},
		cleanupSnapshots: func(string, string) error {
			return nil
		},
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
		sourceLeaseID:    testSourceLeaseID,
	}
	runner.backup.OutputRoot = command.outputRoot
	runner.backup.MaintenanceEpoch = command.maintenanceEpoch
	runner.backup.SourceLeaseID = command.sourceLeaseID
	if err := runner.Export(context.Background(), command); err != nil {
		t.Fatalf("Export() error = %v", err)
	}
	if waited != uploadRecoveryTransferDrainWait {
		t.Fatalf("drain wait = %s", waited)
	}
	if maintenance.beginSourceCalls != 1 ||
		maintenance.finishSourceCalls != 0 ||
		maintenance.sourceRequest.LeaseID != testSourceLeaseID {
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
				maintenance: &recordingRecoveryMaintenance{},
				exporter:    exporter,
				snapshots:   fixedRecoverySnapshots{},
				cleanupSnapshots: func(string, string) error {
					return nil
				},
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
				sourceLeaseID:    runner.backup.SourceLeaseID,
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

func TestProductionExportSnapshotFailurePublishesNeitherManifestNorReport(t *testing.T) {
	exporter := &recordingRecoveryExporter{}
	reportCalls := 0
	runner := &productionUploadRecoveryRunner{
		maintenance: &recordingRecoveryMaintenance{},
		exporter:    exporter,
		snapshots:   fixedRecoverySnapshots{err: errors.New("pg_dump failed")},
		cleanupSnapshots: func(string, string) error {
			return nil
		},
		drain:        fixedRecoveryDrain(0),
		policyDenial: fixedRecoveryPolicyVerifier{},
		preEpochPolicy: uploadRecoveryPreEpochPolicy{
			Body: []byte("x"),
		},
		backup: validUploadBackupAuthorization(t.TempDir(), uploadRecoveryCommand{}),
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
		sourceLeaseID:    runner.backup.SourceLeaseID,
	}); err == nil {
		t.Fatal("export accepted snapshot failure")
	}
	if exporter.calls != 0 || reportCalls != 0 {
		t.Fatalf("export calls=%d report calls=%d", exporter.calls, reportCalls)
	}
	if _, err := os.Stat(filepath.Join(runner.backup.OutputRoot, uploadRecoveryManifestFilename)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("snapshot failure published manifest: %v", err)
	}
}

func TestResumeSourceVerifiesBoundEvidenceBeforeGuardedFinish(t *testing.T) {
	for name, verifyErr := range map[string]error{
		"verified":       nil,
		"wrong evidence": errors.New("binding mismatch"),
	} {
		t.Run(name, func(t *testing.T) {
			maintenance := &recordingRecoveryMaintenance{}
			events := []string{}
			cleanupEvidenceFile := filepath.Join(t.TempDir(), "source-cleanup.json")
			if err := os.WriteFile(cleanupEvidenceFile, []byte(`{"verified":true}`), 0o600); err != nil {
				t.Fatalf("write cleanup evidence: %v", err)
			}
			runner := &productionUploadRecoveryRunner{
				maintenance: maintenance,
				backup:      validUploadBackupAuthorization(t.TempDir(), uploadRecoveryCommand{}),
				verifySourceResume: func() error {
					events = append(events, "verify")
					return verifyErr
				},
				newLeaseTicks: idleRecoveryLeaseTicks,
			}
			maintenance.onBeginSource = func() { events = append(events, "begin") }
			maintenance.onFinishSource = func() { events = append(events, "finish") }
			command := uploadRecoveryCommand{
				operation:           "resume-source",
				maintenanceEpoch:    runner.backup.MaintenanceEpoch,
				sourceLeaseID:       runner.backup.SourceLeaseID,
				cleanupEvidenceFile: cleanupEvidenceFile,
			}
			err := runner.ResumeSource(context.Background(), command)
			if verifyErr == nil {
				if err != nil {
					t.Fatalf("ResumeSource() error = %v", err)
				}
				if !slices.Equal(events, []string{"begin", "verify", "finish"}) ||
					maintenance.finishSourceCalls != 1 {
					t.Fatalf("resume events=%#v maintenance=%#v", events, maintenance)
				}
				if _, statErr := os.Lstat(cleanupEvidenceFile); !errors.Is(statErr, os.ErrNotExist) {
					t.Fatalf("successful resume retained cleanup evidence: %v", statErr)
				}
			} else if err == nil || maintenance.finishSourceCalls != 0 ||
				!slices.Equal(events, []string{"begin", "verify"}) {
				t.Fatalf("invalid evidence error=%v events=%#v maintenance=%#v", err, events, maintenance)
			} else if _, statErr := os.Lstat(cleanupEvidenceFile); statErr != nil {
				t.Fatalf("failed resume removed cleanup evidence: %v", statErr)
			}
		})
	}
}

func TestSourceResumeEvidenceBindsExactManifestEpochLeaseAndBackupCreate(t *testing.T) {
	manifest := validRecoveryManifestJSON(t)
	manifestDigest := sha256.Sum256(manifest)
	backupCreate := validBackupCreateReportJSON(t)
	backupDigest := sha256.Sum256(backupCreate)
	evidence := uploadRecoverySourceCleanupEvidence{
		SchemaVersion:      uploadRecoverySourceCleanupSchema,
		MaintenanceEpoch:   testMaintenanceEpoch,
		SourceLeaseID:      testSourceLeaseID,
		ManifestSHA256:     hex.EncodeToString(manifestDigest[:]),
		BackupCreateSHA256: hex.EncodeToString(backupDigest[:]),
		Cleanup: []string{
			uploadRecoveryCleanupDatabaseWork,
			uploadRecoveryCleanupOpenBaoWork,
			uploadRecoveryCleanupPlaintextKeyring,
		},
	}
	encoded := mustJSON(t, evidence)
	if err := verifyUploadRecoverySourceResumeEvidence(
		manifest,
		backupCreate,
		encoded,
		testMaintenanceEpoch,
		testSourceLeaseID,
	); err != nil {
		t.Fatalf("verifyUploadRecoverySourceResumeEvidence() error = %v", err)
	}
	for name, mutate := range map[string]func(*uploadRecoverySourceCleanupEvidence){
		"wrong epoch": func(value *uploadRecoverySourceCleanupEvidence) {
			value.MaintenanceEpoch = testTargetLeaseID
		},
		"wrong lease": func(value *uploadRecoverySourceCleanupEvidence) {
			value.SourceLeaseID = testTargetLeaseID
		},
		"wrong manifest": func(value *uploadRecoverySourceCleanupEvidence) {
			value.ManifestSHA256 = strings.Repeat("f", 64)
		},
		"wrong backup": func(value *uploadRecoverySourceCleanupEvidence) {
			value.BackupCreateSHA256 = strings.Repeat("e", 64)
		},
	} {
		t.Run(name, func(t *testing.T) {
			invalid := evidence
			mutate(&invalid)
			if err := verifyUploadRecoverySourceResumeEvidence(
				manifest,
				backupCreate,
				mustJSON(t, invalid),
				testMaintenanceEpoch,
				testSourceLeaseID,
			); err == nil {
				t.Fatal("invalid source cleanup evidence accepted")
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
	if command.sourceLeaseID == "" {
		command.sourceLeaseID = testSourceLeaseID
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
		SourceLeaseID:              command.sourceLeaseID,
		OutputRoot:                 command.outputRoot,
		DatabaseSnapshotID:         "snapshot-20260718",
		DatabasePath:               filepath.Join(root, "postgres.dump"),
		OpenBaoPath:                filepath.Join(root, "openbao.snapshot"),
		DeploymentInventoryPath:    filepath.Join(root, "deployment-inventory.json"),
		DeploymentInventorySHA256:  strings.Repeat("3", 64),
		StorageKeyringEscrowPath:   filepath.Join(root, "storage-keyring-escrow.json"),
		StorageKeyringEscrowSHA256: strings.Repeat("4", 64),
	}
}

func validBackupCreateReportJSON(t *testing.T) []byte {
	t.Helper()
	return mustJSON(t, uploadRecoveryBackupCreateReport{
		SchemaVersion: "v2-029.backup-create.v1",
		OK:            true,
		ToolVersions: uploadRecoveryBackupToolVersions{
			Restic: "0.18.1",
			Age:    "1.3.1",
		},
		Checks: []uploadRecoveryBackupCheck{
			{RuleID: "backup.source_epoch_consistent", OK: true},
			{RuleID: "backup.staging_complete", OK: true},
			{RuleID: "backup.keyring_escrow_encrypted", OK: true},
			{RuleID: "backup.snapshot_complete", OK: true},
			{RuleID: "backup.repository_checked", OK: true},
		},
		CommandExits: []uploadRecoveryBackupCommandExit{
			{CommandID: "backup.age_version", ExitCode: 0},
			{CommandID: "backup.restic_version", ExitCode: 0},
			{CommandID: "backup.keyring_escrow_encrypted", ExitCode: 0},
			{CommandID: "backup.snapshot_created", ExitCode: 0},
			{CommandID: "backup.snapshot_selected", ExitCode: 0},
			{CommandID: "backup.repository_checked", ExitCode: 0},
		},
	})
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

type orderedRecoverySnapshots struct {
	events *[]string
}

func (producer orderedRecoverySnapshots) Create(
	context.Context,
	uploadRecoverySnapshotRequest,
) (uploadRecoverySnapshotResult, error) {
	*producer.events = append(*producer.events, "snapshot")
	return uploadRecoverySnapshotResult{
		DatabaseSHA256: strings.Repeat("1", 64),
		OpenBaoSHA256:  strings.Repeat("2", 64),
	}, nil
}

type fixedRecoverySnapshots struct {
	err error
}

func (producer fixedRecoverySnapshots) Create(
	context.Context,
	uploadRecoverySnapshotRequest,
) (uploadRecoverySnapshotResult, error) {
	return uploadRecoverySnapshotResult{
		DatabaseSHA256: strings.Repeat("1", 64),
		OpenBaoSHA256:  strings.Repeat("2", 64),
	}, producer.err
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
	onBeginSource     func()
	onFinishSource    func()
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
	if maintenance.onBeginSource != nil {
		maintenance.onBeginSource()
	}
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
	if maintenance.onFinishSource != nil {
		maintenance.onFinishSource()
	}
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
