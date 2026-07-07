package apiversioning

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSupportHandlerReturnsStaticNonPIIBlockedClientMetadata(t *testing.T) {
	response, audit, err := BuildBlockedClientSupportResponse(BlockedClientSupportRequest{
		App:         MobileAppCustomer,
		Platform:    MobilePlatformAndroid,
		Decision:    string(DecisionForceUpgrade),
		SupportCode: "mobile.force_upgrade_required",
		RequestID:   "00000000-0000-4000-8000-000000050998",
	})
	if err != nil {
		t.Fatalf("BuildBlockedClientSupportResponse: %v", err)
	}
	if response.Meta.SchemaVersion != DefaultSchemaVersion || response.Meta.RequestID == "" {
		t.Fatalf("response meta = %#v", response.Meta)
	}
	if response.SupportURL == "" || response.StatusPageURL == "" || len(response.AllowedActions) != 4 {
		t.Fatalf("response missing static support metadata: %#v", response)
	}
	if audit.EventName != "api_version.blocked_client_support_read" || audit.App != MobileAppCustomer || audit.Platform != MobilePlatformAndroid {
		t.Fatalf("audit summary = %#v", audit)
	}
	body, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	for _, forbidden := range []string{"tenant", "account", "install", "phone", "email", "device", "token", "order"} {
		if strings.Contains(strings.ToLower(string(body)), forbidden) {
			t.Fatalf("support response leaked forbidden term %q: %s", forbidden, string(body))
		}
	}
}

func TestSupportHandlerRejectsInvalidBlockedClientQueries(t *testing.T) {
	_, _, err := BuildBlockedClientSupportResponse(BlockedClientSupportRequest{
		App:         "driver",
		Platform:    MobilePlatformAndroid,
		Decision:    string(DecisionForceUpgrade),
		SupportCode: "mobile.force_upgrade_required",
	})
	if err == nil || SupportProblemCode(err) != "api.invalid_blocked_client_support_request" {
		t.Fatalf("invalid app error = %v code=%s", err, SupportProblemCode(err))
	}

	_, _, err = BuildBlockedClientSupportResponse(BlockedClientSupportRequest{
		App:         MobileAppCustomer,
		Platform:    MobilePlatformAndroid,
		Decision:    string(DecisionAllow),
		SupportCode: "compatible",
	})
	if err == nil || SupportProblemCode(err) != "api.invalid_blocked_client_support_request" {
		t.Fatalf("invalid decision error = %v code=%s", err, SupportProblemCode(err))
	}

	_, _, err = BuildBlockedClientSupportResponse(BlockedClientSupportRequest{
		App:         MobileAppCustomer,
		Platform:    MobilePlatformAndroid,
		Decision:    string(DecisionForceUpgrade),
		SupportCode: "mobile.force_upgrade_required.account_123",
	})
	if err == nil || SupportProblemCode(err) != "api.invalid_blocked_client_support_request" {
		t.Fatalf("arbitrary support code error = %v code=%s", err, SupportProblemCode(err))
	}
}

func TestBlockedClientSupportRequestMetricUsesV2050NameAndSafeSupportCode(t *testing.T) {
	_, audit, err := BuildBlockedClientSupportResponse(BlockedClientSupportRequest{
		App:         MobileAppCustomer,
		Platform:    MobilePlatformAndroid,
		Decision:    string(DecisionForceUpgrade),
		SupportCode: "mobile.force_upgrade_required",
		RequestID:   "00000000-0000-4000-8000-000000050999",
	})
	if err != nil {
		t.Fatalf("BuildBlockedClientSupportResponse: %v", err)
	}
	RecordBlockedClientSupportRead(audit)
	text := PrometheusMetricText()
	if !strings.Contains(text, "api_version_blocked_client_support_requests_total") {
		t.Fatalf("Prometheus text missing V2-050 support request metric: %s", text)
	}
	if !strings.Contains(text, `support_code="mobile.force_upgrade_required"`) {
		t.Fatalf("Prometheus text missing safe support_code label: %s", text)
	}
	if strings.Contains(text, "request_id") {
		t.Fatalf("Prometheus support metric must not expose request_id: %s", text)
	}
}

func TestActiveMobileTelemetryMetricExportsAbsentSignalForAlerts(t *testing.T) {
	RecordActiveMobileTelemetry(ActiveMobileTelemetryMetric{
		App:         MobileAppCustomer,
		Platform:    MobilePlatformAndroid,
		Environment: EnvironmentProduction,
		Present:     false,
	})

	text := PrometheusMetricText()
	expected := `api_version_active_mobile_telemetry_present{app="customer",platform="android",environment="production"} 0`
	if !strings.Contains(text, expected) {
		t.Fatalf("Prometheus text missing active mobile telemetry absence metric %q: %s", expected, text)
	}
}
