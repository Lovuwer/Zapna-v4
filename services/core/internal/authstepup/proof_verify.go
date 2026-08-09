package authstepup

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup/stagingproof"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

var ErrStepUpChallengeNotFound = errors.New("authstepup challenge not found")
var ErrOTPVerifiedHandoffNotFound = errors.New("authstepup OTP verified handoff not found")

type StepUpChallengeVerifyRequest struct {
	ChallengeID         string `json:"-"`
	ProofMethod         string `json:"proof_method"`
	ProofEvidenceRef    string `json:"proof_evidence_ref"`
	ChallengeNonce      string `json:"challenge_nonce"`
	Method              string `json:"-"`
	Path                string `json:"-"`
	RawQuery            string `json:"-"`
	Body                []byte `json:"-"`
	RequestID           string `json:"-"`
	CorrelationID       string `json:"-"`
	ClientOperationID   string `json:"-"`
	IdempotencyKey      string `json:"-"`
	RawSessionEvidence  string `json:"-"`
	DeviceBindingProof  string `json:"-"`
	WebSocketCredential bool   `json:"-"`
}

type StepUpTokenPublicClaims struct {
	Audience   string `json:"aud"`
	Capability string `json:"capability"`
	TargetHash string `json:"target_hash"`
	NonceHash  string `json:"nonce_hash"`
}

type stepUpTokenReplayDescriptor struct {
	ReplayType       string                  `json:"replay_type"`
	SigningConfirmed bool                    `json:"signing_confirmed"`
	SignedAt         time.Time               `json:"signed_at"`
	ChallengeID      string                  `json:"challenge_id"`
	ActionKey        string                  `json:"action_key"`
	RegistryVersion  int                     `json:"registry_version"`
	IssuedAt         time.Time               `json:"issued_at"`
	ProofVerifiedAt  time.Time               `json:"proof_verified_at"`
	ExpiresAt        time.Time               `json:"expires_at"`
	ExpiresInSeconds int                     `json:"expires_in_seconds"`
	TokenClaims      StepUpTokenPublicClaims `json:"token_claims"`
}

type StepUpChallengeVerifyResponse struct {
	StepUpToken      string                  `json:"step_up_token"`
	ActionKey        string                  `json:"action_key"`
	ExpiresInSeconds int                     `json:"expires_in_seconds"`
	TokenClaims      StepUpTokenPublicClaims `json:"token_claims"`
	Replayed         bool                    `json:"-"`
}

type StepUpProofEvidenceVerifier interface {
	VerifyStepUpProofEvidence(context.Context, StepUpProofEvidenceRequest) (StepUpProofEvidenceResult, error)
}

type StepUpProofEvidenceRequest struct {
	ChallengeID        string
	ActorID            string
	ActorType          ActorType
	TenantID           string
	SessionID          string
	DeviceBindingID    string
	ProofMethod        ProofMethod
	ProofEvidenceRef   string
	RequestID          string
	ChallengeCreatedAt time.Time
	ChallengeExpiresAt time.Time
	RequiredMethods    []string
	Policy             ProofPolicy
	CurrentEvidence    KratosEvidence
}

type StepUpProofEvidenceResult struct {
	Verified            bool
	Code                string
	Method              ProofMethod
	CompletedAt         time.Time
	SafeEvidenceRefHash string
}

type OTPVerifiedHandoffProofStore interface {
	LoadOTPVerifiedHandoffProof(context.Context, []byte) (OTPVerifiedHandoffProofRecord, error)
}

type OTPVerifiedHandoffProofRecord struct {
	ProofFlowRefHash []byte
	TenantID         string
	Purpose          ProofPurpose
	ActorID          string
	ActorType        ActorType
	SessionID        string
	DeviceBindingID  string
	AssuranceLevel   AssuranceLevel
	RiskLevel        string
	VerifiedAt       time.Time
	ExpiresAt        time.Time
}

type StepUpTokenIssuer interface {
	Sign(context.Context, StepUpTokenIssueInput) (SignedStepUpToken, error)
}

type stepUpTransactionBoundTokenIssuer interface {
	SignTransactionBound(context.Context, StepUpTokenIssueInput, []byte, stepUpTokenRowStagingProof) (SignedStepUpToken, error)
}

type StepUpTokenIssueStore interface {
	LoadStepUpChallengeForVerify(context.Context, StepUpChallengeVerifyLookup) (StepUpChallengeRecord, error)
	RecordStepUpTokenIssue(context.Context, StepUpTokenIssueRecord, audit.SecurityEvent, StepUpTokenIssueFinalizer) (SignedStepUpToken, error)
	RecordStepUpProofVerifyDenial(context.Context, string, string, audit.SecurityEvent, StepUpChallengeIdempotencyCompletion) error
}

type StepUpChallengeVerifyLookup struct {
	TenantID    string
	ChallengeID string
	RequestID   string
	ActorID     string
}

type StepUpTokenIssueRecord struct {
	JTIHash            []byte
	ChallengeID        string
	ActionKey          string
	Capability         string
	RegistryVersion    int
	SessionID          string
	DeviceBindingID    string
	TenantID           string
	TargetHash         string
	ChallengeNonceHash string
	Status             string
	IssuedAt           time.Time
	ExpiresAt          time.Time
	ConsumedAt         time.Time
	ConsumingRequestID string
	RequestID          string
	ActorID            string
	ProofVerifiedAt    time.Time
}

type stepUpTokenRowStagingProof struct {
	sealed stagingproof.Proof
}

type StepUpTokenIssueFinalizer func(context.Context, stepUpTokenRowStagingProof) (SignedStepUpToken, StepUpChallengeIdempotencyCompletion, error)

