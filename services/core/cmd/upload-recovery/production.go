package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/safefile"
	"github.com/zapna/core/internal/transporttls"
	"github.com/zapna/core/internal/uploads"
)

const (
	uploadRecoveryBackupAuthorizationSchema  = "v2-029.upload-backup-authorization.v1"
	uploadRecoveryRestoreAuthorizationSchema = "v2-029.upload-restore-authorization.v1"
	uploadRecoveryBackupCapability           = "upload.backup"
	uploadRecoveryRestoreAction              = "v2_029_upload_disaster_restore"
	uploadRecoveryRestoreTargetType          = "upload_recovery_dry_run"

	uploadRecoveryDatabaseURLFileEnvironment = "ZAPNA_UPLOAD_RECOVERY_DATABASE_URL_FILE"
	uploadRecoveryKeyringFileEnvironment     = "ZAPNA_UPLOAD_STORAGE_REFERENCE_KEYRING_FILE"
	uploadRecoveryPepperFileEnvironment      = "ZAPNA_UPLOAD_RECOVERY_AUTH_REFERENCE_HMAC_SECRET_FILE" // #nosec G101 -- environment variable name only.
	uploadRecoveryDrainURLFileEnvironment    = "ZAPNA_UPLOAD_RECOVERY_STORAGE_DRAIN_URL_FILE"
	uploadRecoveryStorageKeyringFilename     = "storage-keyring-escrow.json"

	uploadRecoveryTransferDrainWait = 30 * time.Minute
	uploadRecoveryLeaseRenewEvery   = 30 * time.Second
	uploadRecoveryMetricsMaxBytes   = 1 << 20
)

var errUploadRecoveryProduction = errors.New("upload recovery production assembly failed")

type uploadBackupAuthorization struct {
	Schema                     string `json:"schema"`
	ActorID                    string `json:"actor_id"`
	Capability                 string `json:"capability"`
	TenantID                   string `json:"tenant_id"`
	StoreID                    string `json:"store_id"`
	OutletID                   string `json:"outlet_id"`
	RequestID                  string `json:"request_id"`
	MaintenanceEpoch           string `json:"maintenance_epoch"`
	OutputRoot                 string `json:"output_root"`
	DatabaseSnapshotID         string `json:"database_snapshot_id"`
	DatabasePath               string `json:"database_path"`
	DatabaseSHA256             string `json:"database_sha256"`
	OpenBaoPath                string `json:"openbao_path"`
	OpenBaoSHA256              string `json:"openbao_sha256"`
	DeploymentInventoryPath    string `json:"deployment_inventory_path"`
	DeploymentInventorySHA256  string `json:"deployment_inventory_sha256"`
	StorageKeyringEscrowPath   string `json:"storage_keyring_escrow_path"`
	StorageKeyringEscrowSHA256 string `json:"storage_keyring_escrow_sha256"`
}

func (authorization uploadBackupAuthorization) scope() uploads.Scope {
	return uploads.Scope{
		TenantID: authorization.TenantID,
		StoreID:  authorization.StoreID,
		OutletID: authorization.OutletID,
	}
}

type uploadRestoreAuthorization struct {
	Schema               string  `json:"schema"`
	Mode                 string  `json:"mode"`
	Action               string  `json:"action"`
	ActorID              string  `json:"actor_id"`
	TenantID             string  `json:"tenant_id"`
	StoreID              string  `json:"store_id"`
	OutletID             string  `json:"outlet_id"`
	RequestID            string  `json:"request_id"`
	MaintenanceEpoch     string  `json:"maintenance_epoch"`
	ManifestSHA256       string  `json:"manifest_sha256"`
	TargetLeaseID        string  `json:"target_lease_id"`
	ApprovalID           *string `json:"approval_id,omitempty"`
	IdempotencyKey       *string `json:"idempotency_key,omitempty"`
	ApprovedDryRunSHA256 *string `json:"approved_dry_run_sha256,omitempty"`
}

func (authorization uploadRestoreAuthorization) scope() uploads.Scope {
	return uploads.Scope{
		TenantID: authorization.TenantID,
		StoreID:  authorization.StoreID,
		OutletID: authorization.OutletID,
	}
}

type uploadRecoveryExportService interface {
	Export(context.Context, uploads.RecoveryExportRequest) (uploads.RecoveryExportResult, error)
}

