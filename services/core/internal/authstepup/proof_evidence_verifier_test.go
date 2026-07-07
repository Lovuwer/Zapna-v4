package authstepup

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestOTPVerifiedHandoffProofEvidenceVerifierAcceptsBoundStepUpProofFlowRef(t *testing.T) {
	now := time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC)
	hasher := mustReferenceHasher(t)
	proofRef := "pf_step_up_verified_001"
	proofHash, err := decodeHMACReference(hasher.reference("proof_flow_ref", proofRef))
	if err != nil {
		t.Fatalf("proof ref hash: %v", err)
	}
	store := fakeOTPVerifiedHandoffProofStore{record: OTPVerifiedHandoffProofRecord{
		ProofFlowRefHash: proofHash,
		TenantID:         challengeTestTenantID,
		Purpose:          ProofPurposeStepUp,
		ActorID:          challengeTestActorID,
		ActorType:        ActorTypeCustomer,
		SessionID:        challengeTestSession,
		DeviceBindingID:  challengeTestDeviceID,
		VerifiedAt:       now.Add(time.Second),
		ExpiresAt:        now.Add(2 * time.Minute),
	}}
	verifier := OTPVerifiedHandoffProofEvidenceVerifier{
		ReferenceHasher: hasher,
		Store:           store,
		Now:             func() time.Time { return now.Add(3 * time.Second) },
	}

	result, err := verifier.VerifyStepUpProofEvidence(context.Background(), StepUpProofEvidenceRequest{
		ChallengeID:        "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		ActorID:            challengeTestActorID,
		ActorType:          ActorTypeCustomer,
		TenantID:           challengeTestTenantID,
		SessionID:          challengeTestSession,
		DeviceBindingID:    challengeTestDeviceID,
		ProofMethod:        ProofMethodOTP,
		ProofEvidenceRef:   proofRef,
		ChallengeCreatedAt: now,
		ChallengeExpiresAt: now.Add(3 * time.Minute),
	})
	if err != nil {
		t.Fatalf("VerifyStepUpProofEvidence: %v", err)
	}
	if !result.Verified || result.Method != ProofMethodOTP || !result.CompletedAt.Equal(now.Add(time.Second)) {
		t.Fatalf("result = %#v, want verified OTP proof", result)
	}
	if strings.Contains(result.SafeEvidenceRefHash, proofRef) {
		t.Fatalf("safe evidence hash leaked raw proof ref: %q", result.SafeEvidenceRefHash)
	}
}

func TestOTPVerifiedHandoffProofEvidenceVerifierDeniesMismatchedSession(t *testing.T) {
	now := time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC)
	hasher := mustReferenceHasher(t)
	proofRef := "pf_step_up_verified_002"
	proofHash, err := decodeHMACReference(hasher.reference("proof_flow_ref", proofRef))
	if err != nil {
		t.Fatalf("proof ref hash: %v", err)
	}
	verifier := OTPVerifiedHandoffProofEvidenceVerifier{
		ReferenceHasher: hasher,
		Store: fakeOTPVerifiedHandoffProofStore{record: OTPVerifiedHandoffProofRecord{
			ProofFlowRefHash: proofHash,
			TenantID:         challengeTestTenantID,
			Purpose:          ProofPurposeStepUp,
			ActorID:          challengeTestActorID,
			ActorType:        ActorTypeCustomer,
			SessionID:        "zs_99999999-99999999-99999999-99999999",
			DeviceBindingID:  challengeTestDeviceID,
			VerifiedAt:       now.Add(time.Second),
			ExpiresAt:        now.Add(2 * time.Minute),
		}},
		Now: func() time.Time { return now.Add(3 * time.Second) },
	}

	result, err := verifier.VerifyStepUpProofEvidence(context.Background(), StepUpProofEvidenceRequest{
		ChallengeID:        "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		ActorID:            challengeTestActorID,
		ActorType:          ActorTypeCustomer,
		TenantID:           challengeTestTenantID,
		SessionID:          challengeTestSession,
		DeviceBindingID:    challengeTestDeviceID,
		ProofMethod:        ProofMethodOTP,
		ProofEvidenceRef:   proofRef,
		ChallengeCreatedAt: now,
		ChallengeExpiresAt: now.Add(3 * time.Minute),
	})
	if err != nil {
		t.Fatalf("VerifyStepUpProofEvidence: %v", err)
	}
	if result.Verified || result.Code != CodeStepUpProofInvalid {
		t.Fatalf("result = %#v, want proof invalid denial", result)
	}
}

type fakeOTPVerifiedHandoffProofStore struct {
	record OTPVerifiedHandoffProofRecord
	err    error
}

func (s fakeOTPVerifiedHandoffProofStore) LoadOTPVerifiedHandoffProof(_ context.Context, proofFlowRefHash []byte) (OTPVerifiedHandoffProofRecord, error) {
	if s.err != nil {
		return OTPVerifiedHandoffProofRecord{}, s.err
	}
	if string(s.record.ProofFlowRefHash) != string(proofFlowRefHash) {
		return OTPVerifiedHandoffProofRecord{}, ErrOTPVerifiedHandoffNotFound
	}
	return s.record, nil
}
