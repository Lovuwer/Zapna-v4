package apiversioning

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	coredb "github.com/zapna/core/internal/db"
)

func TestAdminNamespaceMutationRequiresCapabilityStepUpIdempotencyAndAudit(t *testing.T) {
	store := NewMemoryAdminStore()
	service := NewAdminService(store, func() time.Time {
		return time.Date(2026, 6, 15, 7, 5, 0, 0, time.UTC)
	})
	ctx := context.Background()
	request := CreateNamespaceAdminRequest{
		ExpectedVersion:       0,
		Reason:                "Add admin V2-050 namespace",
		NamespaceID:           "00000000-0000-4000-8000-000000050101",
		PathPrefix:            "/v1/admin-test",
		OwnerSpecID:           "V2-050",
		OwnerTeam:             "API Platform",
		Surface:               "admin",
		AllowedCallers:        []string{"platform_operator_with_capability"},
		AllowedTemplateValues: map[string][]string{},
	}
	actor := AdminRequestContext{
		ActorID:        "00000000-0000-4000-8000-000000050001",
		ActorType:      ActorTypeHuman,
		RequestID:      "00000000-0000-4000-8000-000000050998",
		IdempotencyKey: "namespace-create-001",
		Capabilities:   []string{CapabilityAPIVersioningNamespaceWrite},
	}

	_, err := service.CreateNamespace(ctx, actor, request)
	if err == nil || AdminProblemCode(err) != "auth.step_up_required" {
		t.Fatalf("missing step-up error = %v code=%s", err, AdminProblemCode(err))
	}

	actor.FreshStepUp = true
	created, err := service.CreateNamespace(ctx, actor, request)
	if err != nil {
		t.Fatalf("CreateNamespace: %v", err)
	}
	if created.PathPrefix != request.PathPrefix || created.ExpectedVersion != 1 {
		t.Fatalf("created namespace = %#v", created)
	}
	if len(store.AuditPayloads) != 1 {
		t.Fatalf("audit payload count = %d", len(store.AuditPayloads))
	}
	payload := store.AuditPayloads[0]
	if payload.EventName != "api_version.namespace_created" || !strings.HasPrefix(payload.IdempotencyRecordRefHash, "sha256:") {
		t.Fatalf("audit payload = %#v", payload)
	}

	replayed, err := service.CreateNamespace(ctx, actor, request)
	if err != nil {
		t.Fatalf("CreateNamespace replay: %v", err)
	}
	if !replayed.IdempotencyReplayed || replayed.NamespaceID != created.NamespaceID {
		t.Fatalf("replayed namespace = %#v; created=%#v", replayed, created)
	}
}

func TestAdminMutationRejectsUnsafeIdempotencyKey(t *testing.T) {
	store := NewMemoryAdminStore()
	service := NewAdminService(store, fixedAdminNow)
	_, err := service.CreateNamespace(context.Background(), AdminRequestContext{
		ActorID:        "00000000-0000-4000-8000-000000050001",
		ActorType:      ActorTypeHuman,
		RequestID:      "00000000-0000-4000-8000-000000050998",
		IdempotencyKey: "Bearer-admin-secret",
		Capabilities:   []string{CapabilityAPIVersioningNamespaceWrite},
		FreshStepUp:    true,
	}, CreateNamespaceAdminRequest{
		ExpectedVersion:       0,
		Reason:                "Add namespace",
		NamespaceID:           "00000000-0000-4000-8000-000000050102",
		PathPrefix:            "/v1/admin-unsafe-key",
		OwnerSpecID:           "V2-050",
		OwnerTeam:             "API Platform",
		Surface:               "admin",
		AllowedCallers:        []string{"platform_operator_with_capability"},
		AllowedTemplateValues: map[string][]string{},
	})
	if err == nil || AdminProblemCode(err) != "idempotency.key_invalid" {
		t.Fatalf("unsafe idempotency key error = %v code=%s", err, AdminProblemCode(err))
	}
	if len(store.Namespaces) != 0 || len(store.AuditPayloads) != 0 {
		t.Fatalf("unsafe idempotency key mutated state: namespaces=%d audit=%d", len(store.Namespaces), len(store.AuditPayloads))
	}
}

func TestAdminCreateMutationHashesIgnoreGeneratedIDsForReplay(t *testing.T) {
	namespace := CreateNamespaceAdminRequest{
		ExpectedVersion:       0,
		Reason:                "Add generated namespace",
		PathPrefix:            "/v1/admin-generated",
		OwnerSpecID:           "V2-050",
		OwnerTeam:             "API Platform",
		Surface:               "admin",
		AllowedCallers:        []string{"platform_operator_with_capability"},
		AllowedTemplateValues: map[string][]string{},
		generatedNamespaceID:  true,
	}
	firstNamespaceHash := adminMutationRequestHash(CapabilityAPIVersioningNamespaceWrite, namespaceIdempotencyResourceID(namespace), namespaceIdempotencyRequest(namespace))
	namespace.NamespaceID = "00000000-0000-4000-8000-000000050321"
	secondNamespaceHash := adminMutationRequestHash(CapabilityAPIVersioningNamespaceWrite, namespaceIdempotencyResourceID(namespace), namespaceIdempotencyRequest(namespace))
	if firstNamespaceHash != secondNamespaceHash {
		t.Fatalf("generated namespace ID changed idempotency hash: %s != %s", firstNamespaceHash, secondNamespaceHash)
	}

	route := RegisterRouteAdminRequest{
		ExpectedVersion:  0,
		Reason:           "Register generated route",
		NamespaceID:      "00000000-0000-4000-8000-000000050301",
		RoutePattern:     "/v1/admin-generated/routes",
		Method:           "GET",
		APIMajor:         1,
		SchemaVersion:    "1.0.0",
		Status:           string(RouteStatusActive),
		AuthClass:        "bearer",
		generatedRouteID: true,
	}
	firstRouteHash := adminMutationRequestHash(CapabilityAPIVersioningRouteWrite, routeIdempotencyResourceID(route), routeIdempotencyRequest(route))
	route.RouteVersionID = "00000000-0000-4000-8000-000000050322"
	secondRouteHash := adminMutationRequestHash(CapabilityAPIVersioningRouteWrite, routeIdempotencyResourceID(route), routeIdempotencyRequest(route))
	if firstRouteHash != secondRouteHash {
		t.Fatalf("generated route ID changed idempotency hash: %s != %s", firstRouteHash, secondRouteHash)
	}

	policy := CreateMobilePolicyAdminRequest{
		ExpectedVersion:              0,
		Reason:                       "Generated mobile policy",
		App:                          MobileAppCustomer,
		Platform:                     MobilePlatformAndroid,
		Environment:                  EnvironmentProduction,
		MinSupportedNativeVersion:    "1.0.0",
		RecommendedNativeVersion:     "1.1.0",
		MinSupportedRuntimeVersion:   "1.0.0",
		MinSupportedAPIClientVersion: "1.0.0",
		GracePeriodDays:              30,
		StoreURL:                     "https://play.google.com/store/apps/details?id=in.zapna.customer",
		ReleaseNotesURL:              "https://docs.zapna.invalid/releases/customer",
		DecisionMode:                 DecisionModeEnforce,
		Status:                       "draft",
		RuntimeClientEvidenceID:      "runtime-client-001",
		generatedPolicyID:            true,
	}
	firstPolicyHash := adminMutationRequestHash(CapabilityAPIVersioningMobilePolicyWrite, policyIdempotencyResourceID(policy), policyIdempotencyRequest(policy))
	policy.PolicyID = "00000000-0000-4000-8000-000000050323"
	secondPolicyHash := adminMutationRequestHash(CapabilityAPIVersioningMobilePolicyWrite, policyIdempotencyResourceID(policy), policyIdempotencyRequest(policy))
	if firstPolicyHash != secondPolicyHash {
		t.Fatalf("generated policy ID changed idempotency hash: %s != %s", firstPolicyHash, secondPolicyHash)
	}
}

func TestAdminRouteLifecycleRejectsMissingSuccessorAndAuditFailure(t *testing.T) {
	store := NewMemoryAdminStore()
	store.Routes["route-1"] = AdminRoute{
		RouteVersionID:      "route-1",
		NamespaceID:         "namespace-1",
		RoutePattern:        "/v1/admin/api-versioning/routes",
		Method:              "GET",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		Status:              string(RouteStatusActive),
		AuthClass:           "bearer",
		IdempotencyRequired: false,
		ExpectedVersion:     1,
	}
	service := NewAdminService(store, fixedAdminNow)
	actor := validRouteWriteActor("route-patch-001")

	_, err := service.PatchRoute(context.Background(), actor, "route-1", PatchRouteAdminRequest{
		ExpectedVersion:      1,
		Reason:               "Deprecate route",
		Status:               string(RouteStatusDeprecated),
		MobileImpactAnalyzed: true,
		DeprecatedAt:         fixedAdminNow(),
	})
	if err == nil || AdminProblemCode(err) != "request.validation_failed" {
		t.Fatalf("missing successor/doc error = %v code=%s", err, AdminProblemCode(err))
	}

	store.AuditErr = errors.New("audit sink down")
	_, err = service.PatchRoute(context.Background(), actor, "route-1", PatchRouteAdminRequest{
		ExpectedVersion:      1,
		Reason:               "Deprecate route",
		Status:               string(RouteStatusDeprecated),
		ReplacementRoute:     "/v2/admin/api-versioning/routes",
		MigrationDocURL:      "https://docs.zapna.invalid/api-versioning/routes",
		MobileImpactAnalyzed: true,
		DeprecatedAt:         fixedAdminNow(),
	})
	if err == nil || AdminProblemCode(err) != "audit.write_unavailable" {
		t.Fatalf("audit failure error = %v code=%s", err, AdminProblemCode(err))
	}
	if store.Routes["route-1"].Status != string(RouteStatusActive) {
		t.Fatalf("route mutated despite audit failure: %#v", store.Routes["route-1"])
	}
}

