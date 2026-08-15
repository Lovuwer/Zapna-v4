package authstepup

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
)

const (
	DefaultOTPSendIdempotencyScope   = "auth.otp.send.v1"
	DefaultOTPVerifyIdempotencyScope = "auth.otp.verify.v1"
	DefaultOTPExpiresInSeconds       = 300
	DefaultOTPRetryAfterSeconds      = 30
	DefaultOTPSendTimingFloor        = 25 * time.Millisecond
	DefaultOTPSendTimingJitter       = 15 * time.Millisecond
	NativeSessionHeader              = "X-Zapna-Native-Session"
)

type OTPAPI interface {
	SendOTP(context.Context, OTPSendRequest) (OTPSendResponse, error)
	VerifyOTP(context.Context, OTPVerifyRequest) (OTPVerifyResponse, error)
}

type PhoneNormalizer interface {
	Normalize(string) (NormalizedPhone, error)
}

type OTPRateLimiter interface {
	EvaluateOTPSend(context.Context, OTPRateLimitInput) (ProofSendGateDecision, error)
	EvaluateOTPVerify(context.Context, OTPVerifyRateLimitInput) (OTPVerifyRateLimitDecision, error)
}

type OTPRiskStore interface {
	LookupPhoneRisk(context.Context, []byte) (PhoneRisk, error)
}

type OTPAccountResolver interface {
	LookupActorByPhone(context.Context, OTPAccountLookupRequest) (OTPAccountLookupResult, error)
}

type OTPDeviceRiskChecker interface {
	EvaluateOTPDeviceRisk(context.Context, OTPDeviceRiskInput) (OTPDeviceRiskDecision, error)
}

type OTPProofProvider interface {
	OTPProviderHealth(context.Context) ProviderHealth
	StartOTPFlow(context.Context, OTPProviderSendRequest) (OTPProviderSendResult, error)
	VerifyOTPFlow(context.Context, OTPProviderVerifyRequest) (OTPProviderVerifyResult, error)
}

type OTPProofRefreshProvider interface {
	RefreshVerifiedOTPFlow(context.Context, OTPProviderRefreshRequest) (OTPProviderVerifyResult, error)
}

type OTPDecisionStore interface {
	LookupOTPSendDecision(context.Context, []byte) (ProofSendDecisionRecord, error)
	RecordOTPSendDecision(context.Context, ProofSendDecisionRecord, audit.SecurityEvent) error
	RecordOTPSendProviderAccepted(context.Context, []byte, []byte, time.Time, audit.SecurityEvent) error
	RecordOTPSendProviderUnavailable(context.Context, []byte, audit.SecurityEvent) error
	RecordOTPVerifiedHandoff(context.Context, OTPVerifiedHandoff, audit.SecurityEvent) error
}

type OTPVerifiedHandoffStore interface {
	LookupOTPVerifiedHandoff(context.Context, []byte) (OTPVerifiedHandoffRecord, error)
}

type OTPWidgetDispatchStore interface {
	ClaimOTPSendWidgetDispatch(context.Context, []byte, []byte, time.Time, audit.SecurityEvent) (bool, error)
	RecordOTPSendWidgetProviderAccepted(context.Context, []byte, []byte, string, []byte, time.Time, audit.SecurityEvent) error
}

type OTPActorBindingStore interface {
	BindOTPSendDecisionActor(context.Context, []byte, string, ActorType, string, audit.SecurityEvent) error
}

type OTPMetrics interface {
	ObserveOTPSend(time.Duration)
	ObserveOTPVerify(time.Duration)
}

type OTPService struct {
	PhoneNormalizer     PhoneNormalizer
	PhoneHasher         PhoneHasher
	ReferenceHasher     ReferenceHasher
	RateLimiter         OTPRateLimiter
	RiskStore           OTPRiskStore
	AccountResolver     OTPAccountResolver
	DeviceRisk          OTPDeviceRiskChecker
	ProofProvider       OTPProofProvider
	DecisionStore       OTPDecisionStore
	SecurityEventWriter audit.SecurityEventWriter
	SMSDispatchGate     IndiaSMSDispatchGate
	Now                 func() time.Time
	NewEventID          func() string
	NewDecisionID       func() string
	NewProofFlowRef     func() string
	Sleep               func(context.Context, time.Duration) error
	SendTimingFloor     time.Duration
	SendTimingJitter    time.Duration
	Metrics             OTPMetrics
}

type OTPSendRequest struct {
	PhoneE164             string       `json:"phone_e164"`
	Purpose               ProofPurpose `json:"purpose"`
	TenantHint            string       `json:"tenant_hint,omitempty"`
	RegisterIfMissing     bool         `json:"register_if_missing"`
	ClientSurface         string       `json:"client_surface"`
	RequestID             string       `json:"-"`
	RemoteAddr            string       `json:"-"`
	UserAgent             string       `json:"-"`
	ClientFingerprintHash string       `json:"-"`
	IdempotencyKey        string       `json:"-"`
}

type OTPSendResponse struct {
	ProofFlowRef      string `json:"proof_flow_ref"`
	DeliveryHint      string `json:"delivery_hint"`
	ExpiresInSeconds  int    `json:"expires_in_seconds"`
	RetryAfterSeconds int    `json:"retry_after_seconds"`
}

type OTPVerifyRequest struct {
	ProofFlowRef           string `json:"proof_flow_ref"`
	PhoneE164              string `json:"phone_e164"`
	OTPCode                string `json:"otp_code"`
	DeviceBindingProof     string `json:"device_binding_proof"`
	ClientSurface          string `json:"client_surface"`
	AppVersion             string `json:"app_version"`
	RuntimeVersion         string `json:"runtime_version"`
	RequestID              string `json:"-"`
	RemoteAddr             string `json:"-"`
	UserAgent              string `json:"-"`
	IdempotencyKey         string `json:"-"`
	CurrentSessionEvidence string `json:"-"`
}

type OTPVerifyResponse struct {
	IdentityContext OTPIdentityContext `json:"identity_context"`
	SessionToken    string             `json:"-"`
	TenantID        string             `json:"-"`
}

type OTPIdentityContext struct {
	ActorID        string         `json:"actor_id"`
	ActorType      ActorType      `json:"actor_type"`
	AssuranceLevel AssuranceLevel `json:"assurance_level"`
	RiskLevel      string         `json:"risk_level"`
	ExpiresAt      time.Time      `json:"expires_at"`
}

type OTPRateLimitInput struct {
	PhoneHMAC             []byte
	Purpose               ProofPurpose
	IPHash                []byte
	ClientFingerprintHash string
	RequestID             string
}

type OTPVerifyRateLimitInput struct {
	ProofFlowRefHash []byte
	PhoneHMAC        []byte
	Purpose          ProofPurpose
	ProofFlowTTL     time.Duration
	RequestID        string
}

type OTPVerifyRateLimitDecision struct {
	Allowed           bool
	Code              string
	ReasonCode        string
	RetryAfterSeconds int
	ExceededBuckets   []RateLimitBucketID
	FailClosedBuckets []RateLimitBucketID
}

type OTPAccountLookupRequest struct {
	PhoneHMAC          []byte
	Purpose            ProofPurpose
	TenantHint         string
	RegisterIfMissing  bool
	ClientSurface      string
	RequestID          string
	IdempotencyKeyHash string
}

type OTPAccountLookupResult struct {
	Known     bool
	ActorID   string
	ActorType ActorType
	TenantID  string
}

type OTPDeviceRiskInput struct {
	ActorID       string
	ActorType     ActorType
	TenantID      string
	ClientSurface string
	RequestID     string
}

type OTPDeviceRiskDecision struct {
	Allowed    bool
	Code       string
	ReasonCode string
}

type OTPProviderSendRequest struct {
	Phone              NormalizedPhone
	PhoneHMAC          []byte
	Purpose            ProofPurpose
	ProofFlowRef       string
	ProofFlowRefHash   []byte
	ActorID            string
	ActorType          ActorType
	TenantID           string
	RegisterIfMissing  bool
	ClientSurface      string
	RequestID          string
	ProofSendDecision  ProofSendPolicyDecision
	IdempotencyKeyHash string
}

type OTPProviderSendResult struct {
	ProofFlowRef           string
	ExpiresInSeconds       int
	RetryAfterSeconds      int
	ProviderMessageRef     string
	ProviderMessageRefHash []byte
}

type OTPProviderVerifyRequest struct {
	ProofFlowRef           string
	OTPCode                string
	DeviceBindingProof     string
	ProofFlowRefHash       []byte
	CurrentSessionEvidence string
	RequestID              string
	IdempotencyKeyHash     string
	SendDecision           ProofSendDecisionRecord
	ClientSurface          string
	AppVersion             string
	RuntimeVersion         string
}

