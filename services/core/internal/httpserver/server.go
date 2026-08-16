package httpserver

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/buildinfo"
	"github.com/zapna/core/internal/catalog"
	"github.com/zapna/core/internal/catalogimport"
	"github.com/zapna/core/internal/commercialconfig"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/fulfilmentwindows"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/importparser"
	"github.com/zapna/core/internal/mapping"
	"github.com/zapna/core/internal/observability"
	"github.com/zapna/core/internal/orderroot"
	"github.com/zapna/core/internal/owneronboarding"
	"github.com/zapna/core/internal/pagination"
	"github.com/zapna/core/internal/ratelimit"
	"github.com/zapna/core/internal/serviceability"
	"github.com/zapna/core/internal/sourcetruth"
	"github.com/zapna/core/internal/tenantscope"
	"github.com/zapna/core/internal/uploads"
)

type Options struct {
	Environment string
	Listener    string
	Readiness   api.ReadinessChecker
	Now         func() time.Time

	RouteLifecycleOverrides                       map[string]apiversioning.RouteLifecycleDecision
	CompatibilityPolicy                           *apiversioning.CompatibilityPolicy
	CompatibilityStateResolver                    apiversioning.CompatibilityStateResolver
	CompatibilityTelemetry                        apiversioning.RawCompatibilityTelemetrySink
	MobileKillSwitch                              MobileKillSwitchEvaluator
	MobileSurfaceRegistered                       MobileSurfaceRegistrationEvaluator
	WebBuilds                                     map[string]apiversioning.WebBuildPolicy
	StepUpJWKSProvider                            authstepup.StepUpJWKSProvider
	OwnerSignupService                            owneronboarding.SignupAPI
	OwnerStoreShellReader                         owneronboarding.StoreShellReader
	OwnerStoreShellRouteSecurityResolver          RouteSecurityResolver
	OTPService                                    authstepup.OTPAPI
	SessionService                                authstepup.SessionAPI
	DeviceBindingEnrollmentService                authstepup.DeviceBindingEnrollmentAPI
	StepUpChallengeService                        authstepup.StepUpChallengeAPI
	TOTPService                                   authstepup.TOTPAPI
	StepUpRouteSecurityResolver                   RouteSecurityResolver
	SupportRecoveryService                        authstepup.SupportRecoveryAPI
	IdempotencyStore                              idempotency.Store
	IdempotencyAuditWriter                        audit.Writer
	RouteSecurityResolver                         RouteSecurityResolver
	SourceTruthGuardrailRouteSecurityResolver     RouteSecurityResolver
	SourceTruthGuardrailEventStore                sourcetruth.GuardrailEventStore
	SourceTruthDiagnosticsRouteSecurityResolver   RouteSecurityResolver
	SourceTruthDiagnosticsEventReader             sourcetruth.GuardrailSupportEventReader
	SourceTruthFlags                              sourcetruth.SourceTruthFlags
	CatalogReadDataSource                         catalog.PublishedReadDataSource
	CatalogReadRouteSecurityResolver              RouteSecurityResolver
	CatalogPublishDataSource                      catalog.PublishApplyDataSource
	CatalogPublishCommandResolver                 catalog.PublishApplyCommandResolver
	CatalogPublishRouteSecurityResolver           RouteSecurityResolver
	CatalogPublishApprovalVerifier                catalog.PublishApprovalVerifier
	CatalogSnapshotDataSource                     catalog.SnapshotDataSource
	CatalogSnapshotRouteSecurityResolver          RouteSecurityResolver
	CatalogVisibilityDataSource                   catalog.VisibilityDataSource
	CatalogPrimaryImageDataSource                 catalog.PrimaryImageDataSource
	CatalogVisibilityRouteSecurityResolver        RouteSecurityResolver
	CatalogGuardSnapshot                          catalog.CatalogGuardSnapshot
	OrderAdmissionService                         orderroot.AdmissionAPI
	OrderAdmissionRouteSecurityResolver           RouteSecurityResolver
	CustomerCartService                           orderroot.CartAPI
	CustomerCartRouteSecurityResolver             RouteSecurityResolver
	CustomerCheckoutService                       orderroot.CheckoutAPI
	CustomerCheckoutRouteSecurityResolver         RouteSecurityResolver
	FulfilmentWindowService                       *fulfilmentwindows.Service
	OperatorFulfilmentWindowRouteSecurityResolver RouteSecurityResolver
	FulfilmentService                             orderroot.FulfilmentAPI
	FulfilmentRouteSecurityResolver               RouteSecurityResolver
	OrderReadService                              orderroot.OrderReadAPI
	OrderReadRouteSecurityResolver                RouteSecurityResolver
	CustomerAddressService                        serviceability.ConfirmAPI
	CustomerAddressRouteSecurityResolver          RouteSecurityResolver
	CustomerLocationProvider                      serviceability.LocationProvider
	OperatorStoreSettingsService                  serviceability.StoreSettingsAPI
	OperatorStoreSettingsSecurityResolver         RouteSecurityResolver
	OperatorServiceabilityPolicyService           serviceability.PolicyConfigurationAPI
	OperatorServiceabilityPolicySecurityResolver  RouteSecurityResolver
	UploadCreator                                 *uploads.UploadService
	UploadFinalizer                               *uploads.UploadFinalizer
	UploadAccess                                  *uploads.UploadAccessService
	UploadObservability                           uploads.UploadHTTPEventRecorder
	UploadRouteSecurityResolver                   RouteSecurityResolver
	UploadReadiness                               *uploads.UploadReadinessService
	UploadReadyForParseRouteSecurityResolver      RouteSecurityResolver
	UploadReadyImageRouteSecurityResolver         RouteSecurityResolver
	UploadVariantOrigin                           uploads.VariantOriginAuthority
	UploadVariantOriginRouteSecurityResolver      RouteSecurityResolver
	ParseRunStarter                               *importparser.ParseRunStarter
	ParseRunReader                                *importparser.ParseRunReadService
	ParseRunRouteSecurityResolver                 RouteSecurityResolver
	ParseRunSampleRouteSecurityResolver           RouteSecurityResolver
	ParseRunHandoffRouteSecurityResolver          RouteSecurityResolver
	MappingHandlers                               *mapping.RuntimeHTTPHandlers
	MappingRouteSecurityResolver                  RouteSecurityResolver
	MappingInternalRouteSecurityResolver          RouteSecurityResolver
	CatalogImportHandlers                         *catalogimport.HTTPHandlers
	CatalogImportRouteSecurityResolver            RouteSecurityResolver
	CommercialConfigurationHandlers               *commercialconfig.HTTPHandlers
	CommercialConfigurationRouteSecurityResolver  RouteSecurityResolver
	PublishedConfirmationHandler                  http.Handler
	PublishedConfirmationRouteSecurityResolver    RouteSecurityResolver
	OperatorImportRuntimeEnabled                  bool
	OperatorImportRuntimeDependencyError          string
	AdminService                                  *apiversioning.AdminService
	AdminContextResolver                          AdminContextResolver
	InternalContractBearerTokenSHA256             string
	PaginationCursorSecret                        string
	CatalogReadPaginationCursorSecret             string
	MetaRateLimit                                 int
	MetaRateLimitWindow                           time.Duration
}

type MobileKillSwitchEvaluator func(*http.Request, apiversioning.MobileHeaders, apiversioning.RouteContext) bool
type MobileSurfaceRegistrationEvaluator func(apiversioning.MobileHeaders, string) bool
type AdminContextResolver func(*http.Request, string) (apiversioning.AdminRequestContext, error)
type RouteSecurityResolver func(*http.Request, api.RouteRecord) (RouteSecurityContext, error)

type RouteSecurityContext struct {
	Actor       authz.Actor
	TenantInput authz.TenantResolutionInput
	Object      authz.Object
	// AuthContext and ActorTenantIDs carry the sealed V2-026 identity context
	// into product-owned protected adapters. They are populated by the trusted
	// route-security resolver and are never decoded from request payloads.
	AuthContext    authstepup.AuthContext
	ActorTenantIDs []string
}

type adminActorContextKey struct{}

func New(info buildinfo.Info) http.Handler {
	return NewWithOptions(info, Options{Environment: api.EnvironmentLocal})
}

