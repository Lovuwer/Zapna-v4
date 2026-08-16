package main

import (
	"context"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/buildinfo"
	"github.com/zapna/core/internal/catalog"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/httpserver"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/jobs"
	"github.com/zapna/core/internal/mapping"
	"github.com/zapna/core/internal/sourcetruth"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestNewHTTPServerSetsTimeouts(t *testing.T) {
	server := newHTTPServer(":0", http.NewServeMux())

	if server.ReadHeaderTimeout == 0 {
		t.Fatalf("ReadHeaderTimeout must be set")
	}
	if server.ReadTimeout == 0 {
		t.Fatalf("ReadTimeout must be set")
	}
	if server.WriteTimeout == 0 {
		t.Fatalf("WriteTimeout must be set")
	}
	if server.IdleTimeout == 0 {
		t.Fatalf("IdleTimeout must be set")
	}
}

func TestRuntimeConfigLoadsAllowlistedFileSecrets(t *testing.T) {
	env := readyProductionEnv()
	temporary := t.TempDir()
	writeSecret := func(name string, value string) string {
		t.Helper()
		path := filepath.Join(temporary, name)
		if err := os.WriteFile(path, []byte(value+"\n"), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		return path
	}

	jwks := env[stepUpJWKSPublicKeysEnv]
	signingKey := env[stepUpSigningKeyEnv]
	delete(env, stepUpJWKSPublicKeysEnv)
	delete(env, stepUpSigningKeyEnv)
	env[stepUpJWKSPublicKeysEnv+"_FILE"] = writeSecret("step-up-jwks.json", jwks)
	env[stepUpSigningKeyEnv+"_FILE"] = writeSecret("step-up-signing.json", signingKey)
	env["ZAPNA_CORE_GOOGLE_MAPS_API_KEY_FILE"] = writeSecret("google-maps", "google-provider-key")
	delete(env, "ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET")
	env["ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET_FILE"] = writeSecret(
		"catalog-read-cursor",
		"catalog-read-cursor-secret-with-enough-entropy",
	)
	env["ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET_FILE"] = writeSecret("auth-reference", strings.Repeat("h", 32))
	env["ZAPNA_CORE_KRATOS_ADMIN_BEARER_TOKEN_FILE"] = writeSecret("kratos-admin", "kratos-admin-token")

	config, err := loadRuntimeConfig(
		[]string{"--environment=production", "--listener=public", "--addr=:0"},
		env.lookup,
	)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	if config.GoogleMapsAPIKey != "google-provider-key" ||
		config.CatalogReadCursorSecret != "catalog-read-cursor-secret-with-enough-entropy" ||
		config.AuthReferenceHMACSecret != strings.Repeat("h", 32) ||
		config.KratosAdminBearerToken != "kratos-admin-token" ||
		config.StepUpJWKSProvider == nil || !config.StepUpSigningKeyConfigured {
		t.Fatal("allowlisted file-backed runtime configuration was not loaded")
	}

	t.Run("rejects direct and file-backed ambiguity", func(t *testing.T) {
		ambiguous := readyProductionEnv()
		ambiguous["ZAPNA_CORE_GOOGLE_MAPS_API_KEY"] = "direct-provider-key"
		ambiguous["ZAPNA_CORE_GOOGLE_MAPS_API_KEY_FILE"] = writeSecret("ambiguous-google-maps", "file-provider-key")
		_, err := loadRuntimeConfig(nil, ambiguous.lookup)
		if err == nil || !strings.Contains(err.Error(), "mutually exclusive") {
			t.Fatalf("load runtime config error = %v, want mutually exclusive", err)
		}
		if strings.Contains(err.Error(), "direct-provider-key") || strings.Contains(err.Error(), "file-provider-key") {
			t.Fatal("runtime configuration error leaked secret material")
		}
	})

	t.Run("rejects relative paths", func(t *testing.T) {
		relative := readyProductionEnv()
		relative["ZAPNA_CORE_GOOGLE_MAPS_API_KEY_FILE"] = "relative-secret"
		if _, err := loadRuntimeConfig(nil, relative.lookup); err == nil ||
			!strings.Contains(err.Error(), "unavailable or invalid") {
			t.Fatalf("load runtime config error = %v, want invalid file", err)
		}
	})
}

func TestPilotAuthorityModesAreExplicitAndNarrow(t *testing.T) {
	base := runtimeConfig{
		Environment:                   api.EnvironmentLocal,
		Listener:                      api.ListenerPublic,
		Addr:                          ":8080",
		PublicAddr:                    ":8080",
		InternalAddr:                  ":8443",
		CompatibilityTelemetryBackend: "transient",
		OperatorStepUpMode:            operatorStepUpModeTOTP,
		CatalogApprovalMode:           catalogApprovalModeTwoPerson,
		ReadHeaderTimeout:             time.Second,
		ReadTimeout:                   time.Second,
		WriteTimeout:                  time.Second,
		IdleTimeout:                   time.Second,
		ShutdownTimeout:               time.Second,
	}
	if err := validateRuntimeConfig(base); err != nil {
		t.Fatalf("strict runtime config: %v", err)
	}
	if policy := productionProtectedRoutePilotPolicy(base); policy != nil {
		t.Fatalf("strict runtime unexpectedly installed pilot policy: %#v", policy)
	}

	pilot := base
	pilot.OperatorStepUpMode = operatorStepUpModeRecentSession
	pilot.CatalogApprovalMode = catalogApprovalModeOwner
	if err := validateRuntimeConfig(pilot); err != nil {
		t.Fatalf("pilot runtime config: %v", err)
	}
	policy := productionProtectedRoutePilotPolicy(pilot)
	if policy == nil || policy.RecentSessionMaxAge != pilotRecentSessionMaxAge {
		t.Fatalf("pilot policy = %#v", policy)
	}
	for _, action := range []string{
		authstepup.StepUpActionCatalogImportApply,
		authstepup.StepUpActionCatalogImportApprove,
		authstepup.StepUpActionCommercialConfigurationActivate,
		authstepup.StepUpActionMappingProfileActivate,
	} {
		if _, ok := policy.RecentSessionActions[action]; !ok {
			t.Fatalf("pilot recent-session action %q missing", action)
		}
	}
	if _, ok := policy.OwnerApprovalActions[authstepup.StepUpActionCatalogImportApprove]; !ok {
		t.Fatal("owner catalog approval action missing")
	}
	if len(policy.OwnerApprovalActions) != 1 {
		t.Fatalf("owner approval actions = %#v, want only catalog approval", policy.OwnerApprovalActions)
	}

	for _, invalid := range []runtimeConfig{
		func() runtimeConfig {
			value := base
			value.OperatorStepUpMode = "disabled"
			return value
		}(),
		func() runtimeConfig {
			value := base
			value.CatalogApprovalMode = "anyone"
			return value
		}(),
	} {
		if err := validateRuntimeConfig(invalid); err == nil {
			t.Fatalf("invalid pilot config accepted: %#v", invalid)
		}
	}
}

func TestKratosRuntimeHTTPClientPinsCAAndRejectsRedirects(t *testing.T) {
	targetCalls := 0
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		targetCalls++
		w.WriteHeader(http.StatusNoContent)
	}))
	defer target.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	defer redirect.Close()

	client, err := newKratosRuntimeHTTPClient(runtimeConfig{})
	if err != nil {
		t.Fatalf("new runtime client: %v", err)
	}
	response, err := client.Get(redirect.URL)
	if err != nil {
		t.Fatalf("redirect request: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusTemporaryRedirect || targetCalls != 0 {
		t.Fatalf("redirect status/calls = %d/%d, want 307/0", response.StatusCode, targetCalls)
	}

	tlsServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer tlsServer.Close()
	caFile := filepath.Join(t.TempDir(), "kratos-ca.pem")
	certificate := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: tlsServer.Certificate().Raw})
	if err := os.WriteFile(caFile, certificate, 0o600); err != nil {
		t.Fatalf("write CA: %v", err)
	}
	client, err = newKratosRuntimeHTTPClient(runtimeConfig{KratosTLSCAFile: caFile})
	if err != nil {
		t.Fatalf("new pinned runtime client: %v", err)
	}
	response, err = client.Get(tlsServer.URL)
	if err != nil {
		t.Fatalf("pinned TLS request: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("TLS status = %d, want 204", response.StatusCode)
	}

	invalidCA := filepath.Join(t.TempDir(), "invalid-ca.pem")
	if err := os.WriteFile(invalidCA, []byte("not a certificate"), 0o600); err != nil {
		t.Fatalf("write invalid CA: %v", err)
	}
	if _, err := newKratosRuntimeHTTPClient(runtimeConfig{KratosTLSCAFile: invalidCA}); err == nil ||
		strings.Contains(err.Error(), invalidCA) {
		t.Fatalf("invalid CA error = %v, want sanitized failure", err)
	}
}

func TestProductionPublicListenerWiringHidesInternalRoutes(t *testing.T) {
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, readyProductionEnv().lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	handler := newProductionHandler(config, testBuildInfo())

	request := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	request.RemoteAddr = "203.0.113.10:12345"
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	assertProblem(t, response, http.StatusNotFound, "object.not_found")

	request = httptest.NewRequest(http.MethodGet, "/v1/openapi.json", nil)
	request.RemoteAddr = "203.0.113.10:12345"
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	assertProblem(t, response, http.StatusNotFound, "object.not_found")
	if strings.Contains(response.Body.String(), `"openapi"`) {
		t.Fatalf("public production OpenAPI response leaked schema bytes: %s", response.Body.String())
	}

	request = httptest.NewRequest(http.MethodGet, "/readiness", nil)
	request.RemoteAddr = "203.0.113.10:12345"
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	assertProblem(t, response, http.StatusNotFound, "object.not_found")
}

func TestProductionHandlerPublishesConfiguredStepUpJWKS(t *testing.T) {
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i + 1)
	}
	publicKey := ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey)
	publishedAt := time.Date(2026, 6, 29, 8, 0, 0, 0, time.UTC)
	keyConfig, err := json.Marshal([]map[string]string{{
		"kid":        "step-up-2026-06-a",
		"x":          base64.RawURLEncoding.EncodeToString(publicKey),
		"publish_at": publishedAt.Format(time.RFC3339),
	}})
	if err != nil {
		t.Fatalf("marshal key config: %v", err)
	}
	signingKeyConfig, err := json.Marshal(map[string]string{
		"kid":        "step-up-2026-06-a",
		"d":          base64.RawURLEncoding.EncodeToString(seed),
		"x":          base64.RawURLEncoding.EncodeToString(publicKey),
		"publish_at": publishedAt.Format(time.RFC3339),
	})
	if err != nil {
		t.Fatalf("marshal signing key config: %v", err)
	}
	env := readyProductionEnv()
	env["ZAPNA_CORE_STEP_UP_JWKS_PUBLIC_KEYS_JSON"] = string(keyConfig)
	env["ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON"] = string(signingKeyConfig)
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	handler := newProductionHandler(config, testBuildInfo())

	request := httptest.NewRequest(http.MethodGet, "/v1/auth/.well-known/jwks.json", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("JWKS status = %d, want 200: %s", response.Code, response.Body.String())
	}
	var body struct {
		Keys []map[string]string `json:"keys"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("JWKS response is not JSON: %v; body=%s", err, response.Body.String())
	}
	if len(body.Keys) != 1 {
		t.Fatalf("JWKS keys = %#v, want exactly one configured public key", body.Keys)
	}
	key := body.Keys[0]
	for field, want := range map[string]string{
		"kty": "OKP",
		"crv": "Ed25519",
		"use": "sig",
		"alg": "EdDSA",
		"kid": "step-up-2026-06-a",
		"x":   base64.RawURLEncoding.EncodeToString(publicKey),
	} {
		if key[field] != want {
			t.Fatalf("JWKS %s = %q, want %q in %#v", field, key[field], want, key)
		}
	}
}

func TestProductionInternalListenerWiringExposesInternalControls(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_CORE_ADMIN_BEARER_TOKEN_SHA256"] = sha256Hex("admin-token")
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	handler := newProductionHandler(config, testBuildInfo())

	request := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	authorizeInternalControlRequest(request, "metrics.read")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("internal /metrics status = %d, want 200: %s", response.Code, response.Body.String())
	}

	request = httptest.NewRequest(http.MethodGet, "/v1/openapi.json", nil)
	request.RemoteAddr = "10.0.0.10:12345"
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	assertProblem(t, response, http.StatusUpgradeRequired, "api.internal_version_unsupported")

	request = httptest.NewRequest(http.MethodGet, "/v1/openapi.json", nil)
	request.RemoteAddr = "10.0.0.10:12345"
	request.Header.Set("X-Internal-API-Version", "1")
	request.Header.Set(api.InternalCapabilityHeader, "api.contract.read")
	request.Header.Set("Authorization", "Bearer admin-token")
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("authorized internal OpenAPI status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"openapi"`) {
		t.Fatalf("authorized internal OpenAPI response missing schema bytes: %s", response.Body.String())
	}
}

type recordingMainGuardrailEventStore struct {
	eventID string
}

func (s *recordingMainGuardrailEventStore) RecordCheck(_ context.Context, input sourcetruth.GuardrailCheckEventInput) (sourcetruth.GuardrailEvent, error) {
	return sourcetruth.GuardrailEvent{
		EventID:       s.eventID,
		TenantID:      input.Request.StoreID,
		StoreID:       input.Request.StoreID,
		OutletID:      input.Request.OutletID,
		SourceSpec:    input.Request.SourceSpec,
		GuardrailCode: input.Response.GuardrailCode,
		Result:        input.Response.Result,
		SafeRef:       input.Response.SafeRef,
		CreatedAt:     input.CreatedAt,
	}, nil
}

type recordingMainSupportEventReader struct {
	events []sourcetruth.GuardrailEvent
	filter sourcetruth.GuardrailEventListFilter
}

type recordingMainResourceTargetSource struct {
	target authstepup.ResourceTarget
	calls  int
}

func (source *recordingMainResourceTargetSource) LoadStepUpResourceTarget(
	context.Context,
	string,
	string,
) (authstepup.ResourceTarget, error) {
	source.calls++
	return source.target, nil
}

func TestProductionResourceTargetMuxRoutesMappingProfiles(t *testing.T) {
	fallback := &recordingMainResourceTargetSource{
		target: authstepup.ResourceTarget{TargetType: "fallback", Exists: true},
	}
	commercial := &recordingMainResourceTargetSource{
		target: authstepup.ResourceTarget{
			TargetType: authstepup.CommercialConfigurationTargetType,
			Exists:     true,
		},
	}
	profiles := &recordingMainResourceTargetSource{
		target: authstepup.ResourceTarget{
			TargetType: mapping.MappingProfileTargetType,
			Exists:     true,
		},
	}
	imports := &recordingMainResourceTargetSource{
		target: authstepup.ResourceTarget{
			TargetType: "catalog_import_run",
			Exists:     true,
		},
	}
	mux, err := newProductionResourceTargetSourceMux(fallback, commercial, profiles, imports)
	if err != nil {
		t.Fatalf("new production resource target mux: %v", err)
	}

	target, err := mux.LoadStepUpResourceTarget(
		context.Background(),
		mapping.MappingProfileTargetType,
		"11111111-1111-4111-8111-111111111111",
	)
	if err != nil {
		t.Fatalf("load mapping profile target: %v", err)
	}
	if target.TargetType != mapping.MappingProfileTargetType ||
		profiles.calls != 1 || imports.calls != 0 || commercial.calls != 0 || fallback.calls != 0 {
		t.Fatalf(
			"mapping target=%#v calls profile=%d import=%d commercial=%d fallback=%d",
			target,
			profiles.calls,
			imports.calls,
			commercial.calls,
			fallback.calls,
		)
	}

	target, err = mux.LoadStepUpResourceTarget(
		context.Background(),
		"catalog_import_run",
		"22222222-2222-4222-8222-222222222222",
	)
	if err != nil {
		t.Fatalf("load catalog import target: %v", err)
	}
	if target.TargetType != "catalog_import_run" ||
		imports.calls != 1 || profiles.calls != 1 || commercial.calls != 0 || fallback.calls != 0 {
		t.Fatalf(
			"catalog import target=%#v calls profile=%d import=%d commercial=%d fallback=%d",
			target,
			profiles.calls,
			imports.calls,
			commercial.calls,
			fallback.calls,
		)
	}
}

func (r *recordingMainSupportEventReader) ListSupportEvents(_ context.Context, filter sourcetruth.GuardrailEventListFilter) ([]sourcetruth.GuardrailEvent, error) {
	r.filter = filter
	return append([]sourcetruth.GuardrailEvent(nil), r.events...), nil
}

