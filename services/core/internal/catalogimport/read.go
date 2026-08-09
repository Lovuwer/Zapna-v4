package catalogimport

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/db"
)

// ErrImportRunNotFound is deliberately stable and contains no scope facts.
// HTTP adapters map it to the uniform object.not_found response.
var ErrImportRunNotFound = errors.New("catalog_import.run_not_found")

// ErrImportRunStateCorrupt means the persisted read projection violates the
// closed state/presence contract. It is never repaired or synthesized by a
// read operation.
var ErrImportRunStateCorrupt = errors.New("catalog_import.run_state_corrupt")

type ReadRunQuery struct {
	ImportRunID string
}

type ImportRunDetail struct {
	ImportRunID             string
	ParseRunID              string
	ParseRunVersion         uint64
	MappingProfile          *MappingProfileBinding
	StockMutationMode       StockMutationMode
	State                   ImportRunState
	Version                 uint64
	PreviewHash             string
	ApprovedDecisionSetHash string
	IdentityBindingSetHash  string
	Summary                 *PreviewSummary
	ActionCoordinates       *CatalogImportActionCoordinates `json:"action_coordinates,omitempty"`
}

func (service *workflowService) ReadRun(ctx context.Context, scope Scope, query ReadRunQuery) (ImportRunDetail, error) {
	normalizedScope, err := service.guardedScope(ctx, scope, GuardedActionPreviewRead, CapabilityRunRead)
	if err != nil {
		return ImportRunDetail{}, err
	}
	if query.ImportRunID, err = normalizeUUID("import_run_id", query.ImportRunID); err != nil {
		return ImportRunDetail{}, err
	}
	return service.store.ReadRun(ctx, normalizedScope, query)
}

// readCatalogImportRunDetail converts the generated row without inferring
// state. Nullable hashes and summary JSON remain presence-aware until the
// state matrix has been checked.
func readCatalogImportRunDetail(row db.GetCatalogImportRunRow) (ImportRunDetail, error) {
	result := ImportRunDetail{
		ImportRunID:       postgresUUIDString(row.ImportRunID),
		ParseRunID:        postgresUUIDString(row.ParseRunID),
		ParseRunVersion:   uint64(row.ParseRunVersion),
		State:             ImportRunState(row.State),
		Version:           uint64(row.Version),
		StockMutationMode: StockMutationMode(row.StockMutationMode),
	}
	if result.ImportRunID == "" || result.ParseRunID == "" || row.ParseRunVersion <= 0 || row.Version <= 0 || !result.State.Valid() || !result.StockMutationMode.Valid() {
		return ImportRunDetail{}, ErrImportRunStateCorrupt
	}
	if row.MappingProfileID.Valid {
		if !row.MappingProfileVersion.Valid || row.MappingProfileVersion.Int64 <= 0 {
			return ImportRunDetail{}, ErrImportRunStateCorrupt
		}
		profileID := postgresUUIDString(row.MappingProfileID)
		if profileID == "" {
			return ImportRunDetail{}, ErrImportRunStateCorrupt
		}
		result.MappingProfile = &MappingProfileBinding{ProfileID: profileID, Version: uint64(row.MappingProfileVersion.Int64)}
	} else if row.MappingProfileVersion.Valid {
		return ImportRunDetail{}, ErrImportRunStateCorrupt
	}
	var err error
	if result.PreviewHash, err = readNullableDigest(row.PreviewHash); err != nil {
		return ImportRunDetail{}, err
	}
	approvedDecisionSetHash, err := readNullableDigest(row.ApprovedDecisionSetHash)
	if err != nil {
		return ImportRunDetail{}, err
	}
	switch result.State {
	case ImportRunPreviewReady, ImportRunReviewInProgress, ImportRunApprovalRevoked:
		// The current decision-set hash is retained internally before approval,
		// but it is not part of the public run-detail contract until approval.
	case ImportRunApproved, ImportRunApplying, ImportRunApplied, ImportRunApplyFailed, ImportRunRepairRequired:
		result.ApprovedDecisionSetHash = approvedDecisionSetHash
	default:
		if approvedDecisionSetHash != "" {
			return ImportRunDetail{}, ErrImportRunStateCorrupt
		}
	}
	if result.IdentityBindingSetHash, err = readNullableDigest(row.IdentityBindingSetHash); err != nil {
		return ImportRunDetail{}, err
	}
	if len(row.PreviewSummaryJson) > 0 {
		var summary PreviewSummary
		if err := decodeBoundedPreviewSummary(row.PreviewSummaryJson, &summary); err != nil {
			return ImportRunDetail{}, err
		}
		if uint64(row.AcceptedRowCount) != summary.Accepted || uint64(row.NeedsReviewRowCount) != summary.NeedsReview || uint64(row.RejectedRowCount) != summary.Rejected ||
			uint64(row.DuplicateCandidateCount) != summary.DuplicateCandidates || uint64(row.MissingPriceCount) != summary.MissingPrice || uint64(row.MissingStockCount) != summary.MissingStock ||
			uint64(row.SuspiciousUnitCount) != summary.SuspiciousUnit || uint64(row.PriceAboveMrpCount) != summary.PriceAboveMRP || uint64(row.UnsafeImageCount) != summary.UnsafeImage || uint64(row.InactiveRowCount) != summary.InactiveRows {
			return ImportRunDetail{}, ErrImportRunStateCorrupt
		}
		result.Summary = &summary
	} else if row.PreviewSummaryJson != nil {
		return ImportRunDetail{}, ErrImportRunStateCorrupt
	}
	if err := validateRunDetailPresence(result); err != nil {
		return ImportRunDetail{}, err
	}
	return result, nil
}