func TestAdminRouteRegisterRejectsCallerSuppliedSunsetGateEvidence(t *testing.T) {
	store := NewMemoryAdminStore()
	service := NewAdminService(store, fixedAdminNow)
	actor := validRouteWriteActor("route-register-preseed-001")

	_, err := service.RegisterRoute(context.Background(), actor, RegisterRouteAdminRequest{
		ExpectedVersion: 0,
		Reason:          "Register route without trusted sunset evidence",
		RouteVersionID:  "route-preseed-1",
		NamespaceID:     "namespace-1",
		RoutePattern:    "/v1/admin/api-versioning/routes",
		Method:          "GET",
		APIMajor:        1,
		SchemaVersion:   "1.0.0",
		Status:          string(RouteStatusActive),
		AuthClass:       "bearer",
		SunsetGateEvidence: map[string]any{
			"evidence_id":                   "compatibility-window-001",
			"pass":                          true,
			"telemetry_gates_passed":        true,
			"no_blocking_old_client_cohort": true,
			"privacy_threshold_met":         true,
		},
	})
	if err == nil || AdminProblemCode(err) != "request.validation_failed" {
		t.Fatalf("route registration preseed evidence error = %v code=%s", err, AdminProblemCode(err))
	}
	if len(store.Routes) != 0 || len(store.AuditPayloads) != 0 {
		t.Fatalf("route registration with caller evidence mutated state: routes=%d audit=%d", len(store.Routes), len(store.AuditPayloads))
	}
}

func TestAdminRouteSunsetRequiresTrustedApprovalsNotRequestBooleans(t *testing.T) {
	store := NewMemoryAdminStore()
	store.Routes["route-1"] = AdminRoute{
		RouteVersionID:      "route-1",
		NamespaceID:         "namespace-1",
		RoutePattern:        "/v1/admin/api-versioning/routes",
		Method:              "GET",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		Status:              string(RouteStatusDeprecated),
		AuthClass:           "bearer",
		IdempotencyRequired: false,
		ExpectedVersion:     1,
	}
	service := NewAdminService(store, fixedAdminNow)
	actor := validRouteWriteActor("route-sunset-001")
	request := PatchRouteAdminRequest{
		ExpectedVersion:      1,
		Reason:               "Activate sunset after support window",
		Status:               string(RouteStatusSunset),
		DeprecatedAt:         fixedAdminNow().AddDate(0, 0, -181),
		SunsetAt:             fixedAdminNow(),
		TelemetryGatesPassed: true,
		NoBlockingOldClient:  true,
		ReleaseOwnerApproved: true,
		APIPlatformApproved:  true,
		SunsetGateEvidence: map[string]any{
			"evidence_id": "compatibility-window-001",
		},
	}

	_, err := service.PatchRoute(context.Background(), actor, "route-1", request)
	if err == nil || AdminProblemCode(err) != "auth.capability_denied" {
		t.Fatalf("self-attested route sunset approval error = %v code=%s", err, AdminProblemCode(err))
	}
	if store.Routes["route-1"].Status != string(RouteStatusDeprecated) {
		t.Fatalf("route sunset mutated without trusted approval: %#v", store.Routes["route-1"])
	}

	actor.ReleaseApproval = true
	actor.APIPlatformOwnerApproval = true
	actor.ApproverActorIDs = []string{
		"00000000-0000-4000-8000-000000050101",
		"00000000-0000-4000-8000-000000050102",
	}
	request.ReleaseOwnerApproved = false
	request.APIPlatformApproved = false
	_, err = service.PatchRoute(context.Background(), actor, "route-1", request)
	if err == nil || AdminProblemCode(err) != "request.validation_failed" {
		t.Fatalf("route sunset without restricted gate evidence error = %v code=%s", err, AdminProblemCode(err))
	}

	request.SunsetGateEvidence = map[string]any{
		"pass":                          true,
		"consecutive_complete_utc_days": 14,
		"query_window_start":            fixedAdminNow().AddDate(0, 0, -14).Truncate(24 * time.Hour).Format(time.RFC3339),
		"query_window_end":              fixedAdminNow().Truncate(24 * time.Hour).Format(time.RFC3339),
		"privacy_threshold_met":         true,
		"rounded_counts_only":           true,
		"dashboard_query_ids":           []any{"dash-compatible-install-share-v2-050", "dash-unsupported-client-request-share-v2-050"},
		"evidence_ids":                  []any{"hll-threshold-pass-v2-050", "route-sunset-gate-pass-v2-050"},
	}
	_, err = service.PatchRoute(context.Background(), actor, "route-1", request)
	if err == nil || AdminProblemCode(err) != "request.validation_failed" {
		t.Fatalf("route sunset accepted request-supplied gate evidence: %v code=%s", err, AdminProblemCode(err))
	}

	trustedPayload := request.SunsetGateEvidence
	store.SunsetGateEvidenceRecords["route-1/compatibility-window-001"] = trustedPayload
	request.SunsetGateEvidence = map[string]any{"evidence_id": "compatibility-window-001"}
	route, err := service.PatchRoute(context.Background(), actor, "route-1", request)
	if err != nil {
		t.Fatalf("PatchRoute with trusted approvals: %v", err)
	}
	if route.Status != string(RouteStatusSunset) {
		t.Fatalf("route after trusted approval = %#v", route)
	}
	details := store.AuditPayloads[len(store.AuditPayloads)-1].Details
	approvers, ok := details["approver_actor_ids"].([]string)
	if !ok {
		t.Fatalf("route sunset audit approver_actor_ids = %#v", details["approver_actor_ids"])
	}
	if strings.Contains(strings.Join(approvers, ","), "api_platform_owner") ||
		!strings.Contains(strings.Join(approvers, ","), "00000000-0000-4000-8000-000000050101") ||
		!strings.Contains(strings.Join(approvers, ","), "00000000-0000-4000-8000-000000050102") {
		t.Fatalf("route sunset audit used placeholder approvers: %#v", approvers)
	}
}

func TestAdminPatchRouteRejectsEmergencySunsetThroughRouteWrite(t *testing.T) {
	store := NewMemoryAdminStore()
	store.Routes["route-1"] = AdminRoute{
		RouteVersionID:      "route-1",
		NamespaceID:         "namespace-1",
		RoutePattern:        "/v1/admin/api-versioning/routes",
		Method:              "GET",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		Status:              string(RouteStatusActive),
		AuthClass:           "bearer",
		IdempotencyRequired: false,
		ExpectedVersion:     1,
	}
	service := NewAdminService(store, fixedAdminNow)
	actor := validRouteWriteActor("route-patch-emergency-001")
	actor.ReleaseApproval = true
	actor.APIPlatformOwnerApproval = true
	actor.ApproverActorIDs = []string{
		"00000000-0000-4000-8000-000000050101",
		"00000000-0000-4000-8000-000000050102",
	}

	_, err := service.PatchRoute(context.Background(), actor, "route-1", PatchRouteAdminRequest{
		ExpectedVersion:       1,
		Reason:                "Attempt emergency sunset through the normal route patch endpoint",
		Status:                string(RouteStatusSunset),
		EmergencyExceptionID:  "00000000-0000-4000-8000-000000050402",
		IncidentID:            "INC-050-PATCH-001",
		FallbackPlan:          "restore previous route state",
		UserImpactNote:        "Some clients may need the static support path.",
		SupportNote:           "Support should provide the blocked-client static response only.",
		SecuritySREApproved:   true,
		PostIncidentReviewDue: fixedAdminNow().AddDate(0, 0, 2),
	})
	if err == nil || AdminProblemCode(err) != "auth.capability_denied" {
		t.Fatalf("normal route patch emergency sunset error = %v code=%s", err, AdminProblemCode(err))
	}
	if store.Routes["route-1"].Status != string(RouteStatusActive) || len(store.AuditPayloads) != 0 {
		t.Fatalf("normal route patch emergency sunset mutated state: route=%#v audits=%d", store.Routes["route-1"], len(store.AuditPayloads))
	}
}

func TestEmergencySunsetSurfacesSupportNote(t *testing.T) {
	store := NewMemoryAdminStore()
	store.Routes["route-1"] = AdminRoute{
		RouteVersionID:      "route-1",
		NamespaceID:         "namespace-1",
		RoutePattern:        "/v1/admin/api-versioning/routes",
		Method:              "GET",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		Status:              string(RouteStatusActive),
		AuthClass:           "bearer",
		IdempotencyRequired: false,
		ExpectedVersion:     1,
	}
	service := NewAdminService(store, fixedAdminNow)
	actor := validEmergencySunsetActor("route-emergency-001")

	route, err := service.EmergencySunsetRoute(context.Background(), actor, "route-1", PatchRouteAdminRequest{
		ExpectedVersion:       1,
		Reason:                "Emergency sunset for incident",
		EmergencyExceptionID:  "00000000-0000-4000-8000-000000050401",
		IncidentID:            "INC-050-001",
		FallbackPlan:          "restore previous route state",
		UserImpactNote:        "Some clients may need the static support path.",
		SupportNote:           "Support should provide the blocked-client static response only.",
		PostIncidentReviewDue: fixedAdminNow().AddDate(0, 0, 2),
	})
	if err != nil {
		t.Fatalf("EmergencySunsetRoute: %v", err)
	}
	if route.EmergencyExceptionID != "00000000-0000-4000-8000-000000050401" || route.EmergencySupportNote != "Support should provide the blocked-client static response only." {
		t.Fatalf("emergency support note not surfaced: %#v", route)
	}
	assertAuditEventPresent(t, store.AuditPayloads, "api_version.route_emergency_sunset")
	exceptionAudit := assertAuditEventPresent(t, store.AuditPayloads, "api_version.emergency_exception_created")
	if exceptionAudit.EntityType != "emergency_exception" ||
		exceptionAudit.EntityID != "00000000-0000-4000-8000-000000050401" ||
		exceptionAudit.Details["scope"] != "route" ||
		exceptionAudit.Details["support_note"] != "Support should provide the blocked-client static response only." {
		t.Fatalf("route emergency exception audit payload = %#v", exceptionAudit)
	}
}

