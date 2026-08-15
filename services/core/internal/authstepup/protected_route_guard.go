package authstepup

import (
	"context"
	"strings"
	"time"

	"github.com/zapna/core/internal/audit"
)

const StepUpTokenHeader = "X-Step-Up-Token" // #nosec G101 -- HTTP header name, not token material.

type ProtectedRouteGuard struct {
	Registry            StepUpChallengeRegistry
	TargetLoader        *TargetLoader
	PepperProvider      PepperProvider
	TokenConsumer       StepUpTokenConsumer
	PilotPolicy         *ProtectedRoutePilotPolicy
	SecurityEventWriter audit.SecurityEventWriter
	Metrics             StepUpTokenConsumeMetrics
	Now                 func() time.Time
	NewEventID          func() string
}

// ProtectedRoutePilotPolicy is an explicit, deployment-owned relaxation for
// the single-operator Phase 1 pilot. It never changes the registry, target,
// capability, tenant, version, or audit authority of a protected mutation.
// Production defaults leave this nil and retain strong-proof enforcement.
type ProtectedRoutePilotPolicy struct {
	RecentSessionMaxAge  time.Duration
	RecentSessionActions map[string]struct{}
	OwnerApprovalActions map[string]struct{}
}

type StepUpTokenConsumeMetrics interface {
	ObserveStepUpTokenConsume(time.Duration)
}

type ProtectedRouteGuardRequest struct {
	AuthContext     AuthContext
	RouteMethod     string
	RoutePattern    string
	ActionKey       string
	Capability      string
	TargetActorID   string
	TargetType      string
	TargetID        string
	CaseID          string
	ExpectedVersion *uint64
	ActorTenantIDs  []string
	StepUpToken     string
	RequestID       string
}

func (g *ProtectedRouteGuard) GuardProtectedRoute(
	ctx context.Context,
	request ProtectedRouteGuardRequest,
) (AuthorizationDecision, error) {
	_, decision, err := g.executeProtectedRoute(ctx, request, false)
	return decision, err
}

func (g *ProtectedRouteGuard) AuthorizeProtectedResourceRoute(
	ctx context.Context,
	request ProtectedRouteGuardRequest,
) (ProtectedResourceRouteAuthorization, AuthorizationDecision, error) {
	return g.executeProtectedRoute(ctx, request, true)
}

