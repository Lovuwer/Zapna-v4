package uploads

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const (
	recoveryIdempotencyScope      = "upload.recovery.apply.v1"
	recoveryCheckpointSchema      = "v2-029.upload-recovery-checkpoint.v1"
	recoveryCheckpointMaximumSize = recoveryManifestMaximumBytes
	recoveryAuthorizationDomain   = "zapna.upload.recovery-authorization.v1"
	recoveryRequestHashDomain     = "zapna.upload.recovery-idempotency.v1"
)

type recoveryCheckpoint struct {
	Schema                     string          `json:"schema"`
	AuthorizationBindingSHA256 string          `json:"authorization_binding_sha256"`
	DryRunReportSHA256         string          `json:"dry_run_report_sha256"`
	InputBindingSHA256         string          `json:"input_binding_sha256"`
	CompletedLogicalIDs        []string        `json:"completed_logical_ids"`
	Report                     *RecoveryReport `json:"report,omitempty"`
}

type RecoveryApprovalConsumeRequest struct {
	ApprovalID string
	Action     string
	ActorID    string
	RequestID  string
	Scope      Scope
	TargetID   string
	TargetType string
}

// RecoveryApprovalAuthority is implemented at the operational composition
// boundary by the existing V2-026 peppered target-hash and two-person store.
// The mutation must run before that same transaction marks the approval used.
type RecoveryApprovalAuthority interface {
	ConsumeRecoveryApprovalTx(
		context.Context,
		coredb.Tx,
		RecoveryApprovalConsumeRequest,
		func(context.Context, coredb.Tx) error,
	) error
}

// NewPostgresUploadRecoveryStore adds only the authorities needed by the
// offline recovery command. Ordinary upload runtime construction never obtains
// keyring-wide inventory or V2-026 approval-consumption authority.
func NewPostgresUploadRecoveryStore(
	beginner coredb.Beginner,
	keyring *StorageReferenceKeyring,
	approval RecoveryApprovalAuthority,
) *PostgresUploadStore {
	writer := audit.NewPostgresWriter(beginner)
	return &PostgresUploadStore{
		beginner:         beginner,
		idempotency:      idempotency.NewPostgresStore(beginner),
		audit:            writer,
		recoveryKeyring:  keyring,
		recoveryApproval: approval,
	}
}

func (store *PostgresUploadStore) WithRecoveryTenant(
	ctx context.Context,
	request UploadRequestContext,
	fn func(context.Context, recoveryTransaction) error,
) error {
	if store == nil || store.recoveryKeyring == nil || store.recoveryApproval == nil || fn == nil {
		return ErrRecoveryConfiguration
	}
	return store.withTenant(ctx, request, func(ctx context.Context, transaction postgresUploadTransaction) error {
		transaction.recoveryScope = request.Scope
		return fn(ctx, transaction)
	})
}

func (store *PostgresUploadStore) WithRecoveryExportTenant(
	ctx context.Context,
	request UploadRequestContext,
	fn func(context.Context, recoveryExportTransaction) error,
) error {
	if store == nil || store.recoveryKeyring == nil || fn == nil {
		return ErrRecoveryExportConfiguration
	}
	return store.withTenant(ctx, request, func(ctx context.Context, transaction postgresUploadTransaction) error {
		transaction.recoveryScope = request.Scope
		return fn(ctx, transaction)
	})
}

func (transaction postgresUploadTransaction) RequireTargetRestore(
	ctx context.Context,
	request UploadRestoreLeaseRequest,
	fencingToken int64,
) error {
	if !transaction.configuredRecoveryScope(request.Scope) {
		return ErrRecoveryValidation
	}
	manifest, err := hex.DecodeString(request.ManifestSHA256)
	if err != nil || len(manifest) != 32 || fencingToken < 1 {
		return ErrUploadMaintenanceConfiguration
	}
	if err := lockUploadMaintenanceScope(ctx, transaction.tx, request.Scope); err != nil {
		return err
	}
	held, err := transaction.queries.HasV2029RecoveryTargetLease(ctx, coredb.HasV2029RecoveryTargetLeaseParams{
		TenantID:               request.Scope.TenantID,
		StoreID:                request.Scope.StoreID,
		OutletID:               request.Scope.OutletID,
		SourceMaintenanceEpoch: request.EpochID,
		ManifestSHA256:         manifest,
		LeaseID:                request.LeaseID,
		FencingToken:           fencingToken,
	})
	if err != nil {
		return err
	}
	if !held {
		return ErrUploadMaintenanceLeaseStale
	}
	return nil
}