func stepUpTokenStagingPayload(issue StepUpTokenIssueRecord) stagingproof.Payload {
	return stagingproof.Payload{
		JTIHash:            append([]byte(nil), issue.JTIHash...),
		ChallengeID:        issue.ChallengeID,
		SessionID:          issue.SessionID,
		DeviceBindingID:    issue.DeviceBindingID,
		TenantID:           issue.TenantID,
		ActionKey:          issue.ActionKey,
		Capability:         issue.Capability,
		TargetHash:         issue.TargetHash,
		ChallengeNonceHash: issue.ChallengeNonceHash,
		RegistryVersion:    issue.RegistryVersion,
		Status:             issue.Status,
		IssuedAtUnixMicro:  issue.IssuedAt.UTC().UnixMicro(),
		ExpiresAtUnixMicro: issue.ExpiresAt.UTC().UnixMicro(),
		ProofAtUnixMicro:   issue.ProofVerifiedAt.UTC().UnixMicro(),
	}
}

func stepUpTokenStagingPayloadForInput(input StepUpTokenIssueInput, jtiHash []byte) stagingproof.Payload {
	return stagingproof.Payload{
		JTIHash:            append([]byte(nil), jtiHash...),
		ChallengeID:        input.ChallengeID,
		SessionID:          input.SessionID,
		DeviceBindingID:    input.DeviceBindingID,
		TenantID:           input.TenantID,
		ActionKey:          input.ActionKey,
		Capability:         input.Capability,
		TargetHash:         input.TargetHash,
		ChallengeNonceHash: input.NonceHash,
		RegistryVersion:    input.RegistryVersion,
		Status:             StepUpTokenStatusIssued,
		IssuedAtUnixMicro:  input.IssuedAt.UTC().UnixMicro(),
		ExpiresAtUnixMicro: input.ExpiresAt.UTC().UnixMicro(),
		ProofAtUnixMicro:   input.ProofVerifiedAt.UTC().UnixMicro(),
	}
}

func (proof stepUpTokenRowStagingProof) present() bool {
	return proof.sealed.Present()
}

func (s *StepUpChallengeService) VerifyStepUpChallenge(ctx context.Context, request StepUpChallengeVerifyRequest) (result StepUpChallengeVerifyResponse, err error) {
	started := time.Now()
	defer func() {
		outcome := "issued"
		reason := "none"
		if err != nil {
			outcome = "denied"
			reason = stepUpChallengeDenialReasonCode(StepUpChallengeProblemFromError(err).Code)
			recordAuthMetric("auth_step_up_denied_total", map[string]string{
				"action_key":  firstNonEmpty(strings.TrimSpace(result.ActionKey), "unknown"),
				"reason_code": authTelemetryReasonCode(reason),
			})
		}
		actionKey := firstNonEmpty(strings.TrimSpace(result.ActionKey), "unknown")
		event := authTelemetryEvent(string(EventAuthStepUpProofVerified), request.RequestID, outcome, reason, started)
		event.ActionKey = actionKey
		emitAuthOperationalTelemetryFromContext(ctx, event, AuthTelemetryMetric{}, AuthTelemetrySpan{
			Name: "auth.step_up.proof.verify",
			Attributes: map[string]string{
				"request_id":      firstNonEmpty(request.RequestID, "unavailable"),
				"action_key":      actionKey,
				"outcome":         authTelemetryOutcome(outcome),
				"assurance_level": "unknown",
				"reason_code":     authTelemetryReasonCode(reason),
			},
		})
		if err == nil {
			recordAuthTraceSpanFromContext(ctx, "auth.step_up.token.issue", request.RequestID, map[string]string{
				"action_key":      actionKey,
				"outcome":         "issued",
				"assurance_level": "unknown",
			})
		}
	}()
	if s == nil {
		return StepUpChallengeVerifyResponse{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("step-up challenge service unavailable"))
	}
	if request.WebSocketCredential {
		return StepUpChallengeVerifyResponse{}, StepUpChallengeProblem(CodeIdentitySessionInvalid, 0, errors.New("websocket-only credentials cannot verify step-up proof"))
	}
	if err := validateStepUpChallengeVerifyRequest(request); err != nil {
		return StepUpChallengeVerifyResponse{}, StepUpChallengeProblem("request.validation_failed", 0, err)
	}
	authenticated, err := s.authenticate(ctx, stepUpChallengeRequestFromVerify(request))
	if err != nil {
		return StepUpChallengeVerifyResponse{}, normalizeStepUpChallengeError(err, CodeIdentityAdapterUnavailable)
	}
	if !authenticated.Decision.Allowed {
		return StepUpChallengeVerifyResponse{}, StepUpChallengeProblem(stepUpChallengeCodeFromAuthorizationDecision(authenticated.Decision), 0, errors.New("identity context denied"))
	}
	body := requestBodyOrMarshal(request.Body, request)
	begin, err := s.beginProofVerifyIdempotency(ctx, request, authenticated.Context, authenticated.Evidence, body)
	if err != nil {
		return StepUpChallengeVerifyResponse{}, err
	}
	switch begin.Outcome {
	case idempotency.BeginReplay:
		if err := replayedStepUpChallengeProblem(begin.Record); err != nil {
			return StepUpChallengeVerifyResponse{Replayed: true}, err
		}
		return s.replayStepUpChallengeVerify(ctx, request, authenticated.Context, begin.Record.ResponseBody)
	case idempotency.BeginStarted:
	default:
		return StepUpChallengeVerifyResponse{}, StepUpChallengeProblem(stepUpChallengeCodeFromIdempotency(begin.Outcome), stepUpChallengeRetryAfterFromIdempotency(begin.Outcome), errors.New(begin.Outcome))
	}
	response, err := s.verifyStartedStepUpChallenge(ctx, request, authenticated.Context, authenticated.Evidence)
	if err != nil {
		return StepUpChallengeVerifyResponse{}, s.recordStepUpProofVerifyDenial(ctx, request, authenticated.Context, err)
	}
	return response, nil
}

