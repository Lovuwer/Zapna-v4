package authstepup

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestKratosHTTPResolverExtractsDeviceIDFromOpaqueProof(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sessions/whoami" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "kratos-session-026",
			"active": true,
			"expires_at": "2026-06-30T12:30:00Z",
			"authenticated_at": "2026-06-30T12:00:00Z",
			"authenticator_assurance_level": "aal2",
			"authentication_methods": [{"method": "password", "completed_at": "2026-06-30T12:00:00Z"}],
			"identity": {"id": "kratos-identity-026", "state": "active"}
		}`))
	}))
	defer server.Close()

	resolver := KratosHTTPSessionResolver{PublicURL: server.URL, Client: server.Client()}
	resolved, err := resolver.ResolveSessionEvidence(context.Background(), SessionEvidenceRequest{
		RawSessionEvidence: "Bearer kratos-session-proof",
		DeviceBindingProof: "v1:33333333-3333-4333-8333-333333333333:test-device-secret-026",
	})
	if err != nil {
		t.Fatalf("ResolveSessionEvidence: %v", err)
	}
	if resolved.DeviceBindingID != "33333333-3333-4333-8333-333333333333" || resolved.Evidence.AuthTime.IsZero() {
		t.Fatalf("resolved evidence = %#v", resolved)
	}
}

func TestKratosHTTPResolverUsesTrustedMetadataWhenProofIsAbsent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sessions/whoami" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "kratos-session-026",
			"active": true,
			"expires_at": "2026-06-30T12:30:00Z",
			"authenticated_at": "2026-06-30T12:00:00Z",
			"authenticator_assurance_level": "aal2",
			"authentication_methods": [{"method": "password", "completed_at": "2026-06-30T12:00:00Z"}],
			"metadata_public": {
				"zapna": {
					"device_binding_id": "33333333-3333-4333-8333-333333333333",
					"tenant_id": "22222222-2222-4222-8222-222222222222"
				}
			},
			"identity": {"id": "kratos-identity-026", "state": "active"}
		}`))
	}))
	defer server.Close()

	resolver := KratosHTTPSessionResolver{PublicURL: server.URL, Client: server.Client()}
	resolved, err := resolver.ResolveSessionEvidence(context.Background(), SessionEvidenceRequest{
		RawSessionEvidence: "Bearer kratos-session-proof",
		Operation:          "logout",
	})
	if err != nil {
		t.Fatalf("ResolveSessionEvidence: %v", err)
	}
	if resolved.DeviceBindingID != "33333333-3333-4333-8333-333333333333" || resolved.TenantID != "22222222-2222-4222-8222-222222222222" {
		t.Fatalf("resolved context = %#v", resolved)
	}
}

