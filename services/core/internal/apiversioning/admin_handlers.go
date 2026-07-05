package apiversioning

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotencykey"
)

const (
	idempotencyStateInProgress = "in_progress"
	idempotencyStateCompleted  = "completed"
)

type AdminRequestContext struct {
	ActorID                    string
	ActorType                  string
	RequestID                  string
	IdempotencyKey             string
	Capabilities               []string
	FreshStepUp                bool
	ReleaseApproval            bool
	ReleaseApprovalActorID     string
	APIPlatformOwnerApproval   bool
	APIPlatformOwnerActorID    string
	SecuritySREApproval        bool
	SecuritySREApprovalActorID string
	ApproverActorIDs           []string
}

type AdminService struct {
	Store AdminStore
	Now   func() time.Time
}

type AdminStore interface {
	ListNamespaces(context.Context, NamespaceAdminFilter) ([]AdminNamespace, error)
	CreateNamespace(context.Context, AdminRequestContext, CreateNamespaceAdminRequest, APIVersionAuditPayload) (AdminNamespace, error)
	ListRoutes(context.Context, RouteAdminFilter) ([]AdminRoute, error)
	RegisterRoute(context.Context, AdminRequestContext, RegisterRouteAdminRequest, APIVersionAuditPayload) (AdminRoute, error)
	ResolveRouteSunsetGateEvidence(context.Context, string, string) (TrustedSunsetGateEvidence, error)
	PatchRoute(context.Context, AdminRequestContext, string, PatchRouteAdminRequest, APIVersionAuditPayload) (AdminRoute, error)
	CreateMobilePolicy(context.Context, AdminRequestContext, CreateMobilePolicyAdminRequest, APIVersionAuditPayload) (AdminMobilePolicy, error)
	GetMobilePolicy(context.Context, string) (AdminMobilePolicy, error)
	PatchMobilePolicy(context.Context, AdminRequestContext, string, PatchMobilePolicyAdminRequest, APIVersionAuditPayload) (AdminMobilePolicy, error)
	RecordEASRolloutDecision(context.Context, AdminRequestContext, string, RecordEASRolloutDecisionAdminRequest, APIVersionAuditPayload) (EASRolloutDecisionResult, error)
	ListMobilePolicies(context.Context, MobilePolicyAdminFilter) ([]AdminMobilePolicy, error)
	ListCompatibility(context.Context, CompatibilityAdminFilter) ([]CompatibilityAggregateBucket, error)
}

func NewAdminService(store AdminStore, now func() time.Time) AdminService {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return AdminService{Store: store, Now: now}
}

type codedAdminError struct {
	code string
	err  error
}

func (e codedAdminError) Error() string {
	return e.err.Error()
}

func (e codedAdminError) Unwrap() error {
	return e.err
}

func AdminProblemCode(err error) string {
	var coded codedAdminError
	if errors.As(err, &coded) {
		return coded.code
	}
	return ""
}

func adminError(code, message string) error {
	return codedAdminError{code: code, err: errors.New(message)}
}

type NamespaceAdminFilter struct {
	Surface  string
	Status   string
	APIMajor int32
}

type AdminNamespace struct {
	NamespaceID           string              `json:"namespace_id"`
	PathPrefix            string              `json:"path_prefix"`
	APIMajor              int32               `json:"api_major"`
	OwnerSpecID           string              `json:"owner_spec_id"`
	OwnerTeam             string              `json:"owner_team"`
	Surface               string              `json:"surface"`
	AllowedCallers        []string            `json:"allowed_callers"`
	AllowedTemplateValues map[string][]string `json:"allowed_template_values"`
	Status                string              `json:"status"`
	ExpectedVersion       int64               `json:"expected_version"`
	IdempotencyReplayed   bool                `json:"idempotency_replayed,omitempty"`
}

type CreateNamespaceAdminRequest struct {
	ExpectedVersion       int64               `json:"expected_version"`
	Reason                string              `json:"reason"`
	NamespaceID           string              `json:"namespace_id,omitempty"`
	PathPrefix            string              `json:"path_prefix"`
	OwnerSpecID           string              `json:"owner_spec_id"`
	OwnerTeam             string              `json:"owner_team"`
	Surface               string              `json:"surface"`
	AllowedCallers        []string            `json:"allowed_callers"`
	AllowedTemplateValues map[string][]string `json:"allowed_template_values"`
	generatedNamespaceID  bool
}

type RouteAdminFilter struct {
	NamespaceID  string
	Status       string
	RoutePattern string
	Method       string
	APIMajor     int32
}

type AdminRoute struct {
	RouteVersionID       string `json:"route_version_id"`
	NamespaceID          string `json:"namespace_id"`
	RoutePattern         string `json:"route_pattern"`
	Method               string `json:"method"`
	APIMajor             int32  `json:"api_major"`
	SchemaVersion        string `json:"schema_version"`
	Status               string `json:"status"`
	AuthClass            string `json:"auth_class"`
	IdempotencyRequired  bool   `json:"idempotency_required"`
	ForceUpgradeAllowed  bool   `json:"force_upgrade_allowed"`
	KillSwitchAllowed    bool   `json:"kill_switch_allowed"`
	ExpectedVersion      int64  `json:"expected_version"`
	EmergencyExceptionID string `json:"emergency_exception_id,omitempty"`
	EmergencySupportNote string `json:"emergency_support_note,omitempty"`
	IdempotencyReplayed  bool   `json:"idempotency_replayed,omitempty"`
}

type RegisterRouteAdminRequest struct {
	ExpectedVersion     int64          `json:"expected_version"`
	Reason              string         `json:"reason"`
	RouteVersionID      string         `json:"route_version_id,omitempty"`
	NamespaceID         string         `json:"namespace_id"`
	RoutePattern        string         `json:"route_pattern"`
	Method              string         `json:"method"`
	APIMajor            int32          `json:"api_major"`
	SchemaVersion       string         `json:"schema_version"`
	Status              string         `json:"status"`
	AuthClass           string         `json:"auth_class"`
	IdempotencyRequired bool           `json:"idempotency_required"`
	ForceUpgradeAllowed bool           `json:"force_upgrade_allowed"`
	KillSwitchAllowed   bool           `json:"kill_switch_allowed"`
	MobileImpactMatrix  map[string]any `json:"mobile_impact_matrix,omitempty"`
	SunsetGateEvidence  map[string]any `json:"sunset_gate_evidence,omitempty"`
	ReplacementRoute    string         `json:"replacement_route,omitempty"`
	MigrationDocURL     string         `json:"migration_doc_url,omitempty"`
	generatedRouteID    bool
}

type PatchRouteAdminRequest struct {
	ExpectedVersion       int64          `json:"expected_version"`
	Reason                string         `json:"reason"`
	Status                string         `json:"status"`
	ReplacementRoute      string         `json:"replacement_route,omitempty"`
	MigrationDocURL       string         `json:"migration_doc_url,omitempty"`
	MobileImpactMatrix    map[string]any `json:"mobile_impact_matrix,omitempty"`
	SunsetGateEvidence    map[string]any `json:"sunset_gate_evidence,omitempty"`
	DeprecatedAt          time.Time      `json:"deprecated_at,omitempty"`
	SunsetAt              time.Time      `json:"sunset_at,omitempty"`
	MobileImpactAnalyzed  bool           `json:"mobile_impact_analyzed,omitempty"`
	TelemetryGatesPassed  bool           `json:"telemetry_gates_passed,omitempty"`
	NoBlockingOldClient   bool           `json:"no_blocking_old_client_cohort,omitempty"`
	ReleaseOwnerApproved  bool           `json:"release_owner_approved,omitempty"`
	APIPlatformApproved   bool           `json:"api_platform_owner_approved,omitempty"`
	EmergencyExceptionID  string         `json:"emergency_exception_id,omitempty"`
	IncidentID            string         `json:"incident_id,omitempty"`
	FallbackPlan          string         `json:"fallback_plan,omitempty"`
	UserImpactNote        string         `json:"user_impact_note,omitempty"`
	SupportNote           string         `json:"support_note,omitempty"`
	SecuritySREApproved   bool           `json:"security_sre_approved,omitempty"`
	PostIncidentReviewDue time.Time      `json:"post_incident_review_due_at,omitempty"`

	trustedSunsetGateEvidence        SunsetGateEvidence
	trustedSunsetGateEvidencePayload map[string]any
	emergencyExceptionAuditPayload   *APIVersionAuditPayload
}

type TrustedSunsetGateEvidence struct {
	Evidence SunsetGateEvidence
	Payload  map[string]any
}

type MobilePolicyAdminFilter struct {
	App         string
	Platform    string
	Environment string
	Status      string
}

type AdminMobilePolicy struct {
	PolicyID                     string `json:"policy_id"`
	App                          string `json:"app"`
	Platform                     string `json:"platform"`
	Environment                  string `json:"environment"`
	MinSupportedNativeVersion    string `json:"min_supported_native_version"`
	RecommendedNativeVersion     string `json:"recommended_native_version"`
	MinSupportedRuntimeVersion   string `json:"min_supported_runtime_version"`
	MinSupportedAPIClientVersion string `json:"min_supported_api_client_version"`
	GracePeriodDays              int32  `json:"grace_period_days"`
	StoreURL                     string `json:"store_url"`
	ReleaseNotesURL              string `json:"release_notes_url"`
	DecisionMode                 string `json:"decision_mode"`
	Status                       string `json:"status"`
	Reason                       string `json:"reason"`
	ExpectedVersion              int64  `json:"expected_version"`
	EmergencyExceptionID         string `json:"emergency_exception_id,omitempty"`
	EmergencySupportNote         string `json:"emergency_support_note,omitempty"`
	IdempotencyReplayed          bool   `json:"idempotency_replayed,omitempty"`
}

type CreateMobilePolicyAdminRequest struct {
	ExpectedVersion              int64  `json:"expected_version"`
	Reason                       string `json:"reason"`
	PolicyID                     string `json:"policy_id,omitempty"`
	App                          string `json:"app"`
	Platform                     string `json:"platform"`
	Environment                  string `json:"environment"`
	MinSupportedNativeVersion    string `json:"min_supported_native_version"`
	RecommendedNativeVersion     string `json:"recommended_native_version"`
	MinSupportedRuntimeVersion   string `json:"min_supported_runtime_version"`
	MinSupportedAPIClientVersion string `json:"min_supported_api_client_version"`
	GracePeriodDays              int32  `json:"grace_period_days"`
	StoreURL                     string `json:"store_url"`
	ReleaseNotesURL              string `json:"release_notes_url"`
	DecisionMode                 string `json:"decision_mode"`
	Status                       string `json:"status"`
	RuntimeClientEvidenceID      string `json:"runtime_client_evidence_id"`
	generatedPolicyID            bool
}

type PatchMobilePolicyAdminRequest struct {
	ExpectedVersion         int64     `json:"expected_version"`
	Status                  string    `json:"status"`
	Reason                  string    `json:"reason"`
	StagingSmokeEvidenceID  string    `json:"staging_smoke_evidence_id"`
	DeviceLabProofID        string    `json:"device_lab_proof_id"`
	RollbackPlan            string    `json:"rollback_plan"`
	RequiredTranslationsID  string    `json:"required_translations_id"`
	ReleaseOwnerApprovalID  string    `json:"release_owner_approval_id"`
	EmergencyExceptionID    string    `json:"emergency_exception_id,omitempty"`
	IncidentID              string    `json:"incident_id,omitempty"`
	FallbackPlan            string    `json:"fallback_plan,omitempty"`
	UserImpactNote          string    `json:"user_impact_note,omitempty"`
	SupportNote             string    `json:"support_note,omitempty"`
	PostIncidentReviewDueAt time.Time `json:"post_incident_review_due_at,omitempty"`

	emergencyExceptionAuditPayload *APIVersionAuditPayload
}

type RecordEASRolloutDecisionAdminRequest struct {
	ExpectedVersion         int64              `json:"expected_version"`
	Decision                string             `json:"decision"`
	FromState               string             `json:"from_state"`
	ToState                 string             `json:"to_state"`
	FromPercentage          *int               `json:"from_percentage,omitempty"`
	ToPercentage            *int               `json:"to_percentage,omitempty"`
	EASUpdateGroupID        string             `json:"eas_update_group_id"`
	RollbackArtifactID      string             `json:"rollback_artifact_id,omitempty"`
	Evidence                EASRolloutEvidence `json:"evidence"`
	Reason                  string             `json:"reason"`
	ReleaseApprovalActorID  string             `json:"release_approval_actor_id"`
	EmergencyExceptionID    string             `json:"emergency_exception_id,omitempty"`
	IncidentID              string             `json:"incident_id,omitempty"`
	FallbackPlan            string             `json:"fallback_plan,omitempty"`
	UserImpactNote          string             `json:"user_impact_note,omitempty"`
	PostIncidentReviewDueAt time.Time          `json:"post_incident_review_due_at,omitempty"`

	emergencyExceptionAuditPayload *APIVersionAuditPayload
}

type CompatibilityAdminFilter struct {
	App          string
	Platform     string
	RoutePattern string
	Method       string
	Decision     string
	WindowStart  time.Time
	WindowEnd    time.Time
}

type CompatibilityAggregateBucket struct {
	ObservationID               string    `json:"observation_id"`
	BucketStart                 time.Time `json:"bucket_start"`
	App                         string    `json:"app,omitempty"`
	Platform                    string    `json:"platform,omitempty"`
	RoutePattern                string    `json:"route_pattern"`
	Method                      string    `json:"method"`
	Decision                    string    `json:"decision"`
	CohortType                  string    `json:"cohort_type"`
	VersionBucket               string    `json:"version_bucket"`
	RequestCount                int64     `json:"request_count"`
	UnsupportedRequestCount     int64     `json:"unsupported_request_count"`
	DistinctInstallCountRounded int64     `json:"distinct_install_count_rounded,omitempty"`
	PrivacyThresholdMet         bool      `json:"privacy_threshold_met"`
	Suppressed                  bool      `json:"suppressed"`
	SourceWindowStart           time.Time `json:"source_window_start"`
	SourceWindowEnd             time.Time `json:"source_window_end"`
}

type CompatibilityAdminResult struct {
	Buckets []CompatibilityAggregateBucket `json:"buckets"`
}

func (r CompatibilityAdminResult) String() string {
	body, _ := json.Marshal(r)
	return string(body)
}

func (s AdminService) ListNamespaces(ctx context.Context, actor AdminRequestContext, filter NamespaceAdminFilter) ([]AdminNamespace, error) {
	if err := s.require(actor, CapabilityAPIVersioningRead); err != nil {
		return nil, err
	}
	return s.Store.ListNamespaces(ctx, filter)
}

