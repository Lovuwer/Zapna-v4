package owneronboarding

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
)

type InitialOwnerOTPDecisionStore interface {
	LookupOTPSendDecision(context.Context, []byte) (authstepup.ProofSendDecisionRecord, error)
	RecordOTPSendDecision(context.Context, authstepup.ProofSendDecisionRecord, audit.SecurityEvent) error
	ClaimOTPSendWidgetDispatch(
		context.Context,
		[]byte,
		[]byte,
		time.Time,
		audit.SecurityEvent,
	) (bool, error)
	RecordOTPSendWidgetProviderAccepted(
		context.Context,
		[]byte,
		[]byte,
		string,
		[]byte,
		time.Time,
		audit.SecurityEvent,
	) error
}

type InitialOwnerOTPProvider interface {
	SendOTP(context.Context, string) (authstepup.MSG91SendResult, error)
	VerifyOTP(context.Context, string, string, string) error
}

type InitialOwnerOTP struct {
	decisionStore InitialOwnerOTPDecisionStore
	provider      InitialOwnerOTPProvider
	normalizer    authstepup.IndiaPhoneNormalizer
	phoneHasher   authstepup.PhoneHasher
	refHasher     authstepup.ReferenceHasher
	flowKey       []byte
	now           func() time.Time
	newID         func() string
}

func NewInitialOwnerOTP(
	store InitialOwnerOTPDecisionStore,
	provider InitialOwnerOTPProvider,
	hmacKey []byte,
) (*InitialOwnerOTP, error) {
	if store == nil || provider == nil || len(hmacKey) < sha256.Size {
		return nil, ErrSignupUnavailable
	}
	referenceHasher, err := authstepup.NewReferenceHasher(hmacKey)
	if err != nil {
		return nil, ErrSignupUnavailable
	}
	key := append([]byte(nil), hmacKey...)
	return &InitialOwnerOTP{
		decisionStore: store,
		provider:      provider,
		normalizer:    authstepup.NewIndiaPhoneNormalizer(),
		phoneHasher:   authstepup.NewPhoneHasher(hmacKey),
		refHasher:     referenceHasher,
		flowKey:       key,
		now:           time.Now,
		newID:         uuid.NewString,
	}, nil
}