type uploadRecoveryRestoreService interface {
	DryRun(context.Context, uploads.RecoveryDryRunRequest) (uploads.RecoveryReport, error)
	Apply(context.Context, uploads.RecoveryApplyRequest) (uploads.RecoveryReport, error)
}

type uploadRecoveryDrainVerifier interface {
	ActiveRequests(context.Context) (int64, error)
}

type productionUploadRecoveryRunner struct {
	pool          *pgxpool.Pool
	maintenance   uploads.UploadMaintenanceCoordinator
	exporter      uploadRecoveryExportService
	recovery      uploadRecoveryRestoreService
	drain         uploadRecoveryDrainVerifier
	backup        uploadBackupAuthorization
	restore       uploadRestoreAuthorization
	manifest      []byte
	wait          func(context.Context, time.Duration) error
	newLeaseTicks func(time.Duration) (<-chan time.Time, func())
}

func newProductionUploadRecoveryRunner(
	command uploadRecoveryCommand,
	inputs uploadRecoveryInputs,
) (uploadRecoveryRunner, error) {
	ctx := context.Background()
	switch command.operation {
	case "export":
		authorization, err := parseUploadBackupAuthorization(inputs.authorization, command)
		if err != nil {
			return nil, errUploadRecoveryProduction
		}
		return assembleProductionUploadRecoveryExport(ctx, command, inputs, authorization)
	case "restore":
		manifest, err := uploads.ParseRecoveryManifest(bytes.NewReader(inputs.manifest))
		if err != nil {
			return nil, errUploadRecoveryProduction
		}
		manifestDigest := sha256.Sum256(inputs.manifest)
		manifestSHA256 := hex.EncodeToString(manifestDigest[:])
		authorization, err := parseUploadRestoreAuthorization(
			inputs.authorization,
			command,
			manifest.MaintenanceEpoch,
			manifestSHA256,
		)
		if err != nil {
			return nil, errUploadRecoveryProduction
		}
		return assembleProductionUploadRecoveryRestore(ctx, command, inputs, authorization)
	default:
		return nil, errUploadRecoveryProduction
	}
}

func assembleProductionUploadRecoveryExport(
	ctx context.Context,
	command uploadRecoveryCommand,
	inputs uploadRecoveryInputs,
	authorization uploadBackupAuthorization,
) (uploadRecoveryRunner, error) {
	if validateUploadRecoveryExportFiles(command, authorization) != nil {
		return nil, errUploadRecoveryProduction
	}
	pool, keyring, storage, err := newUploadRecoveryProductionFoundation(
		ctx,
		string(inputs.databaseURL),
		authorization.StorageKeyringEscrowPath,
		false,
	)
	if err != nil {
		return nil, errUploadRecoveryProduction
	}
	maintenance := uploads.NewPostgresUploadMaintenanceCoordinator(pool)
	store := uploads.NewPostgresUploadRecoveryStore(pool, keyring, nil)
	drain, err := newHTTPUploadRecoveryDrainVerifier(
		os.Getenv(uploadRecoveryDrainURLFileEnvironment),
		uploadRecoveryS3Config(),
	)
	if err != nil {
		pool.Close()
		return nil, errUploadRecoveryProduction
	}
	return &productionUploadRecoveryRunner{
		pool:        pool,
		maintenance: maintenance,
		exporter: uploads.NewRecoveryExporter(uploads.RecoveryExporterConfig{
			Source: store, Storage: storage, Maintenance: maintenance,
		}),
		drain:         drain,
		backup:        authorization,
		wait:          waitUploadRecoveryDuration,
		newLeaseTicks: newUploadRecoveryLeaseTicks,
	}, nil
}