func (s AdminService) CreateNamespace(ctx context.Context, actor AdminRequestContext, request CreateNamespaceAdminRequest) (AdminNamespace, error) {
	if err := s.requireMutation(actor, CapabilityAPIVersioningNamespaceWrite); err != nil {
		return AdminNamespace{}, err
	}
	if request.ExpectedVersion != 0 || strings.TrimSpace(request.Reason) == "" || request.PathPrefix == "" ||
		request.OwnerSpecID == "" || request.OwnerTeam == "" || request.Surface == "" || len(request.AllowedCallers) == 0 {
		return AdminNamespace{}, adminError("request.validation_failed", "namespace mutation requires expected_version 0, reason, owner, surface, and callers")
	}
	if err := ValidateNamespacePrefix(request.PathPrefix, request.AllowedTemplateValues); err != nil {
		return AdminNamespace{}, adminError("request.validation_failed", err.Error())
	}
	if request.NamespaceID == "" {
		request.generatedNamespaceID = true
		request.NamespaceID = newAdminUUID()
	}
	payload := s.auditPayload(actor, "api_version.namespace_created", CapabilityAPIVersioningNamespaceWrite, "namespace", request.NamespaceID, request.ExpectedVersion, 1, request.Reason, map[string]any{
		"namespace_id":  request.NamespaceID,
		"path_prefix":   request.PathPrefix,
		"api_major":     mustAPIMajor(request.PathPrefix),
		"owner_spec_id": request.OwnerSpecID,
		"surface":       request.Surface,
	})
	if err := ValidateAPIVersionAuditPayload(payload); err != nil {
		return AdminNamespace{}, adminError("request.validation_failed", err.Error())
	}
	return s.Store.CreateNamespace(ctx, actor, request, payload)
}

func (s AdminService) RegisterRoute(ctx context.Context, actor AdminRequestContext, request RegisterRouteAdminRequest) (AdminRoute, error) {
	if err := s.requireMutation(actor, CapabilityAPIVersioningRouteWrite); err != nil {
		return AdminRoute{}, err
	}
	if request.ExpectedVersion != 0 || request.Reason == "" || request.NamespaceID == "" || request.RoutePattern == "" ||
		request.Method == "" || request.SchemaVersion == "" || request.Status == "" || request.AuthClass == "" {
		return AdminRoute{}, adminError("request.validation_failed", "route registration is missing required fields")
	}
	if len(request.SunsetGateEvidence) > 0 {
		return AdminRoute{}, adminError("request.validation_failed", "route registration cannot accept sunset gate evidence")
	}
	if request.RouteVersionID == "" {
		request.generatedRouteID = true
		request.RouteVersionID = newAdminUUID()
	}
	request.SunsetGateEvidence = nil
	payload := s.auditPayload(actor, "api_version.route_registered", CapabilityAPIVersioningRouteWrite, "route", request.RouteVersionID, 0, 1, request.Reason, map[string]any{
		"route_version_id":     request.RouteVersionID,
		"route_pattern":        request.RoutePattern,
		"method":               strings.ToUpper(request.Method),
		"api_major":            int(request.APIMajor),
		"namespace_id":         request.NamespaceID,
		"auth_class":           request.AuthClass,
		"idempotency_required": request.IdempotencyRequired,
	})
	if err := ValidateAPIVersionAuditPayload(payload); err != nil {
		return AdminRoute{}, adminError("request.validation_failed", err.Error())
	}
	return s.Store.RegisterRoute(ctx, actor, request, payload)
}

func (s AdminService) ListRoutes(ctx context.Context, actor AdminRequestContext, filter RouteAdminFilter) ([]AdminRoute, error) {
	if err := s.require(actor, CapabilityAPIVersioningRead); err != nil {
		return nil, err
	}
	return s.Store.ListRoutes(ctx, filter)
}

func (s AdminService) PatchRoute(ctx context.Context, actor AdminRequestContext, routeVersionID string, request PatchRouteAdminRequest) (AdminRoute, error) {
	if err := s.requireMutation(actor, CapabilityAPIVersioningRouteWrite); err != nil {
		return AdminRoute{}, err
	}
	if routeVersionID == "" || request.ExpectedVersion <= 0 || strings.TrimSpace(request.Reason) == "" || request.Status == "" {
		return AdminRoute{}, adminError("request.validation_failed", "route patch requires route_version_id, expected_version, status, and reason")
	}
	if routePatchRequestsEmergencySunset(request) {
		return AdminRoute{}, adminError("auth.capability_denied", "emergency sunset requires the dedicated emergency endpoint")
	}
	if RouteLifecycleStatus(request.Status) == RouteStatusSunset {
		if !actor.ReleaseApproval {
			return AdminRoute{}, adminError("auth.capability_denied", "route sunset requires release-owner approval")
		}
		if !actor.APIPlatformOwnerApproval {
			return AdminRoute{}, adminError("auth.two_person_required", "route sunset requires API platform owner approval")
		}
		if !hasTwoDistinctApprovers(actor.ActorID, actor.ApproverActorIDs) {
			return AdminRoute{}, adminError("auth.two_person_required", "route sunset requires release-owner and API platform owner approval actors")
		}
		request.ReleaseOwnerApproved = true
		request.APIPlatformApproved = true
		if request.EmergencyExceptionID == "" && request.IncidentID == "" {
			evidenceID := requestedSunsetGateEvidenceID(request.SunsetGateEvidence)
			if evidenceID == "" {
				return AdminRoute{}, adminError("request.validation_failed", "route sunset requires restricted sunset gate evidence ID")
			}
			trusted, err := s.Store.ResolveRouteSunsetGateEvidence(ctx, routeVersionID, evidenceID)
			if err != nil {
				return AdminRoute{}, err
			}
			if !trusted.Evidence.Valid() {
				return AdminRoute{}, adminError("request.validation_failed", "restricted sunset gate evidence did not pass")
			}
			request.trustedSunsetGateEvidence = trusted.Evidence
			request.trustedSunsetGateEvidencePayload = trusted.Payload
		}
	}
	details, eventName := routeAuditDetails(routeVersionID, request)
	if eventName == "api_version.route_sunset" {
		details["approver_actor_ids"] = trustedApproverActorIDs(actor)
	}
	payload := s.auditPayload(actor, eventName, CapabilityAPIVersioningRouteWrite, "route", routeVersionID, request.ExpectedVersion, request.ExpectedVersion+1, request.Reason, details)
	if err := ValidateAPIVersionAuditPayload(payload); err != nil {
		return AdminRoute{}, adminError("request.validation_failed", err.Error())
	}
	return s.Store.PatchRoute(ctx, actor, routeVersionID, request, payload)
}

func (s AdminService) EmergencySunsetRoute(ctx context.Context, actor AdminRequestContext, routeVersionID string, request PatchRouteAdminRequest) (AdminRoute, error) {
	if err := s.requireMutation(actor, CapabilityAPIVersioningEmergencySunset); err != nil {
		return AdminRoute{}, err
	}
	request.Status = string(RouteStatusSunset)
	request.APIPlatformApproved = actor.APIPlatformOwnerApproval
	request.SecuritySREApproved = actor.SecuritySREApproval
	details, _ := routeAuditDetails(routeVersionID, request)
	payload := s.auditPayload(actor, "api_version.route_emergency_sunset", CapabilityAPIVersioningEmergencySunset, "route", routeVersionID, request.ExpectedVersion, request.ExpectedVersion+1, request.Reason, details)
	if err := ValidateAPIVersionAuditPayload(payload); err != nil {
		return AdminRoute{}, adminError("request.validation_failed", err.Error())
	}
	exceptionPayload := s.emergencyExceptionCreatedAuditPayload(actor, CapabilityAPIVersioningEmergencySunset, "route", request.EmergencyExceptionID, request.IncidentID, emergencySupportNoteFromRequest(request), request.PostIncidentReviewDue, request.Reason)
	if err := ValidateAPIVersionAuditPayload(exceptionPayload); err != nil {
		return AdminRoute{}, adminError("request.validation_failed", err.Error())
	}
	request.emergencyExceptionAuditPayload = &exceptionPayload
	return s.Store.PatchRoute(ctx, actor, routeVersionID, request, payload)
}

func (s AdminService) CreateMobilePolicy(ctx context.Context, actor AdminRequestContext, request CreateMobilePolicyAdminRequest) (AdminMobilePolicy, error) {
	if err := s.requireMutation(actor, CapabilityAPIVersioningMobilePolicyWrite); err != nil {
		return AdminMobilePolicy{}, err
	}
	if request.ExpectedVersion != 0 || request.Reason == "" || request.App == "" || request.Platform == "" || request.Environment == "" ||
		request.MinSupportedNativeVersion == "" || request.RecommendedNativeVersion == "" || request.MinSupportedRuntimeVersion == "" ||
		request.MinSupportedAPIClientVersion == "" || request.ReleaseNotesURL == "" || request.DecisionMode == "" || request.Status == "" ||
		request.RuntimeClientEvidenceID == "" {
		return AdminMobilePolicy{}, adminError("request.validation_failed", "mobile policy request is missing required evidence")
	}
	if request.Status != "draft" {
		return AdminMobilePolicy{}, adminError("request.validation_failed", "mobile policy creation must start as draft")
	}
	if (request.DecisionMode == DecisionModeEnforce || request.DecisionMode == DecisionModeEmergencyEnforce) && request.StoreURL == "" {
		return AdminMobilePolicy{}, adminError("request.validation_failed", "force-upgrade-capable policy requires store URL")
	}
	if request.PolicyID == "" {
		request.generatedPolicyID = true
		request.PolicyID = newAdminUUID()
	}
	payload := s.auditPayload(actor, "api_version.mobile_policy_created", CapabilityAPIVersioningMobilePolicyWrite, "mobile_policy", request.PolicyID, 0, 1, request.Reason, map[string]any{
		"policy_id":                        request.PolicyID,
		"app":                              request.App,
		"platform":                         request.Platform,
		"environment":                      request.Environment,
		"min_supported_native_version":     request.MinSupportedNativeVersion,
		"recommended_native_version":       request.RecommendedNativeVersion,
		"min_supported_runtime_version":    request.MinSupportedRuntimeVersion,
		"min_supported_api_client_version": request.MinSupportedAPIClientVersion,
		"decision_mode":                    request.DecisionMode,
		"grace_period_days":                request.GracePeriodDays,
	})
	if err := ValidateAPIVersionAuditPayload(payload); err != nil {
		return AdminMobilePolicy{}, adminError("request.validation_failed", err.Error())
	}
	return s.Store.CreateMobilePolicy(ctx, actor, request, payload)
}

func (s AdminService) PatchMobilePolicy(ctx context.Context, actor AdminRequestContext, policyID string, request PatchMobilePolicyAdminRequest) (AdminMobilePolicy, error) {
	if err := s.requireMutation(actor, CapabilityAPIVersioningMobilePolicyWrite); err != nil {
		return AdminMobilePolicy{}, err
	}
	if policyID == "" || request.ExpectedVersion <= 0 || request.Status == "" || request.Reason == "" {
		return AdminMobilePolicy{}, adminError("request.validation_failed", "mobile policy patch requires policy, expected_version, status, and reason")
	}
	if request.Status != "active" && mobilePolicyPatchHasEmergencyFields(request) {
		return AdminMobilePolicy{}, adminError("request.validation_failed", "emergency exception evidence is only allowed for active emergency mobile policy activation")
	}
	if request.Status == "active" && (request.StagingSmokeEvidenceID == "" || request.DeviceLabProofID == "" ||
		request.RollbackPlan == "" || request.RequiredTranslationsID == "" || request.ReleaseOwnerApprovalID == "") {
		return AdminMobilePolicy{}, adminError("request.validation_failed", "mobile policy activation requires smoke, device-lab, rollback, translations, and release approval evidence")
	}
	if request.Status == "active" {
		if !actor.ReleaseApproval || actor.ReleaseApprovalActorID == "" {
			return AdminMobilePolicy{}, adminError("auth.capability_denied", "mobile policy activation requires trusted release-owner approval")
		}
	}
	policy, err := s.Store.GetMobilePolicy(ctx, policyID)
	if err != nil {
		return AdminMobilePolicy{}, err
	}
	if request.Status == "active" && (policy.DecisionMode == DecisionModeEmergencyEnforce || request.EmergencyExceptionID != "" || request.IncidentID != "") {
		if err := validateMobilePolicyEmergencyActivation(actor, request); err != nil {
			return AdminMobilePolicy{}, err
		}
		exceptionPayload := s.emergencyExceptionCreatedAuditPayload(actor, CapabilityAPIVersioningMobilePolicyWrite, "mobile_policy", request.EmergencyExceptionID, request.IncidentID, mobilePolicyEmergencySupportNoteFromRequest(request), request.PostIncidentReviewDueAt, request.Reason)
		if err := ValidateAPIVersionAuditPayload(exceptionPayload); err != nil {
			return AdminMobilePolicy{}, adminError("request.validation_failed", err.Error())
		}
		request.emergencyExceptionAuditPayload = &exceptionPayload
	}
	payload := s.auditPayload(actor, "api_version.mobile_policy_activated", CapabilityAPIVersioningMobilePolicyWrite, "mobile_policy", policyID, request.ExpectedVersion, request.ExpectedVersion+1, request.Reason, mobilePolicyActivationAuditDetails(policy, request, actor))
	if err := ValidateAPIVersionAuditPayload(payload); err != nil {
		return AdminMobilePolicy{}, adminError("request.validation_failed", err.Error())
	}
	return s.Store.PatchMobilePolicy(ctx, actor, policyID, request, payload)
}

func (s AdminService) ListMobilePolicies(ctx context.Context, actor AdminRequestContext, filter MobilePolicyAdminFilter) ([]AdminMobilePolicy, error) {
	if err := s.require(actor, CapabilityAPIVersioningRead); err != nil {
		return nil, err
	}
	return s.Store.ListMobilePolicies(ctx, filter)
}

