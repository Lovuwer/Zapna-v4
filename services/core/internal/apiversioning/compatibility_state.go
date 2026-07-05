package apiversioning

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

var ErrCompatibilityStateUnavailable = errors.New("compatibility state unavailable")

type CompatibilityState struct {
	Policy        *CompatibilityPolicy
	Registered    bool
	RouteMinimums RouteCompatibilityMinimums
}

type CompatibilityStateResolver interface {
	ResolveCompatibilityState(context.Context, MobileHeaders, RouteContext, string) (CompatibilityState, error)
}

func (store *RegistryStore) ResolveCompatibilityState(ctx context.Context, mobile MobileHeaders, route RouteContext, environment string) (CompatibilityState, error) {
	if store == nil || store.db == nil {
		return CompatibilityState{}, ErrCompatibilityStateUnavailable
	}
	policy, err := store.activeCompatibilityPolicy(ctx, mobile.App, mobile.Platform, environment)
	if err != nil {
		return CompatibilityState{}, err
	}
	routeMinimums, err := store.routeCompatibilityMinimums(ctx, route, mobile)
	if err != nil {
		return CompatibilityState{}, err
	}
	if policy == nil {
		return CompatibilityState{Registered: false, RouteMinimums: routeMinimums}, nil
	}
	registered, err := store.mobileReleaseRegistered(ctx, mobile, environment)
	if err != nil {
		return CompatibilityState{}, err
	}
	return CompatibilityState{
		Policy:        policy,
		Registered:    registered,
		RouteMinimums: routeMinimums,
	}, nil
}

func (store *RegistryStore) activeCompatibilityPolicy(ctx context.Context, app, platform, environment string) (*CompatibilityPolicy, error) {
	var row struct {
		PolicyID                     string
		MinSupportedNativeVersion    string
		RecommendedNativeVersion     string
		MinSupportedRuntimeVersion   string
		MinSupportedAPIClientVersion string
		GracePeriodDays              int
		GraceStartedAt               sql.NullTime
		StoreURL                     string
		ReleaseNotesURL              string
		DecisionMode                 string
	}
	err := store.db.QueryRow(ctx, `
		SELECT policy_id::text, min_supported_native_version, recommended_native_version,
		       min_supported_runtime_version, min_supported_api_client_version,
		       grace_period_days, grace_started_at, store_url, release_notes_url, decision_mode
		FROM mobile_compatibility_policy
		WHERE app = $1
		  AND platform = $2
		  AND environment = $3
		  AND status = 'active'
		ORDER BY updated_at DESC
		LIMIT 1
	`, app, platform, environment).Scan(
		&row.PolicyID,
		&row.MinSupportedNativeVersion,
		&row.RecommendedNativeVersion,
		&row.MinSupportedRuntimeVersion,
		&row.MinSupportedAPIClientVersion,
		&row.GracePeriodDays,
		&row.GraceStartedAt,
		&row.StoreURL,
		&row.ReleaseNotesURL,
		&row.DecisionMode,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%w: lookup active mobile compatibility policy: %v", ErrCompatibilityStateUnavailable, err)
	}
	policy, err := compatibilityPolicyFromStateRow(row.PolicyID, row.MinSupportedNativeVersion, row.RecommendedNativeVersion, row.MinSupportedRuntimeVersion, row.MinSupportedAPIClientVersion, row.GracePeriodDays, row.GraceStartedAt, row.StoreURL, row.ReleaseNotesURL, row.DecisionMode)
	if err != nil {
		return nil, fmt.Errorf("%w: parse active mobile compatibility policy: %v", ErrCompatibilityStateUnavailable, err)
	}
	return policy, nil
}

func compatibilityPolicyFromStateRow(policyID, minNative, recommendedNative, minRuntime, minClient string, gracePeriodDays int, graceStartedAt sql.NullTime, storeURL, releaseNotesURL, decisionMode string) (*CompatibilityPolicy, error) {
	minNativeVersion, err := ParseSemVer(minNative)
	if err != nil {
		return nil, err
	}
	recommendedNativeVersion, err := ParseSemVer(recommendedNative)
	if err != nil {
		return nil, err
	}
	minRuntimeVersion, err := ParseSemVer(minRuntime)
	if err != nil {
		return nil, err
	}
	minClientVersion, err := ParseSemVer(minClient)
	if err != nil {
		return nil, err
	}
	policy := &CompatibilityPolicy{
		PolicyID:                     policyID,
		MinSupportedNativeVersion:    minNativeVersion,
		RecommendedNativeVersion:     recommendedNativeVersion,
		MinSupportedRuntimeVersion:   minRuntimeVersion,
		MinSupportedAPIClientVersion: minClientVersion,
		GracePeriodDays:              gracePeriodDays,
		DecisionMode:                 decisionMode,
		StoreURL:                     storeURL,
		ReleaseNotesURL:              releaseNotesURL,
	}
	if graceStartedAt.Valid {
		policy.GraceStartedAt = graceStartedAt.Time.UTC()
	}
	return policy, nil
}