func (g *ProtectedRouteGuard) executeProtectedRoute(
	ctx context.Context,
	request ProtectedRouteGuardRequest,
	sealResourceAuthorization bool,
) (authorization ProtectedResourceRouteAuthorization, final AuthorizationDecision, err error) {
	startedAt := time.Now()
	consumeAttempted := false
	recordDenial := func(
		claims *StepUpTokenClaims,
		decision AuthorizationDecision,
	) (ProtectedResourceRouteAuthorization, AuthorizationDecision, error) {
		denial, denialErr := g.recordProtectedRouteDenial(ctx, request, claims, decision)
		return ProtectedResourceRouteAuthorization{}, denial, denialErr
	}
	defer func() {
		if g != nil && g.Metrics != nil {
			g.Metrics.ObserveStepUpTokenConsume(time.Since(startedAt))
		}
		if !consumeAttempted {
			reason := stepUpProofTelemetryReason(final)
			recordAuthMetric("auth_step_up_token_consume_total", map[string]string{
				"action_key": firstNonEmpty(strings.TrimSpace(request.ActionKey), "unknown"),
				"outcome":    "denied",
			})
			recordAuthMetric("auth_step_up_denied_total", map[string]string{
				"action_key":  firstNonEmpty(strings.TrimSpace(request.ActionKey), "unknown"),
				"reason_code": authTelemetryReasonCode(reason),
			})
			recordAuthTraceSpanFromContext(ctx, "auth.step_up.token.consume", request.RequestID, map[string]string{
				"action_key":  firstNonEmpty(strings.TrimSpace(request.ActionKey), "unknown"),
				"outcome":     "denied",
				"reason_code": authTelemetryReasonCode(reason),
			})
		}
	}()

	token := strings.TrimSpace(request.StepUpToken)
	if !g.available() {
		return recordDenial(nil, stepUpProofDenied(CodeStepUpUnavailable, "guard_unavailable"))
	}
	if strings.TrimSpace(request.AuthContext.ActorID) == "" ||
		strings.TrimSpace(request.AuthContext.SessionID) == "" ||
		strings.TrimSpace(request.AuthContext.DeviceBindingID) == "" ||
		strings.TrimSpace(request.RequestID) == "" {
		return recordDenial(nil, stepUpProofDenied(CodeStepUpProofInvalid, "request_context_missing"))
	}

	action, decision, err := g.Registry.LookupStepUpAction(ctx, strings.TrimSpace(request.ActionKey))
	if err != nil {
		if decision.Code == "" {
			decision = registryUnavailableDecision("lookup_failed")
		}
		return recordDenial(nil, decision)
	}
	if !decision.Allowed {
		return recordDenial(nil, decision)
	}
	if action.ActionKey != strings.TrimSpace(request.ActionKey) || action.Capability != strings.TrimSpace(request.Capability) {
		return recordDenial(nil, stepUpProofDenied(CodeStepUpProofInvalid, "action_context_mismatch"))
	}
	if !challengeActorTypeAllowed(action.AllowedActorTypes, request.AuthContext.ActorType) {
		return recordDenial(nil, denyAuthorization(CodeCapabilityDenied, DenialReasonCapabilityMissing, string(EventAuthStepUpDenied), map[string]any{
			"action_key": action.ActionKey,
			"actor_type": request.AuthContext.ActorType,
		}))
	}
	routeKey := protectedRoutePatternKey(request.RouteMethod, request.RoutePattern)
	if decision := action.EvaluateProductionMutation(routeKey); !decision.Allowed {
		return recordDenial(nil, decision)
	}
	if !g.ownerApprovalAllowed(action.ActionKey) {
		if decision := EvaluateActionTwoPersonPolicy(action, false, false); !decision.Allowed {
			return recordDenial(nil, decision)
		}
	}
	if action.TargetBinding != TargetBindingCase && !request.AuthContext.Capabilities.HasExactCapability(action.Capability) {
		return recordDenial(nil, denyAuthorization(CodeCapabilityDenied, DenialReasonCapabilityMissing, string(EventAuthStepUpDenied), map[string]any{
			"action_key":  action.ActionKey,
			"capability":  action.Capability,
			"route_guard": "current_capability_missing",
		}))
	}
	if token == "" && g.recentSessionAllowed(action.ActionKey, request.AuthContext.AuthenticatedAt) {
		target, targetDecision, loadErr := g.loadTarget(ctx, request, action)
		if loadErr != nil {
			if targetDecision.Code == "" {
				targetDecision = denyAuthorization(CodeStepUpUnavailable, DenialReasonAdapterUnavailable, string(EventAuthStepUpDenied), map[string]any{
					"target_source": "unavailable",
				})
			}
			return recordDenial(nil, targetDecision)
		}
		if !targetDecision.Allowed {
			return recordDenial(nil, targetDecision)
		}
		targetHash, hashErr := ComputeTargetHash(ctx, g.PepperProvider, target)
		if hashErr != nil {
			return recordDenial(nil, TargetHashUnavailableDecision(hashErr))
		}
		recentDecision := allowAuthorization(AuditEventProtectedActionAllowed, map[string]any{
			"action_key":         action.ActionKey,
			"authorization_mode": "recent_session",
		})
		consumeAttempted = true
		if sealResourceAuthorization {
			authorization, sealErr := newProtectedResourceRouteAuthorization(
				action,
				request,
				target,
				targetHash.Value,
			)
			if sealErr != nil {
				return recordDenial(nil, stepUpProofDenied(CodeStepUpUnavailable, "protected_resource_authorization_unavailable"))
			}
			return authorization, recentDecision, nil
		}
		return ProtectedResourceRouteAuthorization{}, recentDecision, nil
	}
	if token == "" {
		return recordDenial(nil, stepUpProofDenied(CodeStepUpRequired, "proof_missing"))
	}

	diagnostic, err := DecodeStepUpTokenDiagnostics(token)
	if err != nil {
		return recordDenial(nil, stepUpProofDenied(CodeStepUpProofInvalid, "token_decode_failed"))
	}

	target, targetDecision, err := g.loadTarget(ctx, request, action)
	if err != nil {
		if targetDecision.Code == "" {
			targetDecision = denyAuthorization(CodeStepUpUnavailable, DenialReasonAdapterUnavailable, string(EventAuthStepUpDenied), map[string]any{
				"target_source": "unavailable",
			})
		}
		return recordDenial(nil, targetDecision)
	}
	if !targetDecision.Allowed {
		return recordDenial(nil, targetDecision)
	}
	targetHashDecision, err := verifyStoredTargetHash(ctx, g.PepperProvider, target, diagnostic.Claims.TargetHash)
	if err != nil || !targetHashDecision.Allowed {
		return recordDenial(nil, targetHashDecision)
	}
	consumeAttempted = true
	consumeDecision, err := g.TokenConsumer.ConsumeStepUpToken(ctx, StepUpTokenConsumeRequest{Proof: StepUpProofRequest{
		ActorID:         request.AuthContext.ActorID,
		ActorType:       request.AuthContext.ActorType,
		ActionKey:       action.ActionKey,
		Capability:      action.Capability,
		RouteMethod:     strings.ToUpper(strings.TrimSpace(request.RouteMethod)),
		RoutePattern:    strings.TrimSpace(request.RoutePattern),
		TargetActorID:   strings.TrimSpace(request.TargetActorID),
		TargetType:      target.TargetType,
		TargetID:        target.TargetID,
		TargetHash:      diagnostic.Claims.TargetHash,
		TenantID:        request.AuthContext.TenantID,
		CaseID:          strings.TrimSpace(request.CaseID),
		SessionID:       request.AuthContext.SessionID,
		DeviceBindingID: request.AuthContext.DeviceBindingID,
		StepUpToken:     token,
		RequestID:       request.RequestID,
	}})
	if err != nil {
		return ProtectedResourceRouteAuthorization{}, consumeDecision, err
	}
	if !consumeDecision.Allowed {
		return recordDenial(nil, consumeDecision)
	}
	postConsumeAction, postConsumeDecision, err := g.Registry.LookupStepUpAction(ctx, action.ActionKey)
	if err != nil {
		if postConsumeDecision.Code == "" {
			postConsumeDecision = registryUnavailableDecision("post_consume_lookup_failed")
		}
		return recordDenial(nil, postConsumeDecision)
	}
	if !postConsumeDecision.Allowed {
		return recordDenial(nil, postConsumeDecision)
	}
	if postConsumeAction.ActionKey != action.ActionKey || postConsumeAction.Capability != action.Capability {
		return recordDenial(nil, stepUpProofDenied(CodeStepUpProofInvalid, "post_consume_action_context_mismatch"))
	}
	if routeDecision := postConsumeAction.EvaluateProductionMutation(routeKey); !routeDecision.Allowed {
		if routeDecision.Code == CodeStepUpActionNotRegistered {
			recordAuthMetric("auth_step_up_unregistered_route_consume_success_total", map[string]string{
				"action_key": postConsumeAction.ActionKey,
			})
		}
		return recordDenial(nil, routeDecision)
	}
	if sealResourceAuthorization {
		authorization, err := newProtectedResourceRouteAuthorization(
			postConsumeAction,
			request,
			target,
			diagnostic.Claims.TargetHash,
		)
		if err != nil {
			return recordDenial(nil, stepUpProofDenied(CodeStepUpUnavailable, "protected_resource_authorization_unavailable"))
		}
		return authorization, consumeDecision, nil
	}
	return ProtectedResourceRouteAuthorization{}, consumeDecision, nil
}

