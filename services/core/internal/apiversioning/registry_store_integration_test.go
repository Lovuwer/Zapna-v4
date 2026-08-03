package apiversioning

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestRegistryStoreMigrationSeedsAndConstraints(t *testing.T) {
	ctx, store, pool := registryStoreForTest(t)

	namespaces, err := store.ListNamespaces(ctx)
	if err != nil {
		t.Fatalf("ListNamespaces: %v", err)
	}
	for _, required := range CanonicalNamespacePrefixes() {
		if _, ok := namespaces[required]; !ok {
			t.Fatalf("required namespace %q not found in seed rows", required)
		}
	}

	namespace, err := store.FindNamespaceForRoute(ctx, "/v1/mobile/customer/bootstrap")
	if err != nil {
		t.Fatalf("FindNamespaceForRoute: %v", err)
	}
	if namespace.PathPrefix != "/v1/mobile/customer" {
		t.Fatalf("matched namespace = %q", namespace.PathPrefix)
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO api_namespace_registry (
			namespace_id, path_prefix, owner_spec_id, owner_team, surface,
			allowed_callers, allowed_template_values, status, created_by_actor_id
		)
		VALUES (
			'00000000-0000-0000-0000-000005000001', '/v1/op', 'V2-050', 'API Platform', 'operator',
			ARRAY['operator'], '{}'::jsonb, 'active', '00000000-0000-0000-0000-000005000000'
		)
	`)
	if err == nil {
		t.Fatalf("forbidden namespace alias insert succeeded")
	}
}

func TestRegistryStoreRouteConstraintsAndOptimisticLocking(t *testing.T) {
	// This assertion covers the canonical route-exception projection, which is
	// corrected by the repository-head V2-050 migration. The accepted baseline
	// intentionally predates that forward-only correction and still carries the
	// legacy logout kill-switch flag.
	ctx, store, pool := registryStoreHeadForTest(t)

	metaAllowed, err := store.SupportRouteAllows(ctx, "GET", "/v1/_meta/version-policy")
	if err != nil {
		t.Fatalf("SupportRouteAllows meta route: %v", err)
	}
	if !metaAllowed.ForceUpgradeAllowed || !metaAllowed.KillSwitchAllowed {
		t.Fatalf("version-policy support flags = %#v", metaAllowed)
	}

	logoutAllowed, err := store.SupportRouteAllows(ctx, "POST", "/v1/auth/logout")
	if err != nil {
		t.Fatalf("SupportRouteAllows logout: %v", err)
	}
	if !logoutAllowed.ForceUpgradeAllowed || logoutAllowed.KillSwitchAllowed {
		t.Fatalf("logout support flags = %#v", logoutAllowed)
	}

	ns := uniqueNamespaceForTest()
	if err := store.CreateNamespace(ctx, CreateNamespaceParams{
		NamespaceID:           ns.id,
		PathPrefix:            ns.prefix,
		OwnerSpecID:           "V2-050",
		OwnerTeam:             "API Platform",
		Surface:               "meta",
		AllowedCallers:        []string{"ci"},
		AllowedTemplateValues: []byte(`{}`),
		CreatedByActorID:      "00000000-0000-0000-0000-000005000000",
	}); err != nil {
		t.Fatalf("CreateNamespace: %v", err)
	}

	routeID := uuidForTest("00000000-0000-0000-0000-000005", ns.suffix, 2)
	routePattern := ns.prefix + "/status"
	if err := store.RegisterRoute(ctx, RegisterRouteParams{
		RouteVersionID:      routeID,
		NamespaceID:         ns.id,
		RoutePattern:        routePattern,
		Method:              "GET",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		Status:              string(RouteStatusProposed),
		AuthClass:           "public",
		IdempotencyRequired: false,
		ForceUpgradeAllowed: false,
		KillSwitchAllowed:   false,
		MobileImpactMatrix:  []byte(`{}`),
		SunsetGateEvidence:  []byte(`{}`),
	}); err != nil {
		t.Fatalf("RegisterRoute: %v", err)
	}

	activationEvidence := RouteTransitionEvidence{
		NamespaceRowExists:        true,
		OpenAPISchemaExists:       true,
		AuthIdempotencyClassified: true,
		ContractTestsPassed:       true,
	}
	updated, err := store.PatchRouteStatus(ctx, routeID, 1, RouteStatusActive, activationEvidence, time.Now().UTC())
	if err != nil {
		t.Fatalf("PatchRouteStatus: %v", err)
	}
	if updated.ExpectedVersion != 2 {
		t.Fatalf("expected version after update = %d", updated.ExpectedVersion)
	}

	if _, err := store.PatchRouteStatus(ctx, routeID, 1, RouteStatusActive, activationEvidence, time.Now().UTC()); !errors.Is(err, ErrExpectedVersionConflict) {
		t.Fatalf("stale expected_version error = %v, want %v", err, ErrExpectedVersionConflict)
	}

	if _, err := store.PatchRouteStatus(ctx, routeID, 2, RouteStatusArchived, RouteTransitionEvidence{}, time.Now().UTC()); !errors.Is(err, ErrInvalidRouteLifecycleTransition) {
		t.Fatalf("forbidden lifecycle transition error = %v, want %v", err, ErrInvalidRouteLifecycleTransition)
	}

	deprecatedAt := time.Now().UTC().Add(-time.Hour)
	deprecated, err := store.PatchRouteStatus(ctx, routeID, 2, RouteStatusDeprecated, RouteTransitionEvidence{
		ReplacementRoute:     ns.prefix + "/v2-status",
		MigrationDocURL:      "https://docs.zapna.test/v2-050/status-migration",
		MobileImpactAnalyzed: true,
		DeprecatedAt:         &deprecatedAt,
	}, time.Now().UTC())
	if err != nil {
		t.Fatalf("PatchRouteStatus deprecated: %v", err)
	}
	if deprecated.Status != string(RouteStatusDeprecated) || deprecated.ExpectedVersion != 3 {
		t.Fatalf("deprecated route status/version = %s/%d", deprecated.Status, deprecated.ExpectedVersion)
	}
	if !deprecated.DeprecatedAt.Valid {
		t.Fatalf("deprecated route did not return durable deprecated_at")
	}
	if deprecated.ReplacementRoute.String != ns.prefix+"/v2-status" {
		t.Fatalf("replacement route = %q", deprecated.ReplacementRoute.String)
	}
	if deprecated.MigrationDocURL.String != "https://docs.zapna.test/v2-050/status-migration" {
		t.Fatalf("migration doc = %q", deprecated.MigrationDocURL.String)
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO api_route_version (
			route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
			status, auth_class, idempotency_required, mobile_impact_matrix, sunset_gate_evidence
		)
		VALUES ($1, $2, $3, 'GET', 1, '1.0.0', 'proposed', 'public', false, '{}'::jsonb, '{}'::jsonb)
	`, uuidForTest("00000000-0000-0000-0000-000005", ns.suffix, 3), ns.id, ns.prefix+"x/status")
	if err == nil {
		t.Fatalf("route prefix drift insert succeeded")
	}
}

