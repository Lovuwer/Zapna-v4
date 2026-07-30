package authstepup

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const (
	DefaultStepUpChallengePath               = "/v1/auth/step-up/challenges"
	DefaultStepUpChallengeVerifyPath         = "/v1/auth/step-up/challenges/{challenge_id}/verify"
	DefaultStepUpChallengeIdempotencyScope   = "auth.step_up.challenge.create.v1"
	DefaultStepUpProofVerifyIdempotencyScope = "auth.step_up.challenge.verify.v1"
	stepUpChallengeAdapterContextScope       = "auth.step_up.challenge.adapter_context.v1"
	ChallengeNonceVersion                    = "step-up-nonce-v1"

	ChallengeStatusCreated       = "created"
	ChallengeStatusProofPending  = "proof_pending"
	ChallengeStatusProofVerified = "proof_verified"
	ChallengeStatusTokenIssued   = "token_issued"
	ChallengeStatusConsumed      = "consumed"
	ChallengeStatusExpired       = "expired"
	ChallengeStatusDenied        = "denied"
	ChallengeStatusCancelled     = "cancelled"
)

var (
	ErrStepUpChallengeStoreUnavailable = errors.New("authstepup challenge store unavailable")
	ErrActiveStepUpChallengeExists     = errors.New("authstepup active step-up challenge already exists")
)

type StepUpChallengeAPI interface {
	CreateStepUpChallenge(context.Context, StepUpChallengeRequest) (StepUpChallengeResponse, error)
	VerifyStepUpChallenge(context.Context, StepUpChallengeVerifyRequest) (StepUpChallengeVerifyResponse, error)
}

type StepUpChallengeRegistry interface {
	LookupStepUpAction(context.Context, string) (StepUpAction, AuthorizationDecision, error)
}

type StepUpChallengeRateLimiter interface {
	EvaluateStepUpChallenge(context.Context, StepUpChallengeRateLimitInput) (StepUpChallengeRateLimitDecision, error)
}

type StepUpChallengeRiskChecker interface {
	EvaluateStepUpChallengeRisk(context.Context, StepUpChallengeRiskInput) (StepUpChallengeRiskDecision, error)
}

type StepUpChallengeProofGate interface {
	EvaluateStepUpChallengeProof(context.Context, StepUpChallengeProofInput) (StepUpChallengeProofDecision, error)
}

type StepUpChallengeStore interface {
	RecordStepUpChallengeCreation(context.Context, StepUpChallengeRecord, audit.SecurityEvent, StepUpChallengeIdempotencyCompletion) error
	RecordStepUpChallengeDenial(context.Context, audit.SecurityEvent, StepUpChallengeIdempotencyCompletion) error
}

type StepUpChallengeAuthenticator interface {
	AuthenticateStepUpChallenge(context.Context, StepUpChallengeAuthRequest) (StepUpChallengeAuthResult, error)
}

type StepUpChallengeMetrics interface {
	ObserveStepUpChallengeCreate(time.Duration)
}

type StepUpChallengeService struct {
	AdapterContext        ZapnaAuthContextAdapter
	EvidenceResolver      SessionEvidenceResolver
	IdempotencyStore      idempotency.Store
	Registry              StepUpChallengeRegistry
	TargetLoader          *TargetLoader
	PepperProvider        PepperProvider
	ReferenceHasher       ReferenceHasher
	RateLimiter           StepUpChallengeRateLimiter
	RiskChecker           StepUpChallengeRiskChecker
	ProofGate             StepUpChallengeProofGate
	ProofEvidenceVerifier StepUpProofEvidenceVerifier
	Store                 StepUpChallengeStore
	TokenStore            StepUpTokenIssueStore
	TokenSigner           StepUpTokenIssuer
	Authenticator         StepUpChallengeAuthenticator
	SecurityEventWriter   audit.SecurityEventWriter
	Now                   func() time.Time
	NewChallengeID        func() string
	NewTokenJTI           func() string
	NewEventID            func() string
	NonceReader           io.Reader
	Metrics               StepUpChallengeMetrics
}

type StepUpChallengeRequest struct {
	ActionKey          string  `json:"action_key"`
	TargetType         string  `json:"target_type"`
	TargetID           string  `json:"target_id"`
	CaseID             *string `json:"case_id"`
	ExpectedVersion    *uint64 `json:"expected_version,omitempty"`
	DeviceBindingProof string  `json:"device_binding_proof"`

	Method              string `json:"-"`
	Path                string `json:"-"`
	RawQuery            string `json:"-"`
	Body                []byte `json:"-"`
	RequestID           string `json:"-"`
	CorrelationID       string `json:"-"`
	ClientOperationID   string `json:"-"`
	IdempotencyKey      string `json:"-"`
	RawSessionEvidence  string `json:"-"`
	WebSocketCredential bool   `json:"-"`
}

type StepUpChallengeResponse struct {
	ChallengeID          string      `json:"challenge_id"`
	ActionKey            string      `json:"action_key"`
	RequiredProofMethods []string    `json:"required_proof_methods"`
	ExpiresInSeconds     int         `json:"expires_in_seconds"`
	Nonce                string      `json:"nonce"`
	Replayed             bool        `json:"-"`
	ProofPolicy          ProofPolicy `json:"-"`
	TargetHash           string      `json:"-"`
}

type StepUpChallengeRecord struct {
	ID                 string
	ActionKey          string
	Capability         string
	RegistryVersion    int
	TenantID           string
	ActorID            string
	SessionID          string
	DeviceBindingID    string
	TargetType         string
	TargetID           string
	TargetHash         string
	CaseID             string
	RiskDecisionID     string
	ChallengeNonceHash string
	NonceVersion       string
	ProofMethod        string
	Status             string
	CreatedAt          time.Time
	ExpiresAt          time.Time
	ProofVerifiedAt    time.Time
	ProofAttemptCount  int
}