func TestEmergencyExceptionIDConflictFailsClosed(t *testing.T) {
	store := NewMemoryAdminStore()
	for _, routeID := range []string{"route-1", "route-2"} {
		store.Routes[routeID] = AdminRoute{
			RouteVersionID:      routeID,
			NamespaceID:         "namespace-1",
			RoutePattern:        "/v1/admin/api-versioning/routes",
			Method:              "GET",
			APIMajor:            1,
			SchemaVersion:       "1.0.0",
			Status:              string(RouteStatusActive),
			AuthClass:           "bearer",
			IdempotencyRequired: false,
			ExpectedVersion:     1,
		}
	}
	service := NewAdminService(store, fixedAdminNow)
	actor := validEmergencySunsetActor("route-emergency-conflict-001")
	_, err := service.EmergencySunsetRoute(context.Background(), actor, "route-1", PatchRouteAdminRequest{
		ExpectedVersion:       1,
		Reason:                "Emergency sunset for incident",
		EmergencyExceptionID:  "00000000-0000-4000-8000-000000050403",
		IncidentID:            "INC-050-CONFLICT-001",
		FallbackPlan:          "restore previous route state",
		UserImpactNote:        "Some clients may need the static support path.",
		SupportNote:           "Support should provide the blocked-client static response only.",
		PostIncidentReviewDue: fixedAdminNow().AddDate(0, 0, 2),
	})
	if err != nil {
		t.Fatalf("EmergencySunsetRoute first exception: %v", err)
	}

	actor.IdempotencyKey = "route-emergency-conflict-002"
	_, err = service.EmergencySunsetRoute(context.Background(), actor, "route-2", PatchRouteAdminRequest{
		ExpectedVersion:       1,
		Reason:                "Emergency sunset for a different incident",
		EmergencyExceptionID:  "00000000-0000-4000-8000-000000050403",
		IncidentID:            "INC-050-CONFLICT-002",
		FallbackPlan:          "use a different fallback plan",
		UserImpactNote:        "Different client impact.",
		SupportNote:           "Different support handling.",
		PostIncidentReviewDue: fixedAdminNow().AddDate(0, 0, 2),
	})
	if err == nil || AdminProblemCode(err) != "api.emergency_exception_conflict" {
		t.Fatalf("emergency exception conflict error = %v code=%s", err, AdminProblemCode(err))
	}
	if store.Routes["route-2"].Status != string(RouteStatusActive) {
		t.Fatalf("conflicting emergency exception mutated second route: %#v", store.Routes["route-2"])
	}
}

func TestAdminMobilePolicyValidationAndActivationEvidence(t *testing.T) {
	store := NewMemoryAdminStore()
	service := NewAdminService(store, fixedAdminNow)
	actor := validMobilePolicyActor("policy-create-001")

	_, err := service.CreateMobilePolicy(context.Background(), actor, CreateMobilePolicyAdminRequest{
		ExpectedVersion:              0,
		Reason:                       "force upgrade policy",
		PolicyID:                     "policy-1",
		App:                          MobileAppCustomer,
		Platform:                     MobilePlatformAndroid,
		Environment:                  EnvironmentProduction,
		MinSupportedNativeVersion:    "1.0.0",
		RecommendedNativeVersion:     "1.1.0",
		MinSupportedRuntimeVersion:   "1.0.0",
		MinSupportedAPIClientVersion: "1.0.0",
		GracePeriodDays:              30,
		ReleaseNotesURL:              "https://docs.zapna.invalid/releases/customer",
		DecisionMode:                 DecisionModeEnforce,
		Status:                       "draft",
		RuntimeClientEvidenceID:      "runtime-client-001",
	})
	if err == nil || AdminProblemCode(err) != "request.validation_failed" {
		t.Fatalf("missing store URL error = %v code=%s", err, AdminProblemCode(err))
	}

	create := CreateMobilePolicyAdminRequest{
		ExpectedVersion:              0,
		Reason:                       "observe policy",
		PolicyID:                     "policy-1",
		App:                          MobileAppCustomer,
		Platform:                     MobilePlatformAndroid,
		Environment:                  EnvironmentProduction,
		MinSupportedNativeVersion:    "1.0.0",
		RecommendedNativeVersion:     "1.1.0",
		MinSupportedRuntimeVersion:   "1.0.0",
		MinSupportedAPIClientVersion: "1.0.0",
		GracePeriodDays:              30,
		StoreURL:                     "https://play.google.com/store/apps/details?id=in.zapna.customer",
		ReleaseNotesURL:              "https://docs.zapna.invalid/releases/customer",
		DecisionMode:                 DecisionModeEnforce,
		Status:                       "draft",
		RuntimeClientEvidenceID:      "runtime-client-001",
	}
	policy, err := service.CreateMobilePolicy(context.Background(), actor, create)
	if err != nil {
		t.Fatalf("CreateMobilePolicy: %v", err)
	}
	if policy.ExpectedVersion != 1 {
		t.Fatalf("created policy = %#v", policy)
	}

	actor.IdempotencyKey = "policy-activate-001"
	_, err = service.PatchMobilePolicy(context.Background(), actor, "policy-1", PatchMobilePolicyAdminRequest{
		ExpectedVersion: 1,
		Status:          "active",
		Reason:          "activate without evidence",
	})
	if err == nil || AdminProblemCode(err) != "request.validation_failed" {
		t.Fatalf("missing activation evidence error = %v code=%s", err, AdminProblemCode(err))
	}

	actor.ReleaseApproval = true
	actor.ReleaseApprovalActorID = "00000000-0000-4000-8000-000000050201"
	policy, err = service.PatchMobilePolicy(context.Background(), actor, "policy-1", PatchMobilePolicyAdminRequest{
		ExpectedVersion:        1,
		Status:                 "active",
		Reason:                 "activate with trusted release approval",
		StagingSmokeEvidenceID: "smoke-001",
		DeviceLabProofID:       "device-lab-001",
		RollbackPlan:           "rollback via previous active policy",
		RequiredTranslationsID: "translations-001",
		ReleaseOwnerApprovalID: "release-approval-evidence-001",
	})
	if err != nil {
		t.Fatalf("PatchMobilePolicy trusted activation: %v", err)
	}
	if policy.Status != "active" {
		t.Fatalf("activated policy = %#v", policy)
	}
	details := store.AuditPayloads[len(store.AuditPayloads)-1].Details
	if details["release_approval_actor_id"] != actor.ReleaseApprovalActorID {
		t.Fatalf("mobile policy activation audit release actor = %#v, want %s", details["release_approval_actor_id"], actor.ReleaseApprovalActorID)
	}
	if details["app"] != create.App || details["platform"] != create.Platform || details["environment"] != create.Environment || details["decision_mode"] != create.DecisionMode {
		t.Fatalf("mobile policy activation audit lost policy values: %#v", details)
	}
}

