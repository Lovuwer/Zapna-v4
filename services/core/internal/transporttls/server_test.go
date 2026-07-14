package transporttls

import (
	"crypto/tls"
	"crypto/x509"
	"testing"
)

func TestPrivateServerTLSRequiresTLS13VerifiedClientAndExactSAN(t *testing.T) {
	config, err := hardenPrivateServerTLS(&tls.Config{}, "nginx-origin.internal")
	if err != nil {
		t.Fatalf("hardenPrivateServerTLS: %v", err)
	}
	if config.MinVersion != tls.VersionTLS13 || config.ClientAuth != tls.RequireAndVerifyClientCert || config.VerifyConnection == nil {
		t.Fatalf("private TLS policy = min:%d client_auth:%d verifier:%v", config.MinVersion, config.ClientAuth, config.VerifyConnection != nil)
	}

	connection := func(dnsNames ...string) tls.ConnectionState {
		return tls.ConnectionState{VerifiedChains: [][]*x509.Certificate{{{DNSNames: dnsNames}}}}
	}
	if err := config.VerifyConnection(connection("nginx-origin.internal")); err != nil {
		t.Fatalf("exact client SAN denied: %v", err)
	}
	for _, test := range []struct {
		name  string
		state tls.ConnectionState
	}{
		{name: "unverified", state: tls.ConnectionState{}},
		{name: "wrong", state: connection("other.internal")},
		{name: "wildcard", state: connection("*.internal")},
		{name: "extra SAN", state: connection("nginx-origin.internal", "other.internal")},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := config.VerifyConnection(test.state); err == nil {
				t.Fatal("private TLS accepted non-exact client identity")
			}
		})
	}
}