type OTPProviderRefreshRequest struct {
	PhoneE164          string
	DeviceBindingProof string
	RequestID          string
	SendDecision       ProofSendDecisionRecord
	Handoff            OTPVerifiedHandoffRecord
	ClientSurface      string
	AppVersion         string
	RuntimeVersion     string
}

type OTPVerifyStatus string

const (
	OTPVerifyStatusVerified            OTPVerifyStatus = "verified"
	OTPVerifyStatusInvalid             OTPVerifyStatus = "invalid"
	OTPVerifyStatusExpired             OTPVerifyStatus = "expired"
	OTPVerifyStatusMaxAttempts         OTPVerifyStatus = "max_attempts"
	OTPVerifyStatusRiskDenied          OTPVerifyStatus = "risk_denied"
	OTPVerifyStatusDeviceBindingFailed OTPVerifyStatus = "device_binding_failed"
	OTPVerifyStatusAdapterUnavailable  OTPVerifyStatus = "adapter_unavailable"
)

type OTPProviderVerifyResult struct {
	Status          OTPVerifyStatus
	Purpose         ProofPurpose
	ProofFlowTTL    time.Duration
	SessionID       string
	DeviceBindingID string
	SessionToken    string
	TenantID        string
	IdentityContext OTPIdentityContext
}

type OTPVerifiedHandoff struct {
	ProofFlowRefHash   []byte
	TenantID           string
	Purpose            ProofPurpose
	ActorID            string
	ActorType          ActorType
	SessionID          string
	DeviceBindingID    string
	AssuranceLevel     AssuranceLevel
	RiskLevel          string
	IdempotencyKeyHash string
	VerifiedAt         time.Time
	ExpiresAt          time.Time
}

type OTPVerifiedHandoffRecord struct {
	TenantID           string
	Purpose            ProofPurpose
	ActorID            string
	ActorType          ActorType
	SessionID          string
	DeviceBindingID    string
	AssuranceLevel     AssuranceLevel
	RiskLevel          string
	IdempotencyKeyHash string
	VerifiedAt         time.Time
	ExpiresAt          time.Time
}

type OTPProblem struct {
	Code              string
	RetryAfterSeconds int
}

type otpProblemError struct {
	problem OTPProblem
	err     error
}

func (e otpProblemError) Error() string {
	if e.err != nil {
		return e.err.Error()
	}
	return e.problem.Code
}

func (e otpProblemError) Unwrap() error {
	return e.err
}

func OTPProblemFromError(err error) OTPProblem {
	var problem otpProblemError
	if errors.As(err, &problem) {
		return problem.problem
	}
	return OTPProblem{Code: "system.internal"}
}

