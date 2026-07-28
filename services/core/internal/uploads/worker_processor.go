package uploads

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/safecast"
)

const (
	defaultUploadWorkLeaseDuration = 2 * time.Minute
	defaultUploadWorkerRetryDelay  = 5 * time.Second
	defaultUploadPolicyRecheck     = 30 * time.Second
)

type UploadWorkerProcessorConfig struct {
	Storage        UploadStorage
	Scanner        UploadScanner
	Now            func() time.Time
	LeaseDuration  time.Duration
	RetryDelay     time.Duration
	PolicyRecheck  time.Duration
	Telemetry      UploadWorkerTelemetry
	GuardTelemetry UploadGuardTelemetry
	AuditWriter    uploadWorkerAuditWriter
}

type uploadWorkerAuditWriter interface {
	audit.Writer
	audit.TxWriter
}

// UploadWorkerProcessor owns file-provider handling and fenced state changes.
// Scheduling and tenant derivation remain in jobs; this processor only accepts
// the transaction that jobs.RunWorkerUnit opened for the authoritative tenant.
type UploadWorkerProcessor struct {
	storage        UploadStorage
	scanner        UploadScanner
	now            func() time.Time
	leaseDuration  time.Duration
	retryDelay     time.Duration
	policyRecheck  time.Duration
	telemetry      UploadWorkerTelemetry
	guardTelemetry UploadGuardTelemetry
	auditWriter    uploadWorkerAuditWriter
}

func NewUploadWorkerProcessor(config UploadWorkerProcessorConfig) (*UploadWorkerProcessor, error) {
	if config.Storage == nil || config.Scanner == nil || config.AuditWriter == nil {
		return nil, ErrUploadConfiguration
	}
	if config.Now == nil {
		config.Now = time.Now
	}
	if config.LeaseDuration == 0 {
		config.LeaseDuration = defaultUploadWorkLeaseDuration
	}
	if config.RetryDelay == 0 {
		config.RetryDelay = defaultUploadWorkerRetryDelay
	}
	if config.PolicyRecheck == 0 {
		config.PolicyRecheck = defaultUploadPolicyRecheck
	}
	if config.LeaseDuration != defaultUploadWorkLeaseDuration ||
		config.RetryDelay != defaultUploadWorkerRetryDelay ||
		config.PolicyRecheck < 5*time.Second || config.PolicyRecheck > 5*time.Minute {
		return nil, ErrUploadConfiguration
	}
	return &UploadWorkerProcessor{
		storage: config.Storage, scanner: config.Scanner, now: config.Now,
		leaseDuration: config.LeaseDuration, retryDelay: config.RetryDelay,
		policyRecheck:  config.PolicyRecheck,
		telemetry:      config.Telemetry,
		guardTelemetry: config.GuardTelemetry,
		auditWriter:    config.AuditWriter,
	}, nil
}

func (processor *UploadWorkerProcessor) ClaimUploadWork(
	ctx context.Context,
	tx coredb.Tx,
	candidate WorkCandidate,
	leaseOwner string,
	requestID string,
) (WorkCandidate, error) {
	if processor == nil || processor.storage == nil || processor.scanner == nil || tx == nil ||
		processor.auditWriter == nil || !candidate.Scope.Complete() || !exactNonEmpty(candidate.UploadID) ||
		!exactNonEmpty(leaseOwner) || !exactNonEmpty(requestID) {
		return WorkCandidate{}, ErrUploadConfiguration
	}
	now := processor.now().UTC()
	if now.IsZero() {
		return WorkCandidate{}, ErrUploadConfiguration
	}
	if err := requireUploadRuntimeAllowed(ctx, uploadMaintenanceTxGate{tx: tx}, candidate.Scope); err != nil {
		return WorkCandidate{}, err
	}
	queries := coredb.NewV2029Queries(tx)
	claimed, err := claimUploadWork(ctx, queries, candidate, leaseOwner, now, now.Add(processor.leaseDuration))
	if err != nil {
		return WorkCandidate{}, uploadStateError(err)
	}
	if err := audit.RequiredWriteTx(ctx, processor.auditWriter, tx, audit.Entry{
		TenantID: claimed.TenantID, RequestID: requestID, ActorType: "worker", ActorID: UploadWorkerActorID,
		Capability: UploadWorkerIdempotencyScope, Action: "upload.work.claimed",
		TargetType: "upload_object", TargetID: claimed.UploadID, Decision: "allow",
		Reason: "fenced_upload_work_claimed", SafeDiff: map[string]any{
			"kind": claimed.Kind, "state": claimed.State, "work_version": claimed.WorkVersion,
		}, RetentionClass: audit.RetentionClassSecurity, CreatedAt: now,
		OperationID: UploadWorkerIdempotencyScope, HighRiskAbortable: true,
	}); err != nil {
		return WorkCandidate{}, err
	}
	return workCandidateFromDB(claimed), nil
}

