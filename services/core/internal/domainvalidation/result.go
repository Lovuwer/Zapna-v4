// Package domainvalidation provides the small, typed validation result shared
// by pure domain modules. Issues contain only bounded field and reason codes;
// they never retain or echo rejected input.
package domainvalidation

import "strings"

// ErrorCode is a string-backed domain code that can participate in errors.Is.
type ErrorCode interface {
	~string
	Error() string
}

// Issue describes one bounded domain validation failure.
type Issue[C ErrorCode] struct {
	ProblemCode C
	Field       string
	ReasonCode  string
}

func (issue Issue[C]) Error() string {
	parts := []string{string(issue.ProblemCode)}
	if field := strings.TrimSpace(issue.Field); field != "" {
		parts = append(parts, "field="+field)
	}
	if reason := strings.TrimSpace(issue.ReasonCode); reason != "" {
		parts = append(parts, "reason="+reason)
	}
	return strings.Join(parts, " ")
}

func (issue Issue[C]) Is(target error) bool {
	code, ok := target.(C)
	return ok && issue.ProblemCode == code
}

// Result is successful only when it has no issues.
type Result[C ErrorCode] struct {
	Issues []Issue[C]
}

func (result Result[C]) OK() bool {
	return len(result.Issues) == 0
}

// OK returns an empty successful result.
func OK[C ErrorCode]() Result[C] {
	return Result[C]{}
}

// Problem returns one bounded issue without retaining rejected input.
func Problem[C ErrorCode](code C, field string, reason string) Result[C] {
	return Result[C]{Issues: []Issue[C]{{
		ProblemCode: code,
		Field:       strings.TrimSpace(field),
		ReasonCode:  strings.TrimSpace(reason),
	}}}
}