func TestRegistryStoreComputesMobileSupportWindow(t *testing.T) {
	ctx, store, pool := registryStoreForTest(t)

	sequenceBase, supportStartedAt := nextMobileReleaseWindowForTest(t, ctx, pool)
	releases := []MobileReleaseSeed{
		{Sequence: sequenceBase, NativeVersion: releaseSemVer(3, sequenceBase, 0), RuntimeVersion: releaseSemVer(1, sequenceBase, 0), APIClientVersion: "1.1.0", ReleasedAt: supportStartedAt},
		{Sequence: sequenceBase - 1, NativeVersion: releaseSemVer(3, sequenceBase, 9), RuntimeVersion: releaseSemVer(2, sequenceBase, 9), APIClientVersion: "1.2.9", ReleasedAt: supportStartedAt.AddDate(0, 0, 200)},
		{Sequence: sequenceBase + 1, NativeVersion: releaseSemVer(3, sequenceBase, 1), RuntimeVersion: releaseSemVer(2, sequenceBase, 1), APIClientVersion: "1.2.0", ReleasedAt: supportStartedAt.AddDate(0, 0, 220)},
		{Sequence: sequenceBase + 2, NativeVersion: releaseSemVer(3, sequenceBase, 2), RuntimeVersion: releaseSemVer(2, sequenceBase, 2), APIClientVersion: "1.2.1", ReleasedAt: supportStartedAt.AddDate(0, 0, 240)},
	}
	for i, release := range releases {
		if err := store.InsertMobileRelease(ctx, release.toParams(i)); err != nil {
			t.Fatalf("InsertMobileRelease[%d]: %v", i, err)
		}
	}

	cycles, err := store.ListProductionReleaseCycles(ctx, "customer", "android", supportStartedAt)
	if err != nil {
		t.Fatalf("ListProductionReleaseCycles: %v", err)
	}
	supportUntil, ok, err := ComputeAPIClientSupportUntil(cycles, supportStartedAt, "1.2.0", "2.0.0")
	if err != nil {
		t.Fatalf("ComputeAPIClientSupportUntil: %v", err)
	}
	if !ok {
		t.Fatalf("expected two compatible production release cycles")
	}

	want := supportStartedAt.AddDate(0, 0, 254)
	if !supportUntil.Equal(want) {
		t.Fatalf("supportUntil = %s, want %s", supportUntil, want)
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO mobile_app_release (
			release_id, app, platform, native_version, build_number, runtime_version,
			update_channel, api_client_version, eas_build_id, store_release_track, status,
			production_release_sequence, released_at
		)
		VALUES (
			$1, 'customer', 'android', $2, $3, $4,
			'production', '1.2.0', $5, 'production', 'draft',
			$6, $7
		)
	`, uuidForTest("00000000-0000-0000-0000-000008", int64(sequenceBase), 1), releaseSemVer(4, sequenceBase, 0), fmt.Sprintf("draft-%d", sequenceBase), releaseSemVer(4, sequenceBase, 1), fmt.Sprintf("eas-draft-%d", sequenceBase), sequenceBase+20, supportStartedAt)
	if err == nil {
		t.Fatalf("non-production-active release accepted production_release_sequence")
	}
}

func TestRegistryStoreCompatibilityObservationRequiresRegisteredRoute(t *testing.T) {
	ctx, _, pool := registryStoreForTest(t)
	windowStart := time.Date(2026, 6, 14, 0, 0, 0, 0, time.UTC)
	windowEnd := windowStart.Add(24 * time.Hour)
	if _, err := pool.Exec(ctx, `
		DELETE FROM api_compatibility_observation
		WHERE route_pattern IN ('/v1/openapi.json', '/v1/customer/unregistered')
	`); err != nil {
		t.Fatalf("clear observation fixtures: %v", err)
	}

	if _, err := pool.Exec(ctx, `
		INSERT INTO api_compatibility_observation (
			bucket_start, bucket_duration_minutes, route_pattern, method, decision,
			cohort_type, request_count, unsupported_request_count, privacy_threshold_met,
			source_window_start, source_window_end
		)
		VALUES ($1, 1440, '/v1/openapi.json', 'GET', 'allow', 'route_request', 50, 0, false, $1, $2)
	`, windowStart, windowEnd); err != nil {
		t.Fatalf("valid registered observation insert: %v", err)
	}

	if _, err := pool.Exec(ctx, `
		INSERT INTO api_compatibility_observation (
			bucket_start, bucket_duration_minutes, route_pattern, method, decision,
			cohort_type, request_count, unsupported_request_count, privacy_threshold_met,
			source_window_start, source_window_end
		)
		VALUES ($1, 1440, '/v1/customer/unregistered', 'GET', 'allow', 'route_request', 50, 0, false, $1, $2)
	`, windowStart, windowEnd); err == nil {
		t.Fatalf("unregistered route observation insert succeeded")
	}

	partialStart := windowStart.Add(30 * time.Minute)
	partialEnd := partialStart.Add(time.Hour)
	if _, err := pool.Exec(ctx, `
		INSERT INTO api_compatibility_observation (
			bucket_start, bucket_duration_minutes, route_pattern, method, decision,
			cohort_type, request_count, unsupported_request_count, privacy_threshold_met,
			source_window_start, source_window_end
		)
		VALUES ($1, 60, '/v1/openapi.json', 'GET', 'allow', 'route_request', 50, 0, false, $1, $2)
	`, partialStart, partialEnd); err == nil {
		t.Fatalf("misaligned UTC observation window insert succeeded")
	}
}

func TestRegistryStoreCompatibilityObservationRejectsCurrentUTCDate(t *testing.T) {
	ctx, _, pool := registryStoreForTest(t)
	pastStart := time.Date(2026, 6, 14, 0, 0, 0, 0, time.UTC)
	pastEnd := pastStart.Add(24 * time.Hour)
	currentStart := time.Now().UTC().Truncate(24 * time.Hour)
	currentEnd := currentStart.Add(24 * time.Hour)
	if _, err := pool.Exec(ctx, `
		DELETE FROM api_compatibility_observation
		WHERE route_pattern = '/v1/openapi.json'
		  AND method = 'GET'
	`); err != nil {
		t.Fatalf("clear observation fixtures: %v", err)
	}

	if _, err := pool.Exec(ctx, `
		INSERT INTO api_compatibility_observation (
			bucket_start, bucket_duration_minutes, route_pattern, method, decision,
			cohort_type, request_count, unsupported_request_count, privacy_threshold_met,
			source_window_start, source_window_end
		)
		VALUES ($1, 1440, '/v1/openapi.json', 'GET', 'allow', 'route_request', 50, 0, false, $1, $2)
	`, pastStart, pastEnd); err != nil {
		t.Fatalf("insert past complete observation window: %v", err)
	}

	if _, err := pool.Exec(ctx, `
		INSERT INTO api_compatibility_observation (
			bucket_start, bucket_duration_minutes, route_pattern, method, decision,
			cohort_type, request_count, unsupported_request_count, privacy_threshold_met,
			source_window_start, source_window_end
		)
		VALUES ($1, 1440, '/v1/openapi.json', 'GET', 'allow', 'route_request', 60, 0, false, $1, $2)
	`, currentStart, currentEnd); err == nil {
		t.Fatalf("current UTC day observation insert succeeded")
	}

	queries := coredb.New(pool)
	windows, err := queries.FetchCompleteUTCObservationWindows(ctx, coredb.FetchCompleteUTCObservationWindowsParams{
		RoutePattern: "/v1/openapi.json",
		Method:       "GET",
		WindowStart:  pastStart,
		WindowEnd:    currentEnd,
	})
	if err != nil {
		t.Fatalf("FetchCompleteUTCObservationWindows: %v", err)
	}
	if len(windows) != 1 {
		t.Fatalf("complete window count = %d, want 1: %#v", len(windows), windows)
	}
	if !windows[0].SourceWindowStart.Equal(pastStart) {
		t.Fatalf("window start = %s, want past complete UTC day %s", windows[0].SourceWindowStart, pastStart)
	}
}

func TestRegistryStoreEASRolloutDecisionConstraints(t *testing.T) {
	ctx, _, pool := registryStoreForTest(t)
	suffix := time.Now().UnixNano() % 1000000000000
	rolloutA := uuidForTest("00000000-0000-0000-0000-000009", suffix, 1)
	rolloutB := uuidForTest("00000000-0000-0000-0000-000009", suffix, 2)
	decisionA := uuidForTest("00000000-0000-0000-0000-000009", suffix, 3)
	decisionInvalidState := uuidForTest("00000000-0000-0000-0000-000009", suffix, 4)
	decisionMissingPercent := uuidForTest("00000000-0000-0000-0000-000009", suffix, 5)
	decisionUnaudited := uuidForTest("00000000-0000-0000-0000-000009", suffix, 6)
	auditA := uuidForTest("00000000-0000-0000-0000-000009", suffix, 100)
	auditInvalidState := uuidForTest("00000000-0000-0000-0000-000009", suffix, 101)
	auditMissingPercent := uuidForTest("00000000-0000-0000-0000-000009", suffix, 102)

	insertRollout := func(id, runtimeVersion string) {
		t.Helper()
		if _, err := pool.Exec(ctx, `
			INSERT INTO eas_rollout_record (
				rollout_id, app, platform, channel, runtime_version, native_version,
				branch_name, eas_update_group_id, commit_sha, current_state, current_percentage
			)
			VALUES ($1, 'customer', 'android', 'staging', $2, '1.0.0',
				$3, $4, 'abcdef1', 'planned', 0)
		`, id, runtimeVersion, "branch-"+id[len(id)-6:], "eas-"+id[len(id)-6:]); err != nil {
			t.Fatalf("insert rollout %s: %v", id, err)
		}
	}
	insertAudit := func(id string) {
		t.Helper()
		err := coredb.WithPlatformGlobal(ctx, pool, coredb.PlatformContext{
			TenantID:  coredb.PlatformTenantID,
			Action:    "api_version.eas_rollout_decision.test",
			RequestID: id,
			ActorID:   "00000000-0000-0000-0000-000009000000",
		}, func(ctx context.Context, tx coredb.Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO api_audit_log (
					id, tenant_id, request_id, actor_type, actor_id,
					action, decision, retention_class
				)
				VALUES (
					$1, $2, $1, 'service_account', '00000000-0000-0000-0000-000009000000',
					'api_version.eas_rollout_decision', 'allow', 'release'
				)
			`, id, coredb.PlatformTenantID)
			return err
		})
		if err != nil {
			t.Fatalf("insert audit %s: %v", id, err)
		}
	}
	insertRollout(rolloutA, releaseSemVer(5, int32(suffix%1000000), 1))
	insertRollout(rolloutB, releaseSemVer(5, int32(suffix%1000000), 2))
	insertAudit(auditA)
	insertAudit(auditInvalidState)
	insertAudit(auditMissingPercent)

	if _, err := pool.Exec(ctx, `
		INSERT INTO eas_rollout_decision (
			decision_id, rollout_id, decision, from_state, to_state,
			eas_update_group_id, evidence, reason, idempotency_record_scope,
			idempotency_record_ref_hash, approved_by_actor_id, audit_event_id
		)
		VALUES (
			$1, $2, 'publish_staging', 'planned', 'staging_published',
			'eas-group-a', '{"staging_smoke_id":"smoke-a"}'::jsonb, 'staging evidence',
			'eas-rollout', 'hash-a', '00000000-0000-0000-0000-000009000000',
			$3
		)
	`, decisionA, rolloutA, auditA); err != nil {
		t.Fatalf("valid EAS decision insert: %v", err)
	}

	if _, err := pool.Exec(ctx, `
		INSERT INTO eas_rollout_decision (
			decision_id, rollout_id, decision, from_state, to_state,
			eas_update_group_id, evidence, reason, idempotency_record_scope,
			idempotency_record_ref_hash, approved_by_actor_id, audit_event_id
		)
		VALUES (
			$1, $2, 'start_production_rollout', 'planned', 'production_rollout_started',
			'eas-group-b', '{"staging_smoke_id":"smoke-b"}'::jsonb, 'bad state',
			'eas-rollout', 'hash-b', '00000000-0000-0000-0000-000009000000',
			$3
		)
	`, decisionInvalidState, rolloutA, auditInvalidState); err == nil {
		t.Fatalf("invalid EAS rollout transition insert succeeded")
	}

	if _, err := pool.Exec(ctx, `
		INSERT INTO eas_rollout_decision (
			decision_id, rollout_id, decision, from_state, to_state,
			eas_update_group_id, evidence, reason, idempotency_record_scope,
			idempotency_record_ref_hash, approved_by_actor_id, audit_event_id
		)
		VALUES (
			$1, $2, 'increase_rollout', 'production_rollout_started', 'production_rollout_increased',
			'eas-group-c', '{"metrics_window":"window-c"}'::jsonb, 'missing percent',
			'eas-rollout', 'hash-c', '00000000-0000-0000-0000-000009000000',
			$3
		)
	`, decisionMissingPercent, rolloutA, auditMissingPercent); err == nil {
		t.Fatalf("production rollout decision without percentages succeeded")
	}

	if _, err := pool.Exec(ctx, `
		INSERT INTO eas_rollout_decision (
			decision_id, rollout_id, decision, from_state, to_state,
			eas_update_group_id, evidence, reason, idempotency_record_scope,
			idempotency_record_ref_hash, approved_by_actor_id
		)
		VALUES (
			$1, $2, 'publish_staging', 'planned', 'staging_published',
			'eas-group-unaudited', '{"staging_smoke_id":"smoke-unaudited"}'::jsonb, 'missing audit',
			'eas-rollout', 'hash-unaudited', '00000000-0000-0000-0000-000009000000'
		)
	`, decisionUnaudited, rolloutB); err == nil {
		t.Fatalf("unaudited EAS decision insert succeeded")
	}

	if _, err := pool.Exec(ctx, `
		UPDATE eas_rollout_record
		SET active_decision_id = $1
		WHERE rollout_id = $2
	`, decisionA, rolloutB); err == nil {
		t.Fatalf("cross-rollout active_decision_id update succeeded")
	}

	if _, err := pool.Exec(ctx, `
		UPDATE eas_rollout_record
		SET current_state = 'staging_published',
		    current_percentage = 0
		WHERE rollout_id = $1
	`, rolloutA); err == nil {
		t.Fatalf("non-planned rollout state update without active decision succeeded")
	}

	if _, err := pool.Exec(ctx, `
		UPDATE eas_rollout_record
		SET current_state = 'production_active',
		    current_percentage = 100,
		    active_decision_id = $1
		WHERE rollout_id = $2
	`, decisionA, rolloutA); err == nil {
		t.Fatalf("rollout state update mismatching active decision evidence succeeded")
	}

	if _, err := pool.Exec(ctx, `
		UPDATE eas_rollout_record
		SET current_state = 'staging_published',
		    current_percentage = 0,
		    active_decision_id = $1
		WHERE rollout_id = $2
	`, decisionA, rolloutA); err != nil {
		t.Fatalf("valid state-only active decision update failed: %v", err)
	}

	if _, err := pool.Exec(ctx, `
		UPDATE eas_rollout_record
		SET current_percentage = 10
		WHERE rollout_id = $1
	`, rolloutA); err == nil {
		t.Fatalf("rollout percentage update without percentage decision evidence succeeded")
	}
}