func (transaction postgresUploadTransaction) ValidateRestoredDatabase(
	ctx context.Context,
	scope Scope,
) error {
	if !transaction.configuredRecoveryScope(scope) {
		return ErrRecoveryValidation
	}
	present, err := transaction.queries.HasV2029RecoveryScopeLineage(ctx, coredb.HasV2029RecoveryScopeLineageParams{
		TenantID: scope.TenantID,
		StoreID:  scope.StoreID,
		OutletID: scope.OutletID,
	})
	if err != nil {
		return err
	}
	if !present {
		return ErrRecoveryValidation
	}
	return nil
}

func (transaction postgresUploadTransaction) ValidateStorageKeyringInventory(
	ctx context.Context,
	scope Scope,
) error {
	if transaction.recoveryKeyring == nil || !transaction.configuredRecoveryScope(scope) {
		return ErrRecoveryConfiguration
	}
	rows, err := transaction.ListRecoveryRestoreRows(ctx, scope)
	if err != nil {
		return err
	}
	for _, row := range rows {
		switch {
		case row.Identity.Variant != "":
			_, err = transaction.recoveryKeyring.openVariant(variantStorageReferenceContext{
				Scope:       row.Identity.Scope,
				UploadID:    row.Identity.UploadID,
				VariantName: row.Identity.Variant,
				SHA256:      row.SHA256,
				PublicRef:   row.PublicReference,
				OpaqueRef:   row.OpaqueReference,
			}, row.OldStorageReferenceEnvelope)
		default:
			_, err = transaction.recoveryKeyring.open(storageReferenceContext{
				Scope:    row.Identity.Scope,
				UploadID: row.Identity.UploadID,
				Kind:     row.Identity.Kind,
				Phase:    row.Phase,
			}, row.OldStorageReferenceEnvelope)
		}
		if err != nil {
			return ErrRecoveryValidation
		}
	}
	return nil
}

func (transaction postgresUploadTransaction) ListRecoveryExportInventory(
	ctx context.Context,
	scope Scope,
) ([]recoveryExportInventoryItem, error) {
	rows, err := transaction.listRecoveryInventory(ctx, scope)
	if err != nil {
		return nil, err
	}
	inventory := make([]recoveryExportInventoryItem, len(rows))
	for index, row := range rows {
		inventory[index] = recoveryExportInventoryItem{
			Identity: recoveryObjectIdentity{
				Scope: scope, UploadID: row.UploadID, Kind: UploadKind(row.Kind),
				Variant: VariantName(row.VariantName),
			},
			State:           LifecycleState(row.State),
			Phase:           storageReferencePhase(row.Phase),
			SealedEnvelope:  append([]byte(nil), row.StorageReferenceEnvelope...),
			ContentType:     row.ContentType,
			SizeBytes:       row.SizeBytes,
			SHA256:          row.SHA256,
			PublicReference: row.PublicReference,
			OpaqueReference: row.OpaqueReference,
		}
	}
	return inventory, nil
}

func (transaction postgresUploadTransaction) ListRecoveryRestoreRows(
	ctx context.Context,
	scope Scope,
) ([]recoveryRestoreRow, error) {
	rows, err := transaction.listRecoveryInventory(ctx, scope)
	if err != nil {
		return nil, err
	}
	inventory := make([]recoveryRestoreRow, len(rows))
	for index, row := range rows {
		inventory[index] = recoveryRestoreRow{
			Identity: recoveryObjectIdentity{
				Scope: scope, UploadID: row.UploadID, Kind: UploadKind(row.Kind),
				Variant: VariantName(row.VariantName),
			},
			Phase:                       storageReferencePhase(row.Phase),
			DeclaredContentType:         row.ContentType,
			SHA256:                      row.SHA256,
			SizeBytes:                   row.SizeBytes,
			OldStorageReferenceEnvelope: append([]byte(nil), row.StorageReferenceEnvelope...),
			PublicReference:             row.PublicReference,
			OpaqueReference:             row.OpaqueReference,
		}
	}
	return inventory, nil
}

func (transaction postgresUploadTransaction) listRecoveryInventory(
	ctx context.Context,
	scope Scope,
) ([]coredb.V2029RecoveryInventoryItem, error) {
	if !transaction.configuredRecoveryScope(scope) {
		return nil, ErrRecoveryValidation
	}
	return transaction.queries.ListV2029RecoveryInventory(ctx, coredb.ListV2029RecoveryInventoryParams{
		TenantID: scope.TenantID,
		StoreID:  scope.StoreID,
		OutletID: scope.OutletID,
	})
}

