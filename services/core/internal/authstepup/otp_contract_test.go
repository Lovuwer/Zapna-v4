package authstepup

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestOTPJSONContractsMatchSpecFields(t *testing.T) {
	sendBody, err := json.Marshal(OTPSendRequest{
		PhoneE164:         "+919876543210",
		Purpose:           ProofPurposeLogin,
		TenantHint:        "tenant-public-hint",
		RegisterIfMissing: false,
		ClientSurface:     "customer_app",
	})
	if err != nil {
		t.Fatalf("marshal OTPSendRequest: %v", err)
	}
	for _, field := range []string{"phone_e164", "purpose", "tenant_hint", "register_if_missing", "client_surface"} {
		if !jsonHasKey(sendBody, field) {
			t.Fatalf("OTPSendRequest JSON missing %s: %s", field, sendBody)
		}
	}

	verifyBody, err := json.Marshal(OTPVerifyRequest{
		ProofFlowRef:       "opaque-kratos-flow-ref",
		OTPCode:            "123456",
		DeviceBindingProof: "opaque-client-proof",
	})
	if err != nil {
		t.Fatalf("marshal OTPVerifyRequest: %v", err)
	}
	for _, field := range []string{"proof_flow_ref", "otp_code", "device_binding_proof"} {
		if !jsonHasKey(verifyBody, field) {
			t.Fatalf("OTPVerifyRequest JSON missing %s: %s", field, verifyBody)
		}
	}

	responseBody, err := json.Marshal(OTPSendResponse{
		ProofFlowRef:      "opaque-kratos-flow-ref",
		DeliveryHint:      "if_allowed",
		ExpiresInSeconds:  300,
		RetryAfterSeconds: 30,
	})
	if err != nil {
		t.Fatalf("marshal OTPSendResponse: %v", err)
	}
	for _, field := range []string{"proof_flow_ref", "delivery_hint", "expires_in_seconds", "retry_after_seconds"} {
		if !jsonHasKey(responseBody, field) {
			t.Fatalf("OTPSendResponse JSON missing %s: %s", field, responseBody)
		}
	}

	verifyResponse, err := json.Marshal(OTPVerifyResponse{
		IdentityContext: OTPIdentityContext{
			ActorID:        "11111111-1111-4111-8111-111111111111",
			ActorType:      ActorTypeCustomer,
			AssuranceLevel: AssuranceLevel1,
			RiskLevel:      "low",
			ExpiresAt:      time.Date(2026, 6, 30, 12, 10, 0, 0, time.UTC),
		},
	})
	if err != nil {
		t.Fatalf("marshal OTPVerifyResponse: %v", err)
	}
	if jsonHasKey(verifyResponse, "proof_evidence_ref") {
		t.Fatalf("OTPVerifyResponse JSON leaked proof_evidence_ref outside the step-up proof request contract: %s", verifyResponse)
	}
	for _, field := range []string{"identity_context", "actor_id", "actor_type", "assurance_level", "risk_level", "expires_at"} {
		if !jsonHasKey(verifyResponse, field) {
			t.Fatalf("OTPVerifyResponse JSON missing %s: %s", field, verifyResponse)
		}
	}
}

func TestOTPServiceDoesNotDefineLocalVerifierSecretFields(t *testing.T) {
	serviceType := reflect.TypeOf(OTPService{})
	for _, forbidden := range []string{"OTPSecret", "ExpectedOTP", "LocalOTPVerifier", "ProofPayloadStore", "RawProviderPayload"} {
		if _, ok := serviceType.FieldByName(forbidden); ok {
			t.Fatalf("OTPService exposes local proof authority field %s", forbidden)
		}
	}
}

func jsonHasKey(body []byte, key string) bool {
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		return false
	}
	return jsonValueHasKey(value, key)
}

func jsonValueHasKey(value any, key string) bool {
	switch typed := value.(type) {
	case map[string]any:
		if _, ok := typed[key]; ok {
			return true
		}
		for _, nested := range typed {
			if jsonValueHasKey(nested, key) {
				return true
			}
		}
	case []any:
		for _, nested := range typed {
			if jsonValueHasKey(nested, key) {
				return true
			}
		}
	}
	return false
}