func (g *ProtectedRouteGuard) loadTarget(ctx context.Context, request ProtectedRouteGuardRequest, action StepUpAction) (Target, AuthorizationDecision, error) {
	routeTargetType := strings.TrimSpace(request.TargetType)
	routeTargetID := strings.TrimSpace(request.TargetID)
	if routeTargetType == "" && strings.TrimSpace(request.TargetActorID) != "" {
		routeTargetType = "actor"
		routeTargetID = strings.TrimSpace(request.TargetActorID)
	}
	if action.TargetBinding == TargetBindingActor && routeTargetID == "" {
		routeTargetType = "actor"
		routeTargetID = request.AuthContext.ActorID
	}
	if action.TargetBinding == TargetBindingCase && routeTargetID == "" && strings.TrimSpace(request.CaseID) != "" {
		routeTargetType = "platform_case"
		routeTargetID = strings.TrimSpace(request.CaseID)
	}
	targetCtx := ContextWithTargetLookup(ctx, TargetLookupContext{
		RequestID:          request.RequestID,
		ActorID:            request.AuthContext.ActorID,
		ActorType:          request.AuthContext.ActorType,
		TenantID:           request.AuthContext.TenantID,
		CandidateTenantIDs: guardActorTenantIDs(request),
	})
	target, decision, err := g.TargetLoader.Load(targetCtx, TargetLoadRequest{
		ActionKey:       action.ActionKey,
		ActorID:         request.AuthContext.ActorID,
		TenantID:        request.AuthContext.TenantID,
		Binding:         action.TargetBinding,
		RouteTargetType: routeTargetType,
		RouteTargetID:   routeTargetID,
		CaseID:          strings.TrimSpace(request.CaseID),
		Capability:      action.Capability,
		ActorTenantIDs:  guardActorTenantIDs(request),
		Now:             g.now(),
	})
	if err != nil || !decision.Allowed {
		return target, decision, err
	}
	target, expectedVersionDecision := bindExpectedVersion(action, target, request.ExpectedVersion)
	if !expectedVersionDecision.Allowed {
		return Target{}, expectedVersionDecision, nil
	}
	return target, decision, nil
}