func TestProductionSourceTruthGuardrailRouteUsesConfiguredServiceTokenScope(t *testing.T) {
	const storeID = "11111111-1111-4111-8111-111111111111"
	const outletID = "22222222-2222-4222-8222-222222222222"
	env := readyProductionEnv()
	env["ZAPNA_CORE_ADMIN_BEARER_TOKEN_SHA256"] = sha256Hex("source-truth-token")
	env["ZAPNA_CORE_SOURCE_TRUTH_GUARDRAIL_SERVICE_TOKEN_SHA256"] = sha256Hex("source-truth-token")
	env["ZAPNA_CORE_SOURCE_TRUTH_GUARDRAIL_STORE_ID"] = storeID
	env["ZAPNA_CORE_SOURCE_TRUTH_GUARDRAIL_OUTLET_ID"] = outletID
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	config.IdempotencyStore = idempotency.NewMemoryStore()
	config.AuditWriter = &audit.MemoryWriter{}
	options := productionHTTPOptions(config, testBuildInfo())
	options.SourceTruthGuardrailEventStore = &recordingMainGuardrailEventStore{eventID: "44444444-4444-4444-8444-444444444444"}
	handler := httpserver.NewWithOptions(testBuildInfo(), options)
	body := `{
		"store_id": "11111111-1111-4111-8111-111111111111",
		"outlet_id": "22222222-2222-4222-8222-222222222222",
		"source_spec": "V2-024",
		"current_state": "zapna_published_authority",
		"proposed_action": "checkout_authority",
		"safe_ref": "listing:listing-001"
	}`
	httpRequest := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(body))
	httpRequest.RemoteAddr = "10.0.0.10:12345"
	httpRequest.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
	httpRequest.Header.Set("Authorization", "Bearer source-truth-token")
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("Idempotency-Key", "source-truth-production-test-001")
	httpResponse := httptest.NewRecorder()

	handler.ServeHTTP(httpResponse, httpRequest)

	if httpResponse.Code != http.StatusOK {
		t.Fatalf("source truth guardrail production status = %d, want 200: %s", httpResponse.Code, httpResponse.Body.String())
	}
	var envelope struct {
		Data struct {
			Result      string `json:"result"`
			EvidenceRef string `json:"evidence_ref"`
		} `json:"data"`
	}
	if err := json.Unmarshal(httpResponse.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("source truth guardrail response is not JSON: %v; body=%s", err, httpResponse.Body.String())
	}
	if envelope.Data.Result != "passed" {
		t.Fatalf("source truth guardrail result = %q, want passed; body=%s", envelope.Data.Result, httpResponse.Body.String())
	}
	if envelope.Data.EvidenceRef != "44444444-4444-4444-8444-444444444444" {
		t.Fatalf("source truth guardrail evidence_ref = %q, want persisted event id", envelope.Data.EvidenceRef)
	}

	if options.RouteSecurityResolver != nil {
		t.Fatal("source truth guardrail resolver must not replace the global route security resolver")
	}
	if options.SourceTruthGuardrailRouteSecurityResolver == nil {
		t.Fatal("production source truth guardrail route security resolver is nil")
	}
	var record api.RouteRecord
	for _, candidate := range api.RuntimeRouteRecords(testBuildInfo()) {
		if candidate.OperationID == "checkSourceTruthGuardrail" {
			record = candidate
			break
		}
	}
	if record.OperationID == "" {
		t.Fatal("source truth guardrail route record not found")
	}
	request := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", nil)
	request.RemoteAddr = "10.0.0.10:12345"
	request.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
	request.Header.Set("Authorization", "Bearer source-truth-token")
	security, err := options.SourceTruthGuardrailRouteSecurityResolver(request, record)
	if err != nil {
		t.Fatalf("resolve production source truth route security: %v", err)
	}
	if security.Actor.TenantID != storeID || security.TenantInput.WorkerSourceTenantID != storeID {
		t.Fatalf("source truth guardrail tenant scope = %#v, want %s", security, storeID)
	}
	if security.Object.ID != outletID || security.Object.TenantID != storeID {
		t.Fatalf("source truth guardrail object scope = %#v, want %s/%s", security, outletID, storeID)
	}
	if !security.Actor.HasCapability(record.Capability) {
		t.Fatalf("source truth guardrail actor missing capability %q: %#v", record.Capability, security.Actor)
	}

	unauthorized := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", nil)
	unauthorized.Header.Set("Authorization", "Bearer wrong-token")
	if _, err := options.SourceTruthGuardrailRouteSecurityResolver(unauthorized, record); !errors.Is(err, authz.ErrCapabilityMissing) {
		t.Fatalf("unauthorized source truth token error = %v, want capability denial", err)
	}
}

func TestProductionCatalogPublishRouteUsesConfiguredServiceTokenScope(t *testing.T) {
	const tenantID = "11111111-1111-4111-8111-111111111111"
	const storeID = "22222222-2222-4222-8222-222222222222"
	const outletID = "33333333-3333-4333-8333-333333333333"
	const actorID = "44444444-4444-4444-8444-444444444444"

	env := readyProductionEnv()
	env["ZAPNA_DATABASE_URL"] = "postgres://zapna_test:zapna_test@127.0.0.1:1/zapna_test?sslmode=disable&connect_timeout=1"
	env["ZAPNA_CORE_CATALOG_PUBLISH_SERVICE_TOKEN_SHA256"] = sha256Hex("catalog-publish-token")
	env["ZAPNA_CORE_CATALOG_PUBLISH_ACTOR_ID"] = actorID
	env["ZAPNA_CORE_CATALOG_PUBLISH_TENANT_ID"] = tenantID
	env["ZAPNA_CORE_CATALOG_PUBLISH_STORE_ID"] = storeID
	env["ZAPNA_CORE_CATALOG_PUBLISH_OUTLET_ID"] = outletID
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	options := productionHTTPOptions(config, testBuildInfo())
	if options.RouteSecurityResolver != nil {
		t.Fatal("catalog publish resolver must not replace the global route security resolver")
	}
	if options.CatalogPublishDataSource == nil {
		t.Fatal("production catalog publish data source is nil with ZAPNA_DATABASE_URL configured")
	}
	if options.CatalogPublishRouteSecurityResolver == nil {
		t.Fatal("production catalog publish route security resolver is nil with publish auth config")
	}
	if options.CatalogPublishApprovalVerifier == nil {
		t.Fatal("production catalog publish approval verifier is nil with catalog database config")
	}
	if options.CatalogGuardSnapshot.PublishApplyEnabled {
		t.Fatalf("catalog publish apply guard = %#v, want default-off", options.CatalogGuardSnapshot)
	}

	record := routeRecordByOperationForTest(t, "publishCatalog")
	request := httptest.NewRequest(http.MethodPost, "/v1/internal/catalog/publish", strings.NewReader(`{"store_id":"`+storeID+`","outlet_id":"`+outletID+`"}`))
	request.RemoteAddr = "10.0.0.10:12345"
	request.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
	request.Header.Set("Authorization", "Bearer catalog-publish-token")
	security, err := options.CatalogPublishRouteSecurityResolver(request, record)
	if err != nil {
		t.Fatalf("resolve production catalog publish route security: %v", err)
	}
	if security.Actor.ID != actorID || security.Actor.TenantID != tenantID || security.Actor.Type != "service" {
		t.Fatalf("catalog publish actor = %#v", security.Actor)
	}
	if security.TenantInput.WorkerSourceTenantID != tenantID || security.Object.TenantID != tenantID {
		t.Fatalf("catalog publish tenant scope = %#v, want tenant %s", security, tenantID)
	}
	if security.Object.ID != outletID {
		t.Fatalf("catalog publish object scope = %#v, want outlet %s", security.Object, outletID)
	}
	if security.Object.ProviderAccountRef != storeID {
		t.Fatalf("catalog publish object store ref = %#v, want store %s", security.Object, storeID)
	}
	if !security.Actor.HasCapability(record.Capability) {
		t.Fatalf("catalog publish actor missing capability %q: %#v", record.Capability, security.Actor)
	}

	unauthorized := httptest.NewRequest(http.MethodPost, "/v1/internal/catalog/publish", strings.NewReader(`{"store_id":"`+storeID+`","outlet_id":"`+outletID+`"}`))
	unauthorized.Header.Set("Authorization", "Bearer wrong-token")
	if _, err := options.CatalogPublishRouteSecurityResolver(unauthorized, record); !errors.Is(err, authz.ErrCapabilityMissing) {
		t.Fatalf("unauthorized catalog publish token error = %v, want capability denial", err)
	}
	wrongScope := httptest.NewRequest(http.MethodPost, "/v1/internal/catalog/publish", strings.NewReader(`{"store_id":"00000000-0000-4000-8000-000000000099","outlet_id":"`+outletID+`"}`))
	wrongScope.Header.Set("Authorization", "Bearer catalog-publish-token")
	wrongSecurity, err := options.CatalogPublishRouteSecurityResolver(wrongScope, record)
	if err != nil {
		t.Fatalf("wrong-scope publish request must reach handler for domain validation, resolver error = %v", err)
	}
	if wrongSecurity.Object.ID != outletID || wrongSecurity.Object.ProviderAccountRef != storeID {
		t.Fatalf("wrong-scope route security = %#v, want configured store/outlet", wrongSecurity)
	}
}

func TestProductionCatalogPublishApplyEnabledRequiresDatabaseAndServiceTokenConfig(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_CORE_CATALOG_PUBLISH_APPLY_ENABLED"] = "true"
	delete(env, "ZAPNA_DATABASE_URL")
	_, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err == nil || !(strings.Contains(err.Error(), "durable idempotency store database URL") || strings.Contains(err.Error(), "valid catalog database URL")) {
		t.Fatalf("catalog publish enabled without database URL error = %v", err)
	}

	env["ZAPNA_DATABASE_URL"] = "postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable"
	_, err = loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err == nil || !strings.Contains(err.Error(), "catalog publish service token auth") {
		t.Fatalf("catalog publish enabled without service token auth error = %v", err)
	}

	env["ZAPNA_CORE_CATALOG_PUBLISH_SERVICE_TOKEN_SHA256"] = sha256Hex("catalog-publish-token")
	env["ZAPNA_CORE_CATALOG_PUBLISH_ACTOR_ID"] = "44444444-4444-4444-8444-444444444444"
	env["ZAPNA_CORE_CATALOG_PUBLISH_TENANT_ID"] = "11111111-1111-4111-8111-111111111111"
	env["ZAPNA_CORE_CATALOG_PUBLISH_STORE_ID"] = "22222222-2222-4222-8222-222222222222"
	env["ZAPNA_CORE_CATALOG_PUBLISH_OUTLET_ID"] = "33333333-3333-4333-8333-333333333333"
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("catalog publish enabled with service-token auth config should load: %v", err)
	}
	options := productionHTTPOptions(config, testBuildInfo())
	if !options.CatalogGuardSnapshot.PublishApplyEnabled {
		t.Fatalf("catalog guard snapshot = %#v, want publish apply enabled from env", options.CatalogGuardSnapshot)
	}
	if options.CatalogPublishDataSource == nil || options.CatalogPublishRouteSecurityResolver == nil || options.CatalogPublishApprovalVerifier == nil {
		t.Fatalf("catalog publish production options missing datasource/resolver: %#v", options)
	}

	env["ZAPNA_CORE_CATALOG_PUBLISH_ACTOR_ID"] = "worker@example.com"
	_, err = loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err == nil || !strings.Contains(err.Error(), "catalog publish service token auth") {
		t.Fatalf("catalog publish unsafe actor ref error = %v, want service-token auth failure", err)
	}
}

func TestProductionCatalogOperatorVisibilityRequiresSessionAuthAndDefaultsOff(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_DATABASE_URL"] = "postgres://zapna_test:zapna_test@127.0.0.1:1/zapna_test?sslmode=disable&connect_timeout=1"
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load default visibility config: %v", err)
	}
	options := productionHTTPOptions(config, testBuildInfo())
	if options.CatalogGuardSnapshot.OperatorVisibilityEnabled {
		t.Fatalf("catalog operator visibility guard = %#v, want default-off", options.CatalogGuardSnapshot)
	}
	if options.CatalogVisibilityDataSource == nil {
		t.Fatalf("catalog visibility production options missing datasource: %#v", options)
	}
	if options.CatalogVisibilityRouteSecurityResolver != nil {
		t.Fatalf("default-off visibility must not construct a session resolver without session configuration: %#v", options.CatalogVisibilityRouteSecurityResolver)
	}

	env["ZAPNA_CORE_CATALOG_OPERATOR_VISIBILITY_ENABLED"] = "true"
	_, err = loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err == nil || !strings.Contains(err.Error(), "catalog operator visibility requires session auth") {
		t.Fatalf("visibility enabled without session auth error = %v", err)
	}

	env["ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET"] = "catalog-visibility-reference-hmac-secret-with-enough-entropy"
	env["ZAPNA_CORE_KRATOS_PUBLIC_URL"] = "https://kratos-public.zapna.test"
	env["ZAPNA_CORE_KRATOS_ADMIN_URL"] = "https://kratos-admin.zapna.test"
	env["ZAPNA_CORE_KRATOS_ADMIN_BEARER_TOKEN"] = "test-admin-token"
	_, err = loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err == nil || !strings.Contains(err.Error(), "catalog publish tenant/store/outlet scope") {
		t.Fatalf("visibility enabled without configured outlet scope error = %v", err)
	}

	env["ZAPNA_CORE_CATALOG_PUBLISH_TENANT_ID"] = "11111111-1111-4111-8111-111111111111"
	env["ZAPNA_CORE_CATALOG_PUBLISH_STORE_ID"] = "22222222-2222-4222-8222-222222222222"
	env["ZAPNA_CORE_CATALOG_PUBLISH_OUTLET_ID"] = "33333333-3333-4333-8333-333333333333"
	config, err = loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("visibility enabled with session auth config should load: %v", err)
	}
	options = productionHTTPOptions(config, testBuildInfo())
	if !options.CatalogGuardSnapshot.OperatorVisibilityEnabled || options.CatalogVisibilityRouteSecurityResolver == nil {
		t.Fatalf("catalog visibility enabled options = %#v", options.CatalogGuardSnapshot)
	}
}

func TestProductionCatalogVisibilityRouteBindsSessionToConfiguredOutletScope(t *testing.T) {
	const tenantID = "11111111-1111-4111-8111-111111111111"
	const storeID = "22222222-2222-4222-8222-222222222222"
	const outletID = "33333333-3333-4333-8333-333333333333"
	service := &visibilityRouteAuthSessionStub{response: authstepup.RouteAuthContextResponse{Context: authstepup.AuthContext{
		ActorID:   "44444444-4444-4444-8444-444444444444",
		ActorType: authstepup.ActorTypeTenantMember,
		TenantID:  tenantID,
		Capabilities: authstepup.CapabilitySnapshot{
			Capabilities: []string{"catalog.visibility.write", "catalog.visibility.hide"},
		},
	}}}
	resolver := productionCatalogVisibilityRouteSecurityResolver(runtimeConfig{
		CatalogPublishTenantID: tenantID,
		CatalogPublishStoreID:  storeID,
		CatalogPublishOutletID: outletID,
	}, service)
	if resolver == nil {
		t.Fatal("visibility resolver must be configured for a valid Phase 1 outlet scope")
	}

	record := routeRecordByOperationForTest(t, "updateCatalogListingVisibility")
	request := httptest.NewRequest(http.MethodPost, "/v1/operator/catalog/listings/55555555-5555-4555-8555-555555555555/visibility", nil)
	security, err := resolver(request, record)
	if err != nil {
		t.Fatalf("resolve visibility route security: %v", err)
	}
	if service.request.Operation != record.OperationID {
		t.Fatalf("session operation = %q, want %q", service.request.Operation, record.OperationID)
	}
	if service.request.ClientSurface != authstepup.OperatorWebClientSurface {
		t.Fatalf("session client surface = %q, want %q", service.request.ClientSurface, authstepup.OperatorWebClientSurface)
	}
	if security.Object.Type != "catalog_visibility_scope" || security.Object.TenantID != tenantID || security.Object.ProviderAccountRef != storeID || security.Object.ID != outletID {
		t.Fatalf("visibility object scope = %#v", security.Object)
	}
	if security.TenantInput.AuthenticatedTenantID != tenantID || security.TenantInput.ObjectTenantID != tenantID {
		t.Fatalf("visibility tenant inputs = %#v", security.TenantInput)
	}

	service.response.Context.TenantID = "99999999-9999-4999-8999-999999999999"
	if _, err := resolver(request, record); !errors.Is(err, authz.ErrCapabilityMissing) {
		t.Fatalf("cross-tenant visibility session error = %v, want capability denial", err)
	}
	service.response.Context.TenantID = tenantID
	service.response.Context.ActorType = authstepup.ActorTypeCustomer
	if _, err := resolver(request, record); !errors.Is(err, authz.ErrCapabilityMissing) {
		t.Fatalf("customer visibility session error = %v, want capability denial", err)
	}
}

