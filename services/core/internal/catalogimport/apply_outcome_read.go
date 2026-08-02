package catalogimport

import "strings"

type ApplyOutcomeReadQuery struct {
	ImportRunID string
}

type ApplyState string

const (
	ApplyStatePending         ApplyState = "pending"
	ApplyStateApprovalRevoked ApplyState = "approval_revoked"
	ApplyStateApplied         ApplyState = "applied"
	ApplyStateFailed          ApplyState = "failed"
	ApplyStateRepairRequired  ApplyState = "repair_required"
	ApplyStateRolledForward   ApplyState = "rolled_forward"
)

func (state ApplyState) valid() bool {
	switch state {
	case ApplyStatePending, ApplyStateApprovalRevoked, ApplyStateApplied,
		ApplyStateFailed, ApplyStateRepairRequired, ApplyStateRolledForward:
		return true
	default:
		return false
	}
}

type ReceiptClassification string

const (
	ReceiptApplied        ReceiptClassification = "applied"
	ReceiptFailed         ReceiptClassification = "failed"
	ReceiptRepairRequired ReceiptClassification = "repair_required"
	ReceiptRolledForward  ReceiptClassification = "rolled_forward"
	ReceiptRolledBack     ReceiptClassification = "rolled_back"
)

func (classification ReceiptClassification) valid() bool {
	switch classification {
	case ReceiptApplied, ReceiptFailed, ReceiptRepairRequired,
		ReceiptRolledForward, ReceiptRolledBack:
		return true
	default:
		return false
	}
}

type ApplyOutcomeCounts struct {
	ApprovedRows          *int32
	CreatedProducts       *int32
	UpdatedListings       *int32
	UpdatedStock          *int32
	StockRebaseExceptions *int32
}

type ReceiptAgreementCounts struct {
	ApprovedRows         int32
	ProductCreated       int32
	ListingUpdated       int32
	ListingFanoutUpdated int32
	StockCreated         int32
	StockUpdated         int32
	PublishedListings    int32
	PublishedStock       int32
}

type ApplyOutcomeRead struct {
	ImportRunID             string
	ImportRunState          ImportRunState
	ImportRunVersion        uint64
	ApplyLedgerID           *string
	ApplyState              *ApplyState
	ApplyLedgerVersion      *uint64
	Counts                  *ApplyOutcomeCounts
	IdentityBindingSetHash  *string
	CatalogPublishRowsHash  *string
	CatalogPublishInputHash *string
	ApplyBeforeHash         *string
	ApplyAfterHash          *string
	CatalogPublishLedgerID  *string
	ReceiptClassification   *ReceiptClassification
	ReceiptBeforeHash       *string
	ReceiptAfterHash        *string
	ReceiptCounts           *ReceiptAgreementCounts
}

// applyOutcomeRawRow preserves SQL NULL independently for every durable fact.
// The postgres adapter is the only producer.
type applyOutcomeRawRow struct {
	importRunID, importRunState string
	importRunVersion            int64
	selectedEvidenceCount       int64
	selectedApplyLedgerCount    int64
	linkedReceiptCount          int64

	applyLedgerID, applyState *string
	applyLedgerVersion        *int64
	approvedRows              *int32
	createdProducts           *int32
	updatedListings           *int32
	updatedStock              *int32
	stockRebaseExceptions     *int32
	identityBindingSetHash    *string
	catalogPublishRowsHash    *string
	catalogPublishInputHash   *string
	applyBeforeHash           *string
	applyAfterHash            *string
	catalogPublishLedgerID    *string

	receiptPublishLedgerID         *string
	receiptApplyLedgerID           *string
	receiptSourceImportRunID       *string
	receiptClassification          *string
	receiptIdentityBindingSetHash  *string
	receiptCatalogPublishInputHash *string
	receiptBeforeHash              *string
	receiptAfterHash               *string
	receiptApprovedRows            *int32
	receiptProductCreated          *int32
	receiptListingUpdated          *int32
	receiptListingFanoutUpdated    *int32
	receiptStockCreated            *int32
	receiptStockUpdated            *int32
	receiptListingRows             *int32
	receiptStockRows               *int32
}