func NewWithOptions(info buildinfo.Info, options Options) http.Handler {
	if options.Environment == "" {
		options.Environment = api.EnvironmentLocal
	}
	inventoryListener := options.Listener
	if inventoryListener == "" {
		inventoryListener = listenerCombinedCompatibility
		options.Listener = api.ListenerInternal
	}
	if options.Readiness == nil {
		options.Readiness = api.NewStaticReadinessChecker()
	}
	if options.Now == nil {
		options.Now = func() time.Time { return time.Now().UTC() }
	}
	if options.SourceTruthFlags.IsZero() {
		options.SourceTruthFlags = sourcetruth.DefaultSourceTruthFlags()
	}
	validateOperatorImportRuntimeComposition(options)
	routeRecordList := api.RuntimeRouteRecords(info)
	controlPlan := newRuntimeRouteControlPlan(routeRecordList)
	routeRecords := routeRecordsByKey(routeRecordList)
	routeLimiter := ratelimit.NewLimiter()
	routeLimiter.Now = options.Now
	metaPolicy, _ := committedRuntimeRateLimitPolicy("public.meta.read.v1")

	router := newListenerRouter(inventoryListener, routeRecords)
	router.Use(correlationMiddleware)
	router.NotFound(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
	})

	healthRecord := routeRecords[routeKey(http.MethodGet, "/health")]
	registerRuntimeRouteControls(controlPlan, healthRecord, runtimeControlEvidence(runtimeControlAudit, "base_route_lifecycle"))
	router.Get("/health", withRouteLifecycle(healthRecord, options, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, api.HealthResponse{
			Service:   info.Service,
			Status:    "ok",
			Version:   info.Version,
			CheckedAt: time.Now().UTC().Format(time.RFC3339),
		})
	}))

	readinessRecord := routeRecords[routeKey(http.MethodGet, "/readiness")]
	registerRuntimeRouteControls(controlPlan, readinessRecord, runtimeControlEvidence(runtimeControlAudit, "base_route_lifecycle"))
	router.Get("/readiness", withRouteLifecycle(readinessRecord, options, func(w http.ResponseWriter, r *http.Request) {
		if options.Listener != api.ListenerInternal {
			writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
			return
		}
		if internalContractRequired(options) && !internalAPIVersionAllowed(r, options) {
			writeProblem(w, r, api.NewProblem("api.internal_version_unsupported", requestIDFromResponse(w), nil, map[string]any{"required_internal_api_version": apiversioning.InternalAPIVersion}), nil)
			return
		}
		if !internalControlAccessAllowed(r, options, readinessRecord.Capability) {
			writeProblem(w, r, api.NewProblem("auth.identity_session_invalid", requestIDFromResponse(w), nil, nil), nil)
			return
		}
		statuses := options.Readiness.Check(r.Context())
		dependencies := map[string]api.DependencyStatus{}
		ready := true
		for _, status := range statuses {
			dependencies[status.Name] = status
			if !status.Ready {
				ready = false
			}
		}
		if !ready {
			w.Header().Set("Retry-After", "1")
			writeProblem(w, r, api.NewProblem("system.dependency_unready", requestIDFromResponse(w), nil, map[string]any{"dependencies": dependencies}), nil)
			return
		}
		writeJSON(w, http.StatusOK, api.ReadinessResponse{
			Service:      info.Service,
			Status:       "ready",
			Version:      info.Version,
			CheckedAt:    time.Now().UTC().Format(time.RFC3339),
			Dependencies: dependencies,
		})
	}))

	metricsRecord := routeRecords[routeKey(http.MethodGet, "/metrics")]
	registerRuntimeRouteControls(controlPlan, metricsRecord, runtimeControlEvidence(runtimeControlAudit, "base_route_lifecycle"))
	router.Get("/metrics", withRouteLifecycle(metricsRecord, options, func(w http.ResponseWriter, r *http.Request) {
		if options.Listener != api.ListenerInternal {
			writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
			return
		}
		if !internalAPIVersionAllowed(r, options) {
			writeProblem(w, r, api.NewProblem("api.internal_version_unsupported", requestIDFromResponse(w), nil, map[string]any{"required_internal_api_version": apiversioning.InternalAPIVersion}), nil)
			return
		}
		if !internalControlAccessAllowed(r, options, metricsRecord.Capability) {
			writeProblem(w, r, api.NewProblem("auth.identity_session_invalid", requestIDFromResponse(w), nil, nil), nil)
			return
		}
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("storefront_api_http_requests_total 0\n"))
		_, _ = w.Write([]byte(observability.StorefrontPrometheusMetricText()))
		_, _ = w.Write([]byte(apiversioning.PrometheusMetricText()))
	}))

	openAPIRecord := routeRecords[routeKey(http.MethodGet, "/v1/openapi.json")]
	registerRuntimeRouteControls(controlPlan, openAPIRecord,
		runtimeControlEvidence(runtimeControlRateLimit, "http_rate_limiter_policy_v1"),
		runtimeControlEvidence(runtimeControlAudit, "openapi_contract_handler"),
	)
	router.Get("/v1/openapi.json", withRouteLifecycle(openAPIRecord, options, withRouteRateLimit(openAPIRecord, options, routeLimiter, func(r *http.Request) string {
		return clientIP(r.RemoteAddr) + ":" + openAPIRecord.Path
	}, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if options.Listener == api.ListenerInternal && !internalAPIVersionAllowed(r, options) {
			recordOpenAPIAccess(options, "internal_version_unsupported")
			writeProblem(w, r, api.NewProblem("api.internal_version_unsupported", requestIDFromResponse(w), nil, map[string]any{"required_internal_api_version": apiversioning.InternalAPIVersion}), nil)
			return
		}
		if !openAPIAccessAllowed(r, options) {
			code := "object.not_found"
			if options.Listener == api.ListenerInternal {
				code = "auth.identity_session_invalid"
			}
			recordOpenAPIAccess(options, "denied")
			writeProblem(w, r, api.NewProblem(code, requestIDFromResponse(w), nil, nil), nil)
			return
		}
		data, err := api.GenerateOpenAPIJSON(info)
		if err != nil {
			recordOpenAPIAccess(options, "error")
			writeProblem(w, r, api.NewProblem("system.internal", requestIDFromResponse(w), nil, nil), nil)
			return
		}
		recordOpenAPIAccess(options, "allowed")
		apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
			RequestID:     requestIDFromResponse(w),
			APIVersion:    apiversioning.DefaultAPIVersion,
			SchemaVersion: apiversioning.DefaultSchemaVersion,
		})
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	})))

	versionRecord := routeRecords[routeKey(http.MethodGet, "/v1/version")]
	registerRuntimeRouteControls(controlPlan, versionRecord,
		runtimeControlEvidence(runtimeControlRateLimit, "http_rate_limiter_policy_v1"),
		runtimeControlEvidence(runtimeControlAudit, "base_route_lifecycle"),
	)
	router.Get("/v1/version", withRouteLifecycle(versionRecord, options, withRouteRateLimit(versionRecord, options, routeLimiter, func(r *http.Request) string {
		return clientIP(r.RemoteAddr) + ":" + versionRecord.Path
	}, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, api.NewSuccessEnvelope(map[string]any{
			"service":        info.Service,
			"version":        info.Version,
			"build_sha":      info.BuildSHA,
			"schema_version": info.SchemaVersion,
			"api_version":    apiversioning.DefaultAPIVersion,
		}, requestIDFromResponse(w), apiversioning.DefaultAPIVersion, options.Now()))
	})))

	catalogReadHandler := catalog.NewPublishedReadHTTPHandler(catalog.PublishedReadHTTPConfig{
		DataSource:             options.CatalogReadDataSource,
		GuardSnapshot:          options.CatalogGuardSnapshot,
		ScopeResolver:          catalogReadScopeFromRouteSecurity,
		Now:                    options.Now,
		PaginationCursorSecret: catalogReadPaginationSecret(options),
	})
	for _, catalogRoute := range []struct {
		method string
		path   string
	}{
		{method: http.MethodGet, path: "/v1/catalog/categories"},
		{method: http.MethodGet, path: "/v1/catalog/listings"},
		{method: http.MethodGet, path: "/v1/catalog/listings/{listing_id}"},
	} {
		record := routeRecords[routeKey(catalogRoute.method, catalogRoute.path)]
		registerRuntimeRouteControls(controlPlan, record,
			runtimeControlEvidence(runtimeControlTenant, "catalog_read_authenticated_tenant_context"),
			runtimeControlEvidence(runtimeControlRateLimit, "catalog_read_rate_limit_policy"),
			runtimeControlEvidence(runtimeControlAudit, "catalog_read_response_audit_metadata"),
		)
		catalogRuntimeHandler := func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
			catalogReadHandler.ServeHTTP(w, r)
		}
		catalogRouteOptions := options
		if options.CatalogReadRouteSecurityResolver != nil {
			catalogRouteOptions.RouteSecurityResolver = options.CatalogReadRouteSecurityResolver
		} else if options.Environment == api.EnvironmentProduction {
			catalogRouteOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
		}
		securedHandler := withRouteSecurityControls(record, catalogRouteOptions, routeLimiter, catalogRuntimeHandler)
		router.Get(catalogRoute.path, withRouteLifecycle(record, options, securedHandler))
	}

	registerOrderRootRoutes(router, routeRecords, options, routeLimiter, controlPlan)
	registerFulfilmentWindowRoutes(router, routeRecords, options, routeLimiter, controlPlan)
	registerCustomerAddressRoutes(router, routeRecords, options, routeLimiter, controlPlan)

	catalogPublishRecord := routeRecords[routeKey(http.MethodPost, "/v1/internal/catalog/publish")]
	registerRuntimeRouteControls(controlPlan, catalogPublishRecord,
		runtimeControlEvidence(runtimeControlTenant, "catalog_publish_worker_tenant_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "admin_high_risk_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "http_idempotency_middleware"),
		runtimeControlEvidence(runtimeControlAudit, "catalog_publish_apply_audit"),
	)
	catalogPublishHandler := catalog.NewPublishApplyHTTPHandler(catalog.PublishApplyHTTPConfig{
		DataSource:       options.CatalogPublishDataSource,
		CommandResolver:  options.CatalogPublishCommandResolver,
		GuardSnapshot:    options.CatalogGuardSnapshot,
		ScopeResolver:    catalogPublishScopeFromRouteSecurity,
		ApprovalVerifier: options.CatalogPublishApprovalVerifier,
		AuditWriter:      options.IdempotencyAuditWriter,
		Now:              options.Now,
	})
	catalogPublishOptions := options
	if options.CatalogPublishRouteSecurityResolver != nil {
		catalogPublishOptions.RouteSecurityResolver = options.CatalogPublishRouteSecurityResolver
	} else if options.Environment == api.EnvironmentProduction {
		catalogPublishOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
	}
	catalogPublishRuntimeHandler := withRouteSecurityControls(catalogPublishRecord, catalogPublishOptions, routeLimiter, func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
		catalogPublishHandler.ServeHTTP(w, r)
	})
	router.Post("/v1/internal/catalog/publish", withRouteLifecycle(catalogPublishRecord, options, func(w http.ResponseWriter, r *http.Request) {
		if options.Listener != api.ListenerInternal {
			writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
			return
		}
		if internalContractRequired(options) && !internalAPIVersionAllowed(r, options) {
			writeProblem(w, r, api.NewProblem("api.internal_version_unsupported", requestIDFromResponse(w), nil, map[string]any{"required_internal_api_version": apiversioning.InternalAPIVersion}), nil)
			return
		}
		catalogPublishRuntimeHandler(w, r)
	}))

	catalogSnapshotRecord := routeRecords[routeKey(http.MethodPost, "/v1/internal/catalog/listings/{listing_id}/snapshot")]
	registerRuntimeRouteControls(controlPlan, catalogSnapshotRecord,
		runtimeControlEvidence(runtimeControlTenant, "catalog_snapshot_worker_tenant_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "admin_high_risk_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "http_idempotency_middleware"),
		runtimeControlEvidence(runtimeControlAudit, "catalog_snapshot_checkout_audit"),
	)
	catalogSnapshotHandler := catalog.NewSnapshotHTTPHandler(catalog.SnapshotHTTPConfig{
		DataSource:    options.CatalogSnapshotDataSource,
		GuardSnapshot: options.CatalogGuardSnapshot,
		ScopeResolver: catalogSnapshotScopeFromRouteSecurity,
		AuditWriter:   options.IdempotencyAuditWriter,
		Now:           options.Now,
	})
	catalogSnapshotOptions := options
	if options.CatalogSnapshotRouteSecurityResolver != nil {
		catalogSnapshotOptions.RouteSecurityResolver = options.CatalogSnapshotRouteSecurityResolver
	} else if options.Environment == api.EnvironmentProduction {
		catalogSnapshotOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
	}
	catalogSnapshotRuntimeHandler := withRouteSecurityControls(catalogSnapshotRecord, catalogSnapshotOptions, routeLimiter, func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
		catalogSnapshotHandler.ServeHTTP(w, r)
	})
	router.Post("/v1/internal/catalog/listings/{listing_id}/snapshot", withRouteLifecycle(catalogSnapshotRecord, options, func(w http.ResponseWriter, r *http.Request) {
		if options.Listener != api.ListenerInternal {
			writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
			return
		}
		if internalContractRequired(options) && !internalAPIVersionAllowed(r, options) {
			writeProblem(w, r, api.NewProblem("api.internal_version_unsupported", requestIDFromResponse(w), nil, map[string]any{"required_internal_api_version": apiversioning.InternalAPIVersion}), nil)
			return
		}
		catalogSnapshotRuntimeHandler(w, r)
	}))

	operatorCatalogRecord := routeRecords[routeKey(http.MethodGet, "/v1/operator/catalog/listings")]
	registerRuntimeRouteControls(controlPlan, operatorCatalogRecord,
		runtimeControlEvidence(runtimeControlTenant, "operator_catalog_tenant_context"),
		runtimeControlEvidence(runtimeControlObject, "operator_catalog_outlet_scope"),
		runtimeControlEvidence(runtimeControlRateLimit, "admin_default_policy"),
		runtimeControlEvidence(runtimeControlAudit, "operator_catalog_response_audit_metadata"),
	)
	operatorCatalogHandler := catalog.NewOperatorCatalogHTTPHandler(catalog.OperatorCatalogHTTPConfig{
		DataSource:    options.CatalogPrimaryImageDataSource,
		GuardSnapshot: options.CatalogGuardSnapshot,
		ScopeResolver: catalogVisibilityScopeFromRouteSecurity,
		Now:           options.Now,
	})
	operatorCatalogOptions := options
	if options.CatalogVisibilityRouteSecurityResolver != nil {
		operatorCatalogOptions.RouteSecurityResolver = options.CatalogVisibilityRouteSecurityResolver
	} else if options.Environment == api.EnvironmentProduction {
		operatorCatalogOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
	}
	operatorCatalogRuntimeHandler := withRouteSecurityControls(operatorCatalogRecord, operatorCatalogOptions, routeLimiter, func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
		operatorCatalogHandler.ServeHTTP(w, r)
	})
	router.Get("/v1/operator/catalog/listings", withRouteLifecycle(operatorCatalogRecord, options, func(w http.ResponseWriter, r *http.Request) {
		if options.Listener != api.ListenerPublic {
			writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
			return
		}
		operatorCatalogRuntimeHandler(w, r)
	}))

	catalogVisibilityRecord := routeRecords[routeKey(http.MethodPost, "/v1/operator/catalog/listings/{listing_id}/visibility")]
	registerRuntimeRouteControls(controlPlan, catalogVisibilityRecord,
		runtimeControlEvidence(runtimeControlTenant, "catalog_visibility_operator_tenant_context"),
		runtimeControlEvidence(runtimeControlObject, "catalog_visibility_operator_outlet_scope"),
		runtimeControlEvidence(runtimeControlRateLimit, "admin_high_risk_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "http_idempotency_middleware"),
		runtimeControlEvidence(runtimeControlAudit, "catalog_visibility_audit"),
	)
	catalogVisibilityHandler := catalog.NewVisibilityHTTPHandler(catalog.VisibilityHTTPConfig{
		DataSource:    options.CatalogVisibilityDataSource,
		GuardSnapshot: options.CatalogGuardSnapshot,
		ScopeResolver: catalogVisibilityScopeFromRouteSecurity,
		AuditWriter:   options.IdempotencyAuditWriter,
		Now:           options.Now,
	})
	catalogVisibilityOptions := options
	if options.CatalogVisibilityRouteSecurityResolver != nil {
		catalogVisibilityOptions.RouteSecurityResolver = options.CatalogVisibilityRouteSecurityResolver
	} else if options.Environment == api.EnvironmentProduction {
		catalogVisibilityOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
	}
	catalogVisibilityRuntimeHandler := withRouteSecurityControls(catalogVisibilityRecord, catalogVisibilityOptions, routeLimiter, func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
		catalogVisibilityHandler.ServeHTTP(w, r)
	})
	catalogVisibilityDisabledHandler := withRouteRateLimit(catalogVisibilityRecord, catalogVisibilityOptions, routeLimiter, func(r *http.Request) string {
		return clientIP(r.RemoteAddr) + ":" + catalogVisibilityRecord.Method + ":" + catalogVisibilityRecord.Path
	}, func(w http.ResponseWriter, r *http.Request) {
		decision := catalog.EvaluateGuard(catalog.GuardedActionOperatorVisibility, options.CatalogGuardSnapshot)
		writeProblem(w, r, api.NewProblem(string(decision.ProblemCode), requestIDFromResponse(w), nil, map[string]any{
			"guard":       string(decision.GuardName),
			"reason_code": decision.ReasonCode,
		}), nil)
	})
	router.Post("/v1/operator/catalog/listings/{listing_id}/visibility", withRouteLifecycle(catalogVisibilityRecord, options, func(w http.ResponseWriter, r *http.Request) {
		if options.Listener != api.ListenerPublic {
			writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
			return
		}
		if decision := catalog.EvaluateGuard(catalog.GuardedActionOperatorVisibility, options.CatalogGuardSnapshot); !decision.Allowed &&
			options.Environment == api.EnvironmentProduction && options.CatalogVisibilityRouteSecurityResolver == nil {
			catalogVisibilityDisabledHandler(w, r)
			return
		}
		catalogVisibilityRuntimeHandler(w, r)
	}))

	catalogPrimaryImageRecord := routeRecords[routeKey(http.MethodPost, "/v1/operator/catalog/listings/{listing_id}/primary-image")]
	registerRuntimeRouteControls(controlPlan, catalogPrimaryImageRecord,
		runtimeControlEvidence(runtimeControlTenant, "catalog_primary_image_operator_tenant_context"),
		runtimeControlEvidence(runtimeControlObject, "catalog_primary_image_operator_outlet_scope"),
		runtimeControlEvidence(runtimeControlRateLimit, "admin_high_risk_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "http_idempotency_middleware"),
		runtimeControlEvidence(runtimeControlAudit, "catalog_primary_image_audit"),
	)
	catalogPrimaryImageHandler := catalog.NewPrimaryImageHTTPHandler(catalog.PrimaryImageHTTPConfig{
		DataSource:    options.CatalogPrimaryImageDataSource,
		GuardSnapshot: options.CatalogGuardSnapshot,
		ScopeResolver: catalogVisibilityScopeFromRouteSecurity,
		AuditWriter:   options.IdempotencyAuditWriter,
		Now:           options.Now,
	})
	catalogPrimaryImageOptions := options
	if options.CatalogVisibilityRouteSecurityResolver != nil {
		catalogPrimaryImageOptions.RouteSecurityResolver = options.CatalogVisibilityRouteSecurityResolver
	} else if options.Environment == api.EnvironmentProduction {
		catalogPrimaryImageOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
	}
	catalogPrimaryImageRuntimeHandler := withRouteSecurityControls(catalogPrimaryImageRecord, catalogPrimaryImageOptions, routeLimiter, func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
		catalogPrimaryImageHandler.ServeHTTP(w, r)
	})
	catalogPrimaryImageDisabledHandler := withRouteRateLimit(catalogPrimaryImageRecord, catalogPrimaryImageOptions, routeLimiter, func(r *http.Request) string {
		return clientIP(r.RemoteAddr) + ":" + catalogPrimaryImageRecord.Method + ":" + catalogPrimaryImageRecord.Path
	}, func(w http.ResponseWriter, r *http.Request) {
		decision := catalog.EvaluateGuard(catalog.GuardedActionOperatorVisibility, options.CatalogGuardSnapshot)
		writeProblem(w, r, api.NewProblem(string(decision.ProblemCode), requestIDFromResponse(w), nil, map[string]any{
			"guard":       string(decision.GuardName),
			"reason_code": decision.ReasonCode,
		}), nil)
	})
	router.Post("/v1/operator/catalog/listings/{listing_id}/primary-image", withRouteLifecycle(catalogPrimaryImageRecord, options, func(w http.ResponseWriter, r *http.Request) {
		if options.Listener != api.ListenerPublic {
			writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
			return
		}
		if decision := catalog.EvaluateGuard(catalog.GuardedActionOperatorVisibility, options.CatalogGuardSnapshot); !decision.Allowed &&
			options.Environment == api.EnvironmentProduction && options.CatalogVisibilityRouteSecurityResolver == nil {
			catalogPrimaryImageDisabledHandler(w, r)
			return
		}
		catalogPrimaryImageRuntimeHandler(w, r)
	}))

	uploadHandlers := uploads.NewHTTPHandlers(uploads.HTTPHandlerConfig{
		Creator:        options.UploadCreator,
		Finalizer:      options.UploadFinalizer,
		Access:         options.UploadAccess,
		ResolveRequest: uploadRequestContextFromRouteSecurity,
		Observability:  options.UploadObservability,
	})
	uploadRoutes := []struct {
		method  string
		path    string
		handler http.HandlerFunc
	}{
		{method: http.MethodPost, path: "/v1/uploads/stock-sheets", handler: uploadHandlers.CreateStockSheet},
		{method: http.MethodPost, path: "/v1/uploads/fresh-produce-sheets", handler: uploadHandlers.CreateFreshProduceSheet},
		{method: http.MethodPost, path: "/v1/uploads/product-images", handler: uploadHandlers.CreateProductImage},
		{method: http.MethodPost, path: "/v1/uploads/{upload_id}/finalize", handler: uploadHandlers.Finalize},
		{method: http.MethodGet, path: "/v1/uploads/{upload_id}", handler: uploadHandlers.Metadata},
		{method: http.MethodPost, path: "/v1/uploads/{upload_id}/cancel", handler: uploadHandlers.Cancel},
	}
	for _, uploadRoute := range uploadRoutes {
		record := routeRecords[routeKey(uploadRoute.method, uploadRoute.path)]
		idempotencyEvidence := "http_idempotency_middleware"
		if record.IdempotencyStrategy == api.IdempotencyStrategyResourceRefresh {
			idempotencyEvidence = "upload_handler_resource_refresh"
		}
		evidence := []runtimeRouteControlEvidence{
			runtimeControlEvidence(runtimeControlTenant, "upload_authenticated_tenant_or_exact_support_scope"),
			runtimeControlEvidence(runtimeControlObject, record.ObjectPredicate),
			runtimeControlEvidence(runtimeControlRateLimit, "upload_route_rate_limit_policy"),
			runtimeControlEvidence(runtimeControlAudit, "upload_transactional_audit"),
		}
		if runtimeRouteRequiresIdempotency(record) {
			evidence = append(evidence, runtimeControlEvidence(runtimeControlIdempotency, idempotencyEvidence))
		}
		registerRuntimeRouteControls(controlPlan, record, evidence...)
		uploadRouteOptions := options
		if options.UploadRouteSecurityResolver != nil {
			uploadRouteOptions.RouteSecurityResolver = options.UploadRouteSecurityResolver
		} else if options.Environment == api.EnvironmentProduction {
			uploadRouteOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
		}
		runtimeHandler := withRouteSecurityControls(record, uploadRouteOptions, routeLimiter, func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
			uploadRoute.handler(w, r)
		})
		registered := withRouteLifecycle(record, options, func(w http.ResponseWriter, r *http.Request) {
			if options.Listener != api.ListenerPublic {
				writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
				return
			}
			runtimeHandler(w, r)
		})
		switch uploadRoute.method {
		case http.MethodGet:
			router.Get(uploadRoute.path, registered)
		case http.MethodPost:
			router.Post(uploadRoute.path, registered)
		}
	}

	parseRunRecord := routeRecords[routeKey(http.MethodPost, "/v1/imports/parse-runs")]
	registerRuntimeRouteControls(controlPlan, parseRunRecord,
		runtimeControlEvidence(runtimeControlTenant, "parse_run_authenticated_tenant_scope"),
		runtimeControlEvidence(runtimeControlObject, parseRunRecord.ObjectPredicate),
		runtimeControlEvidence(runtimeControlRateLimit, "parse_run_route_rate_limit_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "http_idempotency_middleware"),
		runtimeControlEvidence(runtimeControlAudit, "parse_run_transactional_audit"),
	)
	parseRunHandlers := importparser.NewParseRunHTTPHandlers(importparser.ParseRunHTTPHandlerConfig{
		Starter: options.ParseRunStarter, ResolveRequest: uploadRequestContextFromRouteSecurity,
	})
	parseRunOptions := options
	if options.ParseRunRouteSecurityResolver != nil {
		parseRunOptions.RouteSecurityResolver = options.ParseRunRouteSecurityResolver
	} else if options.Environment == api.EnvironmentProduction {
		parseRunOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
	}
	parseRunRuntimeHandler := withRouteSecurityControls(parseRunRecord, parseRunOptions, routeLimiter, func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
		parseRunHandlers.Create(w, r)
	})
	router.Post("/v1/imports/parse-runs", withRouteLifecycle(parseRunRecord, options, func(w http.ResponseWriter, r *http.Request) {
		if options.Listener != api.ListenerPublic {
			writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
			return
		}
		parseRunRuntimeHandler(w, r)
	}))

	parseRunReadHandlers := importparser.NewParseRunReadHTTPHandlers(importparser.ParseRunReadHTTPHandlerConfig{
		Service: options.ParseRunReader, ResolveRequest: parseRunReadRequestContextFromRouteSecurity,
	})
	for _, readRoute := range []struct {
		path    string
		handler http.HandlerFunc
	}{
		{path: "/v1/imports/parse-runs/{parse_run_id}", handler: parseRunReadHandlers.Summary},
		{path: "/v1/imports/parse-runs/{parse_run_id}/rows", handler: parseRunReadHandlers.Rows},
	} {
		record := routeRecords[routeKey(http.MethodGet, readRoute.path)]
		registerRuntimeRouteControls(controlPlan, record,
			runtimeControlEvidence(runtimeControlTenant, "parse_run_authenticated_tenant_scope"),
			runtimeControlEvidence(runtimeControlObject, record.ObjectPredicate),
			runtimeControlEvidence(runtimeControlRateLimit, "parse_run_route_rate_limit_policy"),
			runtimeControlEvidence(runtimeControlAudit, "parse_run_read_audit"),
		)
		readOptions := options
		if options.ParseRunRouteSecurityResolver != nil {
			readOptions.RouteSecurityResolver = options.ParseRunRouteSecurityResolver
		} else if options.Environment == api.EnvironmentProduction {
			readOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
		}
		runtimeHandler := withRouteSecurityControls(record, readOptions, routeLimiter, func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
			readRoute.handler(w, r)
		})
		router.Get(readRoute.path, withRouteLifecycle(record, options, func(w http.ResponseWriter, r *http.Request) {
			if options.Listener != api.ListenerPublic {
				writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
				return
			}
			runtimeHandler(w, r)
		}))
	}

	parseRunDownstreamHandlers := importparser.NewParseRunReadHTTPHandlers(importparser.ParseRunReadHTTPHandlerConfig{
		Service: options.ParseRunReader, ResolveRequest: parseRunDownstreamRequestContextFromRouteSecurity,
	})
	for _, downstreamRoute := range []struct {
		path     string
		handler  http.HandlerFunc
		resolver RouteSecurityResolver
	}{
		{path: "/v1/internal/imports/parse-runs/{parse_run_id}/sample", handler: parseRunDownstreamHandlers.Sample, resolver: options.ParseRunSampleRouteSecurityResolver},
		{path: "/v1/internal/imports/parse-runs/{parse_run_id}/handoff", handler: parseRunDownstreamHandlers.Handoff, resolver: options.ParseRunHandoffRouteSecurityResolver},
	} {
		record := routeRecords[routeKey(http.MethodGet, downstreamRoute.path)]
		registerRuntimeRouteControls(controlPlan, record,
			runtimeControlEvidence(runtimeControlTenant, "parse_run_service_tenant_scope"),
			runtimeControlEvidence(runtimeControlObject, record.ObjectPredicate),
			runtimeControlEvidence(runtimeControlRateLimit, "parse_run_downstream_rate_limit_policy"),
			runtimeControlEvidence(runtimeControlAudit, record.AuditEvent),
		)
		downstreamOptions := options
		if downstreamRoute.resolver != nil {
			downstreamOptions.RouteSecurityResolver = downstreamRoute.resolver
		} else if options.Environment == api.EnvironmentProduction {
			downstreamOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
		}
		runtimeHandler := withRouteSecurityControls(record, downstreamOptions, routeLimiter, func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
			downstreamRoute.handler(w, r)
		})
		router.Get(downstreamRoute.path, withRouteLifecycle(record, options, func(w http.ResponseWriter, r *http.Request) {
			if options.Listener != api.ListenerInternal {
				writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
				return
			}
			if !internalAPIVersionAllowed(r, options) {
				writeProblem(w, r, api.NewProblem("api.internal_version_unsupported", requestIDFromResponse(w), nil, map[string]any{"required_internal_api_version": apiversioning.InternalAPIVersion}), nil)
				return
			}
			runtimeHandler(w, r)
		}))
	}

	registerOperatorImportRoutes(router, routeRecords, options, routeLimiter, controlPlan, inventoryListener == listenerCombinedCompatibility)

	readinessHandlers := uploads.NewReadinessHTTPHandlers(uploads.ReadinessHTTPHandlerConfig{
		Readiness: options.UploadReadiness, ResolveRequest: uploadRequestContextFromRouteSecurity, Observability: options.UploadObservability,
	})
	readinessRoutes := []struct {
		path     string
		handler  http.HandlerFunc
		resolver RouteSecurityResolver
	}{
		{path: "/v1/internal/uploads/{upload_id}/ready-for-parse", handler: readinessHandlers.ReadyForParse, resolver: options.UploadReadyForParseRouteSecurityResolver},
		{path: "/v1/internal/uploads/{upload_id}/ready-image", handler: readinessHandlers.ReadyImage, resolver: options.UploadReadyImageRouteSecurityResolver},
	}
	for _, readinessRoute := range readinessRoutes {
		record := routeRecords[routeKey(http.MethodGet, readinessRoute.path)]
		registerRuntimeRouteControls(controlPlan, record,
			runtimeControlEvidence(runtimeControlTenant, "upload_readiness_service_tenant_scope"),
			runtimeControlEvidence(runtimeControlObject, record.ObjectPredicate),
			runtimeControlEvidence(runtimeControlRateLimit, "upload_readiness_rate_limit_policy"),
			runtimeControlEvidence(runtimeControlAudit, "upload_readiness_transactional_audit"),
		)
		readinessOptions := options
		if readinessRoute.resolver != nil {
			readinessOptions.RouteSecurityResolver = readinessRoute.resolver
		} else {
			readinessOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
		}
		runtimeHandler := withRouteSecurityControls(record, readinessOptions, routeLimiter, func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
			readinessRoute.handler(w, r)
		})
		router.Get(readinessRoute.path, withRouteLifecycle(record, options, func(w http.ResponseWriter, r *http.Request) {
			if options.Listener != api.ListenerInternal {
				writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
				return
			}
			if !internalAPIVersionAllowed(r, options) {
				writeProblem(w, r, api.NewProblem("api.internal_version_unsupported", requestIDFromResponse(w), nil, map[string]any{"required_internal_api_version": apiversioning.InternalAPIVersion}), nil)
				return
			}
			runtimeHandler(w, r)
		}))
	}

	variantOriginHandlers := uploads.NewVariantOriginHTTPHandlers(options.UploadVariantOrigin)
	variantOriginRoutes := []struct {
		path    string
		handler http.HandlerFunc
	}{
		{path: "/v1/internal/uploads/variant-origin/{variant_ref}", handler: variantOriginHandlers.Origin},
		{path: "/v1/internal/uploads/variant-authorize/{variant_ref}", handler: variantOriginHandlers.Authorize},
	}
	for _, originRoute := range variantOriginRoutes {
		record := routeRecords[routeKey(http.MethodGet, originRoute.path)]
		registerRuntimeRouteControls(controlPlan, record,
			runtimeControlEvidence(runtimeControlTenant, "upload_variant_origin_fixed_service_scope"),
			runtimeControlEvidence(runtimeControlObject, record.ObjectPredicate),
			runtimeControlEvidence(runtimeControlRateLimit, "upload_variant_origin_rate_limit_policy"),
			runtimeControlEvidence(runtimeControlAudit, "upload_variant_origin_transactional_audit"),
		)
		originOptions := options
		if options.UploadVariantOriginRouteSecurityResolver != nil {
			originOptions.RouteSecurityResolver = options.UploadVariantOriginRouteSecurityResolver
		} else {
			originOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
		}
		runtimeHandler := withRouteSecurityControls(record, originOptions, routeLimiter, func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
			originRoute.handler(w, r)
		})
		lifecycleHandler := withRouteLifecycle(record, options, func(w http.ResponseWriter, r *http.Request) {
			if options.Listener != api.ListenerInternal {
				writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
				return
			}
			if !internalAPIVersionAllowed(r, options) {
				writeProblem(w, r, api.NewProblem("api.internal_version_unsupported", requestIDFromResponse(w), nil, map[string]any{"required_internal_api_version": apiversioning.InternalAPIVersion}), nil)
				return
			}
			runtimeHandler(w, r)
		})
		router.Get(originRoute.path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			lifecycleHandler(w, r)
		})
	}

	sourceTruthGuardrailRecord := routeRecords[routeKey(http.MethodPost, "/v1/internal/source-truth/guardrails/check")]
	registerRuntimeRouteControls(controlPlan, sourceTruthGuardrailRecord,
		runtimeControlEvidence(runtimeControlTenant, "worker_source_tenant_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "admin_high_risk_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "http_idempotency_middleware"),
		runtimeControlEvidence(runtimeControlAudit, "source_truth_guardrail_check_audit"),
	)
	sourceTruthGuardrailOptions := options
	if options.SourceTruthGuardrailRouteSecurityResolver != nil {
		sourceTruthGuardrailOptions.RouteSecurityResolver = options.SourceTruthGuardrailRouteSecurityResolver
	} else {
		sourceTruthGuardrailOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
	}
	sourceTruthGuardrailHandler := withRouteSecurityControls(sourceTruthGuardrailRecord, sourceTruthGuardrailOptions, routeLimiter, sourcetruth.NewStoredCheckHTTPHandlerWithActorAndFlags(options.Now, sourceTruthGuardrailScopeValidator, options.SourceTruthGuardrailEventStore, sourceTruthGuardrailActorID, options.SourceTruthFlags))
	router.Post("/v1/internal/source-truth/guardrails/check", withRouteLifecycle(sourceTruthGuardrailRecord, options, func(w http.ResponseWriter, r *http.Request) {
		if options.Listener != api.ListenerInternal {
			writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
			return
		}
		if internalContractRequired(options) && !internalAPIVersionAllowed(r, options) {
			writeProblem(w, r, api.NewProblem("api.internal_version_unsupported", requestIDFromResponse(w), nil, map[string]any{"required_internal_api_version": apiversioning.InternalAPIVersion}), nil)
			return
		}
		sourceTruthGuardrailHandler(w, r)
	}))

	sourceTruthDiagnosticsRecord := routeRecords[routeKey(http.MethodGet, "/v1/support/source-truth/diagnostics/{store_id}/{outlet_id}")]
	registerRuntimeRouteControls(controlPlan, sourceTruthDiagnosticsRecord,
		runtimeControlEvidence(runtimeControlTenant, "support_source_truth_diagnostics_case_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "support_source_truth_diagnostics_read_policy"),
		runtimeControlEvidence(runtimeControlObject, "support_case_access"),
		runtimeControlEvidence(runtimeControlAudit, "source_truth_diagnostics_read_audit"),
	)
	sourceTruthDiagnosticsOptions := options
	if options.SourceTruthDiagnosticsRouteSecurityResolver != nil {
		sourceTruthDiagnosticsOptions.RouteSecurityResolver = options.SourceTruthDiagnosticsRouteSecurityResolver
	} else if options.Environment == api.EnvironmentProduction {
		sourceTruthDiagnosticsOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
	}
	sourceTruthDiagnosticsReader := options.SourceTruthDiagnosticsEventReader
	if sourceTruthDiagnosticsReader == nil {
		if supportReader, ok := options.SourceTruthGuardrailEventStore.(sourcetruth.GuardrailSupportEventReader); ok {
			sourceTruthDiagnosticsReader = supportReader
		}
	}
	sourceTruthDiagnosticsHandler := withRouteSecurityControls(sourceTruthDiagnosticsRecord, sourceTruthDiagnosticsOptions, routeLimiter, sourcetruth.NewDiagnosticsHTTPHandlerWithActor(options.Now, sourceTruthDiagnosticsReader, options.IdempotencyAuditWriter, options.SourceTruthFlags, sourceTruthDiagnosticsActorID))
	router.Get("/v1/support/source-truth/diagnostics/{store_id}/{outlet_id}", withRouteLifecycle(sourceTruthDiagnosticsRecord, options, sourceTruthDiagnosticsHandler))

	versionPolicyRecord := routeRecords[routeKey(http.MethodGet, "/v1/_meta/version-policy")]
	registerRuntimeRouteControls(controlPlan, versionPolicyRecord,
		runtimeControlEvidence(runtimeControlRateLimit, "http_rate_limiter_policy_v1"),
		runtimeControlEvidence(runtimeControlAudit, "runtime_response_audit_event"),
	)
	router.Get("/v1/_meta/version-policy", withRouteLifecycle(versionPolicyRecord, options, func(w http.ResponseWriter, r *http.Request) {
		startedAt := time.Now()
		if !enforceRouteRateLimit(w, r, routeLimiter, metaPolicy, clientIP(r.RemoteAddr), versionPolicyRecord, options.IdempotencyAuditWriter) {
			return
		}
		request, err := apiversioning.ParseVersionPolicyQuery(r.URL.Query())
		if err != nil {
			writeProblem(w, r, api.NewProblem("api.invalid_version_policy_request", requestIDFromResponse(w), nil, map[string]any{"reason_code": "invalid_version_policy_query"}), nil)
			return
		}
		route := routeContext(routeRecords[routeKey(http.MethodGet, "/v1/_meta/version-policy")])
		mobile := request.MobileHeaders()
		killSwitch := killSwitchBlocked(options, r, mobile, route)
		state, err := resolveCompatibilityState(r.Context(), options, mobile, route, killSwitch)
		if err != nil {
			apiversioning.RecordCompatibilityDecisionServiceUp(false)
			writeCompatibilityServiceUnavailable(w, r)
			return
		}
		decision, err := apiversioning.EvaluateCompatibility(apiversioning.CompatibilityInput{
			Mobile:            mobile,
			Policy:            state.Policy,
			Route:             &route,
			RouteMinimums:     state.RouteMinimums,
			Environment:       compatibilityEnvironment(options.Environment),
			Registered:        state.Registered,
			KillSwitchBlocked: killSwitch,
			Now:               options.Now(),
		})
		if err != nil {
			apiversioning.RecordCompatibilityDecisionServiceUp(false)
			writeCompatibilityServiceUnavailable(w, r)
			return
		}
		recordCompatibilityDecisionTrace(r, route, decision)
		apiversioning.RecordCompatibilityDecisionMetric(decision, route)
		apiversioning.RecordVersionPolicyLatency(decision, time.Since(startedAt))
		recordCompatibilityTelemetry(r, options, mobile, route, decision, apiversioning.CompatibilityCohortActiveInstall)
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, api.NewVersionPolicyEnvelope(apiversioning.VersionPolicyResponseFromDecision(request, decision), requestIDFromResponse(w)))
	}))

	routesRecord := routeRecords[routeKey(http.MethodGet, "/v1/_meta/routes")]
	registerRuntimeRouteControls(controlPlan, routesRecord,
		runtimeControlEvidence(runtimeControlRateLimit, "http_rate_limiter_policy_v1"),
		runtimeControlEvidence(runtimeControlAudit, "runtime_response_audit_event"),
	)
	router.Get("/v1/_meta/routes", withRouteLifecycle(routesRecord, options, func(w http.ResponseWriter, r *http.Request) {
		startedAt := time.Now()
		defer func() { apiversioning.RecordRouteInventoryLatency("/v1/_meta/routes", time.Since(startedAt)) }()
		if !enforceRouteRateLimit(w, r, routeLimiter, metaPolicy, clientIP(r.RemoteAddr), routesRecord, options.IdempotencyAuditWriter) {
			return
		}
		inventory, err := publicRouteInventory(info)
		if err != nil {
			writeProblem(w, r, api.NewProblem("system.internal", requestIDFromResponse(w), nil, nil), nil)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=300")
		writeJSON(w, http.StatusOK, api.NewRouteInventoryEnvelope(inventory.Routes, requestIDFromResponse(w), info.Version, options.Now()))
	}))

	apiNamespacesRecord := routeRecords[routeKey(http.MethodGet, "/v1/_meta/api-namespaces")]
	registerRuntimeRouteControls(controlPlan, apiNamespacesRecord,
		runtimeControlEvidence(runtimeControlRateLimit, "http_rate_limiter_policy_v1"),
		runtimeControlEvidence(runtimeControlAudit, "runtime_response_audit_event"),
	)
	router.Get("/v1/_meta/api-namespaces", withRouteLifecycle(apiNamespacesRecord, options, func(w http.ResponseWriter, r *http.Request) {
		startedAt := time.Now()
		defer func() { apiversioning.RecordRouteInventoryLatency("/v1/_meta/api-namespaces", time.Since(startedAt)) }()
		if !enforceRouteRateLimit(w, r, routeLimiter, metaPolicy, clientIP(r.RemoteAddr), apiNamespacesRecord, options.IdempotencyAuditWriter) {
			return
		}
		inventory, err := publicRouteInventory(info)
		if err != nil {
			writeProblem(w, r, api.NewProblem("system.internal", requestIDFromResponse(w), nil, nil), nil)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=300")
		writeJSON(w, http.StatusOK, api.NewNamespaceInventoryEnvelope(inventory.Namespaces, requestIDFromResponse(w), info.Version, options.Now()))
	}))

	webBuildRecord := routeRecords[routeKey(http.MethodGet, "/v1/_meta/web-build")]
	registerRuntimeRouteControls(controlPlan, webBuildRecord,
		runtimeControlEvidence(runtimeControlRateLimit, "http_rate_limiter_policy_v1"),
		runtimeControlEvidence(runtimeControlAudit, "runtime_response_audit_event"),
	)
	router.Get("/v1/_meta/web-build", withRouteLifecycle(webBuildRecord, options, func(w http.ResponseWriter, r *http.Request) {
		if !enforceRouteRateLimit(w, r, routeLimiter, metaPolicy, clientIP(r.RemoteAddr), webBuildRecord, options.IdempotencyAuditWriter) {
			return
		}
		surface := strings.TrimSpace(r.URL.Query().Get("surface"))
		policy, ok := options.WebBuilds[surface]
		if !ok {
			policy = apiversioning.DefaultWebBuildPolicy(surface)
		}
		decision, err := apiversioning.EvaluateWebBuild(policy, r.URL.Query().Get("build_id"), options.Now())
		if err != nil {
			writeProblem(w, r, api.NewProblem("api.invalid_version_policy_request", requestIDFromResponse(w), nil, map[string]any{"reason_code": "invalid_web_build_query"}), nil)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, api.NewWebBuildEnvelope(decision, requestIDFromResponse(w), info.Version, options.Now()))
	}))

	blockedClientRecord := routeRecords[routeKey(http.MethodGet, "/v1/_meta/support/blocked-client")]
	registerRuntimeRouteControls(controlPlan, blockedClientRecord,
		runtimeControlEvidence(runtimeControlRateLimit, "http_rate_limiter_policy_v1"),
		runtimeControlEvidence(runtimeControlAudit, "runtime_response_audit_event"),
	)
	router.Get("/v1/_meta/support/blocked-client", withRouteLifecycle(blockedClientRecord, options, func(w http.ResponseWriter, r *http.Request) {
		if !enforceRouteRateLimit(w, r, routeLimiter, metaPolicy, clientIP(r.RemoteAddr), blockedClientRecord, options.IdempotencyAuditWriter) {
			return
		}
		response, auditSummary, err := apiversioning.BuildBlockedClientSupportResponse(apiversioning.BlockedClientSupportRequest{
			App:         r.URL.Query().Get("app"),
			Platform:    r.URL.Query().Get("platform"),
			Decision:    r.URL.Query().Get("decision"),
			SupportCode: r.URL.Query().Get("support_code"),
			RequestID:   requestIDFromResponse(w),
		})
		if err != nil {
			writeProblem(w, r, api.NewProblem("api.invalid_blocked_client_support_request", requestIDFromResponse(w), nil, map[string]any{"reason_code": "invalid_blocked_client_support_query"}), nil)
			return
		}
		apiversioning.RecordBlockedClientSupportRead(auditSummary)
		w.Header().Set("Cache-Control", "public, max-age=300")
		writeJSON(w, http.StatusOK, api.BlockedClientSupportEnvelope(response))
	}))

	jwksRecord := routeRecords[routeKey(http.MethodGet, "/v1/auth/.well-known/jwks.json")]
	registerRuntimeRouteControls(controlPlan, jwksRecord,
		runtimeControlEvidence(runtimeControlRateLimit, "http_rate_limiter_policy_v1"),
		runtimeControlEvidence(runtimeControlAudit, "runtime_response_audit_event"),
	)
	router.Get("/v1/auth/.well-known/jwks.json", withRouteLifecycle(jwksRecord, options, func(w http.ResponseWriter, r *http.Request) {
		if !enforceRouteRateLimit(w, r, routeLimiter, metaPolicy, clientIP(r.RemoteAddr), jwksRecord, options.IdempotencyAuditWriter) {
			return
		}
		if options.StepUpJWKSProvider == nil {
			writeStepUpJWKSUnavailable(w, r)
			return
		}
		jwks, err := options.StepUpJWKSProvider.StepUpJWKS(r.Context(), options.Now())
		if err != nil {
			writeStepUpJWKSUnavailable(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=300")
		writeJSON(w, http.StatusOK, jwks)
	}))

	ownerSignupHandler := owneronboarding.NewHTTPHandler(
		options.OwnerSignupService,
		options.Now,
	)
	ownerSignupRecord := routeRecords[routeKey(
		http.MethodPost,
		"/v1/owner/signup/start",
	)]
	registerRuntimeRouteControls(controlPlan, ownerSignupRecord,
		runtimeControlEvidence(runtimeControlTenant, "invite_phone_binding"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "durable_signup_attempt"),
		runtimeControlEvidence(runtimeControlAudit, "auth_required_audit"),
	)
	router.Post(
		"/v1/owner/signup/start",
		withRouteLifecycle(
			ownerSignupRecord,
			options,
			withRouteSecurityControls(
				ownerSignupRecord,
				options,
				routeLimiter,
				ownerSignupHandler.Start,
			),
		),
	)
	ownerSignupCompleteRecord := routeRecords[routeKey(
		http.MethodPost,
		"/v1/owner/signup/complete",
	)]
	registerRuntimeRouteControls(controlPlan, ownerSignupCompleteRecord,
		runtimeControlEvidence(runtimeControlTenant, "invite_phone_proof_binding"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "durable_bootstrap_receipt"),
		runtimeControlEvidence(runtimeControlAudit, "auth_and_bootstrap_evidence"),
	)
	router.Post(
		"/v1/owner/signup/complete",
		withRouteLifecycle(
			ownerSignupCompleteRecord,
			options,
			withRouteSecurityControls(
				ownerSignupCompleteRecord,
				options,
				routeLimiter,
				ownerSignupHandler.Complete,
			),
		),
	)
	ownerStoreShellRecord := routeRecords[routeKey(
		http.MethodGet,
		"/v1/owner/store-shell",
	)]
	registerRuntimeRouteControls(controlPlan, ownerStoreShellRecord,
		runtimeControlEvidence(runtimeControlTenant, "authenticated_owner_tenant_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlObject, "owner_tenant_membership_and_capability"),
		runtimeControlEvidence(runtimeControlAudit, "route_authorization_audit"),
	)
	ownerStoreShellHandler := owneronboarding.NewStoreShellHTTPHandler(
		options.OwnerStoreShellReader,
		ownerStoreShellScopeFromRouteSecurity,
		options.IdempotencyAuditWriter,
		options.Now,
	)
	ownerStoreShellOptions := options
	if options.OwnerStoreShellRouteSecurityResolver != nil {
		ownerStoreShellOptions.RouteSecurityResolver = options.OwnerStoreShellRouteSecurityResolver
	} else if options.Environment == api.EnvironmentProduction {
		ownerStoreShellOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
	}
	router.Get(
		"/v1/owner/store-shell",
		withRouteLifecycle(
			ownerStoreShellRecord,
			options,
			withRouteSecurityControls(
				ownerStoreShellRecord,
				ownerStoreShellOptions,
				routeLimiter,
				ownerStoreShellHandler.Read,
			),
		),
	)
	operatorWorkspaceRecord := routeRecords[routeKey(
		http.MethodGet,
		"/v1/operator/workspace",
	)]
	registerRuntimeRouteControls(controlPlan, operatorWorkspaceRecord,
		runtimeControlEvidence(runtimeControlTenant, "authenticated_operator_tenant_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlObject, "operator_tenant_membership_and_capability"),
		runtimeControlEvidence(runtimeControlAudit, "route_authorization_audit"),
	)
	operatorWorkspaceOptions := options
	if options.OwnerStoreShellRouteSecurityResolver != nil {
		operatorWorkspaceOptions.RouteSecurityResolver = options.OwnerStoreShellRouteSecurityResolver
	} else if options.Environment == api.EnvironmentProduction {
		operatorWorkspaceOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
	}
	router.Get(
		"/v1/operator/workspace",
		withRouteLifecycle(
			operatorWorkspaceRecord,
			operatorWorkspaceOptions,
			withRouteSecurityControls(
				operatorWorkspaceRecord,
				operatorWorkspaceOptions,
				routeLimiter,
				ownerStoreShellHandler.ReadOperatorWorkspace,
			),
		),
	)

	otpHandler := authstepup.NewOTPHTTPHandler(
		options.OTPService,
		options.Now,
		options.Environment == api.EnvironmentLocal || options.Environment == api.EnvironmentCI,
	)
	otpSendRecord := routeRecords[routeKey(http.MethodPost, "/v1/auth/otp/send")]
	registerRuntimeRouteControls(controlPlan, otpSendRecord,
		runtimeControlEvidence(runtimeControlTenant, "auth_adapter_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "http_idempotency_middleware"),
		runtimeControlEvidence(runtimeControlAudit, "auth_required_audit"),
	)
	router.Post("/v1/auth/otp/send", withRouteLifecycle(otpSendRecord, options, withRouteSecurityControls(otpSendRecord, options, routeLimiter, otpHandler.Send)))
	otpVerifyRecord := routeRecords[routeKey(http.MethodPost, "/v1/auth/otp/verify")]
	registerRuntimeRouteControls(controlPlan, otpVerifyRecord,
		runtimeControlEvidence(runtimeControlTenant, "auth_adapter_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "http_idempotency_middleware"),
		runtimeControlEvidence(runtimeControlAudit, "auth_required_audit"),
	)
	router.Post("/v1/auth/otp/verify", withRouteLifecycle(otpVerifyRecord, options, withRouteSecurityControls(otpVerifyRecord, options, routeLimiter, otpHandler.Verify)))

	sessionHandler := authstepup.NewSessionHTTPHandler(options.SessionService)
	sessionContextRecord := routeRecords[routeKey(http.MethodPost, "/v1/auth/session/context")]
	registerRuntimeRouteControls(controlPlan, sessionContextRecord,
		runtimeControlEvidence(runtimeControlTenant, "auth_adapter_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "handler_required_key_and_durable_store"),
		runtimeControlEvidence(runtimeControlAudit, "auth_required_audit"),
	)
	router.Post("/v1/auth/session/context", withRouteLifecycle(sessionContextRecord, options, withRouteSecurityControls(sessionContextRecord, options, routeLimiter, sessionHandler.Context)))
	deviceEnrollmentHandler := authstepup.NewDeviceBindingEnrollmentHTTPHandler(options.DeviceBindingEnrollmentService)
	deviceEnrollmentRecord := routeRecords[routeKey(http.MethodPost, "/v1/auth/session/device-bind")]
	registerRuntimeRouteControls(controlPlan, deviceEnrollmentRecord,
		runtimeControlEvidence(runtimeControlTenant, "handler_resolved_kratos_and_server_owned_scope"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "handler_required_key_and_durable_store"),
		runtimeControlEvidence(runtimeControlAudit, "transactional_auth_security_event"),
	)
	router.Post("/v1/auth/session/device-bind", withRouteLifecycle(deviceEnrollmentRecord, options, withRouteSecurityControls(deviceEnrollmentRecord, options, routeLimiter, deviceEnrollmentHandler.Enroll)))
	challengeHandler := authstepup.NewStepUpChallengeHTTPHandler(options.StepUpChallengeService)
	challengeRecord := routeRecords[routeKey(http.MethodPost, "/v1/auth/step-up/challenges")]
	registerRuntimeRouteControls(controlPlan, challengeRecord,
		runtimeControlEvidence(runtimeControlTenant, "auth_adapter_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "handler_required_key_and_durable_store"),
		runtimeControlEvidence(runtimeControlObject, "auth_target_guard"),
		runtimeControlEvidence(runtimeControlAudit, "auth_required_audit"),
	)
	stepUpRouteOptions := options
	if options.StepUpRouteSecurityResolver != nil {
		stepUpRouteOptions.RouteSecurityResolver = options.StepUpRouteSecurityResolver
	} else if options.Environment == api.EnvironmentProduction {
		stepUpRouteOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
	}
	router.Post("/v1/auth/step-up/challenges", withAuthenticatedRouteLifecycleAndSecurity(challengeRecord, stepUpRouteOptions, routeLimiter, challengeHandler.Create))
	totpHandler := authstepup.NewTOTPHTTPHandler(options.TOTPService)
	totpEnrollmentStartRecord := routeRecords[routeKey(http.MethodPost, "/v1/auth/step-up/totp/enrollments")]
	registerRuntimeRouteControls(controlPlan, totpEnrollmentStartRecord,
		runtimeControlEvidence(runtimeControlTenant, "auth_adapter_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "resource_refresh_no_secret_response_storage"),
		runtimeControlEvidence(runtimeControlAudit, "auth_required_audit"),
	)
	router.Post("/v1/auth/step-up/totp/enrollments", withRouteLifecycle(totpEnrollmentStartRecord, stepUpRouteOptions, withRouteSecurityControls(totpEnrollmentStartRecord, stepUpRouteOptions, routeLimiter, totpHandler.StartEnrollment)))
	totpEnrollmentConfirmRecord := routeRecords[routeKey(http.MethodPost, "/v1/auth/step-up/totp/enrollments/{enrollment_id}/confirm")]
	registerRuntimeRouteControls(controlPlan, totpEnrollmentConfirmRecord,
		runtimeControlEvidence(runtimeControlTenant, "auth_adapter_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "resource_refresh_no_secret_response_storage"),
		runtimeControlEvidence(runtimeControlAudit, "auth_required_audit"),
	)
	router.Post("/v1/auth/step-up/totp/enrollments/{enrollment_id}/confirm", withRouteLifecycle(totpEnrollmentConfirmRecord, stepUpRouteOptions, withRouteSecurityControls(totpEnrollmentConfirmRecord, stepUpRouteOptions, routeLimiter, totpHandler.ConfirmEnrollment)))
	totpEvidenceRecord := routeRecords[routeKey(http.MethodPost, "/v1/auth/step-up/challenges/{challenge_id}/totp-evidence")]
	registerRuntimeRouteControls(controlPlan, totpEvidenceRecord,
		runtimeControlEvidence(runtimeControlTenant, "auth_adapter_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "resource_refresh_no_session_response_storage"),
		runtimeControlEvidence(runtimeControlObject, "auth_step_up_challenge_binding"),
		runtimeControlEvidence(runtimeControlAudit, "auth_required_audit"),
	)
	router.Post("/v1/auth/step-up/challenges/{challenge_id}/totp-evidence", withRouteLifecycle(totpEvidenceRecord, stepUpRouteOptions, withRouteSecurityControls(totpEvidenceRecord, stepUpRouteOptions, routeLimiter, totpHandler.CreateEvidence)))
	challengeVerifyRecord := routeRecords[routeKey(http.MethodPost, "/v1/auth/step-up/challenges/{challenge_id}/verify")]
	registerRuntimeRouteControls(controlPlan, challengeVerifyRecord,
		runtimeControlEvidence(runtimeControlTenant, "auth_adapter_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "handler_required_key_and_durable_store"),
		runtimeControlEvidence(runtimeControlObject, "auth_target_guard"),
		runtimeControlEvidence(runtimeControlAudit, "auth_required_audit"),
	)
	router.Post("/v1/auth/step-up/challenges/{challenge_id}/verify", withAuthenticatedRouteLifecycleAndSecurity(challengeVerifyRecord, stepUpRouteOptions, routeLimiter, challengeHandler.Verify))
	logoutRecord := routeRecords[routeKey(http.MethodPost, "/v1/auth/logout")]
	registerRuntimeRouteControls(controlPlan, logoutRecord,
		runtimeControlEvidence(runtimeControlTenant, "auth_adapter_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "handler_required_key_and_durable_store"),
		runtimeControlEvidence(runtimeControlAudit, "auth_required_audit"),
	)
	router.Post("/v1/auth/logout", withRouteLifecycle(logoutRecord, options, withRouteSecurityControls(logoutRecord, options, routeLimiter, sessionHandler.Logout)))
	logoutAllRecord := routeRecords[routeKey(http.MethodPost, "/v1/auth/logout-all")]
	registerRuntimeRouteControls(controlPlan, logoutAllRecord,
		runtimeControlEvidence(runtimeControlTenant, "auth_adapter_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "handler_required_key_and_durable_store"),
		runtimeControlEvidence(runtimeControlAudit, "auth_required_audit"),
	)
	router.Post("/v1/auth/logout-all", withRouteLifecycle(logoutAllRecord, options, withRouteSecurityControls(logoutAllRecord, options, routeLimiter, sessionHandler.LogoutAll)))
	sessionListRecord := routeRecords[routeKey(http.MethodGet, "/v1/auth/sessions")]
	registerRuntimeRouteControls(controlPlan, sessionListRecord,
		runtimeControlEvidence(runtimeControlTenant, "auth_adapter_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlObject, "auth_target_guard"),
		runtimeControlEvidence(runtimeControlAudit, "auth_required_audit"),
	)
	router.Get("/v1/auth/sessions", withRouteLifecycle(sessionListRecord, options, withRouteSecurityControls(sessionListRecord, options, routeLimiter, sessionHandler.ListSessions)))
	sessionRevokeRecord := routeRecords[routeKey(http.MethodDelete, "/v1/auth/sessions/{session_id}")]
	registerRuntimeRouteControls(controlPlan, sessionRevokeRecord,
		runtimeControlEvidence(runtimeControlTenant, "auth_adapter_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "handler_required_key_and_durable_store"),
		runtimeControlEvidence(runtimeControlObject, "auth_target_guard"),
		runtimeControlEvidence(runtimeControlAudit, "auth_required_audit"),
	)
	router.Delete("/v1/auth/sessions/{session_id}", withRouteLifecycle(sessionRevokeRecord, options, withRouteSecurityControls(sessionRevokeRecord, options, routeLimiter, sessionHandler.RevokeSession)))
	supportRecoveryHandler := authstepup.NewSupportRecoveryHTTPHandler(options.SupportRecoveryService)
	supportRecoveryRecord := routeRecords[routeKey(http.MethodPost, "/v1/admin/auth-support-recovery/{case_id}/risk-unlock")]
	registerRuntimeRouteControls(controlPlan, supportRecoveryRecord,
		runtimeControlEvidence(runtimeControlTenant, "support_recovery_platform_case_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "handler_required_key_and_durable_store"),
		runtimeControlEvidence(runtimeControlObject, "support_recovery_case_target_guard"),
		runtimeControlEvidence(runtimeControlAudit, "auth_required_audit"),
	)
	router.Post("/v1/admin/auth-support-recovery/{case_id}/risk-unlock", withRouteLifecycle(supportRecoveryRecord, options, withRouteSecurityControls(supportRecoveryRecord, options, routeLimiter, supportRecoveryHandler.RiskUnlock)))

	registerAdminRoutes(router, routeRecords, options, routeLimiter, controlPlan)

	mustValidateRuntimeRouteControlPlan(routeRecordList, controlPlan)
	return router
}

// validateOperatorImportRuntimeComposition keeps the enablement boundary
// explicit. Product packages own their object graphs; the HTTP layer only
// accepts already-constructed handlers. A production process may keep the
// route records present while the feature is disabled, but enabling the
// surface without every typed seam is a startup failure rather than a live
// route that silently degrades to a 503.
func validateOperatorImportRuntimeComposition(options Options) {
	if !options.OperatorImportRuntimeEnabled {
		return
	}
	missing := make([]string, 0, 5)
	if options.MappingHandlers == nil {
		missing = append(missing, "mapping")
	}
	if options.MappingRouteSecurityResolver == nil {
		missing = append(missing, "mapping_public_security")
	}
	if options.MappingInternalRouteSecurityResolver == nil {
		missing = append(missing, "mapping_internal_security")
	}
	if options.CatalogImportRouteSecurityResolver == nil {
		missing = append(missing, "catalog_import_security")
	}
	if options.CommercialConfigurationRouteSecurityResolver == nil {
		missing = append(missing, "commercial_configuration_security")
	}
	if options.PublishedConfirmationRouteSecurityResolver == nil {
		missing = append(missing, "published_confirmation_security")
	}
	if options.CatalogImportHandlers == nil {
		missing = append(missing, "catalog_import")
	}
	if options.CommercialConfigurationHandlers == nil {
		missing = append(missing, "commercial_configuration")
	}
	if options.PublishedConfirmationHandler == nil {
		missing = append(missing, "published_confirmation")
	}
	if dependencyError := strings.TrimSpace(options.OperatorImportRuntimeDependencyError); dependencyError != "" {
		missing = append(missing, dependencyError)
	}
	if len(missing) > 0 {
		panic(fmt.Sprintf("operator import runtime enabled with missing typed dependencies: %s", strings.Join(missing, ", ")))
	}
}

func operatorImportRouteControlEvidence(record api.RouteRecord) []runtimeRouteControlEvidence {
	evidence := []runtimeRouteControlEvidence{
		runtimeControlEvidence(runtimeControlTenant, record.TenantSource),
		runtimeControlEvidence(runtimeControlRateLimit, record.RateLimitPolicyKey),
		runtimeControlEvidence(runtimeControlAudit, record.AuditEvent),
	}
	if runtimeRouteRequiresObjectAuthorization(record) {
		evidence = append(evidence, runtimeControlEvidence(runtimeControlObject, record.ObjectPredicate))
	}
	if runtimeRouteRequiresIdempotency(record) {
		evidence = append(evidence, runtimeControlEvidence(runtimeControlIdempotency, "handler_required_key_and_durable_store"))
	}
	return evidence
}

func operatorImportRouteOptions(options Options, resolver RouteSecurityResolver, internal bool) Options {
	routeOptions := options
	if resolver != nil {
		routeOptions.RouteSecurityResolver = resolver
	} else if options.Environment == api.EnvironmentProduction {
		routeOptions.RouteSecurityResolver = sourceTruthGuardrailMissingRouteSecurityResolver
	} else {
		routeOptions.RouteSecurityResolver = operatorImportLocalRouteSecurityResolver
	}
	return routeOptions
}

func operatorImportLocalRouteSecurityResolver(r *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
	security := defaultLocalRouteSecurityContext(r, record)
	security.Object.StoreID = valueOrUnknown(strings.TrimSpace(r.Header.Get(catalog.StoreIDHeader)), "00000000-0000-4000-8000-000000000039")
	security.Object.OutletID = valueOrUnknown(strings.TrimSpace(r.Header.Get(catalog.OutletIDHeader)), "00000000-0000-4000-8000-000000000049")
	if record.Internal {
		security.Actor.Type = string(authstepup.ActorTypeService)
	}
	security.AuthContext = routeAuthContextForProduct(security)
	security.ActorTenantIDs = []string{security.Actor.TenantID}
	return security, nil
}

func dependencyUnreadyRouteHandler(w http.ResponseWriter, r *http.Request) {
	writeProblem(w, r, api.NewProblem("system.dependency_unready", requestIDFromResponse(w), nil, nil), nil)
}

func registerOperatorImportRoutes(router chi.Router, routeRecords map[string]api.RouteRecord, options Options, limiter *ratelimit.Limiter, controlPlan runtimeRouteControlPlan, combinedListener bool) {
	mappingRoutes := []struct {
		method string
		path   string
	}{
		{method: http.MethodPost, path: "/v1/mapping/runs"},
		{method: http.MethodGet, path: "/v1/mapping/runs/{mapping_run_id}"},
		{method: http.MethodGet, path: "/v1/mapping/runs/{mapping_run_id}/suggestions"},
		{method: http.MethodPost, path: "/v1/mapping/suggestions/{suggestion_id}/decision"},
		{method: http.MethodPost, path: "/v1/mapping/runs/{mapping_run_id}/profiles"},
		{method: http.MethodPost, path: "/v1/mapping/profiles/{mapping_profile_id}/activate"},
		{method: http.MethodPost, path: "/v1/mapping/profiles/{mapping_profile_id}/revoke"},
		{method: http.MethodGet, path: "/v1/mapping/profiles/{mapping_profile_id}"},
	}
	for _, route := range mappingRoutes {
		record := routeRecords[routeKey(route.method, route.path)]
		registerOperatorImportRoute(router, record, options, options.MappingRouteSecurityResolver, limiter, controlPlan, false, combinedListener, func() http.HandlerFunc {
			if options.MappingHandlers != nil {
				if handler := options.MappingHandlers.Handler(record.OperationID); handler != nil {
					return handler
				}
			}
			return dependencyUnreadyRouteHandler
		}())
	}

	for _, route := range []struct {
		method string
		path   string
	}{
		{method: http.MethodGet, path: "/v1/internal/mapping/runs/{mapping_run_id}"},
		{method: http.MethodGet, path: "/v1/internal/mapping/profiles/{mapping_profile_id}"},
	} {
		record := routeRecords[routeKey(route.method, route.path)]
		registerOperatorImportRoute(router, record, options, options.MappingInternalRouteSecurityResolver, limiter, controlPlan, true, combinedListener, func() http.HandlerFunc {
			if options.MappingHandlers != nil {
				if handler := options.MappingHandlers.Handler(record.OperationID); handler != nil {
					return handler
				}
			}
			return dependencyUnreadyRouteHandler
		}())
	}

	catalogImportRoutes := []struct {
		method string
		path   string
	}{
		{method: http.MethodPost, path: "/v1/catalog-import/runs"},
		{method: http.MethodGet, path: "/v1/catalog-import/runs/{import_run_id}"},
		{method: http.MethodPost, path: "/v1/catalog-import/runs/{import_run_id}/validate"},
		{method: http.MethodGet, path: "/v1/catalog-import/runs/{import_run_id}/preview"},
		{method: http.MethodPost, path: "/v1/catalog-import/rows/{decision_id}"},
		{method: http.MethodPost, path: "/v1/catalog-import/rows/{decision_id}/identity-binding"},
		{method: http.MethodPost, path: "/v1/catalog-import/runs/{import_run_id}/approve"},
		{method: http.MethodPost, path: "/v1/catalog-import/runs/{import_run_id}/apply"},
		{method: http.MethodPost, path: "/v1/catalog-import/runs/{import_run_id}/repair"},
		{method: http.MethodGet, path: "/v1/catalog-import/runs/{import_run_id}/rows/{staged_row_id}/action-coordinate"},
		{method: http.MethodPost, path: "/v1/catalog-import/runs/{import_run_id}/review-batches"},
	}
	for _, route := range catalogImportRoutes {
		record := routeRecords[routeKey(route.method, route.path)]
		registerOperatorImportRoute(router, record, options, options.CatalogImportRouteSecurityResolver, limiter, controlPlan, false, combinedListener, func() http.HandlerFunc {
			if options.CatalogImportHandlers != nil {
				switch record.OperationID {
				case "createCatalogImportRun":
					return options.CatalogImportHandlers.CreateRun
				case "getCatalogImportRun":
					return options.CatalogImportHandlers.ReadRun
				case "validateCatalogImportRun":
					return options.CatalogImportHandlers.ValidateRun
				case "getCatalogImportPreview":
					return options.CatalogImportHandlers.PreviewRun
				case "recordCatalogImportDecision":
					return options.CatalogImportHandlers.Decide
				case "bindCatalogImportRowIdentity":
					return options.CatalogImportHandlers.BindIdentity
				case "approveCatalogImportRun":
					return options.CatalogImportHandlers.Approve
				case "applyCatalogImportRun":
					return options.CatalogImportHandlers.Apply
				case "repairCatalogImportRun":
					return options.CatalogImportHandlers.Repair
				case "getCatalogImportRowActionCoordinate":
					return options.CatalogImportHandlers.ReadRowActionCoordinate
				case "recordCatalogImportReviewBatch":
					return options.CatalogImportHandlers.ReviewBatch
				}
			}
			return dependencyUnreadyRouteHandler
		}())
	}

	commercialRoutes := []struct {
		method string
		path   string
	}{
		{method: http.MethodGet, path: "/v1/operator/commercial-configuration"},
		{method: http.MethodPost, path: "/v1/operator/commercial-configuration/activations"},
	}
	for _, route := range commercialRoutes {
		record := routeRecords[routeKey(route.method, route.path)]
		registerOperatorImportRoute(router, record, options, options.CommercialConfigurationRouteSecurityResolver, limiter, controlPlan, false, combinedListener, func() http.HandlerFunc {
			if options.CommercialConfigurationHandlers != nil {
				switch record.OperationID {
				case "getCurrentCommercialConfiguration":
					return options.CommercialConfigurationHandlers.ReadCurrent
				case "activateCommercialConfiguration":
					return options.CommercialConfigurationHandlers.Activate
				}
			}
			return dependencyUnreadyRouteHandler
		}())
	}

	confirmationRecord := routeRecords[routeKey(http.MethodGet, "/v1/operator/imports/{import_run_id}/published-confirmation")]
	confirmationHandler := dependencyUnreadyRouteHandler
	if options.PublishedConfirmationHandler != nil {
		confirmationHandler = func(w http.ResponseWriter, r *http.Request) {
			options.PublishedConfirmationHandler.ServeHTTP(w, r)
		}
	}
	registerOperatorImportRoute(router, confirmationRecord, options, options.PublishedConfirmationRouteSecurityResolver, limiter, controlPlan, false, combinedListener, confirmationHandler)
}

func registerOrderRootRoutes(
	router chi.Router,
	routeRecords map[string]api.RouteRecord,
	options Options,
	limiter *ratelimit.Limiter,
	controlPlan runtimeRouteControlPlan,
) {
	handler := orderroot.NewHTTPHandler(orderroot.HTTPConfig{
		Admission:               options.OrderAdmissionService,
		ScopeResolver:           orderAdmissionScopeFromRouteSecurity,
		Cart:                    options.CustomerCartService,
		CartScopeResolver:       cartScopeFromRouteSecurity,
		Checkout:                options.CustomerCheckoutService,
		CheckoutScopeResolver:   checkoutScopeFromRouteSecurity,
		Fulfilment:              options.FulfilmentService,
		FulfilmentScopeResolver: fulfilmentScopeFromRouteSecurity,
		OrderRead:               options.OrderReadService,
		OrderReadScopeResolver:  orderReadScopeFromRouteSecurity,
		Now:                     options.Now,
	})
	for _, route := range []struct {
		method   string
		path     string
		resolver RouteSecurityResolver
	}{
		{method: http.MethodGet, path: "/v1/customer/cart", resolver: options.CustomerCartRouteSecurityResolver},
		{method: http.MethodPut, path: "/v1/customer/cart", resolver: options.CustomerCartRouteSecurityResolver},
		{method: http.MethodGet, path: "/v1/customer/fulfilment-windows", resolver: options.CustomerCheckoutRouteSecurityResolver},
		{method: http.MethodPost, path: "/v1/customer/checkout/preview", resolver: options.CustomerCheckoutRouteSecurityResolver},
		{method: http.MethodPost, path: "/v1/customer/orders", resolver: options.OrderAdmissionRouteSecurityResolver},
		{method: http.MethodGet, path: "/v1/customer/orders", resolver: options.OrderReadRouteSecurityResolver},
		{method: http.MethodGet, path: "/v1/operator/orders", resolver: options.OrderReadRouteSecurityResolver},
		{method: http.MethodGet, path: "/v1/picker/tasks", resolver: options.OrderReadRouteSecurityResolver},
		{method: http.MethodGet, path: "/v1/rider/delivery-tasks", resolver: options.OrderReadRouteSecurityResolver},
		{method: http.MethodPost, path: "/v1/picker/orders/{order_id}/actions", resolver: options.FulfilmentRouteSecurityResolver},
		{method: http.MethodPost, path: "/v1/rider/orders/{order_id}/actions", resolver: options.FulfilmentRouteSecurityResolver},
	} {
		record := routeRecords[routeKey(route.method, route.path)]
		if strings.TrimSpace(record.Path) == "" {
			panic("customer commerce runtime route record missing")
		}
		evidence := []runtimeRouteControlEvidence{
			runtimeControlEvidence(runtimeControlTenant, record.TenantSource),
			runtimeControlEvidence(runtimeControlRateLimit, record.RateLimitPolicyKey),
			runtimeControlEvidence(runtimeControlAudit, record.AuditEvent),
		}
		if runtimeRouteRequiresIdempotency(record) {
			evidence = append(evidence, runtimeControlEvidence(runtimeControlIdempotency, "orderroot_product_transaction"))
		}
		if runtimeRouteRequiresObjectAuthorization(record) {
			evidence = append(evidence, runtimeControlEvidence(runtimeControlObject, record.ObjectPredicate))
		}
		registerRuntimeRouteControls(controlPlan, record, evidence...)
		routeOptions := options
		if route.resolver != nil {
			routeOptions.RouteSecurityResolver = route.resolver
		}
		secured := withProductTransactionalRouteSecurityControls(record, routeOptions, limiter, func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
			handler.ServeHTTP(w, r)
		})
		registered := withRouteLifecycle(record, options, secured)
		switch record.Method {
		case http.MethodGet:
			router.Get(record.Path, registered)
		case http.MethodPut:
			router.Put(record.Path, registered)
		case http.MethodPost:
			router.Post(record.Path, registered)
		default:
			panic("customer commerce route method unsupported")
		}
	}
}

func registerFulfilmentWindowRoutes(
	router chi.Router,
	routeRecords map[string]api.RouteRecord,
	options Options,
	limiter *ratelimit.Limiter,
	controlPlan runtimeRouteControlPlan,
) {
	handlers := fulfilmentwindows.NewHTTPHandlers(
		options.FulfilmentWindowService,
		fulfilmentWindowRequestFromRouteSecurity,
		func(w http.ResponseWriter, r *http.Request, code string, fields []fulfilmentwindows.ProblemField, meta map[string]any) {
			if code == "request.validation_failed" {
				if len(fields) > 0 {
					meta = api.SafeLegacyValidationMeta(fields[0].Name, fields[0].Reason)
				} else {
					meta = api.SafeValidationMetaFromMap(meta)
				}
			}
			writeProblem(w, r, api.NewProblem(code, requestIDFromResponse(w), nil, meta), nil)
		},
	)
	for _, route := range []struct {
		method  string
		path    string
		handler http.HandlerFunc
	}{
		{
			method: http.MethodGet, path: "/v1/operator/fulfilment-window-templates",
			handler: handlers.ListOperatorFulfilmentWindowTemplates,
		},
		{
			method: http.MethodPost, path: "/v1/operator/fulfilment-window-templates",
			handler: handlers.CreateOperatorFulfilmentWindowTemplate,
		},
	} {
		record := routeRecords[routeKey(route.method, route.path)]
		if strings.TrimSpace(record.Path) == "" {
			panic("fulfilment window runtime route record missing")
		}
		evidence := []runtimeRouteControlEvidence{
			runtimeControlEvidence(runtimeControlTenant, record.TenantSource),
			runtimeControlEvidence(runtimeControlRateLimit, record.RateLimitPolicyKey),
			runtimeControlEvidence(runtimeControlAudit, record.AuditEvent),
		}
		if runtimeRouteRequiresIdempotency(record) {
			evidence = append(evidence, runtimeControlEvidence(runtimeControlIdempotency, "fulfilment_window_product_transaction"))
		}
		if runtimeRouteRequiresObjectAuthorization(record) {
			evidence = append(evidence, runtimeControlEvidence(runtimeControlObject, record.ObjectPredicate))
		}
		registerRuntimeRouteControls(controlPlan, record, evidence...)
		routeOptions := options
		routeOptions.RouteSecurityResolver = options.OperatorFulfilmentWindowRouteSecurityResolver
		secured := withProductTransactionalRouteSecurityControls(record, routeOptions, limiter, func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
			route.handler(w, r)
		})
		registered := withRouteLifecycle(record, options, secured)
		if route.method == http.MethodGet {
			router.Get(record.Path, registered)
		} else {
			router.Post(record.Path, registered)
		}
	}
}

func registerCustomerAddressRoutes(
	router chi.Router,
	routeRecords map[string]api.RouteRecord,
	options Options,
	limiter *ratelimit.Limiter,
	controlPlan runtimeRouteControlPlan,
) {
	handler := serviceability.NewHTTPHandler(
		options.CustomerAddressService,
		serviceabilityScopeFromRouteSecurity,
		options.Now,
	)
	routeOptions := options
	if options.CustomerAddressRouteSecurityResolver != nil {
		routeOptions.RouteSecurityResolver = options.CustomerAddressRouteSecurityResolver
	}
	const selectedPath = "/v1/customer/addresses/selected"
	selectedRecord := routeRecords[routeKey(http.MethodGet, selectedPath)]
	if strings.TrimSpace(selectedRecord.Path) == "" {
		panic("selected customer address runtime route record missing")
	}
	registerRuntimeRouteControls(controlPlan, selectedRecord,
		runtimeControlEvidence(runtimeControlTenant, selectedRecord.TenantSource),
		runtimeControlEvidence(runtimeControlRateLimit, selectedRecord.RateLimitPolicyKey),
		runtimeControlEvidence(runtimeControlAudit, selectedRecord.AuditEvent),
	)
	selectedSecured := withRouteSecurityControls(
		selectedRecord,
		routeOptions,
		limiter,
		func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
			handler.ServeHTTP(w, r)
		},
	)
	router.Get(selectedPath, withRouteLifecycle(selectedRecord, options, selectedSecured))

	const path = "/v1/customer/addresses/confirm"
	record := routeRecords[routeKey(http.MethodPost, path)]
	if strings.TrimSpace(record.Path) == "" {
		panic("customer address runtime route record missing")
	}
	registerRuntimeRouteControls(controlPlan, record,
		runtimeControlEvidence(runtimeControlTenant, record.TenantSource),
		runtimeControlEvidence(runtimeControlRateLimit, record.RateLimitPolicyKey),
		runtimeControlEvidence(runtimeControlAudit, record.AuditEvent),
		runtimeControlEvidence(runtimeControlIdempotency, "serviceability_product_transaction"),
	)
	secured := withProductTransactionalRouteSecurityControls(record, routeOptions, limiter, func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
		handler.ServeHTTP(w, r)
	})
	router.Post(path, withRouteLifecycle(record, options, secured))

	locationHandler := serviceability.NewLocationHTTPHandler(
		options.CustomerLocationProvider,
		serviceabilityScopeFromRouteSecurity,
		options.Now,
	)
	for _, locationPath := range []string{
		"/v1/customer/locations/autocomplete",
		"/v1/customer/locations/place-details",
		"/v1/customer/locations/reverse-geocode",
	} {
		locationRecord := routeRecords[routeKey(http.MethodPost, locationPath)]
		if strings.TrimSpace(locationRecord.Path) == "" {
			panic("customer location runtime route record missing")
		}
		registerRuntimeRouteControls(controlPlan, locationRecord,
			runtimeControlEvidence(runtimeControlTenant, locationRecord.TenantSource),
			runtimeControlEvidence(runtimeControlRateLimit, locationRecord.RateLimitPolicyKey),
			runtimeControlEvidence(runtimeControlAudit, locationRecord.AuditEvent),
			runtimeControlEvidence(runtimeControlIdempotency, "request_key_required_no_provider_response_persistence"),
		)
		locationOptions := options
		if options.CustomerAddressRouteSecurityResolver != nil {
			locationOptions.RouteSecurityResolver = options.CustomerAddressRouteSecurityResolver
		}
		locationSecured := withRouteSecurityControls(
			locationRecord,
			locationOptions,
			limiter,
			func(w http.ResponseWriter, r *http.Request) {
				r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
				locationHandler.ServeHTTP(w, r)
			},
		)
		router.Post(
			locationPath,
			withRouteLifecycle(locationRecord, options, locationSecured),
		)
	}

	const storeSettingsPath = "/v1/operator/store-settings"
	storeSettingsHandler := serviceability.NewStoreSettingsHTTPHandler(
		options.OperatorStoreSettingsService,
		serviceabilityScopeFromRouteSecurity,
		options.Now,
	)
	storeSettingsOptions := options
	if options.OperatorStoreSettingsSecurityResolver != nil {
		storeSettingsOptions.RouteSecurityResolver = options.OperatorStoreSettingsSecurityResolver
	}
	storeSettingsReadRecord := routeRecords[routeKey(http.MethodGet, storeSettingsPath)]
	if strings.TrimSpace(storeSettingsReadRecord.Path) == "" {
		panic("operator store settings read runtime route record missing")
	}
	registerRuntimeRouteControls(controlPlan, storeSettingsReadRecord,
		runtimeControlEvidence(runtimeControlTenant, storeSettingsReadRecord.TenantSource),
		runtimeControlEvidence(runtimeControlRateLimit, storeSettingsReadRecord.RateLimitPolicyKey),
		runtimeControlEvidence(runtimeControlObject, storeSettingsReadRecord.ObjectPredicate),
		runtimeControlEvidence(runtimeControlAudit, storeSettingsReadRecord.AuditEvent),
	)
	storeSettingsReadSecured := withRouteSecurityControls(
		storeSettingsReadRecord,
		storeSettingsOptions,
		limiter,
		func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
			storeSettingsHandler.ServeHTTP(w, r)
		},
	)
	router.Get(
		storeSettingsPath,
		withRouteLifecycle(storeSettingsReadRecord, options, storeSettingsReadSecured),
	)

	storeSettingsUpdateRecord := routeRecords[routeKey(http.MethodPut, storeSettingsPath)]
	if strings.TrimSpace(storeSettingsUpdateRecord.Path) == "" {
		panic("operator store settings update runtime route record missing")
	}
	registerRuntimeRouteControls(controlPlan, storeSettingsUpdateRecord,
		runtimeControlEvidence(runtimeControlTenant, storeSettingsUpdateRecord.TenantSource),
		runtimeControlEvidence(runtimeControlRateLimit, storeSettingsUpdateRecord.RateLimitPolicyKey),
		runtimeControlEvidence(runtimeControlObject, storeSettingsUpdateRecord.ObjectPredicate),
		runtimeControlEvidence(runtimeControlAudit, storeSettingsUpdateRecord.AuditEvent),
		runtimeControlEvidence(runtimeControlIdempotency, "store_settings_product_transaction"),
	)
	storeSettingsUpdateSecured := withProductTransactionalRouteSecurityControls(
		storeSettingsUpdateRecord,
		storeSettingsOptions,
		limiter,
		func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
			storeSettingsHandler.ServeHTTP(w, r)
		},
	)
	router.Put(
		storeSettingsPath,
		withRouteLifecycle(storeSettingsUpdateRecord, options, storeSettingsUpdateSecured),
	)

	const policyPath = "/v1/operator/serviceability/policy"
	policyHandler := serviceability.NewPolicyHTTPHandler(
		options.OperatorServiceabilityPolicyService,
		serviceabilityScopeFromRouteSecurity,
		options.Now,
	)
	policyOptions := options
	if options.OperatorServiceabilityPolicySecurityResolver != nil {
		policyOptions.RouteSecurityResolver = options.OperatorServiceabilityPolicySecurityResolver
	}
	policyReadRecord := routeRecords[routeKey(http.MethodGet, policyPath)]
	if strings.TrimSpace(policyReadRecord.Path) == "" {
		panic("operator serviceability policy read runtime route record missing")
	}
	registerRuntimeRouteControls(controlPlan, policyReadRecord,
		runtimeControlEvidence(runtimeControlTenant, policyReadRecord.TenantSource),
		runtimeControlEvidence(runtimeControlRateLimit, policyReadRecord.RateLimitPolicyKey),
		runtimeControlEvidence(runtimeControlObject, policyReadRecord.ObjectPredicate),
		runtimeControlEvidence(runtimeControlAudit, policyReadRecord.AuditEvent),
	)
	policyReadSecured := withRouteSecurityControls(
		policyReadRecord,
		policyOptions,
		limiter,
		func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
			policyHandler.ServeHTTP(w, r)
		},
	)
	router.Get(policyPath, withRouteLifecycle(policyReadRecord, options, policyReadSecured))

	policyRecord := routeRecords[routeKey(http.MethodPut, policyPath)]
	if strings.TrimSpace(policyRecord.Path) == "" {
		panic("operator serviceability policy runtime route record missing")
	}
	registerRuntimeRouteControls(controlPlan, policyRecord,
		runtimeControlEvidence(runtimeControlTenant, policyRecord.TenantSource),
		runtimeControlEvidence(runtimeControlRateLimit, policyRecord.RateLimitPolicyKey),
		runtimeControlEvidence(runtimeControlAudit, policyRecord.AuditEvent),
		runtimeControlEvidence(runtimeControlIdempotency, "serviceability_product_transaction"),
	)
	policySecured := withProductTransactionalRouteSecurityControls(
		policyRecord,
		policyOptions,
		limiter,
		func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
			policyHandler.ServeHTTP(w, r)
		},
	)
	router.Put(policyPath, withRouteLifecycle(policyRecord, options, policySecured))
}

// Product-transactional mutations own idempotency inside the same database
// transaction as their business facts. The HTTP layer still enforces tenant,
// capability, object and rate controls, but must not add a second replay store.
func withProductTransactionalRouteSecurityControls(
	record api.RouteRecord,
	options Options,
	limiter *ratelimit.Limiter,
	next http.HandlerFunc,
) http.HandlerFunc {
	handler := next
	if runtimeRouteRequiresObjectAuthorization(record) {
		handler = withRouteObjectAuthorization(record, options, handler)
	}
	if runtimeRouteRequiresRateLimit(record) {
		handler = withRouteRateLimit(record, options, limiter, func(r *http.Request) string {
			policy, ok := routeRateLimitPolicy(record, options)
			if !ok {
				return clientIP(r.RemoteAddr) + ":" + record.Method + ":" + record.Path
			}
			return routeRateLimitBucketKey(policy, record, r)
		}, handler)
	}
	if runtimeRouteRequiresAuthorization(record) {
		handler = withRouteTenantAuthorization(record, options, handler)
	}
	return handler
}

func orderAdmissionScopeFromRouteSecurity(r *http.Request, capability string) (orderroot.AdmissionAuthorization, error) {
	security, ok := storefrontRouteSecurityContext(r)
	if !ok {
		return orderroot.AdmissionAuthorization{}, errors.New("tenant.required")
	}
	tenantID := firstRouteAuditValue(
		security.TenantInput.AuthenticatedTenantID,
		security.Actor.TenantID,
		security.Object.TenantID,
	)
	actorID := strings.TrimSpace(security.Actor.ID)
	actorType := strings.TrimSpace(security.Actor.Type)
	if tenantID == "" || actorID == "" || actorType == "" || !security.Actor.HasCapability(capability) {
		return orderroot.AdmissionAuthorization{}, errors.New("auth.capability_denied")
	}
	return orderroot.AdmissionAuthorization{
		TenantID:   tenantID,
		ActorID:    actorID,
		ActorType:  actorType,
		Capability: capability,
	}, nil
}

func cartScopeFromRouteSecurity(r *http.Request, capability string) (orderroot.CartAuthorization, error) {
	security, ok := storefrontRouteSecurityContext(r)
	if !ok {
		return orderroot.CartAuthorization{}, errors.New("tenant.required")
	}
	storeID, err := catalogReadScopeValue(r, catalog.StoreIDHeader, "store_id")
	if err != nil {
		return orderroot.CartAuthorization{}, err
	}
	outletID, err := catalogReadScopeValue(r, catalog.OutletIDHeader, "outlet_id")
	if err != nil {
		return orderroot.CartAuthorization{}, err
	}
	tenantID := firstRouteAuditValue(
		security.TenantInput.AuthenticatedTenantID,
		security.Actor.TenantID,
		security.Object.TenantID,
	)
	actorID := strings.TrimSpace(security.Actor.ID)
	actorType := strings.TrimSpace(security.Actor.Type)
	if tenantID == "" || actorID == "" || actorType == "" ||
		storeID == "" || outletID == "" || !security.Actor.HasCapability(capability) {
		return orderroot.CartAuthorization{}, errors.New("auth.capability_denied")
	}
	return orderroot.CartAuthorization{
		TenantID: tenantID, ActorID: actorID, ActorType: actorType,
		Capability: capability, StoreID: storeID, OutletID: outletID,
	}, nil
}

func checkoutScopeFromRouteSecurity(
	r *http.Request,
	capability string,
) (orderroot.CheckoutAuthorization, error) {
	cartAuthorization, err := cartScopeFromRouteSecurity(r, capability)
	if err != nil {
		return orderroot.CheckoutAuthorization{}, err
	}
	return orderroot.CheckoutAuthorization{
		TenantID: cartAuthorization.TenantID, ActorID: cartAuthorization.ActorID,
		ActorType: cartAuthorization.ActorType, Capability: cartAuthorization.Capability,
		StoreID: cartAuthorization.StoreID, OutletID: cartAuthorization.OutletID,
	}, nil
}

func fulfilmentWindowRequestFromRouteSecurity(
	r *http.Request,
	capability string,
) (fulfilmentwindows.AuthorizedRequest, error) {
	security, ok := storefrontRouteSecurityContext(r)
	if !ok {
		return fulfilmentwindows.AuthorizedRequest{}, errors.New("tenant.required")
	}
	storeID, err := catalogReadScopeValue(r, catalog.StoreIDHeader, "store_id")
	if err != nil {
		return fulfilmentwindows.AuthorizedRequest{}, err
	}
	outletID, err := catalogReadScopeValue(r, catalog.OutletIDHeader, "outlet_id")
	if err != nil {
		return fulfilmentwindows.AuthorizedRequest{}, err
	}
	tenantID := firstRouteAuditValue(
		security.TenantInput.AuthenticatedTenantID,
		security.Actor.TenantID,
		security.Object.TenantID,
	)
	actorID := strings.TrimSpace(security.Actor.ID)
	actorType := strings.TrimSpace(security.Actor.Type)
	if tenantID == "" || actorID == "" || actorType == "" ||
		storeID == "" || outletID == "" || !security.Actor.HasCapability(capability) {
		return fulfilmentwindows.AuthorizedRequest{}, errors.New("auth.capability_denied")
	}
	return fulfilmentwindows.AuthorizedRequest{
		Scope:     tenantscope.Scope{TenantID: tenantID, StoreID: storeID, OutletID: outletID},
		ActorType: actorType, ActorID: actorID,
		RequestID: strings.TrimSpace(r.Header.Get(api.RequestIDHeader)),
		TraceID:   strings.TrimSpace(r.Header.Get("X-Correlation-ID")),
		Capabilities: map[string]bool{
			capability: true,
		},
		Guards: fulfilmentwindows.FulfilmentWindowGuards{
			DeliveryEnabled:       true,
			PickupEnabled:         false,
			OperatorConfigEnabled: true,
		},
	}, nil
}

func fulfilmentScopeFromRouteSecurity(
	r *http.Request,
	capability string,
) (orderroot.FulfilmentAuthorization, error) {
	security, ok := storefrontRouteSecurityContext(r)
	if !ok {
		return orderroot.FulfilmentAuthorization{}, errors.New("tenant.required")
	}
	tenantID := firstRouteAuditValue(
		security.TenantInput.AuthenticatedTenantID,
		security.Actor.TenantID,
		security.Object.TenantID,
	)
	actorID := strings.TrimSpace(security.Actor.ID)
	actorType := strings.TrimSpace(security.Actor.Type)
	if tenantID == "" || actorID == "" || actorType == "" ||
		!security.Actor.HasCapability(capability) {
		return orderroot.FulfilmentAuthorization{}, errors.New("auth.capability_denied")
	}
	return orderroot.FulfilmentAuthorization{
		TenantID: tenantID, ActorID: actorID,
		ActorType: actorType, Capability: capability,
	}, nil
}

func orderReadScopeFromRouteSecurity(
	r *http.Request,
	capability string,
) (orderroot.OrderReadAuthorization, error) {
	security, ok := storefrontRouteSecurityContext(r)
	if !ok {
		return orderroot.OrderReadAuthorization{}, errors.New("tenant.required")
	}
	tenantID := firstRouteAuditValue(
		security.TenantInput.AuthenticatedTenantID,
		security.Actor.TenantID,
		security.Object.TenantID,
	)
	actorID := strings.TrimSpace(security.Actor.ID)
	actorType := strings.TrimSpace(security.Actor.Type)
	if tenantID == "" || actorID == "" || actorType == "" ||
		!security.Actor.HasCapability(capability) {
		return orderroot.OrderReadAuthorization{}, errors.New("auth.capability_denied")
	}
	return orderroot.OrderReadAuthorization{
		TenantID: tenantID, ActorID: actorID,
		ActorType: actorType, Capability: capability,
	}, nil
}

func serviceabilityScopeFromRouteSecurity(
	r *http.Request,
	capability string,
) (serviceability.Authorization, error) {
	security, ok := storefrontRouteSecurityContext(r)
	if !ok {
		return serviceability.Authorization{}, errors.New("tenant.required")
	}
	tenantID := firstRouteAuditValue(
		security.TenantInput.AuthenticatedTenantID,
		security.Actor.TenantID,
		security.Object.TenantID,
	)
	actorID := strings.TrimSpace(security.Actor.ID)
	actorType := strings.TrimSpace(security.Actor.Type)
	if tenantID == "" || actorID == "" || actorType == "" ||
		!security.Actor.HasCapability(capability) {
		return serviceability.Authorization{}, errors.New("auth.capability_denied")
	}
	return serviceability.Authorization{
		TenantID: tenantID, ActorID: actorID,
		ActorType: actorType, Capability: capability,
	}, nil
}

func registerOperatorImportRoute(router chi.Router, record api.RouteRecord, options Options, resolver RouteSecurityResolver, limiter *ratelimit.Limiter, controlPlan runtimeRouteControlPlan, internal bool, combinedListener bool, handler http.HandlerFunc) {
	if strings.TrimSpace(record.Path) == "" {
		panic("operator import runtime route record missing")
	}
	registerRuntimeRouteControls(controlPlan, record, operatorImportRouteControlEvidence(record)...)
	if handler == nil {
		handler = dependencyUnreadyRouteHandler
	}
	routeOptions := operatorImportRouteOptions(options, resolver, internal)
	secured := withOperatorImportRouteSecurityControls(record, routeOptions, limiter, func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set(api.RequestIDHeader, requestIDFromResponse(w))
		handler(w, r)
	})
	registered := withRouteLifecycle(record, options, func(w http.ResponseWriter, r *http.Request) {
		if internal {
			if !combinedListener && options.Listener != api.ListenerInternal {
				writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
				return
			}
			if !internalAPIVersionAllowed(r, options) {
				writeProblem(w, r, api.NewProblem("api.internal_version_unsupported", requestIDFromResponse(w), nil, map[string]any{"required_internal_api_version": apiversioning.InternalAPIVersion}), nil)
				return
			}
		} else if !combinedListener && options.Listener != api.ListenerPublic {
			writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
			return
		}
		secured(w, r)
	})
	switch record.Method {
	case http.MethodGet:
		router.Get(record.Path, registered)
	case http.MethodPost:
		router.Post(record.Path, registered)
	case http.MethodDelete:
		router.Delete(record.Path, registered)
	default:
		panic(fmt.Sprintf("operator import runtime route %s has unsupported method", routeKey(record.Method, record.Path)))
	}
}

// withOperatorImportRouteSecurityControls intentionally omits the generic
// durable-idempotency middleware. V2-035, V2-025, and V2-039 validate the key
// and persist the replay response inside their own product transaction; adding
// the generic wrapper here would create a second authority and could commit a
// transport replay record independently of the product mutation.
func withOperatorImportRouteSecurityControls(record api.RouteRecord, options Options, limiter *ratelimit.Limiter, next http.HandlerFunc) http.HandlerFunc {
	handler := next
	if runtimeRouteRequiresObjectAuthorization(record) {
		handler = withRouteObjectAuthorization(record, options, handler)
	}
	if runtimeRouteRequiresRateLimit(record) {
		handler = withRouteRateLimit(record, options, limiter, func(r *http.Request) string {
			policy, ok := routeRateLimitPolicy(record, options)
			if !ok {
				return clientIP(r.RemoteAddr) + ":" + record.Method + ":" + record.Path
			}
			return routeRateLimitBucketKey(policy, record, r)
		}, handler)
	}
	if runtimeRouteRequiresAuthorization(record) {
		handler = withRouteTenantAuthorization(record, options, handler)
	}
	return handler
}

func internalAPIVersionAllowed(r *http.Request, options Options) bool {
	return apiversioning.ValidateInternalAPIVersion(r) == nil
}

type localAdminProblemError struct {
	code string
	err  error
}

func (e localAdminProblemError) Error() string {
	return e.err.Error()
}

func adminDecodeError() error {
	return localAdminProblemError{code: "request.invalid_json", err: errors.New("invalid JSON")}
}

func AdminProblemError(code string) error {
	return localAdminProblemError{code: code, err: errors.New(code)}
}

func requestWithAdminActor(r *http.Request, actor apiversioning.AdminRequestContext) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), adminActorContextKey{}, actor))
}

func adminActorFromRequest(r *http.Request) (apiversioning.AdminRequestContext, bool) {
	actor, ok := r.Context().Value(adminActorContextKey{}).(apiversioning.AdminRequestContext)
	return actor, ok
}

func configuredAdminService(w http.ResponseWriter, r *http.Request, options Options) (apiversioning.AdminService, bool) {
	if options.AdminService == nil {
		writeProblem(w, r, api.NewProblem("system.dependency_unready", requestIDFromResponse(w), nil, map[string]any{"dependency": "api_versioning_admin_store"}), nil)
		return apiversioning.AdminService{}, false
	}
	return *options.AdminService, true
}

func adminMutationHandler(options Options, fn func(context.Context, apiversioning.AdminService, apiversioning.AdminRequestContext, json.RawMessage) (map[string]any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := resolveAdminActor(w, r, options)
		if !ok {
			return
		}
		service, ok := configuredAdminService(w, r, options)
		if !ok {
			return
		}
		var body json.RawMessage
		if !decodeAdminJSON(w, r, &body) {
			return
		}
		data, err := fn(r.Context(), service, actor, body)
		if err != nil {
			writeAdminProblem(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, api.NewSuccessEnvelope(data, requestIDFromResponse(w), "v1", options.Now()))
	}
}

func decodeAdminJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		writeProblem(w, r, api.NewProblem("request.invalid_json", requestIDFromResponse(w), nil, nil), nil)
		return false
	}
	return true
}

func resolveAdminActor(w http.ResponseWriter, r *http.Request, options Options) (apiversioning.AdminRequestContext, bool) {
	if actor, ok := adminActorFromRequest(r); ok {
		return actor, true
	}
	if options.AdminContextResolver == nil {
		writeAdminProblem(w, r, AdminProblemError("auth.identity_session_invalid"))
		return apiversioning.AdminRequestContext{}, false
	}
	actor, err := options.AdminContextResolver(r, requestIDFromResponse(w))
	if err != nil {
		writeAdminProblem(w, r, err)
		return apiversioning.AdminRequestContext{}, false
	}
	if actor.RequestID == "" {
		actor.RequestID = requestIDFromResponse(w)
	}
	return actor, true
}

func adminRouteRuntimeControlEvidence(record api.RouteRecord) []runtimeRouteControlEvidence {
	evidence := []runtimeRouteControlEvidence{
		runtimeControlEvidence(runtimeControlRateLimit, "admin_http_rate_limiter"),
		runtimeControlEvidence(runtimeControlAudit, "admin_service_audit"),
	}
	if runtimeRouteRequiresIdempotency(record) {
		evidence = append(evidence, runtimeControlEvidence(runtimeControlIdempotency, "admin_idempotency_key_guard"))
	}
	return evidence
}

func withAdminRouteControls(record api.RouteRecord, options Options, limiter *ratelimit.Limiter, next http.HandlerFunc) http.HandlerFunc {
	handler := next
	if runtimeRouteRequiresIdempotency(record) {
		handler = withAdminDurableRouteIdempotency(record, options, handler)
	}
	if runtimeRouteRequiresRateLimit(record) {
		handler = withAdminRateLimit(record, options, limiter, handler)
	}
	return handler
}

func withRouteSecurityControls(record api.RouteRecord, options Options, limiter *ratelimit.Limiter, next http.HandlerFunc) http.HandlerFunc {
	handler := withRouteSecurityControlsAfterAuthorization(record, options, limiter, next)
	// Wrappers execute outermost last; keep tenant authorization outside rate
	// limiting so actor:tenant buckets can use the resolved security context.
	if runtimeRouteRequiresAuthorization(record) {
		handler = withRouteTenantAuthorization(record, options, handler)
	}
	return handler
}

func withRouteSecurityControlsAfterAuthorization(record api.RouteRecord, options Options, limiter *ratelimit.Limiter, next http.HandlerFunc) http.HandlerFunc {
	handler := next
	if runtimeRouteRequiresIdempotency(record) {
		if record.IdempotencyStrategy == api.IdempotencyStrategyResourceRefresh ||
			routeHandlerOwnsDurableIdempotency(record) {
			handler = requireRouteIdempotencyKey(record, handler)
		} else {
			handler = withDurableRouteIdempotency(record, options, handler)
		}
	}
	// Object authorization must execute for every attempt, including stored
	// response replays. Wrapping idempotency here prevents a completed record
	// from bypassing current object existence, ownership, or exact-scope checks.
	if runtimeRouteRequiresObjectAuthorization(record) {
		handler = withRouteObjectAuthorization(record, options, handler)
	}
	if runtimeRouteRequiresRateLimit(record) {
		handler = withRouteRateLimit(record, options, limiter, func(r *http.Request) string {
			policy, ok := routeRateLimitPolicy(record, options)
			if !ok {
				return clientIP(r.RemoteAddr) + ":" + record.Method + ":" + record.Path
			}
			return routeRateLimitBucketKey(policy, record, r)
		}, handler)
	}
	return handler
}

func routeHandlerOwnsDurableIdempotency(record api.RouteRecord) bool {
	switch record.OperationID {
	case "getAuthSessionContext", "createAuthStepUpChallenge", "verifyAuthStepUpChallenge":
		return true
	default:
		return false
	}
}

func withAuthenticatedRouteLifecycleAndSecurity(record api.RouteRecord, options Options, limiter *ratelimit.Limiter, next http.HandlerFunc) http.HandlerFunc {
	handler := withRouteSecurityControlsAfterAuthorization(record, options, limiter, next)
	handler = withRouteLifecycle(record, options, handler)
	return withRouteTenantAuthorization(record, options, handler)
}

func catalogReadScopeFromRouteSecurity(r *http.Request) (catalog.PublishedReadScope, error) {
	security, ok := storefrontRouteSecurityContext(r)
	if !ok {
		return catalog.PublishedReadScope{}, errors.New("tenant.required")
	}
	storeID, err := catalogReadScopeValue(r, catalog.StoreIDHeader, "store_id")
	if err != nil {
		return catalog.PublishedReadScope{}, err
	}
	outletID, err := catalogReadScopeValue(r, catalog.OutletIDHeader, "outlet_id")
	if err != nil {
		return catalog.PublishedReadScope{}, err
	}
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	return catalog.PublishedReadScope{
		TenantID: firstRouteAuditValue(
			security.TenantInput.AuthenticatedTenantID,
			security.Actor.TenantID,
			security.Object.TenantID,
		),
		StoreID:   storeID,
		OutletID:  outletID,
		RequestID: requestID,
		ActorID:   strings.TrimSpace(security.Actor.ID),
		CandidateTenantIDs: []string{
			security.TenantInput.HeaderTenantID,
			security.TenantInput.AuthenticatedTenantID,
			security.Actor.TenantID,
			security.Object.TenantID,
		},
	}, nil
}

func ownerStoreShellScopeFromRouteSecurity(r *http.Request) (owneronboarding.StoreShellQuery, error) {
	security, ok := storefrontRouteSecurityContext(r)
	if !ok {
		return owneronboarding.StoreShellQuery{}, errors.New("tenant.required")
	}
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	tenantID := strings.TrimSpace(security.Actor.TenantID)
	ownerActorID := strings.TrimSpace(security.Actor.ID)
	if tenantID == "" || ownerActorID == "" {
		return owneronboarding.StoreShellQuery{}, errors.New("tenant.required")
	}
	return owneronboarding.StoreShellQuery{
		TenantID:     tenantID,
		OwnerActorID: ownerActorID,
		RequestID:    requestID,
	}, nil
}

// operatorImportTrustedScope projects only the route-security context. Store
// and outlet identifiers must already have been bound by the resolver; this
// helper deliberately does not inspect JSON, query parameters, or path values.
func operatorImportTrustedScope(r *http.Request) (RouteSecurityContext, string, string, string, string, error) {
	if r == nil {
		return RouteSecurityContext{}, "", "", "", "", errors.New("tenant.required")
	}
	security, ok := storefrontRouteSecurityContext(r)
	if !ok {
		return RouteSecurityContext{}, "", "", "", "", errors.New("tenant.required")
	}
	tenantID := firstRouteAuditValue(
		security.TenantInput.AuthenticatedTenantID,
		security.TenantInput.WorkerSourceTenantID,
		security.TenantInput.ObjectTenantID,
		security.Actor.TenantID,
		security.Object.TenantID,
	)
	objectTenantID := strings.TrimSpace(security.Object.TenantID)
	if tenantID == "" || (objectTenantID != "" && objectTenantID != tenantID) {
		return RouteSecurityContext{}, "", "", "", "", errors.New("tenant.context_ambiguous")
	}
	storeID := strings.TrimSpace(security.Object.StoreID)
	outletID := strings.TrimSpace(security.Object.OutletID)
	actorID := strings.TrimSpace(security.Actor.ID)
	if storeID == "" || outletID == "" || actorID == "" {
		return RouteSecurityContext{}, "", "", "", "", errors.New("tenant.required")
	}
	requestID := strings.TrimSpace(r.Header.Get(api.RequestIDHeader))
	if requestID == "" {
		requestID, _ = api.ResolveRequestID(requestID)
	}
	return security, tenantID, storeID, outletID, requestID, nil
}

func routeAuthContextForProduct(security RouteSecurityContext) authstepup.AuthContext {
	if strings.TrimSpace(security.AuthContext.ActorID) != "" {
		return security.AuthContext
	}
	actorType := authstepup.ActorType(strings.TrimSpace(security.Actor.Type))
	capabilities := append([]string(nil), security.Actor.Capabilities...)
	return authstepup.AuthContext{
		ActorID:      strings.TrimSpace(security.Actor.ID),
		ActorType:    actorType,
		TenantID:     firstRouteAuditValue(security.TenantInput.AuthenticatedTenantID, security.TenantInput.WorkerSourceTenantID, security.TenantInput.ObjectTenantID, security.Actor.TenantID, security.Object.TenantID),
		Capabilities: authstepup.CapabilitySnapshot{ActorID: strings.TrimSpace(security.Actor.ID), ActorType: actorType, TenantID: strings.TrimSpace(security.Actor.TenantID), Capabilities: capabilities},
	}
}

func routeActorTenantIDsForProduct(security RouteSecurityContext, tenantID string) []string {
	if len(security.ActorTenantIDs) != 0 {
		return append([]string(nil), security.ActorTenantIDs...)
	}
	ids := append([]string(nil), security.Actor.MembershipTenantIDs...)
	if tenantID != "" {
		found := false
		for _, candidate := range ids {
			if candidate == tenantID {
				found = true
				break
			}
		}
		if !found {
			ids = append(ids, tenantID)
		}
	}
	return ids
}

// MappingRequestContextFromRouteSecurity is the production resolver supplied
// to the V2-035 adapter. It consumes only the trusted route-security state.
func MappingRequestContextFromRouteSecurity(r *http.Request) (mapping.MappingHandlerRequest, error) {
	security, tenantID, storeID, outletID, requestID, err := operatorImportTrustedScope(r)
	if err != nil {
		return mapping.MappingHandlerRequest{}, err
	}
	return mapping.MappingHandlerRequest{
		Context: mapping.RequestContext{
			Scope:   mapping.Scope{TenantID: tenantID, StoreID: storeID, OutletID: outletID},
			ActorID: strings.TrimSpace(security.Actor.ID), RequestID: requestID,
		},
		Actor:          security.Actor,
		AuthContext:    routeAuthContextForProduct(security),
		ActorTenantIDs: routeActorTenantIDsForProduct(security, tenantID),
	}, nil
}

// CatalogImportRequestContextFromRouteSecurity is the production resolver
// supplied to the V2-025 adapter. Path IDs remain untrusted adapter inputs.
func CatalogImportRequestContextFromRouteSecurity(r *http.Request) (catalogimport.HTTPRequest, error) {
	security, tenantID, storeID, outletID, requestID, err := operatorImportTrustedScope(r)
	if err != nil {
		return catalogimport.HTTPRequest{}, err
	}
	return catalogimport.HTTPRequest{
		Scope: catalogimport.Scope{TenantID: tenantID, StoreID: storeID, OutletID: outletID, RequestID: requestID, ActorID: strings.TrimSpace(security.Actor.ID)},
		Actor: security.Actor, AuthContext: routeAuthContextForProduct(security), ActorTenantIDs: routeActorTenantIDsForProduct(security, tenantID), RequestID: requestID,
	}, nil
}

// CommercialConfigurationRequestContextFromRouteSecurity is the production
// resolver supplied to the V2-039 adapter.
func CommercialConfigurationRequestContextFromRouteSecurity(r *http.Request) (commercialconfig.HTTPRequest, error) {
	security, tenantID, storeID, outletID, requestID, err := operatorImportTrustedScope(r)
	if err != nil {
		return commercialconfig.HTTPRequest{}, err
	}
	return commercialconfig.HTTPRequest{
		Scope: tenantscope.Scope{TenantID: tenantID, StoreID: storeID, OutletID: outletID},
		Actor: security.Actor, AuthContext: routeAuthContextForProduct(security), ActorTenantIDs: routeActorTenantIDsForProduct(security, tenantID), RequestID: requestID,
	}, nil
}

// PublishedConfirmationScopeFromRouteSecurity is the production resolver
// supplied to the Plan 18 confirmation adapter.
func PublishedConfirmationScopeFromRouteSecurity(r *http.Request) (catalog.PublishedReadScope, error) {
	security, tenantID, storeID, outletID, requestID, err := operatorImportTrustedScope(r)
	if err != nil {
		return catalog.PublishedReadScope{}, err
	}
	return catalog.PublishedReadScope{
		TenantID: tenantID, StoreID: storeID, OutletID: outletID, RequestID: requestID,
		ActorID: strings.TrimSpace(security.Actor.ID), CandidateTenantIDs: routeActorTenantIDsForProduct(security, tenantID),
	}, nil
}

func uploadRequestContextFromRouteSecurity(r *http.Request) (uploads.UploadRequestContext, error) {
	security, ok := storefrontRouteSecurityContext(r)
	if !ok || strings.TrimSpace(security.Actor.ID) == "" || strings.TrimSpace(security.Actor.Type) == "" ||
		strings.TrimSpace(security.Object.TenantID) == "" || strings.TrimSpace(security.Object.StoreID) == "" ||
		strings.TrimSpace(security.Object.OutletID) == "" {
		return uploads.UploadRequestContext{}, errors.New("tenant.required")
	}
	return uploads.UploadRequestContext{
		Scope: uploads.Scope{
			TenantID: security.Object.TenantID,
			StoreID:  security.Object.StoreID,
			OutletID: security.Object.OutletID,
		},
		ActorType: security.Actor.Type,
		ActorID:   security.Actor.ID,
		RequestID: strings.TrimSpace(r.Header.Get(api.RequestIDHeader)),
		TraceID:   strings.TrimSpace(r.Header.Get(api.TraceparentHeader)),
	}, nil
}

func parseRunReadRequestContextFromRouteSecurity(r *http.Request) (importparser.ParseRunReadRequest, error) {
	return parseRunScopedReadRequestContext(r, string(authstepup.ActorTypeTenantMember))
}

func parseRunDownstreamRequestContextFromRouteSecurity(r *http.Request) (importparser.ParseRunReadRequest, error) {
	return parseRunScopedReadRequestContext(r, "service")
}

func parseRunScopedReadRequestContext(r *http.Request, actorType string) (importparser.ParseRunReadRequest, error) {
	security, ok := storefrontRouteSecurityContext(r)
	parseRunID := strings.TrimSpace(chi.URLParam(r, "parse_run_id"))
	if !ok || security.Actor.Type != actorType || strings.TrimSpace(security.Actor.ID) == "" || security.Object.Type != "import_parse_run" ||
		strings.TrimSpace(security.Object.TenantID) == "" || strings.TrimSpace(security.Object.StoreID) == "" ||
		strings.TrimSpace(security.Object.OutletID) == "" || parseRunID == "" || security.Object.ID != parseRunID {
		return importparser.ParseRunReadRequest{}, errors.New("tenant.required")
	}
	return importparser.ParseRunReadRequest{
		Scope: uploads.Scope{
			TenantID: security.Object.TenantID,
			StoreID:  security.Object.StoreID,
			OutletID: security.Object.OutletID,
		},
		ActorType: security.Actor.Type, ActorID: security.Actor.ID,
		RequestID: strings.TrimSpace(r.Header.Get(api.RequestIDHeader)), TraceID: strings.TrimSpace(r.Header.Get(api.TraceparentHeader)),
		Capabilities: append([]string(nil), security.Actor.Capabilities...),
	}, nil
}

func catalogPublishScopeFromRouteSecurity(r *http.Request) (catalog.PublishApplyScope, error) {
	security, ok := storefrontRouteSecurityContext(r)
	if !ok {
		return catalog.PublishApplyScope{}, errors.New("tenant.required")
	}
	storeID := strings.TrimSpace(security.Object.ProviderAccountRef)
	outletID := strings.TrimSpace(security.Object.ID)
	if security.Object.Type != "catalog_publish_scope" || storeID == "" || outletID == "" {
		fields := requestJSONFields(r, "store_id", "outlet_id")
		storeID = strings.TrimSpace(fields["store_id"])
		outletID = strings.TrimSpace(fields["outlet_id"])
	}
	if storeID == "" || outletID == "" {
		return catalog.PublishApplyScope{}, errors.New("tenant.required")
	}
	if objectID := strings.TrimSpace(security.Object.ID); objectID != "" && objectID != "publishCatalog" && objectID != outletID {
		return catalog.PublishApplyScope{}, errors.New("tenant.context_ambiguous")
	}
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	return catalog.PublishApplyScope{
		TenantID: firstRouteAuditValue(
			security.TenantInput.WorkerSourceTenantID,
			security.TenantInput.AuthenticatedTenantID,
			security.Actor.TenantID,
			security.Object.TenantID,
		),
		StoreID:   storeID,
		OutletID:  outletID,
		RequestID: requestID,
		ActorID:   strings.TrimSpace(security.Actor.ID),
		CandidateTenantIDs: []string{
			security.TenantInput.WorkerSourceTenantID,
			security.TenantInput.AuthenticatedTenantID,
			security.Actor.TenantID,
			security.Object.TenantID,
		},
	}, nil
}

func catalogSnapshotScopeFromRouteSecurity(r *http.Request) (catalog.SnapshotScope, error) {
	security, ok := storefrontRouteSecurityContext(r)
	if !ok {
		return catalog.SnapshotScope{}, errors.New("tenant.required")
	}
	storeID := strings.TrimSpace(security.Object.ProviderAccountRef)
	outletID := strings.TrimSpace(security.Object.ID)
	if security.Object.Type != "catalog_snapshot_scope" || storeID == "" || outletID == "" {
		fields := requestJSONFields(r, "store_id", "outlet_id")
		storeID = strings.TrimSpace(fields["store_id"])
		outletID = strings.TrimSpace(fields["outlet_id"])
	}
	if storeID == "" || outletID == "" {
		return catalog.SnapshotScope{}, errors.New("tenant.required")
	}
	if objectID := strings.TrimSpace(security.Object.ID); objectID != "" && objectID != "createCatalogListingSnapshot" && objectID != outletID {
		return catalog.SnapshotScope{}, errors.New("tenant.context_ambiguous")
	}
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	return catalog.SnapshotScope{
		TenantID: firstRouteAuditValue(
			security.TenantInput.WorkerSourceTenantID,
			security.TenantInput.AuthenticatedTenantID,
			security.Actor.TenantID,
			security.Object.TenantID,
		),
		StoreID:   storeID,
		OutletID:  outletID,
		RequestID: requestID,
		ActorID:   strings.TrimSpace(security.Actor.ID),
		CandidateTenantIDs: []string{
			security.TenantInput.WorkerSourceTenantID,
			security.TenantInput.AuthenticatedTenantID,
			security.Actor.TenantID,
			security.Object.TenantID,
		},
	}, nil
}

func catalogVisibilityScopeFromRouteSecurity(r *http.Request) (catalog.VisibilityScope, error) {
	security, ok := storefrontRouteSecurityContext(r)
	if !ok {
		return catalog.VisibilityScope{}, errors.New("tenant.required")
	}
	storeID := strings.TrimSpace(security.Object.ProviderAccountRef)
	outletID := strings.TrimSpace(security.Object.ID)
	if security.Object.Type != "catalog_visibility_scope" || strings.TrimSpace(security.Object.TenantID) == "" || storeID == "" || outletID == "" {
		return catalog.VisibilityScope{}, errors.New("tenant.context_ambiguous")
	}
	tenantID := firstRouteAuditValue(
		security.TenantInput.AuthenticatedTenantID,
		security.Actor.TenantID,
		security.Object.TenantID,
	)
	if tenantID == "" || tenantID != strings.TrimSpace(security.Object.TenantID) {
		return catalog.VisibilityScope{}, errors.New("tenant.context_ambiguous")
	}
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	return catalog.VisibilityScope{
		TenantID:          tenantID,
		StoreID:           storeID,
		OutletID:          outletID,
		RequestID:         requestID,
		ActorID:           strings.TrimSpace(security.Actor.ID),
		ActorCapabilities: append([]string(nil), security.Actor.Capabilities...),
		CandidateTenantIDs: []string{
			security.TenantInput.AuthenticatedTenantID,
			security.Actor.TenantID,
			security.Object.TenantID,
		},
	}, nil
}

func catalogReadScopeValue(r *http.Request, headerName string, queryName string) (string, error) {
	headerValue := strings.TrimSpace(r.Header.Get(headerName))
	queryValue := strings.TrimSpace(r.URL.Query().Get(queryName))
	if headerValue != "" && queryValue != "" && headerValue != queryValue {
		return "", errors.New("tenant.context_ambiguous")
	}
	if headerValue != "" {
		return headerValue, nil
	}
	return queryValue, nil
}

func catalogReadPaginationSecret(options Options) []byte {
	if secret := strings.TrimSpace(options.CatalogReadPaginationCursorSecret); secret != "" {
		return []byte(secret)
	}
	if options.Environment != api.EnvironmentProduction && options.Environment != api.EnvironmentStaging {
		if secret := strings.TrimSpace(options.PaginationCursorSecret); secret != "" {
			return []byte(secret)
		}
		return []byte("zapna-local-catalog-pagination-cursor-secret")
	}
	return nil
}

func sourceTruthGuardrailScopeValidator(r *http.Request, request sourcetruth.CheckRequest) error {
	security, ok := storefrontRouteSecurityContext(r)
	if !ok {
		return sourcetruth.ValidationError{Field: "store_id", Message: "trusted worker scope is required"}
	}
	storeID := firstRouteAuditValue(
		security.TenantInput.WorkerSourceTenantID,
		security.Actor.TenantID,
		security.TenantInput.AuthenticatedTenantID,
		security.Object.TenantID,
		security.TenantInput.ObjectTenantID,
	)
	if storeID == "" {
		return sourcetruth.ValidationError{Field: "store_id", Message: "trusted worker store scope is required"}
	}
	if strings.TrimSpace(request.StoreID) != storeID {
		return sourcetruth.ValidationError{Field: "store_id", Message: "store_id does not match authenticated worker scope"}
	}
	outletID := strings.TrimSpace(security.Object.ID)
	if outletID == "" || outletID == "checkSourceTruthGuardrail" {
		return sourcetruth.ValidationError{Field: "outlet_id", Message: "trusted worker outlet scope is required"}
	}
	if strings.TrimSpace(request.OutletID) != outletID {
		return sourcetruth.ValidationError{Field: "outlet_id", Message: "outlet_id does not match authenticated worker scope"}
	}
	return nil
}

func sourceTruthGuardrailActorID(r *http.Request) string {
	security, ok := storefrontRouteSecurityContext(r)
	if !ok {
		return ""
	}
	return strings.TrimSpace(security.Actor.ID)
}

func sourceTruthDiagnosticsActorID(r *http.Request) string {
	security, ok := storefrontRouteSecurityContext(r)
	if !ok {
		return ""
	}
	return strings.TrimSpace(security.Actor.ID)
}

func sourceTruthGuardrailMissingRouteSecurityResolver(*http.Request, api.RouteRecord) (RouteSecurityContext, error) {
	return RouteSecurityContext{}, authz.ErrCapabilityMissing
}

func withAdminRateLimit(record api.RouteRecord, options Options, limiter *ratelimit.Limiter, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := resolveAdminActor(w, r, options)
		if !ok {
			return
		}
		if runtimeRouteRequiresIdempotency(record) {
			actor.IdempotencyKey = strings.TrimSpace(r.Header.Get(idempotency.Header))
		}
		request := requestWithAdminActor(r, actor)
		policy, ok := routeRateLimitPolicy(record, options)
		if !ok {
			writeProblem(w, r, api.NewProblem("system.internal", requestIDFromResponse(w), nil, map[string]any{"rate_limit_policy": record.RateLimitPolicyKey}), nil)
			return
		}
		if !enforceRouteRateLimit(w, request, limiter, policy, adminRateLimitBucketKey(policy, record, actor, request), record, options.IdempotencyAuditWriter) {
			return
		}
		next(w, request)
	}
}

func adminRateLimitBucketKey(policy ratelimit.Policy, record api.RouteRecord, actor apiversioning.AdminRequestContext, r *http.Request) string {
	route := record.Method + ":" + record.Path
	actorID := strings.TrimSpace(actor.ActorID)
	if actorID == "" {
		actorID = "unknown-admin-actor"
	}
	switch policy.BucketKeyTemplate {
	case "actor:route:target_tenant":
		targetTenant := strings.TrimSpace(r.Header.Get("X-Zapna-Tenant-ID"))
		if targetTenant == "" {
			targetTenant = coredb.PlatformTenantID
		}
		return actorID + ":" + route + ":" + targetTenant
	case "actor:route":
		return actorID + ":" + route
	default:
		return actorID + ":" + route
	}
}

func writeAdminProblem(w http.ResponseWriter, r *http.Request, err error) {
	code := apiversioning.AdminProblemCode(err)
	if code == "" {
		var local localAdminProblemError
		if errors.As(err, &local) {
			code = local.code
		}
	}
	if code == "" {
		code = "system.internal"
	}
	writeProblem(w, r, api.NewProblem(code, requestIDFromResponse(w), nil, nil), nil)
}

func writeAdminReadAudit(w http.ResponseWriter, r *http.Request, options Options, record api.RouteRecord, actor apiversioning.AdminRequestContext, targetID string) bool {
	actorType := strings.TrimSpace(actor.ActorType)
	if actorType == "" {
		actorType = apiversioning.ActorTypeHuman
	}
	createdAt := options.Now()
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	entry := audit.Entry{
		TenantID:          coredb.PlatformTenantID,
		RequestID:         requestIDFromResponse(w),
		ActorType:         actorType,
		ActorID:           strings.TrimSpace(actor.ActorID),
		Capability:        record.Capability,
		Action:            record.AuditEvent,
		TargetType:        "api_version_registry",
		TargetID:          targetID,
		Decision:          "allow",
		Reason:            "admin_scoped_read",
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         createdAt.UTC(),
		OperationID:       record.OperationID,
		HighRiskAbortable: true,
		SafeDiff: map[string]any{
			"route_operation_id": record.OperationID,
			"admin_read_scope":   targetID,
		},
	}
	if err := audit.RequiredWrite(r.Context(), options.IdempotencyAuditWriter, entry); err != nil {
		writeProblem(w, r, api.NewProblem("audit.write_unavailable", requestIDFromResponse(w), nil, nil), nil)
		return false
	}
	return true
}

func mapsFromSlice[T any](values []T) []map[string]any {
	result := make([]map[string]any, 0, len(values))
	for _, value := range values {
		body, err := json.Marshal(value)
		if err != nil {
			continue
		}
		row := map[string]any{}
		if err := json.Unmarshal(body, &row); err != nil {
			continue
		}
		result = append(result, row)
	}
	return result
}

const (
	adminListDefaultLimit = 25
	adminCursorMaxAge     = 24 * time.Hour
)

func writeAdminListJSON(w http.ResponseWriter, r *http.Request, options Options, record api.RouteRecord, actor apiversioning.AdminRequestContext, rows []map[string]any) {
	pageRows, page, filterHash, ok := adminListPage(w, r, options, record, actor, rows)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, api.NewListEnvelope(pageRows, page, requestIDFromResponse(w), "v1", options.Now(), filterHash))
}

func adminListPage(w http.ResponseWriter, r *http.Request, options Options, record api.RouteRecord, actor apiversioning.AdminRequestContext, rows []map[string]any) ([]map[string]any, api.PageMetadata, string, bool) {
	paginationMetadata := record.Pagination
	sortText := ""
	maxLimit := 100
	cursorFields := []string{}
	allowedFilters := []string{}
	if paginationMetadata != nil {
		sortText = paginationMetadata.DefaultSort
		maxLimit = paginationMetadata.MaxLimit
		cursorFields = append(cursorFields, paginationMetadata.CursorFields...)
		allowedFilters = append(allowedFilters, paginationMetadata.AllowedFilters...)
	}
	limit := pagination.NormalizeLimit(queryInt(r, "limit"), adminListDefaultLimit, maxLimit)
	filterHash := pagination.FilterHash(adminListFilters(r, allowedFilters))
	sortAdminRows(rows, sortText)

	start := 0
	secret := adminPaginationSecret(options)
	if cursor := strings.TrimSpace(r.URL.Query().Get("cursor")); cursor != "" {
		if len(secret) == 0 {
			writeProblem(w, r, api.NewProblem("system.dependency_unready", requestIDFromResponse(w), nil, map[string]any{"reason_code": "pagination_cursor_secret_missing"}), nil)
			return nil, api.PageMetadata{}, "", false
		}
		payload, err := pagination.DecodeCursor(cursor, secret, record.OperationID, adminCursorTenantHash(actor), filterHash, adminCursorMaxAge, options.Now())
		if err != nil {
			writeProblem(w, r, api.NewProblem("request.validation_failed", requestIDFromResponse(w), nil, map[string]any{"reason_code": "invalid_cursor"}), nil)
			return nil, api.PageMetadata{}, "", false
		}
		start = adminCursorStart(rows, payload.LastRowTuple, cursorFields)
		if start < 0 {
			writeProblem(w, r, api.NewProblem("request.validation_failed", requestIDFromResponse(w), nil, map[string]any{"reason_code": "stale_cursor"}), nil)
			return nil, api.PageMetadata{}, "", false
		}
	}

	end := start + limit
	hasMore := end < len(rows)
	if end > len(rows) {
		end = len(rows)
	}
	pageRows := append([]map[string]any(nil), rows[start:end]...)
	nextCursor := ""
	if hasMore && len(secret) > 0 && len(pageRows) > 0 {
		nextCursor = adminNextCursor(record, actor, filterHash, cursorFields, pageRows[len(pageRows)-1], options.Now(), secret)
	}
	return pageRows, api.PageMetadata{
		Limit:      limit,
		NextCursor: nextCursor,
		HasMore:    hasMore,
		Sort:       sortText,
	}, filterHash, true
}

func adminListFilters(r *http.Request, allowed []string) map[string]string {
	filters := map[string]string{}
	allowedSet := map[string]struct{}{}
	for _, name := range allowed {
		allowedSet[name] = struct{}{}
	}
	for key, values := range r.URL.Query() {
		if key == "cursor" || key == "limit" {
			continue
		}
		if len(allowedSet) > 0 {
			if _, ok := allowedSet[key]; !ok {
				continue
			}
		}
		value := strings.TrimSpace(strings.Join(values, ","))
		if value != "" {
			filters[key] = value
		}
	}
	return filters
}

func adminPaginationSecret(options Options) []byte {
	if secret := strings.TrimSpace(options.PaginationCursorSecret); secret != "" {
		return []byte(secret)
	}
	if options.Environment != api.EnvironmentProduction && options.Environment != api.EnvironmentStaging {
		return []byte("zapna-local-admin-pagination-cursor-secret")
	}
	return nil
}

func adminCursorTenantHash(actor apiversioning.AdminRequestContext) string {
	sum := sha256.Sum256([]byte("platform:" + strings.TrimSpace(actor.ActorID)))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func adminNextCursor(record api.RouteRecord, actor apiversioning.AdminRequestContext, filterHash string, cursorFields []string, lastRow map[string]any, now time.Time, secret []byte) string {
	token, err := pagination.EncodeCursor(pagination.CursorPayload{
		OperationID:  record.OperationID,
		TenantHash:   adminCursorTenantHash(actor),
		FilterHash:   filterHash,
		SortTuple:    append([]string(nil), cursorFields...),
		LastRowTuple: adminRowTuple(lastRow, cursorFields),
		IssuedAtUnix: now.Unix(),
	}, secret)
	if err != nil {
		return ""
	}
	return token
}

func adminCursorStart(rows []map[string]any, lastTuple []string, cursorFields []string) int {
	if len(lastTuple) == 0 || len(cursorFields) == 0 {
		return -1
	}
	for index, row := range rows {
		if equalStringSlices(adminRowTuple(row, cursorFields), lastTuple) {
			return index + 1
		}
	}
	return -1
}

func sortAdminRows(rows []map[string]any, sortText string) {
	fields := parseAdminSort(sortText)
	if len(fields) == 0 {
		return
	}
	sort.SliceStable(rows, func(left, right int) bool {
		for _, field := range fields {
			leftValue := adminMapString(rows[left], field.name)
			rightValue := adminMapString(rows[right], field.name)
			if leftValue == rightValue {
				continue
			}
			if field.desc {
				return leftValue > rightValue
			}
			return leftValue < rightValue
		}
		return false
	})
}

type adminSortField struct {
	name string
	desc bool
}

func parseAdminSort(sortText string) []adminSortField {
	parts := strings.Split(sortText, ",")
	fields := make([]adminSortField, 0, len(parts))
	for _, part := range parts {
		tokens := strings.Fields(strings.TrimSpace(part))
		if len(tokens) == 0 {
			continue
		}
		fields = append(fields, adminSortField{
			name: tokens[0],
			desc: len(tokens) > 1 && strings.EqualFold(tokens[1], "DESC"),
		})
	}
	return fields
}

func adminRowTuple(row map[string]any, fields []string) []string {
	tuple := make([]string, 0, len(fields))
	for _, field := range fields {
		tuple = append(tuple, adminMapString(row, field))
	}
	return tuple
}

func adminMapString(row map[string]any, field string) string {
	value, ok := row[field]
	if !ok || value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return typed
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(typed)
	default:
		return strings.TrimSpace(fmtAny(typed))
	}
}

func equalStringSlices(left []string, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func fmtAny(value any) string {
	body, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(body)
}

func queryInt(r *http.Request, key string) int {
	value, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get(key)))
	if err != nil {
		return 0
	}
	return value
}

func queryInt32(r *http.Request, key string) int32 {
	value := queryInt(r, key)
	if value < 0 || value > maxQueryInt32 {
		return 0
	}
	return int32(value) // #nosec G115 -- queryInt32 clamps out-of-range query values to the unset filter value.
}

const maxQueryInt32 = int(^uint32(0) >> 1)

func compatibilityAdminFilterFromRequest(r *http.Request) (apiversioning.CompatibilityAdminFilter, error) {
	windowStart, err := queryTime(r, "window_start")
	if err != nil {
		return apiversioning.CompatibilityAdminFilter{}, err
	}
	windowEnd, err := queryTime(r, "window_end")
	if err != nil {
		return apiversioning.CompatibilityAdminFilter{}, err
	}
	return apiversioning.CompatibilityAdminFilter{
		App:          r.URL.Query().Get("app"),
		Platform:     r.URL.Query().Get("platform"),
		RoutePattern: r.URL.Query().Get("route"),
		Method:       strings.ToUpper(r.URL.Query().Get("method")),
		Decision:     r.URL.Query().Get("decision"),
		WindowStart:  windowStart,
		WindowEnd:    windowEnd,
	}, nil
}

func queryTime(r *http.Request, key string) (time.Time, error) {
	value := strings.TrimSpace(r.URL.Query().Get(key))
	if value == "" {
		return time.Time{}, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, err
	}
	return parsed.UTC(), nil
}

func registerAdminRoutes(router chi.Router, routeRecords map[string]api.RouteRecord, options Options, limiter *ratelimit.Limiter, controlPlan runtimeRouteControlPlan) {
	registerAdminRoute := func(method string, path string, next http.HandlerFunc) http.HandlerFunc {
		record := routeRecords[routeKey(method, path)]
		registerRuntimeRouteControls(controlPlan, record, adminRouteRuntimeControlEvidence(record)...)
		return withRouteLifecycle(record, options, withAdminRouteControls(record, options, limiter, next))
	}
	router.Get("/v1/admin/api-versioning/namespaces", registerAdminRoute(http.MethodGet, "/v1/admin/api-versioning/namespaces", func(w http.ResponseWriter, r *http.Request) {
		actor, ok := resolveAdminActor(w, r, options)
		if !ok {
			return
		}
		service, ok := configuredAdminService(w, r, options)
		if !ok {
			return
		}
		namespaces, err := service.ListNamespaces(r.Context(), actor, apiversioning.NamespaceAdminFilter{
			Surface:  r.URL.Query().Get("surface"),
			Status:   r.URL.Query().Get("status"),
			APIMajor: queryInt32(r, "api_major"),
		})
		if err != nil {
			writeAdminProblem(w, r, err)
			return
		}
		if !writeAdminReadAudit(w, r, options, routeRecords[routeKey(http.MethodGet, "/v1/admin/api-versioning/namespaces")], actor, "namespaces") {
			return
		}
		writeAdminListJSON(w, r, options, routeRecords[routeKey(http.MethodGet, "/v1/admin/api-versioning/namespaces")], actor, mapsFromSlice(namespaces))
	}))
	router.Post("/v1/admin/api-versioning/namespaces", registerAdminRoute(http.MethodPost, "/v1/admin/api-versioning/namespaces", func(w http.ResponseWriter, r *http.Request) {
		actor, ok := resolveAdminActor(w, r, options)
		if !ok {
			return
		}
		service, ok := configuredAdminService(w, r, options)
		if !ok {
			return
		}
		var body apiversioning.CreateNamespaceAdminRequest
		if !decodeAdminJSON(w, r, &body) {
			return
		}
		namespace, err := service.CreateNamespace(r.Context(), actor, body)
		if err != nil {
			writeAdminProblem(w, r, err)
			return
		}
		writeJSON(w, http.StatusCreated, api.NewSuccessEnvelope(map[string]any{"namespace": namespace}, requestIDFromResponse(w), "v1", options.Now()))
	}))
	router.Get("/v1/admin/api-versioning/routes", registerAdminRoute(http.MethodGet, "/v1/admin/api-versioning/routes", func(w http.ResponseWriter, r *http.Request) {
		actor, ok := resolveAdminActor(w, r, options)
		if !ok {
			return
		}
		service, ok := configuredAdminService(w, r, options)
		if !ok {
			return
		}
		routes, err := service.ListRoutes(r.Context(), actor, apiversioning.RouteAdminFilter{
			NamespaceID:  r.URL.Query().Get("namespace_id"),
			Status:       r.URL.Query().Get("status"),
			RoutePattern: r.URL.Query().Get("route"),
			Method:       strings.ToUpper(r.URL.Query().Get("method")),
			APIMajor:     queryInt32(r, "api_major"),
		})
		if err != nil {
			writeAdminProblem(w, r, err)
			return
		}
		if !writeAdminReadAudit(w, r, options, routeRecords[routeKey(http.MethodGet, "/v1/admin/api-versioning/routes")], actor, "routes") {
			return
		}
		writeAdminListJSON(w, r, options, routeRecords[routeKey(http.MethodGet, "/v1/admin/api-versioning/routes")], actor, mapsFromSlice(routes))
	}))
	router.Post("/v1/admin/api-versioning/routes", registerAdminRoute(http.MethodPost, "/v1/admin/api-versioning/routes", adminMutationHandler(options, func(ctx context.Context, service apiversioning.AdminService, actor apiversioning.AdminRequestContext, body json.RawMessage) (map[string]any, error) {
		var request apiversioning.RegisterRouteAdminRequest
		if err := json.Unmarshal(body, &request); err != nil {
			return nil, adminDecodeError()
		}
		route, err := service.RegisterRoute(ctx, actor, request)
		return map[string]any{"route": route}, err
	})))
	router.Patch("/v1/admin/api-versioning/routes/{route_version_id}", registerAdminRoute(http.MethodPatch, "/v1/admin/api-versioning/routes/{route_version_id}", adminMutationHandler(options, func(ctx context.Context, service apiversioning.AdminService, actor apiversioning.AdminRequestContext, body json.RawMessage) (map[string]any, error) {
		var request apiversioning.PatchRouteAdminRequest
		if err := json.Unmarshal(body, &request); err != nil {
			return nil, adminDecodeError()
		}
		route, err := service.PatchRoute(ctx, actor, chi.URLParamFromCtx(ctx, "route_version_id"), request)
		return map[string]any{"route": route}, err
	})))
	router.Post("/v1/admin/api-versioning/routes/{route_version_id}/emergency-sunset", registerAdminRoute(http.MethodPost, "/v1/admin/api-versioning/routes/{route_version_id}/emergency-sunset", adminMutationHandler(options, func(ctx context.Context, service apiversioning.AdminService, actor apiversioning.AdminRequestContext, body json.RawMessage) (map[string]any, error) {
		var request apiversioning.PatchRouteAdminRequest
		if err := json.Unmarshal(body, &request); err != nil {
			return nil, adminDecodeError()
		}
		route, err := service.EmergencySunsetRoute(ctx, actor, chi.URLParamFromCtx(ctx, "route_version_id"), request)
		return map[string]any{"route": route}, err
	})))
	router.Get("/v1/admin/api-versioning/mobile-policies", registerAdminRoute(http.MethodGet, "/v1/admin/api-versioning/mobile-policies", func(w http.ResponseWriter, r *http.Request) {
		actor, ok := resolveAdminActor(w, r, options)
		if !ok {
			return
		}
		service, ok := configuredAdminService(w, r, options)
		if !ok {
			return
		}
		policies, err := service.ListMobilePolicies(r.Context(), actor, apiversioning.MobilePolicyAdminFilter{
			App:         r.URL.Query().Get("app"),
			Platform:    r.URL.Query().Get("platform"),
			Environment: r.URL.Query().Get("environment"),
			Status:      r.URL.Query().Get("status"),
		})
		if err != nil {
			writeAdminProblem(w, r, err)
			return
		}
		if !writeAdminReadAudit(w, r, options, routeRecords[routeKey(http.MethodGet, "/v1/admin/api-versioning/mobile-policies")], actor, "mobile_policies") {
			return
		}
		writeAdminListJSON(w, r, options, routeRecords[routeKey(http.MethodGet, "/v1/admin/api-versioning/mobile-policies")], actor, mapsFromSlice(policies))
	}))
	router.Post("/v1/admin/api-versioning/mobile-policies", registerAdminRoute(http.MethodPost, "/v1/admin/api-versioning/mobile-policies", adminMutationHandler(options, func(ctx context.Context, service apiversioning.AdminService, actor apiversioning.AdminRequestContext, body json.RawMessage) (map[string]any, error) {
		var request apiversioning.CreateMobilePolicyAdminRequest
		if err := json.Unmarshal(body, &request); err != nil {
			return nil, adminDecodeError()
		}
		policy, err := service.CreateMobilePolicy(ctx, actor, request)
		return map[string]any{"policy": policy}, err
	})))
	router.Patch("/v1/admin/api-versioning/mobile-policies/{policy_id}", registerAdminRoute(http.MethodPatch, "/v1/admin/api-versioning/mobile-policies/{policy_id}", adminMutationHandler(options, func(ctx context.Context, service apiversioning.AdminService, actor apiversioning.AdminRequestContext, body json.RawMessage) (map[string]any, error) {
		var request apiversioning.PatchMobilePolicyAdminRequest
		if err := json.Unmarshal(body, &request); err != nil {
			return nil, adminDecodeError()
		}
		policy, err := service.PatchMobilePolicy(ctx, actor, chi.URLParamFromCtx(ctx, "policy_id"), request)
		return map[string]any{"policy": policy}, err
	})))
	router.Get("/v1/admin/api-versioning/compatibility", registerAdminRoute(http.MethodGet, "/v1/admin/api-versioning/compatibility", func(w http.ResponseWriter, r *http.Request) {
		actor, ok := resolveAdminActor(w, r, options)
		if !ok {
			return
		}
		service, ok := configuredAdminService(w, r, options)
		if !ok {
			return
		}
		filter, err := compatibilityAdminFilterFromRequest(r)
		if err != nil {
			writeProblem(w, r, api.NewProblem("request.validation_failed", requestIDFromResponse(w), nil, map[string]any{"reason_code": "invalid_compatibility_window"}), nil)
			return
		}
		result, err := service.GetCompatibility(r.Context(), actor, filter)
		if err != nil {
			writeAdminProblem(w, r, err)
			return
		}
		if !writeAdminReadAudit(w, r, options, routeRecords[routeKey(http.MethodGet, "/v1/admin/api-versioning/compatibility")], actor, "compatibility") {
			return
		}
		writeAdminListJSON(w, r, options, routeRecords[routeKey(http.MethodGet, "/v1/admin/api-versioning/compatibility")], actor, mapsFromSlice(result.Buckets))
	}))
	router.Post("/v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision", registerAdminRoute(http.MethodPost, "/v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision", adminMutationHandler(options, func(ctx context.Context, service apiversioning.AdminService, actor apiversioning.AdminRequestContext, body json.RawMessage) (map[string]any, error) {
		var request apiversioning.RecordEASRolloutDecisionAdminRequest
		if err := json.Unmarshal(body, &request); err != nil {
			return nil, adminDecodeError()
		}
		result, err := service.RecordEASRolloutDecision(ctx, actor, chi.URLParamFromCtx(ctx, "rollout_id"), request)
		return map[string]any{"rollout": result.Rollout, "decision": result.Decision}, err
	})))
}

func withRouteLifecycle(record api.RouteRecord, options Options, next http.HandlerFunc) http.HandlerFunc {
	decision := lifecycleDecision(record, options)
	route := routeContext(record)
	provider := compatibilityDecisionProvider(options)
	return func(w http.ResponseWriter, r *http.Request) {
		requestRoute := route
		requestRoute.RequireMobileHeaders = requestRoute.MobileImpactRequired &&
			options.Environment == api.EnvironmentProduction &&
			!mobileContextFromQueryAllowed(requestRoute.Pattern) &&
			!authenticatedOperatorWebCompatibilityRequest(r, record)
		startedAt := time.Now()
		r, telemetryState := withStorefrontRouteTelemetryState(r)
		r = r.WithContext(authstepup.ContextWithRouteTelemetryRecorder(r.Context(), func(identity authstepup.RouteTelemetryIdentity) {
			recordStorefrontRouteAuthStepUpIdentity(telemetryState, identity)
		}))
		tracker := &statusTrackingResponseWriter{ResponseWriter: w}
		recordStorefrontRouteBoundaryTraces(w, r, record)
		recordRouteMatchTrace(w, r, requestRoute, decision)
		recordRouteLifecycleTrace(w, r, decision, clientSurfaceFromRequest(r))
		handler := apiversioning.LifecycleMiddleware(decision, func() string {
			return requestIDFromResponse(w)
		})(http.HandlerFunc(next))
		apiversioning.ProtectedRouteGuard(requestRoute, provider, func() string {
			return requestIDFromResponse(w)
		})(handler).ServeHTTP(tracker, r)
		status := tracker.status
		if status == 0 {
			status = http.StatusOK
		}
		clientSurface := clientSurfaceFromRequest(r)
		apiversioning.RecordRouteRequest(apiversioning.RouteRequestMetric{
			RoutePattern:  record.Path,
			Method:        record.Method,
			APIMajor:      record.APIMajor,
			RouteStatus:   string(decision.Status),
			ClientSurface: clientSurface,
			Outcome:       routeRequestOutcome(status),
		})
		recordStorefrontRouteTelemetry(w, r, record, decision, status, time.Since(startedAt), clientSurface, options)
		if status == http.StatusGone && decision.Status == apiversioning.RouteStatusSunset {
			apiversioning.RecordSunsetResponse(apiversioning.SunsetResponseMetric{
				RoutePattern:  record.Path,
				Method:        record.Method,
				ClientSurface: clientSurface,
			})
		}
	}
}

func authenticatedOperatorWebCompatibilityRequest(r *http.Request, record api.RouteRecord) bool {
	if r == nil {
		return false
	}
	switch record.OperationID {
	case "createAuthStepUpChallenge", "verifyAuthStepUpChallenge":
		security, ok := storefrontRouteSecurityContext(r)
		return ok &&
			security.AuthContext.ActorType == authstepup.ActorTypeTenantMember &&
			strings.TrimSpace(security.AuthContext.ClientSurface) == authstepup.OperatorWebClientSurface
	default:
		return false
	}
}

func recordStorefrontRouteTelemetry(w http.ResponseWriter, r *http.Request, record api.RouteRecord, decision apiversioning.RouteLifecycleDecision, status int, latency time.Duration, clientSurface string, options Options) {
	statusClass := storefrontStatusClass(status)
	errorCode := storefrontErrorCode(status)
	audience := valueOrNone(record.AuthAudience)
	_ = observability.RecordStorefrontMetric("storefront_api_http_requests_total", map[string]string{
		"route":        record.Path,
		"method":       strings.ToUpper(record.Method),
		"status_class": statusClass,
		"error_code":   errorCode,
		"audience":     audience,
	})
	_ = observability.RecordStorefrontHistogram("storefront_api_http_request_duration_seconds_bucket", map[string]string{
		"route":    record.Path,
		"method":   strings.ToUpper(record.Method),
		"audience": audience,
	}, latency.Seconds())
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		_ = observability.RecordStorefrontMetric("storefront_api_authz_denials_total", map[string]string{
			"route":      record.Path,
			"capability": valueOrNone(record.Capability),
			"reason":     errorCode,
		})
	}

	fields := storefrontRequestLogFields(w, r, record, decision, status, latency, clientSurface, options, errorCode)
	_ = observability.RecordStorefrontLog(fields)
	observability.RecordRuntimeTraceSpan(traceparentFromResponseOrRequest(w, r), "api.response", map[string]string{
		"request_id":   requestIDFromResponse(w),
		"status_class": statusClass,
	})
}