func (store *RegistryStore) mobileReleaseRegistered(ctx context.Context, mobile MobileHeaders, environment string) (bool, error) {
	statuses := compatibleReleaseStatuses(environment, mobile.UpdateChannel)
	if len(statuses) == 0 {
		return false, nil
	}
	var registered bool
	err := store.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM mobile_app_release
			WHERE app = $1
			  AND platform = $2
			  AND native_version = $3
			  AND build_number = $4
			  AND runtime_version = $5
			  AND update_channel = $6
			  AND api_client_version = $7
			  AND status = ANY($8)
		)
	`, mobile.App, mobile.Platform, mobile.NativeVersion.String(), mobile.BuildNumber, mobile.RuntimeVersion.String(), mobile.UpdateChannel, mobile.APIClientVersion.String(), statuses).Scan(&registered)
	if err != nil {
		return false, fmt.Errorf("%w: lookup mobile app release: %v", ErrCompatibilityStateUnavailable, err)
	}
	return registered, nil
}

func compatibleReleaseStatuses(environment, channel string) []string {
	switch environment {
	case EnvironmentProduction:
		if channel != MobileChannelProduction {
			return nil
		}
		return []string{"production_rollout", "production_active"}
	case EnvironmentStaging:
		if channel != MobileChannelStaging && channel != MobileChannelProduction {
			return nil
		}
		return []string{"internal_test", "beta", "production_rollout", "production_active"}
	case EnvironmentCI:
		return []string{"draft", "internal_test", "beta", "production_rollout", "production_active"}
	default:
		return nil
	}
}

func (store *RegistryStore) routeCompatibilityMinimums(ctx context.Context, route RouteContext, mobile MobileHeaders) (RouteCompatibilityMinimums, error) {
	if skipRouteSpecificRows(&route) || route.Pattern == "" || route.Method == "" {
		return RouteCompatibilityMinimums{}, nil
	}
	var body []byte
	err := store.db.QueryRow(ctx, `
		SELECT mobile_impact_matrix
		FROM api_route_version
		WHERE method = $1
		  AND route_pattern = $2
		  AND ($3::int = 0 OR api_major = $3)
		ORDER BY api_major DESC
		LIMIT 1
	`, route.Method, route.Pattern, route.APIMajor).Scan(&body)
	if errors.Is(err, pgx.ErrNoRows) {
		return RouteCompatibilityMinimums{}, nil
	}
	if err != nil {
		return RouteCompatibilityMinimums{}, fmt.Errorf("%w: lookup route mobile impact matrix: %v", ErrCompatibilityStateUnavailable, err)
	}
	minimums, err := RouteCompatibilityMinimumsFromMobileImpactMatrix(body, mobile.App, mobile.Platform)
	if err != nil {
		return RouteCompatibilityMinimums{}, fmt.Errorf("%w: parse route mobile impact matrix: %v", ErrCompatibilityStateUnavailable, err)
	}
	return minimums, nil
}

func RouteCompatibilityMinimumsFromMobileImpactMatrix(body []byte, app, platform string) (RouteCompatibilityMinimums, error) {
	if len(body) == 0 || string(body) == "{}" {
		return RouteCompatibilityMinimums{}, nil
	}
	var envelope struct {
		Surfaces         []mobileImpactSurface `json:"surfaces"`
		AffectedSurfaces []mobileImpactSurface `json:"affected_surfaces"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return RouteCompatibilityMinimums{}, err
	}
	for _, surface := range append(envelope.Surfaces, envelope.AffectedSurfaces...) {
		if surface.App == app && surface.Platform == platform {
			return routeMinimumsFromImpactValues(surface.MinSupportedRuntimeVersion, surface.MinCompatibleRuntimeVersion, surface.MinSupportedAPIClientVersion, surface.MinCompatibleAPIClientVersion, surface.NativeBuildRequired)
		}
	}

	var nested map[string]map[string]map[string]any
	if err := json.Unmarshal(body, &nested); err != nil {
		return RouteCompatibilityMinimums{}, err
	}
	fields := nested[app][platform]
	if len(fields) == 0 {
		return RouteCompatibilityMinimums{}, nil
	}
	return routeMinimumsFromImpactValues(
		impactString(fields, "min_supported_runtime_version"),
		impactString(fields, "min_compatible_runtime_version"),
		impactString(fields, "min_supported_api_client_version"),
		impactString(fields, "min_compatible_api_client_version"),
		impactBool(fields, "native_build_required"),
	)
}

type mobileImpactSurface struct {
	App                           string `json:"app"`
	Platform                      string `json:"platform"`
	MinSupportedRuntimeVersion    string `json:"min_supported_runtime_version"`
	MinCompatibleRuntimeVersion   string `json:"min_compatible_runtime_version"`
	MinSupportedAPIClientVersion  string `json:"min_supported_api_client_version"`
	MinCompatibleAPIClientVersion string `json:"min_compatible_api_client_version"`
	NativeBuildRequired           bool   `json:"native_build_required"`
}

func routeMinimumsFromImpactValues(minSupportedRuntime, minCompatibleRuntime, minSupportedClient, minCompatibleClient string, nativeBuildRequired bool) (RouteCompatibilityMinimums, error) {
	var minimums RouteCompatibilityMinimums
	var err error
	if value := firstNonEmpty(minSupportedRuntime, minCompatibleRuntime); value != "" {
		minimums.MinSupportedRuntimeVersion, err = ParseSemVer(value)
		if err != nil {
			return RouteCompatibilityMinimums{}, err
		}
	}
	if value := firstNonEmpty(minSupportedClient, minCompatibleClient); value != "" {
		minimums.MinSupportedAPIClientVersion, err = ParseSemVer(value)
		if err != nil {
			return RouteCompatibilityMinimums{}, err
		}
	}
	minimums.NativeBuildRequired = nativeBuildRequired
	return minimums, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return ""
}

func impactString(fields map[string]any, keys ...string) string {
	for _, key := range keys {
		value, ok := fields[key]
		if !ok {
			continue
		}
		if text, ok := value.(string); ok {
			return strings.TrimSpace(text)
		}
	}
	return ""
}

func impactBool(fields map[string]any, key string) bool {
	value, ok := fields[key]
	if !ok {
		return false
	}
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		return strings.EqualFold(strings.TrimSpace(typed), "true")
	default:
		return false
	}
}
