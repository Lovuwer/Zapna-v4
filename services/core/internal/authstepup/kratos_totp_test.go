package authstepup

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

type sequencedTOTPAuthenticator struct {
	results  []StepUpChallengeAuthResult
	requests []StepUpChallengeAuthRequest
}

func (a *sequencedTOTPAuthenticator) AuthenticateStepUpChallenge(
	_ context.Context,
	request StepUpChallengeAuthRequest,
) (StepUpChallengeAuthResult, error) {
	a.requests = append(a.requests, request)
	if len(a.results) == 0 {
		return StepUpChallengeAuthResult{}, errors.New("unexpected authentication")
	}
	result := a.results[0]
	a.results = a.results[1:]
	return result, nil
}

type fakeTOTPProvider struct {
	rotated string
}

type fakeTOTPAPI struct {
	evidence TOTPEvidenceResponse
}

func (f fakeTOTPAPI) StartEnrollment(context.Context, TOTPRequestContext) (TOTPEnrollmentStartResponse, error) {
	return TOTPEnrollmentStartResponse{}, nil
}

func (f fakeTOTPAPI) ConfirmEnrollment(context.Context, TOTPRequestContext, string, string) (TOTPEnrollmentConfirmResponse, error) {
	return TOTPEnrollmentConfirmResponse{State: "enrolled"}, nil
}

func (f fakeTOTPAPI) CreateEvidence(context.Context, TOTPRequestContext, string, string, string) (TOTPEvidenceResponse, error) {
	return f.evidence, nil
}

func (p fakeTOTPProvider) StartEnrollment(context.Context, string) (TOTPEnrollmentStartResponse, error) {
	return TOTPEnrollmentStartResponse{}, nil
}

func (p fakeTOTPProvider) ConfirmEnrollment(context.Context, string, string, string) error {
	return nil
}

func (p fakeTOTPProvider) ElevateToAAL2(context.Context, string, string) (string, error) {
	return p.rotated, nil
}