type storefrontRouteTelemetryStateContextKey struct{}

type storefrontRouteTelemetryState struct {
	tenantIDHash string
	actorType    string
	actorIDHash  string
	tenantID     string
	actorID      string
	security     RouteSecurityContext
	hasSecurity  bool
}

func withStorefrontRouteTelemetryState(r *http.Request) (*http.Request, *storefrontRouteTelemetryState) {
	state := &storefrontRouteTelemetryState{}
	return r.WithContext(context.WithValue(r.Context(), storefrontRouteTelemetryStateContextKey{}, state)), state
}

func ensureStorefrontRouteTelemetryState(r *http.Request) *http.Request {
	if r == nil {
		return r
	}
	if state, ok := r.Context().Value(storefrontRouteTelemetryStateContextKey{}).(*storefrontRouteTelemetryState); ok && state != nil {
		return r
	}
	r, _ = withStorefrontRouteTelemetryState(r)
	return r
}

func recordStorefrontRouteSecurityContext(r *http.Request, security RouteSecurityContext, resolvedTenantID string) {
	state, ok := r.Context().Value(storefrontRouteTelemetryStateContextKey{}).(*storefrontRouteTelemetryState)
	if !ok || state == nil {
		return
	}
	tenantID := strings.TrimSpace(resolvedTenantID)
	if tenantID == "" {
		tenantID = strings.TrimSpace(security.Actor.TenantID)
	}
	if tenantID == "" {
		tenantID = strings.TrimSpace(security.Object.TenantID)
	}
	if tenantID != "" {
		state.tenantID = tenantID
		state.tenantIDHash = observability.SafeHash(tenantID)
	}
	if actorType := strings.TrimSpace(security.Actor.Type); actorType != "" {
		state.actorType = actorType
	}
	if actorID := strings.TrimSpace(security.Actor.ID); actorID != "" {
		state.actorID = actorID
		state.actorIDHash = observability.SafeHash(actorID)
	}
	state.security = security
	state.hasSecurity = true
}

