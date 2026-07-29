package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/observability"
)

func TestSnapshotHTTPHandlerReturnsAuthoritativePublishedCatalogSnapshot(t *testing.T) {
	store := NewMemorySnapshotDataSource()
	row := snapshotRowFixture()
	store.SetSnapshot(row)
	writer := &audit.MemoryWriter{}
	handler := NewSnapshotHTTPHandler(SnapshotHTTPConfig{
		DataSource:    store,
		GuardSnapshot: snapshotGuardForTest(),
		ScopeResolver: snapshotScopeResolverForTest(),
		AuditWriter:   writer,
		Now:           fixedSnapshotNow,
	})
	request := snapshotRequestFixture(row)
	request.SourceAuthority = string(SourceAuthoritySearchProjection)

	response := serveSnapshot(t, handler, row.ListingID, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("non-authority source status = %d, want 404: %s", response.Code, response.Body.String())
	}
	assertSnapshotProblem(t, response, http.StatusNotFound, string(ProblemListingNotPublished))
	if store.ReadCount() != 0 {
		t.Fatalf("non-authority source read count = %d, want no database read", store.ReadCount())
	}
	if len(writer.Entries) != 1 || writer.Entries[0].Action != "catalog.checkout.snapshot.rejected" {
		t.Fatalf("non-authority audit entries = %#v, want one rejection audit", writer.Entries)
	}

	request = snapshotRequestFixture(row)
	response = serveSnapshot(t, handler, row.ListingID, request)

	if response.Code != http.StatusOK {
		t.Fatalf("snapshot status = %d, want 200: %s", response.Code, response.Body.String())
	}
	var envelope SnapshotEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("snapshot response is not JSON: %v; body=%s", err, response.Body.String())
	}
	snapshot := envelope.Data.Snapshot
	if snapshot.ListingID != row.ListingID || snapshot.Product.ProductID != row.ProductID ||
		snapshot.Price.SellingPricePaise == nil || *snapshot.Price.SellingPricePaise != row.SellingPricePaise.Int32 ||
		snapshot.Stock.QuantityAvailable == nil || *snapshot.Stock.QuantityAvailable != row.QuantityAvailable.String ||
		snapshot.ListingVersion != row.ListingVersion ||
		snapshot.Stock.Version == nil || *snapshot.Stock.Version != row.StockVersion.Int64 {
		t.Fatalf("snapshot = %#v, want authoritative row facts %#v", snapshot, row)
	}
	if snapshot.Product.Barcode == nil || *snapshot.Product.Barcode != row.Barcode.String ||
		snapshot.Product.LocalSKU == nil || *snapshot.Product.LocalSKU != row.LocalSKU.String {
		t.Fatalf("snapshot product identities = %#v, want safe barcode and local SKU", snapshot.Product)
	}
	if !strings.HasPrefix(snapshot.SnapshotHash, "sha256:") || len(snapshot.SnapshotHash) != 71 {
		t.Fatalf("snapshot hash = %q, want sha256 digest", snapshot.SnapshotHash)
	}
	for _, forbidden := range []string{"order_id", "payment_id", "reservation_id", "picker_assignment", "rider_assignment", "phone", "address", "raw_source"} {
		if strings.Contains(response.Body.String(), forbidden) {
			t.Fatalf("snapshot response leaked forbidden field %q: %s", forbidden, response.Body.String())
		}
	}
	if store.ReadCount() != 1 {
		t.Fatalf("snapshot read count = %d, want one authoritative read", store.ReadCount())
	}
	if len(writer.Entries) != 2 {
		t.Fatalf("audit entries = %#v, want rejection and creation entries", writer.Entries)
	}
	entry := writer.Entries[1]
	if entry.Action != "catalog.checkout.snapshot.created" ||
		entry.Capability != snapshotCapability ||
		entry.TargetID != row.ListingID ||
		entry.IdempotencyScope != snapshotIdempotencyScope ||
		entry.Decision != "allow" ||
		entry.SafeNew["snapshot_hash"] != snapshot.SnapshotHash ||
		entry.SafeNew["selling_price_paise"] != row.SellingPricePaise.Int32 ||
		entry.SafeNew["stock_state"] != string(StockStateInStock) {
		t.Fatalf("snapshot creation audit entry = %#v", entry)
	}
}