func TestRegistryStoreEmergencyExceptionRequiresFiveBusinessDayReview(t *testing.T) {
	ctx, _, pool := registryStoreForTest(t)
	createdAt := time.Date(2026, 6, 13, 9, 0, 0, 0, time.UTC) // Saturday
	validDueAt := time.Date(2026, 6, 19, 9, 0, 0, 0, time.UTC)
	invalidDueAt := time.Date(2026, 6, 20, 9, 0, 0, 0, time.UTC)
	suffix := time.Now().UnixNano() % 1000000000000

	insertException := func(id string, dueAt time.Time) error {
		_, err := pool.Exec(ctx, `
			INSERT INTO api_version_emergency_exception (
				emergency_exception_id, incident_id, scope, reason_code,
				user_impact_note, support_note, fallback_plan, approved_by_actor_id,
				security_sre_approved_by_actor_id, post_incident_review_due_at,
				status, created_at, updated_at
			)
			VALUES (
				$1, 'INC-V2050-TEST', 'telemetry_retention', 'security_required',
				'user impact note', 'support note', 'fallback plan',
				'00000000-0000-0000-0000-000009000000',
				'00000000-0000-0000-0000-000009000001',
				$2, 'open', $3, $3
			)
		`, id, dueAt, createdAt)
		return err
	}

	if err := insertException(uuidForTest("00000000-0000-0000-0000-000010", suffix, 1), validDueAt); err != nil {
		t.Fatalf("valid five-business-day emergency exception insert: %v", err)
	}
	if err := insertException(uuidForTest("00000000-0000-0000-0000-000010", suffix, 2), invalidDueAt); err == nil {
		t.Fatalf("emergency exception beyond five business days succeeded")
	}
}

