package owneronboarding

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
)

type recordingOwnerOTPDecisionStore struct {
	record   authstepup.ProofSendDecisionRecord
	events   []audit.SecurityEvent
	accepted int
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

func (s *recordingOwnerOTPDecisionStore) RecordOTPSendWidgetProviderAccepted(
	_ context.Context,
	flowHash []byte,
	providerMessageRef string,
	providerMessageRefHash []byte,
	expiresAt time.Time,
	event audit.SecurityEvent,
) error {
	if !bytes.Equal(s.record.KratosFlowRefHash, flowHash) {
		return errors.New("proof flow mismatch")
	}
	s.record.Status = authstepup.ProofSendStatusSent
	s.record.ProviderMessageRef = providerMessageRef
	s.record.ProviderMessageRefHash = append([]byte(nil), providerMessageRefHash...)
	s.record.ExpiresAt = expiresAt
	s.events = append(s.events, event)
	s.accepted++
	return nil
}

type recordingMSG91OwnerProvider struct {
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
	p.sends = append(p.sends, phoneE164)
	return p.sendResult, p.sendErr
}

func (p *recordingMSG91OwnerProvider) VerifyOTP(
	_ context.Context,
	providerRequestID string,
	_ string,
	code string,
) error {
	p.verifications = append(p.verifications, [2]string{providerRequestID, code})
	return p.verifyErr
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
