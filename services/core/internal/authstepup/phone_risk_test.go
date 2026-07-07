package authstepup

import (
	"crypto/sha256"
	"testing"
	"time"
)

func TestSupportRecoveryCannotLowerLockedPhoneRiskStates(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)

	for _, state := range []PhoneRiskState{
		PhoneRiskStateBlocklisted,
		PhoneRiskStateDPDPPhoneLock,
		PhoneRiskStateDenied,
	} {
		t.Run(string(state), func(t *testing.T) {
			current := PhoneRisk{
				State:         state,
				Source:        PhoneRiskSourceManual,
				LastCheckedAt: now.Add(-time.Hour),
			}
			updated, decision := current.ApplySupportRecoveryReview(PhoneRiskStateClear, now)
			if decision.Allowed {
				t.Fatalf("support recovery lowered locked state %s: updated=%#v decision=%#v", state, updated, decision)
			}
			if updated.State != state {
				t.Fatalf("locked state changed from %s to %s", state, updated.State)
			}
		})
	}
}

func TestProviderOutageRiskFailsClosedForHighRiskProof(t *testing.T) {
	risk := PhoneRisk{
		State:          PhoneRiskStateProviderUnknown,
		Source:         PhoneRiskSourceProviderOutage,
		Reasons:        []string{"provider_timeout"},
		EffectiveUntil: time.Date(2026, 6, 29, 12, 10, 0, 0, time.UTC),
		LastCheckedAt:  time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC),
	}

	decision := risk.EvaluateForPurpose(ProofPurposeStepUp, time.Date(2026, 6, 29, 12, 1, 0, 0, time.UTC))
	if decision.Allowed || decision.ProviderDispatchAllowed {
		t.Fatalf("provider_unknown risk must fail closed for step-up: %#v", decision)
	}
	if decision.ReasonCode != "provider_unknown" {
		t.Fatalf("risk decision = %#v, want provider_unknown reason", decision)
	}
}

func TestLockedPhoneRiskStatesDoNotExpireOpen(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	for _, state := range []PhoneRiskState{
		PhoneRiskStateBlocklisted,
		PhoneRiskStateDPDPPhoneLock,
		PhoneRiskStateDenied,
	} {
		t.Run(string(state), func(t *testing.T) {
			risk := PhoneRisk{
				State:          state,
				Source:         PhoneRiskSourceManual,
				EffectiveUntil: now.Add(-time.Minute),
				LastCheckedAt:  now.Add(-time.Hour),
			}

			decision := risk.EvaluateForPurpose(ProofPurposeStepUp, now)
			if decision.Allowed || decision.ProviderDispatchAllowed || decision.HighRiskProofAllowed {
				t.Fatalf("locked expired state failed open: %#v", decision)
			}
			if decision.State != state {
				t.Fatalf("locked state changed from %s to %s", state, decision.State)
			}
		})
	}
}

func TestValidatePhoneRiskRecordRejectsUnsafeReasonCodes(t *testing.T) {
	phoneHMAC := sha256.Sum256([]byte("phone-risk-reason-test"))
	err := ValidatePhoneRiskRecord(PhoneRisk{
		PhoneHMAC:     phoneHMAC[:],
		State:         PhoneRiskStateClear,
		Reasons:       []string{"raw provider said +919999999999 failed"},
		Source:        PhoneRiskSourceManual,
		LastCheckedAt: time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC),
	})
	if err == nil {
		t.Fatalf("expected unsafe phone risk reason code to be rejected")
	}
}

func TestValidatePhoneRiskRecordAcceptsSafeReasonCodes(t *testing.T) {
	phoneHMAC := sha256.Sum256([]byte("phone-risk-safe-reason-test"))
	err := ValidatePhoneRiskRecord(PhoneRisk{
		PhoneHMAC:      phoneHMAC[:],
		State:          PhoneRiskStateProviderUnknown,
		Reasons:        []string{"provider_timeout"},
		Source:         PhoneRiskSourceProviderOutage,
		EffectiveUntil: time.Date(2026, 6, 29, 12, 10, 0, 0, time.UTC),
		LastCheckedAt:  time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("ValidatePhoneRiskRecord rejected safe risk record: %v", err)
	}
}
