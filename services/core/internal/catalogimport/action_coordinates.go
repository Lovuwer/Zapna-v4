package catalogimport

import (
	"errors"
	"reflect"
	"time"

	"github.com/google/uuid"
)

// CatalogImportActionCoordinates is the closed, server-owned mutation union
// published with a run detail.  Callers may add only transport idempotency and
// protected-action proof; every other field is selected from one tenant
// snapshot.
type CatalogImportActionCoordinates struct {
	Apply  *CatalogImportApplyRequest  `json:"apply,omitempty"`
	Repair *CatalogImportRepairRequest `json:"repair,omitempty"`
}

// CatalogImportApplyRequest is the complete body accepted by
// ApprovedImportCommand, excluding caller-owned idempotency and authorization
// material.
type CatalogImportApplyRequest struct {
	ApplyLedgerID              string `json:"apply_ledger_id"`
	ExpectedRunVersion         uint64 `json:"expected_run_version"`
	ExpectedApplyVersion       uint64 `json:"expected_apply_version"`
	ExpectedAttemptFenceDigest string `json:"expected_attempt_fence_digest,omitempty"`
	PreviewHash                string `json:"preview_hash"`
	ApprovedRowsHash           string `json:"approved_rows_hash"`
	ApprovedDecisionSetHash    string `json:"approved_decision_set_hash"`
	CatalogPublishRowsHash     string `json:"catalog_publish_rows_hash"`
	ApprovalEvidenceHash       string `json:"approval_evidence_hash"`
	ProvenanceHash             string `json:"provenance_hash"`
	IdentityBindingSetHash     string `json:"identity_binding_set_hash"`
}

// CatalogImportRepairRequest is the complete body accepted by
// RepairApplyCommand, excluding caller-owned idempotency and authorization
// material.
type CatalogImportRepairRequest struct {
	ApplyLedgerID          string                       `json:"apply_ledger_id"`
	ExpectedRunVersion     uint64                       `json:"expected_run_version"`
	ExpectedApplyVersion   uint64                       `json:"expected_apply_version"`
	RecoveryEvidenceID     string                       `json:"recovery_evidence_id"`
	RecoveryFactDigest     string                       `json:"recovery_fact_digest"`
	Classification         string                       `json:"classification"`
	Agreement              ApplyLedgerIdentityAgreement `json:"agreement"`
	CatalogPublishRowsHash string                       `json:"catalog_publish_rows_hash"`
	BeforeHash             string                       `json:"before_hash"`
	AfterHash              string                       `json:"after_hash"`
}

// actionCoordinateFacts is deliberately independent from SQLC.  The adapter
// converts nullable database values into this presence-aware representation;
// the pure decoder below then owns the state/presence matrix and never has to
// reason about pgx scan details.
type actionCoordinateFacts struct {
	ImportRunID                string
	ImportRunVersion           uint64
	RunPreviewHash             string
	RunApprovedDecisionSetHash string
	RunProvenanceHash          string
	RunIdentityBindingSetHash  string
	RunApprovedByActorID       string
	RunApprovedAt              *time.Time

	SelectedEvidenceCount    int64
	SelectedApplyLedgerCount int64
	LinkedReceiptCount       int64

	ApprovedEvidenceRef             string
	ApprovalEvidenceHash            string
	CatalogPublishRowsHash          string
	EvidenceImportRunVersion        uint64
	EvidencePreviewHash             string
	EvidenceDecisionSetHash         string
	EvidenceProvenanceHash          string
	EvidenceIdentityBindingSetHash  string
	EvidenceApprovedByActorID       string
	EvidenceApprovedAt              *time.Time
	EvidenceIdentityContractVersion *int16
	EvidenceApplyLedgerID           string

	ApplyLedgerID                  string
	ApplyImportRunID               string
	ApplyImportRunVersion          uint64
	ApplyState                     string
	ApplyLedgerVersion             uint64
	AttemptFenceDigest             string
	ApprovedPreviewHash            string
	ApprovedDecisionSetHash        string
	ApprovedProvenanceHash         string
	ApprovedRowCount               *int32
	CreatedProductCount            *int32
	UpdatedListingCount            *int32
	UpdatedStockCount              *int32
	StockRebaseExceptionCount      *int32
	ApprovedIdentityBindingSetHash string
	ApplyIdentityContractVersion   *int16
	ApplyApprovedByActorID         string
	ApplyAppliedByActorID          string
	ApplyAppliedAt                 *time.Time
	CatalogPublishInputHash        string
	ApplyBeforeHash                string
	ApplyAfterHash                 string
	CatalogPublishLedgerID         string

	ReceiptPublishLedgerID           string
	ReceiptApplyLedgerID             string
	ReceiptSourceImportRunID         string
	ReceiptClassification            string
	ReceiptIdentityBindingSetHash    string
	ReceiptCatalogPublishInputHash   string
	ReceiptBeforeHash                string
	ReceiptAfterHash                 string
	ReceiptApprovedRowCount          *int32
	ReceiptProductCreatedCount       *int32
	ReceiptListingUpdatedCount       *int32
	ReceiptListingFanoutUpdatedCount *int32
	ReceiptStockCreatedCount         *int32
	ReceiptStockUpdatedCount         *int32
	ReceiptListingRowCount           *int32
	ReceiptStockRowCount             *int32
	ReceiptAgreementValid            bool

	StoredRecordCount    int64
	StoredCompletedCount int64
	StoredResponseHash   string
	StoredResponseBody   []byte
	StoredProjectionBody []byte
	StoredPayloadValid   bool
	AuditCount           int64
	AuditPayloadValid    bool
	ActorAgreementValid  bool
}

