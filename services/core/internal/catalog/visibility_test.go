package catalog

import (
	"bytes"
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
	"github.com/zapna/core/internal/authz"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

func TestVisibilityHTTPHandlerAppliesNarrowOverlaysAndWritesSafeAudit(t *testing.T) {
	tests := []struct {
		name           string
		startStatus    ListingStatus
		startOrderable bool
		action         VisibilityAction
		wantStatus     ListingStatus
		wantOrderable  bool
	}{
		{name: "hide", startStatus: ListingStatusPublished, startOrderable: true, action: VisibilityActionHide, wantStatus: ListingStatusHidden, wantOrderable: false},
		{name: "unhide", startStatus: ListingStatusHidden, startOrderable: false, action: VisibilityActionUnhide, wantStatus: ListingStatusPublished, wantOrderable: true},
		{name: "pause", startStatus: ListingStatusPublished, startOrderable: true, action: VisibilityActionPause, wantStatus: ListingStatusPublished, wantOrderable: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := visibilityStateFixture()
			state.Listing.Status = string(tt.startStatus)
			state.Listing.IsOrderable = tt.startOrderable
			store := NewMemoryVisibilityDataSource()
			store.SetListing(state)
			writer := &audit.MemoryWriter{}
			handler := NewVisibilityHTTPHandler(VisibilityHTTPConfig{
				DataSource:    store,
				GuardSnapshot: visibilityGuardForTest(),
				ScopeResolver: visibilityScopeResolverForTest(visibilityActionCapabilities()...),
				AuditWriter:   writer,
				Now:           fixedVisibilityNow,
			})

			response := serveVisibility(t, handler, visibilityRequestFixture(state, tt.action))
			if response.Code != http.StatusOK {
				t.Fatalf("visibility status = %d, want 200: %s", response.Code, response.Body.String())
			}

			var envelope VisibilityEnvelope
			if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
				t.Fatalf("visibility response is not JSON: %v; body=%s", err, response.Body.String())
			}
			if envelope.Data.Listing.ListingID != state.Listing.ListingID ||
				envelope.Data.Listing.PreviousStatus != string(tt.startStatus) ||
				envelope.Data.Listing.Status != string(tt.wantStatus) ||
				envelope.Data.Listing.IsOrderable != tt.wantOrderable ||
				envelope.Data.Listing.Version != state.Listing.Version+1 ||
				envelope.Data.Listing.SourceImportRunID != state.Listing.SourceImportRunID ||
				!strings.HasPrefix(envelope.Data.AuditEventRef, "sha256:") {
				t.Fatalf("visibility response = %#v", envelope)
			}

			updated, ok := store.Listing(state.Listing.ListingID)
			if !ok {
				t.Fatal("updated listing is missing")
			}
			if updated.Listing.Status != string(tt.wantStatus) || updated.Listing.IsOrderable != tt.wantOrderable ||
				updated.Listing.Version != state.Listing.Version+1 {
				t.Fatalf("updated listing = %#v", updated.Listing)
			}
			if updated.Listing.ProductID != state.Listing.ProductID ||
				updated.Listing.CategoryID != state.Listing.CategoryID ||
				updated.Listing.MRPpaise != state.Listing.MRPpaise ||
				updated.Listing.SellingPricePaise != state.Listing.SellingPricePaise ||
				updated.Listing.SourceImportRunID != state.Listing.SourceImportRunID ||
				updated.ProductImageUploadID != state.ProductImageUploadID ||
				updated.StockQuantity != state.StockQuantity ||
				updated.StockSourceImportRunID != state.StockSourceImportRunID {
				t.Fatalf("visibility overlay changed immutable facts: before=%#v after=%#v", state, updated)
			}
			if len(writer.Entries) != 1 {
				t.Fatalf("audit entries = %#v, want one", writer.Entries)
			}
			wantReadinessCalls := 0
			if tt.action == VisibilityActionUnhide {
				wantReadinessCalls = 1
			}
			if store.ReadinessCount() != wantReadinessCalls {
				t.Fatalf("readiness calls = %d, want %d for %s", store.ReadinessCount(), wantReadinessCalls, tt.action)
			}
			entry := writer.Entries[0]
			if entry.Action != "catalog.visibility.updated" || entry.Decision != "allow" ||
				entry.Capability != visibilityRouteCapability || entry.SafeOld["status"] != string(tt.startStatus) ||
				entry.SafeNew["status"] != string(tt.wantStatus) || entry.SafeNew["action"] != string(tt.action) ||
				entry.SafeNew["reason_code"] != "inventory_review" || entry.IdempotencyKey != audit.SafeIdempotencyReference("visibility-test-key") {

				t.Fatalf("visibility audit entry = %#v", entry)
			}
			for _, forbidden := range []string{"phone", "address", "raw_source", "mrp_paise", "selling_price_paise", "stock_quantity", "product_image"} {
				if strings.Contains(mustJSON(t, entry), forbidden) {
					t.Fatalf("visibility audit leaked or carried forbidden fact %q: %#v", forbidden, entry)
				}
			}
		})
	}
}

