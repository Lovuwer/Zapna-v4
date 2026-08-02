package httpserver

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/catalogimport"
	"github.com/zapna/core/internal/commercialconfig"
	"github.com/zapna/core/internal/mapping"
)

func TestOperatorImportRuntimeEnabledRequiresTypedDependencies(t *testing.T) {
	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatal("NewWithOptions did not fail closed for an enabled runtime with missing dependencies")
		}
		if !strings.Contains(fmt.Sprint(recovered), "missing typed dependencies") {
			t.Fatalf("panic = %v, want missing typed dependencies", recovered)
		}
	}()
	NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentLocal, OperatorImportRuntimeEnabled: true})
}

func TestOperatorImportRuntimeEnabledAcceptsTypedComposition(t *testing.T) {
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("NewWithOptions rejected a complete typed composition: %v", recovered)
		}
	}()
	NewWithOptions(testBuildInfo(), Options{
		Environment:                                  api.EnvironmentLocal,
		OperatorImportRuntimeEnabled:                 true,
		MappingHandlers:                              mapping.NewRuntimeHTTPHandlers(mapping.HTTPHandlerConfig{}),
		MappingRouteSecurityResolver:                 operatorImportTestSecurityResolver,
		MappingInternalRouteSecurityResolver:         operatorImportTestSecurityResolver,
		CatalogImportHandlers:                        catalogimport.NewHTTPHandlers(catalogimport.HTTPHandlerConfig{}),
		CatalogImportRouteSecurityResolver:           operatorImportTestSecurityResolver,
		CommercialConfigurationHandlers:              commercialconfig.NewHTTPHandlers(commercialconfig.HTTPHandlerConfig{}),
		CommercialConfigurationRouteSecurityResolver: operatorImportTestSecurityResolver,
		PublishedConfirmationHandler:                 http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
		PublishedConfirmationRouteSecurityResolver:   operatorImportTestSecurityResolver,
		OperatorImportRuntimeDependencyError:         "",
	})
}

func TestOperatorImportRuntimeDisabledRoutesFailClosed(t *testing.T) {
	server := NewWithOptions(testBuildInfo(), Options{
		Environment: api.EnvironmentLocal,
		CommercialConfigurationRouteSecurityResolver: operatorImportTestSecurityResolver,
	})
	request := httptest.NewRequest(http.MethodGet, "/v1/operator/commercial-configuration", nil)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	assertProblem(t, response, http.StatusServiceUnavailable, "system.dependency_unready")
}

func TestOperatorImportProductMutationsDoNotUseGenericHTTPIdempotency(t *testing.T) {
	server := NewWithOptions(testBuildInfo(), Options{
		Environment: api.EnvironmentLocal, Listener: api.ListenerPublic,
		MappingRouteSecurityResolver: operatorImportTestSecurityResolver,
	})
	request := httptest.NewRequest(http.MethodPost, "/v1/mapping/runs", strings.NewReader(`{}`))
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	assertProblem(t, response, http.StatusServiceUnavailable, "system.dependency_unready")
}

func TestOperatorImportRuntimeSeparatesListenersAndInternalVersion(t *testing.T) {
	public := NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentLocal, Listener: api.ListenerPublic})
	request := httptest.NewRequest(http.MethodGet, "/v1/internal/mapping/runs/00000000-0000-4000-8000-000000000001", nil)
	response := httptest.NewRecorder()
	public.ServeHTTP(response, request)
	assertProblem(t, response, http.StatusNotFound, "object.not_found")

	internal := NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentLocal, Listener: api.ListenerInternal})
	response = httptest.NewRecorder()
	internal.ServeHTTP(response, request)
	assertProblem(t, response, http.StatusUpgradeRequired, "api.internal_version_unsupported")
}

func TestOperatorImportInternalRateLimitPolicyIsCommitted(t *testing.T) {
	policy, ok := committedRuntimeRateLimitPolicy("internal.service.read.v1")
	if !ok {
		t.Fatal("internal.service.read.v1 is not present in the committed runtime policy")
	}
	if policy.Method != http.MethodGet || policy.BucketKeyTemplate != "actor:route" {
		t.Fatalf("internal service policy = %#v, want GET actor:route", policy)
	}
}

func TestOperatorImportTrustedContextReachesMappingAdapterProjection(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/v1/mapping/runs/00000000-0000-4000-8000-000000000001", nil)
	request.Header.Set(api.RequestIDHeader, "00000000-0000-4000-8000-000000000002")
	request = ensureStorefrontRouteTelemetryState(request)
	security := RouteSecurityContext{
		Actor: authz.Actor{
			ID: "actor-1", Type: "tenant_member", TenantID: "00000000-0000-4000-8000-000000000003",
			MembershipTenantIDs: []string{"00000000-0000-4000-8000-000000000003"},
		},
		TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: "00000000-0000-4000-8000-000000000003"},
		Object: authz.Object{
			TenantID: "00000000-0000-4000-8000-000000000003",
			StoreID:  "00000000-0000-4000-8000-000000000004", OutletID: "00000000-0000-4000-8000-000000000005",
		},
	}
	recordStorefrontRouteSecurityContext(request, security, security.Actor.TenantID)
	projected, err := MappingRequestContextFromRouteSecurity(request)
	if err != nil {
		t.Fatalf("MappingRequestContextFromRouteSecurity returned error: %v", err)
	}
	if projected.Context.Scope.TenantID != security.Actor.TenantID ||
		projected.Context.Scope.StoreID != security.Object.StoreID ||
		projected.Context.Scope.OutletID != security.Object.OutletID ||
		projected.Context.RequestID != request.Header.Get(api.RequestIDHeader) ||
		projected.Actor.ID != security.Actor.ID {
		t.Fatalf("projected trusted context = %#v, want actor/scope from route security", projected)
	}
	if projected.Context.Scope == (mapping.Scope{}) {
		t.Fatal("mapping adapter received an empty scope")
	}
}

func operatorImportTestSecurityResolver(_ *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
	const tenantID = "00000000-0000-4000-8000-000000000003"
	return RouteSecurityContext{
		Actor: authz.Actor{
			ID: "actor-1", Type: "tenant_member", TenantID: tenantID,
			Capabilities: []string{record.Capability}, MembershipTenantIDs: []string{tenantID},
		},
		TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: tenantID, ObjectTenantID: tenantID},
		Object: authz.Object{
			ID: "operator-import-route", Type: record.ObjectPredicate, TenantID: tenantID,
			StoreID: "00000000-0000-4000-8000-000000000004", OutletID: "00000000-0000-4000-8000-000000000005", Exists: true,
		},
	}, nil
}
