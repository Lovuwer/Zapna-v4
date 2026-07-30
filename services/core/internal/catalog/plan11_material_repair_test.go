package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

func TestPlan11MaterialRepairCrossScopeMissesAreIndistinguishable(t *testing.T) {
	if got := problemForMissReason(ListingReadMissWrongStoreOrOutlet); got != string(ProblemListingNotFound) {
		t.Fatalf("detail cross-scope problem = %q, want %q", got, ProblemListingNotFound)
	}
	if got := problemForSnapshotMissReason(SnapshotMissWrongStoreOrOutlet); got != string(ProblemListingNotFound) {
		t.Fatalf("snapshot cross-scope problem = %q, want %q", got, ProblemListingNotFound)
	}

	row := snapshotRowFixture()
	row.StoreID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	store := NewMemorySnapshotDataSource()
	store.SetSnapshot(row)
	err := store.WithTenant(context.Background(), coredb.TenantContext{}, func(ctx context.Context, queries SnapshotQueries) error {
		reason, err := queries.ClassifyCheckoutSnapshotMiss(ctx, coredb.ReadCheckoutListingSnapshotParams{
			TenantID:  row.TenantID,
			StoreID:   publishStoreID,
			OutletID:  row.OutletID,
			ListingID: row.ListingID,
		})
		if err != nil {
			return err
		}
		if reason != SnapshotMissNotFound {
			t.Fatalf("cross-scope classifier = %q, want %q", reason, SnapshotMissNotFound)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("classify cross-scope snapshot: %v", err)
	}

	detail := publishedListing("11111111-bbbb-4bbb-8bbb-111111111111", "Basmati Rice", 10)
	detail.StoreID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	detailResponse := serveCatalogRead(NewPublishedReadHTTPHandler(PublishedReadHTTPConfig{
		DataSource:    &fakePublishedReadStore{detail: detail},
		GuardSnapshot: enabledPublishedReadGuards(),
		ScopeResolver: fixedReadScope(validReadScope()),
		Now:           readTestNow,
	}), http.MethodGet, "/v1/catalog/listings/"+detail.ListingID)
	assertCatalogProblem(t, detailResponse, http.StatusNotFound, string(ProblemListingNotFound))

	snapshot := snapshotRowFixture()
	snapshot.StoreID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	snapshotResponse := serveSnapshot(t, NewSnapshotHTTPHandler(SnapshotHTTPConfig{
		DataSource:    plan11SnapshotRowDataSource{row: snapshot},
		GuardSnapshot: snapshotGuardForTest(),
		ScopeResolver: snapshotScopeResolverForTest(),
		AuditWriter:   &audit.MemoryWriter{},
		Now:           fixedSnapshotNow,
	}), snapshot.ListingID, snapshotRequestFixture(snapshotRowFixture()))
	assertSnapshotProblem(t, snapshotResponse, http.StatusNotFound, string(ProblemListingNotFound))
}

func TestPlan11MaterialRepairV1PublishWireStaysFrozenAndDeepFactsFailClosed(t *testing.T) {
	request := validCatalogPublishRequest()
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal publish request: %v", err)
	}
	const prePlan11Request = `{"store_id":"22222222-2222-4222-8222-222222222222","outlet_id":"33333333-3333-4333-8333-333333333333","source_import_run_id":"44444444-4444-4444-8444-444444444444","approved":true,"approved_evidence_ref":"approval:approval-001","approved_evidence_hash":"sha256:8f305cff636468ccccd20e53aa1d024e0e460867028d6369dcbd51f1c57deb2f","approved_by_actor_id":"55555555-5555-4555-8555-555555555555","approved_at":"2026-07-09T11:59:00Z","rows":[{"category":{"category_id":"66666666-6666-4666-8666-666666666666","display_name":"Staples","sort_order":10,"status":"active"},"product":{"product_id":"77777777-7777-4777-8777-777777777777","display_name":"Basmati Rice","brand":"Zapna","pack_size":"1 kg","unit_of_measure":"kg","barcode":"8901234567890","local_sku":"RICE-001","image_upload_id":"12121212-1212-4121-8121-121212121212","status":"published"},"listing":{"listing_id":"88888888-8888-4888-8888-888888888888","product_id":"77777777-7777-4777-8777-777777777777","category_id":"66666666-6666-4666-8666-666666666666","mrp_paise":12000,"selling_price_paise":9900,"is_orderable":true,"status":"published","version":1},"stock":{"stock_snapshot_id":"99999999-9999-4999-8999-999999999999","listing_id":"88888888-8888-4888-8888-888888888888","quantity_available":"4.000","stock_state":"in_stock","freshness_at":"2026-07-09T11:58:00Z","version":1}}]}`
	if string(body) != prePlan11Request {
		t.Fatalf("pre-Plan11 request bytes changed:\n got: %s\nwant: %s", body, prePlan11Request)
	}
	for _, forbidden := range []string{"catalog_kind", "primary_image_state"} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("pre-Plan12 request exposed %q: %s", forbidden, body)
		}
	}
	responseBody, err := json.Marshal(PublishApplyEnvelope{Data: PublishApplyResponse{
		MutationCounts: PublishMutationCounts{listingFanoutUpdated: 9},
	}})
	if err != nil {
		t.Fatalf("marshal publish response: %v", err)
	}
	const prePlan11Response = `{"data":{"publish_ledger_id":"","source_import_run_id":"","classification":"","before_hash":"","after_hash":"","row_counts":{"category":0,"product":0,"listing":0,"stock":0},"mutation_counts":{"created":{"category":0,"product":0,"listing":0,"stock":0},"updated":{"category":0,"product":0,"listing":0,"stock":0}},"warnings":null,"applied_at":""},"meta":{"request_id":"","served_at":"","api_version":""}}`
	if string(responseBody) != prePlan11Response {
		t.Fatalf("pre-Plan11 response bytes changed:\n got: %s\nwant: %s", responseBody, prePlan11Response)
	}
	if strings.Contains(string(responseBody), "listing_fanout_updated") {
		t.Fatalf("pre-Plan12 response exposed fanout fact: %s", responseBody)
	}

	store := NewMemoryPublishApplyDataSource()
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
	httpRequest := httptest.NewRequest(http.MethodPost, "/v1/internal/catalog/publish", strings.NewReader(string(body)))
	httpRequest.Header.Set("X-Request-ID", publishRequestID)
	httpRequest.Header.Set(idempotency.Header, publishReplayToken)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httpRequest)
	assertPublishProblem(t, response, http.StatusServiceUnavailable, "system.dependency_unready")
	if store.ApplyCount() != 0 {
		t.Fatalf("unwired compatibility facts applied %d transactions", store.ApplyCount())
	}
}