func storefrontRouteSecurityContext(r *http.Request) (RouteSecurityContext, bool) {
	if r == nil {
		return RouteSecurityContext{}, false
	}
	state, _ := r.Context().Value(storefrontRouteTelemetryStateContextKey{}).(*storefrontRouteTelemetryState)
	if state == nil || !state.hasSecurity {
		return RouteSecurityContext{}, false
	}
	return state.security, true
}

func recordStorefrontRouteAuthStepUpIdentity(state *storefrontRouteTelemetryState, identity authstepup.RouteTelemetryIdentity) {
	if state == nil {
		return
	}
	if tenantID := strings.TrimSpace(identity.TenantID); tenantID != "" {
		state.tenantIDHash = observability.SafeHash(tenantID)
	}
	if actorType := strings.TrimSpace(identity.ActorType); actorType != "" {
		state.actorType = actorType
	}
	if actorID := strings.TrimSpace(identity.ActorID); actorID != "" {
		state.actorIDHash = observability.SafeHash(actorID)
	}
}

func storefrontRouteTelemetryIdentity(r *http.Request, defaultActorType string) storefrontRouteTelemetryState {
	state, _ := r.Context().Value(storefrontRouteTelemetryStateContextKey{}).(*storefrontRouteTelemetryState)
	result := storefrontRouteTelemetryState{
		tenantIDHash: "none",
		actorType:    valueOrNone(defaultActorType),
		actorIDHash:  "none",
	}
	if state == nil {
		return result
	}
	if strings.TrimSpace(state.tenantIDHash) != "" {
		result.tenantIDHash = state.tenantIDHash
	}
	if strings.TrimSpace(state.actorType) != "" {
		result.actorType = state.actorType
	}
	if strings.TrimSpace(state.actorIDHash) != "" {
		result.actorIDHash = state.actorIDHash
	}
	return result
}