func assembleProductionUploadRecoveryRestore(
	ctx context.Context,
	command uploadRecoveryCommand,
	inputs uploadRecoveryInputs,
	authorization uploadRestoreAuthorization,
) (uploadRecoveryRunner, error) {
	databaseURL, err := readUploadRecoveryMountedLine(
		os.Getenv(uploadRecoveryDatabaseURLFileEnvironment),
		4096,
	)
	if err != nil {
		return nil, errUploadRecoveryProduction
	}
	expectedKeyringPath := filepath.Join(
		command.inputRoot,
		uploadRecoveryStorageKeyringFilename,
	)
	pool, keyring, storage, err := newUploadRecoveryProductionFoundation(
		ctx,
		databaseURL,
		expectedKeyringPath,
		true,
	)
	if err != nil {
		return nil, errUploadRecoveryProduction
	}
	pepperSecret, err := readUploadRecoveryMountedLine(
		os.Getenv(uploadRecoveryPepperFileEnvironment),
		4096,
	)
	if err != nil {
		pool.Close()
		return nil, errUploadRecoveryProduction
	}
	peppers, err := authstepup.NewDerivedPepperProvider(pepperSecret)
	if err != nil {
		pool.Close()
		return nil, errUploadRecoveryProduction
	}
	auditWriter := audit.NewPostgresWriter(pool)
	approvalStore := authstepup.NewPostgresTwoPersonApprovalStore(pool, auditWriter)
	approval := &productionRecoveryApprovalAuthority{
		peppers: peppers,
		consume: approvalStore.ConsumeApprovedTwoPersonApprovalTx,
	}
	store := uploads.NewPostgresUploadRecoveryStore(pool, keyring, approval)
	input, err := uploads.NewFilesystemRecoveryInput(command.inputRoot)
	if err != nil {
		pool.Close()
		return nil, errUploadRecoveryProduction
	}
	service, err := uploads.NewRecoveryService(store, storage, input)
	if err != nil {
		pool.Close()
		return nil, errUploadRecoveryProduction
	}
	return &productionUploadRecoveryRunner{
		pool:          pool,
		maintenance:   uploads.NewPostgresUploadMaintenanceCoordinator(pool),
		recovery:      service,
		restore:       authorization,
		manifest:      append([]byte(nil), inputs.manifest...),
		wait:          waitUploadRecoveryDuration,
		newLeaseTicks: newUploadRecoveryLeaseTicks,
	}, nil
}

func newUploadRecoveryProductionFoundation(
	ctx context.Context,
	databaseURL string,
	expectedKeyringPath string,
	requireExactKeyringPath bool,
) (*pgxpool.Pool, *uploads.StorageReferenceKeyring, *uploads.S3RecoveryAdapter, error) {
	if strings.TrimSpace(databaseURL) == "" || databaseURL != strings.TrimSpace(databaseURL) {
		return nil, nil, nil, errUploadRecoveryProduction
	}
	keyringPath, err := validateUploadRecoveryKeyringAuthority(
		os.Getenv(uploadRecoveryKeyringFileEnvironment),
		expectedKeyringPath,
		requireExactKeyringPath,
	)
	if err != nil {
		return nil, nil, nil, errUploadRecoveryProduction
	}
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, nil, nil, errUploadRecoveryProduction
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, nil, nil, errUploadRecoveryProduction
	}
	keyring, err := uploads.LoadStorageReferenceKeyringFile(keyringPath)
	if err != nil {
		pool.Close()
		return nil, nil, nil, errUploadRecoveryProduction
	}
	storage, err := uploads.NewS3RecoveryAdapter(ctx, uploadRecoveryS3Config(), keyring)
	if err != nil {
		pool.Close()
		return nil, nil, nil, errUploadRecoveryProduction
	}
	return pool, keyring, storage, nil
}

func (runner *productionUploadRecoveryRunner) Close() {
	if runner != nil && runner.pool != nil {
		runner.pool.Close()
	}
}

func (runner *productionUploadRecoveryRunner) Export(
	ctx context.Context,
	command uploadRecoveryCommand,
) error {
	if runner == nil || runner.maintenance == nil || runner.exporter == nil ||
		runner.drain == nil || runner.wait == nil || runner.newLeaseTicks == nil ||
		command.operation != "export" {
		return errUploadRecoveryProduction
	}
	request := uploads.UploadMaintenanceRequest{
		Scope:     runner.backup.scope(),
		EpochID:   command.maintenanceEpoch,
		LeaseID:   uuid.NewString(),
		ActorID:   runner.backup.ActorID,
		RequestID: runner.backup.RequestID,
	}
	lease, err := runner.maintenance.BeginSourceMaintenance(ctx, request)
	if err != nil || lease.FencingToken < 1 {
		return errUploadRecoveryProduction
	}
	ticks, stopTicks := runner.newLeaseTicks(uploadRecoveryLeaseRenewEvery)
	defer stopTicks()
	return runWithUploadRecoveryLease(
		ctx,
		ticks,
		func(ctx context.Context) error {
			renewed, err := runner.maintenance.RenewSourceMaintenance(
				ctx,
				request,
				lease.FencingToken,
			)
			if err != nil || renewed.FencingToken != lease.FencingToken {
				return errUploadRecoveryProduction
			}
			return nil
		},
		func(ctx context.Context) error {
			if err := runner.wait(ctx, uploadRecoveryTransferDrainWait); err != nil {
				return errUploadRecoveryProduction
			}
			active, err := runner.drain.ActiveRequests(ctx)
			if err != nil || active != 0 {
				return errUploadRecoveryProduction
			}
			result, err := runner.exporter.Export(ctx, runner.exportRequest(
				command,
				request,
				lease.FencingToken,
			))
			if err != nil || !result.Complete {
				return errUploadRecoveryProduction
			}
			return nil
		},
	)
}