func TestPlan11MaterialRepairRecoveryRequiresOpaqueAmbiguousOutcomeProof(t *testing.T) {
	request := validCatalogPublishRequest()
	completion := idempotency.StoredResponseCompletion{
		TenantID:       publishTenantID,
		Scope:          "catalog.publish.apply.v1",
		Key:            publishReplayToken,
		RequestHash:    request.ApprovedEvidenceHash,
		ResponseStatus: http.StatusAccepted,
		ResponseBody:   []byte(`{"data":{"classification":"applied"}}`),
	}
	scope, _ := testPublishScopeResolver(nil)
	knownSuccess := PublishRecoveryEvidence{
		Scope:           scope,
		PublishLedgerID: publishLedgerID,
		StoredResponse:  completion,
	}
	if err := validatePublishRecoveryEvidence(knownSuccess); !errors.Is(err, ErrPublishRecoveryEvidenceInvalid) {
		t.Fatalf("known-success evidence error = %v, want invalid opaque proof", err)
	}
	if _, ok := publishRecoveryEvidenceFromFailure(scope, publishLedgerID, completion, errors.New("ordinary failure")); ok {
		t.Fatal("ordinary failure minted ambiguous outcome proof")
	}

	ambiguous, ok := publishRecoveryEvidenceFromFailure(
		scope,
		publishLedgerID,
		completion,
		newPublishCommitAcknowledgementError(errors.New("commit acknowledgement lost")),
	)
	if !ok {
		t.Fatal("commit acknowledgement seam did not mint proof")
	}
	if err := validatePublishRecoveryEvidence(ambiguous); err != nil {
		t.Fatalf("opaque commit proof rejected: %v", err)
	}
	ambiguous.PublishLedgerID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaab"
	if err := validatePublishRecoveryEvidence(ambiguous); !errors.Is(err, ErrPublishRecoveryEvidenceInvalid) {
		t.Fatalf("transplanted proof error = %v, want invalid", err)
	}
}

