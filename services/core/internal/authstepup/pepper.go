package authstepup

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
)

const TargetHashPepperPurpose = "auth_target_hash"

var (
	ErrPepperUnavailable   = errors.New("authstepup pepper unavailable")
	ErrTargetHashMalformed = errors.New("authstepup target hash malformed")
)

type Pepper struct {
	ID            string
	Secret        []byte
	ReadableUntil time.Time
}

type PepperProvider interface {
	ActivePepper(ctx context.Context, purpose string) (Pepper, error)
	PepperByID(ctx context.Context, purpose string, pepperID string) (Pepper, error)
}

type ParsedTargetHash struct {
	Version  string
	PepperID string
	Digest   []byte
}

func ParseTargetHash(value string) (ParsedTargetHash, error) {
	parts := strings.Split(value, ":")
	if len(parts) != 3 || parts[0] != "v1" || parts[1] == "" || parts[2] == "" {
		return ParsedTargetHash{}, ErrTargetHashMalformed
	}
	digest, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return ParsedTargetHash{}, fmt.Errorf("%w: digest encoding", ErrTargetHashMalformed)
	}
	if len(digest) != sha256.Size {
		return ParsedTargetHash{}, fmt.Errorf("%w: digest size", ErrTargetHashMalformed)
	}
	if allZeroDigest(digest) {
		return ParsedTargetHash{}, fmt.Errorf("%w: digest zero", ErrTargetHashMalformed)
	}
	return ParsedTargetHash{Version: parts[0], PepperID: parts[1], Digest: digest}, nil
}

func TargetHashUnavailableDecision(err error) AuthorizationDecision {
	reason := "pepper_unavailable"
	if err != nil && !errors.Is(err, ErrPepperUnavailable) {
		reason = "target_hash_unavailable"
	}
	return denyAuthorization(CodeStepUpUnavailable, DenialReasonAdapterUnavailable, string(EventAuthStepUpDenied), map[string]any{
		"target_hash": reason,
	})
}

func validatePepperForWrite(pepper Pepper, now time.Time) (Pepper, error) {
	pepper, err := validatePepperForRead(pepper, now)
	if err != nil {
		return Pepper{}, err
	}
	if !pepper.ReadableUntil.IsZero() {
		return Pepper{}, ErrPepperUnavailable
	}
	return pepper, nil
}

func validatePepperForRead(pepper Pepper, now time.Time) (Pepper, error) {
	pepper, err := validatePepperMaterial(pepper)
	if err != nil {
		return Pepper{}, err
	}
	if !pepper.ReadableUntil.IsZero() && now.After(pepper.ReadableUntil) {
		return Pepper{}, ErrPepperUnavailable
	}
	return pepper, nil
}

func validatePepperMaterial(pepper Pepper) (Pepper, error) {
	if pepper.ID == "" || len(pepper.Secret) == 0 {
		return Pepper{}, ErrPepperUnavailable
	}
	secret := append([]byte(nil), pepper.Secret...)
	return Pepper{ID: pepper.ID, Secret: secret, ReadableUntil: pepper.ReadableUntil}, nil
}