func (s AdminService) RecordEASRolloutDecision(ctx context.Context, actor AdminRequestContext, rolloutID string, request RecordEASRolloutDecisionAdminRequest) (EASRolloutDecisionResult, error) {
	if err := s.requireMutation(actor, CapabilityAPIVersioningEASRolloutWrite); err != nil {
		return EASRolloutDecisionResult{}, err
	}
	if rolloutID == "" || request.ExpectedVersion <= 0 || request.Decision == "" || request.FromState == "" || request.ToState == "" ||
		request.EASUpdateGroupID == "" || request.Reason == "" {
		return EASRolloutDecisionResult{}, adminError("api.invalid_eas_rollout_decision", "rollout decision is missing required fields")
	}
	if !actor.ReleaseApproval || actor.ReleaseApprovalActorID == "" {
		return EASRolloutDecisionResult{}, adminError("auth.capability_denied", "EAS rollout decision requires trusted release approval")
	}
	if !isEASRollbackDecision(EASRolloutDecisionKind(request.Decision)) && easRolloutDecisionHasEmergencyFields(request) {
		return EASRolloutDecisionResult{}, adminError("api.invalid_eas_rollout_decision", "emergency exception evidence is only allowed for rollback decisions")
	}
	if isEASRollbackDecision(EASRolloutDecisionKind(request.Decision)) {
		if err := validateEASRollbackEmergencySupportNote(actor, request); err != nil {
			return EASRolloutDecisionResult{}, err
		}
		exceptionPayload := s.emergencyExceptionCreatedAuditPayload(actor, CapabilityAPIVersioningEASRolloutWrite, "eas_rollout", request.EmergencyExceptionID, request.IncidentID, request.Evidence.SupportNote, request.PostIncidentReviewDueAt, request.Reason)
		if err := ValidateAPIVersionAuditPayload(exceptionPayload); err != nil {
			return EASRolloutDecisionResult{}, adminError("request.validation_failed", err.Error())
		}
		request.emergencyExceptionAuditPayload = &exceptionPayload
	}
	request.ReleaseApprovalActorID = actor.ReleaseApprovalActorID
	decisionID := newAdminUUID()
	payload := s.auditPayload(actor, "api_version.eas_rollout_decision", CapabilityAPIVersioningEASRolloutWrite, "eas_rollout", rolloutID, request.ExpectedVersion, request.ExpectedVersion+1, request.Reason, map[string]any{
		"rollout_id":                rolloutID,
		"decision_id":               decisionID,
		"decision":                  request.Decision,
		"from_state":                request.FromState,
		"to_state":                  request.ToState,
		"from_percentage":           percentageDetail(request.FromPercentage),
		"to_percentage":             percentageDetail(request.ToPercentage),
		"eas_update_group_id":       request.EASUpdateGroupID,
		"metrics_window_start":      request.Evidence.MetricsWindowStart.UTC().Format(time.RFC3339),
		"metrics_window_end":        request.Evidence.MetricsWindowEnd.UTC().Format(time.RFC3339),
		"release_approval_actor_id": actor.ReleaseApprovalActorID,
	})
	if request.EmergencyExceptionID != "" {
		payload.Details["emergency_exception_id"] = request.EmergencyExceptionID
		payload.Details["incident_id"] = request.IncidentID
		payload.Details["support_note"] = request.Evidence.SupportNote
		payload.Details["post_incident_review_due_at"] = request.PostIncidentReviewDueAt.UTC().Format(time.RFC3339)
	}
	if err := ValidateAPIVersionAuditPayload(payload); err != nil {
		return EASRolloutDecisionResult{}, adminError("request.validation_failed", err.Error())
	}
	return s.Store.RecordEASRolloutDecision(ctx, actor, rolloutID, request, payload)
}

func (s AdminService) GetCompatibility(ctx context.Context, actor AdminRequestContext, filter CompatibilityAdminFilter) (CompatibilityAdminResult, error) {
	if err := s.require(actor, CapabilityAPIVersioningRead); err != nil {
		return CompatibilityAdminResult{}, err
	}
	buckets, err := s.Store.ListCompatibility(ctx, filter)
	if err != nil {
		return CompatibilityAdminResult{}, err
	}
	for index := range buckets {
		if !buckets[index].PrivacyThresholdMet || buckets[index].DistinctInstallCountRounded < 50 {
			buckets[index].Suppressed = true
			buckets[index].RequestCount = 0
			buckets[index].UnsupportedRequestCount = 0
			buckets[index].DistinctInstallCountRounded = 0
		}
	}
	return CompatibilityAdminResult{Buckets: buckets}, nil
}

func (s AdminService) require(actor AdminRequestContext, capability string) error {
	decision := EvaluateAPIVersioningPermission(PermissionInput{
		RequiredCapability:       capability,
		ActorType:                valueOrDefault(actor.ActorType, ActorTypeHuman),
		ActorID:                  actor.ActorID,
		Capabilities:             actor.Capabilities,
		FreshStepUp:              actor.FreshStepUp,
		ReleaseApproval:          actor.ReleaseApproval,
		APIPlatformOwnerApproval: actor.APIPlatformOwnerApproval,
		SecuritySREApproval:      actor.SecuritySREApproval,
		ApproverActorIDs:         actor.ApproverActorIDs,
	})
	if decision.Allowed {
		return nil
	}
	return adminError(decision.Code, decision.Reason)
}

func (s AdminService) requireMutation(actor AdminRequestContext, capability string) error {
	if err := s.require(actor, capability); err != nil {
		return err
	}
	if err := idempotencykey.Validate(actor.IdempotencyKey); err != nil {
		return adminError(err.Error(), "valid Idempotency-Key is required")
	}
	if actor.ActorID == "" || actor.RequestID == "" {
		return adminError("auth.identity_session_invalid", "actor and request context are required")
	}
	return nil
}

func (s AdminService) auditPayload(actor AdminRequestContext, eventName, capability, entityType, entityID string, expectedVersion, newVersion int64, reason string, details map[string]any) APIVersionAuditPayload {
	return APIVersionAuditPayload{
		EventName:                eventName,
		SchemaVersion:            DefaultAuditPayloadSchemaVersion,
		EventID:                  newAdminUUID(),
		OccurredAt:               s.Now().UTC(),
		ActorType:                valueOrDefault(actor.ActorType, ActorTypeHuman),
		ActorID:                  actor.ActorID,
		Capability:               capability,
		RequestID:                actor.RequestID,
		IdempotencyRecordScope:   capability,
		IdempotencyRecordRefHash: SafeIdempotencyReferenceHash(actor.IdempotencyKey),
		EntityType:               entityType,
		EntityID:                 entityID,
		ExpectedVersion:          &expectedVersion,
		NewVersion:               &newVersion,
		Reason:                   reason,
		EvidenceIDs:              evidenceIDsFromDetails(details),
		PrivacyClass:             PrivacyClassOperationalAudit,
		Details:                  details,
	}
}

func (s AdminService) emergencyExceptionCreatedAuditPayload(actor AdminRequestContext, capability, scope, emergencyExceptionID, incidentID, supportNote string, reviewDueAt time.Time, reason string) APIVersionAuditPayload {
	return s.auditPayload(actor, "api_version.emergency_exception_created", capability, "emergency_exception", emergencyExceptionID, 0, 1, reason, map[string]any{
		"emergency_exception_id": emergencyExceptionID,
		"incident_id":            incidentID,
		"scope":                  scope,
		"approvals":              emergencyApprovalAuditDetails(actor),
		"support_note":           strings.TrimSpace(supportNote),
		"review_due_at":          reviewDueAt.UTC().Format(time.RFC3339),
	})
}

func emergencyApprovalAuditDetails(actor AdminRequestContext) map[string]any {
	apiPlatformApprover, securityApprover := emergencyApproverIDs(actor)
	if strings.TrimSpace(actor.APIPlatformOwnerActorID) != "" {
		apiPlatformApprover = strings.TrimSpace(actor.APIPlatformOwnerActorID)
	}
	if strings.TrimSpace(actor.SecuritySREApprovalActorID) != "" {
		securityApprover = strings.TrimSpace(actor.SecuritySREApprovalActorID)
	}
	return map[string]any{
		"api_platform_owner_actor_id": apiPlatformApprover,
		"security_sre_actor_id":       securityApprover,
	}
}

func routeAuditDetails(routeVersionID string, request PatchRouteAdminRequest) (map[string]any, string) {
	switch RouteLifecycleStatus(request.Status) {
	case RouteStatusDeprecated:
		return map[string]any{
			"route_version_id":     routeVersionID,
			"deprecated_at":        request.DeprecatedAt.UTC().Format(time.RFC3339),
			"sunset_at":            request.SunsetAt.UTC().Format(time.RFC3339),
			"replacement_route":    request.ReplacementRoute,
			"migration_doc_url":    request.MigrationDocURL,
			"mobile_impact_matrix": nonNilMap(request.MobileImpactMatrix),
		}, "api_version.route_deprecated"
	case RouteStatusSunset:
		if request.EmergencyExceptionID != "" || request.IncidentID != "" {
			return map[string]any{
				"route_version_id":            routeVersionID,
				"emergency_exception_id":      request.EmergencyExceptionID,
				"incident_id":                 request.IncidentID,
				"fallback_plan":               request.FallbackPlan,
				"support_note":                emergencySupportNoteFromRequest(request),
				"post_incident_review_due_at": request.PostIncidentReviewDue.UTC().Format(time.RFC3339),
			}, "api_version.route_emergency_sunset"
		}
		return map[string]any{
			"route_version_id":     routeVersionID,
			"sunset_at":            request.SunsetAt.UTC().Format(time.RFC3339),
			"sunset_gate_evidence": sunsetGateEvidenceAuditPayload(request),
			"approver_actor_ids":   []string{},
		}, "api_version.route_sunset"
	default:
		return map[string]any{
			"route_version_id":     routeVersionID,
			"sunset_at":            request.SunsetAt.UTC().Format(time.RFC3339),
			"sunset_gate_evidence": sunsetGateEvidenceAuditPayload(request),
			"approver_actor_ids":   []string{},
		}, "api_version.route_sunset"
	}
}

func mobilePolicyActivationAuditDetails(policy AdminMobilePolicy, request PatchMobilePolicyAdminRequest, actor AdminRequestContext) map[string]any {
	details := map[string]any{
		"policy_id":                 policy.PolicyID,
		"app":                       policy.App,
		"platform":                  policy.Platform,
		"environment":               policy.Environment,
		"decision_mode":             policy.DecisionMode,
		"staging_smoke_evidence_id": request.StagingSmokeEvidenceID,
		"rollback_plan":             request.RollbackPlan,
		"release_approval_id":       request.ReleaseOwnerApprovalID,
		"release_approval_actor_id": actor.ReleaseApprovalActorID,
	}
	if request.EmergencyExceptionID != "" {
		details["emergency_exception_id"] = request.EmergencyExceptionID
		details["incident_id"] = request.IncidentID
		details["fallback_plan"] = request.FallbackPlan
		details["support_note"] = mobilePolicyEmergencySupportNoteFromRequest(request)
		details["post_incident_review_due_at"] = request.PostIncidentReviewDueAt.UTC().Format(time.RFC3339)
	}
	return details
}

func validateMobilePolicyEmergencyActivation(actor AdminRequestContext, request PatchMobilePolicyAdminRequest) error {
	if request.EmergencyExceptionID == "" || request.IncidentID == "" || request.FallbackPlan == "" ||
		strings.TrimSpace(request.SupportNote) == "" || request.PostIncidentReviewDueAt.IsZero() {
		return adminError("request.validation_failed", "emergency mobile policy activation requires incident, emergency exception, fallback, support note, and review due date")
	}
	if !actor.APIPlatformOwnerApproval || !actor.SecuritySREApproval || !hasTwoDistinctApprovers(actor.ActorID, actor.ApproverActorIDs) {
		return adminError("auth.two_person_required", "emergency mobile policy activation requires API platform and Security/SRE approval")
	}
	return nil
}

func validateEASRollbackEmergencySupportNote(actor AdminRequestContext, request RecordEASRolloutDecisionAdminRequest) error {
	if request.EmergencyExceptionID == "" || request.IncidentID == "" || request.FallbackPlan == "" ||
		strings.TrimSpace(request.Evidence.SupportNote) == "" || request.PostIncidentReviewDueAt.IsZero() {
		return adminError("request.validation_failed", "EAS rollback requires emergency exception support note evidence")
	}
	if !actor.SecuritySREApproval || !hasTwoDistinctApprovers(actor.ActorID, actor.ApproverActorIDs) {
		return adminError("auth.two_person_required", "EAS rollback support note requires Security/SRE approval")
	}
	return nil
}

func validateMobilePolicyEmergencyStoreBoundary(request PatchMobilePolicyAdminRequest) error {
	if !mobilePolicyPatchHasEmergencyFields(request) && request.emergencyExceptionAuditPayload == nil {
		return nil
	}
	if request.Status != "active" {
		return adminError("request.validation_failed", "emergency exception evidence is only allowed for active emergency mobile policy activation")
	}
	return validateEmergencyExceptionAuditPair(request.emergencyExceptionAuditPayload, request.EmergencyExceptionID, "request.validation_failed")
}

func validateEASRolloutEmergencyStoreBoundary(request RecordEASRolloutDecisionAdminRequest) error {
	if !easRolloutDecisionHasEmergencyFields(request) && request.emergencyExceptionAuditPayload == nil {
		return nil
	}
	if !isEASRollbackDecision(EASRolloutDecisionKind(request.Decision)) {
		return adminError("api.invalid_eas_rollout_decision", "emergency exception evidence is only allowed for rollback decisions")
	}
	return validateEmergencyExceptionAuditPair(request.emergencyExceptionAuditPayload, request.EmergencyExceptionID, "api.invalid_eas_rollout_decision")
}

func validateEmergencyExceptionAuditPair(payload *APIVersionAuditPayload, emergencyExceptionID string, code string) error {
	if payload == nil {
		return adminError(code, "emergency exception audit payload is required")
	}
	if strings.TrimSpace(emergencyExceptionID) == "" ||
		payload.EventName != "api_version.emergency_exception_created" ||
		payload.EntityType != "emergency_exception" ||
		payload.EntityID != emergencyExceptionID {
		return adminError(code, "emergency exception audit payload does not match the requested exception")
	}
	return nil
}

func routePatchRequestsEmergencySunset(request PatchRouteAdminRequest) bool {
	return RouteLifecycleStatus(request.Status) == RouteStatusSunset &&
		(request.EmergencyExceptionID != "" ||
			request.IncidentID != "" ||
			request.FallbackPlan != "" ||
			request.UserImpactNote != "" ||
			request.SupportNote != "" ||
			request.SecuritySREApproved ||
			!request.PostIncidentReviewDue.IsZero())
}

func mobilePolicyEmergencySupportNoteFromRequest(request PatchMobilePolicyAdminRequest) string {
	return strings.TrimSpace(request.SupportNote)
}

func mobilePolicyPatchHasEmergencyFields(request PatchMobilePolicyAdminRequest) bool {
	return request.EmergencyExceptionID != "" ||
		request.IncidentID != "" ||
		request.FallbackPlan != "" ||
		request.UserImpactNote != "" ||
		request.SupportNote != "" ||
		!request.PostIncidentReviewDueAt.IsZero()
}

func isEASRollbackDecision(decision EASRolloutDecisionKind) bool {
	return decision == EASRolloutDecisionRevertUpdate ||
		decision == EASRolloutDecisionRepublishPrevious ||
		decision == EASRolloutDecisionRollbackBinary
}

func easRolloutDecisionHasEmergencyFields(request RecordEASRolloutDecisionAdminRequest) bool {
	return request.EmergencyExceptionID != "" ||
		request.IncidentID != "" ||
		request.FallbackPlan != "" ||
		request.UserImpactNote != "" ||
		!request.PostIncidentReviewDueAt.IsZero()
}