func TestPlan11MaterialRepairPostgresCommitAckSeamMintsOnlyAmbiguousFailure(t *testing.T) {
	request := validCatalogPublishRequest()
	completion := idempotency.StoredResponseCompletion{
		TenantID: publishTenantID, Scope: "catalog.publish.apply.v1",
		Key: publishReplayToken, RequestHash: request.ApprovedEvidenceHash,
		ResponseStatus: http.StatusAccepted, ResponseBody: []byte(`{"ok":true}`),
	}
	scope, _ := testPublishScopeResolver(nil)
	for _, test := range []struct {
		name string
		err  error
	}{
		{name: "transaction rolled back", err: pgx.ErrTxCommitRollback},
		{name: "transaction already closed", err: pgx.ErrTxClosed},
		{name: "context canceled", err: context.Canceled},
		{name: "context deadline exceeded", err: context.DeadlineExceeded},
		{name: "server rejected commit", err: &pgconn.PgError{Code: "23505", Message: "deferred constraint rejected"}},
		{name: "failed before commit was sent", err: safeToRetryCommitError{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := NewPublishApplyPostgresDataSource(commitAckFailureBeginner{
				tx: &commitAckFailureTx{commitErr: test.err},
			}).WithTenant(context.Background(), coredb.TenantContext{
				TenantID: publishTenantID, RequestID: publishRequestID, ActorID: publishActorID,
			}, func(context.Context, PublishApplyQueries) error {
				return nil
			})
			if !errors.Is(err, test.err) {
				t.Fatalf("commit error = %v, want %v", err, test.err)
			}
			if _, ok := publishRecoveryEvidenceFromFailure(scope, publishLedgerID, completion, err); ok {
				t.Fatalf("definitive commit failure minted ambiguous outcome proof: %v", err)
			}
		})
	}

	for _, test := range []struct {
		name string
		err  error
	}{
		{name: "unknown acknowledgement", err: errors.New("commit acknowledgement lost")},
		{name: "transaction resolution unknown", err: &pgconn.PgError{Code: "08007", Message: "transaction resolution unknown"}},
		{name: "statement completion unknown", err: &pgconn.PgError{Code: "40003", Message: "statement completion unknown"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := NewPublishApplyPostgresDataSource(commitAckFailureBeginner{
				tx: &commitAckFailureTx{commitErr: test.err},
			}).WithTenant(context.Background(), coredb.TenantContext{
				TenantID: publishTenantID, RequestID: publishRequestID, ActorID: publishActorID,
			}, func(context.Context, PublishApplyQueries) error {
				return nil
			})
			if !errors.Is(err, test.err) {
				t.Fatalf("commit error = %v, want %v", err, test.err)
			}
			if _, ok := publishRecoveryEvidenceFromFailure(scope, publishLedgerID, completion, err); !ok {
				t.Fatalf("ambiguous commit failure did not mint opaque proof: %v", err)
			}
		})
	}

	sentinel := errors.New("commit acknowledgement lost")
	callbackErr := errors.New("ordinary callback failure")
	err := NewPublishApplyPostgresDataSource(commitAckFailureBeginner{
		tx: &commitAckFailureTx{commitErr: sentinel},
	}).WithTenant(context.Background(), coredb.TenantContext{
		TenantID: publishTenantID, RequestID: publishRequestID, ActorID: publishActorID,
	}, func(context.Context, PublishApplyQueries) error {
		return callbackErr
	})
	if !errors.Is(err, callbackErr) {
		t.Fatalf("callback error = %v, want %v", err, callbackErr)
	}
	if _, ok := publishRecoveryEvidenceFromFailure(scope, publishLedgerID, completion, err); ok {
		t.Fatal("ordinary callback failure minted ambiguous outcome proof")
	}
}

