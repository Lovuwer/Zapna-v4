package idempotencykey

import (
	"errors"
	"regexp"
)

var (
	ErrKeyMissing = errors.New("idempotency.key_missing")
	ErrKeyInvalid = errors.New("idempotency.key_invalid")
)

var unsafeKeyPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bbearer\b`),
	regexp.MustCompile(`(?i)\botp\b`),
	regexp.MustCompile(`(?i)\b\d{10}\b`),
	regexp.MustCompile(`@`),
}

func Validate(key string) error {
	if key == "" {
		return ErrKeyMissing
	}
	if len(key) < 8 || len(key) > 128 {
		return ErrKeyInvalid
	}
	for _, r := range key {
		if r < 0x21 || r > 0x7e {
			return ErrKeyInvalid
		}
	}
	for _, pattern := range unsafeKeyPatterns {
		if pattern.MatchString(key) {
			return ErrKeyInvalid
		}
	}
	return nil
}
