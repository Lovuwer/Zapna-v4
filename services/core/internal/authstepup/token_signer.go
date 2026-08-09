package authstepup

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/zapna/core/internal/authstepup/stagingproof"
)

var (
	ErrStepUpTokenInvalid       = errors.New("authstepup step-up token invalid")
	ErrStepUpTokenStateRequired = errors.New("authstepup step-up token durable state required")
)

const (
	StepUpTokenMinTTLSeconds = 60
	StepUpTokenMaxTTLSeconds = 300
	StepUpRetiredKeyGrace    = 60 * time.Second
)

type StepUpTokenSignerConfig struct {
	Issuer string
	Key    StepUpSigningKey
	Now    func() time.Time
}

type StepUpTokenSigner struct {
	issuer                   string
	key                      StepUpSigningKey
	now                      func() time.Time
	transactionProofVerifier stagingproof.Verifier
	transactionProofBound    bool
}

type StepUpTokenIssueInput struct {
	JTI                      string
	ChallengeID              string
	SessionID                string
	DeviceBindingID          string
	TenantID                 string
	ActionKey                string
	Capability               string
	TargetHash               string
	NonceHash                string
	RegistryVersion          int
	TTLSeconds               int
	ChallengeDurablyStored   bool
	ProofVerifiedAt          time.Time
	TokenRowDurablyStored    bool
	IssuedAt                 time.Time
	ExpiresAt                time.Time
	ChallengeNonceHash       string
	ChallengeTargetHash      string
	ChallengeRegistryVersion int
}

type SignedStepUpToken struct {
	Compact string
	KeyID   string
	Claims  StepUpTokenClaims
}

type StepUpTokenClaims struct {
	Issuer          string
	Audience        string
	IssuedAt        time.Time
	NotBefore       time.Time
	ExpiresAt       time.Time
	JTI             string
	SessionID       string
	DeviceBindingID string
	TenantID        string
	ActionKey       string
	Capability      string
	TargetHash      string
	NonceHash       string
	ChallengeID     string
	RegistryVersion int
}

type stepUpPrivateClaims struct {
	SessionID       string `json:"sid"`
	DeviceBindingID string `json:"did"`
	TenantID        string `json:"tenant_id,omitempty"`
	ActionKey       string `json:"action_key"`
	Capability      string `json:"capability"`
	TargetHash      string `json:"target_hash"`
	NonceHash       string `json:"nonce_hash"`
	ChallengeID     string `json:"challenge_id"`
	RegistryVersion int    `json:"registry_version"`
}

func NewStepUpTokenSigner(config StepUpTokenSignerConfig) (StepUpTokenSigner, error) {
	now := config.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	if strings.TrimSpace(config.Issuer) == "" {
		return StepUpTokenSigner{}, ErrStepUpTokenInvalid
	}
	key, err := validateSigningKeyProfile(config.Key, now().UTC())
	if err != nil {
		return StepUpTokenSigner{}, err
	}
	return StepUpTokenSigner{issuer: config.Issuer, key: key, now: now}, nil
}

func (s StepUpTokenSigner) Sign(_ context.Context, input StepUpTokenIssueInput) (SignedStepUpToken, error) {
	return s.sign(input, true)
}

func (s StepUpTokenSigner) SignTransactionBound(_ context.Context, input StepUpTokenIssueInput, jtiHash []byte, proof stepUpTokenRowStagingProof) (SignedStepUpToken, error) {
	if input.TokenRowDurablyStored ||
		!s.transactionProofBound ||
		!s.transactionProofVerifier.Verify(stepUpTokenStagingPayloadForInput(input, jtiHash), proof.sealed) {
		return SignedStepUpToken{}, ErrStepUpTokenStateRequired
	}
	return s.sign(input, false)
}