type StepUpChallengeIdempotencyCompletion struct {
	TenantID  string
	Scope     string
	Key       string
	Status    int
	Body      []byte
	RequestID string
	ActorID   string
}

type StepUpChallengeAuthRequest struct {
	Method             string
	Path               string
	RawQuery           string
	Body               []byte
	RequestID          string
	CorrelationID      string
	ClientOperationID  string
	IdempotencyKey     string
	RawSessionEvidence string
	DeviceBindingProof string
}

type StepUpChallengeAuthResult struct {
	Context  AuthContext
	Evidence KratosEvidence
	Decision AuthorizationDecision
	Replayed bool
}

type StepUpChallengeRateLimitInput struct {
	ActorID          string
	ActionKey        string
	TargetHash       string
	ChallengeTTL     time.Duration
	RequestID        string
	IdempotencyKey   string
	IdempotencyScope string
}

type StepUpChallengeRateLimitDecision struct {
	Allowed           bool
	Code              string
	ReasonCode        string
	RetryAfterSeconds int
}

type StepUpChallengeRiskInput struct {
	ActionKey       string
	ActorID         string
	ActorType       ActorType
	TenantID        string
	SessionID       string
	DeviceBindingID string
	TargetType      string
	TargetID        string
	TargetHash      string
	CaseID          string
	RequestID       string
}

type StepUpChallengeRiskDecision struct {
	Allowed        bool
	Code           string
	ReasonCode     string
	RiskDecisionID string
	RiskLevel      string
}

type StepUpChallengeProofInput struct {
	ActionKey string
	Policy    ProofPolicy
	ActorType ActorType
	Methods   []string
	RequestID string
}

type StepUpChallengeProofDecision struct {
	Available bool
	Code      string
	Methods   []string
}

type StepUpChallengeProblemInfo struct {
	Code              string
	RetryAfterSeconds int
}

type stepUpChallengeProblemError struct {
	problem      StepUpChallengeProblemInfo
	err          error
	replay       bool
	replayStatus int
	replayBody   []byte
}

func (e stepUpChallengeProblemError) Error() string {
	if e.err != nil {
		return e.err.Error()
	}
	return e.problem.Code
}

func (e stepUpChallengeProblemError) Unwrap() error {
	return e.err
}

func StepUpChallengeProblem(code string, retryAfterSeconds int, err error) error {
	return stepUpChallengeProblemError{problem: StepUpChallengeProblemInfo{Code: code, RetryAfterSeconds: retryAfterSeconds}, err: err}
}

func StepUpChallengeProblemFromError(err error) StepUpChallengeProblemInfo {
	var problem stepUpChallengeProblemError
	if errors.As(err, &problem) {
		return problem.problem
	}
	if err == nil {
		return StepUpChallengeProblemInfo{}
	}
	return StepUpChallengeProblemInfo{Code: "system.internal"}
}

func stepUpChallengeProblemReplayed(err error) bool {
	var problem stepUpChallengeProblemError
	return errors.As(err, &problem) && problem.replay
}

func stepUpChallengeProblemReplayBody(err error) (int, []byte, bool) {
	var problem stepUpChallengeProblemError
	if !errors.As(err, &problem) || !problem.replay || len(problem.replayBody) == 0 {
		return 0, nil, false
	}
	status := problem.replayStatus
	if status == 0 {
		status = http.StatusInternalServerError
	}
	return status, append([]byte(nil), problem.replayBody...), true
}

func (s *StepUpChallengeService) CreateStepUpChallenge(ctx context.Context, request StepUpChallengeRequest) (result StepUpChallengeResponse, err error) {
	started := time.Now()
	var telemetryAuthContext AuthContext
	defer func() {
		if s != nil && s.Metrics != nil {
			s.Metrics.ObserveStepUpChallengeCreate(time.Since(started))
		}
		outcome := "issued"
		reason := "none"
		if err != nil {
			outcome = "denied"
			reason = stepUpChallengeDenialReasonCode(StepUpChallengeProblemFromError(err).Code)
			recordAuthMetric("auth_step_up_denied_total", map[string]string{
				"action_key":  firstNonEmpty(strings.TrimSpace(request.ActionKey), "unknown"),
				"reason_code": authTelemetryReasonCode(reason),
			})
		}
		proofPolicy := firstNonEmpty(string(result.ProofPolicy), generatedProofPolicyForActionKey(request.ActionKey), "unknown")
		recordAuthMetric("auth_step_up_challenge_total", map[string]string{
			"action_key":   firstNonEmpty(strings.TrimSpace(request.ActionKey), "unknown"),
			"outcome":      authTelemetryOutcome(outcome),
			"proof_policy": proofPolicy,
		})
		event := authTelemetryEvent(string(EventAuthStepUpChallengeCreated), request.RequestID, outcome, reason, started)
		event.ActionKey = firstNonEmpty(strings.TrimSpace(request.ActionKey), "unknown")
		event.TargetHash = authTelemetryTargetRef(result.TargetHash)
		attachAuthTelemetryContext(&event, telemetryAuthContext)
		emitAuthOperationalTelemetryFromContext(ctx, event, AuthTelemetryMetric{}, AuthTelemetrySpan{
			Name: "auth.step_up.challenge.create",
			Attributes: mergeAuthTelemetryAttributes(map[string]string{
				"request_id":   firstNonEmpty(request.RequestID, "unavailable"),
				"action_key":   firstNonEmpty(strings.TrimSpace(request.ActionKey), "unknown"),
				"outcome":      authTelemetryOutcome(outcome),
				"proof_policy": proofPolicy,
				"reason_code":  authTelemetryReasonCode(reason),
				"target_hash":  authTelemetryTargetRef(result.TargetHash),
			}, authTelemetryContextAttributes(telemetryAuthContext)),
		})
	}()

	if s == nil {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("step-up challenge service unavailable"))
	}
	if request.WebSocketCredential {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(CodeIdentitySessionInvalid, 0, errors.New("websocket-only credentials cannot create step-up challenges"))
	}
	if err := idempotency.ValidateKey(request.IdempotencyKey); err != nil {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(err.Error(), 0, err)
	}
	if err := validateStepUpChallengeRequest(request); err != nil {
		return StepUpChallengeResponse{}, StepUpChallengeProblem("request.validation_failed", 0, err)
	}

	authenticated, err := s.authenticate(ctx, request)
	if err != nil {
		return StepUpChallengeResponse{}, normalizeStepUpChallengeError(err, CodeIdentityAdapterUnavailable)
	}
	if !authenticated.Decision.Allowed {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(stepUpChallengeCodeFromAuthorizationDecision(authenticated.Decision), 0, errors.New("identity context denied"))
	}
	telemetryAuthContext = authenticated.Context

	body := requestBodyOrMarshal(request.Body, request)
	begin, err := s.beginIdempotency(ctx, request, authenticated.Context, authenticated.Evidence, body)
	if err != nil {
		return StepUpChallengeResponse{}, err
	}
	if begin.Outcome == idempotency.BeginReplay {
		if err := replayedStepUpChallengeProblem(begin.Record); err != nil {
			return StepUpChallengeResponse{Replayed: true}, err
		}
		var replay StepUpChallengeResponse
		if err := json.Unmarshal(begin.Record.ResponseBody, &replay); err != nil {
			return StepUpChallengeResponse{}, StepUpChallengeProblem("system.internal", 0, err)
		}
		replay.Replayed = true
		return replay, nil
	}
	if begin.Outcome != idempotency.BeginStarted {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(stepUpChallengeCodeFromIdempotency(begin.Outcome), stepUpChallengeRetryAfterFromIdempotency(begin.Outcome), errors.New(begin.Outcome))
	}

	response, err := s.createStartedChallenge(ctx, request, authenticated.Context)
	if err != nil {
		return StepUpChallengeResponse{}, s.recordStepUpChallengeDenial(ctx, request, authenticated.Context, err)
	}
	return response, nil
}