func (transaction postgresUploadTransaction) LookupCommittedRecoveryApply(
	ctx context.Context,
	authorization recoveryApplyAuthorization,
) (*RecoveryReport, error) {
	if err := validateRecoveryAuthorization(authorization, false); err != nil {
		return nil, err
	}
	if !transaction.configuredRecoveryScope(authorization.Scope) {
		return nil, ErrRecoveryIdempotency
	}
	row, err := transaction.queries.GetV2029RecoveryIdempotencyForUpdate(
		ctx,
		recoveryIdempotencyParams(authorization),
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if row.State != idempotency.StateCompleted {
		return nil, nil
	}
	checkpoint, err := parseRecoveryCheckpoint(row.Checkpoint)
	if err != nil || checkpoint.DryRunReportSHA256 != authorization.DryRunReportSHA256 ||
		checkpoint.AuthorizationBindingSHA256 != recoveryAuthorizationBindingSHA256(authorization) ||
		checkpoint.Report == nil {
		return nil, ErrRecoveryIdempotency
	}
	return checkpoint.Report, nil
}

func (transaction postgresUploadTransaction) BeginRecoveryApply(
	ctx context.Context,
	authorization recoveryApplyAuthorization,
) (recoveryApplyClaim, error) {
	if err := validateRecoveryAuthorization(authorization, true); err != nil {
		return recoveryApplyClaim{}, err
	}
	if !transaction.configuredRecoveryScope(authorization.Scope) {
		return recoveryApplyClaim{}, ErrRecoveryValidation
	}
	row, err := transaction.queries.GetV2029RecoveryIdempotencyForUpdate(
		ctx,
		recoveryIdempotencyParams(authorization),
	)
	if err == nil {
		return recoveryClaimFromRow(row, authorization)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return recoveryApplyClaim{}, err
	}
	return transaction.beginNewRecoveryApply(ctx, authorization)
}

func (transaction postgresUploadTransaction) beginNewRecoveryApply(
	ctx context.Context,
	authorization recoveryApplyAuthorization,
) (recoveryApplyClaim, error) {
	err := transaction.recoveryApproval.ConsumeRecoveryApprovalTx(
		ctx,
		transaction.tx,
		RecoveryApprovalConsumeRequest{
			ApprovalID: authorization.ApprovalID,
			Action:     recoveryApplyAction,
			ActorID:    authorization.ActorID,
			RequestID:  authorization.RequestID,
			Scope:      authorization.Scope,
			TargetID:   authorization.DryRunReportSHA256,
			TargetType: "upload_recovery_dry_run",
		},
		func(ctx context.Context, _ coredb.Tx) error {
			begin, beginErr := transaction.idempotency.BeginTx(ctx, transaction.tx, idempotency.Record{
				TenantID:    authorization.Scope.TenantID,
				Scope:       recoveryIdempotencyScope,
				Key:         authorization.IdempotencyKey,
				RequestHash: recoveryAuthorizationRequestHash(authorization),
				ActorType:   "platform_member",
				ActorID:     authorization.ActorID,
				RequestID:   authorization.RequestID,
				ExpiresAt:   time.Now().UTC().Add(24 * time.Hour),
			})
			if beginErr != nil || begin.Outcome != idempotency.BeginStarted {
				return ErrRecoveryIdempotency
			}
			checkpoint, checkpointErr := marshalRecoveryCheckpoint(authorization, nil)
			if checkpointErr != nil {
				return checkpointErr
			}
			_, checkpointErr = transaction.queries.CheckpointV2029RecoveryApply(
				ctx,
				recoveryCheckpointParams(authorization, checkpoint),
			)
			return checkpointErr
		},
	)
	if err != nil {
		return recoveryApplyClaim{}, ErrRecoveryApproval
	}
	return recoveryApplyClaim{
		Disposition:         recoveryApplyStarted,
		CompletedLogicalIDs: map[string]struct{}{},
	}, nil
}

func (transaction postgresUploadTransaction) ResealRecoveryObject(
	ctx context.Context,
	authorization recoveryApplyAuthorization,
	row recoveryRestoreRow,
	logicalID string,
	newEnvelope []byte,
) error {
	if err := validateRecoveryAuthorization(authorization, true); err != nil {
		return err
	}
	if !transaction.configuredRecoveryScope(authorization.Scope) ||
		!transaction.configuredRecoveryScope(row.Identity.Scope) {
		return ErrRecoveryReseal
	}
	expectedLogicalID, err := recoveryLogicalID(row.Identity)
	if err != nil || expectedLogicalID != logicalID {
		return ErrRecoveryReseal
	}
	if _, alreadyCompleted := authorization.CompletedLogicalIDs[logicalID]; alreadyCompleted {
		return ErrRecoveryIdempotency
	}
	switch {
	case row.Identity.Variant != "":
		if len(newEnvelope) < 64 || len(newEnvelope) > 4096 {
			return ErrRecoveryReseal
		}
		_, err = transaction.queries.ResealV2029RecoveryProductImageVariant(ctx, coredb.ResealV2029RecoveryProductImageVariantParams{
			TenantID:                    row.Identity.Scope.TenantID,
			StoreID:                     row.Identity.Scope.StoreID,
			OutletID:                    row.Identity.Scope.OutletID,
			UploadID:                    row.Identity.UploadID,
			VariantName:                 string(row.Identity.Variant),
			SHA256:                      row.SHA256,
			PublicReference:             row.PublicReference,
			OpaqueReference:             row.OpaqueReference,
			OldStorageReferenceEnvelope: row.OldStorageReferenceEnvelope,
			NewStorageReferenceEnvelope: newEnvelope,
		})
	default:
		if (row.Phase != storageReferencePending && row.Phase != storageReferenceFinalized) ||
			len(newEnvelope) < 64 || len(newEnvelope) > 4096 {
			return ErrRecoveryReseal
		}
		_, err = transaction.queries.ResealV2029RecoveryUploadObject(ctx, coredb.ResealV2029RecoveryUploadObjectParams{
			TenantID:                    row.Identity.Scope.TenantID,
			StoreID:                     row.Identity.Scope.StoreID,
			OutletID:                    row.Identity.Scope.OutletID,
			UploadID:                    row.Identity.UploadID,
			Kind:                        string(row.Identity.Kind),
			Phase:                       string(row.Phase),
			OldStorageReferenceEnvelope: row.OldStorageReferenceEnvelope,
			NewStorageReferenceEnvelope: newEnvelope,
		})
	}
	if err != nil {
		return err
	}
	if err := audit.RequiredWriteTx(ctx, transaction.audit, transaction.tx, recoveryResealAuditEntry(
		authorization,
		logicalID,
	)); err != nil {
		return err
	}
	checkpointAuthorization := authorization
	checkpointAuthorization.CompletedLogicalIDs = cloneRecoveryCompletedSet(authorization.CompletedLogicalIDs)
	checkpointAuthorization.CompletedLogicalIDs[logicalID] = struct{}{}
	checkpoint, err := marshalRecoveryCheckpoint(checkpointAuthorization, nil)
	if err != nil {
		return err
	}
	_, err = transaction.queries.CheckpointV2029RecoveryApply(
		ctx,
		recoveryCheckpointParams(authorization, checkpoint),
	)
	return err
}

func (transaction postgresUploadTransaction) CompleteRecoveryApply(
	ctx context.Context,
	authorization recoveryApplyAuthorization,
	report RecoveryReport,
) error {
	if err := validateRecoveryAuthorization(authorization, true); err != nil ||
		!transaction.configuredRecoveryScope(authorization.Scope) ||
		report != recoveryApplyReport(authorization.InputBindingSHA256) {
		return ErrRecoveryIdempotency
	}
	checkpoint, err := marshalRecoveryCheckpoint(authorization, &report)
	if err != nil {
		return err
	}
	_, err = transaction.queries.CompleteV2029RecoveryApply(ctx, coredb.CompleteV2029RecoveryApplyParams{
		TenantID:    authorization.Scope.TenantID,
		Scope:       recoveryIdempotencyScope,
		Key:         authorization.IdempotencyKey,
		RequestHash: recoveryAuthorizationRequestHash(authorization),
		Checkpoint:  checkpoint,
	})
	return err
}

func recoveryClaimFromRow(
	row coredb.V2029RecoveryIdempotency,
	authorization recoveryApplyAuthorization,
) (recoveryApplyClaim, error) {
	if row.RequestHash != recoveryAuthorizationRequestHash(authorization) {
		return recoveryApplyClaim{}, ErrRecoveryIdempotency
	}
	checkpoint, err := parseRecoveryCheckpoint(row.Checkpoint)
	if err != nil || checkpoint.DryRunReportSHA256 != authorization.DryRunReportSHA256 ||
		checkpoint.AuthorizationBindingSHA256 != recoveryAuthorizationBindingSHA256(authorization) ||
		checkpoint.InputBindingSHA256 != authorization.InputBindingSHA256 {
		return recoveryApplyClaim{}, ErrRecoveryIdempotency
	}
	completed := make(map[string]struct{}, len(checkpoint.CompletedLogicalIDs))
	for _, logicalID := range checkpoint.CompletedLogicalIDs {
		completed[logicalID] = struct{}{}
	}
	switch row.State {
	case idempotency.StateInProgress:
		if checkpoint.Report != nil {
			return recoveryApplyClaim{}, ErrRecoveryIdempotency
		}
		return recoveryApplyClaim{
			Disposition: recoveryApplyResume, CompletedLogicalIDs: completed,
		}, nil
	case idempotency.StateCompleted:
		if checkpoint.Report == nil || *checkpoint.Report != recoveryApplyReport(authorization.InputBindingSHA256) {
			return recoveryApplyClaim{}, ErrRecoveryIdempotency
		}
		return recoveryApplyClaim{
			Disposition: recoveryApplyReplay, CompletedLogicalIDs: completed,
			StoredReport: checkpoint.Report,
		}, nil
	default:
		return recoveryApplyClaim{}, ErrRecoveryIdempotency
	}
}

func validateRecoveryAuthorization(authorization recoveryApplyAuthorization, requireInputBinding bool) error {
	if !authorization.Scope.CanonicalUUIDs() || authorization.Action != recoveryApplyAction ||
		!canonicalRecoveryUUID(authorization.ActorID) ||
		!canonicalRecoveryUUID(authorization.RequestID) ||
		!canonicalRecoveryUUID(authorization.ApprovalID) ||
		idempotency.ValidateKey(authorization.IdempotencyKey) != nil ||
		!validLowercaseSHA256(authorization.DryRunReportSHA256) ||
		(requireInputBinding && !validLowercaseSHA256(authorization.InputBindingSHA256)) {
		return ErrRecoveryIdempotency
	}
	for logicalID := range authorization.CompletedLogicalIDs {
		if !validLowercaseSHA256(logicalID) {
			return ErrRecoveryIdempotency
		}
	}
	return nil
}

func recoveryAuthorizationRequestHash(authorization recoveryApplyAuthorization) string {
	digest := sha256.New()
	_, _ = digest.Write([]byte(recoveryRequestHashDomain))
	_ = writeRecoveryBindingField(digest, recoveryAuthorizationBindingSHA256(authorization))
	_ = writeRecoveryBindingField(digest, authorization.InputBindingSHA256)
	return "sha256:" + hex.EncodeToString(digest.Sum(nil))
}

func recoveryAuthorizationBindingSHA256(authorization recoveryApplyAuthorization) string {
	digest := sha256.New()
	_, _ = digest.Write([]byte(recoveryAuthorizationDomain))
	for _, field := range []string{
		authorization.Action,
		authorization.Scope.TenantID,
		authorization.Scope.StoreID,
		authorization.Scope.OutletID,
		authorization.ActorID,
		authorization.RequestID,
		authorization.ApprovalID,
		authorization.DryRunReportSHA256,
	} {
		_ = writeRecoveryBindingField(digest, field)
	}
	return hex.EncodeToString(digest.Sum(nil))
}

func recoveryIdempotencyParams(
	authorization recoveryApplyAuthorization,
) coredb.GetV2029RecoveryIdempotencyForUpdateParams {
	return coredb.GetV2029RecoveryIdempotencyForUpdateParams{
		TenantID: authorization.Scope.TenantID,
		Scope:    recoveryIdempotencyScope,
		Key:      authorization.IdempotencyKey,
	}
}

func recoveryCheckpointParams(
	authorization recoveryApplyAuthorization,
	checkpoint []byte,
) coredb.CheckpointV2029RecoveryApplyParams {
	return coredb.CheckpointV2029RecoveryApplyParams{
		TenantID:    authorization.Scope.TenantID,
		Scope:       recoveryIdempotencyScope,
		Key:         authorization.IdempotencyKey,
		RequestHash: recoveryAuthorizationRequestHash(authorization),
		Checkpoint:  checkpoint,
	}
}

func marshalRecoveryCheckpoint(
	authorization recoveryApplyAuthorization,
	report *RecoveryReport,
) ([]byte, error) {
	if err := validateRecoveryAuthorization(authorization, true); err != nil {
		return nil, err
	}
	completed := make([]string, 0, len(authorization.CompletedLogicalIDs))
	for logicalID := range authorization.CompletedLogicalIDs {
		completed = append(completed, logicalID)
	}
	sort.Strings(completed)
	if report != nil && *report != recoveryApplyReport(authorization.InputBindingSHA256) {
		return nil, ErrRecoveryIdempotency
	}
	encoded, err := json.Marshal(recoveryCheckpoint{
		Schema:                     recoveryCheckpointSchema,
		AuthorizationBindingSHA256: recoveryAuthorizationBindingSHA256(authorization),
		DryRunReportSHA256:         authorization.DryRunReportSHA256,
		InputBindingSHA256:         authorization.InputBindingSHA256,
		CompletedLogicalIDs:        completed,
		Report:                     report,
	})
	if err != nil || len(encoded) > recoveryCheckpointMaximumSize {
		return nil, ErrRecoveryIdempotency
	}
	return encoded, nil
}

func parseRecoveryCheckpoint(encoded []byte) (recoveryCheckpoint, error) {
	if len(encoded) == 0 || len(encoded) > recoveryCheckpointMaximumSize {
		return recoveryCheckpoint{}, ErrRecoveryIdempotency
	}
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.DisallowUnknownFields()
	var checkpoint recoveryCheckpoint
	if err := decoder.Decode(&checkpoint); err != nil {
		return recoveryCheckpoint{}, ErrRecoveryIdempotency
	}
	if err := ensureRecoveryJSONEOF(decoder); err != nil ||
		checkpoint.Schema != recoveryCheckpointSchema ||
		!validLowercaseSHA256(checkpoint.AuthorizationBindingSHA256) ||
		!validLowercaseSHA256(checkpoint.DryRunReportSHA256) ||
		!validLowercaseSHA256(checkpoint.InputBindingSHA256) {
		return recoveryCheckpoint{}, ErrRecoveryIdempotency
	}
	for index, logicalID := range checkpoint.CompletedLogicalIDs {
		if !validLowercaseSHA256(logicalID) ||
			(index > 0 && checkpoint.CompletedLogicalIDs[index-1] >= logicalID) {
			return recoveryCheckpoint{}, ErrRecoveryIdempotency
		}
	}
	if checkpoint.Report != nil &&
		*checkpoint.Report != recoveryApplyReport(checkpoint.InputBindingSHA256) {
		return recoveryCheckpoint{}, ErrRecoveryIdempotency
	}
	return checkpoint, nil
}

func ensureRecoveryJSONEOF(decoder *json.Decoder) error {
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return ErrRecoveryIdempotency
	}
	return nil
}

