package apiversioning

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrExpectedVersionConflict         = errors.New("api versioning expected_version conflict")
	ErrInvalidRouteLifecycleTransition = errors.New("invalid route lifecycle transition")
	ErrNoNamespaceForRoute             = errors.New("no registered namespace matches route")
)

type registryDB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type RegistryStore struct {
	db registryDB
}

func NewRegistryStore(db registryDB) *RegistryStore {
	return &RegistryStore{db: db}
}

type Namespace struct {
	NamespaceID           string
	PathPrefix            string
	APIMajor              int32
	OwnerSpecID           string
	OwnerTeam             string
	Surface               string
	AllowedCallers        []string
	AllowedTemplateValues []byte
	Status                string
}

type CreateNamespaceParams struct {
	NamespaceID           string
	PathPrefix            string
	OwnerSpecID           string
	OwnerTeam             string
	Surface               string
	AllowedCallers        []string
	AllowedTemplateValues []byte
	CreatedByActorID      string
}

func (store *RegistryStore) CreateNamespace(ctx context.Context, params CreateNamespaceParams) error {
	templateValues := "{}"
	if len(params.AllowedTemplateValues) > 0 {
		templateValues = string(params.AllowedTemplateValues)
	}
	_, err := store.db.Exec(ctx, `
		INSERT INTO api_namespace_registry (
			namespace_id, path_prefix, owner_spec_id, owner_team, surface,
			allowed_callers, allowed_template_values, status, created_by_actor_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, 'active', $8)
	`, params.NamespaceID, params.PathPrefix, params.OwnerSpecID, params.OwnerTeam, params.Surface,
		params.AllowedCallers, templateValues, params.CreatedByActorID)
	return err
}