func (s *OTPService) SendOTP(ctx context.Context, request OTPSendRequest) (result OTPSendResponse, err error) {
	started := time.Now()
	sendOutcome := "sent"
	sendReason := "none"
	sendChannel := "none"
	sendRiskDecision := "provider_unknown"
	providerLatencySeconds := -1.0
	var telemetryPhoneHMAC []byte
	var telemetryIPHash []byte
	var telemetryAccount OTPAccountLookupResult
	defer func() {
		if s != nil && s.Metrics != nil {
			s.Metrics.ObserveOTPSend(time.Since(started))
		}
		outcome := sendOutcome
		reason := sendReason
		if err != nil {
			outcome = otpTelemetryOutcome(err, "sent")
			reason = otpTelemetryReason(err, reason)
		}
		recordAuthMetric("auth_proof_send_total", map[string]string{
			"purpose":       firstNonEmpty(string(request.Purpose), "unknown"),
			"channel":       firstNonEmpty(sendChannel, "none"),
			"outcome":       authTelemetryOutcome(outcome),
			"risk_decision": firstNonEmpty(sendRiskDecision, "provider_unknown"),
		})
		if providerLatencySeconds >= 0 {
			recordAuthHistogram("auth_proof_provider_latency_seconds", map[string]string{
				"provider":  "kratos",
				"operation": "send",
				"outcome":   authTelemetryOutcome(outcome),
			}, providerLatencySeconds)
		}
		event := authTelemetryEvent(string(EventAuthOTPRequested), request.RequestID, outcome, reason, started)
		event.Provider = "kratos"
		event.RiskState = authTelemetryRiskState(sendRiskDecision)
		attachOTPAuthTelemetryContext(&event, telemetryAccount, telemetryPhoneHMAC, telemetryIPHash)
		emitAuthOperationalTelemetryFromContext(ctx, event, AuthTelemetryMetric{}, AuthTelemetrySpan{
			Name: "auth.otp.send",
			Attributes: mergeAuthTelemetryAttributes(map[string]string{
				"request_id":  firstNonEmpty(request.RequestID, "unavailable"),
				"purpose":     firstNonEmpty(string(request.Purpose), "unknown"),
				"channel":     firstNonEmpty(sendChannel, "none"),
				"outcome":     authTelemetryOutcome(outcome),
				"reason_code": authTelemetryReasonCode(reason),
			}, map[string]string{
				"tenant_id":         event.TenantID,
				"actor_id":          event.ActorID,
				"phone_hmac_prefix": event.PhoneHMACPrefix,
				"ip_hash_prefix":    event.IPHashPrefix,
			}),
		})
	}()

	if s == nil {
		return OTPSendResponse{}, otpProblem("auth.provider_unavailable_fail_closed", 0, errors.New("otp service unavailable"))
	}
	recordAuthMetric("auth_raw_phone_access_total", map[string]string{"purpose": firstNonEmpty(string(request.Purpose), "unknown"), "producer": "otp_send"})
	now := s.now()
	if !validOTPClientSurface(request.ClientSurface) {
		return OTPSendResponse{}, otpProblem("auth.unsupported_client_version", 0, errors.New("unsupported OTP client surface"))
	}
	normalizer := s.PhoneNormalizer
	if normalizer == nil {
		normalizer = NewIndiaPhoneNormalizer()
	}
	phone, normalizeErr := normalizer.Normalize(request.PhoneE164)
	if normalizeErr != nil {
		return OTPSendResponse{}, otpProblem("auth.invalid_phone_format", 0, normalizeErr)
	}
	phoneHMAC, hashErr := s.PhoneHasher.HMAC(phone)
	if hashErr != nil {
		return OTPSendResponse{}, otpProblem("auth.provider_unavailable_fail_closed", 0, hashErr)
	}
	telemetryPhoneHMAC = append([]byte(nil), phoneHMAC...)
	ipHash, hashErr := s.ipNetworkDigest(request.RemoteAddr)
	if hashErr != nil {
		return OTPSendResponse{}, otpProblem("auth.provider_unavailable_fail_closed", 0, hashErr)
	}
	telemetryIPHash = append([]byte(nil), ipHash...)

	rateDecision, rateErr := s.evaluateSendRateLimit(ctx, request, phoneHMAC, ipHash)
	if rateErr != nil {
		recordAuthRateLimitDeniedBuckets(rateDecision.ExceededBuckets, rateDecision.FailClosedBuckets, request.Purpose, rateDecision.ReasonCode, "otp_send")
		return OTPSendResponse{}, otpProblem("auth.rate_limited", rateDecision.RetryAfterSeconds, rateErr)
	}
	if !rateDecision.Allowed {
		reason := firstNonEmpty(rateDecision.ReasonCode, "rate_limit_phone")
		recordAuthRateLimitDeniedBuckets(rateDecision.ExceededBuckets, rateDecision.FailClosedBuckets, request.Purpose, reason, "otp_send")
		if auditErr := s.emitOTPSendEvent(ctx, request, OTPAccountLookupResult{}, phoneHMAC, ipHash, "denied", reason, rateDecision.RetryAfterSeconds, now); auditErr != nil {
			return OTPSendResponse{}, auditErr
		}
		return OTPSendResponse{}, otpProblem("auth.rate_limited", rateDecision.RetryAfterSeconds, errors.New("OTP send rate limited"))
	}

	risk, riskErr := s.lookupPhoneRisk(ctx, phoneHMAC, now)
	if riskErr != nil {
		sendRiskDecision = "provider_unknown"
		recordAuthMetric("auth_number_intelligence_check_total", map[string]string{"provider": "number_intelligence", "outcome": "provider_unavailable", "risk_state": "provider_unknown"})
		recordNumberIntelligenceTrace(ctx, request.RequestID, "provider_unavailable", "provider_unknown", "provider_unknown")
		if auditErr := s.emitOTPSendEvent(ctx, request, OTPAccountLookupResult{}, phoneHMAC, ipHash, "denied", "provider_unknown", DefaultOTPRetryAfterSeconds, now); auditErr != nil {
			return OTPSendResponse{}, auditErr
		}
		return OTPSendResponse{}, otpProblem("auth.provider_unavailable_fail_closed", 0, riskErr)
	}
	sendRiskDecision = authTelemetryRiskState(string(risk.State))
	recordAuthMetric("auth_number_intelligence_check_total", map[string]string{"provider": "number_intelligence", "outcome": authPhoneRiskOutcome(risk.State), "risk_state": sendRiskDecision})
	recordNumberIntelligenceTrace(ctx, request.RequestID, authPhoneRiskOutcome(risk.State), sendRiskDecision, "none")

	account, lookupErr := s.lookupAccount(ctx, request, phoneHMAC)
	if lookupErr != nil {
		return OTPSendResponse{}, otpProblem("auth.provider_unavailable_fail_closed", 0, lookupErr)
	}
	telemetryAccount = account
	deviceDecision, deviceErr := s.evaluateDeviceRisk(ctx, request, account)
	if deviceErr != nil {
		recordAuthDeviceRiskDecision(request.ClientSurface, "high", "denied")
		return OTPSendResponse{}, otpProblem("auth.device_risk_locked", 0, deviceErr)
	}
	if !deviceDecision.Allowed {
		reason := firstNonEmpty(deviceDecision.ReasonCode, "device_binding_failed")
		recordAuthDeviceRiskDecision(request.ClientSurface, "high", "denied")
		if auditErr := s.emitOTPSendEvent(ctx, request, account, phoneHMAC, ipHash, "denied", reason, DefaultOTPRetryAfterSeconds, now); auditErr != nil {
			return OTPSendResponse{}, auditErr
		}
		return OTPSendResponse{}, otpProblem(firstNonEmpty(deviceDecision.Code, "auth.device_risk_locked"), 0, errors.New("OTP device risk locked"))
	}
	recordAuthDeviceRiskDecision(request.ClientSurface, "low", "accepted")

	health := ProviderHealth{Available: false}
	if s.ProofProvider != nil {
		health = s.ProofProvider.OTPProviderHealth(ctx)
	}
	policy := EvaluateProofSendPolicy(ProofSendRequest{
		Purpose:     request.Purpose,
		RiskState:   risk.State,
		Now:         now,
		RateLimit:   rateDecision,
		SMSDispatch: s.SMSDispatchGate,
	}, health)

	dispatchAllowed := policy.ProviderDispatchAllowed && (account.Known || request.RegisterIfMissing)
	if !account.Known && !request.RegisterIfMissing {
		dispatchAllowed = false
		policy.Status = ProofSendStatusSuppressed
		policy.Channel = ProofChannelNoneSuppressed
	}
	sendChannel = firstNonEmpty(string(policy.Channel), "none")
	sendOutcome = authProofSendPolicyOutcome(policy)
	sendReason = reasonForProofSendPolicy(policy)
	result = OTPSendResponse{
		ProofFlowRef:      s.newProofFlowRef(),
		DeliveryHint:      "if_allowed",
		ExpiresInSeconds:  DefaultOTPExpiresInSeconds,
		RetryAfterSeconds: DefaultOTPRetryAfterSeconds,
	}
	eventResult := auditResultForProofSendPolicy(policy)
	reason := reasonForProofSendPolicy(policy)
	event, eventErr := s.newOTPSendEvent(request, account, phoneHMAC, ipHash, eventResult, reason, result.RetryAfterSeconds, now)
	if eventErr != nil {
		return OTPSendResponse{}, eventErr
	}

	if s.DecisionStore == nil {
		return OTPSendResponse{}, otpProblem("auth.provider_unavailable_fail_closed", 0, errors.New("OTP decision store unavailable"))
	}
	flowHash, hashErr := s.proofFlowRefDigest(result.ProofFlowRef)
	if hashErr != nil {
		return OTPSendResponse{}, otpProblem("auth.provider_unavailable_fail_closed", 0, hashErr)
	}
	record, recordErr := NewProofSendDecisionRecord(ProofSendDecisionInput{
		ID:                s.newDecisionID(),
		KratosFlowRefHash: flowHash,
		TenantID:          account.TenantID,
		ActorID:           account.ActorID,
		PhoneHMAC:         phoneHMAC,
		Purpose:           request.Purpose,
		Channel:           policy.Channel,
		Status:            policy.Status,
		ClientSurface:     request.ClientSurface,
		RegisterIfMissing: request.RegisterIfMissing,
		RiskDecisionID:    s.newDecisionID(),
		CreatedAt:         now,
		ExpiresAt:         now.Add(time.Duration(result.ExpiresInSeconds) * time.Second),
	})
	if recordErr != nil {
		return OTPSendResponse{}, otpProblem("auth.provider_unavailable_fail_closed", 0, recordErr)
	}
	if err := s.DecisionStore.RecordOTPSendDecision(ctx, record, event); err != nil {
		if problem := OTPProblemFromError(err); problem.Code != "" && problem.Code != "system.internal" {
			return OTPSendResponse{}, err
		}
		return OTPSendResponse{}, otpProblem("auth.provider_unavailable_fail_closed", 0, err)
	}
	if policy.Status == ProofSendStatusProviderUnavailable {
		return OTPSendResponse{}, otpProblem("auth.provider_unavailable_fail_closed", 0, errors.New("OTP provider unavailable"))
	}
	if policy.Status == ProofSendStatusRiskDenied {
		return OTPSendResponse{}, otpProblem("auth.device_risk_locked", 0, errors.New("OTP phone risk denied"))
	}

	var (
		providerResult    OTPProviderSendResult
		dispatchClaimHash []byte
		widgetStore       OTPWidgetDispatchStore
	)
	if dispatchAllowed {
		if s.ProofProvider == nil {
			if storeErr := s.recordOTPSendProviderUnavailable(ctx, request, account, flowHash, phoneHMAC, ipHash, "provider_unknown", now); storeErr != nil {
				return OTPSendResponse{}, storeErr
			}
			return OTPSendResponse{}, otpProblem("auth.provider_unavailable_fail_closed", 0, errors.New("OTP provider unavailable"))
		}
		if candidate, ok := s.DecisionStore.(OTPWidgetDispatchStore); ok {
			widgetStore = candidate
			dispatchClaimHash, err = decodeHMACReference(s.ReferenceHasher.reference(
				"otp_dispatch_claim",
				result.ProofFlowRef+"\x00"+s.newDecisionID(),
			))
			if err != nil {
				return OTPSendResponse{}, otpProblem("auth.provider_unavailable_fail_closed", 0, err)
			}
			claimEvent := event
			claimEvent.EventID = s.newEventID()
			claimed, claimErr := widgetStore.ClaimOTPSendWidgetDispatch(
				ctx,
				flowHash,
				dispatchClaimHash,
				now,
				claimEvent,
			)
			if claimErr != nil || !claimed {
				if claimErr == nil {
					claimErr = errors.New("OTP provider dispatch already claimed")
				}
				return OTPSendResponse{}, otpProblem("auth.provider_unavailable_fail_closed", 0, claimErr)
			}
		}
		providerStarted := time.Now()
		providerResult, err = s.ProofProvider.StartOTPFlow(ctx, OTPProviderSendRequest{
			Phone:              phone,
			PhoneHMAC:          phoneHMAC,
			Purpose:            request.Purpose,
			ProofFlowRef:       result.ProofFlowRef,
			ProofFlowRefHash:   flowHash,
			ActorID:            account.ActorID,
			ActorType:          account.ActorType,
			TenantID:           account.TenantID,
			RegisterIfMissing:  request.RegisterIfMissing,
			ClientSurface:      request.ClientSurface,
			RequestID:          request.RequestID,
			ProofSendDecision:  policy,
			IdempotencyKeyHash: safeIdempotencyKeyHash(request.IdempotencyKey),
		})
		providerLatencySeconds = time.Since(providerStarted).Seconds()
		recordAuthTraceSpanFromContext(ctx, "auth.otp.dispatch.enqueue", request.RequestID, map[string]string{
			"purpose": firstNonEmpty(string(request.Purpose), "unknown"),
			"channel": firstNonEmpty(sendChannel, "none"),
			"outcome": "queued",
		})
		if err != nil {
			if storeErr := s.recordOTPSendProviderUnavailable(ctx, request, account, flowHash, phoneHMAC, ipHash, "provider_unknown", now); storeErr != nil {
				return OTPSendResponse{}, storeErr
			}
			return OTPSendResponse{}, otpProblem("auth.provider_unavailable_fail_closed", 0, err)
		}
		if providerResult.ProofFlowRef != "" && providerResult.ProofFlowRef != result.ProofFlowRef {
			if storeErr := s.recordOTPSendProviderUnavailable(ctx, request, account, flowHash, phoneHMAC, ipHash, "provider_unknown", now); storeErr != nil {
				return OTPSendResponse{}, storeErr
			}
			return OTPSendResponse{}, otpProblem("auth.provider_unavailable_fail_closed", 0, errors.New("OTP provider returned mismatched proof flow reference"))
		}
		if providerResult.ExpiresInSeconds > 0 {
			result.ExpiresInSeconds = providerResult.ExpiresInSeconds
		}
		if providerResult.RetryAfterSeconds > 0 {
			result.RetryAfterSeconds = providerResult.RetryAfterSeconds
		}
		acceptedEvent, eventErr := s.newOTPSendEvent(request, account, phoneHMAC, ipHash, "sent", "none", result.RetryAfterSeconds, now)
		if eventErr != nil {
			return OTPSendResponse{}, eventErr
		}
		if widgetStore != nil {
			err = widgetStore.RecordOTPSendWidgetProviderAccepted(
				ctx,
				flowHash,
				dispatchClaimHash,
				providerResult.ProviderMessageRef,
				providerResult.ProviderMessageRefHash,
				now.Add(time.Duration(result.ExpiresInSeconds)*time.Second),
				acceptedEvent,
			)
		} else {
			err = s.DecisionStore.RecordOTPSendProviderAccepted(
				ctx,
				flowHash,
				providerResult.ProviderMessageRefHash,
				now.Add(time.Duration(result.ExpiresInSeconds)*time.Second),
				acceptedEvent,
			)
		}
		if err != nil {
			if problem := OTPProblemFromError(err); problem.Code != "" && problem.Code != "system.internal" {
				return OTPSendResponse{}, err
			}
			return OTPSendResponse{}, otpProblem("auth.provider_unavailable_fail_closed", 0, err)
		}
		sendOutcome = "sent"
		sendReason = "none"
	}

	if err := s.padSuccessfulOTPSend(ctx, started); err != nil {
		return OTPSendResponse{}, otpProblem("auth.provider_unavailable_fail_closed", 0, err)
	}
	return result, nil
}