func cloneRecoveryCompletedSet(source map[string]struct{}) map[string]struct{} {
	cloned := make(map[string]struct{}, len(source)+1)
	for logicalID := range source {
		cloned[logicalID] = struct{}{}
	}
	return cloned
}

func (transaction postgresUploadTransaction) configuredRecoveryScope(scope Scope) bool {
	return transaction.recoveryScope.CanonicalUUIDs() &&
		scope.CanonicalUUIDs() &&
		transaction.recoveryScope.Matches(scope)
}

func recoveryResealAuditEntry(
	authorization recoveryApplyAuthorization,
	logicalID string,
) audit.Entry {
	return audit.Entry{
		TenantID:          authorization.Scope.TenantID,
		RequestID:         authorization.RequestID,
		ActorType:         "platform_member",
		ActorID:           authorization.ActorID,
		Capability:        "upload.backup",
		Action:            "upload.recovery.object_resealed",
		TargetType:        "upload_recovery_object",
		TargetID:          logicalID,
		Decision:          "allow",
		Reason:            "recovery_apply",
		IdempotencyScope:  recoveryIdempotencyScope,
		IdempotencyKey:    audit.SafeIdempotencyReference(authorization.IdempotencyKey),
		SafeDiff:          map[string]any{"result": "resealed"},
		RetentionClass:    audit.RetentionClassSecurity,
		CreatedAt:         time.Now().UTC(),
		HighRiskAbortable: true,
	}
}

var (
	_ recoveryStore             = (*PostgresUploadStore)(nil)
	_ recoveryTransaction       = postgresUploadTransaction{}
	_ recoveryExportTransaction = postgresUploadTransaction{}
)
