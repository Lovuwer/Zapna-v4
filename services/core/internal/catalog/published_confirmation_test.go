package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	coredb "github.com/zapna/core/internal/db"
)

const confirmationTestRunID = "11111111-1111-4111-8111-111111111111"

type confirmationOutcomeReader struct {
	outcome ApplyOutcomeRead
	err     error
	query   ApplyOutcomeReadQuery
}

func (r *confirmationOutcomeReader) Read(_ context.Context, query ApplyOutcomeReadQuery) (ApplyOutcomeRead, error) {
	r.query = query
	if r.err != nil {
		return ApplyOutcomeRead{}, r.err
	}
	return r.outcome, nil
}

type confirmationLineageReader struct {
	counts coredb.PublishedSourceLineageCounts
	err    error
	params coredb.CountPublishedSourceLineageParams
	calls  int
}

func (r *confirmationLineageReader) CountPublishedSourceLineage(_ context.Context, params coredb.CountPublishedSourceLineageParams) (coredb.PublishedSourceLineageCounts, error) {
	r.calls++
	r.params = params
	if r.err != nil {
		return coredb.PublishedSourceLineageCounts{}, r.err
	}
	return r.counts, nil
}

func confirmationTestSession(outcome ApplyOutcomeRead, lineage coredb.PublishedSourceLineageCounts) (*PublishedConfirmationReadSession, *confirmationOutcomeReader, *confirmationLineageReader) {
	outcomeReader := &confirmationOutcomeReader{outcome: outcome}
	lineageReader := &confirmationLineageReader{counts: lineage}
	return &PublishedConfirmationReadSession{outcome: outcomeReader, queries: lineageReader, scope: PublishedReadScope{
		TenantID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", StoreID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", OutletID: "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
	}}, outcomeReader, lineageReader
}

func TestPublishedImportConfirmationStateMatrix(t *testing.T) {
	for _, state := range []PublishedConfirmationImportRunState{
		ConfirmationImportRunCreated, ConfirmationImportRunValidating, ConfirmationImportRunPreviewReady,
		ConfirmationImportRunReviewInProgress, ConfirmationImportRunValidationFailed, ConfirmationImportRunCancelled,
		ConfirmationImportRunSuperseded,
	} {
		session, _, lineage := confirmationTestSession(ApplyOutcomeRead{
			ImportRunID: confirmationTestRunID, ImportRunState: string(state), ImportRunVersion: 3,
		}, coredb.PublishedSourceLineageCounts{ListingCount: 99, StockCount: 99})
		got, err := session.Read(context.Background(), ApplyOutcomeReadQuery{ImportRunID: strings.ToUpper(confirmationTestRunID)})
		if err != nil || got.ConfirmationState != ConfirmationStateNotApplied || got.ProjectionState != ProjectionStateNotObserved || got.Counts != nil {
			t.Fatalf("state %s: got=%#v err=%v", state, got, err)
		}
		if lineage.calls != 0 {
			t.Fatalf("state %s counted lineage %d times", state, lineage.calls)
		}
	}
}

func TestPublishedConfirmationPendingAndRevokedPresence(t *testing.T) {
	for _, test := range []struct {
		name       string
		runState   PublishedConfirmationImportRunState
		applyState PublishedConfirmationApplyState
		confirm    ConfirmationState
	}{
		{name: "pending", runState: ConfirmationImportRunApproved, applyState: ConfirmationApplyPending, confirm: ConfirmationStatePending},
		{name: "applying", runState: ConfirmationImportRunApplying, applyState: ConfirmationApplyPending, confirm: ConfirmationStatePending},
		{name: "revoked", runState: ConfirmationImportRunApprovalRevoked, applyState: ConfirmationApplyApprovalRevoked, confirm: ConfirmationStateNotApplied},
	} {
		t.Run(test.name, func(t *testing.T) {
			applyID := "22222222-2222-4222-8222-222222222222"
			applyState := string(test.applyState)
			version := uint64(2)
			approved := int32(4)
			session, _, lineage := confirmationTestSession(ApplyOutcomeRead{
				ImportRunID: confirmationTestRunID, ImportRunState: string(test.runState), ImportRunVersion: 4,
				ApplyLedgerID: &applyID, ApplyState: &applyState, ApplyLedgerVersion: &version,
				Counts: &ApplyOutcomeCounts{ApprovedRows: &approved}, CatalogPublishInputHash: digest("1"),
			}, coredb.PublishedSourceLineageCounts{ListingCount: 9, StockCount: 9})
			got, err := session.Read(context.Background(), ApplyOutcomeReadQuery{ImportRunID: confirmationTestRunID})
			if err != nil || got.ConfirmationState != test.confirm || got.ApplyState == nil || *got.ApplyState != test.applyState ||
				got.Counts == nil || got.Counts.ApprovedRows == nil || *got.Counts.ApprovedRows != approved || lineage.calls != 0 {
				t.Fatalf("got=%#v err=%v lineage_calls=%d", got, err, lineage.calls)
			}
		})
	}
}