func (s *InitialOwnerOTP) SendOTP(
	ctx context.Context,
	request authstepup.OTPSendRequest,
) (authstepup.OTPSendResponse, error) {
	if s == nil || s.decisionStore == nil || s.provider == nil ||
		s.now == nil || s.newID == nil ||
		request.Purpose != authstepup.ProofPurposeInitialOwnerSignup ||
		!request.RegisterIfMissing ||
		request.ClientSurface != "owner_portal" {
		return authstepup.OTPSendResponse{}, ErrSignupUnavailable
	}
	attemptID, err := uuid.Parse(strings.TrimSpace(request.TenantHint))
	if err != nil || attemptID == uuid.Nil {
		return authstepup.OTPSendResponse{}, ErrSignupUnavailable
	}
	phone, err := s.normalizer.Normalize(request.PhoneE164)
	if err != nil {
		return authstepup.OTPSendResponse{}, ErrSignupUnavailable
	}
	phoneHMAC, err := s.phoneHasher.HMAC(phone)
	if err != nil || len(phoneHMAC) != sha256.Size {
		return authstepup.OTPSendResponse{}, ErrSignupUnavailable
	}
	proofFlowRef := s.proofFlowRef(attemptID, request.IdempotencyKey)
	proofFlowHash, err := s.refHasher.ProofFlowRefDigest(proofFlowRef)
	if err != nil || len(proofFlowHash) != sha256.Size {
		return authstepup.OTPSendResponse{}, ErrSignupUnavailable
	}
	now := s.now().UTC().Truncate(time.Microsecond)
	expiresAt := now.Add(time.Duration(authstepup.DefaultOTPExpiresInSeconds) * time.Second)
	record, err := s.decisionStore.LookupOTPSendDecision(ctx, proofFlowHash)
	switch {
	case err == nil:
		if !equalDigest(record.PhoneHMAC, phoneHMAC) ||
			record.Purpose != authstepup.ProofPurposeInitialOwnerSignup ||
			!equalDigest(record.KratosFlowRefHash, proofFlowHash) ||
			!record.ExpiresAt.After(now) {
			return authstepup.OTPSendResponse{}, ErrSignupUnavailable
		}
		if record.Status == authstepup.ProofSendStatusSent {
			if !safeOpaqueReference(record.ProviderMessageRef) {
				return authstepup.OTPSendResponse{}, ErrSignupUnavailable
			}
			return ownerOTPSendResponse(proofFlowRef, now, record.ExpiresAt), nil
		}
		if record.Status != authstepup.ProofSendStatusQueued {
			return authstepup.OTPSendResponse{}, ErrSignupUnavailable
		}
		expiresAt = record.ExpiresAt.UTC()
	case errors.Is(err, authstepup.ErrOTPSendDecisionNotFound):
		ipHash := ownerOTPIPHash(s.flowKey, request.RemoteAddr)
		event, eventErr := s.sendEvent(
			request,
			phoneHMAC,
			ipHash,
			authstepup.ProofSendStatusQueued,
			now,
		)
		if eventErr != nil {
			return authstepup.OTPSendResponse{}, ErrSignupUnavailable
		}
		record, err = authstepup.NewProofSendDecisionRecord(authstepup.ProofSendDecisionInput{
			ID:                s.newID(),
			KratosFlowRefHash: proofFlowHash,
			PhoneHMAC:         phoneHMAC,
			Purpose:           request.Purpose,
			Channel:           authstepup.ProofChannelSMS,
			Status:            authstepup.ProofSendStatusQueued,
			RiskDecisionID:    s.newID(),
			CreatedAt:         now,
			ExpiresAt:         expiresAt,
		})
		if err != nil {
			return authstepup.OTPSendResponse{}, ErrSignupUnavailable
		}
		if err := s.decisionStore.RecordOTPSendDecision(ctx, record, event); err != nil {
			return authstepup.OTPSendResponse{}, ErrSignupUnavailable
		}
	default:
		return authstepup.OTPSendResponse{}, ErrSignupUnavailable
	}

	dispatchClaimHash := ownerOTPDispatchClaimHash(s.flowKey, s.newID())
	claimEvent, err := s.sendEvent(
		request,
		phoneHMAC,
		ownerOTPIPHash(s.flowKey, request.RemoteAddr),
		authstepup.ProofSendStatusQueued,
		now,
	)
	if err != nil {
		return authstepup.OTPSendResponse{}, ErrSignupUnavailable
	}
	claimed, err := s.decisionStore.ClaimOTPSendWidgetDispatch(
		ctx,
		proofFlowHash,
		dispatchClaimHash,
		now,
		claimEvent,
	)
	if err != nil || !claimed {
		return authstepup.OTPSendResponse{}, ErrSignupUnavailable
	}

	providerResult, err := s.provider.SendOTP(ctx, phone.E164)
	if err != nil {
		// The provider outcome may be ambiguous. Keep the durable claim so a
		// retry cannot issue a second OTP for this challenge.
		return authstepup.OTPSendResponse{}, ErrSignupUnavailable
	}
	providerRefHash := sha256.Sum256(
		[]byte("msg91_provider_request\x00" + providerResult.ProviderRequestID),
	)
	acceptedEvent, err := s.sendEvent(
		request,
		phoneHMAC,
		ownerOTPIPHash(s.flowKey, request.RemoteAddr),
		authstepup.ProofSendStatusSent,
		now,
	)
	if err != nil {
		return authstepup.OTPSendResponse{}, ErrSignupUnavailable
	}
	if err := s.decisionStore.RecordOTPSendWidgetProviderAccepted(
		ctx,
		proofFlowHash,
		dispatchClaimHash,
		providerResult.ProviderRequestID,
		providerRefHash[:],
		expiresAt,
		acceptedEvent,
	); err != nil {
		return authstepup.OTPSendResponse{}, ErrSignupUnavailable
	}
	return ownerOTPSendResponse(proofFlowRef, now, expiresAt), nil
}

func ownerOTPDispatchClaimHash(key []byte, nonce string) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte("owner-signup-otp-dispatch-claim-v1"))
	_, _ = mac.Write([]byte{0})
	_, _ = mac.Write([]byte(nonce))
	return mac.Sum(nil)
}