func TestAdminMobileEmergencyPolicyPersistsSupportNote(t *testing.T) {
	store := NewMemoryAdminStore()
	service := NewAdminService(store, fixedAdminNow)
	actor := validMobilePolicyActor("policy-emergency-create-001")
	create := CreateMobilePolicyAdminRequest{
		ExpectedVersion:              0,
		Reason:                       "emergency force upgrade policy",
		PolicyID:                     "policy-emergency-1",
		App:                          MobileAppCustomer,
		Platform:                     MobilePlatformAndroid,
		Environment:                  EnvironmentProduction,
		MinSupportedNativeVersion:    "1.0.0",
		RecommendedNativeVersion:     "1.1.0",
		MinSupportedRuntimeVersion:   "1.0.0",
		MinSupportedAPIClientVersion: "1.0.0",
		GracePeriodDays:              0,
		StoreURL:                     "https://play.google.com/store/apps/details?id=in.zapna.customer",
		ReleaseNotesURL:              "https://docs.zapna.invalid/releases/customer",
		DecisionMode:                 DecisionModeEmergencyEnforce,
		Status:                       "draft",
		RuntimeClientEvidenceID:      "runtime-client-001",
	}
	if _, err := service.CreateMobilePolicy(context.Background(), actor, create); err != nil {
		t.Fatalf("CreateMobilePolicy emergency: %v", err)
	}

	actor.IdempotencyKey = "policy-emergency-activate-missing-001"
	actor.ReleaseApproval = true
	actor.ReleaseApprovalActorID = "00000000-0000-4000-8000-000000050201"
	_, err := service.PatchMobilePolicy(context.Background(), actor, "policy-emergency-1", PatchMobilePolicyAdminRequest{
		ExpectedVersion:        1,
		Status:                 "active",
		Reason:                 "activate emergency policy without support note",
		StagingSmokeEvidenceID: "smoke-001",
		DeviceLabProofID:       "device-lab-001",
		RollbackPlan:           "rollback via previous active policy",
		RequiredTranslationsID: "translations-001",
		ReleaseOwnerApprovalID: "release-approval-evidence-001",
	})
	if err == nil || AdminProblemCode(err) != "request.validation_failed" {
		t.Fatalf("missing emergency support note error = %v code=%s", err, AdminProblemCode(err))
	}

	actor.IdempotencyKey = "policy-emergency-activate-001"
	actor.APIPlatformOwnerApproval = true
	actor.SecuritySREApproval = true
	actor.ApproverActorIDs = []string{"00000000-0000-4000-8000-000000050101", "00000000-0000-4000-8000-000000050102"}
	_, err = service.PatchMobilePolicy(context.Background(), actor, "policy-emergency-1", PatchMobilePolicyAdminRequest{
		ExpectedVersion:         1,
		Status:                  "active",
		Reason:                  "activate emergency policy without distinct support note",
		StagingSmokeEvidenceID:  "smoke-001",
		DeviceLabProofID:        "device-lab-001",
		RollbackPlan:            "rollback via previous active policy",
		RequiredTranslationsID:  "translations-001",
		ReleaseOwnerApprovalID:  "release-approval-evidence-001",
		EmergencyExceptionID:    "00000000-0000-4000-8000-000000050450",
		IncidentID:              "INC-050-MOBILE-000",
		FallbackPlan:            "disable force-upgrade enforcement and activate previous policy",
		UserImpactNote:          "Some clients must update before protected API calls.",
		PostIncidentReviewDueAt: fixedAdminNow().AddDate(0, 0, 2),
	})
	if err == nil || AdminProblemCode(err) != "request.validation_failed" {
		t.Fatalf("missing distinct support note error = %v code=%s", err, AdminProblemCode(err))
	}

	policy, err := service.PatchMobilePolicy(context.Background(), actor, "policy-emergency-1", PatchMobilePolicyAdminRequest{
		ExpectedVersion:         1,
		Status:                  "active",
		Reason:                  "activate emergency policy with support note",
		StagingSmokeEvidenceID:  "smoke-001",
		DeviceLabProofID:        "device-lab-001",
		RollbackPlan:            "rollback via previous active policy",
		RequiredTranslationsID:  "translations-001",
		ReleaseOwnerApprovalID:  "release-approval-evidence-001",
		EmergencyExceptionID:    "00000000-0000-4000-8000-000000050451",
		IncidentID:              "INC-050-MOBILE-001",
		FallbackPlan:            "disable force-upgrade enforcement and activate previous policy",
		UserImpactNote:          "Some clients must update before protected API calls.",
		SupportNote:             "Support should direct affected clients to the approved app store update path.",
		PostIncidentReviewDueAt: fixedAdminNow().AddDate(0, 0, 2),
	})
	if err != nil {
		t.Fatalf("PatchMobilePolicy emergency activation: %v", err)
	}
	if policy.EmergencyExceptionID != "00000000-0000-4000-8000-000000050451" || policy.EmergencySupportNote != "Support should direct affected clients to the approved app store update path." {
		t.Fatalf("emergency mobile support note not surfaced: %#v", policy)
	}
	details := store.AuditPayloads[len(store.AuditPayloads)-1].Details
	if details["emergency_exception_id"] != policy.EmergencyExceptionID || details["support_note"] != policy.EmergencySupportNote {
		t.Fatalf("emergency mobile audit details missing support note: %#v", details)
	}
	exceptionAudit := assertAuditEventPresent(t, store.AuditPayloads, "api_version.emergency_exception_created")
	if exceptionAudit.EntityType != "emergency_exception" ||
		exceptionAudit.EntityID != "00000000-0000-4000-8000-000000050451" ||
		exceptionAudit.Details["scope"] != "mobile_policy" ||
		exceptionAudit.Details["support_note"] != "Support should direct affected clients to the approved app store update path." {
		t.Fatalf("mobile policy emergency exception audit payload = %#v", exceptionAudit)
	}
	policies, err := service.ListMobilePolicies(context.Background(), AdminRequestContext{Capabilities: []string{CapabilityAPIVersioningRead}}, MobilePolicyAdminFilter{Status: "active"})
	if err != nil {
		t.Fatalf("ListMobilePolicies: %v", err)
	}
	if len(policies) != 1 || policies[0].EmergencySupportNote != policy.EmergencySupportNote {
		t.Fatalf("emergency support note not listed: %#v", policies)
	}
}

func TestAdminMobilePolicyRejectsEmergencyExceptionOnNonEmergencyStatus(t *testing.T) {
	store := NewMemoryAdminStore()
	service := NewAdminService(store, fixedAdminNow)
	actor := validMobilePolicyActor("policy-non-emergency-create-001")
	if _, err := service.CreateMobilePolicy(context.Background(), actor, CreateMobilePolicyAdminRequest{
		ExpectedVersion:              0,
		Reason:                       "standard force upgrade policy",
		PolicyID:                     "policy-non-emergency-1",
		App:                          MobileAppCustomer,
		Platform:                     MobilePlatformAndroid,
		Environment:                  EnvironmentProduction,
		MinSupportedNativeVersion:    "1.0.0",
		RecommendedNativeVersion:     "1.1.0",
		MinSupportedRuntimeVersion:   "1.0.0",
		MinSupportedAPIClientVersion: "1.0.0",
		GracePeriodDays:              30,
		StoreURL:                     "https://play.google.com/store/apps/details?id=in.zapna.customer",
		ReleaseNotesURL:              "https://docs.zapna.invalid/releases/customer",
		DecisionMode:                 DecisionModeEnforce,
		Status:                       "draft",
		RuntimeClientEvidenceID:      "runtime-client-001",
	}); err != nil {
		t.Fatalf("CreateMobilePolicy non-emergency: %v", err)
	}

	actor.IdempotencyKey = "policy-non-emergency-stage-001"
	auditCount := len(store.AuditPayloads)
	_, err := service.PatchMobilePolicy(context.Background(), actor, "policy-non-emergency-1", PatchMobilePolicyAdminRequest{
		ExpectedVersion:         1,
		Status:                  "staged",
		Reason:                  "stage policy with invalid emergency metadata",
		StagingSmokeEvidenceID:  "smoke-001",
		DeviceLabProofID:        "device-lab-001",
		RollbackPlan:            "rollback via previous active policy",
		RequiredTranslationsID:  "translations-001",
		ReleaseOwnerApprovalID:  "release-approval-evidence-001",
		EmergencyExceptionID:    "00000000-0000-4000-8000-000000050452",
		IncidentID:              "INC-050-MOBILE-STAGE-001",
		FallbackPlan:            "disable staged policy",
		UserImpactNote:          "No production clients should be affected.",
		SupportNote:             "Support should not receive emergency instructions for a staged policy.",
		PostIncidentReviewDueAt: fixedAdminNow().AddDate(0, 0, 2),
	})
	if err == nil || AdminProblemCode(err) != "request.validation_failed" {
		t.Fatalf("non-emergency mobile emergency metadata error = %v code=%s", err, AdminProblemCode(err))
	}
	if store.MobilePolicies["policy-non-emergency-1"].Status != "draft" || len(store.EmergencyExceptions) != 0 || len(store.AuditPayloads) != auditCount {
		t.Fatalf("non-emergency mobile emergency metadata mutated state: policy=%#v exceptions=%#v audits=%d want audits=%d", store.MobilePolicies["policy-non-emergency-1"], store.EmergencyExceptions, len(store.AuditPayloads), auditCount)
	}
}

func TestMobilePolicyStoreRejectsEmergencyExceptionOnNonActiveStatus(t *testing.T) {
	store := NewMemoryAdminStore()
	service := NewAdminService(store, fixedAdminNow)
	store.MobilePolicies["policy-store-boundary-1"] = AdminMobilePolicy{
		PolicyID:                     "policy-store-boundary-1",
		App:                          MobileAppCustomer,
		Platform:                     MobilePlatformAndroid,
		Environment:                  EnvironmentProduction,
		MinSupportedNativeVersion:    "1.0.0",
		RecommendedNativeVersion:     "1.1.0",
		MinSupportedRuntimeVersion:   "1.0.0",
		MinSupportedAPIClientVersion: "1.0.0",
		DecisionMode:                 DecisionModeEnforce,
		Status:                       "draft",
		ExpectedVersion:              1,
	}
	actor := validMobilePolicyActor("policy-store-boundary-001")
	request := PatchMobilePolicyAdminRequest{
		ExpectedVersion:         1,
		Status:                  "staged",
		Reason:                  "stage policy with invalid direct-store emergency metadata",
		EmergencyExceptionID:    "00000000-0000-4000-8000-000000050453",
		IncidentID:              "INC-050-MOBILE-STORE-001",
		FallbackPlan:            "disable staged policy",
		UserImpactNote:          "No production clients should be affected.",
		SupportNote:             "Support should not receive emergency instructions for a staged policy.",
		PostIncidentReviewDueAt: fixedAdminNow().AddDate(0, 0, 2),
	}
	exceptionPayload := service.emergencyExceptionCreatedAuditPayload(actor, CapabilityAPIVersioningMobilePolicyWrite, "mobile_policy", request.EmergencyExceptionID, request.IncidentID, request.SupportNote, request.PostIncidentReviewDueAt, request.Reason)
	request.emergencyExceptionAuditPayload = &exceptionPayload
	primaryPayload := service.auditPayload(actor, "api_version.mobile_policy_staged", CapabilityAPIVersioningMobilePolicyWrite, "mobile_policy", "policy-store-boundary-1", 1, 2, request.Reason, map[string]any{
		"policy_id": request.EmergencyExceptionID,
	})

	_, err := store.PatchMobilePolicy(context.Background(), actor, "policy-store-boundary-1", request, primaryPayload)
	if err == nil || AdminProblemCode(err) != "request.validation_failed" {
		t.Fatalf("direct store non-active mobile emergency error = %v code=%s", err, AdminProblemCode(err))
	}
	if store.MobilePolicies["policy-store-boundary-1"].Status != "draft" || len(store.EmergencyExceptions) != 0 || len(store.AuditPayloads) != 0 {
		t.Fatalf("direct store non-active mobile emergency mutated state: policy=%#v exceptions=%#v audits=%d", store.MobilePolicies["policy-store-boundary-1"], store.EmergencyExceptions, len(store.AuditPayloads))
	}
}