func recordStorefrontRouteBoundaryTraces(w http.ResponseWriter, r *http.Request, record api.RouteRecord) {
	traceparent := traceparentFromResponseOrRequest(w, r)
	requestID := requestIDFromResponse(w)
	observability.RecordRuntimeTraceSpan(traceparent, "api.ingress", map[string]string{
		"request_id":    requestID,
		"route_pattern": record.Path,
		"operation_id":  valueOrNone(record.OperationID),
	})
	observability.RecordRuntimeTraceSpan(traceparent, "api.schema_validate", map[string]string{
		"request_id":   requestID,
		"operation_id": valueOrNone(record.OperationID),
	})
	observability.RecordRuntimeTraceSpan(traceparent, "api.authn", map[string]string{
		"request_id": requestID,
		"auth_class": valueOrNone(record.AuthClass),
	})
	observability.RecordRuntimeTraceSpan(traceparent, "api.tenant_context", map[string]string{
		"request_id":    requestID,
		"tenant_source": valueOrNone(record.TenantSource),
	})
	observability.RecordRuntimeTraceSpan(traceparent, "api.authz", map[string]string{
		"request_id": requestID,
		"capability": valueOrNone(record.Capability),
	})
}

func storefrontRequestLogFields(w http.ResponseWriter, r *http.Request, record api.RouteRecord, decision apiversioning.RouteLifecycleDecision, status int, latency time.Duration, clientSurface string, options Options, errorCode string) map[string]string {
	now := time.Now().UTC()
	if options.Now != nil {
		now = options.Now().UTC()
	}
	mobile := storefrontMobileLogFields(r)
	idempotencyKeyHash := "none"
	if key := strings.TrimSpace(r.Header.Get(idempotency.Header)); key != "" {
		idempotencyKeyHash = observability.SafeHash(key)
	}
	identity := storefrontRouteTelemetryIdentity(r, record.AuthAudience)
	routeStatus := string(decision.Status)
	if routeStatus == "" {
		routeStatus = valueOrNone(record.LifecycleStatus)
	}
	return map[string]string{
		"timestamp":                 now.Format(time.RFC3339),
		"level":                     "info",
		"service":                   "core",
		"environment":               valueOrNone(options.Environment),
		"request_id":                requestIDFromResponse(w),
		"trace_id":                  traceparentFromResponseOrRequest(w, r),
		"method":                    strings.ToUpper(record.Method),
		"route_pattern":             record.Path,
		"api_major":                 strconv.Itoa(record.APIMajor),
		"schema_version":            valueOrNone(record.SchemaVersion),
		"route_status":              routeStatus,
		"client_surface":            clientSurface,
		"app":                       mobile["app"],
		"platform":                  mobile["platform"],
		"native_version_bucket":     mobile["native_version_bucket"],
		"runtime_version_bucket":    mobile["runtime_version_bucket"],
		"api_client_version_bucket": mobile["api_client_version_bucket"],
		"compatibility_decision":    storefrontCompatibilityDecision(status),
		"policy_id":                 "none",
		"operation_id":              valueOrNone(record.OperationID),
		"tenant_id_hash":            identity.tenantIDHash,
		"actor_type":                identity.actorType,
		"actor_id_hash":             identity.actorIDHash,
		"status":                    strconv.Itoa(status),
		"error_code":                errorCode,
		"latency_ms":                strconv.FormatInt(maxInt64(0, latency.Milliseconds()), 10),
		"idempotency_scope":         valueOrNone(record.IdempotencyScope),
		"idempotency_key_hash":      idempotencyKeyHash,
		"rate_limit_policy":         valueOrNone(record.RateLimitPolicyKey),
		"audit_event":               valueOrNone(record.AuditEvent),
	}
}

