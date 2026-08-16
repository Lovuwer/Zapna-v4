package api

import (
	"testing"

	"github.com/zapna/core/internal/buildinfo"
)

func TestCustomerAddressConfirmationIsGeneratedAndServerScoped(t *testing.T) {
	readRecord := customerSelectedAddressReadRouteRecord()
	if readRecord.OperationID != "readSelectedCustomerAddress" ||
		readRecord.Capability != "customer.address.write" ||
		readRecord.TenantSource != TenantSourceJWTMembership ||
		readRecord.IdempotencyScope != "" {
		t.Fatalf("selected address route record = %#v", readRecord)
	}
	record := customerAddressConfirmRouteRecord()
	if record.OperationID != "confirmCustomerAddress" ||
		record.Capability != "customer.address.write" ||
		record.IdempotencyScope != "customer.address.confirm.v1" ||
		record.TenantSource != TenantSourceJWTMembership {
		t.Fatalf("route record = %#v", record)
	}
	document := BuildAPI(buildinfo.Info{Version: "test", Owner: "Backend"}).OpenAPI()
	readOperation := document.Paths["/v1/customer/addresses/selected"].Get
	if readOperation == nil || readOperation.OperationID != "readSelectedCustomerAddress" {
		t.Fatalf("selected address OpenAPI operation = %#v", readOperation)
	}
	operation := document.Paths["/v1/customer/addresses/confirm"].Post
	if operation == nil || operation.OperationID != "confirmCustomerAddress" {
		t.Fatalf("OpenAPI operation = %#v", operation)
	}
	if operation.RequestBody == nil ||
		operation.RequestBody.Content["application/json"].Schema.Ref == "" {
		t.Fatalf("request body schema = %#v", operation.RequestBody)
	}
	policyPath := document.Paths["/v1/operator/serviceability/policy"]
	if policyPath == nil ||
		policyPath.Get == nil || policyPath.Get.OperationID != "readOutletServiceability" ||
		policyPath.Put == nil || policyPath.Put.OperationID != "configureOutletServiceability" {
		t.Fatalf("policy path = %#v", policyPath)
	}
	readPolicyRecord := operatorServiceabilityPolicyReadRouteRecord()
	if readPolicyRecord.Capability != "commercial.configuration.read" ||
		readPolicyRecord.TenantSource != TenantSourceJWTMembership ||
		readPolicyRecord.ObjectPredicate != PredicateOperatorTenantMembershipRoute {
		t.Fatalf("read policy route record = %#v", readPolicyRecord)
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

func TestOperatorStoreSettingsReadAndUpdateAreGeneratedWithoutClientScope(t *testing.T) {
	readRecord := operatorStoreSettingsReadRouteRecord()
	updateRecord := operatorStoreSettingsUpdateRouteRecord()
	if readRecord.Capability != "commercial.configuration.read" ||
		readRecord.TenantSource != TenantSourceJWTMembership ||
		updateRecord.Capability != "operator.owner" ||
		updateRecord.IdempotencyScope != "operator.store_settings.update.v1" ||
		updateRecord.TenantSource != TenantSourceJWTMembership {
		t.Fatalf("route records = %#v %#v", readRecord, updateRecord)
	}

	document := BuildAPI(buildinfo.Info{Version: "test", Owner: "Backend"}).OpenAPI()
	path := document.Paths["/v1/operator/store-settings"]
	if path == nil || path.Get == nil || path.Get.OperationID != "readOperatorStoreSettings" ||
		path.Put == nil || path.Put.OperationID != "updateOperatorStoreSettings" {
		t.Fatalf("store settings path = %#v", path)
	}
	request := document.Components.Schemas.Map()["OperatorStoreSettingsUpdateRequest"]
	if request == nil {
		t.Fatal("store settings update request schema missing")
	}
	for _, forbidden := range []string{"tenant_id", "store_id", "outlet_id"} {
		if _, ok := request.Properties[forbidden]; ok {
			t.Fatalf("request exposes client scope field %q", forbidden)
		}
	}
}