func (s *StepUpChallengeService) createStartedChallenge(ctx context.Context, request StepUpChallengeRequest, authContext AuthContext) (StepUpChallengeResponse, error) {
	now := s.now()
	action, decision, err := s.lookupAction(ctx, request.ActionKey, authContext.ActorType)
	if err != nil {
		return StepUpChallengeResponse{}, err
	}
	if !decision.Allowed {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(stepUpChallengeCodeFromAuthorizationDecision(decision), 0, errors.New("step-up action denied"))
	}
	if action.TargetBinding != TargetBindingCase && !authContext.Capabilities.HasExactCapability(action.Capability) {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(CodeCapabilityDenied, 0, errors.New("step-up action capability denied"))
	}
	if s.TargetLoader == nil {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(CodeStepUpUnavailable, 0, errors.New("step-up target loader unavailable"))
	}
	targetCtx := ContextWithTargetLookup(ctx, TargetLookupContext{
		RequestID:          request.RequestID,
		ActorID:            authContext.ActorID,
		ActorType:          authContext.ActorType,
		TenantID:           authContext.TenantID,
		CandidateTenantIDs: challengeActorTenantIDs(authContext),
	})
	target, targetDecision, err := s.TargetLoader.Load(targetCtx, TargetLoadRequest{
		ActionKey:       action.ActionKey,
		ActorID:         authContext.ActorID,
		TenantID:        authContext.TenantID,
		Binding:         action.TargetBinding,
		RouteTargetType: strings.TrimSpace(request.TargetType),
		RouteTargetID:   strings.TrimSpace(request.TargetID),
		CaseID:          stringPtrValue(request.CaseID),
		Capability:      action.Capability,
		ActorTenantIDs:  challengeActorTenantIDs(authContext),
		Now:             now,
	})
	if err != nil {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(CodeStepUpUnavailable, 0, err)
	}
	if !targetDecision.Allowed {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(stepUpChallengeCodeFromAuthorizationDecision(targetDecision), 0, errors.New("step-up target denied"))
	}
	target, expectedVersionDecision := bindExpectedVersion(action, target, request.ExpectedVersion)
	if !expectedVersionDecision.Allowed {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(stepUpChallengeCodeFromAuthorizationDecision(expectedVersionDecision), 0, errors.New("step-up expected version denied"))
	}
	if s.PepperProvider == nil {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(CodeStepUpUnavailable, 0, errors.New("step-up target pepper unavailable"))
	}
	targetHash, err := ComputeTargetHash(ctx, s.PepperProvider, target)
	if err != nil {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(CodeStepUpUnavailable, 0, err)
	}
	ttl := time.Duration(action.TTLSeconds) * time.Second
	rateDecision, err := s.evaluateRateLimit(ctx, request, action, authContext, targetHash.Value, ttl)
	if err != nil {
		return StepUpChallengeResponse{}, StepUpChallengeProblem("auth.rate_limited", rateDecision.RetryAfterSeconds, err)
	}
	if !rateDecision.Allowed {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(firstNonEmpty(rateDecision.Code, "auth.rate_limited"), rateDecision.RetryAfterSeconds, errors.New("step-up challenge rate limited"))
	}
	riskDecision, err := s.evaluateRisk(ctx, request, action, authContext, target, targetHash.Value)
	if err != nil {
		return StepUpChallengeResponse{}, err
	}
	if !riskDecision.Allowed {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(firstNonEmpty(riskDecision.Code, CodeProviderUnavailableFailClosed), 0, errors.New("step-up challenge risk denied"))
	}
	methods, err := s.evaluateProofMethods(ctx, request, action, authContext)
	if err != nil {
		return StepUpChallengeResponse{}, err
	}

	challengeID := strings.TrimSpace(s.newChallengeID())
	if challengeID == "" {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("step-up challenge id unavailable"))
	}
	nonce, err := GenerateStepUpNonce(s.nonceReader())
	if err != nil {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, err)
	}
	nonceHash, err := ComputeNonceHash(ctx, s.PepperProvider, challengeID, nonce)
	if err != nil {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, err)
	}
	expiresAt := now.Add(ttl)
	response := StepUpChallengeResponse{
		ChallengeID:          challengeID,
		ActionKey:            action.ActionKey,
		RequiredProofMethods: methods,
		ExpiresInSeconds:     action.TTLSeconds,
		Nonce:                nonce,
		ProofPolicy:          action.ProofPolicy,
		TargetHash:           targetHash.Value,
	}
	body, err := json.Marshal(stepUpChallengeReplaySafeResponse(response))
	if err != nil {
		return StepUpChallengeResponse{}, StepUpChallengeProblem("system.internal", 0, err)
	}
	recordTenantID := challengeRecordTenant(authContext, target)
	completionTenantID := challengeIdempotencyTenant(authContext)
	record := StepUpChallengeRecord{
		ID:                 challengeID,
		ActionKey:          action.ActionKey,
		Capability:         action.Capability,
		RegistryVersion:    action.RegistryVersion,
		TenantID:           recordTenantID,
		ActorID:            authContext.ActorID,
		SessionID:          authContext.SessionID,
		DeviceBindingID:    authContext.DeviceBindingID,
		TargetType:         target.TargetType,
		TargetID:           target.TargetID,
		TargetHash:         targetHash.Value,
		CaseID:             target.CaseID,
		RiskDecisionID:     firstNonEmpty(riskDecision.RiskDecisionID, zeroUUID()),
		ChallengeNonceHash: nonceHash.Value,
		NonceVersion:       ChallengeNonceVersion,
		ProofMethod:        firstString(methods),
		Status:             ChallengeStatusProofPending,
		CreatedAt:          now,
		ExpiresAt:          expiresAt,
	}
	completion := StepUpChallengeIdempotencyCompletion{
		TenantID:  completionTenantID,
		Scope:     DefaultStepUpChallengeIdempotencyScope,
		Key:       request.IdempotencyKey,
		Status:    http.StatusCreated,
		Body:      body,
		RequestID: request.RequestID,
		ActorID:   authContext.ActorID,
	}
	event, err := NewSecurityEvent(EventAuthStepUpChallengeCreated, SecurityEventInput{
		EventID:                  s.newEventID(),
		TenantID:                 record.TenantID,
		ActorID:                  authContext.ActorID,
		SessionID:                authContext.SessionID,
		DeviceBindingID:          authContext.DeviceBindingID,
		ActionKey:                action.ActionKey,
		TargetHash:               targetHash.Value,
		CaseID:                   target.CaseID,
		RequestID:                request.RequestID,
		IdempotencyRecordRefHash: idempotencyRecordRefDigest(completionTenantID, DefaultStepUpChallengeIdempotencyScope, request.IdempotencyKey),
		Result:                   "created",
		ReasonCode:               "none",
		RiskLevel:                firstNonEmpty(riskDecision.RiskLevel, "low"),
		CreatedAt:                now,
		Payload: map[string]any{
			"challenge_id":      challengeID,
			"action_key":        action.ActionKey,
			"capability":        action.Capability,
			"target_hash":       targetHash.Value,
			"case_id":           nullablePayloadString(target.CaseID),
			"registry_version":  action.RegistryVersion,
			"proof_methods":     methods,
			"nonce_hash_prefix": nonceHashPrefix(nonceHash.Value),
			"expires_at":        expiresAt.UTC().Format(time.RFC3339),
		},
	})
	if err != nil {
		return StepUpChallengeResponse{}, StepUpChallengeProblem("auth.audit_unavailable", 0, err)
	}
	if s.Store == nil {
		return StepUpChallengeResponse{}, StepUpChallengeProblem(CodeStepUpUnavailable, 0, ErrStepUpChallengeStoreUnavailable)
	}
	if err := s.Store.RecordStepUpChallengeCreation(ctx, record, event, completion); err != nil {
		return StepUpChallengeResponse{}, normalizeStepUpChallengeError(err, CodeStepUpUnavailable)
	}
	return response, nil
}

