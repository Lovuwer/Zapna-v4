package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/tenantscope"
)

func TestVariantOriginRuntimeConfigUsesDedicatedIdentityAndDualListenerSecrets(t *testing.T) {
	env := testEnv{
		"ZAPNA_CORE_PUBLIC_LISTEN_ADDR":                         "127.0.0.1:18080",
		"ZAPNA_CORE_INTERNAL_LISTEN_ADDR":                       "127.0.0.1:18443",
		"ZAPNA_CORE_INTERNAL_TLS_CERT_FILE":                     "internal-server.pem",
		"ZAPNA_CORE_INTERNAL_TLS_KEY_FILE":                      "internal-server-key.pem",
		"ZAPNA_CORE_INTERNAL_TLS_CLIENT_CA_FILE":                "internal-client-ca.pem",
		"ZAPNA_CORE_INTERNAL_TLS_REQUIRED_SERVER_DNS_NAME":      "zapna-variant-origin.internal",
		"ZAPNA_CORE_INTERNAL_TLS_REQUIRED_CLIENT_SAN":           "nginx-origin.internal",
		"ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_SERVICE_TOKEN_SHA256": sha256Hex("origin-token"),
		"ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_ACTOR_ID":             "service:v2-029-upload-variant-origin",
		"ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_TENANT_ID":            uploadRuntimeTenantID,
		"ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_STORE_ID":             uploadRuntimeStoreID,
		"ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_OUTLET_ID":            uploadRuntimeOutletID,
	}
	config, err := loadRuntimeConfig(nil, env.lookup)
	if err != nil {
		t.Fatalf("loadRuntimeConfig: %v", err)
	}
	value := reflect.ValueOf(config)
	for field, want := range map[string]string{
		"PublicAddr":                   env["ZAPNA_CORE_PUBLIC_LISTEN_ADDR"],
		"InternalAddr":                 env["ZAPNA_CORE_INTERNAL_LISTEN_ADDR"],
		"InternalTLSCertFile":          env["ZAPNA_CORE_INTERNAL_TLS_CERT_FILE"],
		"InternalTLSKeyFile":           env["ZAPNA_CORE_INTERNAL_TLS_KEY_FILE"],
		"InternalTLSClientCAFile":      env["ZAPNA_CORE_INTERNAL_TLS_CLIENT_CA_FILE"],
		"InternalTLSRequiredServerDNS": env["ZAPNA_CORE_INTERNAL_TLS_REQUIRED_SERVER_DNS_NAME"],
		"InternalTLSRequiredClientSAN": env["ZAPNA_CORE_INTERNAL_TLS_REQUIRED_CLIENT_SAN"],
		"UploadVariantOriginTokenHash": env["ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_SERVICE_TOKEN_SHA256"],
		"UploadVariantOriginActorID":   env["ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_ACTOR_ID"],
		"UploadVariantOriginTenantID":  env["ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_TENANT_ID"],
		"UploadVariantOriginStoreID":   env["ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_STORE_ID"],
		"UploadVariantOriginOutletID":  env["ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_OUTLET_ID"],
	} {
		actual := value.FieldByName(field)
		if !actual.IsValid() || actual.Kind() != reflect.String || actual.String() != want {
			t.Fatalf("runtime config field %s is absent or wrong, want %q", field, want)
		}
	}
}

func TestVariantOriginScopedResolverRejectsTokensAndClientSelectedScope(t *testing.T) {
	scope := tenantscope.Scope{TenantID: uploadRuntimeTenantID, StoreID: uploadRuntimeStoreID, OutletID: uploadRuntimeOutletID}
	resolver := scopedServiceTokenRouteSecurityResolver(scopedServiceTokenRouteConfig{
		TokenSHA256: sha256Hex("rotated-origin-token"), ActorID: "service:v2-029-upload-variant-origin",
		Scope: scope, Capability: authz.CapabilityUploadVariantOriginRead,
		ObjectType: "product_image_variant", ObjectIDPathParameter: "variant_ref", ExposeScopeOnObject: true,
	})
	if resolver == nil {
		t.Fatal("configured variant-origin resolver is nil")
	}
	request := func(token string) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/v1/internal/uploads/variant-origin/"+uploadVariantRefForRuntimeTest, nil)
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		routeContext := chi.NewRouteContext()
		routeContext.URLParams.Add("variant_ref", uploadVariantRefForRuntimeTest)
		return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, routeContext))
	}
	record := api.RouteRecord{Capability: authz.CapabilityUploadVariantOriginRead}
	if _, err := resolver(request("rotated-origin-token"), record); err != nil {
		t.Fatalf("valid fixed-scope origin identity denied: %v", err)
	}
	for _, test := range []struct {
		name   string
		token  string
		header string
	}{
		{name: "missing"},
		{name: "wrong", token: "wrong-token"},
		{name: "old after rotation", token: "origin-token"},
		{name: "ordinary JWT", token: "eyJhbGciOiJFZERTQSJ9.eyJzdWIiOiJ1c2VyIn0.signature"},
		{name: "tenant spoof", token: "rotated-origin-token", header: "X-Zapna-Tenant-ID"},
		{name: "store spoof", token: "rotated-origin-token", header: "X-Zapna-Store-ID"},
		{name: "outlet spoof", token: "rotated-origin-token", header: "X-Zapna-Outlet-ID"},
		{name: "support spoof", token: "rotated-origin-token", header: "X-Zapna-Support-Case-ID"},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := request(test.token)
			if test.header != "" {
				r.Header.Set(test.header, "99999999-9999-4999-8999-999999999999")
			}
			if _, err := resolver(r, record); err == nil {
				t.Fatal("variant-origin resolver accepted denied identity or client-selected scope")
			}
		})
	}
}

const uploadVariantRefForRuntimeTest = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
