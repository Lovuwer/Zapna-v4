package httpserver

import (
	"net/http"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
)

func TestDualListenerInventoriesSeparatePublicAndPrivateRoutes(t *testing.T) {
	public := registeredRouteKeys(t, NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentLocal, Listener: api.ListenerPublic}))
	internal := registeredRouteKeys(t, NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentLocal, Listener: api.ListenerInternal}))
	internalPublicAllowlist := map[string]bool{
		http.MethodGet + " /health":     true,
		http.MethodGet + " /v1/version": true,
	}
	for _, record := range api.RuntimeRouteRecords(testBuildInfo()) {
		key := record.Method + " " + record.Path
		if record.Internal && public[key] {
			t.Fatalf("public listener registered private route %s", key)
		}
		if !record.Internal && !internalPublicAllowlist[key] && internal[key] {
			t.Fatalf("private listener registered public route outside allowlist %s", key)
		}
	}
	key := http.MethodGet + " /v1/internal/uploads/variant-origin/{variant_ref}"
	if !internal[key] || public[key] {
		t.Fatalf("variant-origin listener inventory mismatch for %s: public=%v internal=%v", key, public[key], internal[key])
	}
	compatibility := http.MethodGet + " /v1/internal/uploads/variant-authorize/{variant_ref}"
	if !internal[compatibility] || public[compatibility] {
		t.Fatalf("deprecated authorize-only compatibility route inventory mismatch: public=%v internal=%v", public[compatibility], internal[compatibility])
	}
}

func TestFreshProduceCreateDispatchesOnlyOnPublicListener(t *testing.T) {
	public := registeredRouteKeys(t, NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentLocal, Listener: api.ListenerPublic}))
	internal := registeredRouteKeys(t, NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentLocal, Listener: api.ListenerInternal}))
	freshCreate := http.MethodPost + " /v1/uploads/fresh-produce-sheets"
	if !public[freshCreate] || internal[freshCreate] {
		t.Fatalf("fresh create listener mismatch: public=%t internal=%t", public[freshCreate], internal[freshCreate])
	}
	readyForParse := http.MethodGet + " /v1/internal/uploads/{upload_id}/ready-for-parse"
	if public[readyForParse] || !internal[readyForParse] {
		t.Fatalf("ready-for-parse listener mismatch: public=%t internal=%t", public[readyForParse], internal[readyForParse])
	}
	for key := range public {
		if key != freshCreate && strings.Contains(key, "fresh-produce") {
			t.Fatalf("unexpected additional public fresh-produce route %s", key)
		}
	}
	for key := range internal {
		if strings.Contains(key, "fresh-produce") {
			t.Fatalf("unexpected internal fresh-produce route %s", key)
		}
	}
}

func registeredRouteKeys(t *testing.T, handler http.Handler) map[string]bool {
	t.Helper()
	routes, ok := handler.(chi.Routes)
	if !ok {
		t.Fatalf("handler %T does not expose chi route inventory", handler)
	}
	result := map[string]bool{}
	if err := chi.Walk(routes, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		result[method+" "+route] = true
		return nil
	}); err != nil {
		t.Fatalf("walk routes: %v", err)
	}
	return result
}
