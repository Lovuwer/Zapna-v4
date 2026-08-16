package serviceability

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestConfirmAddressHTTPUsesAuthenticatedScopeAndReturnsServerScope(t *testing.T) {
	service := &confirmHTTPStub{result: AddressDecision{
		AddressID:             "20000000-0000-4000-8000-000000000001",
		AddressVersion:        1,
		DecisionID:            "20000000-0000-4000-8000-000000000002",
		ServiceabilityVersion: 3,
		StoreID:               "20000000-0000-4000-8000-000000000003",
		OutletID:              "20000000-0000-4000-8000-000000000004",
		Serviceable:           true, Reason: "within_radius", DistanceMeters: 240,
	}}
	handler := NewHTTPHandler(service, func(*http.Request, string) (Authorization, error) {
		return Authorization{
			TenantID:  "20000000-0000-4000-8000-000000000005",
			ActorID:   "20000000-0000-4000-8000-000000000006",
			ActorType: "customer",
		}, nil
	}, nil)
	request := httptest.NewRequest(http.MethodPost, confirmAddressPath, strings.NewReader(
		`{"label":"Home","address_line_1":"12 Market Road","city":"Kottayam","state":"Kerala","postal_code":"686001","latitude_e7":95940000,"longitude_e7":765238000}`,
	))
	request.Header.Set("Idempotency-Key", "customer-address-confirm-0001")
	request.Header.Set("X-Request-ID", "20000000-0000-4000-8000-000000000007")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK || service.calls != 1 {
		t.Fatalf("status/body/calls = %d %s %d", recorder.Code, recorder.Body.String(), service.calls)
	}
	if service.authorization.Capability != confirmAddressCapability ||
		service.command.PostalCode != "686001" {
		t.Fatalf("service input = %#v %#v", service.authorization, service.command)
	}
	var body struct {
		Data AddressDecision `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Data.StoreID != service.result.StoreID || body.Data.AddressID != service.result.AddressID {
		t.Fatalf("response = %#v", body.Data)
	}
}

func TestConfirmAddressHTTPReturnsOnlyAllowlistedDependencyStage(t *testing.T) {
	service := &confirmHTTPStub{err: dependencyUnavailable("audit_write_unavailable")}
	handler := NewHTTPHandler(service, func(*http.Request, string) (Authorization, error) {
		return Authorization{
			TenantID:  "20000000-0000-4000-8000-000000000005",
			ActorID:   "20000000-0000-4000-8000-000000000006",
			ActorType: "customer",
		}, nil
	}, nil)
	request := httptest.NewRequest(http.MethodPost, confirmAddressPath, strings.NewReader(
		`{"label":"Home","address_line_1":"12 Market Road","city":"Kottayam","state":"Kerala","postal_code":"686001","latitude_e7":95940000,"longitude_e7":765238000}`,
	))
	request.Header.Set("Idempotency-Key", "customer-address-confirm-0001")
	request.Header.Set("X-Request-ID", "20000000-0000-4000-8000-000000000007")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status/body = %d %s", recorder.Code, recorder.Body.String())
	}
	var problem struct {
		Code string `json:"code"`
		Meta struct {
			Field      string `json:"field"`
			ReasonCode string `json:"reason_code"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &problem); err != nil {
		t.Fatal(err)
	}
	if problem.Code != "system.dependency_unready" ||
		problem.Meta.Field != "serviceability" ||
		problem.Meta.ReasonCode != "audit_write_unavailable" {
		t.Fatalf("problem = %#v", problem)
	}
	if strings.Contains(recorder.Body.String(), "12 Market Road") {
		t.Fatal("dependency diagnostic exposed request content")
	}
}

