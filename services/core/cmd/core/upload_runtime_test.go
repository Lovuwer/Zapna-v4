package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/httpserver"
	"github.com/zapna/core/internal/tenantscope"
	"github.com/zapna/core/internal/uploads"
)

const (
	uploadRuntimeTenantID = "11111111-1111-4111-8111-111111111111"
	uploadRuntimeStoreID  = "22222222-2222-4222-8222-222222222222"
	uploadRuntimeOutletID = "33333333-3333-4333-8333-333333333333"
	uploadRuntimeActorID  = "44444444-4444-4444-8444-444444444444"
	uploadRuntimeUploadID = "55555555-5555-4555-8555-555555555555"
	uploadRuntimeCaseID   = "66666666-6666-4666-8666-666666666666"
)

func TestProductionUploadRouteSecurityResolverBindsTenantAndExactSupportTransport(t *testing.T) {
	scope := uploads.Scope{TenantID: uploadRuntimeTenantID, StoreID: uploadRuntimeStoreID, OutletID: uploadRuntimeOutletID}
	metadata := &uploadMetadataReaderStub{metadata: uploads.SafeMetadata{
		Scope: scope, UploadID: uploadRuntimeUploadID, Kind: uploads.KindStockSheet,
		State: uploads.StateRequested, OriginalFilename: "stock.csv", DeclaredContentType: "text/csv",
		UploadedByActorID: uploadRuntimeActorID, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}}
	support := &exactUploadSupportResolverStub{scope: scope}
	session := &visibilityRouteAuthSessionStub{response: authstepup.RouteAuthContextResponse{Context: authstepup.AuthContext{
		ActorID: uploadRuntimeActorID, ActorType: authstepup.ActorTypeTenantMember, TenantID: uploadRuntimeTenantID,
		Capabilities: authstepup.CapabilitySnapshot{Capabilities: []string{authz.CapabilityUploadMetadataRead}},
	}}}
	resolver := productionUploadRouteSecurityResolver(session, metadata, support, scope)
	if resolver == nil {
		t.Fatal("production upload security resolver is nil")
	}
	record := routeRecordByOperationForTest(t, "getUploadMetadata")

	t.Run("tenant member", func(t *testing.T) {
		metadata.reset()
		request := uploadRuntimeRequest(http.MethodGet, uploadRuntimeUploadID)
		security, err := resolver(request, record)
		if err != nil {
			t.Fatalf("resolve tenant upload security: %v", err)
		}
		if !security.Object.Exists || security.Object.ExactUploadSupportGrant != nil || metadata.calls != 1 {
			t.Fatalf("tenant security=%#v metadata calls=%d", security, metadata.calls)
		}
		assertUploadRuntimePredicateAllowed(t, security, record)
	})

	t.Run("ordinary tenant header injection is hidden", func(t *testing.T) {
		metadata.reset()
		request := uploadRuntimeRequest(http.MethodGet, uploadRuntimeUploadID)
		request.Header.Set("X-Zapna-Support-Case-ID", uploadRuntimeCaseID)
		security, err := resolver(request, record)
		if err != nil {
			t.Fatalf("resolve injected tenant support header: %v", err)
		}
		if security.Object.Exists || metadata.calls != 0 || support.calls != 0 {
			t.Fatalf("injected header security=%#v metadata/support calls=%d/%d", security, metadata.calls, support.calls)
		}
		assertUploadRuntimePredicateHidden(t, security, record)
	})

	t.Run("platform exact support", func(t *testing.T) {
		metadata.reset()
		support.reset()
		session.response.Context.ActorType = authstepup.ActorTypePlatformMember
		session.response.Context.TenantID = ""
		session.response.Context.Capabilities.Capabilities = nil
		request := uploadRuntimeRequest(http.MethodGet, uploadRuntimeUploadID)
		request.Header.Set("X-Zapna-Support-Case-ID", uploadRuntimeCaseID)
		security, err := resolver(request, record)
		if err != nil {
			t.Fatalf("resolve exact platform support: %v", err)
		}
		if !security.Object.Exists || security.Object.ExactUploadSupportGrant == nil || metadata.calls != 1 || support.calls != 1 {
			t.Fatalf("platform security=%#v metadata/support calls=%d/%d", security, metadata.calls, support.calls)
		}
		assertUploadRuntimePredicateAllowed(t, security, record)
	})

	t.Run("platform denied authority is uniformly hidden", func(t *testing.T) {
		metadata.reset()
		support.reset()
		support.err = errors.New("inactive binding")
		request := uploadRuntimeRequest(http.MethodGet, uploadRuntimeUploadID)
		request.Header.Set("X-Zapna-Support-Case-ID", uploadRuntimeCaseID)
		if _, err := resolver(request, record); err == nil || err.Error() != "object.not_found" {
			t.Fatalf("denied support error = %v", err)
		}
		if metadata.calls != 0 || support.calls != 1 {
			t.Fatalf("denied metadata/support calls=%d/%d", metadata.calls, support.calls)
		}
		support.err = nil
	})

	t.Run("platform malformed or missing case is uniformly hidden", func(t *testing.T) {
		for _, caseID := range []string{"", "not-a-uuid"} {
			metadata.reset()
			support.reset()
			request := uploadRuntimeRequest(http.MethodGet, uploadRuntimeUploadID)
			request.Header.Set("X-Zapna-Support-Case-ID", caseID)
			if _, err := resolver(request, record); err == nil || err.Error() != "object.not_found" {
				t.Fatalf("case %q error = %v", caseID, err)
			}
			if metadata.calls != 0 {
				t.Fatalf("case %q metadata calls = %d", caseID, metadata.calls)
			}
		}
	})
}

