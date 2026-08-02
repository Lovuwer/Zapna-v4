package catalogimport

import (
	"errors"
	"testing"
)

const (
	outcomeRunID     = "11111111-1111-4111-8111-111111111111"
	outcomeApplyID   = "22222222-2222-4222-8222-222222222222"
	outcomeReceiptID = "33333333-3333-4333-8333-333333333333"
	outcomeDigest    = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
)

func TestApplyOutcomeStateMatrix(t *testing.T) {
	t.Parallel()
	for _, state := range []ImportRunState{
		ImportRunCreated, ImportRunValidating, ImportRunPreviewReady,
		ImportRunReviewInProgress, ImportRunValidationFailed,
		ImportRunCancelled, ImportRunSuperseded,
	} {
		state := state
		t.Run(string(state), func(t *testing.T) {
			result, err := normalizeApplyOutcomeRead(applyOutcomeRawRow{
				importRunID: outcomeRunID, importRunState: string(state), importRunVersion: 1,
			})
			if err != nil || result.ImportRunState != state || result.ApplyLedgerID != nil {
				t.Fatalf("normalize state=%s result=%+v err=%v", state, result, err)
			}
		})
	}

	pending := applyOutcomePendingRaw(ImportRunApproved)
	result, err := normalizeApplyOutcomeRead(pending)
	if err != nil || result.ApplyState == nil || *result.ApplyState != ApplyStatePending ||
		result.Counts == nil || result.Counts.ApprovedRows == nil ||
		*result.Counts.ApprovedRows != 5 || result.Counts.CreatedProducts != nil ||
		result.ReceiptCounts != nil {
		t.Fatalf("normalize pending result=%+v err=%v", result, err)
	}
	for _, test := range []struct {
		runState ImportRunState
		apply    ApplyState
	}{
		{ImportRunApplying, ApplyStatePending},
		{ImportRunApprovalRevoked, ApplyStateApprovalRevoked},
		{ImportRunApplyFailed, ApplyStateFailed},
		{ImportRunRepairRequired, ApplyStateRepairRequired},
	} {
		row := applyOutcomePendingRaw(test.runState)
		*row.applyState = string(test.apply)
		result, err := normalizeApplyOutcomeRead(row)
		if err != nil || result.ApplyState == nil || *result.ApplyState != test.apply ||
			result.ReceiptClassification != nil {
			t.Fatalf("normalize state=%s result=%+v err=%v", test.runState, result, err)
		}
	}

	applied := applyOutcomeAppliedRaw()
	result, err = normalizeApplyOutcomeRead(applied)
	if err != nil || result.Counts == nil || result.ReceiptCounts == nil ||
		result.Counts.UpdatedListings == nil || *result.Counts.UpdatedListings != 7 ||
		result.Counts.UpdatedStock == nil || *result.Counts.UpdatedStock != 9 ||
		result.ReceiptCounts.PublishedListings != 11 || result.ReceiptCounts.PublishedStock != 13 {
		t.Fatalf("normalize applied result=%+v err=%v", result, err)
	}
	*applied.applyState = string(ApplyStateRolledForward)
	*applied.receiptClassification = string(ReceiptRolledForward)
	result, err = normalizeApplyOutcomeRead(applied)
	if err != nil || result.ApplyState == nil || *result.ApplyState != ApplyStateRolledForward ||
		result.ReceiptClassification == nil || *result.ReceiptClassification != ReceiptRolledForward {
		t.Fatalf("normalize rolled-forward result=%+v err=%v", result, err)
	}
}

