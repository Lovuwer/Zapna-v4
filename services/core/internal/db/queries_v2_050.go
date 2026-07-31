package db

import (
	"context"
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

type scanner interface {
	Scan(dest ...any) error
}

type queryRowOnly interface {
	QueryRow(ctx context.Context, sql string, args ...any) Row
}

type execOnly interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func queryRower(db any) queryRowOnly {
	return db.(queryRowOnly)
}

func execer(db any) execOnly {
	return db.(execOnly)
}

type APINamespace struct {
	NamespaceID           string
	PathPrefix            string
	APIMajor              int32
	OwnerSpecID           string
	OwnerTeam             string
	Surface               string
	AllowedCallers        []string
	AllowedTemplateValues []byte
	Status                string
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

type ListAPINamespacesParams struct {
	Surface  string
	Status   string
	APIMajor int32
}

func (q *Queries) ListAPINamespaces(ctx context.Context, arg ListAPINamespacesParams) ([]APINamespace, error) {
	rows, err := queryer(q.db).Query(ctx, `
		SELECT namespace_id::text, path_prefix, api_major, owner_spec_id, owner_team, surface,
		       allowed_callers, allowed_template_values, status, created_at, updated_at
		FROM api_namespace_registry
		WHERE ($1 = '' OR surface = $1)
		  AND ($2 = '' OR status = $2)
		  AND ($3::int = 0 OR api_major = $3)
		ORDER BY path_prefix
	`, arg.Surface, arg.Status, arg.APIMajor)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []APINamespace{}
	for rows.Next() {
		row, err := scanAPINamespace(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

type CreateAPINamespaceParams struct {
	NamespaceID           string
	PathPrefix            string
	OwnerSpecID           string
	OwnerTeam             string
	Surface               string
	AllowedCallers        []string
	AllowedTemplateValues []byte
	Status                string
	CreatedByActorID      string
}

func (q *Queries) CreateAPINamespace(ctx context.Context, arg CreateAPINamespaceParams) (APINamespace, error) {
	return scanAPINamespace(queryRower(q.db).QueryRow(ctx, `
		INSERT INTO api_namespace_registry (
		  namespace_id, path_prefix, owner_spec_id, owner_team, surface,
		  allowed_callers, allowed_template_values, status, created_by_actor_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8, $9)
		RETURNING namespace_id::text, path_prefix, api_major, owner_spec_id, owner_team, surface,
		          allowed_callers, allowed_template_values, status, created_at, updated_at
	`, arg.NamespaceID, arg.PathPrefix, arg.OwnerSpecID, arg.OwnerTeam, arg.Surface,
		arg.AllowedCallers, jsonArg(arg.AllowedTemplateValues), arg.Status, arg.CreatedByActorID))
}

func (q *Queries) GetAPINamespaceByPrefix(ctx context.Context, pathPrefix string) (APINamespace, error) {
	return scanAPINamespace(queryRower(q.db).QueryRow(ctx, `
		SELECT namespace_id::text, path_prefix, api_major, owner_spec_id, owner_team, surface,
		       allowed_callers, allowed_template_values, status, created_at, updated_at
		FROM api_namespace_registry
		WHERE path_prefix = $1
	`, pathPrefix))
}

func (q *Queries) GetAPINamespaceForRoute(ctx context.Context, routePattern string) (APINamespace, error) {
	return scanAPINamespace(queryRower(q.db).QueryRow(ctx, `
		SELECT namespace_id::text, path_prefix, api_major, owner_spec_id, owner_team, surface,
		       allowed_callers, allowed_template_values, status, created_at, updated_at
		FROM api_namespace_registry
		WHERE status = 'active'
		  AND api_segment_boundary_prefix_match(path_prefix, $1)
		ORDER BY length(path_prefix) DESC
		LIMIT 1
	`, routePattern))
}

func scanAPINamespace(row scanner) (APINamespace, error) {
	var namespace APINamespace
	err := row.Scan(
		&namespace.NamespaceID,
		&namespace.PathPrefix,
		&namespace.APIMajor,
		&namespace.OwnerSpecID,
		&namespace.OwnerTeam,
		&namespace.Surface,
		&namespace.AllowedCallers,
		&namespace.AllowedTemplateValues,
		&namespace.Status,
		&namespace.CreatedAt,
		&namespace.UpdatedAt,
	)
	return namespace, err
}

type APIRouteVersion struct {
	RouteVersionID       string
	NamespaceID          string
	RoutePattern         string
	Method               string
	APIMajor             int32
	SchemaVersion        string
	Status               string
	AuthClass            string
	IdempotencyRequired  bool
	ForceUpgradeAllowed  bool
	KillSwitchAllowed    bool
	MobileImpactMatrix   []byte
	SunsetGateEvidence   []byte
	DeprecatedAt         sql.NullTime
	SunsetAt             sql.NullTime
	ReplacementRoute     sql.NullString
	MigrationDocURL      sql.NullString
	EmergencyExceptionID sql.NullString
	ExpectedVersion      int64
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type ListAPIRouteVersionsParams struct {
	NamespaceID  string
	Status       string
	RoutePattern string
	Method       string
	APIMajor     int32
}

func (q *Queries) ListAPIRouteVersions(ctx context.Context, arg ListAPIRouteVersionsParams) ([]APIRouteVersion, error) {
	rows, err := queryer(q.db).Query(ctx, `
		SELECT route_version_id::text, namespace_id::text, route_pattern, method, api_major, schema_version,
		       status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
		       mobile_impact_matrix, sunset_gate_evidence, deprecated_at, sunset_at,
		       replacement_route, migration_doc_url, emergency_exception_id::text, expected_version,
		       created_at, updated_at
		FROM api_route_version
		WHERE ($1 = '' OR namespace_id = $1::uuid)
		  AND ($2 = '' OR status = $2)
		  AND ($3 = '' OR route_pattern = $3)
		  AND ($4 = '' OR method = $4)
		  AND ($5::int = 0 OR api_major = $5)
		ORDER BY route_pattern, method, api_major
	`, arg.NamespaceID, arg.Status, arg.RoutePattern, arg.Method, arg.APIMajor)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []APIRouteVersion{}
	for rows.Next() {
		row, err := scanAPIRouteVersion(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

type GetAPIRouteVersionByMethodPatternParams struct {
	Method       string
	RoutePattern string
	APIMajor     int32
}

func (q *Queries) GetAPIRouteVersionByMethodPattern(ctx context.Context, arg GetAPIRouteVersionByMethodPatternParams) (APIRouteVersion, error) {
	return scanAPIRouteVersion(queryRower(q.db).QueryRow(ctx, `
		SELECT route_version_id::text, namespace_id::text, route_pattern, method, api_major, schema_version,
		       status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
		       mobile_impact_matrix, sunset_gate_evidence, deprecated_at, sunset_at,
		       replacement_route, migration_doc_url, emergency_exception_id::text, expected_version,
		       created_at, updated_at
		FROM api_route_version
		WHERE method = $1
		  AND route_pattern = $2
		  AND api_major = $3
	`, arg.Method, arg.RoutePattern, arg.APIMajor))
}

type RegisterAPIRouteVersionParams struct {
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
	ReplacementRoute    sql.NullString
	MigrationDocURL     sql.NullString
}

func (q *Queries) RegisterAPIRouteVersion(ctx context.Context, arg RegisterAPIRouteVersionParams) (APIRouteVersion, error) {
	return scanAPIRouteVersion(queryRower(q.db).QueryRow(ctx, `
		INSERT INTO api_route_version (
		  route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
		  status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
		  mobile_impact_matrix, sunset_gate_evidence, replacement_route, migration_doc_url
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12::jsonb, $13::jsonb, $14, $15)
		RETURNING route_version_id::text, namespace_id::text, route_pattern, method, api_major, schema_version,
		          status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
		          mobile_impact_matrix, sunset_gate_evidence, deprecated_at, sunset_at,
		          replacement_route, migration_doc_url, emergency_exception_id::text, expected_version,
		          created_at, updated_at
	`, arg.RouteVersionID, arg.NamespaceID, arg.RoutePattern, arg.Method, arg.APIMajor, arg.SchemaVersion,
		arg.Status, arg.AuthClass, arg.IdempotencyRequired, arg.ForceUpgradeAllowed, arg.KillSwitchAllowed,
		jsonArg(arg.MobileImpactMatrix), jsonArg(arg.SunsetGateEvidence),
		nullStringArg(arg.ReplacementRoute), nullStringArg(arg.MigrationDocURL)))
}

type PatchAPIRouteStateParams struct {
	RouteVersionID       string
	ExpectedVersion      int64
	CurrentStatus        string
	Status               string
	DeprecatedAt         sql.NullTime
	SunsetAt             sql.NullTime
	ReplacementRoute     sql.NullString
	MigrationDocURL      sql.NullString
	MobileImpactMatrix   []byte
	SunsetGateEvidence   []byte
	EmergencyExceptionID sql.NullString
}

func (q *Queries) PatchAPIRouteState(ctx context.Context, arg PatchAPIRouteStateParams) (APIRouteVersion, error) {
	return scanAPIRouteVersion(queryRower(q.db).QueryRow(ctx, `
		UPDATE api_route_version
		SET status = $4,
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
		  AND status = $3
		RETURNING route_version_id::text, namespace_id::text, route_pattern, method, api_major, schema_version,
		          status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
		          mobile_impact_matrix, sunset_gate_evidence, deprecated_at, sunset_at,
		          replacement_route, migration_doc_url, emergency_exception_id::text, expected_version,
		          created_at, updated_at
	`, arg.RouteVersionID, arg.ExpectedVersion, arg.CurrentStatus, arg.Status,
		nullTimeArg(arg.DeprecatedAt), nullTimeArg(arg.SunsetAt),
		nullStringArg(arg.ReplacementRoute), nullStringArg(arg.MigrationDocURL),
		jsonArg(arg.MobileImpactMatrix), jsonArg(arg.SunsetGateEvidence), nullStringArg(arg.EmergencyExceptionID)))
}

type SupportRouteAllowFlags struct {
	ForceUpgradeAllowed bool
	KillSwitchAllowed   bool
}

type GetSupportRouteAllowFlagsParams struct {
	Method       string
	RoutePattern string
}

func (q *Queries) GetSupportRouteAllowFlags(ctx context.Context, arg GetSupportRouteAllowFlagsParams) (SupportRouteAllowFlags, error) {
	var flags SupportRouteAllowFlags
	err := queryRower(q.db).QueryRow(ctx, `
		SELECT force_upgrade_allowed, kill_switch_allowed
		FROM api_route_version
		WHERE method = $1
		  AND route_pattern = $2
	`, arg.Method, arg.RoutePattern).Scan(&flags.ForceUpgradeAllowed, &flags.KillSwitchAllowed)
	return flags, err
}

func scanAPIRouteVersion(row scanner) (APIRouteVersion, error) {
	var route APIRouteVersion
	err := row.Scan(
		&route.RouteVersionID,
		&route.NamespaceID,
		&route.RoutePattern,
		&route.Method,
		&route.APIMajor,
		&route.SchemaVersion,
		&route.Status,
		&route.AuthClass,
		&route.IdempotencyRequired,
		&route.ForceUpgradeAllowed,
		&route.KillSwitchAllowed,
		&route.MobileImpactMatrix,
		&route.SunsetGateEvidence,
		&route.DeprecatedAt,
		&route.SunsetAt,
		&route.ReplacementRoute,
		&route.MigrationDocURL,
		&route.EmergencyExceptionID,
		&route.ExpectedVersion,
		&route.CreatedAt,
		&route.UpdatedAt,
	)
	return route, err
}

type APIContractSnapshot struct {
	SnapshotID           string
	APIMajor             int32
	OpenAPISHA256        string
	ClientPackageVersion string
	GitSHA               string
	ChangeClass          string
	GeneratedAt          time.Time
	ApprovedByActorID    sql.NullString
}

type InsertAPIContractSnapshotParams APIContractSnapshot

func (q *Queries) InsertAPIContractSnapshot(ctx context.Context, arg InsertAPIContractSnapshotParams) (APIContractSnapshot, error) {
	return scanAPIContractSnapshot(queryRower(q.db).QueryRow(ctx, `
		INSERT INTO api_contract_snapshot (
		  snapshot_id, api_major, openapi_sha256, client_package_version,
		  git_sha, change_class, generated_at, approved_by_actor_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING snapshot_id::text, api_major, openapi_sha256, client_package_version,
		          git_sha, change_class, generated_at, approved_by_actor_id::text
	`, arg.SnapshotID, arg.APIMajor, arg.OpenAPISHA256, arg.ClientPackageVersion,
		arg.GitSHA, arg.ChangeClass, arg.GeneratedAt, nullStringArg(arg.ApprovedByActorID)))
}

func (q *Queries) GetLatestAPIContractSnapshotByMajor(ctx context.Context, apiMajor int32) (APIContractSnapshot, error) {
	return scanAPIContractSnapshot(queryRower(q.db).QueryRow(ctx, `
		SELECT snapshot_id::text, api_major, openapi_sha256, client_package_version,
		       git_sha, change_class, generated_at, approved_by_actor_id::text
		FROM api_contract_snapshot
		WHERE api_major = $1
		ORDER BY generated_at DESC
		LIMIT 1
	`, apiMajor))
}

func scanAPIContractSnapshot(row scanner) (APIContractSnapshot, error) {
	var snapshot APIContractSnapshot
	err := row.Scan(
		&snapshot.SnapshotID,
		&snapshot.APIMajor,
		&snapshot.OpenAPISHA256,
		&snapshot.ClientPackageVersion,
		&snapshot.GitSHA,
		&snapshot.ChangeClass,
		&snapshot.GeneratedAt,
		&snapshot.ApprovedByActorID,
	)
	return snapshot, err
}

type MobileAppRelease struct {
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
	ProductionReleaseSequence sql.NullInt32
	ProductionActivatedAt     sql.NullTime
	ReleasedAt                sql.NullTime
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
}

type InsertMobileAppReleaseParams struct {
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
	ProductionReleaseSequence sql.NullInt32
	ProductionActivatedAt     sql.NullTime
	ReleasedAt                sql.NullTime
}

func (q *Queries) InsertMobileAppRelease(ctx context.Context, arg InsertMobileAppReleaseParams) (MobileAppRelease, error) {
	return scanMobileAppRelease(queryRower(q.db).QueryRow(ctx, `
		INSERT INTO mobile_app_release (
		  release_id, app, platform, native_version, build_number, runtime_version,
		  update_channel, api_client_version, eas_build_id, store_release_track, status,
		  production_release_sequence, production_activated_at, released_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING release_id::text, app, platform, native_version, build_number, runtime_version,
		          update_channel, api_client_version, eas_build_id, store_release_track, status,
		          production_release_sequence, production_activated_at, released_at, created_at, updated_at
	`, arg.ReleaseID, arg.App, arg.Platform, arg.NativeVersion, arg.BuildNumber, arg.RuntimeVersion,
		arg.UpdateChannel, arg.APIClientVersion, arg.EASBuildID, arg.StoreReleaseTrack, arg.Status,
		nullInt32Arg(arg.ProductionReleaseSequence), nullTimeArg(arg.ProductionActivatedAt), nullTimeArg(arg.ReleasedAt)))
}

type ListMobileAppReleasesParams struct {
	App           string
	Platform      string
	UpdateChannel string
	Status        string
}

func (q *Queries) ListMobileAppReleases(ctx context.Context, arg ListMobileAppReleasesParams) ([]MobileAppRelease, error) {
	return q.listMobileAppReleases(ctx, `
		SELECT release_id::text, app, platform, native_version, build_number, runtime_version,
		       update_channel, api_client_version, eas_build_id, store_release_track, status,
		       production_release_sequence, production_activated_at, released_at, created_at, updated_at
		FROM mobile_app_release
		WHERE ($1 = '' OR app = $1)
		  AND ($2 = '' OR platform = $2)
		  AND ($3 = '' OR update_channel = $3)
		  AND ($4 = '' OR status = $4)
		ORDER BY app, platform, production_release_sequence NULLS LAST, released_at NULLS LAST
	`, arg.App, arg.Platform, arg.UpdateChannel, arg.Status)
}

type AppPlatformParams struct {
	App      string
	Platform string
}

func (q *Queries) ListActiveProductionReleaseCycles(ctx context.Context, arg AppPlatformParams) ([]MobileAppRelease, error) {
	return q.listMobileAppReleases(ctx, `
		SELECT release_id::text, app, platform, native_version, build_number, runtime_version,
		       update_channel, api_client_version, eas_build_id, store_release_track, status,
		       production_release_sequence, production_activated_at, released_at, created_at, updated_at
		FROM mobile_app_release
		WHERE app = $1
		  AND platform = $2
		  AND update_channel = 'production'
		  AND status = 'production_active'
		  AND released_at IS NOT NULL
		ORDER BY production_release_sequence, released_at
	`, arg.App, arg.Platform)
}

type ListCandidateProductionReleaseCyclesParams struct {
	App              string
	Platform         string
	SupportStartedAt time.Time
}

func (q *Queries) ListCandidateProductionReleaseCycles(ctx context.Context, arg ListCandidateProductionReleaseCyclesParams) ([]MobileAppRelease, error) {
	return q.listMobileAppReleases(ctx, `
		SELECT release_id::text, app, platform, native_version, build_number, runtime_version,
		       update_channel, api_client_version, eas_build_id, store_release_track, status,
		       production_release_sequence, production_activated_at, released_at, created_at, updated_at
		FROM mobile_app_release
		WHERE mobile_app_release.app = $1
		  AND mobile_app_release.platform = $2
		  AND update_channel = 'production'
		  AND status = 'production_active'
		  AND released_at IS NOT NULL
		  AND production_release_sequence > (
		    SELECT COALESCE(MAX(production_release_sequence), 0)
		    FROM mobile_app_release
		    WHERE app = $1
		      AND platform = $2
		      AND update_channel = 'production'
		      AND status = 'production_active'
		      AND released_at IS NOT NULL
		      AND mobile_app_release.released_at <= $3
		  )
		ORDER BY production_release_sequence, released_at
	`, arg.App, arg.Platform, arg.SupportStartedAt)
}

func (q *Queries) listMobileAppReleases(ctx context.Context, statement string, args ...any) ([]MobileAppRelease, error) {
	rows, err := queryer(q.db).Query(ctx, statement, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []MobileAppRelease{}
	for rows.Next() {
		row, err := scanMobileAppRelease(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func scanMobileAppRelease(row scanner) (MobileAppRelease, error) {
	var release MobileAppRelease
	err := row.Scan(
		&release.ReleaseID,
		&release.App,
		&release.Platform,
		&release.NativeVersion,
		&release.BuildNumber,
		&release.RuntimeVersion,
		&release.UpdateChannel,
		&release.APIClientVersion,
		&release.EASBuildID,
		&release.StoreReleaseTrack,
		&release.Status,
		&release.ProductionReleaseSequence,
		&release.ProductionActivatedAt,
		&release.ReleasedAt,
		&release.CreatedAt,
		&release.UpdatedAt,
	)
	return release, err
}

type MobileCompatibilityPolicy struct {
	PolicyID                     string
	App                          string
	Platform                     string
	Environment                  string
	MinSupportedNativeVersion    string
	RecommendedNativeVersion     string
	MinSupportedRuntimeVersion   string
	MinSupportedAPIClientVersion string
	GracePeriodDays              int32
	GraceStartedAt               sql.NullTime
	StoreURL                     string
	ReleaseNotesURL              string
	DecisionMode                 string
	Status                       string
	Reason                       string
	ApprovedByActorID            sql.NullString
	ExpectedVersion              int64
	CreatedAt                    time.Time
	UpdatedAt                    time.Time
}

type CreateMobileCompatibilityPolicyParams struct {
	PolicyID                     string
	App                          string
	Platform                     string
	Environment                  string
	MinSupportedNativeVersion    string
	RecommendedNativeVersion     string
	MinSupportedRuntimeVersion   string
	MinSupportedAPIClientVersion string
	GracePeriodDays              int32
	GraceStartedAt               sql.NullTime
	StoreURL                     string
	ReleaseNotesURL              string
	DecisionMode                 string
	Status                       string
	Reason                       string
	ApprovedByActorID            sql.NullString
}

func (q *Queries) CreateMobileCompatibilityPolicy(ctx context.Context, arg CreateMobileCompatibilityPolicyParams) (MobileCompatibilityPolicy, error) {
	return scanMobileCompatibilityPolicy(queryRower(q.db).QueryRow(ctx, `
		INSERT INTO mobile_compatibility_policy (
		  policy_id, app, platform, environment, min_supported_native_version,
		  recommended_native_version, min_supported_runtime_version, min_supported_api_client_version,
		  grace_period_days, grace_started_at, store_url, release_notes_url, decision_mode,
		  status, reason, approved_by_actor_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING policy_id::text, app, platform, environment, min_supported_native_version,
		          recommended_native_version, min_supported_runtime_version, min_supported_api_client_version,
		          grace_period_days, grace_started_at, store_url, release_notes_url, decision_mode,
		          status, reason, approved_by_actor_id::text, expected_version, created_at, updated_at
	`, arg.PolicyID, arg.App, arg.Platform, arg.Environment, arg.MinSupportedNativeVersion,
		arg.RecommendedNativeVersion, arg.MinSupportedRuntimeVersion, arg.MinSupportedAPIClientVersion,
		arg.GracePeriodDays, nullTimeArg(arg.GraceStartedAt), arg.StoreURL, arg.ReleaseNotesURL,
		arg.DecisionMode, arg.Status, arg.Reason, nullStringArg(arg.ApprovedByActorID)))
}

type MobileCompatibilityPolicyState struct {
	PolicyID        string
	App             string
	Platform        string
	Environment     string
	Status          string
	DecisionMode    string
	ExpectedVersion int64
	UpdatedAt       time.Time
}

type StageMobileCompatibilityPolicyParams struct {
	PolicyID        string
	ExpectedVersion int64
	Reason          string
}

func (q *Queries) StageMobileCompatibilityPolicy(ctx context.Context, arg StageMobileCompatibilityPolicyParams) (MobileCompatibilityPolicyState, error) {
	return scanMobileCompatibilityPolicyState(queryRower(q.db).QueryRow(ctx, `
		UPDATE mobile_compatibility_policy
		SET status = 'staged',
		    reason = $3,
		    expected_version = expected_version + 1,
		    updated_at = now()
		WHERE policy_id = $1
		  AND expected_version = $2
		RETURNING policy_id::text, app, platform, environment, status, decision_mode, expected_version, updated_at
	`, arg.PolicyID, arg.ExpectedVersion, arg.Reason))
}

type ActivateMobileCompatibilityPolicyParams struct {
	PolicyID          string
	ExpectedVersion   int64
	Reason            string
	ApprovedByActorID string
}

func (q *Queries) ActivateMobileCompatibilityPolicy(ctx context.Context, arg ActivateMobileCompatibilityPolicyParams) (MobileCompatibilityPolicyState, error) {
	return scanMobileCompatibilityPolicyState(queryRower(q.db).QueryRow(ctx, `
		UPDATE mobile_compatibility_policy
		SET status = 'active',
		    reason = $3,
		    approved_by_actor_id = $4,
		    expected_version = expected_version + 1,
		    updated_at = now()
		WHERE policy_id = $1
		  AND expected_version = $2
		RETURNING policy_id::text, app, platform, environment, status, decision_mode, expected_version, updated_at
	`, arg.PolicyID, arg.ExpectedVersion, arg.Reason, arg.ApprovedByActorID))
}

type SupersedeMobileCompatibilityPolicyParams struct {
	PolicyID        string
	ExpectedVersion int64
	Reason          string
}

func (q *Queries) SupersedeMobileCompatibilityPolicy(ctx context.Context, arg SupersedeMobileCompatibilityPolicyParams) (MobileCompatibilityPolicyState, error) {
	return scanMobileCompatibilityPolicyState(queryRower(q.db).QueryRow(ctx, `
		UPDATE mobile_compatibility_policy
		SET status = 'superseded',
		    reason = $3,
		    expected_version = expected_version + 1,
		    updated_at = now()
		WHERE policy_id = $1
		  AND expected_version = $2
		RETURNING policy_id::text, app, platform, environment, status, decision_mode, expected_version, updated_at
	`, arg.PolicyID, arg.ExpectedVersion, arg.Reason))
}

type ListMobileCompatibilityPoliciesParams struct {
	App         string
	Platform    string
	Environment string
	Status      string
}

func (q *Queries) ListMobileCompatibilityPolicies(ctx context.Context, arg ListMobileCompatibilityPoliciesParams) ([]MobileCompatibilityPolicy, error) {
	rows, err := queryer(q.db).Query(ctx, `
		SELECT policy_id::text, app, platform, environment, min_supported_native_version,
		       recommended_native_version, min_supported_runtime_version, min_supported_api_client_version,
		       grace_period_days, grace_started_at, store_url, release_notes_url, decision_mode,
		       status, reason, approved_by_actor_id::text, expected_version, created_at, updated_at
		FROM mobile_compatibility_policy
		WHERE ($1 = '' OR app = $1)
		  AND ($2 = '' OR platform = $2)
		  AND ($3 = '' OR environment = $3)
		  AND ($4 = '' OR status = $4)
		ORDER BY app, platform, environment, status, updated_at DESC
	`, arg.App, arg.Platform, arg.Environment, arg.Status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []MobileCompatibilityPolicy{}
	for rows.Next() {
		row, err := scanMobileCompatibilityPolicy(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func scanMobileCompatibilityPolicy(row scanner) (MobileCompatibilityPolicy, error) {
	var policy MobileCompatibilityPolicy
	err := row.Scan(
		&policy.PolicyID,
		&policy.App,
		&policy.Platform,
		&policy.Environment,
		&policy.MinSupportedNativeVersion,
		&policy.RecommendedNativeVersion,
		&policy.MinSupportedRuntimeVersion,
		&policy.MinSupportedAPIClientVersion,
		&policy.GracePeriodDays,
		&policy.GraceStartedAt,
		&policy.StoreURL,
		&policy.ReleaseNotesURL,
		&policy.DecisionMode,
		&policy.Status,
		&policy.Reason,
		&policy.ApprovedByActorID,
		&policy.ExpectedVersion,
		&policy.CreatedAt,
		&policy.UpdatedAt,
	)
	return policy, err
}

func scanMobileCompatibilityPolicyState(row scanner) (MobileCompatibilityPolicyState, error) {
	var policy MobileCompatibilityPolicyState
	err := row.Scan(
		&policy.PolicyID,
		&policy.App,
		&policy.Platform,
		&policy.Environment,
		&policy.Status,
		&policy.DecisionMode,
		&policy.ExpectedVersion,
		&policy.UpdatedAt,
	)
	return policy, err
}

type InsertCompatibilityObservationParams struct {
	BucketStart                   time.Time
	BucketDurationMinutes         int32
	App                           sql.NullString
	Platform                      sql.NullString
	NativeVersion                 sql.NullString
	RuntimeVersion                sql.NullString
	APIClientVersion              sql.NullString
	RoutePattern                  string
	Method                        string
	Decision                      string
	CohortType                    string
	RequestCount                  int64
	UnsupportedRequestCount       int64
	DistinctInstallHLL            []byte
	DistinctInstallHLLCardinality int64
	DistinctInstallCountRounded   sql.NullInt64
	PrivacyThresholdMet           bool
	SourceWindowStart             time.Time
	SourceWindowEnd               time.Time
}

func (q *Queries) InsertCompatibilityObservation(ctx context.Context, arg InsertCompatibilityObservationParams) error {
	_, err := execer(q.db).Exec(ctx, `
		INSERT INTO api_compatibility_observation (
		  bucket_start, bucket_duration_minutes, app, platform, native_version, runtime_version,
		  api_client_version, route_pattern, method, decision, cohort_type, request_count,
		  unsupported_request_count, distinct_install_hll, distinct_install_hll_cardinality,
		  distinct_install_count_rounded, privacy_threshold_met, source_window_start, source_window_end
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)
	`, arg.BucketStart, arg.BucketDurationMinutes, nullStringArg(arg.App), nullStringArg(arg.Platform),
		nullStringArg(arg.NativeVersion), nullStringArg(arg.RuntimeVersion), nullStringArg(arg.APIClientVersion),
		arg.RoutePattern, arg.Method, arg.Decision, arg.CohortType, arg.RequestCount, arg.UnsupportedRequestCount,
		arg.DistinctInstallHLL, arg.DistinctInstallHLLCardinality,
		nullInt64Arg(arg.DistinctInstallCountRounded), arg.PrivacyThresholdMet,
		arg.SourceWindowStart, arg.SourceWindowEnd)
	return err
}

type CompleteUTCObservationWindow struct {
	RoutePattern                  string
	Method                        string
	App                           sql.NullString
	Platform                      sql.NullString
	NativeVersion                 sql.NullString
	APIClientVersion              sql.NullString
	CohortType                    string
	SourceWindowStart             time.Time
	SourceWindowEnd               time.Time
	RequestCount                  int64
	UnsupportedRequestCount       int64
	DistinctInstallHLL            []byte
	DistinctInstallHLLCardinality int64
	DistinctInstallCountRounded   sql.NullInt64
	PrivacyThresholdMet           bool
}

type FetchCompleteUTCObservationWindowsParams struct {
	RoutePattern string
	Method       string
	WindowStart  time.Time
	WindowEnd    time.Time
}

func (q *Queries) FetchCompleteUTCObservationWindows(ctx context.Context, arg FetchCompleteUTCObservationWindowsParams) ([]CompleteUTCObservationWindow, error) {
	rows, err := queryer(q.db).Query(ctx, `
		SELECT route_pattern, method, app, platform, native_version, api_client_version, cohort_type,
		       source_window_start, source_window_end, request_count, unsupported_request_count,
		       distinct_install_hll, distinct_install_hll_cardinality,
		       distinct_install_count_rounded, privacy_threshold_met
		FROM api_compatibility_observation
		WHERE route_pattern = $1
		  AND method = $2
		  AND source_window_start >= $3
		  AND source_window_end <= $4
		ORDER BY source_window_start, app, platform, cohort_type
	`, arg.RoutePattern, arg.Method, arg.WindowStart, arg.WindowEnd)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []CompleteUTCObservationWindow{}
	for rows.Next() {
		var row CompleteUTCObservationWindow
		if err := rows.Scan(
			&row.RoutePattern,
			&row.Method,
			&row.App,
			&row.Platform,
			&row.NativeVersion,
			&row.APIClientVersion,
			&row.CohortType,
			&row.SourceWindowStart,
			&row.SourceWindowEnd,
			&row.RequestCount,
			&row.UnsupportedRequestCount,
			&row.DistinctInstallHLL,
			&row.DistinctInstallHLLCardinality,
			&row.DistinctInstallCountRounded,
			&row.PrivacyThresholdMet,
		); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

type EASRolloutRecord struct {
	RolloutID         string
	App               string
	Platform          string
	Channel           string
	RuntimeVersion    string
	NativeVersion     string
	BranchName        string
	EASUpdateGroupID  string
	CommitSHA         string
	CurrentState      string
	CurrentPercentage int32
	ActiveDecisionID  sql.NullString
	ExpectedVersion   int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type CreateEASRolloutRecordParams struct {
	RolloutID         string
	App               string
	Platform          string
	Channel           string
	RuntimeVersion    string
	NativeVersion     string
	BranchName        string
	EASUpdateGroupID  string
	CommitSHA         string
	CurrentState      string
	CurrentPercentage int32
}

func (q *Queries) CreateEASRolloutRecord(ctx context.Context, arg CreateEASRolloutRecordParams) (EASRolloutRecord, error) {
	return scanEASRolloutRecord(queryRower(q.db).QueryRow(ctx, `
		INSERT INTO eas_rollout_record (
		  rollout_id, app, platform, channel, runtime_version, native_version,
		  branch_name, eas_update_group_id, commit_sha, current_state, current_percentage
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING rollout_id::text, app, platform, channel, runtime_version, native_version,
		          branch_name, eas_update_group_id, commit_sha, current_state, current_percentage,
		          active_decision_id::text, expected_version, created_at, updated_at
	`, arg.RolloutID, arg.App, arg.Platform, arg.Channel, arg.RuntimeVersion, arg.NativeVersion,
		arg.BranchName, arg.EASUpdateGroupID, arg.CommitSHA, arg.CurrentState, arg.CurrentPercentage))
}

type GetNonTerminalEASRolloutConflictParams struct {
	App            string
	Platform       string
	Channel        string
	RuntimeVersion string
}

func (q *Queries) GetNonTerminalEASRolloutConflict(ctx context.Context, arg GetNonTerminalEASRolloutConflictParams) (EASRolloutRecord, error) {
	return scanEASRolloutRecord(queryRower(q.db).QueryRow(ctx, `
		SELECT rollout_id::text, app, platform, channel, runtime_version, native_version,
		       branch_name, eas_update_group_id, commit_sha, current_state, current_percentage,
		       active_decision_id::text, expected_version, created_at, updated_at
		FROM eas_rollout_record
		WHERE app = $1
		  AND platform = $2
		  AND channel = $3
		  AND runtime_version = $4
		  AND current_state NOT IN ('production_active', 'reverted', 'rolled_back')
		LIMIT 1
	`, arg.App, arg.Platform, arg.Channel, arg.RuntimeVersion))
}

type AppendEASRolloutDecisionParams struct {
	DecisionID               string
	RolloutID                string
	Decision                 string
	FromState                string
	ToState                  string
	FromPercentage           sql.NullInt32
	ToPercentage             sql.NullInt32
	EASUpdateGroupID         string
	RollbackArtifactID       sql.NullString
	Evidence                 []byte
	Reason                   string
	IdempotencyRecordScope   string
	IdempotencyRecordRefHash string
	ApprovedByActorID        string
	AuditEventID             string
}

type EASRolloutDecision struct {
	DecisionID               string
	RolloutID                string
	Decision                 string
	FromState                string
	ToState                  string
	FromPercentage           sql.NullInt32
	ToPercentage             sql.NullInt32
	EASUpdateGroupID         string
	RollbackArtifactID       sql.NullString
	Evidence                 []byte
	Reason                   string
	IdempotencyRecordScope   string
	IdempotencyRecordRefHash string
	ApprovedByActorID        string
	AuditEventID             string
	CreatedAt                time.Time
}

func (q *Queries) AppendEASRolloutDecision(ctx context.Context, arg AppendEASRolloutDecisionParams) (EASRolloutDecision, error) {
	return scanEASRolloutDecision(queryRower(q.db).QueryRow(ctx, `
		INSERT INTO eas_rollout_decision (
		  decision_id, rollout_id, decision, from_state, to_state, from_percentage, to_percentage,
		  eas_update_group_id, rollback_artifact_id, evidence, reason, idempotency_record_scope,
		  idempotency_record_ref_hash, approved_by_actor_id, audit_event_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10::jsonb, $11, $12, $13, $14, $15)
		RETURNING decision_id::text, rollout_id::text, decision, from_state, to_state, from_percentage, to_percentage,
		          eas_update_group_id, rollback_artifact_id, evidence, reason, idempotency_record_scope,
		          idempotency_record_ref_hash, approved_by_actor_id::text, audit_event_id::text, created_at
	`, arg.DecisionID, arg.RolloutID, arg.Decision, arg.FromState, arg.ToState,
		nullInt32Arg(arg.FromPercentage), nullInt32Arg(arg.ToPercentage), arg.EASUpdateGroupID,
		nullStringArg(arg.RollbackArtifactID), jsonArg(arg.Evidence), arg.Reason,
		arg.IdempotencyRecordScope, arg.IdempotencyRecordRefHash, arg.ApprovedByActorID,
		arg.AuditEventID))
}

type UpdateEASRolloutActiveDecisionParams struct {
	RolloutID       string
	ExpectedVersion int64
	ToState         string
	ToPercentage    int32
	DecisionID      string
}

func (q *Queries) UpdateEASRolloutActiveDecision(ctx context.Context, arg UpdateEASRolloutActiveDecisionParams) (EASRolloutRecord, error) {
	return scanEASRolloutRecord(queryRower(q.db).QueryRow(ctx, `
		UPDATE eas_rollout_record
		SET current_state = decision.to_state,
		    current_percentage = COALESCE(decision.to_percentage, eas_rollout_record.current_percentage),
		    active_decision_id = decision.decision_id,
		    expected_version = expected_version + 1,
		    updated_at = now()
		FROM eas_rollout_decision AS decision
		WHERE eas_rollout_record.rollout_id = $1
		  AND expected_version = $2
		  AND decision.rollout_id = eas_rollout_record.rollout_id
		  AND decision.decision_id = $5
		  AND decision.audit_event_id IS NOT NULL
		  AND decision.to_state = $3
		  AND (
		    decision.to_percentage = $4
		    OR (decision.to_percentage IS NULL AND eas_rollout_record.current_percentage = $4)
		  )
		RETURNING eas_rollout_record.rollout_id::text, app, platform, channel, runtime_version, native_version,
		          branch_name, eas_rollout_record.eas_update_group_id, commit_sha, current_state, current_percentage,
		          active_decision_id::text, expected_version, eas_rollout_record.created_at, updated_at
	`, arg.RolloutID, arg.ExpectedVersion, arg.ToState, arg.ToPercentage, arg.DecisionID))
}

type EASRolloutMonitorTarget struct {
	RolloutID      string
	App            string
	Platform       string
	Channel        string
	RuntimeVersion string
}

func (q *Queries) ListActiveEASRolloutMonitorTargets(ctx context.Context) ([]EASRolloutMonitorTarget, error) {
	rows, err := queryer(q.db).Query(ctx, `
		SELECT rollout_id::text, app, platform, channel, runtime_version
		FROM eas_rollout_record
		WHERE current_state IN ('production_rollout_started', 'production_rollout_increased', 'frozen')
		ORDER BY app, platform, channel, runtime_version, rollout_id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []EASRolloutMonitorTarget{}
	for rows.Next() {
		var target EASRolloutMonitorTarget
		if err := rows.Scan(&target.RolloutID, &target.App, &target.Platform, &target.Channel, &target.RuntimeVersion); err != nil {
			return nil, err
		}
		result = append(result, target)
	}
	return result, rows.Err()
}

type InsertEASRolloutMonitorEvidenceParams struct {
	IdempotencyKey                        string
	RolloutID                             string
	App                                   string
	Platform                              string
	Channel                               string
	RuntimeVersion                        string
	WindowStart                           time.Time
	WindowEnd                             time.Time
	CrashFreeSessionsPercent              float64
	APIErrorRatePercent                   float64
	VersionPolicyErrorRatePercent         float64
	UpdateFailureRatePercent              float64
	SupportSpikeCount                     int32
	MinimumCrashFreeSessionsPercent       float64
	MaximumAPIErrorRatePercent            float64
	MaximumVersionPolicyErrorRatePercent  float64
	MaximumUpdateFailureRatePercent       float64
	MaximumSupportSpikeCount              int32
	CanIncrease                           bool
	BlockReasons                          []string
	ConsecutiveBreachDurationMilliseconds int64
	AlertReleaseThresholdExceeded         bool
	IdempotencyScope                      string
}

func (q *Queries) InsertEASRolloutMonitorEvidence(ctx context.Context, arg InsertEASRolloutMonitorEvidenceParams) error {
	_, err := execer(q.db).Exec(ctx, `
		INSERT INTO eas_rollout_monitor_evidence (
		  idempotency_key, rollout_id, app, platform, channel, runtime_version,
		  window_start, window_end, crash_free_sessions_percent, api_error_rate_percent,
		  version_policy_error_rate_percent, update_failure_rate_percent, support_spike_count,
		  minimum_crash_free_sessions_percent, maximum_api_error_rate_percent,
		  maximum_version_policy_error_rate_percent, maximum_update_failure_rate_percent,
		  maximum_support_spike_count, can_increase, block_reasons,
		  consecutive_breach_duration_ms, alert_release_threshold_exceeded, idempotency_scope
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23)
	`, arg.IdempotencyKey, arg.RolloutID, arg.App, arg.Platform, arg.Channel, arg.RuntimeVersion,
		arg.WindowStart, arg.WindowEnd, arg.CrashFreeSessionsPercent, arg.APIErrorRatePercent,
		arg.VersionPolicyErrorRatePercent, arg.UpdateFailureRatePercent, arg.SupportSpikeCount,
		arg.MinimumCrashFreeSessionsPercent, arg.MaximumAPIErrorRatePercent,
		arg.MaximumVersionPolicyErrorRatePercent, arg.MaximumUpdateFailureRatePercent,
		arg.MaximumSupportSpikeCount, arg.CanIncrease, arg.BlockReasons,
		arg.ConsecutiveBreachDurationMilliseconds, arg.AlertReleaseThresholdExceeded, arg.IdempotencyScope)
	return err
}

type GetEASRolloutPreviousBreachDurationParams struct {
	RolloutID   string
	WindowStart time.Time
}

func (q *Queries) GetEASRolloutPreviousBreachDuration(ctx context.Context, arg GetEASRolloutPreviousBreachDurationParams) (int64, error) {
	var durationMilliseconds int64
	err := queryRower(q.db).QueryRow(ctx, `
		SELECT COALESCE((
		  SELECT consecutive_breach_duration_ms
		  FROM eas_rollout_monitor_evidence
		  WHERE rollout_id = $1
		    AND window_end = $2
		    AND can_increase = false
		  ORDER BY window_start DESC
		  LIMIT 1
		), 0)::bigint
	`, arg.RolloutID, arg.WindowStart).Scan(&durationMilliseconds)
	return durationMilliseconds, err
}

func scanEASRolloutRecord(row scanner) (EASRolloutRecord, error) {
	var record EASRolloutRecord
	err := row.Scan(
		&record.RolloutID,
		&record.App,
		&record.Platform,
		&record.Channel,
		&record.RuntimeVersion,
		&record.NativeVersion,
		&record.BranchName,
		&record.EASUpdateGroupID,
		&record.CommitSHA,
		&record.CurrentState,
		&record.CurrentPercentage,
		&record.ActiveDecisionID,
		&record.ExpectedVersion,
		&record.CreatedAt,
		&record.UpdatedAt,
	)
	return record, err
}

func scanEASRolloutDecision(row scanner) (EASRolloutDecision, error) {
	var decision EASRolloutDecision
	err := row.Scan(
		&decision.DecisionID,
		&decision.RolloutID,
		&decision.Decision,
		&decision.FromState,
		&decision.ToState,
		&decision.FromPercentage,
		&decision.ToPercentage,
		&decision.EASUpdateGroupID,
		&decision.RollbackArtifactID,
		&decision.Evidence,
		&decision.Reason,
		&decision.IdempotencyRecordScope,
		&decision.IdempotencyRecordRefHash,
		&decision.ApprovedByActorID,
		&decision.AuditEventID,
		&decision.CreatedAt,
	)
	return decision, err
}

type APIVersionEmergencyException struct {
	EmergencyExceptionID          string
	IncidentID                    string
	Scope                         string
	RouteVersionID                sql.NullString
	PolicyID                      sql.NullString
	RolloutID                     sql.NullString
	ReasonCode                    string
	UserImpactNote                string
	SupportNote                   string
	FallbackPlan                  string
	ApprovedByActorID             string
	SecuritySREApprovedByActorID  string
	PostIncidentReviewDueAt       time.Time
	PostIncidentReviewCompletedAt sql.NullTime
	Status                        string
	CreatedAt                     time.Time
	UpdatedAt                     time.Time
}

type CreateAPIVersionEmergencyExceptionParams struct {
	EmergencyExceptionID         string
	IncidentID                   string
	Scope                        string
	RouteVersionID               sql.NullString
	PolicyID                     sql.NullString
	RolloutID                    sql.NullString
	ReasonCode                   string
	UserImpactNote               string
	SupportNote                  string
	FallbackPlan                 string
	ApprovedByActorID            string
	SecuritySREApprovedByActorID string
	PostIncidentReviewDueAt      time.Time
}

func (q *Queries) CreateAPIVersionEmergencyException(ctx context.Context, arg CreateAPIVersionEmergencyExceptionParams) (APIVersionEmergencyException, error) {
	return scanAPIVersionEmergencyException(queryRower(q.db).QueryRow(ctx, `
		INSERT INTO api_version_emergency_exception (
		  emergency_exception_id, incident_id, scope, route_version_id, policy_id, rollout_id,
		  reason_code, user_impact_note, support_note, fallback_plan, approved_by_actor_id,
		  security_sre_approved_by_actor_id, post_incident_review_due_at, status
		)
		VALUES ($1, $2, $3, $4::uuid, $5::uuid, $6::uuid, $7, $8, $9, $10, $11, $12, $13, 'open')
		RETURNING emergency_exception_id::text, incident_id, scope, route_version_id::text, policy_id::text, rollout_id::text,
		          reason_code, user_impact_note, support_note, fallback_plan, approved_by_actor_id::text,
		          security_sre_approved_by_actor_id::text, post_incident_review_due_at,
		          post_incident_review_completed_at, status, created_at, updated_at
	`, arg.EmergencyExceptionID, arg.IncidentID, arg.Scope, nullStringArg(arg.RouteVersionID),
		nullStringArg(arg.PolicyID), nullStringArg(arg.RolloutID), arg.ReasonCode, arg.UserImpactNote,
		arg.SupportNote, arg.FallbackPlan, arg.ApprovedByActorID, arg.SecuritySREApprovedByActorID,
		arg.PostIncidentReviewDueAt))
}

type CloseAPIVersionEmergencyExceptionParams struct {
	EmergencyExceptionID          string
	PostIncidentReviewCompletedAt time.Time
}

func (q *Queries) CloseAPIVersionEmergencyException(ctx context.Context, arg CloseAPIVersionEmergencyExceptionParams) (APIVersionEmergencyException, error) {
	return scanAPIVersionEmergencyException(queryRower(q.db).QueryRow(ctx, `
		UPDATE api_version_emergency_exception
		SET status = 'closed',
		    post_incident_review_completed_at = $2,
		    updated_at = now()
		WHERE emergency_exception_id = $1
		  AND status IN ('open', 'review_due')
		RETURNING emergency_exception_id::text, incident_id, scope, route_version_id::text, policy_id::text, rollout_id::text,
		          reason_code, user_impact_note, support_note, fallback_plan, approved_by_actor_id::text,
		          security_sre_approved_by_actor_id::text, post_incident_review_due_at,
		          post_incident_review_completed_at, status, created_at, updated_at
	`, arg.EmergencyExceptionID, arg.PostIncidentReviewCompletedAt))
}

func scanAPIVersionEmergencyException(row scanner) (APIVersionEmergencyException, error) {
	var exception APIVersionEmergencyException
	err := row.Scan(
		&exception.EmergencyExceptionID,
		&exception.IncidentID,
		&exception.Scope,
		&exception.RouteVersionID,
		&exception.PolicyID,
		&exception.RolloutID,
		&exception.ReasonCode,
		&exception.UserImpactNote,
		&exception.SupportNote,
		&exception.FallbackPlan,
		&exception.ApprovedByActorID,
		&exception.SecuritySREApprovedByActorID,
		&exception.PostIncidentReviewDueAt,
		&exception.PostIncidentReviewCompletedAt,
		&exception.Status,
		&exception.CreatedAt,
		&exception.UpdatedAt,
	)
	return exception, err
}

func jsonArg(value []byte) string {
	if len(value) == 0 {
		return "{}"
	}
	return string(value)
}

func nullStringArg(value sql.NullString) any {
	if !value.Valid {
		return nil
	}
	return value.String
}

func nullTimeArg(value sql.NullTime) any {
	if !value.Valid {
		return nil
	}
	return value.Time
}

func nullInt32Arg(value sql.NullInt32) any {
	if !value.Valid {
		return nil
	}
	return value.Int32
}

func nullInt64Arg(value sql.NullInt64) any {
	if !value.Valid {
		return nil
	}
	return value.Int64
}
