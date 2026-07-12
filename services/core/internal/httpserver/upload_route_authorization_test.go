package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/tenantscope"
)

func TestV2029UploadRouteAuthorizationCapabilityScopeSupportAndOwnership(t *testing.T) {
	const (
		tenantID = "11111111-1111-4111-8111-111111111111"
		storeID  = "22222222-2222-4222-8222-222222222222"
		outletID = "33333333-3333-4333-8333-333333333333"
		actorID  = "44444444-4444-4444-8444-444444444444"
		uploadID = "55555555-5555-4555-8555-555555555555"
		caseID   = "66666666-6666-4666-8666-666666666666"
	)
	baseObject := authz.Object{
		ID: uploadID, Type: "upload", TenantID: tenantID, StoreID: storeID, OutletID: outletID,
		OwnerActorID: actorID, Exists: true,
	}
	tenantActor := authz.Actor{
		ID: actorID, Type: "tenant_member", TenantID: tenantID,
		MembershipTenantIDs: []string{tenantID},
	}
	supportGrant, err := authz.ResolveExactUploadSupportGrant(
		context.Background(), uploadRouteSupportAuthorityStub{scope: tenantscope.Scope{TenantID: tenantID, StoreID: storeID, OutletID: outletID}},
		actorID, caseID, uploadID,
	)
	if err != nil {
		t.Fatalf("create exact support grant: %v", err)
	}

	for _, test := range []struct {
		name        string
		operationID string
		security    RouteSecurityContext
		wantStatus  int
		wantCode    string
		wantCalled  bool
	}{
		{
			name: "create missing capability", operationID: "createStockSheetUpload",
			security:   uploadRouteSecurityContext(tenantActor, authz.Object{ID: "createStockSheetUpload", Type: "upload", TenantID: tenantID, StoreID: storeID, OutletID: outletID, Exists: true}),
			wantStatus: http.StatusForbidden, wantCode: "auth.capability_denied",
		},
		{
			name: "metadata wrong scope hidden", operationID: "getUploadMetadata",
			security: uploadRouteSecurityContext(func() authz.Actor {
				actor := tenantActor
				actor.Capabilities = []string{authz.CapabilityUploadMetadataRead}
				return actor
			}(), func() authz.Object {
				object := baseObject
				object.Exists = false
				return object
			}()),
			wantStatus: http.StatusNotFound, wantCode: "object.not_found",
		},
		{
			name: "tenant metadata exact scope", operationID: "getUploadMetadata",
			security: uploadRouteSecurityContext(func() authz.Actor {
				actor := tenantActor
				actor.Capabilities = []string{authz.CapabilityUploadMetadataRead}
				return actor
			}(), baseObject),
			wantStatus: http.StatusNoContent, wantCalled: true,
		},
		{
			name: "exact support metadata without JWT capability", operationID: "getUploadMetadata",
			security: uploadRouteSecurityContext(authz.Actor{ID: actorID, Type: "platform_member"}, func() authz.Object {
				object := baseObject
				object.SupportCaseID = caseID
				object.ExactUploadSupportGrant = supportGrant
				return object
			}()),
			wantStatus: http.StatusNoContent, wantCalled: true,
		},
		{
			name: "operator cannot cancel", operationID: "cancelUpload",
			security:   uploadRouteSecurityContext(tenantActor, baseObject),
			wantStatus: http.StatusForbidden, wantCode: "auth.capability_denied",
		},
		{
			name: "owner cannot cancel another uploader", operationID: "cancelUpload",
			security: uploadRouteSecurityContext(func() authz.Actor {
				actor := tenantActor
				actor.Capabilities = []string{authz.CapabilityUploadCancel}
				return actor
			}(), func() authz.Object {
				object := baseObject
				object.OwnerActorID = "77777777-7777-4777-8777-777777777777"
				return object
			}()),
			wantStatus: http.StatusNotFound, wantCode: "object.not_found",
		},
		{
			name: "owner uploader may cancel pending object", operationID: "cancelUpload",
			security: uploadRouteSecurityContext(func() authz.Actor {
				actor := tenantActor
				actor.Capabilities = []string{authz.CapabilityUploadCancel}
				return actor
			}(), baseObject),
			wantStatus: http.StatusNoContent, wantCalled: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			record := uploadRouteRecordForOperation(t, test.operationID)
			writer := &audit.MemoryWriter{}
			called := false
			handler := withRouteAuthorization(record, Options{
				Environment: api.EnvironmentProduction, IdempotencyAuditWriter: writer,
				RouteSecurityResolver: func(*http.Request, api.RouteRecord) (RouteSecurityContext, error) { return test.security, nil },
			}, func(w http.ResponseWriter, _ *http.Request) {
				called = true
				w.WriteHeader(http.StatusNoContent)
			})
			request := httptest.NewRequest(record.Method, record.Path, nil)
			request.Header.Set(api.RequestIDHeader, "88888888-8888-4888-8888-888888888888")
			response := httptest.NewRecorder()
			correlationMiddleware(http.HandlerFunc(handler)).ServeHTTP(response, request)

			if response.Code != test.wantStatus || called != test.wantCalled {
				t.Fatalf("status/called = %d/%t, want %d/%t: %s", response.Code, called, test.wantStatus, test.wantCalled, response.Body)
			}
			if test.wantCode != "" {
				assertProblem(t, response, test.wantStatus, test.wantCode)
				if len(writer.Entries) != 1 || writer.Entries[0].Decision != "deny" {
					t.Fatalf("denial audit entries = %#v", writer.Entries)
				}
			}
		})
	}
}

