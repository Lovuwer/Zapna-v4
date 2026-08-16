package authstepup

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestKratosWidgetSessionIssuerRotatesServerOnlyPasswordAndCreatesNativeSession(t *testing.T) {
	const (
		identityID = "11111111-1111-4111-8111-111111111111"
		actorID    = "22222222-2222-4222-8222-222222222222"
		tenantID   = "33333333-3333-4333-8333-333333333333"
		flowID     = "44444444-4444-4444-8444-444444444444"
	)
	passwordSeen := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/admin/identities":
			if r.Header.Get("Authorization") != "Bearer admin-token" ||
				r.URL.Query().Get("credentials_identifier") != "+919876543210" {
				t.Fatal("unsafe identity lookup")
			}
			_, _ = w.Write([]byte(`[{"id":"` + identityID + `","schema_id":"zapna","state":"active","traits":{"phone":"+919876543210"},"metadata_public":{"zapna_actor_id":"` + actorID + `","zapna_tenant_id":"` + tenantID + `"}}]`))
		case r.Method == http.MethodPut && r.URL.Path == "/admin/identities/"+identityID:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			credentials := body["credentials"].(map[string]any)
			password := credentials["password"].(map[string]any)
			config := password["config"].(map[string]any)
			passwordSeen = config["password"].(string)
			_, _ = w.Write([]byte(`{"id":"` + identityID + `"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/self-service/login/api":
			_, _ = w.Write([]byte(`{"id":"` + flowID + `"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/self-service/login":
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body["method"] != "password" ||
				body["identifier"] != "+919876543210" ||
				body["password"] == "" ||
				body["password"] != passwordSeen {
				t.Fatalf("login body = %#v", body)
			}
			_, _ = w.Write([]byte(`{"session_token":"native-session-token-0123456789","session":{"active":true}}`))
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.String())
		}
	}))
	defer server.Close()

	issuer, err := NewKratosWidgetSessionIssuer(KratosWidgetSessionConfig{
		PublicURL:  server.URL,
		AdminURL:   server.URL,
		AdminToken: "admin-token",
		SchemaID:   "zapna",
		PhoneTrait: "phone",
		HTTPClient: server.Client(),
		RandomBytes: func(size int) ([]byte, error) {
			return []byte(strings.Repeat("x", size)), nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := issuer.IssueWidgetIdentitySession(context.Background(), WidgetIdentitySessionRequest{
		Phone: NormalizedPhone{E164: "+919876543210", Region: "IN"},
		Account: OTPAccountLookupResult{
			Known:     true,
			ActorID:   actorID,
			ActorType: ActorTypeTenantMember,
			TenantID:  tenantID,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.SessionToken != "native-session-token-0123456789" ||
		len(passwordSeen) < 40 {
		t.Fatalf("result=%#v password_len=%d", result, len(passwordSeen))
	}
}

func TestKratosWidgetSessionIssuerCreatesOnlyAuthorizedCustomerIdentity(t *testing.T) {
	const (
		identityID = "11111111-1111-4111-8111-111111111111"
		flowID     = "44444444-4444-4444-8444-444444444444"
	)
	created := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/admin/identities":
			_, _ = w.Write([]byte(`[]`))
		case r.Method == http.MethodPost && r.URL.Path == "/admin/identities":
			created++
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			metadata := body["metadata_public"].(map[string]any)
			if metadata["zapna_actor_type"] != "customer" {
				t.Fatalf("customer metadata = %#v", metadata)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"` + identityID + `","schema_id":"zapna","state":"active","traits":{"phone":"+919876543210"},"metadata_public":{"zapna_actor_type":"customer"}}`))
		case r.Method == http.MethodPut && r.URL.Path == "/admin/identities/"+identityID:
			_, _ = w.Write([]byte(`{}`))
		case r.Method == http.MethodGet && r.URL.Path == "/self-service/login/api":
			_, _ = w.Write([]byte(`{"id":"` + flowID + `"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/self-service/login":
			_, _ = w.Write([]byte(`{"session_token":"native-session-token-0123456789","session":{"active":true}}`))
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.String())
		}
	}))
	defer server.Close()
	issuer, err := NewKratosWidgetSessionIssuer(KratosWidgetSessionConfig{
		PublicURL:  server.URL,
		AdminURL:   server.URL,
		AdminToken: "admin-token",
		SchemaID:   "zapna",
		PhoneTrait: "phone",
		HTTPClient: server.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = issuer.IssueWidgetIdentitySession(context.Background(), WidgetIdentitySessionRequest{
		Phone:             NormalizedPhone{E164: "+919876543210", Region: "IN"},
		Account:           OTPAccountLookupResult{ActorType: ActorTypeCustomer},
		RegisterIfMissing: true,
	})
	if err != nil || created != 1 {
		t.Fatalf("customer issue err=%v created=%d", err, created)
	}
}

func TestKratosWidgetSessionIssuerDoesNotForwardAdminTokenAcrossRedirects(t *testing.T) {
	secondHopCalls := 0
	secondHop := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		secondHopCalls++
	}))
	defer secondHop.Close()
	firstHop := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", secondHop.URL)
		w.WriteHeader(http.StatusTemporaryRedirect)
	}))
	defer firstHop.Close()

	issuer, err := NewKratosWidgetSessionIssuer(KratosWidgetSessionConfig{
		PublicURL:  firstHop.URL,
		AdminURL:   firstHop.URL,
		AdminToken: "admin-token",
		SchemaID:   "zapna",
		PhoneTrait: "phone",
		HTTPClient: firstHop.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = issuer.IssueWidgetIdentitySession(context.Background(), WidgetIdentitySessionRequest{
		Phone:   NormalizedPhone{E164: "+919876543210", Region: "IN"},
		Account: OTPAccountLookupResult{ActorType: ActorTypeTenantMember},
	})
	if err == nil {
		t.Fatal("redirected Kratos request unexpectedly succeeded")
	}
	if secondHopCalls != 0 {
		t.Fatalf("redirect target calls = %d, want 0", secondHopCalls)
	}
}

func TestDecodeKratosWidgetJSONRejectsOversizedAndTrailingPayloads(t *testing.T) {
	for name, payload := range map[string]string{
		"oversized": strings.Repeat("x", maximumKratosWidgetBodyBytes+1),
		"trailing":  `{"id":"first"}{"id":"second"}`,
	} {
		t.Run(name, func(t *testing.T) {
			var result map[string]any
			if err := decodeKratosWidgetJSON(strings.NewReader(payload), &result); err == nil {
				t.Fatal("unsafe Kratos payload unexpectedly decoded")
			}
		})
	}
}