func TestApplyOutcomeRejectsCardinalityPresenceAndAgreementMismatches(t *testing.T) {
	t.Parallel()
	cases := map[string]func(*applyOutcomeRawRow){
		"duplicate evidence": func(row *applyOutcomeRawRow) { row.selectedEvidenceCount = 2 },
		"duplicate ledger":   func(row *applyOutcomeRawRow) { row.selectedApplyLedgerCount = 2 },
		"duplicate receipt":  func(row *applyOutcomeRawRow) { row.linkedReceiptCount = 2 },
		"missing receipt":    func(row *applyOutcomeRawRow) { row.linkedReceiptCount = 0 },
		"wrong receipt run": func(row *applyOutcomeRawRow) {
			row.receiptSourceImportRunID = outcomeString("44444444-4444-4444-8444-444444444444")
		},
		"wrong receipt ledger": func(row *applyOutcomeRawRow) {
			row.receiptApplyLedgerID = outcomeString("44444444-4444-4444-8444-444444444444")
		},
		"identity hash mismatch": func(row *applyOutcomeRawRow) {
			row.receiptIdentityBindingSetHash = outcomeString("sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
		},
		"input hash mismatch": func(row *applyOutcomeRawRow) {
			row.receiptCatalogPublishInputHash = outcomeString("sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
		},
		"before hash mismatch": func(row *applyOutcomeRawRow) {
			row.receiptBeforeHash = outcomeString("sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
		},
		"after hash mismatch": func(row *applyOutcomeRawRow) {
			row.receiptAfterHash = outcomeString("sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
		},
		"approved count mismatch": func(row *applyOutcomeRawRow) { row.receiptApprovedRows = outcomeInt32(99) },
		"product count mismatch":  func(row *applyOutcomeRawRow) { row.receiptProductCreated = outcomeInt32(99) },
		"listing formula mismatch": func(row *applyOutcomeRawRow) {
			row.receiptListingFanoutUpdated = outcomeInt32(99)
		},
		"stock formula mismatch": func(row *applyOutcomeRawRow) {
			row.receiptStockUpdated = outcomeInt32(99)
		},
		"negative count": func(row *applyOutcomeRawRow) { row.receiptListingRows = outcomeInt32(-1) },
		"malformed hash": func(row *applyOutcomeRawRow) {
			row.identityBindingSetHash = outcomeString("SHA256:AAAAAAAA")
		},
		"malformed optional apply ledger pointer": func(row *applyOutcomeRawRow) {
			row.catalogPublishLedgerID = outcomeString("not-a-uuid")
		},
		"negative optional apply count": func(row *applyOutcomeRawRow) {
			row.stockRebaseExceptions = outcomeInt32(-1)
		},
	}
	for name, mutate := range cases {
		name, mutate := name, mutate
		t.Run(name, func(t *testing.T) {
			row := applyOutcomeAppliedRaw()
			mutate(&row)
			if _, err := normalizeApplyOutcomeRead(row); !errors.Is(err, ErrImportRunStateCorrupt) {
				t.Fatalf("error=%v want run-state corruption", err)
			}
		})
	}
}

func TestApplyOutcomeRejectsTerminalFactsOnNonterminalGeneration(t *testing.T) {
	t.Parallel()
	cases := map[string]func(*applyOutcomeRawRow){
		"receipt pointer": func(row *applyOutcomeRawRow) {
			row.catalogPublishLedgerID = outcomeString(outcomeReceiptID)
		},
		"before hash":       func(row *applyOutcomeRawRow) { row.applyBeforeHash = outcomeString(outcomeDigest) },
		"after hash":        func(row *applyOutcomeRawRow) { row.applyAfterHash = outcomeString(outcomeDigest) },
		"created products":  func(row *applyOutcomeRawRow) { row.createdProducts = outcomeInt32(1) },
		"updated listings":  func(row *applyOutcomeRawRow) { row.updatedListings = outcomeInt32(1) },
		"updated stock":     func(row *applyOutcomeRawRow) { row.updatedStock = outcomeInt32(1) },
		"rebase exceptions": func(row *applyOutcomeRawRow) { row.stockRebaseExceptions = outcomeInt32(1) },
	}
	for name, mutate := range cases {
		name, mutate := name, mutate
		t.Run(name, func(t *testing.T) {
			row := applyOutcomePendingRaw(ImportRunApplying)
			mutate(&row)
			if _, err := normalizeApplyOutcomeRead(row); !errors.Is(err, ErrImportRunStateCorrupt) {
				t.Fatalf("error=%v want run-state corruption", err)
			}
		})
	}
}

func TestApplyOutcomeFailureAndRepairNeverInferSuccess(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		runState ImportRunState
		apply    ApplyState
		receipt  ReceiptClassification
	}{
		{ImportRunApplyFailed, ApplyStateFailed, ReceiptFailed},
		{ImportRunApplyFailed, ApplyStateFailed, ReceiptRolledBack},
		{ImportRunRepairRequired, ApplyStateRepairRequired, ReceiptRepairRequired},
		{ImportRunRepairRequired, ApplyStateRepairRequired, ReceiptFailed},
		{ImportRunRepairRequired, ApplyStateRepairRequired, ReceiptRolledBack},
	} {
		row := applyOutcomePendingRaw(test.runState)
		*row.applyState = string(test.apply)
		row.linkedReceiptCount = 1
		row.receiptPublishLedgerID = outcomeString(outcomeReceiptID)
		row.receiptApplyLedgerID = outcomeString(outcomeApplyID)
		row.receiptSourceImportRunID = outcomeString(outcomeRunID)
		row.receiptClassification = outcomeString(string(test.receipt))
		result, err := normalizeApplyOutcomeRead(row)
		if err != nil || result.ReceiptClassification == nil || result.Counts == nil ||
			result.Counts.ApprovedRows == nil || *result.Counts.ApprovedRows != 5 ||
			result.Counts.CreatedProducts != nil ||
			result.CatalogPublishLedgerID == nil || *result.CatalogPublishLedgerID != outcomeReceiptID {
			t.Fatalf("state=%s result=%+v err=%v", test.runState, result, err)
		}
	}
}

func TestApplyOutcomeRejectsEveryMalformedPresentDigest(t *testing.T) {
	t.Parallel()
	cases := map[string]func(*applyOutcomeRawRow){
		"catalog rows":  func(row *applyOutcomeRawRow) { row.catalogPublishRowsHash = outcomeString("bad") },
		"catalog input": func(row *applyOutcomeRawRow) { row.catalogPublishInputHash = outcomeString("bad") },
		"apply before":  func(row *applyOutcomeRawRow) { row.applyBeforeHash = outcomeString("bad") },
		"apply after":   func(row *applyOutcomeRawRow) { row.applyAfterHash = outcomeString("bad") },
		"receipt identity": func(row *applyOutcomeRawRow) {
			row.receiptIdentityBindingSetHash = outcomeString("bad")
		},
		"receipt input": func(row *applyOutcomeRawRow) {
			row.receiptCatalogPublishInputHash = outcomeString("bad")
		},
		"receipt before": func(row *applyOutcomeRawRow) { row.receiptBeforeHash = outcomeString("bad") },
		"receipt after":  func(row *applyOutcomeRawRow) { row.receiptAfterHash = outcomeString("bad") },
	}
	for name, mutate := range cases {
		name, mutate := name, mutate
		t.Run(name, func(t *testing.T) {
			row := applyOutcomeAppliedRaw()
			mutate(&row)
			if _, err := normalizeApplyOutcomeRead(row); !errors.Is(err, ErrImportRunStateCorrupt) {
				t.Fatalf("error=%v want run-state corruption", err)
			}
		})
	}
}

func applyOutcomePendingRaw(state ImportRunState) applyOutcomeRawRow {
	return applyOutcomeRawRow{
		importRunID: outcomeRunID, importRunState: string(state), importRunVersion: 7,
		selectedEvidenceCount: 1, selectedApplyLedgerCount: 1,
		applyLedgerID: outcomeString(outcomeApplyID), applyState: outcomeString(string(ApplyStatePending)),
		applyLedgerVersion: outcomeInt64(2), approvedRows: outcomeInt32(5),
		identityBindingSetHash: outcomeString(outcomeDigest), catalogPublishRowsHash: outcomeString(outcomeDigest),
	}
}

func applyOutcomeAppliedRaw() applyOutcomeRawRow {
	row := applyOutcomePendingRaw(ImportRunApplied)
	*row.applyState = string(ApplyStateApplied)
	row.linkedReceiptCount = 1
	row.createdProducts, row.updatedListings = outcomeInt32(3), outcomeInt32(7)
	row.updatedStock, row.stockRebaseExceptions = outcomeInt32(9), outcomeInt32(1)
	row.catalogPublishInputHash = outcomeString(outcomeDigest)
	row.applyBeforeHash, row.applyAfterHash = outcomeString(outcomeDigest), outcomeString(outcomeDigest)
	row.catalogPublishLedgerID = outcomeString(outcomeReceiptID)
	row.receiptPublishLedgerID = outcomeString(outcomeReceiptID)
	row.receiptApplyLedgerID = outcomeString(outcomeApplyID)
	row.receiptSourceImportRunID = outcomeString(outcomeRunID)
	row.receiptClassification = outcomeString(string(ReceiptApplied))
	row.receiptIdentityBindingSetHash = outcomeString(outcomeDigest)
	row.receiptCatalogPublishInputHash = outcomeString(outcomeDigest)
	row.receiptBeforeHash, row.receiptAfterHash = outcomeString(outcomeDigest), outcomeString(outcomeDigest)
	row.receiptApprovedRows, row.receiptProductCreated = outcomeInt32(5), outcomeInt32(3)
	row.receiptListingUpdated, row.receiptListingFanoutUpdated = outcomeInt32(4), outcomeInt32(3)
	row.receiptStockCreated, row.receiptStockUpdated = outcomeInt32(4), outcomeInt32(5)
	row.receiptListingRows, row.receiptStockRows = outcomeInt32(11), outcomeInt32(13)
	return row
}

func outcomeString(value string) *string { return &value }
func outcomeInt64(value int64) *int64    { return &value }
func outcomeInt32(value int32) *int32    { return &value }
