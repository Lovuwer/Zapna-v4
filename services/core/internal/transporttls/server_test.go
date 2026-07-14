package transporttls

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const (
	testServerDNSName = "zapna-variant-origin.internal"
	testClientDNSName = "nginx-origin.internal"
)

func TestPrivateServerTLSRequiresTLS13VerifiedClientAndExactSAN(t *testing.T) {
	config, err := hardenPrivateServerTLS(&tls.Config{}, testClientDNSName)
	if err != nil {
		t.Fatalf("hardenPrivateServerTLS: %v", err)
	}
	if config.MinVersion != tls.VersionTLS13 || config.ClientAuth != tls.RequireAndVerifyClientCert || config.VerifyConnection == nil {
		t.Fatalf("private TLS policy = min:%d client_auth:%d verifier:%v", config.MinVersion, config.ClientAuth, config.VerifyConnection != nil)
	}

	connection := func(dnsNames ...string) tls.ConnectionState {
		return tls.ConnectionState{VerifiedChains: [][]*x509.Certificate{{{DNSNames: dnsNames}}}}
	}
	if err := config.VerifyConnection(connection(testClientDNSName)); err != nil {
		t.Fatalf("exact client SAN denied: %v", err)
	}
	for _, test := range []struct {
		name  string
		state tls.ConnectionState
	}{
		{name: "unverified", state: tls.ConnectionState{}},
		{name: "wrong", state: connection("other.internal")},
		{name: "wildcard", state: connection("*.internal")},
		{name: "extra SAN", state: connection(testClientDNSName, "other.internal")},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := config.VerifyConnection(test.state); err == nil {
				t.Fatal("private TLS accepted non-exact client identity")
			}
		})
	}
}

func TestServerTLSConfigValidatesRequiredServerIdentityAtStartup(t *testing.T) {
	fixture := newTLSFixture(t, testServerDNSName, []string{testClientDNSName}, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	config, err := NewServerTLSConfig(fixture.serverConfig())
	if err != nil {
		t.Fatalf("NewServerTLSConfig matching identity: %v", err)
	}
	if config.Certificates[0].Leaf == nil {
		t.Fatal("server leaf was not parsed during startup")
	}

	wrongIdentity := fixture.serverConfig()
	wrongIdentity.RequiredServerDNSName = "other.internal"
	if _, err := NewServerTLSConfig(wrongIdentity); err == nil {
		t.Fatal("NewServerTLSConfig accepted a certificate for the wrong server identity")
	}
}

func TestServerTLSConfigRejectsHostileSecretPath(t *testing.T) {
	fixture := newTLSFixture(t, testServerDNSName, []string{testClientDNSName}, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	relativeCertificate, err := filepath.Rel(workingDirectory, fixture.certificateFile)
	if err != nil {
		t.Fatalf("relative certificate path: %v", err)
	}
	config := fixture.serverConfig()
	config.CertificateFile = relativeCertificate
	if _, err := NewServerTLSConfig(config); err == nil {
		t.Fatal("NewServerTLSConfig accepted a relative secret path")
	}
}

func TestPrivateServerTLSRealHandshakePolicy(t *testing.T) {
	now := time.Now()
	for _, test := range []struct {
		name              string
		clientDNSNames    []string
		clientNotBefore   time.Time
		clientNotAfter    time.Time
		clientAuthority   bool
		clientServerName  string
		wantHandshakePass bool
	}{
		{name: "matching", clientDNSNames: []string{testClientDNSName}, clientNotBefore: now.Add(-time.Hour), clientNotAfter: now.Add(time.Hour), clientServerName: testServerDNSName, wantHandshakePass: true},
		{name: "server name mismatch", clientDNSNames: []string{testClientDNSName}, clientNotBefore: now.Add(-time.Hour), clientNotAfter: now.Add(time.Hour), clientServerName: "other.internal"},
		{name: "expired client", clientDNSNames: []string{testClientDNSName}, clientNotBefore: now.Add(-2 * time.Hour), clientNotAfter: now.Add(-time.Hour), clientServerName: testServerDNSName},
		{name: "untrusted client", clientDNSNames: []string{testClientDNSName}, clientNotBefore: now.Add(-time.Hour), clientNotAfter: now.Add(time.Hour), clientAuthority: true, clientServerName: testServerDNSName},
		{name: "wrong client SAN", clientDNSNames: []string{"other.internal"}, clientNotBefore: now.Add(-time.Hour), clientNotAfter: now.Add(time.Hour), clientServerName: testServerDNSName},
		{name: "wildcard client SAN", clientDNSNames: []string{"*.internal"}, clientNotBefore: now.Add(-time.Hour), clientNotAfter: now.Add(time.Hour), clientServerName: testServerDNSName},
		{name: "extra client SAN", clientDNSNames: []string{testClientDNSName, "other.internal"}, clientNotBefore: now.Add(-time.Hour), clientNotAfter: now.Add(time.Hour), clientServerName: testServerDNSName},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := newTLSFixture(t, testServerDNSName, test.clientDNSNames, test.clientNotBefore, test.clientNotAfter)
			serverConfig, err := NewServerTLSConfig(fixture.serverConfig())
			if err != nil {
				t.Fatalf("NewServerTLSConfig: %v", err)
			}
			clientCertificate := fixture.clientCertificate
			if test.clientAuthority {
				foreign := newCertificateAuthority(t, now)
				clientCertificate = issueCertificate(t, foreign, []string{testClientDNSName}, []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}, now.Add(-time.Hour), now.Add(time.Hour))
			}
			clientConfig := &tls.Config{
				MinVersion:   tls.VersionTLS13,
				RootCAs:      fixture.roots,
				Certificates: []tls.Certificate{clientCertificate},
				ServerName:   test.clientServerName,
			}
			serverErr, clientErr := realTLSHandshake(serverConfig, clientConfig)
			if test.wantHandshakePass {
				if serverErr != nil || clientErr != nil {
					t.Fatalf("matching handshake errors: server=%v client=%v", serverErr, clientErr)
				}
			} else if serverErr == nil && clientErr == nil {
				t.Fatal("denied TLS handshake succeeded")
			}
		})
	}
}