func (g *ProtectedRouteGuard) recordProtectedRouteDenial(ctx context.Context, request ProtectedRouteGuardRequest, claims *StepUpTokenClaims, decision AuthorizationDecision) (AuthorizationDecision, error) {
	if decision.Allowed {
		return decision, nil
	}
	if g == nil || g.SecurityEventWriter == nil {
		recordAuthAuditWriteFailureFromContext(ctx, string(EventAuthStepUpDenied))
		return stepUpProofDenied(CodeAuditUnavailable, "denial_audit_unavailable"), audit.ErrAuditWriteFailed
	}
	reasonCode := stepUpChallengeDenialReasonCode(decision.Code)
	if decision.Code == CodeStepUpProofInvalid {
		reasonCode = stepUpProofInvalidAuditReasonCode(decision.SafeDiff)
	}
	challengeID := "unavailable"
	nonceHashPrefix := "unavailable"
	targetHash := ""
	actionKey := strings.TrimSpace(request.ActionKey)
	if claims != nil {
		challengeID = firstNonEmpty(strings.TrimSpace(claims.ChallengeID), challengeID)
		nonceHashPrefix = firstNonEmpty(nonceHashPrefixFromClaims(*claims), nonceHashPrefix)
		targetHash = strings.TrimSpace(claims.TargetHash)
		actionKey = firstNonEmpty(actionKey, strings.TrimSpace(claims.ActionKey))
	}
	event, err := NewSecurityEvent(EventAuthStepUpDenied, SecurityEventInput{
		EventID:         g.newEventID(),
		TenantID:        request.AuthContext.TenantID,
		ActorID:         request.AuthContext.ActorID,
		SessionID:       request.AuthContext.SessionID,
		DeviceBindingID: request.AuthContext.DeviceBindingID,
		ActionKey:       firstNonEmpty(actionKey, "unavailable"),
		TargetHash:      targetHash,
		CaseID:          strings.TrimSpace(request.CaseID),
		RequestID:       request.RequestID,
		Result:          "denied",
		ReasonCode:      reasonCode,
		RiskLevel:       stepUpChallengeDenialRiskLevel(reasonCode),
		CreatedAt:       g.now(),
		Payload: map[string]any{
			"challenge_id":      challengeID,
			"action_key":        firstNonEmpty(actionKey, "unavailable"),
			"reason_code":       reasonCode,
			"nonce_hash_prefix": nonceHashPrefix,
			"proof_method":      "unavailable",
			"route_pattern":     protectedRoutePatternKey(request.RouteMethod, request.RoutePattern),
			"outcome":           "denied",
		},
	})
	if err != nil {
		return stepUpProofDenied(CodeAuditUnavailable, "denial_audit_unavailable"), err
	}
	if err := audit.RequiredSecurityEventWrite(ctx, g.SecurityEventWriter, event); err != nil {
		recordAuthAuditWriteFailureFromContext(ctx, string(EventAuthStepUpDenied))
		return stepUpProofDenied(CodeAuditUnavailable, "denial_audit_unavailable"), err
	}
	return decision, nil
}

