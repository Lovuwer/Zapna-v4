package authstepup

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNonceGoldenVectors(t *testing.T) {
	provider := nonceTestPepperProvider()
	vectors := []struct {
		name        string
		challengeID string
		nonce       string
		hash        string
	}{
		{
			name:        "uuid challenge stable nonce",
			challengeID: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
			nonce:       "MDEyMzQ1Njc4OWFiY2RlZg",
			hash:        "v1:test:HsIsSRrL8OyInSNdHWIpFIkxUCs7E70_Sjdrh-K9IMc",
		},
		{
			name:        "raw byte nonce base64url",
			challengeID: "ffffffff-1111-4222-8333-444444444444",
			nonce:       "AAECAwQFBgcICQoLDA0ODw",
			hash:        "v1:test:SxJbDBAhXJoA9SB_F0E1XfVynGO-R8UIdk-YQ02cqPY",
		},
	}

	for _, vector := range vectors {
		t.Run(vector.name, func(t *testing.T) {
			result, err := ComputeNonceHash(context.Background(), provider, vector.challengeID, vector.nonce)
			if err != nil {
				t.Fatalf("ComputeNonceHash returned error: %v", err)
			}
			if result.Value != vector.hash {
				t.Fatalf("nonce hash = %q, want %q", result.Value, vector.hash)
			}
			if result.PepperID != "test" {
				t.Fatalf("pepper id = %q, want test", result.PepperID)
			}
		})
	}
}

func TestNonceGenerationUses128BitCSPRNGBase64URL(t *testing.T) {
	nonce, err := GenerateStepUpNonce(bytes.NewReader([]byte{
		0x00, 0x01, 0x02, 0x03,
		0x04, 0x05, 0x06, 0x07,
		0x08, 0x09, 0x0a, 0x0b,
		0x0c, 0x0d, 0x0e, 0x0f,
	}))
	if err != nil {
		t.Fatalf("GenerateStepUpNonce returned error: %v", err)
	}
	if nonce != "AAECAwQFBgcICQoLDA0ODw" {
		t.Fatalf("nonce = %q, want deterministic 128-bit base64url value", nonce)
	}
	if strings.Contains(nonce, "=") || strings.ContainsAny(nonce, "+/") {
		t.Fatalf("nonce must use unpadded base64url: %q", nonce)
	}
}

func TestNonceVerifyUsesStoredPepperIDAndRejectsMismatch(t *testing.T) {
	provider := StaticPepperProvider{
		Purpose: NoncePepperPurpose,
		Active:  Pepper{ID: "new", Secret: []byte("new-auth-nonce-pepper-v1")},
		Peppers: map[string]Pepper{
			"old": {ID: "old", Secret: []byte("old-auth-nonce-pepper-v1")},
		},
	}
	challengeID := "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
	nonce := "MDEyMzQ1Njc4OWFiY2RlZg"
	stored, err := ComputeNonceHashWithPepper(context.Background(), provider, challengeID, nonce, "old")
	if err != nil {
		t.Fatalf("ComputeNonceHashWithPepper returned error: %v", err)
	}

	ok, err := VerifyNonceHash(context.Background(), provider, challengeID, nonce, stored.Value)
	if err != nil {
		t.Fatalf("VerifyNonceHash returned error: %v", err)
	}
	if !ok {
		t.Fatalf("VerifyNonceHash rejected hash with embedded old pepper id")
	}

	ok, err = VerifyNonceHash(context.Background(), provider, challengeID, "AAECAwQFBgcICQoLDA0ODw", stored.Value)
	if err != nil {
		t.Fatalf("VerifyNonceHash mismatch returned unexpected error: %v", err)
	}
	if ok {
		t.Fatalf("VerifyNonceHash accepted a different nonce")
	}
}

func TestNonceRejectsMalformedHashesAndRetiredPepperAfterReadWindow(t *testing.T) {
	for _, value := range []string{
		"",
		"v2:test:SxJbDBAhXJoA9SB_F0E1XfVynGO-R8UIdk-YQ02cqPY",
		"v1::SxJbDBAhXJoA9SB_F0E1XfVynGO-R8UIdk-YQ02cqPY",
		"v1:test:",
		"v1:test:not+base64",
		"v1:test:short",
	} {
		t.Run(value, func(t *testing.T) {
			if _, err := ParseNonceHash(value); err == nil {
				t.Fatalf("ParseNonceHash(%q) unexpectedly succeeded", value)
			}
		})
	}

	retiredUntil := time.Date(2026, 6, 29, 10, 10, 0, 0, time.UTC)
	beforeExpiry := StaticPepperProvider{
		Purpose: NoncePepperPurpose,
		Active:  Pepper{ID: "new", Secret: []byte("new-auth-nonce-pepper-v1")},
		Peppers: map[string]Pepper{
			"old": {ID: "old", Secret: []byte("old-auth-nonce-pepper-v1"), ReadableUntil: retiredUntil},
		},
		Now: func() time.Time { return retiredUntil.Add(-time.Second) },
	}
	stored, err := ComputeNonceHashWithPepper(context.Background(), beforeExpiry, "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee", "MDEyMzQ1Njc4OWFiY2RlZg", "old")
	if err != nil {
		t.Fatalf("ComputeNonceHashWithPepper before expiry returned error: %v", err)
	}

	afterExpiry := beforeExpiry
	afterExpiry.Now = func() time.Time { return retiredUntil.Add(time.Second) }
	ok, err := VerifyNonceHash(context.Background(), afterExpiry, "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee", "MDEyMzQ1Njc4OWFiY2RlZg", stored.Value)
	if !errors.Is(err, ErrPepperUnavailable) {
		t.Fatalf("VerifyNonceHash err = %v, want ErrPepperUnavailable", err)
	}
	if ok {
		t.Fatalf("VerifyNonceHash accepted retired nonce pepper after read window")
	}
}

func TestNonceFailsClosedWhenRequiredPepperUnavailable(t *testing.T) {
	provider := StaticPepperProvider{Purpose: NoncePepperPurpose, Err: ErrPepperUnavailable}
	if _, err := ComputeNonceHash(context.Background(), provider, "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee", "MDEyMzQ1Njc4OWFiY2RlZg"); !errors.Is(err, ErrPepperUnavailable) {
		t.Fatalf("ComputeNonceHash err = %v, want ErrPepperUnavailable", err)
	}
	if _, err := ComputeNonceHashWithPepper(context.Background(), provider, "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee", "MDEyMzQ1Njc4OWFiY2RlZg", "retired"); !errors.Is(err, ErrPepperUnavailable) {
		t.Fatalf("ComputeNonceHashWithPepper err = %v, want ErrPepperUnavailable", err)
	}
}

func nonceTestPepperProvider() StaticPepperProvider {
	return StaticPepperProvider{
		Purpose: NoncePepperPurpose,
		Active:  Pepper{ID: "test", Secret: []byte("auth-nonce-test-pepper-v1")},
	}
}