func TestCatalogFailureMetricsRemainScopedAndAvoidSnapshotDoubleCounting(t *testing.T) {
	observability.ResetStorefrontRuntimeTelemetryForTest()

	recordCatalogSnapshotMetric("rejected", "stock_unavailable")
	snapshotRequest := httptest.NewRequest(http.MethodPost, "/v1/internal/catalog/listings/listing-123/snapshot", nil)
	recordCatalogProblemMetrics(snapshotRequest, string(ProblemStockUnavailable), nil)

	publishedReadRequest := httptest.NewRequest(http.MethodGet, "/v1/catalog/listings/listing-123", nil)
	recordCatalogProblemMetrics(publishedReadRequest, "tenant.required", nil)
	recordCatalogProblemMetrics(publishedReadRequest, string(ProblemWrongStoreOrOutlet), nil)
	recordCatalogProblemMetrics(snapshotRequest, string(ProblemStockUnavailable), []api.ProblemField{{Name: "requested_quantity", Reason: "quantity_exceeds_available"}})

	metricText := observability.StorefrontPrometheusMetricText()
	if !strings.Contains(metricText, `catalog_checkout_snapshot_rejections_total{reason_code="stock_unavailable"} 1`) {
		t.Fatalf("snapshot rejection metric was not recorded once: %s", metricText)
	}
	if !strings.Contains(metricText, `catalog_rls_denied_total{reason_code="tenant_context_denied"} 1`) {
		t.Fatalf("catalog tenant denial metric was not recorded: %s", metricText)
	}
	if strings.Contains(metricText, `catalog_rls_denied_total{reason_code="wrong_store_or_outlet"}`) {
		t.Fatalf("request scope mismatch must not be reported as an RLS denial: %s", metricText)
	}
	if strings.Contains(metricText, "catalog_quantity_precision_rejections_total") {
		t.Fatalf("stock shortage must not be reported as a quantity precision rejection: %s", metricText)
	}

	recordCatalogProblemMetrics(snapshotRequest, string(ProblemStockUnavailable), []api.ProblemField{{Name: "requested_quantity", Reason: "invalid_requested_quantity"}})
	if metricText := observability.StorefrontPrometheusMetricText(); !strings.Contains(metricText, `catalog_quantity_precision_rejections_total{reason_code="fixed_scale_required"} 1`) {
		t.Fatalf("invalid requested quantity must be recorded as a precision rejection: %s", metricText)
	}
}

func TestCatalogImportApplyFailureMetricExcludesRequestAndGuardRejections(t *testing.T) {
	observability.ResetStorefrontRuntimeTelemetryForTest()
	publishRequest := httptest.NewRequest(http.MethodPost, "/v1/internal/catalog/publish", nil)

	for _, code := range []string{
		"request.validation_failed",
		"tenant.required",
		string(ProblemFeatureDisabled),
		string(ProblemPublishNotApproved),
	} {
		recordCatalogProblemMetrics(publishRequest, code, nil)
	}
	if metricText := observability.StorefrontPrometheusMetricText(); strings.Contains(metricText, "catalog_import_apply_failures_total") {
		t.Fatalf("request and guard rejections must not be counted as import apply failures: %s", metricText)
	}

	recordCatalogProblemMetrics(publishRequest, "system.internal", nil)
	if metricText := observability.StorefrontPrometheusMetricText(); !strings.Contains(metricText, `catalog_import_apply_failures_total{reason_code="request_rejected"} 1`) {
		t.Fatalf("internal import apply failure metric was not recorded: %s", metricText)
	}
}

func TestCatalogOperationalMetricReasonsAreBounded(t *testing.T) {
	cases := map[string]string{
		string(ProblemStockUnavailable):      "stock_unavailable",
		string(ProblemWrongStoreOrOutlet):    "wrong_store_or_outlet",
		"tenant.required":                    "tenant_context_denied",
		"emergency_pause_new_orders":         "emergency_pause_new_orders",
		"guard_snapshot_unavailable":         "guard_snapshot_unavailable",
		"security_boundary_invariant_failed": "security_boundary_invariant_failed",
		"checkout_revalidation_required":     "checkout_revalidation_required",
		"unexpected.database.detail":         "request_rejected",
	}
	for code, want := range cases {
		if got := catalogOperationalMetricReason(code); got != want {
			t.Errorf("catalogOperationalMetricReason(%q) = %q, want %q", code, got, want)
		}
	}

	observability.ResetStorefrontRuntimeTelemetryForTest()
	recordCatalogSnapshotMetric("blocked", "emergency_pause_new_orders")
	if metricText := observability.StorefrontPrometheusMetricText(); !strings.Contains(metricText, `catalog_checkout_snapshot_rejections_total{reason_code="emergency_pause_new_orders"} 1`) {
		t.Fatalf("emergency pause metric reason was not preserved: %s", metricText)
	}
	for _, reason := range []string{"guard_snapshot_unavailable", "security_boundary_invariant_failed", "checkout_revalidation_required"} {
		recordCatalogSnapshotMetric("blocked", reason)
		if metricText := observability.StorefrontPrometheusMetricText(); !strings.Contains(metricText, `catalog_checkout_snapshot_rejections_total{reason_code="`+reason+`"} 1`) {
			t.Fatalf("guard reason %q was not preserved: %s", reason, metricText)
		}
	}
}