func TestKratosHTTPResolverUsesConfiguredPilotTenantForCustomerIdentity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "kratos-session-026",
			"active": true,
			"expires_at": "2026-06-30T12:30:00Z",
			"authenticated_at": "2026-06-30T12:00:00Z",
			"authenticator_assurance_level": "aal1",
			"authentication_methods": [{"method": "password", "completed_at": "2026-06-30T12:00:00Z"}],
			"identity": {
				"id": "kratos-identity-026",
				"state": "active",
				"metadata_public": {"zapna_actor_type": "customer"}
			}
		}`))
	}))
	defer server.Close()

	resolver := KratosHTTPSessionResolver{
		PublicURL:        server.URL,
		Client:           server.Client(),
		CustomerTenantID: "22222222-2222-4222-8222-222222222222",
	}
	resolved, err := resolver.ResolveSessionEvidence(context.Background(), SessionEvidenceRequest{
		RawSessionEvidence: "Bearer kratos-session-proof",
		DeviceBindingProof: "v1:33333333-3333-4333-8333-333333333333:test-device-secret-026",
	})
	if err != nil {
		t.Fatalf("ResolveSessionEvidence: %v", err)
	}
	if resolved.TenantID != "22222222-2222-4222-8222-222222222222" {
		t.Fatalf("resolved tenant = %q", resolved.TenantID)
	}
}

func TestKratosHTTPResolverDoesNotApplyCustomerTenantToAnotherActorType(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "kratos-session-026",
			"active": true,
			"expires_at": "2026-06-30T12:30:00Z",
			"authenticated_at": "2026-06-30T12:00:00Z",
			"authenticator_assurance_level": "aal1",
			"authentication_methods": [{"method": "password", "completed_at": "2026-06-30T12:00:00Z"}],
			"identity": {
				"id": "kratos-identity-026",
				"state": "active",
				"metadata_public": {"zapna_actor_type": "tenant_member"}
			}
		}`))
	}))
	defer server.Close()

	resolver := KratosHTTPSessionResolver{
		PublicURL:        server.URL,
		Client:           server.Client(),
		CustomerTenantID: "22222222-2222-4222-8222-222222222222",
	}
	resolved, err := resolver.ResolveSessionEvidence(context.Background(), SessionEvidenceRequest{
		RawSessionEvidence: "Bearer kratos-session-proof",
		DeviceBindingProof: "v1:33333333-3333-4333-8333-333333333333:test-device-secret-026",
	})
	if err != nil {
		t.Fatalf("ResolveSessionEvidence: %v", err)
	}
	if resolved.TenantID != "" {
		t.Fatalf("resolved tenant = %q, want empty", resolved.TenantID)
	}
}

