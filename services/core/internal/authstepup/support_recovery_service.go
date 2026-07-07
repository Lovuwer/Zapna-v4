package authstepup

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const supportRecoveryAdapterContextScope = "auth.support_recovery.risk_unlock.adapter_context.v1"

type SupportRecoveryStore interface {
	RiskUnlock(context.Context, SupportRecoveryRiskUnlockMutation) (SupportRecoveryRiskUnlockResponse, error)
	Rollback(context.Context, SupportRecoveryRollbackMutation) (SupportRecoveryRollbackResponse, error)
}

type SupportRecoveryRateLimiter interface {
	EvaluateSupportRecoveryRiskUnlock(context.Context, SupportRecoveryRateLimitInput) (SupportRecoveryRateLimitDecision, error)
}

type SupportRecoveryRateLimitInput struct {
	CaseID           string
	RequestID        string
	IdempotencyKey   string
	IdempotencyScope string
}

type SupportRecoveryRateLimitDecision struct {
	Allowed           bool
	Code              string
	ReasonCode        string
	RetryAfterSeconds int
}

type SupportRecoveryService struct {
	AdapterContext      ZapnaAuthContextAdapter
	EvidenceResolver    SessionEvidenceResolver
	IdempotencyStore    idempotency.Store
	Authorizer          Authorizer
	RateLimiter         SupportRecoveryRateLimiter
	PepperProvider      PepperProvider
	StepUpProofVerifier StepUpProofVerifier
	Store               SupportRecoveryStore
	Now                 func() time.Time
}