func trustedApproverActorIDs(actor AdminRequestContext) []string {
	result := []string{}
	seen := map[string]struct{}{}
	for _, approver := range actor.ApproverActorIDs {
		approver = strings.TrimSpace(approver)
		if approver == "" {
			continue
		}
		if _, ok := seen[approver]; ok {
			continue
		}
		seen[approver] = struct{}{}
		result = append(result, approver)
	}
	return result
}

func evidenceIDsFromDetails(details map[string]any) []string {
	ids := []string{}
	for key, value := range details {
		if strings.Contains(strings.ToLower(key), "evidence") || strings.HasSuffix(strings.ToLower(key), "_id") {
			if text, ok := value.(string); ok && text != "" {
				ids = append(ids, text)
			}
		}
	}
	return ids
}

func percentageDetail(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

func applyEASRolloutMonitorEvidenceToAuditPayload(payload *APIVersionAuditPayload, evidence EASRolloutEvidence) {
	if payload == nil || evidence.MonitorEvidenceID == "" {
		return
	}
	payload.Details["monitor_evidence_id"] = evidence.MonitorEvidenceID
	payload.Details["metrics_window_start"] = evidence.MetricsWindowStart.UTC().Format(time.RFC3339)
	payload.Details["metrics_window_end"] = evidence.MetricsWindowEnd.UTC().Format(time.RFC3339)
	payload.Details["crash_free_sessions_percent"] = evidence.CrashFreeSessionsPercent
	payload.Details["api_error_rate_percent"] = evidence.APIErrorRatePercent
	payload.Details["version_policy_error_rate_percent"] = evidence.VersionPolicyErrorRatePercent
	payload.Details["update_failure_rate_percent"] = evidence.UpdateFailureRatePercent
	payload.Details["support_spike_count"] = evidence.SupportSpikeCount
	payload.Details["can_increase"] = evidence.CanIncrease
}

func nonNilMap(value map[string]any) map[string]any {
	if value == nil {
		return map[string]any{"evidence_id": "admin-request"}
	}
	return value
}

func sunsetGateEvidenceAuditPayload(request PatchRouteAdminRequest) map[string]any {
	if len(request.trustedSunsetGateEvidencePayload) > 0 {
		return cloneMap(request.trustedSunsetGateEvidencePayload)
	}
	return nonNilMap(request.SunsetGateEvidence)
}

func emergencySupportNoteFromRequest(request PatchRouteAdminRequest) string {
	if strings.TrimSpace(request.SupportNote) != "" {
		return strings.TrimSpace(request.SupportNote)
	}
	return strings.TrimSpace(request.UserImpactNote)
}

func routeEmergencyExceptionRecord(actor AdminRequestContext, routeVersionID string, request PatchRouteAdminRequest) memoryEmergencyException {
	approverID, securityID := emergencyApproverIDs(actor)
	return memoryEmergencyException{
		EmergencyExceptionID:         request.EmergencyExceptionID,
		IncidentID:                   request.IncidentID,
		Scope:                        "route",
		EntityID:                     routeVersionID,
		ReasonCode:                   "emergency_sunset",
		UserImpactNote:               request.UserImpactNote,
		SupportNote:                  emergencySupportNoteFromRequest(request),
		FallbackPlan:                 request.FallbackPlan,
		ApprovedByActorID:            approverID,
		SecuritySREApprovedByActorID: securityID,
		PostIncidentReviewDueAt:      request.PostIncidentReviewDue.UTC(),
	}
}

func mobilePolicyEmergencyExceptionRecord(actor AdminRequestContext, policyID string, request PatchMobilePolicyAdminRequest) memoryEmergencyException {
	approverID, securityID := emergencyApproverIDs(actor)
	return memoryEmergencyException{
		EmergencyExceptionID:         request.EmergencyExceptionID,
		IncidentID:                   request.IncidentID,
		Scope:                        "mobile_policy",
		EntityID:                     policyID,
		ReasonCode:                   "force_upgrade_enforcement",
		UserImpactNote:               request.UserImpactNote,
		SupportNote:                  mobilePolicyEmergencySupportNoteFromRequest(request),
		FallbackPlan:                 request.FallbackPlan,
		ApprovedByActorID:            approverID,
		SecuritySREApprovedByActorID: securityID,
		PostIncidentReviewDueAt:      request.PostIncidentReviewDueAt.UTC(),
	}
}

func easRolloutEmergencyExceptionRecord(actor AdminRequestContext, rolloutID string, request RecordEASRolloutDecisionAdminRequest) memoryEmergencyException {
	approverID, securityID := emergencyApproverIDs(actor)
	return memoryEmergencyException{
		EmergencyExceptionID:         request.EmergencyExceptionID,
		IncidentID:                   request.IncidentID,
		Scope:                        "eas_rollout",
		EntityID:                     rolloutID,
		ReasonCode:                   "eas_rollback",
		UserImpactNote:               request.UserImpactNote,
		SupportNote:                  strings.TrimSpace(request.Evidence.SupportNote),
		FallbackPlan:                 request.FallbackPlan,
		ApprovedByActorID:            approverID,
		SecuritySREApprovedByActorID: securityID,
		PostIncidentReviewDueAt:      request.PostIncidentReviewDueAt.UTC(),
	}
}

func routeTransitionEvidenceFromRequest(request PatchRouteAdminRequest) RouteTransitionEvidence {
	evidence := RouteTransitionEvidence{
		ReplacementRoute:          request.ReplacementRoute,
		MigrationDocURL:           request.MigrationDocURL,
		MobileImpactAnalyzed:      request.MobileImpactAnalyzed,
		TelemetryGatesPassed:      request.TelemetryGatesPassed,
		NoBlockingOldClientCohort: request.NoBlockingOldClient,
		ReleaseOwnerApproved:      request.ReleaseOwnerApproved,
		APIPlatformOwnerApproved:  request.APIPlatformApproved,
		EmergencyExceptionID:      request.EmergencyExceptionID,
		IncidentID:                request.IncidentID,
		FallbackPlan:              request.FallbackPlan,
		UserImpactNote:            request.UserImpactNote,
		SupportNote:               emergencySupportNoteFromRequest(request),
		SecuritySREApproved:       request.SecuritySREApproved,
	}
	if request.trustedSunsetGateEvidence.Valid() {
		evidence.SunsetGateEvidence = request.trustedSunsetGateEvidence
		evidence.TelemetryGatesPassed = true
		evidence.NoBlockingOldClientCohort = true
	}
	if !request.DeprecatedAt.IsZero() {
		value := request.DeprecatedAt
		evidence.DeprecatedAt = &value
	}
	if !request.SunsetAt.IsZero() {
		value := request.SunsetAt
		evidence.SunsetAt = &value
	}
	if !request.PostIncidentReviewDue.IsZero() {
		value := request.PostIncidentReviewDue
		evidence.PostIncidentReviewDueAt = &value
	}
	return evidence
}

func requestedSunsetGateEvidenceID(value map[string]any) string {
	if len(value) == 0 {
		return ""
	}
	if text, ok := value["evidence_id"].(string); ok {
		return strings.TrimSpace(text)
	}
	if values, ok := value["evidence_ids"].([]any); ok && len(values) > 0 {
		if text, ok := values[0].(string); ok {
			return strings.TrimSpace(text)
		}
	}
	if values, ok := value["evidence_ids"].([]string); ok && len(values) > 0 {
		return strings.TrimSpace(values[0])
	}
	return ""
}

func cloneMap(input map[string]any) map[string]any {
	output := make(map[string]any, len(input))
	for key, value := range input {
		output[key] = value
	}
	return output
}

func mustAPIMajor(path string) int {
	major, _ := APIMajorFromPath(path)
	return major
}

func apiMajorInt32(path string) int32 {
	return int32(mustAPIMajor(path)) // #nosec G115 -- API major is parsed from controlled /vN route prefixes.
}

func newAdminUUID() string {
	var bytes [16]byte
	_, _ = rand.Read(bytes[:])
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	encoded := make([]byte, 32)
	hex.Encode(encoded, bytes[:])
	return string(encoded[0:8]) + "-" + string(encoded[8:12]) + "-" + string(encoded[12:16]) + "-" + string(encoded[16:20]) + "-" + string(encoded[20:32])
}

type memoryIdempotencyRecord struct {
	Hash  string
	Value any
}

type memoryEmergencyException struct {
	EmergencyExceptionID         string
	IncidentID                   string
	Scope                        string
	EntityID                     string
	ReasonCode                   string
	UserImpactNote               string
	SupportNote                  string
	FallbackPlan                 string
	ApprovedByActorID            string
	SecuritySREApprovedByActorID string
	PostIncidentReviewDueAt      time.Time
}

type MemoryAdminStore struct {
	Namespaces                map[string]AdminNamespace
	Routes                    map[string]AdminRoute
	MobilePolicies            map[string]AdminMobilePolicy
	EASRollouts               map[string]EASRolloutRecord
	EASRolloutMonitorEvidence map[string]PersistedEASRolloutMonitorEvidence
	EmergencyExceptions       map[string]memoryEmergencyException
	CompatibilityBuckets      []CompatibilityAggregateBucket
	SunsetGateEvidenceRecords map[string]map[string]any
	AuditPayloads             []APIVersionAuditPayload
	AuditErr                  error
	idempotency               map[string]memoryIdempotencyRecord
}

func NewMemoryAdminStore() *MemoryAdminStore {
	return &MemoryAdminStore{
		Namespaces:                map[string]AdminNamespace{},
		Routes:                    map[string]AdminRoute{},
		MobilePolicies:            map[string]AdminMobilePolicy{},
		EASRollouts:               map[string]EASRolloutRecord{},
		EASRolloutMonitorEvidence: map[string]PersistedEASRolloutMonitorEvidence{},
		EmergencyExceptions:       map[string]memoryEmergencyException{},
		SunsetGateEvidenceRecords: map[string]map[string]any{},
		idempotency:               map[string]memoryIdempotencyRecord{},
	}
}

func (s *MemoryAdminStore) ListNamespaces(_ context.Context, filter NamespaceAdminFilter) ([]AdminNamespace, error) {
	result := []AdminNamespace{}
	for _, namespace := range s.Namespaces {
		if filter.Surface != "" && namespace.Surface != filter.Surface {
			continue
		}
		if filter.Status != "" && namespace.Status != filter.Status {
			continue
		}
		if filter.APIMajor != 0 && namespace.APIMajor != filter.APIMajor {
			continue
		}
		result = append(result, namespace)
	}
	return result, nil
}

func (s *MemoryAdminStore) CreateNamespace(_ context.Context, actor AdminRequestContext, request CreateNamespaceAdminRequest, payload APIVersionAuditPayload) (AdminNamespace, error) {
	if value, ok, err := s.replay(CapabilityAPIVersioningNamespaceWrite, actor.IdempotencyKey, payload.IdempotencyRecordRefHash); ok || err != nil {
		if err != nil {
			return AdminNamespace{}, err
		}
		namespace := value.(AdminNamespace)
		namespace.IdempotencyReplayed = true
		return namespace, nil
	}
	if err := s.audit(payload); err != nil {
		return AdminNamespace{}, err
	}
	namespace := AdminNamespace{
		NamespaceID:           request.NamespaceID,
		PathPrefix:            request.PathPrefix,
		APIMajor:              apiMajorInt32(request.PathPrefix),
		OwnerSpecID:           request.OwnerSpecID,
		OwnerTeam:             request.OwnerTeam,
		Surface:               request.Surface,
		AllowedCallers:        append([]string(nil), request.AllowedCallers...),
		AllowedTemplateValues: request.AllowedTemplateValues,
		Status:                "active",
		ExpectedVersion:       1,
	}
	s.Namespaces[namespace.NamespaceID] = namespace
	s.complete(CapabilityAPIVersioningNamespaceWrite, actor.IdempotencyKey, payload.IdempotencyRecordRefHash, namespace)
	return namespace, nil
}

func (s *MemoryAdminStore) ListRoutes(_ context.Context, filter RouteAdminFilter) ([]AdminRoute, error) {
	result := []AdminRoute{}
	for _, route := range s.Routes {
		if filter.NamespaceID != "" && route.NamespaceID != filter.NamespaceID {
			continue
		}
		if filter.Status != "" && route.Status != filter.Status {
			continue
		}
		if filter.RoutePattern != "" && route.RoutePattern != filter.RoutePattern {
			continue
		}
		if filter.Method != "" && route.Method != strings.ToUpper(filter.Method) {
			continue
		}
		if filter.APIMajor != 0 && route.APIMajor != filter.APIMajor {
			continue
		}
		result = append(result, route)
	}
	return result, nil
}

func (s *MemoryAdminStore) RegisterRoute(_ context.Context, actor AdminRequestContext, request RegisterRouteAdminRequest, payload APIVersionAuditPayload) (AdminRoute, error) {
	if value, ok, err := s.replay(CapabilityAPIVersioningRouteWrite, actor.IdempotencyKey, payload.IdempotencyRecordRefHash); ok || err != nil {
		if err != nil {
			return AdminRoute{}, err
		}
		route := value.(AdminRoute)
		route.IdempotencyReplayed = true
		return route, nil
	}
	if err := s.audit(payload); err != nil {
		return AdminRoute{}, err
	}
	route := AdminRoute{
		RouteVersionID:      request.RouteVersionID,
		NamespaceID:         request.NamespaceID,
		RoutePattern:        request.RoutePattern,
		Method:              strings.ToUpper(request.Method),
		APIMajor:            request.APIMajor,
		SchemaVersion:       request.SchemaVersion,
		Status:              request.Status,
		AuthClass:           request.AuthClass,
		IdempotencyRequired: request.IdempotencyRequired,
		ForceUpgradeAllowed: request.ForceUpgradeAllowed,
		KillSwitchAllowed:   request.KillSwitchAllowed,
		ExpectedVersion:     1,
	}
	s.Routes[route.RouteVersionID] = route
	s.complete(CapabilityAPIVersioningRouteWrite, actor.IdempotencyKey, payload.IdempotencyRecordRefHash, route)
	return route, nil
}

func (s *MemoryAdminStore) ResolveRouteSunsetGateEvidence(_ context.Context, routeVersionID string, evidenceID string) (TrustedSunsetGateEvidence, error) {
	if s == nil {
		return TrustedSunsetGateEvidence{}, adminError("system.dependency_unready", "admin store is not configured")
	}
	payload, ok := s.SunsetGateEvidenceRecords[routeVersionID+"/"+evidenceID]
	if !ok {
		return TrustedSunsetGateEvidence{}, adminError("request.validation_failed", "restricted sunset gate evidence not found")
	}
	evidence, err := SunsetGateEvidenceFromMap(payload)
	if err != nil || !evidence.Valid() {
		return TrustedSunsetGateEvidence{}, adminError("request.validation_failed", "restricted sunset gate evidence invalid")
	}
	return TrustedSunsetGateEvidence{Evidence: evidence, Payload: cloneMap(payload)}, nil
}

func (s *MemoryAdminStore) PatchRoute(_ context.Context, actor AdminRequestContext, routeVersionID string, request PatchRouteAdminRequest, payload APIVersionAuditPayload) (AdminRoute, error) {
	route, ok := s.Routes[routeVersionID]
	if !ok {
		return AdminRoute{}, adminError("object.not_found", "route not found")
	}
	if route.ExpectedVersion != request.ExpectedVersion {
		return AdminRoute{}, adminError("api.expected_version_conflict", "stale expected_version")
	}
	evidence := routeTransitionEvidenceFromRequest(request)
	if err := ValidateRouteLifecycleTransition(RouteLifecycleStatus(route.Status), RouteLifecycleStatus(request.Status), evidence, time.Now().UTC()); err != nil {
		return AdminRoute{}, adminError("request.validation_failed", err.Error())
	}
	var emergencyException *memoryEmergencyException
	if payload.EventName == "api_version.route_emergency_sunset" {
		if request.emergencyExceptionAuditPayload == nil {
			return AdminRoute{}, adminError("request.validation_failed", "emergency exception audit payload is required")
		}
		value := routeEmergencyExceptionRecord(actor, routeVersionID, request)
		if err := s.validateEmergencyExceptionConflict(value); err != nil {
			return AdminRoute{}, err
		}
		emergencyException = &value
	}
	if err := s.auditEmergencyThenPrimary(request.emergencyExceptionAuditPayload, payload); err != nil {
		return AdminRoute{}, err
	}
	if emergencyException != nil {
		s.EmergencyExceptions[emergencyException.EmergencyExceptionID] = *emergencyException
	}
	route.Status = request.Status
	if request.EmergencyExceptionID != "" {
		route.EmergencyExceptionID = request.EmergencyExceptionID
		route.EmergencySupportNote = emergencySupportNoteFromRequest(request)
	}
	route.ExpectedVersion++
	s.Routes[routeVersionID] = route
	s.complete(CapabilityAPIVersioningRouteWrite, actor.IdempotencyKey, payload.IdempotencyRecordRefHash, route)
	return route, nil
}

func (s *MemoryAdminStore) CreateMobilePolicy(_ context.Context, actor AdminRequestContext, request CreateMobilePolicyAdminRequest, payload APIVersionAuditPayload) (AdminMobilePolicy, error) {
	if value, ok, err := s.replay(CapabilityAPIVersioningMobilePolicyWrite, actor.IdempotencyKey, payload.IdempotencyRecordRefHash); ok || err != nil {
		if err != nil {
			return AdminMobilePolicy{}, err
		}
		policy := value.(AdminMobilePolicy)
		policy.IdempotencyReplayed = true
		return policy, nil
	}
	if err := s.audit(payload); err != nil {
		return AdminMobilePolicy{}, err
	}
	policy := AdminMobilePolicy{
		PolicyID:                     request.PolicyID,
		App:                          request.App,
		Platform:                     request.Platform,
		Environment:                  request.Environment,
		MinSupportedNativeVersion:    request.MinSupportedNativeVersion,
		RecommendedNativeVersion:     request.RecommendedNativeVersion,
		MinSupportedRuntimeVersion:   request.MinSupportedRuntimeVersion,
		MinSupportedAPIClientVersion: request.MinSupportedAPIClientVersion,
		GracePeriodDays:              request.GracePeriodDays,
		StoreURL:                     request.StoreURL,
		ReleaseNotesURL:              request.ReleaseNotesURL,
		DecisionMode:                 request.DecisionMode,
		Status:                       request.Status,
		Reason:                       request.Reason,
		ExpectedVersion:              1,
	}
	s.MobilePolicies[policy.PolicyID] = policy
	s.complete(CapabilityAPIVersioningMobilePolicyWrite, actor.IdempotencyKey, payload.IdempotencyRecordRefHash, policy)
	return policy, nil
}

func (s *MemoryAdminStore) GetMobilePolicy(_ context.Context, policyID string) (AdminMobilePolicy, error) {
	policy, ok := s.MobilePolicies[policyID]
	if !ok {
		return AdminMobilePolicy{}, adminError("object.not_found", "policy not found")
	}
	return policy, nil
}

func (s *MemoryAdminStore) PatchMobilePolicy(_ context.Context, actor AdminRequestContext, policyID string, request PatchMobilePolicyAdminRequest, payload APIVersionAuditPayload) (AdminMobilePolicy, error) {
	policy, ok := s.MobilePolicies[policyID]
	if !ok {
		return AdminMobilePolicy{}, adminError("object.not_found", "policy not found")
	}
	if policy.ExpectedVersion != request.ExpectedVersion {
		return AdminMobilePolicy{}, adminError("api.expected_version_conflict", "stale expected_version")
	}
	if err := validateMobilePolicyEmergencyStoreBoundary(request); err != nil {
		return AdminMobilePolicy{}, err
	}
	var emergencyException *memoryEmergencyException
	if request.EmergencyExceptionID != "" {
		value := mobilePolicyEmergencyExceptionRecord(actor, policyID, request)
		if err := s.validateEmergencyExceptionConflict(value); err != nil {
			return AdminMobilePolicy{}, err
		}
		emergencyException = &value
	}
	if err := s.auditEmergencyThenPrimary(request.emergencyExceptionAuditPayload, payload); err != nil {
		return AdminMobilePolicy{}, err
	}
	if emergencyException != nil {
		s.EmergencyExceptions[emergencyException.EmergencyExceptionID] = *emergencyException
	}
	policy.Status = request.Status
	policy.Reason = request.Reason
	if request.EmergencyExceptionID != "" {
		policy.EmergencyExceptionID = request.EmergencyExceptionID
		policy.EmergencySupportNote = mobilePolicyEmergencySupportNoteFromRequest(request)
	}
	policy.ExpectedVersion++
	s.MobilePolicies[policyID] = policy
	s.complete(CapabilityAPIVersioningMobilePolicyWrite, actor.IdempotencyKey, payload.IdempotencyRecordRefHash, policy)
	return policy, nil
}

func (s *MemoryAdminStore) GetEASRolloutMonitorEvidence(_ context.Context, rolloutID string, evidenceID string) (PersistedEASRolloutMonitorEvidence, error) {
	evidence, ok := s.EASRolloutMonitorEvidence[evidenceID]
	if !ok || evidence.RolloutID != rolloutID {
		return PersistedEASRolloutMonitorEvidence{}, ErrEASRolloutMissingEvidence
	}
	return evidence, nil
}

func (s *MemoryAdminStore) RecordEASRolloutDecision(ctx context.Context, actor AdminRequestContext, rolloutID string, request RecordEASRolloutDecisionAdminRequest, payload APIVersionAuditPayload) (EASRolloutDecisionResult, error) {
	record, ok := s.EASRollouts[rolloutID]
	if !ok {
		return EASRolloutDecisionResult{}, adminError("object.not_found", "rollout not found")
	}
	if record.ExpectedVersion != request.ExpectedVersion {
		return EASRolloutDecisionResult{}, adminError("api.expected_version_conflict", "stale expected_version")
	}
	if err := validateEASRolloutEmergencyStoreBoundary(request); err != nil {
		return EASRolloutDecisionResult{}, err
	}
	decision := EASRolloutDecision{
		DecisionID:               payload.Details["decision_id"].(string),
		RolloutID:                rolloutID,
		Decision:                 EASRolloutDecisionKind(request.Decision),
		FromState:                EASRolloutState(request.FromState),
		ToState:                  EASRolloutState(request.ToState),
		FromPercentage:           request.FromPercentage,
		ToPercentage:             request.ToPercentage,
		EASUpdateGroupID:         request.EASUpdateGroupID,
		RollbackArtifactID:       request.RollbackArtifactID,
		Evidence:                 request.Evidence,
		Reason:                   request.Reason,
		IdempotencyRecordScope:   CapabilityAPIVersioningEASRolloutWrite,
		IdempotencyRecordRefHash: payload.IdempotencyRecordRefHash,
		ApprovedByActorID:        request.ReleaseApprovalActorID,
		AuditEventID:             payload.EventID,
		RequestID:                actor.RequestID,
	}
	decision, err := resolvePersistedEASRolloutMonitorEvidence(ctx, s, record, decision, payload.OccurredAt)
	if err != nil {
		return EASRolloutDecisionResult{}, adminError("api.invalid_eas_rollout_decision", err.Error())
	}
	applyEASRolloutMonitorEvidenceToAuditPayload(&payload, decision.Evidence)
	if err := ValidateEASRolloutDecision(record, decision); err != nil {
		return EASRolloutDecisionResult{}, adminError("request.validation_failed", err.Error())
	}
	var emergencyException *memoryEmergencyException
	if request.EmergencyExceptionID != "" {
		value := easRolloutEmergencyExceptionRecord(actor, rolloutID, request)
		if err := s.validateEmergencyExceptionConflict(value); err != nil {
			return EASRolloutDecisionResult{}, err
		}
		emergencyException = &value
	}
	if err := s.auditEmergencyThenPrimary(request.emergencyExceptionAuditPayload, payload); err != nil {
		return EASRolloutDecisionResult{}, err
	}
	if emergencyException != nil {
		s.EmergencyExceptions[emergencyException.EmergencyExceptionID] = *emergencyException
	}
	toPercentage := record.CurrentPercentage
	if request.ToPercentage != nil {
		toPercentage = *request.ToPercentage
	}
	record.CurrentState = EASRolloutState(request.ToState)
	record.CurrentPercentage = toPercentage
	record.ExpectedVersion++
	s.EASRollouts[rolloutID] = record
	result := EASRolloutDecisionResult{
		Rollout: record,
		Decision: PersistedEASRolloutDecision{
			DecisionID:   payload.Details["decision_id"].(string),
			AuditEventID: payload.EventID,
			CreatedAt:    payload.OccurredAt,
		},
	}
	s.complete(CapabilityAPIVersioningEASRolloutWrite, actor.IdempotencyKey, payload.IdempotencyRecordRefHash, result)
	return result, nil
}

func (s *MemoryAdminStore) ListMobilePolicies(_ context.Context, filter MobilePolicyAdminFilter) ([]AdminMobilePolicy, error) {
	result := []AdminMobilePolicy{}
	for _, policy := range s.MobilePolicies {
		if filter.App != "" && policy.App != filter.App {
			continue
		}
		if filter.Platform != "" && policy.Platform != filter.Platform {
			continue
		}
		if filter.Environment != "" && policy.Environment != filter.Environment {
			continue
		}
		if filter.Status != "" && policy.Status != filter.Status {
			continue
		}
		result = append(result, policy)
	}
	return result, nil
}

func (s *MemoryAdminStore) ListCompatibility(_ context.Context, filter CompatibilityAdminFilter) ([]CompatibilityAggregateBucket, error) {
	result := []CompatibilityAggregateBucket{}
	for index, bucket := range s.CompatibilityBuckets {
		if filter.App != "" && bucket.App != filter.App {
			continue
		}
		if filter.Platform != "" && bucket.Platform != filter.Platform {
			continue
		}
		if filter.RoutePattern != "" && bucket.RoutePattern != filter.RoutePattern {
			continue
		}
		if filter.Method != "" && bucket.Method != strings.ToUpper(filter.Method) {
			continue
		}
		if filter.Decision != "" && bucket.Decision != filter.Decision {
			continue
		}
		if !filter.WindowStart.IsZero() && bucket.SourceWindowStart.Before(filter.WindowStart) {
			continue
		}
		if !filter.WindowEnd.IsZero() && bucket.SourceWindowEnd.After(filter.WindowEnd) {
			continue
		}
		if strings.TrimSpace(bucket.ObservationID) == "" {
			bucket.ObservationID = fmt.Sprintf("memory-compatibility-observation-%06d", index)
		}
		result = append(result, bucket)
	}
	return result, nil
}

func (s *MemoryAdminStore) replay(scope, key, hash string) (any, bool, error) {
	record, ok := s.idempotency[scope+"\x00"+key]
	if !ok {
		return nil, false, nil
	}
	if record.Hash != hash {
		return nil, false, adminError("idempotency.key_reuse", "idempotency key reused with different request")
	}
	return record.Value, true, nil
}

func (s *MemoryAdminStore) complete(scope, key, hash string, value any) {
	s.idempotency[scope+"\x00"+key] = memoryIdempotencyRecord{Hash: hash, Value: value}
}

func (s *MemoryAdminStore) audit(payload APIVersionAuditPayload) error {
	if s.AuditErr != nil {
		return adminError("audit.write_unavailable", s.AuditErr.Error())
	}
	if err := ValidateAPIVersionAuditPayload(payload); err != nil {
		return adminError("request.validation_failed", err.Error())
	}
	s.AuditPayloads = append(s.AuditPayloads, payload)
	return nil
}

func (s *MemoryAdminStore) auditEmergencyThenPrimary(emergencyPayload *APIVersionAuditPayload, primaryPayload APIVersionAuditPayload) error {
	if emergencyPayload != nil {
		if err := s.audit(*emergencyPayload); err != nil {
			return err
		}
	}
	return s.audit(primaryPayload)
}

func (s *MemoryAdminStore) validateEmergencyExceptionConflict(exception memoryEmergencyException) error {
	if strings.TrimSpace(exception.EmergencyExceptionID) == "" {
		return adminError("request.validation_failed", "emergency exception evidence is required")
	}
	if _, ok := s.EmergencyExceptions[exception.EmergencyExceptionID]; ok {
		return adminError("api.emergency_exception_conflict", "emergency exception ID already exists")
	}
	return nil
}

type PostgresAdminStore struct {
	DB coredb.Beginner
}

func NewPostgresAdminStore(database coredb.Beginner) *PostgresAdminStore {
	return &PostgresAdminStore{DB: database}
}

type adminIdempotencyBegin struct {
	Replay       bool
	ResponseBody string
}

func adminMutationRequestHash(scope, resourceID string, request any) string {
	body, err := json.Marshal(struct {
		Scope      string `json:"scope"`
		ResourceID string `json:"resource_id"`
		Request    any    `json:"request"`
	}{
		Scope:      scope,
		ResourceID: resourceID,
		Request:    request,
	})
	if err != nil {
		body = []byte(scope + "\x00" + resourceID)
	}
	sum := sha256.Sum256(body)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func namespaceIdempotencyRequest(request CreateNamespaceAdminRequest) CreateNamespaceAdminRequest {
	if request.generatedNamespaceID {
		request.NamespaceID = ""
	}
	return request
}

func namespaceIdempotencyResourceID(request CreateNamespaceAdminRequest) string {
	if request.generatedNamespaceID {
		return ""
	}
	return request.NamespaceID
}

func routeIdempotencyRequest(request RegisterRouteAdminRequest) RegisterRouteAdminRequest {
	if request.generatedRouteID {
		request.RouteVersionID = ""
	}
	return request
}

func routeIdempotencyResourceID(request RegisterRouteAdminRequest) string {
	if request.generatedRouteID {
		return ""
	}
	return request.RouteVersionID
}

func policyIdempotencyRequest(request CreateMobilePolicyAdminRequest) CreateMobilePolicyAdminRequest {
	if request.generatedPolicyID {
		request.PolicyID = ""
	}
	return request
}

func policyIdempotencyResourceID(request CreateMobilePolicyAdminRequest) string {
	if request.generatedPolicyID {
		return ""
	}
	return request.PolicyID
}

func beginAdminIdempotency(ctx context.Context, tx coredb.Tx, actor AdminRequestContext, scope, requestHash string) (adminIdempotencyBegin, error) {
	inserted, err := tx.Exec(ctx, `
		INSERT INTO idempotency_record (
			tenant_id, scope, key, request_hash, state, actor_type, actor_id,
			request_id, expires_at, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, 'in_progress', $5, $6, $7, $8, now(), now())
		ON CONFLICT (tenant_id, scope, key) DO NOTHING
	`, coredb.PlatformTenantID, scope, actor.IdempotencyKey, requestHash,
		valueOrDefault(actor.ActorType, ActorTypeHuman), actor.ActorID, actor.RequestID, time.Now().UTC().Add(24*time.Hour))
	if err != nil {
		return adminIdempotencyBegin{}, err
	}
	if inserted.RowsAffected() == 1 {
		return adminIdempotencyBegin{}, nil
	}

	var existingHash, state, responseBody string
	if err := tx.QueryRow(ctx, `
		SELECT request_hash, state, COALESCE(response_body::text, '')
		FROM idempotency_record
		WHERE tenant_id = $1 AND scope = $2 AND key = $3
	`, coredb.PlatformTenantID, scope, actor.IdempotencyKey).Scan(&existingHash, &state, &responseBody); err != nil {
		return adminIdempotencyBegin{}, err
	}
	if existingHash != requestHash {
		return adminIdempotencyBegin{}, adminError("idempotency.key_reuse", "idempotency key reused with different request")
	}
	if state != idempotencyStateCompleted {
		return adminIdempotencyBegin{}, adminError("idempotency.in_progress", "idempotency record is still in progress")
	}
	return adminIdempotencyBegin{Replay: true, ResponseBody: responseBody}, nil
}

func completeAdminIdempotency(ctx context.Context, tx coredb.Tx, actor AdminRequestContext, scope, resourceType, resourceID string, status int, response any) error {
	body, err := json.Marshal(response)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		UPDATE idempotency_record
		SET state = 'completed',
		    response_status = $4,
		    response_body = $5::jsonb,
		    resource_type = $6,
		    resource_id = $7,
		    updated_at = now()
		WHERE tenant_id = $1 AND scope = $2 AND key = $3
	`, coredb.PlatformTenantID, scope, actor.IdempotencyKey, status, string(body), resourceType, resourceID)
	return err
}

func decodeAdminReplay[T any](body string) (T, error) {
	var result T
	if strings.TrimSpace(body) == "" {
		return result, adminError("idempotency.replay_unavailable", "idempotent response body is unavailable")
	}
	if err := json.Unmarshal([]byte(body), &result); err != nil {
		return result, err
	}
	switch value := any(&result).(type) {
	case *AdminNamespace:
		value.IdempotencyReplayed = true
	case *AdminRoute:
		value.IdempotencyReplayed = true
	case *AdminMobilePolicy:
		value.IdempotencyReplayed = true
	}
	return result, nil
}

func jsonMapArg(value map[string]any) ([]byte, error) {
	if value == nil {
		return []byte(`{}`), nil
	}
	return json.Marshal(value)
}

func nullTimeArgFromValue(value time.Time) sql.NullTime {
	if value.IsZero() {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: value.UTC(), Valid: true}
}

func nullStringValue(value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func (s *PostgresAdminStore) ListNamespaces(ctx context.Context, filter NamespaceAdminFilter) ([]AdminNamespace, error) {
	rows, err := coredb.New(s.DB).ListAPINamespaces(ctx, coredb.ListAPINamespacesParams(filter))
	if err != nil {
		return nil, err
	}
	result := make([]AdminNamespace, 0, len(rows))
	for _, row := range rows {
		result = append(result, adminNamespaceFromDB(row, false))
	}
	return result, nil
}

func (s *PostgresAdminStore) CreateNamespace(ctx context.Context, actor AdminRequestContext, request CreateNamespaceAdminRequest, payload APIVersionAuditPayload) (AdminNamespace, error) {
	if s == nil || s.DB == nil {
		return AdminNamespace{}, adminError("system.dependency_unready", "admin database is not configured")
	}
	var result AdminNamespace
	requestHash := adminMutationRequestHash(CapabilityAPIVersioningNamespaceWrite, namespaceIdempotencyResourceID(request), namespaceIdempotencyRequest(request))
	err := coredb.WithPlatformGlobal(ctx, s.DB, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    payload.EventName,
		RequestID: actor.RequestID,
		ActorID:   actor.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		inserted, err := tx.Exec(ctx, `
			INSERT INTO idempotency_record (
				tenant_id, scope, key, request_hash, state, actor_type, actor_id,
				request_id, expires_at, created_at, updated_at
			)
			VALUES ($1, $2, $3, $4, 'in_progress', $5, $6, $7, $8, now(), now())
			ON CONFLICT (tenant_id, scope, key) DO NOTHING
		`, coredb.PlatformTenantID, CapabilityAPIVersioningNamespaceWrite, actor.IdempotencyKey, requestHash,
			valueOrDefault(actor.ActorType, ActorTypeHuman), actor.ActorID, actor.RequestID, time.Now().UTC().Add(24*time.Hour))
		if err != nil {
			return err
		}
		if inserted.RowsAffected() == 0 {
			var existingHash, state string
			if err := tx.QueryRow(ctx, `
				SELECT request_hash, state
				FROM idempotency_record
				WHERE tenant_id = $1 AND scope = $2 AND key = $3
			`, coredb.PlatformTenantID, CapabilityAPIVersioningNamespaceWrite, actor.IdempotencyKey).Scan(&existingHash, &state); err != nil {
				return err
			}
			if existingHash != requestHash {
				return adminError("idempotency.key_reuse", "idempotency key reused with different request")
			}
			if state != idempotencyStateCompleted {
				return adminError("idempotency.in_progress", "idempotency record is still in progress")
			}
			row, err := coredb.New(tx).GetAPINamespaceByPrefix(ctx, request.PathPrefix)
			if err != nil {
				return err
			}
			result = adminNamespaceFromDB(row, true)
			return nil
		}
		if err := insertAdminAuditPayload(ctx, tx, actor, payload); err != nil {
			return err
		}
		templateValues, err := json.Marshal(request.AllowedTemplateValues)
		if err != nil {
			return err
		}
		row, err := coredb.New(tx).CreateAPINamespace(ctx, coredb.CreateAPINamespaceParams{
			NamespaceID:           request.NamespaceID,
			PathPrefix:            request.PathPrefix,
			OwnerSpecID:           request.OwnerSpecID,
			OwnerTeam:             request.OwnerTeam,
			Surface:               request.Surface,
			AllowedCallers:        request.AllowedCallers,
			AllowedTemplateValues: templateValues,
			Status:                "active",
			CreatedByActorID:      actor.ActorID,
		})
		if err != nil {
			return adminError("api.expected_version_conflict", err.Error())
		}
		result = adminNamespaceFromDB(row, false)
		body, _ := json.Marshal(result)
		_, err = tx.Exec(ctx, `
			UPDATE idempotency_record
			SET state = 'completed',
			    response_status = 201,
			    response_body = $4::jsonb,
			    resource_type = 'namespace',
			    resource_id = $5,
			    updated_at = now()
			WHERE tenant_id = $1 AND scope = $2 AND key = $3
		`, coredb.PlatformTenantID, CapabilityAPIVersioningNamespaceWrite, actor.IdempotencyKey, string(body), result.NamespaceID)
		return err
	})
	if err != nil {
		return AdminNamespace{}, err
	}
	return result, nil
}

func (s *PostgresAdminStore) ListRoutes(ctx context.Context, filter RouteAdminFilter) ([]AdminRoute, error) {
	result := []AdminRoute{}
	err := coredb.WithPlatformGlobal(ctx, s.DB, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "api_version.routes.list",
		RequestID: "00000000-0000-4000-8000-000000050700",
		ActorID:   "system:api-versioning",
	}, func(ctx context.Context, tx coredb.Tx) error {
		rows, err := coredb.New(tx).ListAPIRouteVersions(ctx, coredb.ListAPIRouteVersionsParams(filter))
		if err != nil {
			return err
		}
		result = make([]AdminRoute, 0, len(rows))
		for _, row := range rows {
			route := adminRouteFromDB(row, false)
			if route.EmergencyExceptionID != "" {
				route.EmergencySupportNote, err = emergencySupportNote(ctx, tx, route.EmergencyExceptionID)
				if err != nil {
					return err
				}
			}
			result = append(result, route)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *PostgresAdminStore) RegisterRoute(ctx context.Context, actor AdminRequestContext, request RegisterRouteAdminRequest, payload APIVersionAuditPayload) (AdminRoute, error) {
	if s == nil || s.DB == nil {
		return AdminRoute{}, adminError("system.dependency_unready", "admin database is not configured")
	}
	request.SunsetGateEvidence = nil
	var result AdminRoute
	requestHash := adminMutationRequestHash(CapabilityAPIVersioningRouteWrite, routeIdempotencyResourceID(request), routeIdempotencyRequest(request))
	err := coredb.WithPlatformGlobal(ctx, s.DB, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    payload.EventName,
		RequestID: actor.RequestID,
		ActorID:   actor.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		begin, err := beginAdminIdempotency(ctx, tx, actor, CapabilityAPIVersioningRouteWrite, requestHash)
		if err != nil {
			return err
		}
		if begin.Replay {
			result, err = decodeAdminReplay[AdminRoute](begin.ResponseBody)
			return err
		}
		if err := insertAdminAuditPayload(ctx, tx, actor, payload); err != nil {
			return err
		}
		mobileImpactMatrix, err := jsonMapArg(request.MobileImpactMatrix)
		if err != nil {
			return err
		}
		sunsetGateEvidence, err := jsonMapArg(request.SunsetGateEvidence)
		if err != nil {
			return err
		}
		row, err := coredb.New(tx).RegisterAPIRouteVersion(ctx, coredb.RegisterAPIRouteVersionParams{
			RouteVersionID:      request.RouteVersionID,
			NamespaceID:         request.NamespaceID,
			RoutePattern:        request.RoutePattern,
			Method:              strings.ToUpper(request.Method),
			APIMajor:            request.APIMajor,
			SchemaVersion:       request.SchemaVersion,
			Status:              request.Status,
			AuthClass:           request.AuthClass,
			IdempotencyRequired: request.IdempotencyRequired,
			ForceUpgradeAllowed: request.ForceUpgradeAllowed,
			KillSwitchAllowed:   request.KillSwitchAllowed,
			MobileImpactMatrix:  mobileImpactMatrix,
			SunsetGateEvidence:  sunsetGateEvidence,
			ReplacementRoute:    nullStringFromValue(request.ReplacementRoute),
			MigrationDocURL:     nullStringFromValue(request.MigrationDocURL),
		})
		if err != nil {
			return adminError("api.expected_version_conflict", err.Error())
		}
		result = adminRouteFromDB(row, false)
		return completeAdminIdempotency(ctx, tx, actor, CapabilityAPIVersioningRouteWrite, "route", result.RouteVersionID, 201, result)
	})
	if err != nil {
		return AdminRoute{}, err
	}
	return result, nil
}

func (s *PostgresAdminStore) PatchRoute(ctx context.Context, actor AdminRequestContext, routeVersionID string, request PatchRouteAdminRequest, payload APIVersionAuditPayload) (AdminRoute, error) {
	if s == nil || s.DB == nil {
		return AdminRoute{}, adminError("system.dependency_unready", "admin database is not configured")
	}
	var result AdminRoute
	requestHash := adminMutationRequestHash(payload.Capability, routeVersionID, request)
	err := coredb.WithPlatformGlobal(ctx, s.DB, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    payload.EventName,
		RequestID: actor.RequestID,
		ActorID:   actor.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		begin, err := beginAdminIdempotency(ctx, tx, actor, payload.Capability, requestHash)
		if err != nil {
			return err
		}
		if begin.Replay {
			result, err = decodeAdminReplay[AdminRoute](begin.ResponseBody)
			return err
		}
		current, err := NewRegistryStore(tx).getRouteVersion(ctx, routeVersionID)
		if errors.Is(err, pgx.ErrNoRows) {
			return adminError("object.not_found", "route not found")
		}
		if err != nil {
			return err
		}
		if current.ExpectedVersion != request.ExpectedVersion {
			return adminError("api.expected_version_conflict", "stale expected_version")
		}
		evidence := routeTransitionEvidenceFromRequest(request)
		if err := ValidateRouteLifecycleTransition(RouteLifecycleStatus(current.Status), RouteLifecycleStatus(request.Status), evidence, time.Now().UTC()); err != nil {
			return adminError("request.validation_failed", err.Error())
		}
		patch := routeStatePatchFromEvidence(current, RouteLifecycleStatus(request.Status), evidence, time.Now().UTC())
		if err := insertEmergencyThenPrimaryAdminAuditPayloads(ctx, tx, actor, request.emergencyExceptionAuditPayload, payload); err != nil {
			return err
		}
		if payload.EventName == "api_version.route_emergency_sunset" {
			if request.emergencyExceptionAuditPayload == nil {
				return adminError("request.validation_failed", "emergency exception audit payload is required")
			}
			if err := ensureRouteEmergencyException(ctx, tx, actor, routeVersionID, request); err != nil {
				return err
			}
		}
		row, err := coredb.New(tx).PatchAPIRouteState(ctx, coredb.PatchAPIRouteStateParams{
			RouteVersionID:       routeVersionID,
			ExpectedVersion:      request.ExpectedVersion,
			CurrentStatus:        current.Status,
			Status:               request.Status,
			DeprecatedAt:         sql.NullTime{Time: derefTime(patch.deprecatedAt), Valid: patch.deprecatedAt != nil},
			SunsetAt:             sql.NullTime{Time: derefTime(patch.sunsetAt), Valid: patch.sunsetAt != nil},
			ReplacementRoute:     nullStringFromValue(patch.replacementRoute),
			MigrationDocURL:      nullStringFromValue(patch.migrationDocURL),
			MobileImpactMatrix:   patch.mobileImpactMatrix,
			SunsetGateEvidence:   patch.sunsetGateEvidence,
			EmergencyExceptionID: nullStringFromValue(patch.emergencyExceptionID),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return adminError("api.expected_version_conflict", "stale expected_version")
		}
		if err != nil {
			return err
		}
		result = adminRouteFromDB(row, false)
		if result.EmergencyExceptionID != "" {
			result.EmergencySupportNote, err = emergencySupportNote(ctx, tx, result.EmergencyExceptionID)
			if err != nil {
				return err
			}
		}
		return completeAdminIdempotency(ctx, tx, actor, payload.Capability, "route", result.RouteVersionID, 200, result)
	})
	if err != nil {
		return AdminRoute{}, err
	}
	return result, nil
}

func (s *PostgresAdminStore) ResolveRouteSunsetGateEvidence(ctx context.Context, routeVersionID string, evidenceID string) (TrustedSunsetGateEvidence, error) {
	if s == nil || s.DB == nil {
		return TrustedSunsetGateEvidence{}, adminError("system.dependency_unready", "admin database is not configured")
	}
	var raw []byte
	err := coredb.WithPlatformGlobal(ctx, s.DB, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "api_version.route_sunset_gate_evidence.resolve",
		RequestID: "00000000-0000-4000-8000-000000050777",
		ActorID:   "system:api-versioning",
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT sunset_gate_evidence
			FROM api_route_version
			WHERE route_version_id = $1
		`, routeVersionID).Scan(&raw)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return TrustedSunsetGateEvidence{}, adminError("object.not_found", "route not found")
	}
	if err != nil {
		return TrustedSunsetGateEvidence{}, err
	}
	payload := map[string]any{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &payload); err != nil {
			return TrustedSunsetGateEvidence{}, adminError("request.validation_failed", "restricted sunset gate evidence invalid")
		}
	}
	if !sunsetGatePayloadReferencesEvidenceID(payload, evidenceID) {
		return TrustedSunsetGateEvidence{}, adminError("request.validation_failed", "restricted sunset gate evidence not found")
	}
	evidence, err := SunsetGateEvidenceFromMap(payload)
	if err != nil || !evidence.Valid() {
		return TrustedSunsetGateEvidence{}, adminError("request.validation_failed", "restricted sunset gate evidence invalid")
	}
	return TrustedSunsetGateEvidence{Evidence: evidence, Payload: payload}, nil
}