func (s StepUpTokenSigner) sign(input StepUpTokenIssueInput, requireDurableTokenRow bool) (SignedStepUpToken, error) {
	now := s.now().UTC()
	issuedAt := input.IssuedAt.UTC()
	if issuedAt.IsZero() {
		issuedAt = now
	}
	if err := validateIssueInput(input, now, issuedAt, requireDurableTokenRow); err != nil {
		return SignedStepUpToken{}, err
	}
	signingKey, err := validateSigningKeyProfile(s.key, issuedAt)
	if err != nil {
		return SignedStepUpToken{}, err
	}

	publicClaims := jwt.Claims{
		Issuer:    s.issuer,
		Audience:  jwt.Audience{StepUpTokenAudience},
		Expiry:    jwt.NewNumericDate(input.ExpiresAt.UTC()),
		NotBefore: jwt.NewNumericDate(issuedAt),
		IssuedAt:  jwt.NewNumericDate(issuedAt),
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
	options := (&jose.SignerOptions{}).
		WithType(jose.ContentType("JWT")).
		WithHeader(jose.HeaderKey("kid"), signingKey.KeyID)
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.EdDSA, Key: signingKey.PrivateKey}, options)
	if err != nil {
		return SignedStepUpToken{}, fmt.Errorf("%w: signer init", ErrStepUpTokenKeyRejected)
	}
	compact, err := jwt.Signed(signer).Claims(publicClaims).Claims(privateClaims).Serialize()
	if err != nil {
		return SignedStepUpToken{}, fmt.Errorf("%w: serialize", ErrStepUpTokenInvalid)
	}
	return SignedStepUpToken{
		Compact: compact,
		KeyID:   signingKey.KeyID,
		Claims:  stepUpTokenClaimsFromParts(s.issuer, StepUpTokenAudience, issuedAt, input.ExpiresAt.UTC(), input),
	}, nil
}

func validateIssueInput(input StepUpTokenIssueInput, now time.Time, issuedAt time.Time, requireDurableTokenRow bool) error {
	if !input.ChallengeDurablyStored || input.ProofVerifiedAt.IsZero() || (requireDurableTokenRow && !input.TokenRowDurablyStored) {
		return ErrStepUpTokenStateRequired
	}
	if strings.TrimSpace(input.JTI) == "" || strings.TrimSpace(input.ChallengeID) == "" ||
		strings.TrimSpace(input.SessionID) == "" || strings.TrimSpace(input.DeviceBindingID) == "" ||
		strings.TrimSpace(input.ActionKey) == "" || strings.TrimSpace(input.Capability) == "" {
		return ErrStepUpTokenStateRequired
	}
	if input.RegistryVersion < 1 || input.ChallengeRegistryVersion != input.RegistryVersion {
		return ErrStepUpTokenStateRequired
	}
	if input.TTLSeconds < StepUpTokenMinTTLSeconds || input.TTLSeconds > StepUpTokenMaxTTLSeconds {
		return ErrStepUpTokenStateRequired
	}
	if input.TargetHash == "" || input.ChallengeTargetHash == "" || input.TargetHash != input.ChallengeTargetHash {
		return ErrStepUpTokenStateRequired
	}
	if input.NonceHash == "" || input.ChallengeNonceHash == "" || input.NonceHash != input.ChallengeNonceHash {
		return ErrStepUpTokenStateRequired
	}
	if _, err := ParseTargetHash(input.TargetHash); err != nil {
		return fmt.Errorf("%w: target_hash", ErrStepUpTokenInvalid)
	}
	if _, err := ParseNonceHash(input.NonceHash); err != nil {
		return fmt.Errorf("%w: nonce_hash", ErrStepUpTokenInvalid)
	}
	if issuedAt.IsZero() || issuedAt.After(now.Add(5*time.Second)) {
		return ErrStepUpTokenStateRequired
	}
	if input.ProofVerifiedAt.UTC().After(issuedAt) {
		return ErrStepUpTokenStateRequired
	}
	if !input.ExpiresAt.UTC().After(issuedAt) {
		return ErrStepUpTokenStateRequired
	}
	if input.ExpiresAt.UTC().After(issuedAt.Add(time.Duration(input.TTLSeconds) * time.Second)) {
		return ErrStepUpTokenStateRequired
	}
	return nil
}

func stepUpTokenClaimsFromParts(issuer string, audience string, issuedAt time.Time, expiresAt time.Time, input StepUpTokenIssueInput) StepUpTokenClaims {
	return StepUpTokenClaims{
		Issuer:          issuer,
		Audience:        audience,
		IssuedAt:        issuedAt,
		NotBefore:       issuedAt,
		ExpiresAt:       expiresAt,
		JTI:             input.JTI,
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
}