func (s *StepUpChallengeService) verifyStartedStepUpChallenge(ctx context.Context, request StepUpChallengeVerifyRequest, authContext AuthContext, evidence KratosEvidence) (StepUpChallengeVerifyResponse, error) {
	store := s.proofVerifyStore()
	if store == nil {
		return StepUpChallengeVerifyResponse{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("step-up token store unavailable"))
	}
	challenge, err := store.LoadStepUpChallengeForVerify(ctx, StepUpChallengeVerifyLookup{
		TenantID:    challengeIdempotencyTenant(authContext),
		ChallengeID: request.ChallengeID,
		RequestID:   request.RequestID,
		ActorID:     authContext.ActorID,
	})
	if err != nil {
		if errors.Is(err, ErrStepUpChallengeNotFound) {
			return StepUpChallengeVerifyResponse{}, StepUpChallengeProblem(CodeStepUpProofInvalid, 0, err)
		}
		return StepUpChallengeVerifyResponse{}, normalizeStepUpChallengeError(err, CodeProviderUnavailableFailClosed)
	}
	if err := validateChallengeForProofVerify(challenge, authContext, s.now()); err != nil {
		return StepUpChallengeVerifyResponse{}, withStepUpProofVerifyDenialContext(err, challenge, request.ProofMethod)
	}
	action, decision, err := s.lookupAction(ctx, challenge.ActionKey, authContext.ActorType)
	if err != nil {
		return StepUpChallengeVerifyResponse{}, withStepUpProofVerifyDenialContext(StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, err), challenge, request.ProofMethod)
	}
	if !decision.Allowed {
		return StepUpChallengeVerifyResponse{}, withStepUpProofVerifyDenialContext(StepUpChallengeProblem(stepUpChallengeCodeFromAuthorizationDecision(decision), 0, errors.New("step-up action denied")), challenge, request.ProofMethod)
	}
	if action.Capability != challenge.Capability || action.RegistryVersion != challenge.RegistryVersion {
		return StepUpChallengeVerifyResponse{}, withStepUpProofVerifyDenialContext(StepUpChallengeProblem(CodeStepUpProofInvalid, 0, errors.New("step-up challenge registry snapshot mismatch")), challenge, request.ProofMethod)
	}
	if action.TargetBinding != TargetBindingCase && !authContext.Capabilities.HasExactCapability(action.Capability) {
		return StepUpChallengeVerifyResponse{}, withStepUpProofVerifyDenialContext(StepUpChallengeProblem(CodeCapabilityDenied, 0, errors.New("step-up action capability denied")), challenge, request.ProofMethod)
	}
	method := ProofMethod(strings.TrimSpace(request.ProofMethod))
	requiredMethods := requiredProofMethods(action.ProofPolicy, authContext.ActorType)
	if !proofMethodAllowedForVerify(method, requiredMethods) {
		if method == ProofMethodPassword {
			return StepUpChallengeVerifyResponse{}, withStepUpProofVerifyDenialContext(StepUpChallengeProblem(CodeStepUpFreshProofRequired, 0, errors.New("base session proof cannot issue step-up token")), challenge, request.ProofMethod)
		}
		return StepUpChallengeVerifyResponse{}, withStepUpProofVerifyDenialContext(StepUpChallengeProblem(CodeStepUpProofInvalid, 0, errors.New("step-up proof method does not satisfy policy")), challenge, request.ProofMethod)
	}
	nonceMatch, err := VerifyNonceHash(ctx, s.PepperProvider, challenge.ID, request.ChallengeNonce, challenge.ChallengeNonceHash)
	if err != nil || !nonceMatch {
		return StepUpChallengeVerifyResponse{}, withStepUpProofVerifyDenialContext(StepUpChallengeProblem(CodeStepUpNonceMismatch, 0, errors.New("step-up challenge nonce mismatch")), challenge, request.ProofMethod)
	}
	riskDecision, err := s.recheckRiskForProofVerify(ctx, request, action, authContext, challenge)
	if err != nil {
		return StepUpChallengeVerifyResponse{}, withStepUpProofVerifyDenialContext(err, challenge, request.ProofMethod)
	}
	if !riskDecision.Allowed {
		return StepUpChallengeVerifyResponse{}, withStepUpProofVerifyDenialContext(StepUpChallengeProblem(firstNonEmpty(riskDecision.Code, CodeProviderUnavailableFailClosed), 0, errors.New("step-up challenge risk denied")), challenge, request.ProofMethod)
	}
	proof, err := s.verifyFreshProofEvidence(ctx, request, authContext, evidence, challenge, action, requiredMethods)
	if err != nil {
		return StepUpChallengeVerifyResponse{}, withStepUpProofVerifyDenialContext(err, challenge, request.ProofMethod)
	}
	response, err := s.issueStepUpToken(ctx, request, authContext, challenge, action, proof)
	if err != nil {
		return StepUpChallengeVerifyResponse{}, withStepUpProofVerifyDenialContext(err, challenge, request.ProofMethod)
	}
	return response, nil
}

func (s *StepUpChallengeService) verifyFreshProofEvidence(ctx context.Context, request StepUpChallengeVerifyRequest, authContext AuthContext, evidence KratosEvidence, challenge StepUpChallengeRecord, action StepUpAction, requiredMethods []string) (StepUpProofEvidenceResult, error) {
	if strings.TrimSpace(request.ProofEvidenceRef) == "" {
		return StepUpProofEvidenceResult{}, StepUpChallengeProblem(CodeStepUpFreshProofRequired, 0, errors.New("step-up proof evidence reference is required"))
	}
	if s.ProofEvidenceVerifier == nil {
		return StepUpProofEvidenceResult{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("step-up proof verifier unavailable"))
	}
	result, err := s.ProofEvidenceVerifier.VerifyStepUpProofEvidence(ctx, StepUpProofEvidenceRequest{
		ChallengeID:        challenge.ID,
		ActorID:            authContext.ActorID,
		ActorType:          authContext.ActorType,
		TenantID:           authContext.TenantID,
		SessionID:          authContext.SessionID,
		DeviceBindingID:    authContext.DeviceBindingID,
		ProofMethod:        ProofMethod(strings.TrimSpace(request.ProofMethod)),
		ProofEvidenceRef:   strings.TrimSpace(request.ProofEvidenceRef),
		RequestID:          request.RequestID,
		ChallengeCreatedAt: challenge.CreatedAt,
		ChallengeExpiresAt: challenge.ExpiresAt,
		RequiredMethods:    append([]string(nil), requiredMethods...),
		Policy:             action.ProofPolicy,
		CurrentEvidence:    evidence,
	})
	if err != nil {
		return StepUpProofEvidenceResult{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, err)
	}
	if !result.Verified {
		return StepUpProofEvidenceResult{}, StepUpChallengeProblem(firstNonEmpty(result.Code, CodeStepUpFreshProofRequired), 0, errors.New("step-up proof not verified"))
	}
	if result.Method != "" && result.Method != ProofMethod(strings.TrimSpace(request.ProofMethod)) {
		return StepUpProofEvidenceResult{}, StepUpChallengeProblem(CodeStepUpProofInvalid, 0, errors.New("step-up proof method mismatch"))
	}
	completedAt := result.CompletedAt.UTC()
	if completedAt.IsZero() || !completedAt.After(challenge.CreatedAt.UTC()) || completedAt.After(challenge.ExpiresAt.UTC()) {
		return StepUpProofEvidenceResult{}, StepUpChallengeProblem(CodeStepUpFreshProofRequired, 0, errors.New("step-up proof is not fresh for challenge"))
	}
	return result, nil
}