func sunsetGatePayloadReferencesEvidenceID(payload map[string]any, evidenceID string) bool {
	evidenceID = strings.TrimSpace(evidenceID)
	if evidenceID == "" {
		return false
	}
	if text, ok := payload["evidence_id"].(string); ok && strings.TrimSpace(text) == evidenceID {
		return true
	}
	if values, ok := payload["evidence_ids"].([]any); ok {
		for _, value := range values {
			if text, ok := value.(string); ok && strings.TrimSpace(text) == evidenceID {
				return true
			}
		}
	}
	if values, ok := payload["evidence_ids"].([]string); ok {
		for _, value := range values {
			if strings.TrimSpace(value) == evidenceID {
				return true
			}
		}
	}
	return false
}

func (s *PostgresAdminStore) CreateMobilePolicy(ctx context.Context, actor AdminRequestContext, request CreateMobilePolicyAdminRequest, payload APIVersionAuditPayload) (AdminMobilePolicy, error) {
	if s == nil || s.DB == nil {
		return AdminMobilePolicy{}, adminError("system.dependency_unready", "admin database is not configured")
	}
	var result AdminMobilePolicy
	requestHash := adminMutationRequestHash(CapabilityAPIVersioningMobilePolicyWrite, policyIdempotencyResourceID(request), policyIdempotencyRequest(request))
	err := coredb.WithPlatformGlobal(ctx, s.DB, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    payload.EventName,
		RequestID: actor.RequestID,
		ActorID:   actor.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		begin, err := beginAdminIdempotency(ctx, tx, actor, CapabilityAPIVersioningMobilePolicyWrite, requestHash)
		if err != nil {
			return err
		}
		if begin.Replay {
			result, err = decodeAdminReplay[AdminMobilePolicy](begin.ResponseBody)
			return err
		}
		if err := insertAdminAuditPayload(ctx, tx, actor, payload); err != nil {
			return err
		}
		row, err := coredb.New(tx).CreateMobileCompatibilityPolicy(ctx, coredb.CreateMobileCompatibilityPolicyParams{
			PolicyID:                     request.PolicyID,
			App:                          request.App,
			Platform:                     request.Platform,
			Environment:                  request.Environment,
			MinSupportedNativeVersion:    request.MinSupportedNativeVersion,
			RecommendedNativeVersion:     request.RecommendedNativeVersion,
			MinSupportedRuntimeVersion:   request.MinSupportedRuntimeVersion,
			MinSupportedAPIClientVersion: request.MinSupportedAPIClientVersion,
			GracePeriodDays:              request.GracePeriodDays,
			GraceStartedAt:               sql.NullTime{},
			StoreURL:                     request.StoreURL,
			ReleaseNotesURL:              request.ReleaseNotesURL,
			DecisionMode:                 request.DecisionMode,
			Status:                       request.Status,
			Reason:                       request.Reason,
			ApprovedByActorID:            sql.NullString{},
		})
		if err != nil {
			return err
		}
		result = adminMobilePolicyFromDB(row, false)
		return completeAdminIdempotency(ctx, tx, actor, CapabilityAPIVersioningMobilePolicyWrite, "mobile_policy", result.PolicyID, 201, result)
	})
	if err != nil {
		return AdminMobilePolicy{}, err
	}
	return result, nil
}