func TestReadSelectedAddressHTTPUsesAuthenticatedActorAndReturnsServerReadback(t *testing.T) {
	service := &confirmHTTPStub{selected: SelectedAddressSnapshot{
		AddressID: "20000000-0000-4000-8000-000000000001", AddressVersion: 1,
		Label: "Home", AddressLine1: "12 Market Road", City: "Kottayam",
		State: "Kerala", PostalCode: "686001",
		LatitudeE7: 95940000, LongitudeE7: 765238000,
		DecisionID: "20000000-0000-4000-8000-000000000002", ServiceabilityVersion: 3,
		StoreID:     "20000000-0000-4000-8000-000000000003",
		OutletID:    "20000000-0000-4000-8000-000000000004",
		Serviceable: true, Reason: "within_radius", DistanceMeters: 240,
	}}
	handler := NewHTTPHandler(service, func(*http.Request, string) (Authorization, error) {
		return Authorization{
			TenantID:  "20000000-0000-4000-8000-000000000005",
			ActorID:   "20000000-0000-4000-8000-000000000006",
			ActorType: "customer",
		}, nil
	}, nil)
	request := httptest.NewRequest(http.MethodGet, readSelectedAddressPath, nil)
	request.Header.Set("X-Request-ID", "20000000-0000-4000-8000-000000000007")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK || service.readCalls != 1 {
		t.Fatalf("status/body/read calls = %d %s %d", recorder.Code, recorder.Body.String(), service.readCalls)
	}
	if service.authorization.Capability != confirmAddressCapability ||
		service.requestID != "20000000-0000-4000-8000-000000000007" {
		t.Fatalf("service input = %#v %q", service.authorization, service.requestID)
	}
	var body struct {
		Data SelectedAddressSnapshot `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Data != service.selected {
		t.Fatalf("response = %#v", body.Data)
	}
}

func TestConfigurePolicyHTTPDerivesScopeAndReturnsServerOutlet(t *testing.T) {
	service := &policyHTTPStub{result: PolicySnapshot{
		StoreID:  "20000000-0000-4000-8000-000000000003",
		OutletID: "20000000-0000-4000-8000-000000000004",
		Version:  1, CenterLatitudeE7: 95940000,
		CenterLongitudeE7: 765238000, DeliveryRadiusMeters: 5000,
	}}
	handler := NewPolicyHTTPHandler(service, func(*http.Request, string) (Authorization, error) {
		return Authorization{
			TenantID:  "20000000-0000-4000-8000-000000000005",
			ActorID:   "20000000-0000-4000-8000-000000000006",
			ActorType: "tenant_member",
		}, nil
	}, nil)
	request := httptest.NewRequest(http.MethodPut, configurePolicyPath, strings.NewReader(
		`{"expected_version":0,"center_latitude_e7":95940000,"center_longitude_e7":765238000,"delivery_radius_meters":5000}`,
	))
	request.Header.Set("Idempotency-Key", "serviceability-policy-configure-0001")
	request.Header.Set("X-Request-ID", "20000000-0000-4000-8000-000000000007")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK || service.calls != 1 {
		t.Fatalf("status/body/calls = %d %s %d", recorder.Code, recorder.Body.String(), service.calls)
	}
	if service.authorization.Capability != configurePolicyCapability ||
		service.command.ExpectedVersion != 0 {
		t.Fatalf("service input = %#v %#v", service.authorization, service.command)
	}
}

func TestReadPolicyHTTPDerivesScopeAndReturnsPersistedPolicy(t *testing.T) {
	service := &policyHTTPStub{result: PolicySnapshot{
		StoreID:  "20000000-0000-4000-8000-000000000003",
		OutletID: "20000000-0000-4000-8000-000000000004",
		Version:  3, CenterLatitudeE7: 95940000,
		CenterLongitudeE7: 765238000, DeliveryRadiusMeters: 7500,
	}}
	handler := NewPolicyHTTPHandler(service, func(*http.Request, string) (Authorization, error) {
		return Authorization{
			TenantID:  "20000000-0000-4000-8000-000000000005",
			ActorID:   "20000000-0000-4000-8000-000000000006",
			ActorType: "tenant_member",
		}, nil
	}, nil)
	request := httptest.NewRequest(http.MethodGet, configurePolicyPath, nil)
	request.Header.Set("X-Request-ID", "20000000-0000-4000-8000-000000000007")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK || service.readCalls != 1 {
		t.Fatalf("status/body/read calls = %d %s %d", recorder.Code, recorder.Body.String(), service.readCalls)
	}
	if service.authorization.Capability != readPolicyCapability ||
		service.requestID != "20000000-0000-4000-8000-000000000007" {
		t.Fatalf("service input = %#v %q", service.authorization, service.requestID)
	}
	var body struct {
		Data PolicySnapshot `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Data != service.result {
		t.Fatalf("response = %#v", body.Data)
	}
}

type confirmHTTPStub struct {
	calls         int
	readCalls     int
	authorization Authorization
	command       ConfirmAddressCommand
	requestID     string
	result        AddressDecision
	selected      SelectedAddressSnapshot
	err           error
}

func (stub *confirmHTTPStub) ReadSelectedAddress(
	_ context.Context,
	authorization Authorization,
	requestID string,
) (SelectedAddressSnapshot, error) {
	stub.readCalls++
	stub.authorization = authorization
	stub.requestID = requestID
	return stub.selected, nil
}

func (stub *confirmHTTPStub) ConfirmAddress(
	_ context.Context,
	authorization Authorization,
	command ConfirmAddressCommand,
) (AddressDecision, error) {
	stub.calls++
	stub.authorization = authorization
	stub.command = command
	return stub.result, stub.err
}

type policyHTTPStub struct {
	calls         int
	readCalls     int
	authorization Authorization
	command       ConfigurePolicyCommand
	requestID     string
	result        PolicySnapshot
}

func (stub *policyHTTPStub) ReadPolicy(
	_ context.Context,
	authorization Authorization,
	requestID string,
) (PolicySnapshot, error) {
	stub.readCalls++
	stub.authorization = authorization
	stub.requestID = requestID
	return stub.result, nil
}

func (stub *policyHTTPStub) ConfigurePolicy(
	_ context.Context,
	authorization Authorization,
	command ConfigurePolicyCommand,
) (PolicySnapshot, error) {
	stub.calls++
	stub.authorization = authorization
	stub.command = command
	return stub.result, nil
}