func (s *OTPService) recordOTPSendProviderUnavailable(ctx context.Context, request OTPSendRequest, account OTPAccountLookupResult, flowHash []byte, phoneHMAC []byte, ipHash []byte, reason string, now time.Time) error {
	if s.DecisionStore == nil {
		return otpProblem("auth.provider_unavailable_fail_closed", 0, errors.New("OTP decision store unavailable"))
	}
	event, eventErr := s.newOTPSendEvent(request, account, phoneHMAC, ipHash, "denied", reason, DefaultOTPRetryAfterSeconds, now)
	if eventErr != nil {
		return eventErr
	}
	if err := s.DecisionStore.RecordOTPSendProviderUnavailable(ctx, flowHash, event); err != nil {
		if problem := OTPProblemFromError(err); problem.Code != "" && problem.Code != "system.internal" {
			return err
		}
		return otpProblem("auth.provider_unavailable_fail_closed", 0, err)
	}
	return nil
}

func (s *OTPService) VerifyOTP(ctx context.Context, request OTPVerifyRequest) (result OTPVerifyResponse, err error) {
	started := time.Now()
	verifyPurpose := "unknown"
	verifyAssurance := "unknown"
	providerLatencySeconds := -1.0
	defer func() {
		if s != nil && s.Metrics != nil {
			s.Metrics.ObserveOTPVerify(time.Since(started))
		}
		outcome := otpTelemetryOutcome(err, "verified")
		reason := otpTelemetryReason(err, "none")
		recordAuthMetric("auth_proof_handoff_total", map[string]string{
			"purpose":         verifyPurpose,
			"outcome":         authTelemetryOutcome(outcome),
			"assurance_level": verifyAssurance,
		})
		if providerLatencySeconds >= 0 {
			recordAuthHistogram("auth_proof_provider_latency_seconds", map[string]string{
				"provider":  "kratos",
				"operation": "verify",
				"outcome":   authTelemetryOutcome(outcome),
			}, providerLatencySeconds)
		}
		emitAuthOperationalTelemetryFromContext(ctx, authTelemetryEvent(string(EventAuthOTPVerified), request.RequestID, outcome, reason, started), AuthTelemetryMetric{}, AuthTelemetrySpan{
			Name: "auth.otp.verify",
			Attributes: map[string]string{
				"request_id":  firstNonEmpty(request.RequestID, "unavailable"),
				"purpose":     verifyPurpose,
				"outcome":     authTelemetryOutcome(outcome),
				"reason_code": authTelemetryReasonCode(reason),
			},
		})
	}()

	if s == nil || s.ProofProvider == nil {
		return OTPVerifyResponse{}, otpProblem("auth.identity_adapter_unavailable", 0, errors.New("OTP provider unavailable"))
	}
	flowHash, hashErr := s.proofFlowRefDigest(request.ProofFlowRef)
	if hashErr != nil {
		return OTPVerifyResponse{}, otpProblem("auth.otp_invalid", 0, hashErr)
	}
	if strings.TrimSpace(request.OTPCode) == "" || strings.TrimSpace(request.DeviceBindingProof) == "" {
		return OTPVerifyResponse{}, otpProblem("auth.otp_invalid", 0, errors.New("OTP proof request is incomplete"))
	}
	if !validOTPClientSurface(request.ClientSurface) ||
		!safeEnrollmentVersion(request.AppVersion) ||
		!safeEnrollmentVersion(request.RuntimeVersion) {
		return OTPVerifyResponse{}, otpProblem("auth.unsupported_client_version", 0, errors.New("OTP verify client context is invalid"))
	}
	if s.DecisionStore == nil {
		return OTPVerifyResponse{}, otpProblem("auth.identity_adapter_unavailable", 0, errors.New("OTP handoff store unavailable"))
	}
	sendDecision, lookupErr := s.DecisionStore.LookupOTPSendDecision(ctx, flowHash)
	if lookupErr != nil {
		return OTPVerifyResponse{}, otpProblem("auth.identity_adapter_unavailable", 0, lookupErr)
	}
	verifyPurpose = firstNonEmpty(string(sendDecision.Purpose), "unknown")
	completedRefresh := sendDecision.Status == ProofSendStatusFlowCompleted
	if !completedRefresh && !sendDecision.ExpiresAt.IsZero() && !s.now().Before(sendDecision.ExpiresAt) {
		if auditErr := s.emitOTPVerifyEvent(ctx, EventAuthOTPFailed, request, flowHash, OTPProviderVerifyResult{Purpose: sendDecision.Purpose}, "failed", "otp_expired"); auditErr != nil {
			return OTPVerifyResponse{}, auditErr
		}
		return OTPVerifyResponse{}, otpProblem("auth.otp_expired", 0, errors.New("OTP proof flow expired"))
	}
	if !otpSendDecisionVerifiable(sendDecision.Status) {
		reason := reasonForNonVerifiableSendDecision(sendDecision.Status)
		if auditErr := s.emitOTPVerifyEvent(ctx, EventAuthOTPFailed, request, flowHash, OTPProviderVerifyResult{Purpose: sendDecision.Purpose}, "failed", reason); auditErr != nil {
			return OTPVerifyResponse{}, auditErr
		}
		return OTPVerifyResponse{}, otpProblem(problemCodeForNonVerifiableSendDecision(sendDecision.Status), 0, errors.New("OTP proof flow is not verifiable"))
	}
	if strings.TrimSpace(sendDecision.ClientSurface) == "" ||
		sendDecision.ClientSurface != strings.TrimSpace(request.ClientSurface) {
		return OTPVerifyResponse{}, otpProblem("auth.otp_invalid", 0, errors.New("OTP proof client surface mismatch"))
	}
	if !completedRefresh {
		rateDecision, rateErr := s.evaluateVerifyRateLimit(ctx, request, sendDecision, flowHash)
		if rateErr != nil {
			recordAuthRateLimitDeniedBuckets(rateDecision.ExceededBuckets, rateDecision.FailClosedBuckets, sendDecision.Purpose, rateDecision.ReasonCode, "otp_verify")
			return OTPVerifyResponse{}, otpProblem(firstNonEmpty(rateDecision.Code, "auth.otp_max_attempts"), rateDecision.RetryAfterSeconds, rateErr)
		}
		if !rateDecision.Allowed {
			recordAuthRateLimitDeniedBuckets(rateDecision.ExceededBuckets, rateDecision.FailClosedBuckets, sendDecision.Purpose, firstNonEmpty(rateDecision.ReasonCode, "otp_max_attempts"), "otp_verify")
			if auditErr := s.emitOTPVerifyEvent(ctx, EventAuthOTPFailed, request, flowHash, OTPProviderVerifyResult{Purpose: sendDecision.Purpose}, "failed", firstNonEmpty(rateDecision.ReasonCode, "otp_max_attempts")); auditErr != nil {
				return OTPVerifyResponse{}, auditErr
			}
			return OTPVerifyResponse{}, otpProblem(firstNonEmpty(rateDecision.Code, "auth.otp_max_attempts"), rateDecision.RetryAfterSeconds, errors.New("OTP verify rate limited"))
		}
	}
	if otpPurposeRequiresCurrentSession(sendDecision.Purpose) && strings.TrimSpace(request.CurrentSessionEvidence) == "" {
		if auditErr := s.emitOTPVerifyEvent(ctx, EventAuthOTPFailed, request, flowHash, OTPProviderVerifyResult{Purpose: sendDecision.Purpose}, "failed", "session_missing"); auditErr != nil {
			return OTPVerifyResponse{}, auditErr
		}
		return OTPVerifyResponse{}, otpProblem("auth.identity_session_invalid", 0, errors.New("current session evidence is required for OTP proof purpose"))
	}

	providerStarted := time.Now()
	var providerResult OTPProviderVerifyResult
	var providerErr error
	if completedRefresh {
		handoffStore, storeOK := s.DecisionStore.(OTPVerifiedHandoffStore)
		refreshProvider, providerOK := s.ProofProvider.(OTPProofRefreshProvider)
		if !storeOK || !providerOK {
			return OTPVerifyResponse{}, otpProblem("auth.identity_adapter_unavailable", 0, errors.New("OTP refresh authority unavailable"))
		}
		handoff, handoffErr := handoffStore.LookupOTPVerifiedHandoff(ctx, flowHash)
		idempotencyHash := safeIdempotencyKeyHash(request.IdempotencyKey)
		proof, proofErr := ParseDeviceBindingProof(request.DeviceBindingProof)
		if handoffErr != nil ||
			idempotencyHash == "" ||
			!hmac.Equal([]byte(idempotencyHash), []byte(handoff.IdempotencyKeyHash)) ||
			proofErr != nil ||
			proof.DeviceBindingID != handoff.DeviceBindingID ||
			handoff.ExpiresAt.IsZero() ||
			!s.now().Before(handoff.ExpiresAt) {
			return OTPVerifyResponse{}, otpProblem("auth.otp_invalid", 0, errors.New("OTP refresh binding mismatch"))
		}
		providerResult, providerErr = refreshProvider.RefreshVerifiedOTPFlow(ctx, OTPProviderRefreshRequest{
			PhoneE164:          request.PhoneE164,
			DeviceBindingProof: request.DeviceBindingProof,
			RequestID:          request.RequestID,
			SendDecision:       sendDecision,
			Handoff:            handoff,
			ClientSurface:      request.ClientSurface,
			AppVersion:         request.AppVersion,
			RuntimeVersion:     request.RuntimeVersion,
		})
	} else {
		providerResult, providerErr = s.ProofProvider.VerifyOTPFlow(ctx, OTPProviderVerifyRequest{
			ProofFlowRef:           request.ProofFlowRef,
			OTPCode:                request.OTPCode,
			DeviceBindingProof:     request.DeviceBindingProof,
			ProofFlowRefHash:       flowHash,
			CurrentSessionEvidence: request.CurrentSessionEvidence,
			RequestID:              request.RequestID,
			IdempotencyKeyHash:     safeIdempotencyKeyHash(request.IdempotencyKey),
			SendDecision:           sendDecision,
			ClientSurface:          request.ClientSurface,
			AppVersion:             request.AppVersion,
			RuntimeVersion:         request.RuntimeVersion,
		})
	}
	providerLatencySeconds = time.Since(providerStarted).Seconds()
	if providerErr != nil {
		return OTPVerifyResponse{}, otpProblem("auth.identity_adapter_unavailable", 0, providerErr)
	}
	if providerResult.Purpose != "" && sendDecision.Purpose != "" && providerResult.Purpose != sendDecision.Purpose {
		return OTPVerifyResponse{}, otpProblem("auth.identity_adapter_unavailable", 0, errors.New("OTP provider returned mismatched proof purpose"))
	}
	if sendDecision.ActorID != "" && providerResult.IdentityContext.ActorID != "" && providerResult.IdentityContext.ActorID != sendDecision.ActorID {
		return OTPVerifyResponse{}, otpProblem("auth.identity_adapter_unavailable", 0, errors.New("OTP provider returned mismatched actor"))
	}
	if providerResult.Status != OTPVerifyStatusVerified {
		reason := reasonForVerifyStatus(providerResult.Status)
		if auditErr := s.emitOTPVerifyEvent(ctx, EventAuthOTPFailed, request, flowHash, providerResult, "failed", reason); auditErr != nil {
			return OTPVerifyResponse{}, auditErr
		}
		return OTPVerifyResponse{}, otpProblem(problemCodeForVerifyStatus(providerResult.Status), 0, errors.New("OTP proof denied"))
	}
	if otpPurposeRequiresCurrentSession(providerResult.Purpose) && strings.TrimSpace(request.CurrentSessionEvidence) == "" {
		if auditErr := s.emitOTPVerifyEvent(ctx, EventAuthOTPFailed, request, flowHash, providerResult, "failed", "session_missing"); auditErr != nil {
			return OTPVerifyResponse{}, auditErr
		}
		return OTPVerifyResponse{}, otpProblem("auth.identity_session_invalid", 0, errors.New("current session evidence is required for OTP proof purpose"))
	}
	if err := validateVerifiedOTPProviderResult(providerResult); err != nil {
		return OTPVerifyResponse{}, otpProblem("auth.identity_adapter_unavailable", 0, err)
	}

	event, eventErr := s.newOTPVerifyEvent(EventAuthOTPVerified, request, flowHash, providerResult, "verified", "none")
	if eventErr != nil {
		return OTPVerifyResponse{}, eventErr
	}
	if sendDecision.ActorID == "" {
		binder, ok := s.DecisionStore.(OTPActorBindingStore)
		if !ok {
			return OTPVerifyResponse{}, otpProblem("auth.identity_adapter_unavailable", 0, errors.New("OTP actor binding store unavailable"))
		}
		bindEvent := event
		bindEvent.EventID = s.newEventID()
		if err := binder.BindOTPSendDecisionActor(
			ctx,
			flowHash,
			providerResult.IdentityContext.ActorID,
			providerResult.IdentityContext.ActorType,
			providerResult.TenantID,
			bindEvent,
		); err != nil {
			return OTPVerifyResponse{}, otpProblem("auth.identity_adapter_unavailable", 0, err)
		}
		sendDecision.ActorID = providerResult.IdentityContext.ActorID
		sendDecision.TenantID = providerResult.TenantID
	}
	handoff := OTPVerifiedHandoff{
		ProofFlowRefHash:   flowHash,
		TenantID:           sendDecision.TenantID,
		Purpose:            providerResult.Purpose,
		ActorID:            providerResult.IdentityContext.ActorID,
		ActorType:          providerResult.IdentityContext.ActorType,
		SessionID:          providerResult.SessionID,
		DeviceBindingID:    providerResult.DeviceBindingID,
		AssuranceLevel:     providerResult.IdentityContext.AssuranceLevel,
		RiskLevel:          providerResult.IdentityContext.RiskLevel,
		IdempotencyKeyHash: safeIdempotencyKeyHash(request.IdempotencyKey),
		VerifiedAt:         s.now(),
		ExpiresAt:          providerResult.IdentityContext.ExpiresAt,
	}
	if err := s.DecisionStore.RecordOTPVerifiedHandoff(ctx, handoff, event); err != nil {
		if problem := OTPProblemFromError(err); problem.Code != "" && problem.Code != "system.internal" {
			return OTPVerifyResponse{}, err
		}
		return OTPVerifyResponse{}, otpProblem("auth.identity_adapter_unavailable", 0, err)
	}
	verifyAssurance = firstNonEmpty(string(providerResult.IdentityContext.AssuranceLevel), "unknown")
	return OTPVerifyResponse{
		IdentityContext: providerResult.IdentityContext,
		SessionToken:    providerResult.SessionToken,
		TenantID:        sendDecision.TenantID,
	}, nil
}