func TestVisibilityHTTPHandlerRejectsGuardScopeCapabilityAndStateFailures(t *testing.T) {
	state := visibilityStateFixture()
	tests := []struct {
		name         string
		guard        CatalogGuardSnapshot
		capabilities []string
		mutate       func(*VisibilityListingState, *VisibilityRequest)
		wantStatus   int
		wantCode     string
	}{
		{name: "guard disabled", guard: CatalogGuardSnapshot{SnapshotAvailable: true, SecurityBoundaryInvariant: true}, capabilities: visibilityActionCapabilities(), wantStatus: http.StatusNotFound, wantCode: string(ProblemFeatureDisabled)},
		{name: "capability missing", guard: visibilityGuardForTest(), capabilities: []string{visibilityRouteCapability}, wantStatus: http.StatusForbidden, wantCode: "auth.capability_denied"},
		{name: "missing listing", guard: visibilityGuardForTest(), capabilities: visibilityActionCapabilities(), mutate: func(row *VisibilityListingState, _ *VisibilityRequest) {
			row.Listing.ListingID = "99999999-9999-4999-8999-999999999999"
		}, wantStatus: http.StatusNotFound, wantCode: string(ProblemListingNotFound)},
		{name: "wrong store", guard: visibilityGuardForTest(), capabilities: visibilityActionCapabilities(), mutate: func(_ *VisibilityListingState, request *VisibilityRequest) {
			request.StoreID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
		}, wantStatus: http.StatusNotFound, wantCode: string(ProblemWrongStoreOrOutlet)},
		{name: "archived cannot unhide", guard: visibilityGuardForTest(), capabilities: visibilityActionCapabilities(), mutate: func(row *VisibilityListingState, request *VisibilityRequest) {
			row.Listing.Status = string(ListingStatusArchived)
			row.Listing.IsOrderable = false
			request.Action = string(VisibilityActionUnhide)
		}, wantStatus: http.StatusNotFound, wantCode: string(ProblemListingNotPublished)},
		{name: "stale version", guard: visibilityGuardForTest(), capabilities: visibilityActionCapabilities(), mutate: func(_ *VisibilityListingState, request *VisibilityRequest) { request.ExpectedListingVersion-- }, wantStatus: http.StatusConflict, wantCode: string(ProblemStaleVersion)},
		{name: "unhide price above mrp", guard: visibilityGuardForTest(), capabilities: visibilityActionCapabilities(), mutate: func(row *VisibilityListingState, request *VisibilityRequest) {
			row.Listing.Status = string(ListingStatusHidden)
			row.Listing.IsOrderable = false
			row.Listing.SellingPricePaise = sql.NullInt32{Int32: 13000, Valid: true}
			request.Action = string(VisibilityActionUnhide)
		}, wantStatus: http.StatusConflict, wantCode: string(ProblemPriceAboveMRP)},
		{name: "unsupported action", guard: visibilityGuardForTest(), capabilities: visibilityActionCapabilities(), mutate: func(_ *VisibilityListingState, request *VisibilityRequest) { request.Action = "resume" }, wantStatus: http.StatusBadRequest, wantCode: "request.validation_failed"},
		{name: "unknown reason code", guard: visibilityGuardForTest(), capabilities: visibilityActionCapabilities(), mutate: func(_ *VisibilityListingState, request *VisibilityRequest) { request.ReasonCode = "operator_free_text" }, wantStatus: http.StatusBadRequest, wantCode: "request.validation_failed"},
		{name: "unhide needs published product", guard: visibilityGuardForTest(), capabilities: visibilityActionCapabilities(), mutate: func(row *VisibilityListingState, request *VisibilityRequest) {
			row.Listing.Status = string(ListingStatusHidden)
			row.Listing.IsOrderable = false
			row.ProductStatus = ProductStatusHidden
			request.Action = string(VisibilityActionUnhide)
		}, wantStatus: http.StatusNotFound, wantCode: string(ProblemListingNotPublished)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row := state
			request := visibilityRequestFixture(row, VisibilityActionHide)
			if tt.mutate != nil {
				tt.mutate(&row, &request)
			}
			store := NewMemoryVisibilityDataSource()
			if tt.name != "missing listing" {
				store.SetListing(row)
			}
			handler := NewVisibilityHTTPHandler(VisibilityHTTPConfig{
				DataSource:    store,
				GuardSnapshot: tt.guard,
				ScopeResolver: visibilityScopeResolverForTest(tt.capabilities...),
				AuditWriter:   &audit.MemoryWriter{},
				Now:           fixedVisibilityNow,
			})

			response := serveVisibility(t, handler, request)
			assertVisibilityProblem(t, response, tt.wantStatus, tt.wantCode)
			if store.UpdateCount() != 0 {
				t.Fatalf("rejected visibility request performed %d updates", store.UpdateCount())
			}
		})
	}
}