func TestKratosTOTPProviderRunsEnrollmentAndAAL2WithoutExposingSession(t *testing.T) {
	const (
		settingsFlow = "11111111-1111-4111-8111-111111111111"
		loginFlow    = "22222222-2222-4222-8222-222222222222"
		sessionToken = "kratos-session-token-with-safe-length-0001"
		rotatedToken = "kratos-session-token-with-safe-length-0002"
	)
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.RequestURI())
		if r.Header.Get("X-Session-Token") != sessionToken {
			t.Fatalf("session header = %q", r.Header.Get("X-Session-Token"))
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/self-service/settings/api":
			_, _ = w.Write([]byte(`{
				"id":"` + settingsFlow + `",
				"expires_at":"2030-01-01T00:05:00Z",
				"ui":{"nodes":[{"attributes":{"id":"totp_secret_key","text":{"context":{"secret":"JBSWY3DPEHPK3PXP"}}}}]}
			}`))
		case r.Method == http.MethodPost && r.URL.Path == "/self-service/settings":
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if r.URL.Query().Get("flow") != settingsFlow || body["method"] != "totp" || body["totp_code"] != "123456" {
				t.Fatalf("settings completion = %#v %s", body, r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"state":"success"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/self-service/login/api":
			if r.URL.Query().Get("aal") != "aal2" || r.URL.Query().Get("refresh") != "true" {
				t.Fatalf("aal query = %q", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"id":"` + loginFlow + `"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/self-service/login":
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if r.URL.Query().Get("flow") != loginFlow || body["method"] != "totp" || body["totp_code"] != "654321" {
				t.Fatalf("aal2 completion = %#v %s", body, r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"session_token":"` + rotatedToken + `"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	provider := KratosTOTPProvider{PublicURL: server.URL, Client: server.Client(), Now: func() time.Time {
		return time.Date(2029, 12, 31, 23, 59, 0, 0, time.UTC)
	}}
	enrollment, err := provider.StartEnrollment(context.Background(), "Bearer "+sessionToken)
	if err != nil {
		t.Fatalf("StartEnrollment: %v", err)
	}
	if enrollment.EnrollmentID != settingsFlow ||
		!strings.HasPrefix(enrollment.ProvisioningURI, "otpauth://totp/") ||
		strings.Contains(enrollment.ProvisioningURI, sessionToken) ||
		enrollment.ExpiresInSeconds != 360 {
		t.Fatalf("enrollment = %#v", enrollment)
	}
	if err := provider.ConfirmEnrollment(context.Background(), "Bearer "+sessionToken, settingsFlow, "123456"); err != nil {
		t.Fatalf("ConfirmEnrollment: %v", err)
	}
	token, err := provider.ElevateToAAL2(context.Background(), "Bearer "+sessionToken, "654321")
	if err != nil {
		t.Fatalf("ElevateToAAL2: %v", err)
	}
	if token != rotatedToken {
		t.Fatalf("rotated token = %q", token)
	}
	if len(calls) != 4 {
		t.Fatalf("calls = %#v", calls)
	}
}

func TestKratosTOTPProviderRejectsRedirectsAndOversizedResponses(t *testing.T) {
	attackerSawSession := false
	attacker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attackerSawSession = r.Header.Get("X-Session-Token") != ""
		w.WriteHeader(http.StatusOK)
	}))
	defer attacker.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, attacker.URL, http.StatusFound)
	}))
	defer redirect.Close()
	provider := KratosTOTPProvider{PublicURL: redirect.URL, Client: redirect.Client()}
	if _, err := provider.StartEnrollment(context.Background(), "Bearer kratos-session-token-with-safe-length-0001"); err == nil {
		t.Fatal("redirect must fail closed")
	}
	if attackerSawSession {
		t.Fatal("redirect leaked the Kratos session header")
	}

	oversized := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"11111111-1111-4111-8111-111111111111","padding":"` + strings.Repeat("x", (1<<20)+1) + `"}`))
	}))
	defer oversized.Close()
	provider = KratosTOTPProvider{PublicURL: oversized.URL, Client: oversized.Client()}
	if _, err := provider.StartEnrollment(context.Background(), "Bearer kratos-session-token-with-safe-length-0001"); err == nil {
		t.Fatal("oversized response must fail closed")
	}
}

func TestTOTPServiceCreatesChallengeBoundEvidenceFromRotatedAAL2Session(t *testing.T) {
	const (
		challengeID = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
		actorID     = "11111111-2222-4333-8444-555555555555"
		tenantID    = "22222222-3333-4444-8555-666666666666"
		deviceID    = "33333333-4444-4555-8666-777777777777"
		sessionID   = "zs_session_1"
		nonce       = "MDEyMzQ1Njc4OWFiY2RlZg"
		rotated     = "kratos-session-token-with-safe-length-0002"
		actionKey   = StepUpActionCommercialConfigurationActivate
		capability  = "commercial.configuration.activate"
		registryVer = 1
	)
	now := time.Date(2030, 1, 1, 0, 0, 30, 0, time.UTC)
	nonceHash, err := ComputeNonceHash(context.Background(), nonceTestPepperProvider(), challengeID, nonce)
	if err != nil {
		t.Fatal(err)
	}
	authContext := AuthContext{
		ActorID:         actorID,
		ActorType:       ActorTypeTenantMember,
		TenantID:        tenantID,
		SessionID:       sessionID,
		DeviceBindingID: deviceID,
		Capabilities: CapabilitySnapshot{
			ActorID:      actorID,
			ActorType:    ActorTypeTenantMember,
			TenantID:     tenantID,
			Capabilities: []string{operatorOwnerCapability, capability},
			Version:      "test",
		},
	}
	allowed := allowAuthorization(AuditEventIdentityAdapterValidated, nil)
	authenticator := &sequencedTOTPAuthenticator{results: []StepUpChallengeAuthResult{
		{
			Context:  authContext,
			Evidence: KratosEvidence{AuthenticatedAt: now.Add(-time.Minute), ActiveMethods: []ProofMethod{ProofMethodPassword}},
			Decision: allowed,
		},
		{
			Context:  authContext,
			Evidence: KratosEvidence{AuthenticatedAt: now, ExpiresAt: now.Add(time.Hour), ActiveMethods: []ProofMethod{ProofMethodPassword, ProofMethodTOTP}},
			Decision: allowed,
		},
	}}
	store := &fakeChallengeStore{records: []StepUpChallengeRecord{{
		ID:                 challengeID,
		ActionKey:          actionKey,
		Capability:         capability,
		RegistryVersion:    registryVer,
		TenantID:           tenantID,
		ActorID:            actorID,
		SessionID:          sessionID,
		DeviceBindingID:    deviceID,
		ChallengeNonceHash: nonceHash.Value,
		Status:             ChallengeStatusProofPending,
		CreatedAt:          now.Add(-time.Minute),
		ExpiresAt:          now.Add(time.Minute),
	}}}
	challenges := &StepUpChallengeService{
		Authenticator: authenticator,
		Store:         store,
		Registry: fakeChallengeRegistry{
			action: StepUpAction{
				ActionKey:         actionKey,
				OwnerSpecID:       "V2-039",
				Capability:        capability,
				AllowedActorTypes: []ActorType{ActorTypeTenantMember},
				ProofPolicy:       ProofPolicyStaffTOTPOrWebAuthn,
				TTLSeconds:        300,
				TargetBinding:     TargetBindingResource,
				TwoPersonPolicy:   TwoPersonPolicyNotRequired,
				RoutePatterns:     []string{"POST /v1/operator/commercial-configuration/activations"},
				AuditEvent:        string(EventAuthStepUpChallengeCreated),
				Enabled:           true,
				EnforcementMode:   EnforcementModeEnforce,
				RegistryVersion:   registryVer,
			},
			decision: allowed,
		},
		PepperProvider: nonceTestPepperProvider(),
		Now:            func() time.Time { return now },
	}
	service := &TOTPService{Challenges: challenges, Provider: fakeTOTPProvider{rotated: rotated}}
	response, err := service.CreateEvidence(context.Background(), TOTPRequestContext{
		Method:             http.MethodPost,
		Path:               "/v1/auth/step-up/challenges/" + challengeID + "/totp-evidence",
		RequestID:          "44444444-5555-4666-8777-888888888888",
		IdempotencyKey:     "55555555-6666-4777-8888-999999999999",
		RawSessionEvidence: "Bearer original-session-token-with-safe-length-0001",
		DeviceBindingProof: "v1:" + deviceID + ":abcdefghijklmnopqrstuvwxyzABCDEF",
	}, challengeID, nonce, "654321")
	if err != nil {
		t.Fatalf("CreateEvidence: %v", err)
	}
	if response.ProofMethod != string(ProofMethodTOTP) || response.ProofEvidenceRef == "" || response.RotatedSession != rotated {
		t.Fatalf("response = %#v", response)
	}
	if len(authenticator.requests) != 2 ||
		authenticator.requests[0].IdempotencyKey == authenticator.requests[1].IdempotencyKey {
		t.Fatalf("rotated session authentication must use a distinct idempotency key: %#v", authenticator.requests)
	}
	encoded, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), rotated) {
		t.Fatal("rotated session leaked into JSON")
	}
}

func TestTOTPHTTPHandlerRotatesSecureCookieWithoutReturningSession(t *testing.T) {
	const rotated = "kratos-session-token-with-safe-length-0002"
	handler := NewTOTPHTTPHandler(fakeTOTPAPI{evidence: TOTPEvidenceResponse{
		ProofMethod:             string(ProofMethodTOTP),
		ProofEvidenceRef:        "hmac-sha256:opaque-evidence-reference",
		RotatedSession:          rotated,
		RotatedSessionExpiresAt: time.Now().UTC().Add(time.Hour),
	}})
	router := chi.NewRouter()
	router.Post("/v1/auth/step-up/challenges/{challenge_id}/totp-evidence", handler.CreateEvidence)
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/auth/step-up/challenges/aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee/totp-evidence",
		strings.NewReader(`{"challenge_nonce":"MDEyMzQ1Njc4OWFiY2RlZg","totp_code":"654321"}`),
	)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "55555555-6666-4777-8888-999999999999")
	request.Header.Set("X-Device-Binding-Proof", "v1:33333333-4444-4555-8666-777777777777:abcdefghijklmnopqrstuvwxyzABCDEF")
	request.AddCookie(&http.Cookie{Name: "zapna_kratos_session", Value: "original-session-token-with-safe-length-0001"})
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
	}
	cookies := response.Result().Cookies()
	if len(cookies) != 1 ||
		cookies[0].Name != "zapna_kratos_session" ||
		cookies[0].Value != rotated ||
		!cookies[0].HttpOnly ||
		!cookies[0].Secure ||
		cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookies = %#v", cookies)
	}
	if strings.Contains(response.Body.String(), rotated) || strings.Contains(response.Body.String(), "654321") {
		t.Fatalf("response leaked sensitive value: %s", response.Body.String())
	}
}
