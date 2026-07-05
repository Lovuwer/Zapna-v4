package authstepup

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestAuthContextContainsOnlySafeSessionReferences(t *testing.T) {
	rawSession := "kratos-session-ref-001"
	hasher := testReferenceHasher(t)
	authContext := AuthContext{
		ActorID:             "actor-1",
		ActorType:           ActorTypeTenantMember,
		TenantID:            "tenant-1",
		KratosSessionIDHash: hasher.KratosSessionHash(rawSession),
		SessionID:           "zapna-session-1",
		DeviceBindingID:     "device-1",
		AssuranceLevel:      AssuranceLevel2,
		ProofMethods:        []ProofMethod{ProofMethodOTP, ProofMethodPasskey},
		Capabilities: CapabilitySnapshot{
			ActorID:      "actor-1",
			ActorType:    ActorTypeTenantMember,
			TenantID:     "tenant-1",
			Capabilities: []string{"tenant.payout.write"},
			DisplayRoles: []string{"role:tenant_owner"},
		},
	}

	payload, err := json.Marshal(authContext)
	if err != nil {
		t.Fatalf("marshal auth context: %v", err)
	}
	if strings.Contains(string(payload), rawSession) || strings.Contains(string(payload), "kratos_session_id\"") {
		t.Fatalf("AuthContext leaked raw Kratos session data: %s", payload)
	}
	if strings.Contains(string(payload), "role:tenant_owner") || strings.Contains(string(payload), "display_roles") {
		t.Fatalf("AuthContext leaked display-role data into serialized context: %s", payload)
	}

	fields := authContext.SafeAuditFields()
	assertNoRawSessionLeak(t, fields, rawSession)
	if fields["kratos_session_id_hash"] != authContext.KratosSessionIDHash {
		t.Fatalf("safe audit fields should include the hashed session reference only: %#v", fields)
	}
	if !strings.HasPrefix(authContext.KratosSessionIDHash, "hmac-sha256:") {
		t.Fatalf("Kratos session reference should be HMAC-derived, got %q", authContext.KratosSessionIDHash)
	}
}

func TestAuthContextDoesNotExposeSecondRefreshAuthority(t *testing.T) {
	authContextType := reflect.TypeOf(AuthContext{})

	for index := 0; index < authContextType.NumField(); index++ {
		field := authContextType.Field(index)
		name := strings.ToLower(field.Name + " " + string(field.Tag))
		for _, forbidden := range []string{"refresh", "bearer", "cookie", "raw", "secret"} {
			if strings.Contains(name, forbidden) {
				t.Fatalf("AuthContext field %s exposes forbidden session authority marker %q", field.Name, forbidden)
			}
		}
		if strings.Contains(name, "kratos_session_id") && !strings.Contains(name, "hash") {
			t.Fatalf("AuthContext field %s exposes a raw Kratos session reference", field.Name)
		}
	}
}

func TestAuthContextSafeAuditFieldsSanitizeUnsupportedEnums(t *testing.T) {
	authContext := AuthContext{
		ActorID:        "actor-1",
		ActorType:      ActorTypeTenantMember,
		AssuranceLevel: AssuranceLevel("aal3-provider-body"),
		ProofMethods:   []ProofMethod{ProofMethod("provider-payload:opaque-value")},
	}

	fields := authContext.SafeAuditFields()
	payload, err := json.Marshal(fields)
	if err != nil {
		t.Fatalf("marshal safe fields: %v", err)
	}
	text := string(payload)
	for _, leaked := range []string{"aal3-provider-body", "provider-payload:opaque-value"} {
		if strings.Contains(text, leaked) {
			t.Fatalf("safe audit fields leaked unsupported enum %q: %s", leaked, payload)
		}
	}
	if fields["assurance_level"] != "unsupported" {
		t.Fatalf("unsupported assurance should be summarized, got %#v", fields)
	}
	if fields["proof_methods_supported"] != false || fields["proof_methods_count"] != 1 {
		t.Fatalf("unsupported proof methods should be summarized without names, got %#v", fields)
	}
}

func testReferenceHasher(t *testing.T) ReferenceHasher {
	t.Helper()
	hasher, err := NewReferenceHasher([]byte("v2-026-test-reference-hmac-key-001"))
	if err != nil {
		t.Fatalf("new reference hasher: %v", err)
	}
	return hasher
}
