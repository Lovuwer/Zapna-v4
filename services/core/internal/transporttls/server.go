package transporttls

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"io"
	"net"
	"strings"
	"time"

	"github.com/zapna/core/internal/safefile"
)

var errServerConfiguration = errors.New("TLS server configuration is invalid")

const maximumTLSSecretFileBytes int64 = 1 << 20

type ServerConfig struct {
	CertificateFile       string
	PrivateKeyFile        string
	ClientCAFile          string
	RequiredServerDNSName string
	RequiredClientDNSName string
}

// NewServerTLSConfig loads secret-mounted server credentials and client trust
// roots, validating them before applying the private-listener mTLS policy.
func NewServerTLSConfig(config ServerConfig) (*tls.Config, error) {
	certificatePEM, err := readTLSSecretFile(config.CertificateFile)
	if err != nil {
		return nil, errServerConfiguration
	}
	privateKeyPEM, err := readTLSSecretFile(config.PrivateKeyFile)
	if err != nil {
		return nil, errServerConfiguration
	}
	clientCAPEM, err := readTLSSecretFile(config.ClientCAFile)
	if err != nil {
		return nil, errServerConfiguration
	}
	pair, err := tls.X509KeyPair(certificatePEM, privateKeyPEM)
	if err != nil || len(pair.Certificate) == 0 {
		return nil, errServerConfiguration
	}
	requiredServerDNSName := strings.TrimSpace(config.RequiredServerDNSName)
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil || !validExactDNSName(requiredServerDNSName) || !validServerLeaf(leaf, time.Now().UTC()) ||
		leaf.VerifyHostname(requiredServerDNSName) != nil || len(leaf.DNSNames) != 1 || leaf.DNSNames[0] != requiredServerDNSName ||
		len(leaf.IPAddresses) != 0 || len(leaf.EmailAddresses) != 0 || len(leaf.URIs) != 0 {
		return nil, errServerConfiguration
	}
	pair.Leaf = leaf
	clientRoots, err := strictClientCAPool(clientCAPEM, time.Now().UTC())
	if err != nil {
		return nil, errServerConfiguration
	}
	return hardenPrivateServerTLS(&tls.Config{Certificates: []tls.Certificate{pair}, ClientCAs: clientRoots}, config.RequiredClientDNSName)
}

func readTLSSecretFile(path string) ([]byte, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errServerConfiguration
	}
	file, err := safefile.OpenWithinParent(path)
	if err != nil {
		return nil, errServerConfiguration
	}
	defer file.Close()
	contents, err := io.ReadAll(io.LimitReader(file, maximumTLSSecretFileBytes+1))
	if err != nil || len(contents) == 0 || int64(len(contents)) > maximumTLSSecretFileBytes {
		return nil, errServerConfiguration
	}
	return contents, nil
}

func strictClientCAPool(contents []byte, now time.Time) (*x509.CertPool, error) {
	pool := x509.NewCertPool()
	remaining := bytes.TrimSpace(contents)
	added := false
	for len(remaining) > 0 {
		block, rest := pem.Decode(remaining)
		if block == nil || block.Type != "CERTIFICATE" || len(block.Headers) != 0 {
			return nil, errServerConfiguration
		}
		certificate, err := x509.ParseCertificate(block.Bytes)
		if err != nil || !certificate.IsCA || !certificate.BasicConstraintsValid || certificate.KeyUsage&x509.KeyUsageCertSign == 0 ||
			now.Before(certificate.NotBefore) || !now.Before(certificate.NotAfter) || !strongPublicKey(certificate.PublicKey) {
			return nil, errServerConfiguration
		}
		pool.AddCert(certificate)
		added = true
		remaining = bytes.TrimSpace(rest)
	}
	if !added {
		return nil, errServerConfiguration
	}
	return pool, nil
}

func validServerLeaf(certificate *x509.Certificate, now time.Time) bool {
	if certificate == nil || certificate.IsCA || now.Before(certificate.NotBefore) || !now.Before(certificate.NotAfter) ||
		certificate.KeyUsage&x509.KeyUsageDigitalSignature == 0 || !strongPublicKey(certificate.PublicKey) {
		return false
	}
	if len(certificate.ExtKeyUsage) == 0 {
		return true
	}
	for _, usage := range certificate.ExtKeyUsage {
		if usage == x509.ExtKeyUsageServerAuth || usage == x509.ExtKeyUsageAny {
			return true
		}
	}
	return false
}

func strongPublicKey(key any) bool {
	switch typed := key.(type) {
	case *rsa.PublicKey:
		return typed.N != nil && typed.N.BitLen() >= 2048
	case *ecdsa.PublicKey:
		return typed.Curve != nil && typed.Curve.Params().BitSize >= 256
	case ed25519.PublicKey:
		return len(typed) == ed25519.PublicKeySize
	default:
		return false
	}
}

// hardenPrivateServerTLS applies the non-negotiable transport policy shared by
// private listeners. Standard TLS verification establishes the client chain;
// VerifyConnection then binds that verified leaf to one exact DNS identity.
func hardenPrivateServerTLS(base *tls.Config, requiredClientDNSName string) (*tls.Config, error) {
	requiredClientDNSName = strings.TrimSpace(requiredClientDNSName)
	if base == nil || !validExactDNSName(requiredClientDNSName) || base.GetConfigForClient != nil {
		return nil, errServerConfiguration
	}
	config := base.Clone()
	config.MinVersion = tls.VersionTLS13
	config.ClientAuth = tls.RequireAndVerifyClientCert
	config.VerifyConnection = func(state tls.ConnectionState) error {
		if len(state.VerifiedChains) == 0 || len(state.VerifiedChains[0]) == 0 {
			return errServerConfiguration
		}
		leaf := state.VerifiedChains[0][0]
		if leaf == nil || len(leaf.DNSNames) != 1 || leaf.DNSNames[0] != requiredClientDNSName ||
			len(leaf.IPAddresses) != 0 || len(leaf.EmailAddresses) != 0 || len(leaf.URIs) != 0 {
			return errServerConfiguration
		}
		return nil
	}
	return config, nil
}

func validExactDNSName(value string) bool {
	if value == "" || value != strings.ToLower(value) || strings.ContainsAny(value, "*/\\:@") || net.ParseIP(value) != nil || len(value) > 253 {
		return false
	}
	labels := strings.Split(value, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, character := range label {
			if (character < 'a' || character > 'z') && (character < '0' || character > '9') && character != '-' {
				return false
			}
		}
	}
	return true
}