func TestKratosHTTPResolverRejectsProofMetadataMismatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "kratos-session-026",
			"active": true,
			"expires_at": "2026-06-30T12:30:00Z",
			"authenticated_at": "2026-06-30T12:00:00Z",
			"authenticator_assurance_level": "aal2",
			"authentication_methods": [{"method": "password", "completed_at": "2026-06-30T12:00:00Z"}],
			"metadata_public": {"device_binding_id": "44444444-4444-4444-8444-444444444444"},
			"identity": {"id": "kratos-identity-026", "state": "active"}
		}`))
	}))
	defer server.Close()

	resolver := KratosHTTPSessionResolver{PublicURL: server.URL, Client: server.Client()}
	_, err := resolver.ResolveSessionEvidence(context.Background(), SessionEvidenceRequest{
		RawSessionEvidence: "Bearer kratos-session-proof",
		DeviceBindingProof: "v1:33333333-3333-4333-8333-333333333333:test-device-secret-026",
	})
	if problem := SessionProblemFromError(err); problem.Code != "auth.device_binding_failed" || !strings.Contains(err.Error(), "device binding proof mismatch") {
		t.Fatalf("problem=%#v err=%v", problem, err)
	}
}

func TestKratosHTTPResolverRejectsMalformedDeviceProof(t *testing.T) {
	resolver := KratosHTTPSessionResolver{PublicURL: "https://kratos-public.example.test", Client: &http.Client{Timeout: time.Nanosecond}}
	_, err := resolver.ResolveSessionEvidence(context.Background(), SessionEvidenceRequest{
		RawSessionEvidence: "Bearer kratos-session-proof",
		DeviceBindingProof: "33333333-3333-4333-8333-333333333333",
	})
	if problem := SessionProblemFromError(err); problem.Code != "auth.device_binding_failed" || !strings.Contains(err.Error(), "device binding proof invalid") {
		t.Fatalf("problem=%#v err=%v", problem, err)
	}
}

func TestKratosHTTPRevokerRevokesOwnActorSessionsByIdentity(t *testing.T) {
	var sawRequest bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawRequest = true
		if r.Method != http.MethodDelete {
			t.Fatalf("method = %s, want DELETE", r.Method)
		}
		if r.URL.EscapedPath() != "/admin/identities/kratos-identity-026/sessions" {
			t.Fatalf("path = %s, want identity session revocation path", r.URL.EscapedPath())
		}
		if r.Header.Get("Authorization") != "Bearer admin-token" {
			t.Fatalf("authorization header = %q", r.Header.Get("Authorization"))
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	revoker := KratosHTTPSessionRevoker{
		AdminURL:    server.URL,
		AdminBearer: "admin-token",
		Client:      server.Client(),
	}
	err := revoker.RevokeActorSessions(context.Background(), KratosActorSessionRevocation{
		Actor: ActorBinding{
			ActorID:   testSessionActorID,
			ActorType: ActorTypeCustomer,
		},
		CurrentEvidence: KratosEvidence{KratosIdentityID: "kratos-identity-026"},
		TargetActorID:   testSessionActorID,
		Scope:           LogoutAllScopeOwnActor,
	})
	if err != nil {
		t.Fatalf("RevokeActorSessions error = %v", err)
	}
	if !sawRequest {
		t.Fatalf("expected Kratos admin revocation request")
	}
}

func TestKratosHTTPRevokerRevokesTargetActorSessionsByAuthoritativeMetadata(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.EscapedPath())
		if r.Header.Get("Authorization") != "Bearer admin-token" {
			t.Fatalf("authorization header = %q", r.Header.Get("Authorization"))
		}
		switch r.Method + " " + r.URL.EscapedPath() {
		case "GET /admin/sessions":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[
				{
					"id": "kratos-target-session-a",
					"active": true,
					"expires_at": "2026-06-30T12:30:00Z",
					"authenticated_at": "2026-06-30T12:00:00Z",
					"authenticator_assurance_level": "aal2",
					"authentication_methods": [{"method": "password", "completed_at": "2026-06-30T12:00:00Z"}],
					"metadata_public": {
						"zapna": {
							"actor_id": "55555555-5555-4555-8555-555555555555",
							"tenant_id": "77777777-7777-4777-8777-777777777777",
							"device_binding_id": "88888888-8888-4888-8888-888888888888"
						}
					},
					"identity": {"id": "target-identity-a", "state": "active"}
				},
				{
					"id": "kratos-other-actor-session",
					"active": true,
					"expires_at": "2026-06-30T12:30:00Z",
					"authenticated_at": "2026-06-30T12:00:00Z",
					"authenticator_assurance_level": "aal2",
					"authentication_methods": [{"method": "password", "completed_at": "2026-06-30T12:00:00Z"}],
					"metadata_public": {
						"zapna": {
							"actor_id": "11111111-1111-4111-8111-111111111111",
							"tenant_id": "77777777-7777-4777-8777-777777777777",
							"device_binding_id": "33333333-3333-4333-8333-333333333333"
						}
					},
					"identity": {"id": "support-identity", "state": "active"}
				},
				{
					"id": "kratos-target-other-tenant",
					"active": true,
					"expires_at": "2026-06-30T12:30:00Z",
					"authenticated_at": "2026-06-30T12:00:00Z",
					"authenticator_assurance_level": "aal2",
					"authentication_methods": [{"method": "password", "completed_at": "2026-06-30T12:00:00Z"}],
					"metadata_public": {
						"zapna": {
							"actor_id": "55555555-5555-4555-8555-555555555555",
							"tenant_id": "99999999-9999-4999-8999-999999999999",
							"device_binding_id": "99999999-9999-4999-8999-999999999999"
						}
					},
					"identity": {"id": "target-identity-b", "state": "active"}
				},
				{
					"id": "kratos-target-revoked",
					"active": false,
					"expires_at": "2026-06-30T12:30:00Z",
					"authenticated_at": "2026-06-30T12:00:00Z",
					"authenticator_assurance_level": "aal2",
					"authentication_methods": [{"method": "password", "completed_at": "2026-06-30T12:00:00Z"}],
					"metadata_public": {
						"zapna": {
							"actor_id": "22222222-2222-4222-8222-222222222222",
							"tenant_id": "77777777-7777-4777-8777-777777777777",
							"device_binding_id": "44444444-4444-4444-8444-444444444444"
						}
					},
					"identity": {"id": "target-identity-c", "state": "active"}
				}
			]`))
		case "DELETE /admin/sessions/kratos-target-session-a":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.EscapedPath())
		}
	}))
	defer server.Close()

	revoker := KratosHTTPSessionRevoker{
		AdminURL:    server.URL,
		AdminBearer: "admin-token",
		Client:      server.Client(),
	}
	err := revoker.RevokeActorSessions(context.Background(), KratosActorSessionRevocation{
		Actor: ActorBinding{
			ActorID:   testSessionActorID,
			ActorType: ActorTypePlatformMember,
		},
		CurrentEvidence: KratosEvidence{KratosIdentityID: "support-identity"},
		TargetActorID:   testTargetActorID,
		TenantID:        testTargetTenantID,
		CaseID:          testSupportCaseID,
		ActionKey:       StepUpActionSessionRevokeAny,
		Scope:           LogoutAllScopeTargetActor,
	})
	if err != nil {
		t.Fatalf("RevokeActorSessions target actor error = %v", err)
	}
	if strings.Join(requests, "\n") != "GET /admin/sessions\nDELETE /admin/sessions/kratos-target-session-a" {
		t.Fatalf("requests = %#v", requests)
	}
}

