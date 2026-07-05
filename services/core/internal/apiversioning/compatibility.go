package apiversioning

import (
	"fmt"
	"net/http"
	"time"
)

const (
	EnvironmentLocal      = "local"
	EnvironmentCI         = "ci"
	EnvironmentStaging    = "staging"
	EnvironmentProduction = "production"

	DecisionAllow                CompatibilityDecisionKind = "allow"
	DecisionSoftUpgrade          CompatibilityDecisionKind = "soft_upgrade"
	DecisionDeadlineUpgrade      CompatibilityDecisionKind = "deadline_upgrade"
	DecisionForceUpgrade         CompatibilityDecisionKind = "force_upgrade"
	DecisionRuntimeBlocked       CompatibilityDecisionKind = "runtime_blocked"
	DecisionUnsupportedAPIClient CompatibilityDecisionKind = "unsupported_api_client"
	DecisionKillSwitchBlocked    CompatibilityDecisionKind = "kill_switch_blocked"
	DecisionRouteSunset          CompatibilityDecisionKind = "route_sunset"

	DecisionModeObserve          = "observe"
	DecisionModeWarn             = "warn"
	DecisionModeEnforce          = "enforce"
	DecisionModeEmergencyEnforce = "emergency_enforce"
)

type CompatibilityDecisionKind string

type CompatibilityPolicy struct {
	PolicyID                     string
	MinSupportedNativeVersion    SemVer
	RecommendedNativeVersion     SemVer
	MinSupportedRuntimeVersion   SemVer
	MinSupportedAPIClientVersion SemVer
	GraceStartedAt               time.Time
	GracePeriodDays              int
	DecisionMode                 string
	StoreURL                     string
	ReleaseNotesURL              string
	NativeBuildRequired          bool
}

type RouteCompatibilityMinimums struct {
	MinSupportedRuntimeVersion   SemVer
	MinSupportedAPIClientVersion SemVer
	NativeBuildRequired          bool
}

type RouteContext struct {
	Pattern              string
	Method               string
	Status               RouteLifecycleStatus
	APIMajor             int
	SchemaVersion        string
	ReplacementRoute     string
	MigrationDocURL      string
	ForceUpgradeAllowed  bool
	KillSwitchAllowed    bool
	MobileImpactRequired bool
	RequireMobileHeaders bool
}

type CompatibilityInput struct {
	Mobile            MobileHeaders
	Policy            *CompatibilityPolicy
	Route             *RouteContext
	RouteMinimums     RouteCompatibilityMinimums
	Environment       string
	Registered        bool
	KillSwitchBlocked bool
	Now               time.Time
}

type CompatibilityDecision struct {
	Decision          CompatibilityDecisionKind
	ReasonCode        string
	HTTPStatus        int
	Policy            *CompatibilityPolicy
	Mobile            MobileHeaders
	GraceDeadlineAt   *time.Time
	DeprecatedRoute   bool
	ReplacementRoute  string
	MigrationDocURL   string
	SupportCode       string
	NativeBuildNeeded bool
}

func EvaluateCompatibility(input CompatibilityInput) (CompatibilityDecision, error) {
	now := input.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	policy := input.Policy

	if input.KillSwitchBlocked {
		return decision(input, DecisionKillSwitchBlocked, "surface_blocked", http.StatusServiceUnavailable, nil), nil
	}
	if !skipRouteSpecificRows(input.Route) && input.Route != nil && input.Route.Status == RouteStatusSunset {
		result := decision(input, DecisionRouteSunset, "route_sunset", http.StatusGone, nil)
		result.ReplacementRoute = input.Route.ReplacementRoute
		result.MigrationDocURL = input.Route.MigrationDocURL
		return result, nil
	}

	runtimeMinimum := effectiveRuntimeMinimum(policy, input.Route, input.RouteMinimums)
	nativeBuildRequired := effectiveNativeBuildRequired(policy, input.Route, input.RouteMinimums)
	if CompareSemVer(input.Mobile.RuntimeVersion, runtimeMinimum) < 0 {
		result := decision(input, DecisionRuntimeBlocked, "runtime_native_build_required", http.StatusUpgradeRequired, nil)
		result.NativeBuildNeeded = true
		return result, nil
	}
	if nativeBuildRequired {
		result := decision(input, DecisionRuntimeBlocked, "runtime_native_build_required", http.StatusUpgradeRequired, nil)
		result.NativeBuildNeeded = true
		return result, nil
	}
	if CompareSemVer(input.Mobile.APIClientVersion, effectiveAPIClientMinimum(policy, input.Route, input.RouteMinimums)) < 0 {
		return decision(input, DecisionUnsupportedAPIClient, "api_client_below_minimum", http.StatusUpgradeRequired, nil), nil
	}
	if policy != nil && CompareSemVer(input.Mobile.NativeVersion, policy.MinSupportedNativeVersion) < 0 {
		if policy.DecisionMode == DecisionModeEmergencyEnforce || ForceUpgradeAllowedAt(policy.GraceStartedAt, policy.GracePeriodDays, now, false) {
			return decision(input, DecisionForceUpgrade, "native_minimum_grace_expired", http.StatusUpgradeRequired, nil), nil
		}
		deadline := policy.GraceStartedAt.AddDate(0, 0, policy.GracePeriodDays)
		result := decision(input, DecisionDeadlineUpgrade, "native_minimum_within_grace", http.StatusOK, &deadline)
		return result, nil
	}
	if policy != nil && CompareSemVer(input.Mobile.NativeVersion, policy.RecommendedNativeVersion) < 0 {
		return decision(input, DecisionSoftUpgrade, "native_below_recommended", http.StatusOK, nil), nil
	}
	if !skipRouteSpecificRows(input.Route) && input.Route != nil && input.Route.Status == RouteStatusDeprecated {
		result := decision(input, DecisionAllow, "deprecated_route", http.StatusOK, nil)
		result.DeprecatedRoute = true
		result.ReplacementRoute = input.Route.ReplacementRoute
		result.MigrationDocURL = input.Route.MigrationDocURL
		return result, nil
	}
	if input.Registered {
		return decision(input, DecisionAllow, "compatible", http.StatusOK, nil), nil
	}
	if input.Environment == EnvironmentLocal {
		return decision(input, DecisionAllow, "local_unregistered_allowed", http.StatusOK, nil), nil
	}
	return decision(input, DecisionKillSwitchBlocked, "unregistered_mobile_surface", http.StatusServiceUnavailable, nil), nil
}