func TestVisibilityHTTPHandlerRejectsMismatchedBodyIdempotencyHash(t *testing.T) {
	state := visibilityStateFixture()
	store := NewMemoryVisibilityDataSource()
	store.SetListing(state)
	handler := NewVisibilityHTTPHandler(VisibilityHTTPConfig{
		DataSource:    store,
		GuardSnapshot: visibilityGuardForTest(),
		ScopeResolver: visibilityScopeResolverForTest(visibilityActionCapabilities()...),
		AuditWriter:   &audit.MemoryWriter{},
		Now:           fixedVisibilityNow,
	})
	request := visibilityRequestFixture(state, VisibilityActionHide)
	body, err := json.Marshal(map[string]any{
		"store_id": request.StoreID, "outlet_id": request.OutletID, "listing_id": request.ListingID,
		"action": request.Action, "reason_code": request.ReasonCode, "expected_listing_version": request.ExpectedListingVersion,
		"idempotency_key_hash": audit.SafeIdempotencyReference("different-key"),
	})
	if err != nil {
		t.Fatalf("marshal visibility request: %v", err)
	}
	r := httptest.NewRequest(http.MethodPost, visibilityPathPrefix+state.Listing.ListingID+visibilityPathSuffix, bytes.NewReader(body))
	r.Header.Set(api.RequestIDHeader, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	r.Header.Set(idempotency.Header, "visibility-test-key")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, r)
	assertVisibilityProblem(t, response, http.StatusBadRequest, "request.validation_failed")
	if store.UpdateCount() != 0 {
		t.Fatalf("body idempotency hash changed %d listings", store.UpdateCount())
	}
}