func TestProductionOwnerStoreShellRouteBindsAuthenticatedOwnerTenant(t *testing.T) {
	const tenantID = "11111111-1111-4111-8111-111111111111"
	const actorID = "44444444-4444-4444-8444-444444444444"
	service := &visibilityRouteAuthSessionStub{response: authstepup.RouteAuthContextResponse{Context: authstepup.AuthContext{
		ActorID:   actorID,
		ActorType: authstepup.ActorTypeTenantMember,
		TenantID:  tenantID,
		Capabilities: authstepup.CapabilitySnapshot{
			Capabilities: []string{"operator.owner"},
		},
	}}}
	resolver := productionOwnerStoreShellRouteSecurityResolver(service)
	if resolver == nil {
		t.Fatal("owner store shell resolver must use the configured session service")
	}
	record := routeRecordByOperationForTest(t, "getInitialOwnerStoreShell")
	request := httptest.NewRequest(http.MethodGet, "/v1/owner/store-shell", nil)
	request.AddCookie(&http.Cookie{
		Name:  "zapna_kratos_session",
		Value: "current-owner-session",
	})
	request.Header.Set("X-Device-Binding-Proof", "v1:device:secret")

	security, err := resolver(request, record)
	if err != nil {
		t.Fatalf("resolve owner store shell security: %v", err)
	}
	if service.request.Operation != "getInitialOwnerStoreShell" ||
		service.request.DeviceBindingProof != "v1:device:secret" ||
		service.request.RawSessionEvidence != "Bearer current-owner-session" ||
		service.request.ClientSurface != authstepup.OperatorWebClientSurface {
		t.Fatalf("route auth request = %#v", service.request)
	}
	if security.Actor.ID != actorID ||
		security.Actor.TenantID != tenantID ||
		security.Object.TenantID != tenantID ||
		security.Object.OwnerActorID != actorID {
		t.Fatalf("owner store shell security = %#v", security)
	}

	service.response.Context.Capabilities = authstepup.CapabilitySnapshot{}
	if _, err := resolver(request, record); !errors.Is(err, authz.ErrCapabilityMissing) {
		t.Fatalf("missing owner capability error = %v", err)
	}
	service.response.Context.Capabilities.Capabilities = []string{"operator.owner"}
	service.response.Context.ActorType = authstepup.ActorTypeCustomer
	if _, err := resolver(request, record); !errors.Is(err, authz.ErrCapabilityMissing) {
		t.Fatalf("customer owner shell error = %v", err)
	}
}

type stepUpRouteStoreStub struct {
	record authstepup.StepUpChallengeRecord
	err    error
}

func (s *stepUpRouteStoreStub) LoadStepUpChallengeForVerify(_ context.Context, _ authstepup.StepUpChallengeVerifyLookup) (authstepup.StepUpChallengeRecord, error) {
	return s.record, s.err
}

func (*stepUpRouteStoreStub) RecordStepUpTokenIssue(context.Context, authstepup.StepUpTokenIssueRecord, audit.SecurityEvent) error {
	return nil
}

func (*stepUpRouteStoreStub) RecordStepUpProofVerifyDenial(context.Context, string, string, audit.SecurityEvent, authstepup.StepUpChallengeIdempotencyCompletion) error {
	return nil
}

type stepUpRouteRegistryStub struct {
	action authstepup.StepUpAction
}

func (s stepUpRouteRegistryStub) LookupStepUpAction(context.Context, string) (authstepup.StepUpAction, authstepup.AuthorizationDecision, error) {
	return s.action, authstepup.AuthorizationDecision{Allowed: true}, nil
}

func TestProductionStepUpRouteSecurityResolverBindsExactChallengeAuthority(t *testing.T) {
	const (
		tenantID    = "11111111-1111-4111-8111-111111111111"
		actorID     = "22222222-2222-4222-8222-222222222222"
		challengeID = "33333333-3333-4333-8333-333333333333"
		capability  = "commercial.configuration.activate"
	)
	session := &visibilityRouteAuthSessionStub{response: authstepup.RouteAuthContextResponse{Context: authstepup.AuthContext{
		ActorID:   actorID,
		ActorType: authstepup.ActorTypeTenantMember,
		TenantID:  tenantID,
		Capabilities: authstepup.CapabilitySnapshot{Capabilities: []string{
			capability,
		}},
	}}}
	store := &stepUpRouteStoreStub{record: authstepup.StepUpChallengeRecord{
		ID: challengeID, ActorID: actorID, TenantID: tenantID,
		ActionKey:  authstepup.StepUpActionCommercialConfigurationActivate,
		Capability: capability,
	}}
	challenges := &authstepup.StepUpChallengeService{
		TokenStore: store,
		Registry: stepUpRouteRegistryStub{action: authstepup.StepUpAction{
			ActionKey:  authstepup.StepUpActionCommercialConfigurationActivate,
			Capability: capability,
			Enabled:    true,
		}},
	}
	resolver := productionStepUpRouteSecurityResolver(session, challenges)
	if resolver == nil {
		t.Fatal("production step-up resolver must be configured")
	}
	createRecord := routeRecordByOperationForTest(t, "createAuthStepUpChallenge")
	createRequest := httptest.NewRequest(
		http.MethodPost,
		"/v1/auth/step-up/challenges",
		strings.NewReader(`{"action_key":"commercial_configuration_activate"}`),
	)
	createRequest.Header.Set("Cookie", "zapna_kratos_session=opaque")
	createRequest.Header.Set("X-Device-Binding-Proof", "v1:device:proof")
	createSecurity, err := resolver(createRequest, createRecord)
	if err != nil {
		t.Fatalf("resolve step-up create security with initial-owner grants: %v", err)
	}
	if !createSecurity.Actor.HasCapability(createRecord.Capability) {
		t.Fatalf("dynamic action validation must project route-local meta capability: %#v", createSecurity.Actor.Capabilities)
	}
	session.response.Context.ActorType = authstepup.ActorTypeCustomer
	customerSecurity, err := resolver(createRequest, createRecord)
	if err != nil {
		t.Fatalf("resolve shared step-up create for customer: %v", err)
	}
	if customerSecurity.Actor.Type != string(authstepup.ActorTypeCustomer) {
		t.Fatalf("customer step-up actor type = %q", customerSecurity.Actor.Type)
	}
	enrollmentRecord := routeRecordByOperationForTest(t, "startAuthTOTPEnrollment")
	if _, err := resolver(createRequest, enrollmentRecord); !errors.Is(err, authz.ErrCapabilityMissing) {
		t.Fatalf("customer TOTP enrollment error = %v, want capability denial", err)
	}
	session.response.Context.ActorType = authstepup.ActorTypeTenantMember

	record := routeRecordByOperationForTest(t, "createAuthTOTPEvidence")
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/step-up/challenges/"+challengeID+"/totp-evidence", nil)
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("challenge_id", challengeID)
	request = request.WithContext(context.WithValue(request.Context(), chi.RouteCtxKey, routeContext))
	request.Header.Set("Cookie", "zapna_kratos_session=opaque")
	request.Header.Set("X-Device-Binding-Proof", "v1:device:proof")

	security, err := resolver(request, record)
	if err != nil {
		t.Fatalf("resolve step-up security: %v", err)
	}
	if security.Actor.ID != actorID || security.Actor.TenantID != tenantID ||
		security.Object.ID != challengeID || security.Object.TenantID != tenantID ||
		security.Object.OwnerActorID != actorID {
		t.Fatalf("step-up security = %#v", security)
	}

	store.record.TenantID = "99999999-9999-4999-8999-999999999999"
	if _, err := resolver(request, record); err == nil {
		t.Fatal("cross-tenant challenge must be denied")
	}
	store.record.TenantID = tenantID
	store.record.Capability = "commercial.configuration.read"
	if _, err := resolver(request, record); !errors.Is(err, authz.ErrCapabilityMissing) {
		t.Fatalf("mismatched challenge action error = %v", err)
	}
}

func TestProductionOperatorWorkspaceAcceptsImportCapableNonOwner(t *testing.T) {
	const tenantID = "11111111-1111-4111-8111-111111111111"
	const actorID = "44444444-4444-4444-8444-444444444444"
	service := &visibilityRouteAuthSessionStub{response: authstepup.RouteAuthContextResponse{Context: authstepup.AuthContext{
		ActorID:   actorID,
		ActorType: authstepup.ActorTypeTenantMember,
		TenantID:  tenantID,
		Capabilities: authstepup.CapabilitySnapshot{
			Capabilities: []string{"commercial.configuration.read"},
		},
	}}}
	resolver := productionOwnerStoreShellRouteSecurityResolver(service)
	record := routeRecordByOperationForTest(t, "getOperatorWorkspace")
	request := httptest.NewRequest(http.MethodGet, "/v1/operator/workspace", nil)
	request.Header.Set("Authorization", "Bearer current-operator-session")
	request.Header.Set("X-Device-Binding-Proof", "v1:device:secret")

	security, err := resolver(request, record)
	if err != nil {
		t.Fatalf("resolve operator workspace security: %v", err)
	}
	if service.request.Operation != "getOperatorWorkspace" ||
		security.Actor.ID != actorID ||
		security.Actor.TenantID != tenantID ||
		security.Object.TenantID != tenantID {
		t.Fatalf("operator workspace security = %#v request=%#v", security, service.request)
	}

	service.response.Context.Capabilities = authstepup.CapabilitySnapshot{
		Capabilities: []string{"operator.owner"},
	}
	if _, err := resolver(request, record); !errors.Is(err, authz.ErrCapabilityMissing) {
		t.Fatalf("owner marker without workspace read error = %v", err)
	}
}

func TestProductionRuntimeWiresStoreSettingsServiceAndOwnerSecurity(t *testing.T) {
	source, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(strings.Fields(string(source)), " ")
	for _, required := range []string{
		"OperatorStoreSettingsService: newProductionStoreSettingsService(ownerPool)",
		"OperatorStoreSettingsSecurityResolver: productionOwnerStoreShellRouteSecurityResolver(sessionService)",
		"OperatorServiceabilityPolicyService: newProductionCustomerAddressService(ownerPool)",
		"OperatorServiceabilityPolicySecurityResolver: productionOwnerStoreShellRouteSecurityResolver(sessionService)",
		"func newProductionStoreSettingsService(pool *pgxpool.Pool) *serviceability.StoreSettingsService",
		"serviceability.NewPostgresStoreSettingsRepository()",
	} {
		if !strings.Contains(text, required) {
			t.Fatalf("production composition missing %q", required)
		}
	}
}

type visibilityRouteAuthSessionStub struct {
	response authstepup.RouteAuthContextResponse
	request  authstepup.RouteAuthContextRequest
	err      error
}

func (s *visibilityRouteAuthSessionStub) RouteAuthContext(_ context.Context, request authstepup.RouteAuthContextRequest) (authstepup.RouteAuthContextResponse, error) {
	s.request = request
	return s.response, s.err
}

func (*visibilityRouteAuthSessionStub) SessionContext(context.Context, authstepup.SessionContextRequest) (authstepup.SessionContextResponse, error) {
	return authstepup.SessionContextResponse{}, errors.New("not implemented for visibility route test")
}

func (*visibilityRouteAuthSessionStub) Logout(context.Context, authstepup.LogoutRequest) (authstepup.LogoutResponse, error) {
	return authstepup.LogoutResponse{}, errors.New("not implemented for visibility route test")
}

func (*visibilityRouteAuthSessionStub) LogoutAll(context.Context, authstepup.LogoutAllRequest) (authstepup.LogoutAllResponse, error) {
	return authstepup.LogoutAllResponse{}, errors.New("not implemented for visibility route test")
}

func (*visibilityRouteAuthSessionStub) ListSessions(context.Context, authstepup.SessionListRequest) (authstepup.SessionListResponse, error) {
	return authstepup.SessionListResponse{}, errors.New("not implemented for visibility route test")
}

func (*visibilityRouteAuthSessionStub) RevokeSession(context.Context, authstepup.SessionRevokeRequest) (authstepup.SessionRevokeResponse, error) {
	return authstepup.SessionRevokeResponse{}, errors.New("not implemented for visibility route test")
}

func TestProductionCatalogSnapshotRouteUsesConfiguredServiceTokenScope(t *testing.T) {
	const tenantID = "11111111-1111-4111-8111-111111111111"
	const storeID = "22222222-2222-4222-8222-222222222222"
	const outletID = "33333333-3333-4333-8333-333333333333"
	const actorID = "service:checkout-order"

	env := readyProductionEnv()
	env["ZAPNA_DATABASE_URL"] = "postgres://zapna_test:zapna_test@127.0.0.1:1/zapna_test?sslmode=disable&connect_timeout=1"
	env["ZAPNA_CORE_CATALOG_CHECKOUT_SNAPSHOT_SERVICE_TOKEN_SHA256"] = sha256Hex("catalog-snapshot-token")
	env["ZAPNA_CORE_CATALOG_CHECKOUT_SNAPSHOT_ACTOR_ID"] = actorID
	env["ZAPNA_CORE_CATALOG_CHECKOUT_SNAPSHOT_TENANT_ID"] = tenantID
	env["ZAPNA_CORE_CATALOG_CHECKOUT_SNAPSHOT_STORE_ID"] = storeID
	env["ZAPNA_CORE_CATALOG_CHECKOUT_SNAPSHOT_OUTLET_ID"] = outletID
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	options := productionHTTPOptions(config, testBuildInfo())
	if options.RouteSecurityResolver != nil {
		t.Fatal("catalog snapshot resolver must not replace the global route security resolver")
	}
	if options.CatalogSnapshotDataSource == nil {
		t.Fatal("production catalog snapshot data source is nil with ZAPNA_DATABASE_URL configured")
	}
	if options.CatalogSnapshotRouteSecurityResolver == nil {
		t.Fatal("production catalog snapshot route security resolver is nil with snapshot auth config")
	}
	if options.CatalogGuardSnapshot.OrderingEnabled {
		t.Fatalf("catalog ordering guard = %#v, want default-off", options.CatalogGuardSnapshot)
	}
	if !options.CatalogGuardSnapshot.CheckoutRevalidationNeeded {
		t.Fatalf("catalog guard snapshot = %#v, want checkout revalidation enabled", options.CatalogGuardSnapshot)
	}

	record := routeRecordByOperationForTest(t, "createCatalogListingSnapshot")
	request := httptest.NewRequest(http.MethodPost, "/v1/internal/catalog/listings/44444444-4444-4444-8444-444444444444/snapshot", strings.NewReader(`{"store_id":"`+storeID+`","outlet_id":"`+outletID+`"}`))
	request.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
	request.Header.Set("Authorization", "Bearer catalog-snapshot-token")
	security, err := options.CatalogSnapshotRouteSecurityResolver(request, record)
	if err != nil {
		t.Fatalf("resolve production catalog snapshot route security: %v", err)
	}
	if security.Actor.ID != actorID || security.Actor.TenantID != tenantID || security.Actor.Type != "service" {
		t.Fatalf("catalog snapshot actor = %#v", security.Actor)
	}
	if security.TenantInput.WorkerSourceTenantID != tenantID || security.Object.TenantID != tenantID {
		t.Fatalf("catalog snapshot tenant scope = %#v, want tenant %s", security, tenantID)
	}
	if security.Object.ID != outletID || security.Object.Type != "catalog_snapshot_scope" {
		t.Fatalf("catalog snapshot object scope = %#v, want outlet %s snapshot scope", security.Object, outletID)
	}
	if security.Object.ProviderAccountRef != storeID {
		t.Fatalf("catalog snapshot object store ref = %#v, want store %s", security.Object, storeID)
	}
	if !security.Actor.HasCapability(record.Capability) {
		t.Fatalf("catalog snapshot actor missing capability %q: %#v", record.Capability, security.Actor)
	}

	unauthorized := httptest.NewRequest(http.MethodPost, "/v1/internal/catalog/listings/44444444-4444-4444-8444-444444444444/snapshot", nil)
	unauthorized.Header.Set("Authorization", "Bearer wrong-token")
	if _, err := options.CatalogSnapshotRouteSecurityResolver(unauthorized, record); !errors.Is(err, authz.ErrCapabilityMissing) {
		t.Fatalf("unauthorized catalog snapshot token error = %v, want capability denial", err)
	}
}