func (processor *UploadWorkerProcessor) ProcessClaimedUploadWork(
	ctx context.Context,
	tx coredb.Tx,
	claimed WorkCandidate,
	leaseOwner string,
	requestID string,
) error {
	if processor == nil || processor.storage == nil || processor.scanner == nil || tx == nil ||
		!claimed.Scope.Complete() || !exactNonEmpty(claimed.UploadID) || !exactNonEmpty(leaseOwner) || !exactNonEmpty(requestID) {
		return ErrUploadConfiguration
	}
	ctx = contextWithUploadTelemetryRequestID(ctx, requestID)
	now := processor.now().UTC()
	if err := requireUploadRuntimeAllowed(ctx, uploadMaintenanceTxGate{tx: tx}, claimed.Scope); err != nil {
		return err
	}
	queries := coredb.NewV2029Queries(tx)
	row, err := queries.GetV2029ClaimedUploadWork(ctx, coredb.GetV2029ClaimedUploadWorkParams{
		TenantID: claimed.Scope.TenantID, StoreID: claimed.Scope.StoreID, OutletID: claimed.Scope.OutletID,
		UploadID: claimed.UploadID, ExpectedWorkVersion: claimed.WorkVersion, LeaseOwner: leaseOwner, NowAt: now,
	})
	if err != nil {
		return uploadStateError(err)
	}
	record := uploadRecordFromDB(row)
	switch record.State {
	case StateScanning:
		return processor.processScan(ctx, queries, record, leaseOwner)
	case StateProcessing:
		return processor.processContent(ctx, tx, queries, record, leaseOwner, requestID)
	default:
		return ErrUploadStateConflict
	}
}

type uploadMaintenanceTxGate struct {
	tx coredb.Tx
}

func (gate uploadMaintenanceTxGate) MaintenanceSnapshot(
	ctx context.Context,
	scope Scope,
) UploadMaintenanceSnapshot {
	return LoadUploadMaintenanceSnapshot(ctx, gate.tx, scope)
}

