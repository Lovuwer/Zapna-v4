package authstepup

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

const (
	StepUpTokenMaxClockSkew   = 30 * time.Second
	StepUpTokenStatusIssued   = "issued"
	StepUpTokenStatusConsumed = "consumed"
	StepUpTokenStatusExpired  = "expired"
	StepUpTokenStatusRevoked  = "revoked"
)

var (
	ErrStepUpTokenExpired  = errors.New("authstepup step-up token expired")
	ErrStepUpTokenConsumed = errors.New("authstepup step-up token consumed")
	ErrStepUpNonceMismatch = errors.New("authstepup step-up nonce mismatch")
)

type StepUpTokenVerifierConfig struct {
	Issuer    string
	Audience  string
	Keys      []StepUpVerificationKey
	Now       func() time.Time
	ClockSkew time.Duration
}

type StepUpTokenVerifier struct {
	issuer    string
	audience  string
	keys      map[string]StepUpVerificationKey
	now       func() time.Time
	clockSkew time.Duration
}

type StepUpTokenState struct {
	JTI             string
	ChallengeID     string
	SessionID       string
	DeviceBindingID string
	TenantID        string
	ActionKey       string
	Capability      string
	TargetHash      string
	NonceHash       string
	Status          string
	RegistryVersion int
	TTLSeconds      int
	ExpiresAt       time.Time
}

type VerifiedStepUpToken struct {
	Claims        StepUpTokenClaims
	Authoritative bool
}

func NewStepUpTokenVerifier(config StepUpTokenVerifierConfig) (StepUpTokenVerifier, error) {
	if strings.TrimSpace(config.Issuer) == "" {
		return StepUpTokenVerifier{}, ErrStepUpTokenInvalid
	}
	audience := config.Audience
	if audience == "" {
		audience = StepUpTokenAudience
	}
	if audience != StepUpTokenAudience {
		return StepUpTokenVerifier{}, ErrStepUpTokenInvalid
	}
	now := config.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	clockSkew := config.ClockSkew
	if clockSkew == 0 {
		clockSkew = StepUpTokenMaxClockSkew
	}
	if clockSkew < 0 || clockSkew > StepUpTokenMaxClockSkew {
		return StepUpTokenVerifier{}, ErrStepUpTokenInvalid
	}
	keys := make(map[string]StepUpVerificationKey, len(config.Keys))
	for _, key := range config.Keys {
		normalized, err := normalizeVerificationKeyProfile(key)
		if err != nil {
			return StepUpTokenVerifier{}, err
		}
		key = normalized
		if _, exists := keys[key.KeyID]; exists {
			return StepUpTokenVerifier{}, ErrStepUpTokenKeyRejected
		}
		keys[key.KeyID] = key
	}
	return StepUpTokenVerifier{issuer: config.Issuer, audience: audience, keys: keys, now: now, clockSkew: clockSkew}, nil
}

func (v StepUpTokenVerifier) Verify(_ context.Context, compact string, state StepUpTokenState) (VerifiedStepUpToken, error) {
	now := v.now().UTC()
	header, err := protectedHeader(compact)
	if err != nil {
		return VerifiedStepUpToken{}, err
	}
	if header.Algorithm != StepUpTokenAlgorithm || header.KeyID == "" {
		return VerifiedStepUpToken{}, ErrStepUpTokenKeyRejected
	}
	key, ok := v.keys[header.KeyID]
	if !ok || !key.publishableAt(now) {
		return VerifiedStepUpToken{}, ErrStepUpTokenKeyRejected
	}
	if key.Audience != v.audience {
		return VerifiedStepUpToken{}, ErrStepUpTokenKeyRejected
	}
	if err := validateTokenState(state, now); err != nil {
		return VerifiedStepUpToken{}, err
	}

	parsed, err := jwt.ParseSigned(compact, []jose.SignatureAlgorithm{jose.EdDSA})
	if err != nil {
		return VerifiedStepUpToken{}, fmt.Errorf("%w: parse", ErrStepUpTokenInvalid)
	}
	var publicClaims jwt.Claims
	var privateClaims stepUpPrivateClaims
	if err := parsed.Claims(key.PublicKey, &publicClaims, &privateClaims); err != nil {
		return VerifiedStepUpToken{}, fmt.Errorf("%w: claims", ErrStepUpTokenInvalid)
	}
	if err := publicClaims.ValidateWithLeeway(jwt.Expected{
		Issuer:      v.issuer,
		AnyAudience: jwt.Audience{v.audience},
		Time:        now,
	}, v.clockSkew); err != nil {
		if errors.Is(err, jwt.ErrExpired) {
			return VerifiedStepUpToken{}, ErrStepUpTokenExpired
		}
		return VerifiedStepUpToken{}, fmt.Errorf("%w: registered claims", ErrStepUpTokenInvalid)
	}
	claims, err := claimsFromJWT(publicClaims, privateClaims)
	if err != nil {
		return VerifiedStepUpToken{}, err
	}
	if err := compareClaimsToState(claims, state); err != nil {
		return VerifiedStepUpToken{}, err
	}
	return VerifiedStepUpToken{Claims: claims, Authoritative: true}, nil
}