func storefrontMobileLogFields(r *http.Request) map[string]string {
	result := map[string]string{
		"app":                       "none",
		"platform":                  "none",
		"native_version_bucket":     "none",
		"runtime_version_bucket":    "none",
		"api_client_version_bucket": "none",
	}
	mobile, present, err := apiversioning.ParseMobileHeaders(r.Header)
	if err != nil {
		result["app"] = "invalid"
		result["platform"] = "invalid"
		result["native_version_bucket"] = "invalid"
		result["runtime_version_bucket"] = "invalid"
		result["api_client_version_bucket"] = "invalid"
		return result
	}
	if !present {
		return result
	}
	for key, value := range mobile.SafeLogFields() {
		if _, ok := result[key]; ok && strings.TrimSpace(value) != "" {
			result[key] = value
		}
	}
	return result
}

func storefrontStatusClass(status int) string {
	if status < 100 {
		return "unknown"
	}
	return strconv.Itoa(status/100) + "xx"
}

func storefrontErrorCode(status int) string {
	switch {
	case status < 400:
		return "none"
	case status == http.StatusTooManyRequests:
		return "rate.limit_exceeded"
	case status >= 500:
		return "system.internal"
	default:
		return "request.failed"
	}
}

func storefrontCompatibilityDecision(status int) string {
	if status >= 400 {
		return "blocked"
	}
	return string(apiversioning.DecisionAllow)
}