func (s *StepUpChallengeService) authenticate(ctx context.Context, request StepUpChallengeRequest) (StepUpChallengeAuthResult, error) {
	if s.Authenticator != nil {
		return s.Authenticator.AuthenticateStepUpChallenge(ctx, StepUpChallengeAuthRequest{
			Method:             firstNonEmpty(request.Method, http.MethodPost),
			Path:               firstNonEmpty(request.Path, DefaultStepUpChallengePath),
			RawQuery:           request.RawQuery,
			Body:               requestBodyOrMarshal(request.Body, request),
			RequestID:          request.RequestID,
			CorrelationID:      request.CorrelationID,
			ClientOperationID:  request.ClientOperationID,
			IdempotencyKey:     request.IdempotencyKey,
			RawSessionEvidence: request.RawSessionEvidence,
			DeviceBindingProof: request.DeviceBindingProof,
		})
	}
	sessionService := SessionService{
		AdapterContext:   s.AdapterContext,
		EvidenceResolver: s.EvidenceResolver,
		IdempotencyStore: s.IdempotencyStore,
		Now:              s.Now,
	}
	authenticated, adapterResult, err := sessionService.authenticate(ctx, sessionAuthRequest{
		Method:             firstNonEmpty(request.Method, http.MethodPost),
		Path:               firstNonEmpty(request.Path, DefaultStepUpChallengePath),
		RawQuery:           request.RawQuery,
		Body:               requestBodyOrMarshal(request.Body, request),
		RequestID:          request.RequestID,
		CorrelationID:      request.CorrelationID,
		ClientOperationID:  request.ClientOperationID,
		IdempotencyKey:     request.IdempotencyKey,
		IdempotencyScope:   stepUpChallengeAdapterContextScope,
		RawSessionEvidence: request.RawSessionEvidence,
		DeviceBindingProof: request.DeviceBindingProof,
		Operation:          "step_up_challenge",
	})
	if err != nil {
		return StepUpChallengeAuthResult{}, err
	}
	if !adapterResult.Decision.Allowed {
		return StepUpChallengeAuthResult{Context: adapterResult.Context, Decision: stepUpAuthorizationFromAdapter(adapterResult.Decision), Replayed: adapterResult.Replayed}, nil
	}
	return StepUpChallengeAuthResult{
		Context:  authenticated.context,
		Evidence: authenticated.evidence,
		Decision: allowAuthorization(AuditEventIdentityAdapterValidated, authenticated.context.SafeAuditFields()),
		Replayed: adapterResult.Replayed,
	}, nil
}

