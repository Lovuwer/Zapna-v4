package webhooks

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"

	"github.com/zapna/core/internal/api"
)

const DefaultMaxRawBodyBytes int64 = 1024 * 1024

var ErrRawBodyTooLarge = errors.New("webhook raw body too large")

type CapturedBody struct {
	RequestID   string
	Raw         []byte
	RawBodyHash string
}

func CaptureRawBody(r *http.Request, maxBytes int64) (CapturedBody, error) {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxRawBodyBytes
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxBytes+1))
	if err != nil {
		return CapturedBody{}, err
	}
	if int64(len(raw)) > maxBytes {
		return CapturedBody{}, ErrRawBodyTooLarge
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	return CapturedBody{
		RequestID:   requestID,
		Raw:         append([]byte(nil), raw...),
		RawBodyHash: SHA256Hex(raw),
	}, nil
}

func SHA256Hex(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
