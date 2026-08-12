package authstepup

import (
	"strings"
	"time"
)

type ProofPurpose string

const (
	ProofPurposeLogin              ProofPurpose = "login"
	ProofPurposeStepUp             ProofPurpose = "step_up"
	ProofPurposePhoneChange        ProofPurpose = "phone_change"
	ProofPurposeAccountRecovery    ProofPurpose = "account_recovery"
	ProofPurposeInitialOwnerSignup ProofPurpose = "initial_owner_signup"
)

type ProofChannel string

const (
	ProofChannelSMS            ProofChannel = "sms"
	ProofChannelWhatsApp       ProofChannel = "whatsapp"
	ProofChannelNoneSuppressed ProofChannel = "none_suppressed"
	ProofChannelNoneDenied     ProofChannel = "none_denied"
)

type ProofSendStatus string

const (
	ProofSendStatusCreated             ProofSendStatus = "created"
	ProofSendStatusQueued              ProofSendStatus = "queued"
	ProofSendStatusSent                ProofSendStatus = "sent"
	ProofSendStatusSuppressed          ProofSendStatus = "suppressed"
	ProofSendStatusRiskDenied          ProofSendStatus = "risk_denied"
	ProofSendStatusProviderUnavailable ProofSendStatus = "provider_unavailable"
	ProofSendStatusFlowCompleted       ProofSendStatus = "flow_completed"
	ProofSendStatusExpired             ProofSendStatus = "expired"
)

type ProviderErrorClass string

const (
	ProviderErrorNone    ProviderErrorClass = ""
	ProviderErrorTimeout ProviderErrorClass = "timeout"
	ProviderError5xx     ProviderErrorClass = "5xx"
)

type ProviderHealth struct {
	Available  bool
	ErrorClass ProviderErrorClass
}

type ProofSendRequest struct {
	Purpose     ProofPurpose
	RiskState   PhoneRiskState
	Now         time.Time
	RateLimit   ProofSendGateDecision
	SMSDispatch IndiaSMSDispatchGate
}

type ProofSendPublicResponse struct {
	Accepted          bool
	RetryAfterSeconds int
}

type ProofSendGateDecision struct {
	Allowed           bool
	ReasonCode        string
	RetryAfterSeconds int
	ExceededBuckets   []RateLimitBucketID
	FailClosedBuckets []RateLimitBucketID
}

type IndiaSMSDispatchGate struct {
	Allowed       bool
	WidgetID      string
	DLTTemplateID string
	SenderID      string
}

type ProofSendPolicyDecision struct {
	PublicResponse          ProofSendPublicResponse
	ProviderDispatchAllowed bool
	HighRiskProofAllowed    bool
	Channel                 ProofChannel
	Status                  ProofSendStatus
	ResultingRiskState      PhoneRiskState
	ProviderErrorClass      ProviderErrorClass
}

func EvaluateProofSendPolicy(request ProofSendRequest, health ProviderHealth) ProofSendPolicyDecision {
	response := ProofSendPublicResponse{Accepted: true}
	if !request.RateLimit.Allowed {
		response.Accepted = false
		response.RetryAfterSeconds = request.RateLimit.RetryAfterSeconds
		return ProofSendPolicyDecision{
			PublicResponse:     response,
			Channel:            ProofChannelNoneDenied,
			Status:             ProofSendStatusRiskDenied,
			ResultingRiskState: request.RiskState,
		}
	}
	if !request.SMSDispatch.ready() {
		return ProofSendPolicyDecision{
			PublicResponse:     response,
			Channel:            ProofChannelNoneDenied,
			Status:             ProofSendStatusProviderUnavailable,
			ResultingRiskState: PhoneRiskStateProviderUnknown,
		}
	}
	if !health.Available {
		return ProofSendPolicyDecision{
			PublicResponse:     response,
			Channel:            ProofChannelNoneDenied,
			Status:             ProofSendStatusProviderUnavailable,
			ResultingRiskState: PhoneRiskStateProviderUnknown,
			ProviderErrorClass: safeProviderErrorClass(health.ErrorClass),
		}
	}

	risk := PhoneRisk{State: request.RiskState}
	riskDecision := risk.EvaluateForPurpose(request.Purpose, request.Now)
	if !riskDecision.Allowed || !riskDecision.ProviderDispatchAllowed {
		status := ProofSendStatusRiskDenied
		channel := ProofChannelNoneDenied
		if request.RiskState == PhoneRiskStateBlocklisted {
			status = ProofSendStatusSuppressed
			channel = ProofChannelNoneSuppressed
		}
		return ProofSendPolicyDecision{
			PublicResponse:     response,
			Channel:            channel,
			Status:             status,
			ResultingRiskState: riskDecision.State,
		}
	}

	return ProofSendPolicyDecision{
		PublicResponse:          response,
		ProviderDispatchAllowed: true,
		HighRiskProofAllowed:    riskDecision.HighRiskProofAllowed,
		Channel:                 ProofChannelSMS,
		Status:                  ProofSendStatusQueued,
		ResultingRiskState:      request.RiskState,
	}
}

