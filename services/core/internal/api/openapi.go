package api

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/buildinfo"
)

func BuildAPI(info buildinfo.Info) huma.API {
	router := chi.NewRouter()
	app := humachi.New(router, Config(info))
	RegisterHealthRoutes(app, info)
	registerV2050MetaDocumentationRoutes(app)
	registerV2050AdminDocumentationRoutes(app)
	registerV2026AuthDocumentationRoutes(app)
	applyV2026AuthSchemaConstraints(app)
	ApplyProblemEnvelope(app)
	return app
}

func Config(info buildinfo.Info) huma.Config {
	config := huma.DefaultConfig("Zapna Core API", info.Version)
	config.OpenAPI.Info.Description = "V2-004 Storefront API base scaffold with V2-050 API versioning lifecycle metadata."
	config.OpenAPI.Info.License = &huma.License{Name: "Proprietary"}
	config.OpenAPI.Info.Extensions = map[string]any{
		"x-owner": info.Owner,
	}
	config.OpenAPI.Servers = []*huma.Server{
		{URL: "https://api.zapna.invalid"},
	}
	config.OpenAPI.Tags = []*huma.Tag{
		{Name: "system-v1", Description: "Versioned system readiness endpoints."},
	}
	config.OpenAPI.Extensions = map[string]any{
		"x-zapna-source": "services/core",
		"x-zapna-owner":  info.Owner,
	}
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"BearerAuth": {
			Type:         "http",
			Scheme:       "bearer",
			BearerFormat: "JWT",
			Description:  "Zapna actor bearer session token.",
		},
		"InternalNetworkAuth": {
			Type:        "apiKey",
			In:          "header",
			Name:        InternalCapabilityHeader,
			Description: "Internal-listener capability header; runtime also requires an internal network source.",
		},
		"InternalContractTokenAuth": {
			Type:        "http",
			Scheme:      "bearer",
			Description: "Service token for internal OpenAPI contract access.",
		},
		"ServiceTokenAuth": {
			Type:        "http",
			Scheme:      "bearer",
			Description: "Zapna service-to-service bearer token.",
		},
		"ProviderSignatureAuth": {
			Type:        "apiKey",
			In:          "header",
			Name:        "X-Zapna-Provider-Signature",
			Description: "Provider webhook signature header over the raw request body.",
		},
	}
	return config
}

type routeInventoryOutput struct {
	Body RouteInventoryEnvelope `nameHint:"RouteInventoryEnvelope"`
}

type namespaceInventoryOutput struct {
	Body NamespaceInventoryEnvelope `nameHint:"NamespaceInventoryEnvelope"`
}

type versionPolicyInput struct {
	App              string `query:"app"`
	Platform         string `query:"platform"`
	NativeVersion    string `query:"native_version"`
	BuildNumber      string `query:"build_number"`
	RuntimeVersion   string `query:"runtime_version"`
	UpdateChannel    string `query:"update_channel"`
	APIClientVersion string `query:"api_client_version"`
}

type versionPolicyOutput struct {
	Body VersionPolicyEnvelope `nameHint:"VersionPolicyEnvelope"`
}

type webBuildInput struct {
	Surface string `query:"surface"`
	BuildID string `query:"build_id"`
}

type webBuildOutput struct {
	Body WebBuildEnvelope `nameHint:"WebBuildEnvelope"`
}

type blockedClientSupportInput struct {
	App         string `query:"app"`
	Platform    string `query:"platform"`
	Decision    string `query:"decision"`
	SupportCode string `query:"support_code"`
}

type blockedClientSupportOutput struct {
	Body BlockedClientSupportEnvelope `nameHint:"BlockedClientSupportEnvelope"`
}

type StepUpJWKS struct {
	Keys []StepUpJWK `json:"keys"`
}

type StepUpJWK struct {
	KeyType   string `json:"kty"`
	Curve     string `json:"crv"`
	Use       string `json:"use"`
	Algorithm string `json:"alg"`
	KeyID     string `json:"kid"`
	X         string `json:"x"`
}

type authJWKSOutput struct {
	Body StepUpJWKS `nameHint:"StepUpJWKS"`
}

type OTPSendRequest struct {
	PhoneE164         string `json:"phone_e164"`
	Purpose           string `json:"purpose"`
	TenantHint        string `json:"tenant_hint,omitempty"`
	RegisterIfMissing bool   `json:"register_if_missing"`
	ClientSurface     string `json:"client_surface"`
}

type OTPSendResponse struct {
	ProofFlowRef      string `json:"proof_flow_ref"`
	DeliveryHint      string `json:"delivery_hint"`
	ExpiresInSeconds  int    `json:"expires_in_seconds"`
	RetryAfterSeconds int    `json:"retry_after_seconds"`
}

type OTPVerifyRequest struct {
	ProofFlowRef       string `json:"proof_flow_ref"`
	OTPCode            string `json:"otp_code"`
	DeviceBindingProof string `json:"device_binding_proof"`
}

type OTPIdentityContext struct {
	ActorID        string    `json:"actor_id"`
	ActorType      string    `json:"actor_type"`
	AssuranceLevel string    `json:"assurance_level"`
	RiskLevel      string    `json:"risk_level"`
	ExpiresAt      time.Time `json:"expires_at"`
}

type OTPVerifyResponse struct {
	IdentityContext OTPIdentityContext `json:"identity_context"`
}

type AuthSessionContextRequest struct {
	ClientSurface      string `json:"client_surface"`
	DeviceBindingProof string `json:"device_binding_proof"`
}

type AuthSessionContextResponse struct {
	ActorID         string    `json:"actor_id"`
	ActorType       string    `json:"actor_type"`
	TenantID        *string   `json:"tenant_id"`
	DeviceBindingID string    `json:"device_binding_id"`
	AssuranceLevel  string    `json:"assurance_level"`
	Capabilities    []string  `json:"capabilities"`
	ExpiresAt       time.Time `json:"expires_at"`
}

type AuthStepUpChallengeCreateRequest struct {
	ActionKey          string  `json:"action_key"`
	TargetType         string  `json:"target_type"`
	TargetID           string  `json:"target_id"`
	CaseID             *string `json:"case_id"`
	DeviceBindingProof string  `json:"device_binding_proof"`
}

type AuthStepUpChallengeCreateResponse struct {
	ChallengeID          string   `json:"challenge_id"`
	ActionKey            string   `json:"action_key"`
	RequiredProofMethods []string `json:"required_proof_methods" nullable:"false" minItems:"1"`
	ExpiresInSeconds     int      `json:"expires_in_seconds"`
	Nonce                string   `json:"nonce"`
}

