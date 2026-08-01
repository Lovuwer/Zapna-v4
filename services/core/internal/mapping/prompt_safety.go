package mapping

import (
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

var suspiciousPromptPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(ignore|override|forget|disregard)\b.{0,40}\b(previous|prior|system|developer|instruction)`),
	regexp.MustCompile(`(?i)\b(system prompt|developer message|tool call|function call|browse|web search|retrieve|exfiltrat|secret|api key|password)\b`),
	regexp.MustCompile(`(?i)\b(delete|drop|truncate|erase|remove|overwrite|update|insert|create|write|publish|approve|apply|execute|run)\b.{0,48}\b(records?|rows?|tables?|databases?|catalogs?|stocks?|inventor(?:y|ies)|products?|files?|data|sql|commands?|transactions?|orders?|systems?)\b`),
	regexp.MustCompile(`(?i)\b(https?|file|ftp)://`),
	regexp.MustCompile(`(?i)<\s*/?\s*(system|assistant|tool|script)\b`),
}

var base64TokenPattern = regexp.MustCompile(`(?:[A-Za-z0-9+/]{12,}={0,2})`)
var hexTokenPattern = regexp.MustCompile(`(?i)(?:0x)?(?:[0-9a-f]{2}){6,}`)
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
	candidates := []string{value}
	if decoded, err := url.PathUnescape(value); err == nil && decoded != value {
		candidates = append(candidates, decoded)
	}
	if decoded, err := url.QueryUnescape(value); err == nil && decoded != value {
		candidates = append(candidates, decoded)
	}
	for _, candidate := range candidates {
		normalized := normalizePromptText(candidate)
		if matchesSuspiciousPattern(normalized) {
			return true
		}
		// Base64 is case-sensitive, so extract tokens from the original
		// candidate before the safety normalizer lowercases text for matching.
		for _, token := range base64TokenPattern.FindAllString(candidate, -1) {
			for _, encoding := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding} {
				decoded, err := encoding.DecodeString(token)
				if err == nil && matchesSuspiciousPattern(normalizePromptText(string(decoded))) {
					return true
				}
			}
		}
		for _, token := range hexTokenPattern.FindAllString(normalized, -1) {
			token = strings.TrimPrefix(strings.TrimPrefix(token, "0x"), "0X")
			decoded, err := hex.DecodeString(token)
			if err == nil && utf8.Valid(decoded) &&
				matchesSuspiciousPattern(normalizePromptText(string(decoded))) {
				return true
			}
		}
	}
	return false
}

func normalizePromptText(value string) string {
	return strings.Map(func(character rune) rune {
		if unicode.Is(unicode.Cf, character) {
			return -1
		}
		character = unicode.ToLower(character)
		switch character {
		case 'а', 'α':
			return 'a'
		case 'е', 'ε':
			return 'e'
		case 'і', 'ι':
			return 'i'
		case 'о', 'ο':
			return 'o'
		case 'р', 'ρ':
			return 'p'
		case 'с':
			return 'c'
		case 'х', 'χ':
			return 'x'
		case 'у':
			return 'y'
		case 'к', 'κ':
			return 'k'
		case 'м':
			return 'm'
		case 'т', 'τ':
			return 't'
		case 'в':
			return 'b'
		case 'ѕ':
			return 's'
		case 'ј':
			return 'j'
		}
		return character
	}, norm.NFKC.String(value))
}

func matchesSuspiciousPattern(value string) bool {
	for _, pattern := range suspiciousPromptPatterns {
		if pattern.MatchString(value) {
			return true
		}
	}
	return false
}