func (runner *productionUploadRecoveryRunner) exportRequest(
	command uploadRecoveryCommand,
	maintenance uploads.UploadMaintenanceRequest,
	fencingToken int64,
) uploads.RecoveryExportRequest {
	return uploads.RecoveryExportRequest{
		Maintenance:                maintenance,
		FencingToken:               fencingToken,
		OutputRoot:                 command.outputRoot,
		DatabaseSnapshotID:         runner.backup.DatabaseSnapshotID,
		DatabasePath:               runner.backup.DatabasePath,
		OpenBaoPath:                runner.backup.OpenBaoPath,
		DeploymentInventoryPath:    runner.backup.DeploymentInventoryPath,
		StorageKeyringEscrowPath:   runner.backup.StorageKeyringEscrowPath,
		DatabaseSHA256:             runner.backup.DatabaseSHA256,
		OpenBaoSHA256:              runner.backup.OpenBaoSHA256,
		DeploymentInventorySHA256:  runner.backup.DeploymentInventorySHA256,
		StorageKeyringEscrowSHA256: runner.backup.StorageKeyringEscrowSHA256,
	}
}

func (runner *productionUploadRecoveryRunner) Restore(
	ctx context.Context,
	command uploadRecoveryCommand,
) (uploads.RecoveryReport, error) {
	if runner == nil || runner.maintenance == nil || runner.recovery == nil ||
		runner.newLeaseTicks == nil || command.operation != "restore" {
		return uploads.RecoveryReport{}, errUploadRecoveryProduction
	}
	manifestDigest := sha256.Sum256(runner.manifest)
	manifestSHA256 := hex.EncodeToString(manifestDigest[:])
	maintenance := uploads.UploadRestoreLeaseRequest{
		UploadMaintenanceRequest: uploads.UploadMaintenanceRequest{
			Scope:     runner.restore.scope(),
			EpochID:   runner.restore.MaintenanceEpoch,
			LeaseID:   command.targetLeaseID,
			ActorID:   runner.restore.ActorID,
			RequestID: runner.restore.RequestID,
		},
		ManifestSHA256: manifestSHA256,
	}
	lease, err := runner.maintenance.BeginTargetRestore(ctx, maintenance)
	if err != nil || lease.FencingToken < 1 {
		return uploads.RecoveryReport{}, errUploadRecoveryProduction
	}
	ticks, stopTicks := runner.newLeaseTicks(uploadRecoveryLeaseRenewEvery)
	defer stopTicks()
	var report uploads.RecoveryReport
	err = runWithUploadRecoveryLease(
		ctx,
		ticks,
		func(ctx context.Context) error {
			renewed, err := runner.maintenance.RenewTargetRestore(
				ctx,
				maintenance,
				lease.FencingToken,
			)
			if err != nil || renewed.FencingToken != lease.FencingToken {
				return errUploadRecoveryProduction
			}
			return nil
		},
		func(ctx context.Context) error {
			request := uploads.RecoveryDryRunRequest{
				Scope:              runner.restore.scope(),
				Manifest:           append([]byte(nil), runner.manifest...),
				ManifestSHA256:     manifestSHA256,
				MaintenanceEpoch:   runner.restore.MaintenanceEpoch,
				TargetLeaseID:      command.targetLeaseID,
				TargetFencingToken: lease.FencingToken,
				ActorID:            runner.restore.ActorID,
				RequestID:          runner.restore.RequestID,
			}
			switch command.mode {
			case "dry-run":
				report, err = runner.recovery.DryRun(ctx, request)
			case "apply":
				report, err = runner.recovery.Apply(ctx, uploads.RecoveryApplyRequest{
					RecoveryDryRunRequest: request,
					ApprovalID:            *runner.restore.ApprovalID,
					IdempotencyKey:        *runner.restore.IdempotencyKey,
					ApprovedDryRunSHA256:  command.approvedDryRunSHA256,
				})
			default:
				err = errUploadRecoveryProduction
			}
			return err
		},
	)
	if err != nil {
		return uploads.RecoveryReport{}, err
	}
	if command.mode == "apply" {
		if err := runner.maintenance.FinishTargetRestore(
			ctx,
			maintenance,
			lease.FencingToken,
		); err != nil {
			return uploads.RecoveryReport{}, errUploadRecoveryProduction
		}
	}
	return report, nil
}

