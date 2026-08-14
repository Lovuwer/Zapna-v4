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

func TestOpenAPICheckoutPreviewContractIsGeneratedAndServerAuthoritative(t *testing.T) {
	document, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument: %v", err)
	}
	paths := document["paths"].(map[string]any)
	operation := openAPIOperationByMethod(t, paths, "/v1/customer/checkout/preview", "post")
	if operation["operationId"] != "previewCustomerCheckout" ||
		operation["x-zapna-capability"] != "customer.checkout.preview" ||
		operation["x-zapna-idempotency-scope"] != "customer.checkout.preview.v1" {
		t.Fatalf("operation metadata = %#v", operation)
	}
	for _, header := range []string{"Idempotency-Key", "X-Zapna-Store-ID", "X-Zapna-Outlet-ID"} {
		if !openAPIOperationHasRequiredHeader(operation, header) {
			t.Fatalf("checkout preview missing %s: %#v", header, operation["parameters"])
		}
	}
	components := document["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	request := schemas["CustomerCheckoutPreviewRequest"].(map[string]any)
	required := stringSliceExtension(t, request, "required")
	for _, field := range []string{
		"address_id", "address_version", "window_slot_id", "window_slot_version", "payment_method",
	} {
		if !containsString(required, field) {
			t.Fatalf("checkout preview missing required field %s: %#v", field, required)
		}
	}
	response := schemas["CustomerCheckoutPreviewResponse"].(map[string]any)
	properties := response["properties"].(map[string]any)
	for _, field := range []string{
		"quote_id", "cart_id", "cart_version", "address_id", "address_version",
		"window", "subtotal_paise", "delivery_fee_paise", "total_paise",
		"payment_method", "expires_at",
	} {
		if _, ok := properties[field]; !ok {
			t.Fatalf("checkout preview response missing %s: %#v", field, properties)
		}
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

func TestOpenAPICustomerOrderReadCarriesServerPresentationFacts(t *testing.T) {
	document, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument: %v", err)
	}
	paths := document["paths"].(map[string]any)
	read := openAPIOperationByMethod(t, paths, "/v1/customer/orders", "get")
	if read["operationId"] != "listCustomerOrders" {
		t.Fatalf("order read operation = %#v", read["operationId"])
	}
	components := document["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	order := schemas["OrderProjectionResponse"].(map[string]any)
	orderProperties := order["properties"].(map[string]any)
	for _, field := range []string{
		"store_name", "display_subtotal", "display_delivery_fee", "display_total",
		"display_cod_due", "display_cod_collected", "admitted_at",
	} {
		if _, ok := orderProperties[field]; !ok {
			t.Fatalf("order projection missing %s: %#v", field, orderProperties)
		}
	}
	line := schemas["OrderLineProjectionResponse"].(map[string]any)
	lineProperties := line["properties"].(map[string]any)
	for _, field := range []string{"display_unit_price", "display_line_total"} {
		if _, ok := lineProperties[field]; !ok {
			t.Fatalf("order line projection missing %s: %#v", field, lineProperties)
		}
	}
}