func normalizeApplyOutcomeRead(raw applyOutcomeRawRow) (ApplyOutcomeRead, error) {
	state := ImportRunState(raw.importRunState)
	if normalizeUUIDOrEmpty(raw.importRunID) == "" || !state.Valid() ||
		raw.importRunVersion <= 0 || raw.selectedEvidenceCount < 0 ||
		raw.selectedApplyLedgerCount < 0 || raw.linkedReceiptCount < 0 {
		return ApplyOutcomeRead{}, ErrImportRunStateCorrupt
	}
	out := ApplyOutcomeRead{
		ImportRunID:      strings.ToLower(raw.importRunID),
		ImportRunState:   state,
		ImportRunVersion: uint64(raw.importRunVersion),
	}
	if !raw.validPresentDigests() {
		return ApplyOutcomeRead{}, ErrImportRunStateCorrupt
	}
	if !raw.validPresentIDsAndCounts() {
		return ApplyOutcomeRead{}, ErrImportRunStateCorrupt
	}
	noGeneration := state == ImportRunCreated || state == ImportRunValidating ||
		state == ImportRunPreviewReady || state == ImportRunReviewInProgress ||
		state == ImportRunValidationFailed || state == ImportRunCancelled ||
		state == ImportRunSuperseded
	if noGeneration {
		if raw.selectedEvidenceCount != 0 || raw.selectedApplyLedgerCount != 0 ||
			raw.linkedReceiptCount != 0 || raw.anyApplyFact() || raw.anyReceiptFact() {
			return ApplyOutcomeRead{}, ErrImportRunStateCorrupt
		}
		return out, nil
	}
	if raw.selectedEvidenceCount != 1 || raw.selectedApplyLedgerCount != 1 {
		return ApplyOutcomeRead{}, ErrImportRunStateCorrupt
	}
	ledgerID, ledgerState, ledgerVersion, err := raw.requiredLedger()
	if err != nil {
		return ApplyOutcomeRead{}, err
	}
	out.ApplyLedgerID, out.ApplyState, out.ApplyLedgerVersion = &ledgerID, &ledgerState, &ledgerVersion

	switch state {
	case ImportRunApprovalRevoked:
		if ledgerState != ApplyStateApprovalRevoked || raw.linkedReceiptCount != 0 ||
			raw.anyReceiptFact() || !raw.requiredBindingFacts() ||
			raw.anyForbiddenNonterminalFact() {
			return ApplyOutcomeRead{}, ErrImportRunStateCorrupt
		}
	case ImportRunApproved, ImportRunApplying:
		if ledgerState != ApplyStatePending || raw.linkedReceiptCount != 0 ||
			raw.anyReceiptFact() || !raw.requiredBindingFacts() ||
			raw.anyForbiddenNonterminalFact() {
			return ApplyOutcomeRead{}, ErrImportRunStateCorrupt
		}
	case ImportRunApplied:
		if ledgerState != ApplyStateApplied && ledgerState != ApplyStateRolledForward {
			return ApplyOutcomeRead{}, ErrImportRunStateCorrupt
		}
		if raw.linkedReceiptCount != 1 || !raw.requiredTerminalApplyFacts() {
			return ApplyOutcomeRead{}, ErrImportRunStateCorrupt
		}
		if err := raw.populateAndVerifyReceipt(&out, ledgerState); err != nil {
			return ApplyOutcomeRead{}, err
		}
	case ImportRunApplyFailed:
		if ledgerState != ApplyStateFailed || raw.linkedReceiptCount > 1 {
			return ApplyOutcomeRead{}, ErrImportRunStateCorrupt
		}
		if raw.linkedReceiptCount == 1 {
			if err := raw.populateFailureReceipt(&out, ReceiptFailed, ReceiptRolledBack); err != nil {
				return ApplyOutcomeRead{}, err
			}
		} else if raw.anyReceiptFact() {
			return ApplyOutcomeRead{}, ErrImportRunStateCorrupt
		}
	case ImportRunRepairRequired:
		if ledgerState != ApplyStateRepairRequired || raw.linkedReceiptCount > 1 {
			return ApplyOutcomeRead{}, ErrImportRunStateCorrupt
		}
		if raw.linkedReceiptCount == 1 {
			if err := raw.populateFailureReceipt(&out, ReceiptRepairRequired, ReceiptFailed, ReceiptRolledBack); err != nil {
				return ApplyOutcomeRead{}, err
			}
		} else if raw.anyReceiptFact() {
			return ApplyOutcomeRead{}, ErrImportRunStateCorrupt
		}
	default:
		return ApplyOutcomeRead{}, ErrImportRunStateCorrupt
	}
	raw.copyOptionalApplyFacts(&out)
	raw.copyOptionalApplyCounts(&out)
	return out, nil
}