func runWithUploadRecoveryLease(
	ctx context.Context,
	ticks <-chan time.Time,
	renew func(context.Context) error,
	operation func(context.Context) error,
) error {
	if ctx == nil || ticks == nil || renew == nil || operation == nil {
		return errUploadRecoveryProduction
	}
	operationContext, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- operation(operationContext)
	}()
	for {
		select {
		case err := <-done:
			return err
		case <-ticks:
			if err := renew(operationContext); err != nil {
				cancel()
				<-done
				return errUploadRecoveryProduction
			}
		case <-ctx.Done():
			cancel()
			<-done
			return ctx.Err()
		}
	}
}

type productionRecoveryApprovalAuthority struct {
	peppers authstepup.PepperProvider
	consume func(
		context.Context,
		coredb.Tx,
		authstepup.TwoPersonApprovalConsumeRequest,
		authstepup.TwoPersonApprovalMutation,
	) (authstepup.AuthorizationDecision, error)
}

func (authority *productionRecoveryApprovalAuthority) ConsumeRecoveryApprovalTx(
	ctx context.Context,
	tx coredb.Tx,
	request uploads.RecoveryApprovalConsumeRequest,
	mutation func(context.Context, coredb.Tx) error,
) error {
	if authority == nil || authority.peppers == nil || authority.consume == nil ||
		tx == nil || mutation == nil ||
		request.Action != uploadRecoveryRestoreAction ||
		request.TargetType != uploadRecoveryRestoreTargetType ||
		!request.Scope.CanonicalUUIDs() ||
		!canonicalUploadRecoveryUUID(request.ActorID) ||
		!canonicalUploadRecoveryUUID(request.RequestID) ||
		!canonicalUploadRecoveryUUID(request.ApprovalID) ||
		!validUploadRecoverySHA256(request.TargetID) {
		return uploads.ErrRecoveryApproval
	}
	computed, err := authstepup.ComputeTargetHash(ctx, authority.peppers, authstepup.Target{
		ActionKey:  request.Action,
		ActorID:    request.ActorID,
		Binding:    authstepup.TargetBindingResource,
		TargetID:   request.TargetID,
		TargetType: request.TargetType,
		TenantID:   request.Scope.TenantID,
	})
	if err != nil {
		return uploads.ErrRecoveryApproval
	}
	decision, err := authority.consume(
		ctx,
		tx,
		authstepup.TwoPersonApprovalConsumeRequest{
			RequestID:             request.ApprovalID,
			ActionKey:             request.Action,
			TargetHash:            computed.Value,
			RequesterActorID:      request.ActorID,
			TenantID:              request.Scope.TenantID,
			RequestContextID:      request.RequestID,
			RequestContextActorID: request.ActorID,
		},
		mutation,
	)
	if err != nil || !decision.Allowed {
		return uploads.ErrRecoveryApproval
	}
	return nil
}

