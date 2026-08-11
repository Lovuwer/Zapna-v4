package api

import (
	"testing"

	"github.com/zapna/core/internal/buildinfo"
)

func TestCustomerAddressConfirmationIsGeneratedAndServerScoped(t *testing.T) {
	record := customerAddressConfirmRouteRecord()
	if record.OperationID != "confirmCustomerAddress" ||
		record.Capability != "customer.address.write" ||
		record.IdempotencyScope != "customer.address.confirm.v1" ||
		record.TenantSource != TenantSourceJWTMembership {
		t.Fatalf("route record = %#v", record)
	}
	document := BuildAPI(buildinfo.Info{Version: "test", Owner: "Backend"}).OpenAPI()
	operation := document.Paths["/v1/customer/addresses/confirm"].Post
	if operation == nil || operation.OperationID != "confirmCustomerAddress" {
		t.Fatalf("OpenAPI operation = %#v", operation)
	}
	if operation.RequestBody == nil ||
		operation.RequestBody.Content["application/json"].Schema.Ref == "" {
		t.Fatalf("request body schema = %#v", operation.RequestBody)
	}
	policy := document.Paths["/v1/operator/serviceability/policy"].Put
	if policy == nil || policy.OperationID != "configureOutletServiceability" {
		t.Fatalf("policy operation = %#v", policy)
	}
	for path, operationID := range map[string]string{
		"/v1/customer/locations/autocomplete":    "autocompleteCustomerLocation",
		"/v1/customer/locations/place-details":   "getCustomerLocationPlaceDetails",
		"/v1/customer/locations/reverse-geocode": "reverseGeocodeCustomerLocation",
	} {
		operation := document.Paths[path].Post
		if operation == nil || operation.OperationID != operationID {
			t.Fatalf("%s operation = %#v", path, operation)
		}
		if operation.RequestBody == nil ||
			operation.RequestBody.Content["application/json"].Schema.Ref == "" {
			t.Fatalf("%s request body schema = %#v", path, operation.RequestBody)
		}
	}
}
