package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/buildinfo"
	"github.com/zapna/core/internal/importparser"
)

func TestProductionParseRunStarterIsWiredFromUploadRuntime(t *testing.T) {
	starter := importparser.NewParseRunStarter(importparser.ParseRunStarterConfig{})
	reader := importparser.NewParseRunReadService(importparser.ParseRunReadServiceConfig{})
	runtime := productionUploadRuntime{parseRunStarter: starter, parseRunReader: reader}
	options := productionHTTPOptionsWithUploadRuntime(runtimeConfig{}, buildinfo.Default(), &runtime)
	if options.ParseRunStarter != starter {
		t.Fatal("ParseRunStarter does not use the worker runtime's shared River client")
	}
	if options.ParseRunReader != reader {
		t.Fatal("ParseRunReader does not use the configured runtime/raw database pools")
	}
}

func TestProductionParseRunReaderRequiresCursorSecretWhenUploadRuntimeIsConfigured(t *testing.T) {
	for _, test := range []struct {
		name   string
		secret string
	}{
		{name: "missing"},
		{name: "short", secret: "too-short"},
	} {
		t.Run(test.name, func(t *testing.T) {
			env := parseRunProductionEnvironmentForTest()
			env["ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET"] = test.secret
			_, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
			if err == nil || !strings.Contains(err.Error(), "ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET") {
				t.Fatalf("parse reader cursor secret error = %v", err)
			}
		})
	}

	env := parseRunProductionEnvironmentForTest()
	env["ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET"] = strings.Repeat("c", 32)
	if _, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup); err != nil {
		t.Fatalf("parse reader valid cursor secret: %v", err)
	}
}

func parseRunProductionEnvironmentForTest() testEnv {
	env := readyProductionEnv()
	for name, value := range validUploadRuntimeEnvironmentForTest() {
		env[name] = value
	}
	for name, value := range validParseRunDownstreamEnvironmentForTest() {
		env[name] = value
	}
	return env
}

func TestImportParseReadRawExecutorConfigurationIsDistinctAndValidated(t *testing.T) {
	env := testEnv{"ZAPNA_CORE_IMPORT_PARSER_RAW_EXECUTOR_DATABASE_URL": "postgres://raw:raw@localhost/zapna?sslmode=disable"}
	config, err := loadRuntimeConfig(nil, env.lookup)
	if err != nil {
		t.Fatalf("load raw executor config: %v", err)
	}
	if config.ParserRawDatabaseURL != env["ZAPNA_CORE_IMPORT_PARSER_RAW_EXECUTOR_DATABASE_URL"] {
		t.Fatalf("raw DSN was not loaded")
	}
	if _, err := loadRuntimeConfig(nil, testEnv{"ZAPNA_CORE_IMPORT_PARSER_RAW_EXECUTOR_DATABASE_URL": "://invalid"}.lookup); err == nil {
		t.Fatal("invalid raw executor DSN was accepted")
	}
}

func TestImportParseReadClosesRawPoolBeforeCorePool(t *testing.T) {
	order := []string{}
	closeImportParseReadPools(
		func() { order = append(order, "raw") },
		func() { order = append(order, "core") },
	)
	if len(order) != 2 || order[0] != "raw" || order[1] != "core" {
		t.Fatalf("pool shutdown order = %v", order)
	}
}

func TestImportParseWorkerStopsBeforeSharedDatabaseCloses(t *testing.T) {
	order := []string{}
	closeParseRunBeforeSharedDependencies(
		func() { order = append(order, "worker") },
		func() { order = append(order, "database") },
	)()
	if len(order) != 2 || order[0] != "worker" || order[1] != "database" {
		t.Fatalf("shutdown order = %v", order)
	}
}

func TestImportParseRunSampleHandoffProductionResolversUseDistinctTokensAndExactScope(t *testing.T) {
	config := parseRunDownstreamConfigForTest()
	sample := productionParseRunSampleRouteSecurityResolver(config)
	handoff := productionParseRunHandoffRouteSecurityResolver(config)
	if sample == nil || handoff == nil {
		t.Fatal("parse-run downstream resolvers were not configured")
	}

	request := parseRunDownstreamRequestForTest("mapping-token")
	if _, err := sample(request, api.RouteRecord{Capability: authz.CapabilityImportParserMappingSampleRead}); err != nil {
		t.Fatalf("mapping token rejected: %v", err)
	}
	if _, err := handoff(request, api.RouteRecord{Capability: authz.CapabilityImportParserPublishHandoffRead}); err == nil {
		t.Fatal("mapping token reached publish handoff resolver")
	}
	request = parseRunDownstreamRequestForTest("publish-token")
	if _, err := handoff(request, api.RouteRecord{Capability: authz.CapabilityImportParserPublishHandoffRead}); err != nil {
		t.Fatalf("publish token rejected: %v", err)
	}
	request.Header.Set("X-Zapna-Outlet-ID", "99999999-9999-4999-8999-999999999999")
	if _, err := handoff(request, api.RouteRecord{Capability: authz.CapabilityImportParserPublishHandoffRead}); err == nil {
		t.Fatal("cross-outlet handoff scope was accepted")
	}
}