func readNullableDigest(value pgtype.Text) (string, error) {
	if !value.Valid {
		return "", nil
	}
	if !validSHA256Digest(value.String) {
		return "", ErrImportRunStateCorrupt
	}
	return value.String, nil
}

func validateRunDetailPresence(detail ImportRunDetail) error {
	previewRequired := false
	approvedRequired := false
	summaryRequired := false
	identityRequired := false
	switch detail.State {
	case ImportRunCreated, ImportRunValidating, ImportRunValidationFailed, ImportRunCancelled, ImportRunSuperseded:
	case ImportRunPreviewReady, ImportRunReviewInProgress:
		previewRequired, summaryRequired = true, true
	case ImportRunApprovalRevoked:
		previewRequired, summaryRequired = true, true
	case ImportRunApproved, ImportRunApplying, ImportRunApplied, ImportRunApplyFailed, ImportRunRepairRequired:
		previewRequired, approvedRequired, summaryRequired, identityRequired = true, true, true, true
	default:
		return ErrImportRunStateCorrupt
	}
	if previewRequired != (detail.PreviewHash != "") || approvedRequired != (detail.ApprovedDecisionSetHash != "") || identityRequired != (detail.IdentityBindingSetHash != "") || summaryRequired != (detail.Summary != nil) {
		return ErrImportRunStateCorrupt
	}
	if !previewRequired && detail.PreviewHash != "" || !approvedRequired && detail.ApprovedDecisionSetHash != "" || !identityRequired && detail.IdentityBindingSetHash != "" || !summaryRequired && detail.Summary != nil {
		return ErrImportRunStateCorrupt
	}
	return nil
}

const maxReadSummaryBytes = 16 * 1024

func decodeBoundedPreviewSummary(raw []byte, target *PreviewSummary) error {
	if len(raw) == 0 || len(raw) > maxReadSummaryBytes || target == nil {
		return ErrImportRunStateCorrupt
	}
	var fields map[string]json.RawMessage
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&fields); err != nil {
		return ErrImportRunStateCorrupt
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return ErrImportRunStateCorrupt
	}
	if len(fields) != 10 {
		return ErrImportRunStateCorrupt
	}
	for _, field := range []string{"accepted", "needs_review", "rejected", "duplicate_candidates", "missing_price", "missing_stock", "suspicious_unit", "price_above_mrp", "unsafe_image", "inactive_rows"} {
		if _, ok := fields[field]; !ok {
			return ErrImportRunStateCorrupt
		}
	}
	decoder = json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return ErrImportRunStateCorrupt
	}
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return ErrImportRunStateCorrupt
	}
	if target.Accepted > math.MaxInt32 || target.NeedsReview > math.MaxInt32 || target.Rejected > math.MaxInt32 || target.DuplicateCandidates > math.MaxInt32 || target.MissingPrice > math.MaxInt32 || target.MissingStock > math.MaxInt32 || target.SuspiciousUnit > math.MaxInt32 || target.PriceAboveMRP > math.MaxInt32 || target.UnsafeImage > math.MaxInt32 || target.InactiveRows > math.MaxInt32 {
		return ErrImportRunStateCorrupt
	}
	return nil
}

func readRunNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrImportRunNotFound
	}
	return err
}