func claimUploadWork(
	ctx context.Context,
	queries coredb.V2029QueryModule,
	candidate WorkCandidate,
	leaseOwner string,
	now time.Time,
	leaseExpiresAt time.Time,
) (coredb.V2029UploadObject, error) {
	base := func() (string, string, string, string, int64) {
		return candidate.Scope.TenantID, candidate.Scope.StoreID, candidate.Scope.OutletID,
			candidate.UploadID, candidate.WorkVersion
	}
	tenantID, storeID, outletID, uploadID, version := base()
	switch {
	case candidate.State == StateScanQueued && candidate.ScanState == ScanQueued:
		return queries.ClaimV2029ScanWork(ctx, coredb.ClaimV2029ScanWorkParams{
			LeaseOwner: leaseOwner, LeaseExpiresAt: leaseExpiresAt, NowAt: now,
			TenantID: tenantID, StoreID: storeID, OutletID: outletID, UploadID: uploadID,
			ExpectedWorkVersion: version,
		})
	case candidate.State == StateScanning && candidate.ScanState == ScanQueued:
		return queries.TakeOverV2029ExpiredScanWork(ctx, coredb.TakeOverV2029ExpiredScanWorkParams{
			LeaseOwner: leaseOwner, LeaseExpiresAt: leaseExpiresAt, NowAt: now,
			TenantID: tenantID, StoreID: storeID, OutletID: outletID, UploadID: uploadID,
			ExpectedWorkVersion: version,
		})
	case candidate.State == StateProcessing && candidate.ProcessingState == ProcessingQueued:
		return queries.ClaimV2029ProcessingWork(ctx, coredb.ClaimV2029ProcessingWorkParams{
			LeaseOwner: leaseOwner, LeaseExpiresAt: leaseExpiresAt, NowAt: now,
			TenantID: tenantID, StoreID: storeID, OutletID: outletID, UploadID: uploadID,
			ExpectedWorkVersion: version,
		})
	case candidate.State == StateProcessing && candidate.ProcessingState == ProcessingInProgress:
		return queries.TakeOverV2029ExpiredProcessingWork(ctx, coredb.TakeOverV2029ExpiredProcessingWorkParams{
			LeaseOwner: leaseOwner, LeaseExpiresAt: leaseExpiresAt, NowAt: now,
			TenantID: tenantID, StoreID: storeID, OutletID: outletID, UploadID: uploadID,
			ExpectedWorkVersion: version,
		})
	case candidate.State == StateProcessing && candidate.ProcessingState == ProcessingBlockedByPolicy && candidate.LeaseExpiresAt.IsZero():
		return queries.ClaimV2029BlockedImageWork(ctx, coredb.ClaimV2029BlockedImageWorkParams{
			LeaseOwner: leaseOwner, LeaseExpiresAt: leaseExpiresAt, NowAt: now,
			TenantID: tenantID, StoreID: storeID, OutletID: outletID, UploadID: uploadID,
			ExpectedWorkVersion: version,
		})
	case candidate.State == StateProcessing && candidate.ProcessingState == ProcessingBlockedByPolicy:
		return queries.TakeOverV2029ExpiredBlockedImageWork(ctx, coredb.TakeOverV2029ExpiredBlockedImageWorkParams{
			LeaseOwner: leaseOwner, LeaseExpiresAt: leaseExpiresAt, NowAt: now,
			TenantID: tenantID, StoreID: storeID, OutletID: outletID, UploadID: uploadID,
			ExpectedWorkVersion: version,
		})
	default:
		return coredb.V2029UploadObject{}, pgx.ErrNoRows
	}
}

func (processor *UploadWorkerProcessor) processScan(
	ctx context.Context,
	queries coredb.V2029QueryModule,
	record uploadRecord,
	leaseOwner string,
) error {
	reader, err := processor.openFinalized(ctx, record)
	if err != nil {
		return processor.requeueScan(ctx, queries, record, leaseOwner, "scanner_source_unavailable")
	}
	result, scanErr := processor.scanner.Scan(ctx, reader)
	closeErr := reader.Close()
	if scanErr != nil || closeErr != nil {
		return processor.requeueScan(ctx, queries, record, leaseOwner, scannerFailureCode(scanErr))
	}
	now := processor.now().UTC()
	params := workerFence(record, leaseOwner)
	switch result.Outcome {
	case ScannerClean:
		processor.recordSignal(ctx, record.Kind, UploadWorkerStageScan, UploadWorkerOutcomeClean, false)
		_, err = queries.MarkV2029UploadScanClean(ctx, coredb.MarkV2029UploadScanCleanParams{
			UpdatedAt: now, TenantID: params.tenantID, StoreID: params.storeID, OutletID: params.outletID,
			UploadID: params.uploadID, ExpectedWorkVersion: params.version, LeaseOwner: params.owner,
		})
	case ScannerInfected:
		processor.recordSignal(ctx, record.Kind, UploadWorkerStageScan, UploadWorkerOutcomeInfected, true)
		_, err = queries.MarkV2029UploadQuarantined(ctx, coredb.MarkV2029UploadQuarantinedParams{
			ScanState: string(ScanInfected), FailureCode: "scanner_infected", UpdatedAt: now,
			TenantID: params.tenantID, StoreID: params.storeID, OutletID: params.outletID,
			UploadID: params.uploadID, ExpectedWorkVersion: params.version, LeaseOwner: params.owner,
		})
	case ScannerLimitExceeded:
		processor.recordSignal(ctx, record.Kind, UploadWorkerStageScan, UploadWorkerOutcomeLimit, true)
		_, err = queries.FailV2029UploadScanValidation(ctx, coredb.FailV2029UploadScanValidationParams{
			FailureCode: "scanner_limit_exceeded", UpdatedAt: now,
			TenantID: params.tenantID, StoreID: params.storeID, OutletID: params.outletID,
			UploadID: params.uploadID, ExpectedWorkVersion: params.version, LeaseOwner: params.owner,
		})
	default:
		return processor.requeueScan(ctx, queries, record, leaseOwner, "scanner_result_invalid")
	}
	return uploadStateError(err)
}

