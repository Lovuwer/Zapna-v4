package api

import "testing"

func TestOpenAPIOrderAdmissionContractIsGeneratedAndCODOnly(t *testing.T) {
	document, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument: %v", err)
	}
	paths := document["paths"].(map[string]any)
	operation := openAPIOperationByMethod(t, paths, "/v1/customer/orders", "post")
	if operation["operationId"] != "admitCustomerOrder" ||
		operation["x-zapna-capability"] != "customer.order.admit" ||
		operation["x-zapna-idempotency-scope"] != "customer.order.admit.v1" {
		t.Fatalf("operation metadata = %#v", operation)
	}
	if !openAPIOperationHasRequiredHeader(operation, "Idempotency-Key") {
		t.Fatalf("admission operation missing Idempotency-Key: %#v", operation["parameters"])
	}
	components := document["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	request := schemas["CustomerOrderAdmissionRequest"].(map[string]any)
	required := stringSliceExtension(t, request, "required")
	if !containsString(required, "quote_id") {
		t.Fatalf("request required = %#v", required)
	}
	response := schemas["CustomerOrderAdmissionResponse"].(map[string]any)
	properties := response["properties"].(map[string]any)
	if _, ok := properties["cod_due_paise"]; !ok {
		t.Fatalf("response schema = %#v", response)
	}
}

func TestOpenAPICustomerCartUsesGeneratedReadAndReplaceOperations(t *testing.T) {
	document, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument: %v", err)
	}
	paths := document["paths"].(map[string]any)
	read := openAPIOperationByMethod(t, paths, "/v1/customer/cart", "get")
	replace := openAPIOperationByMethod(t, paths, "/v1/customer/cart", "put")
	if read["operationId"] != "getCustomerCart" || replace["operationId"] != "replaceCustomerCart" {
		t.Fatalf("cart operations = %#v / %#v", read["operationId"], replace["operationId"])
	}
	for _, operation := range []map[string]any{read, replace} {
		if !openAPIOperationHasRequiredHeader(operation, "X-Zapna-Store-ID") ||
			!openAPIOperationHasRequiredHeader(operation, "X-Zapna-Outlet-ID") {
			t.Fatalf("cart operation missing scope headers: %#v", operation["parameters"])
		}
	}
	if !openAPIOperationHasRequiredHeader(replace, "Idempotency-Key") {
		t.Fatalf("cart replace missing idempotency header: %#v", replace["parameters"])
	}
}