func TestSnapshotHTTPHandlerRejectsGuardAndOrderingPause(t *testing.T) {
	store := NewMemorySnapshotDataSource()
	row := snapshotRowFixture()
	store.SetSnapshot(row)

	tests := []struct {
		name   string
		guard  CatalogGuardSnapshot
		reason string
	}{
		{name: "ordering disabled", guard: CatalogGuardSnapshot{SnapshotAvailable: true, SecurityBoundaryInvariant: true, CheckoutRevalidationNeeded: true}, reason: "guard_disabled"},
		{name: "emergency pause", guard: CatalogGuardSnapshot{SnapshotAvailable: true, OrderingEnabled: true, EmergencyPauseNewOrders: true, SecurityBoundaryInvariant: true, CheckoutRevalidationNeeded: true}, reason: "emergency_pause_new_orders"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewSnapshotHTTPHandler(SnapshotHTTPConfig{
				DataSource:    store,
				GuardSnapshot: tt.guard,
				ScopeResolver: snapshotScopeResolverForTest(),
				AuditWriter:   &audit.MemoryWriter{},
				Now:           fixedSnapshotNow,
			})
			response := serveSnapshot(t, handler, row.ListingID, snapshotRequestFixture(row))
			assertSnapshotProblem(t, response, http.StatusNotFound, string(ProblemFeatureDisabled))
			if !strings.Contains(response.Body.String(), tt.reason) {
				t.Fatalf("guard response body = %s, want reason %q", response.Body.String(), tt.reason)
			}
		})
	}
}

func TestSnapshotHTTPHandlerRejectsUnsafePublishedFacts(t *testing.T) {
	base := snapshotRowFixture()
	tests := []struct {
		name   string
		mutate func(*coredb.CheckoutListingSnapshot, *SnapshotRequest)
		status int
		code   string
	}{
		{name: "missing listing", mutate: func(row *coredb.CheckoutListingSnapshot, _ *SnapshotRequest) {
			row.ListingID = "99999999-9999-4999-8999-999999999999"
		}, status: http.StatusNotFound, code: string(ProblemListingNotFound)},
		{name: "hidden listing", mutate: func(row *coredb.CheckoutListingSnapshot, _ *SnapshotRequest) {
			row.ListingStatus = string(ListingStatusHidden)
		}, status: http.StatusNotFound, code: string(ProblemListingNotPublished)},
		{name: "not orderable", mutate: func(row *coredb.CheckoutListingSnapshot, _ *SnapshotRequest) {
			row.IsOrderable = false
		}, status: http.StatusNotFound, code: string(ProblemListingNotPublished)},
		{name: "price above mrp", mutate: func(row *coredb.CheckoutListingSnapshot, _ *SnapshotRequest) {
			row.SellingPricePaise = sql.NullInt32{Int32: 13000, Valid: true}
		}, status: http.StatusConflict, code: string(ProblemPriceAboveMRP)},
		{name: "unknown stock", mutate: func(row *coredb.CheckoutListingSnapshot, _ *SnapshotRequest) {
			row.StockState = sql.NullString{String: string(StockStateUnknown), Valid: true}
		}, status: http.StatusConflict, code: string(ProblemStockUnknown)},
		{name: "out of stock", mutate: func(row *coredb.CheckoutListingSnapshot, _ *SnapshotRequest) {
			row.StockState = sql.NullString{String: string(StockStateOutOfStock), Valid: true}
		}, status: http.StatusConflict, code: string(ProblemStockUnavailable)},
		{name: "quantity exceeds available", mutate: func(_ *coredb.CheckoutListingSnapshot, request *SnapshotRequest) {
			request.RequestedQuantity = "5.000"
		}, status: http.StatusConflict, code: string(ProblemStockUnavailable)},
		{name: "missing stock row", mutate: func(row *coredb.CheckoutListingSnapshot, request *SnapshotRequest) {
			row.QuantityAvailable = sql.NullString{}
			row.StockState = sql.NullString{}
			row.StockVersion = sql.NullInt64{}
			row.StockSourceImportRunID = sql.NullString{}
			row.FreshnessAt = sql.NullTime{}
			request.ExpectedStockVersion = 0
		}, status: http.StatusConflict, code: string(ProblemStockUnavailable)},
		{name: "stale listing version", mutate: func(_ *coredb.CheckoutListingSnapshot, request *SnapshotRequest) {
			request.ExpectedListingVersion = base.ListingVersion - 1
		}, status: http.StatusConflict, code: string(ProblemStaleVersion)},
		{name: "stale stock version", mutate: func(_ *coredb.CheckoutListingSnapshot, request *SnapshotRequest) {
			request.ExpectedStockVersion = base.StockVersion.Int64 - 1
		}, status: http.StatusConflict, code: string(ProblemStaleVersion)},
		{name: "wrong store", mutate: func(_ *coredb.CheckoutListingSnapshot, request *SnapshotRequest) {
			request.StoreID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
		}, status: http.StatusNotFound, code: string(ProblemWrongStoreOrOutlet)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row := base
			request := snapshotRequestFixture(row)
			tt.mutate(&row, &request)
			store := NewMemorySnapshotDataSource()
			if tt.name != "missing listing" {
				store.SetSnapshot(row)
			}
			handler := NewSnapshotHTTPHandler(SnapshotHTTPConfig{
				DataSource:    store,
				GuardSnapshot: snapshotGuardForTest(),
				ScopeResolver: snapshotScopeResolverForTest(),
				AuditWriter:   &audit.MemoryWriter{},
				Now:           fixedSnapshotNow,
			})

			response := serveSnapshot(t, handler, base.ListingID, request)

			assertSnapshotProblem(t, response, tt.status, tt.code)
		})
	}
}

