package uploads

import (
	"strings"
	"testing"
	"time"
)

func TestS3StorageConfigAcceptsExplicitEnvironmentEndpointAndAddressingPolicy(t *testing.T) {
	if S3AddressingPath != "path" || S3AddressingVirtualHosted != "virtual_hosted" {
		t.Fatalf("addressing vocabulary = %q/%q", S3AddressingPath, S3AddressingVirtualHosted)
	}

	for _, test := range []struct {
		name        string
		environment string
		endpoint    string
		addressing  S3AddressingStyle
		insecure    bool
		caFile      string
	}{
		{name: "local SDK endpoint path style", environment: "local", addressing: S3AddressingPath},
		{name: "local HTTPS virtual hosted", environment: "local", endpoint: "https://objects.local.example", addressing: S3AddressingVirtualHosted},
		{name: "local MinIO HTTP exception", environment: "local", endpoint: "http://minio:9000", addressing: S3AddressingPath, insecure: true},
		{name: "CI HTTP exception", environment: "ci", endpoint: "http://object-storage:8333", addressing: S3AddressingPath, insecure: true},
		{name: "test HTTP exception", environment: "test", endpoint: "http://127.0.0.1:9000", addressing: S3AddressingPath, insecure: true},
		{name: "staging path style", environment: "staging", endpoint: "https://objects.staging.internal.example", addressing: S3AddressingPath},
		{name: "staging virtual hosted", environment: "staging", endpoint: "https://objects.staging.internal.example", addressing: S3AddressingVirtualHosted},
		{name: "production path style", environment: "production", endpoint: "https://objects.internal.example", addressing: S3AddressingPath},
		{name: "production virtual hosted", environment: "production", endpoint: "https://objects.internal.example", addressing: S3AddressingVirtualHosted},
		{name: "production mounted CA", environment: "production", endpoint: "https://objects.internal.example", addressing: S3AddressingPath, caFile: "/run/secrets/object-storage-ca.pem"},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := validS3StorageConfigForTest()
			config.Environment = test.environment
			config.Endpoint = test.endpoint
			config.AddressingStyle = test.addressing
			config.AllowInsecureTestEndpoint = test.insecure
			config.TLSCAFile = test.caFile
			if err := ValidateS3StorageConfig(config); err != nil {
				t.Fatalf("ValidateS3StorageConfig() error = %v", err)
			}
		})
	}
}