func (store *RegistryStore) ListNamespaces(ctx context.Context) (map[string]Namespace, error) {
	rows, err := store.db.Query(ctx, `
		SELECT namespace_id::text, path_prefix, api_major, owner_spec_id, owner_team, surface,
		       allowed_callers, allowed_template_values, status
		FROM api_namespace_registry
		ORDER BY path_prefix
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	namespaces := map[string]Namespace{}
	for rows.Next() {
		var namespace Namespace
		if err := rows.Scan(
			&namespace.NamespaceID,
			&namespace.PathPrefix,
			&namespace.APIMajor,
			&namespace.OwnerSpecID,
			&namespace.OwnerTeam,
			&namespace.Surface,
			&namespace.AllowedCallers,
			&namespace.AllowedTemplateValues,
			&namespace.Status,
		); err != nil {
			return nil, err
		}
		if _, exists := namespaces[namespace.PathPrefix]; exists {
			return nil, fmt.Errorf("duplicate registry namespace %q", namespace.PathPrefix)
		}
		namespaces[namespace.PathPrefix] = namespace
	}
	return namespaces, rows.Err()
}

func (store *RegistryStore) FindNamespaceForRoute(ctx context.Context, routePattern string) (Namespace, error) {
	var namespace Namespace
	err := store.db.QueryRow(ctx, `
		SELECT namespace_id::text, path_prefix, api_major, owner_spec_id, owner_team, surface,
		       allowed_callers, allowed_template_values, status
		FROM api_namespace_registry
		WHERE status = 'active'
		  AND api_segment_boundary_prefix_match(path_prefix, $1)
		ORDER BY length(path_prefix) DESC
		LIMIT 1
	`, routePattern).Scan(
		&namespace.NamespaceID,
		&namespace.PathPrefix,
		&namespace.APIMajor,
		&namespace.OwnerSpecID,
		&namespace.OwnerTeam,
		&namespace.Surface,
		&namespace.AllowedCallers,
		&namespace.AllowedTemplateValues,
		&namespace.Status,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Namespace{}, ErrNoNamespaceForRoute
	}
	if err != nil {
		return Namespace{}, err
	}
	return namespace, nil
}

type RegisterRouteParams struct {
	RouteVersionID      string
	NamespaceID         string
	RoutePattern        string
	Method              string
	APIMajor            int32
	SchemaVersion       string
	Status              string
	AuthClass           string
	IdempotencyRequired bool
	ForceUpgradeAllowed bool
	KillSwitchAllowed   bool
	MobileImpactMatrix  []byte
	SunsetGateEvidence  []byte
}

func (store *RegistryStore) RegisterRoute(ctx context.Context, params RegisterRouteParams) error {
	mobileImpactMatrix := "{}"
	if len(params.MobileImpactMatrix) > 0 {
		mobileImpactMatrix = string(params.MobileImpactMatrix)
	}
	sunsetGateEvidence := "{}"
	if len(params.SunsetGateEvidence) > 0 {
		sunsetGateEvidence = string(params.SunsetGateEvidence)
	}

	_, err := store.db.Exec(ctx, `
		INSERT INTO api_route_version (
			route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
			status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
			mobile_impact_matrix, sunset_gate_evidence
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12::jsonb, $13::jsonb)
	`, params.RouteVersionID, params.NamespaceID, params.RoutePattern, params.Method, params.APIMajor,
		params.SchemaVersion, params.Status, params.AuthClass, params.IdempotencyRequired, params.ForceUpgradeAllowed,
		params.KillSwitchAllowed, mobileImpactMatrix, sunsetGateEvidence)
	return err
}

type RouteVersion struct {
	RouteVersionID       string
	RoutePattern         string
	Method               string
	Status               string
	ExpectedVersion      int64
	MobileImpactMatrix   []byte
	SunsetGateEvidence   []byte
	DeprecatedAt         sql.NullTime
	SunsetAt             sql.NullTime
	ReplacementRoute     sql.NullString
	MigrationDocURL      sql.NullString
	EmergencyExceptionID sql.NullString
}

func (store *RegistryStore) PatchRouteStatus(ctx context.Context, routeVersionID string, expectedVersion int64, status RouteLifecycleStatus, evidence RouteTransitionEvidence, now time.Time) (RouteVersion, error) {
	current, err := store.getRouteVersion(ctx, routeVersionID)
	if err != nil {
		return RouteVersion{}, err
	}
	if current.ExpectedVersion != expectedVersion {
		return RouteVersion{}, ErrExpectedVersionConflict
	}
	if err := ValidateRouteLifecycleTransition(RouteLifecycleStatus(current.Status), status, evidence, now); err != nil {
		return RouteVersion{}, fmt.Errorf("%w: %v", ErrInvalidRouteLifecycleTransition, err)
	}

	patch := routeStatePatchFromEvidence(current, status, evidence, now)
	var route RouteVersion
	err = store.db.QueryRow(ctx, `
		UPDATE api_route_version
		SET status = $3,
		    deprecated_at = $5,
		    sunset_at = $6,
		    replacement_route = $7,
		    migration_doc_url = $8,
		    mobile_impact_matrix = $9::jsonb,
		    sunset_gate_evidence = $10::jsonb,
		    emergency_exception_id = $11::uuid,
		    expected_version = expected_version + 1,
		    updated_at = now()
		WHERE route_version_id = $1
		  AND expected_version = $2
		  AND status = $4
		RETURNING route_version_id::text, route_pattern, method, status, expected_version,
		          mobile_impact_matrix, sunset_gate_evidence, deprecated_at, sunset_at,
		          replacement_route, migration_doc_url, emergency_exception_id::text
	`, routeVersionID, expectedVersion, string(status), current.Status,
		nullableTimeArg(patch.deprecatedAt), nullableTimeArg(patch.sunsetAt),
		nullableStringArg(patch.replacementRoute), nullableStringArg(patch.migrationDocURL),
		string(patch.mobileImpactMatrix), string(patch.sunsetGateEvidence),
		nullableStringArg(patch.emergencyExceptionID),
	).Scan(routeVersionScanDest(&route)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return RouteVersion{}, ErrExpectedVersionConflict
	}
	if err != nil {
		return RouteVersion{}, err
	}
	return route, nil
}

func (store *RegistryStore) getRouteVersion(ctx context.Context, routeVersionID string) (RouteVersion, error) {
	var route RouteVersion
	err := store.db.QueryRow(ctx, `
		SELECT route_version_id::text, route_pattern, method, status, expected_version,
		       mobile_impact_matrix, sunset_gate_evidence, deprecated_at, sunset_at,
		       replacement_route, migration_doc_url, emergency_exception_id::text
		FROM api_route_version
		WHERE route_version_id = $1
	`, routeVersionID).Scan(routeVersionScanDest(&route)...)
	if err != nil {
		return RouteVersion{}, err
	}
	return route, nil
}

type routeStatePatch struct {
	deprecatedAt         *time.Time
	sunsetAt             *time.Time
	replacementRoute     string
	migrationDocURL      string
	mobileImpactMatrix   []byte
	sunsetGateEvidence   []byte
	emergencyExceptionID string
}

func routeStatePatchFromEvidence(current RouteVersion, status RouteLifecycleStatus, evidence RouteTransitionEvidence, now time.Time) routeStatePatch {
	patch := routeStatePatch{
		deprecatedAt:         timePtrFromNull(current.DeprecatedAt),
		sunsetAt:             timePtrFromNull(current.SunsetAt),
		replacementRoute:     current.ReplacementRoute.String,
		migrationDocURL:      current.MigrationDocURL.String,
		mobileImpactMatrix:   current.MobileImpactMatrix,
		sunsetGateEvidence:   current.SunsetGateEvidence,
		emergencyExceptionID: current.EmergencyExceptionID.String,
	}
	if len(patch.mobileImpactMatrix) == 0 {
		patch.mobileImpactMatrix = []byte(`{}`)
	}
	if len(patch.sunsetGateEvidence) == 0 {
		patch.sunsetGateEvidence = []byte(`{}`)
	}

	switch status {
	case RouteStatusActive:
		patch.deprecatedAt = nil
		patch.sunsetAt = nil
		patch.replacementRoute = ""
		patch.migrationDocURL = ""
		patch.emergencyExceptionID = ""
	case RouteStatusDeprecated:
		if evidence.DeprecatedAt != nil {
			patch.deprecatedAt = evidence.DeprecatedAt
		}
		if evidence.ReplacementRoute != "" {
			patch.replacementRoute = evidence.ReplacementRoute
		}
		if evidence.MigrationDocURL != "" {
			patch.migrationDocURL = evidence.MigrationDocURL
		}
		patch.sunsetAt = nil
	case RouteStatusSunset:
		if evidence.DeprecatedAt != nil {
			patch.deprecatedAt = evidence.DeprecatedAt
		}
		if patch.deprecatedAt == nil {
			patch.deprecatedAt = &now
		}
		if evidence.SunsetAt != nil {
			patch.sunsetAt = evidence.SunsetAt
		}
		if patch.sunsetAt == nil {
			patch.sunsetAt = &now
		}
		if evidence.ReplacementRoute != "" {
			patch.replacementRoute = evidence.ReplacementRoute
		}
		if evidence.MigrationDocURL != "" {
			patch.migrationDocURL = evidence.MigrationDocURL
		}
		if evidence.EmergencyExceptionID != "" {
			patch.emergencyExceptionID = evidence.EmergencyExceptionID
		}
		if evidence.SunsetGateEvidence.Valid() {
			if encoded, err := json.Marshal(evidence.SunsetGateEvidence); err == nil {
				patch.sunsetGateEvidence = encoded
			}
		}
	}

	return patch
}

func routeVersionScanDest(route *RouteVersion) []any {
	return []any{
		&route.RouteVersionID,
		&route.RoutePattern,
		&route.Method,
		&route.Status,
		&route.ExpectedVersion,
		&route.MobileImpactMatrix,
		&route.SunsetGateEvidence,
		&route.DeprecatedAt,
		&route.SunsetAt,
		&route.ReplacementRoute,
		&route.MigrationDocURL,
		&route.EmergencyExceptionID,
	}
}

func timePtrFromNull(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	return &value.Time
}

func nullableTimeArg(value *time.Time) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableStringArg(value string) any {
	if value == "" {
		return nil
	}
	return value
}

type SupportRouteAllowFlags struct {
	ForceUpgradeAllowed bool
	KillSwitchAllowed   bool
}

func (store *RegistryStore) SupportRouteAllows(ctx context.Context, method, routePattern string) (SupportRouteAllowFlags, error) {
	var flags SupportRouteAllowFlags
	err := store.db.QueryRow(ctx, `
		SELECT force_upgrade_allowed, kill_switch_allowed
		FROM api_route_version
		WHERE method = $1
		  AND route_pattern = $2
		  AND api_major = substring(route_pattern from '^/v([1-9][0-9]*)/')::INTEGER
	`, method, routePattern).Scan(&flags.ForceUpgradeAllowed, &flags.KillSwitchAllowed)
	if err != nil {
		return SupportRouteAllowFlags{}, err
	}
	return flags, nil
}

type InsertMobileReleaseParams struct {
	ReleaseID                 string
	App                       string
	Platform                  string
	NativeVersion             string
	BuildNumber               string
	RuntimeVersion            string
	UpdateChannel             string
	APIClientVersion          string
	EASBuildID                string
	StoreReleaseTrack         string
	Status                    string
	ProductionReleaseSequence int32
	ProductionActivatedAt     time.Time
	ReleasedAt                time.Time
}

func (store *RegistryStore) InsertMobileRelease(ctx context.Context, params InsertMobileReleaseParams) error {
	_, err := store.db.Exec(ctx, `
		INSERT INTO mobile_app_release (
			release_id, app, platform, native_version, build_number, runtime_version,
			update_channel, api_client_version, eas_build_id, store_release_track, status,
			production_release_sequence, production_activated_at, released_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`, params.ReleaseID, params.App, params.Platform, params.NativeVersion, params.BuildNumber, params.RuntimeVersion,
		params.UpdateChannel, params.APIClientVersion, params.EASBuildID, params.StoreReleaseTrack, params.Status,
		params.ProductionReleaseSequence, params.ProductionActivatedAt, params.ReleasedAt)
	return err
}

type MobileReleaseCycle struct {
	App                       string
	Platform                  string
	NativeVersion             string
	RuntimeVersion            string
	APIClientVersion          string
	ProductionReleaseSequence int32
	ReleasedAt                time.Time
}

func (store *RegistryStore) ListProductionReleaseCycles(ctx context.Context, app, platform string, supportStartedAt time.Time) ([]MobileReleaseCycle, error) {
	rows, err := store.db.Query(ctx, `
		WITH support_start_cycle AS (
			SELECT COALESCE(MAX(production_release_sequence), 0) AS production_release_sequence
			FROM mobile_app_release
			WHERE app = $1
			  AND platform = $2
			  AND update_channel = 'production'
			  AND status = 'production_active'
			  AND released_at IS NOT NULL
			  AND released_at <= $3
		)
		SELECT mobile_app_release.app, mobile_app_release.platform, mobile_app_release.native_version,
		       mobile_app_release.runtime_version, mobile_app_release.api_client_version,
		       mobile_app_release.production_release_sequence, mobile_app_release.released_at
		FROM mobile_app_release
		CROSS JOIN support_start_cycle
		WHERE app = $1
		  AND platform = $2
		  AND update_channel = 'production'
		  AND status = 'production_active'
		  AND released_at IS NOT NULL
		  AND mobile_app_release.production_release_sequence > support_start_cycle.production_release_sequence
		ORDER BY production_release_sequence ASC, released_at ASC
	`, app, platform, supportStartedAt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cycles := []MobileReleaseCycle{}
	for rows.Next() {
		var cycle MobileReleaseCycle
		if err := rows.Scan(
			&cycle.App,
			&cycle.Platform,
			&cycle.NativeVersion,
			&cycle.RuntimeVersion,
			&cycle.APIClientVersion,
			&cycle.ProductionReleaseSequence,
			&cycle.ReleasedAt,
		); err != nil {
			return nil, err
		}
		cycles = append(cycles, cycle)
	}
	return cycles, rows.Err()
}

func ComputeAPIClientSupportUntil(cycles []MobileReleaseCycle, supportStartedAt time.Time, minAPIClientVersion, minRuntimeVersion string) (time.Time, bool, error) {
	minAPIClient, err := ParseSemVer(minAPIClientVersion)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("parse minimum API client version: %w", err)
	}
	minRuntime, err := ParseSemVer(minRuntimeVersion)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("parse minimum runtime version: %w", err)
	}

	compatible := []MobileReleaseCycle{}
	for _, cycle := range cycles {
		apiClientVersion, err := ParseSemVer(cycle.APIClientVersion)
		if err != nil {
			return time.Time{}, false, fmt.Errorf("parse release API client version %q: %w", cycle.APIClientVersion, err)
		}
		runtimeVersion, err := ParseSemVer(cycle.RuntimeVersion)
		if err != nil {
			return time.Time{}, false, fmt.Errorf("parse release runtime version %q: %w", cycle.RuntimeVersion, err)
		}
		if CompareSemVer(apiClientVersion, minAPIClient) >= 0 && CompareSemVer(runtimeVersion, minRuntime) >= 0 {
			compatible = append(compatible, cycle)
		}
	}
	if len(compatible) < 2 {
		return time.Time{}, false, nil
	}

	windowByDays := supportStartedAt.AddDate(0, 0, 180)
	windowBySecondCycle := compatible[1].ReleasedAt.AddDate(0, 0, 14)
	if windowBySecondCycle.After(windowByDays) {
		return windowBySecondCycle, true, nil
	}
	return windowByDays, true, nil
}
