package authstepup

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestAPIAuthServicesConsumeAdapterContextContract(t *testing.T) {
	for _, service := range []any{
		SessionService{},
		StepUpChallengeService{},
		SupportRecoveryService{},
	} {
		serviceType := reflect.TypeOf(service)
		field, ok := serviceType.FieldByName("AdapterContext")
		if !ok {
			t.Fatalf("%s missing AdapterContext dependency", serviceType.Name())
		}
		if field.Type.Kind() != reflect.Interface || field.Type.Name() != "ZapnaAuthContextAdapter" {
			t.Fatalf("%s AdapterContext = %s, want ZapnaAuthContextAdapter interface", serviceType.Name(), field.Type)
		}
	}
}

func TestAdapterRejectsUnsafeKratosEvidence(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	hasher := testReferenceHasher(t)
	valid := KratosEvidence{
		KratosIdentityID:   "kratos-id-1",
		RawKratosSessionID: "kratos-session-ref-001",
		AssuranceLevel:     AssuranceLevel2,
		AuthTime:           now.Add(-10 * time.Minute),
		AuthenticatedAt:    now.Add(-5 * time.Minute),
		ExpiresAt:          now.Add(10 * time.Minute),
		ActiveMethods:      []ProofMethod{ProofMethodOTP},
		IdentityState:      IdentityStateActive,
		SessionState:       SessionStateActive,
	}

	tests := []struct {
		name         string
		evidence     KratosEvidence
		wantCode     string
		wantReason   DenialReason
		wantAuditKey string
	}{
		{
			name:         "missing",
			evidence:     KratosEvidence{},
			wantCode:     CodeIdentitySessionInvalid,
			wantReason:   DenialReasonSessionMissing,
			wantAuditKey: "session_state",
		},
		{
			name: "missing expiry",
			evidence: func() KratosEvidence {
				evidence := valid
				evidence.ExpiresAt = time.Time{}
				return evidence
			}(),
			wantCode:     CodeIdentitySessionInvalid,
			wantReason:   DenialReasonSessionMissing,
			wantAuditKey: "expires_at",
		},
		{
			name: "expired",
			evidence: func() KratosEvidence {
				evidence := valid
				evidence.ExpiresAt = now.Add(-time.Second)
				return evidence
			}(),
			wantCode:     CodeIdentitySessionInvalid,
			wantReason:   DenialReasonSessionExpired,
			wantAuditKey: "expires_at",
		},
		{
			name: "revoked",
			evidence: func() KratosEvidence {
				evidence := valid
				evidence.SessionState = SessionStateRevoked
				return evidence
			}(),
			wantCode:     CodeIdentitySessionInvalid,
			wantReason:   DenialReasonSessionRevoked,
			wantAuditKey: "session_state",
		},
		{
			name: "downgraded",
			evidence: func() KratosEvidence {
				evidence := valid
				evidence.AssuranceLevel = AssuranceLevel1
				return evidence
			}(),
			wantCode:     CodeIdentitySessionInvalid,
			wantReason:   DenialReasonSessionDowngraded,
			wantAuditKey: "assurance_level",
		},
		{
			name: "reused",
			evidence: func() KratosEvidence {
				evidence := valid
				evidence.SessionState = SessionStateReused
				return evidence
			}(),
			wantCode:     CodeIdentitySessionInvalid,
			wantReason:   DenialReasonSessionReused,
			wantAuditKey: "session_state",
		},
		{
			name: "unsupported session state",
			evidence: func() KratosEvidence {
				evidence := valid
				evidence.SessionState = SessionState("future_active")
				return evidence
			}(),
			wantCode:     CodeIdentitySessionInvalid,
			wantReason:   DenialReasonSessionUnsupported,
			wantAuditKey: "session_state",
		},
		{
			name: "unavailable",
			evidence: func() KratosEvidence {
				evidence := valid
				evidence.SessionState = SessionStateUnavailable
				return evidence
			}(),
			wantCode:     CodeIdentityAdapterUnavailable,
			wantReason:   DenialReasonAdapterUnavailable,
			wantAuditKey: "session_state",
		},
		{
			name: "ambiguous",
			evidence: func() KratosEvidence {
				evidence := valid
				evidence.IdentityState = IdentityStateAmbiguous
				return evidence
			}(),
			wantCode:     CodeIdentitySessionInvalid,
			wantReason:   DenialReasonIdentityAmbiguous,
			wantAuditKey: "identity_state",
		},
		{
			name: "recovery pending",
			evidence: func() KratosEvidence {
				evidence := valid
				evidence.IdentityState = IdentityStateRecoveryPending
				return evidence
			}(),
			wantCode:     CodeIdentitySessionInvalid,
			wantReason:   DenialReasonIdentityUnsafe,
			wantAuditKey: "identity_state",
		},
		{
			name: "verification required",
			evidence: func() KratosEvidence {
				evidence := valid
				evidence.IdentityState = IdentityStateVerificationRequired
				return evidence
			}(),
			wantCode:     CodeIdentitySessionInvalid,
			wantReason:   DenialReasonIdentityUnsafe,
			wantAuditKey: "identity_state",
		},
		{
			name: "disabled",
			evidence: func() KratosEvidence {
				evidence := valid
				evidence.IdentityState = IdentityStateDisabled
				return evidence
			}(),
			wantCode:     CodeIdentitySessionInvalid,
			wantReason:   DenialReasonIdentityUnsafe,
			wantAuditKey: "identity_state",
		},
		{
			name: "unknown",
			evidence: func() KratosEvidence {
				evidence := valid
				evidence.IdentityState = IdentityStateUnknown
				return evidence
			}(),
			wantCode:     CodeIdentitySessionInvalid,
			wantReason:   DenialReasonIdentityUnsafe,
			wantAuditKey: "identity_state",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decision := ValidateKratosEvidence(test.evidence, EvidencePolicy{
				Now:                    now,
				RequiredAssuranceLevel: AssuranceLevel2,
				ReferenceHasher:        hasher,
			})

			if decision.Allowed {
				t.Fatalf("expected deny, got %#v", decision)
			}
			if decision.Code != test.wantCode || decision.DenialReason != test.wantReason {
				t.Fatalf("decision = %#v, want code %q reason %q", decision, test.wantCode, test.wantReason)
			}
			if decision.AuditEvent != AuditEventIdentityAdapterDenied {
				t.Fatalf("AuditEvent = %q, want %q", decision.AuditEvent, AuditEventIdentityAdapterDenied)
			}
			if _, ok := decision.SafeAuditFields[test.wantAuditKey]; !ok {
				t.Fatalf("SafeAuditFields missing %q: %#v", test.wantAuditKey, decision.SafeAuditFields)
			}
			assertNoRawSessionLeak(t, decision.SafeAuditFields, valid.RawKratosSessionID)
		})
	}
}