func (s *StepUpChallengeService) lookupAction(ctx context.Context, actionKey string, actorType ActorType) (StepUpAction, AuthorizationDecision, error) {
	if s.Registry == nil {
		return StepUpAction{}, registryUnavailableDecision("registry_unavailable"), nil
	}
	action, decision, err := s.Registry.LookupStepUpAction(ctx, strings.TrimSpace(actionKey))
	if err != nil {
		return StepUpAction{}, decision, err
	}
	if !decision.Allowed {
		return action, decision, nil
	}
	if err := ValidateStepUpAction(action); err != nil {
		return action, registryUnavailableDecision(err.Error()), nil
	}
	if !action.Enabled || action.EnforcementMode == EnforcementModeDisabled {
		return action, registryDisabledDecision(action.ActionKey, action.EnforcementMode), nil
	}
	if !challengeActorTypeAllowed(action.AllowedActorTypes, actorType) {
		return action, denyAuthorization(CodePermissionDenied, DenialReasonCapabilityMissing, string(EventAuthStepUpDenied), map[string]any{
			"action_key": action.ActionKey,
			"actor_type": actorType,
		}), nil
	}
	return action, allowAuthorization(string(EventAuthStepUpChallengeCreated), map[string]any{
		"action_key":       action.ActionKey,
		"registry_version": action.RegistryVersion,
	}), nil
}

func (s *StepUpChallengeService) beginIdempotency(ctx context.Context, request StepUpChallengeRequest, authContext AuthContext, evidence KratosEvidence, body []byte) (idempotency.BeginResult, error) {
	if s.IdempotencyStore == nil {
		return idempotency.BeginResult{}, StepUpChallengeProblem(CodeIdentityAdapterUnavailable, 0, errors.New("idempotency store unavailable"))
	}
	requestHash, err := idempotency.CanonicalRequestHash(idempotency.HashInput{
		Method:             firstNonEmpty(request.Method, http.MethodPost),
		Path:               firstNonEmpty(request.Path, DefaultStepUpChallengePath),
		RawQuery:           request.RawQuery,
		Body:               body,
		ActorID:            authContext.ActorID,
		ActorType:          string(authContext.ActorType),
		TenantID:           challengeIdempotencyTenant(authContext),
		Scope:              DefaultStepUpChallengeIdempotencyScope,
		ReplayEvidenceHash: stepUpChallengeReplayEvidenceHash(evidence, authContext),
		RequestID:          request.RequestID,
		CorrelationID:      request.CorrelationID,
		ClientOperationID:  request.ClientOperationID,
	})
	if err != nil {
		return idempotency.BeginResult{}, StepUpChallengeProblem("request.validation_failed", 0, err)
	}
	begin, err := s.IdempotencyStore.Begin(ctx, idempotency.Record{
		TenantID:    challengeIdempotencyTenant(authContext),
		Scope:       DefaultStepUpChallengeIdempotencyScope,
		Key:         request.IdempotencyKey,
		RequestHash: requestHash,
		ActorType:   string(authContext.ActorType),
		ActorID:     authContext.ActorID,
		RequestID:   request.RequestID,
		ExpiresAt:   s.now().Add(24 * time.Hour),
	})
	if err != nil {
		return idempotency.BeginResult{}, StepUpChallengeProblem("system.internal", 0, err)
	}
	return begin, nil
}

func (s *StepUpChallengeService) evaluateRateLimit(ctx context.Context, request StepUpChallengeRequest, action StepUpAction, authContext AuthContext, targetHash string, ttl time.Duration) (StepUpChallengeRateLimitDecision, error) {
	if s.RateLimiter == nil {
		return StepUpChallengeRateLimitDecision{Allowed: false, Code: "auth.rate_limited", ReasonCode: "redis_unavailable"}, errors.New("step-up challenge rate limiter unavailable")
	}
	return s.RateLimiter.EvaluateStepUpChallenge(ctx, StepUpChallengeRateLimitInput{
		ActorID:          authContext.ActorID,
		ActionKey:        action.ActionKey,
		TargetHash:       targetHash,
		ChallengeTTL:     ttl,
		RequestID:        request.RequestID,
		IdempotencyKey:   request.IdempotencyKey,
		IdempotencyScope: DefaultStepUpChallengeIdempotencyScope,
	})
}

func (s *StepUpChallengeService) evaluateRisk(ctx context.Context, request StepUpChallengeRequest, action StepUpAction, authContext AuthContext, target Target, targetHash string) (StepUpChallengeRiskDecision, error) {
	if s.RiskChecker == nil {
		return StepUpChallengeRiskDecision{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("step-up challenge risk checker unavailable"))
	}
	decision, err := s.RiskChecker.EvaluateStepUpChallengeRisk(ctx, StepUpChallengeRiskInput{
		ActionKey:       action.ActionKey,
		ActorID:         authContext.ActorID,
		ActorType:       authContext.ActorType,
		TenantID:        firstNonEmpty(target.AuthorizedTenantID, target.TenantID, authContext.TenantID),
		SessionID:       authContext.SessionID,
		DeviceBindingID: authContext.DeviceBindingID,
		TargetType:      target.TargetType,
		TargetID:        target.TargetID,
		TargetHash:      targetHash,
		CaseID:          target.CaseID,
		RequestID:       request.RequestID,
	})
	if err != nil {
		return StepUpChallengeRiskDecision{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, err)
	}
	if decision.Code == "" && !decision.Allowed {
		decision.Code = CodeProviderUnavailableFailClosed
	}
	if decision.RiskLevel == "" {
		decision.RiskLevel = "low"
	}
	return decision, nil
}