const (
	actionCoordinateClassificationRollback  = "confirmed_rollback"
	actionCoordinateClassificationAmbiguous = "ambiguous_or_mismatch"
	actionCoordinateClassificationCommitted = "confirmed_committed"
)

func decodeCatalogImportActionCoordinates(detail ImportRunDetail, facts actionCoordinateFacts) (*CatalogImportActionCoordinates, error) {
	if facts.ImportRunID == "" || facts.ImportRunID != detail.ImportRunID || facts.ImportRunVersion != detail.Version || facts.SelectedEvidenceCount < 0 || facts.SelectedApplyLedgerCount < 0 || facts.LinkedReceiptCount < 0 || facts.StoredRecordCount < 0 || facts.StoredCompletedCount < 0 || facts.AuditCount < 0 {
		return nil, ErrImportRunStateCorrupt
	}
	if facts.StoredCompletedCount > facts.StoredRecordCount {
		return nil, ErrImportRunStateCorrupt
	}
	if detail.State != ImportRunApproved && detail.State != ImportRunApplying && detail.State != ImportRunApplyFailed && detail.State != ImportRunRepairRequired {
		return nil, nil
	}
	if facts.SelectedEvidenceCount != 1 || facts.SelectedApplyLedgerCount != 1 || facts.EvidenceApplyLedgerID == "" || facts.EvidenceApplyLedgerID != facts.ApplyLedgerID || facts.ApplyImportRunID != detail.ImportRunID || facts.ApplyImportRunVersion == 0 || facts.ApplyLedgerVersion == 0 || !validSHA256Digest(facts.CatalogPublishRowsHash) || !validSHA256Digest(facts.ApprovalEvidenceHash) {
		return nil, ErrImportRunStateCorrupt
	}
	if facts.EvidenceImportRunVersion == 0 || facts.EvidenceImportRunVersion != facts.ApplyImportRunVersion || facts.ApplyImportRunVersion > facts.ImportRunVersion || facts.EvidencePreviewHash == "" || facts.EvidenceDecisionSetHash == "" || facts.EvidenceProvenanceHash == "" || facts.EvidenceIdentityBindingSetHash == "" {
		return nil, ErrImportRunStateCorrupt
	}
	if facts.EvidencePreviewHash != facts.ApprovedPreviewHash || facts.EvidenceDecisionSetHash != facts.ApprovedDecisionSetHash || facts.EvidenceProvenanceHash != facts.ApprovedProvenanceHash || facts.EvidenceIdentityBindingSetHash != facts.ApprovedIdentityBindingSetHash {
		return nil, ErrImportRunStateCorrupt
	}
	if !canonicalCatalogUUID(facts.ApplyLedgerID) || !canonicalCatalogUUID(facts.EvidenceApplyLedgerID) || !validSHA256Digest(facts.ApprovedPreviewHash) || !validSHA256Digest(facts.ApprovedDecisionSetHash) || !validSHA256Digest(facts.ApprovedProvenanceHash) || !validSHA256Digest(facts.ApprovedIdentityBindingSetHash) || !validSHA256Digest(facts.AttemptFenceDigest) || !validIdentityContractVersion(facts.EvidenceIdentityContractVersion) || !validIdentityContractVersion(facts.ApplyIdentityContractVersion) {
		return nil, ErrImportRunStateCorrupt
	}
	if facts.ApprovedRowCount == nil || *facts.ApprovedRowCount < 0 {
		return nil, ErrImportRunStateCorrupt
	}
	if facts.RunPreviewHash != detail.PreviewHash || facts.RunPreviewHash != facts.ApprovedPreviewHash ||
		facts.RunApprovedDecisionSetHash != detail.ApprovedDecisionSetHash || facts.RunApprovedDecisionSetHash != facts.ApprovedDecisionSetHash ||
		facts.RunProvenanceHash != facts.ApprovedProvenanceHash ||
		facts.RunIdentityBindingSetHash != detail.IdentityBindingSetHash || facts.RunIdentityBindingSetHash != facts.ApprovedIdentityBindingSetHash ||
		facts.RunApprovedByActorID == "" || facts.RunApprovedByActorID != facts.EvidenceApprovedByActorID ||
		facts.RunApprovedByActorID != facts.ApplyApprovedByActorID ||
		facts.ApplyAppliedByActorID != catalogApplyServiceActorID || facts.ApplyAppliedByActorID == facts.ApplyApprovedByActorID ||
		facts.EvidenceApprovedAt == nil || facts.RunApprovedAt == nil || !facts.EvidenceApprovedAt.Equal(*facts.RunApprovedAt) {
		return nil, ErrImportRunStateCorrupt
	}

	switch detail.State {
	case ImportRunApproved:
		if facts.ApplyState != string(ApplyStatePending) || facts.ApplyImportRunVersion != detail.Version || facts.LinkedReceiptCount != 0 || facts.StoredRecordCount != 0 || facts.AuditCount != 0 {
			return nil, ErrImportRunStateCorrupt
		}
		return &CatalogImportActionCoordinates{Apply: &CatalogImportApplyRequest{
			ApplyLedgerID: facts.ApplyLedgerID, ExpectedRunVersion: detail.Version, ExpectedApplyVersion: facts.ApplyLedgerVersion,
			PreviewHash: facts.ApprovedPreviewHash, ApprovedRowsHash: facts.ApprovedDecisionSetHash,
			ApprovedDecisionSetHash: facts.ApprovedDecisionSetHash, CatalogPublishRowsHash: facts.CatalogPublishRowsHash,
			ApprovalEvidenceHash: facts.ApprovalEvidenceHash, ProvenanceHash: facts.ApprovedProvenanceHash,
			IdentityBindingSetHash: facts.ApprovedIdentityBindingSetHash,
		}}, nil

	case ImportRunApplying:
		if facts.ApplyState != string(ApplyStatePending) || facts.ApplyImportRunVersion >= detail.Version || facts.LinkedReceiptCount != 0 || facts.StoredRecordCount != 0 || facts.AuditCount != 0 || !validSHA256Digest(facts.AttemptFenceDigest) {
			return nil, ErrImportRunStateCorrupt
		}
		return &CatalogImportActionCoordinates{Apply: &CatalogImportApplyRequest{
			ApplyLedgerID: facts.ApplyLedgerID, ExpectedRunVersion: detail.Version, ExpectedApplyVersion: facts.ApplyLedgerVersion,
			ExpectedAttemptFenceDigest: facts.AttemptFenceDigest,
			PreviewHash:                facts.ApprovedPreviewHash, ApprovedRowsHash: facts.ApprovedDecisionSetHash,
			ApprovedDecisionSetHash: facts.ApprovedDecisionSetHash, CatalogPublishRowsHash: facts.CatalogPublishRowsHash,
			ApprovalEvidenceHash: facts.ApprovalEvidenceHash, ProvenanceHash: facts.ApprovedProvenanceHash,
			IdentityBindingSetHash: facts.ApprovedIdentityBindingSetHash,
		}}, nil
	}

	if facts.ApplyState != string(ApplyStateFailed) && facts.ApplyState != string(ApplyStateRepairRequired) {
		return nil, ErrImportRunStateCorrupt
	}
	if facts.StoredRecordCount != 0 || facts.AuditCount != 0 {
		if facts.ApplyState != string(ApplyStateRepairRequired) || facts.LinkedReceiptCount != 1 || facts.StoredRecordCount != 1 || facts.StoredCompletedCount != 1 || facts.AuditCount != 1 || !facts.ReceiptAgreementValid || !facts.StoredPayloadValid || !facts.AuditPayloadValid || !facts.ActorAgreementValid || facts.ApplyAppliedAt == nil || !validActionCoordinateStoredResponse(facts) {
			return nil, ErrImportRunStateCorrupt
		}
		return buildRepairActionCoordinate(detail, facts, actionCoordinateClassificationCommitted)
	}
	if facts.LinkedReceiptCount == 0 {
		if (facts.ApplyState == string(ApplyStateFailed) || facts.ApplyState == string(ApplyStateRepairRequired)) && actionCoordinateTerminalFactsAbsent(facts) {
			return buildRepairActionCoordinate(detail, facts, actionCoordinateClassificationRollback)
		}
		return nil, ErrImportRunStateCorrupt
	}
	if facts.LinkedReceiptCount != 1 || facts.ReceiptApplyLedgerID != facts.ApplyLedgerID || facts.ReceiptSourceImportRunID != detail.ImportRunID || facts.ReceiptPublishLedgerID == "" || !canonicalCatalogUUID(facts.ReceiptPublishLedgerID) {
		return nil, ErrImportRunStateCorrupt
	}
	if facts.ApplyState == string(ApplyStateFailed) && (facts.ReceiptClassification == string(ReceiptFailed) || facts.ReceiptClassification == string(ReceiptRolledBack)) {
		return buildRepairActionCoordinate(detail, facts, actionCoordinateClassificationAmbiguous)
	}
	if facts.ApplyState == string(ApplyStateRepairRequired) && (facts.ReceiptClassification == string(ReceiptRepairRequired) || facts.ReceiptClassification == string(ReceiptFailed) || facts.ReceiptClassification == string(ReceiptRolledBack)) {
		return buildRepairActionCoordinate(detail, facts, actionCoordinateClassificationAmbiguous)
	}
	return nil, ErrImportRunStateCorrupt
}