func TestAdapterAcceptsValidEvidenceAsProofOnly(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	hasher := testReferenceHasher(t)

	decision := ValidateKratosEvidence(KratosEvidence{
		KratosIdentityID:   "kratos-id-1",
		RawKratosSessionID: "kratos-session-ref-001",
		AssuranceLevel:     AssuranceLevel2,
		AuthTime:           now.Add(-10 * time.Minute),
		AuthenticatedAt:    now.Add(-5 * time.Minute),
		ExpiresAt:          now.Add(10 * time.Minute),
		ActiveMethods:      []ProofMethod{ProofMethodOTP},
		IdentityState:      IdentityStateActive,
		SessionState:       SessionStateActive,
	}, EvidencePolicy{
		Now:                    now,
		RequiredAssuranceLevel: AssuranceLevel2,
		ReferenceHasher:        hasher,
	})

	if !decision.Allowed {
		t.Fatalf("expected valid evidence to pass proof validation, got %#v", decision)
	}
	if decision.Code != "" || decision.DenialReason != DenialReasonNone {
		t.Fatalf("valid proof evidence carried denial data: %#v", decision)
	}
	if decision.AuditEvent != AuditEventIdentityAdapterValidated {
		t.Fatalf("AuditEvent = %q, want %q", decision.AuditEvent, AuditEventIdentityAdapterValidated)
	}
}