func TestV2029UploadStoredResponseReplayEvidenceBindsAuthoritativeObjectScope(t *testing.T) {
	record := uploadRouteRecordForOperation(t, "cancelUpload")
	request := httptest.NewRequest(record.Method, "/v1/uploads/55555555-5555-4555-8555-555555555555", nil)
	request.Header.Set("Authorization", "Bearer opaque-session")
	request = ensureStorefrontRouteTelemetryState(request)
	security := uploadRouteSecurityContext(
		authz.Actor{ID: "44444444-4444-4444-8444-444444444444", Type: "tenant_member", TenantID: "11111111-1111-4111-8111-111111111111"},
		authz.Object{
			ID: "55555555-5555-4555-8555-555555555555", Type: "upload",
			TenantID: "11111111-1111-4111-8111-111111111111", StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333",
			OwnerActorID: "44444444-4444-4444-8444-444444444444", Exists: true,
		},
	)
	recordStorefrontRouteSecurityContext(request, security, security.Object.TenantID)
	hash := routeReplayEvidenceHash(record)
	first := hash(request, nil)
	if first == "" {
		t.Fatal("authoritative upload replay evidence was empty")
	}

	otherScopeRequest := httptest.NewRequest(record.Method, request.URL.String(), nil)
	otherScopeRequest.Header = request.Header.Clone()
	otherScopeRequest = ensureStorefrontRouteTelemetryState(otherScopeRequest)
	security.Object.StoreID = "99999999-9999-4999-8999-999999999999"
	recordStorefrontRouteSecurityContext(otherScopeRequest, security, security.Object.TenantID)
	if second := hash(otherScopeRequest, nil); second == first {
		t.Fatalf("wrong-scope replay evidence reused hash %q", second)
	}
}

type uploadRouteSupportAuthorityStub struct {
	scope tenantscope.Scope
}

func (stub uploadRouteSupportAuthorityStub) ResolveExactUploadSupportAuthority(context.Context, string, string, string) (tenantscope.Scope, error) {
	return stub.scope, nil
}

func uploadRouteSecurityContext(actor authz.Actor, object authz.Object) RouteSecurityContext {
	return RouteSecurityContext{
		Actor: actor,
		TenantInput: authz.TenantResolutionInput{
			AuthenticatedTenantID: actor.TenantID, ObjectTenantID: object.TenantID, PlatformCaseTenantID: object.TenantID,
		},
		Object: object,
	}
}

func uploadRouteRecordForOperation(t *testing.T, operationID string) api.RouteRecord {
	t.Helper()
	for _, record := range api.RuntimeRouteRecords(testBuildInfo()) {
		if record.OperationID == operationID {
			return record
		}
	}
	t.Fatalf("route record %q not found", operationID)
	return api.RouteRecord{}
}