func DecodeStepUpTokenDiagnostics(compact string) (VerifiedStepUpToken, error) {
	parsed, err := jwt.ParseSigned(compact, []jose.SignatureAlgorithm{jose.EdDSA})
	if err != nil {
		return VerifiedStepUpToken{}, fmt.Errorf("%w: parse", ErrStepUpTokenInvalid)
	}
	var publicClaims jwt.Claims
	var privateClaims stepUpPrivateClaims
	if err := parsed.UnsafeClaimsWithoutVerification(&publicClaims, &privateClaims); err != nil {
		return VerifiedStepUpToken{}, fmt.Errorf("%w: claims", ErrStepUpTokenInvalid)
	}
	claims, err := claimsFromJWT(publicClaims, privateClaims)
	if err != nil {
		return VerifiedStepUpToken{}, err
	}
	return VerifiedStepUpToken{Claims: claims, Authoritative: false}, nil
}

type protectedTokenHeader struct {
	Algorithm string `json:"alg"`
	KeyID     string `json:"kid"`
	Type      string `json:"typ"`
}

func protectedHeader(compact string) (protectedTokenHeader, error) {
	parts := strings.Split(compact, ".")
	if len(parts) != 3 {
		return protectedTokenHeader{}, ErrStepUpTokenInvalid
	}
	data, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return protectedTokenHeader{}, fmt.Errorf("%w: header", ErrStepUpTokenInvalid)
	}
	var header protectedTokenHeader
	if err := json.Unmarshal(data, &header); err != nil {
		return protectedTokenHeader{}, fmt.Errorf("%w: header", ErrStepUpTokenInvalid)
	}
	if header.Type != "" && header.Type != "JWT" {
		return protectedTokenHeader{}, ErrStepUpTokenInvalid
	}
	return header, nil
}

func validateTokenState(state StepUpTokenState, now time.Time) error {
	if strings.TrimSpace(state.JTI) == "" || strings.TrimSpace(state.ChallengeID) == "" ||
		strings.TrimSpace(state.SessionID) == "" || strings.TrimSpace(state.DeviceBindingID) == "" ||
		strings.TrimSpace(state.ActionKey) == "" || strings.TrimSpace(state.Capability) == "" ||
		strings.TrimSpace(state.TargetHash) == "" || strings.TrimSpace(state.NonceHash) == "" ||
		state.RegistryVersion < 1 || state.ExpiresAt.IsZero() ||
		state.TTLSeconds < StepUpTokenMinTTLSeconds || state.TTLSeconds > StepUpTokenMaxTTLSeconds {
		return ErrStepUpTokenStateRequired
	}
	if state.Status != StepUpTokenStatusIssued {
		return ErrStepUpTokenConsumed
	}
	if !state.ExpiresAt.UTC().After(now) {
		return ErrStepUpTokenExpired
	}
	if _, err := ParseTargetHash(state.TargetHash); err != nil {
		return fmt.Errorf("%w: target_hash", ErrStepUpTokenInvalid)
	}
	if _, err := ParseNonceHash(state.NonceHash); err != nil {
		return fmt.Errorf("%w: nonce_hash", ErrStepUpTokenInvalid)
	}
	return nil
}

func claimsFromJWT(publicClaims jwt.Claims, privateClaims stepUpPrivateClaims) (StepUpTokenClaims, error) {
	if publicClaims.Expiry == nil || publicClaims.NotBefore == nil || publicClaims.IssuedAt == nil {
		return StepUpTokenClaims{}, ErrStepUpTokenInvalid
	}
	if len(publicClaims.Audience) != 1 {
		return StepUpTokenClaims{}, ErrStepUpTokenInvalid
	}
	claims := StepUpTokenClaims{
		Issuer:          publicClaims.Issuer,
		Audience:        publicClaims.Audience[0],
		IssuedAt:        publicClaims.IssuedAt.Time().UTC(),
		NotBefore:       publicClaims.NotBefore.Time().UTC(),
		ExpiresAt:       publicClaims.Expiry.Time().UTC(),
		JTI:             publicClaims.ID,
		SessionID:       privateClaims.SessionID,
		DeviceBindingID: privateClaims.DeviceBindingID,
		TenantID:        privateClaims.TenantID,
		ActionKey:       privateClaims.ActionKey,
		Capability:      privateClaims.Capability,
		TargetHash:      privateClaims.TargetHash,
		NonceHash:       privateClaims.NonceHash,
		ChallengeID:     privateClaims.ChallengeID,
		RegistryVersion: privateClaims.RegistryVersion,
	}
	if claims.Issuer == "" || claims.Audience != StepUpTokenAudience || claims.JTI == "" ||
		claims.SessionID == "" || claims.DeviceBindingID == "" || claims.ActionKey == "" ||
		claims.Capability == "" || claims.TargetHash == "" || claims.NonceHash == "" ||
		claims.ChallengeID == "" || claims.RegistryVersion < 1 {
		return StepUpTokenClaims{}, ErrStepUpTokenInvalid
	}
	return claims, nil
}

func compareClaimsToState(claims StepUpTokenClaims, state StepUpTokenState) error {
	if claims.NonceHash != state.NonceHash {
		return ErrStepUpNonceMismatch
	}
	if claims.JTI != state.JTI || claims.ChallengeID != state.ChallengeID ||
		claims.SessionID != state.SessionID || claims.DeviceBindingID != state.DeviceBindingID ||
		claims.TenantID != state.TenantID || claims.ActionKey != state.ActionKey ||
		claims.Capability != state.Capability || claims.TargetHash != state.TargetHash ||
		claims.RegistryVersion != state.RegistryVersion {
		return ErrStepUpTokenInvalid
	}
	if claims.ExpiresAt.After(state.ExpiresAt.UTC()) {
		return ErrStepUpTokenExpired
	}
	if claims.ExpiresAt.After(claims.IssuedAt.Add(time.Duration(state.TTLSeconds) * time.Second)) {
		return ErrStepUpTokenExpired
	}
	return nil
}
