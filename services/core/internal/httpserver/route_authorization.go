package httpserver

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/catalog"
	coredb "github.com/zapna/core/internal/db"
)

func runtimeRouteRequiresAuthorization(record api.RouteRecord) bool {
	return runtimeRouteRequiresTenant(record) || runtimeRouteRequiresObjectAuthorization(record)
}

func withRouteAuthorization(record api.RouteRecord, options Options, next http.HandlerFunc) http.HandlerFunc {
	if !runtimeRouteRequiresAuthorization(record) {
		return next
	}
	handler := next
	if runtimeRouteRequiresObjectAuthorization(record) {
		handler = withRouteObjectAuthorization(record, options, handler)
	}
	return withRouteTenantAuthorization(record, options, handler)
}

func withRouteTenantAuthorization(record api.RouteRecord, options Options, next http.HandlerFunc) http.HandlerFunc {
	if !runtimeRouteRequiresAuthorization(record) {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		r = ensureStorefrontRouteTelemetryState(r)
		security, err := resolveAndRecordRouteSecurityContext(r, record, options)
		if err != nil {
			code := routeAuthorizationProblemCode(err)
			if auditErr := writeAuthorizationDeniedAudit(r, requestIDFromResponse(w), record, security, "authorization.route.denied", code, map[string]any{"authz_outcome": "deny"}, options); auditErr != nil {
				writeProblem(w, r, api.NewProblem("audit.write_unavailable", requestIDFromResponse(w), nil, nil), nil)
				return
			}
			writeProblem(w, r, api.NewProblem(routeAuthorizationProblemCode(err), requestIDFromResponse(w), nil, nil), nil)
			return
		}
		if err := authz.RequireCapability(security.Actor, record.Capability); err != nil && !exactUploadSupportCapabilityDeferred(record, security) {
			code := routeAuthorizationProblemCode(err)
			if auditErr := writeAuthorizationDeniedAudit(r, requestIDFromResponse(w), record, security, "authorization.route.denied", code, map[string]any{"authz_outcome": "deny"}, options); auditErr != nil {
				writeProblem(w, r, api.NewProblem("audit.write_unavailable", requestIDFromResponse(w), nil, nil), nil)
				return
			}
			writeProblem(w, r, api.NewProblem(routeAuthorizationProblemCode(err), requestIDFromResponse(w), nil, nil), nil)
			return
		}
		if required := routeActionCapability(r, record); required != "" && !security.Actor.HasCapability(required) {
			code := "auth.capability_denied"
			if auditErr := writeAuthorizationDeniedAudit(r, requestIDFromResponse(w), record, security, "authorization.route.denied", code, map[string]any{"authz_outcome": "deny", "required_capability": required}, options); auditErr != nil {
				writeProblem(w, r, api.NewProblem("audit.write_unavailable", requestIDFromResponse(w), nil, nil), nil)
				return
			}
			writeProblem(w, r, api.NewProblem(code, requestIDFromResponse(w), nil, nil), nil)
			return
		}
		next(w, r)
	}
}

func exactUploadSupportCapabilityDeferred(record api.RouteRecord, security RouteSecurityContext) bool {
	return record.ObjectPredicate == authz.PredicateTenantUploadScopeOrExactSupportCase &&
		security.Actor.Type == "platform_member" &&
		security.Object.ExactUploadSupportGrant != nil
}

func routeActionCapability(r *http.Request, record api.RouteRecord) string {
	if record.OperationID != "updateCatalogListingVisibility" || record.Path != "/v1/operator/catalog/listings/{listing_id}/visibility" {
		return ""
	}
	action := catalog.VisibilityAction(strings.TrimSpace(requestJSONFields(r, "action")["action"]))
	return catalog.VisibilityActionCapability(action)
}

