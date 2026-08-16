package owneronboarding

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
)

type recordingOwnerOTPDecisionStore struct {
	record            authstepup.ProofSendDecisionRecord
	events            []audit.SecurityEvent
	dispatchClaimHash []byte
	accepted          int
	acceptErr         error
}

func (s *recordingOwnerOTPDecisionStore) LookupOTPSendDecision(
	_ context.Context,
	flowHash []byte,
) (authstepup.ProofSendDecisionRecord, error) {
	if len(s.record.KratosFlowRefHash) == 0 ||
		!bytes.Equal(s.record.KratosFlowRefHash, flowHash) {
		return authstepup.ProofSendDecisionRecord{}, authstepup.ErrOTPSendDecisionNotFound
	}
	return s.record, nil
}

func (s *recordingOwnerOTPDecisionStore) RecordOTPSendDecision(
	_ context.Context,
	record authstepup.ProofSendDecisionRecord,
	event audit.SecurityEvent,
) error {
	s.record = record
	s.events = append(s.events, event)
	return nil
}

func (s *recordingOwnerOTPDecisionStore) ClaimOTPSendWidgetDispatch(
	_ context.Context,
	flowHash []byte,
	dispatchClaimHash []byte,
	_ time.Time,
	event audit.SecurityEvent,
) (bool, error) {
	if !bytes.Equal(s.record.KratosFlowRefHash, flowHash) ||
		s.record.Status != authstepup.ProofSendStatusQueued ||
		len(s.dispatchClaimHash) != 0 {
		return false, nil
	}
	s.dispatchClaimHash = append([]byte(nil), dispatchClaimHash...)
	s.events = append(s.events, event)
	return true, nil
}

func (s *recordingOwnerOTPDecisionStore) RecordOTPSendWidgetProviderAccepted(
	_ context.Context,
	flowHash []byte,
	dispatchClaimHash []byte,
	providerMessageRef string,
	providerMessageRefHash []byte,
	expiresAt time.Time,
	event audit.SecurityEvent,
) error {
	if s.acceptErr != nil {
		return s.acceptErr
	}
	if !bytes.Equal(s.record.KratosFlowRefHash, flowHash) {
		return errors.New("proof flow mismatch")
	}
	if !bytes.Equal(s.dispatchClaimHash, dispatchClaimHash) {
		return errors.New("dispatch claim mismatch")
	}
	s.record.Status = authstepup.ProofSendStatusSent
	s.record.ProviderMessageRef = providerMessageRef
	s.record.ProviderMessageRefHash = append([]byte(nil), providerMessageRefHash...)
	s.record.ExpiresAt = expiresAt
	s.events = append(s.events, event)
	s.accepted++
	return nil
}

func TestInitialOwnerOTPDoesNotRedispatchAfterProviderSuccessPersistenceFailure(t *testing.T) {
	store := &recordingOwnerOTPDecisionStore{
		acceptErr: errors.New("database write unavailable"),
	}
	provider := &recordingMSG91OwnerProvider{
		sendResult: authstepup.MSG91SendResult{
			ProviderRequestID: "msg91-request-owner-ambiguous",
		},
	}
	service, err := NewInitialOwnerOTP(
		store,
		provider,
		bytes.Repeat([]byte{0x44}, 32),
	)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 12, 14, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	request := authstepup.OTPSendRequest{
		PhoneE164:         "+919876543210",
		Purpose:           authstepup.ProofPurposeInitialOwnerSignup,
		TenantHint:        "10000000-0000-4000-8000-000000000051",
		RegisterIfMissing: true,
		ClientSurface:     "owner_portal",
		RequestID:         "10000000-0000-4000-8000-000000000052",
		RemoteAddr:        "127.0.0.1:4321",
		IdempotencyKey:    "owner-otp-send-ambiguous",
	}
	if _, err := service.SendOTP(context.Background(), request); !errors.Is(err, ErrSignupUnavailable) {
		t.Fatalf("first send error = %v", err)
	}
	if _, err := service.SendOTP(context.Background(), request); !errors.Is(err, ErrSignupUnavailable) {
		t.Fatalf("retry send error = %v", err)
	}
	if len(provider.sends) != 1 {
		t.Fatalf("provider sends = %d, want exactly one", len(provider.sends))
	}
	if len(store.dispatchClaimHash) != 32 ||
		store.record.Status != authstepup.ProofSendStatusQueued {
		t.Fatalf(
			"claim_bytes=%d status=%q",
			len(store.dispatchClaimHash),
			store.record.Status,
		)
	}
}