func TestProductionCatalogOrderingEnabledRequiresDatabaseAndServiceTokenConfig(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_CORE_CATALOG_ORDERING_ENABLED"] = "true"
	delete(env, "ZAPNA_DATABASE_URL")
	_, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err == nil || !(strings.Contains(err.Error(), "durable idempotency store database URL") || strings.Contains(err.Error(), "valid catalog database URL")) {
		t.Fatalf("catalog ordering enabled without database URL error = %v", err)
	}

	env["ZAPNA_DATABASE_URL"] = "postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable"
	_, err = loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err == nil || !strings.Contains(err.Error(), "catalog checkout snapshot service token auth") {
		t.Fatalf("catalog ordering enabled without snapshot service token auth error = %v", err)
	}

	publicConfig, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("public listener catalog ordering enabled without internal snapshot token should load: %v", err)
	}
	publicOptions := productionHTTPOptions(publicConfig, testBuildInfo())
	if !publicOptions.CatalogGuardSnapshot.OrderingEnabled {
		t.Fatalf("public catalog guard snapshot = %#v, want ordering enabled from env", publicOptions.CatalogGuardSnapshot)
	}
	if publicOptions.CatalogSnapshotRouteSecurityResolver != nil {
		t.Fatalf("public listener must not require or expose snapshot service-token resolver: %#v", publicOptions.CatalogSnapshotRouteSecurityResolver)
	}

	env["ZAPNA_CORE_CATALOG_CHECKOUT_SNAPSHOT_SERVICE_TOKEN_SHA256"] = sha256Hex("catalog-snapshot-token")
	env["ZAPNA_CORE_CATALOG_CHECKOUT_SNAPSHOT_ACTOR_ID"] = "service:checkout-order"
	env["ZAPNA_CORE_CATALOG_CHECKOUT_SNAPSHOT_TENANT_ID"] = "11111111-1111-4111-8111-111111111111"
	env["ZAPNA_CORE_CATALOG_CHECKOUT_SNAPSHOT_STORE_ID"] = "22222222-2222-4222-8222-222222222222"
	env["ZAPNA_CORE_CATALOG_CHECKOUT_SNAPSHOT_OUTLET_ID"] = "33333333-3333-4333-8333-333333333333"
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("catalog ordering enabled with snapshot service-token auth config should load: %v", err)
	}
	options := productionHTTPOptions(config, testBuildInfo())
	if !options.CatalogGuardSnapshot.OrderingEnabled {
		t.Fatalf("catalog guard snapshot = %#v, want ordering enabled from env", options.CatalogGuardSnapshot)
	}
	if options.CatalogSnapshotDataSource == nil || options.CatalogSnapshotRouteSecurityResolver == nil {
		t.Fatalf("catalog snapshot production options missing datasource/resolver: %#v", options)
	}

	env["ZAPNA_CORE_CATALOG_CHECKOUT_SNAPSHOT_ACTOR_ID"] = "worker@example.com"
	_, err = loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err == nil || !strings.Contains(err.Error(), "catalog checkout snapshot service token auth") {
		t.Fatalf("catalog snapshot unsafe actor ref error = %v, want service-token auth failure", err)
	}
}

func routeRecordByOperationForTest(t *testing.T, operationID string) api.RouteRecord {
	t.Helper()
	for _, candidate := range api.RuntimeRouteRecords(testBuildInfo()) {
		if candidate.OperationID == operationID {
			return candidate
		}
	}
	t.Fatalf("route record %s not found", operationID)
	return api.RouteRecord{}
}

func TestProductionCatalogReadRoutesWireDefaultOffGuardAndPostgresSource(t *testing.T) {
	const tenantID = "11111111-1111-4111-8111-111111111111"
	const storeID = "22222222-2222-4222-8222-222222222222"
	const outletID = "33333333-3333-4333-8333-333333333333"
	const actorID = "44444444-4444-4444-8444-444444444444"

	env := readyProductionEnv()
	env["ZAPNA_DATABASE_URL"] = "postgres://zapna_test:zapna_test@127.0.0.1:1/zapna_test?sslmode=disable&connect_timeout=1"
	env["ZAPNA_CORE_CATALOG_READ_SERVICE_TOKEN_SHA256"] = sha256Hex("catalog-read-token")
	env["ZAPNA_CORE_CATALOG_READ_ACTOR_ID"] = actorID
	env["ZAPNA_CORE_CATALOG_READ_TENANT_ID"] = tenantID
	env["ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET"] = "catalog-read-cursor-secret-with-enough-entropy-024"
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	options := productionHTTPOptions(config, testBuildInfo())
	if options.CatalogReadDataSource == nil {
		t.Fatal("production catalog read data source is nil with ZAPNA_DATABASE_URL configured")
	}
	if !options.CatalogGuardSnapshot.SnapshotAvailable ||
		!options.CatalogGuardSnapshot.SecurityBoundaryInvariant ||
		options.CatalogGuardSnapshot.PublishedReadsEnabled {
		t.Fatalf("catalog guard snapshot = %#v, want available, invariant-held, default-off", options.CatalogGuardSnapshot)
	}
	if options.CatalogReadRouteSecurityResolver == nil {
		t.Fatal("production catalog read route security resolver is nil with catalog auth config")
	}
	if options.CatalogReadPaginationCursorSecret == "" {
		t.Fatal("production catalog read cursor secret is empty with catalog cursor config")
	}
	handler := httpserver.NewWithOptions(testBuildInfo(), options)

	request := httptest.NewRequest(http.MethodGet, "/v1/catalog/categories", nil)
	request.Header.Set("X-Zapna-Tenant-ID", tenantID)
	request.Header.Set(catalog.StoreIDHeader, storeID)
	request.Header.Set(catalog.OutletIDHeader, outletID)
	request.Header.Set("Authorization", "Bearer catalog-read-token")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusNotFound, "catalog.feature_disabled")
}

func TestProductionCatalogReadRouteUsesConfiguredServiceTokenResolver(t *testing.T) {
	const tenantID = "11111111-1111-4111-8111-111111111111"
	const storeID = "22222222-2222-4222-8222-222222222222"
	const outletID = "33333333-3333-4333-8333-333333333333"

	env := readyProductionEnv()
	env["ZAPNA_DATABASE_URL"] = "postgres://zapna_test:zapna_test@127.0.0.1:1/zapna_test?sslmode=disable&connect_timeout=1"
	env["ZAPNA_CORE_CATALOG_READ_SERVICE_TOKEN_SHA256"] = sha256Hex("catalog-read-token")
	env["ZAPNA_CORE_CATALOG_READ_ACTOR_ID"] = "44444444-4444-4444-8444-444444444444"
	env["ZAPNA_CORE_CATALOG_READ_TENANT_ID"] = tenantID
	env["ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET"] = "catalog-read-cursor-secret-with-enough-entropy-024"
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	handler := newProductionHandler(config, testBuildInfo())

	request := httptest.NewRequest(http.MethodGet, "/v1/catalog/categories", nil)
	request.Header.Set("X-Zapna-Tenant-ID", tenantID)
	request.Header.Set(catalog.StoreIDHeader, storeID)
	request.Header.Set(catalog.OutletIDHeader, outletID)
	request.Header.Set("Authorization", "Bearer catalog-read-token")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusNotFound, "catalog.feature_disabled")
}

func TestProductionCatalogReadServiceTokenWorksWhenSessionAuthIsConfigured(t *testing.T) {
	const tenantID = "11111111-1111-4111-8111-111111111111"
	const storeID = "22222222-2222-4222-8222-222222222222"
	const outletID = "33333333-3333-4333-8333-333333333333"
	const actorID = "44444444-4444-4444-8444-444444444444"

	env := readyProductionEnv()
	env["ZAPNA_DATABASE_URL"] = "postgres://zapna_test:zapna_test@127.0.0.1:1/zapna_test?sslmode=disable&connect_timeout=1"
	env["ZAPNA_CORE_CATALOG_READ_SERVICE_TOKEN_SHA256"] = sha256Hex("catalog-read-token")
	env["ZAPNA_CORE_CATALOG_READ_ACTOR_ID"] = actorID
	env["ZAPNA_CORE_CATALOG_READ_TENANT_ID"] = tenantID
	env["ZAPNA_CORE_CATALOG_READ_ACTOR_TYPE"] = "service"
	env["ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET"] = "catalog-read-cursor-secret-with-enough-entropy-024"
	env["ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET"] = "v2-026-production-reference-hmac-key"
	env["ZAPNA_CORE_KRATOS_PUBLIC_URL"] = "https://kratos-public.example.test"
	env["ZAPNA_CORE_KRATOS_ADMIN_URL"] = "https://kratos-admin.example.test"
	env["ZAPNA_CORE_KRATOS_ADMIN_BEARER_TOKEN"] = "kratos-admin-token"
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	options := productionHTTPOptions(config, testBuildInfo())
	record := api.RouteRecord{}
	for _, candidate := range api.RuntimeRouteRecords(testBuildInfo()) {
		if candidate.Method == http.MethodGet && candidate.Path == "/v1/catalog/categories" {
			record = candidate
			break
		}
	}
	if record.OperationID == "" {
		t.Fatal("catalog categories route record not found")
	}
	securityRequest := httptest.NewRequest(http.MethodGet, "/v1/catalog/categories", nil)
	securityRequest.Header.Set("Authorization", "Bearer catalog-read-token")
	security, err := options.CatalogReadRouteSecurityResolver(securityRequest, record)
	if err != nil {
		t.Fatalf("resolve catalog service token with session auth configured: %v", err)
	}
	if security.Actor.ID != actorID || security.Actor.Type != "service" || security.Actor.TenantID != tenantID {
		t.Fatalf("catalog service-token actor = %#v", security.Actor)
	}

	handler := newProductionHandler(config, testBuildInfo())
	request := httptest.NewRequest(http.MethodGet, "/v1/catalog/categories", nil)
	request.Header.Set("X-Zapna-Tenant-ID", tenantID)
	request.Header.Set(catalog.StoreIDHeader, storeID)
	request.Header.Set(catalog.OutletIDHeader, outletID)
	request.Header.Set("Authorization", "Bearer catalog-read-token")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusNotFound, "catalog.feature_disabled")
}

func TestProductionCatalogPublishedReadsEnabledRequiresRuntimeAuthAndCursorConfig(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_CORE_CATALOG_PUBLISHED_READS_ENABLED"] = "true"
	_, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err == nil || !strings.Contains(err.Error(), "ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET") {
		t.Fatalf("catalog reads enabled without cursor secret error = %v", err)
	}

	env["ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET"] = "catalog-read-cursor-secret-with-enough-entropy-024"
	_, err = loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err == nil || !strings.Contains(err.Error(), "session auth or catalog service token auth") {
		t.Fatalf("catalog reads enabled without auth path error = %v", err)
	}

	env["ZAPNA_CORE_CATALOG_READ_SERVICE_TOKEN_SHA256"] = sha256Hex("catalog-read-token")
	env["ZAPNA_CORE_CATALOG_READ_ACTOR_ID"] = "44444444-4444-4444-8444-444444444444"
	env["ZAPNA_CORE_CATALOG_READ_TENANT_ID"] = "11111111-1111-4111-8111-111111111111"
	env["ZAPNA_DATABASE_URL"] = "://not-a-valid-catalog-dsn"
	if _, err = loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup); err == nil || !strings.Contains(err.Error(), "valid catalog database URL") {
		t.Fatalf("catalog reads enabled with malformed database URL error = %v", err)
	}
	env["ZAPNA_DATABASE_URL"] = "postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable"
	if _, err = loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup); err != nil {
		t.Fatalf("catalog reads enabled with service-token auth config should load: %v", err)
	}

	sessionOnly := readyProductionEnv()
	sessionOnly["ZAPNA_CORE_CATALOG_PUBLISHED_READS_ENABLED"] = "true"
	sessionOnly["ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET"] = "catalog-read-cursor-secret-with-enough-entropy-024"
	sessionOnly["ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET"] = "too-short"
	sessionOnly["ZAPNA_CORE_KRATOS_PUBLIC_URL"] = "https://kratos-public.example.test"
	sessionOnly["ZAPNA_CORE_KRATOS_ADMIN_URL"] = "https://kratos-admin.example.test"
	sessionOnly["ZAPNA_CORE_KRATOS_ADMIN_BEARER_TOKEN"] = "kratos-admin-token"
	if _, err = loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, sessionOnly.lookup); err == nil || !strings.Contains(err.Error(), "session auth or catalog service token auth") {
		t.Fatalf("catalog reads enabled with invalid session auth secret error = %v", err)
	}
}

func TestProductionCatalogPublishedReadGuardCanBeEnabledFromConfig(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_DATABASE_URL"] = "postgres://zapna_test:zapna_test@127.0.0.1:1/zapna_test?sslmode=disable&connect_timeout=1"
	env["ZAPNA_CORE_CATALOG_PUBLISHED_READS_ENABLED"] = "true"
	env["ZAPNA_CORE_CATALOG_READ_SERVICE_TOKEN_SHA256"] = sha256Hex("catalog-read-token")
	env["ZAPNA_CORE_CATALOG_READ_ACTOR_ID"] = "44444444-4444-4444-8444-444444444444"
	env["ZAPNA_CORE_CATALOG_READ_TENANT_ID"] = "11111111-1111-4111-8111-111111111111"
	env["ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET"] = "catalog-read-cursor-secret-with-enough-entropy-024"
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	options := productionHTTPOptions(config, testBuildInfo())
	if !options.CatalogGuardSnapshot.PublishedReadsEnabled {
		t.Fatalf("catalog guard snapshot = %#v, want published reads enabled from env", options.CatalogGuardSnapshot)
	}
	if options.CatalogReadDataSource == nil {
		t.Fatal("production catalog read data source is nil when published reads are enabled")
	}
	if options.CatalogReadRouteSecurityResolver == nil {
		t.Fatal("production catalog read route security resolver is nil when published reads are enabled")
	}
	if options.CatalogReadPaginationCursorSecret == "" {
		t.Fatal("production catalog read cursor secret is empty when published reads are enabled")
	}
}

func TestProductionCatalogCustomerReadRuntimesBindImageReadiness(t *testing.T) {
	if productionCatalogPublishedReadRuntime().ImageReadinessResolver == nil {
		t.Fatal("production published-read image readiness resolver is nil")
	}
	if productionCatalogSnapshotRuntime().ImageReadinessResolver == nil {
		t.Fatal("production checkout-snapshot image readiness resolver is nil")
	}
	if productionCatalogVisibilityRuntime().ImageReadinessResolver == nil {
		t.Fatal("production visibility image readiness resolver is nil")
	}
}