func TestPublishedConfirmationConfirmedProjectionMatrix(t *testing.T) {
	for _, test := range []struct {
		name           string
		listing, stock int64
		projection     ProjectionState
	}{
		{name: "current", listing: 2, stock: 3, projection: ProjectionStateCurrent},
		{name: "partial", listing: 2, stock: 0, projection: ProjectionStatePartiallySuperseded},
		{name: "superseded", listing: 0, stock: 0, projection: ProjectionStateSuperseded},
	} {
		t.Run(test.name, func(t *testing.T) {
			session, _, lineage := confirmationTestSession(confirmedConfirmationOutcome(), coredb.PublishedSourceLineageCounts{ListingCount: test.listing, StockCount: test.stock})
			got, err := session.Read(context.Background(), ApplyOutcomeReadQuery{ImportRunID: confirmationTestRunID})
			if err != nil || got.ConfirmationState != ConfirmationStateConfirmed || got.ProjectionState != test.projection ||
				got.Counts == nil || got.Counts.ObservedCurrentListings == nil || got.Counts.ObservedCurrentStock == nil || lineage.calls != 1 {
				t.Fatalf("got=%#v err=%v lineage_calls=%d", got, err, lineage.calls)
			}
		})
	}
}

func TestPublishedConfirmationRejectsAgreementAndLineageOverflow(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*ApplyOutcomeRead)
		lineage coredb.PublishedSourceLineageCounts
	}{
		{name: "before hash mismatch", mutate: func(outcome *ApplyOutcomeRead) { outcome.ReceiptBeforeHash = digest("9") }, lineage: coredb.PublishedSourceLineageCounts{ListingCount: 2, StockCount: 3}},
		{name: "mutation count mismatch", mutate: func(outcome *ApplyOutcomeRead) { *outcome.Counts.UpdatedStock = *outcome.Counts.UpdatedStock + 1 }, lineage: coredb.PublishedSourceLineageCounts{ListingCount: 2, StockCount: 3}},
		{name: "lineage exceeds receipt", mutate: func(*ApplyOutcomeRead) {}, lineage: coredb.PublishedSourceLineageCounts{ListingCount: 3, StockCount: 3}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			outcome := confirmedConfirmationOutcome()
			test.mutate(&outcome)
			session, _, _ := confirmationTestSession(outcome, test.lineage)
			if _, err := session.Read(context.Background(), ApplyOutcomeReadQuery{ImportRunID: confirmationTestRunID}); !errors.Is(err, ErrPublishedConfirmationDependency) {
				t.Fatalf("err=%v, want dependency_unready", err)
			}
		})
	}
}

func TestPublishedConfirmationFailureStatesNeverConfirm(t *testing.T) {
	for _, test := range []struct {
		runState   PublishedConfirmationImportRunState
		applyState PublishedConfirmationApplyState
		confirm    ConfirmationState
	}{
		{runState: ConfirmationImportRunApplyFailed, applyState: ConfirmationApplyFailed, confirm: ConfirmationStateFailed},
		{runState: ConfirmationImportRunRepairRequired, applyState: ConfirmationApplyRepairRequired, confirm: ConfirmationStateRepairRequired},
	} {
		applyID := "22222222-2222-4222-8222-222222222222"
		applyState := string(test.applyState)
		version := uint64(2)
		session, _, lineage := confirmationTestSession(ApplyOutcomeRead{
			ImportRunID: confirmationTestRunID, ImportRunState: string(test.runState), ImportRunVersion: 5,
			ApplyLedgerID: &applyID, ApplyState: &applyState, ApplyLedgerVersion: &version,
		}, coredb.PublishedSourceLineageCounts{ListingCount: 1, StockCount: 1})
		got, err := session.Read(context.Background(), ApplyOutcomeReadQuery{ImportRunID: confirmationTestRunID})
		if err != nil || got.ConfirmationState != test.confirm || got.ProjectionState != ProjectionStateNotObserved || lineage.calls != 0 {
			t.Fatalf("got=%#v err=%v lineage_calls=%d", got, err, lineage.calls)
		}
	}
}

