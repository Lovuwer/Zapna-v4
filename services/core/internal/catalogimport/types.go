package catalogimport

import (
	"encoding/hex"
	"errors"
	"strings"

	"github.com/google/uuid"
)

var ErrInvalidDomainValue = errors.New("catalog_import.invalid_domain_value")

type ValidationError struct {
	Field      string
	ReasonCode string
}

func (err ValidationError) Error() string {
	return "catalog_import.invalid_domain_value: field=" + err.Field + " reason=" + err.ReasonCode
}

func (ValidationError) Unwrap() error {
	return ErrInvalidDomainValue
}

type ImportRunState string

const (
	ImportRunCreated          ImportRunState = "created"
	ImportRunValidating       ImportRunState = "validating"
	ImportRunPreviewReady     ImportRunState = "preview_ready"
	ImportRunReviewInProgress ImportRunState = "review_in_progress"
	ImportRunApproved         ImportRunState = "approved"
	ImportRunApplying         ImportRunState = "applying"
	ImportRunApplied          ImportRunState = "applied"
	ImportRunValidationFailed ImportRunState = "validation_failed"
	ImportRunApplyFailed      ImportRunState = "apply_failed"
	ImportRunRepairRequired   ImportRunState = "repair_required"
	ImportRunCancelled        ImportRunState = "cancelled"
	ImportRunApprovalRevoked  ImportRunState = "approval_revoked"
	ImportRunSuperseded       ImportRunState = "superseded"
)

func ImportRunStates() []ImportRunState {
	return []ImportRunState{
		ImportRunCreated,
		ImportRunValidating,
		ImportRunPreviewReady,
		ImportRunReviewInProgress,
		ImportRunApproved,
		ImportRunApplying,
		ImportRunApplied,
		ImportRunValidationFailed,
		ImportRunApplyFailed,
		ImportRunRepairRequired,
		ImportRunCancelled,
		ImportRunApprovalRevoked,
		ImportRunSuperseded,
	}
}

func (state ImportRunState) Valid() bool {
	switch state {
	case ImportRunCreated,
		ImportRunValidating,
		ImportRunPreviewReady,
		ImportRunReviewInProgress,
		ImportRunApproved,
		ImportRunApplying,
		ImportRunApplied,
		ImportRunValidationFailed,
		ImportRunApplyFailed,
		ImportRunRepairRequired,
		ImportRunCancelled,
		ImportRunApprovalRevoked,
		ImportRunSuperseded:
		return true
	default:
		return false
	}
}

func CanTransitionImportRun(from, to ImportRunState) bool {
	if !from.Valid() || !to.Valid() {
		return false
	}
	switch from {
	case ImportRunCreated:
		return to == ImportRunValidating ||
			to == ImportRunCancelled ||
			to == ImportRunSuperseded
	case ImportRunValidating:
		return to == ImportRunPreviewReady ||
			to == ImportRunValidationFailed ||
			to == ImportRunCancelled ||
			to == ImportRunSuperseded
	case ImportRunValidationFailed:
		return to == ImportRunValidating ||
			to == ImportRunCancelled ||
			to == ImportRunSuperseded
	case ImportRunPreviewReady:
		return to == ImportRunReviewInProgress ||
			to == ImportRunCancelled ||
			to == ImportRunSuperseded
	case ImportRunReviewInProgress:
		return to == ImportRunApproved ||
			to == ImportRunCancelled ||
			to == ImportRunSuperseded
	case ImportRunApproved:
		return to == ImportRunApplying ||
			to == ImportRunApprovalRevoked ||
			to == ImportRunCancelled ||
			to == ImportRunSuperseded
	case ImportRunApprovalRevoked:
		return to == ImportRunReviewInProgress ||
			to == ImportRunCancelled ||
			to == ImportRunSuperseded
	case ImportRunApplying:
		return to == ImportRunApplied ||
			to == ImportRunApplyFailed ||
			to == ImportRunRepairRequired
	case ImportRunApplyFailed:
		return to == ImportRunRepairRequired
	case ImportRunRepairRequired:
		return to == ImportRunApplying
	default:
		return false
	}
}

type RowDecision string

const (
	DecisionAccept     RowDecision = "accept"
	DecisionEditAccept RowDecision = "edit_accept"
	DecisionReject     RowDecision = "reject"
	DecisionHold       RowDecision = "hold"
)

func RowDecisions() []RowDecision {
	return []RowDecision{
		DecisionAccept,
		DecisionEditAccept,
		DecisionReject,
		DecisionHold,
	}
}

func (decision RowDecision) Valid() bool {
	switch decision {
	case DecisionAccept, DecisionEditAccept, DecisionReject, DecisionHold:
		return true
	default:
		return false
	}
}

type ApplyCoordinate struct {
	TenantID             string
	StoreID              string
	OutletID             string
	ImportRunID          string
	ApplyLedgerID        string
	ImportRunVersion     uint64
	PreviewHash          string
	ApprovedRowsHash     string
	ApprovalEvidenceHash string
}

func (coordinate ApplyCoordinate) Normalize() (ApplyCoordinate, error) {
	for _, target := range []struct {
		name  string
		value string
		set   func(string)
	}{
		{name: "tenant_id", value: coordinate.TenantID, set: func(value string) { coordinate.TenantID = value }},
		{name: "store_id", value: coordinate.StoreID, set: func(value string) { coordinate.StoreID = value }},
		{name: "outlet_id", value: coordinate.OutletID, set: func(value string) { coordinate.OutletID = value }},
		{name: "import_run_id", value: coordinate.ImportRunID, set: func(value string) { coordinate.ImportRunID = value }},
		{name: "apply_ledger_id", value: coordinate.ApplyLedgerID, set: func(value string) { coordinate.ApplyLedgerID = value }},
	} {
		normalized, normalizeErr := normalizeUUID(target.name, target.value)
		if normalizeErr != nil {
			return ApplyCoordinate{}, normalizeErr
		}
		target.set(normalized)
	}
	if coordinate.ImportRunVersion == 0 {
		return ApplyCoordinate{}, invalidDomainValue("import_run_version", "zero_version")
	}
	for _, binding := range []struct {
		name   string
		digest string
	}{
		{name: "preview_hash", digest: coordinate.PreviewHash},
		{name: "approved_rows_hash", digest: coordinate.ApprovedRowsHash},
		{name: "approval_evidence_hash", digest: coordinate.ApprovalEvidenceHash},
	} {
		if !validSHA256Digest(binding.digest) {
			return ApplyCoordinate{}, invalidDomainValue(binding.name, "invalid_sha256")
		}
	}
	return coordinate, nil
}

func normalizeUUID(field, value string) (string, error) {
	parsed, err := uuid.Parse(strings.TrimSpace(value))
	if err != nil {
		return "", invalidDomainValue(field, "invalid_uuid")
	}
	return parsed.String(), nil
}

func validSHA256Digest(value string) bool {
	if len(value) != len("sha256:")+64 ||
		!strings.HasPrefix(value, "sha256:") ||
		value != strings.ToLower(value) {
		return false
	}
	_, err := hex.DecodeString(strings.TrimPrefix(value, "sha256:"))
	return err == nil
}

func invalidDomainValue(field, reason string) error {
	return ValidationError{Field: field, ReasonCode: reason}
}
