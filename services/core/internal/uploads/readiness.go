package uploads

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/audit"
)

type UploadReadinessStore interface {
	WithReadinessTenant(context.Context, UploadRequestContext, func(context.Context, uploadReadinessTransaction) error) error
}

type uploadReadinessTransaction interface {
	GetSafeMetadata(context.Context, Scope, string) (uploadRecord, error)
	GetStockSheetReadiness(context.Context, Scope, string) (uploadRecord, error)
	GetProductImageReadiness(context.Context, Scope, string) (uploadRecord, error)
	ListProductImageVariants(context.Context, Scope, string) ([]ImageReadinessVariant, error)
	GuardSnapshot(context.Context, Scope) GuardSnapshot
	WriteAudit(context.Context, audit.Entry) error
}

type UploadReadinessService struct {
	store          UploadReadinessStore
	now            func() time.Time
	guardTelemetry UploadGuardTelemetry
}

type cleanStockSheetEligibility struct {
	Scope               Scope
	UploadID            string
	Kind                UploadKind
	State               LifecycleState
	ScanState           ScanState
	ProcessingState     ProcessingState
	DetectedContentType string
	FinalSizeBytes      int64
	ContentSHA256       string
	ReadyAt             time.Time
}

func cleanStockSheetEligibilityFromRecord(record uploadRecord) cleanStockSheetEligibility {
	return cleanStockSheetEligibility{
		Scope: record.Scope, UploadID: record.UploadID, Kind: record.Kind,
		State: record.State, ScanState: record.ScanState, ProcessingState: record.ProcessingState,
		DetectedContentType: record.DetectedContentType, FinalSizeBytes: record.FinalSizeBytes,
		ContentSHA256: record.ContentSHA256, ReadyAt: record.ReadyAt,
	}
}

func evaluateCleanStockSheetReadiness(candidate cleanStockSheetEligibility, scope Scope, uploadID string) (StockSheetReadiness, error) {
	if candidate.UploadID != uploadID || !scope.Matches(candidate.Scope) || candidate.Kind != KindStockSheet {
		return StockSheetReadiness{}, ErrUploadNotFound
	}
	if !candidate.Scope.Complete() || !knownLifecycleState(candidate.State) || !knownScanState(candidate.ScanState) ||
		!knownProcessingState(candidate.ProcessingState) {
		return StockSheetReadiness{}, ErrUploadDependency
	}
	readiness, ready := ShapeSafeReadiness(SafeMetadata{
		Scope: candidate.Scope, UploadID: candidate.UploadID, Kind: candidate.Kind,
		State: candidate.State, ScanState: candidate.ScanState, ProcessingState: candidate.ProcessingState,
		DetectedContentType: candidate.DetectedContentType, FinalSizeBytes: candidate.FinalSizeBytes,
		ContentSHA256: candidate.ContentSHA256, ReadyAt: candidate.ReadyAt,
	})
	if !ready.OK() {
		return StockSheetReadiness{}, ready.Issues[0]
	}
	if readiness.ReadyAt.IsZero() || readiness.ReadyAt.Location() != time.UTC ||
		!validLowercaseSHA256(readiness.ContentSHA256) || readiness.DetectedContentType == "" || readiness.FinalSizeBytes <= 0 {
		return StockSheetReadiness{}, ErrUploadDependency
	}
	return StockSheetReadiness{
		Scope: readiness.Scope, UploadID: readiness.UploadID, Kind: readiness.Kind,
		ContentSHA256: readiness.ContentSHA256, DetectedContentType: readiness.DetectedContentType,
		FinalSizeBytes: readiness.FinalSizeBytes, ReadyAt: readiness.ReadyAt, State: readiness.State,
	}, nil
}

type readinessAuditSubject struct {
	Scope    Scope
	UploadID string
	Kind     UploadKind
	State    LifecycleState
}

func readinessSubjectFromRecord(record uploadRecord) readinessAuditSubject {
	return readinessAuditSubject{Scope: record.Scope, UploadID: record.UploadID, Kind: record.Kind, State: record.State}
}

func readinessSubjectFromCleanStockSheet(candidate cleanStockSheetEligibility) readinessAuditSubject {
	return readinessAuditSubject{Scope: candidate.Scope, UploadID: candidate.UploadID, Kind: candidate.Kind, State: candidate.State}
}

