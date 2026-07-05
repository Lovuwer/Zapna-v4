package authstepup

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
)

func TestKratosEvidenceFromSessionMapsSafeAssuranceAndMethods(t *testing.T) {
	now := time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC)

	evidence, err := KratosEvidenceFromSession(KratosSessionEvidence{
		KratosIdentityID:   "kratos-identity-026",
		RawKratosSessionID: "kratos-session-026",
		AssuranceLevel:     "aal2",
		AuthTime:           now.Add(-10 * time.Minute),
		AuthenticatedAt:    now.Add(-5 * time.Minute),
		ExpiresAt:          now.Add(10 * time.Minute),
		ActiveMethods:      []string{"password", "otp", "totp", "webauthn", "passkey"},
		IdentityState:      "active",
		SessionState:       "active",
	})
	if err != nil {
		t.Fatalf("KratosEvidenceFromSession error = %v", err)
	}
	if evidence.AssuranceLevel != AssuranceLevel2 {
		t.Fatalf("AssuranceLevel = %q, want %q", evidence.AssuranceLevel, AssuranceLevel2)
	}
	wantMethods := []ProofMethod{ProofMethodPassword, ProofMethodOTP, ProofMethodTOTP, ProofMethodWebAuthn, ProofMethodPasskey}
	if len(evidence.ActiveMethods) != len(wantMethods) {
		t.Fatalf("ActiveMethods = %#v", evidence.ActiveMethods)
	}
	for i, want := range wantMethods {
		if evidence.ActiveMethods[i] != want {
			t.Fatalf("ActiveMethods[%d] = %q, want %q", i, evidence.ActiveMethods[i], want)
		}
	}
}

func TestKratosEvidenceFromSessionRejectsUnsafeMethodWithoutEchoingIt(t *testing.T) {
	now := time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC)
	unsafe := "provider-payload:clientDataJSON"

	_, err := KratosEvidenceFromSession(KratosSessionEvidence{
		KratosIdentityID:   "kratos-identity-026",
		RawKratosSessionID: "kratos-session-026",
		AssuranceLevel:     "aal2",
		AuthTime:           now.Add(-10 * time.Minute),
		AuthenticatedAt:    now.Add(-5 * time.Minute),
		ExpiresAt:          now.Add(10 * time.Minute),
		ActiveMethods:      []string{unsafe},
		IdentityState:      "active",
		SessionState:       "active",
	})
	if err == nil {
		t.Fatalf("unsafe Kratos method was accepted")
	}
	if strings.Contains(err.Error(), unsafe) {
		t.Fatalf("unsafe method leaked in error: %v", err)
	}
}

func TestDeriveZapnaSessionIDNeverContainsRawKratosSessionID(t *testing.T) {
	hasher := testReferenceHasher(t)
	rawSessionID := "kratos-session-raw-026"

	sessionID, err := DeriveZapnaSessionID(hasher, rawSessionID)
	if err != nil {
		t.Fatalf("DeriveZapnaSessionID error = %v", err)
	}
	if sessionID == "" || strings.Contains(sessionID, rawSessionID) || strings.Contains(sessionID, "kratos") {
		t.Fatalf("derived Zapna session ID leaked raw Kratos material: %q", sessionID)
	}

	body, err := json.Marshal(AuthContext{SessionID: sessionID})
	if err != nil {
		t.Fatalf("marshal auth context: %v", err)
	}
	if strings.Contains(string(body), rawSessionID) {
		t.Fatalf("auth context leaked raw Kratos session ID: %s", body)
	}
}

func TestDeriveZapnaSessionIDIsSafeForAuditValidation(t *testing.T) {
	hasher := testReferenceHasher(t)
	sessionID, err := DeriveZapnaSessionID(hasher, "kratos-session-flaky-45")
	if err != nil {
		t.Fatalf("DeriveZapnaSessionID error = %v", err)
	}

	err = audit.ValidateSecurityEvent(audit.SecurityEvent{
		SchemaVersion: audit.AuthSecurityEventSchemaVersion,
		EventID:       "00000000-0000-4000-8000-000000026901",
		EventName:     AuditEventIdentityAdapterDenied,
		RequestID:     "00000000-0000-4000-8000-000000026902",
		SessionID:     sessionID,
		Result:        "denied",
		ReasonCode:    "session_revoked",
		RiskLevel:     "low",
		Payload: map[string]any{
			"outcome": "denied",
		},
	})
	if err != nil {
		t.Fatalf("derived Zapna session ID %q should be audit-safe: %v", sessionID, err)
	}
}
