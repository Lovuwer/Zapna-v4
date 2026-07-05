package pagination

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"
)

var (
	ErrCursorInvalid  = errors.New("request.validation_failed")
	ErrSortNotAllowed = errors.New("request.validation_failed")
)

type CursorPayload struct {
	Version      int      `json:"v"`
	OperationID  string   `json:"operation_id"`
	TenantHash   string   `json:"tenant_id_hash"`
	FilterHash   string   `json:"filter_hash"`
	SortTuple    []string `json:"sort_tuple"`
	LastRowTuple []string `json:"last_row_tuple"`
	IssuedAtUnix int64    `json:"issued_at"`
}

type SortField struct {
	Name         string
	Indexed      bool
	ImmutableTie bool
}

func EncodeCursor(payload CursorPayload, secret []byte) (string, error) {
	payload.Version = 1
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	encoded := base64.RawURLEncoding.EncodeToString(body)
	signature := sign(encoded, secret)
	return encoded + "." + signature, nil
}

func DecodeCursor(token string, secret []byte, operationID string, tenantHash string, filterHash string, maxAge time.Duration, now time.Time) (CursorPayload, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 || !hmac.Equal([]byte(parts[1]), []byte(sign(parts[0], secret))) {
		return CursorPayload{}, ErrCursorInvalid
	}
	body, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return CursorPayload{}, ErrCursorInvalid
	}
	var payload CursorPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return CursorPayload{}, ErrCursorInvalid
	}
	if payload.Version != 1 || payload.OperationID != operationID || payload.TenantHash != tenantHash || payload.FilterHash != filterHash {
		return CursorPayload{}, ErrCursorInvalid
	}
	if maxAge > 0 && now.Sub(time.Unix(payload.IssuedAtUnix, 0)) > maxAge {
		return CursorPayload{}, ErrCursorInvalid
	}
	return payload, nil
}

func NormalizeLimit(value int, defaultLimit int, maxLimit int) int {
	if defaultLimit <= 0 {
		defaultLimit = 25
	}
	if maxLimit <= 0 || maxLimit > 100 {
		maxLimit = 100
	}
	if value <= 0 {
		return defaultLimit
	}
	if value > maxLimit {
		return maxLimit
	}
	return value
}

func ValidateSort(requested []string, allowed []SortField) ([]string, error) {
	allowedMap := map[string]SortField{}
	for _, field := range allowed {
		allowedMap[field.Name] = field
	}
	if len(requested) == 0 {
		requested = []string{"created_at"}
	}
	for _, field := range requested {
		name := strings.TrimPrefix(field, "-")
		allowed, ok := allowedMap[name]
		if !ok || !allowed.Indexed {
			return nil, ErrSortNotAllowed
		}
	}
	hasID := false
	for _, field := range requested {
		hasID = hasID || strings.TrimPrefix(field, "-") == "id"
	}
	if !hasID {
		idField, ok := allowedMap["id"]
		if !ok || !idField.ImmutableTie {
			return nil, ErrSortNotAllowed
		}
		requested = append(requested, "id")
	}
	return requested, nil
}

func FilterHash(filters map[string]string) string {
	keys := make([]string, 0, len(filters))
	for key := range filters {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, key+"="+filters[key])
	}
	sum := sha256.Sum256([]byte(strings.Join(pairs, "\n")))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func sign(value string, secret []byte) string {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(value))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
