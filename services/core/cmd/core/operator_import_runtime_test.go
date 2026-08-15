package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/catalogimport"
	"github.com/zapna/core/internal/commercialconfig"
	"github.com/zapna/core/internal/mapping"
)

func TestValidateRuntimeOperatorImportConfigRequiresDatabaseAndCursor(t *testing.T) {
	base := runtimeConfig{OperatorImportRuntimeEnabled: true}
	if err := validateRuntimeOperatorImportConfig(base); err == nil || !strings.Contains(err.Error(), "ZAPNA_DATABASE_URL") {
		t.Fatalf("validateRuntimeOperatorImportConfig() = %v, want database requirement", err)
	}
	base.RegistryDatabaseURL = "postgres://operator-import"
	if err := validateRuntimeOperatorImportConfig(base); err == nil || !strings.Contains(err.Error(), "CURSOR_SECRET") {
		t.Fatalf("validateRuntimeOperatorImportConfig() = %v, want cursor secret requirement", err)
	}
	base.OperatorImportMappingCursorSecret = strings.Repeat("c", 32)
	if err := validateRuntimeOperatorImportConfig(base); err == nil || !strings.Contains(err.Error(), "service identity") {
		t.Fatalf("validateRuntimeOperatorImportConfig() = %v, want internal service identity requirement", err)
	}
}

func TestValidateRuntimeOperatorImportGeminiConfigDoesNotExposeAPIKey(t *testing.T) {
	const secret = "gemini-api-key-never-print"
	config := runtimeConfig{
		OperatorImportRuntimeEnabled:       true,
		RegistryDatabaseURL:                "postgres://operator-import",
		OperatorImportMappingCursorSecret:  strings.Repeat("c", 32),
		OperatorImportMappingProvider:      "gemini",
		OperatorImportMappingModel:         "gemini-2.5-flash",
		OperatorImportMappingAllowedModels: []string{"gemini-2.5-flash"},
		OperatorImportMappingAPIKey:        secret,
		OperatorImportMappingTimeout:       5 * time.Second,
	}
	setValidOperatorImportMappingInternalIdentity(&config)
	config.OperatorImportMappingAPIKey = ""
	err := validateRuntimeOperatorImportConfig(config)
	if err == nil || strings.Contains(err.Error(), secret) {
		t.Fatalf("validateRuntimeOperatorImportConfig() = %v, want closed Gemini config error without secret", err)
	}
	config.OperatorImportMappingAPIKey = secret
	if err := validateRuntimeOperatorImportConfig(config); err != nil {
		t.Fatalf("valid Gemini runtime config rejected: %v", err)
	}
}

func setValidOperatorImportMappingInternalIdentity(config *runtimeConfig) {
	config.OperatorImportMappingInternalTokenHash = strings.Repeat("a", 64)
	config.OperatorImportMappingInternalActorID = "00000000-0000-4000-8000-000000000131"
	config.OperatorImportMappingInternalTenantID = "00000000-0000-4000-8000-000000000132"
	config.OperatorImportMappingInternalStoreID = "00000000-0000-4000-8000-000000000133"
	config.OperatorImportMappingInternalOutletID = "00000000-0000-4000-8000-000000000134"
}

