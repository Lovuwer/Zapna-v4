package authstepup

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

func TestTokenVerifierValidatesClaimsSignatureAndDBBackedState(t *testing.T) {
	now := tokenTestNow()
	issued := mustSignToken(t, now, validTokenIssueInput(now))
	verified, err := tokenTestVerifier(now).Verify(context.Background(), issued.Compact, validTokenState(now))
	if err != nil {
		t.Fatalf("Verify returned error: %v", err)
	}
	if !verified.Authoritative {
		t.Fatalf("Verify returned non-authoritative token result")
	}
	if verified.Claims.JTI != issued.Claims.JTI || verified.Claims.NonceHash != tokenTestNonceHash {
		t.Fatalf("verified claims = %#v, issued = %#v", verified.Claims, issued.Claims)
	}
}

func TestTokenVerifierRequiresDBBackedStateAndRejectsNonceMismatch(t *testing.T) {
	now := tokenTestNow()
	issued := mustSignToken(t, now, validTokenIssueInput(now))
	if _, err := tokenTestVerifier(now).Verify(context.Background(), issued.Compact, StepUpTokenState{}); !errors.Is(err, ErrStepUpTokenStateRequired) {
		t.Fatalf("Verify without state err = %v, want ErrStepUpTokenStateRequired", err)
	}

	state := validTokenState(now)
	state.NonceHash = "v1:test:SxJbDBAhXJoA9SB_F0E1XfVynGO-R8UIdk-YQ02cqPY"
	if _, err := tokenTestVerifier(now).Verify(context.Background(), issued.Compact, state); !errors.Is(err, ErrStepUpNonceMismatch) {
		t.Fatalf("Verify nonce mismatch err = %v, want ErrStepUpNonceMismatch", err)
	}
}

func TestTokenVerifierRejectsWrongIssuerAudienceAndUnknownKid(t *testing.T) {
	now := tokenTestNow()
	tests := []struct {
		name   string
		token  func(*testing.T) string
		verify StepUpTokenVerifier
		want   error
	}{
		{
			name: "wrong issuer",
			token: func(t *testing.T) string {
				return mustSignToken(t, now, validTokenIssueInput(now)).Compact
			},
			verify: mustVerifier(StepUpTokenVerifierConfig{
				Issuer:   "https://other.zapna.invalid",
				Audience: StepUpTokenAudience,
				Keys:     []StepUpVerificationKey{tokenTestSigningKey().VerificationKey()},
				Now:      func() time.Time { return now },
			}),
			want: ErrStepUpTokenInvalid,
		},
		{
			name: "unknown kid",
			token: func(t *testing.T) string {
				return mustSignToken(t, now, validTokenIssueInput(now)).Compact
			},
			verify: mustVerifier(StepUpTokenVerifierConfig{
				Issuer:   tokenTestIssuer,
				Audience: StepUpTokenAudience,
				Keys:     []StepUpVerificationKey{},
				Now:      func() time.Time { return now },
			}),
			want: ErrStepUpTokenKeyRejected,
		},
		{
			name: "audience mismatch",
			token: func(t *testing.T) string {
				return signRawTokenWithAudience(t, now, "storefront")
			},
			verify: tokenTestVerifier(now),
			want:   ErrStepUpTokenInvalid,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := test.verify.Verify(context.Background(), test.token(t), validTokenState(now)); !errors.Is(err, test.want) {
				t.Fatalf("Verify err = %v, want %v", err, test.want)
			}
		})
	}
}

func TestTokenVerifierRejectsAlgorithmFallbackAndDecodeOnlyAuthorization(t *testing.T) {
	now := tokenTestNow()
	issued := mustSignToken(t, now, validTokenIssueInput(now))
	tests := []struct {
		name   string
		header map[string]any
	}{
		{name: "missing kid", header: map[string]any{"alg": StepUpTokenAlgorithm, "typ": "JWT"}},
		{name: "none algorithm", header: map[string]any{"alg": "none", "kid": "kid-current", "typ": "JWT"}},
		{name: "HS algorithm", header: map[string]any{"alg": "HS256", "kid": "kid-current", "typ": "JWT"}},
		{name: "RS algorithm", header: map[string]any{"alg": "RS256", "kid": "kid-current", "typ": "JWT"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tampered := replaceTokenHeader(t, issued.Compact, test.header)
			if _, err := tokenTestVerifier(now).Verify(context.Background(), tampered, validTokenState(now)); !errors.Is(err, ErrStepUpTokenKeyRejected) {
				t.Fatalf("Verify tampered header err = %v, want ErrStepUpTokenKeyRejected", err)
			}
		})
	}

	diagnostic, err := DecodeStepUpTokenDiagnostics(issued.Compact)
	if err != nil {
		t.Fatalf("DecodeStepUpTokenDiagnostics returned error: %v", err)
	}
	if diagnostic.Authoritative {
		t.Fatalf("decode-only diagnostics must not authorize protected actions")
	}
	if diagnostic.Claims.JTI == "" || diagnostic.Claims.NonceHash == "" {
		t.Fatalf("diagnostic claims missing useful non-authoritative fields: %#v", diagnostic.Claims)
	}
}