func TestS3StorageConfigRejectsInvalidEnvironmentEndpointAddressingAndTLSCAPolicy(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*S3StorageConfig)
	}{
		{name: "empty environment", mutate: func(config *S3StorageConfig) { config.Environment = "" }},
		{name: "misspelled environment", mutate: func(config *S3StorageConfig) { config.Environment = "prodution" }},
		{name: "noncanonical environment case", mutate: func(config *S3StorageConfig) { config.Environment = "Production" }},
		{name: "staging endpoint required", mutate: func(config *S3StorageConfig) { config.Environment = "staging"; config.Endpoint = "" }},
		{name: "production endpoint required", mutate: func(config *S3StorageConfig) { config.Endpoint = "" }},
		{name: "production HTTP", mutate: func(config *S3StorageConfig) { config.Endpoint = "http://objects.internal.example" }},
		{name: "production HTTP with insecure flag", mutate: func(config *S3StorageConfig) {
			config.Endpoint = "http://objects.internal.example"
			config.AllowInsecureTestEndpoint = true
		}},
		{name: "staging insecure flag", mutate: func(config *S3StorageConfig) { config.Environment = "staging"; config.AllowInsecureTestEndpoint = true }},
		{name: "local HTTP without exception", mutate: func(config *S3StorageConfig) { config.Environment = "local"; config.Endpoint = "http://127.0.0.1:9000" }},
		{name: "CI HTTP without exception", mutate: func(config *S3StorageConfig) {
			config.Environment = "ci"
			config.Endpoint = "http://object-storage:8333"
		}},
		{name: "test HTTP without exception", mutate: func(config *S3StorageConfig) { config.Environment = "test"; config.Endpoint = "http://127.0.0.1:9000" }},
		{name: "endpoint userinfo", mutate: func(config *S3StorageConfig) { config.Endpoint = "https://user@objects.internal.example" }},
		{name: "endpoint query", mutate: func(config *S3StorageConfig) { config.Endpoint = "https://objects.internal.example?region=test" }},
		{name: "endpoint empty query delimiter", mutate: func(config *S3StorageConfig) { config.Endpoint = "https://objects.internal.example?" }},
		{name: "endpoint fragment", mutate: func(config *S3StorageConfig) { config.Endpoint = "https://objects.internal.example#fragment" }},
		{name: "endpoint empty fragment delimiter", mutate: func(config *S3StorageConfig) { config.Endpoint = "https://objects.internal.example#" }},
		{name: "endpoint missing host", mutate: func(config *S3StorageConfig) { config.Endpoint = "https:///objects" }},
		{name: "endpoint port without hostname", mutate: func(config *S3StorageConfig) { config.Endpoint = "https://:443" }},
		{name: "endpoint unsupported scheme", mutate: func(config *S3StorageConfig) { config.Endpoint = "ftp://objects.internal.example" }},
		{name: "empty addressing style", mutate: func(config *S3StorageConfig) { config.AddressingStyle = "" }},
		{name: "unknown addressing style", mutate: func(config *S3StorageConfig) { config.AddressingStyle = "path_style" }},
		{name: "CA file with insecure HTTP", mutate: func(config *S3StorageConfig) {
			config.Environment = "test"
			config.Endpoint = "http://127.0.0.1:9000"
			config.AllowInsecureTestEndpoint = true
			config.TLSCAFile = "/run/secrets/object-storage-ca.pem"
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := validS3StorageConfigForTest()
			test.mutate(&config)
			if err := ValidateS3StorageConfig(config); err == nil {
				t.Fatal("invalid S3 storage configuration was accepted")
			}
		})
	}
}