func actionCoordinateTerminalFactsAbsent(facts actionCoordinateFacts) bool {
	return facts.CreatedProductCount == nil &&
		facts.UpdatedListingCount == nil &&
		facts.UpdatedStockCount == nil &&
		facts.StockRebaseExceptionCount == nil &&
		facts.ApplyBeforeHash == "" &&
		facts.ApplyAfterHash == "" &&
		facts.ApplyAppliedAt == nil &&
		facts.CatalogPublishLedgerID == "" &&
		facts.CatalogPublishInputHash == ""
}

func validActionCoordinateStoredResponse(facts actionCoordinateFacts) bool {
	if facts.ImportRunVersion <= 1 || facts.ApplyLedgerVersion <= 1 ||
		facts.ApplyAppliedAt == nil ||
		facts.ReceiptApprovedRowCount == nil ||
		facts.ReceiptProductCreatedCount == nil ||
		facts.ReceiptListingUpdatedCount == nil ||
		facts.ReceiptListingFanoutUpdatedCount == nil ||
		facts.ReceiptStockCreatedCount == nil ||
		facts.ReceiptStockUpdatedCount == nil ||
		facts.CreatedProductCount == nil ||
		facts.UpdatedListingCount == nil ||
		facts.UpdatedStockCount == nil {
		return false
	}
	responseHash, err := storedApplyResponseHash(facts.StoredResponseBody)
	if err != nil || responseHash != facts.StoredResponseHash {
		return false
	}
	stored, err := decodeStrictStoredApplyResponse(facts.StoredResponseBody)
	if err != nil {
		return false
	}
	projected, err := decodeStrictStoredApplyResponse(facts.StoredProjectionBody)
	if err != nil || !reflect.DeepEqual(stored, projected) {
		return false
	}
	appliedAt, err := time.Parse(time.RFC3339Nano, stored.Catalog.AppliedAt)
	return err == nil &&
		stored.ImportRunID == facts.ImportRunID &&
		stored.ApplyLedgerID == facts.ApplyLedgerID &&
		stored.PublishLedgerID == facts.ReceiptPublishLedgerID &&
		stored.CatalogPublishInputHash == facts.CatalogPublishInputHash &&
		stored.IdentityBindingSetHash == facts.ApprovedIdentityBindingSetHash &&
		stored.Classification == string(ReceiptApplied) &&
		stored.State == ImportRunApplied &&
		stored.RunVersion == facts.ImportRunVersion-1 &&
		stored.ApplyVersion == facts.ApplyLedgerVersion-1 &&
		stored.Catalog.PublishLedgerID == facts.ReceiptPublishLedgerID &&
		stored.Catalog.SourceImportRunID == facts.ImportRunID &&
		stored.Catalog.Classification == string(ReceiptApplied) &&
		stored.Catalog.IdentityBindingSetHash == facts.ApprovedIdentityBindingSetHash &&
		stored.Catalog.BeforeHash == facts.ApplyBeforeHash &&
		stored.Catalog.AfterHash == facts.ApplyAfterHash &&
		appliedAt.Equal(facts.ApplyAppliedAt.Truncate(time.Second)) &&
		stored.Catalog.RowCounts.Listing == *facts.ReceiptApprovedRowCount &&
		stored.Catalog.MutationCounts.Created.Product == *facts.ReceiptProductCreatedCount &&
		stored.Catalog.MutationCounts.Created.Product == *facts.CreatedProductCount &&
		stored.Catalog.MutationCounts.Updated.Listing == *facts.ReceiptListingUpdatedCount &&
		stored.Catalog.MutationCounts.Updated.Listing+*facts.ReceiptListingFanoutUpdatedCount == *facts.UpdatedListingCount &&
		stored.Catalog.MutationCounts.Created.Stock == *facts.ReceiptStockCreatedCount &&
		stored.Catalog.MutationCounts.Updated.Stock == *facts.ReceiptStockUpdatedCount &&
		stored.Catalog.MutationCounts.Created.Stock+stored.Catalog.MutationCounts.Updated.Stock == *facts.UpdatedStockCount
}