func (processor *UploadWorkerProcessor) requeueScan(ctx context.Context, queries coredb.V2029QueryModule, record uploadRecord, leaseOwner string, code string) error {
	processor.recordSignal(ctx, record.Kind, UploadWorkerStageScan, UploadWorkerOutcomeRetry, true)
	now := processor.now().UTC()
	fence := workerFence(record, leaseOwner)
	_, err := queries.RequeueV2029ScannerTimeout(ctx, coredb.RequeueV2029ScannerTimeoutParams{
		NextAttemptAt: now.Add(processor.retryDelayForAttempt(record.AttemptCount)), FailureCode: canonicalFailureCode(code), UpdatedAt: now,
		TenantID: fence.tenantID, StoreID: fence.storeID, OutletID: fence.outletID, UploadID: fence.uploadID,
		ExpectedWorkVersion: fence.version, LeaseOwner: fence.owner,
	})
	return uploadStateError(err)
}

func scannerFailureCode(err error) string {
	switch {
	case errors.Is(err, ErrScannerDefinitionsStale):
		return "scanner_definitions_stale"
	case errors.Is(err, ErrScannerDefinitionsInvalid):
		return "scanner_definitions_invalid"
	default:
		return "scanner_unavailable"
	}
}

func (processor *UploadWorkerProcessor) processContent(ctx context.Context, tx coredb.Tx, queries coredb.V2029QueryModule, record uploadRecord, leaseOwner string, requestID string) error {
	if record.Kind == KindProductImage {
		guard := postgresUploadTransaction{queries: queries}.GuardSnapshot(ctx, record.Scope)
		if processor.guardTelemetry != nil {
			processor.guardTelemetry.RecordUploadGuardSnapshot(guard)
		}
		if !guard.PublicVariantsEnabled() {
			processor.recordSignal(ctx, record.Kind, UploadWorkerStagePolicy, UploadWorkerOutcomeBlocked, false)
			return processor.blockImage(ctx, queries, record, leaseOwner)
		}
		if record.ProcessingState == ProcessingBlockedByPolicy {
			now := processor.now().UTC()
			fence := workerFence(record, leaseOwner)
			resumed, err := queries.ResumeV2029BlockedImageProcessing(ctx, coredb.ResumeV2029BlockedImageProcessingParams{
				UpdatedAt: now, TenantID: fence.tenantID, StoreID: fence.storeID, OutletID: fence.outletID,
				UploadID: fence.uploadID, ExpectedWorkVersion: fence.version, LeaseOwner: fence.owner,
			})
			if err != nil {
				return uploadStateError(err)
			}
			record = uploadRecordFromDB(resumed)
		}
	}

	reader, err := processor.openFinalized(ctx, record)
	if err != nil {
		return processor.requeueProcessing(ctx, queries, record, leaseOwner, "processing_source_unavailable")
	}
	switch record.Kind {
	case KindStockSheet, KindFreshProduceSheet:
		result, inspectErr := InspectStockSheetSafety(reader, record.DetectedContentType, record.Kind)
		closeErr := reader.Close()
		if inspectErr != nil || closeErr != nil {
			return processor.requeueProcessing(ctx, queries, record, leaseOwner, "sheet_inspector_unavailable")
		}
		now := processor.now().UTC()
		if !result.Safe {
			processor.recordSignal(ctx, record.Kind, UploadWorkerStageSheet, UploadWorkerOutcomeFailed, false)
			return failUploadProcessing(ctx, queries, record, leaseOwner, now, string(result.Reason))
		}
		guards := postgresUploadTransaction{queries: queries}.GuardSnapshot(ctx, record.Scope)
		if processor.guardTelemetry != nil {
			processor.guardTelemetry.RecordUploadGuardSnapshot(guards)
		}
		decision := EvaluatePolicy(PolicyInput{
			Action: PolicyProcessingToReady,
			Kind:   record.Kind,
			Status: UploadStatus{
				State: record.State, ScanState: record.ScanState, ProcessingState: record.ProcessingState,
			},
			Guards: guards, ScopeMatched: true, CapabilityAuthorized: true, AuditAvailable: true,
		})
		if !decision.Allowed {
			if decision.ProblemCode != ProblemFeatureDisabled {
				return ErrUploadStateConflict
			}
			processor.recordSignal(ctx, record.Kind, UploadWorkerStageSheet, UploadWorkerOutcomeBlocked, false)
			return processor.deferSheetReadyForPolicy(ctx, queries, record, leaseOwner, decision.ReasonCode)
		}
		lockErr := queries.LockV2029UploadGuardScope(ctx, coredb.LockV2029UploadGuardScopeParams{
			TenantID: record.Scope.TenantID,
			StoreID:  record.Scope.StoreID,
			OutletID: record.Scope.OutletID,
		})
		guards = postgresUploadTransaction{queries: queries}.GuardSnapshot(ctx, record.Scope)
		if lockErr != nil {
			guards = ResolveGuardSnapshot(nil, lockErr)
		}
		if processor.guardTelemetry != nil {
			processor.guardTelemetry.RecordUploadGuardSnapshot(guards)
		}
		decision = EvaluatePolicy(PolicyInput{
			Action: PolicyProcessingToReady,
			Kind:   record.Kind,
			Status: UploadStatus{
				State: record.State, ScanState: record.ScanState, ProcessingState: record.ProcessingState,
			},
			Guards: guards, ScopeMatched: true, CapabilityAuthorized: true, AuditAvailable: true,
		})
		if !decision.Allowed {
			if decision.ProblemCode != ProblemFeatureDisabled {
				return ErrUploadStateConflict
			}
			processor.recordSignal(ctx, record.Kind, UploadWorkerStageSheet, UploadWorkerOutcomeBlocked, false)
			return processor.deferSheetReadyForPolicy(ctx, queries, record, leaseOwner, decision.ReasonCode)
		}
		processor.recordSignal(ctx, record.Kind, UploadWorkerStageSheet, UploadWorkerOutcomeReady, false)
		return completeUploadProcessing(ctx, queries, record, leaseOwner, now)
	case KindProductImage:
		result, normalizeErr := NormalizeProductImage(reader, record.DetectedContentType)
		closeErr := reader.Close()
		if normalizeErr != nil {
			processor.recordSignal(ctx, record.Kind, UploadWorkerStageImage, UploadWorkerOutcomeFailed, false)
			return failUploadProcessing(ctx, queries, record, leaseOwner, processor.now().UTC(), "image_validation_failed")
		}
		if closeErr != nil {
			return processor.requeueProcessing(ctx, queries, record, leaseOwner, "image_source_unavailable")
		}
		return processor.persistImageVariants(ctx, tx, queries, record, leaseOwner, requestID, result)
	default:
		_ = reader.Close()
		return failUploadProcessing(ctx, queries, record, leaseOwner, processor.now().UTC(), "unsupported_upload_kind")
	}
}

