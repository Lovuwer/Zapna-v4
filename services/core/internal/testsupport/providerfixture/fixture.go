package providerfixture

import (
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zapna/core/internal/transporttls"
)

const (
	endpointEnvironment = "ZAPNA_TEST_S3_ENDPOINT"
	bucketEnvironment   = "ZAPNA_TEST_S3_BUCKET"
	kmsKeyEnvironment   = "ZAPNA_TEST_S3_KMS_KEY_ID"
	caFileEnvironment   = "ZAPNA_TEST_S3_CA_FILE"
)

var errInvalidFixture = errors.New("provider fixture is invalid")

// Fixture is the shared provider-neutral authority for live S3 integration
// tests. HTTPClient always performs normal server-name and certificate checks.
type Fixture struct {
	Endpoint   string
	Bucket     string
	KMSKeyID   string
	TLSCAFile  string
	HTTPClient *http.Client
}

// LoadFromEnvironment reads the exact mounted integration authority.
func LoadFromEnvironment() (Fixture, error) {
	return Load(os.Getenv)
}

// Load validates an exact environment lookup without retaining the lookup or
// echoing provider authority in errors.
func Load(lookup func(string) string) (Fixture, error) {
	if lookup == nil {
		return Fixture{}, errInvalidFixture
	}
	endpoint := lookup(endpointEnvironment)
	bucket := lookup(bucketEnvironment)
	kmsKeyID := lookup(kmsKeyEnvironment)
	caFile := lookup(caFileEnvironment)
	if !exactValue(endpoint) || !exactValue(bucket) || !exactValue(kmsKeyID) || !exactValue(caFile) || !filepath.IsAbs(caFile) || filepath.Clean(caFile) != caFile {
		return Fixture{}, errInvalidFixture
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil || parsed.Path != "" ||
		parsed.RawPath != "" || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return Fixture{}, errInvalidFixture
	}
	client, err := transporttls.NewClient(caFile)
	if err != nil || client == nil {
		return Fixture{}, errInvalidFixture
	}
	client.Timeout = 30 * time.Second
	return Fixture{Endpoint: endpoint, Bucket: bucket, KMSKeyID: kmsKeyID, TLSCAFile: caFile, HTTPClient: client}, nil
}

func exactValue(value string) bool {
	return value != "" && strings.TrimSpace(value) == value && !strings.ContainsAny(value, "\r\n\x00")
}