func TestKratosHTTPRevokerKeepsTargetActorRevocationFailClosedWithoutActorMetadata(t *testing.T) {
	var deleteCalled bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.EscapedPath() {
		case "GET /admin/sessions":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[
				{
					"id": "kratos-unmapped-session",
					"active": true,
					"expires_at": "2026-06-30T12:30:00Z",
					"authenticated_at": "2026-06-30T12:00:00Z",
					"authenticator_assurance_level": "aal2",
					"authentication_methods": [{"method": "password", "completed_at": "2026-06-30T12:00:00Z"}],
					"metadata_public": {
						"zapna": {
							"tenant_id": "77777777-7777-4777-8777-777777777777",
							"device_binding_id": "88888888-8888-4888-8888-888888888888"
						}
					},
					"identity": {"id": "target-identity-a", "state": "active"}
				}
			]`))
		case "DELETE /admin/sessions/kratos-unmapped-session":
			deleteCalled = true
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.EscapedPath())
		}
	}))
	defer server.Close()

	revoker := KratosHTTPSessionRevoker{
		AdminURL: server.URL,
		Client:   server.Client(),
	}
	err := revoker.RevokeActorSessions(context.Background(), KratosActorSessionRevocation{
		Actor: ActorBinding{
			ActorID:   testSessionActorID,
			ActorType: ActorTypePlatformMember,
		},
		CurrentEvidence: KratosEvidence{KratosIdentityID: "support-identity"},
		TargetActorID:   testTargetActorID,
		TenantID:        testTargetTenantID,
		CaseID:          testSupportCaseID,
		ActionKey:       StepUpActionSessionRevokeAny,
		Scope:           LogoutAllScopeTargetActor,
	})
	if problem := SessionProblemFromError(err); problem.Code != CodeIdentityAdapterUnavailable {
		t.Fatalf("problem = %#v, err=%v", problem, err)
	}
	if deleteCalled {
		t.Fatalf("target actor revocation deleted an unmapped Kratos session")
	}
}

func TestKratosHTTPRevokerRevokesOwnNonCurrentSessionByAuthoritativeMetadata(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.EscapedPath())
		if r.Header.Get("Authorization") != "Bearer admin-token" {
			t.Fatalf("authorization header = %q", r.Header.Get("Authorization"))
		}
		switch r.Method + " " + r.URL.EscapedPath() {
		case "GET /admin/identities/kratos-identity-026/sessions":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[
				{
					"id": "kratos-other-session-026",
					"active": true,
					"expires_at": "2026-06-30T12:30:00Z",
					"authenticated_at": "2026-06-30T12:00:00Z",
					"authenticator_assurance_level": "aal2",
					"authentication_methods": [{"method": "password", "completed_at": "2026-06-30T12:00:00Z"}],
					"metadata_public": {
						"zapna": {
							"device_binding_id": "44444444-4444-4444-8444-444444444444",
							"tenant_id": "22222222-2222-4222-8222-222222222222"
						}
					},
					"identity": {"id": "kratos-identity-026", "state": "active"}
				}
			]`))
		case "DELETE /admin/sessions/kratos-other-session-026":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.EscapedPath())
		}
	}))
	defer server.Close()

	revoker := KratosHTTPSessionRevoker{
		AdminURL:    server.URL,
		AdminBearer: "admin-token",
		Client:      server.Client(),
	}
	err := revoker.RevokeSession(context.Background(), KratosSessionRevocation{
		Context: AuthContext{
			ActorID:         testSessionActorID,
			TenantID:        testSessionTenantID,
			SessionID:       testSessionZapnaID,
			DeviceBindingID: testSessionDeviceID,
		},
		CurrentEvidence: KratosEvidence{KratosIdentityID: "kratos-identity-026", RawKratosSessionID: "kratos-current-session-026"},
		Session:         testSessionRecord(testSessionActorID, testSessionTenantID, "44444444-4444-4444-8444-444444444444", "active", time.Now().UTC(), false),
		TenantID:        testSessionTenantID,
	})
	if err != nil {
		t.Fatalf("RevokeSession non-current own error = %v", err)
	}
	if strings.Join(requests, "\n") != "GET /admin/identities/kratos-identity-026/sessions\nDELETE /admin/sessions/kratos-other-session-026" {
		t.Fatalf("requests = %#v", requests)
	}
}

