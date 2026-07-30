package catalog

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
)

func TestPublishAmbiguousCommitRecoveryCASPreservesSingleLedgerAndMutations(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	store.SetApprovedPublish(testApprovedPublishRecord(request))
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      &audit.MemoryWriter{},
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})
	response := serveCatalogPublish(t, handler, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("publish status = %d, want 202: %s", response.Code, response.Body.String())
	}
	original := store.Ledgers()
	if len(original) != 1 || original[0].Classification != PublishClassificationApplied {
		t.Fatalf("initial publish ledger = %#v, want one applied ledger", original)
	}
	initialProductRows := len(store.products)
	initialListingRows := len(store.listings)
	initialStockRows := len(store.stocks)
	unprovenEvidence := PublishRecoveryEvidence{
		Scope: PublishApplyScope{
			TenantID:  publishTenantID,
			StoreID:   publishStoreID,
			OutletID:  publishOutletID,
			RequestID: publishRequestID,
			ActorID:   publishActorID,
		},
		PublishLedgerID: publishLedgerID,
		StoredResponse: idempotency.StoredResponseCompletion{
			TenantID:       publishTenantID,
			Scope:          "catalog.publish.apply.v1",
			Key:            publishReplayToken,
			RequestHash:    request.ApprovedEvidenceHash,
			ResponseStatus: http.StatusAccepted,
			ResponseBody:   response.Body.Bytes(),
		},
	}
	evidence, ok := publishRecoveryEvidenceFromFailure(
		unprovenEvidence.Scope,
		unprovenEvidence.PublishLedgerID,
		unprovenEvidence.StoredResponse,
		newPublishCommitAcknowledgementError(errors.New("commit acknowledgement lost")),
	)
	if !ok {
		t.Fatal("commit acknowledgement failure did not mint recovery evidence")
	}
	recovery := NewPublishRecoveryService(store, fixedPublishNow)

	marked, err := recovery.MarkAmbiguousCommit(context.Background(), evidence)
	if err != nil {
		t.Fatalf("mark ambiguous commit: %v", err)
	}
	if marked.Classification != PublishClassificationRepairRequired {
		t.Fatalf("marked classification = %q, want repair_required", marked.Classification)
	}
	repairIdentity := PublishRecoveryIdentity(evidence)
	repairAudits := 0
	for _, entry := range store.AuditEntries() {
		if entry.Action == "catalog.publish.repair_required" {
			repairAudits++
			if entry.SafeNew["recovery_identity"] != repairIdentity {
				t.Fatalf("repair recovery identity = %#v, want %q", entry.SafeNew, repairIdentity)
			}
		}
	}
	if repairAudits != 1 {
		t.Fatalf("repair audit count = %d, want 1", repairAudits)
	}

	recovered, err := recovery.Recover(context.Background(), evidence)
	if err != nil {
		t.Fatalf("recover ambiguous commit: %v", err)
	}
	if recovered.Classification != PublishClassificationApplied {
		t.Fatalf("recovered classification = %q, want applied", recovered.Classification)
	}
	ledgers := store.Ledgers()
	if len(ledgers) != 1 {
		t.Fatalf("recovery ledgers = %#v, want same single ledger", ledgers)
	}
	if ledgers[0].PublishLedgerID != original[0].PublishLedgerID ||
		ledgers[0].BeforeHash != original[0].BeforeHash ||
		ledgers[0].AfterHash != original[0].AfterHash ||
		ledgers[0].ApprovedRowCount != original[0].ApprovedRowCount ||
		ledgers[0].ListingFanoutUpdatedCount != original[0].ListingFanoutUpdatedCount {
		t.Fatalf("recovery mutated fenced ledger facts: before=%#v after=%#v", original[0], ledgers[0])
	}
	if len(store.products) != initialProductRows ||
		len(store.listings) != initialListingRows ||
		len(store.stocks) != initialStockRows {
		t.Fatalf(
			"recovery repeated catalog mutations products=%d/%d listings=%d/%d stocks=%d/%d",
			len(store.products), initialProductRows,
			len(store.listings), initialListingRows,
			len(store.stocks), initialStockRows,
		)
	}
	if !bytes.Equal(evidence.StoredResponse.ResponseBody, response.Body.Bytes()) {
		t.Fatal("test evidence response bytes changed")
	}
	if _, err := recovery.Recover(context.Background(), evidence); err != nil {
		t.Fatalf("idempotent recovery: %v", err)
	}
	badEvidence := evidence
	badEvidence.StoredResponse.ResponseBody = append([]byte(nil), evidence.StoredResponse.ResponseBody...)
	badEvidence.StoredResponse.ResponseBody[len(badEvidence.StoredResponse.ResponseBody)-2] ^= 1
	if _, err := recovery.MarkAmbiguousCommit(context.Background(), badEvidence); !errors.Is(err, ErrPublishRecoveryProofMismatch) {
		t.Fatalf("mismatched replay proof error = %v, want %v", err, ErrPublishRecoveryProofMismatch)
	}
	if got := store.Ledgers(); len(got) != 1 || got[0].Classification != PublishClassificationApplied {
		t.Fatalf("mismatched replay changed ledger = %#v", got)
	}
	repairAudits = 0
	for _, entry := range store.AuditEntries() {
		if entry.Action == "catalog.publish.repair_required" {
			repairAudits++
		}
	}
	if repairAudits != 1 {
		t.Fatalf("idempotent recovery/mismatched proof repair audits = %d, want 1", repairAudits)
	}
}