func (s *OTPService) evaluateSendRateLimit(ctx context.Context, request OTPSendRequest, phoneHMAC []byte, ipHash []byte) (ProofSendGateDecision, error) {
	if s.RateLimiter == nil {
		return ProofSendGateDecision{}, errors.New("OTP rate limiter unavailable")
	}
	return s.RateLimiter.EvaluateOTPSend(ctx, OTPRateLimitInput{
		PhoneHMAC:             phoneHMAC,
		Purpose:               request.Purpose,
		IPHash:                ipHash,
		ClientFingerprintHash: request.ClientFingerprintHash,
		RequestID:             request.RequestID,
	})
}

func (s *OTPService) evaluateVerifyRateLimit(ctx context.Context, request OTPVerifyRequest, sendDecision ProofSendDecisionRecord, flowHash []byte) (OTPVerifyRateLimitDecision, error) {
	if s.RateLimiter == nil {
		return OTPVerifyRateLimitDecision{}, errors.New("OTP verify rate limiter unavailable")
	}
	ttl := time.Until(sendDecision.ExpiresAt)
	if !sendDecision.ExpiresAt.IsZero() && s != nil && s.Now != nil {
		ttl = sendDecision.ExpiresAt.Sub(s.now())
	}
	return s.RateLimiter.EvaluateOTPVerify(ctx, OTPVerifyRateLimitInput{
		ProofFlowRefHash: flowHash,
		PhoneHMAC:        sendDecision.PhoneHMAC,
		Purpose:          sendDecision.Purpose,
		ProofFlowTTL:     ttl,
		RequestID:        request.RequestID,
	})
}

