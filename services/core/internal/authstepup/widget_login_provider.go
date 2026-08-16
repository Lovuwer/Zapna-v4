package authstepup

import (
	"context"
	"crypto/hmac"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

type MSG91WidgetLoginProvider struct {
	MSG91            WidgetOTPTransport
	PhoneHasher      PhoneHasher
	ReferenceHasher  ReferenceHasher
	AccountResolver  OTPAccountResolver
	SessionIssuer    WidgetIdentitySessionIssuer
	DeviceEnrollment DeviceBindingEnrollmentAPI
	EvidenceResolver SessionEvidenceResolver
	CustomerTenantID string
	Now              func() time.Time
}

func (p *MSG91WidgetLoginProvider) OTPProviderHealth(context.Context) ProviderHealth {
	if p == nil || p.MSG91 == nil || !p.ReferenceHasher.Available() ||
		p.AccountResolver == nil || p.SessionIssuer == nil ||
		p.DeviceEnrollment == nil || p.EvidenceResolver == nil {
		return ProviderHealth{Available: false}
	}
	return ProviderHealth{Available: true}
}

func (p *MSG91WidgetLoginProvider) StartOTPFlow(
	ctx context.Context,
	request OTPProviderSendRequest,
) (OTPProviderSendResult, error) {
	if !p.OTPProviderHealth(ctx).Available || request.Phone.E164 == "" {
		return OTPProviderSendResult{}, ErrMSG91Unavailable
	}
	sent, err := p.MSG91.SendOTP(ctx, request.Phone.E164)
	if err != nil {
		return OTPProviderSendResult{}, err
	}
	refHash, err := decodeHMACReference(p.ReferenceHasher.reference(
		"msg91_widget_request",
		sent.ProviderRequestID,
	))
	if err != nil {
		return OTPProviderSendResult{}, err
	}
	return OTPProviderSendResult{
		ProofFlowRef:           request.ProofFlowRef,
		ExpiresInSeconds:       DefaultOTPExpiresInSeconds,
		RetryAfterSeconds:      DefaultOTPRetryAfterSeconds,
		ProviderMessageRef:     sent.ProviderRequestID,
		ProviderMessageRefHash: refHash,
	}, nil
}

func (p *MSG91WidgetLoginProvider) VerifyOTPFlow(
	ctx context.Context,
	request OTPProviderVerifyRequest,
) (OTPProviderVerifyResult, error) {
	if !p.OTPProviderHealth(ctx).Available ||
		request.SendDecision.Purpose != ProofPurposeLogin ||
		!msg91TokenPattern.MatchString(strings.TrimSpace(request.SendDecision.ProviderMessageRef)) {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusAdapterUnavailable}, nil
	}
	phone, err := p.MSG91.VerifyOTPIdentity(
		ctx,
		request.SendDecision.ProviderMessageRef,
		request.OTPCode,
	)
	if errors.Is(err, ErrMSG91OTPInvalid) {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusInvalid, Purpose: ProofPurposeLogin}, nil
	}
	if errors.Is(err, ErrMSG91OTPExpired) {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusExpired, Purpose: ProofPurposeLogin}, nil
	}
	if err != nil {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusAdapterUnavailable, Purpose: ProofPurposeLogin}, nil
	}
	phoneHMAC, err := p.PhoneHasher.HMAC(phone)
	if err != nil || !hmac.Equal(phoneHMAC, request.SendDecision.PhoneHMAC) {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusInvalid, Purpose: ProofPurposeLogin}, nil
	}
	account, err := p.AccountResolver.LookupActorByPhone(ctx, OTPAccountLookupRequest{
		PhoneHMAC:          phoneHMAC,
		Purpose:            ProofPurposeLogin,
		RegisterIfMissing:  request.SendDecision.RegisterIfMissing,
		ClientSurface:      request.ClientSurface,
		RequestID:          request.RequestID,
		IdempotencyKeyHash: request.IdempotencyKeyHash,
	})
	if err != nil || account.ActorType == "" ||
		(request.SendDecision.ActorID != "" && request.SendDecision.ActorID != account.ActorID) ||
		(request.SendDecision.TenantID != "" && request.SendDecision.TenantID != account.TenantID) {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusAdapterUnavailable, Purpose: ProofPurposeLogin}, nil
	}
	session, err := p.SessionIssuer.IssueWidgetIdentitySession(ctx, WidgetIdentitySessionRequest{
		Phone:             phone,
		Account:           account,
		RegisterIfMissing: request.SendDecision.RegisterIfMissing,
	})
	if err != nil {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusAdapterUnavailable, Purpose: ProofPurposeLogin}, nil
	}
	proof, err := ParseDeviceBindingProof(request.DeviceBindingProof)
	if err != nil {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusDeviceBindingFailed, Purpose: ProofPurposeLogin}, nil
	}
	body, err := json.Marshal(DeviceBindingEnrollmentRequest{
		ClientSurface:       request.ClientSurface,
		DeviceBindingID:     proof.DeviceBindingID,
		DeviceBindingSecret: proof.Secret,
		AppVersion:          request.AppVersion,
		RuntimeVersion:      request.RuntimeVersion,
	})
	if err != nil {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusAdapterUnavailable, Purpose: ProofPurposeLogin}, nil
	}
	_, err = p.DeviceEnrollment.EnrollDevice(ctx, DeviceBindingEnrollmentRequest{
		ClientSurface:       request.ClientSurface,
		DeviceBindingID:     proof.DeviceBindingID,
		DeviceBindingSecret: proof.Secret,
		AppVersion:          request.AppVersion,
		RuntimeVersion:      request.RuntimeVersion,
		RawSessionEvidence:  "Bearer " + session.SessionToken,
		RequestID:           request.RequestID,
		Method:              http.MethodPost,
		Path:                "/v1/auth/session/device-bind",
		Body:                body,
		IdempotencyKey:      widgetEnrollmentIdempotencyKey(request),
	})
	if err != nil {
		log.Printf("widget OTP device enrollment failed class=%s", widgetEnrollmentFailureClass(err))
		return OTPProviderVerifyResult{Status: OTPVerifyStatusDeviceBindingFailed, Purpose: ProofPurposeLogin}, nil
	}
	return p.verifiedSessionResult(
		ctx,
		session,
		request.DeviceBindingProof,
		request.ClientSurface,
		request.RequestID,
		account,
		request.SendDecision,
	)
}