func (g IndiaSMSDispatchGate) ready() bool {
	if !g.Allowed {
		return false
	}
	if strings.TrimSpace(g.WidgetID) != "" {
		return true
	}
	return strings.TrimSpace(g.DLTTemplateID) != "" &&
		strings.TrimSpace(g.SenderID) != ""
}

func safeProviderErrorClass(errorClass ProviderErrorClass) ProviderErrorClass {
	switch errorClass {
	case ProviderErrorNone, ProviderErrorTimeout, ProviderError5xx:
		return errorClass
	default:
		return ProviderErrorNone
	}
}

type ProofSendDecisionInput struct {
	ID                     string
	KratosFlowRefHash      []byte
	TenantID               string
	ActorID                string
	PhoneHMAC              []byte
	Purpose                ProofPurpose
	Channel                ProofChannel
	Status                 ProofSendStatus
	ProviderMessageRefHash []byte
	ClientSurface          string
	RegisterIfMissing      bool
	RiskDecisionID         string
	CreatedAt              time.Time
	ExpiresAt              time.Time
}

type ProofSendDecisionRecord struct {
	ID                     string
	KratosFlowRefHash      []byte
	TenantID               string
	ActorID                string
	PhoneHMAC              []byte
	Purpose                ProofPurpose
	Channel                ProofChannel
	Status                 ProofSendStatus
	ProviderMessageRef     string
	ProviderMessageRefHash []byte
	ClientSurface          string
	RegisterIfMissing      bool
	RiskDecisionID         string
	CreatedAt              time.Time
	ExpiresAt              time.Time
}

func NewProofSendDecisionRecord(input ProofSendDecisionInput) (ProofSendDecisionRecord, error) {
	if err := validateOptionalDigest("kratos_flow_ref_hash", input.KratosFlowRefHash); err != nil {
		return ProofSendDecisionRecord{}, err
	}
	if err := validateRequiredDigest("phone_hmac", input.PhoneHMAC); err != nil {
		return ProofSendDecisionRecord{}, err
	}
	if err := validateOptionalDigest("provider_message_ref_hash", input.ProviderMessageRefHash); err != nil {
		return ProofSendDecisionRecord{}, err
	}
	if err := ValidateStateTransition(StateMachineProofSendDecision, string(ProofSendStatusCreated), string(input.Status), StateTransitionGuardData{}); err != nil {
		return ProofSendDecisionRecord{}, err
	}

	return ProofSendDecisionRecord{
		ID:                     input.ID,
		KratosFlowRefHash:      append([]byte(nil), input.KratosFlowRefHash...),
		TenantID:               input.TenantID,
		ActorID:                input.ActorID,
		PhoneHMAC:              append([]byte(nil), input.PhoneHMAC...),
		Purpose:                input.Purpose,
		Channel:                input.Channel,
		Status:                 input.Status,
		ProviderMessageRefHash: append([]byte(nil), input.ProviderMessageRefHash...),
		ClientSurface:          strings.TrimSpace(input.ClientSurface),
		RegisterIfMissing:      input.RegisterIfMissing,
		RiskDecisionID:         input.RiskDecisionID,
		CreatedAt:              input.CreatedAt.UTC(),
		ExpiresAt:              input.ExpiresAt.UTC(),
	}, nil
}