func TestSnapshotHTTPHandlerFailsClosedWhenSourceUnavailable(t *testing.T) {
	row := snapshotRowFixture()
	store := NewMemorySnapshotDataSource()
	store.SetError(errors.New("database unavailable"))
	handler := NewSnapshotHTTPHandler(SnapshotHTTPConfig{
		DataSource:    store,
		GuardSnapshot: snapshotGuardForTest(),
		ScopeResolver: snapshotScopeResolverForTest(),
		AuditWriter:   &audit.MemoryWriter{},
		Now:           fixedSnapshotNow,
	})

	response := serveSnapshot(t, handler, row.ListingID, snapshotRequestFixture(row))

	assertSnapshotProblem(t, response, http.StatusInternalServerError, "system.internal")
}

func TestSnapshotHTTPHandlerReadinessDenialReturnsUniformNotFound(t *testing.T) {
	row := snapshotRowFixture()
	tests := []struct {
		name      string
		readiness ImageReadiness
		err       error
	}{
		{name: "denied", readiness: ImageReadiness{Reason: ImageReadinessNotFound}},
		{name: "malformed", readiness: ImageReadiness{Ready: true, Reason: ImageReadinessNotFound}},
		{name: "unavailable", err: ErrImageReadinessUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := NewMemorySnapshotDataSource()
			store.SetSnapshot(row)
			store.SetImageReadiness(tt.readiness, tt.err)
			handler := NewSnapshotHTTPHandler(SnapshotHTTPConfig{
				DataSource:    store,
				GuardSnapshot: snapshotGuardForTest(),
				ScopeResolver: snapshotScopeResolverForTest(),
				AuditWriter:   &audit.MemoryWriter{},
				Now:           fixedSnapshotNow,
			})

			response := serveSnapshot(t, handler, row.ListingID, snapshotRequestFixture(row))

			assertSnapshotProblem(t, response, http.StatusNotFound, string(ProblemListingNotFound))
			if store.ReadinessCount() != 1 {
				t.Fatalf("snapshot readiness calls = %d, want one inside the tenant transaction", store.ReadinessCount())
			}
		})
	}
}

func TestSnapshotHTTPHandlerFailsClosedWhenAuditUnavailable(t *testing.T) {
	row := snapshotRowFixture()
	store := NewMemorySnapshotDataSource()
	store.SetSnapshot(row)
	handler := NewSnapshotHTTPHandler(SnapshotHTTPConfig{
		DataSource:    store,
		GuardSnapshot: snapshotGuardForTest(),
		ScopeResolver: snapshotScopeResolverForTest(),
		AuditWriter:   &audit.MemoryWriter{Err: errors.New("audit sink down")},
		Now:           fixedSnapshotNow,
	})

	response := serveSnapshot(t, handler, row.ListingID, snapshotRequestFixture(row))

	assertSnapshotProblem(t, response, http.StatusServiceUnavailable, "audit.write_unavailable")
	if store.ReadCount() != 1 {
		t.Fatalf("snapshot read count = %d, want one authority read before audit failure", store.ReadCount())
	}
}