func (s *StepUpChallengeService) evaluateProofMethods(ctx context.Context, request StepUpChallengeRequest, action StepUpAction, authContext AuthContext) ([]string, error) {
	methods := requiredProofMethods(action.ProofPolicy, authContext.ActorType)
	if len(methods) == 0 {
		return nil, StepUpChallengeProblem(CodeStepUpFreshProofUnavailable, 0, errors.New("step-up proof method unavailable"))
	}
	if s.ProofGate == nil {
		return nil, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("step-up proof gate unavailable"))
	}
	decision, err := s.ProofGate.EvaluateStepUpChallengeProof(ctx, StepUpChallengeProofInput{
		ActionKey: action.ActionKey,
		Policy:    action.ProofPolicy,
		ActorType: authContext.ActorType,
		Methods:   methods,
		RequestID: request.RequestID,
	})
	if err != nil {
		return nil, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, err)
	}
	if !decision.Available {
		return nil, StepUpChallengeProblem(firstNonEmpty(decision.Code, CodeProviderUnavailableFailClosed), 0, errors.New("step-up proof provider unavailable"))
	}
	if len(decision.Methods) > 0 {
		methods = normalizeProofMethodStrings(decision.Methods)
	}
	if len(methods) == 0 {
		return nil, StepUpChallengeProblem(CodeStepUpFreshProofUnavailable, 0, errors.New("step-up proof method unavailable"))
	}
	return methods, nil
}

func (s *StepUpChallengeService) completeFailure(ctx context.Context, tenantID string, request StepUpChallengeRequest, original error) error {
	if s == nil || s.IdempotencyStore == nil {
		return original
	}
	problemInfo := StepUpChallengeProblemFromError(original)
	problem := api.NewProblem(problemInfo.Code, request.RequestID, nil, stepUpChallengeProblemMeta(problemInfo))
	body, err := json.Marshal(problem)
	if err != nil {
		return original
	}
	if err := s.IdempotencyStore.Complete(ctx, tenantID, DefaultStepUpChallengeIdempotencyScope, request.IdempotencyKey, problem.Status, body); err != nil {
		return StepUpChallengeProblem("system.internal", 0, fmt.Errorf("complete challenge idempotency failure response: %w", err))
	}
	return original
}

func (s *StepUpChallengeService) recordStepUpChallengeDenial(ctx context.Context, request StepUpChallengeRequest, authContext AuthContext, original error) error {
	problemInfo := StepUpChallengeProblemFromError(original)
	if problemInfo.Code == "" || problemInfo.Code == "auth.audit_unavailable" {
		return original
	}
	if s == nil || s.Store == nil {
		return StepUpChallengeProblem("auth.audit_unavailable", 0, audit.ErrAuditWriteFailed)
	}
	reasonCode := stepUpChallengeDenialReasonCode(problemInfo.Code)
	tenantID := challengeRecordTenant(authContext, Target{})
	event, err := NewSecurityEvent(EventAuthStepUpDenied, SecurityEventInput{
		EventID:                  s.newEventID(),
		TenantID:                 tenantID,
		ActorID:                  authContext.ActorID,
		SessionID:                authContext.SessionID,
		DeviceBindingID:          authContext.DeviceBindingID,
		ActionKey:                strings.TrimSpace(request.ActionKey),
		RequestID:                request.RequestID,
		IdempotencyRecordRefHash: idempotencyRecordRefDigest(challengeIdempotencyTenant(authContext), DefaultStepUpChallengeIdempotencyScope, request.IdempotencyKey),
		Result:                   "denied",
		ReasonCode:               reasonCode,
		RiskLevel:                stepUpChallengeDenialRiskLevel(reasonCode),
		CreatedAt:                s.now(),
		Payload: map[string]any{
			"challenge_id":      "unavailable",
			"action_key":        firstNonEmpty(strings.TrimSpace(request.ActionKey), "unavailable"),
			"reason_code":       reasonCode,
			"nonce_hash_prefix": "unavailable",
			"proof_method":      "unavailable",
			"outcome":           "denied",
		},
	})
	if err != nil {
		return StepUpChallengeProblem("auth.audit_unavailable", 0, err)
	}
	problem := api.NewProblem(problemInfo.Code, request.RequestID, nil, stepUpChallengeProblemMeta(problemInfo))
	body, err := json.Marshal(problem)
	if err != nil {
		return StepUpChallengeProblem("system.internal", 0, err)
	}
	completion := StepUpChallengeIdempotencyCompletion{
		TenantID:  challengeIdempotencyTenant(authContext),
		Scope:     DefaultStepUpChallengeIdempotencyScope,
		Key:       request.IdempotencyKey,
		Status:    problem.Status,
		Body:      body,
		RequestID: request.RequestID,
		ActorID:   authContext.ActorID,
	}
	if err := s.Store.RecordStepUpChallengeDenial(ctx, event, completion); err != nil {
		return normalizeStepUpChallengeError(err, "auth.audit_unavailable")
	}
	return original
}

func (s *StepUpChallengeService) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *StepUpChallengeService) newChallengeID() string {
	if s != nil && s.NewChallengeID != nil {
		return s.NewChallengeID()
	}
	return uuidV4String(rand.Reader)
}

func (s *StepUpChallengeService) newEventID() string {
	if s != nil && s.NewEventID != nil {
		return s.NewEventID()
	}
	return uuidV4String(rand.Reader)
}

func (s *StepUpChallengeService) nonceReader() io.Reader {
	if s != nil && s.NonceReader != nil {
		return s.NonceReader
	}
	return rand.Reader
}