func (processor *UploadWorkerProcessor) blockImage(ctx context.Context, queries coredb.V2029QueryModule, record uploadRecord, leaseOwner string) error {
	now := processor.now().UTC()
	fence := workerFence(record, leaseOwner)
	if record.ProcessingState == ProcessingBlockedByPolicy {
		_, err := queries.ReleaseV2029BlockedImageWork(ctx, coredb.ReleaseV2029BlockedImageWorkParams{
			NextAttemptAt: now.Add(processor.policyRecheck), UpdatedAt: now,
			TenantID: fence.tenantID, StoreID: fence.storeID, OutletID: fence.outletID, UploadID: fence.uploadID,
			ExpectedWorkVersion: fence.version, LeaseOwner: fence.owner,
		})
		return uploadStateError(err)
	}
	_, err := queries.MarkV2029UploadProcessingBlocked(ctx, coredb.MarkV2029UploadProcessingBlockedParams{
		NextAttemptAt: now.Add(processor.policyRecheck), FailureCode: "public_variants_disabled", UpdatedAt: now,
		TenantID: fence.tenantID, StoreID: fence.storeID, OutletID: fence.outletID, UploadID: fence.uploadID,
		ExpectedWorkVersion: fence.version, LeaseOwner: fence.owner,
	})
	return uploadStateError(err)
}