func TestTokenVerifierRejectsConsumedStateAndRegistryTTLDrift(t *testing.T) {
	now := tokenTestNow()
	issued := mustSignToken(t, now, validTokenIssueInput(now))

	state := validTokenState(now)
	state.Status = "consumed"
	if _, err := tokenTestVerifier(now).Verify(context.Background(), issued.Compact, state); !errors.Is(err, ErrStepUpTokenConsumed) {
		t.Fatalf("Verify consumed state err = %v, want ErrStepUpTokenConsumed", err)
	}

	state = validTokenState(now)
	state.TTLSeconds = 0
	if _, err := tokenTestVerifier(now).Verify(context.Background(), issued.Compact, state); !errors.Is(err, ErrStepUpTokenStateRequired) {
		t.Fatalf("Verify missing ttl err = %v, want ErrStepUpTokenStateRequired", err)
	}

	state = validTokenState(now)
	state.TTLSeconds = 60
	if _, err := tokenTestVerifier(now).Verify(context.Background(), issued.Compact, state); !errors.Is(err, ErrStepUpTokenExpired) {
		t.Fatalf("Verify ttl drift err = %v, want ErrStepUpTokenExpired", err)
	}
}

func TestTokenVerifierUsesJWTNumericDatePrecisionForPersistedRemainingTTL(t *testing.T) {
	issuedAt := tokenTestNow().Add(902 * time.Millisecond)
	expiresAt := tokenTestNow().Add(108*time.Second + 536*time.Millisecond)
	input := validTokenIssueInput(issuedAt)
	input.ExpiresAt = expiresAt
	issued := mustSignToken(t, issuedAt, input)
	row := stepUpProofTokenRow{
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
		IssuedAt:           issuedAt,
		ExpiresAt:          expiresAt,
	}

	state := row.tokenState(input.JTI)
	if state.TTLSeconds != 108 {
		t.Fatalf("persisted token TTL = %d, want 108 seconds at JWT NumericDate precision", state.TTLSeconds)
	}
	if _, err := tokenTestVerifier(issuedAt.Add(100 * time.Millisecond)).Verify(context.Background(), issued.Compact, state); err != nil {
		t.Fatalf("Verify rejected an immediately consumed persisted token: %v", err)
	}
}

func TestTokenVerifierRejectsRetiredKidAfterRetentionWindow(t *testing.T) {
	now := tokenTestNow()
	input := validTokenIssueInput(now)
	input.TTLSeconds = StepUpTokenMaxTTLSeconds
	input.ExpiresAt = now.Add(time.Duration(input.TTLSeconds) * time.Second)
	issued := mustSignToken(t, now, input)
	state := validTokenState(now)
	state.TTLSeconds = input.TTLSeconds
	state.ExpiresAt = input.ExpiresAt

	key := tokenTestSigningKey().VerificationKey()
	key.RetiredAt = now.Add(-2 * time.Minute)
	key.RetainUntil = StepUpRetiredKeyRetainUntil(key.RetiredAt)
	if _, err := mustVerifier(StepUpTokenVerifierConfig{
		Issuer:   tokenTestIssuer,
		Audience: StepUpTokenAudience,
		Keys:     []StepUpVerificationKey{key},
		Now:      func() time.Time { return key.RetainUntil },
	}).Verify(context.Background(), issued.Compact, state); err != nil {
		t.Fatalf("Verify at retired key retention boundary returned error: %v", err)
	}
	if _, err := mustVerifier(StepUpTokenVerifierConfig{
		Issuer:   tokenTestIssuer,
		Audience: StepUpTokenAudience,
		Keys:     []StepUpVerificationKey{key},
		Now:      func() time.Time { return key.RetainUntil.Add(time.Second) },
	}).Verify(context.Background(), issued.Compact, state); !errors.Is(err, ErrStepUpTokenKeyRejected) {
		t.Fatalf("Verify after retired key retention window err = %v, want ErrStepUpTokenKeyRejected", err)
	}
}