func TestImportParseRunSampleHandoffProductionConfigLoadsAndWiresBothResolvers(t *testing.T) {
	env := validParseRunDownstreamEnvironmentForTest()
	config, err := loadRuntimeConfig(nil, env.lookup)
	if err != nil {
		t.Fatal(err)
	}
	if !parseRunDownstreamServicesConfigured(config) {
		t.Fatalf("downstream service config not loaded: %#v", config)
	}
	options := productionHTTPOptionsWithUploadRuntime(config, buildinfo.Default(), &productionUploadRuntime{})
	if options.ParseRunSampleRouteSecurityResolver == nil || options.ParseRunHandoffRouteSecurityResolver == nil {
		t.Fatal("production HTTP options omitted parse-run downstream resolvers")
	}

	config.ParseHandoffActorID = config.ParseSampleActorID
	if parseRunDownstreamServicesConfigured(config) {
		t.Fatal("shared mapping/publish service identity was accepted")
	}
}

func TestImportParseRunSampleHandoffProductionParserRequiresDistinctServices(t *testing.T) {
	for _, mutate := range []func(testEnv){
		func(env testEnv) { delete(env, "ZAPNA_CORE_IMPORT_PARSER_MAPPING_SAMPLE_SERVICE_TOKEN_SHA256") },
		func(env testEnv) {
			env["ZAPNA_CORE_IMPORT_PARSER_PUBLISH_HANDOFF_ACTOR_ID"] = env["ZAPNA_CORE_IMPORT_PARSER_MAPPING_SAMPLE_ACTOR_ID"]
		},
	} {
		env := parseRunProductionEnvironmentForTest()
		mutate(env)
		_, err := loadRuntimeConfig([]string{"--environment=production", "--listener=internal", "--addr=:0"}, env.lookup)
		if err == nil || !strings.Contains(err.Error(), "distinct scoped service identities") {
			t.Fatalf("invalid downstream service config error = %v", err)
		}
	}
}

func TestImportParseRunSampleHandoffProductionCredentialsRejectPrivilegedIdentityCollisions(t *testing.T) {
	tokenFields := []struct {
		name string
		set  func(*runtimeConfig, string)
	}{
		{name: "admin", set: func(config *runtimeConfig, value string) { config.AdminBearerTokenSHA256 = value }},
		{name: "upload parse readiness", set: func(config *runtimeConfig, value string) { config.UploadReadyForParseTokenHash = value }},
		{name: "upload image readiness", set: func(config *runtimeConfig, value string) { config.UploadReadyImageTokenHash = value }},
		{name: "upload variant source", set: func(config *runtimeConfig, value string) { config.UploadVariantOriginTokenHash = value }},
		{name: "source truth guardrail", set: func(config *runtimeConfig, value string) { config.SourceTruthGuardrailTokenHash = value }},
		{name: "source truth diagnostics", set: func(config *runtimeConfig, value string) { config.SourceTruthDiagnosticsTokenHash = value }},
		{name: "catalog read", set: func(config *runtimeConfig, value string) { config.CatalogReadTokenHash = value }},
		{name: "catalog publish", set: func(config *runtimeConfig, value string) { config.CatalogPublishTokenHash = value }},
		{name: "catalog snapshot", set: func(config *runtimeConfig, value string) { config.CatalogSnapshotTokenHash = value }},
	}
	actorFields := []struct {
		name string
		set  func(*runtimeConfig, string)
	}{
		{name: "upload parse readiness", set: func(config *runtimeConfig, value string) { config.UploadReadyForParseActorID = value }},
		{name: "upload image readiness", set: func(config *runtimeConfig, value string) { config.UploadReadyImageActorID = value }},
		{name: "upload variant source", set: func(config *runtimeConfig, value string) { config.UploadVariantOriginActorID = value }},
		{name: "source truth diagnostics", set: func(config *runtimeConfig, value string) { config.SourceTruthDiagnosticsActorID = value }},
		{name: "catalog read", set: func(config *runtimeConfig, value string) { config.CatalogReadActorID = value }},
		{name: "catalog publish", set: func(config *runtimeConfig, value string) { config.CatalogPublishActorID = value }},
		{name: "catalog snapshot", set: func(config *runtimeConfig, value string) { config.CatalogSnapshotActorID = value }},
		{name: "upload finalizer", set: func(config *runtimeConfig, value string) { config.UploadFinalizerActorID = value }},
	}
	downstreamTokens := []struct {
		name  string
		value func(runtimeConfig) string
	}{
		{name: "mapping", value: func(config runtimeConfig) string { return config.ParseSampleTokenHash }},
		{name: "handoff", value: func(config runtimeConfig) string { return config.ParseHandoffTokenHash }},
	}
	downstreamActors := []struct {
		name  string
		value func(runtimeConfig) string
	}{
		{name: "mapping", value: func(config runtimeConfig) string { return config.ParseSampleActorID }},
		{name: "handoff", value: func(config runtimeConfig) string { return config.ParseHandoffActorID }},
	}
	for _, field := range tokenFields {
		for _, downstream := range downstreamTokens {
			t.Run(downstream.name+" token aliases "+field.name, func(t *testing.T) {
				config := parseRunDownstreamConfigForTest()
				field.set(&config, downstream.value(config))
				if parseRunDownstreamServicesConfigured(config) {
					t.Fatal("privileged token alias was accepted")
				}
			})
		}
	}
	for _, field := range actorFields {
		for _, downstream := range downstreamActors {
			t.Run(downstream.name+" actor aliases "+field.name, func(t *testing.T) {
				config := parseRunDownstreamConfigForTest()
				field.set(&config, downstream.value(config))
				if parseRunDownstreamServicesConfigured(config) {
					t.Fatal("privileged actor alias was accepted")
				}
			})
		}
	}
}