func TestVisibilityRejectedAuditUsesTrustedScopeAndPreservesBusinessReason(t *testing.T) {
	state := visibilityStateFixture()
	store := NewMemoryVisibilityDataSource()
	store.SetListing(state)
	writer := &audit.MemoryWriter{}
	handler := NewVisibilityHTTPHandler(VisibilityHTTPConfig{
		DataSource:    store,
		GuardSnapshot: visibilityGuardForTest(),
		ScopeResolver: visibilityScopeResolverForTest(visibilityActionCapabilities()...),
		AuditWriter:   writer,
		Now:           fixedVisibilityNow,
	})
	request := visibilityRequestFixture(state, VisibilityActionHide)
	request.StoreID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	request.ListingID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal visibility request: %v", err)
	}
	r := httptest.NewRequest(http.MethodPost, visibilityPathPrefix+state.Listing.ListingID+visibilityPathSuffix, bytes.NewReader(body))
	r.Header.Set(api.RequestIDHeader, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	r.Header.Set(idempotency.Header, "visibility-test-key")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, r)
	assertVisibilityProblem(t, response, http.StatusNotFound, string(ProblemWrongStoreOrOutlet))
	if len(writer.Entries) != 1 {
		t.Fatalf("rejected audit entries = %#v, want one", writer.Entries)
	}
	entry := writer.Entries[0]
	if entry.TargetID != state.Listing.ListingID ||
		entry.SafeNew["tenant_id"] != state.Listing.TenantID ||
		entry.SafeNew["store_id"] != state.Listing.StoreID ||
		entry.SafeNew["outlet_id"] != state.Listing.OutletID ||
		entry.SafeNew["listing_id"] != state.Listing.ListingID ||
		entry.SafeNew["reason_code"] != string(VisibilityReasonInventoryReview) ||
		entry.SafeNew["failure_reason"] != "request_scope_mismatch" {
		t.Fatalf("rejected audit facts = %#v", entry)
	}
}

func TestVisibilityHTTPHandlerRollsBackMutationWhenAuditUnavailable(t *testing.T) {
	state := visibilityStateFixture()
	store := NewMemoryVisibilityDataSource()
	store.SetListing(state)
	handler := NewVisibilityHTTPHandler(VisibilityHTTPConfig{
		DataSource:    store,
		GuardSnapshot: visibilityGuardForTest(),
		ScopeResolver: visibilityScopeResolverForTest(visibilityActionCapabilities()...),
		AuditWriter:   &audit.MemoryWriter{Err: errors.New("audit sink down")},
		Now:           fixedVisibilityNow,
	})

	response := serveVisibility(t, handler, visibilityRequestFixture(state, VisibilityActionHide))
	assertVisibilityProblem(t, response, http.StatusServiceUnavailable, "audit.write_unavailable")
	updated, ok := store.Listing(state.Listing.ListingID)
	if !ok || updated.Listing.Status != state.Listing.Status || updated.Listing.IsOrderable != state.Listing.IsOrderable || updated.Listing.Version != state.Listing.Version {
		t.Fatalf("audit failure must roll back visibility mutation: %#v", updated)
	}
	if store.UpdateCount() != 0 {
		t.Fatalf("audit failure committed %d updates", store.UpdateCount())
	}
}

func TestVisibilityUnhideReadinessDenialReturnsUniformNotFound(t *testing.T) {
	state := visibilityStateFixture()
	state.Listing.Status = string(ListingStatusHidden)
	state.Listing.IsOrderable = false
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
			store := NewMemoryVisibilityDataSource()
			store.SetListing(state)
			store.SetImageReadiness(tt.readiness, tt.err)
			handler := NewVisibilityHTTPHandler(VisibilityHTTPConfig{
				DataSource:    store,
				GuardSnapshot: visibilityGuardForTest(),
				ScopeResolver: visibilityScopeResolverForTest(visibilityActionCapabilities()...),
				AuditWriter:   &audit.MemoryWriter{},
				Now:           fixedVisibilityNow,
			})

			response := serveVisibility(t, handler, visibilityRequestFixture(state, VisibilityActionUnhide))

			assertVisibilityProblem(t, response, http.StatusNotFound, string(ProblemListingNotFound))
			if store.ReadinessCount() != 1 {
				t.Fatalf("visibility readiness calls = %d, want one inside the tenant transaction", store.ReadinessCount())
			}
			if store.UpdateCount() != 0 {
				t.Fatalf("readiness denial performed %d visibility updates", store.UpdateCount())
			}
		})
	}
}