func widgetEnrollmentFailureClass(err error) string {
	switch SessionProblemFromError(err).Code {
	case "request.validation_failed":
		return "request_invalid"
	case CodeIdentitySessionInvalid:
		return "session_invalid"
	case CodeIdentityAdapterUnavailable:
		return "adapter_unavailable"
	case CodePermissionDenied:
		return "permission_denied"
	case "auth.audit_unavailable":
		return "audit_unavailable"
	case "idempotency.in_progress", "idempotency.key_reuse", "idempotency.key_invalid":
		return "idempotency"
	default:
		return "unknown"
	}
}

func (p *MSG91WidgetLoginProvider) RefreshVerifiedOTPFlow(
	ctx context.Context,
	request OTPProviderRefreshRequest,
) (OTPProviderVerifyResult, error) {
	if !p.refreshProviderAvailable() ||
		request.SendDecision.Status != ProofSendStatusFlowCompleted ||
		request.Handoff.Purpose != ProofPurposeLogin ||
		request.Handoff.ActorID != request.SendDecision.ActorID ||
		request.Handoff.TenantID != request.SendDecision.TenantID {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusAdapterUnavailable, Purpose: ProofPurposeLogin}, nil
	}
	phone, err := NewIndiaPhoneNormalizer().Normalize(request.PhoneE164)
	if err != nil {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusInvalid, Purpose: ProofPurposeLogin}, nil
	}
	phoneHMAC, err := p.PhoneHasher.HMAC(phone)
	if err != nil || !hmac.Equal(phoneHMAC, request.SendDecision.PhoneHMAC) {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusInvalid, Purpose: ProofPurposeLogin}, nil
	}
	proof, err := ParseDeviceBindingProof(request.DeviceBindingProof)
	if err != nil || proof.DeviceBindingID != request.Handoff.DeviceBindingID {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusDeviceBindingFailed, Purpose: ProofPurposeLogin}, nil
	}
	account := OTPAccountLookupResult{
		Known:     true,
		ActorID:   request.Handoff.ActorID,
		ActorType: request.Handoff.ActorType,
		TenantID:  request.Handoff.TenantID,
	}
	session, err := p.SessionIssuer.IssueWidgetIdentitySession(ctx, WidgetIdentitySessionRequest{
		Phone:   phone,
		Account: account,
	})
	if err != nil {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusAdapterUnavailable, Purpose: ProofPurposeLogin}, nil
	}
	return p.verifiedSessionResult(
		ctx,
		session,
		request.DeviceBindingProof,
		request.ClientSurface,
		request.RequestID,
		account,
		request.SendDecision,
	)
}