func TestRegistryStoreEmergencyExceptionScopeReferencesMatchScope(t *testing.T) {
	ctx, _, pool := registryStoreForTest(t)
	suffix := time.Now().UnixNano() % 1000000000000
	policyID := uuidForTest("00000000-0000-0000-0000-000011", suffix, 1)

	if _, err := pool.Exec(ctx, `
		INSERT INTO mobile_compatibility_policy (
			policy_id, app, platform, environment, min_supported_native_version,
			recommended_native_version, min_supported_runtime_version, min_supported_api_client_version,
			store_url, release_notes_url, decision_mode, status, reason
		)
		VALUES (
			$1, 'customer', 'ios', 'staging', '1.0.0',
			'1.0.1', '1.0.0', '1.0.0',
			'https://example.test/store', 'https://example.test/releases',
			'observe', 'draft', 'scope reference regression'
		)
	`, policyID); err != nil {
		t.Fatalf("insert mobile policy for emergency reference regression: %v", err)
	}

	_, err := pool.Exec(ctx, `
		INSERT INTO api_version_emergency_exception (
			emergency_exception_id, incident_id, scope, policy_id, reason_code,
			user_impact_note, support_note, fallback_plan, approved_by_actor_id,
			security_sre_approved_by_actor_id, post_incident_review_due_at,
			status, created_at, updated_at
		)
		VALUES (
			$1, 'INC-V2050-SCOPE', 'route', $2, 'security_required',
			'user impact note', 'support note', 'fallback plan',
			'00000000-0000-0000-0000-000009000000',
			'00000000-0000-0000-0000-000009000001',
			'2026-06-19T09:00:00Z', 'open',
			'2026-06-13T09:00:00Z', '2026-06-13T09:00:00Z'
		)
	`, uuidForTest("00000000-0000-0000-0000-000012", suffix, 1), policyID)
	if err == nil {
		t.Fatalf("route-scoped emergency exception with only policy_id succeeded")
	}
}