func (processor *UploadWorkerProcessor) requeueProcessing(ctx context.Context, queries coredb.V2029QueryModule, record uploadRecord, leaseOwner string, code string) error {
	stage := UploadWorkerStageSheet
	if record.Kind == KindProductImage {
		stage = UploadWorkerStageImage
	}
	processor.recordSignal(ctx, record.Kind, stage, UploadWorkerOutcomeRetry, true)
	now := processor.now().UTC()
	fence := workerFence(record, leaseOwner)
	_, err := queries.RequeueV2029ProcessingFailure(ctx, coredb.RequeueV2029ProcessingFailureParams{
		NextAttemptAt: now.Add(processor.retryDelayForAttempt(record.AttemptCount)), FailureCode: canonicalFailureCode(code), UpdatedAt: now,
		TenantID: fence.tenantID, StoreID: fence.storeID, OutletID: fence.outletID, UploadID: fence.uploadID,
		ExpectedWorkVersion: fence.version, LeaseOwner: fence.owner,
	})
	return uploadStateError(err)
}

func (processor *UploadWorkerProcessor) deferSheetReadyForPolicy(
	ctx context.Context,
	queries coredb.V2029QueryModule,
	record uploadRecord,
	leaseOwner string,
	code string,
) error {
	now := processor.now().UTC()
	fence := workerFence(record, leaseOwner)
	_, err := queries.RequeueV2029ProcessingFailure(ctx, coredb.RequeueV2029ProcessingFailureParams{
		NextAttemptAt: now.Add(processor.policyRecheck), FailureCode: canonicalFailureCode(code), UpdatedAt: now,
		TenantID: fence.tenantID, StoreID: fence.storeID, OutletID: fence.outletID, UploadID: fence.uploadID,
		ExpectedWorkVersion: fence.version, LeaseOwner: fence.owner,
	})
	return uploadStateError(err)
}

func failUploadProcessing(ctx context.Context, queries coredb.V2029QueryModule, record uploadRecord, leaseOwner string, now time.Time, code string) error {
	fence := workerFence(record, leaseOwner)
	_, err := queries.FailV2029UploadProcessing(ctx, coredb.FailV2029UploadProcessingParams{
		FailureCode: canonicalFailureCode(code), UpdatedAt: now,
		TenantID: fence.tenantID, StoreID: fence.storeID, OutletID: fence.outletID, UploadID: fence.uploadID,
		ExpectedWorkVersion: fence.version, LeaseOwner: fence.owner,
	})
	return uploadStateError(err)
}

func completeUploadProcessing(ctx context.Context, queries coredb.V2029QueryModule, record uploadRecord, leaseOwner string, now time.Time) error {
	fence := workerFence(record, leaseOwner)
	_, err := queries.CompleteV2029UploadProcessing(ctx, coredb.CompleteV2029UploadProcessingParams{
		ReadyAt: now, TenantID: fence.tenantID, StoreID: fence.storeID, OutletID: fence.outletID,
		UploadID: fence.uploadID, ExpectedWorkVersion: fence.version, LeaseOwner: fence.owner,
	})
	return uploadStateError(err)
}