func (p *MSG91WidgetLoginProvider) refreshProviderAvailable() bool {
	return p != nil &&
		len(p.PhoneHasher.key) >= 32 &&
		p.ReferenceHasher.Available() &&
		p.SessionIssuer != nil &&
		p.EvidenceResolver != nil
}

func (p *MSG91WidgetLoginProvider) verifiedSessionResult(
	ctx context.Context,
	session WidgetIdentitySession,
	deviceBindingProof string,
	clientSurface string,
	requestID string,
	account OTPAccountLookupResult,
	sendDecision ProofSendDecisionRecord,
) (OTPProviderVerifyResult, error) {
	proof, err := ParseDeviceBindingProof(deviceBindingProof)
	if err != nil {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusDeviceBindingFailed, Purpose: ProofPurposeLogin}, nil
	}
	resolved, err := p.EvidenceResolver.ResolveSessionEvidence(ctx, SessionEvidenceRequest{
		RawSessionEvidence: "Bearer " + session.SessionToken,
		DeviceBindingProof: deviceBindingProof,
		ClientSurface:      clientSurface,
		RequestID:          requestID,
		Operation:          "widget_otp_login",
	})
	if err != nil {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusAdapterUnavailable, Purpose: ProofPurposeLogin}, nil
	}
	decision := ValidateKratosEvidence(resolved.Evidence, EvidencePolicy{
		Now:                    p.now(),
		RequiredAssuranceLevel: AssuranceLevel1,
		ReferenceHasher:        p.ReferenceHasher,
	})
	if !decision.Allowed {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusAdapterUnavailable, Purpose: ProofPurposeLogin}, nil
	}
	tenantID := strings.TrimSpace(account.TenantID)
	actorID := strings.TrimSpace(account.ActorID)
	actorType := account.ActorType
	if actorType == ActorTypeCustomer {
		tenantID = strings.TrimSpace(p.CustomerTenantID)
		identityDigest, digestErr := p.ReferenceHasher.KratosIdentityDigest(resolved.Evidence.KratosIdentityID)
		if digestErr != nil {
			return OTPProviderVerifyResult{Status: OTPVerifyStatusAdapterUnavailable, Purpose: ProofPurposeLogin}, nil
		}
		actorID = CustomerActorIDFromIdentityDigest(identityDigest)
	}
	if uuid.Validate(actorID) != nil || uuid.Validate(tenantID) != nil {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusAdapterUnavailable, Purpose: ProofPurposeLogin}, nil
	}
	sessionID, err := DeriveZapnaSessionID(p.ReferenceHasher, resolved.Evidence.RawKratosSessionID)
	if err != nil {
		return OTPProviderVerifyResult{Status: OTPVerifyStatusAdapterUnavailable, Purpose: ProofPurposeLogin}, nil
	}
	return OTPProviderVerifyResult{
		Status:          OTPVerifyStatusVerified,
		Purpose:         ProofPurposeLogin,
		ProofFlowTTL:    sendDecision.ExpiresAt.Sub(p.now()),
		SessionID:       sessionID,
		DeviceBindingID: proof.DeviceBindingID,
		SessionToken:    session.SessionToken,
		TenantID:        tenantID,
		IdentityContext: OTPIdentityContext{
			ActorID:        actorID,
			ActorType:      actorType,
			AssuranceLevel: AssuranceLevel1,
			RiskLevel:      "low",
			ExpiresAt:      resolved.Evidence.ExpiresAt,
		},
	}, nil
}

func (p *MSG91WidgetLoginProvider) now() time.Time {
	if p != nil && p.Now != nil {
		return p.Now().UTC()
	}
	return time.Now().UTC()
}

func widgetEnrollmentIdempotencyKey(request OTPProviderVerifyRequest) string {
	namespace := uuid.MustParse("861784ba-dc41-46b2-aae3-843d15a80bc2")
	return uuid.NewSHA1(namespace, []byte(
		request.IdempotencyKeyHash+"\x00"+request.DeviceBindingProof,
	)).String()
}