func (s *InitialOwnerOTP) VerifyOTP(
	ctx context.Context,
	proofFlowRef string,
	phoneE164 string,
	code string,
) error {
	if s == nil || s.decisionStore == nil || s.provider == nil || s.now == nil {
		return authstepup.ErrMSG91Unavailable
	}
	phone, err := s.normalizer.Normalize(phoneE164)
	if err != nil {
		return authstepup.ErrMSG91Request
	}
	phoneHMAC, err := s.phoneHasher.HMAC(phone)
	if err != nil || len(phoneHMAC) != sha256.Size {
		return authstepup.ErrMSG91Unavailable
	}
	proofFlowHash, err := s.refHasher.ProofFlowRefDigest(
		strings.TrimSpace(proofFlowRef),
	)
	if err != nil || len(proofFlowHash) != sha256.Size {
		return authstepup.ErrMSG91Request
	}
	record, err := s.decisionStore.LookupOTPSendDecision(ctx, proofFlowHash)
	if err != nil {
		return authstepup.ErrMSG91Unavailable
	}
	now := s.now().UTC().Truncate(time.Microsecond)
	if !equalDigest(record.KratosFlowRefHash, proofFlowHash) ||
		!equalDigest(record.PhoneHMAC, phoneHMAC) ||
		record.Purpose != authstepup.ProofPurposeInitialOwnerSignup ||
		record.Status != authstepup.ProofSendStatusSent ||
		!record.ExpiresAt.After(now) ||
		!safeOpaqueReference(record.ProviderMessageRef) {
		return authstepup.ErrMSG91Unavailable
	}
	return s.provider.VerifyOTP(
		ctx,
		record.ProviderMessageRef,
		phone.E164,
		code,
	)
}

func (s *InitialOwnerOTP) proofFlowRef(
	attemptID uuid.UUID,
	idempotencyKey string,
) string {
	mac := hmac.New(sha256.New, s.flowKey)
	_, _ = mac.Write([]byte("owner-signup-proof-flow-v2"))
	_, _ = mac.Write([]byte{0})
	_, _ = mac.Write([]byte(attemptID.String()))
	_, _ = mac.Write([]byte{0})
	_, _ = mac.Write([]byte(strings.TrimSpace(idempotencyKey)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (s *InitialOwnerOTP) sendEvent(
	request authstepup.OTPSendRequest,
	phoneHMAC []byte,
	ipHash []byte,
	status authstepup.ProofSendStatus,
	now time.Time,
) (audit.SecurityEvent, error) {
	return authstepup.NewSecurityEvent(
		authstepup.EventAuthOTPRequested,
		authstepup.SecurityEventInput{
			EventID:    s.newID(),
			PhoneHMAC:  phoneHMAC,
			IPHash:     ipHash,
			RequestID:  request.RequestID,
			Result:     string(status),
			ReasonCode: "none",
			RiskLevel:  "low",
			CreatedAt:  now,
			Payload: map[string]any{
				"purpose":             string(request.Purpose),
				"retry_after_seconds": authstepup.DefaultOTPRetryAfterSeconds,
			},
		},
	)
}

func ownerOTPSendResponse(
	proofFlowRef string,
	now time.Time,
	expiresAt time.Time,
) authstepup.OTPSendResponse {
	remaining := int(expiresAt.Sub(now) / time.Second)
	if remaining < 1 {
		remaining = 1
	}
	if remaining > authstepup.DefaultOTPExpiresInSeconds {
		remaining = authstepup.DefaultOTPExpiresInSeconds
	}
	return authstepup.OTPSendResponse{
		ProofFlowRef:      proofFlowRef,
		DeliveryHint:      "if_allowed",
		ExpiresInSeconds:  remaining,
		RetryAfterSeconds: authstepup.DefaultOTPRetryAfterSeconds,
	}
}

func ownerOTPIPHash(key []byte, remoteAddr string) []byte {
	host := strings.TrimSpace(remoteAddr)
	if parsed, _, err := net.SplitHostPort(host); err == nil {
		host = parsed
	}
	if host == "" {
		host = "unavailable"
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte("owner-signup-ip"))
	_, _ = mac.Write([]byte{0})
	_, _ = mac.Write([]byte(host))
	return mac.Sum(nil)
}
