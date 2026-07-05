package authstepup

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	NoncePepperPurpose = "auth_nonce_pepper"
	NonceHashVersion   = "auth-step-up-nonce-v1"
	StepUpNonceBytes   = 16
)

var ErrNonceHashMalformed = errors.New("authstepup nonce hash malformed")

type ComputedNonceHash struct {
	Value    string
	PepperID string
}

type ParsedNonceHash struct {
	Version  string
	PepperID string
	Digest   []byte
}

func GenerateStepUpNonce(reader io.Reader) (string, error) {
	if reader == nil {
		reader = rand.Reader
	}
	nonce := make([]byte, StepUpNonceBytes)
	if _, err := io.ReadFull(reader, nonce); err != nil {
		return "", fmt.Errorf("generate step-up nonce: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(nonce), nil
}

func ParseNonceHash(value string) (ParsedNonceHash, error) {
	parts := strings.Split(value, ":")
	if len(parts) != 3 || parts[0] != "v1" || parts[1] == "" || parts[2] == "" {
		return ParsedNonceHash{}, ErrNonceHashMalformed
	}
	digest, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return ParsedNonceHash{}, fmt.Errorf("%w: digest encoding", ErrNonceHashMalformed)
	}
	if len(digest) != sha256.Size {
		return ParsedNonceHash{}, fmt.Errorf("%w: digest size", ErrNonceHashMalformed)
	}
	return ParsedNonceHash{Version: parts[0], PepperID: parts[1], Digest: digest}, nil
}

func ComputeNonceHash(ctx context.Context, provider PepperProvider, challengeID string, nonce string) (ComputedNonceHash, error) {
	if err := validateNonceInput(challengeID, nonce); err != nil {
		return ComputedNonceHash{}, err
	}
	pepper, err := provider.ActivePepper(ctx, NoncePepperPurpose)
	if err != nil {
		return ComputedNonceHash{}, err
	}
	return computeNonceHashWithPepper(challengeID, nonce, pepper)
}

func ComputeNonceHashWithPepper(ctx context.Context, provider PepperProvider, challengeID string, nonce string, pepperID string) (ComputedNonceHash, error) {
	if err := validateNonceInput(challengeID, nonce); err != nil {
		return ComputedNonceHash{}, err
	}
	pepper, err := provider.PepperByID(ctx, NoncePepperPurpose, pepperID)
	if err != nil {
		return ComputedNonceHash{}, err
	}
	return computeNonceHashWithPepper(challengeID, nonce, pepper)
}

func VerifyNonceHash(ctx context.Context, provider PepperProvider, challengeID string, nonce string, expected string) (bool, error) {
	parsed, err := ParseNonceHash(expected)
	if err != nil {
		return false, err
	}
	computed, err := ComputeNonceHashWithPepper(ctx, provider, challengeID, nonce, parsed.PepperID)
	if err != nil {
		return false, err
	}
	return hmac.Equal([]byte(computed.Value), []byte(expected)), nil
}

func computeNonceHashWithPepper(challengeID string, nonce string, pepper Pepper) (ComputedNonceHash, error) {
	pepper, err := validatePepperMaterial(pepper)
	if err != nil {
		return ComputedNonceHash{}, err
	}
	mac := hmac.New(sha256.New, pepper.Secret)
	if _, err := mac.Write([]byte(NonceHashVersion + ":" + challengeID + ":" + nonce)); err != nil {
		return ComputedNonceHash{}, err
	}
	digest := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return ComputedNonceHash{
		Value:    fmt.Sprintf("v1:%s:%s", pepper.ID, digest),
		PepperID: pepper.ID,
	}, nil
}

func validateNonceInput(challengeID string, nonce string) error {
	if strings.TrimSpace(challengeID) == "" {
		return fmt.Errorf("%w: challenge_id required", ErrNonceHashMalformed)
	}
	decoded, err := base64.RawURLEncoding.DecodeString(nonce)
	if err != nil {
		return fmt.Errorf("%w: nonce encoding", ErrNonceHashMalformed)
	}
	if len(decoded) != StepUpNonceBytes {
		return fmt.Errorf("%w: nonce size", ErrNonceHashMalformed)
	}
	return nil
}
