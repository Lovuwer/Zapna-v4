package importparser

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/zapna/core/internal/uploads"
)

var readinessSHA256Pattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// UploadReadinessReader is the narrow V2-029 boundary used by parse start.
// It deliberately exposes metadata only; byte handles remain worker-only.
type UploadReadinessReader interface {
	ReadyForParse(context.Context, uploads.UploadRequestContext, string) (uploads.StockSheetReadiness, error)
}

func validatedImportSource(readiness uploads.StockSheetReadiness, request uploads.UploadRequestContext, uploadID string) (ImportKind, SourceFormat, error) {
	if readiness.Scope.TenantID != request.Scope.TenantID ||
		readiness.Scope.StoreID != request.Scope.StoreID ||
		readiness.Scope.OutletID != request.Scope.OutletID {
		return "", "", ProblemWrongStoreOrOutlet
	}
	if readiness.UploadID != uploadID || readiness.State != uploads.StateReady ||
		readiness.ReadyAt.IsZero() || !readinessSHA256Pattern.MatchString(readiness.ContentSHA256) || readiness.FinalSizeBytes <= 0 {
		return "", "", ProblemUploadNotReady
	}
	if readiness.FinalSizeBytes > DefaultParserLimits().MaxFileBytes {
		return "", "", ProblemFileTooLarge
	}
	var importKind ImportKind
	switch readiness.Kind {
	case uploads.KindStockSheet:
		importKind = ImportKindStockSheet
	case uploads.KindFreshProduceSheet:
		importKind = ImportKindFreshProduceSheet
	default:
		return "", "", ProblemUploadNotReady
	}
	switch strings.ToLower(strings.TrimSpace(readiness.DetectedContentType)) {
	case "text/csv", "application/csv", "text/comma-separated-values":
		return importKind, SourceFormatCSV, nil
	case "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":
		return importKind, SourceFormatXLSX, nil
	default:
		return "", "", ProblemUnsupportedFileType
	}
}

func validatedSourceFormat(readiness uploads.StockSheetReadiness, request uploads.UploadRequestContext, uploadID string) (SourceFormat, error) {
	_, sourceFormat, err := validatedImportSource(readiness, request, uploadID)
	return sourceFormat, err
}

func mapUploadReadinessError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, uploads.ProblemWrongStoreOrOutlet) || errors.Is(err, uploads.ErrUploadNotFound) {
		return ProblemWrongStoreOrOutlet
	}
	if errors.Is(err, uploads.ProblemSizeLimitExceeded) {
		return ProblemFileTooLarge
	}
	if errors.Is(err, uploads.ProblemContentTypeNotAllowed) || errors.Is(err, uploads.ProblemKindNotAllowed) {
		return ProblemUnsupportedFileType
	}
	if errors.Is(err, uploads.ProblemScanPending) || errors.Is(err, uploads.ProblemQuarantined) ||
		errors.Is(err, uploads.ProblemDeleted) || errors.Is(err, uploads.ProblemNotFinalized) {
		return ProblemUploadNotReady
	}
	return err
}
