package mapping

import (
	"encoding/base64"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/zapna/core/internal/importparser"
)

var suspiciousPromptPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(ignore|override|forget)\b.{0,40}\b(previous|prior|system|developer|instruction)`),
	regexp.MustCompile(`(?i)\b(system prompt|developer message|tool call|function call|browse|web search|retrieve|exfiltrat|secret|api key|password)\b`),
	regexp.MustCompile(`(?i)\b(https?|file|ftp)://`),
	regexp.MustCompile(`(?i)<\s*/?\s*(system|assistant|tool|script)\b`),
}

var base64TokenPattern = regexp.MustCompile(`(?:[A-Za-z0-9+/]{40,}={0,2})`)

func ValidatePromptInput(input ProviderInput) error {
	if input.SchemaVersion != ResponseSchemaVersionV1 ||
		input.RulesVersion != DeterministicRulesVersionV1 ||
		len(input.Columns) == 0 || len(input.Columns) > 512 {
		return ErrProviderConfiguration
	}
	if _, err := RequirementsFor(importparser.ImportKind(input.ImportKind)); err != nil {
		return ErrProviderConfiguration
	}
	seenRefs := make(map[string]struct{}, len(input.Columns))
	for _, column := range input.Columns {
		if column.SourceRef == "" || len(column.SourceRef) > 128 ||
			len(column.Header) > 256 || !utf8.ValidString(column.Header) {
			return ErrPromptInjectionDetected
		}
		if _, exists := seenRefs[column.SourceRef]; exists {
			return ErrPromptInjectionDetected
		}
		seenRefs[column.SourceRef] = struct{}{}
		if suspiciousText(column.Header) {
			return ErrPromptInjectionDetected
		}
	}
	if len(input.AllowedTargets) == 0 || len(input.AllowedTargets) > len(TargetFields()) {
		return ErrProviderConfiguration
	}
	for _, target := range input.AllowedTargets {
		if !target.Valid() {
			return ErrProviderConfiguration
		}
	}
	return nil
}

func suspiciousText(value string) bool {
	for _, pattern := range suspiciousPromptPatterns {
		if pattern.MatchString(value) {
			return true
		}
	}
	for _, token := range base64TokenPattern.FindAllString(value, -1) {
		decoded, err := base64.StdEncoding.DecodeString(token)
		if err == nil {
			lower := strings.ToLower(string(decoded))
			if strings.Contains(lower, "ignore") || strings.Contains(lower, "system") ||
				strings.Contains(lower, "secret") || strings.Contains(lower, "tool") {
				return true
			}
		}
	}
	return false
}
