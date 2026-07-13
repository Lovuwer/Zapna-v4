package transporttls

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"net/http"
	"os"
)

var errClientConfiguration = errors.New("TLS client configuration is invalid")

type clientDependencies struct {
	systemCertPool func() (*x509.CertPool, error)
	readFile       func(string) ([]byte, error)
}

// NewClient creates an HTTP client which trusts the host system roots and,
// when configured, certificates from one secret-mounted PEM CA file.
func NewClient(caFile string) (*http.Client, error) {
	return newClient(caFile, clientDependencies{
		systemCertPool: x509.SystemCertPool,
		readFile:       os.ReadFile,
	})
}

func newClient(caFile string, dependencies clientDependencies) (*http.Client, error) {
	if dependencies.systemCertPool == nil || dependencies.readFile == nil {
		return nil, errClientConfiguration
	}
	roots, err := dependencies.systemCertPool()
	if err != nil || roots == nil {
		return nil, errClientConfiguration
	}
	if caFile != "" {
		info, err := os.Stat(caFile)
		if err != nil || !info.Mode().IsRegular() {
			return nil, errClientConfiguration
		}
		certificatePEM, err := dependencies.readFile(caFile)
		if err != nil || len(certificatePEM) == 0 || appendCertificateAuthorities(roots, certificatePEM) != nil {
			return nil, errClientConfiguration
		}
	}

	defaultTransport, ok := http.DefaultTransport.(*http.Transport)
	if !ok || defaultTransport == nil {
		return nil, errClientConfiguration
	}
	transport := defaultTransport.Clone()
	tlsConfig := transport.TLSClientConfig
	if tlsConfig == nil {
		tlsConfig = &tls.Config{}
	} else {
		tlsConfig = tlsConfig.Clone()
	}
	if tlsConfig.InsecureSkipVerify {
		return nil, errClientConfiguration
	}
	tlsConfig.RootCAs = roots
	transport.TLSClientConfig = tlsConfig
	return &http.Client{Transport: transport}, nil
}

func appendCertificateAuthorities(pool *x509.CertPool, certificatePEM []byte) error {
	remaining := bytes.TrimSpace(certificatePEM)
	appended := false
	for len(remaining) > 0 {
		block, rest := pem.Decode(remaining)
		if block == nil || block.Type != "CERTIFICATE" || len(block.Headers) != 0 {
			return errClientConfiguration
		}
		certificate, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return errClientConfiguration
		}
		pool.AddCert(certificate)
		appended = true
		remaining = bytes.TrimSpace(rest)
	}
	if !appended {
		return errClientConfiguration
	}
	return nil
}