func TestPublishedConfirmationCancellationAndTelemetryRedaction(t *testing.T) {
	session, _, _ := confirmationTestSession(confirmedConfirmationOutcome(), coredb.PublishedSourceLineageCounts{ListingCount: 2, StockCount: 3})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := session.Read(ctx, ApplyOutcomeReadQuery{ImportRunID: confirmationTestRunID}); !errors.Is(err, context.Canceled) {
		t.Fatalf("err=%v, want context cancellation", err)
	}
	got, err := session.Read(context.Background(), ApplyOutcomeReadQuery{ImportRunID: confirmationTestRunID})
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "sha256:") || strings.Contains(string(encoded), "actor") || strings.Contains(string(encoded), "source") {
		t.Fatalf("response leaks internal facts: %s", encoded)
	}
}

func TestPublishedConfirmationGuardRequiredAndDeniesBeforeDependencyLookup(t *testing.T) {
	scope := PublishedReadScope{
		TenantID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", StoreID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
		OutletID: "cccccccc-cccc-4ccc-8ccc-cccccccccccc", RequestID: "request", ActorID: "actor",
	}
	called := false
	binder := func(context.Context, coredb.Tx, PublishedReadScope) (PublishedConfirmationApplyOutcomeReadSession, error) {
		called = true
		return nil, nil
	}
	if _, err := BindPublishedConfirmationRead(context.Background(), nil, scope, binder, DefaultCatalogGuardSnapshot()); !errors.Is(err, ErrPublishedConfirmationFeatureDisabled) {
		t.Fatalf("err=%v, want feature disabled", err)
	}
	if called {
		t.Fatal("guard denial reached the outcome dependency")
	}
	if _, err := BindPublishedConfirmationRead(context.Background(), nil, scope, binder, enabledPublishedConfirmationGuards()); !errors.Is(err, ErrPublishedConfirmationDependency) {
		t.Fatalf("missing transaction err=%v, want dependency_unready", err)
	}
}

func TestPublishedConfirmationRejectsMalformedDurableFacts(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*ApplyOutcomeRead)
	}{
		{name: "ledger id", mutate: func(outcome *ApplyOutcomeRead) { value := "not-a-uuid"; outcome.ApplyLedgerID = &value }},
		{name: "digest", mutate: func(outcome *ApplyOutcomeRead) {
			value := "sha256:" + strings.Repeat("g", 64)
			outcome.ApplyBeforeHash = &value
		}},
		{name: "noncanonical receipt state", mutate: func(outcome *ApplyOutcomeRead) { value := " APPLIED "; outcome.ReceiptClassification = &value }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			outcome := confirmedConfirmationOutcome()
			test.mutate(&outcome)
			session, _, _ := confirmationTestSession(outcome, coredb.PublishedSourceLineageCounts{ListingCount: 2, StockCount: 3})
			if _, err := session.Read(context.Background(), ApplyOutcomeReadQuery{ImportRunID: confirmationTestRunID}); !errors.Is(err, ErrPublishedConfirmationDependency) {
				t.Fatalf("err=%v, want dependency_unready", err)
			}
		})
	}
}

func confirmedConfirmationOutcome() ApplyOutcomeRead {
	applyID := "22222222-2222-4222-8222-222222222222"
	applyState := string(ConfirmationApplyApplied)
	applyVersion := uint64(2)
	ledgerID := "33333333-3333-4333-8333-333333333333"
	classification := "applied"
	approved, products, listings, stock, exceptions := int32(5), int32(2), int32(3), int32(4), int32(0)
	return ApplyOutcomeRead{
		ImportRunID: confirmationTestRunID, ImportRunState: string(ConfirmationImportRunApplied), ImportRunVersion: 8,
		ApplyLedgerID: &applyID, ApplyState: &applyState, ApplyLedgerVersion: &applyVersion,
		Counts:                 &ApplyOutcomeCounts{ApprovedRows: &approved, CreatedProducts: &products, UpdatedListings: &listings, UpdatedStock: &stock, StockRebaseExceptions: &exceptions},
		IdentityBindingSetHash: digest("1"), CatalogPublishRowsHash: digest("2"), CatalogPublishInputHash: digest("3"),
		ApplyBeforeHash: digest("4"), ApplyAfterHash: digest("5"), CatalogPublishLedgerID: &ledgerID,
		ReceiptClassification: &classification, ReceiptBeforeHash: digest("4"), ReceiptAfterHash: digest("5"),
		ReceiptCounts: &ReceiptAgreementCounts{ApprovedRows: 5, ProductCreated: 2, ListingUpdated: 2, ListingFanoutUpdated: 1, StockCreated: 1, StockUpdated: 3, PublishedListings: 2, PublishedStock: 3},
	}
}

func digest(s string) *string {
	value := "sha256:" + strings.Repeat(s, 64)[:64]
	return &value
}

func enabledPublishedConfirmationGuards() CatalogGuardSnapshot {
	return CatalogGuardSnapshot{SnapshotAvailable: true, PublishedReadsEnabled: true, SecurityBoundaryInvariant: true}
}