func effectiveRuntimeMinimum(policy *CompatibilityPolicy, route *RouteContext, minimums RouteCompatibilityMinimums) SemVer {
	minimum := SemVer{}
	if policy != nil {
		minimum = policy.MinSupportedRuntimeVersion
	}
	if !skipRouteSpecificRows(route) && CompareSemVer(minimums.MinSupportedRuntimeVersion, minimum) > 0 {
		minimum = minimums.MinSupportedRuntimeVersion
	}
	return minimum
}

func effectiveAPIClientMinimum(policy *CompatibilityPolicy, route *RouteContext, minimums RouteCompatibilityMinimums) SemVer {
	minimum := SemVer{}
	if policy != nil {
		minimum = policy.MinSupportedAPIClientVersion
	}
	if !skipRouteSpecificRows(route) && CompareSemVer(minimums.MinSupportedAPIClientVersion, minimum) > 0 {
		minimum = minimums.MinSupportedAPIClientVersion
	}
	return minimum
}

func effectiveNativeBuildRequired(policy *CompatibilityPolicy, route *RouteContext, minimums RouteCompatibilityMinimums) bool {
	if policy != nil && policy.NativeBuildRequired {
		return true
	}
	return !skipRouteSpecificRows(route) && minimums.NativeBuildRequired
}

func decision(input CompatibilityInput, kind CompatibilityDecisionKind, reason string, status int, deadline *time.Time) CompatibilityDecision {
	return CompatibilityDecision{
		Decision:        kind,
		ReasonCode:      reason,
		HTTPStatus:      status,
		Policy:          input.Policy,
		Mobile:          input.Mobile,
		GraceDeadlineAt: deadline,
		SupportCode:     string(kind),
	}
}

func skipRouteSpecificRows(route *RouteContext) bool {
	return route != nil && route.Method == http.MethodGet && route.Pattern == "/v1/_meta/version-policy"
}

func DefaultCompatibilityPolicy(app, platform string) CompatibilityPolicy {
	return CompatibilityPolicy{
		PolicyID:                     fmt.Sprintf("default-%s-%s", app, platform),
		MinSupportedNativeVersion:    SemVer{},
		RecommendedNativeVersion:     SemVer{},
		MinSupportedRuntimeVersion:   SemVer{},
		MinSupportedAPIClientVersion: SemVer{Major: 1},
		GracePeriodDays:              30,
		DecisionMode:                 DecisionModeEnforce,
		StoreURL:                     defaultStoreURL(app, platform),
		ReleaseNotesURL:              fmt.Sprintf("https://docs.zapna.invalid/apps/%s/releases", app),
	}
}

func DefaultMobileSurfaceRegistered(mobile MobileHeaders, environment string) bool {
	switch environment {
	case EnvironmentLocal:
		return true
	case EnvironmentStaging:
		return mobile.UpdateChannel == MobileChannelStaging
	case EnvironmentProduction:
		return mobile.UpdateChannel == MobileChannelProduction
	case EnvironmentCI:
		return mobile.UpdateChannel == MobileChannelDevelopment ||
			mobile.UpdateChannel == MobileChannelPreview ||
			mobile.UpdateChannel == MobileChannelStaging
	default:
		return false
	}
}

func defaultStoreURL(app, platform string) string {
	switch platform {
	case MobilePlatformIOS:
		return fmt.Sprintf("https://apps.apple.com/app/zapna-%s", app)
	default:
		return fmt.Sprintf("https://play.google.com/store/apps/details?id=in.zapna.%s", app)
	}
}
