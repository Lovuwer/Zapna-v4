package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"regexp"
	"strings"
)

const RequestIDHeader = "X-Request-ID"
const TraceparentHeader = "traceparent"
const InternalCapabilityHeader = "X-Zapna-Capability"

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[1-7][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
var traceparentPattern = regexp.MustCompile(`^00-[0-9a-f]{32}-[0-9a-f]{16}-[0-9a-f]{2}$`)

func ResolveRequestID(supplied string) (string, bool) {
	supplied = strings.ToLower(strings.TrimSpace(supplied))
	if IsUUID(supplied) {
		return supplied, true
	}
	return newUUID(), false
}

func IsUUID(value string) bool {
	return uuidPattern.MatchString(strings.ToLower(value))
}

func ResolveTraceparent(supplied string) (string, bool) {
	supplied = strings.ToLower(strings.TrimSpace(supplied))
	if IsTraceparent(supplied) {
		return supplied, false
	}
	return newTraceparent(), true
}

func IsTraceparent(value string) bool {
	return traceparentPattern.MatchString(strings.ToLower(value))
}

func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return hex.EncodeToString(b[0:4]) + "-" +
		hex.EncodeToString(b[4:6]) + "-" +
		hex.EncodeToString(b[6:8]) + "-" +
		hex.EncodeToString(b[8:10]) + "-" +
		hex.EncodeToString(b[10:16])
}

func newTraceparent() string {
	var trace [16]byte
	var span [8]byte
	_, _ = rand.Read(trace[:])
	_, _ = rand.Read(span[:])
	return "00-" + hex.EncodeToString(trace[:]) + "-" + hex.EncodeToString(span[:]) + "-01"
}

type rawBodyContextKey struct{}

func RawBodyCaptureHTTPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
		ctx := context.WithValue(r.Context(), rawBodyContextKey{}, body)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func RawBodyFromContext(ctx context.Context) ([]byte, bool) {
	body, ok := ctx.Value(rawBodyContextKey{}).([]byte)
	return body, ok
}
