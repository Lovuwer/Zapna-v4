package api

import (
	"context"
	"net/http"
	"sort"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/zapna/core/internal/buildinfo"
)

const (
	DependencyPostgres               = "postgres"
	DependencyRedis                  = "redis_rate_limiter"
	DependencyMigration              = "migration_version"
	DependencyAuditSink              = "audit_sink"
	DependencyWorker                 = "worker"
	DependencyAuthOTPProofProvider   = "auth_otp_proof_provider"
	DependencyAuthOTPAccountResolver = "auth_otp_account_resolver"
	DependencyAuthOTPDecisionStore   = "auth_otp_decision_store"
	DependencyAuthSessionService     = "auth_session_service"
	DependencyAuthKratosPublic       = "auth_kratos_public"
	DependencyAuthKratosAdmin        = "auth_kratos_admin"
	DependencyAuthReferenceHasher    = "auth_reference_hasher"
	DependencyAuthStepUpTokenIssuer  = "auth_step_up_token_issuer" // #nosec G101 -- dependency status key, not token material.
	DependencyAuthStepUpJWKS         = "auth_step_up_jwks"         // #nosec G101 -- dependency status key, not key material.
	DependencyAuthStepUpSigningKey   = "auth_step_up_signing_key"  // #nosec G101 -- dependency status key, not signing key material.

	EnvironmentLocal      = "local"
	EnvironmentCI         = "ci"
	EnvironmentStaging    = "staging"
	EnvironmentProduction = "production"

	ListenerPublic   = "public"
	ListenerInternal = "internal"
)

type HealthResponse struct {
	Service   string `json:"service"`
	Status    string `json:"status"`
	Version   string `json:"version"`
	CheckedAt string `json:"checked_at"`
}

type ReadinessResponse struct {
	Service      string                      `json:"service"`
	Status       string                      `json:"status"`
	Version      string                      `json:"version"`
	CheckedAt    string                      `json:"checked_at"`
	Dependencies map[string]DependencyStatus `json:"dependencies,omitempty"`
}

type DependencyStatus struct {
	Name   string `json:"name"`
	Ready  bool   `json:"ready"`
	Detail string `json:"detail,omitempty"`
}

type ReadinessChecker interface {
	Check(context.Context) []DependencyStatus
}

type StaticReadinessChecker struct {
	statuses []DependencyStatus
}

func NewStaticReadinessChecker(statuses ...DependencyStatus) StaticReadinessChecker {
	return StaticReadinessChecker{statuses: statuses}
}

func (s StaticReadinessChecker) Check(context.Context) []DependencyStatus {
	if len(s.statuses) > 0 {
		return s.statuses
	}
	return []DependencyStatus{
		{Name: DependencyPostgres, Ready: true},
		{Name: DependencyRedis, Ready: true},
		{Name: DependencyMigration, Ready: true},
		{Name: DependencyAuditSink, Ready: true},
		{Name: DependencyWorker, Ready: true},
	}
}

type healthOutput struct {
	Body HealthResponse `nameHint:"HealthResponse"`
}

type readinessOutput struct {
	Body ReadinessResponse `nameHint:"ReadinessResponse"`
}

type metricsOutput struct {
	Body string `contentType:"text/plain"`
}

type openAPIOutput struct {
	Body map[string]any `nameHint:"OpenAPIDocument"`
}

type versionOutput struct {
	Body VersionEnvelope `nameHint:"VersionEnvelope"`
}

func RegisterHealthRoutes(app huma.API, info buildinfo.Info) {
	registerStatusRoute(app, info, "/health", "getHealth", "Health check", "public.read", AuthClassNone)
	registerReadinessRoute(app, info)
	registerMetricsRoute(app)
	registerOpenAPIRoute(app, info)
	registerVersionRoute(app, info)
}

func registerStatusRoute(app huma.API, info buildinfo.Info, path string, operationID string, summary string, capability string, authClass string) {
	huma.Register(app, operationWithProblem(RouteRecord{
		Method:             http.MethodGet,
		Path:               path,
		OperationID:        operationID,
		RequestSchema:      "EmptyRequest",
		ResponseSchema:     "HealthResponse",
		Example:            map[string]any{"status": "ok"},
		AuthAudience:       "public",
		AuthClass:          authClass,
		TenantSource:       TenantSourceNone,
		ObjectPredicate:    "none",
		Capability:         capability,
		RateLimitPolicyKey: "public.read.default.v1",
		AuditEvent:         "api.base.read",
		ErrorCodes:         []string{"system.internal", "system.dependency_unready", "object.not_found"},
		GeneratedClientTag: "system",
		PackageExportName:  operationID,
	}, summary), func(context.Context, *struct{}) (*healthOutput, error) {
		return &healthOutput{Body: HealthResponse{
			Service:   info.Service,
			Status:    "ok",
			Version:   info.Version,
			CheckedAt: time.Now().UTC().Format(time.RFC3339),
		}}, nil
	})
}