func TestAdapterAcceptsPasswordAsSafeActiveMethod(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	hasher := testReferenceHasher(t)

	decision := ValidateKratosEvidence(KratosEvidence{
		KratosIdentityID:   "kratos-id-1",
		RawKratosSessionID: "kratos-session-ref-001",
		AssuranceLevel:     AssuranceLevel1,
		AuthTime:           now.Add(-10 * time.Minute),
		AuthenticatedAt:    now.Add(-5 * time.Minute),
		ExpiresAt:          now.Add(10 * time.Minute),
		ActiveMethods:      []ProofMethod{ProofMethodPassword},
		IdentityState:      IdentityStateActive,
		SessionState:       SessionStateActive,
	}, EvidencePolicy{
		Now:                    now,
		RequiredAssuranceLevel: AssuranceLevel1,
		ReferenceHasher:        hasher,
	})

	if !decision.Allowed {
		t.Fatalf("expected password to be accepted as a safe active method, got %#v", decision)
	}
}

func TestAdapterRejectsUnsupportedIdentityStateWithoutLeakingStateName(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	hasher := testReferenceHasher(t)
	unsafeState := IdentityState("provider-payload:recovery-body")

	decision := ValidateKratosEvidence(KratosEvidence{
		KratosIdentityID:   "kratos-id-1",
		RawKratosSessionID: "kratos-session-ref-001",
		AssuranceLevel:     AssuranceLevel2,
		AuthTime:           now.Add(-10 * time.Minute),
		AuthenticatedAt:    now.Add(-5 * time.Minute),
		ExpiresAt:          now.Add(10 * time.Minute),
		ActiveMethods:      []ProofMethod{ProofMethodOTP},
		IdentityState:      unsafeState,
		SessionState:       SessionStateActive,
	}, EvidencePolicy{
		Now:                    now,
		RequiredAssuranceLevel: AssuranceLevel2,
		ReferenceHasher:        hasher,
	})

	if decision.Allowed {
		t.Fatalf("expected unsupported identity state to deny, got %#v", decision)
	}
	payload, err := json.Marshal(decision.SafeAuditFields)
	if err != nil {
		t.Fatalf("marshal safe audit fields: %v", err)
	}
	if strings.Contains(string(payload), string(unsafeState)) {
		t.Fatalf("unsupported identity state leaked into safe audit fields: %s", payload)
	}
	if decision.SafeAuditFields["identity_state"] != IdentityStateUnknown {
		t.Fatalf("unsupported identity state should be normalized to unknown, got %#v", decision.SafeAuditFields)
	}
}

func TestAdapterRejectsUnsupportedAssuranceLevel(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	hasher := testReferenceHasher(t)
	unsupported := AssuranceLevel("aal3")

	decision := ValidateKratosEvidence(KratosEvidence{
		KratosIdentityID:   "kratos-id-1",
		RawKratosSessionID: "kratos-session-ref-001",
		AssuranceLevel:     unsupported,
		AuthTime:           now.Add(-10 * time.Minute),
		AuthenticatedAt:    now.Add(-5 * time.Minute),
		ExpiresAt:          now.Add(10 * time.Minute),
		ActiveMethods:      []ProofMethod{ProofMethodOTP},
		IdentityState:      IdentityStateActive,
		SessionState:       SessionStateActive,
	}, EvidencePolicy{
		Now:             now,
		ReferenceHasher: hasher,
	})

	if decision.Allowed {
		t.Fatalf("expected unsupported assurance level to deny, got %#v", decision)
	}
	if decision.Code != CodeIdentitySessionInvalid || decision.DenialReason != DenialReasonAssuranceUnsupported {
		t.Fatalf("decision = %#v", decision)
	}
	payload, err := json.Marshal(decision.SafeAuditFields)
	if err != nil {
		t.Fatalf("marshal safe audit fields: %v", err)
	}
	if strings.Contains(string(payload), string(unsupported)) {
		t.Fatalf("unsupported assurance level leaked into safe audit fields: %s", payload)
	}
}