func (processor *UploadWorkerProcessor) persistImageVariants(ctx context.Context, tx coredb.Tx, queries coredb.V2029QueryModule, record uploadRecord, leaseOwner string, requestID string, result ProcessedImageResult) error {
	if len(result.Variants) != len(ImageVariantSpecs()) {
		return failUploadProcessing(ctx, queries, record, leaseOwner, processor.now().UTC(), "image_variant_set_invalid")
	}
	variantIDs := make([]string, 0, len(result.Variants))
	variantNames := make([]string, 0, len(result.Variants))
	hashes := make([][]byte, 0, len(result.Variants))
	widths := make([]int32, 0, len(result.Variants))
	heights := make([]int32, 0, len(result.Variants))
	writes := make([]processedVariantWriteResult, 0, len(result.Variants))
	reused := 0
	context := storageReferenceContext{Scope: record.Scope, UploadID: record.UploadID, Kind: record.Kind, Phase: storageReferenceFinalized}
	parentID, err := uuid.Parse(record.UploadID)
	if err != nil {
		return ErrUploadConfiguration
	}
	for _, variant := range result.Variants {
		write, err := processor.storage.PutProcessedVariant(ctx, context, processedVariantWrite{
			Name: variant.Name, ContentType: variant.ContentType, SizeBytes: int64(len(variant.Body)),
			SHA256: variant.SHA256, Body: bytes.NewReader(variant.Body),
		})
		if err != nil {
			retainedCount := len(writes)
			if write.possiblyRetained() {
				retainedCount++
			}
			retentionErr := processor.auditRetainedVariants(ctx, record, requestID, retainedCount)
			return errors.Join(processor.requeueProcessing(ctx, queries, record, leaseOwner, "variant_provider_unavailable"), retentionErr)
		}
		writes = append(writes, write)
		if !write.Created {
			reused++
		}
		digest, err := hex.DecodeString(variant.SHA256)
		if err != nil || len(digest) != 32 {
			return errors.Join(ErrUploadConfiguration, processor.auditRetainedVariants(ctx, record, requestID, len(writes)))
		}
		width, widthErr := safecast.FromInt[int32](variant.WidthPixels)
		height, heightErr := safecast.FromInt[int32](variant.HeightPixels)
		if widthErr != nil || heightErr != nil {
			return errors.Join(ErrUploadConfiguration, processor.auditRetainedVariants(ctx, record, requestID, len(writes)))
		}
		variantIDs = append(variantIDs, uuid.NewSHA1(parentID, []byte(variant.Name)).String())
		variantNames = append(variantNames, string(variant.Name))
		hashes = append(hashes, digest)
		widths = append(widths, width)
		heights = append(heights, height)
	}
	references, opaqueReferences, storageReferenceEnvelopes, err := processedVariantAuthorityColumns(writes)
	if err != nil {
		return errors.Join(err, processor.auditRetainedVariants(ctx, record, requestID, len(writes)))
	}
	now := processor.now().UTC()
	fence := workerFence(record, leaseOwner)
	rows, err := queries.InsertV2029ProductImageVariantSet(ctx, coredb.InsertV2029ProductImageVariantSetParams{
		CreatedAt: now, TenantID: fence.tenantID, StoreID: fence.storeID, OutletID: fence.outletID,
		UploadID: fence.uploadID, ExpectedWorkVersion: fence.version, LeaseOwner: fence.owner,
		VariantIDs: variantIDs, VariantNames: variantNames, ContentSHA256s: hashes,
		WidthPixels: widths, HeightPixels: heights, PublicReferences: references,
		OpaqueReferences: opaqueReferences, StorageReferenceEnvelopes: storageReferenceEnvelopes,
	})
	if err != nil {
		return errors.Join(err, processor.auditRetainedVariants(ctx, record, requestID, len(writes)))
	}
	if len(rows) != len(result.Variants) {
		return errors.Join(fmt.Errorf("%w: image variant set fence", ErrUploadStateConflict), processor.auditRetainedVariants(ctx, record, requestID, len(writes)))
	}
	if reused > 0 {
		if err := processor.auditReconciledVariants(ctx, tx, record, requestID, reused); err != nil {
			return err
		}
	}
	processor.recordSignal(ctx, record.Kind, UploadWorkerStageImage, UploadWorkerOutcomeReady, false)
	if err := completeUploadProcessing(ctx, queries, record, leaseOwner, now); err != nil {
		return errors.Join(err, processor.auditRetainedVariants(ctx, record, requestID, len(writes)))
	}
	return nil
}