func validParseRunDownstreamEnvironmentForTest() testEnv {
	return testEnv{
		"ZAPNA_CORE_IMPORT_PARSER_MAPPING_SAMPLE_SERVICE_TOKEN_SHA256":  sha256Hex("mapping-token"),
		"ZAPNA_CORE_IMPORT_PARSER_MAPPING_SAMPLE_ACTOR_ID":              "66666666-6666-4666-8666-666666666661",
		"ZAPNA_CORE_IMPORT_PARSER_MAPPING_SAMPLE_TENANT_ID":             "11111111-1111-4111-8111-111111111111",
		"ZAPNA_CORE_IMPORT_PARSER_MAPPING_SAMPLE_STORE_ID":              "22222222-2222-4222-8222-222222222222",
		"ZAPNA_CORE_IMPORT_PARSER_MAPPING_SAMPLE_OUTLET_ID":             "33333333-3333-4333-8333-333333333333",
		"ZAPNA_CORE_IMPORT_PARSER_PUBLISH_HANDOFF_SERVICE_TOKEN_SHA256": sha256Hex("publish-token"),
		"ZAPNA_CORE_IMPORT_PARSER_PUBLISH_HANDOFF_ACTOR_ID":             "66666666-6666-4666-8666-666666666662",
		"ZAPNA_CORE_IMPORT_PARSER_PUBLISH_HANDOFF_TENANT_ID":            "11111111-1111-4111-8111-111111111111",
		"ZAPNA_CORE_IMPORT_PARSER_PUBLISH_HANDOFF_STORE_ID":             "22222222-2222-4222-8222-222222222222",
		"ZAPNA_CORE_IMPORT_PARSER_PUBLISH_HANDOFF_OUTLET_ID":            "33333333-3333-4333-8333-333333333333",
	}
}

func parseRunDownstreamConfigForTest() runtimeConfig {
	return runtimeConfig{
		ParseSampleTokenHash: sha256Hex("mapping-token"), ParseSampleActorID: "66666666-6666-4666-8666-666666666661",
		ParseSampleTenantID: "11111111-1111-4111-8111-111111111111", ParseSampleStoreID: "22222222-2222-4222-8222-222222222222", ParseSampleOutletID: "33333333-3333-4333-8333-333333333333",
		ParseHandoffTokenHash: sha256Hex("publish-token"), ParseHandoffActorID: "66666666-6666-4666-8666-666666666662",
		ParseHandoffTenantID: "11111111-1111-4111-8111-111111111111", ParseHandoffStoreID: "22222222-2222-4222-8222-222222222222", ParseHandoffOutletID: "33333333-3333-4333-8333-333333333333",
	}
}

func parseRunDownstreamRequestForTest(token string) *http.Request {
	request := httptest.NewRequest(http.MethodGet, "/v1/internal/imports/parse-runs/55555555-5555-4555-8555-555555555555/handoff", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("X-Zapna-Tenant-ID", "11111111-1111-4111-8111-111111111111")
	request.Header.Set("X-Zapna-Store-ID", "22222222-2222-4222-8222-222222222222")
	request.Header.Set("X-Zapna-Outlet-ID", "33333333-3333-4333-8333-333333333333")
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("parse_run_id", "55555555-5555-4555-8555-555555555555")
	return request.WithContext(context.WithValue(request.Context(), chi.RouteCtxKey, routeContext))
}