func TestAdapterRejectsUnsupportedRequiredAssurancePolicy(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	hasher := testReferenceHasher(t)
	unsupported := AssuranceLevel("aal9")

	decision := ValidateKratosEvidence(KratosEvidence{
		KratosIdentityID:   "kratos-id-1",
		RawKratosSessionID: "kratos-session-ref-001",
		AssuranceLevel:     AssuranceLevel2,
		AuthTime:           now.Add(-10 * time.Minute),
		AuthenticatedAt:    now.Add(-5 * time.Minute),
		ExpiresAt:          now.Add(10 * time.Minute),
		ActiveMethods:      []ProofMethod{ProofMethodOTP},
		IdentityState:      IdentityStateActive,
		SessionState:       SessionStateActive,
	}, EvidencePolicy{
		Now:                    now,
		RequiredAssuranceLevel: unsupported,
		ReferenceHasher:        hasher,
	})

	if decision.Allowed {
		t.Fatalf("expected unsupported required assurance policy to deny, got %#v", decision)
	}
	if decision.Code != CodeIdentitySessionInvalid || decision.DenialReason != DenialReasonAssuranceUnsupported {
		t.Fatalf("decision = %#v", decision)
	}
	payload, err := json.Marshal(decision.SafeAuditFields)
	if err != nil {
		t.Fatalf("marshal safe audit fields: %v", err)
	}
	if strings.Contains(string(payload), string(unsupported)) {
		t.Fatalf("unsupported required assurance level leaked into safe audit fields: %s", payload)
	}
	if decision.SafeAuditFields["required_assurance_level"] != "unsupported" {
		t.Fatalf("required assurance should be summarized, got %#v", decision.SafeAuditFields)
	}
}

func TestAdapterRequiresHMACReferenceHasherForValidEvidence(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)

	decision := ValidateKratosEvidence(KratosEvidence{
		KratosIdentityID:   "kratos-id-1",
		RawKratosSessionID: "kratos-session-ref-001",
		AssuranceLevel:     AssuranceLevel2,
		AuthTime:           now.Add(-10 * time.Minute),
		AuthenticatedAt:    now.Add(-5 * time.Minute),
		ExpiresAt:          now.Add(10 * time.Minute),
		ActiveMethods:      []ProofMethod{ProofMethodOTP},
		IdentityState:      IdentityStateActive,
		SessionState:       SessionStateActive,
	}, EvidencePolicy{
		Now:                    now,
		RequiredAssuranceLevel: AssuranceLevel2,
	})

	if decision.Allowed {
		t.Fatalf("expected valid evidence without HMAC hasher to fail closed, got %#v", decision)
	}
	if decision.Code != CodeIdentityAdapterUnavailable || decision.DenialReason != DenialReasonReferenceUnavailable {
		t.Fatalf("decision = %#v", decision)
	}
	if _, ok := decision.SafeAuditFields["kratos_session_id_hash"]; ok {
		t.Fatalf("must not emit plain SHA fallback for Kratos session reference: %#v", decision.SafeAuditFields)
	}
	if _, ok := decision.SafeAuditFields["kratos_identity_id_hash"]; ok {
		t.Fatalf("must not emit plain SHA fallback for Kratos identity reference: %#v", decision.SafeAuditFields)
	}
}