func (s *PostgresAdminStore) GetMobilePolicy(ctx context.Context, policyID string) (AdminMobilePolicy, error) {
	if s == nil || s.DB == nil {
		return AdminMobilePolicy{}, adminError("system.dependency_unready", "admin database is not configured")
	}
	var result AdminMobilePolicy
	err := coredb.WithPlatformGlobal(ctx, s.DB, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "api_version.mobile_policy.get",
		RequestID: "00000000-0000-4000-8000-000000050701",
		ActorID:   "system:api-versioning",
	}, func(ctx context.Context, tx coredb.Tx) error {
		policy, err := getAdminMobilePolicyByID(ctx, tx, policyID)
		if err != nil {
			return err
		}
		result = policy
		return nil
	})
	if err != nil {
		return AdminMobilePolicy{}, err
	}
	return result, nil
}

func (s *PostgresAdminStore) PatchMobilePolicy(ctx context.Context, actor AdminRequestContext, policyID string, request PatchMobilePolicyAdminRequest, payload APIVersionAuditPayload) (AdminMobilePolicy, error) {
	if s == nil || s.DB == nil {
		return AdminMobilePolicy{}, adminError("system.dependency_unready", "admin database is not configured")
	}
	if err := validateMobilePolicyEmergencyStoreBoundary(request); err != nil {
		return AdminMobilePolicy{}, err
	}
	var result AdminMobilePolicy
	requestHash := adminMutationRequestHash(CapabilityAPIVersioningMobilePolicyWrite, policyID, request)
	err := coredb.WithPlatformGlobal(ctx, s.DB, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    payload.EventName,
		RequestID: actor.RequestID,
		ActorID:   actor.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		begin, err := beginAdminIdempotency(ctx, tx, actor, CapabilityAPIVersioningMobilePolicyWrite, requestHash)
		if err != nil {
			return err
		}
		if begin.Replay {
			result, err = decodeAdminReplay[AdminMobilePolicy](begin.ResponseBody)
			return err
		}
		if err := insertEmergencyThenPrimaryAdminAuditPayloads(ctx, tx, actor, request.emergencyExceptionAuditPayload, payload); err != nil {
			return err
		}
		queries := coredb.New(tx)
		if request.EmergencyExceptionID != "" {
			if err := ensureMobilePolicyEmergencyException(ctx, tx, actor, policyID, request); err != nil {
				return err
			}
		}
		switch request.Status {
		case "staged":
			if _, err := queries.StageMobileCompatibilityPolicy(ctx, coredb.StageMobileCompatibilityPolicyParams{
				PolicyID:        policyID,
				ExpectedVersion: request.ExpectedVersion,
				Reason:          request.Reason,
			}); err != nil {
				return expectedVersionOrOriginal(err)
			}
		case "active":
			if _, err := queries.ActivateMobileCompatibilityPolicy(ctx, coredb.ActivateMobileCompatibilityPolicyParams{
				PolicyID:          policyID,
				ExpectedVersion:   request.ExpectedVersion,
				Reason:            request.Reason,
				ApprovedByActorID: actor.ReleaseApprovalActorID,
			}); err != nil {
				return expectedVersionOrOriginal(err)
			}
		case "superseded":
			if _, err := queries.SupersedeMobileCompatibilityPolicy(ctx, coredb.SupersedeMobileCompatibilityPolicyParams{
				PolicyID:        policyID,
				ExpectedVersion: request.ExpectedVersion,
				Reason:          request.Reason,
			}); err != nil {
				return expectedVersionOrOriginal(err)
			}
		default:
			return adminError("request.validation_failed", "unsupported mobile policy status")
		}
		result, err = getAdminMobilePolicyByID(ctx, tx, policyID)
		if err != nil {
			return err
		}
		return completeAdminIdempotency(ctx, tx, actor, CapabilityAPIVersioningMobilePolicyWrite, "mobile_policy", result.PolicyID, 200, result)
	})
	if err != nil {
		return AdminMobilePolicy{}, err
	}
	return result, nil
}

