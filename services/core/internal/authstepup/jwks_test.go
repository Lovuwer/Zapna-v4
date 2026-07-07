package authstepup

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestJWKSPublishesEd25519VerificationKeysWithRequiredProfile(t *testing.T) {
	now := tokenTestNow()
	jwks, err := BuildStepUpJWKS([]StepUpVerificationKey{tokenTestSigningKey().VerificationKey()}, now)
	if err != nil {
		t.Fatalf("BuildStepUpJWKS returned error: %v", err)
	}
	if len(jwks.Keys) != 1 {
		t.Fatalf("keys length = %d, want 1", len(jwks.Keys))
	}
	key := jwks.Keys[0]
	if key.KeyType != "OKP" || key.Curve != "Ed25519" || key.Use != StepUpKeyUseSignature || key.Algorithm != StepUpTokenAlgorithm || key.KeyID != "kid-current" {
		t.Fatalf("unexpected JWK profile: %#v", key)
	}
	publicBytes, err := base64.RawURLEncoding.DecodeString(key.X)
	if err != nil {
		t.Fatalf("JWK x is not base64url: %v", err)
	}
	if len(publicBytes) != 32 {
		t.Fatalf("JWK x length = %d, want 32", len(publicBytes))
	}
	data, err := json.Marshal(jwks)
	if err != nil {
		t.Fatalf("marshal JWKS: %v", err)
	}
	if strings.Contains(string(data), "PrivateKey") || strings.Contains(string(data), "v2-026-step-up-token-test-key") {
		t.Fatalf("JWKS leaked private key material: %s", data)
	}
}

func TestJWKSRotationPublishesNextAndRetainsRetiredKeyThroughWindow(t *testing.T) {
	now := tokenTestNow()
	current := tokenTestSigningKey().VerificationKey()

	next := current
	next.KeyID = "kid-next"
	next.PublishAt = now.Add(-time.Second)
	next.NotBefore = now.Add(time.Minute)

	retired := current
	retired.KeyID = "kid-retired"
	retired.RetiredAt = now.Add(-time.Minute)
	retired.RetainUntil = StepUpRetiredKeyRetainUntil(retired.RetiredAt)

	expiredRetired := current
	expiredRetired.KeyID = "kid-expired-retired"
	expiredRetired.RetiredAt = now.Add(-(time.Duration(StepUpTokenMaxTTLSeconds)*time.Second + StepUpRetiredKeyGrace + time.Second))
	expiredRetired.RetainUntil = StepUpRetiredKeyRetainUntil(expiredRetired.RetiredAt)

	jwks, err := BuildStepUpJWKS([]StepUpVerificationKey{expiredRetired, next, retired, current}, now)
	if err != nil {
		t.Fatalf("BuildStepUpJWKS returned error: %v", err)
	}
	got := make([]string, 0, len(jwks.Keys))
	for _, key := range jwks.Keys {
		got = append(got, key.KeyID)
	}
	want := []string{"kid-current", "kid-next", "kid-retired"}
	if len(got) != len(want) {
		t.Fatalf("JWKS kids = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("JWKS kids = %v, want %v", got, want)
		}
	}
}

func TestJWKSRejectsRetiredKeyRetentionOutsideMaxTTLGraceWindow(t *testing.T) {
	now := tokenTestNow()
	key := tokenTestSigningKey().VerificationKey()
	key.RetiredAt = now.Add(-time.Minute)
	key.RetainUntil = StepUpRetiredKeyRetainUntil(key.RetiredAt).Add(time.Second)
	if _, err := BuildStepUpJWKS([]StepUpVerificationKey{key}, now); !errors.Is(err, ErrStepUpTokenKeyRejected) {
		t.Fatalf("BuildStepUpJWKS err = %v, want ErrStepUpTokenKeyRejected", err)
	}
}
