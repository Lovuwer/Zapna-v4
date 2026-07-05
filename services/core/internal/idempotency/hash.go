package idempotency

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"sort"
	"strings"

	"github.com/zapna/core/internal/idempotencykey"
)

var (
	ErrKeyMissing = idempotencykey.ErrKeyMissing
	ErrKeyInvalid = idempotencykey.ErrKeyInvalid
)

type HashInput struct {
	Method             string
	Path               string
	RawQuery           string
	Body               []byte
	ActorID            string
	ActorType          string
	TenantID           string
	OperationID        string
	Scope              string
	ReplayEvidenceHash string
	RequestID          string
	CorrelationID      string
	ClientOperationID  string
}

func ValidateKey(key string) error {
	return idempotencykey.Validate(key)
}

func CanonicalRequestHash(input HashInput) (string, error) {
	body, err := canonicalBody(input.Body)
	if err != nil {
		return "", err
	}
	parts := []string{
		strings.ToUpper(input.Method),
		input.Path,
		normalizeQuery(input.RawQuery),
		string(body),
		input.ActorType,
		input.ActorID,
		input.TenantID,
		input.OperationID,
		input.Scope,
	}
	if input.ReplayEvidenceHash != "" {
		parts = append(parts, "replay_evidence_hash:"+input.ReplayEvidenceHash)
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\n")))
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

func canonicalBody(body []byte) ([]byte, error) {
	body = bytes.TrimSpace(body)
	if len(body) == 0 {
		return []byte("{}"), nil
	}
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		return body, nil
	}
	return json.Marshal(value)
}

func normalizeQuery(raw string) string {
	values, err := url.ParseQuery(raw)
	if err != nil {
		return raw
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
		sort.Strings(values[key])
	}
	sort.Strings(keys)
	encoded := url.Values{}
	for _, key := range keys {
		encoded[key] = values[key]
	}
	return encoded.Encode()
}
