package httpserver

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/authz"
)

const (
	testReadinessUploadID = "66666666-6666-4666-8666-666666666666"
	testReadinessTenantID = "33333333-3333-4333-8333-333333333333"
	testReadinessStoreID  = "44444444-4444-4444-8444-444444444444"
	testReadinessOutletID = "55555555-5555-4555-8555-555555555555"
)

func TestUploadInternalRouteRequiresInternalListenerVersionAndExactCapability(t *testing.T) {
	path := "/v1/internal/uploads/" + testReadinessUploadID + "/ready-for-parse"
	resolver := uploadReadinessTestResolver(authz.CapabilityUploadReadyForParseRead)
	request := func(handler http.Handler, version string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		if version != "" {
			r.Header.Set(apiversioning.InternalAPIVersionHeader, version)
		}
		r.Header.Set("Authorization", "Bearer service-looking-token")
		r.Header.Set("X-Zapna-Tenant-ID", testReadinessTenantID)
		r.Header.Set("X-Zapna-Store-ID", testReadinessStoreID)
		r.Header.Set("X-Zapna-Outlet-ID", testReadinessOutletID)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, r)
		return response
	}

	public := NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentLocal, Listener: api.ListenerPublic,
		UploadReadyForParseRouteSecurityResolver: resolver})
	if response := request(public, "1"); response.Code != http.StatusNotFound {
		t.Fatalf("public readiness status=%d body=%s", response.Code, response.Body)
	}

	internal := NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentLocal, Listener: api.ListenerInternal,
		UploadReadyForParseRouteSecurityResolver: resolver})
	for _, version := range []string{"", "2"} {
		if response := request(internal, version); response.Code != http.StatusUpgradeRequired {
			t.Fatalf("version %q status=%d body=%s", version, response.Code, response.Body)
		}
	}
	if response := request(internal, "1"); response.Code != http.StatusServiceUnavailable {
		t.Fatalf("authorized readiness status=%d body=%s", response.Code, response.Body)
	}

	wrongCapability := NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentLocal, Listener: api.ListenerInternal,
		UploadReadyForParseRouteSecurityResolver: uploadReadinessTestResolver(authz.CapabilityUploadReadyImageRead)})
	if response := request(wrongCapability, "1"); response.Code != http.StatusForbidden {
		t.Fatalf("wrong capability status=%d body=%s", response.Code, response.Body)
	}
}

func TestUploadInternalRouteCapabilitiesCannotCrossDispatch(t *testing.T) {
	parseResolver := uploadReadinessTestResolver(authz.CapabilityUploadReadyForParseRead)
	handler := NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentLocal, Listener: api.ListenerInternal,
		UploadReadyForParseRouteSecurityResolver: parseResolver, UploadReadyImageRouteSecurityResolver: parseResolver})
	perform := func(suffix string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodGet, "/v1/internal/uploads/"+testReadinessUploadID+"/"+suffix, nil)
		request.Header.Set(apiversioning.InternalAPIVersionHeader, "1")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}
	if response := perform("ready-for-parse"); response.Code != http.StatusServiceUnavailable {
		t.Fatalf("parse status=%d body=%s", response.Code, response.Body)
	}
	if response := perform("ready-image"); response.Code != http.StatusForbidden {
		t.Fatalf("image status=%d body=%s", response.Code, response.Body)
	}
}

func TestUploadInternalRoutesAreAbsentFromPublicInventory(t *testing.T) {
	inventory, err := publicRouteInventory(testBuildInfo())
	if err != nil {
		t.Fatalf("publicRouteInventory: %v", err)
	}
	for _, route := range inventory.Routes {
		if route.RoutePattern == "/v1/internal/uploads/{upload_id}/ready-for-parse" || route.RoutePattern == "/v1/internal/uploads/{upload_id}/ready-image" {
			t.Fatalf("public inventory advertised readiness route: %#v", route)
		}
	}
}

func uploadReadinessTestResolver(grantedCapability string) RouteSecurityResolver {
	return func(_ *http.Request, _ api.RouteRecord) (RouteSecurityContext, error) {
		return RouteSecurityContext{
			Actor: authz.Actor{ID: "service:v2-readiness-consumer", Type: "service", TenantID: testReadinessTenantID,
				Capabilities: []string{grantedCapability}, MembershipTenantIDs: []string{testReadinessTenantID}},
			TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: testReadinessTenantID, ObjectTenantID: testReadinessTenantID, WorkerSourceTenantID: testReadinessTenantID},
			Object: authz.Object{ID: testReadinessUploadID, Type: "upload_readiness", TenantID: testReadinessTenantID,
				StoreID: testReadinessStoreID, OutletID: testReadinessOutletID, Exists: true},
		}, nil
	}
}
