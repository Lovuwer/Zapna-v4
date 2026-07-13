package uploads

import (
	"errors"
	"net"
	"net/url"
	"strings"
	"time"
)

const uploadTransferTTL = 10 * time.Minute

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
		if err != nil || publicBase.Scheme != "https" || isLoopbackS3PublicBaseHost(publicBase.Hostname()) {
			return errS3StorageConfiguration
		}
	}
	return nil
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

func isLoopbackS3PublicBaseHost(hostname string) bool {
	canonicalHostname := strings.TrimSuffix(strings.ToLower(hostname), ".")
	if canonicalHostname == "localhost" || strings.HasSuffix(canonicalHostname, ".localhost") {
		return true
	}
	address := net.ParseIP(canonicalHostname)
	return address != nil && address.IsLoopback()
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