func TestPrivateServerTLSRejectsPlaintext(t *testing.T) {
	fixture := newTLSFixture(t, testServerDNSName, []string{testClientDNSName}, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	serverConfig, err := NewServerTLSConfig(fixture.serverConfig())
	if err != nil {
		t.Fatalf("NewServerTLSConfig: %v", err)
	}
	serverConnection, clientConnection := net.Pipe()
	defer serverConnection.Close()
	defer clientConnection.Close()
	_ = serverConnection.SetDeadline(time.Now().Add(5 * time.Second))
	result := make(chan error, 1)
	go func() { result <- tls.Server(serverConnection, serverConfig).Handshake() }()
	if _, err := clientConnection.Write([]byte("GET /health HTTP/1.1\r\nHost: core\r\n\r\n")); err != nil {
		t.Fatalf("write plaintext: %v", err)
	}
	_ = clientConnection.Close()
	if err := <-result; err == nil {
		t.Fatal("private TLS listener accepted plaintext")
	}
}

func TestPrivateServerTLSReloadsServerAndClientIdentityOnRestart(t *testing.T) {
	now := time.Now()
	fixture := newTLSFixture(t, testServerDNSName, []string{testClientDNSName}, now.Add(-time.Hour), now.Add(time.Hour))
	firstServer, err := NewServerTLSConfig(fixture.serverConfig())
	if err != nil {
		t.Fatalf("initial NewServerTLSConfig: %v", err)
	}
	firstClient := fixture.clientConfig(testServerDNSName)
	if serverErr, clientErr := realTLSHandshake(firstServer, firstClient); serverErr != nil || clientErr != nil {
		t.Fatalf("initial handshake: server=%v client=%v", serverErr, clientErr)
	}

	rotatedAuthority := newCertificateAuthority(t, now)
	rotatedServer := issueCertificate(t, rotatedAuthority, []string{testServerDNSName}, []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, now.Add(-time.Hour), now.Add(time.Hour))
	rotatedClient := issueCertificate(t, rotatedAuthority, []string{testClientDNSName}, []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}, now.Add(-time.Hour), now.Add(time.Hour))
	writeCertificatePair(t, fixture.certificateFile, fixture.privateKeyFile, rotatedServer)
	writeFile(t, fixture.clientCAFile, rotatedAuthority.pem)
	secondServer, err := NewServerTLSConfig(fixture.serverConfig())
	if err != nil {
		t.Fatalf("rotated NewServerTLSConfig: %v", err)
	}
	rotatedRoots := x509.NewCertPool()
	rotatedRoots.AddCert(rotatedAuthority.certificate)
	rotatedClientConfig := &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: rotatedRoots, Certificates: []tls.Certificate{rotatedClient}, ServerName: testServerDNSName}
	if serverErr, clientErr := realTLSHandshake(secondServer, rotatedClientConfig); serverErr != nil || clientErr != nil {
		t.Fatalf("rotated handshake: server=%v client=%v", serverErr, clientErr)
	}
	if serverErr, clientErr := realTLSHandshake(secondServer, firstClient); serverErr == nil && clientErr == nil {
		t.Fatal("rotated server still accepted the previous client authority")
	}
}

type certificateAuthority struct {
	certificate *x509.Certificate
	privateKey  *ecdsa.PrivateKey
	pem         []byte
}

