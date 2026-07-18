package uploads

import (
	"errors"
	"net"
	"net/url"
	"strings"
	"time"
)

const (
	uploadTransferTTL            = 10 * time.Minute
	maxSafePublicReferenceBytes = 2048
)

var errS3StorageConfiguration = errors.New("S3 upload storage configuration is invalid")

type S3AddressingStyle string

const (
	S3AddressingPath          S3AddressingStyle = "path"
	S3AddressingVirtualHosted S3AddressingStyle = "virtual_hosted"
)

type S3StorageConfig struct {
	Region                    string
	Bucket                    string
	KMSKeyID                  string
	RawPrefix                 string
	VariantPrefix             string
	TransferTTL               time.Duration
	Environment               string
	Endpoint                  string
	AddressingStyle           S3AddressingStyle
	AllowInsecureTestEndpoint bool
	TLSCAFile                 string
	PublicBaseURL             string
}

func validateS3StorageConfig(config S3StorageConfig) error {
	for _, value := range []string{
		config.Region,
		config.Bucket,
		config.KMSKeyID,
		config.RawPrefix,
		config.VariantPrefix,
		config.Environment,
	} {
		if !exactNonEmpty(value) {
			return errS3StorageConfiguration
		}
	}
	if !validS3Environment(config.Environment) ||
		!validS3AddressingStyle(config.AddressingStyle) ||
		!canonicalObjectPrefix(config.RawPrefix) ||
		!canonicalObjectPrefix(config.VariantPrefix) ||
		config.RawPrefix == config.VariantPrefix ||
		config.TransferTTL != uploadTransferTTL ||
		(config.TLSCAFile != "" && !exactNonEmpty(config.TLSCAFile)) {
		return errS3StorageConfiguration
	}

	localTestEnvironment := isLocalS3TestEnvironment(config.Environment)
	if config.AllowInsecureTestEndpoint && !localTestEnvironment {
		return errS3StorageConfiguration
	}
	if requiresExplicitS3Endpoint(config.Environment) && config.Endpoint == "" {
		return errS3StorageConfiguration
	}
	if config.Endpoint != "" {
		endpoint, err := parseS3ConfigurationURL(config.Endpoint)
		if err != nil {
			return errS3StorageConfiguration
		}
		switch endpoint.Scheme {
		case "https":
		case "http":
			if !localTestEnvironment || !config.AllowInsecureTestEndpoint || config.TLSCAFile != "" {
				return errS3StorageConfiguration
			}
		default:
			return errS3StorageConfiguration
		}
	}

	if config.PublicBaseURL != "" {
		publicBase, err := parseS3ConfigurationURL(config.PublicBaseURL)
		finalReference := config.PublicBaseURL + "/variants/staging/" + strings.Repeat("0", 64)
		if err != nil || publicBase.Scheme != "https" || isUnsafeS3PublicBaseHost(publicBase.Hostname()) ||
			publicBase.RawPath != "" || strings.Contains(publicBase.EscapedPath(), "%") ||
			!validSafePublicBasePath(publicBase.Path) || len(finalReference) > maxSafePublicReferenceBytes {
			return errS3StorageConfiguration
		}
	}
	return nil
}

