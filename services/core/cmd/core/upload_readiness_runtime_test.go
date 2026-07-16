package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/authz"
)

func TestProductionUploadReadinessServiceTokensAreScopeAndCapabilityIsolated(t *testing.T) {
	config := uploadReadinessRuntimeConfig()
	parseResolver := productionUploadReadinessRouteSecurityResolver(config, false)
	imageResolver := productionUploadReadinessRouteSecurityResolver(config, true)
	if parseResolver == nil || imageResolver == nil {
		t.Fatal("configured readiness resolver is nil")
	}

	parseRequest := scopedUploadReadinessRequest("parse-token")
	parseContext, err := parseResolver(parseRequest, api.RouteRecord{Capability: authz.CapabilityUploadReadyForParseRead})
	if err != nil {
		t.Fatalf("parse resolver: %v", err)
	}
	if parseContext.Actor.ID != config.UploadReadyForParseActorID ||
		len(parseContext.Actor.Capabilities) != 1 || parseContext.Actor.Capabilities[0] != authz.CapabilityUploadReadyForParseRead ||
		parseContext.Object.ID != uploadRuntimeUploadID || parseContext.Object.StoreID != uploadRuntimeStoreID || parseContext.Object.OutletID != uploadRuntimeOutletID {
		t.Fatalf("parse context = %#v", parseContext)
	}
	if _, err := parseResolver(parseRequest, api.RouteRecord{Capability: authz.CapabilityUploadReadyImageRead}); err == nil {
		t.Fatal("parse token received image capability")
	}
	if _, err := imageResolver(parseRequest, api.RouteRecord{Capability: authz.CapabilityUploadReadyImageRead}); err == nil {
		t.Fatal("parse token authenticated on image route")
	}
	missingToken := scopedUploadReadinessRequest("parse-token")
	missingToken.Header.Del("Authorization")
	if _, err := parseResolver(missingToken, api.RouteRecord{Capability: authz.CapabilityUploadReadyForParseRead}); err == nil {
		t.Fatal("missing service token authenticated")
	}

	imageRequest := scopedUploadReadinessRequest("image-token")
	imageContext, err := imageResolver(imageRequest, api.RouteRecord{Capability: authz.CapabilityUploadReadyImageRead})
	if err != nil || imageContext.Actor.ID != config.UploadReadyImageActorID || len(imageContext.Actor.Capabilities) != 1 ||
		imageContext.Actor.Capabilities[0] != authz.CapabilityUploadReadyImageRead {
		t.Fatalf("image context = %#v, %v", imageContext, err)
	}

	for _, header := range []string{"X-Zapna-Tenant-ID", "X-Zapna-Store-ID", "X-Zapna-Outlet-ID"} {
		request := scopedUploadReadinessRequest("parse-token")
		request.Header.Set(header, "99999999-9999-4999-8999-999999999999")
		if _, err := parseResolver(request, api.RouteRecord{Capability: authz.CapabilityUploadReadyForParseRead}); err == nil {
			t.Fatalf("resolver accepted wrong %s", header)
		}
	}
}

func TestUploadReadinessInternalRuntimeConfigurationRequiresBothConsumers(t *testing.T) {
	config := uploadReadinessRuntimeConfig()
	if !uploadReadinessConsumerAuthConfigured(config) {
		t.Fatal("complete readiness configuration rejected")
	}
	for _, mutate := range []func(*runtimeConfig){
		func(value *runtimeConfig) { value.UploadReadyForParseTokenHash = "" },
		func(value *runtimeConfig) { value.UploadReadyForParseActorID = "" },
		func(value *runtimeConfig) { value.UploadReadyImageTokenHash = value.UploadReadyForParseTokenHash },
		func(value *runtimeConfig) { value.UploadReadyImageActorID = value.UploadReadyForParseActorID },
		func(value *runtimeConfig) { value.UploadReadyImageStoreID = "" },
		func(value *runtimeConfig) { value.UploadReadyImageOutletID = "99999999-9999-4999-8999-999999999999" },
		func(value *runtimeConfig) {
			value.UploadReadyForParseTenantID = "tenant-not-a-uuid"
			value.UploadReadyImageTenantID = "tenant-not-a-uuid"
		},
		func(value *runtimeConfig) {
			value.UploadReadyForParseTenantID = "00000000-0000-0000-0000-000000000000"
			value.UploadReadyImageTenantID = "00000000-0000-0000-0000-000000000000"
		},
		func(value *runtimeConfig) { value.CatalogPublishTokenHash = value.UploadReadyForParseTokenHash },
		func(value *runtimeConfig) { value.CatalogPublishActorID = value.UploadReadyForParseActorID },
		func(value *runtimeConfig) { value.CatalogSnapshotTokenHash = value.UploadReadyImageTokenHash },
		func(value *runtimeConfig) { value.CatalogSnapshotActorID = value.UploadReadyImageActorID },
	} {
		candidate := config
		mutate(&candidate)
		if uploadReadinessConsumerAuthConfigured(candidate) {
			t.Fatalf("unsafe readiness consumer configuration accepted: %#v", candidate)
		}
	}
}

func TestUploadReadinessOnlyConfigurationCannotSilentlyStartWithoutUploadRuntime(t *testing.T) {
	config := uploadReadinessRuntimeConfig()
	config.Environment = api.EnvironmentProduction
	config.Listener = api.ListenerInternal
	if err := validateRuntimeUploadConfig(config); err == nil {
		t.Fatal("readiness-only configuration started without the V2-029 database/storage/scanner runtime")
	}
}

func uploadReadinessRuntimeConfig() runtimeConfig {
	return runtimeConfig{
		UploadReadyForParseTokenHash: sha256Hex("parse-token"), UploadReadyForParseActorID: "service:v2-033-parser",
		UploadReadyForParseTenantID: uploadRuntimeTenantID, UploadReadyForParseStoreID: uploadRuntimeStoreID, UploadReadyForParseOutletID: uploadRuntimeOutletID,
		UploadReadyImageTokenHash: sha256Hex("image-token"), UploadReadyImageActorID: "service:v2-025-image",
		UploadReadyImageTenantID: uploadRuntimeTenantID, UploadReadyImageStoreID: uploadRuntimeStoreID, UploadReadyImageOutletID: uploadRuntimeOutletID,
	}
}

func scopedUploadReadinessRequest(token string) *http.Request {
	request := httptest.NewRequest(http.MethodGet, "/v1/internal/uploads/"+uploadRuntimeUploadID+"/ready-for-parse", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("X-Zapna-Tenant-ID", uploadRuntimeTenantID)
	request.Header.Set("X-Zapna-Store-ID", uploadRuntimeStoreID)
	request.Header.Set("X-Zapna-Outlet-ID", uploadRuntimeOutletID)
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("upload_id", uploadRuntimeUploadID)
	return request.WithContext(context.WithValue(request.Context(), chi.RouteCtxKey, routeContext))
}