func visibilityStateFixture() VisibilityListingState {
	return VisibilityListingState{
		Listing: coredb.CatalogListing{
			TenantID:          "11111111-1111-4111-8111-111111111111",
			StoreID:           "22222222-2222-4222-8222-222222222222",
			OutletID:          "33333333-3333-4333-8333-333333333333",
			ListingID:         "44444444-4444-4444-8444-444444444444",
			ProductID:         "55555555-5555-4555-8555-555555555555",
			CategoryID:        "66666666-6666-4666-8666-666666666666",
			MRPpaise:          sql.NullInt32{Int32: 12000, Valid: true},
			SellingPricePaise: sql.NullInt32{Int32: 9900, Valid: true},
			IsOrderable:       true,
			PrimaryImageState: string(PrimaryImageStateReady),
			Status:            string(ListingStatusPublished),
			SourceImportRunID: "77777777-7777-4777-8777-777777777777",
			Version:           42,
			CreatedAt:         fixedVisibilityNow().Add(-time.Hour),
			UpdatedAt:         fixedVisibilityNow().Add(-time.Minute),
		},
		ProductStatus:          ProductStatusPublished,
		CategoryStatus:         CategoryStatusActive,
		ProductCatalogKind:     CatalogKindPackaged,
		ProductImageUploadID:   "88888888-8888-4888-8888-888888888888",
		StockQuantity:          "4.000",
		StockSourceImportRunID: "99999999-9999-4999-8999-999999999999",
	}
}

func visibilityRequestFixture(state VisibilityListingState, action VisibilityAction) VisibilityRequest {
	return VisibilityRequest{
		StoreID:                state.Listing.StoreID,
		OutletID:               state.Listing.OutletID,
		ListingID:              state.Listing.ListingID,
		Action:                 string(action),
		ReasonCode:             "inventory_review",
		ExpectedListingVersion: state.Listing.Version,
	}
}

func visibilityScopeResolverForTest(capabilities ...string) VisibilityScopeResolver {
	return func(*http.Request) (VisibilityScope, error) {
		return VisibilityScope{
			TenantID:           "11111111-1111-4111-8111-111111111111",
			StoreID:            "22222222-2222-4222-8222-222222222222",
			OutletID:           "33333333-3333-4333-8333-333333333333",
			RequestID:          "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
			ActorID:            "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
			ActorCapabilities:  append([]string(nil), capabilities...),
			CandidateTenantIDs: []string{"11111111-1111-4111-8111-111111111111"},
		}, nil
	}
}

func visibilityActionCapabilities() []string {
	return []string{visibilityRouteCapability, visibilityHideCapability, visibilityUnhideCapability, visibilityPauseCapability}
}

func visibilityGuardForTest() CatalogGuardSnapshot {
	return CatalogGuardSnapshot{SnapshotAvailable: true, OperatorVisibilityEnabled: true, SecurityBoundaryInvariant: true}
}

func fixedVisibilityNow() time.Time {
	return time.Date(2026, 7, 10, 13, 0, 0, 0, time.UTC)
}

func serveVisibility(t *testing.T, handler http.Handler, request VisibilityRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal visibility request: %v", err)
	}
	r := httptest.NewRequest(http.MethodPost, "/v1/operator/catalog/listings/"+request.ListingID+"/visibility", strings.NewReader(string(body)))
	r.Header.Set(api.RequestIDHeader, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	r.Header.Set(idempotency.Header, "visibility-test-key")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, r)
	return response
}

func assertVisibilityProblem(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if response.Code != status {
		t.Fatalf("visibility status = %d, want %d: %s", response.Code, status, response.Body.String())
	}
	var problem api.Problem
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatalf("visibility problem is not JSON: %v; body=%s", err, response.Body.String())
	}
	if problem.Code != code {
		t.Fatalf("visibility problem code = %q, want %q: %#v", problem.Code, code, problem)
	}
}

func mustJSON(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal test value: %v", err)
	}
	return string(encoded)
}

var _ = context.Background
var _ = authz.Actor{}