func validateStepUpChallengeRequest(request StepUpChallengeRequest) error {
	if strings.TrimSpace(request.ActionKey) == "" {
		return errors.New("action_key is required")
	}
	if strings.TrimSpace(request.TargetType) == "" {
		return errors.New("target_type is required")
	}
	if strings.TrimSpace(request.TargetID) == "" {
		return errors.New("target_id is required")
	}
	return nil
}

func requiredProofMethods(policy ProofPolicy, actorType ActorType) []string {
	switch policy {
	case ProofPolicyCustomerOTPDevice, ProofPolicyCustomerOldAndNewPhoneDevice:
		return []string{string(ProofMethodOTP)}
	case ProofPolicyStaffTOTPOrWebAuthn:
		return []string{string(ProofMethodTOTP), string(ProofMethodWebAuthn), string(ProofMethodPasskey)}
	case ProofPolicyStaffStrongPlusTwoPerson:
		return []string{string(ProofMethodTOTP), string(ProofMethodWebAuthn), string(ProofMethodPasskey), "two_person"}
	case ProofPolicyCustomerOrStaffStrong:
		if actorType == ActorTypeCustomer {
			return []string{string(ProofMethodOTP)}
		}
		return []string{string(ProofMethodTOTP), string(ProofMethodWebAuthn), string(ProofMethodPasskey)}
	default:
		return nil
	}
}

func normalizeProofMethodStrings(methods []string) []string {
	seen := map[string]bool{}
	result := []string{}
	for _, method := range methods {
		method = strings.TrimSpace(method)
		if method == "" || seen[method] {
			continue
		}
		switch method {
		case string(ProofMethodOTP), string(ProofMethodTOTP), string(ProofMethodWebAuthn), string(ProofMethodPasskey), "two_person":
			result = append(result, method)
			seen[method] = true
		}
	}
	return result
}

func stepUpChallengeCodeFromAuthorizationDecision(decision AuthorizationDecision) string {
	switch decision.Code {
	case "":
		return "system.internal"
	case CodePermissionDenied:
		return CodeCapabilityDenied
	case CodeStepUpTargetMismatch:
		return CodeStepUpTargetNotOwned
	case CodeDeviceRiskLocked:
		return CodeDeviceRiskLocked
	default:
		return decision.Code
	}
}

func stepUpAuthorizationFromAdapter(decision AdapterDecision) AuthorizationDecision {
	return AuthorizationDecision{
		Allowed:      decision.Allowed,
		Code:         decision.Code,
		DenialReason: decision.DenialReason,
		AuditEvent:   decision.AuditEvent,
		SafeDiff:     decision.SafeAuditFields,
	}
}

func stepUpChallengeCodeFromIdempotency(outcome string) string {
	switch outcome {
	case idempotency.BeginKeyReuse:
		return "idempotency.key_reuse"
	case idempotency.BeginInProgress:
		return "idempotency.in_progress"
	default:
		return "system.internal"
	}
}

func stepUpChallengeRetryAfterFromIdempotency(outcome string) int {
	if outcome == idempotency.BeginInProgress {
		return 1
	}
	return 0
}

func stepUpChallengeDenialReasonCode(code string) string {
	switch code {
	case CodeStepUpRequired, CodeStepUpFreshProofRequired:
		return "reauth_required"
	case CodeStepUpActionNotRegistered:
		return "registry_missing"
	case CodeStepUpActionDisabled:
		return "registry_disabled"
	case CodeCapabilityDenied, CodePermissionDenied:
		return "capability_denied"
	case CodeStepUpTargetNotOwned:
		return "target_not_owned"
	case CodeStepUpTargetMismatch:
		return "target_mismatch"
	case CodeStepUpNonceMismatch:
		return "nonce_mismatch"
	case CodeStepUpTokenConsumed:
		return "token_consumed"
	case CodeStepUpTokenExpired:
		return "token_expired"
	case CodeStepUpProofInvalid:
		return "reauth_required"
	case CodeTwoPersonRequired:
		return "two_person_required"
	case CodeTwoPersonSameActorDenied:
		return "same_actor_denied"
	case CodeSIMSwapRisk:
		return "sim_swap_risk"
	case CodeRecycledNumberRisk:
		return "recycled_number_risk"
	case CodeDeviceRiskLocked:
		return "device_binding_failed"
	case CodeProviderUnavailableFailClosed, CodeStepUpUnavailable:
		return "provider_unknown"
	case CodeIdentityAdapterUnavailable:
		return "kratos_unavailable"
	case CodeCaseRequired:
		return "case_required"
	case "auth.rate_limited":
		return "rate_limit_actor_action"
	case "auth.audit_unavailable":
		return "audit_write_failed"
	default:
		return "provider_unknown"
	}
}

func stepUpChallengeDenialRiskLevel(reasonCode string) string {
	switch reasonCode {
	case "sim_swap_risk", "recycled_number_risk", "device_binding_failed":
		return "high"
	case "rate_limit_actor_action":
		return "medium"
	default:
		return "medium"
	}
}

func normalizeStepUpChallengeError(err error, fallbackCode string) error {
	if err == nil {
		return nil
	}
	if problem := StepUpChallengeProblemFromError(err); problem.Code != "system.internal" {
		return err
	}
	if sessionProblem := SessionProblemFromError(err); sessionProblem.Code != "system.internal" {
		return StepUpChallengeProblem(sessionProblem.Code, sessionProblem.RetryAfterSeconds, err)
	}
	if errors.Is(err, audit.ErrAuditWriteFailed) {
		return StepUpChallengeProblem("auth.audit_unavailable", 0, err)
	}
	return StepUpChallengeProblem(fallbackCode, 0, err)
}