func (s *OTPService) lookupPhoneRisk(ctx context.Context, phoneHMAC []byte, now time.Time) (PhoneRisk, error) {
	if s.RiskStore == nil {
		return PhoneRisk{State: PhoneRiskStateProviderUnknown, LastCheckedAt: now}, errors.New("phone risk store unavailable")
	}
	risk, err := s.RiskStore.LookupPhoneRisk(ctx, phoneHMAC)
	if err != nil {
		return PhoneRisk{}, err
	}
	if risk.State == "" {
		risk.State = PhoneRiskStateProviderUnknown
	}
	return risk, nil
}

func (s *OTPService) lookupAccount(ctx context.Context, request OTPSendRequest, phoneHMAC []byte) (OTPAccountLookupResult, error) {
	if s.AccountResolver == nil {
		return OTPAccountLookupResult{}, nil
	}
	return s.AccountResolver.LookupActorByPhone(ctx, OTPAccountLookupRequest{
		PhoneHMAC:          append([]byte(nil), phoneHMAC...),
		Purpose:            request.Purpose,
		TenantHint:         request.TenantHint,
		RegisterIfMissing:  request.RegisterIfMissing,
		ClientSurface:      request.ClientSurface,
		RequestID:          request.RequestID,
		IdempotencyKeyHash: safeIdempotencyKeyHash(request.IdempotencyKey),
	})
}

func (s *OTPService) evaluateDeviceRisk(ctx context.Context, request OTPSendRequest, account OTPAccountLookupResult) (OTPDeviceRiskDecision, error) {
	if s.DeviceRisk == nil {
		return OTPDeviceRiskDecision{Allowed: true, ReasonCode: "none"}, nil
	}
	return s.DeviceRisk.EvaluateOTPDeviceRisk(ctx, OTPDeviceRiskInput{
		ActorID:       account.ActorID,
		ActorType:     account.ActorType,
		TenantID:      account.TenantID,
		ClientSurface: request.ClientSurface,
		RequestID:     request.RequestID,
	})
}

func (s *OTPService) emitOTPSendEvent(ctx context.Context, request OTPSendRequest, account OTPAccountLookupResult, phoneHMAC []byte, ipHash []byte, result string, reasonCode string, retryAfter int, now time.Time) error {
	event, err := s.newOTPSendEvent(request, account, phoneHMAC, ipHash, result, reasonCode, retryAfter, now)
	if err != nil {
		return err
	}
	if err := audit.RequiredSecurityEventWrite(ctx, s.SecurityEventWriter, event); err != nil {
		recordAuthAuditWriteFailureFromContext(ctx, string(EventAuthOTPRequested))
		return otpProblem("auth.audit_unavailable", 0, err)
	}
	return nil
}

func (s *OTPService) newOTPSendEvent(request OTPSendRequest, account OTPAccountLookupResult, phoneHMAC []byte, ipHash []byte, result string, reasonCode string, retryAfter int, now time.Time) (audit.SecurityEvent, error) {
	if result == "" {
		result = "requested"
	}
	reasonCode = safeOTPReasonCode(reasonCode)
	event, err := NewSecurityEvent(EventAuthOTPRequested, SecurityEventInput{
		EventID:    s.newEventID(),
		TenantID:   account.TenantID,
		ActorID:    account.ActorID,
		RequestID:  request.RequestID,
		PhoneHMAC:  phoneHMAC,
		IPHash:     ipHash,
		Result:     result,
		ReasonCode: reasonCode,
		RiskLevel:  "low",
		CreatedAt:  now,
		Payload: map[string]any{
			"purpose":             string(request.Purpose),
			"retry_after_seconds": retryAfter,
		},
	})
	if err != nil {
		return audit.SecurityEvent{}, err
	}
	return event, nil
}

func (s *OTPService) emitOTPVerifyEvent(ctx context.Context, name SecurityEventName, request OTPVerifyRequest, flowHash []byte, providerResult OTPProviderVerifyResult, result string, reasonCode string) error {
	event, err := s.newOTPVerifyEvent(name, request, flowHash, providerResult, result, reasonCode)
	if err != nil {
		return err
	}
	if err := audit.RequiredSecurityEventWrite(ctx, s.SecurityEventWriter, event); err != nil {
		recordAuthAuditWriteFailureFromContext(ctx, string(name))
		return otpProblem("auth.audit_unavailable", 0, err)
	}
	return nil
}

func (s *OTPService) newOTPVerifyEvent(name SecurityEventName, request OTPVerifyRequest, flowHash []byte, providerResult OTPProviderVerifyResult, result string, reasonCode string) (audit.SecurityEvent, error) {
	reasonCode = safeOTPReasonCode(reasonCode)
	identity := providerResult.IdentityContext
	actorID := firstNonEmpty(identity.ActorID, "unmapped")
	sessionRef := providerResult.SessionID
	if !safeZapnaSessionID(sessionRef) {
		sessionRef = ""
	}
	sessionID := firstNonEmpty(sessionRef, "unavailable")
	deviceID := firstNonEmpty(providerResult.DeviceBindingID, "unavailable")
	event, err := NewSecurityEvent(name, SecurityEventInput{
		EventID:         s.newEventID(),
		ActorID:         identity.ActorID,
		SessionID:       sessionRef,
		DeviceBindingID: providerResult.DeviceBindingID,
		RequestID:       request.RequestID,
		Result:          result,
		ReasonCode:      reasonCode,
		RiskLevel:       firstNonEmpty(identity.RiskLevel, "low"),
		CreatedAt:       s.now(),
		Payload: map[string]any{
			"proof_flow_ref_hash_prefix": hmacDigestPrefix(flowHash),
			"purpose":                    firstNonEmpty(string(providerResult.Purpose), string(ProofPurposeLogin)),
			"actor_id":                   actorID,
			"session_id":                 sessionID,
			"device_binding_id":          deviceID,
		},
	})
	if err != nil {
		return audit.SecurityEvent{}, err
	}
	return event, nil
}

func (s *OTPService) proofFlowRefDigest(ref string) ([]byte, error) {
	if s == nil {
		return nil, errors.New("reference hasher unavailable")
	}
	return s.ReferenceHasher.ProofFlowRefDigest(ref)
}

func decodeHMACReference(value string) ([]byte, error) {
	const prefix = "hmac-sha256:"
	if !strings.HasPrefix(value, prefix) {
		return nil, errors.New("invalid HMAC reference")
	}
	decoded, err := hex.DecodeString(strings.TrimPrefix(value, prefix))
	if err != nil || len(decoded) != sha256.Size {
		return nil, errors.New("invalid HMAC digest")
	}
	return decoded, nil
}

func reasonForProofSendPolicy(policy ProofSendPolicyDecision) string {
	switch policy.Status {
	case ProofSendStatusQueued, ProofSendStatusSent, ProofSendStatusCreated:
		return "none"
	case ProofSendStatusSuppressed:
		return "phone_blocklisted"
	case ProofSendStatusRiskDenied:
		return safeOTPReasonCode(string(policy.ResultingRiskState))
	case ProofSendStatusProviderUnavailable:
		return providerReasonCode(policy.ProviderErrorClass)
	default:
		return "none"
	}
}

func auditResultForProofSendPolicy(policy ProofSendPolicyDecision) string {
	switch policy.Status {
	case ProofSendStatusProviderUnavailable, ProofSendStatusRiskDenied:
		return "denied"
	case ProofSendStatusSuppressed:
		return "suppressed"
	case ProofSendStatusSent:
		return "sent"
	case ProofSendStatusCreated:
		return "created"
	default:
		return "queued"
	}
}

