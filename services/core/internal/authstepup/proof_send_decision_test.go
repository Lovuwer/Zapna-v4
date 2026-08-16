package authstepup

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestProofSendDecisionUsesSamePublicResponseForBlocklistSuppression(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	accepted := EvaluateProofSendPolicy(ProofSendRequest{
		Purpose:     ProofPurposeLogin,
		RiskState:   PhoneRiskStateClear,
		Now:         now,
		RateLimit:   allowedProofSendGate(),
		SMSDispatch: allowedIndiaSMSDispatchGate(),
	}, ProviderHealth{Available: true})
	blocked := EvaluateProofSendPolicy(ProofSendRequest{
		Purpose:     ProofPurposeLogin,
		RiskState:   PhoneRiskStateBlocklisted,
		Now:         now,
		RateLimit:   allowedProofSendGate(),
		SMSDispatch: allowedIndiaSMSDispatchGate(),
	}, ProviderHealth{Available: true})

	if !reflect.DeepEqual(accepted.PublicResponse, blocked.PublicResponse) {
		t.Fatalf("public response differs for accepted vs blocklisted: accepted=%#v blocked=%#v", accepted.PublicResponse, blocked.PublicResponse)
	}
	if blocked.ProviderDispatchAllowed {
		t.Fatalf("blocklisted phone must not dispatch provider message: %#v", blocked)
	}
	if blocked.Channel != ProofChannelNoneSuppressed || blocked.Status != ProofSendStatusSuppressed {
		t.Fatalf("blocked decision = %#v, want none_suppressed/suppressed", blocked)
	}
}

func TestProofSendDecisionFailsClosedForProviderTimeoutAnd5xx(t *testing.T) {
	tests := []ProviderHealth{
		{Available: false},
		{Available: false, ErrorClass: ProviderErrorTimeout},
		{Available: false, ErrorClass: ProviderError5xx},
		{Available: false, ErrorClass: ProviderErrorClass("unknown")},
	}

	for _, health := range tests {
		t.Run(string(health.ErrorClass), func(t *testing.T) {
			decision := EvaluateProofSendPolicy(ProofSendRequest{
				Purpose:     ProofPurposeStepUp,
				RiskState:   PhoneRiskStateClear,
				Now:         time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC),
				RateLimit:   allowedProofSendGate(),
				SMSDispatch: allowedIndiaSMSDispatchGate(),
			}, health)
			if decision.ProviderDispatchAllowed || decision.HighRiskProofAllowed {
				t.Fatalf("provider failure must fail closed: %#v", decision)
			}
			if decision.Status != ProofSendStatusProviderUnavailable || decision.ResultingRiskState != PhoneRiskStateProviderUnknown {
				t.Fatalf("provider failure decision = %#v", decision)
			}
			if health.ErrorClass == ProviderErrorClass("unknown") && decision.ProviderErrorClass != ProviderErrorNone {
				t.Fatalf("unsafe provider error class was not scrubbed: %#v", decision)
			}
		})
	}
}

func TestProofSendDecisionRequiresRateLimitAndApprovedSMSDispatchGate(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)

	rateLimited := EvaluateProofSendPolicy(ProofSendRequest{
		Purpose:   ProofPurposeLogin,
		RiskState: PhoneRiskStateClear,
		Now:       now,
		RateLimit: ProofSendGateDecision{
			Allowed:           false,
			ReasonCode:        "rate_limit_phone",
			RetryAfterSeconds: 120,
		},
		SMSDispatch: allowedIndiaSMSDispatchGate(),
	}, ProviderHealth{Available: true})
	if rateLimited.ProviderDispatchAllowed || rateLimited.PublicResponse.Accepted || rateLimited.PublicResponse.RetryAfterSeconds != 120 {
		t.Fatalf("rate-limited proof send failed open: %#v", rateLimited)
	}

	missingDLT := EvaluateProofSendPolicy(ProofSendRequest{
		Purpose:   ProofPurposeLogin,
		RiskState: PhoneRiskStateClear,
		Now:       now,
		RateLimit: allowedProofSendGate(),
		SMSDispatch: IndiaSMSDispatchGate{
			Allowed:  true,
			SenderID: "ZAPNAA",
		},
	}, ProviderHealth{Available: true})
	if missingDLT.ProviderDispatchAllowed || missingDLT.Status != ProofSendStatusProviderUnavailable || missingDLT.ResultingRiskState != PhoneRiskStateProviderUnknown {
		t.Fatalf("missing DLT template gate failed open: %#v", missingDLT)
	}
}