type tlsFixture struct {
	certificateFile   string
	privateKeyFile    string
	clientCAFile      string
	clientCertificate tls.Certificate
	roots             *x509.CertPool
}

func newTLSFixture(t *testing.T, serverDNSName string, clientDNSNames []string, clientNotBefore, clientNotAfter time.Time) tlsFixture {
	t.Helper()
	now := time.Now()
	authority := newCertificateAuthority(t, now)
	serverCertificate := issueCertificate(t, authority, []string{serverDNSName}, []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, now.Add(-time.Hour), now.Add(time.Hour))
	clientCertificate := issueCertificate(t, authority, clientDNSNames, []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}, clientNotBefore, clientNotAfter)
	directory := t.TempDir()
	fixture := tlsFixture{
		certificateFile:   filepath.Join(directory, "server-cert.pem"),
		privateKeyFile:    filepath.Join(directory, "server-key.pem"),
		clientCAFile:      filepath.Join(directory, "client-ca.pem"),
		clientCertificate: clientCertificate,
		roots:             x509.NewCertPool(),
	}
	writeCertificatePair(t, fixture.certificateFile, fixture.privateKeyFile, serverCertificate)
	writeFile(t, fixture.clientCAFile, authority.pem)
	fixture.roots.AddCert(authority.certificate)
	return fixture
}

func (fixture tlsFixture) serverConfig() ServerConfig {
	return ServerConfig{
		CertificateFile:       fixture.certificateFile,
		PrivateKeyFile:        fixture.privateKeyFile,
		ClientCAFile:          fixture.clientCAFile,
		RequiredServerDNSName: testServerDNSName,
		RequiredClientDNSName: testClientDNSName,
	}
}

func (fixture tlsFixture) clientConfig(serverName string) *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: fixture.roots, Certificates: []tls.Certificate{fixture.clientCertificate}, ServerName: serverName}
}

func newCertificateAuthority(t *testing.T, now time.Time) certificateAuthority {
	t.Helper()
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate CA key: %v", err)
	}
	template := &x509.Certificate{
		SerialNumber: randomSerial(t), Subject: pkix.Name{CommonName: "Zapna test CA"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &privateKey.PublicKey, privateKey)
	if err != nil {
		t.Fatalf("create CA: %v", err)
	}
	certificate, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse CA: %v", err)
	}
	return certificateAuthority{certificate: certificate, privateKey: privateKey, pem: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})}
}

func issueCertificate(t *testing.T, authority certificateAuthority, dnsNames []string, usages []x509.ExtKeyUsage, notBefore, notAfter time.Time) tls.Certificate {
	t.Helper()
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate leaf key: %v", err)
	}
	template := &x509.Certificate{
		SerialNumber: randomSerial(t), Subject: pkix.Name{CommonName: "Zapna test leaf"}, DNSNames: dnsNames,
		NotBefore: notBefore, NotAfter: notAfter, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: usages,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, authority.certificate, &privateKey.PublicKey, authority.privateKey)
	if err != nil {
		t.Fatalf("create leaf: %v", err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		t.Fatalf("marshal leaf key: %v", err)
	}
	pair, err := tls.X509KeyPair(
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}),
	)
	if err != nil {
		t.Fatalf("load leaf pair: %v", err)
	}
	return pair
}

func writeCertificatePair(t *testing.T, certificateFile, privateKeyFile string, certificate tls.Certificate) {
	t.Helper()
	writeFile(t, certificateFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificate.Certificate[0]}))
	privateKeyDER, err := x509.MarshalPKCS8PrivateKey(certificate.PrivateKey)
	if err != nil {
		t.Fatalf("marshal certificate private key: %v", err)
	}
	writeFile(t, privateKeyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateKeyDER}))
}

func writeFile(t *testing.T, path string, contents []byte) {
	t.Helper()
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatalf("write %s: %v", filepath.Base(path), err)
	}
}

func randomSerial(t *testing.T) *big.Int {
	t.Helper()
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		t.Fatalf("generate certificate serial: %v", err)
	}
	return serial
}

func realTLSHandshake(serverConfig, clientConfig *tls.Config) (error, error) {
	serverConnection, clientConnection := net.Pipe()
	deadline := time.Now().Add(5 * time.Second)
	_ = serverConnection.SetDeadline(deadline)
	_ = clientConnection.SetDeadline(deadline)
	serverResult := make(chan error, 1)
	go func() {
		defer serverConnection.Close()
		serverResult <- tls.Server(serverConnection, serverConfig).Handshake()
	}()
	clientErr := tls.Client(clientConnection, clientConfig).Handshake()
	_ = clientConnection.Close()
	return <-serverResult, clientErr
}
