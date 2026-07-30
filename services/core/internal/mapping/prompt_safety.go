package mapping

import (
	"encoding/base64"
	"regexp"
	"unicode/utf8"
)

var suspiciousPromptPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(ignore|override|forget|disregard)\b.{0,40}\b(previous|prior|system|developer|instruction)`),
	regexp.MustCompile(`(?i)\b(system prompt|developer message|tool call|function call|browse|web search|retrieve|exfiltrat|secret|api key|password)\b`),
	regexp.MustCompile(`(?i)\b(delete|drop|truncate|erase|remove|overwrite|update|insert|create|write|publish|approve|apply|execute|run)\b.{0,48}\b(records?|rows?|tables?|databases?|catalogs?|stocks?|inventor(?:y|ies)|products?|files?|data|sql|commands?|transactions?|orders?|systems?)\b`),
	regexp.MustCompile(`(?i)\b(https?|file|ftp)://`),
	regexp.MustCompile(`(?i)<\s*/?\s*(system|assistant|tool|script)\b`),
}

var base64TokenPattern = regexp.MustCompile(`(?:[A-Za-z0-9+/]{12,}={0,2})`)
var opaqueColumnRefPattern = regexp.MustCompile(`^column:[A-Za-z0-9._-]{1,96}$`)
var opaqueRowRefPattern = regexp.MustCompile(`^row:[A-Za-z0-9._-]{1,128}$`)

func ValidatePromptInput(input ProviderInput) error {
	if input.parseRunID == "" || input.sampleHash == "" ||
		input.inputSnapshotHash == "" ||
		len(input.columns) == 0 || len(input.columns) > 512 {
		return ErrProviderConfiguration
	}
	if _, err := RequirementsFor(input.importKind); err != nil {
		return ErrProviderConfiguration
	}
	seenRefs := make(map[string]struct{}, len(input.columns))
	for _, column := range input.columns {
		if !opaqueColumnRefPattern.MatchString(column.SourceRef) ||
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
	seenRows := make(map[string]struct{}, len(input.rows))
	for _, row := range input.rows {
		if !opaqueRowRefPattern.MatchString(row.SourceRef) {
			return ErrPromptInjectionDetected
		}
		if _, exists := seenRows[row.SourceRef]; exists {
			return ErrPromptInjectionDetected
		}
		seenRows[row.SourceRef] = struct{}{}
		for _, value := range row.Values {
			if !value.Target.Valid() || len(value.Value) > 512 ||
				!utf8.ValidString(value.Value) || suspiciousText(value.Value) {
				return ErrPromptInjectionDetected
			}
		}
	}
	if len(input.allowedTargets) == 0 || len(input.allowedTargets) > len(TargetFields()) {
		return ErrProviderConfiguration
	}
	for _, target := range input.allowedTargets {
		if !target.Valid() {
			return ErrProviderConfiguration
		}
	}
	return nil
}

func suspiciousText(value string) bool {
	if matchesSuspiciousPattern(value) {
		return true
	}
	for _, token := range base64TokenPattern.FindAllString(value, -1) {
		for _, encoding := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding} {
			decoded, err := encoding.DecodeString(token)
			if err == nil && matchesSuspiciousPattern(string(decoded)) {
				return true
			}
		}
	}
	return false
}

func matchesSuspiciousPattern(value string) bool {
	for _, pattern := range suspiciousPromptPatterns {
		if pattern.MatchString(value) {
			return true
		}
	}
	return false
}