func TestProductionSourceTruthDiagnosticsRouteUsesConfiguredSupportTokenScope(t *testing.T) {
	const storeID = "11111111-1111-4111-8111-111111111111"
	const outletID = "22222222-2222-4222-8222-222222222222"
	const supportActorID = "55555555-5555-4555-8555-555555555555"
	const supportCaseID = "33333333-3333-4333-8333-333333333333"
	env := readyProductionEnv()
	env["ZAPNA_CORE_SOURCE_TRUTH_DIAGNOSTICS_ENABLED"] = "true"
	env["ZAPNA_CORE_SOURCE_TRUTH_DIAGNOSTICS_SUPPORT_TOKEN_SHA256"] = sha256Hex("support-token")
	env["ZAPNA_CORE_SOURCE_TRUTH_DIAGNOSTICS_SUPPORT_ACTOR_ID"] = supportActorID
	env["ZAPNA_CORE_SOURCE_TRUTH_DIAGNOSTICS_SUPPORT_STORE_ID"] = storeID
	env["ZAPNA_CORE_SOURCE_TRUTH_DIAGNOSTICS_SUPPORT_OUTLET_ID"] = outletID
	env["ZAPNA_CORE_SOURCE_TRUTH_DIAGNOSTICS_SUPPORT_CASE_ID"] = supportCaseID
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	reader := &recordingMainSupportEventReader{events: []sourcetruth.GuardrailEvent{
		{
			EventID:       "44444444-4444-4444-8444-444444444444",
			StoreID:       storeID,
			OutletID:      outletID,
			SourceSpec:    sourcetruth.SourceSpecV2024,
			GuardrailCode: sourcetruth.GuardrailPublishedCatalogRequiredCheckout,
			Result:        sourcetruth.CheckResultPassed,
			SafeRef:       "listing:listing-001",
			CreatedAt:     time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC),
		},
	}}
	options := productionHTTPOptions(config, testBuildInfo())
	options.SourceTruthDiagnosticsEventReader = reader
	options.IdempotencyAuditWriter = &audit.MemoryWriter{}
	handler := httpserver.NewWithOptions(testBuildInfo(), options)

	request := httptest.NewRequest(http.MethodGet, "/v1/support/source-truth/diagnostics/"+storeID+"/"+outletID+"?case_id="+supportCaseID, nil)
	request.RemoteAddr = "10.0.0.10:12345"
	request.Header.Set("Authorization", "Bearer support-token")
	request.Header.Set("X-Zapna-Tenant-ID", storeID)
	request.Header.Set(sourcetruth.DiagnosticsActorIDHeader, "99999999-9999-4999-8999-999999999999")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("source truth diagnostics production status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if reader.filter.ActorID != supportActorID ||
		reader.filter.SupportCaseID != supportCaseID ||
		reader.filter.SupportCaseStoreID != storeID ||
		reader.filter.SupportCaseOutletID != outletID {
		t.Fatalf("diagnostics reader filter = %#v", reader.filter)
	}
	if options.SourceTruthDiagnosticsRouteSecurityResolver == nil {
		t.Fatal("production source truth diagnostics route security resolver is nil")
	}
	var record api.RouteRecord
	for _, candidate := range api.RuntimeRouteRecords(testBuildInfo()) {
		if candidate.OperationID == "getSourceTruthDiagnostics" {
			record = candidate
			break
		}
	}
	if record.OperationID == "" {
		t.Fatal("source truth diagnostics route record not found")
	}
	unauthorized := httptest.NewRequest(http.MethodGet, "/v1/support/source-truth/diagnostics/"+storeID+"/"+outletID+"?case_id="+supportCaseID, nil)
	unauthorized.Header.Set("Authorization", "Bearer wrong-token")
	if _, err := options.SourceTruthDiagnosticsRouteSecurityResolver(unauthorized, record); !errors.Is(err, authz.ErrCapabilityMissing) {
		t.Fatalf("unauthorized diagnostics support token error = %v, want capability denial", err)
	}

	wrongCase := httptest.NewRequest(http.MethodGet, "/v1/support/source-truth/diagnostics/"+storeID+"/"+outletID+"?case_id=66666666-6666-4666-8666-666666666666", nil)
	wrongCase.Header.Set("Authorization", "Bearer support-token")
	if _, err := options.SourceTruthDiagnosticsRouteSecurityResolver(wrongCase, record); !errors.Is(err, authz.ErrCapabilityMissing) {
		t.Fatalf("wrong diagnostics support case error = %v, want capability denial", err)
	}

	wrongOutlet := httptest.NewRequest(http.MethodGet, "/v1/support/source-truth/diagnostics/"+storeID+"/66666666-6666-4666-8666-666666666666?case_id="+supportCaseID, nil)
	wrongOutlet.RemoteAddr = "10.0.0.10:12345"
	wrongOutlet.Header.Set("Authorization", "Bearer support-token")
	wrongOutletResponse := httptest.NewRecorder()
	handler.ServeHTTP(wrongOutletResponse, wrongOutlet)
	assertProblem(t, wrongOutletResponse, http.StatusForbidden, "auth.capability_denied")
}

func TestProductionSourceTruthDiagnosticsRouteMissingConfigFailsClosed(t *testing.T) {
	const storeID = "11111111-1111-4111-8111-111111111111"
	const outletID = "22222222-2222-4222-8222-222222222222"
	const supportCaseID = "33333333-3333-4333-8333-333333333333"
	env := readyProductionEnv()
	env["ZAPNA_CORE_SOURCE_TRUTH_DIAGNOSTICS_ENABLED"] = "true"
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	config.AuditWriter = &audit.MemoryWriter{}
	config.IdempotencyStore = idempotency.NewMemoryStore()
	handler := newProductionHandler(config, testBuildInfo())

	request := httptest.NewRequest(http.MethodGet, "/v1/support/source-truth/diagnostics/"+storeID+"/"+outletID+"?case_id="+supportCaseID, nil)
	request.RemoteAddr = "10.0.0.10:12345"
	request.Header.Set("Authorization", "Bearer support-token")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusForbidden, "auth.capability_denied")
}

func TestProductionSourceTruthGuardrailRouteMissingConfigFailsClosed(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_CORE_ADMIN_BEARER_TOKEN_SHA256"] = sha256Hex("admin-token")
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	config.IdempotencyStore = idempotency.NewMemoryStore()
	config.AuditWriter = &audit.MemoryWriter{}
	handler := newProductionHandler(config, testBuildInfo())
	body := `{
		"store_id": "11111111-1111-4111-8111-111111111111",
		"outlet_id": "22222222-2222-4222-8222-222222222222",
		"source_spec": "V2-024",
		"current_state": "zapna_published_authority",
		"proposed_action": "checkout_authority",
		"safe_ref": "listing:listing-001"
	}`
	request := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(body))
	request.RemoteAddr = "10.0.0.10:12345"
	request.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
	request.Header.Set("Authorization", "Bearer source-truth-token")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "source-truth-missing-config")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusForbidden, "auth.capability_denied")
}

func TestProductionSourceTruthGuardrailRouteWithoutEventStoreFailsPersistenceUnavailable(t *testing.T) {
	const storeID = "11111111-1111-4111-8111-111111111111"
	const outletID = "22222222-2222-4222-8222-222222222222"
	env := readyProductionEnv()
	env["ZAPNA_CORE_ADMIN_BEARER_TOKEN_SHA256"] = sha256Hex("source-truth-token")
	env["ZAPNA_CORE_SOURCE_TRUTH_GUARDRAIL_SERVICE_TOKEN_SHA256"] = sha256Hex("source-truth-token")
	env["ZAPNA_CORE_SOURCE_TRUTH_GUARDRAIL_STORE_ID"] = storeID
	env["ZAPNA_CORE_SOURCE_TRUTH_GUARDRAIL_OUTLET_ID"] = outletID
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	config.RegistryDatabaseURL = ""
	config.IdempotencyStore = idempotency.NewMemoryStore()
	config.AuditWriter = &audit.MemoryWriter{}
	handler := newProductionHandler(config, testBuildInfo())
	body := `{
		"store_id": "11111111-1111-4111-8111-111111111111",
		"outlet_id": "22222222-2222-4222-8222-222222222222",
		"source_spec": "V2-024",
		"current_state": "zapna_published_authority",
		"proposed_action": "checkout_authority",
		"safe_ref": "listing:listing-001"
	}`
	request := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(body))
	request.RemoteAddr = "10.0.0.10:12345"
	request.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
	request.Header.Set("Authorization", "Bearer source-truth-token")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "source-truth-no-event-store")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusServiceUnavailable, "audit.write_unavailable")
}

func TestProductionHandlerWiresAdminServiceWhenRegistryDatabaseConfigured(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_DATABASE_URL"] = "postgres://zapna_test:zapna_test@127.0.0.1:1/zapna_test?sslmode=disable&connect_timeout=1"
	env["ZAPNA_CORE_ADMIN_BEARER_TOKEN_SHA256"] = sha256Hex("admin-token")
	env["ZAPNA_CORE_ADMIN_CAPABILITIES"] = apiversioning.CapabilityAPIVersioningRead
	env["ZAPNA_CORE_ADMIN_CONTEXT_HMAC_SECRET"] = "test-admin-context-secret"
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	handler := newProductionHandler(config, testBuildInfo())
	request := httptest.NewRequest(http.MethodGet, "/v1/admin/api-versioning/namespaces", nil)
	request.Header.Set("Authorization", "Bearer admin-token")
	setSignedAdminContextForTest(t, request, "test-admin-context-secret", map[string]any{
		"actor_id":     "00000000-0000-4000-8000-000000050001",
		"actor_type":   apiversioning.ActorTypeHuman,
		"capabilities": []string{apiversioning.CapabilityAPIVersioningRead},
		"expires_at":   time.Now().UTC().Add(time.Minute).Format(time.RFC3339),
	})
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code == http.StatusServiceUnavailable && strings.Contains(response.Body.String(), "api_versioning_admin_store") {
		t.Fatalf("production admin route used dependency-unready fallback instead of wired store: %s", response.Body.String())
	}
}

func TestProductionHandlerWiresSessionServiceWhenAuthConfigPresent(t *testing.T) {
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i + 31)
	}
	publicKey := ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey)
	keyConfig, err := json.Marshal([]map[string]string{{
		"kid":        "step-up-session-2026-06-a",
		"x":          base64.RawURLEncoding.EncodeToString(publicKey),
		"publish_at": "2026-06-29T08:00:00Z",
	}})
	if err != nil {
		t.Fatalf("marshal key config: %v", err)
	}
	signingKeyConfig, err := json.Marshal(map[string]string{
		"kid":        "step-up-session-2026-06-a",
		"d":          base64.RawURLEncoding.EncodeToString(seed),
		"x":          base64.RawURLEncoding.EncodeToString(publicKey),
		"publish_at": "2026-06-29T08:00:00Z",
	})
	if err != nil {
		t.Fatalf("marshal signing key config: %v", err)
	}
	env := readyProductionEnv()
	env["ZAPNA_DATABASE_URL"] = "postgres://zapna_test:zapna_test@127.0.0.1:1/zapna_test?sslmode=disable&connect_timeout=1"
	env["ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET"] = "v2-026-production-reference-hmac-key"
	env["ZAPNA_CORE_KRATOS_PUBLIC_URL"] = "https://kratos-public.example.test"
	env["ZAPNA_CORE_KRATOS_ADMIN_URL"] = "https://kratos-admin.example.test"
	env["ZAPNA_CORE_STEP_UP_TOKEN_ISSUER"] = "https://api.zapna.test"
	env["ZAPNA_CORE_STEP_UP_JWKS_PUBLIC_KEYS_JSON"] = string(keyConfig)
	env["ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON"] = string(signingKeyConfig)
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	if service := newProductionSessionService(config); service != nil {
		t.Fatalf("production session service must fail closed without Kratos admin bearer token")
	}
	env["ZAPNA_CORE_KRATOS_ADMIN_BEARER_TOKEN"] = "kratos-admin-token"
	config, err = loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config with bearer: %v", err)
	}
	if service := newProductionSessionService(config); service == nil {
		t.Fatalf("production session service is nil when auth DB, HMAC, Kratos URLs, Kratos admin bearer, step-up issuer, and JWKS are configured")
	} else if typed, ok := service.(*authstepup.SessionService); !ok ||
		typed.ProtectedRouteGuard == nil ||
		typed.ProtectedRouteGuard.Metrics == nil ||
		typed.StepUpProofVerifier == nil ||
		typed.TargetLoader == nil ||
		typed.KratosRevoker == nil {
		t.Fatalf("production session service must wire protected guard, guard metrics, proof verifier, target loader, and Kratos revoker, got %#v", service)
	}
	challengeService := newProductionStepUpChallengeService(config)
	if challengeService == nil {
		t.Fatalf("production step-up challenge service is nil when auth DB, HMAC, and Kratos public URL are configured")
	} else if typed, ok := challengeService.(*authstepup.StepUpChallengeService); !ok ||
		typed.Metrics == nil ||
		typed.ProofEvidenceVerifier == nil ||
		typed.TokenStore == nil ||
		typed.TokenSigner == nil ||
		!typed.ReferenceHasher.Available() {
		t.Fatalf("production step-up challenge service must wire latency metrics, proof verifier, token store, signer, and hasher, got %#v", challengeService)
	}
	if service := newProductionTOTPService(config, challengeService); service == nil {
		t.Fatalf("production TOTP service is nil when step-up and Kratos HTTPS authority are configured")
	}
}

func TestProductionStepUpChallengeGatesFailClosedWithoutAuthoritativeRiskAndProof(t *testing.T) {
	ready := api.NewStaticReadinessChecker(
		api.DependencyStatus{Name: api.DependencyAuthOTPDecisionStore, Ready: true},
		api.DependencyStatus{Name: api.DependencyAuthOTPProofProvider, Ready: true},
	)
	risk := productionStepUpChallengeRiskChecker{Readiness: ready}
	baseRiskInput := authstepup.StepUpChallengeRiskInput{
		ActionKey:       authstepup.StepUpActionSessionReadAny,
		ActorID:         "11111111-1111-4111-8111-111111111111",
		ActorType:       authstepup.ActorTypePlatformMember,
		SessionID:       "zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd",
		DeviceBindingID: "22222222-2222-4222-8222-222222222222",
		TargetType:      "platform_case",
		TargetID:        "33333333-3333-4333-8333-333333333333",
		TargetHash:      "v1:test:9QhVaZv_Jp4zzya31PDfm3fEoar-VlmyNvaprUOavLs",
		RequestID:       "44444444-4444-4444-8444-444444444444",
	}

	missingSourceDecision, err := risk.EvaluateStepUpChallengeRisk(context.Background(), baseRiskInput)
	if err != nil {
		t.Fatalf("missing source risk check returned error: %v", err)
	}
	if missingSourceDecision.Allowed || missingSourceDecision.Code != authstepup.CodeProviderUnavailableFailClosed {
		t.Fatalf("missing source risk decision = %#v, want fail-closed provider unavailable", missingSourceDecision)
	}

	risk.PhoneRiskSource = fakeProductionPhoneRiskSource{risk: authstepup.PhoneRisk{State: authstepup.PhoneRiskStateClear}, found: true}
	staffDecision, err := risk.EvaluateStepUpChallengeRisk(context.Background(), baseRiskInput)
	if err != nil {
		t.Fatalf("staff clear risk check returned error: %v", err)
	}
	if !staffDecision.Allowed || staffDecision.RiskDecisionID == "" || staffDecision.RiskDecisionID == "00000000-0000-0000-0000-000000000000" {
		t.Fatalf("staff clear risk decision = %#v, want allowed with non-zero decision id", staffDecision)
	}

	customerInput := baseRiskInput
	customerInput.ActorType = authstepup.ActorTypeCustomer
	risk.PhoneRiskSource = fakeProductionPhoneRiskSource{}
	customerDecision, err := risk.EvaluateStepUpChallengeRisk(context.Background(), customerInput)
	if err != nil {
		t.Fatalf("customer risk check returned error: %v", err)
	}
	if customerDecision.Allowed || customerDecision.Code != authstepup.CodeProviderUnavailableFailClosed {
		t.Fatalf("customer risk decision = %#v, want fail-closed without authoritative phone risk", customerDecision)
	}

	risk.PhoneRiskSource = fakeProductionPhoneRiskSource{risk: authstepup.PhoneRisk{State: authstepup.PhoneRiskStateRecentPort}, found: true}
	simSwapDecision, err := risk.EvaluateStepUpChallengeRisk(context.Background(), customerInput)
	if err != nil {
		t.Fatalf("sim-swap risk check returned error: %v", err)
	}
	if simSwapDecision.Allowed || simSwapDecision.Code != authstepup.CodeSIMSwapRisk || simSwapDecision.ReasonCode != "sim_swap_risk" {
		t.Fatalf("sim-swap risk decision = %#v, want auth.sim_swap_risk", simSwapDecision)
	}

	risk.PhoneRiskSource = fakeProductionPhoneRiskSource{risk: authstepup.PhoneRisk{State: authstepup.PhoneRiskStateRecycledSuspected}, found: true}
	recycledDecision, err := risk.EvaluateStepUpChallengeRisk(context.Background(), customerInput)
	if err != nil {
		t.Fatalf("recycled risk check returned error: %v", err)
	}
	if recycledDecision.Allowed || recycledDecision.Code != authstepup.CodeRecycledNumberRisk || recycledDecision.ReasonCode != "recycled_number_risk" {
		t.Fatalf("recycled risk decision = %#v, want auth.recycled_number_risk", recycledDecision)
	}

	proofGate := productionStepUpChallengeProofGate{Readiness: ready}
	proofDecision, err := proofGate.EvaluateStepUpChallengeProof(context.Background(), authstepup.StepUpChallengeProofInput{
		ActionKey: authstepup.StepUpActionSessionReadAny,
		Policy:    authstepup.ProofPolicyStaffTOTPOrWebAuthn,
		ActorType: authstepup.ActorTypePlatformMember,
		Methods:   []string{string(authstepup.ProofMethodTOTP)},
		RequestID: baseRiskInput.RequestID,
	})
	if err != nil {
		t.Fatalf("proof gate returned error: %v", err)
	}
	if !proofDecision.Available {
		t.Fatalf("proof decision = %#v, want available when provider readiness is green", proofDecision)
	}

	proofDown := productionStepUpChallengeProofGate{Readiness: api.NewStaticReadinessChecker(api.DependencyStatus{Name: api.DependencyAuthOTPProofProvider, Ready: false})}
	downDecision, err := proofDown.EvaluateStepUpChallengeProof(context.Background(), authstepup.StepUpChallengeProofInput{
		ActionKey: authstepup.StepUpActionSessionReadAny,
		Policy:    authstepup.ProofPolicyStaffTOTPOrWebAuthn,
		ActorType: authstepup.ActorTypePlatformMember,
		Methods:   []string{string(authstepup.ProofMethodTOTP)},
		RequestID: baseRiskInput.RequestID,
	})
	if err != nil {
		t.Fatalf("proof-down gate returned error: %v", err)
	}
	if downDecision.Available || downDecision.Code != authstepup.CodeProviderUnavailableFailClosed {
		t.Fatalf("proof-down decision = %#v, want fail-closed provider unavailable", downDecision)
	}
}

