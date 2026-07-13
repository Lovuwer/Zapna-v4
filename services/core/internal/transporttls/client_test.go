package transporttls

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewClientUsesClonedDefaultTransportAndVerifiedSystemRoots(t *testing.T) {
	client, err := NewClient("")
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	transport, ok := client.Transport.(*http.Transport)
	if !ok || transport == nil {
		t.Fatalf("client transport = %T", client.Transport)
	}
	defaultTransport, ok := http.DefaultTransport.(*http.Transport)
	if !ok || defaultTransport == nil {
		t.Fatal("default HTTP transport is unavailable")
	}
	if transport == defaultTransport {
		t.Fatal("client aliases the process-wide default transport")
	}
	if transport.TLSClientConfig == nil || transport.TLSClientConfig.RootCAs == nil {
		t.Fatal("client does not use an explicit system-root pool")
	}
	if transport.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("client disabled TLS certificate verification")
	}
	if transport.MaxIdleConns != defaultTransport.MaxIdleConns ||
		transport.IdleConnTimeout != defaultTransport.IdleConnTimeout ||
		transport.TLSHandshakeTimeout != defaultTransport.TLSHandshakeTimeout ||
		transport.ExpectContinueTimeout != defaultTransport.ExpectContinueTimeout ||
		transport.ForceAttemptHTTP2 != defaultTransport.ForceAttemptHTTP2 {
		t.Fatal("client did not preserve established default transport behavior")
	}
}

func TestNewClientAppendsMountedCertificateAuthority(t *testing.T) {
	certificatePEM, rawSubject := testCertificateAuthority(t)
	caFile := filepath.Join(t.TempDir(), "object-storage-ca.pem")
	if err := os.WriteFile(caFile, certificatePEM, 0o600); err != nil {
		t.Fatal(err)
	}

	client, err := NewClient(caFile)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	transport := client.Transport.(*http.Transport)
	found := false
	for _, subject := range transport.TLSClientConfig.RootCAs.Subjects() {
		if bytes.Equal(subject, rawSubject) {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("mounted certificate authority was not appended")
	}
}

func TestNewClientRejectsInvalidCAInputsWithoutDisclosingPath(t *testing.T) {
	validCertificatePEM, _ := testCertificateAuthority(t)
	temporaryDirectory := t.TempDir()
	missingFile := filepath.Join(temporaryDirectory, "missing-secret-ca.pem")

	for _, test := range []struct {
		name    string
		path    string
		content []byte
	}{
		{name: "missing path", path: missingFile},
		{name: "directory", path: temporaryDirectory},
		{name: "empty file", path: filepath.Join(temporaryDirectory, "empty.pem"), content: []byte{}},
		{name: "invalid PEM", path: filepath.Join(temporaryDirectory, "invalid.pem"), content: []byte("not a PEM document")},
		{name: "no certificate PEM", path: filepath.Join(temporaryDirectory, "private-key.pem"), content: pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("not-a-key")})},
		{name: "invalid certificate DER", path: filepath.Join(temporaryDirectory, "invalid-certificate.pem"), content: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte("not-a-certificate")})},
		{name: "valid certificate with invalid trailing PEM", path: filepath.Join(temporaryDirectory, "trailing.pem"), content: append(validCertificatePEM, []byte("not PEM")...)},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.content != nil {
				if err := os.WriteFile(test.path, test.content, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			client, err := NewClient(test.path)
			if err == nil || client != nil {
				t.Fatalf("NewClient() = %#v, %v", client, err)
			}
			if strings.Contains(err.Error(), test.path) || strings.Contains(err.Error(), filepath.Base(test.path)) {
				t.Fatalf("configuration error disclosed CA path: %v", err)
			}
		})
	}
}

func TestNewClientRejectsReadAndSystemPoolFailures(t *testing.T) {
	caFile := filepath.Join(t.TempDir(), "mounted-ca.pem")
	if err := os.WriteFile(caFile, []byte("placeholder"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name         string
		dependencies clientDependencies
	}{
		{
			name: "system pool error",
			dependencies: clientDependencies{
				systemCertPool: func() (*x509.CertPool, error) { return nil, errors.New("system roots unavailable") },
				readFile:       os.ReadFile,
			},
		},
		{
			name: "nil system pool",
			dependencies: clientDependencies{
				systemCertPool: func() (*x509.CertPool, error) { return nil, nil },
				readFile:       os.ReadFile,
			},
		},
		{
			name: "CA read error",
			dependencies: clientDependencies{
				systemCertPool: func() (*x509.CertPool, error) { return x509.NewCertPool(), nil },
				readFile:       func(string) ([]byte, error) { return nil, errors.New("read denied") },
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			client, err := newClient(caFile, test.dependencies)
			if err == nil || client != nil {
				t.Fatalf("newClient() = %#v, %v", client, err)
			}
			if strings.Contains(err.Error(), caFile) || strings.Contains(err.Error(), filepath.Base(caFile)) {
				t.Fatalf("configuration error disclosed CA path: %v", err)
			}
		})
	}
}

func testCertificateAuthority(t *testing.T) ([]byte, []byte) {
	t.Helper()
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Zapna Test Object Storage CA"},
		NotBefore:             time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		NotAfter:              time.Date(2036, 1, 1, 0, 0, 0, 0, time.UTC),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, publicKey, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	certificate, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), certificate.RawSubject
}