func TestKratosHTTPRevokerRevokesSupportCaseSessionByAuthoritativeMetadata(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.EscapedPath())
		if r.Header.Get("Authorization") != "Bearer admin-token" {
			t.Fatalf("authorization header = %q", r.Header.Get("Authorization"))
		}
		switch r.Method + " " + r.URL.EscapedPath() {
		case "GET /admin/sessions":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[
				{
					"id": "kratos-target-session-026",
					"active": true,
					"expires_at": "2026-06-30T12:30:00Z",
					"authenticated_at": "2026-06-30T12:00:00Z",
					"authenticator_assurance_level": "aal2",
					"authentication_methods": [{"method": "password", "completed_at": "2026-06-30T12:00:00Z"}],
					"metadata_public": {
						"zapna": {
							"device_binding_id": "88888888-8888-4888-8888-888888888888",
							"tenant_id": "77777777-7777-4777-8777-777777777777"
						}
					},
					"identity": {"id": "target-identity-026", "state": "active"}
				}
			]`))
		case "DELETE /admin/sessions/kratos-target-session-026":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.EscapedPath())
		}
	}))
	defer server.Close()

	revoker := KratosHTTPSessionRevoker{
		AdminURL:    server.URL,
		AdminBearer: "admin-token",
		Client:      server.Client(),
	}
	err := revoker.RevokeSession(context.Background(), KratosSessionRevocation{
		Context: AuthContext{
			ActorID:         testSessionActorID,
			ActorType:       ActorTypePlatformMember,
			SessionID:       testSessionZapnaID,
			DeviceBindingID: testSessionDeviceID,
		},
		CurrentEvidence: KratosEvidence{KratosIdentityID: "support-identity-026", RawKratosSessionID: "support-session-026"},
		Session:         testSessionRecord(testTargetActorID, testTargetTenantID, "88888888-8888-4888-8888-888888888888", "active", time.Now().UTC(), false),
		TenantID:        testTargetTenantID,
		CaseID:          testSupportCaseID,
		ActionKey:       StepUpActionSessionRevokeAny,
	})
	if err != nil {
		t.Fatalf("RevokeSession support target error = %v", err)
	}
	if strings.Join(requests, "\n") != "GET /admin/sessions\nDELETE /admin/sessions/kratos-target-session-026" {
		t.Fatalf("requests = %#v", requests)
	}
}
