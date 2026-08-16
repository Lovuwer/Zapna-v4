package serviceability

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestStoreSettingsHTTPReadUsesAuthenticatedScopeAndReturnsPersistedFacts(t *testing.T) {
	service := &recordingStoreSettingsAPI{readResult: configuredStoreSettings()}
	handler := NewStoreSettingsHTTPHandler(
		service,
		func(_ *http.Request, capability string) (Authorization, error) {
			if capability != readStoreSettingsCapability {
				t.Fatalf("capability = %q", capability)
			}
			return storeSettingsAuthorization(capability), nil
		},
		func() time.Time { return time.Date(2026, 8, 13, 12, 0, 0, 0, time.UTC) },
	)
	request := httptest.NewRequest(http.MethodGet, storeSettingsPath, nil)
	request.Header.Set("X-Request-ID", "10000000-0000-4000-8000-000000000003")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK || service.readCalls != 1 {
		t.Fatalf("status = %d, read calls = %d, body = %s", response.Code, service.readCalls, response.Body.String())
	}
	var envelope struct {
		Data StoreSettingsSnapshot `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Data != configuredStoreSettings() {
		t.Fatalf("data = %#v", envelope.Data)
	}
}

func TestStoreSettingsHTTPUpdateAcceptsNoClientScopeAndOwnsIdempotency(t *testing.T) {
	service := &recordingStoreSettingsAPI{updateResult: configuredStoreSettings()}
	handler := NewStoreSettingsHTTPHandler(
		service,
		func(_ *http.Request, capability string) (Authorization, error) {
			if capability != updateStoreSettingsCapability {
				t.Fatalf("capability = %q", capability)
			}
			return storeSettingsAuthorization(capability), nil
		},
		time.Now,
	)
	body := `{
		"expected_version":0,
		"legal_name":"Pilot Supermarket Private Limited",
		"support_phone_e164":"+919876543210",
		"address_line_1":"12 Market Road",
		"city":"Kottayam",
		"state":"Kerala",
		"postal_code":"686001",
		"time_zone":"Asia/Kolkata",
		"opens_at_local":"08:00",
		"closes_at_local":"22:00"
	}`
	request := httptest.NewRequest(http.MethodPut, storeSettingsPath, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "operator-store-settings-0001")
	request.Header.Set("X-Request-ID", "10000000-0000-4000-8000-000000000003")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK || service.updateCalls != 1 {
		t.Fatalf("status = %d, update calls = %d, body = %s", response.Code, service.updateCalls, response.Body.String())
	}
	if service.command.IdempotencyKey != "operator-store-settings-0001" ||
		service.command.RequestID != "10000000-0000-4000-8000-000000000003" {
		t.Fatalf("command = %#v", service.command)
	}
}

type recordingStoreSettingsAPI struct {
	readCalls    int
	updateCalls  int
	command      UpdateStoreSettingsCommand
	readResult   StoreSettingsSnapshot
	updateResult StoreSettingsSnapshot
}

func (service *recordingStoreSettingsAPI) Read(
	context.Context,
	Authorization,
	string,
) (StoreSettingsSnapshot, error) {
	service.readCalls++
	return service.readResult, nil
}

func (service *recordingStoreSettingsAPI) Update(
	_ context.Context,
	_ Authorization,
	command UpdateStoreSettingsCommand,
) (StoreSettingsSnapshot, error) {
	service.updateCalls++
	service.command = command
	return service.updateResult, nil
}

func storeSettingsAuthorization(capability string) Authorization {
	return Authorization{
		TenantID:  "10000000-0000-4000-8000-000000000001",
		ActorID:   "10000000-0000-4000-8000-000000000002",
		ActorType: "tenant_member", Capability: capability,
	}
}

func configuredStoreSettings() StoreSettingsSnapshot {
	return StoreSettingsSnapshot{
		StoreID:    "10000000-0000-4000-8000-000000000004",
		OutletID:   "10000000-0000-4000-8000-000000000005",
		Configured: true, Version: 1,
		LegalName:        "Pilot Supermarket Private Limited",
		SupportPhoneE164: "+919876543210",
		AddressLine1:     "12 Market Road", City: "Kottayam",
		State: "Kerala", PostalCode: "686001",
		TimeZone: "Asia/Kolkata", OpensAtLocal: "08:00", ClosesAtLocal: "22:00",
	}
}