func TestProductionUploadRouteSecurityResolverCreateAndCancelHeaderRules(t *testing.T) {
	scope := uploads.Scope{TenantID: uploadRuntimeTenantID, StoreID: uploadRuntimeStoreID, OutletID: uploadRuntimeOutletID}
	metadata := &uploadMetadataReaderStub{metadata: uploads.SafeMetadata{
		Scope: scope, UploadID: uploadRuntimeUploadID, Kind: uploads.KindStockSheet, State: uploads.StateRequested,
		UploadedByActorID: uploadRuntimeActorID, OriginalFilename: "stock.csv", DeclaredContentType: "text/csv",
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}}
	session := &visibilityRouteAuthSessionStub{response: authstepup.RouteAuthContextResponse{Context: authstepup.AuthContext{
		ActorID: uploadRuntimeActorID, ActorType: authstepup.ActorTypeTenantMember, TenantID: uploadRuntimeTenantID,
		Capabilities: authstepup.CapabilitySnapshot{Capabilities: []string{authz.CapabilityUploadRequest, authz.CapabilityUploadCancel}},
	}}}
	resolver := productionUploadRouteSecurityResolver(session, metadata, &exactUploadSupportResolverStub{scope: scope}, scope)

	for _, operationID := range []string{
		"createStockSheetUpload",
		"createFreshProduceSheetUpload",
		"createProductImageUpload",
	} {
		createRecord := routeRecordByOperationForTest(t, operationID)
		createSecurity, err := resolver(uploadRuntimeRequest(http.MethodPost, ""), createRecord)
		if err != nil || !createSecurity.Object.Exists || createSecurity.Object.ID != createRecord.OperationID {
			t.Fatalf("%s security=%#v err=%v", operationID, createSecurity, err)
		}
		assertUploadRuntimePredicateAllowed(t, createSecurity, createRecord)
	}

	t.Run("same tenant alternate store or outlet is hidden", func(t *testing.T) {
		for _, header := range []string{"X-Zapna-Store-ID", "X-Zapna-Outlet-ID"} {
			for _, operationID := range []string{"createStockSheetUpload", "createFreshProduceSheetUpload"} {
				createRecord := routeRecordByOperationForTest(t, operationID)
				request := uploadRuntimeRequest(http.MethodPost, "")
				request.Header.Set(header, "77777777-7777-4777-8777-777777777777")
				security, err := resolver(request, createRecord)
				if err != nil {
					t.Fatalf("%s %s scope substitution: %v", operationID, header, err)
				}
				if security.Object.Exists || security.Object.StoreID != scope.StoreID || security.Object.OutletID != scope.OutletID {
					t.Fatalf("%s %s security = %#v, want hidden authoritative assigned scope", operationID, header, security)
				}
				assertUploadRuntimePredicateHidden(t, security, createRecord)
			}
		}
	})

	t.Run("missing assigned scope fails create closed", func(t *testing.T) {
		unassigned := productionUploadRouteSecurityResolver(session, metadata, &exactUploadSupportResolverStub{scope: scope}, uploads.Scope{})
		createRecord := routeRecordByOperationForTest(t, "createStockSheetUpload")
		security, err := unassigned(uploadRuntimeRequest(http.MethodPost, ""), createRecord)
		if err != nil {
			t.Fatalf("resolve unassigned create: %v", err)
		}
		if security.Object.Exists {
			t.Fatalf("unassigned create security = %#v, want hidden", security)
		}
		assertUploadRuntimePredicateHidden(t, security, createRecord)
	})

	cancelRecord := routeRecordByOperationForTest(t, "cancelUpload")
	cancelRequest := uploadRuntimeRequest(http.MethodPost, uploadRuntimeUploadID)
	cancelSecurity, err := resolver(cancelRequest, cancelRecord)
	if err != nil {
		t.Fatalf("resolve owner cancellation: %v", err)
	}
	assertUploadRuntimePredicateAllowed(t, cancelSecurity, cancelRecord)

	metadata.reset()
	cancelRequest = uploadRuntimeRequest(http.MethodPost, uploadRuntimeUploadID)
	cancelRequest.Header.Set("X-Zapna-Support-Case-ID", uploadRuntimeCaseID)
	cancelSecurity, err = resolver(cancelRequest, cancelRecord)
	if err != nil {
		t.Fatalf("resolve cancellation support-header injection: %v", err)
	}
	if metadata.calls != 0 {
		t.Fatalf("cancel support-header injection read metadata %d times", metadata.calls)
	}
	assertUploadRuntimePredicateHidden(t, cancelSecurity, cancelRecord)
}