func TestTokenVerifierEnforcesThirtySecondSkewAndDBExpiry(t *testing.T) {
	now := tokenTestNow()
	issued := mustSignToken(t, now, validTokenIssueInput(now))
	if _, err := tokenTestVerifier(now.Add(-30*time.Second)).Verify(context.Background(), issued.Compact, validTokenState(now)); err != nil {
		t.Fatalf("Verify at exact max not-before skew returned error: %v", err)
	}
	if _, err := tokenTestVerifier(now.Add(-31*time.Second)).Verify(context.Background(), issued.Compact, validTokenState(now)); !errors.Is(err, ErrStepUpTokenInvalid) {
		t.Fatalf("Verify before max not-before skew err = %v, want ErrStepUpTokenInvalid", err)
	}

	state := validTokenState(now)
	state.ExpiresAt = now.Add(3 * time.Minute)
	if _, err := tokenTestVerifier(now.Add(2*time.Minute+31*time.Second)).Verify(context.Background(), issued.Compact, state); !errors.Is(err, ErrStepUpTokenExpired) {
		t.Fatalf("Verify after max skew err = %v, want ErrStepUpTokenExpired", err)
	}

	state = validTokenState(now)
	state.ExpiresAt = now.Add(-time.Second)
	if _, err := tokenTestVerifier(now).Verify(context.Background(), issued.Compact, state); !errors.Is(err, ErrStepUpTokenExpired) {
		t.Fatalf("Verify expired DB row err = %v, want ErrStepUpTokenExpired", err)
	}
}

func replaceTokenHeader(t *testing.T, compact string, header map[string]any) string {
	t.Helper()
	parts := strings.Split(compact, ".")
	if len(parts) != 3 {
		t.Fatalf("token has %d segments, want 3", len(parts))
	}
	parts[0] = encodeJWTPart(t, header)
	return strings.Join(parts, ".")
}

func signRawTokenWithAudience(t *testing.T, now time.Time, audience string) string {
	t.Helper()
	key := tokenTestSigningKey()
	options := (&jose.SignerOptions{}).
		WithType(jose.ContentType("JWT")).
		WithHeader(jose.HeaderKey("kid"), key.KeyID)
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.EdDSA, Key: key.PrivateKey}, options)
	if err != nil {
		t.Fatalf("NewSigner returned error: %v", err)
	}
	input := validTokenIssueInput(now)
	publicClaims := jwt.Claims{
		Issuer:    tokenTestIssuer,
		Audience:  jwt.Audience{audience},
		Expiry:    jwt.NewNumericDate(input.ExpiresAt),
		NotBefore: jwt.NewNumericDate(now),
		IssuedAt:  jwt.NewNumericDate(now),
		ID:        input.JTI,
	}
	privateClaims := stepUpPrivateClaims{
		SessionID:       input.SessionID,
		DeviceBindingID: input.DeviceBindingID,
		TenantID:        input.TenantID,
		ActionKey:       input.ActionKey,
		Capability:      input.Capability,
		TargetHash:      input.TargetHash,
		NonceHash:       input.NonceHash,
		ChallengeID:     input.ChallengeID,
		RegistryVersion: input.RegistryVersion,
	}
	compact, err := jwt.Signed(signer).Claims(publicClaims).Claims(privateClaims).Serialize()
	if err != nil {
		t.Fatalf("Serialize returned error: %v", err)
	}
	return compact
}

func encodeJWTPart(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal JWT part: %v", err)
	}
	return base64.RawURLEncoding.EncodeToString(data)
}

func mustSignToken(t *testing.T, now time.Time, input StepUpTokenIssueInput) SignedStepUpToken {
	t.Helper()
	issued, err := tokenTestSigner(now).Sign(context.Background(), input)
	if err != nil {
		t.Fatalf("Sign returned error: %v", err)
	}
	return issued
}

func tokenTestVerifier(now time.Time) StepUpTokenVerifier {
	return mustVerifier(StepUpTokenVerifierConfig{
		Issuer:   tokenTestIssuer,
		Audience: StepUpTokenAudience,
		Keys:     []StepUpVerificationKey{tokenTestSigningKey().VerificationKey()},
		Now:      func() time.Time { return now },
	})
}

func mustVerifier(config StepUpTokenVerifierConfig) StepUpTokenVerifier {
	verifier, err := NewStepUpTokenVerifier(config)
	if err != nil {
		panic(err)
	}
	return verifier
}

func validTokenState(now time.Time) StepUpTokenState {
	return StepUpTokenState{
		JTI:             "token-01HZYA2R6W5R8H4M7VJ1N2Q3P4",
		ChallengeID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		SessionID:       "session-01HZYA2R6W5R8H4M7VJ1N2Q3P5",
		DeviceBindingID: "device-01HZYA2R6W5R8H4M7VJ1N2Q3P6",
		TenantID:        "tenant-01HZYA2R6W5R8H4M7VJ1N2Q3P7",
		ActionKey:       StepUpActionPayoutConfigChange,
		Capability:      "payout.config.write",
		TargetHash:      tokenTestTargetHash,
		NonceHash:       tokenTestNonceHash,
		Status:          StepUpTokenStatusIssued,
		RegistryVersion: 7,
		TTLSeconds:      120,
		ExpiresAt:       now.Add(2 * time.Minute),
	}
}