type AuthStepUpChallengeVerifyRequest struct {
	ProofMethod      string `json:"proof_method"`
	ProofEvidenceRef string `json:"proof_evidence_ref"`
	ChallengeNonce   string `json:"challenge_nonce"`
}

type AuthStepUpTokenClaims struct {
	Audience   string `json:"aud"`
	Capability string `json:"capability"`
	TargetHash string `json:"target_hash"`
	NonceHash  string `json:"nonce_hash"`
}

type AuthStepUpChallengeVerifyResponse struct {
	StepUpToken      string                `json:"step_up_token"`
	ActionKey        string                `json:"action_key"`
	ExpiresInSeconds int                   `json:"expires_in_seconds"`
	TokenClaims      AuthStepUpTokenClaims `json:"token_claims"`
}

type AuthLogoutRequest struct {
	Reason string `json:"reason"`
}

type AuthLogoutAllRequest struct {
	Scope         string  `json:"scope"`
	TargetActorID *string `json:"target_actor_id"`
	CaseID        *string `json:"case_id"`
	Reason        string  `json:"reason"`
}

type AuthLogoutAllResponse struct {
	RevokedSessionIDs        []string `json:"revoked_session_ids"`
	AlreadyRevokedSessionIDs []string `json:"already_revoked_session_ids"`
}

type AuthSessionRow struct {
	SessionID       string    `json:"session_id"`
	DeviceBindingID string    `json:"device_binding_id"`
	ClientSurface   string    `json:"client_surface"`
	Status          string    `json:"status"`
	RiskLevel       string    `json:"risk_level"`
	CreatedAt       time.Time `json:"created_at"`
	LastSeenAt      time.Time `json:"last_seen_at"`
	ExpiresAt       time.Time `json:"expires_at"`
	Current         bool      `json:"current"`
}

type AuthSessionListResponse struct {
	Sessions []AuthSessionRow `json:"sessions"`
}

type AuthSessionRevokeRequest struct {
	CaseID *string `json:"case_id"`
	Reason string  `json:"reason"`
}

type AuthSessionRevokeResponse struct {
	SessionID      string    `json:"session_id"`
	Status         string    `json:"status"`
	RevokedAt      time.Time `json:"revoked_at"`
	AlreadyRevoked bool      `json:"already_revoked"`
}

type AuthSupportRecoveryRiskUnlockRequest struct {
	RiskStateAfter string   `json:"risk_state_after" enum:"clear,manual_monitoring"`
	ReasonCode     string   `json:"reason_code" minLength:"1" maxLength:"80" pattern:"^[a-z][a-z0-9_]{0,79}$"`
	EvidenceRefs   []string `json:"evidence_refs" nullable:"false" minItems:"1" maxItems:"20"`
}

type AuthSupportRecoveryRiskUnlockResponse struct {
	CaseID          string    `json:"case_id"`
	Status          string    `json:"status"`
	RiskStateBefore string    `json:"risk_state_before"`
	RiskStateAfter  string    `json:"risk_state_after"`
	ExecutedAt      time.Time `json:"executed_at"`
}

type AuthOTPSendEnvelope struct {
	Data OTPSendResponse `json:"data"`
	Meta ResponseMeta    `json:"meta"`
}

type AuthOTPVerifyEnvelope struct {
	Data OTPVerifyResponse `json:"data"`
	Meta ResponseMeta      `json:"meta"`
}

type AuthSessionContextEnvelope struct {
	Data AuthSessionContextResponse `json:"data"`
	Meta ResponseMeta               `json:"meta"`
}

type AuthStepUpChallengeCreateEnvelope struct {
	Data AuthStepUpChallengeCreateResponse `json:"data"`
	Meta ResponseMeta                      `json:"meta"`
}

type AuthStepUpChallengeVerifyEnvelope struct {
	Data AuthStepUpChallengeVerifyResponse `json:"data"`
	Meta ResponseMeta                      `json:"meta"`
}

type AuthLogoutAllEnvelope struct {
	Data AuthLogoutAllResponse `json:"data"`
	Meta ResponseMeta          `json:"meta"`
}

type AuthSessionListEnvelope struct {
	Data AuthSessionListResponse `json:"data"`
	Meta ResponseMeta            `json:"meta"`
}

type AuthSessionRevokeEnvelope struct {
	Data AuthSessionRevokeResponse `json:"data"`
	Meta ResponseMeta              `json:"meta"`
}

type AuthSupportRecoveryRiskUnlockEnvelope struct {
	Data AuthSupportRecoveryRiskUnlockResponse `json:"data"`
	Meta ResponseMeta                          `json:"meta"`
}

type authOTPSendInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this OTP send request."`
	Body           OTPSendRequest
}

type authOTPSendOutput struct {
	Status int                 `status:"202"`
	Body   AuthOTPSendEnvelope `nameHint:"AuthOTPSendEnvelope"`
}

type authOTPVerifyInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this OTP verify request."`
	Body           OTPVerifyRequest
}

type authOTPVerifyOutput struct {
	Body AuthOTPVerifyEnvelope `nameHint:"AuthOTPVerifyEnvelope"`
}

type authSessionContextInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this session context request."`
	Body           AuthSessionContextRequest
}

type authSessionContextOutput struct {
	ZapnaIdempotencyReplayed string                     `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string                     `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Body                     AuthSessionContextEnvelope `nameHint:"AuthSessionContextEnvelope"`
}

type authStepUpChallengeCreateInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this step-up challenge request."`
	Body           AuthStepUpChallengeCreateRequest
}

type authStepUpChallengeCreateOutput struct {
	ZapnaIdempotencyReplayed string                            `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string                            `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Status                   int                               `status:"201"`
	Body                     AuthStepUpChallengeCreateEnvelope `nameHint:"AuthStepUpChallengeCreateEnvelope"`
}

type authStepUpChallengeVerifyInput struct {
	ChallengeID    string `path:"challenge_id" required:"true" doc:"Step-up challenge identifier returned by challenge creation."`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this step-up proof verification request."`
	Body           AuthStepUpChallengeVerifyRequest
}

type authStepUpChallengeVerifyOutput struct {
	ZapnaIdempotencyReplayed string                            `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string                            `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Body                     AuthStepUpChallengeVerifyEnvelope `nameHint:"AuthStepUpChallengeVerifyEnvelope"`
}

type authLogoutInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this logout request."`
	Body           AuthLogoutRequest
}

type authLogoutOutput struct {
	ZapnaIdempotencyReplayed string `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Status                   int    `status:"204"`
}

type authLogoutAllInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this logout-all request."`
	StepUpToken    string `header:"X-Step-Up-Token" required:"false" doc:"Fresh step-up token when logout-all requires session_logout_all or session_revoke_any."`
	Body           AuthLogoutAllRequest
}