func TestMobilePolicyStoreRejectsEmergencyMetadataWithoutExceptionIDOnNonActiveStatus(t *testing.T) {
	store := NewMemoryAdminStore()
	service := NewAdminService(store, fixedAdminNow)
	store.MobilePolicies["policy-store-boundary-metadata-1"] = AdminMobilePolicy{
		PolicyID:                     "policy-store-boundary-metadata-1",
		App:                          MobileAppCustomer,
		Platform:                     MobilePlatformAndroid,
		Environment:                  EnvironmentProduction,
		MinSupportedNativeVersion:    "1.0.0",
		RecommendedNativeVersion:     "1.1.0",
		MinSupportedRuntimeVersion:   "1.0.0",
		MinSupportedAPIClientVersion: "1.0.0",
		DecisionMode:                 DecisionModeEnforce,
		Status:                       "draft",
		ExpectedVersion:              1,
	}
	actor := validMobilePolicyActor("policy-store-boundary-metadata-001")
	request := PatchMobilePolicyAdminRequest{
		ExpectedVersion:         1,
		Status:                  "staged",
		Reason:                  "stage policy with invalid direct-store emergency metadata",
		IncidentID:              "INC-050-MOBILE-STORE-002",
		FallbackPlan:            "disable staged policy",
		UserImpactNote:          "No production clients should be affected.",
		SupportNote:             "Support should not receive emergency instructions for a staged policy.",
		PostIncidentReviewDueAt: fixedAdminNow().AddDate(0, 0, 2),
	}
	primaryPayload := service.auditPayload(actor, "api_version.mobile_policy_activated", CapabilityAPIVersioningMobilePolicyWrite, "mobile_policy", "policy-store-boundary-metadata-1", 1, 2, request.Reason, map[string]any{
		"policy_id":                      "policy-store-boundary-metadata-1",
		"app":                            string(MobileAppCustomer),
		"platform":                       string(MobilePlatformAndroid),
		"environment":                    string(EnvironmentProduction),
		"decision_mode":                  string(DecisionModeEnforce),
		"staging_smoke_evidence_id":      "smoke-store-boundary-metadata-001",
		"rollback_plan":                  "rollback via previous active policy",
		"release_approval_id":            "release-approval-store-boundary-metadata-001",
		"release_approval_actor_id":      "00000000-0000-4000-8000-000000050202",
		"required_translations_id":       "translations-store-boundary-metadata-001",
		"device_lab_proof_id":            "device-lab-store-boundary-metadata-001",
		"runtime_client_evidence_id":     "runtime-client-store-boundary-metadata-001",
		"store_distribution_evidence_id": "store-distribution-store-boundary-metadata-001",
	})

	_, err := store.PatchMobilePolicy(context.Background(), actor, "policy-store-boundary-metadata-1", request, primaryPayload)
	if err == nil || AdminProblemCode(err) != "request.validation_failed" {
		t.Fatalf("direct store non-active mobile emergency metadata error = %v code=%s", err, AdminProblemCode(err))
	}
	if store.MobilePolicies["policy-store-boundary-metadata-1"].Status != "draft" || len(store.EmergencyExceptions) != 0 || len(store.AuditPayloads) != 0 {
		t.Fatalf("direct store non-active mobile emergency metadata mutated state: policy=%#v exceptions=%#v audits=%d", store.MobilePolicies["policy-store-boundary-metadata-1"], store.EmergencyExceptions, len(store.AuditPayloads))
	}
}

func TestPostgresMobilePolicyStoreRejectsEmergencyMetadataBeforeTransaction(t *testing.T) {
	beginner := &failIfBegun{}
	store := NewPostgresAdminStore(beginner)
	service := NewAdminService(NewMemoryAdminStore(), fixedAdminNow)
	actor := validMobilePolicyActor("policy-postgres-boundary-metadata-001")
	request := PatchMobilePolicyAdminRequest{
		ExpectedVersion:         1,
		Status:                  "staged",
		Reason:                  "stage policy with invalid direct-store emergency metadata",
		IncidentID:              "INC-050-MOBILE-POSTGRES-001",
		FallbackPlan:            "disable staged policy",
		UserImpactNote:          "No production clients should be affected.",
		SupportNote:             "Support should not receive emergency instructions for a staged policy.",
		PostIncidentReviewDueAt: fixedAdminNow().AddDate(0, 0, 2),
	}
	primaryPayload := service.auditPayload(actor, "api_version.mobile_policy_activated", CapabilityAPIVersioningMobilePolicyWrite, "mobile_policy", "policy-postgres-boundary-metadata-1", 1, 2, request.Reason, map[string]any{
		"policy_id":                 "policy-postgres-boundary-metadata-1",
		"app":                       string(MobileAppCustomer),
		"platform":                  string(MobilePlatformAndroid),
		"environment":               string(EnvironmentProduction),
		"decision_mode":             string(DecisionModeEnforce),
		"staging_smoke_evidence_id": "smoke-postgres-boundary-metadata-001",
		"rollback_plan":             "rollback via previous active policy",
	})

	_, err := store.PatchMobilePolicy(context.Background(), actor, "policy-postgres-boundary-metadata-1", request, primaryPayload)
	if err == nil || AdminProblemCode(err) != "request.validation_failed" {
		t.Fatalf("postgres store non-active mobile emergency metadata error = %v code=%s", err, AdminProblemCode(err))
	}
	if beginner.began {
		t.Fatalf("postgres store began transaction before rejecting non-active mobile emergency metadata")
	}
}

func TestAdminEASRolloutDecisionRequiresReleaseApproval(t *testing.T) {
	store := NewMemoryAdminStore()
	store.EASRollouts["rollout-1"] = EASRolloutRecord{
		RolloutID:         "rollout-1",
		App:               MobileAppCustomer,
		Platform:          MobilePlatformAndroid,
		Channel:           "staging",
		RuntimeVersion:    "1.0.0",
		NativeVersion:     "1.0.0",
		CurrentState:      EASRolloutStatePlanned,
		CurrentPercentage: 0,
		ExpectedVersion:   1,
	}
	service := NewAdminService(store, fixedAdminNow)
	actor := AdminRequestContext{
		ActorID:        "00000000-0000-4000-8000-000000050001",
		ActorType:      ActorTypeHuman,
		RequestID:      "00000000-0000-4000-8000-000000050998",
		IdempotencyKey: "eas-decision-001",
		Capabilities:   []string{CapabilityAPIVersioningEASRolloutWrite},
	}
	request := RecordEASRolloutDecisionAdminRequest{
		ExpectedVersion:        1,
		Decision:               string(EASRolloutDecisionPublishStaging),
		FromState:              string(EASRolloutStatePlanned),
		ToState:                string(EASRolloutStateStagingPublished),
		EASUpdateGroupID:       "easupd_001",
		Reason:                 "staging publish evidence",
		ReleaseApprovalActorID: "00000000-0000-4000-8000-000000050002",
		Evidence: EASRolloutEvidence{
			EASArtifactURL:     "https://expo.dev/accounts/zapna/projects/customer/updates/001",
			SupportNote:        "Static support note.",
			MetricsWindowStart: fixedAdminNow().Add(-time.Hour),
			MetricsWindowEnd:   fixedAdminNow(),
		},
	}

	_, err := service.RecordEASRolloutDecision(context.Background(), actor, "rollout-1", request)
	if err == nil || AdminProblemCode(err) != "auth.step_up_required" {
		t.Fatalf("missing step-up error = %v code=%s", err, AdminProblemCode(err))
	}
	actor.FreshStepUp = true
	_, err = service.RecordEASRolloutDecision(context.Background(), actor, "rollout-1", request)
	if err == nil || AdminProblemCode(err) != "auth.capability_denied" {
		t.Fatalf("missing release approval error = %v code=%s", err, AdminProblemCode(err))
	}
	actor.ReleaseApproval = true
	actor.ReleaseApprovalActorID = "00000000-0000-4000-8000-000000050202"
	request.ReleaseApprovalActorID = "00000000-0000-4000-8000-000000059999"
	result, err := service.RecordEASRolloutDecision(context.Background(), actor, "rollout-1", request)
	if err != nil {
		t.Fatalf("RecordEASRolloutDecision: %v", err)
	}
	if result.Rollout.CurrentState != EASRolloutStateStagingPublished || result.Decision.DecisionID == "" {
		t.Fatalf("EAS decision result = %#v", result)
	}
	details := store.AuditPayloads[len(store.AuditPayloads)-1].Details
	if details["release_approval_actor_id"] != actor.ReleaseApprovalActorID {
		t.Fatalf("EAS decision audit release actor = %#v, want %s", details["release_approval_actor_id"], actor.ReleaseApprovalActorID)
	}
}