func (s *PostgresAdminStore) RecordEASRolloutDecision(ctx context.Context, actor AdminRequestContext, rolloutID string, request RecordEASRolloutDecisionAdminRequest, payload APIVersionAuditPayload) (EASRolloutDecisionResult, error) {
	if s == nil || s.DB == nil {
		return EASRolloutDecisionResult{}, adminError("system.dependency_unready", "admin database is not configured")
	}
	if err := validateEASRolloutEmergencyStoreBoundary(request); err != nil {
		return EASRolloutDecisionResult{}, err
	}
	var result EASRolloutDecisionResult
	requestHash := adminMutationRequestHash(CapabilityAPIVersioningEASRolloutWrite, rolloutID, request)
	err := coredb.WithPlatformGlobal(ctx, s.DB, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    payload.EventName,
		RequestID: actor.RequestID,
		ActorID:   actor.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		begin, err := beginAdminIdempotency(ctx, tx, actor, CapabilityAPIVersioningEASRolloutWrite, requestHash)
		if err != nil {
			return err
		}
		if begin.Replay {
			result, err = decodeAdminReplay[EASRolloutDecisionResult](begin.ResponseBody)
			return err
		}
		record, err := NewEASRolloutPostgresStore(tx).GetEASRolloutRecord(ctx, rolloutID)
		if errors.Is(err, pgx.ErrNoRows) {
			return adminError("object.not_found", "EAS rollout not found")
		}
		if err != nil {
			return err
		}
		decision := EASRolloutDecision{
			DecisionID:               stringDetail(payload.Details, "decision_id"),
			RolloutID:                rolloutID,
			Decision:                 EASRolloutDecisionKind(request.Decision),
			FromState:                EASRolloutState(request.FromState),
			ToState:                  EASRolloutState(request.ToState),
			FromPercentage:           request.FromPercentage,
			ToPercentage:             request.ToPercentage,
			EASUpdateGroupID:         request.EASUpdateGroupID,
			RollbackArtifactID:       request.RollbackArtifactID,
			Evidence:                 request.Evidence,
			Reason:                   request.Reason,
			IdempotencyRecordScope:   CapabilityAPIVersioningEASRolloutWrite,
			IdempotencyRecordRefHash: payload.IdempotencyRecordRefHash,
			ApprovedByActorID:        actor.ReleaseApprovalActorID,
			AuditEventID:             payload.EventID,
			RequestID:                actor.RequestID,
		}
		decision, err = resolvePersistedEASRolloutMonitorEvidence(ctx, NewEASRolloutPostgresStore(tx), record, decision, payload.OccurredAt)
		if err != nil {
			return adminError("api.invalid_eas_rollout_decision", err.Error())
		}
		applyEASRolloutMonitorEvidenceToAuditPayload(&payload, decision.Evidence)
		if err := ValidateEASRolloutDecision(record, decision); err != nil {
			return adminError("api.invalid_eas_rollout_decision", err.Error())
		}
		if err := insertEmergencyThenPrimaryAdminAuditPayloads(ctx, tx, actor, request.emergencyExceptionAuditPayload, payload); err != nil {
			return err
		}
		if request.EmergencyExceptionID != "" {
			if err := ensureEASRollbackEmergencyException(ctx, tx, actor, rolloutID, request); err != nil {
				return err
			}
		}
		queries := coredb.New(tx)
		persisted, err := queries.AppendEASRolloutDecision(ctx, appendEASRolloutDecisionParams(decision))
		if err != nil {
			return err
		}
		toPercentage := record.CurrentPercentage
		if decision.ToPercentage != nil {
			toPercentage = *decision.ToPercentage
		}
		updated, err := queries.UpdateEASRolloutActiveDecision(ctx, coredb.UpdateEASRolloutActiveDecisionParams{
			RolloutID:       rolloutID,
			ExpectedVersion: request.ExpectedVersion,
			ToState:         request.ToState,
			ToPercentage:    rolloutPercentageInt32(toPercentage),
			DecisionID:      persisted.DecisionID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return adminError("api.expected_version_conflict", "stale expected_version")
		}
		if err != nil {
			return err
		}
		result = EASRolloutDecisionResult{
			Rollout: easRolloutRecordFromDB(updated),
			Decision: PersistedEASRolloutDecision{
				DecisionID:   persisted.DecisionID,
				AuditEventID: persisted.AuditEventID,
				CreatedAt:    persisted.CreatedAt,
			},
		}
		return completeAdminIdempotency(ctx, tx, actor, CapabilityAPIVersioningEASRolloutWrite, "eas_rollout_decision", result.Decision.DecisionID, 200, result)
	})
	if err != nil {
		return EASRolloutDecisionResult{}, err
	}
	return result, nil
}