func TestPlan11MaterialRepairNormalizesEntitiesAndRejectsConflicts(t *testing.T) {
	request := validCatalogPublishRequest()
	request.Rows = append(request.Rows, request.Rows[0])
	store := NewMemoryPublishApplyDataSource()
	store.SetApprovedPublish(testApprovedPublishRecord(request))
	handler := enabledPublishHandler(store)

	response := serveCatalogPublish(t, handler, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("identical duplicate status = %d, want 202: %s", response.Code, response.Body.String())
	}
	var envelope PublishApplyEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode duplicate response: %v", err)
	}
	if envelope.Data.RowCounts != (PublishApplyRowCounts{Category: 1, Product: 1, Listing: 1, Stock: 1}) {
		t.Fatalf("normalized row counts = %#v", envelope.Data.RowCounts)
	}
	ledgers := store.Ledgers()
	if len(ledgers) != 1 || ledgers[0].ApprovedRowCount != 2 ||
		ledgers[0].CategoryRowCount != 1 || ledgers[0].ProductRowCount != 1 ||
		ledgers[0].ListingRowCount != 1 || ledgers[0].StockRowCount != 1 {
		t.Fatalf("raw approved versus normalized entity counts = %#v", ledgers)
	}

	conflict := validCatalogPublishRequest()
	conflictingRow := conflict.Rows[0]
	conflictingRow.Product.DisplayName = "Conflicting name"
	conflict.Rows = append(conflict.Rows, conflictingRow)
	conflictStore := NewMemoryPublishApplyDataSource()
	conflictStore.SetApprovedPublish(testApprovedPublishRecord(conflict))
	conflictResponse := serveCatalogPublish(t, enabledPublishHandler(conflictStore), conflict)
	assertPublishProblem(t, conflictResponse, http.StatusBadRequest, "request.validation_failed")
	if conflictStore.ApplyCount() != 0 || len(conflictStore.Ledgers()) != 0 {
		t.Fatalf("conflicting duplicate mutated state: applies=%d ledgers=%#v", conflictStore.ApplyCount(), conflictStore.Ledgers())
	}

	first := validCatalogPublishRequest()
	second := first.Rows[0]
	second.Category.CategoryID = "01010101-0101-4101-8101-010101010101"
	second.Product.ProductID = "02020202-0202-4202-8202-020202020202"
	second.Listing.ListingID = "03030303-0303-4303-8303-030303030303"
	second.Listing.ProductID = second.Product.ProductID
	second.Listing.CategoryID = second.Category.CategoryID
	second.Stock.StockSnapshotID = "04040404-0404-4404-8404-040404040404"
	second.Stock.ListingID = second.Listing.ListingID
	first.Rows = append(first.Rows, second)
	reordered := append([]PublishApplyRow(nil), first.Rows...)
	reordered[0], reordered[1] = reordered[1], reordered[0]
	if got, want := ComputePublishApprovedRowsHash(first.Rows), ComputePublishApprovedRowsHash(reordered); got != want {
		t.Fatalf("approved rows hash depends on row order: %q != %q", got, want)
	}
}

func enabledPublishHandler(store *MemoryPublishApplyDataSource) http.Handler {
	return NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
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
}

type commitAckFailureBeginner struct {
	tx *commitAckFailureTx
}

func (b commitAckFailureBeginner) Begin(context.Context) (coredb.Tx, error) {
	return b.tx, nil
}

type commitAckFailureTx struct {
	commitErr error
}

type safeToRetryCommitError struct{}

func (safeToRetryCommitError) Error() string     { return "commit not sent" }
func (safeToRetryCommitError) SafeToRetry() bool { return true }

type plan11SnapshotRowDataSource struct {
	row coredb.CheckoutListingSnapshot
}

func (s plan11SnapshotRowDataSource) WithTenant(
	ctx context.Context,
	_ coredb.TenantContext,
	fn func(context.Context, SnapshotQueries) error,
) error {
	return fn(ctx, plan11SnapshotRowQueries{row: s.row})
}

type plan11SnapshotRowQueries struct {
	row coredb.CheckoutListingSnapshot
}

func (q plan11SnapshotRowQueries) ReadCheckoutListingSnapshot(
	context.Context,
	coredb.ReadCheckoutListingSnapshotParams,
) (coredb.CheckoutListingSnapshot, error) {
	return q.row, nil
}

func (plan11SnapshotRowQueries) ClassifyCheckoutSnapshotMiss(
	context.Context,
	coredb.ReadCheckoutListingSnapshotParams,
) (SnapshotMissReason, error) {
	return SnapshotMissNotFound, nil
}

func (plan11SnapshotRowQueries) ResolveProductImageReadiness(
	context.Context,
	CatalogScope,
	string,
	ImageReadinessPurpose,
) (ImageReadiness, error) {
	return ImageReadiness{Ready: true, Reason: ImageReadinessReady}, nil
}

func (tx *commitAckFailureTx) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.NewCommandTag("SET"), nil
}

func (tx *commitAckFailureTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("telemetry unavailable")
}

func (tx *commitAckFailureTx) QueryRow(context.Context, string, ...any) pgx.Row {
	return nil
}

func (tx *commitAckFailureTx) Commit(context.Context) error {
	return tx.commitErr
}

func (tx *commitAckFailureTx) Rollback(context.Context) error {
	return nil
}