func parseUploadBackupAuthorization(
	data []byte,
	command uploadRecoveryCommand,
) (uploadBackupAuthorization, error) {
	var authorization uploadBackupAuthorization
	if decodeStrictUploadRecoveryJSON(data, &authorization) != nil {
		return uploadBackupAuthorization{}, errUploadRecoveryProduction
	}
	scope := authorization.scope()
	paths := []string{
		authorization.OutputRoot,
		command.databaseURLFile,
		command.authorizationFile,
		authorization.DatabasePath,
		authorization.OpenBaoPath,
		authorization.DeploymentInventoryPath,
		authorization.StorageKeyringEscrowPath,
	}
	if authorization.Schema != uploadRecoveryBackupAuthorizationSchema ||
		authorization.Capability != uploadRecoveryBackupCapability ||
		!canonicalUploadRecoveryUUID(authorization.ActorID) ||
		!scope.CanonicalUUIDs() ||
		!canonicalUploadRecoveryUUID(authorization.RequestID) ||
		authorization.MaintenanceEpoch != command.maintenanceEpoch ||
		authorization.OutputRoot != command.outputRoot ||
		!exactUploadRecoveryValue(authorization.DatabaseSnapshotID, 255) ||
		!allUploadRecoverySHA256(
			authorization.DatabaseSHA256,
			authorization.OpenBaoSHA256,
			authorization.DeploymentInventorySHA256,
			authorization.StorageKeyringEscrowSHA256,
		) ||
		!distinctUploadRecoveryPaths(paths) {
		return uploadBackupAuthorization{}, errUploadRecoveryProduction
	}
	return authorization, nil
}

func validateUploadRecoveryExportFiles(
	command uploadRecoveryCommand,
	authorization uploadBackupAuthorization,
) error {
	paths := []string{
		command.databaseURLFile,
		command.authorizationFile,
		authorization.DatabasePath,
		authorization.OpenBaoPath,
		authorization.DeploymentInventoryPath,
		authorization.StorageKeyringEscrowPath,
	}
	infos := make([]os.FileInfo, len(paths))
	for index, path := range paths {
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return errUploadRecoveryProduction
		}
		infos[index] = info
	}
	for left := range infos {
		for right := left + 1; right < len(infos); right++ {
			if os.SameFile(infos[left], infos[right]) {
				return errUploadRecoveryProduction
			}
		}
	}
	return nil
}

func validateUploadRecoveryKeyringAuthority(
	configuredPath string,
	expectedPath string,
	requireExactPath bool,
) (string, error) {
	if !validUploadRecoveryPath(configuredPath) ||
		!validUploadRecoveryPath(expectedPath) ||
		(requireExactPath && configuredPath != expectedPath) {
		return "", errUploadRecoveryProduction
	}
	configured, err := os.Lstat(configuredPath)
	if err != nil || !configured.Mode().IsRegular() ||
		configured.Mode()&os.ModeSymlink != 0 {
		return "", errUploadRecoveryProduction
	}
	expected, err := os.Lstat(expectedPath)
	if err != nil || !expected.Mode().IsRegular() ||
		expected.Mode()&os.ModeSymlink != 0 ||
		!os.SameFile(configured, expected) {
		return "", errUploadRecoveryProduction
	}
	return configuredPath, nil
}

func parseUploadRestoreAuthorization(
	data []byte,
	command uploadRecoveryCommand,
	maintenanceEpoch string,
	manifestSHA256 string,
) (uploadRestoreAuthorization, error) {
	var authorization uploadRestoreAuthorization
	if decodeStrictUploadRecoveryJSON(data, &authorization) != nil {
		return uploadRestoreAuthorization{}, errUploadRecoveryProduction
	}
	fields, err := uploadRecoveryJSONFields(data)
	if err != nil {
		return uploadRestoreAuthorization{}, errUploadRecoveryProduction
	}
	if authorization.Schema != uploadRecoveryRestoreAuthorizationSchema ||
		authorization.Mode != command.mode ||
		authorization.Action != uploadRecoveryRestoreAction ||
		!canonicalUploadRecoveryUUID(authorization.ActorID) ||
		!authorization.scope().CanonicalUUIDs() ||
		!canonicalUploadRecoveryUUID(authorization.RequestID) ||
		authorization.MaintenanceEpoch != maintenanceEpoch ||
		authorization.ManifestSHA256 != manifestSHA256 ||
		authorization.TargetLeaseID != command.targetLeaseID {
		return uploadRestoreAuthorization{}, errUploadRecoveryProduction
	}
	switch command.mode {
	case "dry-run":
		if uploadRecoveryHasAnyField(
			fields,
			"approval_id",
			"idempotency_key",
			"approved_dry_run_sha256",
		) ||
			authorization.ApprovalID != nil ||
			authorization.IdempotencyKey != nil ||
			authorization.ApprovedDryRunSHA256 != nil {
			return uploadRestoreAuthorization{}, errUploadRecoveryProduction
		}
	case "apply":
		if !uploadRecoveryHasAllFields(
			fields,
			"approval_id",
			"idempotency_key",
			"approved_dry_run_sha256",
		) ||
			authorization.ApprovalID == nil ||
			authorization.IdempotencyKey == nil ||
			authorization.ApprovedDryRunSHA256 == nil ||
			!canonicalUploadRecoveryUUID(*authorization.ApprovalID) ||
			idempotency.ValidateKey(*authorization.IdempotencyKey) != nil ||
			*authorization.ApprovedDryRunSHA256 != command.approvedDryRunSHA256 {
			return uploadRestoreAuthorization{}, errUploadRecoveryProduction
		}
	default:
		return uploadRestoreAuthorization{}, errUploadRecoveryProduction
	}
	return authorization, nil
}