func TestOperatorImportInternalMappingResolverRequiresScopedServiceToken(t *testing.T) {
	const token = "operator-import-internal-test-token"
	config := runtimeConfig{}
	setValidOperatorImportMappingInternalIdentity(&config)
	config.OperatorImportMappingInternalTokenHash = sha256Hex(token)
	resolver := productionOperatorImportMappingInternalRouteSecurityResolver(config)
	record := api.RouteRecord{
		OperationID:     "internalGetMappingRun",
		Capability:      authz.CapabilityMappingRunRead,
		ObjectPredicate: "mapping_run",
	}
	request := httptest.NewRequest(http.MethodGet, "/v1/internal/mapping/runs/00000000-0000-4000-8000-000000000135", nil)
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("mapping_run_id", "00000000-0000-4000-8000-000000000135")
	request = request.WithContext(context.WithValue(request.Context(), chi.RouteCtxKey, routeContext))
	request.Header.Set("X-Zapna-Tenant-ID", config.OperatorImportMappingInternalTenantID)
	request.Header.Set("X-Zapna-Store-ID", config.OperatorImportMappingInternalStoreID)
	request.Header.Set("X-Zapna-Outlet-ID", config.OperatorImportMappingInternalOutletID)
	if _, err := resolver(request, record); err == nil {
		t.Fatal("internal mapping resolver accepted a request without a service token")
	}
	request.Header.Set("Authorization", "Bearer "+token)
	security, err := resolver(request, record)
	if err != nil {
		t.Fatalf("internal mapping resolver rejected scoped service token: %v", err)
	}
	if security.Actor.Type != "service" || security.Object.ID != "00000000-0000-4000-8000-000000000135" {
		t.Fatalf("internal mapping security = %#v", security)
	}
}

func TestOperatorImportPublicResolverChecksCapabilityBeforeAuthoritativeOutlet(t *testing.T) {
	const tenantID = "00000000-0000-4000-8000-000000000141"
	const actorID = "00000000-0000-4000-8000-000000000142"
	const storeID = "00000000-0000-4000-8000-000000000143"
	const outletID = "00000000-0000-4000-8000-000000000144"
	session := &visibilityRouteAuthSessionStub{response: authstepup.RouteAuthContextResponse{
		Context: authstepup.AuthContext{
			ActorID: actorID, ActorType: authstepup.ActorTypeTenantMember, TenantID: tenantID,
			Capabilities: authstepup.CapabilitySnapshot{},
		},
	}}
	reader := &operatorImportScopeReaderStub{snapshot: commercialconfig.CurrentSnapshot{OutletExists: true}}
	resolver := productionOperatorImportRouteSecurityResolver(session, reader)
	record := api.RouteRecord{
		Method: http.MethodPost, Path: "/v1/mapping/runs", OperationID: "createMappingRun",
		Capability: authz.CapabilityMappingRunCreate, ObjectPredicate: authz.PredicateCatalogImportRunTenantStoreOutletMembership,
	}
	request := httptest.NewRequest(http.MethodPost, "/v1/mapping/runs", nil)
	request.Header.Set(api.RequestIDHeader, "00000000-0000-4000-8000-000000000145")
	request.Header.Set("X-Zapna-Store-ID", storeID)
	request.Header.Set("X-Zapna-Outlet-ID", outletID)
	if _, err := resolver(request, record); !errors.Is(err, authz.ErrCapabilityMissing) {
		t.Fatalf("missing capability error = %v, want capability denial", err)
	}
	if reader.calls != 0 {
		t.Fatalf("outlet authority calls before capability = %d, want 0", reader.calls)
	}

	session.response.Context.Capabilities = authstepup.CapabilitySnapshot{Capabilities: []string{authz.CapabilityMappingRunCreate}}
	security, err := resolver(request, record)
	if err != nil {
		t.Fatalf("authorized scope resolver returned error: %v", err)
	}
	if reader.calls != 1 || security.Object.StoreID != storeID || security.Object.OutletID != outletID {
		t.Fatalf("security = %#v, authority calls = %d", security, reader.calls)
	}
	if session.request.ClientSurface != authstepup.OperatorWebClientSurface {
		t.Fatalf("route auth client surface = %q, want %q", session.request.ClientSurface, authstepup.OperatorWebClientSurface)
	}
	reader.snapshot = commercialconfig.CurrentSnapshot{}
	if _, err := resolver(request, record); err == nil || err.Error() != "object.not_found" {
		t.Fatalf("missing outlet error = %v, want concealed not found", err)
	}
}

type operatorImportScopeReaderStub struct {
	snapshot commercialconfig.CurrentSnapshot
	err      error
	calls    int
}

func (reader *operatorImportScopeReaderStub) ReadCurrentSnapshot(
	_ context.Context,
	_ commercialconfig.ReadCurrentQuery,
) (commercialconfig.CurrentSnapshot, error) {
	reader.calls++
	return reader.snapshot, reader.err
}