func (s *StepUpChallengeService) recheckRiskForProofVerify(ctx context.Context, request StepUpChallengeVerifyRequest, action StepUpAction, authContext AuthContext, challenge StepUpChallengeRecord) (StepUpChallengeRiskDecision, error) {
	if s.RiskChecker == nil {
		return StepUpChallengeRiskDecision{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("step-up challenge risk checker unavailable"))
	}
	decision, err := s.RiskChecker.EvaluateStepUpChallengeRisk(ctx, StepUpChallengeRiskInput{
		ActionKey:       action.ActionKey,
		ActorID:         authContext.ActorID,
		ActorType:       authContext.ActorType,
		TenantID:        strings.TrimSpace(challenge.TenantID),
		SessionID:       authContext.SessionID,
		DeviceBindingID: authContext.DeviceBindingID,
		TargetType:      challenge.TargetType,
		TargetID:        challenge.TargetID,
		TargetHash:      challenge.TargetHash,
		CaseID:          challenge.CaseID,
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

func (s *StepUpChallengeService) issueStepUpToken(ctx context.Context, request StepUpChallengeVerifyRequest, authContext AuthContext, challenge StepUpChallengeRecord, action StepUpAction, proof StepUpProofEvidenceResult) (StepUpChallengeVerifyResponse, error) {
	store := s.proofVerifyStore()
	if store == nil || s.TokenSigner == nil || s.IdempotencyStore == nil || !s.ReferenceHasher.Available() {
		return StepUpChallengeVerifyResponse{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("step-up token issuer unavailable"))
	}
	transactionSigner, ok := s.TokenSigner.(stepUpTransactionBoundTokenIssuer)
	if !ok {
		return StepUpChallengeVerifyResponse{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("transaction-bound step-up token issuer unavailable"))
	}
	now := s.now().UTC()
	jti := s.stepUpTokenJTI(request, authContext, challenge.ID)
	jtiHash, err := digestBytesFromReference(s.ReferenceHasher.reference("step_up_token_jti", jti))
	if err != nil {
		return StepUpChallengeVerifyResponse{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, err)
	}
	expiresAt := challenge.ExpiresAt.UTC()
	issueInput := StepUpTokenIssueInput{
		JTI:                      jti,
		ChallengeID:              challenge.ID,
		SessionID:                authContext.SessionID,
		DeviceBindingID:          authContext.DeviceBindingID,
		TenantID:                 challenge.TenantID,
		ActionKey:                action.ActionKey,
		Capability:               action.Capability,
		TargetHash:               challenge.TargetHash,
		NonceHash:                challenge.ChallengeNonceHash,
		RegistryVersion:          action.RegistryVersion,
		TTLSeconds:               action.TTLSeconds,
		ChallengeDurablyStored:   true,
		ProofVerifiedAt:          proof.CompletedAt.UTC(),
		TokenRowDurablyStored:    false,
		IssuedAt:                 now,
		ExpiresAt:                expiresAt,
		ChallengeNonceHash:       challenge.ChallengeNonceHash,
		ChallengeTargetHash:      challenge.TargetHash,
		ChallengeRegistryVersion: challenge.RegistryVersion,
	}
	response := StepUpChallengeVerifyResponse{
		ActionKey:        action.ActionKey,
		ExpiresInSeconds: int(expiresAt.Sub(now).Seconds()),
		TokenClaims: StepUpTokenPublicClaims{
			Audience:   StepUpTokenAudience,
			Capability: action.Capability,
			TargetHash: challenge.TargetHash,
			NonceHash:  challenge.ChallengeNonceHash,
		},
	}
	completionTenantID := challengeIdempotencyTenant(authContext)
	completion := StepUpChallengeIdempotencyCompletion{
		TenantID:  completionTenantID,
		Scope:     DefaultStepUpProofVerifyIdempotencyScope,
		Key:       request.IdempotencyKey,
		RequestID: request.RequestID,
		ActorID:   authContext.ActorID,
	}
	event, err := NewSecurityEvent(EventAuthStepUpProofVerified, SecurityEventInput{
		EventID:                  s.newEventID(),
		TenantID:                 challenge.TenantID,
		ActorID:                  authContext.ActorID,
		SessionID:                authContext.SessionID,
		DeviceBindingID:          authContext.DeviceBindingID,
		ActionKey:                action.ActionKey,
		TargetHash:               challenge.TargetHash,
		CaseID:                   challenge.CaseID,
		RequestID:                request.RequestID,
		IdempotencyRecordRefHash: idempotencyRecordRefDigest(completionTenantID, DefaultStepUpProofVerifyIdempotencyScope, request.IdempotencyKey),
		Result:                   "verified",
		ReasonCode:               "none",
		RiskLevel:                "low",
		CreatedAt:                now,
		Payload: map[string]any{
			"challenge_id":      challenge.ID,
			"action_key":        action.ActionKey,
			"capability":        action.Capability,
			"nonce_hash_prefix": nonceHashPrefix(challenge.ChallengeNonceHash),
			"proof_method":      string(proof.Method),
			"outcome":           "verified",
			"expires_at":        expiresAt.Format(time.RFC3339),
		},
	})
	if err != nil {
		return StepUpChallengeVerifyResponse{}, StepUpChallengeProblem("auth.audit_unavailable", 0, err)
	}
	if err := ValidateStateTransition(StateMachineStepUpChallengeToken, ChallengeStatusProofPending, ChallengeStatusProofVerified, StateTransitionGuardData{
		ChallengeCreatedAt: challenge.CreatedAt,
		ChallengeExpiresAt: challenge.ExpiresAt,
		ProofVerifiedAt:    proof.CompletedAt.UTC(),
		NonceMatches:       true,
	}); err != nil {
		return StepUpChallengeVerifyResponse{}, StepUpChallengeProblem(CodeStepUpProofInvalid, 0, err)
	}
	issue := StepUpTokenIssueRecord{
		JTIHash:            jtiHash,
		ChallengeID:        challenge.ID,
		ActionKey:          action.ActionKey,
		Capability:         action.Capability,
		RegistryVersion:    action.RegistryVersion,
		SessionID:          authContext.SessionID,
		DeviceBindingID:    authContext.DeviceBindingID,
		TenantID:           challenge.TenantID,
		TargetHash:         challenge.TargetHash,
		ChallengeNonceHash: challenge.ChallengeNonceHash,
		Status:             StepUpTokenStatusIssued,
		IssuedAt:           now,
		ExpiresAt:          expiresAt,
		RequestID:          request.RequestID,
		ActorID:            authContext.ActorID,
		ProofVerifiedAt:    proof.CompletedAt.UTC(),
	}
	signed, err := store.RecordStepUpTokenIssue(ctx, issue, event, func(ctx context.Context, stagingProof stepUpTokenRowStagingProof) (SignedStepUpToken, StepUpChallengeIdempotencyCompletion, error) {
		signed, err := transactionSigner.SignTransactionBound(ctx, issueInput, jtiHash, stagingProof)
		if err != nil {
			return SignedStepUpToken{}, StepUpChallengeIdempotencyCompletion{}, err
		}
		replayDescriptor := stepUpTokenReplayDescriptor{
			ReplayType:       "proof_verify_replay.v1",
			SigningConfirmed: true,
			SignedAt:         now,
			ChallengeID:      challenge.ID,
			ActionKey:        action.ActionKey,
			RegistryVersion:  action.RegistryVersion,
			IssuedAt:         now,
			ProofVerifiedAt:  proof.CompletedAt.UTC(),
			ExpiresAt:        expiresAt,
			ExpiresInSeconds: response.ExpiresInSeconds,
			TokenClaims:      response.TokenClaims,
		}
		body, err := json.Marshal(replayDescriptor)
		if err != nil {
			return SignedStepUpToken{}, StepUpChallengeIdempotencyCompletion{}, err
		}
		completion.Status = http.StatusOK
		completion.Body = body
		return signed, completion, nil
	})
	if err != nil {
		return StepUpChallengeVerifyResponse{}, normalizeStepUpChallengeError(err, CodeProviderUnavailableFailClosed)
	}
	response.StepUpToken = signed.Compact
	return response, nil
}

func (s *StepUpChallengeService) replayStepUpChallengeVerify(ctx context.Context, request StepUpChallengeVerifyRequest, authContext AuthContext, body []byte) (StepUpChallengeVerifyResponse, error) {
	if s == nil || s.TokenSigner == nil || !s.ReferenceHasher.Available() {
		return StepUpChallengeVerifyResponse{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("step-up token replay unavailable"))
	}
	var descriptor stepUpTokenReplayDescriptor
	if err := json.Unmarshal(body, &descriptor); err != nil {
		return StepUpChallengeVerifyResponse{}, StepUpChallengeProblem("system.internal", 0, err)
	}
	if descriptor.ReplayType != "proof_verify_replay.v1" ||
		!descriptor.SigningConfirmed ||
		descriptor.SignedAt.IsZero() ||
		descriptor.ChallengeID != request.ChallengeID ||
		descriptor.ActionKey == "" ||
		descriptor.RegistryVersion < 1 ||
		descriptor.IssuedAt.IsZero() ||
		descriptor.ProofVerifiedAt.IsZero() ||
		descriptor.ExpiresAt.IsZero() {
		return StepUpChallengeVerifyResponse{}, StepUpChallengeProblem(CodeStepUpProofInvalid, 0, errors.New("step-up token replay descriptor invalid"))
	}
	jti := s.stepUpTokenJTI(request, authContext, descriptor.ChallengeID)
	ttlSeconds := int(descriptor.ExpiresAt.UTC().Sub(descriptor.IssuedAt.UTC()).Seconds())
	signed, err := s.TokenSigner.Sign(ctx, StepUpTokenIssueInput{
		JTI:                      jti,
		ChallengeID:              descriptor.ChallengeID,
		SessionID:                authContext.SessionID,
		DeviceBindingID:          authContext.DeviceBindingID,
		TenantID:                 strings.TrimSpace(authContext.TenantID),
		ActionKey:                descriptor.ActionKey,
		Capability:               descriptor.TokenClaims.Capability,
		TargetHash:               descriptor.TokenClaims.TargetHash,
		NonceHash:                descriptor.TokenClaims.NonceHash,
		RegistryVersion:          descriptor.RegistryVersion,
		TTLSeconds:               ttlSeconds,
		ChallengeDurablyStored:   true,
		ProofVerifiedAt:          descriptor.ProofVerifiedAt.UTC(),
		TokenRowDurablyStored:    true,
		IssuedAt:                 descriptor.IssuedAt.UTC(),
		ExpiresAt:                descriptor.ExpiresAt.UTC(),
		ChallengeNonceHash:       descriptor.TokenClaims.NonceHash,
		ChallengeTargetHash:      descriptor.TokenClaims.TargetHash,
		ChallengeRegistryVersion: descriptor.RegistryVersion,
	})
	if err != nil {
		return StepUpChallengeVerifyResponse{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, err)
	}
	return StepUpChallengeVerifyResponse{
		StepUpToken:      signed.Compact,
		ActionKey:        descriptor.ActionKey,
		ExpiresInSeconds: descriptor.ExpiresInSeconds,
		TokenClaims:      descriptor.TokenClaims,
		Replayed:         true,
	}, nil
}

func (s *StepUpChallengeService) beginProofVerifyIdempotency(ctx context.Context, request StepUpChallengeVerifyRequest, authContext AuthContext, evidence KratosEvidence, body []byte) (idempotency.BeginResult, error) {
	if s.IdempotencyStore == nil {
		return idempotency.BeginResult{}, StepUpChallengeProblem(CodeIdentityAdapterUnavailable, 0, errors.New("idempotency store unavailable"))
	}
	path := firstNonEmpty(request.Path, DefaultStepUpChallengePath+"/"+request.ChallengeID+"/verify")
	requestHash, err := idempotency.CanonicalRequestHash(idempotency.HashInput{
		Method:             firstNonEmpty(request.Method, http.MethodPost),
		Path:               path,
		RawQuery:           request.RawQuery,
		Body:               body,
		ActorID:            authContext.ActorID,
		ActorType:          string(authContext.ActorType),
		TenantID:           challengeIdempotencyTenant(authContext),
		Scope:              DefaultStepUpProofVerifyIdempotencyScope,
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
		Scope:       DefaultStepUpProofVerifyIdempotencyScope,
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

func (s *StepUpChallengeService) recordStepUpProofVerifyDenial(ctx context.Context, request StepUpChallengeVerifyRequest, authContext AuthContext, original error) error {
	problemInfo := StepUpChallengeProblemFromError(original)
	if problemInfo.Code == "" || problemInfo.Code == "auth.audit_unavailable" {
		return original
	}
	store := s.proofVerifyStore()
	if store == nil {
		return StepUpChallengeProblem("auth.audit_unavailable", 0, audit.ErrAuditWriteFailed)
	}
	reasonCode := stepUpChallengeDenialReasonCode(problemInfo.Code)
	completionTenantID := challengeIdempotencyTenant(authContext)
	denialContext := stepUpProofVerifyDenialAuditContextFromError(original)
	event, err := NewSecurityEvent(EventAuthStepUpDenied, SecurityEventInput{
		EventID:                  s.newEventID(),
		TenantID:                 strings.TrimSpace(authContext.TenantID),
		ActorID:                  authContext.ActorID,
		SessionID:                authContext.SessionID,
		DeviceBindingID:          authContext.DeviceBindingID,
		ActionKey:                denialContext.ActionKey,
		RequestID:                request.RequestID,
		IdempotencyRecordRefHash: idempotencyRecordRefDigest(completionTenantID, DefaultStepUpProofVerifyIdempotencyScope, request.IdempotencyKey),
		Result:                   "denied",
		ReasonCode:               reasonCode,
		RiskLevel:                stepUpChallengeDenialRiskLevel(reasonCode),
		CreatedAt:                s.now(),
		Payload: map[string]any{
			"challenge_id":      firstNonEmpty(denialContext.ChallengeID, strings.TrimSpace(request.ChallengeID), "unavailable"),
			"action_key":        denialContext.ActionKey,
			"reason_code":       reasonCode,
			"nonce_hash_prefix": denialContext.NonceHashPrefix,
			"proof_method":      firstNonEmpty(denialContext.ProofMethod, safeProofMethodForAudit(request.ProofMethod)),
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
		TenantID:  completionTenantID,
		Scope:     DefaultStepUpProofVerifyIdempotencyScope,
		Key:       request.IdempotencyKey,
		Status:    problem.Status,
		Body:      body,
		RequestID: request.RequestID,
		ActorID:   authContext.ActorID,
	}
	if err := store.RecordStepUpProofVerifyDenial(ctx, completionTenantID, firstNonEmpty(denialContext.ChallengeID, request.ChallengeID), event, completion); err != nil {
		return normalizeStepUpChallengeError(err, "auth.audit_unavailable")
	}
	return original
}

func validateStepUpChallengeVerifyRequest(request StepUpChallengeVerifyRequest) error {
	challengeID := strings.TrimSpace(request.ChallengeID)
	if challengeID == "" {
		return errors.New("challenge_id is required")
	}
	if !uuidStringPattern.MatchString(challengeID) {
		return errors.New("challenge_id is invalid")
	}
	proofMethod := strings.TrimSpace(request.ProofMethod)
	if proofMethod == "" {
		return errors.New("proof_method is required")
	}
	if !proofMethodKnownForVerify(proofMethod) {
		return errors.New("proof_method is invalid")
	}
	if strings.TrimSpace(request.ChallengeNonce) == "" {
		return errors.New("challenge_nonce is required")
	}
	return nil
}

type stepUpProofVerifyDenialAuditContext struct {
	ChallengeID     string
	ActionKey       string
	NonceHashPrefix string
	ProofMethod     string
}

type stepUpProofVerifyDenialContextError struct {
	err     error
	context stepUpProofVerifyDenialAuditContext
}

func (e stepUpProofVerifyDenialContextError) Error() string {
	if e.err != nil {
		return e.err.Error()
	}
	return "step-up proof verify denied"
}

func (e stepUpProofVerifyDenialContextError) Unwrap() error {
	return e.err
}

func withStepUpProofVerifyDenialContext(err error, challenge StepUpChallengeRecord, proofMethod string) error {
	if err == nil {
		return nil
	}
	return stepUpProofVerifyDenialContextError{
		err: err,
		context: stepUpProofVerifyDenialAuditContext{
			ChallengeID:     strings.TrimSpace(challenge.ID),
			ActionKey:       firstNonEmpty(strings.TrimSpace(challenge.ActionKey), "unavailable"),
			NonceHashPrefix: nonceHashPrefix(challenge.ChallengeNonceHash),
			ProofMethod:     safeProofMethodForAudit(proofMethod),
		},
	}
}

func stepUpProofVerifyDenialAuditContextFromError(err error) stepUpProofVerifyDenialAuditContext {
	context := stepUpProofVerifyDenialAuditContext{
		ActionKey:       "unavailable",
		NonceHashPrefix: "unavailable",
		ProofMethod:     "unavailable",
	}
	var wrapped stepUpProofVerifyDenialContextError
	if errors.As(err, &wrapped) {
		if strings.TrimSpace(wrapped.context.ChallengeID) != "" {
			context.ChallengeID = wrapped.context.ChallengeID
		}
		context.ActionKey = firstNonEmpty(wrapped.context.ActionKey, context.ActionKey)
		context.NonceHashPrefix = firstNonEmpty(wrapped.context.NonceHashPrefix, context.NonceHashPrefix)
		context.ProofMethod = firstNonEmpty(wrapped.context.ProofMethod, context.ProofMethod)
	}
	return context
}

func proofMethodKnownForVerify(value string) bool {
	switch strings.TrimSpace(value) {
	case string(ProofMethodPassword), string(ProofMethodOTP), string(ProofMethodTOTP), string(ProofMethodPasskey), string(ProofMethodWebAuthn), "two_person":
		return true
	default:
		return false
	}
}

func safeProofMethodForAudit(value string) string {
	if proofMethodKnownForVerify(value) {
		return strings.TrimSpace(value)
	}
	return "unavailable"
}

func validateChallengeForProofVerify(challenge StepUpChallengeRecord, authContext AuthContext, now time.Time) error {
	if challenge.ID == "" {
		return StepUpChallengeProblem(CodeStepUpProofInvalid, 0, ErrStepUpChallengeNotFound)
	}
	if challenge.Status != ChallengeStatusProofPending {
		return StepUpChallengeProblem(CodeStepUpProofInvalid, 0, errors.New("step-up challenge is not pending proof"))
	}
	if challenge.ProofAttemptCount >= 5 {
		return StepUpChallengeProblem(CodeStepUpProofInvalid, 0, errors.New("step-up challenge proof attempts exhausted"))
	}
	if !now.UTC().Before(challenge.ExpiresAt.UTC()) {
		return StepUpChallengeProblem(CodeStepUpProofInvalid, 0, errors.New("step-up challenge expired"))
	}
	if challenge.ActorID != authContext.ActorID ||
		challenge.SessionID != authContext.SessionID ||
		challenge.DeviceBindingID != authContext.DeviceBindingID ||
		strings.TrimSpace(challenge.TenantID) != strings.TrimSpace(authContext.TenantID) {
		return StepUpChallengeProblem(CodeStepUpProofInvalid, 0, errors.New("step-up challenge is not bound to current session"))
	}
	return nil
}

func stepUpChallengeRequestFromVerify(request StepUpChallengeVerifyRequest) StepUpChallengeRequest {
	return StepUpChallengeRequest{
		Method:             firstNonEmpty(request.Method, http.MethodPost),
		Path:               firstNonEmpty(request.Path, DefaultStepUpChallengePath+"/"+request.ChallengeID+"/verify"),
		RawQuery:           request.RawQuery,
		Body:               requestBodyOrMarshal(request.Body, request),
		RequestID:          request.RequestID,
		CorrelationID:      request.CorrelationID,
		ClientOperationID:  request.ClientOperationID,
		IdempotencyKey:     request.IdempotencyKey,
		RawSessionEvidence: request.RawSessionEvidence,
		DeviceBindingProof: request.DeviceBindingProof,
	}
}

func (s *StepUpChallengeService) proofVerifyStore() StepUpTokenIssueStore {
	if s == nil {
		return nil
	}
	if s.TokenStore != nil {
		return s.TokenStore
	}
	if typed, ok := s.Store.(StepUpTokenIssueStore); ok {
		return typed
	}
	return nil
}

func (s *StepUpChallengeService) newTokenJTI() string {
	if s != nil && s.NewTokenJTI != nil {
		return s.NewTokenJTI()
	}
	return uuidV4String(nil)
}

func (s *StepUpChallengeService) stepUpTokenJTI(request StepUpChallengeVerifyRequest, authContext AuthContext, challengeID string) string {
	material := strings.Join([]string{
		strings.TrimSpace(challengeID),
		DefaultStepUpProofVerifyIdempotencyScope,
		strings.TrimSpace(request.IdempotencyKey),
		strings.TrimSpace(authContext.ActorID),
		strings.TrimSpace(authContext.TenantID),
		strings.TrimSpace(authContext.SessionID),
		strings.TrimSpace(authContext.DeviceBindingID),
	}, "\x00")
	digest, err := digestBytesFromReference(s.ReferenceHasher.reference("step_up_token_jti_material", material))
	if err != nil {
		return ""
	}
	return "stj_" + base64.RawURLEncoding.EncodeToString(digest)
}

func proofMethodAllowedForVerify(method ProofMethod, allowed []string) bool {
	for _, candidate := range allowed {
		if strings.TrimSpace(candidate) == string(method) {
			return true
		}
	}
	return false
}

type CurrentSessionProofEvidenceVerifier struct{}

func (CurrentSessionProofEvidenceVerifier) VerifyStepUpProofEvidence(_ context.Context, request StepUpProofEvidenceRequest) (StepUpProofEvidenceResult, error) {
	if strings.TrimSpace(request.ProofEvidenceRef) == "" {
		return StepUpProofEvidenceResult{Verified: false, Code: CodeStepUpFreshProofRequired}, nil
	}
	if strings.TrimSpace(request.ProofEvidenceRef) != CurrentSessionProofEvidenceRef(request) {
		return StepUpProofEvidenceResult{Verified: false, Code: CodeStepUpProofInvalid}, nil
	}
	if !proofMethodInEvidence(request.ProofMethod, request.CurrentEvidence.ActiveMethods) {
		return StepUpProofEvidenceResult{Verified: false, Code: CodeStepUpProofInvalid}, nil
	}
	completedAt := request.CurrentEvidence.AuthenticatedAt.UTC()
	if completedAt.IsZero() || !completedAt.After(request.ChallengeCreatedAt.UTC()) || completedAt.After(request.ChallengeExpiresAt.UTC()) {
		return StepUpProofEvidenceResult{Verified: false, Code: CodeStepUpFreshProofRequired}, nil
	}
	return StepUpProofEvidenceResult{
		Verified:            true,
		Method:              request.ProofMethod,
		CompletedAt:         completedAt,
		SafeEvidenceRefHash: audit.HashValue("step_up_proof_evidence_ref", request.ProofEvidenceRef),
	}, nil
}

func proofMethodInEvidence(method ProofMethod, methods []ProofMethod) bool {
	for _, candidate := range methods {
		if candidate == method {
			return true
		}
	}
	return false
}

func CurrentSessionProofEvidenceRef(request StepUpProofEvidenceRequest) string {
	completedAt := request.CurrentEvidence.AuthenticatedAt.UTC().Format(time.RFC3339Nano)
	material := strings.Join([]string{
		strings.TrimSpace(request.ChallengeID),
		strings.TrimSpace(request.ActorID),
		strings.TrimSpace(request.TenantID),
		strings.TrimSpace(request.SessionID),
		strings.TrimSpace(request.DeviceBindingID),
		string(request.ProofMethod),
		completedAt,
	}, "\x00")
	return audit.HashValue("step_up_current_session_proof", material)
}

type CompositeStepUpProofEvidenceVerifier struct {
	Verifiers []StepUpProofEvidenceVerifier
}

func (v CompositeStepUpProofEvidenceVerifier) VerifyStepUpProofEvidence(ctx context.Context, request StepUpProofEvidenceRequest) (StepUpProofEvidenceResult, error) {
	var firstDenial StepUpProofEvidenceResult
	for _, verifier := range v.Verifiers {
		if verifier == nil {
			continue
		}
		result, err := verifier.VerifyStepUpProofEvidence(ctx, request)
		if err != nil {
			return StepUpProofEvidenceResult{}, err
		}
		if result.Verified {
			return result, nil
		}
		if firstDenial.Code == "" {
			firstDenial = result
		}
	}
	if firstDenial.Code != "" {
		return firstDenial, nil
	}
	return StepUpProofEvidenceResult{Verified: false, Code: CodeStepUpFreshProofRequired}, nil
}

type OTPVerifiedHandoffProofEvidenceVerifier struct {
	ReferenceHasher ReferenceHasher
	Store           OTPVerifiedHandoffProofStore
	Now             func() time.Time
}

func (v OTPVerifiedHandoffProofEvidenceVerifier) VerifyStepUpProofEvidence(ctx context.Context, request StepUpProofEvidenceRequest) (StepUpProofEvidenceResult, error) {
	if request.ProofMethod != ProofMethodOTP {
		return StepUpProofEvidenceResult{Verified: false, Code: CodeStepUpProofInvalid}, nil
	}
	if strings.TrimSpace(request.ProofEvidenceRef) == "" {
		return StepUpProofEvidenceResult{Verified: false, Code: CodeStepUpFreshProofRequired}, nil
	}
	if !v.ReferenceHasher.Available() || v.Store == nil {
		return StepUpProofEvidenceResult{}, errors.New("OTP verified handoff verifier unavailable")
	}
	proofFlowRefHash, err := decodeHMACReference(v.ReferenceHasher.reference("proof_flow_ref", request.ProofEvidenceRef))
	if err != nil {
		return StepUpProofEvidenceResult{Verified: false, Code: CodeStepUpProofInvalid}, nil
	}
	record, err := v.Store.LoadOTPVerifiedHandoffProof(ctx, proofFlowRefHash)
	if errors.Is(err, ErrOTPVerifiedHandoffNotFound) {
		return StepUpProofEvidenceResult{Verified: false, Code: CodeStepUpProofInvalid}, nil
	}
	if err != nil {
		return StepUpProofEvidenceResult{}, err
	}
	if !record.matchesStepUpProofEvidenceRequest(request, v.now()) {
		return StepUpProofEvidenceResult{Verified: false, Code: CodeStepUpProofInvalid}, nil
	}
	return StepUpProofEvidenceResult{
		Verified:            true,
		Method:              ProofMethodOTP,
		CompletedAt:         record.VerifiedAt.UTC(),
		SafeEvidenceRefHash: audit.HashValue("step_up_proof_evidence_ref", request.ProofEvidenceRef),
	}, nil
}

func (v OTPVerifiedHandoffProofEvidenceVerifier) now() time.Time {
	if v.Now != nil {
		return v.Now().UTC()
	}
	return time.Now().UTC()
}

func (r OTPVerifiedHandoffProofRecord) matchesStepUpProofEvidenceRequest(request StepUpProofEvidenceRequest, now time.Time) bool {
	if r.Purpose != ProofPurposeStepUp ||
		r.ActorID != strings.TrimSpace(request.ActorID) ||
		r.ActorType != request.ActorType ||
		strings.TrimSpace(r.TenantID) != strings.TrimSpace(request.TenantID) ||
		r.SessionID != strings.TrimSpace(request.SessionID) ||
		r.DeviceBindingID != strings.TrimSpace(request.DeviceBindingID) {
		return false
	}
	verifiedAt := r.VerifiedAt.UTC()
	expiresAt := r.ExpiresAt.UTC()
	return !verifiedAt.IsZero() &&
		verifiedAt.After(request.ChallengeCreatedAt.UTC()) &&
		!verifiedAt.After(request.ChallengeExpiresAt.UTC()) &&
		!expiresAt.IsZero() &&
		now.UTC().Before(expiresAt)
}

func stepUpProofTenantForDB(tenantID string) string {
	if strings.TrimSpace(tenantID) == "" {
		return db.PlatformTenantID
	}
	return strings.TrimSpace(tenantID)
}
