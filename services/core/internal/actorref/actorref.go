// Package actorref owns validation for canonical non-human actor references.
// Keeping this policy independent of HTTP and domain packages prevents service
// identity formats from drifting between runtime configuration and handlers.
package actorref

import (
	"regexp"
	"strings"

	"github.com/google/uuid"
)

var (
	safeReferencePattern = regexp.MustCompile(`^[a-z_]+:[A-Za-z0-9][A-Za-z0-9_-]{0,127}$`)
	safeHashPattern      = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
)

// Valid reports whether value is a canonical UUID, bounded namespaced actor
// reference, or one-way SHA-256 reference. Whitespace and address-like
// delimiters are never normalized into identity.
func Valid(value string) bool {
	if value == "" || value != strings.TrimSpace(value) || strings.ContainsAny(value, "@/\\ \t\r\n") {
		return false
	}
	if _, err := uuid.Parse(value); err == nil {
		return true
	}
	return safeReferencePattern.MatchString(value) || safeHashPattern.MatchString(value)
}