func TestBuildOperatorImportMappingRuntimeProviderNoneDoesNotCreateWorker(t *testing.T) {
	runtime, err := buildOperatorImportMappingRuntime(runtimeConfig{
		OperatorImportMappingProvider:     string(mapping.ProviderNone),
		OperatorImportMappingCursorSecret: strings.Repeat("c", 32),
	}, &pgxpool.Pool{})
	if err != nil {
		t.Fatalf("buildOperatorImportMappingRuntime() = %v", err)
	}
	if runtime == nil || runtime.Provider != nil || runtime.JobHandler != nil {
		t.Fatalf("provider-none runtime = %#v, want no provider worker", runtime)
	}
}

func TestOperatorImportProviderWorkerLifecycleIsSafeWhenProviderDisabled(t *testing.T) {
	runtime := &operatorImportRuntime{}
	stop, err := runtime.StartMappingProviderWorker(context.Background())
	if err != nil {
		t.Fatalf("StartMappingProviderWorker() = %v", err)
	}
	if stop == nil {
		t.Fatal("StartMappingProviderWorker() returned nil stop")
	}
	if err := stop(); err != nil {
		t.Fatalf("stop disabled provider worker: %v", err)
	}
	if err := runtime.StopMappingProviderWorker(); err != nil {
		t.Fatalf("repeat stop disabled provider worker: %v", err)
	}
}

func TestOperatorImportCatalogEmergencyPauseReachesProductGuard(t *testing.T) {
	guards := operatorImportCatalogGuards(runtimeConfig{
		OperatorImportCatalogCreateEnabled:   true,
		OperatorImportCatalogValidateEnabled: true,
		OperatorImportCatalogApproveEnabled:  true,
		OperatorImportCatalogApplyEnabled:    true,
		OperatorImportCatalogEmergencyPaused: true,
	})
	for _, action := range []catalogimport.GuardedAction{
		catalogimport.GuardedActionCreate,
		catalogimport.GuardedActionValidate,
		catalogimport.GuardedActionApprove,
		catalogimport.GuardedActionApply,
	} {
		decision := catalogimport.EvaluateGuard(action, catalogimport.GuardSnapshot(guards))
		if decision.Allowed || decision.Reason != catalogimport.GuardReasonEmergencyPaused {
			t.Fatalf("%s guard decision = %#v, want emergency pause denial", action, decision)
		}
	}
	if decision := catalogimport.EvaluateGuard(catalogimport.GuardedActionRepair, catalogimport.GuardSnapshot(guards)); !decision.Allowed {
		t.Fatalf("repair guard decision = %#v, want emergency-pause exception", decision)
	}
}

func TestOperatorImportRuntimeEnableDoesNotEnableCatalogMutationGuards(t *testing.T) {
	guards := operatorImportCatalogGuards(runtimeConfig{OperatorImportRuntimeEnabled: true})
	for _, action := range []catalogimport.GuardedAction{
		catalogimport.GuardedActionCreate,
		catalogimport.GuardedActionValidate,
		catalogimport.GuardedActionApprove,
		catalogimport.GuardedActionApply,
	} {
		decision := catalogimport.EvaluateGuard(action, catalogimport.GuardSnapshot(guards))
		if decision.Allowed || decision.Reason != catalogimport.GuardReasonDisabled {
			t.Fatalf("%s guard decision = %#v, want explicit default-off denial", action, decision)
		}
	}
}

func TestOperatorImportCatalogApprovalPolicyIsExplicit(t *testing.T) {
	strict := operatorImportCatalogApprovalPolicy(runtimeConfig{
		CatalogApprovalMode: catalogApprovalModeTwoPerson,
	})
	if strict.AllowCreatorApproval {
		t.Fatal("two-person catalog approval allowed the import creator")
	}
	owner := operatorImportCatalogApprovalPolicy(runtimeConfig{
		CatalogApprovalMode: catalogApprovalModeOwner,
	})
	if !owner.AllowCreatorApproval {
		t.Fatal("owner catalog approval did not allow the import creator")
	}
}
