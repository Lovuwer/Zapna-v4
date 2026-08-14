package api

import (
	"net/http"
	"testing"

	"github.com/zapna/core/internal/buildinfo"
)

func TestOrderAdmissionRouteRecordIsProtectedAndProductTransactional(t *testing.T) {
	records := RuntimeRouteRecords(buildinfo.Info{})
	var found *RouteRecord
	for index := range records {
		if records[index].OperationID == "admitCustomerOrder" {
			found = &records[index]
			break
		}
	}
	if found == nil {
		t.Fatal("admitCustomerOrder route record missing")
	}
	if found.Method != http.MethodPost ||
		found.Path != "/v1/customer/orders" ||
		found.Capability != "customer.order.admit" ||
		found.AuthClass != AuthClassBearer ||
		found.AuthAudience != "customer" ||
		found.TenantSource != TenantSourceJWTMembership ||
		found.IdempotencyScope != "customer.order.admit.v1" ||
		found.IdempotencyStrategy != IdempotencyStrategyStoredResponse ||
		found.AuditEvent != "customer.order.admitted" {
		t.Fatalf("route record = %#v", *found)
	}
}

func TestCheckoutPreviewRouteRecordIsProtectedAndProductTransactional(t *testing.T) {
	records := RuntimeRouteRecords(buildinfo.Info{})
	var found *RouteRecord
	for index := range records {
		if records[index].OperationID == "previewCustomerCheckout" {
			found = &records[index]
			break
		}
	}
	if found == nil {
		t.Fatal("previewCustomerCheckout route record missing")
	}
	if found.Method != http.MethodPost ||
		found.Path != "/v1/customer/checkout/preview" ||
		found.Capability != "customer.checkout.preview" ||
		found.AuthClass != AuthClassBearer ||
		found.AuthAudience != "customer" ||
		found.TenantSource != TenantSourceJWTMembership ||
		found.IdempotencyScope != "customer.checkout.preview.v1" ||
		found.IdempotencyStrategy != IdempotencyStrategyStoredResponse ||
		found.AuditEvent != "customer.checkout.previewed" {
		t.Fatalf("route record = %#v", *found)
	}
}

func TestCustomerCartRoutesUseReadAndReplaceSemantics(t *testing.T) {
	records := RuntimeRouteRecords(buildinfo.Info{})
	byOperation := map[string]RouteRecord{}
	for _, record := range records {
		byOperation[record.OperationID] = record
	}
	read := byOperation["getCustomerCart"]
	replace := byOperation["replaceCustomerCart"]
	if read.Method != http.MethodGet || read.Capability != "customer.cart.read" ||
		read.IdempotencyScope != "" {
		t.Fatalf("read route = %#v", read)
	}
	if replace.Method != http.MethodPut || replace.Capability != "customer.cart.replace" ||
		replace.IdempotencyScope != "customer.cart.replace.v1" ||
		replace.IdempotencyStrategy != IdempotencyStrategyStoredResponse {
		t.Fatalf("replace route = %#v", replace)
	}
}

func TestCustomerFulfilmentWindowsRouteUsesCheckoutPreviewAuthority(t *testing.T) {
	records := RuntimeRouteRecords(buildinfo.Info{})
	var found *RouteRecord
	for index := range records {
		if records[index].OperationID == "listCustomerFulfilmentWindows" {
			found = &records[index]
			break
		}
	}
	if found == nil {
		t.Fatal("listCustomerFulfilmentWindows route record missing")
	}
	if found.Method != http.MethodGet ||
		found.Path != "/v1/customer/fulfilment-windows" ||
		found.Capability != "customer.checkout.preview" ||
		found.AuthClass != AuthClassBearer ||
		found.AuthAudience != "customer" ||
		found.TenantSource != TenantSourceJWTMembership ||
		found.IdempotencyScope != "" ||
		found.AuditEvent != "customer.fulfilment_windows.read" {
		t.Fatalf("route record = %#v", *found)
	}
}