func TestUploadStorageReferenceRuntimeConfigurationRejectsUnsafeKeyrings(t *testing.T) {
	primary := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x41}, 32))
	other := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x42}, 32))
	for _, test := range []struct {
		name    string
		primary string
		decrypt string
	}{
		{name: "invalid primary length", primary: base64.StdEncoding.EncodeToString(make([]byte, 31))},
		{name: "duplicate key material", primary: primary, decrypt: fmt.Sprintf(`[{"id":"old","key_base64":%q}]`, primary)},
		{name: "duplicate key id", primary: primary, decrypt: fmt.Sprintf(`[{"id":"primary","key_base64":%q}]`, other)},
		{name: "unknown JSON field", primary: primary, decrypt: fmt.Sprintf(`[{"id":"old","key_base64":%q,"secret":"forbidden"}]`, other)},
		{name: "trailing JSON", primary: primary, decrypt: `[] {}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := uploadStorageReferenceKeyring(runtimeConfig{
				UploadStorageRefPrimaryID:        "primary",
				UploadStorageRefPrimaryKeyBase64: test.primary,
				UploadStorageRefDecryptKeysJSON:  test.decrypt,
			})
			if err == nil {
				t.Fatal("unsafe keyring configuration was accepted")
			}
		})
	}
}

func TestUploadStorageReferenceRuntimeConfigurationAcceptsPrimaryAndDecryptOnlyKeys(t *testing.T) {
	primary := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x51}, 32))
	old := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x52}, 32))
	keyring, err := uploadStorageReferenceKeyring(runtimeConfig{
		UploadStorageRefPrimaryID:        "new-primary",
		UploadStorageRefPrimaryKeyBase64: primary,
		UploadStorageRefDecryptKeysJSON:  fmt.Sprintf(`[{"id":"old","key_base64":%q}]`, old),
	})
	if err != nil || keyring == nil {
		t.Fatalf("keyring = %v, %v", keyring, err)
	}
}

func TestUploadStorageReferenceRuntimeConfigurationLoadsOneMountedKeyringAuthority(t *testing.T) {
	primary := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x53}, 32))
	path := filepath.Join(t.TempDir(), "upload-keyring.json")
	document := fmt.Sprintf(`{"schema_version":"v2-029.storage-reference-keyring.v1","synthetic":false,"primary":{"id":"primary","key_base64":%q},"decrypt_only":[]}`+"\n", primary)
	if err := os.WriteFile(path, []byte(document), 0o600); err != nil {
		t.Fatalf("write keyring: %v", err)
	}
	keyring, err := uploadStorageReferenceKeyring(runtimeConfig{UploadStorageRefKeyringFile: path})
	if err != nil || keyring == nil {
		t.Fatalf("mounted keyring = %v, %v", keyring, err)
	}
	if _, err := uploadStorageReferenceKeyring(runtimeConfig{
		UploadStorageRefKeyringFile: path, UploadStorageRefPrimaryID: "parallel-authority",
	}); err == nil {
		t.Fatal("mounted and environment keyring authorities were accepted together")
	}
}

func TestUploadSyntheticRuntimeRequiresExactLocalMountedAuthority(t *testing.T) {
	primary := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x54}, 32))
	productionDocument := fmt.Sprintf(`{"schema_version":"v2-029.storage-reference-keyring.v1","synthetic":false,"primary":{"id":"primary","key_base64":%q},"decrypt_only":[]}`+"\n", primary)
	writeKeyring := func(name, document string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, []byte(document), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	productionPath := writeKeyring("production.json", productionDocument)
	syntheticPath := writeKeyring("synthetic.json", strings.Replace(productionDocument, `"synthetic":false`, `"synthetic":true`, 1))

	if keyring, err := uploadStorageReferenceKeyring(runtimeConfig{
		Environment: api.EnvironmentLocal, UploadSyntheticRuntime: true, UploadStorageRefKeyringFile: syntheticPath,
	}); err != nil || keyring == nil {
		t.Fatalf("explicit local synthetic keyring=%v error=%v", keyring, err)
	}
	for _, test := range []struct {
		name   string
		config runtimeConfig
	}{
		{name: "local marker without flag", config: runtimeConfig{Environment: api.EnvironmentLocal, UploadStorageRefKeyringFile: syntheticPath}},
		{name: "production environment", config: runtimeConfig{Environment: api.EnvironmentProduction, UploadSyntheticRuntime: true, UploadStorageRefKeyringFile: syntheticPath}},
		{name: "production keyring in synthetic runtime", config: runtimeConfig{Environment: api.EnvironmentLocal, UploadSyntheticRuntime: true, UploadStorageRefKeyringFile: productionPath}},
		{name: "environment key authority in synthetic runtime", config: runtimeConfig{Environment: api.EnvironmentLocal, UploadSyntheticRuntime: true, UploadStorageRefPrimaryID: "primary", UploadStorageRefPrimaryKeyBase64: primary}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := uploadStorageReferenceKeyring(test.config); err == nil {
				t.Fatal("invalid synthetic runtime key authority was accepted")
			}
		})
	}

	valid := validUploadRuntimeEnvironmentForTest()
	delete(valid, "ZAPNA_CORE_UPLOAD_STORAGE_REF_PRIMARY_ID")
	delete(valid, "ZAPNA_CORE_UPLOAD_STORAGE_REF_PRIMARY_KEY_BASE64")
	valid["ZAPNA_CORE_UPLOAD_STORAGE_REFERENCE_KEYRING_FILE"] = syntheticPath
	valid["ZAPNA_CORE_UPLOAD_SYNTHETIC_RUNTIME"] = "true"
	config, err := loadRuntimeConfig(nil, valid.lookup)
	if err != nil || !config.UploadSyntheticRuntime {
		t.Fatalf("load explicit synthetic runtime config=%#v error=%v", config, err)
	}
	for _, invalid := range []string{"false", "1", " true ", "TRUE"} {
		candidate := validUploadRuntimeEnvironmentForTest()
		candidate["ZAPNA_CORE_UPLOAD_SYNTHETIC_RUNTIME"] = invalid
		if _, err := loadRuntimeConfig(nil, candidate.lookup); err == nil {
			t.Fatalf("non-exact synthetic runtime flag %q was accepted", invalid)
		}
	}
	production := valid
	production["ZAPNA_CORE_ENVIRONMENT"] = api.EnvironmentProduction
	if _, err := loadRuntimeConfig(nil, production.lookup); err == nil {
		t.Fatal("production environment accepted synthetic runtime authority")
	}
}

func TestUploadRuntimeConfigLoadsProviderNeutralS3Environment(t *testing.T) {
	env := validUploadRuntimeEnvironmentForTest()
	config, err := loadRuntimeConfig(nil, env.lookup)
	if err != nil {
		t.Fatalf("load upload runtime configuration: %v", err)
	}
	if config.UploadS3Region != "self-hosted-region" || config.UploadS3Bucket != "private-uploads" ||
		config.UploadS3KMSKeyID != "openbao/transit/zapna-uploads" || config.UploadS3RawPrefix != "incoming" ||
		config.UploadS3VariantPrefix != "processed" || config.UploadS3Endpoint != "https://objects.internal.example" ||
		config.UploadS3AddressingStyle != uploads.S3AddressingPath || config.UploadS3TLSCAFile != "/run/secrets/object-store-ca.pem" ||
		config.UploadPublicBaseURL != "https://images.example.test" {
		t.Fatalf("provider-neutral upload configuration = %#v", config)
	}
	providerConfig := uploadS3StorageConfig(config)
	if providerConfig.AddressingStyle != uploads.S3AddressingPath ||
		providerConfig.TLSCAFile != "/run/secrets/object-store-ca.pem" || providerConfig.AllowInsecureTestEndpoint {
		t.Fatalf("S3 provider configuration = %#v", providerConfig)
	}
}

func TestUploadRuntimePartialProviderEnvironmentFailsClosed(t *testing.T) {
	for _, test := range []struct {
		name  string
		key   string
		value string
	}{
		{name: "region", key: "ZAPNA_CORE_UPLOAD_S3_REGION", value: "self-hosted-region"},
		{name: "bucket", key: "ZAPNA_CORE_UPLOAD_S3_BUCKET", value: "private-uploads"},
		{name: "KMS key", key: "ZAPNA_CORE_UPLOAD_S3_KMS_KEY_ID", value: "openbao/transit/zapna-uploads"},
		{name: "endpoint", key: "ZAPNA_CORE_UPLOAD_S3_ENDPOINT", value: "https://objects.internal.example"},
		{name: "whitespace endpoint", key: "ZAPNA_CORE_UPLOAD_S3_ENDPOINT", value: "   "},
		{name: "addressing style", key: "ZAPNA_CORE_UPLOAD_S3_ADDRESSING_STYLE", value: "path"},
		{name: "TLS CA", key: "ZAPNA_CORE_UPLOAD_S3_TLS_CA_FILE", value: "/run/secrets/object-store-ca.pem"},
		{name: "whitespace TLS CA", key: "ZAPNA_CORE_UPLOAD_S3_TLS_CA_FILE", value: "   "},
		{name: "raw prefix", key: "ZAPNA_CORE_UPLOAD_S3_RAW_PREFIX", value: "incoming"},
		{name: "variant prefix", key: "ZAPNA_CORE_UPLOAD_S3_VARIANT_PREFIX", value: "processed"},
		{name: "public base", key: "ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL", value: "https://images.example.test"},
	} {
		t.Run(test.name, func(t *testing.T) {
			env := testEnv{test.key: test.value}
			if _, err := loadRuntimeConfig(nil, env.lookup); err == nil {
				t.Fatalf("partial provider configuration error = %v", err)
			}
		})
	}

	for _, test := range []struct {
		name  string
		key   string
		value string
	}{
		{name: "unchanged raw default", key: "ZAPNA_CORE_UPLOAD_S3_RAW_PREFIX", value: "raw"},
		{name: "unchanged variant default", key: "ZAPNA_CORE_UPLOAD_S3_VARIANT_PREFIX", value: "variants"},
	} {
		t.Run(test.name, func(t *testing.T) {
			env := testEnv{test.key: test.value}
			if _, err := loadRuntimeConfig(nil, env.lookup); err != nil {
				t.Fatalf("default-only provider configuration error = %v", err)
			}
		})
	}
}

func TestUploadRuntimeProviderEnvironmentPreservesSharedValidationAuthority(t *testing.T) {
	for _, test := range []struct {
		name  string
		key   string
		value string
	}{
		{name: "region whitespace", key: "ZAPNA_CORE_UPLOAD_S3_REGION", value: " self-hosted-region"},
		{name: "bucket whitespace", key: "ZAPNA_CORE_UPLOAD_S3_BUCKET", value: "private-uploads "},
		{name: "KMS key whitespace", key: "ZAPNA_CORE_UPLOAD_S3_KMS_KEY_ID", value: " openbao/transit/zapna-uploads"},
		{name: "raw prefix whitespace", key: "ZAPNA_CORE_UPLOAD_S3_RAW_PREFIX", value: " incoming"},
		{name: "variant prefix whitespace", key: "ZAPNA_CORE_UPLOAD_S3_VARIANT_PREFIX", value: "processed "},
		{name: "endpoint whitespace", key: "ZAPNA_CORE_UPLOAD_S3_ENDPOINT", value: " https://objects.internal.example"},
		{name: "addressing style whitespace", key: "ZAPNA_CORE_UPLOAD_S3_ADDRESSING_STYLE", value: "path "},
		{name: "TLS CA whitespace", key: "ZAPNA_CORE_UPLOAD_S3_TLS_CA_FILE", value: " /run/secrets/object-store-ca.pem"},
		{name: "public base whitespace", key: "ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL", value: "https://images.example.test "},
	} {
		t.Run(test.name, func(t *testing.T) {
			env := validUploadRuntimeEnvironmentForTest()
			env[test.key] = test.value
			if _, err := loadRuntimeConfig(nil, env.lookup); err == nil {
				t.Fatal("noncanonical provider environment was normalized before shared validation")
			}
		})
	}
}

func TestUploadRuntimeConfigRejectsLegacyAddressingAndTLSBypassEnvironment(t *testing.T) {
	for _, key := range []string{
		"ZAPNA_CORE_UPLOAD_S3_USE_PATH_STYLE",
		"ZAPNA_CORE_UPLOAD_S3_ALLOW_INSECURE_TEST_ENDPOINT",
		"ZAPNA_CORE_UPLOAD_S3_INSECURE_SKIP_VERIFY",
		"ZAPNA_CORE_UPLOAD_S3_ACCESS_KEY_ID",
		"ZAPNA_CORE_UPLOAD_S3_SECRET_ACCESS_KEY",
		"ZAPNA_CORE_UPLOAD_S3_SESSION_TOKEN",
	} {
		t.Run(key, func(t *testing.T) {
			env := validUploadRuntimeEnvironmentForTest()
			env[key] = "true"
			if key == "ZAPNA_CORE_UPLOAD_S3_USE_PATH_STYLE" {
				delete(env, "ZAPNA_CORE_UPLOAD_S3_ADDRESSING_STYLE")
			}
			if _, err := loadRuntimeConfig(nil, env.lookup); err == nil {
				t.Fatalf("forbidden upload provider environment %s was accepted", key)
			}
		})
	}
}

func TestUploadRuntimeInvalidProviderConfigurationCannotSilentlyDisable(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*runtimeConfig)
	}{
		{name: "HTTP staging endpoint", mutate: func(config *runtimeConfig) { config.UploadS3Endpoint = "http://objects.staging.internal.example" }},
		{name: "missing addressing style", mutate: func(config *runtimeConfig) { config.UploadS3AddressingStyle = "" }},
		{name: "whitespace TLS CA", mutate: func(config *runtimeConfig) { config.UploadS3TLSCAFile = " " }},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := validUploadRuntimeConfigForTest()
			test.mutate(&config)
			if _, err := buildProductionUploadRuntime(config, nil); err == nil {
				t.Fatal("requested invalid provider configuration silently disabled the upload runtime")
			}
		})
	}
}

func TestUploadProviderConfigRequestedUsesOneCompleteSignalSet(t *testing.T) {
	defaults := runtimeConfig{UploadS3RawPrefix: "raw", UploadS3VariantPrefix: "variants"}
	if uploadProviderConfigRequested(defaults) {
		t.Fatal("default prefixes requested the upload provider")
	}
	for _, test := range []struct {
		name   string
		mutate func(*runtimeConfig)
	}{
		{name: "explicit environment signal", mutate: func(config *runtimeConfig) { config.UploadS3ProviderConfigRequested = true }},
		{name: "region", mutate: func(config *runtimeConfig) { config.UploadS3Region = "region" }},
		{name: "bucket", mutate: func(config *runtimeConfig) { config.UploadS3Bucket = "bucket" }},
		{name: "KMS key", mutate: func(config *runtimeConfig) { config.UploadS3KMSKeyID = "key" }},
		{name: "endpoint", mutate: func(config *runtimeConfig) { config.UploadS3Endpoint = "https://objects.internal.example" }},
		{name: "whitespace endpoint", mutate: func(config *runtimeConfig) { config.UploadS3Endpoint = " " }},
		{name: "addressing style", mutate: func(config *runtimeConfig) { config.UploadS3AddressingStyle = uploads.S3AddressingPath }},
		{name: "TLS CA", mutate: func(config *runtimeConfig) { config.UploadS3TLSCAFile = "/run/secrets/ca.pem" }},
		{name: "public base", mutate: func(config *runtimeConfig) { config.UploadPublicBaseURL = "https://images.example.test" }},
		{name: "raw prefix override", mutate: func(config *runtimeConfig) { config.UploadS3RawPrefix = "incoming" }},
		{name: "invalid empty raw prefix", mutate: func(config *runtimeConfig) { config.UploadS3RawPrefix = "" }},
		{name: "variant prefix override", mutate: func(config *runtimeConfig) { config.UploadS3VariantPrefix = "processed" }},
		{name: "invalid empty variant prefix", mutate: func(config *runtimeConfig) { config.UploadS3VariantPrefix = "" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := defaults
			test.mutate(&config)
			if !uploadProviderConfigRequested(config) {
				t.Fatal("provider configuration signal was ignored")
			}
		})
	}
}

func TestUploadRuntimeConfigDoesNotOwnS3CredentialSecrets(t *testing.T) {
	typeOfConfig := reflect.TypeOf(runtimeConfig{})
	for index := 0; index < typeOfConfig.NumField(); index++ {
		fieldName := typeOfConfig.Field(index).Name
		if !strings.HasPrefix(fieldName, "UploadS3") {
			continue
		}
		normalized := strings.ToLower(fieldName)
		for _, forbidden := range []string{"accesskey", "secretkey", "sessiontoken", "credential"} {
			if strings.Contains(normalized, forbidden) {
				t.Fatalf("runtimeConfig contains direct S3 credential field %q", fieldName)
			}
		}
	}
}

func TestUploadRuntimeClamdAndWorkerConfigurationFailsClosed(t *testing.T) {
	valid := validUploadRuntimeConfigForTest()
	if err := validateRuntimeUploadConfig(valid); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		mutate func(*runtimeConfig)
	}{
		{"missing endpoint", func(value *runtimeConfig) { value.UploadS3Endpoint = "" }},
		{"HTTP endpoint", func(value *runtimeConfig) { value.UploadS3Endpoint = "http://objects.staging.internal.example" }},
		{"missing addressing style", func(value *runtimeConfig) { value.UploadS3AddressingStyle = "" }},
		{"misspelled addressing style", func(value *runtimeConfig) { value.UploadS3AddressingStyle = "virtual-hosted" }},
		{"whitespace TLS CA", func(value *runtimeConfig) { value.UploadS3TLSCAFile = " " }},
		{"missing clamd", func(value *runtimeConfig) { value.UploadClamdAddress = "" }},
		{"undersized scan", func(value *runtimeConfig) { value.UploadClamdMaxScanSizeBytes-- }},
		{"undersized file", func(value *runtimeConfig) { value.UploadClamdMaxFileSizeBytes-- }},
		{"alerts disabled", func(value *runtimeConfig) { value.UploadClamdAlertExceedsMax = false }},
		{"invalid batch", func(value *runtimeConfig) { value.UploadWorkerBatchSize = 0 }},
		{"invalid concurrency", func(value *runtimeConfig) { value.UploadWorkerConcurrency = 17 }},
		{"noncanonical dial timeout", func(value *runtimeConfig) { value.UploadClamdDialTimeout = 2 * time.Second }},
		{"noncanonical scan timeout", func(value *runtimeConfig) { value.UploadClamdScanTimeout = 30 * time.Second }},
		{"invalid storage key", func(value *runtimeConfig) { value.UploadStorageRefPrimaryKeyBase64 = "not-base64" }},
		{"invalid public base URL", func(value *runtimeConfig) { value.UploadPublicBaseURL = "http://images.example.test" }},
		{"undersized stream", func(value *runtimeConfig) { value.UploadClamdMaximumStreamBytes = uploads.MaxStockSheetBytes - 1 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidate := valid
			test.mutate(&candidate)
			if err := validateRuntimeUploadConfig(candidate); err == nil {
				t.Fatal("invalid upload runtime configuration accepted")
			}
		})
	}
}

func validUploadRuntimeConfigForTest() runtimeConfig {
	return runtimeConfig{
		Environment:         api.EnvironmentStaging,
		RegistryDatabaseURL: "postgres://database",
		UploadS3Region:      "ap-south-1", UploadS3Bucket: "private", UploadS3KMSKeyID: "kms-key",
		UploadS3Endpoint: "https://objects.staging.internal.example", UploadS3AddressingStyle: uploads.S3AddressingVirtualHosted,
		UploadS3RawPrefix: "raw", UploadS3VariantPrefix: "variants", UploadS3TLSCAFile: "/run/secrets/object-store-ca.pem",
		UploadStorageRefPrimaryID:        "primary",
		UploadStorageRefPrimaryKeyBase64: base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x61}, 32)),
		UploadFinalizerActorID:           uploadRuntimeActorID,
		UploadClamdNetwork:               "tcp", UploadClamdAddress: "clamd:3310",
		UploadClamdDialTimeout: 3 * time.Second, UploadClamdScanTimeout: 60 * time.Second,
		UploadClamdMaximumStreamBytes: uploads.RequiredClamdMaxFileSizeBytes,
		UploadClamdMaxScanSizeBytes:   uploads.RequiredClamdMaxScanSizeBytes,
		UploadClamdMaxFileSizeBytes:   uploads.RequiredClamdMaxFileSizeBytes,
		UploadClamdMaxRecursion:       uploads.RequiredClamdMaxRecursion,
		UploadClamdMaxFiles:           uploads.RequiredClamdMaxFiles,
		UploadClamdAlertExceedsMax:    true,
		UploadWorkerPollInterval:      2 * time.Second, UploadWorkerBatchSize: 16, UploadWorkerConcurrency: 2,
	}
}

func validUploadRuntimeEnvironmentForTest() testEnv {
	return testEnv{
		"ZAPNA_DATABASE_URL":                               "postgres://database",
		"ZAPNA_CORE_UPLOAD_S3_REGION":                      "self-hosted-region",
		"ZAPNA_CORE_UPLOAD_S3_BUCKET":                      "private-uploads",
		"ZAPNA_CORE_UPLOAD_S3_KMS_KEY_ID":                  "openbao/transit/zapna-uploads",
		"ZAPNA_CORE_UPLOAD_S3_RAW_PREFIX":                  "incoming",
		"ZAPNA_CORE_UPLOAD_S3_VARIANT_PREFIX":              "processed",
		"ZAPNA_CORE_UPLOAD_S3_ENDPOINT":                    "https://objects.internal.example",
		"ZAPNA_CORE_UPLOAD_S3_ADDRESSING_STYLE":            "path",
		"ZAPNA_CORE_UPLOAD_S3_TLS_CA_FILE":                 "/run/secrets/object-store-ca.pem",
		"ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL":                "https://images.example.test",
		"ZAPNA_CORE_UPLOAD_STORAGE_REF_PRIMARY_ID":         "primary",
		"ZAPNA_CORE_UPLOAD_STORAGE_REF_PRIMARY_KEY_BASE64": base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x71}, 32)),
		"ZAPNA_CORE_UPLOAD_FINALIZER_ACTOR_ID":             uploadRuntimeActorID,
		"ZAPNA_CORE_UPLOAD_CLAMD_ADDRESS":                  "clamd:3310",
		"ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET":            strings.Repeat("c", 32),
	}
}

type uploadMetadataReaderStub struct {
	metadata uploads.SafeMetadata
	err      error
	calls    int
	request  uploads.UploadRequestContext
	uploadID string
}

func (reader *uploadMetadataReaderStub) AuthorizationProjection(_ context.Context, request uploads.UploadRequestContext, uploadID string) (uploads.UploadAuthorizationProjection, error) {
	reader.calls++
	reader.request = request
	reader.uploadID = uploadID
	return uploads.UploadAuthorizationProjection{
		UploadedByActorID: reader.metadata.UploadedByActorID,
		State:             reader.metadata.State,
	}, reader.err
}

func (reader *uploadMetadataReaderStub) reset() {
	reader.calls = 0
	reader.request = uploads.UploadRequestContext{}
	reader.uploadID = ""
}

type exactUploadSupportResolverStub struct {
	scope tenantscope.Scope
	err   error
	calls int
}

func (resolver *exactUploadSupportResolverStub) ResolveExactUploadSupportAuthority(context.Context, string, string, string) (tenantscope.Scope, error) {
	resolver.calls++
	return resolver.scope, resolver.err
}

func (resolver *exactUploadSupportResolverStub) reset() {
	resolver.calls = 0
	resolver.err = nil
}

func uploadRuntimeRequest(method string, uploadID string) *http.Request {
	request := httptest.NewRequest(method, "/v1/uploads/"+uploadID, nil)
	request.Header.Set(api.RequestIDHeader, "77777777-7777-4777-8777-777777777777")
	request.Header.Set("Authorization", "Bearer opaque-session-evidence")
	request.Header.Set("X-Zapna-Store-ID", uploadRuntimeStoreID)
	request.Header.Set("X-Zapna-Outlet-ID", uploadRuntimeOutletID)
	if uploadID == "" {
		return request
	}
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("upload_id", uploadID)
	return request.WithContext(context.WithValue(request.Context(), chi.RouteCtxKey, routeContext))
}

func assertUploadRuntimePredicateAllowed(t *testing.T, security httpserver.RouteSecurityContext, record api.RouteRecord) {
	t.Helper()
	decision := authz.EvaluateObjectPredicate(security.Actor, security.Object, record.Capability, record.ObjectPredicate)
	if !decision.Allowed {
		t.Fatalf("upload runtime predicate decision = %#v, want allow", decision)
	}
}

func assertUploadRuntimePredicateHidden(t *testing.T, security httpserver.RouteSecurityContext, record api.RouteRecord) {
	t.Helper()
	decision := authz.EvaluateObjectPredicate(security.Actor, security.Object, record.Capability, record.ObjectPredicate)
	if decision.Allowed || decision.Code != "object.not_found" || decision.AuditEvent != "authorization.object_hidden.denied" {
		t.Fatalf("upload runtime predicate decision = %#v, want hidden", decision)
	}
}