func registerReadinessRoute(app huma.API, info buildinfo.Info) {
	huma.Register(app, operationWithProblem(RouteRecord{
		Method:             http.MethodGet,
		Path:               "/readiness",
		OperationID:        "getReadiness",
		RequestSchema:      "EmptyRequest",
		ResponseSchema:     "ReadinessResponse",
		Example:            map[string]any{"status": "ready"},
		AuthAudience:       "internal",
		AuthClass:          AuthClassInternalNetwork,
		Internal:           true,
		TenantSource:       TenantSourceNone,
		ObjectPredicate:    "none",
		Capability:         "system.readiness.read",
		RateLimitPolicyKey: "public.read.default.v1",
		AuditEvent:         "api.base.read",
		ErrorCodes:         []string{"system.internal", "system.dependency_unready", "object.not_found"},
		GeneratedClientTag: "system",
		PackageExportName:  "getReadiness",
	}, "Readiness check"), func(context.Context, *struct{}) (*readinessOutput, error) {
		return &readinessOutput{Body: ReadinessResponse{
			Service:   info.Service,
			Status:    "ready",
			Version:   info.Version,
			CheckedAt: time.Now().UTC().Format(time.RFC3339),
		}}, nil
	})
}

func registerMetricsRoute(app huma.API) {
	huma.Register(app, operationWithProblem(RouteRecord{
		Method:             http.MethodGet,
		Path:               "/metrics",
		OperationID:        "getInternalMetrics",
		RequestSchema:      "EmptyRequest",
		ResponseSchema:     "MetricsText",
		Example:            map[string]any{"content_type": "text/plain"},
		AuthAudience:       "internal",
		AuthClass:          AuthClassInternalNetwork,
		TenantSource:       TenantSourceNone,
		ObjectPredicate:    "none",
		Capability:         "metrics.read",
		RateLimitPolicyKey: "public.read.default.v1",
		AuditEvent:         "api.metrics.read",
		ErrorCodes:         []string{"api.internal_version_unsupported", "object.not_found", "system.internal"},
		GeneratedClientTag: "system",
		PackageExportName:  "getInternalMetrics",
	}, "Internal metrics"), func(context.Context, *struct{}) (*metricsOutput, error) {
		return &metricsOutput{Body: "storefront_api_http_requests_total 0\n"}, nil
	})
}

func registerOpenAPIRoute(app huma.API, info buildinfo.Info) {
	huma.Register(app, operationWithProblem(RouteRecord{
		Method:             http.MethodGet,
		Path:               "/v1/openapi.json",
		OperationID:        "getOpenAPI",
		RequestSchema:      "EmptyRequest",
		ResponseSchema:     "OpenAPIDocument",
		Example:            map[string]any{"openapi": "3.1.0"},
		AuthAudience:       "internal",
		AuthClass:          AuthClassInternalNetwork,
		TenantSource:       TenantSourceNone,
		ObjectPredicate:    "none",
		Capability:         "api.contract.read",
		RateLimitPolicyKey: "openapi.contract.read.v1",
		AuditEvent:         "api.openapi.read",
		ErrorCodes:         []string{"api.internal_version_unsupported", "auth.identity_session_invalid", "object.not_found", "system.internal"},
		GeneratedClientTag: "system",
		PackageExportName:  "getOpenAPI",
	}, "OpenAPI"), func(context.Context, *struct{}) (*openAPIOutput, error) {
		doc, err := BuildOpenAPIDocument(info)
		if err != nil {
			return nil, err
		}
		return &openAPIOutput{Body: doc}, nil
	})
}

func registerVersionRoute(app huma.API, info buildinfo.Info) {
	huma.Register(app, operationWithProblem(versionRouteRecord(info), "Version metadata"), func(context.Context, *struct{}) (*versionOutput, error) {
		return &versionOutput{Body: NewVersionEnvelope(versionData(info), "", "v1", time.Unix(0, 0).UTC())}, nil
	})
}

func versionData(info buildinfo.Info) VersionData {
	return VersionData{
		Service:       info.Service,
		Version:       info.Version,
		BuildSHA:      info.BuildSHA,
		SchemaVersion: info.SchemaVersion,
		APIVersion:    "v1",
	}
}

func versionMetadata(info buildinfo.Info) map[string]any {
	return map[string]any{
		"service":        info.Service,
		"version":        info.Version,
		"build_sha":      info.BuildSHA,
		"schema_version": info.SchemaVersion,
		"api_version":    "v1",
	}
}

func operationWithProblem(record RouteRecord, summary string) huma.Operation {
	op, err := OperationFromRouteRecord(record)
	if err != nil {
		panic(err)
	}
	op.Summary = summary
	op.Errors = problemStatusesForRoute(record)
	return op
}

func problemStatusesForRoute(record RouteRecord) []int {
	statuses := map[int]struct{}{
		http.StatusBadRequest:          {},
		http.StatusUnauthorized:        {},
		http.StatusForbidden:           {},
		http.StatusNotFound:            {},
		http.StatusInternalServerError: {},
	}
	for _, code := range record.ErrorCodes {
		status := problemSpec(code).Status
		if status >= 400 {
			statuses[status] = struct{}{}
		}
	}
	result := make([]int, 0, len(statuses))
	for status := range statuses {
		result = append(result, status)
	}
	sort.Ints(result)
	return result
}
