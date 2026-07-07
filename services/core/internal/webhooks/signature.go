package webhooks

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"
)

var ErrSignatureInvalid = errors.New("webhook signature invalid")

type VerificationRequest struct {
	Provider           string
	Headers            http.Header
	Timestamp          time.Time
	Tolerance          time.Duration
	ProviderAccountRef string
	RawBody            []byte
}

type SignatureVerifier interface {
	Verify(context.Context, VerificationRequest) error
}

type SignatureVerifierFunc func(context.Context, VerificationRequest) error

func (f SignatureVerifierFunc) Verify(ctx context.Context, req VerificationRequest) error {
	return f(ctx, req)
}

type SecretResolver interface {
	SecretFor(context.Context, string, string) ([]byte, error)
}

type SecretResolverFunc func(context.Context, string, string) ([]byte, error)

func (f SecretResolverFunc) SecretFor(ctx context.Context, provider string, accountRef string) ([]byte, error) {
	return f(ctx, provider, accountRef)
}

func StaticSecretResolver(secrets map[string][]byte) SecretResolver {
	return SecretResolverFunc(func(ctx context.Context, provider string, accountRef string) ([]byte, error) {
		secret, ok := secrets[accountRef]
		if !ok || len(secret) == 0 {
			return nil, ErrSignatureInvalid
		}
		return append([]byte(nil), secret...), nil
	})
}

type HMACVerifier struct {
	SignatureHeader string
	Secret          SecretResolver
	Now             func() time.Time
}

func (v HMACVerifier) Verify(ctx context.Context, req VerificationRequest) error {
	header := v.SignatureHeader
	if header == "" {
		header = "X-Zapna-Provider-Signature"
	}
	if req.Timestamp.IsZero() || req.Tolerance <= 0 {
		return ErrSignatureInvalid
	}
	now := time.Now
	if v.Now != nil {
		now = v.Now
	}
	if absDuration(now().Sub(req.Timestamp)) > req.Tolerance {
		return ErrSignatureInvalid
	}
	if v.Secret == nil {
		return ErrSignatureInvalid
	}
	secret, err := v.Secret.SecretFor(ctx, req.Provider, req.ProviderAccountRef)
	if err != nil {
		return ErrSignatureInvalid
	}
	got := strings.TrimSpace(req.Headers.Get(header))
	if got == "" {
		return ErrSignatureInvalid
	}
	got = strings.TrimPrefix(got, "sha256=")
	want := HMACSHA256Signature(secret, req.Timestamp, req.RawBody)
	gotBytes, err := hex.DecodeString(got)
	if err != nil {
		return ErrSignatureInvalid
	}
	wantBytes, err := hex.DecodeString(want)
	if err != nil {
		return ErrSignatureInvalid
	}
	if !hmac.Equal(gotBytes, wantBytes) {
		return ErrSignatureInvalid
	}
	return nil
}

func HMACSHA256Signature(secret []byte, timestamp time.Time, raw []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(timestamp.UTC().Format(time.RFC3339Nano)))
	mac.Write([]byte("."))
	mac.Write(raw)
	return hex.EncodeToString(mac.Sum(nil))
}

func absDuration(value time.Duration) time.Duration {
	if value < 0 {
		return -value
	}
	return value
}