func uploadRecoveryJSONFields(data []byte) (map[string]json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil || fields == nil {
		return nil, errUploadRecoveryProduction
	}
	return fields, nil
}

func uploadRecoveryHasAnyField(fields map[string]json.RawMessage, names ...string) bool {
	for _, name := range names {
		if _, ok := fields[name]; ok {
			return true
		}
	}
	return false
}

func uploadRecoveryHasAllFields(fields map[string]json.RawMessage, names ...string) bool {
	for _, name := range names {
		if _, ok := fields[name]; !ok {
			return false
		}
	}
	return true
}

func decodeStrictUploadRecoveryJSON(data []byte, target any) error {
	if len(data) == 0 || len(data) > 64<<10 || target == nil {
		return errUploadRecoveryProduction
	}
	if rejectDuplicateUploadRecoveryJSONKeys(data) != nil {
		return errUploadRecoveryProduction
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return errUploadRecoveryProduction
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return errUploadRecoveryProduction
	}
	return nil
}

func rejectDuplicateUploadRecoveryJSONKeys(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	open, err := decoder.Token()
	if err != nil || open != json.Delim('{') {
		return errUploadRecoveryProduction
	}
	seen := make(map[string]struct{})
	for decoder.More() {
		token, err := decoder.Token()
		key, ok := token.(string)
		if err != nil || !ok {
			return errUploadRecoveryProduction
		}
		if _, duplicate := seen[key]; duplicate {
			return errUploadRecoveryProduction
		}
		seen[key] = struct{}{}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return errUploadRecoveryProduction
		}
	}
	close, err := decoder.Token()
	if err != nil || close != json.Delim('}') {
		return errUploadRecoveryProduction
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return errUploadRecoveryProduction
	}
	return nil
}

func distinctUploadRecoveryPaths(paths []string) bool {
	seen := make(map[string]struct{}, len(paths))
	for _, path := range paths {
		if !validUploadRecoveryPath(path) {
			return false
		}
		if _, duplicate := seen[path]; duplicate {
			return false
		}
		seen[path] = struct{}{}
	}
	return true
}

func allUploadRecoverySHA256(values ...string) bool {
	for _, value := range values {
		if !validUploadRecoverySHA256(value) {
			return false
		}
	}
	return true
}

func exactUploadRecoveryValue(value string, maximum int) bool {
	return value != "" && len(value) <= maximum && value == strings.TrimSpace(value)
}

func readUploadRecoveryMountedLine(path string, maximum int) (string, error) {
	data, err := safefile.ReadExactLineWithinParent(path, maximum)
	if err != nil {
		return "", errUploadRecoveryProduction
	}
	return string(data), nil
}

func uploadRecoveryS3Config() uploads.S3StorageConfig {
	allowInsecure, _ := strconv.ParseBool(strings.TrimSpace(
		os.Getenv("ZAPNA_CORE_UPLOAD_S3_ALLOW_INSECURE_TEST_ENDPOINT"),
	))
	return uploads.S3StorageConfig{
		Region:                    strings.TrimSpace(os.Getenv("ZAPNA_CORE_UPLOAD_S3_REGION")),
		Bucket:                    strings.TrimSpace(os.Getenv("ZAPNA_CORE_UPLOAD_S3_BUCKET")),
		KMSKeyID:                  strings.TrimSpace(os.Getenv("ZAPNA_CORE_UPLOAD_S3_KMS_KEY_ID")),
		RawPrefix:                 uploadRecoveryEnvironmentDefault("ZAPNA_CORE_UPLOAD_S3_RAW_PREFIX", "raw"),
		VariantPrefix:             uploadRecoveryEnvironmentDefault("ZAPNA_CORE_UPLOAD_S3_VARIANT_PREFIX", "variants"),
		TransferTTL:               10 * time.Minute,
		Environment:               uploadRecoveryEnvironmentDefault("ZAPNA_CORE_ENVIRONMENT", "local"),
		Endpoint:                  strings.TrimSpace(os.Getenv("ZAPNA_CORE_UPLOAD_S3_ENDPOINT")),
		AddressingStyle:           uploads.S3AddressingStyle(strings.TrimSpace(os.Getenv("ZAPNA_CORE_UPLOAD_S3_ADDRESSING_STYLE"))),
		AllowInsecureTestEndpoint: allowInsecure,
		TLSCAFile:                 strings.TrimSpace(os.Getenv("ZAPNA_CORE_UPLOAD_S3_TLS_CA_FILE")),
		PublicBaseURL:             strings.TrimSpace(os.Getenv("ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL")),
	}
}