func TestS3StorageConfigPreservesCoreAndPublicBaseURLPolicy(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*S3StorageConfig)
	}{
		{name: "empty region", mutate: func(config *S3StorageConfig) { config.Region = "" }},
		{name: "whitespace bucket", mutate: func(config *S3StorageConfig) { config.Bucket = " private " }},
		{name: "empty KMS key", mutate: func(config *S3StorageConfig) { config.KMSKeyID = "" }},
		{name: "raw prefix leading slash", mutate: func(config *S3StorageConfig) { config.RawPrefix = "/raw" }},
		{name: "variant prefix trailing slash", mutate: func(config *S3StorageConfig) { config.VariantPrefix = "variants/" }},
		{name: "prefix double slash", mutate: func(config *S3StorageConfig) { config.RawPrefix = "raw//stock" }},
		{name: "prefix parent traversal", mutate: func(config *S3StorageConfig) { config.RawPrefix = "raw/../stock" }},
		{name: "prefix backslash", mutate: func(config *S3StorageConfig) { config.RawPrefix = `raw\stock` }},
		{name: "equal prefixes", mutate: func(config *S3StorageConfig) { config.VariantPrefix = config.RawPrefix }},
		{name: "wrong transfer TTL", mutate: func(config *S3StorageConfig) { config.TransferTTL = 11 * time.Minute }},
		{name: "public base HTTP", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "http://images.example.test" }},
		{name: "public base missing host", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https:///images" }},
		{name: "public base query", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://images.example.test?variant=thumbnail" }},
		{name: "public base empty query delimiter", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://images.example.test?" }},
		{name: "public base fragment", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://images.example.test#variant" }},
		{name: "public base empty fragment delimiter", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://images.example.test#" }},
		{name: "public base root dot segment", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://images.example.test/." }},
		{name: "public base root parent segment", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://images.example.test/.." }},
		{name: "public base terminal dot segment", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://images.example.test/assets/." }},
		{name: "public base terminal parent segment", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://images.example.test/assets/.." }},
		{name: "public base empty interior segment", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://images.example.test/assets//catalog" }},
		{name: "public base empty terminal segment", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://images.example.test/assets/" }},
		{name: "public base exceeds safe ref", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://images.example.test/" + strings.Repeat("a", 2048) }},
		{name: "public base localhost", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://localhost/images" }},
		{name: "public base IPv4 loopback", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://127.0.0.1/images" }},
		{name: "public base IPv6 loopback", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://[::1]/images" }},
		{name: "public base shortened IPv4 loopback", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://127.1/images" }},
		{name: "public base hexadecimal IPv4 loopback", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://0x7f000001/images" }},
		{name: "public base integer IPv4 loopback", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://2130706433/images" }},
		{name: "public base octal multipart IPv4 loopback", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://0177.0.0.1/images" }},
		{name: "public base hexadecimal multipart IPv4 loopback", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://0x7f.0.0.1/images" }},
		{name: "public base shortened hexadecimal IPv4 loopback", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://0x7f.1/images" }},
		{name: "public base octal multipart non-loopback IPv4", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://0300.0250.0001.0001/images" }},
		{name: "public base hexadecimal multipart non-loopback IPv4", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://0xc0.0xa8.0x00.0x01/images" }},
		{name: "public base full-width IPv4 loopback", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://１２７.０.０.１/images" }},
		{name: "public base shortened full-width IPv4 loopback", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://１２７.１/images" }},
		{name: "public base full-width hexadecimal IPv4 loopback", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://０ｘ７ｆ０００００１/images" }},
		{name: "public base ideographic-dot IPv4 loopback", mutate: func(config *S3StorageConfig) { config.PublicBaseURL = "https://127。0。0。1/images" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := validS3StorageConfigForTest()
			test.mutate(&config)
			if err := ValidateS3StorageConfig(config); err == nil {
				t.Fatal("invalid S3 storage configuration was accepted")
			}
		})
	}
}

func TestS3StorageConfigAcceptsUnambiguousPublicOriginHosts(t *testing.T) {
	for _, publicBaseURL := range []string{
		"https://images.example.test",
		"https://images.example.test/assets",
		"https://123.images.example.test/assets",
		"https://xn--bcher-kva.example/assets",
		"https://192.0.2.10/assets",
		"https://[2001:db8::1]/assets",
	} {
		t.Run(publicBaseURL, func(t *testing.T) {
			config := validS3StorageConfigForTest()
			config.PublicBaseURL = publicBaseURL
			if err := ValidateS3StorageConfig(config); err != nil {
				t.Fatalf("ValidateS3StorageConfig() error = %v", err)
			}
		})
	}
}

func TestS3StorageConfigPreservesEndpointPercentEncodingButRejectsEncodedPublicBasePathData(t *testing.T) {
	config := validS3StorageConfigForTest()
	config.Endpoint = "https://objects.internal.example/buckets/%23private"
	if err := ValidateS3StorageConfig(config); err != nil {
		t.Fatalf("percent-encoded endpoint must remain valid: %v", err)
	}

	config.PublicBaseURL = "https://images.example.test/assets/%23stable"
	if err := ValidateS3StorageConfig(config); err == nil {
		t.Fatal("percent-encoded public-base path was accepted")
	}
}

func validS3StorageConfigForTest() S3StorageConfig {
	return S3StorageConfig{
		Region:          "ap-south-1",
		Bucket:          "zapna-private-uploads",
		KMSKeyID:        "kms-key",
		RawPrefix:       "raw",
		VariantPrefix:   "variants",
		TransferTTL:     10 * time.Minute,
		Environment:     "production",
		Endpoint:        "https://objects.internal.example",
		AddressingStyle: S3AddressingPath,
		PublicBaseURL:   "https://images.example.test/base",
	}
}