func TestDevelopmentDemoStepUpPhoneRiskSourceAllowsOnlyMissingDemoRisk(t *testing.T) {
	input := authstepup.StepUpChallengeRiskInput{
		ActorID:   "11111111-1111-4111-8111-111111111111",
		ActorType: authstepup.ActorTypeTenantMember,
		RequestID: "22222222-2222-4222-8222-222222222222",
	}
	missing := authstepup.PhoneRisk{
		PhoneHMAC:     []byte(strings.Repeat("b", 32)),
		State:         authstepup.PhoneRiskStateProviderUnknown,
		LastCheckedAt: time.Now().UTC(),
	}
	source := developmentDemoStepUpPhoneRiskSource{
		Base: fakeProductionPhoneRiskSource{risk: missing, found: true},
	}
	risk, found, err := source.LookupActorPhoneRisk(context.Background(), input)
	if err != nil {
		t.Fatalf("LookupActorPhoneRisk missing demo risk: %v", err)
	}
	if !found ||
		risk.State != authstepup.PhoneRiskStateClear ||
		risk.Source != authstepup.PhoneRiskSourceManual ||
		len(risk.Reasons) != 1 ||
		risk.Reasons[0] != "none" {
		t.Fatalf("demo missing-risk decision = %#v, found=%t", risk, found)
	}

	authoritativeUnknown := missing
	authoritativeUnknown.Source = authstepup.PhoneRiskSourceProviderOutage
	authoritativeUnknown.Reasons = []string{"provider_unknown"}
	source.Base = fakeProductionPhoneRiskSource{risk: authoritativeUnknown, found: true}
	risk, found, err = source.LookupActorPhoneRisk(context.Background(), input)
	if err != nil {
		t.Fatalf("LookupActorPhoneRisk authoritative unknown: %v", err)
	}
	if !found ||
		risk.State != authstepup.PhoneRiskStateProviderUnknown ||
		risk.Source != authstepup.PhoneRiskSourceProviderOutage {
		t.Fatalf("authoritative provider risk was weakened: %#v, found=%t", risk, found)
	}

	locked := missing
	locked.State = authstepup.PhoneRiskStateBlocklisted
	locked.Source = authstepup.PhoneRiskSourceManual
	locked.Reasons = []string{"blocklisted"}
	source.Base = fakeProductionPhoneRiskSource{risk: locked, found: true}
	risk, found, err = source.LookupActorPhoneRisk(context.Background(), input)
	if err != nil {
		t.Fatalf("LookupActorPhoneRisk locked risk: %v", err)
	}
	if !found || risk.State != authstepup.PhoneRiskStateBlocklisted {
		t.Fatalf("locked phone risk was weakened: %#v, found=%t", risk, found)
	}
}

func TestProductionStepUpCapabilitySourceRequiresScopedDatabase(t *testing.T) {
	var _ authstepup.TargetCapabilitySource = productionStepUpCapabilitySource{}
	source := productionStepUpCapabilitySource{}
	actor := authstepup.ActorBinding{ActorID: "11111111-1111-4111-8111-111111111111", ActorType: authstepup.ActorTypeTenantMember}

	if _, err := source.CurrentCapabilitySnapshot(context.Background(), actor, "22222222-2222-4222-8222-222222222222"); err == nil {
		t.Fatalf("CurrentCapabilitySnapshot without DB succeeded")
	}
	if _, err := source.LookupTenantCapability(context.Background(), actor, "22222222-2222-4222-8222-222222222222", "tenant.payout_config.write"); err == nil {
		t.Fatalf("LookupTenantCapability without DB succeeded")
	}
	if _, err := source.LookupCaseCapability(context.Background(), actor, "33333333-3333-4333-8333-333333333333", "compliance.query.run"); err == nil {
		t.Fatalf("LookupCaseCapability without DB succeeded")
	}
}

func TestProductionStepUpTargetSourceUsesTenantScopedResourceAuthority(t *testing.T) {
	actorID := "11111111-1111-4111-8111-111111111111"
	tenantID := "22222222-2222-4222-8222-222222222222"
	database := &recordingResourceAuthorityDB{
		rows: map[string]coredb.AuthStepUpResourceAuthority{
			"payment_method:pm_tenant": {
				TargetType: "payment_method",
				TargetID:   "pm_tenant",
				TenantID:   coredb.NullableUUID{String: tenantID, Valid: true},
				Status:     "active",
			},
			"payment_method:pm_owner": {
				TargetType:   "payment_method",
				TargetID:     "pm_owner",
				OwnerActorID: coredb.NullableUUID{String: actorID, Valid: true},
				Status:       "active",
			},
		},
	}
	source := productionStepUpTargetSource{DB: database}
	ctx := authstepup.ContextWithTargetLookup(context.Background(), authstepup.TargetLookupContext{
		RequestID:          "33333333-3333-4333-8333-333333333333",
		ActorID:            actorID,
		CandidateTenantIDs: []string{tenantID},
	})

	tenantTarget, err := source.LoadStepUpResourceTarget(ctx, "payment_method", "pm_tenant")
	if err != nil {
		t.Fatalf("LoadStepUpResourceTarget tenant row: %v", err)
	}
	if !tenantTarget.Exists || tenantTarget.TenantID != tenantID {
		t.Fatalf("tenant target = %#v", tenantTarget)
	}
	if !database.queriedTenant(tenantID) {
		t.Fatalf("resource authority was not queried under tenant context: %#v", database.queries)
	}

	ownerTarget, err := source.LoadStepUpResourceTarget(authstepup.ContextWithTargetLookup(context.Background(), authstepup.TargetLookupContext{
		RequestID: "33333333-3333-4333-8333-333333333334",
		ActorID:   actorID,
	}), "payment_method", "pm_owner")
	if err != nil {
		t.Fatalf("LoadStepUpResourceTarget owner row: %v", err)
	}
	if !ownerTarget.Exists || ownerTarget.OwnerActorID != actorID || ownerTarget.TenantID != "" {
		t.Fatalf("owner target = %#v", ownerTarget)
	}
}

type fakeProductionPhoneRiskSource struct {
	risk  authstepup.PhoneRisk
	found bool
	err   error
}

func (f fakeProductionPhoneRiskSource) LookupActorPhoneRisk(context.Context, authstepup.StepUpChallengeRiskInput) (authstepup.PhoneRisk, bool, error) {
	return f.risk, f.found, f.err
}

type recordingResourceAuthorityDB struct {
	rows    map[string]coredb.AuthStepUpResourceAuthority
	queries []resourceAuthorityQuery
}

type resourceAuthorityQuery struct {
	TenantID   string
	ActorID    string
	TargetType string
	TargetID   string
}

func (d *recordingResourceAuthorityDB) Begin(context.Context) (coredb.Tx, error) {
	return &recordingResourceAuthorityTx{db: d}, nil
}

func (d *recordingResourceAuthorityDB) QueryRow(context.Context, string, ...any) pgx.Row {
	panic("direct QueryRow is not used by production resource authority tests")
}

func (d *recordingResourceAuthorityDB) queriedTenant(tenantID string) bool {
	for _, query := range d.queries {
		if query.TenantID == tenantID {
			return true
		}
	}
	return false
}

type recordingResourceAuthorityTx struct {
	db       *recordingResourceAuthorityDB
	tenantID string
	actorID  string
}

func (tx *recordingResourceAuthorityTx) Exec(_ context.Context, statement string, _ ...any) (pgconn.CommandTag, error) {
	if strings.HasPrefix(statement, "SET LOCAL app.tenant_id = ") {
		tx.tenantID = strings.Trim(statement[len("SET LOCAL app.tenant_id = "):], "'")
	}
	if strings.HasPrefix(statement, "SET LOCAL app.actor_id = ") {
		tx.actorID = strings.Trim(statement[len("SET LOCAL app.actor_id = "):], "'")
	}
	return pgconn.CommandTag{}, nil
}

func (tx *recordingResourceAuthorityTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	panic("Query is not used by production resource authority tests")
}

func (tx *recordingResourceAuthorityTx) QueryRow(_ context.Context, _ string, args ...any) pgx.Row {
	targetType, _ := args[0].(string)
	targetID, _ := args[1].(string)
	tx.db.queries = append(tx.db.queries, resourceAuthorityQuery{
		TenantID:   tx.tenantID,
		ActorID:    tx.actorID,
		TargetType: targetType,
		TargetID:   targetID,
	})
	row, ok := tx.db.rows[targetType+":"+targetID]
	if !ok {
		return resourceAuthorityRow{err: pgx.ErrNoRows}
	}
	if row.TenantID.Valid && tx.tenantID == row.TenantID.String {
		return resourceAuthorityRow{row: row}
	}
	if !row.TenantID.Valid && row.OwnerActorID.Valid && tx.tenantID == coredb.PlatformTenantID && tx.actorID == row.OwnerActorID.String {
		return resourceAuthorityRow{row: row}
	}
	return resourceAuthorityRow{err: pgx.ErrNoRows}
}

func (tx *recordingResourceAuthorityTx) Commit(context.Context) error {
	return nil
}

func (tx *recordingResourceAuthorityTx) Rollback(context.Context) error {
	return nil
}

type resourceAuthorityRow struct {
	row coredb.AuthStepUpResourceAuthority
	err error
}

func (r resourceAuthorityRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	*(dest[0].(*string)) = r.row.TargetType
	*(dest[1].(*string)) = r.row.TargetID
	*(dest[2].(*string)) = r.row.TenantID.String
	*(dest[3].(*bool)) = r.row.TenantID.Valid
	*(dest[4].(*string)) = r.row.OwnerActorID.String
	*(dest[5].(*bool)) = r.row.OwnerActorID.Valid
	*(dest[6].(*string)) = r.row.Status
	*(dest[7].(*sql.NullTime)) = r.row.SoftDeletedAt
	return nil
}

func TestProductionAdminResolverRequiresSignedStepUpEvidence(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_CORE_ADMIN_BEARER_TOKEN_SHA256"] = sha256Hex("admin-token")
	env["ZAPNA_CORE_ADMIN_ACTOR_ID"] = "00000000-0000-4000-8000-000000050001"
	env["ZAPNA_CORE_ADMIN_CAPABILITIES"] = apiversioning.CapabilityAPIVersioningNamespaceWrite
	env["ZAPNA_CORE_ADMIN_STEP_UP"] = "true"
	env["ZAPNA_CORE_ADMIN_CONTEXT_HMAC_SECRET"] = "test-admin-context-secret"
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	resolver := productionAdminContextResolver(config)
	if resolver == nil {
		return
	}
	request := httptest.NewRequest(http.MethodPost, "/v1/admin/api-versioning/namespaces", nil)
	request.Header.Set("Authorization", "Bearer admin-token")

	actor, err := resolver(request, "00000000-0000-4000-8000-000000050998")
	if err == nil && actor.FreshStepUp {
		t.Fatalf("resolver accepted static env step-up without signed per-request evidence: %#v", actor)
	}
}

func TestProductionReadinessFailsClosedWhenDependencyNotWired(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_CORE_ADMIN_BEARER_TOKEN_SHA256"] = sha256Hex("admin-token")
	delete(env, "ZAPNA_CORE_READINESS_AUDIT_SINK")
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	handler := newProductionHandler(config, testBuildInfo())

	request := httptest.NewRequest(http.MethodGet, "/readiness", nil)
	authorizeInternalControlRequest(request, "system.readiness.read")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusServiceUnavailable, "system.dependency_unready")
	if !strings.Contains(response.Body.String(), api.DependencyAuditSink) {
		t.Fatalf("readiness response missing audit sink dependency: %s", response.Body.String())
	}
}

func TestProductionReadinessFailsClosedWhenOTPPipelineNotWired(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_CORE_ADMIN_BEARER_TOKEN_SHA256"] = sha256Hex("admin-token")
	delete(env, "ZAPNA_CORE_READINESS_AUTH_OTP_PROOF_PROVIDER")
	delete(env, "ZAPNA_CORE_READINESS_AUTH_OTP_ACCOUNT_RESOLVER")
	delete(env, "ZAPNA_CORE_READINESS_AUTH_OTP_DECISION_STORE")
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	handler := newProductionHandler(config, testBuildInfo())

	request := httptest.NewRequest(http.MethodGet, "/readiness", nil)
	authorizeInternalControlRequest(request, "system.readiness.read")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusServiceUnavailable, "system.dependency_unready")
	body := response.Body.String()
	for _, dependency := range []string{"auth_otp_proof_provider", "auth_otp_account_resolver", "auth_otp_decision_store"} {
		if !strings.Contains(body, dependency) {
			t.Fatalf("readiness response missing %s dependency: %s", dependency, body)
		}
	}
}

func TestRuntimeReadinessOverridesConfiguredOTPGreenWhenServiceConstructionFails(t *testing.T) {
	checker := runtimeDependencyReadinessChecker{
		base: api.NewStaticReadinessChecker(
			api.DependencyStatus{Name: api.DependencyAuthOTPProofProvider, Ready: true},
			api.DependencyStatus{Name: api.DependencyAuthOTPAccountResolver, Ready: true},
			api.DependencyStatus{Name: api.DependencyAuthOTPDecisionStore, Ready: true},
		),
		failures: map[string]string{
			api.DependencyAuthOTPProofProvider:   "runtime service unavailable",
			api.DependencyAuthOTPAccountResolver: "runtime service unavailable",
			api.DependencyAuthOTPDecisionStore:   "runtime service unavailable",
		},
	}
	for _, status := range checker.Check(context.Background()) {
		if status.Ready || status.Detail != "runtime service unavailable" {
			t.Fatalf("runtime readiness status = %#v, want fail-closed runtime override", status)
		}
	}
}

func TestProductionReadinessFailsClosedWhenAuthSessionPipelineNotWired(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_CORE_ADMIN_BEARER_TOKEN_SHA256"] = sha256Hex("admin-token")
	delete(env, "ZAPNA_CORE_READINESS_AUTH_SESSION_SERVICE")
	delete(env, "ZAPNA_CORE_READINESS_AUTH_KRATOS_PUBLIC")
	delete(env, "ZAPNA_CORE_READINESS_AUTH_KRATOS_ADMIN")
	delete(env, "ZAPNA_CORE_READINESS_AUTH_REFERENCE_HASHER")
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	handler := newProductionHandler(config, testBuildInfo())

	request := httptest.NewRequest(http.MethodGet, "/readiness", nil)
	authorizeInternalControlRequest(request, "system.readiness.read")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusServiceUnavailable, "system.dependency_unready")
	body := response.Body.String()
	for _, dependency := range []string{"auth_session_service", "auth_kratos_public", "auth_kratos_admin", "auth_reference_hasher"} {
		if !strings.Contains(body, dependency) {
			t.Fatalf("readiness response missing %s dependency: %s", dependency, body)
		}
	}
}

func TestProductionReadinessFailsClosedWhenStepUpTokenPipelineNotWired(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_CORE_ADMIN_BEARER_TOKEN_SHA256"] = sha256Hex("admin-token")
	delete(env, "ZAPNA_CORE_READINESS_AUTH_STEP_UP_TOKEN_ISSUER")
	delete(env, "ZAPNA_CORE_READINESS_AUTH_STEP_UP_JWKS")
	delete(env, "ZAPNA_CORE_READINESS_AUTH_STEP_UP_SIGNING_KEY")
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	handler := newProductionHandler(config, testBuildInfo())

	request := httptest.NewRequest(http.MethodGet, "/readiness", nil)
	authorizeInternalControlRequest(request, "system.readiness.read")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusServiceUnavailable, "system.dependency_unready")
	body := response.Body.String()
	for _, dependency := range []string{"auth_step_up_token_issuer", "auth_step_up_jwks", "auth_step_up_signing_key"} {
		if !strings.Contains(body, dependency) {
			t.Fatalf("readiness response missing %s dependency: %s", dependency, body)
		}
	}
}

func TestProductionRuntimeConfigRequiresStepUpTokenSigningPipeline(t *testing.T) {
	for _, tc := range []struct {
		name    string
		env     string
		wantErr string
	}{
		{name: "issuer", env: "ZAPNA_CORE_STEP_UP_TOKEN_ISSUER", wantErr: "ZAPNA_CORE_STEP_UP_TOKEN_ISSUER"},
		{name: "jwks", env: "ZAPNA_CORE_STEP_UP_JWKS_PUBLIC_KEYS_JSON", wantErr: "ZAPNA_CORE_STEP_UP_JWKS_PUBLIC_KEYS_JSON"},
		{name: "signing key", env: "ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON", wantErr: "ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := readyProductionEnv()
			delete(env, tc.env)

			_, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)

			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("loadRuntimeConfig error = %v, want mention %s", err, tc.wantErr)
			}
		})
	}
}