func withRouteObjectAuthorization(record api.RouteRecord, options Options, next http.HandlerFunc) http.HandlerFunc {
	if !runtimeRouteRequiresObjectAuthorization(record) {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		security, ok := storefrontRouteSecurityContext(r)
		if !ok {
			var err error
			security, err = resolveAndRecordRouteSecurityContext(r, record, options)
			if err != nil {
				writeProblem(w, r, api.NewProblem(routeAuthorizationProblemCode(err), requestIDFromResponse(w), nil, nil), nil)
				return
			}
		}
		predicate := routeObjectPredicate(record.ObjectPredicate)
		decision := authz.EvaluateObjectPredicate(security.Actor, security.Object, record.Capability, predicate)
		if !decision.Allowed {
			if decision.AuditEvent == "authorization.object_hidden.denied" {
				if err := writeHiddenObjectDeniedAudit(r, requestIDFromResponse(w), record, security, decision.SafeDiff, options); err != nil {
					writeProblem(w, r, api.NewProblem("audit.write_unavailable", requestIDFromResponse(w), nil, nil), nil)
					return
				}
				writeProblem(w, r, api.NewProblem("object.not_found", requestIDFromResponse(w), nil, nil), nil)
				return
			}
			if err := writeAuthorizationDeniedAudit(r, requestIDFromResponse(w), record, security, valueOrUnknown(decision.AuditEvent, "authorization.object.denied"), decision.Code, decision.SafeDiff, options); err != nil {
				writeProblem(w, r, api.NewProblem("audit.write_unavailable", requestIDFromResponse(w), nil, nil), nil)
				return
			}
			writeProblem(w, r, api.NewProblem(routeAuthorizationProblemCode(errors.New(decision.Code)), requestIDFromResponse(w), nil, decision.SafeDiff), nil)
			return
		}
		next(w, r)
	}
}

func resolveAndRecordRouteSecurityContext(r *http.Request, record api.RouteRecord, options Options) (RouteSecurityContext, error) {
	security, err := resolveRouteSecurityContext(r, record, options)
	if err != nil {
		return security, err
	}
	security.TenantInput.Source = record.TenantSource
	headerTenantID := strings.TrimSpace(r.Header.Get("X-Zapna-Tenant-ID"))
	if record.TenantSource == api.TenantSourceWorkerSource {
		headerTenantID = ""
	}
	security.TenantInput.HeaderTenantID = headerTenantID
	security.TenantInput.HeaderAllowed = true
	if security.TenantInput.AuthenticatedTenantID == "" {
		security.TenantInput.AuthenticatedTenantID = security.Actor.TenantID
	}
	if security.TenantInput.ObjectTenantID == "" {
		security.TenantInput.ObjectTenantID = security.Object.TenantID
	}
	if security.TenantInput.PlatformCaseTenantID == "" {
		security.TenantInput.PlatformCaseTenantID = security.Object.TenantID
	}
	if security.TenantInput.WorkerSourceTenantID == "" {
		security.TenantInput.WorkerSourceTenantID = firstRouteAuditValue(security.Actor.TenantID, security.Object.TenantID)
	}
	resolvedTenant, err := authz.ResolveTenant(security.TenantInput)
	if err != nil {
		return security, err
	}
	if security.Object.TenantID == "" {
		security.Object.TenantID = resolvedTenant.TenantID
	}
	if resolvedTenant.TenantID != "" {
		if security.TenantInput.AuthenticatedTenantID == "" {
			security.TenantInput.AuthenticatedTenantID = resolvedTenant.TenantID
		}
		if security.Actor.TenantID == "" {
			security.Actor.TenantID = resolvedTenant.TenantID
		}
	}
	recordStorefrontRouteSecurityContext(r, security, resolvedTenant.TenantID)
	return security, nil
}

func resolveRouteSecurityContext(r *http.Request, record api.RouteRecord, options Options) (RouteSecurityContext, error) {
	if options.RouteSecurityResolver != nil {
		return options.RouteSecurityResolver(r, record)
	}
	if options.Environment == api.EnvironmentProduction {
		return RouteSecurityContext{}, errors.New("route.security_resolver_missing")
	}
	return defaultLocalRouteSecurityContext(r, record), nil
}