func (s *SupportRecoveryService) RiskUnlock(ctx context.Context, request SupportRecoveryRiskUnlockRequest) (result SupportRecoveryRiskUnlockResponse, err error) {
	started := time.Now()
	defer func() {
		outcome := "executed"
		reason := "none"
		if err != nil {
			outcome = "denied"
			reason = supportRecoveryTelemetryReason(err)
		}
		recordSupportRecoveryMetric(outcome, reason)
		event := authTelemetryEvent(string(EventAuthSupportRecoveryExecuted), request.RequestID, outcome, reason, started)
		event.ActionKey = string(StepUpActionSupportRecoveryRiskUnlock)
		emitAuthOperationalTelemetryFromContext(ctx, event, AuthTelemetryMetric{}, AuthTelemetrySpan{})
	}()
	if err := idempotency.ValidateKey(request.IdempotencyKey); err != nil {
		return SupportRecoveryRiskUnlockResponse{}, SessionProblem(err.Error(), err)
	}
	if err := ValidateSupportRecoveryRiskUnlockRequest(request); err != nil {
		return SupportRecoveryRiskUnlockResponse{}, SessionProblem("request.validation_failed", err)
	}
	session := s.sessionFacade()
	authenticated, adapterResult, err := session.authenticate(ctx, sessionAuthRequest{
		Method:             supportRecoveryHTTPMethod(request),
		Path:               firstNonEmpty(request.Path, "/v1/admin/auth-support-recovery/"+request.CaseID+"/risk-unlock"),
		RawQuery:           request.RawQuery,
		Body:               requestBodyOrMarshal(request.Body, request),
		RequestID:          request.RequestID,
		CorrelationID:      request.CorrelationID,
		ClientOperationID:  request.ClientOperationID,
		IdempotencyKey:     request.IdempotencyKey,
		IdempotencyScope:   supportRecoveryAdapterContextScope,
		RawSessionEvidence: request.RawSessionEvidence,
		DeviceBindingProof: request.DeviceBindingProof,
		Operation:          StepUpActionSupportRecoveryRiskUnlock,
	})
	if err != nil {
		return SupportRecoveryRiskUnlockResponse{}, err
	}
	if !adapterResult.Decision.Allowed {
		return SupportRecoveryRiskUnlockResponse{}, SessionProblem(sessionProblemCodeFromDecision(adapterResult.Decision), errors.New("support recovery identity denied"))
	}
	authContext := authenticated.context
	if authContext.ActorType != ActorTypePlatformMember {
		return SupportRecoveryRiskUnlockResponse{}, SessionProblem(CodeCapabilityDenied, errors.New("support recovery requires platform actor"))
	}
	if s == nil || s.Authorizer == nil {
		return SupportRecoveryRiskUnlockResponse{}, SessionProblem(CodeSupportRecoveryNotApproved, errors.New("support recovery capability source unavailable"))
	}
	decision, err := s.Authorizer.LookupCaseCapability(ctx, authContext.ActorBinding(), request.CaseID, CapabilitySupportAuthRecoveryRiskUnlock)
	if err != nil {
		return SupportRecoveryRiskUnlockResponse{}, SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	if !decision.Allowed {
		return SupportRecoveryRiskUnlockResponse{}, supportRecoveryProblemFromDecision(decision)
	}
	authContext.Capabilities = CapabilitySnapshot{
		ActorID:      authContext.ActorID,
		ActorType:    authContext.ActorType,
		CaseID:       request.CaseID,
		Capabilities: []string{CapabilitySupportAuthRecoveryRiskUnlock},
		Version:      StoreCapabilityVersionV1,
		LoadedAt:     s.now(),
		ExpiresAt:    s.now().Add(2 * time.Minute),
	}

	idempotencyContext := authContext
	idempotencyContext.TenantID = db.PlatformTenantID
	begin, err := session.beginIdempotency(ctx, sessionIdempotencyRequest{
		Method:             supportRecoveryHTTPMethod(request),
		Path:               firstNonEmpty(request.Path, "/v1/admin/auth-support-recovery/"+request.CaseID+"/risk-unlock"),
		RawQuery:           request.RawQuery,
		Body:               requestBodyOrMarshal(request.Body, request),
		Context:            idempotencyContext,
		Evidence:           authenticated.evidence,
		IdempotencyKey:     request.IdempotencyKey,
		IdempotencyScope:   DefaultSupportRecoveryIdempotencyScope,
		RequestID:          request.RequestID,
		CorrelationID:      request.CorrelationID,
		ClientOperationID:  request.ClientOperationID,
		ReplayEvidenceHash: session.replayEvidenceHash(authenticated.evidence) + "\n" + safeStepUpTokenHash(request.StepUpToken),
	})
	if err != nil {
		return SupportRecoveryRiskUnlockResponse{}, err
	}
	if begin.Outcome == idempotency.BeginReplay {
		if err := replayedSessionProblem(begin.Record); err != nil {
			return SupportRecoveryRiskUnlockResponse{Replayed: true}, err
		}
		var response SupportRecoveryRiskUnlockResponse
		if err := json.Unmarshal(begin.Record.ResponseBody, &response); err != nil {
			return SupportRecoveryRiskUnlockResponse{}, SessionProblem("system.internal", err)
		}
		response.Replayed = true
		return response, nil
	}
	if begin.Outcome != idempotency.BeginStarted {
		return SupportRecoveryRiskUnlockResponse{}, SessionProblem(sessionProblemCodeFromIdempotency(begin.Outcome), errors.New(begin.Outcome))
	}

	rateDecision, err := s.evaluateRateLimit(ctx, request)
	if err != nil {
		rateErr := supportRecoveryRateLimitError(rateDecision, err)
		recordAuthRateLimitDenied("support_recovery", ProofPurpose("support_recovery"), firstNonEmpty(rateDecision.ReasonCode, "redis_unavailable"))
		return SupportRecoveryRiskUnlockResponse{}, session.completeIdempotencyFailure(ctx, db.PlatformTenantID, DefaultSupportRecoveryIdempotencyScope, request.IdempotencyKey, request.RequestID, rateErr)
	}
	if !rateDecision.Allowed {
		rateErr := supportRecoveryRateLimitError(rateDecision, errors.New("support recovery risk unlock rate limited"))
		recordAuthRateLimitDenied("support_recovery", ProofPurpose("support_recovery"), firstNonEmpty(rateDecision.ReasonCode, "rate_limit_case"))
		return SupportRecoveryRiskUnlockResponse{}, session.completeIdempotencyFailure(ctx, db.PlatformTenantID, DefaultSupportRecoveryIdempotencyScope, request.IdempotencyKey, request.RequestID, rateErr)
	}

	targetHash, err := s.caseTargetHash(ctx, authContext, request.CaseID)
	if err != nil {
		return SupportRecoveryRiskUnlockResponse{}, session.completeIdempotencyFailure(ctx, db.PlatformTenantID, DefaultSupportRecoveryIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	if err := s.requireStepUpProof(ctx, authContext, request, targetHash); err != nil {
		return SupportRecoveryRiskUnlockResponse{}, session.completeIdempotencyFailure(ctx, db.PlatformTenantID, DefaultSupportRecoveryIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	if s.Store == nil {
		err := SessionProblem(CodeSupportRecoveryNotApproved, ErrSupportRecoveryStoreUnavailable)
		return SupportRecoveryRiskUnlockResponse{}, session.completeIdempotencyFailure(ctx, db.PlatformTenantID, DefaultSupportRecoveryIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	response, err := s.Store.RiskUnlock(ctx, SupportRecoveryRiskUnlockMutation{
		AuthContext:        authContext,
		CaseID:             request.CaseID,
		RiskStateAfter:     request.RiskStateAfter,
		ReasonCode:         request.ReasonCode,
		EvidenceRefs:       append([]string(nil), request.EvidenceRefs...),
		RequestID:          request.RequestID,
		IdempotencyKey:     request.IdempotencyKey,
		ExpectedTargetHash: targetHash,
	})
	if err != nil {
		return SupportRecoveryRiskUnlockResponse{}, session.completeIdempotencyFailure(ctx, db.PlatformTenantID, DefaultSupportRecoveryIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	body, err := json.Marshal(response)
	if err != nil {
		return SupportRecoveryRiskUnlockResponse{}, SessionProblem("system.internal", err)
	}
	if err := s.IdempotencyStore.Complete(ctx, db.PlatformTenantID, DefaultSupportRecoveryIdempotencyScope, request.IdempotencyKey, http.StatusOK, body); err != nil {
		return SupportRecoveryRiskUnlockResponse{}, SessionProblem("system.internal", err)
	}
	return response, nil
}

func supportRecoveryTelemetryReason(err error) string {
	switch SessionProblemFromError(err).Code {
	case "auth.rate_limited":
		return "rate_limit_actor_action"
	case CodeCapabilityDenied:
		return "capability_denied"
	case CodeCaseRequired:
		return "case_required"
	case CodeStepUpTargetMismatch:
		return "target_mismatch"
	case CodeStepUpUnavailable:
		return "reauth_required"
	case CodeProviderUnavailableFailClosed:
		return "provider_unknown"
	case CodeIdentityAdapterUnavailable:
		return "kratos_unavailable"
	case CodeAuditUnavailable:
		return "audit_write_failed"
	case CodeSupportRecoveryNotApproved:
		return "support_recovery_not_approved"
	case "request.validation_failed":
		return "support_recovery_not_approved"
	case "idempotency.key_reuse", "idempotency.in_progress":
		return "provider_unknown"
	case "":
		return "none"
	default:
		return "support_recovery_not_approved"
	}
}

func (s *SupportRecoveryService) evaluateRateLimit(ctx context.Context, request SupportRecoveryRiskUnlockRequest) (SupportRecoveryRateLimitDecision, error) {
	if s == nil || s.RateLimiter == nil {
		return SupportRecoveryRateLimitDecision{Allowed: false, Code: "auth.rate_limited", ReasonCode: "redis_unavailable"}, errors.New("support recovery rate limiter unavailable")
	}
	return s.RateLimiter.EvaluateSupportRecoveryRiskUnlock(ctx, SupportRecoveryRateLimitInput{
		CaseID:           request.CaseID,
		RequestID:        request.RequestID,
		IdempotencyKey:   request.IdempotencyKey,
		IdempotencyScope: DefaultSupportRecoveryIdempotencyScope,
	})
}

func supportRecoveryRateLimitError(decision SupportRecoveryRateLimitDecision, err error) error {
	return SessionProblemWithRetry(firstNonEmpty(decision.Code, "auth.rate_limited"), decision.RetryAfterSeconds, err)
}

func (s *SupportRecoveryService) caseTargetHash(ctx context.Context, authContext AuthContext, caseID string) (string, error) {
	if s == nil || s.PepperProvider == nil {
		return "", SessionProblem(CodeProviderUnavailableFailClosed, errors.New("support recovery target hash pepper unavailable"))
	}
	targetHash, err := ComputeTargetHash(ctx, s.PepperProvider, Target{
		ActionKey:  StepUpActionSupportRecoveryRiskUnlock,
		ActorID:    authContext.ActorID,
		Binding:    TargetBindingCase,
		CaseID:     caseID,
		TargetID:   caseID,
		TargetType: "platform_case",
	})
	if err != nil {
		return "", SessionProblem(CodeProviderUnavailableFailClosed, err)
	}
	return targetHash.Value, nil
}

func (s *SupportRecoveryService) requireStepUpProof(ctx context.Context, authContext AuthContext, request SupportRecoveryRiskUnlockRequest, targetHash string) error {
	if s == nil || s.StepUpProofVerifier == nil {
		return SessionProblem(CodeStepUpUnavailable, errors.New("support recovery step-up proof verifier unavailable"))
	}
	decision, err := s.StepUpProofVerifier.VerifyStepUpProof(ctx, StepUpProofRequest{
		ActorID:         authContext.ActorID,
		ActorType:       authContext.ActorType,
		ActionKey:       StepUpActionSupportRecoveryRiskUnlock,
		Capability:      CapabilitySupportAuthRecoveryRiskUnlock,
		RouteMethod:     http.MethodPost,
		RoutePattern:    SupportRecoveryRiskUnlockRoutePattern,
		TargetType:      "platform_case",
		TargetID:        request.CaseID,
		TargetHash:      targetHash,
		CaseID:          request.CaseID,
		SessionID:       authContext.SessionID,
		DeviceBindingID: authContext.DeviceBindingID,
		StepUpToken:     strings.TrimSpace(request.StepUpToken),
		RequestID:       request.RequestID,
	})
	if err != nil {
		return normalizeSessionError(err, CodeStepUpUnavailable)
	}
	if !decision.Allowed {
		return SessionProblem(sessionProblemCodeFromAuthorizationDecision(decision), errors.New("support recovery step-up proof denied"))
	}
	return nil
}

type RateLimitSupportRecoveryEvaluator struct {
	Evaluator RateLimitEvaluator
}

func (e RateLimitSupportRecoveryEvaluator) EvaluateSupportRecoveryRiskUnlock(ctx context.Context, input SupportRecoveryRateLimitInput) (SupportRecoveryRateLimitDecision, error) {
	decision, err := e.Evaluator.Evaluate(ctx, []RateLimitBucketID{
		BucketSupportRecoveryRiskUnlockCase24h,
	}, RateLimitKeyInput{
		CaseID: input.CaseID,
	})
	if err != nil {
		return SupportRecoveryRateLimitDecision{
			Allowed:           false,
			Code:              firstNonEmpty(decision.Code, "auth.rate_limited"),
			ReasonCode:        "redis_unavailable",
			RetryAfterSeconds: decision.RetryAfterSeconds,
		}, err
	}
	reason := "none"
	if !decision.Allowed {
		reason = "rate_limit_case"
	}
	return SupportRecoveryRateLimitDecision{
		Allowed:           decision.Allowed,
		Code:              firstNonEmpty(decision.Code, "auth.rate_limited"),
		ReasonCode:        reason,
		RetryAfterSeconds: decision.RetryAfterSeconds,
	}, nil
}

func (s *SupportRecoveryService) sessionFacade() *SessionService {
	if s == nil {
		return &SessionService{}
	}
	return &SessionService{
		AdapterContext:   s.AdapterContext,
		EvidenceResolver: s.EvidenceResolver,
		IdempotencyStore: s.IdempotencyStore,
		Now:              s.Now,
	}
}

func (s *SupportRecoveryService) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}
