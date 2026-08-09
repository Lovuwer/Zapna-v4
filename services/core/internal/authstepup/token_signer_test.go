package authstepup

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/authstepup/stagingproof"
)

func TestTokenSignerIssuesEdDSAJWTAfterDurableState(t *testing.T) {
	now := tokenTestNow()
	signer := tokenTestSigner(now)
	issued, err := signer.Sign(context.Background(), validTokenIssueInput(now))
	if err != nil {
		t.Fatalf("Sign returned error: %v", err)
	}
	if len(strings.Split(issued.Compact, ".")) != 3 {
		t.Fatalf("signed token is not a compact JWT/JWS: %q", issued.Compact)
	}
	header := tokenHeader(t, issued.Compact)
	if header["alg"] != StepUpTokenAlgorithm {
		t.Fatalf("alg = %v, want %s", header["alg"], StepUpTokenAlgorithm)
	}
	if header["kid"] != "kid-current" {
		t.Fatalf("kid = %v, want kid-current", header["kid"])
	}
	if header["typ"] != "JWT" {
		t.Fatalf("typ = %v, want JWT", header["typ"])
	}
	if issued.Claims.Issuer != tokenTestIssuer || issued.Claims.Audience != StepUpTokenAudience {
		t.Fatalf("issuer/audience = %q/%q", issued.Claims.Issuer, issued.Claims.Audience)
	}
	if issued.Claims.NonceHash == "" || issued.Claims.TargetHash == "" || issued.Claims.RegistryVersion != 7 {
		t.Fatalf("missing required step-up claims: %#v", issued.Claims)
	}
}

func TestTokenSignerRejectsBeforeDurableChallengeProofAndTokenRows(t *testing.T) {
	now := tokenTestNow()
	tests := []struct {
		name   string
		mutate func(*StepUpTokenIssueInput)
	}{
		{name: "challenge row missing", mutate: func(input *StepUpTokenIssueInput) { input.ChallengeDurablyStored = false }},
		{name: "proof verification timestamp missing", mutate: func(input *StepUpTokenIssueInput) { input.ProofVerifiedAt = time.Time{} }},
		{name: "token row missing", mutate: func(input *StepUpTokenIssueInput) { input.TokenRowDurablyStored = false }},
		{name: "nonce hash missing", mutate: func(input *StepUpTokenIssueInput) { input.NonceHash = "" }},
		{name: "target hash missing", mutate: func(input *StepUpTokenIssueInput) { input.TargetHash = "" }},
		{name: "registry version missing", mutate: func(input *StepUpTokenIssueInput) { input.RegistryVersion = 0 }},
		{name: "registry ttl missing", mutate: func(input *StepUpTokenIssueInput) { input.TTLSeconds = 0 }},
		{name: "expiry exceeds registry ttl", mutate: func(input *StepUpTokenIssueInput) {
			input.ExpiresAt = now.Add(time.Duration(input.TTLSeconds)*time.Second + time.Second)
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := validTokenIssueInput(now)
			test.mutate(&input)
			if _, err := tokenTestSigner(now).Sign(context.Background(), input); !errors.Is(err, ErrStepUpTokenStateRequired) {
				t.Fatalf("Sign err = %v, want ErrStepUpTokenStateRequired", err)
			}
		})
	}
}

func TestTokenSignerRejectsFullyMatchingCallerCreatedTransactionProof(t *testing.T) {
	now := tokenTestNow()
	input := validTokenIssueInput(now)
	input.TokenRowDurablyStored = false
	jtiHash := testDigest("transaction-bound-jti")
	store := NewPostgresStepUpChallengeStore(nil, nil)
	signer, err := store.BindTransactionBoundTokenSigner(rawTokenTestSigner(now, "kid-current", "v2-026-step-up-token-test-key"))
	if err != nil {
		t.Fatalf("BindTransactionBoundTokenSigner: %v", err)
	}
	callerAuthority, err := stagingproof.NewAuthority()
	if err != nil {
		t.Fatalf("NewAuthority: %v", err)
	}
	forged, err := callerAuthority.Issue(stepUpTokenStagingPayload(tokenIssueRecordForSignerTest(input, jtiHash)))
	if err != nil {
		t.Fatalf("Issue forged proof: %v", err)
	}
	proof := stepUpTokenRowStagingProof{sealed: forged}

	if _, err := signer.SignTransactionBound(context.Background(), input, jtiHash, proof); !errors.Is(err, ErrStepUpTokenStateRequired) {
		t.Fatalf("SignTransactionBound fully matching caller proof err = %v, want ErrStepUpTokenStateRequired", err)
	}
}

func TestTokenSignerRejectsNonEdDSAAndMixedAudienceKeys(t *testing.T) {
	now := tokenTestNow()
	key := tokenTestSigningKey()
	key.Algorithm = "RS256"
	if _, err := NewStepUpTokenSigner(StepUpTokenSignerConfig{
		Issuer: tokenTestIssuer,
		Key:    key,
		Now:    func() time.Time { return now },
	}); !errors.Is(err, ErrStepUpTokenKeyRejected) {
		t.Fatalf("RS256 key err = %v, want ErrStepUpTokenKeyRejected", err)
	}

	key = tokenTestSigningKey()
	key.Audience = "storefront"
	if _, err := NewStepUpTokenSigner(StepUpTokenSignerConfig{
		Issuer: tokenTestIssuer,
		Key:    key,
		Now:    func() time.Time { return now },
	}); !errors.Is(err, ErrStepUpTokenKeyRejected) {
		t.Fatalf("mixed audience key err = %v, want ErrStepUpTokenKeyRejected", err)
	}

	key = tokenTestSigningKey()
	key.PublishAt = now.Add(time.Second)
	if _, err := NewStepUpTokenSigner(StepUpTokenSignerConfig{
		Issuer: tokenTestIssuer,
		Key:    key,
		Now:    func() time.Time { return now },
	}); !errors.Is(err, ErrStepUpTokenKeyRejected) {
		t.Fatalf("future publish key err = %v, want ErrStepUpTokenKeyRejected", err)
	}
}