func TestProductionRuntimeConfigRequiresStepUpSigningKeyPublishedInJWKS(t *testing.T) {
	env := readyProductionEnv()
	signingSeed := make([]byte, ed25519.SeedSize)
	for i := range signingSeed {
		signingSeed[i] = byte(i + 91)
	}
	signingPublicKey := ed25519.NewKeyFromSeed(signingSeed).Public().(ed25519.PublicKey)
	signingKeyConfig, err := json.Marshal(map[string]string{
		"kid":        "step-up-signing-only-2026-06-a",
		"d":          base64.RawURLEncoding.EncodeToString(signingSeed),
		"x":          base64.RawURLEncoding.EncodeToString(signingPublicKey),
		"publish_at": "2026-06-29T08:00:00Z",
	})
	if err != nil {
		t.Fatalf("marshal mismatched signing key config: %v", err)
	}
	env["ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON"] = string(signingKeyConfig)

	_, err = loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)

	if err == nil || !strings.Contains(err.Error(), "ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON must match a published ZAPNA_CORE_STEP_UP_JWKS_PUBLIC_KEYS_JSON key") {
		t.Fatalf("loadRuntimeConfig error = %v, want signing/JWKS mismatch", err)
	}
}

func TestProductionHandlerWiresMobileKillSwitchFromConfig(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_CORE_MOBILE_KILL_SWITCH_BLOCK_ALL"] = "true"
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	handler := newProductionHandler(config, testBuildInfo())

	request := mobileRequest(http.MethodGet, "/v1/_meta/routes")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusServiceUnavailable, "mobile.kill_switch_blocked")
	if response.Header().Get(apiversioning.CompatibilityDecisionHeader) != string(apiversioning.DecisionKillSwitchBlocked) {
		t.Fatalf("compatibility decision header = %q", response.Header().Get(apiversioning.CompatibilityDecisionHeader))
	}

	request = mobileRequest(http.MethodGet, "/v1/_meta/version-policy?app=customer&platform=android&native_version=1.0.0&build_number=100&runtime_version=1.0.0&update_channel=production&api_client_version=1.0.0")
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("version-policy status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"decision":"kill_switch_blocked"`) {
		t.Fatalf("version-policy did not expose kill-switch decision: %s", response.Body.String())
	}
}

func TestProductionVersionPolicyFailsClosedWhenRegistryDatabaseUnavailable(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_DATABASE_URL"] = "postgres://zapna_test:zapna_test@127.0.0.1:1/zapna_test?sslmode=disable&connect_timeout=1"
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	handler := newProductionHandler(config, testBuildInfo())

	request := mobileRequest(http.MethodGet, "/v1/_meta/version-policy?app=customer&platform=android&native_version=1.0.0&build_number=100&runtime_version=1.0.0&update_channel=production&api_client_version=1.0.0")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusServiceUnavailable, "system.internal")
	if strings.Contains(response.Body.String(), "default-customer-android") {
		t.Fatalf("version-policy fell back to default compatibility policy: %s", response.Body.String())
	}
}

func TestProductionMobileKillSwitchCanTargetSpecificRoute(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_CORE_MOBILE_KILL_SWITCH_ROUTES"] = "/v1/_meta/routes"
	config, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	handler := newProductionHandler(config, testBuildInfo())

	request := mobileRequest(http.MethodGet, "/v1/_meta/routes")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusServiceUnavailable, "mobile.kill_switch_blocked")
}

func TestV2050BackgroundJobPlanWiresSlice07Schedules(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 31, 0, 0, time.UTC)
	config := runtimeConfig{
		Environment:            api.EnvironmentProduction,
		RegistryDatabaseURL:    "postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable",
		CompatibilityTelemetry: apiversioning.NewTransientCompatibilityTelemetrySink(func() time.Time { return now }),
	}

	plan := v2050BackgroundJobPlan(config, testBuildInfo())

	intervals := map[string]time.Duration{}
	for _, job := range plan.Jobs {
		intervals[job.Name] = job.Interval
	}
	for name, interval := range map[string]time.Duration{
		"api.idempotency_cleanup":             time.Hour,
		"api.webhook_dead_letter_alert":       15 * time.Minute,
		"api.audit_write_health":              5 * time.Minute,
		"api.rate_limit_policy_sync":          5 * time.Minute,
		"api.mobile_compatibility_aggregate":  15 * time.Minute,
		"api.eas_rollout_monitor":             5 * time.Minute,
		"api.route_registry_reconcile":        time.Hour,
		"api.deprecation_header_audit":        time.Hour,
		"api.sunset_gate_evaluate":            time.Hour,
		"api.mobile_policy_deadline_enforcer": time.Hour,
	} {
		if intervals[name] != interval {
			t.Fatalf("%s interval = %s, want %s in %#v", name, intervals[name], interval, intervals)
		}
	}
	if plan.AggregateJob.Store == nil {
		t.Fatalf("mobile compatibility aggregate job must have a production store")
	}
	if plan.AggregateJob.Environment != api.EnvironmentProduction {
		t.Fatalf("aggregate job environment = %q, want production", plan.AggregateJob.Environment)
	}
	if len(plan.AggregateJob.ActiveSurfaces) != len(jobs.DefaultActiveMobileSurfaces()) {
		t.Fatalf("aggregate job active surfaces = %#v", plan.AggregateJob.ActiveSurfaces)
	}
	if _, ok := plan.AggregateJob.Store.(jobs.MobileCompatibilityAggregateStore); !ok {
		t.Fatalf("aggregate store does not implement jobs.MobileCompatibilityAggregateStore")
	}
	if plan.EASRolloutMonitorJob.Store == nil {
		t.Fatalf("EAS rollout monitor schedule job must have a production store")
	}
	if plan.SunsetGateEvaluateJob.Store == nil {
		t.Fatalf("sunset gate evaluate job must have a production store")
	}
}

func TestScheduledIdempotencyCleanupUsesDryRunCutoffWithMovingClock(t *testing.T) {
	now := time.Date(2026, 7, 2, 14, 15, 0, 0, time.UTC)
	store := &recordingMainCleanupStore{expired: 2}
	job := jobs.IdempotencyCleanupJob{
		Store: store,
		Now: func() time.Time {
			current := now
			now = now.Add(time.Millisecond)
			return current
		},
	}

	if err := runScheduledIdempotencyCleanup(context.Background(), job); err != nil {
		t.Fatalf("scheduled cleanup returned error: %v", err)
	}
	if store.deleted != 2 {
		t.Fatalf("scheduled cleanup deleted = %d, want 2", store.deleted)
	}
	if store.countFilters[0].ExpiresBefore != store.deleteFilter.ExpiresBefore {
		t.Fatalf("delete cutoff = %s, want dry-run cutoff %s", store.deleteFilter.ExpiresBefore, store.countFilters[0].ExpiresBefore)
	}
}

func TestV2004IdempotencyCleanupRuntimeStorePurgesExpiredTenantRowsAndRespectsHolds(t *testing.T) {
	ctx := context.Background()
	pool, cleanup, err := integrationdb.OpenMigrated(ctx, "", filepath.Join("..", "..", "migrations"), "core-cleanup")
	if err != nil {
		t.Fatalf("allocate core cleanup database: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean core cleanup database: %v", err)
		}
	})
	dsn := pool.Config().ConnString()

	now := time.Date(2026, 7, 2, 13, 45, 0, 0, time.UTC)
	scope := "test.cleanup.runtime." + time.Now().UTC().Format("20060102T150405.000000000")
	insertCleanupFixture := func(key string, expiresAt time.Time, retentionHoldUntil any, reconciliationHoldUntil any) {
		t.Helper()
		err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
			TenantID:  "11111111-1111-4111-8111-111111111111",
			RequestID: "33333333-3333-4333-8333-333333333331",
			ActorID:   "operator:cleanup-test",
		}, func(ctx context.Context, tx coredb.Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO idempotency_record (
					tenant_id, scope, key, request_hash, state, actor_type, actor_id,
					request_id, expires_at, retention_hold_until, reconciliation_hold_until,
					created_at, updated_at
				)
				VALUES (
					$1, $2, $3, 'sha256:cleanup-runtime', 'completed', 'operator', 'operator:cleanup-test',
					'33333333-3333-4333-8333-333333333331', $4, $5, $6,
					$7::timestamptz - interval '2 hours', $7::timestamptz - interval '2 hours'
				)
				ON CONFLICT (tenant_id, scope, key) DO NOTHING
			`, "11111111-1111-4111-8111-111111111111", scope, key, expiresAt, retentionHoldUntil, reconciliationHoldUntil, now)
			return err
		})
		if err != nil {
			t.Fatalf("insert cleanup fixture %s: %v", key, err)
		}
	}
	insertCleanupFixture("cleanup-expired-eligible", now.Add(-2*time.Hour), nil, nil)
	insertCleanupFixture("cleanup-retention-hold", now.Add(-2*time.Hour), now.Add(time.Hour), nil)
	insertCleanupFixture("cleanup-reconciliation-hold", now.Add(-2*time.Hour), nil, now.Add(time.Hour))
	insertCleanupFixture("cleanup-not-expired", now.Add(time.Hour), nil, nil)

	store := &v2050RuntimeJobStore{
		Environment:         api.EnvironmentProduction,
		RegistryDatabaseURL: dsn,
		Now:                 func() time.Time { return now },
	}
	filter := jobs.IdempotencyCleanupFilter{
		Now:                        now,
		ExpiresBefore:              now,
		ExcludeRetentionHolds:      true,
		ExcludeReconciliationHolds: true,
	}
	count, err := store.CountExpired(ctx, filter)
	if err != nil {
		t.Fatalf("CountExpired returned error: %v", err)
	}
	if count != 1 {
		t.Fatalf("CountExpired = %d, want only the eligible expired tenant row", count)
	}
	deleted, err := store.DeleteExpired(ctx, filter)
	if err != nil {
		t.Fatalf("DeleteExpired returned error: %v", err)
	}
	if deleted != 1 {
		t.Fatalf("DeleteExpired = %d, want only the eligible expired tenant row", deleted)
	}

	var remainingExpired int
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID:  "11111111-1111-4111-8111-111111111111",
		RequestID: "33333333-3333-4333-8333-333333333332",
		ActorID:   "operator:cleanup-test",
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*)
			FROM idempotency_record
			WHERE scope = $1 AND expires_at < $2
		`, scope, now).Scan(&remainingExpired)
	})
	if err != nil {
		t.Fatalf("count remaining cleanup fixtures: %v", err)
	}
	if remainingExpired != 2 {
		t.Fatalf("remaining expired rows = %d, want the two held rows preserved", remainingExpired)
	}
}

func TestProductionRuntimeConfigRejectsTransientCompatibilityTelemetry(t *testing.T) {
	env := readyProductionEnv()
	delete(env, "ZAPNA_CORE_COMPATIBILITY_TELEMETRY_BACKEND")

	_, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err == nil || !strings.Contains(err.Error(), "persistent compatibility telemetry") {
		t.Fatalf("production transient compatibility telemetry error = %v", err)
	}
}

func TestProductionCompatibilityTelemetryPersistentBackendRequiresDatabaseURL(t *testing.T) {
	config := runtimeConfig{
		Environment:                   api.EnvironmentProduction,
		CompatibilityTelemetryBackend: "persistent_stream",
	}

	cleanup, err := configureCompatibilityTelemetry(context.Background(), &config)
	defer cleanup()

	if err == nil || !strings.Contains(err.Error(), "persistent compatibility telemetry backend is unavailable") {
		t.Fatalf("configureCompatibilityTelemetry error = %v, want persistent telemetry unavailable", err)
	}
	if config.CompatibilityTelemetry != nil {
		t.Fatalf("production persistent telemetry was configured without a database URL")
	}
}

func TestProductionCompatibilityAggregateFailsWhenPersistentTelemetryIsUnavailable(t *testing.T) {
	config := runtimeConfig{
		Environment:                   api.EnvironmentProduction,
		CompatibilityTelemetryBackend: "persistent_stream",
	}
	plan := v2050BackgroundJobPlan(config, testBuildInfo())
	store, ok := plan.AggregateJob.Store.(*v2050RuntimeJobStore)
	if !ok {
		t.Fatalf("aggregate store = %T, want *v2050RuntimeJobStore", plan.AggregateJob.Store)
	}

	_, err := store.ReadRawCompatibilityObservations(context.Background(), jobs.CompatibilityAggregateWindow{
		Start: time.Date(2026, 6, 29, 9, 0, 0, 0, time.UTC),
		End:   time.Date(2026, 6, 29, 9, 15, 0, 0, time.UTC),
	})
	if err == nil || !strings.Contains(err.Error(), "persistent compatibility telemetry backend is unavailable") {
		t.Fatalf("ReadRawCompatibilityObservations error = %v, want fail-closed persistent telemetry error", err)
	}
}

func TestSunsetGateCandidateApprovalStateRequiresExplicitProductionApprovals(t *testing.T) {
	releaseApproved, platformApproved := sunsetGateCandidateApprovalStateFromEvidence([]byte(`{}`))
	if releaseApproved || platformApproved {
		t.Fatalf("empty evidence approvals = release %v platform %v, want both false", releaseApproved, platformApproved)
	}

	releaseApproved, platformApproved = sunsetGateCandidateApprovalStateFromEvidence([]byte(`{
		"release_owner_approval_id": "rel-approval-001",
		"api_platform_owner_approval_id": "api-platform-approval-001"
	}`))
	if !releaseApproved || !platformApproved {
		t.Fatalf("approval-id evidence approvals = release %v platform %v, want both true", releaseApproved, platformApproved)
	}

	releaseApproved, platformApproved = sunsetGateCandidateApprovalStateFromEvidence([]byte(`{
		"release_owner_approved": true,
		"api_platform_owner_approved": true
	}`))
	if !releaseApproved || !platformApproved {
		t.Fatalf("explicit boolean evidence approvals = release %v platform %v, want both true", releaseApproved, platformApproved)
	}

	releaseApproved, platformApproved = sunsetGateCandidateApprovalStateFromEvidence([]byte(`{
		"approver_actor_ids": ["00000000-0000-4000-8000-000000050101", "00000000-0000-4000-8000-000000050102"]
	}`))
	if releaseApproved || platformApproved {
		t.Fatalf("unqualified approver actor IDs must not be treated as role approvals: release %v platform %v", releaseApproved, platformApproved)
	}
}

func TestSunsetGateEvidencePersistenceSQLDoesNotIncrementVersionForIdenticalEvidence(t *testing.T) {
	sql := sunsetGateEvidencePersistenceSQL()
	if !strings.Contains(sql, "sunset_gate_evidence IS DISTINCT FROM jsonb_strip_nulls") {
		t.Fatalf("sunset gate evidence SQL must compare merged JSONB payloads before version increment:\n%s", sql)
	}
	if !strings.Contains(sql, "expected_version = CASE WHEN sunset_gate_evidence IS DISTINCT FROM jsonb_strip_nulls") ||
		!strings.Contains(sql, "THEN expected_version + 1 ELSE expected_version END") {
		t.Fatalf("sunset gate evidence SQL must keep expected_version stable for identical evidence:\n%s", sql)
	}
}

func TestSunsetGateEvidencePersistenceSQLPreservesApprovalEvidenceForNextRun(t *testing.T) {
	sql := sunsetGateEvidencePersistenceSQL()
	for _, fragment := range []string{
		"release_owner_approved",
		"api_platform_owner_approved",
		"release_owner_approval_id",
		"release_owner_approval_actor_id",
		"api_platform_owner_approval_id",
		"api_platform_owner_approval_actor_id",
	} {
		if !strings.Contains(sql, fragment) {
			t.Fatalf("sunset gate evidence SQL must preserve %s for consecutive evaluations:\n%s", fragment, sql)
		}
	}
}