func (raw applyOutcomeRawRow) requiredLedger() (string, ApplyState, uint64, error) {
	if raw.applyLedgerID == nil || raw.applyState == nil || raw.applyLedgerVersion == nil ||
		normalizeUUIDOrEmpty(*raw.applyLedgerID) == "" || *raw.applyLedgerVersion <= 0 {
		return "", "", 0, ErrImportRunStateCorrupt
	}
	state := ApplyState(*raw.applyState)
	if !state.valid() {
		return "", "", 0, ErrImportRunStateCorrupt
	}
	return strings.ToLower(*raw.applyLedgerID), state, uint64(*raw.applyLedgerVersion), nil
}

func (raw applyOutcomeRawRow) requiredBindingFacts() bool {
	return validOptionalDigest(raw.identityBindingSetHash, true) &&
		validOptionalDigest(raw.catalogPublishRowsHash, true) &&
		raw.approvedRows != nil && *raw.approvedRows >= 0
}

func (raw applyOutcomeRawRow) requiredTerminalApplyFacts() bool {
	return raw.requiredBindingFacts() &&
		validOptionalDigest(raw.catalogPublishInputHash, true) &&
		validOptionalDigest(raw.applyBeforeHash, true) &&
		validOptionalDigest(raw.applyAfterHash, true) &&
		raw.catalogPublishLedgerID != nil && normalizeUUIDOrEmpty(*raw.catalogPublishLedgerID) != "" &&
		raw.createdProducts != nil && *raw.createdProducts >= 0 &&
		raw.updatedListings != nil && *raw.updatedListings >= 0 &&
		raw.updatedStock != nil && *raw.updatedStock >= 0 &&
		raw.stockRebaseExceptions != nil && *raw.stockRebaseExceptions >= 0
}

func (raw applyOutcomeRawRow) populateAndVerifyReceipt(out *ApplyOutcomeRead, ledgerState ApplyState) error {
	classification := ReceiptApplied
	if ledgerState == ApplyStateRolledForward {
		classification = ReceiptRolledForward
	}
	if err := raw.populateFailureReceipt(out, classification); err != nil {
		return err
	}
	if raw.receiptIdentityBindingSetHash == nil ||
		raw.receiptCatalogPublishInputHash == nil ||
		raw.receiptBeforeHash == nil || raw.receiptAfterHash == nil ||
		*raw.receiptIdentityBindingSetHash != *raw.identityBindingSetHash ||
		*raw.receiptCatalogPublishInputHash != *raw.catalogPublishInputHash ||
		*raw.receiptBeforeHash != *raw.applyBeforeHash ||
		*raw.receiptAfterHash != *raw.applyAfterHash ||
		raw.receiptApprovedRows == nil || *raw.receiptApprovedRows != *raw.approvedRows ||
		raw.receiptProductCreated == nil || *raw.receiptProductCreated != *raw.createdProducts ||
		raw.receiptListingUpdated == nil || raw.receiptListingFanoutUpdated == nil ||
		*raw.receiptListingUpdated+*raw.receiptListingFanoutUpdated != *raw.updatedListings ||
		raw.receiptStockCreated == nil || raw.receiptStockUpdated == nil ||
		*raw.receiptStockCreated+*raw.receiptStockUpdated != *raw.updatedStock ||
		raw.receiptListingRows == nil || *raw.receiptListingRows < 0 ||
		raw.receiptStockRows == nil || *raw.receiptStockRows < 0 {
		return ErrImportRunStateCorrupt
	}
	out.Counts = &ApplyOutcomeCounts{
		ApprovedRows: copyInt32(raw.approvedRows), CreatedProducts: copyInt32(raw.createdProducts),
		UpdatedListings: copyInt32(raw.updatedListings), UpdatedStock: copyInt32(raw.updatedStock),
		StockRebaseExceptions: copyInt32(raw.stockRebaseExceptions),
	}
	out.ReceiptCounts = &ReceiptAgreementCounts{
		ApprovedRows: *raw.receiptApprovedRows, ProductCreated: *raw.receiptProductCreated,
		ListingUpdated: *raw.receiptListingUpdated, ListingFanoutUpdated: *raw.receiptListingFanoutUpdated,
		StockCreated: *raw.receiptStockCreated, StockUpdated: *raw.receiptStockUpdated,
		PublishedListings: *raw.receiptListingRows, PublishedStock: *raw.receiptStockRows,
	}
	return nil
}