func uploadRecoveryEnvironmentDefault(name string, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}

type httpUploadRecoveryDrainVerifier struct {
	client   *http.Client
	endpoint string
}

func newHTTPUploadRecoveryDrainVerifier(
	endpointFile string,
	storageConfig uploads.S3StorageConfig,
) (*httpUploadRecoveryDrainVerifier, error) {
	rawEndpoint, err := readUploadRecoveryMountedLine(endpointFile, 4096)
	if err != nil {
		return nil, errUploadRecoveryProduction
	}
	endpoint, err := url.Parse(rawEndpoint)
	storageEndpoint, storageErr := url.Parse(storageConfig.Endpoint)
	if err != nil || storageErr != nil ||
		endpoint.Scheme != "https" ||
		endpoint.User != nil ||
		endpoint.RawQuery != "" ||
		endpoint.Fragment != "" ||
		endpoint.Path != "/internal/storage-drain/metrics" ||
		!strings.EqualFold(endpoint.Hostname(), storageEndpoint.Hostname()) {
		return nil, errUploadRecoveryProduction
	}
	client, err := transporttls.NewClient(storageConfig.TLSCAFile)
	if err != nil {
		return nil, errUploadRecoveryProduction
	}
	client.Timeout = 10 * time.Second
	return &httpUploadRecoveryDrainVerifier{client: client, endpoint: endpoint.String()}, nil
}

func (verifier *httpUploadRecoveryDrainVerifier) ActiveRequests(
	ctx context.Context,
) (int64, error) {
	if verifier == nil || verifier.client == nil || verifier.endpoint == "" {
		return 0, errUploadRecoveryProduction
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, verifier.endpoint, nil)
	if err != nil {
		return 0, errUploadRecoveryProduction
	}
	response, err := verifier.client.Do(request)
	if err != nil {
		return 0, errUploadRecoveryProduction
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, uploadRecoveryMetricsMaxBytes+1))
	if err != nil || response.StatusCode != http.StatusOK ||
		len(body) == 0 || len(body) > uploadRecoveryMetricsMaxBytes {
		return 0, errUploadRecoveryProduction
	}
	return parseUploadRecoveryActiveRequests(string(body))
}

func parseUploadRecoveryActiveRequests(source string) (int64, error) {
	total := 0.0
	found := false
	for _, line := range strings.Split(source, "\n") {
		if !strings.HasPrefix(line, "caddy_http_requests_in_flight{") ||
			!strings.Contains(line, `server="storage_ingress"`) {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return 0, errUploadRecoveryProduction
		}
		value, err := strconv.ParseFloat(fields[1], 64)
		if err != nil || value < 0 || math.Trunc(value) != value {
			return 0, errUploadRecoveryProduction
		}
		total += value
		found = true
	}
	if !found || total > math.MaxInt64 {
		return 0, errUploadRecoveryProduction
	}
	return int64(total), nil
}

func waitUploadRecoveryDuration(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func newUploadRecoveryLeaseTicks(duration time.Duration) (<-chan time.Time, func()) {
	ticker := time.NewTicker(duration)
	return ticker.C, ticker.Stop
}

var (
	_ uploadRecoveryRunner              = (*productionUploadRecoveryRunner)(nil)
	_ uploads.RecoveryApprovalAuthority = (*productionRecoveryApprovalAuthority)(nil)
	_ coredb.Beginner                   = (*pgxpool.Pool)(nil)
)