func snapshotRowFixture() coredb.CheckoutListingSnapshot {
	now := fixedSnapshotNow().Add(-time.Minute)
	return coredb.CheckoutListingSnapshot{
		TenantID:                 "11111111-1111-4111-8111-111111111111",
		StoreID:                  "22222222-2222-4222-8222-222222222222",
		OutletID:                 "33333333-3333-4333-8333-333333333333",
		ListingID:                "44444444-4444-4444-8444-444444444444",
		ProductID:                "55555555-5555-4555-8555-555555555555",
		ProductDisplayName:       "Basmati Rice",
		Brand:                    sql.NullString{String: "Zapna", Valid: true},
		PackSize:                 "1 kg",
		UnitOfMeasure:            "kg",
		Barcode:                  sql.NullString{String: "8901234567890", Valid: true},
		LocalSKU:                 sql.NullString{String: "RICE-001", Valid: true},
		ImageUploadID:            sql.NullString{String: "66666666-6666-4666-8666-666666666666", Valid: true},
		CatalogKind:              string(CatalogKindPackaged),
		CategoryID:               "77777777-7777-4777-8777-777777777777",
		CategoryDisplayName:      "Staples",
		CategorySortOrder:        10,
		MRPpaise:                 sql.NullInt32{Int32: 12000, Valid: true},
		SellingPricePaise:        sql.NullInt32{Int32: 9900, Valid: true},
		IsOrderable:              true,
		PrimaryImageState:        string(PrimaryImageStateReady),
		ListingStatus:            string(ListingStatusPublished),
		ListingVersion:           42,
		ListingSourceImportRunID: "88888888-8888-4888-8888-888888888888",
		QuantityAvailable:        sql.NullString{String: "4.000", Valid: true},
		StockState:               sql.NullString{String: string(StockStateInStock), Valid: true},
		StockVersion:             sql.NullInt64{Int64: 7, Valid: true},
		StockSourceImportRunID:   sql.NullString{String: "99999999-9999-4999-8999-999999999999", Valid: true},
		FreshnessAt:              sql.NullTime{Time: now, Valid: true},
	}
}

func snapshotRequestFixture(row coredb.CheckoutListingSnapshot) SnapshotRequest {
	return SnapshotRequest{
		StoreID:                row.StoreID,
		OutletID:               row.OutletID,
		ListingID:              row.ListingID,
		ExpectedListingVersion: row.ListingVersion,
		ExpectedStockVersion:   row.StockVersion.Int64,
		RequestedQuantity:      "1.000",
		SourceAuthority:        string(SourceAuthorityZapnaPublishedCatalog),
		SourceRef:              snapshotListingSafeRef(row.ListingID),
	}
}

func serveSnapshot(t *testing.T, handler http.Handler, listingID string, request SnapshotRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal snapshot request: %v", err)
	}
	httpRequest := httptest.NewRequest(http.MethodPost, "/v1/internal/catalog/listings/"+listingID+"/snapshot", strings.NewReader(string(body)))
	httpRequest.Header.Set(api.RequestIDHeader, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httpRequest)
	return response
}

func snapshotScopeResolverForTest() SnapshotScopeResolver {
	return func(*http.Request) (SnapshotScope, error) {
		return SnapshotScope{
			TenantID:  "11111111-1111-4111-8111-111111111111",
			StoreID:   "22222222-2222-4222-8222-222222222222",
			OutletID:  "33333333-3333-4333-8333-333333333333",
			RequestID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
			ActorID:   "service:checkout-order",
		}, nil
	}
}

func snapshotGuardForTest() CatalogGuardSnapshot {
	return CatalogGuardSnapshot{
		SnapshotAvailable:          true,
		OrderingEnabled:            true,
		SecurityBoundaryInvariant:  true,
		CheckoutRevalidationNeeded: true,
	}
}

func assertSnapshotProblem(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if response.Code != status {
		t.Fatalf("status = %d, want %d: %s", response.Code, status, response.Body.String())
	}
	var problem api.Problem
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatalf("problem response is not JSON: %v; body=%s", err, response.Body.String())
	}
	if problem.Code != code {
		t.Fatalf("problem code = %q, want %q; body=%s", problem.Code, code, response.Body.String())
	}
}

func fixedSnapshotNow() time.Time {
	return time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
}

type unavailableSnapshotDataSource struct{}

func (unavailableSnapshotDataSource) WithTenant(context.Context, coredb.TenantContext, func(context.Context, SnapshotQueries) error) error {
	return errors.New("database unavailable")
}
