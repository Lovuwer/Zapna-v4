package uploads

import (
	"context"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

// PostgresUploadStore composes the generated V2-029 queries with the existing
// tenant transaction, audit, and idempotency foundations. It owns no SQL.
type PostgresUploadStore struct {
	beginner         coredb.Beginner
	idempotency      *idempotency.PostgresStore
	audit            audit.TxWriter
	recoveryKeyring  *StorageReferenceKeyring
	recoveryApproval RecoveryApprovalAuthority
}

func NewPostgresUploadStore(beginner coredb.Beginner) *PostgresUploadStore {
	return &PostgresUploadStore{
		beginner:    beginner,
		idempotency: idempotency.NewPostgresStore(beginner),
		audit:       audit.NewPostgresWriter(beginner),
	}
}

func (store *PostgresUploadStore) WithTenant(
	ctx context.Context,
	request UploadRequestContext,
	fn func(context.Context, uploadTransaction) error,
) error {
	if fn == nil {
		return ErrUploadConfiguration
	}
	return store.withTenant(ctx, request, func(ctx context.Context, transaction postgresUploadTransaction) error {
		if err := requireUploadRuntimeAllowed(ctx, transaction, request.Scope); err != nil {
			return err
		}
		return fn(ctx, transaction)
	})
}

func (store *PostgresUploadStore) WithFinalizeTenant(
	ctx context.Context,
	request UploadRequestContext,
	fn func(context.Context, uploadFinalizationTransaction) error,
) error {
	if fn == nil {
		return ErrUploadConfiguration
	}
	return store.withTenant(ctx, request, func(ctx context.Context, transaction postgresUploadTransaction) error {
		if err := requireUploadRuntimeAllowed(ctx, transaction, request.Scope); err != nil {
			return err
		}
		return fn(ctx, transaction)
	})
}

func (store *PostgresUploadStore) WithAccessTenant(
	ctx context.Context,
	request UploadRequestContext,
	fn func(context.Context, uploadAccessTransaction) error,
) error {
	if fn == nil {
		return ErrUploadConfiguration
	}
	return store.withTenant(ctx, request, func(ctx context.Context, transaction postgresUploadTransaction) error {
		if err := requireUploadRuntimeAllowed(ctx, transaction, request.Scope); err != nil {
			return err
		}
		return fn(ctx, transaction)
	})
}

func (store *PostgresUploadStore) WithReadinessTenant(
	ctx context.Context,
	request UploadRequestContext,
	fn func(context.Context, uploadReadinessTransaction) error,
) error {
	if fn == nil {
		return ErrUploadConfiguration
	}
	return store.withTenant(ctx, request, func(ctx context.Context, transaction postgresUploadTransaction) error {
		if err := requireUploadRuntimeAllowed(ctx, transaction, request.Scope); err != nil {
			return err
		}
		return fn(ctx, transaction)
	})
}

func (store *PostgresUploadStore) WithReadyStockSheetSourceTenant(
	ctx context.Context,
	request UploadRequestContext,
	fn func(context.Context, readyStockSheetSourceTransaction) error,
) error {
	if fn == nil {
		return ErrUploadConfiguration
	}
	return store.withTenant(ctx, request, func(ctx context.Context, transaction postgresUploadTransaction) error {
		if err := requireUploadRuntimeAllowed(ctx, transaction, request.Scope); err != nil {
			return err
		}
		return fn(ctx, transaction)
	})
}

func (store *PostgresUploadStore) WithVariantOriginTenant(
	ctx context.Context,
	request UploadRequestContext,
	fn func(context.Context, variantOriginTransaction) error,
) error {
	if fn == nil {
		return ErrUploadConfiguration
	}
	return store.withTenant(ctx, request, func(ctx context.Context, transaction postgresUploadTransaction) error {
		if err := requireUploadRuntimeAllowed(ctx, transaction, request.Scope); err != nil {
			return err
		}
		return fn(ctx, transaction)
	})
}

func (store *PostgresUploadStore) WithInventoryTenant(
	ctx context.Context,
	request UploadRequestContext,
	fn func(context.Context, storageReferenceInventoryTransaction) error,
) error {
	if fn == nil {
		return ErrUploadConfiguration
	}
	return store.withTenant(ctx, request, func(ctx context.Context, transaction postgresUploadTransaction) error {
		return fn(ctx, transaction)
	})
}

func (store *PostgresUploadStore) withTenant(
	ctx context.Context,
	request UploadRequestContext,
	fn func(context.Context, postgresUploadTransaction) error,
) error {
	if store == nil || store.beginner == nil || store.idempotency == nil || store.audit == nil || fn == nil {
		return ErrUploadConfiguration
	}
	err := coredb.WithTenant(ctx, store.beginner, coredb.TenantContext{
		TenantID:  request.Scope.TenantID,
		RequestID: request.RequestID,
		ActorID:   request.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return fn(ctx, postgresUploadTransaction{
			tx:               tx,
			queries:          coredb.NewV2029Queries(tx),
			idempotency:      store.idempotency,
			audit:            store.audit,
			recoveryKeyring:  store.recoveryKeyring,
			recoveryApproval: store.recoveryApproval,
		})
	})
	if err != nil {
		return err
	}
	return idempotency.CommitStoredResponseCompletion(ctx)
}

type postgresUploadTransaction struct {
	tx               coredb.Tx
	queries          coredb.V2029QueryModule
	idempotency      *idempotency.PostgresStore
	audit            audit.TxWriter
	recoveryKeyring  *StorageReferenceKeyring
	recoveryApproval RecoveryApprovalAuthority
	recoveryScope    Scope
}

func (transaction postgresUploadTransaction) MaintenanceSnapshot(
	ctx context.Context,
	scope Scope,
) UploadMaintenanceSnapshot {
	return LoadUploadMaintenanceSnapshot(ctx, transaction.tx, scope)
}

func (transaction postgresUploadTransaction) GuardSnapshot(ctx context.Context, scope Scope) GuardSnapshot {
	rows, err := transaction.queries.ListV2029UploadGuardSnapshot(ctx, coredb.ListV2029UploadGuardSnapshotParams{
		TenantID: scope.TenantID,
		StoreID:  scope.StoreID,
		OutletID: scope.OutletID,
	})
	if err != nil {
		return ResolveGuardSnapshot(nil, err)
	}
	policies := make([]GuardPolicyRow, len(rows))
	for index, row := range rows {
		policies[index] = GuardPolicyRow{Key: GuardKey(row.GuardKey), Enabled: row.Enabled}
	}
	return ResolveGuardSnapshot(policies, nil)
}

func (transaction postgresUploadTransaction) BeginCreate(ctx context.Context, record idempotency.Record) (idempotency.BeginResult, error) {
	if transaction.idempotency == nil || transaction.tx == nil {
		return idempotency.BeginResult{}, ErrUploadConfiguration
	}
	begin, err := transaction.idempotency.BeginTx(ctx, transaction.tx, record)
	if err != nil || begin.Outcome != idempotency.BeginInProgress || begin.Record.State != idempotency.StateFailedRetry {
		return begin, err
	}
	restarted, err := transaction.idempotency.RestartFailedRetryableTx(
		ctx, transaction.tx, record.TenantID, record.Scope, record.Key, record.RequestHash,
	)
	if err != nil {
		return idempotency.BeginResult{}, err
	}
	if !restarted.Won {
		return idempotency.BeginResult{Outcome: idempotency.BeginInProgress, Record: restarted.Record}, nil
	}
	return idempotency.BeginResult{Outcome: idempotency.BeginStarted, Record: restarted.Record}, nil
}

func (transaction postgresUploadTransaction) CreateUpload(ctx context.Context, record uploadRecord) (uploadRecord, error) {
	row, err := transaction.queries.CreateV2029UploadObject(ctx, coredb.CreateV2029UploadObjectParams{
		TenantID:                 record.Scope.TenantID,
		StoreID:                  record.Scope.StoreID,
		OutletID:                 record.Scope.OutletID,
		UploadID:                 record.UploadID,
		Kind:                     string(record.Kind),
		OriginalFilename:         record.OriginalFilename,
		DeclaredContentType:      record.DeclaredContentType,
		StorageReferenceEnvelope: append([]byte(nil), record.StorageReferenceEnvelope...),
		UploadedByActorID:        record.UploadedByActorID,
		CreatedAt:                record.CreatedAt,
	})
	if err != nil {
		return uploadRecord{}, err
	}
	return uploadRecordFromDB(row), nil
}

func (transaction postgresUploadTransaction) GetUploadForTransfer(ctx context.Context, scope Scope, uploadID string) (uploadRecord, error) {
	return transaction.GetForFinalize(ctx, scope, uploadID)
}

func (transaction postgresUploadTransaction) GetForFinalize(ctx context.Context, scope Scope, uploadID string) (uploadRecord, error) {
	row, err := transaction.queries.GetV2029UploadForFinalize(ctx, coredb.GetV2029UploadForFinalizeParams{
		TenantID: scope.TenantID,
		StoreID:  scope.StoreID,
		OutletID: scope.OutletID,
		UploadID: uploadID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return uploadRecord{}, ErrUploadNotFound
	}
	if err != nil {
		return uploadRecord{}, err
	}
	return uploadRecordFromDB(row), nil
}

func (transaction postgresUploadTransaction) GetForCancel(ctx context.Context, scope Scope, uploadID string) (uploadRecord, error) {
	if err := requireUploadRuntimeAllowed(ctx, transaction, scope); err != nil {
		return uploadRecord{}, err
	}
	row, err := transaction.queries.GetV2029UploadForCancel(ctx, coredb.GetV2029UploadForCancelParams{
		TenantID: scope.TenantID,
		StoreID:  scope.StoreID,
		OutletID: scope.OutletID,
		UploadID: uploadID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return uploadRecord{}, ErrUploadNotFound
	}
	if err != nil {
		return uploadRecord{}, err
	}
	return uploadRecordFromDB(row), nil
}

func (transaction postgresUploadTransaction) GetSafeMetadata(ctx context.Context, scope Scope, uploadID string) (uploadRecord, error) {
	row, err := transaction.queries.GetV2029UploadSafeMetadata(ctx, coredb.GetV2029UploadSafeMetadataParams{
		TenantID: scope.TenantID,
		StoreID:  scope.StoreID,
		OutletID: scope.OutletID,
		UploadID: uploadID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return uploadRecord{}, ErrUploadNotFound
	}
	if err != nil {
		return uploadRecord{}, err
	}
	return uploadRecordFromSafeMetadata(row), nil
}

func (transaction postgresUploadTransaction) GetAuthorizationProjection(ctx context.Context, scope Scope, uploadID string) (UploadAuthorizationProjection, error) {
	row, err := transaction.queries.GetV2029UploadAuthorizationProjection(ctx, coredb.GetV2029UploadAuthorizationProjectionParams{
		TenantID: scope.TenantID,
		StoreID:  scope.StoreID,
		OutletID: scope.OutletID,
		UploadID: uploadID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return UploadAuthorizationProjection{}, ErrUploadNotFound
	}
	if err != nil {
		return UploadAuthorizationProjection{}, err
	}
	return UploadAuthorizationProjection{UploadedByActorID: row.UploadedByActorID, State: LifecycleState(row.State)}, nil
}

func (transaction postgresUploadTransaction) GetStockSheetReadiness(ctx context.Context, scope Scope, uploadID string) (uploadRecord, error) {
	row, err := transaction.queries.GetV2029CleanStockSheetReadiness(ctx, coredb.GetV2029CleanStockSheetReadinessParams{
		TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID, UploadID: uploadID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return uploadRecord{}, ErrUploadNotFound
	}
	if err != nil {
		return uploadRecord{}, err
	}
	return uploadRecordFromSafeMetadata(row), nil
}

func (transaction postgresUploadTransaction) GetReadyStockSheetSourceCandidate(ctx context.Context, scope Scope, uploadID string) (readyStockSheetSourceCandidate, error) {
	row, err := transaction.queries.GetV2029ReadyStockSheetSourceCandidate(ctx, coredb.GetV2029ReadyStockSheetSourceCandidateParams{
		TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID, UploadID: uploadID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return readyStockSheetSourceCandidate{}, ErrUploadNotFound
	}
	if err != nil {
		return readyStockSheetSourceCandidate{}, err
	}
	candidate := readyStockSheetSourceCandidate{
		cleanStockSheetEligibility: cleanStockSheetEligibility{
			Scope:    Scope{TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID},
			UploadID: row.UploadID, Kind: UploadKind(row.Kind), State: LifecycleState(row.State),
			ScanState: ScanState(row.ScanState), ProcessingState: ProcessingState(row.ProcessingState),
		},
		SealedStorageReference: append([]byte(nil), row.StorageReferenceEnvelope...),
	}
	if row.DetectedContentType.Valid {
		candidate.DetectedContentType = row.DetectedContentType.String
	}
	if row.FinalSizeBytes.Valid {
		candidate.FinalSizeBytes = row.FinalSizeBytes.Int64
	}
	if len(row.ContentSHA256) > 0 {
		candidate.ContentSHA256 = hex.EncodeToString(row.ContentSHA256)
	}
	if row.ReadyAt.Valid {
		candidate.ReadyAt = row.ReadyAt.Time.UTC()
	}
	return candidate, nil
}

func (transaction postgresUploadTransaction) GetProductImageReadiness(ctx context.Context, scope Scope, uploadID string) (uploadRecord, error) {
	row, err := transaction.queries.GetV2029CleanProductImageReadiness(ctx, coredb.GetV2029CleanProductImageReadinessParams{
		TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID, UploadID: uploadID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return uploadRecord{}, ErrUploadNotFound
	}
	if err != nil {
		return uploadRecord{}, err
	}
	return uploadRecordFromSafeMetadata(row), nil
}

func (transaction postgresUploadTransaction) ListProductImageVariants(ctx context.Context, scope Scope, uploadID string) ([]ImageReadinessVariant, error) {
	rows, err := transaction.queries.ListV2029ProductImageVariants(ctx, coredb.ListV2029ProductImageVariantsParams{
		TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID, UploadID: uploadID,
	})
	if err != nil {
		return nil, err
	}
	variants := make([]ImageReadinessVariant, len(rows))
	for index, row := range rows {
		variants[index] = ImageReadinessVariant{
			Name: VariantName(row.VariantName), Width: row.WidthPixels, Height: row.HeightPixels, SafePublicRef: row.PublicReference,
		}
	}
	return variants, nil
}

func (transaction postgresUploadTransaction) ListVariantOriginCandidates(ctx context.Context, scope Scope, opaqueReference string) ([]variantOriginCandidate, error) {
	rows, err := transaction.queries.ListV2029VariantOriginCandidates(ctx, coredb.ListV2029VariantOriginCandidatesParams{
		TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID, OpaqueReference: opaqueReference,
	})
	if err != nil {
		return nil, err
	}
	candidates := make([]variantOriginCandidate, 0, len(rows))
	for _, row := range rows {
		if !row.OpaqueReference.Valid {
			return nil, ErrVariantOriginDenied
		}
		candidates = append(candidates, variantOriginCandidate{
			Scope:    Scope{TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID},
			UploadID: row.ParentUploadID, Kind: UploadKind(row.ParentKind), State: LifecycleState(row.ParentState),
			ScanState: ScanState(row.ParentScanState), ProcessingState: ProcessingState(row.ParentProcessingState),
			VariantID: row.VariantID, VariantName: VariantName(row.VariantName), SHA256: hex.EncodeToString(row.ContentSHA256),
			PublicReference: row.PublicReference, OpaqueReference: row.OpaqueReference.String,
			SealedStorageReference: append([]byte(nil), row.StorageReferenceEnvelope...),
		})
	}
	return candidates, nil
}

func (transaction postgresUploadTransaction) MarkUploaded(ctx context.Context, expected uploadRecord, at time.Time) (uploadRecord, error) {
	row, err := transaction.queries.MarkV2029UploadUploaded(ctx, coredb.MarkV2029UploadUploadedParams{
		UploadedAt:          at,
		TenantID:            expected.Scope.TenantID,
		StoreID:             expected.Scope.StoreID,
		OutletID:            expected.Scope.OutletID,
		UploadID:            expected.UploadID,
		UploadedByActorID:   expected.UploadedByActorID,
		ExpectedWorkVersion: expected.WorkVersion,
	})
	if err != nil {
		return uploadRecord{}, uploadStateError(err)
	}
	return uploadRecordFromDB(row), nil
}

func (transaction postgresUploadTransaction) MarkFinalizePending(ctx context.Context, expected uploadRecord, detected DetectedUploadContent, sealed []byte, validationFailureCode string, at time.Time) (uploadRecord, error) {
	digest, err := hex.DecodeString(detected.SHA256)
	if err != nil || len(digest) != 32 {
		return uploadRecord{}, ErrUploadConfiguration
	}
	row, err := transaction.queries.MarkV2029UploadFinalizePending(ctx, coredb.MarkV2029UploadFinalizePendingParams{
		DetectedContentType:      detected.ContentType,
		FinalSizeBytes:           detected.SizeBytes,
		ContentSHA256:            digest,
		StorageReferenceEnvelope: append([]byte(nil), sealed...),
		FinalizedAt:              at,
		ValidationFailureCode:    optionalCanonicalFailureCode(validationFailureCode),
		TenantID:                 expected.Scope.TenantID,
		StoreID:                  expected.Scope.StoreID,
		OutletID:                 expected.Scope.OutletID,
		UploadID:                 expected.UploadID,
		ExpectedWorkVersion:      expected.WorkVersion,
	})
	if err != nil {
		return uploadRecord{}, uploadStateError(err)
	}
	return uploadRecordFromDB(row), nil
}

func (transaction postgresUploadTransaction) QueueForScan(ctx context.Context, expected uploadRecord, at time.Time) (uploadRecord, error) {
	row, err := transaction.queries.QueueV2029UploadForScan(ctx, coredb.QueueV2029UploadForScanParams{
		UpdatedAt:           at,
		TenantID:            expected.Scope.TenantID,
		StoreID:             expected.Scope.StoreID,
		OutletID:            expected.Scope.OutletID,
		UploadID:            expected.UploadID,
		ExpectedWorkVersion: expected.WorkVersion,
	})
	if err != nil {
		return uploadRecord{}, uploadStateError(err)
	}
	return uploadRecordFromDB(row), nil
}

func (transaction postgresUploadTransaction) FailValidation(ctx context.Context, expected uploadRecord, _ DetectedUploadContent, _ []byte, reason string, at time.Time) (uploadRecord, error) {
	row, err := transaction.queries.FailV2029UploadValidation(ctx, coredb.FailV2029UploadValidationParams{
		FailureCode:         canonicalFailureCode(reason),
		UpdatedAt:           at,
		TenantID:            expected.Scope.TenantID,
		StoreID:             expected.Scope.StoreID,
		OutletID:            expected.Scope.OutletID,
		UploadID:            expected.UploadID,
		ExpectedWorkVersion: expected.WorkVersion,
	})
	if err != nil {
		return uploadRecord{}, uploadStateError(err)
	}
	return uploadRecordFromDB(row), nil
}

func (transaction postgresUploadTransaction) Cancel(ctx context.Context, expected uploadRecord, actorID string, at time.Time) (uploadRecord, error) {
	row, err := transaction.queries.CancelV2029PendingUpload(ctx, coredb.CancelV2029PendingUploadParams{
		CancelledAt:         at,
		TenantID:            expected.Scope.TenantID,
		StoreID:             expected.Scope.StoreID,
		OutletID:            expected.Scope.OutletID,
		UploadID:            expected.UploadID,
		UploadedByActorID:   actorID,
		ExpectedWorkVersion: expected.WorkVersion,
	})
	if err != nil {
		return uploadRecord{}, uploadStateError(err)
	}
	return uploadRecordFromCancelled(row), nil
}

func (transaction postgresUploadTransaction) ListStorageReferenceCandidates(ctx context.Context, scope Scope, afterUploadID string, limit int32) ([]storageReferenceCandidate, error) {
	rows, err := transaction.queries.ListV2029LiveStorageReferenceInventory(ctx, coredb.ListV2029LiveStorageReferenceInventoryParams{
		TenantID:      scope.TenantID,
		StoreID:       scope.StoreID,
		OutletID:      scope.OutletID,
		AfterUploadID: afterUploadID,
		LimitCount:    limit,
	})
	if err != nil {
		return nil, err
	}
	candidates := make([]storageReferenceCandidate, len(rows))
	for index, row := range rows {
		candidates[index] = storageReferenceCandidate{
			Scope:          Scope{TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID},
			UploadID:       row.UploadID,
			Kind:           UploadKind(row.Kind),
			State:          LifecycleState(row.State),
			Phase:          storageReferencePhaseForFinalized(row.IsFinalized),
			SealedEnvelope: append([]byte(nil), row.StorageReferenceEnvelope...),
		}
	}
	return candidates, nil
}

func storageReferencePhaseForFinalized(finalized bool) storageReferencePhase {
	if finalized {
		return storageReferenceFinalized
	}
	return storageReferencePending
}

func (transaction postgresUploadTransaction) WriteAudit(ctx context.Context, entry audit.Entry) error {
	return audit.RequiredWriteTx(ctx, transaction.audit, transaction.tx, entry)
}

func (transaction postgresUploadTransaction) CompleteCreate(ctx context.Context, completion idempotency.ResourceCompletion, attemptID string) error {
	if transaction.idempotency == nil || transaction.tx == nil {
		return ErrUploadConfiguration
	}
	return transaction.idempotency.CompleteResourceTx(
		idempotency.ContextWithIdempotencyAttempt(ctx, attemptID),
		transaction.tx,
		completion,
	)
}

func (transaction postgresUploadTransaction) CompleteStoredResponse(ctx context.Context, completion idempotency.StoredResponseCompletion) error {
	if transaction.idempotency == nil || transaction.tx == nil {
		return ErrUploadConfiguration
	}
	return transaction.idempotency.CompleteStoredResponseTx(ctx, transaction.tx, completion)
}

func uploadRecordFromDB(row coredb.V2029UploadObject) uploadRecord {
	record := uploadRecord{
		Scope: Scope{
			TenantID: row.TenantID,
			StoreID:  row.StoreID,
			OutletID: row.OutletID,
		},
		UploadID:                 row.UploadID,
		Kind:                     UploadKind(row.Kind),
		State:                    LifecycleState(row.State),
		OriginalFilename:         row.OriginalFilename,
		DeclaredContentType:      row.DeclaredContentType,
		StorageReferenceEnvelope: append([]byte(nil), row.StorageReferenceEnvelope...),
		ScanState:                ScanState(row.ScanState),
		ProcessingState:          ProcessingState(row.ProcessingState),
		UploadedByActorID:        row.UploadedByActorID,
		WorkVersion:              row.WorkVersion,
		AttemptCount:             row.AttemptCount,
		CreatedAt:                row.CreatedAt,
		UpdatedAt:                row.UpdatedAt,
	}
	if row.DetectedContentType.Valid {
		record.DetectedContentType = row.DetectedContentType.String
	}
	if row.FinalSizeBytes.Valid {
		record.FinalSizeBytes = row.FinalSizeBytes.Int64
	}
	if len(row.ContentSHA256) > 0 {
		record.ContentSHA256 = hex.EncodeToString(row.ContentSHA256)
	}
	if row.FailureCode.Valid {
		record.FailureCode = row.FailureCode.String
	}
	if row.ReadyAt.Valid {
		record.ReadyAt = row.ReadyAt.Time.UTC()
	}
	return record
}

func optionalCanonicalFailureCode(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	return canonicalFailureCode(value)
}

func uploadRecordFromSafeMetadata(row coredb.V2029UploadSafeMetadata) uploadRecord {
	record := uploadRecord{
		Scope:               Scope{TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID},
		UploadID:            row.UploadID,
		Kind:                UploadKind(row.Kind),
		State:               LifecycleState(row.State),
		OriginalFilename:    row.OriginalFilename,
		DeclaredContentType: row.DeclaredContentType,
		ScanState:           ScanState(row.ScanState),
		ProcessingState:     ProcessingState(row.ProcessingState),
		UploadedByActorID:   row.UploadedByActorID,
		CreatedAt:           row.CreatedAt,
		UpdatedAt:           row.UpdatedAt,
	}
	if row.DetectedContentType.Valid {
		record.DetectedContentType = row.DetectedContentType.String
	}
	if row.FinalSizeBytes.Valid {
		record.FinalSizeBytes = row.FinalSizeBytes.Int64
	}
	if len(row.ContentSHA256) > 0 {
		record.ContentSHA256 = hex.EncodeToString(row.ContentSHA256)
	}
	if row.ReadyAt.Valid {
		record.ReadyAt = row.ReadyAt.Time.UTC()
	}
	return record
}

func uploadRecordFromCancelled(row coredb.V2029CancelledUploadMetadata) uploadRecord {
	return uploadRecordFromSafeMetadata(coredb.V2029UploadSafeMetadata{
		UploadID:            row.UploadID,
		TenantID:            row.TenantID,
		StoreID:             row.StoreID,
		OutletID:            row.OutletID,
		Kind:                row.Kind,
		State:               row.State,
		OriginalFilename:    row.OriginalFilename,
		DeclaredContentType: row.DeclaredContentType,
		DetectedContentType: row.DetectedContentType,
		FinalSizeBytes:      row.FinalSizeBytes,
		ContentSHA256:       append([]byte(nil), row.ContentSHA256...),
		ScanState:           row.ScanState,
		ProcessingState:     row.ProcessingState,
		UploadedByActorID:   row.UploadedByActorID,
		CreatedAt:           row.CreatedAt,
		UpdatedAt:           row.UpdatedAt,
	})
}

var _ UploadTransactions = (*PostgresUploadStore)(nil)
var _ UploadFinalizationStore = (*PostgresUploadStore)(nil)
var _ UploadAccessStore = (*PostgresUploadStore)(nil)
var _ UploadReadinessStore = (*PostgresUploadStore)(nil)
var _ VariantOriginStore = (*PostgresUploadStore)(nil)
var _ StorageReferenceInventoryStore = (*PostgresUploadStore)(nil)
var _ uploadTransaction = postgresUploadTransaction{}
var _ uploadFinalizationTransaction = postgresUploadTransaction{}
var _ uploadAccessTransaction = postgresUploadTransaction{}
var _ uploadReadinessTransaction = postgresUploadTransaction{}
var _ variantOriginTransaction = postgresUploadTransaction{}
var _ storageReferenceInventoryTransaction = postgresUploadTransaction{}

func uploadStateError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrUploadStateConflict
	}
	return err
}

func canonicalFailureCode(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	var builder strings.Builder
	lastUnderscore := false
	for _, character := range value {
		if (character >= 'a' && character <= 'z') || (character >= '0' && character <= '9') || character == '_' {
			builder.WriteRune(character)
			lastUnderscore = character == '_'
		} else if builder.Len() > 0 && !lastUnderscore {
			builder.WriteByte('_')
			lastUnderscore = true
		}
		if builder.Len() == 64 {
			break
		}
	}
	result := strings.Trim(builder.String(), "_")
	if result == "" {
		return "content_validation_failed"
	}
	return result
}