func stepUpProofInvalidAuditReasonCode(diff map[string]any) string {
	reason, _ := diff["step_up_proof"].(string)
	switch reason {
	case "challenge_context_mismatch",
		"token_context_mismatch",
		"token_invalid",
		"stored_target_hash_invalid",
		"stored_target_hash_mismatch":
		return "target_mismatch"
	case "request_context_missing":
		return "session_missing"
	default:
		return "reauth_required"
	}
}

func (g *ProtectedRouteGuard) available() bool {
	return g != nil && g.Registry != nil && g.TargetLoader != nil && g.PepperProvider != nil && g.TokenConsumer != nil
}

func (g *ProtectedRouteGuard) recentSessionAllowed(actionKey string, authenticatedAt time.Time) bool {
	if g == nil || g.PilotPolicy == nil || g.PilotPolicy.RecentSessionMaxAge <= 0 {
		return false
	}
	if _, allowed := g.PilotPolicy.RecentSessionActions[strings.TrimSpace(actionKey)]; !allowed {
		return false
	}
	now := g.now()
	authenticatedAt = authenticatedAt.UTC()
	if authenticatedAt.IsZero() || authenticatedAt.After(now) {
		return false
	}
	return now.Sub(authenticatedAt) <= g.PilotPolicy.RecentSessionMaxAge
}

func (g *ProtectedRouteGuard) ownerApprovalAllowed(actionKey string) bool {
	if g == nil || g.PilotPolicy == nil {
		return false
	}
	_, allowed := g.PilotPolicy.OwnerApprovalActions[strings.TrimSpace(actionKey)]
	return allowed
}

func (g *ProtectedRouteGuard) now() time.Time {
	if g != nil && g.Now != nil {
		return g.Now().UTC()
	}
	return time.Now().UTC()
}

func (g *ProtectedRouteGuard) newEventID() string {
	if g != nil && g.NewEventID != nil {
		return g.NewEventID()
	}
	return uuidV4String(nil)
}

func protectedRoutePatternKey(method string, routePattern string) string {
	routePattern = strings.TrimSpace(routePattern)
	if routePattern == "" {
		return ""
	}
	if strings.Contains(routePattern, " ") && strings.TrimSpace(method) == "" {
		return routePattern
	}
	return strings.ToUpper(strings.TrimSpace(method)) + " " + routePattern
}

func guardActorTenantIDs(request ProtectedRouteGuardRequest) []string {
	if len(request.ActorTenantIDs) > 0 {
		return append([]string(nil), request.ActorTenantIDs...)
	}
	if strings.TrimSpace(request.AuthContext.TenantID) == "" {
		return nil
	}
	return []string{strings.TrimSpace(request.AuthContext.TenantID)}
}

func nonceHashPrefixFromClaims(claims StepUpTokenClaims) string {
	if strings.TrimSpace(claims.NonceHash) == "" {
		return ""
	}
	return nonceHashPrefix(claims.NonceHash)
}