func replayedStepUpChallengeProblem(record idempotency.Record) error {
	if record.ResponseStatus < 400 {
		return nil
	}
	body := append([]byte(nil), record.ResponseBody...)
	var problem api.Problem
	if len(record.ResponseBody) > 0 && json.Unmarshal(record.ResponseBody, &problem) == nil && strings.TrimSpace(problem.Code) != "" {
		return stepUpChallengeProblemError{
			problem:      StepUpChallengeProblemInfo{Code: problem.Code, RetryAfterSeconds: retryAfterSecondsFromProblemMeta(problem.Meta)},
			err:          errors.New("idempotency replayed error response"),
			replay:       true,
			replayStatus: record.ResponseStatus,
			replayBody:   body,
		}
	}
	return stepUpChallengeProblemError{
		problem:      StepUpChallengeProblemInfo{Code: "system.internal"},
		err:          errors.New("idempotency replayed error response"),
		replay:       true,
		replayStatus: record.ResponseStatus,
		replayBody:   body,
	}
}

func stepUpChallengeProblemMeta(problem StepUpChallengeProblemInfo) map[string]any {
	if problem.RetryAfterSeconds <= 0 {
		return nil
	}
	return map[string]any{"retry_after_seconds": problem.RetryAfterSeconds}
}

func retryAfterSecondsFromProblemMeta(meta map[string]any) int {
	switch value := meta["retry_after_seconds"].(type) {
	case float64:
		return int(value)
	case int:
		return value
	case int64:
		return int(value)
	default:
		return 0
	}
}

func stepUpChallengeReplaySafeResponse(response StepUpChallengeResponse) StepUpChallengeResponse {
	response.Replayed = false
	return response
}

func generatedProofPolicyForActionKey(actionKey string) string {
	metadata, ok := GeneratedStepUpActions[strings.TrimSpace(actionKey)]
	if !ok || strings.TrimSpace(string(metadata.ProofPolicy)) == "" {
		return ""
	}
	return string(metadata.ProofPolicy)
}

func stepUpChallengeReplayEvidenceHash(evidence KratosEvidence, authContext AuthContext) string {
	methods := make([]string, 0, len(evidence.ActiveMethods))
	for _, method := range evidence.ActiveMethods {
		methods = append(methods, string(method))
	}
	sort.Strings(methods)
	material := strings.Join([]string{
		evidence.KratosIdentityID,
		evidence.RawKratosSessionID,
		string(evidence.AssuranceLevel),
		string(evidence.IdentityState),
		string(evidence.SessionState),
		evidenceHashTime(evidence.AuthenticatedAt),
		evidenceHashTime(evidence.ExpiresAt),
		strings.Join(methods, ","),
		authContext.SessionID,
		authContext.DeviceBindingID,
	}, "\n")
	sum := sha256.Sum256([]byte("auth-step-up-challenge-evidence-v1\x00" + material))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func challengeActorTenantIDs(authContext AuthContext) []string {
	if strings.TrimSpace(authContext.TenantID) == "" {
		return nil
	}
	return []string{strings.TrimSpace(authContext.TenantID)}
}

func challengeActorTypeAllowed(allowed []ActorType, actorType ActorType) bool {
	for _, candidate := range allowed {
		if candidate == actorType {
			return true
		}
	}
	return false
}

func challengeIdempotencyTenant(authContext AuthContext) string {
	if strings.TrimSpace(authContext.TenantID) == "" {
		return db.PlatformTenantID
	}
	return strings.TrimSpace(authContext.TenantID)
}

func challengeRecordTenant(authContext AuthContext, target Target) string {
	if target.Binding == TargetBindingTenant || target.Binding == TargetBindingResource {
		if tenantID := strings.TrimSpace(target.TenantID); tenantID != "" {
			return tenantID
		}
	}
	return strings.TrimSpace(authContext.TenantID)
}

func stringPtrValue(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func firstString(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func nullablePayloadString(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return strings.TrimSpace(value)
}

func nonceHashPrefix(value string) string {
	parts := strings.Split(value, ":")
	if len(parts) == 3 && len(parts[2]) >= 12 {
		return strings.Join([]string{parts[0], parts[1], parts[2][:12]}, ":")
	}
	if len(value) <= 16 {
		return value
	}
	return value[:16]
}

func idempotencyRecordRefDigest(tenantID string, scope string, key string) []byte {
	sum := sha256.Sum256([]byte("auth-step-up-challenge-idempotency-ref-v1\x00" + tenantID + "\x00" + scope + "\x00" + audit.SafeIdempotencyReference(key)))
	return sum[:]
}

func zeroUUID() string {
	return "00000000-0000-0000-0000-000000000000"
}

func uuidV4String(reader io.Reader) string {
	if reader == nil {
		reader = rand.Reader
	}
	var b [16]byte
	if _, err := io.ReadFull(reader, b[:]); err != nil {
		return ""
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

type RateLimitStepUpChallengeEvaluator struct {
	Evaluator RateLimitEvaluator
}

func (e RateLimitStepUpChallengeEvaluator) EvaluateStepUpChallenge(ctx context.Context, input StepUpChallengeRateLimitInput) (StepUpChallengeRateLimitDecision, error) {
	decision, err := e.Evaluator.Evaluate(ctx, []RateLimitBucketID{
		BucketStepUpChallengeActorAction10m,
		BucketStepUpChallengeTargetAction30m,
	}, RateLimitKeyInput{
		ActorID:      input.ActorID,
		ActionKey:    input.ActionKey,
		TargetHash:   input.TargetHash,
		ChallengeTTL: input.ChallengeTTL,
	})
	if err != nil {
		return StepUpChallengeRateLimitDecision{
			Allowed:           false,
			Code:              firstNonEmpty(decision.Code, "auth.rate_limited"),
			ReasonCode:        "redis_unavailable",
			RetryAfterSeconds: decision.RetryAfterSeconds,
		}, err
	}
	reason := "none"
	if !decision.Allowed {
		reason = "rate_limit_actor_action"
	}
	return StepUpChallengeRateLimitDecision{
		Allowed:           decision.Allowed,
		Code:              firstNonEmpty(decision.Code, "auth.rate_limited"),
		ReasonCode:        reason,
		RetryAfterSeconds: decision.RetryAfterSeconds,
	}, nil
}