func defaultLocalRouteSecurityContext(r *http.Request, record api.RouteRecord) RouteSecurityContext {
	authMaterial := strings.TrimSpace(r.Header.Get("Authorization"))
	if authMaterial == "" {
		authMaterial = strings.TrimSpace(r.Header.Get("Cookie")) + "\x00" + strings.TrimSpace(r.Header.Get("X-Kratos-Session"))
	}
	tenantID := strings.TrimSpace(r.Header.Get("X-Zapna-Tenant-ID"))
	if tenantID == "" {
		tenantID = "00000000-0000-4000-8000-000000000004"
	}
	actorID := "local-route-actor"
	if strings.Trim(authMaterial, "\x00") != "" {
		actorID = audit.HashValue("route_security_actor", authMaterial)
	}
	if strings.HasPrefix(record.Path, "/v1/uploads/") || strings.HasPrefix(record.Path, "/v1/imports/") {
		actorID = "00000000-0000-4000-8000-000000000059"
	}
	actor := authz.Actor{
		ID:                   actorID,
		Type:                 valueOrUnknown(record.AuthAudience, "actor"),
		TenantID:             tenantID,
		Capabilities:         routeSecurityCapabilities(record),
		MembershipTenantIDs:  []string{tenantID},
		SupportCaseTenantIDs: []string{tenantID},
		PlatformAdmin:        strings.HasPrefix(record.Path, "/v1/admin/"),
	}
	object := authz.Object{
		ID:           routeSecurityObjectID(r, record),
		Type:         routeSecurityObjectType(record),
		TenantID:     tenantID,
		OwnerActorID: actorID,
		Exists:       true,
	}
	if strings.HasPrefix(record.Path, "/v1/uploads/") || strings.HasPrefix(record.Path, "/v1/imports/") {
		object.Type = "upload"
		object.StoreID = valueOrUnknown(strings.TrimSpace(r.Header.Get("X-Zapna-Store-ID")), "00000000-0000-4000-8000-000000000039")
		object.OutletID = valueOrUnknown(strings.TrimSpace(r.Header.Get("X-Zapna-Outlet-ID")), "00000000-0000-4000-8000-000000000049")
	}
	return RouteSecurityContext{
		Actor: actor,
		TenantInput: authz.TenantResolutionInput{
			AuthenticatedTenantID: actor.TenantID,
			ObjectTenantID:        object.TenantID,
			PlatformCaseTenantID:  object.TenantID,
			WorkerSourceTenantID:  actor.TenantID,
		},
		Object: object,
	}
}

func routeSecurityCapabilities(record api.RouteRecord) []string {
	capabilities := make([]string, 0, 1+len(record.Capabilities))
	if strings.TrimSpace(record.Capability) != "" {
		capabilities = append(capabilities, record.Capability)
	}
	for _, capability := range record.Capabilities {
		if strings.TrimSpace(capability) != "" {
			capabilities = append(capabilities, capability)
		}
	}
	return capabilities
}

func routeSecurityObjectID(r *http.Request, record api.RouteRecord) string {
	if record.OperationID == "checkSourceTruthGuardrail" && record.Path == "/v1/internal/source-truth/guardrails/check" {
		if value := strings.TrimSpace(requestJSONFields(r, "outlet_id")["outlet_id"]); value != "" {
			return value
		}
	}
	if record.OperationID == "getSourceTruthDiagnostics" && record.Path == "/v1/support/source-truth/diagnostics/{store_id}/{outlet_id}" {
		if value := strings.TrimSpace(r.URL.Query().Get("case_id")); value != "" {
			return value
		}
		if value := strings.TrimSpace(r.Header.Get("X-Zapna-Support-Case-ID")); value != "" {
			return value
		}
	}
	for _, name := range []string{"upload_id", "case_id", "challenge_id", "session_id", "target_id"} {
		if value := strings.TrimSpace(chi.URLParam(r, name)); value != "" {
			return value
		}
	}
	fields := requestJSONFields(r, "case_id", "challenge_id", "session_id", "target_id", "action_key")
	for _, name := range []string{"case_id", "challenge_id", "session_id", "target_id", "action_key"} {
		if value := strings.TrimSpace(fields[name]); value != "" {
			return value
		}
	}
	return record.OperationID
}

func routeSecurityObjectType(record api.RouteRecord) string {
	predicate := strings.TrimSpace(record.ObjectPredicate)
	switch predicate {
	case "step_up_target":
		return "step_up_target"
	case "step_up_challenge":
		return "step_up_challenge"
	case "case_actor_target", "platform_case":
		return "support_case"
	case "support_case_access":
		return "support_case"
	case "zapna_local_session_or_case_actor_target":
		return "auth_session"
	case authz.PredicateTenantUploadScopeOrExactSupportCase, authz.PredicateUploadOwnerUploaderPending:
		return "upload"
	default:
		return valueOrUnknown(predicate, "api_object")
	}
}