func validIdentityContractVersion(value *int16) bool {
	return value != nil && *value == 1
}

func buildRepairActionCoordinate(detail ImportRunDetail, facts actionCoordinateFacts, classification string) (*CatalogImportActionCoordinates, error) {
	if classification != actionCoordinateClassificationRollback && classification != actionCoordinateClassificationAmbiguous && classification != actionCoordinateClassificationCommitted {
		return nil, ErrImportRunStateCorrupt
	}
	if !validSHA256Digest(facts.CatalogPublishRowsHash) || facts.ApplyLedgerID == "" || !canonicalCatalogUUID(facts.ApplyLedgerID) || facts.ApplyLedgerVersion == 0 || detail.Version == 0 {
		return nil, ErrImportRunStateCorrupt
	}
	recoveryEvidenceID := uuid.NewString()
	request := CatalogImportRepairRequest{
		ApplyLedgerID: facts.ApplyLedgerID, ExpectedRunVersion: detail.Version, ExpectedApplyVersion: facts.ApplyLedgerVersion,
		RecoveryEvidenceID: recoveryEvidenceID, Classification: classification,
		Agreement:              ApplyLedgerIdentityAgreement{ApplyLedgerID: facts.ApplyLedgerID, IdentityBindingSetHash: facts.ApprovedIdentityBindingSetHash},
		CatalogPublishRowsHash: facts.CatalogPublishRowsHash,
	}
	if classification == actionCoordinateClassificationCommitted {
		if facts.ReceiptPublishLedgerID == "" || !canonicalCatalogUUID(facts.ReceiptPublishLedgerID) || facts.CatalogPublishLedgerID != facts.ReceiptPublishLedgerID || !validSHA256Digest(facts.CatalogPublishInputHash) || !validSHA256Digest(facts.StoredResponseHash) || !validSHA256Digest(facts.ApplyBeforeHash) || !validSHA256Digest(facts.ApplyAfterHash) || facts.ReceiptBeforeHash != facts.ApplyBeforeHash || facts.ReceiptAfterHash != facts.ApplyAfterHash || facts.ReceiptCatalogPublishInputHash != facts.CatalogPublishInputHash || facts.ReceiptIdentityBindingSetHash != facts.ApprovedIdentityBindingSetHash || facts.ReceiptApplyLedgerID != facts.ApplyLedgerID || facts.ReceiptSourceImportRunID != detail.ImportRunID || facts.ReceiptClassification != string(ReceiptApplied) {
			return nil, ErrImportRunStateCorrupt
		}
		request.Agreement.CatalogPublishLedgerID = facts.ReceiptPublishLedgerID
		request.Agreement.CatalogPublishInputHash = facts.CatalogPublishInputHash
		request.Agreement.StoredResponseHash = facts.StoredResponseHash
		request.BeforeHash = facts.ApplyBeforeHash
		request.AfterHash = facts.ApplyAfterHash
	}
	command := RepairApplyCommand{
		ImportRunID: detail.ImportRunID, ApplyLedgerID: request.ApplyLedgerID,
		ExpectedRunVersion: request.ExpectedRunVersion, ExpectedApplyVersion: request.ExpectedApplyVersion,
		RecoveryEvidenceID: request.RecoveryEvidenceID, Classification: request.Classification,
		Agreement: request.Agreement, CatalogPublishRowsHash: request.CatalogPublishRowsHash,
		BeforeHash: request.BeforeHash, AfterHash: request.AfterHash,
	}
	digest, err := catalogApplyRecoveryFactDigest(command)
	if err != nil {
		return nil, err
	}
	request.RecoveryFactDigest = digest
	return &CatalogImportActionCoordinates{Repair: &request}, nil
}