func TestProofSendDecisionAcceptsConfiguredMSG91WidgetWithoutDLTTemplate(t *testing.T) {
	decision := EvaluateProofSendPolicy(ProofSendRequest{
		Purpose:   ProofPurposeLogin,
		RiskState: PhoneRiskStateClear,
		Now:       time.Date(2026, 8, 13, 1, 0, 0, 0, time.UTC),
		RateLimit: allowedProofSendGate(),
		SMSDispatch: IndiaSMSDispatchGate{
			Allowed:  true,
			WidgetID: "36686c6c4459313537383035",
		},
	}, ProviderHealth{Available: true})

	if !decision.ProviderDispatchAllowed ||
		decision.Status != ProofSendStatusQueued ||
		decision.Channel != ProofChannelSMS {
		t.Fatalf("widget dispatch decision = %#v, want queued SMS", decision)
	}
}

func TestProofSendDecisionDoesNotStoreRawProviderPayload(t *testing.T) {
	digest := bytes.Repeat([]byte{0x42}, sha256.Size)
	decision, err := NewProofSendDecisionRecord(ProofSendDecisionInput{
		ID:                     "11111111-1111-4111-8111-111111111111",
		PhoneHMAC:              digest,
		Purpose:                ProofPurposeLogin,
		Channel:                ProofChannelSMS,
		Status:                 ProofSendStatusQueued,
		ProviderMessageRefHash: digest,
		RiskDecisionID:         "22222222-2222-4222-8222-222222222222",
		CreatedAt:              time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC),
		ExpiresAt:              time.Date(2026, 6, 29, 12, 5, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("NewProofSendDecisionRecord: %v", err)
	}

	forbidden := []string{"RawPhone", "RawOTP", "ProviderPayload", "BearerToken", "RefreshToken"}
	recordType := reflect.TypeOf(decision)
	for _, name := range forbidden {
		if _, ok := recordType.FieldByName(name); ok {
			t.Fatalf("proof send decision record exposes forbidden field %s", name)
		}
	}
}

func TestProofSendDecisionRejectsDirectSentMaterialization(t *testing.T) {
	digest := bytes.Repeat([]byte{0x42}, sha256.Size)
	_, err := NewProofSendDecisionRecord(ProofSendDecisionInput{
		ID:             "11111111-1111-4111-8111-111111111111",
		PhoneHMAC:      digest,
		Purpose:        ProofPurposeLogin,
		Channel:        ProofChannelSMS,
		Status:         ProofSendStatusSent,
		RiskDecisionID: "22222222-2222-4222-8222-222222222222",
		CreatedAt:      time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC),
		ExpiresAt:      time.Date(2026, 6, 29, 12, 5, 0, 0, time.UTC),
	})
	if !errors.Is(err, ErrInvalidStateTransition) {
		t.Fatalf("NewProofSendDecisionRecord direct sent err = %v, want ErrInvalidStateTransition", err)
	}
}

func TestProofSendDecisionRejectsUnsafeDigestLengths(t *testing.T) {
	_, err := NewProofSendDecisionRecord(ProofSendDecisionInput{
		ID:             "11111111-1111-4111-8111-111111111111",
		PhoneHMAC:      []byte("raw-phone-or-short-digest"),
		Purpose:        ProofPurposeLogin,
		Channel:        ProofChannelSMS,
		Status:         ProofSendStatusQueued,
		RiskDecisionID: "22222222-2222-4222-8222-222222222222",
		CreatedAt:      time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC),
		ExpiresAt:      time.Date(2026, 6, 29, 12, 5, 0, 0, time.UTC),
	})
	if err == nil {
		t.Fatalf("expected unsafe digest length to be rejected")
	}
}

func TestProofSendDecisionRejectsAllZeroDigest(t *testing.T) {
	_, err := NewProofSendDecisionRecord(ProofSendDecisionInput{
		ID:             "11111111-1111-4111-8111-111111111111",
		PhoneHMAC:      make([]byte, sha256.Size),
		Purpose:        ProofPurposeLogin,
		Channel:        ProofChannelSMS,
		Status:         ProofSendStatusQueued,
		RiskDecisionID: "22222222-2222-4222-8222-222222222222",
		CreatedAt:      time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC),
		ExpiresAt:      time.Date(2026, 6, 29, 12, 5, 0, 0, time.UTC),
	})
	if err == nil {
		t.Fatalf("expected all-zero digest to be rejected")
	}
}

func allowedProofSendGate() ProofSendGateDecision {
	return ProofSendGateDecision{Allowed: true}
}

func allowedIndiaSMSDispatchGate() IndiaSMSDispatchGate {
	return IndiaSMSDispatchGate{
		Allowed:       true,
		DLTTemplateID: "1207161717171717171",
		SenderID:      "ZAPNAA",
	}
}
