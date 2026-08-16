package owneronboarding

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestKratosIdentityProvisionerCreatesBoundIdentity(t *testing.T) {
	const identityID = "10000000-0000-4000-8000-000000000099"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/admin/identities" {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer kratos-admin-test" {
			t.Fatal("admin bearer missing")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		traits := body["traits"].(map[string]any)
		if traits["phone"] != "+919876543210" ||
			body["schema_id"] != "zapna-phone" ||
			body["state"] != "inactive" {
			t.Fatalf("identity body = %#v", body)
		}
		metadata := body["metadata_public"].(map[string]any)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":              identityID,
			"state":           "inactive",
			"metadata_public": metadata,
		})
	}))
	defer server.Close()

	provisioner, err := NewKratosIdentityProvisioner(KratosIdentityConfig{
		AdminURL:   server.URL,
		AdminToken: "kratos-admin-test",
		SchemaID:   "zapna-phone",
		PhoneTrait: "phone",
		Client:     server.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := provisioner.ProvisionInitialOwnerIdentity(
		context.Background(),
		validInitialOwnerIdentityRequest(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.KratosIdentityID != identityID {
		t.Fatalf("identity = %#v", result)
	}
}

func TestKratosIdentityProvisionerActivatesOnlyTheCommittedBinding(t *testing.T) {
	const identityID = "10000000-0000-4000-8000-000000000099"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/admin/identities/"+identityID {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["state"] != "active" || body["schema_id"] != "zapna-phone" {
			t.Fatalf("activation body = %#v", body)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":              identityID,
			"state":           "active",
			"metadata_public": body["metadata_public"],
		})
	}))
	defer server.Close()
	provisioner, err := NewKratosIdentityProvisioner(KratosIdentityConfig{
		AdminURL: server.URL, AdminToken: "kratos-admin-test",
		SchemaID: "zapna-phone", PhoneTrait: "phone", Client: server.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := provisioner.ActivateInitialOwnerIdentity(
		context.Background(),
		InitialOwnerIdentity{KratosIdentityID: identityID},
		validInitialOwnerIdentityRequest(),
	); err != nil {
		t.Fatal(err)
	}
}

func TestKratosIdentityProvisionerReconcilesExactConflict(t *testing.T) {
	const identityID = "10000000-0000-4000-8000-000000000099"
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(http.StatusConflict)
			return
		}
		if r.Method != http.MethodGet ||
			r.URL.Query().Get("credentials_identifier") != "+919876543210" {
			t.Fatalf("reconcile request = %s %s", r.Method, r.URL.String())
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{{
			"id": identityID,
			"metadata_public": map[string]any{
				"zapna_actor_id":          "10000000-0000-4000-8000-000000000011",
				"zapna_tenant_id":         "10000000-0000-4000-8000-000000000012",
				"zapna_store_id":          "10000000-0000-4000-8000-000000000013",
				"zapna_signup_attempt_id": "10000000-0000-4000-8000-000000000010",
			},
		}})
	}))
	defer server.Close()
	provisioner, err := NewKratosIdentityProvisioner(KratosIdentityConfig{
		AdminURL: server.URL, AdminToken: "kratos-admin-test",
		SchemaID: "zapna-phone", PhoneTrait: "phone", Client: server.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := provisioner.ProvisionInitialOwnerIdentity(
		context.Background(),
		validInitialOwnerIdentityRequest(),
	)
	if err != nil || result.KratosIdentityID != identityID || calls != 2 {
		t.Fatalf("result=%#v calls=%d err=%v", result, calls, err)
	}
}

func TestKratosIdentityProvisionerRejectsConflictingBindingWithoutLeak(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusConflict)
			return
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{{
			"id": "10000000-0000-4000-8000-000000000099",
			"metadata_public": map[string]any{
				"zapna_actor_id": "different-actor",
			},
		}})
	}))
	defer server.Close()
	provisioner, err := NewKratosIdentityProvisioner(KratosIdentityConfig{
		AdminURL: server.URL, AdminToken: "kratos-admin-test",
		SchemaID: "zapna-phone", PhoneTrait: "phone", Client: server.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = provisioner.ProvisionInitialOwnerIdentity(
		context.Background(),
		validInitialOwnerIdentityRequest(),
	)
	if err == nil || !strings.Contains(err.Error(), ErrSignupIdentity.Error()) {
		t.Fatalf("error = %v", err)
	}
	if strings.Contains(err.Error(), "+919876543210") {
		t.Fatal("identity error exposed phone")
	}
}

func TestKratosIdentityProvisionerRejectsPlaintextRemoteAdminURL(t *testing.T) {
	_, err := NewKratosIdentityProvisioner(KratosIdentityConfig{
		AdminURL: "http://kratos.internal:4434", AdminToken: "kratos-admin-test",
		SchemaID: "zapna-phone", PhoneTrait: "phone", Client: http.DefaultClient,
	})
	if !errors.Is(err, ErrSignupIdentity) {
		t.Fatalf("error = %v", err)
	}
}

func validInitialOwnerIdentityRequest() InitialOwnerIdentityRequest {
	return InitialOwnerIdentityRequest{
		OwnerPhoneE164:  "+919876543210",
		SignupAttemptID: "10000000-0000-4000-8000-000000000010",
		OwnerActorID:    "10000000-0000-4000-8000-000000000011",
		TenantID:        "10000000-0000-4000-8000-000000000012",
		StoreID:         "10000000-0000-4000-8000-000000000013",
	}
}