func routeObjectPredicate(predicate string) string {
	switch strings.TrimSpace(predicate) {
	case "step_up_target", "step_up_challenge":
		return authz.PredicateCustomerOwnership
	case "case_actor_target", "zapna_local_session_or_case_actor_target":
		return authz.PredicateSupportCaseAccess
	case "support_case_access":
		return authz.PredicateSupportCaseAccess
	case "platform_case":
		return authz.PredicatePlatformAdminCase
	default:
		return predicate
	}
}

func routeAuthorizationProblemCode(err error) string {
	switch {
	case errors.Is(err, authz.ErrTenantRequired):
		return "tenant.required"
	case errors.Is(err, authz.ErrTenantContextAmbiguous):
		return "tenant.context_ambiguous"
	case errors.Is(err, authz.ErrTokenExpired):
		return "auth.identity_session_invalid"
	case errors.Is(err, authz.ErrCapabilityMissing):
		return "auth.capability_denied"
	}
	code := strings.TrimSpace(err.Error())
	switch code {
	case "", "route.security_resolver_missing":
		return "system.internal"
	case "permission.denied":
		return "auth.capability_denied"
	default:
		return code
	}
}

func writeHiddenObjectDeniedAudit(r *http.Request, requestID string, record api.RouteRecord, security RouteSecurityContext, safeDiff map[string]any, options Options) error {
	safeDiff = cloneSafeDiffWithOperationID(safeDiff, record.OperationID)
	entry := audit.NewHiddenObjectDenied(
		requestID,
		security.Object.TenantID,
		valueOrUnknown(security.Actor.Type, "actor"),
		valueOrUnknown(security.Actor.ID, "unknown"),
		record.Capability,
		valueOrUnknown(security.Object.Type, "api_object"),
		valueOrUnknown(security.Object.ID, record.OperationID),
		safeDiff,
	)
	entry.OperationID = record.OperationID
	entry.HighRiskAbortable = options.Environment == api.EnvironmentProduction && runtimeRouteRequiresAudit(record)
	entry.CreatedAt = time.Now().UTC()
	return audit.RequiredWrite(r.Context(), options.IdempotencyAuditWriter, entry)
}

func writeAuthorizationDeniedAudit(r *http.Request, requestID string, record api.RouteRecord, security RouteSecurityContext, action string, reason string, safeDiff map[string]any, options Options) error {
	safeDiff = cloneSafeDiffWithOperationID(safeDiff, record.OperationID)
	if _, ok := safeDiff["authz_outcome"]; !ok {
		safeDiff["authz_outcome"] = "deny"
	}
	tenantID := firstRouteAuditValue(security.Object.TenantID, security.Actor.TenantID, security.TenantInput.AuthenticatedTenantID, security.TenantInput.ObjectTenantID, security.TenantInput.PlatformCaseTenantID)
	if tenantID == "" {
		tenantID = coredb.PlatformTenantID
		safeDiff["tenant_resolution"] = "missing"
		safeDiff["tenant_source"] = valueOrUnknown(string(record.TenantSource), "none")
	}
	targetType := valueOrUnknown(security.Object.Type, routeSecurityObjectType(record))
	targetID := valueOrUnknown(security.Object.ID, record.OperationID)
	entry := audit.Entry{
		TenantID:          tenantID,
		RequestID:         requestID,
		ActorType:         valueOrUnknown(security.Actor.Type, "actor"),
		ActorID:           valueOrUnknown(security.Actor.ID, "unknown"),
		Capability:        record.Capability,
		Action:            action,
		TargetType:        targetType,
		TargetID:          targetID,
		Decision:          "deny",
		Reason:            valueOrUnknown(reason, "permission.denied"),
		SafeDiff:          safeDiff,
		RetentionClass:    audit.RetentionClassSecurity,
		CreatedAt:         time.Now().UTC(),
		OperationID:       record.OperationID,
		HighRiskAbortable: options.Environment == api.EnvironmentProduction && runtimeRouteRequiresAudit(record),
	}
	return audit.RequiredWrite(r.Context(), options.IdempotencyAuditWriter, entry)
}

func firstRouteAuditValue(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func cloneSafeDiffWithOperationID(safeDiff map[string]any, operationID string) map[string]any {
	result := make(map[string]any, len(safeDiff)+1)
	for key, value := range safeDiff {
		result[key] = value
	}
	result["route_operation_id"] = operationID
	return result
}