func processedVariantAuthorityColumns(writes []processedVariantWriteResult) ([]string, []string, [][]byte, error) {
	if len(writes) == 0 {
		return nil, nil, nil, ErrUploadConfiguration
	}
	references := make([]string, 0, len(writes))
	opaqueReferences := make([]string, 0, len(writes))
	storageReferenceEnvelopes := make([][]byte, 0, len(writes))
	for _, write := range writes {
		if !validProcessedVariantPublicReference(write.PublicReference, write.OpaqueReference) ||
			len(write.StorageReferenceEnvelope) < 64 || len(write.StorageReferenceEnvelope) > 4096 {
			return nil, nil, nil, ErrUploadConfiguration
		}
		references = append(references, write.PublicReference)
		opaqueReferences = append(opaqueReferences, write.OpaqueReference)
		storageReferenceEnvelopes = append(storageReferenceEnvelopes, append([]byte(nil), write.StorageReferenceEnvelope...))
	}
	return references, opaqueReferences, storageReferenceEnvelopes, nil
}

func (processor *UploadWorkerProcessor) retryDelayForAttempt(attempt int32) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	delay := processor.retryDelay
	for current := int32(1); current < attempt && delay < 5*time.Minute; current++ {
		if delay > (5*time.Minute)/2 {
			return 5 * time.Minute
		}
		delay *= 2
	}
	if delay > 5*time.Minute {
		return 5 * time.Minute
	}
	return delay
}

func (processor *UploadWorkerProcessor) auditRetainedVariants(ctx context.Context, record uploadRecord, requestID string, count int) error {
	if count == 0 {
		return nil
	}
	now := processor.now().UTC()
	return audit.RequiredWrite(ctx, processor.auditWriter, audit.Entry{
		TenantID: record.Scope.TenantID, RequestID: requestID, ActorType: "worker", ActorID: UploadWorkerActorID,
		Capability: UploadWorkerIdempotencyScope, Action: "upload.variant_retry_retained",
		TargetType: "upload_object", TargetID: record.UploadID, Decision: "allow",
		Reason: "bounded_deterministic_variant_retention", SafeDiff: map[string]any{"retained_count": count},
		RetentionClass: audit.RetentionClassSecurity, CreatedAt: now,
		OperationID: UploadWorkerIdempotencyScope, HighRiskAbortable: true,
	})
}

func (processor *UploadWorkerProcessor) auditReconciledVariants(ctx context.Context, tx coredb.Tx, record uploadRecord, requestID string, count int) error {
	return audit.RequiredWriteTx(ctx, processor.auditWriter, tx, audit.Entry{
		TenantID: record.Scope.TenantID, RequestID: requestID, ActorType: "worker", ActorID: UploadWorkerActorID,
		Capability: UploadWorkerIdempotencyScope, Action: "upload.variant_retry_reconciled",
		TargetType: "upload_object", TargetID: record.UploadID, Decision: "allow",
		Reason: "deterministic_variant_retry_reused", SafeDiff: map[string]any{"reused_count": count},
		RetentionClass: audit.RetentionClassSecurity, CreatedAt: processor.now().UTC(),
		OperationID: UploadWorkerIdempotencyScope, HighRiskAbortable: true,
	})
}

func (processor *UploadWorkerProcessor) recordSignal(ctx context.Context, kind UploadKind, stage UploadWorkerStage, outcome UploadWorkerOutcome, alert bool) {
	if processor == nil || processor.telemetry == nil {
		return
	}
	signal := UploadWorkerSignal{Kind: kind, Stage: stage, Outcome: outcome, Alert: alert}
	if validUploadWorkerSignal(signal) {
		processor.telemetry.RecordUploadWorkerSignal(ctx, signal)
	}
}

func (processor *UploadWorkerProcessor) openFinalized(ctx context.Context, record uploadRecord) (interface {
	Read([]byte) (int, error)
	Close() error
}, error) {
	return processor.storage.OpenFinalized(ctx, storageReferenceContext{
		Scope: record.Scope, UploadID: record.UploadID, Kind: record.Kind, Phase: storageReferenceFinalized,
	}, record.StorageReferenceEnvelope, MaxBytesForKind(record.Kind))
}

type uploadWorkerFence struct {
	tenantID string
	storeID  string
	outletID string
	uploadID string
	version  int64
	owner    string
}

func workerFence(record uploadRecord, owner string) uploadWorkerFence {
	return uploadWorkerFence{
		tenantID: record.Scope.TenantID, storeID: record.Scope.StoreID, outletID: record.Scope.OutletID,
		uploadID: record.UploadID, version: record.WorkVersion, owner: owner,
	}
}