type recordingMSG91OwnerProvider struct {
	mu            sync.Mutex
	sends         []string
	verifications [][2]string
	sendResult    authstepup.MSG91SendResult
	sendErr       error
	verifyErr     error
}

func (p *recordingMSG91OwnerProvider) SendOTP(
	_ context.Context,
	phoneE164 string,
) (authstepup.MSG91SendResult, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sends = append(p.sends, phoneE164)
	return p.sendResult, p.sendErr
}

func (p *recordingMSG91OwnerProvider) VerifyOTP(
	_ context.Context,
	providerRequestID string,
	_ string,
	code string,
) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.verifications = append(p.verifications, [2]string{providerRequestID, code})
	return p.verifyErr
}

func (p *recordingMSG91OwnerProvider) sendCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.sends)
}

func TestInitialOwnerOTPStartsOneDurableMSG91ChallengeAndReplaysWithoutResend(t *testing.T) {
	store := &recordingOwnerOTPDecisionStore{}
	provider := &recordingMSG91OwnerProvider{
		sendResult: authstepup.MSG91SendResult{ProviderRequestID: "msg91-request-owner-013"},
	}
	service, err := NewInitialOwnerOTP(
		store,
		provider,
		bytes.Repeat([]byte{0x44}, 32),
	)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 10, 4, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	request := authstepup.OTPSendRequest{
		PhoneE164:         "+919876543210",
		Purpose:           authstepup.ProofPurposeInitialOwnerSignup,
		TenantHint:        "10000000-0000-4000-8000-000000000041",
		RegisterIfMissing: true,
		ClientSurface:     "owner_portal",
		RequestID:         "10000000-0000-4000-8000-000000000042",
		RemoteAddr:        "127.0.0.1:4321",
		IdempotencyKey:    "owner-otp-send-idempotency",
	}
	first, err := service.SendOTP(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := service.SendOTP(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if replayed != first || len(provider.sends) != 1 || store.accepted != 1 {
		t.Fatalf(
			"replay=%#v first=%#v sends=%d accepted=%d",
			replayed,
			first,
			len(provider.sends),
			store.accepted,
		)
	}
	if first.ProofFlowRef == "" || first.DeliveryHint != "if_allowed" ||
		first.ExpiresInSeconds != authstepup.DefaultOTPExpiresInSeconds {
		t.Fatalf("response = %#v", first)
	}
	if len(store.record.PhoneHMAC) != 32 ||
		bytes.Contains(store.record.PhoneHMAC, []byte(request.PhoneE164)) ||
		len(store.record.ProviderMessageRefHash) != 32 {
		t.Fatal("durable OTP decision contains unsafe provider authority")
	}
}

func TestInitialOwnerOTPVerificationUsesTheBoundOpaqueProviderRequest(t *testing.T) {
	store := &recordingOwnerOTPDecisionStore{}
	provider := &recordingMSG91OwnerProvider{
		sendResult: authstepup.MSG91SendResult{
			ProviderRequestID: "msg91-request-owner-013",
		},
	}
	service, err := NewInitialOwnerOTP(
		store,
		provider,
		bytes.Repeat([]byte{0x44}, 32),
	)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 12, 10, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	sent, err := service.SendOTP(context.Background(), authstepup.OTPSendRequest{
		PhoneE164:         "+919876543210",
		Purpose:           authstepup.ProofPurposeInitialOwnerSignup,
		TenantHint:        "10000000-0000-4000-8000-000000000041",
		RegisterIfMissing: true,
		ClientSurface:     "owner_portal",
		RequestID:         "10000000-0000-4000-8000-000000000042",
		RemoteAddr:        "127.0.0.1:4321",
		IdempotencyKey:    "owner-otp-send-idempotency",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.VerifyOTP(
		context.Background(),
		sent.ProofFlowRef,
		"+919876543210",
		"123456",
	); err != nil {
		t.Fatal(err)
	}
	if len(provider.verifications) != 1 ||
		provider.verifications[0] != [2]string{
			"msg91-request-owner-013",
			"123456",
		} {
		t.Fatalf("provider verification = %#v", provider.verifications)
	}
	if err := service.VerifyOTP(
		context.Background(),
		sent.ProofFlowRef,
		"+919876543211",
		"123456",
	); !errors.Is(err, authstepup.ErrMSG91Unavailable) {
		t.Fatalf("mismatched phone error = %v", err)
	}
}
