package authstepup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"
)

const operatorOwnerCapability = "operator.owner"

type TOTPProvider interface {
	StartEnrollment(context.Context, string) (TOTPEnrollmentStartResponse, error)
	ConfirmEnrollment(context.Context, string, string, string) error
	ElevateToAAL2(context.Context, string, string) (string, error)
}

type TOTPService struct {
	Challenges *StepUpChallengeService
	Provider   TOTPProvider
}

type TOTPRequestContext struct {
	Method             string
	Path               string
	Body               []byte
	RequestID          string
	CorrelationID      string
	IdempotencyKey     string
	RawSessionEvidence string
	DeviceBindingProof string
}

type TOTPEnrollmentConfirmResponse struct {
	State string `json:"state"`
}

type TOTPEvidenceResponse struct {
	ProofMethod             string    `json:"proof_method"`
	ProofEvidenceRef        string    `json:"proof_evidence_ref"`
	RotatedSession          string    `json:"-"`
	RotatedSessionExpiresAt time.Time `json:"-"`
}

func (s *TOTPService) StartEnrollment(ctx context.Context, request TOTPRequestContext) (TOTPEnrollmentStartResponse, error) {
	authenticated, err := s.authenticate(ctx, request, request.RawSessionEvidence)
	if err != nil {
		return TOTPEnrollmentStartResponse{}, err
	}
	if !totpEnrollmentAllowed(authenticated.Context) {
		return TOTPEnrollmentStartResponse{}, StepUpChallengeProblem(CodeCapabilityDenied, 0, errors.New("TOTP enrollment capability denied"))
	}
	response, err := s.Provider.StartEnrollment(ctx, request.RawSessionEvidence)
	if err != nil {
		return TOTPEnrollmentStartResponse{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, err)
	}
	return response, nil
}

func (s *TOTPService) ConfirmEnrollment(
	ctx context.Context,
	request TOTPRequestContext,
	enrollmentID, code string,
) (TOTPEnrollmentConfirmResponse, error) {
	authenticated, err := s.authenticate(ctx, request, request.RawSessionEvidence)
	if err != nil {
		return TOTPEnrollmentConfirmResponse{}, err
	}
	if !totpEnrollmentAllowed(authenticated.Context) {
		return TOTPEnrollmentConfirmResponse{}, StepUpChallengeProblem(CodeCapabilityDenied, 0, errors.New("TOTP enrollment capability denied"))
	}
	if err := s.Provider.ConfirmEnrollment(ctx, request.RawSessionEvidence, enrollmentID, code); err != nil {
		return TOTPEnrollmentConfirmResponse{}, StepUpChallengeProblem(CodeStepUpProofInvalid, 0, err)
	}
	return TOTPEnrollmentConfirmResponse{State: "enrolled"}, nil
}