func TestAdminEASRolloutIncreaseRejectsRequestSuppliedMonitorMetricsWithoutPersistedEvidence(t *testing.T) {
	store := NewMemoryAdminStore()
	store.EASRollouts["rollout-increase-1"] = EASRolloutRecord{
		RolloutID:         "rollout-increase-1",
		App:               MobileAppCustomer,
		Platform:          MobilePlatformAndroid,
		Channel:           "production",
		RuntimeVersion:    "1.0.0",
		NativeVersion:     "1.0.0",
		CurrentState:      EASRolloutStateProductionStarted,
		CurrentPercentage: 10,
		ExpectedVersion:   1,
	}
	service := NewAdminService(store, fixedAdminNow)
	fromPercent, toPercent := 10, 25
	actor := AdminRequestContext{
		ActorID:                "00000000-0000-4000-8000-000000050001",
		ActorType:              ActorTypeHuman,
		RequestID:              "00000000-0000-4000-8000-000000050998",
		IdempotencyKey:         "eas-increase-001",
		Capabilities:           []string{CapabilityAPIVersioningEASRolloutWrite},
		FreshStepUp:            true,
		ReleaseApproval:        true,
		ReleaseApprovalActorID: "00000000-0000-4000-8000-000000050202",
	}
	request := RecordEASRolloutDecisionAdminRequest{
		ExpectedVersion:        1,
		Decision:               string(EASRolloutDecisionIncreaseRollout),
		FromState:              string(EASRolloutStateProductionStarted),
		ToState:                string(EASRolloutStateProductionIncreased),
		FromPercentage:         &fromPercent,
		ToPercentage:           &toPercent,
		EASUpdateGroupID:       "easupd_increase_001",
		Reason:                 "increase rollout after monitor pass",
		ReleaseApprovalActorID: "00000000-0000-4000-8000-000000050202",
		Evidence: EASRolloutEvidence{
			MonitorEvidenceID:             "missing-persisted-monitor-evidence",
			EASArtifactURL:                "https://expo.dev/accounts/zapna/projects/customer/updates/increase",
			SupportNote:                   "No support spike observed.",
			MetricsWindowStart:            fixedAdminNow().Add(-10 * time.Minute),
			MetricsWindowEnd:              fixedAdminNow().Add(-5 * time.Minute),
			CrashFreeSessionsPercent:      99.95,
			APIErrorRatePercent:           0.01,
			VersionPolicyErrorRatePercent: 0,
			UpdateFailureRatePercent:      0,
		},
	}

	_, err := service.RecordEASRolloutDecision(context.Background(), actor, "rollout-increase-1", request)
	if err == nil || AdminProblemCode(err) != "api.invalid_eas_rollout_decision" {
		t.Fatalf("request-supplied monitor metrics error = %v code=%s, want api.invalid_eas_rollout_decision", err, AdminProblemCode(err))
	}
	if len(store.AuditPayloads) != 0 {
		t.Fatalf("audit payload persisted for untrusted monitor evidence: %#v", store.AuditPayloads)
	}
}

func TestAdminEASRolloutRejectsEmergencyExceptionOnNonRollbackDecision(t *testing.T) {
	store := NewMemoryAdminStore()
	store.EASRollouts["rollout-non-rollback-1"] = EASRolloutRecord{
		RolloutID:         "rollout-non-rollback-1",
		App:               MobileAppCustomer,
		Platform:          MobilePlatformAndroid,
		Channel:           "staging",
		RuntimeVersion:    "1.0.0",
		NativeVersion:     "1.0.0",
		CurrentState:      EASRolloutStatePlanned,
		CurrentPercentage: 0,
		ExpectedVersion:   1,
	}
	service := NewAdminService(store, fixedAdminNow)
	actor := AdminRequestContext{
		ActorID:                "00000000-0000-4000-8000-000000050001",
		ActorType:              ActorTypeHuman,
		RequestID:              "00000000-0000-4000-8000-000000050998",
		IdempotencyKey:         "eas-non-rollback-001",
		Capabilities:           []string{CapabilityAPIVersioningEASRolloutWrite},
		FreshStepUp:            true,
		ReleaseApproval:        true,
		ReleaseApprovalActorID: "00000000-0000-4000-8000-000000050202",
	}
	_, err := service.RecordEASRolloutDecision(context.Background(), actor, "rollout-non-rollback-1", RecordEASRolloutDecisionAdminRequest{
		ExpectedVersion:         1,
		Decision:                string(EASRolloutDecisionPublishStaging),
		FromState:               string(EASRolloutStatePlanned),
		ToState:                 string(EASRolloutStateStagingPublished),
		EASUpdateGroupID:        "easupd_non_rollback_001",
		Reason:                  "publish staging with invalid emergency metadata",
		EmergencyExceptionID:    "00000000-0000-4000-8000-000000050462",
		IncidentID:              "INC-050-EAS-STAGING-001",
		FallbackPlan:            "republish previous staging update",
		UserImpactNote:          "No production clients should be affected.",
		PostIncidentReviewDueAt: fixedAdminNow().AddDate(0, 0, 2),
		Evidence: EASRolloutEvidence{
			EASArtifactURL:     "https://expo.dev/accounts/zapna/projects/customer/updates/non-rollback",
			SupportNote:        "Support should not receive rollback instructions for a staging publish.",
			MetricsWindowStart: fixedAdminNow().Add(-time.Hour),
			MetricsWindowEnd:   fixedAdminNow(),
		},
	})
	if err == nil || AdminProblemCode(err) != "api.invalid_eas_rollout_decision" {
		t.Fatalf("non-rollback EAS emergency metadata error = %v code=%s", err, AdminProblemCode(err))
	}
	if store.EASRollouts["rollout-non-rollback-1"].CurrentState != EASRolloutStatePlanned || len(store.EmergencyExceptions) != 0 || len(store.AuditPayloads) != 0 {
		t.Fatalf("non-rollback EAS emergency metadata mutated state: rollout=%#v exceptions=%#v audits=%d", store.EASRollouts["rollout-non-rollback-1"], store.EmergencyExceptions, len(store.AuditPayloads))
	}
}

func TestEASRolloutStoreRejectsEmergencyExceptionOnNonRollbackDecision(t *testing.T) {
	store := NewMemoryAdminStore()
	store.EASRollouts["rollout-store-boundary-1"] = EASRolloutRecord{
		RolloutID:         "rollout-store-boundary-1",
		App:               MobileAppCustomer,
		Platform:          MobilePlatformAndroid,
		Channel:           "staging",
		RuntimeVersion:    "1.0.0",
		NativeVersion:     "1.0.0",
		CurrentState:      EASRolloutStatePlanned,
		CurrentPercentage: 0,
		ExpectedVersion:   1,
	}
	service := NewAdminService(store, fixedAdminNow)
	actor := AdminRequestContext{
		ActorID:                "00000000-0000-4000-8000-000000050001",
		ActorType:              ActorTypeHuman,
		RequestID:              "00000000-0000-4000-8000-000000050998",
		IdempotencyKey:         "eas-store-boundary-001",
		Capabilities:           []string{CapabilityAPIVersioningEASRolloutWrite},
		FreshStepUp:            true,
		ReleaseApproval:        true,
		ReleaseApprovalActorID: "00000000-0000-4000-8000-000000050202",
	}
	request := RecordEASRolloutDecisionAdminRequest{
		ExpectedVersion:         1,
		Decision:                string(EASRolloutDecisionPublishStaging),
		FromState:               string(EASRolloutStatePlanned),
		ToState:                 string(EASRolloutStateStagingPublished),
		EASUpdateGroupID:        "easupd_store_boundary_001",
		Reason:                  "publish staging with invalid direct-store emergency metadata",
		ReleaseApprovalActorID:  actor.ReleaseApprovalActorID,
		EmergencyExceptionID:    "00000000-0000-4000-8000-000000050463",
		IncidentID:              "INC-050-EAS-STORE-001",
		FallbackPlan:            "republish previous staging update",
		UserImpactNote:          "No production clients should be affected.",
		PostIncidentReviewDueAt: fixedAdminNow().AddDate(0, 0, 2),
		Evidence: EASRolloutEvidence{
			EASArtifactURL:     "https://expo.dev/accounts/zapna/projects/customer/updates/store-boundary",
			SupportNote:        "Support should not receive rollback instructions for a staging publish.",
			MetricsWindowStart: fixedAdminNow().Add(-time.Hour),
			MetricsWindowEnd:   fixedAdminNow(),
		},
	}
	exceptionPayload := service.emergencyExceptionCreatedAuditPayload(actor, CapabilityAPIVersioningEASRolloutWrite, "eas_rollout", request.EmergencyExceptionID, request.IncidentID, request.Evidence.SupportNote, request.PostIncidentReviewDueAt, request.Reason)
	request.emergencyExceptionAuditPayload = &exceptionPayload
	primaryPayload := service.auditPayload(actor, "api_version.eas_rollout_decision", CapabilityAPIVersioningEASRolloutWrite, "eas_rollout", "rollout-store-boundary-1", 1, 2, request.Reason, map[string]any{
		"decision_id": "00000000-0000-4000-8000-000000050464",
	})

	_, err := store.RecordEASRolloutDecision(context.Background(), actor, "rollout-store-boundary-1", request, primaryPayload)
	if err == nil || AdminProblemCode(err) != "api.invalid_eas_rollout_decision" {
		t.Fatalf("direct store non-rollback EAS emergency error = %v code=%s", err, AdminProblemCode(err))
	}
	if store.EASRollouts["rollout-store-boundary-1"].CurrentState != EASRolloutStatePlanned || len(store.EmergencyExceptions) != 0 || len(store.AuditPayloads) != 0 {
		t.Fatalf("direct store non-rollback EAS emergency mutated state: rollout=%#v exceptions=%#v audits=%d", store.EASRollouts["rollout-store-boundary-1"], store.EmergencyExceptions, len(store.AuditPayloads))
	}
}