func valueOrNone(value string) string {
	if strings.TrimSpace(value) == "" {
		return "none"
	}
	return value
}

func maxInt64(left, right int64) int64 {
	if left > right {
		return left
	}
	return right
}

func mobileContextFromQueryAllowed(routePattern string) bool {
	switch routePattern {
	case "/v1/_meta/version-policy", "/v1/_meta/support/blocked-client":
		return true
	default:
		return false
	}
}

func withRouteIdempotency(record api.RouteRecord, options Options, next http.HandlerFunc) http.HandlerFunc {
	if strings.TrimSpace(record.IdempotencyScope) == "" {
		return next
	}
	handler := idempotency.Middleware(idempotency.MiddlewareConfig{
		Store:              options.IdempotencyStore,
		Scope:              record.IdempotencyScope,
		OperationID:        record.OperationID,
		TenantID:           coredb.PlatformTenantID,
		ActorID:            "anonymous-auth-client",
		ActorType:          "anonymous",
		Identity:           routeIdempotencyIdentity(record),
		TTL:                10 * time.Minute,
		AuditWriter:        options.IdempotencyAuditWriter,
		ReplayEvidenceHash: routeReplayEvidenceHash(record),
		ReplayHeaders:      routeIdempotencyReplayHeaders(record),
		CanonicalizeBody:   routeIdempotencyBodyCanonicalizer(record),
		MaxBodyBytes:       routeIdempotencyMaxBodyBytes(record),
	}, http.HandlerFunc(next))
	return handler.ServeHTTP
}

func routeIdempotencyReplayHeaders(record api.RouteRecord) func(idempotency.Record) http.Header {
	if record.IdempotencyStrategy != api.IdempotencyStrategyStoredResponse {
		return nil
	}
	return func(stored idempotency.Record) http.Header {
		contentType := "application/json"
		if stored.ResponseStatus >= http.StatusBadRequest {
			contentType = api.ProblemContentType
		}
		return http.Header{
			"Cache-Control": []string{"no-store"},
			"Content-Type":  []string{contentType},
		}
	}
}

func withDurableRouteIdempotency(record api.RouteRecord, options Options, next http.HandlerFunc) http.HandlerFunc {
	if strings.TrimSpace(record.IdempotencyScope) == "" {
		return next
	}
	return withRouteIdempotency(record, options, next)
}

func withAdminDurableRouteIdempotency(record api.RouteRecord, options Options, next http.HandlerFunc) http.HandlerFunc {
	if strings.TrimSpace(record.IdempotencyScope) == "" {
		return next
	}
	handler := idempotency.Middleware(idempotency.MiddlewareConfig{
		Store:              options.IdempotencyStore,
		Scope:              record.IdempotencyScope,
		OperationID:        record.OperationID,
		TenantID:           coredb.PlatformTenantID,
		ActorID:            "unknown-admin-actor",
		ActorType:          apiversioning.ActorTypeHuman,
		Identity:           adminRouteIdempotencyIdentity,
		TTL:                10 * time.Minute,
		AuditWriter:        options.IdempotencyAuditWriter,
		ReplayEvidenceHash: routeReplayEvidenceHash(record),
		MaxBodyBytes:       routeIdempotencyMaxBodyBytes(record),
	}, http.HandlerFunc(next))
	return handler.ServeHTTP
}

func routeIdempotencyMaxBodyBytes(record api.RouteRecord) int64 {
	if record.Method == http.MethodPost && record.Path == "/v1/internal/catalog/publish" {
		return catalog.PublishApplyMaxBodyBytes
	}
	if record.Method == http.MethodPost && record.Path == "/v1/operator/catalog/listings/{listing_id}/visibility" {
		return catalog.VisibilityMaxBodyBytes
	}
	return 0
}

func adminRouteIdempotencyIdentity(r *http.Request) idempotency.Identity {
	actor, ok := adminActorFromRequest(r)
	if !ok {
		return idempotency.Identity{}
	}
	actorID := strings.TrimSpace(actor.ActorID)
	if actorID == "" {
		actorID = "unknown-admin-actor"
	}
	actorType := strings.TrimSpace(actor.ActorType)
	if actorType == "" {
		actorType = apiversioning.ActorTypeHuman
	}
	return idempotency.Identity{
		TenantID:  coredb.PlatformTenantID,
		ActorID:   actorID,
		ActorType: actorType,
	}
}

func requireRouteIdempotencyKey(record api.RouteRecord, next http.HandlerFunc) http.HandlerFunc {
	if strings.TrimSpace(record.IdempotencyScope) == "" {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if err := idempotency.ValidateKey(r.Header.Get(idempotency.Header)); err != nil {
			writeProblem(w, r, api.NewProblem(err.Error(), requestIDFromResponse(w), nil, nil), nil)
			return
		}
		next(w, r)
	}
}

func withRouteRateLimit(record api.RouteRecord, options Options, limiter *ratelimit.Limiter, bucketKey func(*http.Request) string, next http.HandlerFunc) http.HandlerFunc {
	if !runtimeRouteRequiresRateLimit(record) {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		policy, ok := routeRateLimitPolicyForRequest(record, options, r)
		if !ok {
			writeProblem(w, r, api.NewProblem("system.internal", requestIDFromResponse(w), nil, map[string]any{"rate_limit_policy": record.RateLimitPolicyKey}), nil)
			return
		}
		key := clientIP(r.RemoteAddr) + ":" + record.Path
		if bucketKey != nil {
			key = bucketKey(r)
		}
		if !enforceRouteRateLimit(w, r, limiter, policy, key, record, options.IdempotencyAuditWriter) {
			return
		}
		next(w, r)
	}
}

func routeRateLimitPolicy(record api.RouteRecord, _ Options) (ratelimit.Policy, bool) {
	policy, ok := committedRuntimeRateLimitPolicy(record.RateLimitPolicyKey)
	if !ok {
		return ratelimit.Policy{}, false
	}
	return policy, true
}

func routeRateLimitPolicyForRequest(record api.RouteRecord, options Options, r *http.Request) (ratelimit.Policy, bool) {
	policy, ok := routeRateLimitPolicy(record, options)
	if !ok {
		return ratelimit.Policy{}, false
	}
	if policy.WindowSeconds <= 0 && strings.TrimSpace(policy.WindowSource) != "" {
		policy.WindowSeconds = committedDynamicRateLimitWindowSeconds(policy.WindowSource)
	}
	return policy, true
}

func committedDynamicRateLimitWindowSeconds(source string) int {
	switch strings.TrimSpace(source) {
	case "proof_flow_ttl", "challenge_ttl":
		return 300
	default:
		return 0
	}
}

var (
	committedRuntimeRateLimitConfigOnce sync.Once
	committedRuntimeRateLimitConfig     ratelimit.Config
	committedRuntimeRateLimitConfigErr  error
)

func committedRuntimeRateLimitPolicy(key string) (ratelimit.Policy, bool) {
	committedRuntimeRateLimitConfigOnce.Do(func() {
		committedRuntimeRateLimitConfig, committedRuntimeRateLimitConfigErr = ratelimit.LoadDefaultConfig()
	})
	if committedRuntimeRateLimitConfigErr != nil {
		return ratelimit.Policy{}, false
	}
	return committedRuntimeRateLimitConfig.ByKey(key)
}

func enforceRouteRateLimit(w http.ResponseWriter, r *http.Request, limiter *ratelimit.Limiter, policy ratelimit.Policy, bucketKey string, record api.RouteRecord, writer audit.Writer) bool {
	if limiter == nil {
		recordRateLimitDependency(record, false)
		writeProblem(w, r, api.NewProblem("system.internal", requestIDFromResponse(w), nil, nil), nil)
		return false
	}
	if strings.TrimSpace(bucketKey) == "" || policy.Window() <= 0 {
		recordRateLimitDependency(record, false)
		applyFailedClosedRateLimitHeaders(w, policy, r)
		if err := writeRateLimitAudit(r, record, policy, writer); err != nil {
			writeProblem(w, r, api.NewProblem("system.internal", requestIDFromResponse(w), nil, nil), nil)
			return false
		}
		writeProblem(w, r, api.NewProblem(policy.ExceededProblemCode(), requestIDFromResponse(w), nil, ratelimit.ProblemMeta(policy)), nil)
		return false
	}
	recordRateLimitDependency(record, true)
	allowed, remaining, resetAt := limiter.Allow(policy, bucketKey)
	ratelimit.ApplyHeaders(w.Header(), policy, remaining, resetAt)
	if allowed {
		return true
	}
	_ = observability.RecordStorefrontMetric("storefront_api_rate_limited_total", map[string]string{
		"route":  record.Path,
		"policy": valueOrNone(policy.PolicyKey),
	})
	now := time.Now().UTC()
	if limiter.Now != nil {
		now = limiter.Now().UTC()
	}
	w.Header().Set("Retry-After", strconv.Itoa(routeRateLimitRetryAfterSeconds(policy, resetAt, now)))
	if err := writeRateLimitAudit(r, record, policy, writer); err != nil {
		writeProblem(w, r, api.NewProblem("system.internal", requestIDFromResponse(w), nil, nil), nil)
		return false
	}
	writeProblem(w, r, api.NewProblem(policy.ExceededProblemCode(), requestIDFromResponse(w), nil, ratelimit.ProblemMeta(policy)), nil)
	return false
}

func applyFailedClosedRateLimitHeaders(w http.ResponseWriter, policy ratelimit.Policy, r *http.Request) {
	now := time.Now().UTC()
	resetAt := now.Add(time.Second)
	if policy.RetryAfterCapSeconds > 0 {
		resetAt = now.Add(time.Duration(policy.RetryAfterCapSeconds) * time.Second)
	}
	ratelimit.ApplyHeaders(w.Header(), policy, 0, resetAt)
	w.Header().Set("Retry-After", strconv.Itoa(routeRateLimitRetryAfterSeconds(policy, resetAt, now)))
	if r != nil && strings.TrimSpace(r.Header.Get(api.RequestIDHeader)) != "" {
		w.Header().Set(api.RequestIDHeader, r.Header.Get(api.RequestIDHeader))
	}
}

func recordRateLimitDependency(record api.RouteRecord, up bool) {
	value := 0.0
	if up {
		value = 1.0
	}
	_ = observability.RecordStorefrontGauge("storefront_api_rate_limit_dependency_up", map[string]string{
		"traffic_class": rateLimitTrafficClass(record),
	}, value)
}

func rateLimitTrafficClass(record api.RouteRecord) string {
	switch {
	case strings.HasPrefix(record.Path, "/v1/auth/"):
		return "auth"
	case strings.HasPrefix(record.Path, "/v1/admin/"):
		return "admin"
	case strings.HasPrefix(record.Path, "/v1/webhooks/"):
		return "provider_webhook"
	default:
		return "low_risk_read"
	}
}

func routeRateLimitRetryAfterSeconds(policy ratelimit.Policy, resetAt time.Time, now time.Time) int {
	seconds := int(math.Ceil(resetAt.Sub(now).Seconds()))
	if seconds < 1 {
		seconds = 1
	}
	if policy.RetryAfterCapSeconds > 0 && seconds > policy.RetryAfterCapSeconds {
		return policy.RetryAfterCapSeconds
	}
	return seconds
}

func routeRateLimitBucketKey(policy ratelimit.Policy, record api.RouteRecord, r *http.Request) string {
	route := record.Method + ":" + record.Path
	switch policy.BucketKeyTemplate {
	case "phone_hmac:purpose":
		fields := requestJSONFields(r, "phone_e164", "purpose")
		return audit.HashValue("rate_limit_phone", valueOrUnknown(fields["phone_e164"], "unknown_phone")) + ":" + valueOrUnknown(fields["purpose"], "unknown_purpose") + ":" + route
	case "kratos_session_id_hash":
		return audit.HashValue("rate_limit_kratos_session", valueOrUnknown(authSessionEvidenceMaterial(r), "unknown_session")) + ":" + route
	case "kratos_flow_ref_hash":
		fields := requestJSONFields(r, "proof_flow_ref", "kratos_flow_ref_hash", "otp_challenge_id")
		material := valueOrUnknown(
			fields["kratos_flow_ref_hash"],
			valueOrUnknown(fields["proof_flow_ref"], fields["otp_challenge_id"]),
		)
		if strings.TrimSpace(material) == "" {
			return ""
		}
		return audit.HashValue("rate_limit_kratos_flow_ref", material) + ":" + route
	case "actor_id:action_key":
		fields := requestJSONFields(r, "action_key")
		return audit.HashValue("rate_limit_actor", valueOrUnknown(authSessionEvidenceMaterial(r), "unknown_actor")) + ":" + valueOrUnknown(fields["action_key"], "unknown_action") + ":" + route
	case "target_hash:action_key":
		fields := requestJSONFields(r, "target_hash", "action_key")
		return valueOrUnknown(fields["target_hash"], "unknown_target") + ":" + valueOrUnknown(fields["action_key"], "unknown_action") + ":" + route
	case "challenge_id":
		return valueOrUnknown(chi.URLParam(r, "challenge_id"), "unknown_challenge") + ":" + route
	case "case_id":
		return valueOrUnknown(chi.URLParam(r, "case_id"), "unknown_case") + ":" + route
	case "actor_id:support_case_id":
		actorID := ""
		if security, ok := storefrontRouteSecurityContext(r); ok {
			actorID = strings.TrimSpace(security.Actor.ID)
		}
		if actorID == "" {
			actorID = authSessionEvidenceMaterial(r)
		}
		supportCaseID := strings.TrimSpace(r.URL.Query().Get("case_id"))
		if supportCaseID == "" {
			supportCaseID = strings.TrimSpace(r.Header.Get(sourcetruth.DiagnosticsSupportCaseIDHeader))
		}
		if supportCaseID == "" {
			supportCaseID = strings.TrimSpace(chi.URLParam(r, "case_id"))
		}
		return audit.HashValue("rate_limit_actor", valueOrUnknown(actorID, "unknown_actor")) + ":" +
			audit.HashValue("rate_limit_support_case", valueOrUnknown(supportCaseID, "unknown_case")) + ":" +
			route
	case "actor:tenant:route":
		actorID := ""
		tenantID := ""
		if security, ok := storefrontRouteSecurityContext(r); ok {
			actorID = strings.TrimSpace(security.Actor.ID)
			tenantID = firstRouteAuditValue(
				security.TenantInput.AuthenticatedTenantID,
				security.Actor.TenantID,
				security.Object.TenantID,
			)
		}
		if actorID == "" {
			actorID = authSessionEvidenceMaterial(r)
		}
		if tenantID == "" {
			tenantID = firstRouteAuditValue(
				strings.TrimSpace(r.Header.Get("X-Zapna-Tenant-ID")),
				strings.TrimSpace(r.URL.Query().Get("tenant_id")),
			)
		}
		if tenantID == "" {
			return ""
		}
		return audit.HashValue("rate_limit_actor", valueOrUnknown(actorID, "unknown_actor")) + ":" +
			audit.HashValue("rate_limit_tenant", valueOrUnknown(tenantID, "unknown_tenant")) + ":" +
			route
	}
	authorization := strings.TrimSpace(r.Header.Get("Authorization"))
	session := strings.TrimSpace(r.Header.Get("Cookie")) + "\x00" + strings.TrimSpace(r.Header.Get("X-Kratos-Session"))
	if authorization != "" || strings.Trim(session, "\x00") != "" {
		return audit.HashValue("rate_limit_actor", authorization+"\x00"+session) + ":" + route
	}
	return clientIP(r.RemoteAddr) + ":" + route
}

