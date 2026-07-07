package authstepup

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"sort"
	"time"
)

const (
	StepUpTokenAlgorithm  = "EdDSA"
	StepUpTokenAudience   = "step_up"
	StepUpKeyUseSignature = "sig"
)

var ErrStepUpTokenKeyRejected = errors.New("authstepup step-up token key rejected")

type StepUpSigningKey struct {
	KeyID       string
	Algorithm   string
	Audience    string
	Use         string
	PrivateKey  ed25519.PrivateKey
	PublicKey   ed25519.PublicKey
	PublishAt   time.Time
	NotBefore   time.Time
	RetiredAt   time.Time
	RetainUntil time.Time
}

func (k StepUpSigningKey) VerificationKey() StepUpVerificationKey {
	publicKey := append(ed25519.PublicKey(nil), k.PublicKey...)
	if len(publicKey) == 0 && len(k.PrivateKey) == ed25519.PrivateKeySize {
		publicKey = append(ed25519.PublicKey(nil), k.PrivateKey.Public().(ed25519.PublicKey)...)
	}
	return StepUpVerificationKey{
		KeyID:       k.KeyID,
		Algorithm:   k.Algorithm,
		Audience:    k.Audience,
		Use:         k.Use,
		PublicKey:   publicKey,
		PublishAt:   k.PublishAt,
		NotBefore:   k.NotBefore,
		RetiredAt:   k.RetiredAt,
		RetainUntil: k.RetainUntil,
	}
}

type StepUpVerificationKey struct {
	KeyID       string
	Algorithm   string
	Audience    string
	Use         string
	PublicKey   ed25519.PublicKey
	PublishAt   time.Time
	NotBefore   time.Time
	RetiredAt   time.Time
	RetainUntil time.Time
}

type StepUpJWKS struct {
	Keys []StepUpJWK `json:"keys"`
}

type StepUpJWK struct {
	KeyType   string `json:"kty"`
	Curve     string `json:"crv"`
	Use       string `json:"use"`
	Algorithm string `json:"alg"`
	KeyID     string `json:"kid"`
	X         string `json:"x"`
}

type StepUpJWKSProvider interface {
	StepUpJWKS(ctx context.Context, now time.Time) (StepUpJWKS, error)
}

type StaticStepUpJWKSProvider struct {
	Keys []StepUpVerificationKey
}

func (p StaticStepUpJWKSProvider) StepUpJWKS(_ context.Context, now time.Time) (StepUpJWKS, error) {
	return BuildStepUpJWKS(p.Keys, now)
}

func BuildStepUpJWKS(keys []StepUpVerificationKey, now time.Time) (StepUpJWKS, error) {
	now = now.UTC()
	published := make([]StepUpJWK, 0, len(keys))
	seen := map[string]struct{}{}
	for _, key := range keys {
		normalized, err := normalizeVerificationKeyProfile(key)
		if err != nil {
			return StepUpJWKS{}, err
		}
		key = normalized
		if _, ok := seen[key.KeyID]; ok {
			return StepUpJWKS{}, ErrStepUpTokenKeyRejected
		}
		seen[key.KeyID] = struct{}{}
		if !key.publishableAt(now) {
			continue
		}
		published = append(published, StepUpJWK{
			KeyType:   "OKP",
			Curve:     "Ed25519",
			Use:       StepUpKeyUseSignature,
			Algorithm: StepUpTokenAlgorithm,
			KeyID:     key.KeyID,
			X:         base64.RawURLEncoding.EncodeToString(key.PublicKey),
		})
	}
	sort.Slice(published, func(i, j int) bool {
		return published[i].KeyID < published[j].KeyID
	})
	return StepUpJWKS{Keys: published}, nil
}

func validateSigningKeyProfile(key StepUpSigningKey, now time.Time) (StepUpSigningKey, error) {
	if key.KeyID == "" || key.Algorithm != StepUpTokenAlgorithm || key.Audience != StepUpTokenAudience || key.Use != StepUpKeyUseSignature {
		return StepUpSigningKey{}, ErrStepUpTokenKeyRejected
	}
	if len(key.PrivateKey) != ed25519.PrivateKeySize {
		return StepUpSigningKey{}, ErrStepUpTokenKeyRejected
	}
	publicKey := key.PrivateKey.Public().(ed25519.PublicKey)
	if len(key.PublicKey) == 0 {
		key.PublicKey = append(ed25519.PublicKey(nil), publicKey...)
	}
	if len(key.PublicKey) != ed25519.PublicKeySize || !equalEd25519PublicKey(key.PublicKey, publicKey) {
		return StepUpSigningKey{}, ErrStepUpTokenKeyRejected
	}
	if key.PublishAt.IsZero() || now.Before(key.PublishAt.UTC()) {
		return StepUpSigningKey{}, ErrStepUpTokenKeyRejected
	}
	if !key.NotBefore.IsZero() && now.Before(key.NotBefore.UTC()) {
		return StepUpSigningKey{}, ErrStepUpTokenKeyRejected
	}
	if !key.RetiredAt.IsZero() && !now.Before(key.RetiredAt.UTC()) {
		return StepUpSigningKey{}, ErrStepUpTokenKeyRejected
	}
	return key, nil
}

func validateVerificationKeyProfile(key StepUpVerificationKey) error {
	_, err := normalizeVerificationKeyProfile(key)
	return err
}

func normalizeVerificationKeyProfile(key StepUpVerificationKey) (StepUpVerificationKey, error) {
	if key.KeyID == "" || key.Algorithm != StepUpTokenAlgorithm || key.Audience != StepUpTokenAudience || key.Use != StepUpKeyUseSignature {
		return StepUpVerificationKey{}, ErrStepUpTokenKeyRejected
	}
	if len(key.PublicKey) != ed25519.PublicKeySize {
		return StepUpVerificationKey{}, ErrStepUpTokenKeyRejected
	}
	if key.PublishAt.IsZero() {
		return StepUpVerificationKey{}, ErrStepUpTokenKeyRejected
	}
	if !key.RetiredAt.IsZero() {
		wantRetainUntil := StepUpRetiredKeyRetainUntil(key.RetiredAt)
		if key.RetainUntil.IsZero() {
			key.RetainUntil = wantRetainUntil
		}
		if !key.RetainUntil.UTC().Equal(wantRetainUntil) {
			return StepUpVerificationKey{}, ErrStepUpTokenKeyRejected
		}
	}
	return key, nil
}

func (k StepUpVerificationKey) publishableAt(now time.Time) bool {
	if !k.PublishAt.IsZero() && now.Before(k.PublishAt.UTC()) {
		return false
	}
	return k.retainedAt(now)
}

func (k StepUpVerificationKey) retainedAt(now time.Time) bool {
	if !k.RetainUntil.IsZero() {
		return !now.After(k.RetainUntil.UTC())
	}
	if !k.RetiredAt.IsZero() {
		return !now.After(StepUpRetiredKeyRetainUntil(k.RetiredAt))
	}
	return true
}

func StepUpRetiredKeyRetainUntil(retiredAt time.Time) time.Time {
	return retiredAt.UTC().Add(time.Duration(StepUpTokenMaxTTLSeconds)*time.Second + StepUpRetiredKeyGrace)
}

func equalEd25519PublicKey(a ed25519.PublicKey, b ed25519.PublicKey) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