func TestEASRolloutStoreRejectsEmergencyMetadataWithoutExceptionIDOnNonRollbackDecision(t *testing.T) {
	store := NewMemoryAdminStore()
	store.EASRollouts["rollout-store-boundary-metadata-1"] = EASRolloutRecord{
		RolloutID:         "rollout-store-boundary-metadata-1",
		App:               MobileAppCustomer,
		Platform:          MobilePlatformAndroid,
		Channel:           "staging",
		RuntimeVersion:    "1.0.0",
		NativeVersion:     "1.0.0",
		CurrentState:      EASRolloutStatePlanned,
		CurrentPercentage: 0,
		ExpectedVersion:   1,
	}
	service := NewAdminService(store, fixedAdminNow)
	actor := AdminRequestContext{
		ActorID:                "00000000-0000-4000-8000-000000050001",
		ActorType:              ActorTypeHuman,
		RequestID:              "00000000-0000-4000-8000-000000050998",
		IdempotencyKey:         "eas-store-boundary-metadata-001",
		Capabilities:           []string{CapabilityAPIVersioningEASRolloutWrite},
		FreshStepUp:            true,
		ReleaseApproval:        true,
		ReleaseApprovalActorID: "00000000-0000-4000-8000-000000050202",
	}
	request := RecordEASRolloutDecisionAdminRequest{
		ExpectedVersion:        1,
		Decision:               string(EASRolloutDecisionPublishStaging),
		FromState:              string(EASRolloutStatePlanned),
		ToState:                string(EASRolloutStateStagingPublished),
		EASUpdateGroupID:       "easupd_store_boundary_metadata_001",
		Reason:                 "publish staging with invalid direct-store emergency metadata",
		ReleaseApprovalActorID: actor.ReleaseApprovalActorID,
		IncidentID:             "INC-050-EAS-STORE-002",
		FallbackPlan:           "republish previous staging update",
		UserImpactNote:         "No production clients should be affected.",
		Evidence: EASRolloutEvidence{
			EASArtifactURL:     "https://expo.dev/accounts/zapna/projects/customer/updates/store-boundary-metadata",
			SupportNote:        "Support should not receive rollback instructions for a staging publish.",
			MetricsWindowStart: fixedAdminNow().Add(-time.Hour),
			MetricsWindowEnd:   fixedAdminNow(),
		},
	}
	primaryPayload := service.auditPayload(actor, "api_version.eas_rollout_decision", CapabilityAPIVersioningEASRolloutWrite, "eas_rollout", "rollout-store-boundary-metadata-1", 1, 2, request.Reason, map[string]any{
		"rollout_id":                "rollout-store-boundary-metadata-1",
		"decision_id":               "00000000-0000-4000-8000-000000050465",
		"decision":                  request.Decision,
		"from_state":                request.FromState,
		"to_state":                  request.ToState,
		"from_percentage":           nil,
		"to_percentage":             nil,
		"eas_update_group_id":       request.EASUpdateGroupID,
		"rollback_artifact_id":      "",
		"metrics_window_start":      request.Evidence.MetricsWindowStart.UTC().Format(time.RFC3339),
		"metrics_window_end":        request.Evidence.MetricsWindowEnd.UTC().Format(time.RFC3339),
		"eas_artifact_url":          request.Evidence.EASArtifactURL,
		"release_approval_actor_id": actor.ReleaseApprovalActorID,
	})

	_, err := store.RecordEASRolloutDecision(context.Background(), actor, "rollout-store-boundary-metadata-1", request, primaryPayload)
	if err == nil || AdminProblemCode(err) != "api.invalid_eas_rollout_decision" {
		t.Fatalf("direct store non-rollback EAS emergency metadata error = %v code=%s", err, AdminProblemCode(err))
	}
	if store.EASRollouts["rollout-store-boundary-metadata-1"].CurrentState != EASRolloutStatePlanned || len(store.EmergencyExceptions) != 0 || len(store.AuditPayloads) != 0 {
		t.Fatalf("direct store non-rollback EAS emergency metadata mutated state: rollout=%#v exceptions=%#v audits=%d", store.EASRollouts["rollout-store-boundary-metadata-1"], store.EmergencyExceptions, len(store.AuditPayloads))
	}
}

func TestPostgresEASRolloutStoreRejectsEmergencyMetadataBeforeTransaction(t *testing.T) {
	beginner := &failIfBegun{}
	store := NewPostgresAdminStore(beginner)
	service := NewAdminService(NewMemoryAdminStore(), fixedAdminNow)
	actor := AdminRequestContext{
		ActorID:                "00000000-0000-4000-8000-000000050001",
		ActorType:              ActorTypeHuman,
		RequestID:              "00000000-0000-4000-8000-000000050998",
		IdempotencyKey:         "eas-postgres-boundary-metadata-001",
		Capabilities:           []string{CapabilityAPIVersioningEASRolloutWrite},
		FreshStepUp:            true,
		ReleaseApproval:        true,
		ReleaseApprovalActorID: "00000000-0000-4000-8000-000000050202",
	}
	request := RecordEASRolloutDecisionAdminRequest{
		ExpectedVersion:        1,
		Decision:               string(EASRolloutDecisionPublishStaging),
		FromState:              string(EASRolloutStatePlanned),
		ToState:                string(EASRolloutStateStagingPublished),
		EASUpdateGroupID:       "easupd_postgres_boundary_metadata_001",
		Reason:                 "publish staging with invalid direct-store emergency metadata",
		ReleaseApprovalActorID: actor.ReleaseApprovalActorID,
		IncidentID:             "INC-050-EAS-POSTGRES-001",
		FallbackPlan:           "republish previous staging update",
		UserImpactNote:         "No production clients should be affected.",
		Evidence: EASRolloutEvidence{
			EASArtifactURL:     "https://expo.dev/accounts/zapna/projects/customer/updates/postgres-boundary-metadata",
			SupportNote:        "Support should not receive rollback instructions for a staging publish.",
			MetricsWindowStart: fixedAdminNow().Add(-time.Hour),
			MetricsWindowEnd:   fixedAdminNow(),
		},
	}
	primaryPayload := service.auditPayload(actor, "api_version.eas_rollout_decision", CapabilityAPIVersioningEASRolloutWrite, "eas_rollout", "rollout-postgres-boundary-metadata-1", 1, 2, request.Reason, map[string]any{
		"rollout_id":           "rollout-postgres-boundary-metadata-1",
		"decision_id":          "00000000-0000-4000-8000-000000050466",
		"decision":             request.Decision,
		"from_state":           request.FromState,
		"to_state":             request.ToState,
		"eas_update_group_id":  request.EASUpdateGroupID,
		"metrics_window_start": request.Evidence.MetricsWindowStart.UTC().Format(time.RFC3339),
		"metrics_window_end":   request.Evidence.MetricsWindowEnd.UTC().Format(time.RFC3339),
	})

	_, err := store.RecordEASRolloutDecision(context.Background(), actor, "rollout-postgres-boundary-metadata-1", request, primaryPayload)
	if err == nil || AdminProblemCode(err) != "api.invalid_eas_rollout_decision" {
		t.Fatalf("postgres store non-rollback EAS emergency metadata error = %v code=%s", err, AdminProblemCode(err))
	}
	if beginner.began {
		t.Fatalf("postgres store began transaction before rejecting non-rollback EAS emergency metadata")
	}
}

func TestAdminEASRollbackRequiresEmergencySupportNote(t *testing.T) {
	store := NewMemoryAdminStore()
	store.EASRollouts["rollout-rollback-1"] = EASRolloutRecord{
		RolloutID:         "rollout-rollback-1",
		App:               MobileAppCustomer,
		Platform:          MobilePlatformAndroid,
		Channel:           "production",
		RuntimeVersion:    "1.0.0",
		NativeVersion:     "1.0.0",
		CurrentState:      EASRolloutStateProductionStarted,
		CurrentPercentage: 10,
		ExpectedVersion:   1,
	}
	service := NewAdminService(store, fixedAdminNow)
	fromPercent, toPercent := 10, 10
	actor := AdminRequestContext{
		ActorID:                "00000000-0000-4000-8000-000000050001",
		ActorType:              ActorTypeHuman,
		RequestID:              "00000000-0000-4000-8000-000000050998",
		IdempotencyKey:         "eas-rollback-missing-001",
		Capabilities:           []string{CapabilityAPIVersioningEASRolloutWrite},
		FreshStepUp:            true,
		ReleaseApproval:        true,
		ReleaseApprovalActorID: "00000000-0000-4000-8000-000000050202",
	}
	request := RecordEASRolloutDecisionAdminRequest{
		ExpectedVersion:    1,
		Decision:           string(EASRolloutDecisionRevertUpdate),
		FromState:          string(EASRolloutStateProductionStarted),
		ToState:            string(EASRolloutStateReverted),
		FromPercentage:     &fromPercent,
		ToPercentage:       &toPercent,
		EASUpdateGroupID:   "easupd_rollback_001",
		RollbackArtifactID: "rollback-artifact-001",
		Reason:             "rollback production update",
		Evidence: EASRolloutEvidence{
			EASArtifactURL:      "https://expo.dev/accounts/zapna/projects/customer/updates/rollback",
			RollbackArtifactURL: "https://expo.dev/accounts/zapna/projects/customer/updates/previous",
			SupportNote:         "Support should advise affected users that the previous update is being republished.",
			MetricsWindowStart:  fixedAdminNow().Add(-time.Hour),
			MetricsWindowEnd:    fixedAdminNow(),
		},
	}
	_, err := service.RecordEASRolloutDecision(context.Background(), actor, "rollout-rollback-1", request)
	if err == nil || AdminProblemCode(err) != "request.validation_failed" {
		t.Fatalf("missing EAS emergency exception error = %v code=%s", err, AdminProblemCode(err))
	}

	actor.IdempotencyKey = "eas-rollback-001"
	actor.SecuritySREApproval = true
	actor.ApproverActorIDs = []string{"00000000-0000-4000-8000-000000050101", "00000000-0000-4000-8000-000000050102"}
	request.EmergencyExceptionID = "00000000-0000-4000-8000-000000050461"
	request.IncidentID = "INC-050-EAS-001"
	request.FallbackPlan = "republish previous EAS update on the production channel"
	request.UserImpactNote = "Some clients may receive a reverted update."
	request.PostIncidentReviewDueAt = fixedAdminNow().AddDate(0, 0, 2)
	result, err := service.RecordEASRolloutDecision(context.Background(), actor, "rollout-rollback-1", request)
	if err != nil {
		t.Fatalf("RecordEASRolloutDecision rollback: %v", err)
	}
	if result.Rollout.CurrentState != EASRolloutStateReverted {
		t.Fatalf("rollback result = %#v", result)
	}
	details := store.AuditPayloads[len(store.AuditPayloads)-1].Details
	if details["emergency_exception_id"] != request.EmergencyExceptionID || details["support_note"] != request.Evidence.SupportNote {
		t.Fatalf("EAS rollback audit details missing support note: %#v", details)
	}
	exceptionAudit := assertAuditEventPresent(t, store.AuditPayloads, "api_version.emergency_exception_created")
	if exceptionAudit.EntityType != "emergency_exception" ||
		exceptionAudit.EntityID != "00000000-0000-4000-8000-000000050461" ||
		exceptionAudit.Details["scope"] != "eas_rollout" ||
		exceptionAudit.Details["support_note"] != request.Evidence.SupportNote {
		t.Fatalf("EAS emergency exception audit payload = %#v", exceptionAudit)
	}
}