func reasonForVerifyStatus(status OTPVerifyStatus) string {
	switch status {
	case OTPVerifyStatusInvalid:
		return "otp_wrong"
	case OTPVerifyStatusExpired:
		return "otp_expired"
	case OTPVerifyStatusMaxAttempts:
		return "otp_max_attempts"
	case OTPVerifyStatusRiskDenied:
		return "provider_unknown"
	case OTPVerifyStatusDeviceBindingFailed:
		return "device_binding_failed"
	case OTPVerifyStatusAdapterUnavailable:
		return "kratos_unavailable"
	default:
		return "otp_wrong"
	}
}

func problemCodeForVerifyStatus(status OTPVerifyStatus) string {
	switch status {
	case OTPVerifyStatusInvalid:
		return "auth.otp_invalid"
	case OTPVerifyStatusExpired:
		return "auth.otp_expired"
	case OTPVerifyStatusMaxAttempts:
		return "auth.otp_max_attempts"
	case OTPVerifyStatusRiskDenied:
		return "auth.otp_risk_denied"
	case OTPVerifyStatusDeviceBindingFailed:
		return "auth.device_binding_failed"
	case OTPVerifyStatusAdapterUnavailable:
		return "auth.identity_adapter_unavailable"
	default:
		return "auth.otp_invalid"
	}
}

func providerReasonCode(class ProviderErrorClass) string {
	switch class {
	case ProviderErrorTimeout:
		return "provider_timeout"
	case ProviderError5xx:
		return "provider_5xx"
	default:
		return "provider_unknown"
	}
}

func safeOTPReasonCode(reason string) string {
	switch reason {
	case "blocklisted":
		return "phone_blocklisted"
	case "dpdp_phone_lock":
		return "dpdp_phone_lock"
	case "provider_unknown", "manual_monitoring", "device_binding_failed", "rate_limit_phone", "rate_limit_ip", "rate_limit_device", "unsupported_client", "invalid_phone", "provider_timeout", "provider_5xx", "otp_wrong", "otp_expired", "otp_max_attempts", "phone_blocklisted", "sim_swap_risk", "recycled_number_risk", "session_missing", "session_expired", "session_revoked", "kratos_unavailable", "identity_ambiguous", "assurance_downgraded", "reauth_required", "redis_unavailable", "kms_unavailable", "none":
		return reason
	default:
		return "provider_unknown"
	}
}

func validOTPClientSurface(surface string) bool {
	switch strings.TrimSpace(surface) {
	case "customer_app", "customer_web", "picker_app", "rider_app", "owner_portal", "operator_web", "operator_dashboard", "admin_dashboard":
		return true
	default:
		return false
	}
}

func otpPurposeRequiresCurrentSession(purpose ProofPurpose) bool {
	switch purpose {
	case ProofPurposeStepUp, ProofPurposePhoneChange:
		return true
	default:
		return false
	}
}

func otpSendDecisionVerifiable(status ProofSendStatus) bool {
	return status == ProofSendStatusSent || status == ProofSendStatusFlowCompleted
}

func reasonForNonVerifiableSendDecision(status ProofSendStatus) string {
	switch status {
	case ProofSendStatusRiskDenied:
		return "provider_unknown"
	case ProofSendStatusProviderUnavailable:
		return "kratos_unavailable"
	case ProofSendStatusExpired:
		return "otp_expired"
	case ProofSendStatusSuppressed:
		return "phone_blocklisted"
	default:
		return "otp_wrong"
	}
}

func problemCodeForNonVerifiableSendDecision(status ProofSendStatus) string {
	switch status {
	case ProofSendStatusRiskDenied:
		return "auth.otp_risk_denied"
	case ProofSendStatusProviderUnavailable, ProofSendStatusQueued, ProofSendStatusCreated:
		return "auth.identity_adapter_unavailable"
	case ProofSendStatusExpired:
		return "auth.otp_expired"
	default:
		return "auth.otp_invalid"
	}
}

func validateVerifiedOTPProviderResult(result OTPProviderVerifyResult) error {
	if !safeZapnaSessionID(result.SessionID) {
		return errors.New("OTP provider returned unsafe session reference")
	}
	if strings.TrimSpace(result.DeviceBindingID) == "" {
		return errors.New("OTP provider returned missing device binding reference")
	}
	if result.Purpose == ProofPurposeLogin && !safeKratosWidgetToken(result.SessionToken) {
		return errors.New("OTP provider returned missing session credential")
	}
	if strings.TrimSpace(result.IdentityContext.ActorID) == "" ||
		strings.TrimSpace(string(result.IdentityContext.ActorType)) == "" ||
		strings.TrimSpace(string(result.IdentityContext.AssuranceLevel)) == "" ||
		strings.TrimSpace(result.IdentityContext.RiskLevel) == "" ||
		result.IdentityContext.ExpiresAt.IsZero() {
		return errors.New("OTP provider returned incomplete identity context")
	}
	return nil
}

func safeZapnaSessionID(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) != len("zs_00000000-00000000-00000000-00000000") || !strings.HasPrefix(value, "zs_") {
		return false
	}
	for i, r := range value[3:] {
		if i == 8 || i == 17 || i == 26 {
			if r != '-' {
				return false
			}
			continue
		}
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

func safeIdempotencyKeyHash(key string) string {
	if strings.TrimSpace(key) == "" {
		return ""
	}
	return audit.SafeIdempotencyReference(key)
}

func otpProblem(code string, retryAfter int, err error) error {
	return otpProblemError{problem: OTPProblem{Code: code, RetryAfterSeconds: retryAfter}, err: err}
}

func otpIPHash(remoteAddr string) []byte {
	host, _, err := net.SplitHostPort(strings.TrimSpace(remoteAddr))
	if err != nil {
		host = strings.TrimSpace(remoteAddr)
	}
	if host == "" {
		host = "unknown"
	}
	sum := sha256.Sum256([]byte("otp-ip-network-v1\x00" + host))
	return sum[:]
}

func (s *OTPService) ipNetworkDigest(remoteAddr string) ([]byte, error) {
	if s == nil || !s.ReferenceHasher.Available() {
		return nil, errors.New("reference hasher unavailable")
	}
	return decodeHMACReference(s.ReferenceHasher.reference("ip_network", otpIPNetworkMaterial(remoteAddr)))
}

func otpIPNetworkMaterial(remoteAddr string) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(remoteAddr))
	if err != nil {
		host = strings.TrimSpace(remoteAddr)
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return "unknown"
	}
	if v4 := ip.To4(); v4 != nil {
		return net.IPv4(v4[0], v4[1], v4[2], 0).String() + "/24"
	}
	v6 := ip.To16()
	if v6 == nil {
		return "unknown"
	}
	network := make(net.IP, len(v6))
	copy(network, v6)
	for i := 8; i < len(network); i++ {
		network[i] = 0
	}
	return network.String() + "/64"
}

func hmacDigestPrefix(value []byte) string {
	if len(value) < 6 {
		return "unavailable"
	}
	return "hmac-sha256:" + hex.EncodeToString(value[:6])
}

func (s *OTPService) padSuccessfulOTPSend(ctx context.Context, started time.Time) error {
	floor := DefaultOTPSendTimingFloor
	if s != nil && s.SendTimingFloor > 0 {
		floor = s.SendTimingFloor
	}
	jitter := DefaultOTPSendTimingJitter
	if s != nil && s.SendTimingJitter > 0 {
		jitter = s.SendTimingJitter
	}
	delay := floor - time.Since(started)
	if delay < 0 {
		delay = 0
	}
	delay += randomDuration(jitter)
	if delay <= 0 && (floor > 0 || jitter > 0) {
		delay = time.Nanosecond
	}
	if delay <= 0 {
		return nil
	}
	sleep := contextSleep
	if s != nil && s.Sleep != nil {
		sleep = s.Sleep
	}
	return sleep(ctx, delay)
}

func contextSleep(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func randomDuration(max time.Duration) time.Duration {
	if max <= 0 {
		return 0
	}
	var bytes [8]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return max / 2
	}
	return time.Duration(binary.BigEndian.Uint64(bytes[:]) % (uint64(max) + 1)) // #nosec G115 -- modulo result is always within [0, max], and max is a time.Duration.
}

func (s *OTPService) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *OTPService) newEventID() string {
	if s != nil && s.NewEventID != nil {
		return s.NewEventID()
	}
	return randomUUID()
}

func (s *OTPService) newDecisionID() string {
	if s != nil && s.NewDecisionID != nil {
		return s.NewDecisionID()
	}
	return randomUUID()
}

func (s *OTPService) newProofFlowRef() string {
	if s != nil && s.NewProofFlowRef != nil {
		return s.NewProofFlowRef()
	}
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d", time.Now().UnixNano())))
		return "pf_" + hex.EncodeToString(sum[:16])
	}
	return "pf_" + hex.EncodeToString(bytes[:])
}

func randomUUID() string {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d", time.Now().UnixNano())))
		return uuidFromBytes(sum[:16])
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	return uuidFromBytes(bytes[:])
}