func nextMobileReleaseWindowForTest(t *testing.T, ctx context.Context, pool *pgxpool.Pool) (int32, time.Time) {
	t.Helper()

	var sequenceBase int32
	var supportStartedAt time.Time
	if err := pool.QueryRow(ctx, `
		SELECT COALESCE(MAX(production_release_sequence), 0)::int + 10,
		       COALESCE(MAX(released_at), '2026-01-01T00:00:00Z'::timestamptz) + interval '1 day'
		FROM mobile_app_release
		WHERE app = 'customer'
		  AND platform = 'android'
	`).Scan(&sequenceBase, &supportStartedAt); err != nil {
		t.Fatalf("query next mobile release window: %v", err)
	}
	return sequenceBase, supportStartedAt.UTC()
}

func releaseSemVer(major int, sequence int32, patch int) string {
	return fmt.Sprintf("%d.%d.%d", major, sequence, patch)
}

func registryStoreForTest(t *testing.T) (context.Context, *RegistryStore, *pgxpool.Pool) {
	t.Helper()

	ctx := context.Background()
	migrationDir := filepath.Join("..", "..", "migrations")
	pool, cleanup, err := integrationdb.OpenMigrated(ctx, "", migrationDir, "api-versioning")
	if err != nil {
		t.Fatalf("allocate registry store database: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean registry store database: %v", err)
		}
	})

	return ctx, NewRegistryStore(pool), pool
}