func (raw applyOutcomeRawRow) populateFailureReceipt(out *ApplyOutcomeRead, allowed ...ReceiptClassification) error {
	if raw.receiptPublishLedgerID == nil || raw.receiptApplyLedgerID == nil ||
		raw.receiptSourceImportRunID == nil || raw.receiptClassification == nil ||
		normalizeUUIDOrEmpty(*raw.receiptPublishLedgerID) == "" ||
		normalizeUUIDOrEmpty(*raw.receiptApplyLedgerID) == "" ||
		normalizeUUIDOrEmpty(*raw.receiptSourceImportRunID) == "" ||
		raw.applyLedgerID == nil || *raw.receiptApplyLedgerID != *raw.applyLedgerID ||
		*raw.receiptSourceImportRunID != raw.importRunID {
		return ErrImportRunStateCorrupt
	}
	if raw.catalogPublishLedgerID != nil &&
		*raw.receiptPublishLedgerID != *raw.catalogPublishLedgerID {
		return ErrImportRunStateCorrupt
	}
	classification := ReceiptClassification(*raw.receiptClassification)
	ok := false
	for _, candidate := range allowed {
		ok = ok || classification == candidate
	}
	if !ok || !classification.valid() {
		return ErrImportRunStateCorrupt
	}
	out.CatalogPublishLedgerID = copyString(raw.receiptPublishLedgerID)
	out.ReceiptClassification = &classification
	out.ReceiptBeforeHash = copyDigest(raw.receiptBeforeHash)
	out.ReceiptAfterHash = copyDigest(raw.receiptAfterHash)
	return nil
}

func (raw applyOutcomeRawRow) validPresentDigests() bool {
	for _, digest := range []*string{
		raw.identityBindingSetHash, raw.catalogPublishRowsHash,
		raw.catalogPublishInputHash, raw.applyBeforeHash, raw.applyAfterHash,
		raw.receiptIdentityBindingSetHash, raw.receiptCatalogPublishInputHash,
		raw.receiptBeforeHash, raw.receiptAfterHash,
	} {
		if !validOptionalDigest(digest, false) {
			return false
		}
	}
	return true
}

func (raw applyOutcomeRawRow) validPresentIDsAndCounts() bool {
	for _, identifier := range []*string{
		raw.applyLedgerID, raw.catalogPublishLedgerID,
		raw.receiptPublishLedgerID, raw.receiptApplyLedgerID,
		raw.receiptSourceImportRunID,
	} {
		if identifier != nil && normalizeUUIDOrEmpty(*identifier) == "" {
			return false
		}
	}
	for _, count := range []*int32{
		raw.approvedRows, raw.createdProducts, raw.updatedListings,
		raw.updatedStock, raw.stockRebaseExceptions, raw.receiptApprovedRows,
		raw.receiptProductCreated, raw.receiptListingUpdated,
		raw.receiptListingFanoutUpdated, raw.receiptStockCreated,
		raw.receiptStockUpdated, raw.receiptListingRows, raw.receiptStockRows,
	} {
		if count != nil && *count < 0 {
			return false
		}
	}
	return true
}