func validSafePublicBasePath(path string) bool {
	if path == "" {
		return true
	}
	if !strings.HasPrefix(path, "/") || strings.HasSuffix(path, "/") {
		return false
	}
	for _, segment := range strings.Split(strings.TrimPrefix(path, "/"), "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

func validProcessedVariantPublicReference(reference string, opaqueReference string) bool {
	if !boundedExact(reference, maxSafePublicReferenceBytes) || !validLowercaseSHA256(opaqueReference) {
		return false
	}
	suffix := "/variants/staging/" + opaqueReference
	if strings.HasPrefix(reference, "/") {
		return reference == suffix
	}
	publicReference, err := parseS3ConfigurationURL(reference)
	if err != nil || publicReference.Scheme != "https" || isUnsafeS3PublicBaseHost(publicReference.Hostname()) ||
		publicReference.RawPath != "" || strings.Contains(publicReference.EscapedPath(), "%") ||
		!strings.HasSuffix(publicReference.Path, suffix) {
		return false
	}
	return validSafePublicBasePath(strings.TrimSuffix(publicReference.Path, suffix))
}

func validS3Environment(environment string) bool {
	switch environment {
	case "local", "ci", "test", "staging", "production":
		return true
	default:
		return false
	}
}

func isLocalS3TestEnvironment(environment string) bool {
	switch environment {
	case "local", "ci", "test":
		return true
	default:
		return false
	}
}

func requiresExplicitS3Endpoint(environment string) bool {
	return environment == "staging" || environment == "production"
}

func validS3AddressingStyle(style S3AddressingStyle) bool {
	return style == S3AddressingPath || style == S3AddressingVirtualHosted
}

func parseS3ConfigurationURL(raw string) (*url.URL, error) {
	if !exactNonEmpty(raw) {
		return nil, errS3StorageConfiguration
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil || parsed.ForceQuery || parsed.RawQuery != "" ||
		parsed.Fragment != "" || strings.Contains(raw, "#") {
		return nil, errS3StorageConfiguration
	}
	return parsed, nil
}

// isUnsafeS3PublicBaseHost accepts only ASCII host input, including punycode
// A-labels. Deployment configuration must not rely on implicit IDNA or browser
// normalization before loopback and numeric-host checks.
func isUnsafeS3PublicBaseHost(hostname string) bool {
	if !containsOnlyASCIIBytes(hostname) {
		return true
	}
	canonicalHostname := strings.TrimSuffix(strings.ToLower(hostname), ".")
	if canonicalHostname == "localhost" || strings.HasSuffix(canonicalHostname, ".localhost") {
		return true
	}
	address := net.ParseIP(canonicalHostname)
	if address != nil {
		return address.IsLoopback()
	}
	return looksLikeAmbiguousNumericIPv4Host(canonicalHostname)
}

func containsOnlyASCIIBytes(value string) bool {
	for index := 0; index < len(value); index++ {
		if value[index] > 0x7f {
			return false
		}
	}
	return true
}

// looksLikeAmbiguousNumericIPv4Host rejects the one-to-four-part legacy
// numeric grammar browsers may canonicalize as IPv4. A host containing any
// ordinary DNS label remains outside this deliberately narrow boundary.
func looksLikeAmbiguousNumericIPv4Host(hostname string) bool {
	parts := strings.Split(hostname, ".")
	if len(parts) < 1 || len(parts) > 4 {
		return false
	}
	for _, part := range parts {
		if !isLegacyNumericIPv4Part(part) {
			return false
		}
	}
	return true
}

func isLegacyNumericIPv4Part(part string) bool {
	if len(part) >= 2 && part[0] == '0' && (part[1] == 'x' || part[1] == 'X') {
		return len(part) > 2 && containsOnlyASCIIHexDigits(part[2:])
	}
	return part != "" && containsOnlyASCIIDecimalDigits(part)
}

func containsOnlyASCIIDecimalDigits(value string) bool {
	for index := 0; index < len(value); index++ {
		if value[index] < '0' || value[index] > '9' {
			return false
		}
	}
	return true
}

func containsOnlyASCIIHexDigits(value string) bool {
	for index := 0; index < len(value); index++ {
		character := value[index]
		if (character < '0' || character > '9') &&
			(character < 'a' || character > 'f') &&
			(character < 'A' || character > 'F') {
			return false
		}
	}
	return true
}

// ValidateS3StorageConfig validates only static provider configuration and
// performs no credential lookup or network I/O. Runtime startup uses it before
// constructing the S3 protocol client so malformed configuration cannot
// silently disable the upload subsystem.
func ValidateS3StorageConfig(config S3StorageConfig) error {
	return validateS3StorageConfig(config)
}

func canonicalObjectPrefix(prefix string) bool {
	return prefix != "" &&
		prefix == strings.Trim(prefix, "/") &&
		!strings.Contains(prefix, "//") &&
		!strings.Contains(prefix, "..") &&
		!strings.ContainsAny(prefix, "\\?#")
}