type authLogoutAllOutput struct {
	ZapnaIdempotencyReplayed string                `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string                `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Body                     AuthLogoutAllEnvelope `nameHint:"AuthLogoutAllEnvelope"`
}

type authSessionListInput struct {
	TargetActorID string `query:"target_actor_id" required:"false" doc:"Actor to inspect; omitted means current actor."`
	CaseID        string `query:"case_id" required:"false" doc:"Required when listing another actor sessions."`
	StepUpToken   string `header:"X-Step-Up-Token" required:"false" doc:"Fresh session_read_any proof when listing another actor sessions."`
}

type authSessionListOutput struct {
	Body AuthSessionListEnvelope `nameHint:"AuthSessionListEnvelope"`
}

type authSessionRevokeInput struct {
	SessionID      string `path:"session_id" required:"true" doc:"Zapna-local opaque session reference."`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this single-session revocation request."`
	StepUpToken    string `header:"X-Step-Up-Token" required:"false" doc:"Fresh session_logout_all or session_revoke_any proof when required."`
	Body           AuthSessionRevokeRequest
}

type authSessionRevokeOutput struct {
	ZapnaIdempotencyReplayed string                    `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string                    `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Body                     AuthSessionRevokeEnvelope `nameHint:"AuthSessionRevokeEnvelope"`
}

type authSupportRecoveryRiskUnlockInput struct {
	CaseID         string `path:"case_id" required:"true" doc:"Platform support recovery case identifier."`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this support recovery unlock request."`
	StepUpToken    string `header:"X-Step-Up-Token" required:"true" doc:"Fresh support_recovery_risk_unlock proof for this case."`
	Body           AuthSupportRecoveryRiskUnlockRequest
}

type authSupportRecoveryRiskUnlockOutput struct {
	ZapnaIdempotencyReplayed string                                `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string                                `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Body                     AuthSupportRecoveryRiskUnlockEnvelope `nameHint:"AuthSupportRecoveryRiskUnlockEnvelope"`
}

type adminNamespaceListInput struct {
	Surface  string `query:"surface"`
	Status   string `query:"status"`
	APIMajor int    `query:"api_major"`
}

type adminRouteListInput struct {
	NamespaceID  string `query:"namespace_id"`
	Status       string `query:"status"`
	RoutePattern string `query:"route"`
	Method       string `query:"method"`
	APIMajor     int    `query:"api_major"`
}

type adminMobilePolicyListInput struct {
	App         string `query:"app"`
	Platform    string `query:"platform"`
	Environment string `query:"environment"`
	Status      string `query:"status"`
}

type adminCompatibilityInput struct {
	App         string `query:"app"`
	Platform    string `query:"platform"`
	Route       string `query:"route"`
	Method      string `query:"method"`
	Decision    string `query:"decision"`
	WindowStart string `query:"window_start"`
	WindowEnd   string `query:"window_end"`
}

type adminBodyInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this admin mutation request."`
	Body           map[string]any
}

type adminRouteIDInput struct {
	RouteVersionID string `path:"route_version_id"`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this admin route mutation request."`
	Body           map[string]any
}

type adminPolicyIDInput struct {
	PolicyID       string `path:"policy_id"`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this admin mobile policy mutation request."`
	Body           map[string]any
}

type adminRolloutDecisionInput struct {
	RolloutID      string `path:"rollout_id"`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" doc:"Unique key for safe replay of this EAS rollout decision mutation request."`
	Body           map[string]any
}

type adminListOutput struct {
	Body ListEnvelope `nameHint:"APIVersioningAdminListEnvelope"`
}