// ValidActionCoordinates performs a final closed-union check for transport
// adapters. It is intentionally stricter than JSON decoding: exactly one arm
// may be present and every required digest/coordinate is canonical.
func (coordinates *CatalogImportActionCoordinates) ValidActionCoordinates() error {
	if coordinates == nil || (coordinates.Apply == nil) == (coordinates.Repair == nil) {
		return errors.New("catalog_import.action_coordinates_invalid")
	}
	if coordinates.Apply != nil {
		if !canonicalCatalogUUID(coordinates.Apply.ApplyLedgerID) || coordinates.Apply.ExpectedRunVersion == 0 || coordinates.Apply.ExpectedApplyVersion == 0 || !validSHA256Digest(coordinates.Apply.PreviewHash) || !validSHA256Digest(coordinates.Apply.ApprovedRowsHash) || !validSHA256Digest(coordinates.Apply.ApprovedDecisionSetHash) || !validSHA256Digest(coordinates.Apply.CatalogPublishRowsHash) || !validSHA256Digest(coordinates.Apply.ApprovalEvidenceHash) || !validSHA256Digest(coordinates.Apply.ProvenanceHash) || !validSHA256Digest(coordinates.Apply.IdentityBindingSetHash) || (coordinates.Apply.ExpectedAttemptFenceDigest != "" && !validSHA256Digest(coordinates.Apply.ExpectedAttemptFenceDigest)) {
			return ErrImportRunStateCorrupt
		}
		return nil
	}
	if coordinates.Repair != nil {
		if !canonicalCatalogUUID(coordinates.Repair.ApplyLedgerID) || coordinates.Repair.ExpectedRunVersion == 0 || coordinates.Repair.ExpectedApplyVersion == 0 || !canonicalCatalogUUID(coordinates.Repair.RecoveryEvidenceID) || !validSHA256Digest(coordinates.Repair.RecoveryFactDigest) || !validSHA256Digest(coordinates.Repair.CatalogPublishRowsHash) || coordinates.Repair.Agreement.ApplyLedgerID != coordinates.Repair.ApplyLedgerID || !validSHA256Digest(coordinates.Repair.Agreement.IdentityBindingSetHash) || !validRepairCoordinateClassification(coordinates.Repair.Classification) {
			return ErrImportRunStateCorrupt
		}
		if coordinates.Repair.Classification == actionCoordinateClassificationCommitted {
			if !canonicalCatalogUUID(coordinates.Repair.Agreement.CatalogPublishLedgerID) || !validSHA256Digest(coordinates.Repair.Agreement.CatalogPublishInputHash) || !validSHA256Digest(coordinates.Repair.Agreement.StoredResponseHash) || !validSHA256Digest(coordinates.Repair.BeforeHash) || !validSHA256Digest(coordinates.Repair.AfterHash) {
				return ErrImportRunStateCorrupt
			}
		} else if coordinates.Repair.Agreement.CatalogPublishLedgerID != "" || coordinates.Repair.Agreement.CatalogPublishInputHash != "" || coordinates.Repair.Agreement.StoredResponseHash != "" || coordinates.Repair.BeforeHash != "" || coordinates.Repair.AfterHash != "" {
			return ErrImportRunStateCorrupt
		}
		return nil
	}
	return ErrImportRunStateCorrupt
}

func validRepairCoordinateClassification(classification string) bool {
	switch classification {
	case actionCoordinateClassificationRollback, actionCoordinateClassificationAmbiguous, actionCoordinateClassificationCommitted:
		return true
	default:
		return false
	}
}