func (s *PostgresAdminStore) ListMobilePolicies(ctx context.Context, filter MobilePolicyAdminFilter) ([]AdminMobilePolicy, error) {
	result := []AdminMobilePolicy{}
	err := coredb.WithPlatformGlobal(ctx, s.DB, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "api_version.mobile_policies.list",
		RequestID: "00000000-0000-4000-8000-000000050702",
		ActorID:   "system:api-versioning",
	}, func(ctx context.Context, tx coredb.Tx) error {
		rows, err := coredb.New(tx).ListMobileCompatibilityPolicies(ctx, coredb.ListMobileCompatibilityPoliciesParams(filter))
		if err != nil {
			return err
		}
		result = make([]AdminMobilePolicy, 0, len(rows))
		for _, row := range rows {
			policy := adminMobilePolicyFromDB(row, false)
			if err := enrichMobilePolicyEmergencySupport(ctx, tx, &policy); err != nil {
				return err
			}
			result = append(result, policy)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *PostgresAdminStore) ListCompatibility(ctx context.Context, filter CompatibilityAdminFilter) ([]CompatibilityAggregateBucket, error) {
	if s == nil || s.DB == nil {
		return nil, adminError("system.dependency_unready", "admin database is not configured")
	}
	queryable, ok := s.DB.(interface {
		Query(context.Context, string, ...any) (coredb.Rows, error)
	})
	if !ok {
		return nil, adminError("system.dependency_unready", "compatibility aggregate database is not queryable")
	}
	windowStart := ""
	if !filter.WindowStart.IsZero() {
		windowStart = filter.WindowStart.UTC().Format(time.RFC3339)
	}
	windowEnd := ""
	if !filter.WindowEnd.IsZero() {
		windowEnd = filter.WindowEnd.UTC().Format(time.RFC3339)
	}
	rows, err := queryable.Query(ctx, `
		SELECT observation_id, bucket_start, COALESCE(app, ''), COALESCE(platform, ''),
		       route_pattern, method, decision, cohort_type,
		       COALESCE(native_version, 'all'), COALESCE(runtime_version, 'all'), COALESCE(api_client_version, 'all'),
		       request_count, unsupported_request_count,
		       COALESCE(distinct_install_count_rounded, 0), privacy_threshold_met,
		       source_window_start, source_window_end
		FROM api_compatibility_observation
		WHERE ($1 = '' OR app = $1)
		  AND ($2 = '' OR platform = $2)
		  AND ($3 = '' OR route_pattern = $3)
		  AND ($4 = '' OR method = $4)
		  AND ($5 = '' OR decision = $5)
		  AND ($6 = '' OR source_window_start >= $6::timestamptz)
		  AND ($7 = '' OR source_window_end <= $7::timestamptz)
		ORDER BY source_window_start, source_window_end, bucket_start, app, platform, route_pattern, method, decision, cohort_type, native_version, runtime_version, api_client_version, observation_id
	`, filter.App, filter.Platform, filter.RoutePattern, strings.ToUpper(filter.Method), filter.Decision, windowStart, windowEnd)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []CompatibilityAggregateBucket{}
	for rows.Next() {
		var bucket CompatibilityAggregateBucket
		var nativeVersion, runtimeVersion, apiClientVersion string
		if err := rows.Scan(
			&bucket.ObservationID,
			&bucket.BucketStart,
			&bucket.App,
			&bucket.Platform,
			&bucket.RoutePattern,
			&bucket.Method,
			&bucket.Decision,
			&bucket.CohortType,
			&nativeVersion,
			&runtimeVersion,
			&apiClientVersion,
			&bucket.RequestCount,
			&bucket.UnsupportedRequestCount,
			&bucket.DistinctInstallCountRounded,
			&bucket.PrivacyThresholdMet,
			&bucket.SourceWindowStart,
			&bucket.SourceWindowEnd,
		); err != nil {
			return nil, err
		}
		bucket.VersionBucket = "native:" + nativeVersion + " runtime:" + runtimeVersion + " client:" + apiClientVersion
		result = append(result, bucket)
	}
	return result, rows.Err()
}

func insertAdminAuditPayload(ctx context.Context, tx coredb.Tx, actor AdminRequestContext, payload APIVersionAuditPayload) error {
	details, err := json.Marshal(payload.Details)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO api_audit_log (
			id, tenant_id, request_id, actor_type, actor_id, capability, action,
			target_type, target_id, decision, reason, idempotency_scope,
			idempotency_key, safe_diff, retention_class, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'allow', $10, $11, $12, $13::jsonb, $14, $15)
	`, payload.EventID, coredb.PlatformTenantID, actor.RequestID, valueOrDefault(actor.ActorType, ActorTypeHuman),
		actor.ActorID, payload.Capability, payload.EventName, payload.EntityType, payload.EntityID,
		payload.Reason, payload.IdempotencyRecordScope, payload.IdempotencyRecordRefHash,
		string(details), payload.PrivacyClass, payload.OccurredAt)
	if err != nil {
		return adminError("audit.write_unavailable", err.Error())
	}
	return nil
}

func insertEmergencyThenPrimaryAdminAuditPayloads(ctx context.Context, tx coredb.Tx, actor AdminRequestContext, emergencyPayload *APIVersionAuditPayload, primaryPayload APIVersionAuditPayload) error {
	if emergencyPayload != nil {
		if err := insertAdminAuditPayload(ctx, tx, actor, *emergencyPayload); err != nil {
			return err
		}
	}
	return insertAdminAuditPayload(ctx, tx, actor, primaryPayload)
}

func derefTime(value *time.Time) time.Time {
	if value == nil {
		return time.Time{}
	}
	return value.UTC()
}

func expectedVersionOrOriginal(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return adminError("api.expected_version_conflict", "stale expected_version")
	}
	return err
}

func stringDetail(details map[string]any, key string) string {
	value, _ := details[key].(string)
	return value
}

func ensureRouteEmergencyException(ctx context.Context, tx coredb.Tx, actor AdminRequestContext, routeVersionID string, request PatchRouteAdminRequest) error {
	if request.EmergencyExceptionID == "" {
		return adminError("request.validation_failed", "emergency sunset requires emergency exception evidence")
	}
	approverID, securityID := emergencyApproverIDs(actor)
	_, err := coredb.New(tx).CreateAPIVersionEmergencyException(ctx, coredb.CreateAPIVersionEmergencyExceptionParams{
		EmergencyExceptionID:         request.EmergencyExceptionID,
		IncidentID:                   request.IncidentID,
		Scope:                        "route",
		RouteVersionID:               sql.NullString{String: routeVersionID, Valid: true},
		ReasonCode:                   "emergency_sunset",
		UserImpactNote:               request.UserImpactNote,
		SupportNote:                  emergencySupportNoteFromRequest(request),
		FallbackPlan:                 request.FallbackPlan,
		ApprovedByActorID:            approverID,
		SecuritySREApprovedByActorID: securityID,
		PostIncidentReviewDueAt:      request.PostIncidentReviewDue.UTC(),
	})
	if err != nil {
		return emergencyExceptionConflictOrOriginal(err)
	}
	return nil
}

func ensureMobilePolicyEmergencyException(ctx context.Context, tx coredb.Tx, actor AdminRequestContext, policyID string, request PatchMobilePolicyAdminRequest) error {
	if request.EmergencyExceptionID == "" {
		return nil
	}
	approverID, securityID := emergencyApproverIDs(actor)
	_, err := coredb.New(tx).CreateAPIVersionEmergencyException(ctx, coredb.CreateAPIVersionEmergencyExceptionParams{
		EmergencyExceptionID:         request.EmergencyExceptionID,
		IncidentID:                   request.IncidentID,
		Scope:                        "mobile_policy",
		PolicyID:                     sql.NullString{String: policyID, Valid: true},
		ReasonCode:                   "force_upgrade_enforcement",
		UserImpactNote:               request.UserImpactNote,
		SupportNote:                  mobilePolicyEmergencySupportNoteFromRequest(request),
		FallbackPlan:                 request.FallbackPlan,
		ApprovedByActorID:            approverID,
		SecuritySREApprovedByActorID: securityID,
		PostIncidentReviewDueAt:      request.PostIncidentReviewDueAt.UTC(),
	})
	return emergencyExceptionConflictOrOriginal(err)
}

func ensureEASRollbackEmergencyException(ctx context.Context, tx coredb.Tx, actor AdminRequestContext, rolloutID string, request RecordEASRolloutDecisionAdminRequest) error {
	if request.EmergencyExceptionID == "" {
		return nil
	}
	approverID, securityID := emergencyApproverIDs(actor)
	_, err := coredb.New(tx).CreateAPIVersionEmergencyException(ctx, coredb.CreateAPIVersionEmergencyExceptionParams{
		EmergencyExceptionID:         request.EmergencyExceptionID,
		IncidentID:                   request.IncidentID,
		Scope:                        "eas_rollout",
		RolloutID:                    sql.NullString{String: rolloutID, Valid: true},
		ReasonCode:                   "eas_rollback",
		UserImpactNote:               request.UserImpactNote,
		SupportNote:                  request.Evidence.SupportNote,
		FallbackPlan:                 request.FallbackPlan,
		ApprovedByActorID:            approverID,
		SecuritySREApprovedByActorID: securityID,
		PostIncidentReviewDueAt:      request.PostIncidentReviewDueAt.UTC(),
	})
	return emergencyExceptionConflictOrOriginal(err)
}

func emergencyExceptionConflictOrOriginal(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return adminError("api.emergency_exception_conflict", "emergency exception ID already exists")
	}
	return err
}

func emergencySupportNote(ctx context.Context, tx coredb.Tx, emergencyExceptionID string) (string, error) {
	if strings.TrimSpace(emergencyExceptionID) == "" {
		return "", nil
	}
	var supportNote string
	if err := tx.QueryRow(ctx, `
		SELECT support_note
		FROM api_version_emergency_exception
		WHERE emergency_exception_id = $1
	`, emergencyExceptionID).Scan(&supportNote); err != nil {
		return "", err
	}
	return supportNote, nil
}

func enrichMobilePolicyEmergencySupport(ctx context.Context, tx coredb.Tx, policy *AdminMobilePolicy) error {
	if policy == nil || strings.TrimSpace(policy.PolicyID) == "" {
		return nil
	}
	var exceptionID, supportNote string
	err := tx.QueryRow(ctx, `
		SELECT emergency_exception_id::text, support_note
		FROM api_version_emergency_exception
		WHERE scope = 'mobile_policy'
		  AND policy_id = $1
		  AND status IN ('open', 'review_due')
		ORDER BY created_at DESC
		LIMIT 1
	`, policy.PolicyID).Scan(&exceptionID, &supportNote)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	policy.EmergencyExceptionID = exceptionID
	policy.EmergencySupportNote = supportNote
	return nil
}

func emergencyApproverIDs(actor AdminRequestContext) (string, string) {
	distinct := []string{}
	seen := map[string]struct{}{}
	for _, approver := range actor.ApproverActorIDs {
		approver = strings.TrimSpace(approver)
		if approver == "" {
			continue
		}
		if _, ok := seen[approver]; ok {
			continue
		}
		seen[approver] = struct{}{}
		distinct = append(distinct, approver)
	}
	if len(distinct) >= 2 {
		return distinct[0], distinct[1]
	}
	return actor.ActorID, actor.ActorID
}

func getAdminMobilePolicyByID(ctx context.Context, tx coredb.Tx, policyID string) (AdminMobilePolicy, error) {
	var row coredb.MobileCompatibilityPolicy
	err := tx.QueryRow(ctx, `
		SELECT policy_id::text, app, platform, environment, min_supported_native_version,
		       recommended_native_version, min_supported_runtime_version, min_supported_api_client_version,
		       grace_period_days, grace_started_at, store_url, release_notes_url, decision_mode,
		       status, reason, approved_by_actor_id::text, expected_version, created_at, updated_at
		FROM mobile_compatibility_policy
		WHERE policy_id = $1
	`, policyID).Scan(
		&row.PolicyID,
		&row.App,
		&row.Platform,
		&row.Environment,
		&row.MinSupportedNativeVersion,
		&row.RecommendedNativeVersion,
		&row.MinSupportedRuntimeVersion,
		&row.MinSupportedAPIClientVersion,
		&row.GracePeriodDays,
		&row.GraceStartedAt,
		&row.StoreURL,
		&row.ReleaseNotesURL,
		&row.DecisionMode,
		&row.Status,
		&row.Reason,
		&row.ApprovedByActorID,
		&row.ExpectedVersion,
		&row.CreatedAt,
		&row.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return AdminMobilePolicy{}, adminError("object.not_found", "mobile policy not found")
	}
	if err != nil {
		return AdminMobilePolicy{}, err
	}
	policy := adminMobilePolicyFromDB(row, false)
	if err := enrichMobilePolicyEmergencySupport(ctx, tx, &policy); err != nil {
		return AdminMobilePolicy{}, err
	}
	return policy, nil
}

func adminNamespaceFromDB(row coredb.APINamespace, replayed bool) AdminNamespace {
	return AdminNamespace{
		NamespaceID:           row.NamespaceID,
		PathPrefix:            row.PathPrefix,
		APIMajor:              row.APIMajor,
		OwnerSpecID:           row.OwnerSpecID,
		OwnerTeam:             row.OwnerTeam,
		Surface:               row.Surface,
		AllowedCallers:        append([]string(nil), row.AllowedCallers...),
		AllowedTemplateValues: parseTemplateValues(row.AllowedTemplateValues),
		Status:                row.Status,
		ExpectedVersion:       1,
		IdempotencyReplayed:   replayed,
	}
}

func adminRouteFromDB(row coredb.APIRouteVersion, replayed bool) AdminRoute {
	return AdminRoute{
		RouteVersionID:       row.RouteVersionID,
		NamespaceID:          row.NamespaceID,
		RoutePattern:         row.RoutePattern,
		Method:               row.Method,
		APIMajor:             row.APIMajor,
		SchemaVersion:        row.SchemaVersion,
		Status:               row.Status,
		AuthClass:            row.AuthClass,
		IdempotencyRequired:  row.IdempotencyRequired,
		ForceUpgradeAllowed:  row.ForceUpgradeAllowed,
		KillSwitchAllowed:    row.KillSwitchAllowed,
		ExpectedVersion:      row.ExpectedVersion,
		EmergencyExceptionID: nullStringValue(row.EmergencyExceptionID),
		IdempotencyReplayed:  replayed,
	}
}

func adminMobilePolicyFromDB(row coredb.MobileCompatibilityPolicy, replayed bool) AdminMobilePolicy {
	return AdminMobilePolicy{
		PolicyID:                     row.PolicyID,
		App:                          row.App,
		Platform:                     row.Platform,
		Environment:                  row.Environment,
		MinSupportedNativeVersion:    row.MinSupportedNativeVersion,
		RecommendedNativeVersion:     row.RecommendedNativeVersion,
		MinSupportedRuntimeVersion:   row.MinSupportedRuntimeVersion,
		MinSupportedAPIClientVersion: row.MinSupportedAPIClientVersion,
		GracePeriodDays:              row.GracePeriodDays,
		StoreURL:                     row.StoreURL,
		ReleaseNotesURL:              row.ReleaseNotesURL,
		DecisionMode:                 row.DecisionMode,
		Status:                       row.Status,
		Reason:                       row.Reason,
		ExpectedVersion:              row.ExpectedVersion,
		IdempotencyReplayed:          replayed,
	}
}

func parseTemplateValues(body []byte) map[string][]string {
	values := map[string][]string{}
	if len(body) == 0 {
		return values
	}
	_ = json.Unmarshal(body, &values)
	return values
}