type adminMutationOutput struct {
	ZapnaIdempotencyReplayed string          `header:"X-Zapna-Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	IdempotencyReplayed      string          `header:"Idempotency-Replayed" doc:"Set to true when the response is an exact idempotency replay."`
	Body                     SuccessEnvelope `nameHint:"APIVersioningAdminMutationEnvelope"`
}

func registerV2050MetaDocumentationRoutes(app huma.API) {
	huma.Register(app, operationWithProblem(RouteRecord{
		Method:              "GET",
		Path:                "/v1/_meta/version-policy",
		OperationID:         "getVersionPolicy",
		RequestSchema:       "VersionPolicyRequest",
		ResponseSchema:      "VersionPolicyEnvelope",
		Example:             map[string]any{"decision": "supported"},
		AuthAudience:        "public",
		AuthClass:           AuthClassNone,
		TenantSource:        TenantSourceNone,
		ObjectPredicate:     "none",
		Capability:          "public.read",
		RateLimitPolicyKey:  "public.meta.read.v1",
		AuditEvent:          "api.versioning.version_policy.read",
		ErrorCodes:          []string{"api.invalid_version_policy_request", "rate.limit_exceeded", "system.internal"},
		GeneratedClientTag:  "meta",
		PackageExportName:   "getVersionPolicy",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		NamespacePathPrefix: "/v1/_meta",
		LifecycleStatus:     "active",
		ForceUpgradeAllowed: true,
		KillSwitchAllowed:   true,
	}, "getVersionPolicy"), func(context.Context, *versionPolicyInput) (*versionPolicyOutput, error) {
		request := DefaultVersionPolicyRequest("", "")
		decision := apiversioning.CompatibilityDecision{Decision: apiversioning.DecisionAllow, ReasonCode: "compatible"}
		return &versionPolicyOutput{Body: NewVersionPolicyEnvelope(apiversioning.VersionPolicyResponseFromDecision(request, decision), "")}, nil
	})

	huma.Register(app, operationWithProblem(RouteRecord{
		Method:              "GET",
		Path:                "/v1/_meta/routes",
		OperationID:         "listAPIRoutes",
		RequestSchema:       "EmptyRequest",
		ResponseSchema:      "RouteInventoryEnvelope",
		Example:             map[string]any{"routes": []any{}},
		AuthAudience:        "public",
		AuthClass:           AuthClassNone,
		TenantSource:        TenantSourceNone,
		ObjectPredicate:     "none",
		Capability:          "public.read",
		RateLimitPolicyKey:  "public.meta.read.v1",
		AuditEvent:          "api.versioning.route_inventory.read",
		ErrorCodes:          []string{"rate.limit_exceeded", "system.internal"},
		Pagination:          &PaginationMetadata{CursorFields: []string{"route_pattern", "method"}, DefaultSort: "route_pattern ASC, method ASC", MaxLimit: 300, AllowedFilters: []string{"status", "api_major", "namespace"}},
		GeneratedClientTag:  "meta",
		PackageExportName:   "listAPIRoutes",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		NamespacePathPrefix: "/v1/_meta",
		LifecycleStatus:     "active",
	}, "listAPIRoutes"), func(context.Context, *struct{}) (*routeInventoryOutput, error) {
		return &routeInventoryOutput{Body: NewRouteInventoryEnvelope(nil, "", "v1", zeroServedAt())}, nil
	})

	huma.Register(app, operationWithProblem(RouteRecord{
		Method:              "GET",
		Path:                "/v1/_meta/api-namespaces",
		OperationID:         "listAPINamespaces",
		RequestSchema:       "EmptyRequest",
		ResponseSchema:      "NamespaceInventoryEnvelope",
		Example:             map[string]any{"namespaces": []any{}},
		AuthAudience:        "public",
		AuthClass:           AuthClassNone,
		TenantSource:        TenantSourceNone,
		ObjectPredicate:     "none",
		Capability:          "public.read",
		RateLimitPolicyKey:  "public.meta.read.v1",
		AuditEvent:          "api.versioning.namespace_inventory.read",
		ErrorCodes:          []string{"rate.limit_exceeded", "system.internal"},
		Pagination:          &PaginationMetadata{CursorFields: []string{"path_prefix"}, DefaultSort: "path_prefix ASC", MaxLimit: 100, AllowedFilters: []string{"surface", "status", "api_major"}},
		GeneratedClientTag:  "meta",
		PackageExportName:   "listAPINamespaces",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		NamespacePathPrefix: "/v1/_meta",
		LifecycleStatus:     "active",
	}, "listAPINamespaces"), func(context.Context, *struct{}) (*namespaceInventoryOutput, error) {
		return &namespaceInventoryOutput{Body: NewNamespaceInventoryEnvelope(nil, "", "v1", zeroServedAt())}, nil
	})

	huma.Register(app, operationWithProblem(RouteRecord{
		Method:              "GET",
		Path:                "/v1/_meta/web-build",
		OperationID:         "getWebBuild",
		RequestSchema:       "WebBuildRequest",
		ResponseSchema:      "WebBuildEnvelope",
		Example:             map[string]any{"stale": false},
		AuthAudience:        "public",
		AuthClass:           AuthClassNone,
		TenantSource:        TenantSourceNone,
		ObjectPredicate:     "none",
		Capability:          "public.read",
		RateLimitPolicyKey:  "public.meta.read.v1",
		AuditEvent:          "api.versioning.web_build.read",
		ErrorCodes:          []string{"api.invalid_version_policy_request", "rate.limit_exceeded", "system.internal", "web.build_stale"},
		GeneratedClientTag:  "meta",
		PackageExportName:   "getWebBuild",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		NamespacePathPrefix: "/v1/_meta",
		LifecycleStatus:     "active",
	}, "getWebBuild"), func(context.Context, *webBuildInput) (*webBuildOutput, error) {
		return &webBuildOutput{Body: NewWebBuildEnvelope(apiversioning.WebBuildDecision{}, "", "v1", zeroServedAt())}, nil
	})

	huma.Register(app, operationWithProblem(RouteRecord{
		Method:              "GET",
		Path:                "/v1/_meta/support/blocked-client",
		OperationID:         "getBlockedClientSupport",
		RequestSchema:       "BlockedClientSupportRequest",
		ResponseSchema:      "BlockedClientSupportEnvelope",
		Example:             map[string]any{"support_code": "blocked_client"},
		AuthAudience:        "public",
		AuthClass:           AuthClassNone,
		TenantSource:        TenantSourceNone,
		ObjectPredicate:     "none",
		Capability:          "public.read",
		RateLimitPolicyKey:  "public.meta.read.v1",
		AuditEvent:          "api.versioning.blocked_client_support.read",
		ErrorCodes:          []string{"api.invalid_blocked_client_support_request", "rate.limit_exceeded", "system.internal"},
		GeneratedClientTag:  "meta",
		PackageExportName:   "getBlockedClientSupport",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		NamespacePathPrefix: "/v1/_meta",
		LifecycleStatus:     "active",
		ForceUpgradeAllowed: true,
		KillSwitchAllowed:   true,
	}, "getBlockedClientSupport"), func(context.Context, *blockedClientSupportInput) (*blockedClientSupportOutput, error) {
		return &blockedClientSupportOutput{Body: NewBlockedClientSupportEnvelope("force_upgrade", "mobile.force_upgrade_required", "")}, nil
	})
}

func registerV2026AuthDocumentationRoutes(app huma.API) {
	huma.Register(app, operationWithProblem(authStepUpJWKSRouteRecord(), "getAuthStepUpJWKS"), func(context.Context, *struct{}) (*authJWKSOutput, error) {
		return &authJWKSOutput{Body: StepUpJWKS{Keys: []StepUpJWK{}}}, nil
	})
	sendOp := operationWithProblem(authOTPSendRouteRecord(), "sendAuthOTP")
	sendOp.DefaultStatus = http.StatusAccepted
	huma.Register(app, sendOp, func(context.Context, *authOTPSendInput) (*authOTPSendOutput, error) {
		return &authOTPSendOutput{Status: http.StatusAccepted, Body: AuthOTPSendEnvelope{Data: OTPSendResponse{
			ProofFlowRef:      "opaque-proof-flow-ref",
			DeliveryHint:      "if_allowed",
			ExpiresInSeconds:  300,
			RetryAfterSeconds: 30,
		}, Meta: sampleResponseMeta()}}, nil
	})
	huma.Register(app, operationWithProblem(authOTPVerifyRouteRecord(), "verifyAuthOTP"), func(context.Context, *authOTPVerifyInput) (*authOTPVerifyOutput, error) {
		return &authOTPVerifyOutput{Body: AuthOTPVerifyEnvelope{Data: OTPVerifyResponse{
			IdentityContext: OTPIdentityContext{
				ActorID:        "00000000-0000-4000-8000-000000000000",
				ActorType:      "customer",
				AssuranceLevel: "aal1",
				RiskLevel:      "low",
				ExpiresAt:      zeroServedAt(),
			},
		}, Meta: sampleResponseMeta()}}, nil
	})
	huma.Register(app, operationWithProblem(authSessionContextRouteRecord(), "getAuthSessionContext"), func(context.Context, *authSessionContextInput) (*authSessionContextOutput, error) {
		tenantID := "00000000-0000-4000-8000-000000000001"
		return &authSessionContextOutput{Body: AuthSessionContextEnvelope{Data: AuthSessionContextResponse{
			ActorID:         "00000000-0000-4000-8000-000000000000",
			ActorType:       "customer",
			TenantID:        &tenantID,
			DeviceBindingID: "00000000-0000-4000-8000-000000000002",
			AssuranceLevel:  "aal1",
			Capabilities:    []string{"customer.account.read"},
			ExpiresAt:       zeroServedAt(),
		}, Meta: sampleResponseMeta()}}, nil
	})
	challengeOp := operationWithProblem(authStepUpChallengeCreateRouteRecord(), "createAuthStepUpChallenge")
	challengeOp.DefaultStatus = http.StatusCreated
	huma.Register(app, challengeOp, func(context.Context, *authStepUpChallengeCreateInput) (*authStepUpChallengeCreateOutput, error) {
		return &authStepUpChallengeCreateOutput{Status: http.StatusCreated, Body: AuthStepUpChallengeCreateEnvelope{Data: AuthStepUpChallengeCreateResponse{
			ChallengeID:          "00000000-0000-4000-8000-000000000000",
			ActionKey:            "payment_method_remove",
			RequiredProofMethods: []string{"otp"},
			ExpiresInSeconds:     180,
			Nonce:                "AAAAAAAAAAAAAAAAAAAAAA",
		}, Meta: sampleResponseMeta()}}, nil
	})
	huma.Register(app, operationWithProblem(authStepUpChallengeVerifyRouteRecord(), "verifyAuthStepUpChallenge"), func(context.Context, *authStepUpChallengeVerifyInput) (*authStepUpChallengeVerifyOutput, error) {
		return &authStepUpChallengeVerifyOutput{Body: AuthStepUpChallengeVerifyEnvelope{Data: AuthStepUpChallengeVerifyResponse{
			StepUpToken:      "eyJhbGciOiJFZERTQSIsImtpZCI6InN0ZXAtdXAifQ.eyJhdWQiOiJzdGVwX3VwIn0.signature", // #nosec G101 -- static OpenAPI example token, not credential material.
			ActionKey:        "payment_method_remove",
			ExpiresInSeconds: 180,
			TokenClaims: AuthStepUpTokenClaims{
				Audience:   "step_up",
				Capability: "customer.payment_method.delete",
				TargetHash: "v1:target_hash",
				NonceHash:  "v1:nonce_hash",
			},
		}, Meta: sampleResponseMeta()}}, nil
	})
	logoutOp := operationWithProblem(authLogoutRouteRecord(), "logoutAuthSession")
	logoutOp.DefaultStatus = http.StatusNoContent
	huma.Register(app, logoutOp, func(context.Context, *authLogoutInput) (*authLogoutOutput, error) {
		return &authLogoutOutput{Status: http.StatusNoContent}, nil
	})
	huma.Register(app, operationWithProblem(authLogoutAllRouteRecord(), "logoutAllAuthSessions"), func(context.Context, *authLogoutAllInput) (*authLogoutAllOutput, error) {
		return &authLogoutAllOutput{Body: AuthLogoutAllEnvelope{Data: AuthLogoutAllResponse{
			RevokedSessionIDs:        []string{"zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd"},
			AlreadyRevokedSessionIDs: []string{},
		}, Meta: sampleResponseMeta()}}, nil
	})
	huma.Register(app, operationWithProblem(authSessionListRouteRecord(), "listAuthSessions"), func(context.Context, *authSessionListInput) (*authSessionListOutput, error) {
		return &authSessionListOutput{Body: AuthSessionListEnvelope{Data: AuthSessionListResponse{Sessions: []AuthSessionRow{
			{
				SessionID:       "zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd",
				DeviceBindingID: "00000000-0000-4000-8000-000000000002",
				ClientSurface:   "customer_app",
				Status:          "active",
				RiskLevel:       "low",
				CreatedAt:       zeroServedAt(),
				LastSeenAt:      zeroServedAt(),
				ExpiresAt:       zeroServedAt(),
				Current:         true,
			},
		}}, Meta: sampleResponseMeta()}}, nil
	})
	huma.Register(app, operationWithProblem(authSessionRevokeRouteRecord(), "revokeAuthSession"), func(context.Context, *authSessionRevokeInput) (*authSessionRevokeOutput, error) {
		return &authSessionRevokeOutput{Body: AuthSessionRevokeEnvelope{Data: AuthSessionRevokeResponse{
			SessionID:      "zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd",
			Status:         "revoked",
			RevokedAt:      zeroServedAt(),
			AlreadyRevoked: false,
		}, Meta: sampleResponseMeta()}}, nil
	})
	huma.Register(app, operationWithProblem(authSupportRecoveryRiskUnlockRouteRecord(), "unlockAuthSupportRecoveryRisk"), func(context.Context, *authSupportRecoveryRiskUnlockInput) (*authSupportRecoveryRiskUnlockOutput, error) {
		return &authSupportRecoveryRiskUnlockOutput{Body: AuthSupportRecoveryRiskUnlockEnvelope{Data: AuthSupportRecoveryRiskUnlockResponse{
			CaseID:          "00000000-0000-4000-8000-000000000000",
			Status:          "executed",
			RiskStateBefore: "support_review",
			RiskStateAfter:  "clear",
			ExecutedAt:      zeroServedAt(),
		}, Meta: sampleResponseMeta()}}, nil
	})
}

func applyV2026AuthSchemaConstraints(app huma.API) {
	schema := app.OpenAPI().Components.Schemas.Map()["AuthSupportRecoveryRiskUnlockRequest"]
	if schema == nil || schema.Properties == nil {
		return
	}
	if riskStateAfter := schema.Properties["risk_state_after"]; riskStateAfter != nil {
		riskStateAfter.Enum = []any{"clear", "manual_monitoring"}
		if riskStateAfter.Extensions == nil {
			riskStateAfter.Extensions = map[string]any{}
		}
		riskStateAfter.Extensions["x-zapna-enum-mode"] = "closed"
	}
	if reasonCode := schema.Properties["reason_code"]; reasonCode != nil {
		minLength := 1
		maxLength := 80
		reasonCode.MinLength = &minLength
		reasonCode.MaxLength = &maxLength
		reasonCode.Pattern = "^[a-z][a-z0-9_]{0,79}$"
	}
	if evidenceRefs := schema.Properties["evidence_refs"]; evidenceRefs != nil {
		minItems := 1
		maxItems := 20
		evidenceRefs.MinItems = &minItems
		evidenceRefs.MaxItems = &maxItems
		evidenceRefs.UniqueItems = true
		if evidenceRefs.Items == nil {
			evidenceRefs.Items = &huma.Schema{Type: "string"}
		}
		itemMinLength := 1
		itemMaxLength := 160
		evidenceRefs.Items.MinLength = &itemMinLength
		evidenceRefs.Items.MaxLength = &itemMaxLength
		evidenceRefs.Items.Pattern = "^[A-Za-z0-9:_./-]+$"
	}
}

func registerV2050AdminDocumentationRoutes(app huma.API) {
	listEnvelope := func() adminListOutput {
		return adminListOutput{Body: NewListEnvelope(nil, PageMetadata{Limit: 100, Sort: "created_at DESC"}, "", "v1", zeroServedAt(), "")}
	}
	mutationEnvelope := func(operation string) adminMutationOutput {
		return adminMutationOutput{Body: NewSuccessEnvelope(map[string]any{"operation": operation}, "", "v1", zeroServedAt())}
	}

	huma.Register(app, operationWithProblem(adminRouteRecord("GET", "/v1/admin/api-versioning/namespaces", "listAPIVersioningNamespaces", "api.versioning.read", "", "api_version.registry_viewed"), "listAPIVersioningNamespaces"), func(context.Context, *adminNamespaceListInput) (*adminListOutput, error) {
		out := listEnvelope()
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("POST", "/v1/admin/api-versioning/namespaces", "createAPIVersioningNamespace", "api.versioning.namespace.write", "api.versioning.namespace.write.v1", "api_version.namespace_created"), "createAPIVersioningNamespace"), func(context.Context, *adminBodyInput) (*adminMutationOutput, error) {
		out := mutationEnvelope("createAPIVersioningNamespace")
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("GET", "/v1/admin/api-versioning/routes", "listAPIVersioningRoutes", "api.versioning.read", "", "api_version.registry_viewed"), "listAPIVersioningRoutes"), func(context.Context, *adminRouteListInput) (*adminListOutput, error) {
		out := listEnvelope()
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("POST", "/v1/admin/api-versioning/routes", "registerAPIVersioningRoute", "api.versioning.route.write", "api.versioning.route.write.v1", "api_version.route_registered"), "registerAPIVersioningRoute"), func(context.Context, *adminBodyInput) (*adminMutationOutput, error) {
		out := mutationEnvelope("registerAPIVersioningRoute")
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("PATCH", "/v1/admin/api-versioning/routes/{route_version_id}", "patchAPIVersioningRoute", "api.versioning.route.write", "api.versioning.route.write.v1", "api_version.route_deprecated"), "patchAPIVersioningRoute"), func(context.Context, *adminRouteIDInput) (*adminMutationOutput, error) {
		out := mutationEnvelope("patchAPIVersioningRoute")
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("POST", "/v1/admin/api-versioning/routes/{route_version_id}/emergency-sunset", "emergencySunsetAPIVersioningRoute", "api.versioning.emergency_sunset", "api.versioning.emergency_sunset.v1", "api_version.route_emergency_sunset"), "emergencySunsetAPIVersioningRoute"), func(context.Context, *adminRouteIDInput) (*adminMutationOutput, error) {
		out := mutationEnvelope("emergencySunsetAPIVersioningRoute")
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("GET", "/v1/admin/api-versioning/mobile-policies", "listAPIVersioningMobilePolicies", "api.versioning.read", "", "api_version.registry_viewed"), "listAPIVersioningMobilePolicies"), func(context.Context, *adminMobilePolicyListInput) (*adminListOutput, error) {
		out := listEnvelope()
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("POST", "/v1/admin/api-versioning/mobile-policies", "createAPIVersioningMobilePolicy", "api.versioning.mobile_policy.write", "api.versioning.mobile_policy.write.v1", "api_version.mobile_policy_created"), "createAPIVersioningMobilePolicy"), func(context.Context, *adminBodyInput) (*adminMutationOutput, error) {
		out := mutationEnvelope("createAPIVersioningMobilePolicy")
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("PATCH", "/v1/admin/api-versioning/mobile-policies/{policy_id}", "patchAPIVersioningMobilePolicy", "api.versioning.mobile_policy.write", "api.versioning.mobile_policy.write.v1", "api_version.mobile_policy_activated"), "patchAPIVersioningMobilePolicy"), func(context.Context, *adminPolicyIDInput) (*adminMutationOutput, error) {
		out := mutationEnvelope("patchAPIVersioningMobilePolicy")
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("GET", "/v1/admin/api-versioning/compatibility", "getAPIVersioningCompatibility", "api.versioning.read", "", "api_version.registry_viewed"), "getAPIVersioningCompatibility"), func(context.Context, *adminCompatibilityInput) (*adminListOutput, error) {
		out := listEnvelope()
		return &out, nil
	})
	huma.Register(app, operationWithProblem(adminRouteRecord("POST", "/v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision", "recordAPIVersioningEASRolloutDecision", "api.versioning.eas_rollout.write", "api.versioning.eas_rollout.write.v1", "api_version.eas_rollout_decision"), "recordAPIVersioningEASRolloutDecision"), func(context.Context, *adminRolloutDecisionInput) (*adminMutationOutput, error) {
		out := mutationEnvelope("recordAPIVersioningEASRolloutDecision")
		return &out, nil
	})
}

func DefaultVersionPolicyRequest(app string, platform string) apiversioning.VersionPolicyRequest {
	return apiversioning.VersionPolicyRequest{
		App:              app,
		Platform:         platform,
		NativeVersion:    apiversioning.SemVer{},
		BuildNumber:      "0",
		RuntimeVersion:   apiversioning.SemVer{},
		UpdateChannel:    apiversioning.MobileChannelProduction,
		APIClientVersion: apiversioning.SemVer{Major: 1},
	}
}

func BuildOpenAPIDocument(info buildinfo.Info) (map[string]any, error) {
	data, err := json.Marshal(BuildAPI(info).OpenAPI())
	if err != nil {
		return nil, err
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	normalizeMetricsOpenAPIContent(doc)
	applyOpenAPIExamples(doc, info)
	return doc, nil
}

func normalizeMetricsOpenAPIContent(doc map[string]any) {
	paths, ok := doc["paths"].(map[string]any)
	if !ok {
		return
	}
	pathItem, ok := paths["/metrics"].(map[string]any)
	if !ok {
		return
	}
	get, ok := pathItem["get"].(map[string]any)
	if !ok {
		return
	}
	responses, ok := get["responses"].(map[string]any)
	if !ok {
		return
	}
	response, ok := responses["200"].(map[string]any)
	if !ok {
		return
	}
	response["content"] = map[string]any{
		"text/plain": map[string]any{
			"schema": map[string]any{"type": "string"},
		},
	}
}

func applyOpenAPIExamples(doc map[string]any, info buildinfo.Info) {
	paths, ok := doc["paths"].(map[string]any)
	if !ok {
		return
	}
	records := map[string]RouteRecord{}
	for _, record := range RuntimeRouteRecords(info) {
		record = normalizeRouteRecord(record)
		records[strings.ToUpper(record.Method)+" "+record.Path] = record
	}
	for path, item := range paths {
		operations, ok := item.(map[string]any)
		if !ok {
			continue
		}
		for method, rawOperation := range operations {
			if !isHTTPMethod(method) {
				continue
			}
			operation, ok := rawOperation.(map[string]any)
			if !ok {
				continue
			}
			record, hasRecord := records[strings.ToUpper(method)+" "+path]
			if hasRecord && record.Example != nil {
				operation["x-zapna-example"] = record.Example
			}
			applyOpenAPIRequestExamples(operation, doc, record, hasRecord)
			applyOpenAPIResponseExamples(operation, doc, record, hasRecord)
		}
	}
}

func applyOpenAPIRequestExamples(operation map[string]any, doc map[string]any, record RouteRecord, hasRecord bool) {
	requestBody, ok := operation["requestBody"].(map[string]any)
	if !ok {
		return
	}
	content, ok := requestBody["content"].(map[string]any)
	if !ok {
		return
	}
	for mediaType, rawMedia := range content {
		media, ok := rawMedia.(map[string]any)
		if !ok || mediaHasExample(media) {
			continue
		}
		example := openAPIExampleValueForSchema(media["schema"], doc, "")
		if isEmptyOpenAPIExample(example) && hasRecord {
			example = record.Example
		}
		if isEmptyOpenAPIExample(example) {
			example = map[string]any{"example": "redacted"}
		}
		if mediaType == ProblemContentType {
			continue
		}
		media["example"] = example
	}
}

func applyOpenAPIResponseExamples(operation map[string]any, doc map[string]any, record RouteRecord, hasRecord bool) {
	responses, ok := operation["responses"].(map[string]any)
	if !ok {
		return
	}
	for status, rawResponse := range responses {
		response, ok := rawResponse.(map[string]any)
		if !ok {
			continue
		}
		content, ok := response["content"].(map[string]any)
		if !ok {
			continue
		}
		for mediaType, rawMedia := range content {
			media, ok := rawMedia.(map[string]any)
			if !ok || mediaHasExample(media) {
				continue
			}
			if mediaType == ProblemContentType {
				media["example"] = openAPIProblemExample(status, record, hasRecord)
				continue
			}
			if mediaType == "text/plain" {
				media["example"] = "storefront_api_http_requests_total 0\n"
				continue
			}
			example := openAPIExampleValueForSchema(media["schema"], doc, "")
			if isEmptyOpenAPIExample(example) && hasRecord {
				example = record.Example
			}
			if isEmptyOpenAPIExample(example) {
				example = map[string]any{"status": "ok"}
			}
			media["example"] = example
		}
	}
}

func mediaHasExample(media map[string]any) bool {
	if _, ok := media["example"]; ok {
		return true
	}
	if examples, ok := media["examples"].(map[string]any); ok && len(examples) > 0 {
		return true
	}
	return false
}

func openAPIProblemExample(status string, record RouteRecord, hasRecord bool) map[string]any {
	statusCode := http.StatusInternalServerError
	if parsed, err := strconv.Atoi(status); err == nil {
		statusCode = parsed
	}
	code := problemCodeForExampleStatus(statusCode, record, hasRecord)
	spec := problemSpec(code)
	return map[string]any{
		"type":       "https://api.zapna.invalid/problems/" + spec.Code,
		"title":      spec.Title,
		"status":     statusCode,
		"code":       spec.Code,
		"detail":     spec.Detail,
		"request_id": "req_example_0000000000000000",
		"retryable":  spec.Retryable,
		"fields":     []any{},
		"meta":       map[string]any{},
	}
}

func problemCodeForExampleStatus(statusCode int, record RouteRecord, hasRecord bool) string {
	if hasRecord {
		for _, code := range record.ErrorCodes {
			if problemSpec(code).Status == statusCode {
				return code
			}
		}
		for _, code := range record.ErrorCodes {
			if problemSpec(code).Status >= 400 {
				return code
			}
		}
	}
	switch statusCode {
	case http.StatusBadRequest:
		return "request.validation_failed"
	case http.StatusUnauthorized:
		return "auth.identity_session_invalid"
	case http.StatusForbidden:
		return "permission.denied"
	case http.StatusNotFound:
		return "object.not_found"
	case http.StatusConflict:
		return "object.version_conflict"
	case http.StatusRequestEntityTooLarge:
		return "request.body_too_large"
	case http.StatusPreconditionRequired:
		return "request.precondition_required"
	case http.StatusTooManyRequests:
		return "rate.limit_exceeded"
	case http.StatusUpgradeRequired:
		return "api.internal_version_unsupported"
	case http.StatusServiceUnavailable:
		return "system.dependency_unready"
	default:
		return "system.internal"
	}
}

func openAPIExampleValueForSchema(schema any, doc map[string]any, fieldName string) any {
	return openAPIExampleValueForSchemaSeen(schema, doc, fieldName, map[string]struct{}{})
}

func openAPIExampleValueForSchemaSeen(schema any, doc map[string]any, fieldName string, seen map[string]struct{}) any {
	schemaMap, ok := schema.(map[string]any)
	if !ok {
		return nil
	}
	if ref, ok := schemaMap["$ref"].(string); ok {
		if _, exists := seen[ref]; exists {
			return nil
		}
		seen[ref] = struct{}{}
		if resolved := resolveOpenAPISchemaRef(doc, ref); resolved != nil {
			return openAPIExampleValueForSchemaSeen(resolved, doc, fieldName, seen)
		}
	}
	if values, ok := schemaMap["enum"].([]any); ok && len(values) > 0 {
		return values[0]
	}
	for _, composition := range []string{"const", "default"} {
		if value, ok := schemaMap[composition]; ok {
			return value
		}
	}
	for _, composition := range []string{"oneOf", "anyOf", "allOf"} {
		if values, ok := schemaMap[composition].([]any); ok && len(values) > 0 {
			return openAPIExampleValueForSchemaSeen(values[0], doc, fieldName, seen)
		}
	}
	switch openAPISchemaType(schemaMap) {
	case "object":
		return openAPIObjectExample(schemaMap, doc, seen)
	case "array":
		return []any{}
	case "integer", "number":
		return 1
	case "boolean":
		return false
	case "string":
		return openAPIStringExample(schemaMap, fieldName)
	default:
		if _, ok := schemaMap["properties"]; ok {
			return openAPIObjectExample(schemaMap, doc, seen)
		}
		return nil
	}
}

func resolveOpenAPISchemaRef(doc map[string]any, ref string) map[string]any {
	const prefix = "#/components/schemas/"
	if !strings.HasPrefix(ref, prefix) {
		return nil
	}
	components, ok := doc["components"].(map[string]any)
	if !ok {
		return nil
	}
	schemas, ok := components["schemas"].(map[string]any)
	if !ok {
		return nil
	}
	schema, _ := schemas[strings.TrimPrefix(ref, prefix)].(map[string]any)
	return schema
}

func openAPIObjectExample(schema map[string]any, doc map[string]any, seen map[string]struct{}) any {
	properties, ok := schema["properties"].(map[string]any)
	if !ok || len(properties) == 0 {
		return map[string]any{"example": "redacted"}
	}
	required := map[string]struct{}{}
	if requiredValues, ok := schema["required"].([]any); ok {
		for _, value := range requiredValues {
			if key, ok := value.(string); ok {
				required[key] = struct{}{}
			}
		}
	}
	keys := make([]string, 0, len(properties))
	if len(required) > 0 {
		for key := range required {
			if _, exists := properties[key]; exists {
				keys = append(keys, key)
			}
		}
	} else {
		for key := range properties {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	example := make(map[string]any, len(keys))
	for _, key := range keys {
		example[key] = openAPIExampleValueForSchemaSeen(properties[key], doc, key, cloneSeenRefs(seen))
	}
	return example
}

func cloneSeenRefs(seen map[string]struct{}) map[string]struct{} {
	clone := make(map[string]struct{}, len(seen))
	for key := range seen {
		clone[key] = struct{}{}
	}
	return clone
}

func openAPISchemaType(schema map[string]any) string {
	if value, ok := schema["type"].(string); ok {
		return value
	}
	if values, ok := schema["type"].([]any); ok {
		for _, value := range values {
			if kind, ok := value.(string); ok && kind != "null" {
				return kind
			}
		}
	}
	return ""
}

func openAPIStringExample(schema map[string]any, fieldName string) string {
	lowerField := strings.ToLower(fieldName)
	if strings.Contains(lowerField, "token") || strings.Contains(lowerField, "secret") ||
		strings.Contains(lowerField, "password") || strings.Contains(lowerField, "signature") ||
		strings.Contains(lowerField, "otp") || strings.Contains(lowerField, "phone") ||
		strings.Contains(lowerField, "email") || strings.Contains(lowerField, "cookie") {
		return "redacted_" + strings.ReplaceAll(strings.Trim(lowerField, "_"), "-", "_")
	}
	switch schema["format"] {
	case "uuid":
		return "00000000-0000-4000-8000-000000000000"
	case "date-time":
		return zeroServedAt().Format(time.RFC3339)
	case "date":
		return "1970-01-01"
	case "uri", "url":
		return "https://example.invalid/resource"
	default:
		return "example"
	}
}

func isEmptyOpenAPIExample(value any) bool {
	if value == nil {
		return true
	}
	if text, ok := value.(string); ok {
		return text == ""
	}
	if object, ok := value.(map[string]any); ok {
		return len(object) == 0
	}
	return false
}

func GenerateOpenAPIJSON(info buildinfo.Info) ([]byte, error) {
	doc, err := BuildOpenAPIDocument(info)
	if err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func OpenAPIRouteKeys(info buildinfo.Info) ([]string, error) {
	doc, err := BuildOpenAPIDocument(info)
	if err != nil {
		return nil, err
	}
	paths, ok := doc["paths"].(map[string]any)
	if !ok {
		return nil, nil
	}
	keys := []string{}
	for path, item := range paths {
		operations, ok := item.(map[string]any)
		if !ok {
			continue
		}
		for method := range operations {
			if isHTTPMethod(method) {
				keys = append(keys, strings.ToUpper(method)+" "+path)
			}
		}
	}
	sort.Strings(keys)
	return keys, nil
}

func WriteOpenAPIFile(path string, info buildinfo.Info) error {
	data, err := GenerateOpenAPIJSON(info)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func ApplyProblemEnvelope(app huma.API) {
	app.OpenAPI().Components.Schemas.Map()["ProblemEnvelope"] = &huma.Schema{
		Type:                 "object",
		AdditionalProperties: false,
		Required:             []string{"type", "title", "status", "code", "detail", "request_id", "retryable", "fields", "meta"},
		Properties: map[string]*huma.Schema{
			"type":       {Type: "string"},
			"title":      {Type: "string"},
			"status":     {Type: "integer"},
			"code":       {Type: "string", Enum: ProblemEnvelopeCodeValues(), Extensions: map[string]any{"x-zapna-enum-mode": "open"}},
			"detail":     {Type: "string"},
			"request_id": {Type: "string"},
			"retryable":  {Type: "boolean"},
			"fields":     {Type: "array", Items: &huma.Schema{Type: "object", AdditionalProperties: true}},
			"meta":       {Type: "object", AdditionalProperties: true},
		},
	}
	errorResponse := &huma.Response{
		Description: "Shared problem envelope.",
		Content: map[string]*huma.MediaType{
			ProblemContentType: {Schema: &huma.Schema{Ref: "#/components/schemas/ProblemEnvelope"}},
		},
	}
	for path, item := range app.OpenAPI().Paths {
		if item == nil {
			continue
		}
		for _, operation := range []*huma.Operation{
			item.Get,
			item.Put,
			item.Post,
			item.Delete,
			item.Options,
			item.Head,
			item.Patch,
			item.Trace,
		} {
			applyProblemResponses(path, operation, errorResponse)
		}
	}
}

func applyProblemResponses(path string, operation *huma.Operation, errorResponse *huma.Response) {
	if operation == nil {
		return
	}
	for code := range operation.Responses {
		if code == "default" || !strings.HasPrefix(code, "2") {
			operation.Responses[code] = errorResponse
		}
	}
	if suppressExplicitProblemStatusForCompatibility(path, "503") {
		delete(operation.Responses, "503")
	}
	operation.Responses["default"] = errorResponse
}

func suppressExplicitProblemStatusForCompatibility(path string, status string) bool {
	return status == "503" && (path == "/health" || path == "/readiness")
}

func sampleResponseMeta() ResponseMeta {
	return NewSuccessEnvelope(map[string]any{}, "", "v1", zeroServedAt()).Meta
}

func isHTTPMethod(method string) bool {
	switch strings.ToLower(method) {
	case "get", "put", "post", "delete", "options", "head", "patch", "trace":
		return true
	default:
		return false
	}
}

func zeroServedAt() time.Time {
	return time.Unix(0, 0).UTC()
}
