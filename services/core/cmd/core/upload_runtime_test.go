package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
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
	resolver := productionUploadRouteSecurityResolver(session, metadata, support)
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
	resolver := productionUploadRouteSecurityResolver(session, metadata, &exactUploadSupportResolverStub{scope: scope})

	createRecord := routeRecordByOperationForTest(t, "createStockSheetUpload")
	createSecurity, err := resolver(uploadRuntimeRequest(http.MethodPost, ""), createRecord)
	if err != nil || !createSecurity.Object.Exists || createSecurity.Object.ID != createRecord.OperationID {
		t.Fatalf("create security=%#v err=%v", createSecurity, err)
	}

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

func TestUploadRuntimeClamdAndWorkerConfigurationFailsClosed(t *testing.T) {
	valid := runtimeConfig{
		Environment:         api.EnvironmentStaging,
		RegistryDatabaseURL: "postgres://database",
		UploadS3Region:      "ap-south-1", UploadS3Bucket: "private", UploadS3KMSKeyID: "kms-key",
		UploadS3Endpoint:  "https://objects.staging.internal.example",
		UploadS3RawPrefix: "raw", UploadS3VariantPrefix: "variants",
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
	if err := validateRuntimeUploadConfig(valid); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		mutate func(*runtimeConfig)
	}{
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