func (raw applyOutcomeRawRow) copyOptionalApplyFacts(out *ApplyOutcomeRead) {
	out.IdentityBindingSetHash = copyDigest(raw.identityBindingSetHash)
	out.CatalogPublishRowsHash = copyDigest(raw.catalogPublishRowsHash)
	out.CatalogPublishInputHash = copyDigest(raw.catalogPublishInputHash)
	out.ApplyBeforeHash = copyDigest(raw.applyBeforeHash)
	out.ApplyAfterHash = copyDigest(raw.applyAfterHash)
	if raw.catalogPublishLedgerID != nil {
		out.CatalogPublishLedgerID = copyString(raw.catalogPublishLedgerID)
	}
}

func (raw applyOutcomeRawRow) copyOptionalApplyCounts(out *ApplyOutcomeRead) {
	if raw.approvedRows == nil && raw.createdProducts == nil &&
		raw.updatedListings == nil && raw.updatedStock == nil &&
		raw.stockRebaseExceptions == nil {
		return
	}
	out.Counts = &ApplyOutcomeCounts{
		ApprovedRows: copyInt32(raw.approvedRows), CreatedProducts: copyInt32(raw.createdProducts),
		UpdatedListings: copyInt32(raw.updatedListings), UpdatedStock: copyInt32(raw.updatedStock),
		StockRebaseExceptions: copyInt32(raw.stockRebaseExceptions),
	}
}

func (raw applyOutcomeRawRow) anyForbiddenNonterminalFact() bool {
	return raw.createdProducts != nil || raw.updatedListings != nil ||
		raw.updatedStock != nil || raw.stockRebaseExceptions != nil ||
		raw.applyBeforeHash != nil || raw.applyAfterHash != nil ||
		raw.catalogPublishLedgerID != nil
}

func (raw applyOutcomeRawRow) anyApplyFact() bool {
	return raw.applyLedgerID != nil || raw.applyState != nil || raw.applyLedgerVersion != nil ||
		raw.approvedRows != nil || raw.createdProducts != nil || raw.updatedListings != nil ||
		raw.updatedStock != nil || raw.stockRebaseExceptions != nil ||
		raw.identityBindingSetHash != nil || raw.catalogPublishRowsHash != nil ||
		raw.catalogPublishInputHash != nil || raw.applyBeforeHash != nil ||
		raw.applyAfterHash != nil || raw.catalogPublishLedgerID != nil
}

func (raw applyOutcomeRawRow) anyReceiptFact() bool {
	return raw.receiptPublishLedgerID != nil || raw.receiptApplyLedgerID != nil ||
		raw.receiptSourceImportRunID != nil || raw.receiptClassification != nil ||
		raw.receiptIdentityBindingSetHash != nil || raw.receiptCatalogPublishInputHash != nil ||
		raw.receiptBeforeHash != nil || raw.receiptAfterHash != nil ||
		raw.receiptApprovedRows != nil || raw.receiptProductCreated != nil ||
		raw.receiptListingUpdated != nil || raw.receiptListingFanoutUpdated != nil ||
		raw.receiptStockCreated != nil || raw.receiptStockUpdated != nil ||
		raw.receiptListingRows != nil || raw.receiptStockRows != nil
}

func validOptionalDigest(value *string, required bool) bool {
	if value == nil {
		return !required
	}
	return validSHA256Digest(*value)
}

func copyDigest(value *string) *string {
	if value == nil || !validSHA256Digest(*value) {
		return nil
	}
	copied := *value
	return &copied
}

func copyString(value *string) *string {
	if value == nil {
		return nil
	}
	copied := strings.ToLower(*value)
	return &copied
}

func copyInt32(value *int32) *int32 {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}

func normalizeUUIDOrEmpty(value string) string {
	normalized, err := normalizeUUID("uuid", value)
	if err != nil {
		return ""
	}
	return normalized
}