func registryStoreHeadForTest(t *testing.T) (context.Context, *RegistryStore, *pgxpool.Pool) {
	t.Helper()

	ctx := context.Background()
	migrationDir := filepath.Join("..", "..", "migrations")
	pool, cleanup, err := integrationdb.OpenMigratedHead(ctx, migrationDir, "api-versioning-head")
	if err != nil {
		t.Fatalf("allocate registry store head database: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean registry store head database: %v", err)
		}
	})

	return ctx, NewRegistryStore(pool), pool
}

type testNamespace struct {
	id     string
	prefix string
	suffix int64
}

func uniqueNamespaceForTest() testNamespace {
	suffix := time.Now().UnixNano() % 1000000000000
	return testNamespace{
		id:     uuidForTest("00000000-0000-0000-0000-000005", suffix, 1),
		prefix: fmt.Sprintf("/v1/test%d", suffix),
		suffix: suffix,
	}
}

func uuidForTest(prefix string, suffix int64, ordinal int64) string {
	return fmt.Sprintf("%s%06d", prefix, (suffix+ordinal)%1000000)
}

type MobileReleaseSeed struct {
	Sequence         int32
	NativeVersion    string
	RuntimeVersion   string
	APIClientVersion string
	ReleasedAt       time.Time
}

func (seed MobileReleaseSeed) toParams(index int) InsertMobileReleaseParams {
	return InsertMobileReleaseParams{
		ReleaseID:                 fmt.Sprintf("00000000-0000-0000-0000-%012x", int64(seed.Sequence)*10+int64(index)),
		App:                       "customer",
		Platform:                  "android",
		NativeVersion:             seed.NativeVersion,
		BuildNumber:               fmt.Sprintf("%d", seed.Sequence),
		RuntimeVersion:            seed.RuntimeVersion,
		UpdateChannel:             "production",
		APIClientVersion:          seed.APIClientVersion,
		EASBuildID:                fmt.Sprintf("eas-build-%d", seed.Sequence),
		StoreReleaseTrack:         "production",
		Status:                    "production_active",
		ProductionReleaseSequence: seed.Sequence,
		ProductionActivatedAt:     seed.ReleasedAt,
		ReleasedAt:                seed.ReleasedAt,
	}
}