func TestAdapterRejectsUnsupportedProofMethodsWithoutLeakingMethodName(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	hasher := testReferenceHasher(t)
	unsafeMethod := ProofMethod("provider-payload:opaque-value")

	decision := ValidateKratosEvidence(KratosEvidence{
		KratosIdentityID:   "kratos-id-1",
		RawKratosSessionID: "kratos-session-ref-001",
		AssuranceLevel:     AssuranceLevel2,
		AuthTime:           now.Add(-10 * time.Minute),
		AuthenticatedAt:    now.Add(-5 * time.Minute),
		ExpiresAt:          now.Add(10 * time.Minute),
		ActiveMethods:      []ProofMethod{unsafeMethod},
		IdentityState:      IdentityStateActive,
		SessionState:       SessionStateActive,
	}, EvidencePolicy{
		Now:                    now,
		RequiredAssuranceLevel: AssuranceLevel2,
		ReferenceHasher:        hasher,
	})

	if decision.Allowed {
		t.Fatalf("expected unsupported proof method to deny, got %#v", decision)
	}
	if decision.Code != CodeIdentitySessionInvalid || decision.DenialReason != DenialReasonProofMethodUnsupported {
		t.Fatalf("decision = %#v", decision)
	}
	payload, err := json.Marshal(decision.SafeAuditFields)
	if err != nil {
		t.Fatalf("marshal safe audit fields: %v", err)
	}
	if strings.Contains(string(payload), string(unsafeMethod)) {
		t.Fatalf("unsafe proof method leaked into safe audit fields: %s", payload)
	}
	if decision.SafeAuditFields["active_methods_supported"] != false || decision.SafeAuditFields["active_methods_count"] != 1 {
		t.Fatalf("safe audit fields should summarize unsupported method names without echoing them: %#v", decision.SafeAuditFields)
	}
}

func TestAdapterEvidenceKeepsRawKratosSessionTransient(t *testing.T) {
	rawSession := "kratos-session-ref-001"
	hasher := testReferenceHasher(t)
	evidence := KratosEvidence{
		KratosIdentityID:   "kratos-id-1",
		RawKratosSessionID: rawSession,
		AssuranceLevel:     AssuranceLevel2,
		IdentityState:      IdentityStateActive,
		SessionState:       SessionStateActive,
	}

	payload, err := json.Marshal(evidence)
	if err != nil {
		t.Fatalf("marshal evidence: %v", err)
	}
	if strings.Contains(string(payload), rawSession) || strings.Contains(string(payload), "kratos_session_id") {
		t.Fatalf("raw Kratos session leaked into JSON payload: %s", payload)
	}

	fields := evidence.SafeAuditFields(hasher)
	assertNoRawSessionLeak(t, fields, rawSession)
	if fields["kratos_session_id_hash"] == "" {
		t.Fatalf("safe audit fields should retain only hashed Kratos session reference: %#v", fields)
	}
	if !strings.HasPrefix(fields["kratos_session_id_hash"].(string), "hmac-sha256:") {
		t.Fatalf("Kratos session reference should be HMAC-derived, got %#v", fields["kratos_session_id_hash"])
	}
}

func TestAdapterEvidenceSafeAuditFieldsSanitizeUnsupportedSessionState(t *testing.T) {
	hasher := testReferenceHasher(t)
	unsafeState := SessionState("provider-payload:session-body")
	evidence := KratosEvidence{
		KratosIdentityID:   "kratos-id-1",
		RawKratosSessionID: "kratos-session-ref-001",
		AssuranceLevel:     AssuranceLevel2,
		IdentityState:      IdentityStateActive,
		SessionState:       unsafeState,
	}

	fields := evidence.SafeAuditFields(hasher)
	payload, err := json.Marshal(fields)
	if err != nil {
		t.Fatalf("marshal safe audit fields: %v", err)
	}
	if strings.Contains(string(payload), string(unsafeState)) {
		t.Fatalf("unsupported session state leaked into safe audit fields: %s", payload)
	}
	if fields["session_state"] != "unsupported" {
		t.Fatalf("unsupported session state should be summarized, got %#v", fields)
	}
}

func assertNoRawSessionLeak(t *testing.T, fields map[string]any, rawSession string) {
	t.Helper()

	payload, err := json.Marshal(fields)
	if err != nil {
		t.Fatalf("marshal safe fields: %v", err)
	}
	text := string(payload)
	if strings.Contains(text, rawSession) || strings.Contains(text, "RawKratosSessionID") {
		t.Fatalf("safe fields leaked raw session data: %s", payload)
	}
}