func requestJSONFields(r *http.Request, names ...string) map[string]string {
	result := map[string]string{}
	if r == nil || r.Body == nil {
		return result
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, idempotency.DefaultMaxRequestBodyBytes+1))
	_ = r.Body.Close()
	r.Body = io.NopCloser(bytes.NewReader(body))
	if err != nil {
		return result
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return result
	}
	for _, name := range names {
		if value, ok := payload[name].(string); ok {
			result[name] = strings.TrimSpace(value)
		}
	}
	return result
}

func valueOrUnknown(value string, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	return value
}

func writeRateLimitAudit(r *http.Request, record api.RouteRecord, policy ratelimit.Policy, writer audit.Writer) error {
	failClosed := rateLimitAuditFailClosed(record, policy)
	startedAt := time.Now()
	defer func() { recordStorefrontAuditDuration("rate_limit", time.Since(startedAt)) }()
	observability.RecordRuntimeTraceSpan(r.Header.Get(api.TraceparentHeader), "api.audit_write", map[string]string{
		"request_id":  r.Header.Get(api.RequestIDHeader),
		"audit_event": "rate_limit.exceeded",
	})
	if writer == nil && failClosed {
		err := audit.RequiredWrite(r.Context(), writer, audit.Entry{
			TenantID:          coredb.PlatformTenantID,
			RequestID:         r.Header.Get(api.RequestIDHeader),
			ActorType:         "rate_limited_client",
			ActorID:           "unknown",
			Capability:        record.Capability,
			Action:            "rate_limit.exceeded",
			TargetType:        "api_route",
			TargetID:          record.OperationID,
			Decision:          "deny",
			Reason:            policy.ExceededProblemCode(),
			RetentionClass:    audit.RetentionClassSecurity,
			OperationID:       record.OperationID,
			HighRiskAbortable: true,
			CreatedAt:         time.Now().UTC(),
		})
		recordStorefrontAuditResult("rate_limit", err, true)
		return err
	}
	if writer == nil {
		return nil
	}
	ipHash, userAgentHash, deviceHash := audit.SafeRequestFacts(clientIP(r.RemoteAddr), r.UserAgent(), r.Header.Get("X-Zapna-Device-ID"))
	actorMaterial := strings.TrimSpace(r.Header.Get("Authorization")) + "\x00" +
		strings.TrimSpace(r.Header.Get("Cookie")) + "\x00" +
		strings.TrimSpace(r.Header.Get("X-Kratos-Session"))
	actorID := "anonymous"
	if strings.Trim(actorMaterial, "\x00") != "" {
		actorID = audit.HashValue("rate_limit_actor", actorMaterial)
	}
	err := audit.RequiredWrite(r.Context(), writer, audit.Entry{
		TenantID:          coredb.PlatformTenantID,
		RequestID:         r.Header.Get(api.RequestIDHeader),
		ActorType:         "rate_limited_client",
		ActorID:           actorID,
		Capability:        record.Capability,
		Action:            "rate_limit.exceeded",
		TargetType:        "api_route",
		TargetID:          record.OperationID,
		Decision:          "deny",
		Reason:            policy.ExceededProblemCode(),
		RetentionClass:    audit.RetentionClassSecurity,
		OperationID:       record.OperationID,
		IPHash:            ipHash,
		UserAgentHash:     userAgentHash,
		DeviceHash:        deviceHash,
		HighRiskAbortable: failClosed,
		SafeDiff: map[string]any{
			"rate_limit_policy":         policy.PolicyKey,
			"rate_limit_policy_version": policy.PolicyVersion,
			"route_pattern":             record.Path,
			"method":                    record.Method,
			"problem_code":              policy.ExceededProblemCode(),
		},
		CreatedAt: time.Now().UTC(),
	})
	recordStorefrontAuditResult("rate_limit", err, failClosed)
	return err
}

func recordStorefrontAuditDuration(eventClass string, duration time.Duration) {
	_ = observability.RecordStorefrontHistogram("storefront_api_audit_write_duration_seconds_bucket", map[string]string{
		"event_class": valueOrNone(eventClass),
	}, duration.Seconds())
}

func recordStorefrontAuditResult(eventClass string, err error, highRisk bool) {
	risk := "standard"
	if highRisk {
		risk = "high"
	}
	_ = observability.RecordStorefrontMetric("storefront_api_audit_events_total", map[string]string{
		"event_class": valueOrNone(eventClass),
		"risk":        risk,
	})
	if err != nil {
		_ = observability.RecordStorefrontMetric("storefront_api_audit_write_failures_total", map[string]string{
			"event_class": valueOrNone(eventClass),
		})
	}
}

func recordOpenAPIAccess(options Options, outcome string) {
	_ = observability.RecordStorefrontMetric("storefront_api_openapi_access_total", map[string]string{
		"environment": valueOrNone(options.Environment),
		"listener":    valueOrNone(options.Listener),
		"outcome":     valueOrNone(outcome),
	})
}

func rateLimitAuditFailClosed(record api.RouteRecord, policy ratelimit.Policy) bool {
	return strings.HasPrefix(policy.PolicyKey, "auth.") ||
		strings.HasPrefix(record.OperationID, "sendAuth") ||
		strings.HasPrefix(record.OperationID, "verifyAuth") ||
		strings.Contains(record.Capability, "auth.")
}

func routeReplayEvidenceHash(record api.RouteRecord) func(*http.Request, []byte) string {
	if strings.TrimSpace(record.IdempotencyScope) == "" {
		return nil
	}
	return func(r *http.Request, _ []byte) string {
		material := idempotencyEvidenceMaterial(r)
		if objectMaterial := routeReplayObjectEvidenceMaterial(r, record); objectMaterial != "" {
			material += "\x00route-object\x00" + objectMaterial
		}
		if material == "" {
			return ""
		}
		sum := sha256.Sum256([]byte("route-idempotency-evidence-v1\x00" + record.OperationID + "\x00" + material))
		return "sha256:" + hex.EncodeToString(sum[:])
	}
}

func routeReplayObjectEvidenceMaterial(r *http.Request, record api.RouteRecord) string {
	if !runtimeRouteRequiresObjectAuthorization(record) {
		return ""
	}
	security, ok := storefrontRouteSecurityContext(r)
	if !ok {
		return ""
	}
	object := security.Object
	return strings.Join([]string{
		object.Type,
		object.ID,
		object.TenantID,
		object.StoreID,
		object.OutletID,
		object.SupportCaseID,
		object.OwnerActorID,
		object.AssignedActorID,
		strconv.FormatBool(object.Exists),
		strconv.FormatBool(object.SoftDeleted),
	}, "\x00")
}

func routeIdempotencyBodyCanonicalizer(record api.RouteRecord) func([]byte) ([]byte, error) {
	if record.Method != http.MethodPost || record.Path != "/v1/operator/catalog/listings/{listing_id}/visibility" {
		return nil
	}
	return func(body []byte) ([]byte, error) {
		var payload map[string]json.RawMessage
		if err := json.Unmarshal(body, &payload); err != nil {
			return nil, err
		}
		delete(payload, "idempotency_key_hash")
		return json.Marshal(payload)
	}
}

func routeIdempotencyIdentity(record api.RouteRecord) func(*http.Request) idempotency.Identity {
	if strings.TrimSpace(record.IdempotencyScope) == "" {
		return nil
	}
	return func(r *http.Request) idempotency.Identity {
		if state, ok := r.Context().Value(storefrontRouteTelemetryStateContextKey{}).(*storefrontRouteTelemetryState); ok && state != nil {
			if strings.TrimSpace(state.tenantID) != "" && strings.TrimSpace(state.actorID) != "" {
				return idempotency.Identity{
					TenantID:  state.tenantID,
					ActorID:   state.actorID,
					ActorType: valueOrUnknown(state.actorType, "authenticated_client"),
				}
			}
		}
		material := idempotencyEvidenceMaterial(r)
		if material == "" {
			return idempotency.Identity{}
		}
		return idempotency.Identity{
			TenantID:  coredb.PlatformTenantID,
			ActorID:   audit.HashValue("idempotency_actor", material),
			ActorType: "authenticated_client",
		}
	}
}

func idempotencyEvidenceMaterial(r *http.Request) string {
	if r == nil {
		return ""
	}
	values := []string{
		strings.TrimSpace(r.Header.Get("Authorization")),
		strings.TrimSpace(r.Header.Get("Cookie")),
		strings.TrimSpace(r.Header.Get("X-Kratos-Session")),
		strings.TrimSpace(r.Header.Get("X-Step-Up-Token")),
		strings.TrimSpace(r.Header.Get("X-Zapna-Tenant-ID")),
	}
	material := strings.Join(values, "\x00")
	if strings.Trim(material, "\x00") == "" {
		return ""
	}
	return material
}

func authSessionEvidenceMaterial(r *http.Request) string {
	material := idempotencyEvidenceMaterial(r)
	if material != "" {
		return material
	}
	return clientIP(r.RemoteAddr)
}

func compatibilityDecisionProvider(options Options) apiversioning.CompatibilityDecisionProvider {
	return func(r *http.Request, route apiversioning.RouteContext) (apiversioning.CompatibilityDecision, error) {
		mobile, _, err := apiversioning.ParseMobileHeaders(r.Header)
		if err != nil {
			return apiversioning.CompatibilityDecision{}, err
		}
		now := time.Now().UTC()
		if options.Now != nil {
			now = options.Now()
		}
		killSwitch := killSwitchBlocked(options, r, mobile, route)
		state, err := resolveCompatibilityState(r.Context(), options, mobile, route, killSwitch || route.Status == apiversioning.RouteStatusSunset)
		if err != nil {
			apiversioning.RecordCompatibilityDecisionServiceUp(false)
			return apiversioning.CompatibilityDecision{}, err
		}
		decision, err := apiversioning.EvaluateCompatibility(apiversioning.CompatibilityInput{
			Mobile:            mobile,
			Policy:            state.Policy,
			Route:             &route,
			RouteMinimums:     state.RouteMinimums,
			Environment:       compatibilityEnvironment(options.Environment),
			Registered:        state.Registered,
			KillSwitchBlocked: killSwitch,
			Now:               now,
		})
		if err != nil {
			apiversioning.RecordCompatibilityDecisionServiceUp(false)
			return apiversioning.CompatibilityDecision{}, err
		}
		recordCompatibilityDecisionTrace(r, route, decision)
		apiversioning.RecordCompatibilityDecisionServiceUp(true)
		recordCompatibilityTelemetry(r, options, mobile, route, decision, apiversioning.CompatibilityCohortActiveInstall)
		recordCompatibilityTelemetry(r, options, mobile, route, decision, apiversioning.CompatibilityCohortRouteRequest)
		return decision, nil
	}
}

func resolveCompatibilityState(ctx context.Context, options Options, mobile apiversioning.MobileHeaders, route apiversioning.RouteContext, skipLookup bool) (apiversioning.CompatibilityState, error) {
	environment := compatibilityEnvironment(options.Environment)
	if skipLookup {
		return compatibilityStateFromStaticOptions(options, mobile, environment), nil
	}
	if options.CompatibilityStateResolver != nil {
		return options.CompatibilityStateResolver.ResolveCompatibilityState(ctx, mobile, route, environment)
	}
	if options.CompatibilityPolicy != nil {
		return compatibilityStateFromStaticOptions(options, mobile, environment), nil
	}
	if environment == apiversioning.EnvironmentProduction {
		return apiversioning.CompatibilityState{}, apiversioning.ErrCompatibilityStateUnavailable
	}
	defaultPolicy := apiversioning.DefaultCompatibilityPolicy(mobile.App, mobile.Platform)
	return apiversioning.CompatibilityState{
		Policy:     &defaultPolicy,
		Registered: mobileSurfaceRegistered(options, mobile),
	}, nil
}

func compatibilityStateFromStaticOptions(options Options, mobile apiversioning.MobileHeaders, environment string) apiversioning.CompatibilityState {
	registered := mobileSurfaceRegistered(options, mobile)
	if options.CompatibilityPolicy == nil && environment == apiversioning.EnvironmentProduction {
		registered = false
	}
	return apiversioning.CompatibilityState{
		Policy:     options.CompatibilityPolicy,
		Registered: registered,
	}
}

func recordRouteMatchTrace(w http.ResponseWriter, r *http.Request, route apiversioning.RouteContext, decision apiversioning.RouteLifecycleDecision) {
	observability.RecordRuntimeTraceSpan(traceparentFromResponseOrRequest(w, r), "api.versioning.route.match", map[string]string{
		"request_id":    requestIDFromResponse(w),
		"route_pattern": route.Pattern,
		"method":        route.Method,
		"api_major":     strconv.Itoa(decision.APIMajor),
	})
}

func recordRouteLifecycleTrace(w http.ResponseWriter, r *http.Request, decision apiversioning.RouteLifecycleDecision, clientSurface string) {
	switch decision.Status {
	case apiversioning.RouteStatusDeprecated:
		observability.RecordRuntimeTraceSpan(traceparentFromResponseOrRequest(w, r), "api.versioning.deprecation.headers", map[string]string{
			"request_id":    requestIDFromResponse(w),
			"route_pattern": decision.RoutePattern,
			"method":        decision.Method,
			"api_major":     strconv.Itoa(decision.APIMajor),
		})
	case apiversioning.RouteStatusSunset:
		observability.RecordRuntimeTraceSpan(traceparentFromResponseOrRequest(w, r), "api.versioning.route.sunset", map[string]string{
			"request_id":     requestIDFromResponse(w),
			"route_pattern":  decision.RoutePattern,
			"method":         decision.Method,
			"client_surface": clientSurface,
		})
	}
}

func recordCompatibilityDecisionTrace(r *http.Request, route apiversioning.RouteContext, decision apiversioning.CompatibilityDecision) {
	mobile := decision.Mobile
	observability.RecordRuntimeTraceSpan(r.Header.Get(api.TraceparentHeader), "api.versioning.compatibility.decision", map[string]string{
		"request_id":                r.Header.Get(api.RequestIDHeader),
		"route_pattern":             route.Pattern,
		"app":                       mobile.App,
		"platform":                  mobile.Platform,
		"native_version_bucket":     apiversioning.BucketSemVer(mobile.NativeVersion),
		"api_client_version_bucket": apiversioning.BucketSemVer(mobile.APIClientVersion),
		"decision":                  string(decision.Decision),
	})
}

func traceparentFromResponseOrRequest(w http.ResponseWriter, r *http.Request) string {
	if value := strings.TrimSpace(w.Header().Get(api.TraceparentHeader)); value != "" {
		return value
	}
	return r.Header.Get(api.TraceparentHeader)
}

func recordCompatibilityTelemetry(r *http.Request, options Options, mobile apiversioning.MobileHeaders, route apiversioning.RouteContext, decision apiversioning.CompatibilityDecision, cohortType string) {
	if options.CompatibilityTelemetry == nil || mobile.App == "" || mobile.Platform == "" {
		return
	}
	requestCount := int64(1)
	unsupported := isUnsupportedCompatibilityDecision(decision.Decision)
	_ = options.CompatibilityTelemetry.RecordRawCompatibilityObservation(r.Context(), apiversioning.RawCompatibilityObservation{
		ObservedAt:        options.Now(),
		InstallID:         mobile.InstallID,
		App:               mobile.App,
		Platform:          mobile.Platform,
		NativeVersion:     mobile.NativeVersion,
		RuntimeVersion:    mobile.RuntimeVersion,
		APIClientVersion:  mobile.APIClientVersion,
		UpdateChannel:     mobile.UpdateChannel,
		RoutePattern:      route.Pattern,
		Method:            route.Method,
		Decision:          string(decision.Decision),
		CohortType:        cohortType,
		RequestCount:      requestCount,
		UnsupportedClient: unsupported,
	})
}

func isUnsupportedCompatibilityDecision(kind apiversioning.CompatibilityDecisionKind) bool {
	switch kind {
	case apiversioning.DecisionForceUpgrade, apiversioning.DecisionRuntimeBlocked, apiversioning.DecisionUnsupportedAPIClient, apiversioning.DecisionRouteSunset:
		return true
	default:
		return false
	}
}

func mobileSurfaceRegistered(options Options, mobile apiversioning.MobileHeaders) bool {
	environment := compatibilityEnvironment(options.Environment)
	if options.MobileSurfaceRegistered != nil {
		return options.MobileSurfaceRegistered(mobile, environment)
	}
	return apiversioning.DefaultMobileSurfaceRegistered(mobile, environment)
}

func killSwitchBlocked(options Options, r *http.Request, mobile apiversioning.MobileHeaders, route apiversioning.RouteContext) bool {
	if options.MobileKillSwitch == nil {
		return false
	}
	return options.MobileKillSwitch(r, mobile, route)
}

func routeContext(record api.RouteRecord) apiversioning.RouteContext {
	return apiversioning.RouteContext{
		Pattern:              record.Path,
		Method:               record.Method,
		Status:               apiversioning.RouteLifecycleStatus(record.LifecycleStatus),
		APIMajor:             record.APIMajor,
		SchemaVersion:        record.SchemaVersion,
		ReplacementRoute:     record.ReplacementRoute,
		MigrationDocURL:      record.MigrationDocURL,
		ForceUpgradeAllowed:  record.ForceUpgradeAllowed,
		KillSwitchAllowed:    record.KillSwitchAllowed,
		MobileImpactRequired: record.MobileImpactRequired,
	}
}

func compatibilityEnvironment(environment string) string {
	switch environment {
	case api.EnvironmentProduction:
		return apiversioning.EnvironmentProduction
	case api.EnvironmentStaging:
		return apiversioning.EnvironmentStaging
	case api.EnvironmentCI:
		return apiversioning.EnvironmentCI
	default:
		return apiversioning.EnvironmentLocal
	}
}

func lifecycleDecision(record api.RouteRecord, options Options) apiversioning.RouteLifecycleDecision {
	key := routeKey(record.Method, record.Path)
	if override, ok := options.RouteLifecycleOverrides[key]; ok {
		return override
	}
	return apiversioning.RouteLifecycleDecision{
		RoutePattern:     record.Path,
		Method:           record.Method,
		APIMajor:         record.APIMajor,
		SchemaVersion:    record.SchemaVersion,
		Status:           apiversioning.RouteLifecycleStatus(record.LifecycleStatus),
		DeprecatedAt:     record.DeprecatedAt,
		SunsetAt:         record.SunsetAt,
		ReplacementRoute: record.ReplacementRoute,
		MigrationDocURL:  record.MigrationDocURL,
	}
}

func routeRecordsByKey(recordsList []api.RouteRecord) map[string]api.RouteRecord {
	records := map[string]api.RouteRecord{}
	for _, record := range recordsList {
		records[routeKey(record.Method, record.Path)] = record
	}
	return records
}

func routeKey(method, path string) string {
	return strings.ToUpper(strings.TrimSpace(method)) + " " + strings.TrimSpace(path)
}

type metaRateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	buckets map[string]metaRateBucket
}

type metaRateBucket struct {
	windowStart time.Time
	count       int
}

func newMetaRateLimiter(limit int, window time.Duration) *metaRateLimiter {
	if limit <= 0 {
		limit = 120
	}
	if window <= 0 {
		window = time.Minute
	}
	return &metaRateLimiter{
		limit:   limit,
		window:  window,
		buckets: map[string]metaRateBucket{},
	}
}

func (l *metaRateLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if key == "" {
		key = "unknown"
	}
	for bucketKey, bucket := range l.buckets {
		if now.Sub(bucket.windowStart) >= l.window {
			delete(l.buckets, bucketKey)
		}
	}
	bucket := l.buckets[key]
	if bucket.windowStart.IsZero() || now.Sub(bucket.windowStart) >= l.window {
		l.buckets[key] = metaRateBucket{windowStart: now, count: 1}
		return true
	}
	if bucket.count >= l.limit {
		return false
	}
	bucket.count++
	l.buckets[key] = bucket
	return true
}

func clientIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	return strings.TrimSpace(host)
}

func correlationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
		traceparent, _ := api.ResolveTraceparent(r.Header.Get(api.TraceparentHeader))
		w.Header().Set(api.RequestIDHeader, requestID)
		w.Header().Set(api.TraceparentHeader, traceparent)
		r.Header.Set(api.RequestIDHeader, requestID)
		r.Header.Set(api.TraceparentHeader, traceparent)
		ctx := observability.ContextWithTraceparent(r.Context(), traceparent)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func openAPIAccessAllowed(r *http.Request, options Options) bool {
	if (options.Environment == api.EnvironmentLocal || options.Environment == api.EnvironmentCI) && isLoopback(r.RemoteAddr) {
		return true
	}
	if options.Listener == api.ListenerInternal &&
		isInternalNetwork(r.RemoteAddr) &&
		r.Header.Get(api.InternalCapabilityHeader) == "api.contract.read" &&
		bearerTokenMatchesSHA256(r, options.InternalContractBearerTokenSHA256) {
		return true
	}
	return false
}

func internalContractRequired(options Options) bool {
	return options.Listener == api.ListenerInternal && (options.Environment == api.EnvironmentStaging || options.Environment == api.EnvironmentProduction)
}

func internalControlAccessAllowed(r *http.Request, options Options, requiredCapability string) bool {
	if !internalContractRequired(options) {
		return true
	}
	return isInternalNetwork(r.RemoteAddr) &&
		strings.TrimSpace(requiredCapability) != "" &&
		r.Header.Get(api.InternalCapabilityHeader) == requiredCapability &&
		bearerTokenMatchesSHA256(r, options.InternalContractBearerTokenSHA256)
}

func bearerTokenMatchesSHA256(r *http.Request, expectedHash string) bool {
	expectedHash = strings.ToLower(strings.TrimSpace(expectedHash))
	if expectedHash == "" {
		return false
	}
	expected, err := hex.DecodeString(expectedHash)
	if err != nil || len(expected) != sha256.Size {
		return false
	}
	token := bearerToken(r.Header.Get("Authorization"))
	if token == "" {
		return false
	}
	sum := sha256.Sum256([]byte(token))
	return subtle.ConstantTimeCompare(sum[:], expected) == 1
}

func bearerToken(value string) string {
	value = strings.TrimSpace(value)
	if len(value) < len("Bearer ") || !strings.EqualFold(value[:len("Bearer ")], "Bearer ") {
		return ""
	}
	return strings.TrimSpace(value[len("Bearer "):])
}

func isLoopback(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func isInternalNetwork(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && (ip.IsLoopback() || ip.IsPrivate())
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
		RequestID:     requestIDFromResponse(w),
		APIVersion:    apiversioning.DefaultAPIVersion,
		SchemaVersion: apiversioning.DefaultSchemaVersion,
	})
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeProblem(w http.ResponseWriter, r *http.Request, problem api.Problem, headers map[string]string) {
	if problem.RequestID == "" {
		problem.RequestID = requestIDFromResponse(w)
	}
	for key, value := range headers {
		w.Header().Set(key, value)
	}
	apiversioning.ApplyProblemHeaders(w.Header(), problem.RequestID)
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}

func writeCompatibilityServiceUnavailable(w http.ResponseWriter, r *http.Request) {
	problem := api.NewProblem("system.internal", requestIDFromResponse(w), nil, nil)
	problem.Status = http.StatusServiceUnavailable
	problem.Retryable = true
	writeProblem(w, r, problem, nil)
}

func writeStepUpJWKSUnavailable(w http.ResponseWriter, r *http.Request) {
	writeProblem(w, r, api.NewProblem("auth.step_up_unavailable", requestIDFromResponse(w), nil, nil), nil)
}

func publicRouteInventory(info buildinfo.Info) (apiversioning.RouteInventory, error) {
	return apiversioning.BuildRouteInventory(runtimeRoutes(info), apiversioning.RuntimeInventoryOptions{IncludeInternal: false})
}

func runtimeRoutes(info buildinfo.Info) []apiversioning.RuntimeRoute {
	records := api.RuntimeRouteRecords(info)
	routes := make([]apiversioning.RuntimeRoute, 0, len(records))
	for _, record := range records {
		if record.Path == "/v1/version" {
			continue
		}
		routes = append(routes, apiversioning.RuntimeRoute{
			Method:               record.Method,
			Path:                 record.Path,
			NamespacePathPrefix:  record.NamespacePathPrefix,
			APIMajor:             record.APIMajor,
			SchemaVersion:        record.SchemaVersion,
			Status:               apiversioning.RouteLifecycleStatus(record.LifecycleStatus),
			AuthClass:            record.AuthClass,
			ForceUpgradeAllowed:  record.ForceUpgradeAllowed,
			KillSwitchAllowed:    record.KillSwitchAllowed,
			MobileImpactRequired: record.MobileImpactRequired,
			ReplacementRoute:     record.ReplacementRoute,
			MigrationDocURL:      record.MigrationDocURL,
			Internal:             record.Internal,
			Hidden:               record.Hidden,
		})
	}
	return routes
}

func requestIDFromResponse(w http.ResponseWriter) string {
	value := w.Header().Get(api.RequestIDHeader)
	if strings.TrimSpace(value) == "" {
		value, _ = api.ResolveRequestID("")
		w.Header().Set(api.RequestIDHeader, value)
	}
	return value
}

type statusTrackingResponseWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusTrackingResponseWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusTrackingResponseWriter) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(body)
}

func clientSurfaceFromRequest(r *http.Request) string {
	if r.Header.Get(apiversioning.MobileAppHeader) != "" ||
		r.Header.Get(apiversioning.MobilePlatformHeader) != "" ||
		r.Header.Get(apiversioning.MobileAPIClientVersionHeader) != "" {
		return "mobile"
	}
	return "api"
}

func routeRequestOutcome(status int) string {
	switch {
	case status >= 500:
		return "error"
	case status >= 400:
		return "blocked"
	default:
		return "success"
	}
}
