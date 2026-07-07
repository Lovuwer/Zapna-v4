package apiversioning

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestVersionPolicyQueryValidation(t *testing.T) {
	query := url.Values{
		"app":                {"customer"},
		"platform":           {"android"},
		"native_version":     {"2.7.1"},
		"build_number":       {"207010"},
		"runtime_version":    {"2.7.0"},
		"update_channel":     {"production"},
		"api_client_version": {"1.14.2"},
	}

	request, err := ParseVersionPolicyQuery(query)
	if err != nil {
		t.Fatalf("ParseVersionPolicyQuery returned error: %v", err)
	}
	if request.App != MobileAppCustomer || request.Platform != MobilePlatformAndroid {
		t.Fatalf("parsed request = %#v", request)
	}

	if _, err := ParseVersionPolicyQuery(url.Values{}); err == nil {
		t.Fatalf("ParseVersionPolicyQuery accepted an empty query")
	}

	for _, tc := range []struct {
		name  string
		key   string
		value string
	}{
		{name: "malformed semver", key: "native_version", value: "2.7"},
		{name: "unknown app", key: "app", value: "driver"},
		{name: "unknown platform", key: "platform", value: "windows"},
		{name: "unknown channel", key: "update_channel", value: "nightly"},
		{name: "missing api client version", key: "api_client_version", value: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			copy := url.Values{}
			for key, values := range query {
				copy[key] = append([]string(nil), values...)
			}
			copy.Set(tc.key, tc.value)
			if _, err := ParseVersionPolicyQuery(copy); err == nil {
				t.Fatalf("ParseVersionPolicyQuery accepted %s=%q", tc.key, tc.value)
			}
		})
	}
}

func TestVersionPolicyResponseIsTenantSafeAndSpecShaped(t *testing.T) {
	request, err := ParseVersionPolicyQuery(url.Values{
		"app":                {"picker"},
		"platform":           {"ios"},
		"native_version":     {"2.5.0"},
		"build_number":       {"205000"},
		"runtime_version":    {"2.5.0"},
		"update_channel":     {"production"},
		"api_client_version": {"1.14.2"},
	})
	if err != nil {
		t.Fatalf("ParseVersionPolicyQuery returned error: %v", err)
	}
	deadline := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	response := VersionPolicyResponseFromDecision(request, CompatibilityDecision{
		Decision:        DecisionDeadlineUpgrade,
		ReasonCode:      "native_minimum_within_grace",
		Policy:          testCompatibilityPolicy(time.Now().UTC()),
		GraceDeadlineAt: &deadline,
	})

	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	body := string(data)
	for _, forbidden := range []string{"tenant", "account", "order", "install_id", "user_id", "phone", "email"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("version-policy response leaked %q: %s", forbidden, body)
		}
	}
	if response.Meta.SchemaVersion != DefaultSchemaVersion || response.App != MobileAppPicker || response.Decision != DecisionDeadlineUpgrade {
		t.Fatalf("response = %#v", response)
	}
	if response.UpdateCheck.Channel != MobileChannelProduction || response.GraceDeadlineAt == nil {
		t.Fatalf("response missing update check or grace deadline: %#v", response)
	}
}