func (s *TOTPService) CreateEvidence(
	ctx context.Context,
	request TOTPRequestContext,
	challengeID, challengeNonce, code string,
) (TOTPEvidenceResponse, error) {
	authenticated, err := s.authenticate(ctx, request, request.RawSessionEvidence)
	if err != nil {
		return TOTPEvidenceResponse{}, err
	}
	store := s.Challenges.proofVerifyStore()
	if store == nil {
		return TOTPEvidenceResponse{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("step-up challenge store unavailable"))
	}
	challenge, err := store.LoadStepUpChallengeForVerify(ctx, StepUpChallengeVerifyLookup{
		TenantID:    challengeIdempotencyTenant(authenticated.Context),
		ChallengeID: strings.TrimSpace(challengeID),
		RequestID:   request.RequestID,
		ActorID:     authenticated.Context.ActorID,
	})
	if err != nil {
		return TOTPEvidenceResponse{}, StepUpChallengeProblem(CodeStepUpProofInvalid, 0, err)
	}
	if err := validateChallengeForProofVerify(challenge, authenticated.Context, s.Challenges.now()); err != nil {
		return TOTPEvidenceResponse{}, err
	}
	action, decision, err := s.Challenges.lookupAction(ctx, challenge.ActionKey, authenticated.Context.ActorType)
	if err != nil || !decision.Allowed {
		return TOTPEvidenceResponse{}, StepUpChallengeProblem(CodeStepUpProofInvalid, 0, errors.New("step-up action unavailable"))
	}
	if action.Capability != challenge.Capability ||
		action.RegistryVersion != challenge.RegistryVersion ||
		!authenticated.Context.Capabilities.HasExactCapability(action.Capability) ||
		!proofMethodAllowedForVerify(ProofMethodTOTP, requiredProofMethods(action.ProofPolicy, authenticated.Context.ActorType)) {
		return TOTPEvidenceResponse{}, StepUpChallengeProblem(CodeStepUpProofInvalid, 0, errors.New("TOTP does not satisfy challenge authority"))
	}
	nonceMatch, err := VerifyNonceHash(ctx, s.Challenges.PepperProvider, challenge.ID, challengeNonce, challenge.ChallengeNonceHash)
	if err != nil || !nonceMatch {
		return TOTPEvidenceResponse{}, StepUpChallengeProblem(CodeStepUpNonceMismatch, 0, errors.New("step-up challenge nonce mismatch"))
	}
	rotatedSession, err := s.Provider.ElevateToAAL2(ctx, request.RawSessionEvidence, code)
	if err != nil {
		return TOTPEvidenceResponse{}, StepUpChallengeProblem(CodeStepUpProofInvalid, 0, err)
	}
	rotatedRequest := request
	rotatedRequest.IdempotencyKey = rotatedAuthenticationIdempotencyKey(request.IdempotencyKey, challenge.ID)
	rotated, err := s.authenticate(ctx, rotatedRequest, "Bearer "+rotatedSession)
	if err != nil {
		return TOTPEvidenceResponse{}, err
	}
	now := s.Challenges.now()
	if rotated.Context.ActorID != authenticated.Context.ActorID ||
		rotated.Context.TenantID != authenticated.Context.TenantID ||
		rotated.Context.SessionID != authenticated.Context.SessionID ||
		rotated.Context.DeviceBindingID != authenticated.Context.DeviceBindingID ||
		!rotated.Evidence.ExpiresAt.After(now) ||
		!proofMethodInEvidence(ProofMethodTOTP, rotated.Evidence.ActiveMethods) {
		return TOTPEvidenceResponse{}, StepUpChallengeProblem(CodeStepUpProofInvalid, 0, errors.New("rotated TOTP session authority mismatch"))
	}
	proofRequest := StepUpProofEvidenceRequest{
		ChallengeID:        challenge.ID,
		ActorID:            rotated.Context.ActorID,
		ActorType:          rotated.Context.ActorType,
		TenantID:           rotated.Context.TenantID,
		SessionID:          rotated.Context.SessionID,
		DeviceBindingID:    rotated.Context.DeviceBindingID,
		ProofMethod:        ProofMethodTOTP,
		ChallengeCreatedAt: challenge.CreatedAt,
		ChallengeExpiresAt: challenge.ExpiresAt,
		CurrentEvidence:    rotated.Evidence,
	}
	verifier := CurrentSessionProofEvidenceVerifier{}
	proofRequest.ProofEvidenceRef = CurrentSessionProofEvidenceRef(proofRequest)
	verified, err := verifier.VerifyStepUpProofEvidence(ctx, proofRequest)
	if err != nil || !verified.Verified {
		return TOTPEvidenceResponse{}, StepUpChallengeProblem(CodeStepUpProofInvalid, 0, errors.New("fresh TOTP proof unavailable"))
	}
	return TOTPEvidenceResponse{
		ProofMethod:             string(ProofMethodTOTP),
		ProofEvidenceRef:        proofRequest.ProofEvidenceRef,
		RotatedSession:          rotatedSession,
		RotatedSessionExpiresAt: rotated.Evidence.ExpiresAt.UTC(),
	}, nil
}

func (s *TOTPService) authenticate(ctx context.Context, request TOTPRequestContext, evidence string) (StepUpChallengeAuthResult, error) {
	if s == nil || s.Challenges == nil || s.Provider == nil {
		return StepUpChallengeAuthResult{}, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("TOTP service unavailable"))
	}
	result, err := s.Challenges.authenticate(ctx, StepUpChallengeRequest{
		Method:             firstNonEmpty(request.Method, http.MethodPost),
		Path:               request.Path,
		Body:               request.Body,
		RequestID:          request.RequestID,
		CorrelationID:      request.CorrelationID,
		ClientOperationID:  request.RequestID,
		IdempotencyKey:     request.IdempotencyKey,
		RawSessionEvidence: evidence,
		DeviceBindingProof: request.DeviceBindingProof,
	})
	if err != nil {
		return StepUpChallengeAuthResult{}, normalizeStepUpChallengeError(err, CodeIdentityAdapterUnavailable)
	}
	if !result.Decision.Allowed {
		return StepUpChallengeAuthResult{}, StepUpChallengeProblem(stepUpChallengeCodeFromAuthorizationDecision(result.Decision), 0, errors.New("TOTP session denied"))
	}
	return result, nil
}

func totpEnrollmentAllowed(auth AuthContext) bool {
	return auth.ActorType == ActorTypeTenantMember &&
		strings.TrimSpace(auth.TenantID) != "" &&
		auth.Capabilities.HasExactCapability(operatorOwnerCapability)
}

func rotatedAuthenticationIdempotencyKey(requestKey, challengeID string) string {
	sum := sha256.Sum256([]byte("zapna.totp.rotated-session-auth.v1\x00" + requestKey + "\x00" + challengeID))
	return hex.EncodeToString(sum[:])
}
