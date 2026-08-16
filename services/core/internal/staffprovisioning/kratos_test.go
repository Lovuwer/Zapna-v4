package staffprovisioning

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStaffKratosProvisionerCreatesInactiveBoundIdentity(t *testing.T) {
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
		if metadata["zapna_actor_id"] != testRequestID ||
			metadata["zapna_tenant_id"] != testTenantID ||
			metadata["zapna_store_id"] != testStoreID ||
			metadata["zapna_outlet_id"] != testOutletID ||
			metadata["zapna_staff_role"] != string(RolePicker) {
			t.Fatalf("identity metadata = %#v", metadata)
		}
		if _, exposed := metadata["display_name"]; exposed {
			t.Fatal("display name was copied into public identity metadata")
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": identityID, "state": "inactive", "metadata_public": metadata,
		})
	}))
	defer server.Close()

	provisioner := newTestStaffKratosProvisioner(t, server)
	identity, err := provisioner.Prepare(
		context.Background(),
		testStaffIdentityRequest(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if identity.KratosIdentityID != identityID {
		t.Fatalf("identity = %#v", identity)
	}
}

func TestStaffKratosProvisionerReconcilesExactConflictAndActivates(t *testing.T) {
	const identityID = "10000000-0000-4000-8000-000000000099"
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		switch calls {
		case 1:
			w.WriteHeader(http.StatusConflict)
		case 2:
			if r.Method != http.MethodGet ||
				r.URL.Query().Get("credentials_identifier") != "+919876543210" {
				t.Fatalf("reconcile request = %s %s", r.Method, r.URL.String())
			}
			_ = json.NewEncoder(w).Encode([]map[string]any{{
				"id":              identityID,
				"state":           "inactive",
				"metadata_public": staffIdentityMetadata(testStaffIdentityRequest()),
			}})
		case 3:
			if r.Method != http.MethodPut ||
				r.URL.Path != "/admin/identities/"+identityID {
				t.Fatalf("activate request = %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body["state"] != "active" {
				t.Fatalf("activation body = %#v", body)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": identityID, "state": "active",
				"metadata_public": body["metadata_public"],
			})
		default:
			t.Fatalf("unexpected request %d", calls)
		}
	}))
	defer server.Close()

	provisioner := newTestStaffKratosProvisioner(t, server)
	request := testStaffIdentityRequest()
	identity, err := provisioner.Prepare(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if err := provisioner.Activate(
		context.Background(), identity, request,
	); err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Fatalf("calls = %d", calls)
	}
}

func TestStaffKratosProvisionerRejectsConflictingBindingAndRemotePlaintext(t *testing.T) {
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
	provisioner := newTestStaffKratosProvisioner(t, server)
	if _, err := provisioner.Prepare(
		context.Background(), testStaffIdentityRequest(),
	); !errors.Is(err, ErrIdentityUnavailable) {
		t.Fatalf("conflict error = %v", err)
	}

	_, err := NewKratosProvisioner(KratosConfig{
		AdminURL:   "http://kratos.internal:4434",
		AdminToken: "kratos-admin-test",
		SchemaID:   "zapna-phone",
		PhoneTrait: "phone",
		Client:     http.DefaultClient,
	})
	if !errors.Is(err, ErrIdentityUnavailable) {
		t.Fatalf("remote plaintext error = %v", err)
	}
}

func newTestStaffKratosProvisioner(
	t *testing.T,
	server *httptest.Server,
) *KratosProvisioner {
	t.Helper()
	provisioner, err := NewKratosProvisioner(KratosConfig{
		AdminURL:   server.URL,
		AdminToken: "kratos-admin-test",
		SchemaID:   "zapna-phone",
		PhoneTrait: "phone",
		Client:     server.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return provisioner
}

func testStaffIdentityRequest() IdentityRequest {
	return IdentityRequest{
		ActorID:     testRequestID,
		TenantID:    testTenantID,
		StoreID:     testStoreID,
		OutletID:    testOutletID,
		Role:        RolePicker,
		DisplayName: "Pilot Picker",
		PhoneE164:   "+919876543210",
	}
}