func TestAdminCompatibilitySuppressesLowBucketsAndPII(t *testing.T) {
	store := NewMemoryAdminStore()
	store.CompatibilityBuckets = []CompatibilityAggregateBucket{
		{
			BucketStart:                 fixedAdminNow().Add(-24 * time.Hour),
			App:                         MobileAppCustomer,
			Platform:                    MobilePlatformAndroid,
			RoutePattern:                "/v1/admin/api-versioning/routes",
			Method:                      "GET",
			Decision:                    string(DecisionForceUpgrade),
			VersionBucket:               "native:1.0.x runtime:1.0.x client:1.0.x",
			RequestCount:                20,
			UnsupportedRequestCount:     10,
			DistinctInstallCountRounded: 40,
			PrivacyThresholdMet:         false,
			SourceWindowStart:           fixedAdminNow().Add(-24 * time.Hour),
			SourceWindowEnd:             fixedAdminNow(),
		},
		{
			BucketStart:                 fixedAdminNow().Add(-24 * time.Hour),
			App:                         MobileAppCustomer,
			Platform:                    MobilePlatformAndroid,
			RoutePattern:                "/v1/admin/api-versioning/routes",
			Method:                      "GET",
			Decision:                    string(DecisionAllow),
			VersionBucket:               "native:1.1.x runtime:1.0.x client:1.0.x",
			RequestCount:                100,
			UnsupportedRequestCount:     0,
			DistinctInstallCountRounded: 100,
			PrivacyThresholdMet:         true,
			SourceWindowStart:           fixedAdminNow().Add(-24 * time.Hour),
			SourceWindowEnd:             fixedAdminNow(),
		},
	}
	service := NewAdminService(store, fixedAdminNow)
	result, err := service.GetCompatibility(context.Background(), AdminRequestContext{
		ActorID:      "00000000-0000-4000-8000-000000050001",
		ActorType:    ActorTypeHuman,
		RequestID:    "00000000-0000-4000-8000-000000050998",
		Capabilities: []string{CapabilityAPIVersioningRead},
	}, CompatibilityAdminFilter{})
	if err != nil {
		t.Fatalf("GetCompatibility: %v", err)
	}
	if len(result.Buckets) != 2 {
		t.Fatalf("bucket count = %d", len(result.Buckets))
	}
	if !result.Buckets[0].Suppressed || result.Buckets[0].DistinctInstallCountRounded != 0 || result.Buckets[0].RequestCount != 0 {
		t.Fatalf("low bucket not suppressed: %#v", result.Buckets[0])
	}
	body := result.String()
	for _, forbidden := range []string{"install_id", "device_id", "phone", "email", "tenant", "order", "token"} {
		if strings.Contains(strings.ToLower(body), forbidden) {
			t.Fatalf("compatibility aggregate leaked forbidden term %q: %s", forbidden, body)
		}
	}
}

func TestAdminMutationsPersistAuditAndIdempotency(t *testing.T) {
	if os.Getenv("ZAPNA_TEST_DATABASE_URL") == "" {
		t.Skip("ZAPNA_TEST_DATABASE_URL is required for admin mutation integration tests")
	}
	ctx, _, pool := registryStoreForTest(t)
	service := NewAdminService(NewPostgresAdminStore(pool), fixedAdminNow)
	suffix := time.Now().UnixNano() % 100000000000
	requestID := "00000000-0000-4000-8000-000000050998"
	actorID := "00000000-0000-4000-8000-000000050001"
	pathPrefix := "/v1/admin" + strings.ReplaceAll(uuidForTest("00000000-0000-0000-0000-000013", suffix, 1)[30:], "-", "")
	idempotencyKey := "namespace-int-001-" + uuidForTest("00000000-0000-0000-0000-000014", suffix, 2)[30:]
	created, err := service.CreateNamespace(ctx, AdminRequestContext{
		ActorID:        actorID,
		ActorType:      ActorTypeHuman,
		RequestID:      requestID,
		IdempotencyKey: idempotencyKey,
		Capabilities:   []string{CapabilityAPIVersioningNamespaceWrite},
		FreshStepUp:    true,
	}, CreateNamespaceAdminRequest{
		ExpectedVersion:       0,
		Reason:                "integration proof for Slice 06",
		NamespaceID:           uuidForTest("00000000-0000-0000-0000-000015", suffix, 3),
		PathPrefix:            pathPrefix,
		OwnerSpecID:           "V2-050",
		OwnerTeam:             "API Platform",
		Surface:               "admin",
		AllowedCallers:        []string{"platform_operator_with_capability"},
		AllowedTemplateValues: map[string][]string{},
	})
	if err != nil {
		t.Fatalf("CreateNamespace integration: %v", err)
	}

	assertRowCount(t, ctx, pool, "namespace", `
		SELECT count(*) FROM api_namespace_registry WHERE namespace_id = $1
	`, created.NamespaceID)
	assertRowCount(t, ctx, pool, "audit", `
		SELECT count(*) FROM api_audit_log
		WHERE tenant_id = $1 AND action = 'api_version.namespace_created' AND target_id = $2
	`, coredb.PlatformTenantID, created.NamespaceID)
	assertRowCount(t, ctx, pool, "idempotency", `
		SELECT count(*) FROM idempotency_record
		WHERE tenant_id = $1 AND scope = 'api.versioning.namespace.write' AND key = $2 AND state = 'completed'
	`, coredb.PlatformTenantID, idempotencyKey)
}

func validRouteWriteActor(key string) AdminRequestContext {
	return AdminRequestContext{
		ActorID:        "00000000-0000-4000-8000-000000050001",
		ActorType:      ActorTypeHuman,
		RequestID:      "00000000-0000-4000-8000-000000050998",
		IdempotencyKey: key,
		Capabilities:   []string{CapabilityAPIVersioningRouteWrite},
		FreshStepUp:    true,
	}
}

func validMobilePolicyActor(key string) AdminRequestContext {
	return AdminRequestContext{
		ActorID:        "00000000-0000-4000-8000-000000050001",
		ActorType:      ActorTypeHuman,
		RequestID:      "00000000-0000-4000-8000-000000050998",
		IdempotencyKey: key,
		Capabilities:   []string{CapabilityAPIVersioningMobilePolicyWrite},
		FreshStepUp:    true,
	}
}

func validEmergencySunsetActor(key string) AdminRequestContext {
	return AdminRequestContext{
		ActorID:                  "00000000-0000-4000-8000-000000050001",
		ActorType:                ActorTypeHuman,
		RequestID:                "00000000-0000-4000-8000-000000050998",
		IdempotencyKey:           key,
		Capabilities:             []string{CapabilityAPIVersioningEmergencySunset},
		FreshStepUp:              true,
		APIPlatformOwnerApproval: true,
		SecuritySREApproval:      true,
		ApproverActorIDs:         []string{"00000000-0000-4000-8000-000000050101", "00000000-0000-4000-8000-000000050102"},
	}
}

func fixedAdminNow() time.Time {
	return time.Date(2026, 6, 15, 7, 5, 0, 0, time.UTC)
}

func assertRowCount(t *testing.T, ctx context.Context, pool *pgxpool.Pool, label string, query string, args ...any) {
	t.Helper()
	var count int
	err := coredb.WithPlatformGlobal(ctx, pool, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "api_version.test_assertion",
		RequestID: "00000000-0000-4000-8000-000000050997",
		ActorID:   "00000000-0000-4000-8000-000000050001",
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, query, args...).Scan(&count)
	})
	if err != nil {
		t.Fatalf("query %s rows: %v", label, err)
	}
	if count != 1 {
		t.Fatalf("%s row count = %d, want 1", label, count)
	}
}

func assertAuditEventPresent(t *testing.T, payloads []APIVersionAuditPayload, eventName string) APIVersionAuditPayload {
	t.Helper()
	for _, payload := range payloads {
		if payload.EventName == eventName {
			return payload
		}
	}
	t.Fatalf("audit event %s not found in %#v", eventName, payloads)
	return APIVersionAuditPayload{}
}

type failIfBegun struct {
	began bool
}

func (f *failIfBegun) Begin(context.Context) (coredb.Tx, error) {
	f.began = true
	return nil, errors.New("unexpected transaction begin")
}