type OTPHTTPHandler struct {
	Service                      OTPAPI
	Now                          func() time.Time
	AllowInsecureLoopbackCookies bool
}

func NewOTPHTTPHandler(service OTPAPI, now func() time.Time, allowInsecureLoopbackCookies ...bool) OTPHTTPHandler {
	allow := len(allowInsecureLoopbackCookies) == 1 && allowInsecureLoopbackCookies[0]
	return OTPHTTPHandler{Service: service, Now: now, AllowInsecureLoopbackCookies: allow}
}

func (h OTPHTTPHandler) Send(w http.ResponseWriter, r *http.Request) {
	if h.Service == nil {
		writeOTPProblem(w, r, otpProblem("auth.provider_unavailable_fail_closed", 0, errors.New("OTP service unavailable")))
		return
	}
	idempotencyKey := r.Header.Get(idempotency.Header)
	if err := idempotency.ValidateKey(idempotencyKey); err != nil {
		writeOTPProblem(w, r, api.NewProblem(err.Error(), requestIDFromHTTP(r), nil, nil))
		return
	}
	body, err := readHTTPBody(r)
	if err != nil {
		writeOTPProblem(w, r, api.NewProblem(httpBodyProblemCode(err), requestIDFromHTTP(r), nil, nil))
		return
	}
	var request OTPSendRequest
	if err := json.Unmarshal(body, &request); err != nil {
		writeOTPProblem(w, r, api.NewProblem("request.invalid_json", requestIDFromHTTP(r), nil, nil))
		return
	}
	request.RequestID = requestIDFromHTTP(r)
	request.RemoteAddr = r.RemoteAddr
	request.UserAgent = r.UserAgent()
	request.ClientFingerprintHash = clientFingerprintHash(r)
	request.IdempotencyKey = idempotencyKey
	result, err := h.Service.SendOTP(r.Context(), request)
	if err != nil {
		writeOTPProblem(w, r, err)
		return
	}
	writeOTPJSON(w, http.StatusAccepted, result, request.RequestID)
}

func (h OTPHTTPHandler) Verify(w http.ResponseWriter, r *http.Request) {
	if h.Service == nil {
		writeOTPProblem(w, r, otpProblem("auth.identity_adapter_unavailable", 0, errors.New("OTP service unavailable")))
		return
	}
	idempotencyKey := r.Header.Get(idempotency.Header)
	if err := idempotency.ValidateKey(idempotencyKey); err != nil {
		writeOTPProblem(w, r, api.NewProblem(err.Error(), requestIDFromHTTP(r), nil, nil))
		return
	}
	body, err := readHTTPBody(r)
	if err != nil {
		writeOTPProblem(w, r, api.NewProblem(httpBodyProblemCode(err), requestIDFromHTTP(r), nil, nil))
		return
	}
	var request OTPVerifyRequest
	if err := json.Unmarshal(body, &request); err != nil {
		writeOTPProblem(w, r, api.NewProblem("request.invalid_json", requestIDFromHTTP(r), nil, nil))
		return
	}
	request.RequestID = requestIDFromHTTP(r)
	request.RemoteAddr = r.RemoteAddr
	request.UserAgent = r.UserAgent()
	request.IdempotencyKey = idempotencyKey
	request.CurrentSessionEvidence = currentSessionEvidence(r)
	result, err := h.Service.VerifyOTP(r.Context(), request)
	if err != nil {
		writeOTPProblem(w, r, err)
		return
	}
	RecordRouteTelemetryIdentity(r.Context(), RouteTelemetryIdentity{
		TenantID:  result.TenantID,
		ActorID:   result.IdentityContext.ActorID,
		ActorType: string(result.IdentityContext.ActorType),
	})
	w.Header().Set("Cache-Control", "no-store")
	if request.ClientSurface == OperatorWebClientSurface {
		expiresAt := result.IdentityContext.ExpiresAt.UTC()
		http.SetCookie(w, &http.Cookie{
			Name:     "zapna_kratos_session",
			Value:    result.SessionToken,
			Path:     "/",
			Expires:  expiresAt,
			MaxAge:   max(1, int(time.Until(expiresAt).Seconds())),
			HttpOnly: true,
			Secure:   !h.AllowInsecureLoopbackCookies || !loopbackRequestHost(r.Host),
			SameSite: http.SameSiteLaxMode,
		})
		result.SessionToken = ""
	} else {
		w.Header().Set(NativeSessionHeader, result.SessionToken)
		result.SessionToken = ""
	}
	writeOTPJSON(w, http.StatusOK, result, request.RequestID)
}

func loopbackRequestHost(hostport string) bool {
	host := strings.TrimSpace(hostport)
	if parsedHost, _, err := net.SplitHostPort(host); err == nil {
		host = parsedHost
	}
	host = strings.Trim(host, "[]")
	return strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback()
}

func writeOTPJSON(w http.ResponseWriter, status int, body any, requestID string) {
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
		RequestID:     requestID,
		APIVersion:    apiversioning.DefaultAPIVersion,
		SchemaVersion: apiversioning.DefaultSchemaVersion,
	})
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(authSuccessEnvelope(body, requestID))
}

func writeOTPProblem(w http.ResponseWriter, r *http.Request, err any) {
	requestID := requestIDFromHTTP(r)
	var problem api.Problem
	retryAfter := 0
	switch typed := err.(type) {
	case api.Problem:
		problem = typed
	case error:
		otpProblem := OTPProblemFromError(typed)
		if otpProblem.Code == "" || otpProblem.Code == "system.internal" {
			problem = api.NewProblem("system.internal", requestID, nil, nil)
		} else {
			meta := map[string]any(nil)
			if otpProblem.RetryAfterSeconds > 0 {
				meta = map[string]any{"retry_after_seconds": otpProblem.RetryAfterSeconds}
			}
			problem = api.NewProblem(otpProblem.Code, requestID, nil, meta)
		}
		retryAfter = otpProblem.RetryAfterSeconds
	default:
		problem = api.NewProblem("system.internal", requestID, nil, nil)
	}
	if problem.Code == "request.validation_failed" {
		problem = api.NewValidationProblem(requestID, api.ValidationDiagnostic{})
	}
	if retryAfter > 0 {
		w.Header().Set("Retry-After", fmt.Sprintf("%d", retryAfter))
	}
	apiversioning.ApplyProblemHeaders(w.Header(), requestID)
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}

func requestIDFromHTTP(r *http.Request) string {
	requestID := r.Header.Get(api.RequestIDHeader)
	if strings.TrimSpace(requestID) == "" {
		requestID, _ = api.ResolveRequestID("")
	}
	return requestID
}

func currentSessionEvidence(r *http.Request) string {
	if value := strings.TrimSpace(r.Header.Get("Authorization")); value != "" {
		return value
	}
	if cookie, err := r.Cookie("zapna_kratos_session"); err == nil {
		if value := strings.TrimSpace(cookie.Value); value != "" {
			return "Bearer " + value
		}
	}
	if value := strings.TrimSpace(r.Header.Get("X-Kratos-Session")); value != "" {
		return value
	}
	return ""
}

func clientFingerprintHash(r *http.Request) string {
	material := strings.TrimSpace(r.UserAgent())
	if material == "" {
		material = "unknown"
	}
	sum := sha256.Sum256([]byte("otp-client-fingerprint-v1\x00" + material))
	return "hmac-sha256:" + hex.EncodeToString(sum[:])
}

type OTPLatencyRecorder struct {
	mu       sync.Mutex
	sends    []time.Duration
	verifies []time.Duration
}

func (r *OTPLatencyRecorder) ObserveOTPSend(duration time.Duration) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sends = append(r.sends, observedOTPLatency(duration))
}

func (r *OTPLatencyRecorder) ObserveOTPVerify(duration time.Duration) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.verifies = append(r.verifies, observedOTPLatency(duration))
}

func (r *OTPLatencyRecorder) SendCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.sends)
}

func (r *OTPLatencyRecorder) VerifyCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.verifies)
}

func (r *OTPLatencyRecorder) SendP95() time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	return durationP95(r.sends)
}

func (r *OTPLatencyRecorder) VerifyP95() time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	return durationP95(r.verifies)
}

func durationP95(values []time.Duration) time.Duration {
	if len(values) == 0 {
		return 0
	}
	copied := append([]time.Duration(nil), values...)
	sort.Slice(copied, func(i, j int) bool { return copied[i] < copied[j] })
	index := int(0.95*float64(len(copied))) - 1
	if index < 0 {
		index = 0
	}
	if index >= len(copied) {
		index = len(copied) - 1
	}
	return copied[index]
}

func observedOTPLatency(duration time.Duration) time.Duration {
	if duration <= 0 {
		return time.Nanosecond
	}
	return duration
}
