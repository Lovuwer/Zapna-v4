package apiversioning

import "testing"

func TestNamespaceValidationAcceptsCanonicalSeedPrefixes(t *testing.T) {
	cases := map[string]map[string][]string{
		"/v1/customer":            nil,
		"/v1/operator":            nil,
		"/v1/owner":               nil,
		"/v1/admin":               nil,
		"/v1/auth":                nil,
		"/v1/catalog":             nil,
		"/v1/mapping":             nil,
		"/v1/catalog-import":      nil,
		"/v1/picker":              nil,
		"/v1/rider":               nil,
		"/v1/internal":            nil,
		"/v1/support":             nil,
		"/v1/uploads":             nil,
		"/v1/imports":             nil,
		"/v1/mobile/customer":     nil,
		"/v1/mobile/picker":       nil,
		"/v1/mobile/rider":        nil,
		"/v1/web/{surface}":       {"surface": {"admin", "operator", "owner", "customer-web", "onboarding"}},
		"/v1/webhooks/{provider}": {"provider": {"razorpay", "msg91", "eas", "storefront-test"}},
		"/v1/_meta":               nil,
		"/v1/openapi.json":        nil,
	}

	for prefix, allowedValues := range cases {
		t.Run(prefix, func(t *testing.T) {
			if err := ValidateNamespacePrefix(prefix, allowedValues); err != nil {
				t.Fatalf("ValidateNamespacePrefix(%q) returned error: %v", prefix, err)
			}
		})
	}
	got := CanonicalNamespacePrefixes()
	if len(got) != len(cases) {
		t.Fatalf("CanonicalNamespacePrefixes() has %d entries, want %d: %#v", len(got), len(cases), got)
	}
	for _, prefix := range got {
		if _, ok := cases[prefix]; !ok {
			t.Fatalf("CanonicalNamespacePrefixes() contains untested prefix %q", prefix)
		}
	}
}

func TestNamespaceValidationRejectsForbiddenAliasesAndUnboundedTemplates(t *testing.T) {
	cases := []struct {
		name          string
		prefix        string
		allowedValues map[string][]string
	}{
		{name: "op alias", prefix: "/v1/op"},
		{name: "op alias child", prefix: "/v1/op/orders"},
		{name: "platform alias", prefix: "/v1/platform"},
		{name: "platform alias child", prefix: "/v1/platform/config"},
		{name: "unversioned operator", prefix: "/operator"},
		{name: "zero major", prefix: "/v0/customer"},
		{name: "too many segments", prefix: "/v1/mobile/customer/bootstrap/extra"},
		{name: "unbounded web template", prefix: "/v1/web/{surface}"},
		{name: "wrong template key", prefix: "/v1/webhooks/{provider}", allowedValues: map[string][]string{"surface": {"admin"}}},
		{name: "invalid template value", prefix: "/v1/web/{surface}", allowedValues: map[string][]string{"surface": {"admin", "Owner Portal"}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateNamespacePrefix(tc.prefix, tc.allowedValues); err == nil {
				t.Fatalf("ValidateNamespacePrefix(%q) succeeded, expected error", tc.prefix)
			}
		})
	}
}

func TestNamespaceSegmentBoundaryPrefixMatch(t *testing.T) {
	if !SegmentBoundaryPrefixMatch("/v1/mobile/customer", "/v1/mobile/customer/bootstrap") {
		t.Fatalf("expected segment-boundary prefix to match child route")
	}
	if !SegmentBoundaryPrefixMatch("/v1/openapi.json", "/v1/openapi.json") {
		t.Fatalf("expected exact openapi namespace to match route")
	}
	if SegmentBoundaryPrefixMatch("/v1/mobile/customer", "/v1/mobile/customerx/bootstrap") {
		t.Fatalf("expected segment-boundary prefix to reject adjacent segment text")
	}
	if SegmentBoundaryPrefixMatch("/v1/mobile/customer", "/v1/mobile") {
		t.Fatalf("expected longer namespace not to match shorter route")
	}
}

func TestNamespaceRoutePatternMajorValidation(t *testing.T) {
	if err := ValidateRouteRegistration("/v1/mobile/customer", "/v1/mobile/customer/bootstrap", 1); err != nil {
		t.Fatalf("ValidateRouteRegistration returned error: %v", err)
	}
	if err := ValidateRouteRegistration("/v1/mobile/customer", "/v1/mobile/customer/bootstrap", 2); err == nil {
		t.Fatalf("expected API major mismatch to fail")
	}
	if err := ValidateRouteRegistration("/v1/mobile/customer", "/v1/mobile/customerx/bootstrap", 1); err == nil {
		t.Fatalf("expected namespace prefix drift to fail")
	}
	if err := ValidateRouteRegistration("/v1/mobile/customer", "/health", 1); err == nil {
		t.Fatalf("expected unversioned route to fail")
	}
}

func TestNamespaceSupportRouteAllowChecks(t *testing.T) {
	if !IsForceUpgradeAllowedRoute("/v1/auth/logout") {
		t.Fatalf("auth logout should be force-upgrade allowed")
	}
	if !IsForceUpgradeAllowedRoute("/v1/_meta/version-policy") {
		t.Fatalf("version policy should be force-upgrade allowed")
	}
	if !IsKillSwitchAllowedRoute("/v1/_meta/support/blocked-client") {
		t.Fatalf("blocked-client support should be kill-switch allowed")
	}
	if IsKillSwitchAllowedRoute("/v1/auth/logout") {
		t.Fatalf("auth logout should not be kill-switch allowed")
	}
	if IsForceUpgradeAllowedRoute("/v1/_meta/routes") {
		t.Fatalf("route inventory should not be force-upgrade allowed")
	}
}