func NewUploadReadinessService(store UploadReadinessStore, now func() time.Time, guardTelemetry ...UploadGuardTelemetry) *UploadReadinessService {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	service := &UploadReadinessService{store: store, now: now}
	if len(guardTelemetry) == 1 {
		service.guardTelemetry = guardTelemetry[0]
	}
	return service
}

func (service *UploadReadinessService) ReadyForParse(ctx context.Context, request UploadRequestContext, uploadID string) (StockSheetReadiness, error) {
	if err := service.validate(request, uploadID); err != nil {
		return StockSheetReadiness{}, err
	}
	var result StockSheetReadiness
	err := service.store.WithReadinessTenant(ctx, request, func(ctx context.Context, tx uploadReadinessTransaction) error {
		record, err := tx.GetStockSheetReadiness(ctx, request.Scope, uploadID)
		if err != nil {
			return classifyReadinessMiss(ctx, tx, request.Scope, uploadID, KindStockSheet, err)
		}
		candidate := cleanStockSheetEligibilityFromRecord(record)
		readiness, err := evaluateCleanStockSheetReadiness(candidate, request.Scope, uploadID)
		if err != nil {
			return err
		}
		result = readiness
		return tx.WriteAudit(ctx, readinessAudit(request, readinessSubjectFromCleanStockSheet(candidate), "upload.ready_for_parse.read", "getUploadReadyForParse", service.now().UTC(), nil))
	})
	if err != nil {
		return StockSheetReadiness{}, mapReadinessError(err)
	}
	return result, nil
}

func (service *UploadReadinessService) ReadyImage(ctx context.Context, request UploadRequestContext, uploadID string) (ProductImageReadiness, error) {
	if err := service.validate(request, uploadID); err != nil {
		return ProductImageReadiness{}, err
	}
	var result ProductImageReadiness
	err := service.store.WithReadinessTenant(ctx, request, func(ctx context.Context, tx uploadReadinessTransaction) error {
		record, err := tx.GetProductImageReadiness(ctx, request.Scope, uploadID)
		if err != nil {
			return classifyReadinessMiss(ctx, tx, request.Scope, uploadID, KindProductImage, err)
		}
		readiness, err := safeReadinessFromRecord(record, KindProductImage)
		if err != nil {
			return err
		}
		guard := tx.GuardSnapshot(ctx, request.Scope)
		if service.guardTelemetry != nil {
			service.guardTelemetry.RecordUploadGuardSnapshot(guard)
		}
		if !guard.Healthy() {
			return ErrUploadDependency
		}
		if !guard.PublicVariantsEnabled() {
			return ProblemFeatureDisabled
		}
		variants, err := tx.ListProductImageVariants(ctx, request.Scope, uploadID)
		if err != nil {
			return err
		}
		variants, err = canonicalImageReadinessVariants(variants)
		if err != nil {
			return err
		}
		result = ProductImageReadiness{
			Scope: readiness.Scope, UploadID: readiness.UploadID, ContentSHA256: readiness.ContentSHA256,
			ReadyAt: readiness.ReadyAt, Variants: variants,
		}
		return tx.WriteAudit(ctx, readinessAudit(request, readinessSubjectFromRecord(record), "upload.ready_image.read", "getUploadReadyImage", service.now().UTC(), map[string]any{"variant_count": len(variants)}))
	})
	if err != nil {
		return ProductImageReadiness{}, mapReadinessError(err)
	}
	return result, nil
}

func (service *UploadReadinessService) validate(request UploadRequestContext, uploadID string) error {
	if service == nil || service.store == nil || service.now == nil {
		return ErrUploadConfiguration
	}
	return validateUploadRequestContext(request, uploadID)
}

func safeReadinessFromRecord(record uploadRecord, expectedKind UploadKind) (SafeReadiness, error) {
	if record.Kind != expectedKind {
		return SafeReadiness{}, ErrUploadNotFound
	}
	metadata, shaped := safeMetadataFromRecord(record)
	if !shaped.OK() {
		return SafeReadiness{}, ErrUploadDependency
	}
	readiness, ready := ShapeSafeReadiness(metadata)
	if !ready.OK() {
		return SafeReadiness{}, ready.Issues[0]
	}
	if readiness.ReadyAt.IsZero() || readiness.ReadyAt.Location() != time.UTC ||
		readiness.ContentSHA256 == "" || readiness.DetectedContentType == "" || readiness.FinalSizeBytes <= 0 {
		return SafeReadiness{}, ErrUploadDependency
	}
	return readiness, nil
}