func tokenHeader(t *testing.T, compact string) map[string]any {
	t.Helper()
	parts := strings.Split(compact, ".")
	if len(parts) != 3 {
		t.Fatalf("token has %d segments, want 3", len(parts))
	}
	data, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		t.Fatalf("decode protected header: %v", err)
	}
	var header map[string]any
	if err := json.Unmarshal(data, &header); err != nil {
		t.Fatalf("unmarshal protected header: %v", err)
	}
	return header
}

const (
	tokenTestIssuer     = "https://api.zapna.invalid"
	tokenTestTargetHash = "v1:test:9QhVaZv_Jp4zzya31PDfm3fEoar-VlmyNvaprUOavLs"
	tokenTestNonceHash  = "v1:test:HsIsSRrL8OyInSNdHWIpFIkxUCs7E70_Sjdrh-K9IMc"
)

func tokenTestNow() time.Time {
	return time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
}

func tokenTestSigningKey() StepUpSigningKey {
	return tokenTestSigningKeyWithID("kid-current", "v2-026-step-up-token-test-key")
}

func tokenTestSigningKeyWithID(keyID string, seedMaterial string) StepUpSigningKey {
	seed := sha256.Sum256([]byte(seedMaterial))
	privateKey := ed25519.NewKeyFromSeed(seed[:])
	return StepUpSigningKey{
		KeyID:      keyID,
		Algorithm:  StepUpTokenAlgorithm,
		Audience:   StepUpTokenAudience,
		Use:        StepUpKeyUseSignature,
		PrivateKey: privateKey,
		PublicKey:  privateKey.Public().(ed25519.PublicKey),
		PublishAt:  tokenTestNow().Add(-time.Minute),
	}
}

var tokenTestStagingAuthority = func() *stagingproof.Authority {
	authority, err := stagingproof.NewAuthority()
	if err != nil {
		panic(err)
	}
	return authority
}()

func tokenTestSigner(now time.Time) StepUpTokenSigner {
	return tokenTestSignerWithKey(now, "kid-current", "v2-026-step-up-token-test-key")
}

func tokenTestSignerWithKey(now time.Time, keyID string, seedMaterial string) StepUpTokenSigner {
	signer := rawTokenTestSigner(now, keyID, seedMaterial)
	signer.transactionProofVerifier = tokenTestStagingAuthority.Verifier()
	signer.transactionProofBound = true
	return signer
}

func rawTokenTestSigner(now time.Time, keyID string, seedMaterial string) StepUpTokenSigner {
	signer, err := NewStepUpTokenSigner(StepUpTokenSignerConfig{
		Issuer: tokenTestIssuer,
		Key:    tokenTestSigningKeyWithID(keyID, seedMaterial),
		Now:    func() time.Time { return now },
	})
	if err != nil {
		panic(err)
	}
	return signer
}

func tokenIssueRecordForSignerTest(input StepUpTokenIssueInput, jtiHash []byte) StepUpTokenIssueRecord {
	return StepUpTokenIssueRecord{
		JTIHash:            jtiHash,
		ChallengeID:        input.ChallengeID,
		ActionKey:          input.ActionKey,
		Capability:         input.Capability,
		RegistryVersion:    input.RegistryVersion,
		SessionID:          input.SessionID,
		DeviceBindingID:    input.DeviceBindingID,
		TenantID:           input.TenantID,
		TargetHash:         input.TargetHash,
		ChallengeNonceHash: input.NonceHash,
		Status:             StepUpTokenStatusIssued,
		IssuedAt:           input.IssuedAt,
		ExpiresAt:          input.ExpiresAt,
		ProofVerifiedAt:    input.ProofVerifiedAt,
	}
}

func validTokenIssueInput(now time.Time) StepUpTokenIssueInput {
	return StepUpTokenIssueInput{
		JTI:                      "token-01HZYA2R6W5R8H4M7VJ1N2Q3P4",
		ChallengeID:              "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		SessionID:                "session-01HZYA2R6W5R8H4M7VJ1N2Q3P5",
		DeviceBindingID:          "device-01HZYA2R6W5R8H4M7VJ1N2Q3P6",
		TenantID:                 "tenant-01HZYA2R6W5R8H4M7VJ1N2Q3P7",
		ActionKey:                StepUpActionPayoutConfigChange,
		Capability:               "payout.config.write",
		TargetHash:               tokenTestTargetHash,
		NonceHash:                tokenTestNonceHash,
		RegistryVersion:          7,
		TTLSeconds:               120,
		ChallengeDurablyStored:   true,
		ProofVerifiedAt:          now.Add(-time.Second),
		TokenRowDurablyStored:    true,
		ExpiresAt:                now.Add(2 * time.Minute),
		ChallengeNonceHash:       tokenTestNonceHash,
		ChallengeTargetHash:      tokenTestTargetHash,
		ChallengeRegistryVersion: 7,
	}
}
