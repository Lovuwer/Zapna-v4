package providerfixture

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadRequiresExactPrivateHTTPSFixtureAndBuildsVerifiedClient(t *testing.T) {
	caFile := writeTestCA(t)
	values := map[string]string{
		"ZAPNA_TEST_S3_ENDPOINT":   "https://storage-ingress:8333",
		"ZAPNA_TEST_S3_BUCKET":     "zapna-private-uploads",
		"ZAPNA_TEST_S3_KMS_KEY_ID": "zapna-v2-029-upload",
		"ZAPNA_TEST_S3_CA_FILE":    caFile,
	}
	fixture, err := Load(func(name string) string { return values[name] })
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if fixture.Endpoint != values["ZAPNA_TEST_S3_ENDPOINT"] || fixture.Bucket != values["ZAPNA_TEST_S3_BUCKET"] ||
		fixture.KMSKeyID != values["ZAPNA_TEST_S3_KMS_KEY_ID"] || fixture.TLSCAFile != caFile {
		t.Fatalf("fixture = %#v", fixture)
	}
	if fixture.HTTPClient == nil || fixture.HTTPClient.Timeout != 30*time.Second {
		t.Fatal("fixture HTTP client is missing its bounded timeout")
	}
	transport, ok := fixture.HTTPClient.Transport.(*http.Transport)
	if !ok || transport.TLSClientConfig == nil || transport.TLSClientConfig.InsecureSkipVerify || transport.TLSClientConfig.RootCAs == nil {
		t.Fatal("fixture HTTP client does not verify the mounted CA")
	}
}

func TestLoadRejectsMissingOrUnsafeFixtureWithoutDisclosingAuthority(t *testing.T) {
	caFile := writeTestCA(t)
	base := map[string]string{
		"ZAPNA_TEST_S3_ENDPOINT":   "https://storage-ingress:8333",
		"ZAPNA_TEST_S3_BUCKET":     "zapna-private-uploads",
		"ZAPNA_TEST_S3_KMS_KEY_ID": "zapna-v2-029-upload",
		"ZAPNA_TEST_S3_CA_FILE":    caFile,
	}
	tests := []struct{ name, key, value string }{
		{name: "missing endpoint", key: "ZAPNA_TEST_S3_ENDPOINT", value: ""},
		{name: "HTTP endpoint", key: "ZAPNA_TEST_S3_ENDPOINT", value: "http://storage-ingress:8333"},
		{name: "endpoint query", key: "ZAPNA_TEST_S3_ENDPOINT", value: "https://storage-ingress:8333?token=authority"},
		{name: "endpoint credentials", key: "ZAPNA_TEST_S3_ENDPOINT", value: "https://user:secret@storage-ingress:8333"},
		{name: "bucket whitespace", key: "ZAPNA_TEST_S3_BUCKET", value: " zapna-private-uploads"},
		{name: "KMS whitespace", key: "ZAPNA_TEST_S3_KMS_KEY_ID", value: "zapna-v2-029-upload\n"},
		{name: "relative CA", key: "ZAPNA_TEST_S3_CA_FILE", value: "relative.pem"},
		{name: "missing CA", key: "ZAPNA_TEST_S3_CA_FILE", value: filepath.Join(t.TempDir(), "missing.pem")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			values := make(map[string]string, len(base))
			for key, value := range base {
				values[key] = value
			}
			values[test.key] = test.value
			fixture, err := Load(func(name string) string { return values[name] })
			if err == nil || fixture.HTTPClient != nil {
				t.Fatalf("Load = %#v, %v", fixture, err)
			}
			for _, authority := range []string{test.value, filepath.Base(test.value), "storage-ingress", "zapna-private-uploads", "zapna-v2-029-upload"} {
				if authority != "" && strings.Contains(err.Error(), authority) {
					t.Fatalf("error disclosed fixture authority: %v", err)
				}
			}
		})
	}
}

func writeTestCA(t *testing.T) string {
	t.Helper()
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "provider fixture test CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, publicKey, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "provider-ca.pem")
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