func classifyReadinessMiss(ctx context.Context, tx uploadReadinessTransaction, scope Scope, uploadID string, expectedKind UploadKind, queryErr error) error {
	if !errors.Is(queryErr, pgx.ErrNoRows) && !errors.Is(queryErr, ErrUploadNotFound) {
		return queryErr
	}
	record, err := tx.GetSafeMetadata(ctx, scope, uploadID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, ErrUploadNotFound) {
			return ErrUploadNotFound
		}
		return err
	}
	if expectedKind == KindStockSheet {
		_, err = evaluateCleanStockSheetReadiness(cleanStockSheetEligibilityFromRecord(record), scope, uploadID)
		if err == nil {
			return ErrUploadDependency
		}
		return err
	}
	if record.Kind != expectedKind {
		return ErrUploadNotFound
	}
	_, err = safeReadinessFromRecord(record, expectedKind)
	if err == nil {
		// The row itself is ready but the stricter readiness projection rejected
		// it (for example, an image has an incomplete variant set).
		return ErrUploadDependency
	}
	return err
}

func canonicalImageReadinessVariants(variants []ImageReadinessVariant) ([]ImageReadinessVariant, error) {
	if len(variants) != 3 {
		return nil, ErrUploadDependency
	}
	byName := make(map[VariantName]ImageReadinessVariant, len(variants))
	for _, variant := range variants {
		spec, ok := imageVariantSpec(variant.Name)
		if !ok || variant.Width < 1 || variant.Height < 1 || int(variant.Width) > spec.MaxLongEdge || int(variant.Height) > spec.MaxLongEdge ||
			!safeProcessedVariantReference(variant.SafePublicRef) {
			return nil, ErrUploadDependency
		}
		if _, duplicate := byName[variant.Name]; duplicate {
			return nil, ErrUploadDependency
		}
		byName[variant.Name] = variant
	}
	ordered := make([]ImageReadinessVariant, 0, 3)
	for _, name := range []VariantName{VariantThumbnail, VariantListing, VariantDetail} {
		variant, ok := byName[name]
		if !ok {
			return nil, ErrUploadDependency
		}
		ordered = append(ordered, variant)
	}
	return ordered, nil
}

func safeProcessedVariantReference(value string) bool {
	if value == "" || value != strings.TrimSpace(value) || len(value) > 2048 {
		return false
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.User != nil {
		return false
	}
	if parsed.IsAbs() {
		return parsed.Scheme == "https" && parsed.Host != "" && parsed.Path != ""
	}
	return parsed.Host == "" && strings.HasPrefix(parsed.Path, "/") && !strings.HasPrefix(parsed.Path, "//")
}

func readinessAudit(request UploadRequestContext, subject readinessAuditSubject, capability string, operationID string, now time.Time, safeNew map[string]any) audit.Entry {
	if safeNew == nil {
		safeNew = map[string]any{}
	}
	safeNew["kind"] = string(subject.Kind)
	safeNew["state"] = string(subject.State)
	return audit.Entry{
		TenantID: subject.Scope.TenantID, RequestID: request.RequestID, TraceID: request.TraceID,
		ActorType: request.ActorType, ActorID: request.ActorID, Capability: capability,
		Action: capability, TargetType: uploadResourceType, TargetID: subject.UploadID,
		Decision: "allow", Reason: "ready", SafeNew: safeNew,
		RetentionClass: audit.RetentionClassOperationalAudit, CreatedAt: now,
		OperationID: operationID, HighRiskAbortable: true,
	}
}

func mapReadinessError(err error) error {
	switch {
	case errors.Is(err, ErrUploadNotFound):
		return ErrUploadNotFound
	case errors.Is(err, ErrUploadConfiguration):
		return ErrUploadConfiguration
	}
	for _, problem := range ProblemCodes() {
		if errors.Is(err, problem) {
			return problem
		}
	}
	return fmt.Errorf("%w: readiness read", ErrUploadDependency)
}