func TestRuntimeConfigUsesEnvForListenerTimeoutsAndShutdown(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_CORE_ENVIRONMENT"] = "staging"
	env["ZAPNA_CORE_LISTENER"] = "internal"
	env["ZAPNA_CORE_ADDR"] = "127.0.0.1:9090"
	env["ZAPNA_CORE_READ_HEADER_TIMEOUT"] = "2s"
	env["ZAPNA_CORE_READ_TIMEOUT"] = "3s"
	env["ZAPNA_CORE_WRITE_TIMEOUT"] = "4s"
	env["ZAPNA_CORE_IDLE_TIMEOUT"] = "5s"
	env["ZAPNA_CORE_SHUTDOWN_TIMEOUT"] = "6s"

	config, err := loadRuntimeConfig(nil, env.lookup)
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}

	if config.Environment != api.EnvironmentStaging || config.Listener != api.ListenerInternal || config.Addr != "127.0.0.1:9090" {
		t.Fatalf("runtime config listener fields = %#v", config)
	}
	if config.ReadHeaderTimeout != 2*time.Second || config.ReadTimeout != 3*time.Second ||
		config.WriteTimeout != 4*time.Second || config.IdleTimeout != 5*time.Second ||
		config.ShutdownTimeout != 6*time.Second {
		t.Fatalf("runtime config timeout fields = %#v", config)
	}
}

func TestRuntimeConfigRequiresCompleteOwnerSignupMSG91Authority(t *testing.T) {
	env := readyProductionEnv()
	env["ZAPNA_CORE_OWNER_SIGNUP_ENABLED"] = "true"
	if _, err := loadRuntimeConfig(
		[]string{"--environment=production", "--listener=public", "--addr=:0"},
		env.lookup,
	); err == nil || !strings.Contains(err.Error(), "AUTH_REFERENCE_HMAC_SECRET") {
		t.Fatalf("missing owner signup HMAC error = %v", err)
	}

	env["ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET"] = "owner-signup-reference-hmac-secret-32-bytes"
	env["ZAPNA_CORE_MSG91_OTP_AUTH_KEY"] = strings.Repeat("a", 24)
	env["ZAPNA_CORE_MSG91_OTP_WIDGET_ID"] = "owner-signup-widget"
	env["ZAPNA_CORE_OWNER_SIGNUP_KRATOS_SCHEMA_ID"] = "zapna-phone"
	env["ZAPNA_CORE_KRATOS_PUBLIC_URL"] = "https://kratos-public.example.test"
	env["ZAPNA_CORE_KRATOS_ADMIN_URL"] = "https://kratos-admin.example.test"
	env["ZAPNA_CORE_KRATOS_ADMIN_BEARER_TOKEN"] = "kratos-admin-test"
	delete(env, "ZAPNA_CORE_CATALOG_READ_TENANT_ID")
	bootstrapConfig, err := loadRuntimeConfig(
		[]string{"--environment=production", "--listener=public", "--addr=:0"},
		env.lookup,
	)
	if err != nil {
		t.Fatalf("pre-bootstrap owner signup config: %v", err)
	}
	if bootstrapConfig.CatalogReadTenantID != "" {
		t.Fatalf("pre-bootstrap tenant = %q", bootstrapConfig.CatalogReadTenantID)
	}

	env["ZAPNA_CORE_CATALOG_READ_TENANT_ID"] = "33333333-3333-4333-8333-333333333333"
	config, err := loadRuntimeConfig(
		[]string{"--environment=production", "--listener=public", "--addr=:0"},
		env.lookup,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !config.OwnerSignupEnabled ||
		config.MSG91OTPAuthKey != strings.Repeat("a", 24) ||
		config.MSG91OTPWidgetID != "owner-signup-widget" {
		t.Fatalf("owner signup config = %#v", config)
	}

	env["ZAPNA_CORE_CATALOG_READ_TENANT_ID"] = coredb.PlatformTenantID
	if _, err := loadRuntimeConfig(
		[]string{"--environment=production", "--listener=public", "--addr=:0"},
		env.lookup,
	); err == nil || !strings.Contains(err.Error(), "must identify the pilot tenant") {
		t.Fatalf("platform tenant error = %v", err)
	}

	delete(env, "ZAPNA_CORE_OWNER_SIGNUP_ENABLED")
	if _, err := loadRuntimeConfig(
		[]string{"--environment=production", "--listener=public", "--addr=:0"},
		env.lookup,
	); err == nil || !strings.Contains(err.Error(), "requires ZAPNA_CORE_OWNER_SIGNUP_ENABLED") {
		t.Fatalf("disabled provider config error = %v", err)
	}
}

func TestRuntimeConfigAllowsFileBackedDemoOTPOnlyOutsideProduction(t *testing.T) {
	temporary := t.TempDir()
	writeSecret := func(name string, value string) string {
		t.Helper()
		path := filepath.Join(temporary, name)
		if err := os.WriteFile(path, []byte(value+"\n"), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		return path
	}
	demoCode := "482731"
	demoPhones := "+919999000001,+919999000002"
	newDemoEnv := func() testEnv {
		env := readyProductionEnv()
		env["ZAPNA_CORE_OWNER_SIGNUP_ENABLED"] = "true"
		env["ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET"] = strings.Repeat("h", 32)
		env["ZAPNA_CORE_OWNER_SIGNUP_KRATOS_SCHEMA_ID"] = "zapna-phone"
		env["ZAPNA_CORE_KRATOS_PUBLIC_URL"] = "https://kratos-public.example.test"
		env["ZAPNA_CORE_KRATOS_ADMIN_URL"] = "https://kratos-admin.example.test"
		env["ZAPNA_CORE_KRATOS_ADMIN_BEARER_TOKEN"] = "kratos-admin-test"
		env["ZAPNA_CORE_AUTH_OTP_DEMO_ENABLED"] = "true"
		env["ZAPNA_CORE_AUTH_OTP_DEMO_CODE_FILE"] = writeSecret("demo-code", demoCode)
		env["ZAPNA_CORE_AUTH_OTP_DEMO_PHONE_E164S_FILE"] = writeSecret("demo-phones", demoPhones)
		return env
	}

	production := newDemoEnv()
	if _, err := loadRuntimeConfig(
		[]string{"--environment=production", "--listener=public", "--addr=:0"},
		production.lookup,
	); err == nil || !strings.Contains(err.Error(), "development-only") {
		t.Fatalf("production demo OTP error = %v", err)
	}

	staging := newDemoEnv()
	config, err := loadRuntimeConfig(
		[]string{"--environment=staging", "--listener=public", "--addr=:0"},
		staging.lookup,
	)
	if err != nil {
		t.Fatalf("staging demo OTP config: %v", err)
	}
	if !config.AuthOTPDemoEnabled ||
		config.AuthOTPDemoCode != demoCode ||
		len(config.AuthOTPDemoPhoneE164s) != 2 ||
		config.AuthOTPDemoPhoneE164s[0] != "+919999000001" ||
		config.AuthOTPDemoPhoneE164s[1] != "+919999000002" {
		t.Fatal("file-backed demo OTP configuration was not loaded")
	}

	disabled := newDemoEnv()
	delete(disabled, "ZAPNA_CORE_AUTH_OTP_DEMO_ENABLED")
	if _, err := loadRuntimeConfig(
		[]string{"--environment=staging", "--listener=public", "--addr=:0"},
		disabled.lookup,
	); err == nil || !strings.Contains(err.Error(), "requires ZAPNA_CORE_AUTH_OTP_DEMO_ENABLED") {
		t.Fatalf("disabled demo OTP error = %v", err)
	}
}

func TestProductionOTPServiceStartsBeforePilotTenantAndCustomerRegistrationFailsClosed(t *testing.T) {
	service := newProductionOTPService(runtimeConfig{
		AuthReferenceHMACSecret:     strings.Repeat("h", 32),
		MSG91OTPBaseURL:             "https://api.msg91.com",
		MSG91OTPAuthKey:             strings.Repeat("a", 24),
		MSG91OTPWidgetID:            "owner-signup-widget",
		KratosPublicURL:             "https://kratos.example.test",
		KratosAdminURL:              "https://kratos-admin.example.test",
		KratosAdminBearerToken:      "kratos-admin-test",
		OwnerSignupKratosSchemaID:   "zapna-phone",
		OwnerSignupKratosPhoneTrait: "phone",
	}, new(pgxpool.Pool), &authstepup.DeviceBindingEnrollmentService{})
	if service == nil {
		t.Fatal("pre-bootstrap production OTP service is nil")
	}

	otpService, ok := service.(*authstepup.OTPService)
	if !ok {
		t.Fatalf("production OTP service type = %T", service)
	}
	account, err := otpService.AccountResolver.LookupActorByPhone(
		context.Background(),
		authstepup.OTPAccountLookupRequest{
			PhoneHMAC:         make([]byte, sha256.Size),
			Purpose:           authstepup.ProofPurposeLogin,
			RegisterIfMissing: true,
			ClientSurface:     "customer_app",
			RequestID:         "pre-bootstrap-customer-registration",
		},
	)
	if err != nil {
		t.Fatalf("pre-bootstrap customer lookup: %v", err)
	}
	if account.Known || account.ActorID != "" || account.ActorType != "" || account.TenantID != "" {
		t.Fatalf("pre-bootstrap customer authority = %#v", account)
	}
}

func TestProductionOTPServiceBindsDemoDailyLimitToDemoTransport(t *testing.T) {
	service := newProductionOTPService(runtimeConfig{
		Environment:                 "staging",
		AuthReferenceHMACSecret:     strings.Repeat("h", 32),
		AuthOTPDemoEnabled:          true,
		AuthOTPDemoCode:             "123456",
		AuthOTPDemoPhoneE164s:       []string{"+919999000001"},
		KratosPublicURL:             "https://kratos.example.test",
		KratosAdminURL:              "https://kratos-admin.example.test",
		KratosAdminBearerToken:      "kratos-admin-test",
		OwnerSignupKratosSchemaID:   "zapna-phone",
		OwnerSignupKratosPhoneTrait: "phone",
	}, new(pgxpool.Pool), &authstepup.DeviceBindingEnrollmentService{})
	otp, ok := service.(*authstepup.OTPService)
	if !ok {
		t.Fatalf("service type = %T", service)
	}
	rateLimiter, ok := otp.RateLimiter.(authstepup.OTPRateLimitEvaluator)
	if !ok || !rateLimiter.DemoDailyProfile {
		t.Fatalf("rate limiter = %#v, want demo daily profile", otp.RateLimiter)
	}
}

func TestServeShutsDownWhenContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	server := newHTTPServer("127.0.0.1:0", http.NewServeMux())

	errCh := make(chan error, 1)
	go func() {
		errCh <- serve(ctx, server, 100*time.Millisecond)
	}()

	cancel()

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("serve returned error on shutdown: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("serve did not shut down after context cancellation")
	}
}

type testEnv map[string]string

func readyProductionEnv() testEnv {
	env := testEnv{
		"ZAPNA_CORE_READINESS_POSTGRES":                  "ready",
		"ZAPNA_CORE_READINESS_REDIS_RATE_LIMITER":        "ready",
		"ZAPNA_CORE_READINESS_MIGRATION_VERSION":         "ready",
		"ZAPNA_CORE_READINESS_AUDIT_SINK":                "ready",
		"ZAPNA_CORE_READINESS_WORKER":                    "ready",
		"ZAPNA_CORE_READINESS_AUTH_OTP_PROOF_PROVIDER":   "ready",
		"ZAPNA_CORE_READINESS_AUTH_OTP_ACCOUNT_RESOLVER": "ready",
		"ZAPNA_CORE_READINESS_AUTH_OTP_DECISION_STORE":   "ready",
		"ZAPNA_CORE_READINESS_AUTH_SESSION_SERVICE":      "ready",
		"ZAPNA_CORE_READINESS_AUTH_KRATOS_PUBLIC":        "ready",
		"ZAPNA_CORE_READINESS_AUTH_KRATOS_ADMIN":         "ready",
		"ZAPNA_CORE_READINESS_AUTH_REFERENCE_HASHER":     "ready",
		"ZAPNA_CORE_READINESS_AUTH_STEP_UP_TOKEN_ISSUER": "ready",
		"ZAPNA_CORE_READINESS_AUTH_STEP_UP_JWKS":         "ready",
		"ZAPNA_CORE_READINESS_AUTH_STEP_UP_SIGNING_KEY":  "ready",
		"ZAPNA_CORE_COMPATIBILITY_TELEMETRY_BACKEND":     "persistent_stream",
		"ZAPNA_DATABASE_URL":                             "postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable",
	}
	addDefaultStepUpTokenEnv(env)
	return env
}

func addDefaultStepUpTokenEnv(env testEnv) {
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i + 61)
	}
	publicKey := ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey)
	jwksConfig, err := json.Marshal([]map[string]string{{
		"kid":        "step-up-ready-2026-06-a",
		"x":          base64.RawURLEncoding.EncodeToString(publicKey),
		"publish_at": "2026-06-29T08:00:00Z",
	}})
	if err != nil {
		panic(err)
	}
	signingKeyConfig, err := json.Marshal(map[string]string{
		"kid":        "step-up-ready-2026-06-a",
		"d":          base64.RawURLEncoding.EncodeToString(seed),
		"x":          base64.RawURLEncoding.EncodeToString(publicKey),
		"publish_at": "2026-06-29T08:00:00Z",
	})
	if err != nil {
		panic(err)
	}
	env["ZAPNA_CORE_STEP_UP_TOKEN_ISSUER"] = "https://api.zapna.test"
	env["ZAPNA_CORE_STEP_UP_JWKS_PUBLIC_KEYS_JSON"] = string(jwksConfig)
	env["ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON"] = string(signingKeyConfig)
}

func authorizeInternalControlRequest(request *http.Request, capability string) {
	request.RemoteAddr = "10.0.0.10:12345"
	request.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
	request.Header.Set(api.InternalCapabilityHeader, capability)
	request.Header.Set("Authorization", "Bearer admin-token")
}

func (e testEnv) lookup(key string) (string, bool) {
	value, ok := e[key]
	return value, ok
}

func setSignedAdminContextForTest(t *testing.T, request *http.Request, secret string, claims map[string]any) {
	t.Helper()
	body, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("marshal admin context: %v", err)
	}
	encoded := base64.RawURLEncoding.EncodeToString(body)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(encoded))
	request.Header.Set(adminContextHeader, encoded)
	request.Header.Set(adminContextSignatureHeader, "sha256="+hex.EncodeToString(mac.Sum(nil)))
}

func testBuildInfo() buildinfo.Info {
	return buildinfo.Info{
		Service:       "core",
		Version:       "v1",
		Owner:         "Backend/SRE",
		BuildSHA:      "abc1234",
		SchemaVersion: "core.v1",
	}
}

type recordingMainCleanupStore struct {
	expired      int64
	deleted      int64
	countFilters []jobs.IdempotencyCleanupFilter
	deleteFilter jobs.IdempotencyCleanupFilter
}

func (s *recordingMainCleanupStore) CountExpired(_ context.Context, filter jobs.IdempotencyCleanupFilter) (int64, error) {
	s.countFilters = append(s.countFilters, filter)
	return s.expired, nil
}

func (s *recordingMainCleanupStore) DeleteExpired(_ context.Context, filter jobs.IdempotencyCleanupFilter) (int64, error) {
	s.deleteFilter = filter
	s.deleted = s.expired
	return s.deleted, nil
}

func assertProblem(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if response.Code != status {
		t.Fatalf("status = %d, want %d: %s", response.Code, status, response.Body.String())
	}
	if contentType := response.Header().Get("Content-Type"); !strings.HasPrefix(contentType, api.ProblemContentType) {
		t.Fatalf("Content-Type = %q, want %s", contentType, api.ProblemContentType)
	}
	var problem api.Problem
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatalf("problem body is not JSON: %v; body=%s", err, response.Body.String())
	}
	if problem.Code != code {
		t.Fatalf("problem code = %q, want %q; body=%s", problem.Code, code, response.Body.String())
	}
	if problem.RequestID == "" {
		var raw map[string]any
		if err := json.Unmarshal(response.Body.Bytes(), &raw); err != nil {
			t.Fatalf("problem body is not JSON: %v; body=%s", err, response.Body.String())
		}
		meta, _ := raw["_meta"].(map[string]any)
		if meta["request_id"] == "" {
			t.Fatalf("problem missing request_id: %#v", raw)
		}
	}
}

func mobileRequest(method string, path string) *http.Request {
	request := httptest.NewRequest(method, path, nil)
	request.RemoteAddr = "203.0.113.10:12345"
	request.Header.Set(apiversioning.MobileAppHeader, "customer")
	request.Header.Set(apiversioning.MobilePlatformHeader, "android")
	request.Header.Set(apiversioning.MobileAppVersionHeader, "1.0.0")
	request.Header.Set(apiversioning.MobileBuildNumberHeader, "100")
	request.Header.Set(apiversioning.MobileRuntimeVersionHeader, "1.0.0")
	request.Header.Set(apiversioning.MobileUpdateChannelHeader, "production")
	request.Header.Set(apiversioning.MobileAPIClientVersionHeader, "1.0.0")
	request.Header.Set(apiversioning.MobileInstallIDHeader, "inst_01HYZPNATEST00000000000000")
	return request
}
