package httpserver

import "testing"

func TestCatalogReadRoutesBuildPublicRouteInventory(t *testing.T) {
	inventory, err := publicRouteInventory(testBuildInfo())
	if err != nil {
		t.Fatalf("publicRouteInventory returned error: %v", err)
	}

	required := map[string]bool{
		"GET /v1/catalog/categories":            false,
		"GET /v1/catalog/listings":              false,
		"GET /v1/catalog/listings/{listing_id}": false,
	}
	for _, route := range inventory.Routes {
		key := route.Method + " " + route.RoutePattern
		if _, ok := required[key]; ok {
			required[key] = true
		}
	}
	for key, found := range required {
		if !found {
			t.Fatalf("public route inventory missing catalog read route %s", key)
		}
	}
}
