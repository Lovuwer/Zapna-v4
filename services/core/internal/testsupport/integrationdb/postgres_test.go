//go:build integration

package integrationdb

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestOpenMigratedAllocatesDedicatedPublicDatabase(t *testing.T) {
	if os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL") == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pool, cleanup, err := OpenMigrated(ctx, "", migrationDirectory, "allocator")
	if err != nil {
		t.Fatal(err)
	}
	cleaned := false
	t.Cleanup(func() {
		if !cleaned {
			_ = cleanup(context.Background())
		}
	})
	var databaseName, sessionUser, currentUser, databaseOwner, schemaOwner string
	var superuser, bypassRLS bool
	if err := pool.QueryRow(ctx, `
		SELECT pg_catalog.current_database(), session_user, current_user,
			role.rolsuper, role.rolbypassrls, database_owner.rolname, schema_owner.rolname
		FROM pg_catalog.pg_roles AS role
		JOIN pg_catalog.pg_database AS database ON database.datname = pg_catalog.current_database()
		JOIN pg_catalog.pg_roles AS database_owner ON database_owner.oid = database.datdba
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.nspname = 'public'
		JOIN pg_catalog.pg_roles AS schema_owner ON schema_owner.oid = namespace.nspowner
		WHERE role.rolname = current_user
	`).Scan(&databaseName, &sessionUser, &currentUser, &superuser, &bypassRLS, &databaseOwner, &schemaOwner); err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^zapna_it_[a-f0-9]{32}$`).MatchString(databaseName) || sessionUser != currentUser || superuser || bypassRLS || databaseOwner != "zapna_core_owner" || schemaOwner != "zapna_core_owner" {
		t.Fatalf("allocated database authority contract drifted")
	}
	var migrationHead int64
	if err := pool.QueryRow(ctx, `
		SELECT max(version_id)
		FROM goose_db_version
		WHERE is_applied
	`).Scan(&migrationHead); err != nil {
		t.Fatal(err)
	}
	if migrationHead != baselineVersion {
		t.Fatalf("OpenMigrated head = %d, want accepted baseline %d", migrationHead, baselineVersion)
	}
	if err := cleanup(ctx); err != nil {
		t.Fatal(err)
	}
	cleaned = true
}

func TestOpenMigratedHeadAppliesRepositoryHeadAndCleansUniqueFixture(t *testing.T) {
	clusterURL := os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")
	if clusterURL == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pool, cleanup, err := OpenMigratedHead(ctx, migrationDirectory, "head-allocator")
	if err != nil {
		t.Fatal(err)
	}
	cleaned := false
	t.Cleanup(func() {
		if !cleaned {
			_ = cleanup(context.Background())
		}
	})

	var databaseName, applicationRole string
	var migrationHead int64
	if err := pool.QueryRow(ctx, `
		SELECT pg_catalog.current_database(), current_user,
			(SELECT max(version_id) FROM goose_db_version WHERE is_applied)
	`).Scan(&databaseName, &applicationRole, &migrationHead); err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^zapna_it_[a-f0-9]{32}$`).MatchString(databaseName) ||
		!regexp.MustCompile(`^zapna_it_app_[a-f0-9]{24}$`).MatchString(applicationRole) {
		t.Fatalf("head fixture database=%q application role=%q", databaseName, applicationRole)
	}
	expectedHead := repositoryMigrationHead(t, migrationDirectory)
	if migrationHead != expectedHead {
		t.Fatalf("OpenMigratedHead head = %d, want %d", migrationHead, expectedHead)
	}
	assertV2026HeadAuthority(t, ctx, pool, applicationRole)
	assertMigratedHeadRuntimeRelationOwners(t, ctx, pool, applicationRole)

	if err := cleanup(ctx); err != nil {
		t.Fatal(err)
	}
	cleaned = true

	admin, err := pgx.Connect(ctx, clusterURL)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(ctx) //nolint:errcheck -- assertion failures remain authoritative
	var databaseExists, applicationRoleExists, postgresDatabaseExists, runtimeRoleExists bool
	if err := admin.QueryRow(ctx, `
		SELECT
			EXISTS (SELECT 1 FROM pg_catalog.pg_database WHERE datname = $1),
			EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = $2),
			EXISTS (SELECT 1 FROM pg_catalog.pg_database WHERE datname = 'postgres'),
			EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_runtime')
	`, databaseName, applicationRole).Scan(
		&databaseExists,
		&applicationRoleExists,
		&postgresDatabaseExists,
		&runtimeRoleExists,
	); err != nil {
		t.Fatal(err)
	}
	if databaseExists || applicationRoleExists || !postgresDatabaseExists || !runtimeRoleExists {
		t.Fatalf(
			"cleanup database=%t role=%t postgres=%t runtime=%t",
			databaseExists,
			applicationRoleExists,
			postgresDatabaseExists,
			runtimeRoleExists,
		)
	}
}

func assertMigratedHeadRuntimeRelationOwners(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	applicationRole string,
) {
	t.Helper()
	var sessionUser, currentUser string
	var superuser, bypassRLS, runtimeMember bool
	if err := pool.QueryRow(ctx, `
		SELECT session_user, current_user, role.rolsuper, role.rolbypassrls,
			pg_catalog.pg_has_role(current_user, 'zapna_core_runtime', 'MEMBER')
		FROM pg_catalog.pg_roles AS role
		WHERE role.rolname = current_user
	`).Scan(
		&sessionUser,
		&currentUser,
		&superuser,
		&bypassRLS,
		&runtimeMember,
	); err != nil {
		t.Fatalf("inspect migrated-head runtime identity: %v", err)
	}
	if sessionUser != applicationRole || currentUser != applicationRole ||
		superuser || bypassRLS || !runtimeMember {
		t.Fatalf(
			"migrated-head runtime session=%s current=%s superuser=%t bypass_rls=%t runtime_member=%t",
			sessionUser,
			currentUser,
			superuser,
			bypassRLS,
			runtimeMember,
		)
	}
	for _, relation := range []string{
		"outlet",
		"commerce_configuration_revision",
	} {
		var relationOwner string
		if err := pool.QueryRow(ctx, `
			SELECT pg_catalog.pg_get_userbyid(class.relowner)
			FROM pg_catalog.pg_class AS class
			WHERE class.oid = pg_catalog.to_regclass($1)
		`, "public."+relation).Scan(&relationOwner); err != nil {
			t.Fatalf("inspect migrated-head %s owner: %v", relation, err)
		}
		if relationOwner != "zapna_core_owner" || relationOwner == currentUser {
			t.Fatalf(
				"migrated-head %s owner = %s for runtime user %s",
				relation,
				relationOwner,
				currentUser,
			)
		}
	}
}

func assertV2026HeadAuthority(t *testing.T, ctx context.Context, pool *pgxpool.Pool, applicationRole string) {
	t.Helper()
	var owner string
	var rlsEnabled, rlsForced, exactColumnACL bool
	var relationACLCount, policyCount, registryRows int
	var policyName, policyCommand, policyUsing, policyCheck string
	var policyPermissive, policyOwnerOnly bool
	if err := pool.QueryRow(ctx, `
		SELECT pg_catalog.pg_get_userbyid(class.relowner),
			class.relrowsecurity,
			class.relforcerowsecurity,
			(
				SELECT pg_catalog.count(*)
				FROM pg_catalog.aclexplode(COALESCE(class.relacl, pg_catalog.acldefault('r', class.relowner))) AS acl
				WHERE acl.grantee <> class.relowner
			),
			(
				SELECT pg_catalog.count(*)
				FROM pg_catalog.pg_policy AS policy
				WHERE policy.polrelid = class.oid
			),
			(
				SELECT policy.polname
				FROM pg_catalog.pg_policy AS policy
				WHERE policy.polrelid = class.oid
			),
			(
				SELECT policy.polcmd
				FROM pg_catalog.pg_policy AS policy
				WHERE policy.polrelid = class.oid
			),
			(
				SELECT policy.polpermissive
				FROM pg_catalog.pg_policy AS policy
				WHERE policy.polrelid = class.oid
			),
			(
				SELECT policy.polroles = ARRAY[
					(SELECT role.oid FROM pg_catalog.pg_roles AS role WHERE role.rolname = 'zapna_core_owner')
				]
				FROM pg_catalog.pg_policy AS policy
				WHERE policy.polrelid = class.oid
			),
			(
				SELECT pg_catalog.pg_get_expr(policy.polqual, policy.polrelid)
				FROM pg_catalog.pg_policy AS policy
				WHERE policy.polrelid = class.oid
			),
			(
				SELECT pg_catalog.pg_get_expr(policy.polwithcheck, policy.polrelid)
				FROM pg_catalog.pg_policy AS policy
				WHERE policy.polrelid = class.oid
			),
			(
				WITH expected(privilege, columns) AS (VALUES
					('INSERT', ARRAY[
						'action_key', 'owner_spec_id', 'capability', 'allowed_actor_types',
						'proof_policy', 'ttl_seconds', 'target_binding', 'two_person_policy',
						'route_patterns', 'audit_event', 'enabled', 'enforcement_mode',
						'registry_version'
					]::text[]),
					('UPDATE', ARRAY[
						'owner_spec_id', 'capability', 'allowed_actor_types', 'proof_policy',
						'ttl_seconds', 'target_binding', 'two_person_policy', 'route_patterns',
						'audit_event', 'enabled', 'enforcement_mode', 'registry_version',
						'disabled_at', 'disabled_reason', 'disabled_by_actor_id'
					]::text[]),
					('SELECT', ARRAY[
						'action_key', 'owner_spec_id', 'capability', 'allowed_actor_types',
						'proof_policy', 'ttl_seconds', 'target_binding', 'two_person_policy',
						'route_patterns', 'audit_event', 'enabled', 'enforcement_mode',
						'registry_version'
					]::text[])
				), observed AS (
					SELECT acl.privilege_type AS privilege,
						pg_catalog.array_agg(attribute.attname::text ORDER BY attribute.attname) AS columns,
						pg_catalog.bool_and(
							acl.grantee = (
								SELECT role.oid FROM pg_catalog.pg_roles AS role
								WHERE role.rolname = 'zapna_core_owner'
							)
							AND NOT acl.is_grantable
						) AS safe
					FROM pg_catalog.pg_attribute AS attribute
					CROSS JOIN LATERAL pg_catalog.aclexplode(attribute.attacl) AS acl
					WHERE attribute.attrelid = class.oid
						AND attribute.attnum > 0
						AND NOT attribute.attisdropped
					GROUP BY acl.privilege_type
				)
				SELECT pg_catalog.count(*) = 3
					AND pg_catalog.bool_and(observed.columns = (
						SELECT pg_catalog.array_agg(expected_column.column_name ORDER BY expected_column.column_name)
						FROM pg_catalog.unnest(expected.columns) AS expected_column(column_name)
					))
					AND pg_catalog.bool_and(observed.safe)
					AND NOT EXISTS (
						SELECT 1
						FROM observed AS unmanaged
						LEFT JOIN expected AS allowed USING (privilege)
						WHERE allowed.privilege IS NULL
					)
				FROM observed
				JOIN expected USING (privilege)
			),
			(
				SELECT pg_catalog.count(*)
				FROM public.auth_step_up_action AS action
				WHERE action.action_key = ANY($1::text[])
					AND NOT action.enabled
					AND action.enforcement_mode = 'shadow'
					AND action.registry_version = 1
			)
		FROM pg_catalog.pg_class AS class
		WHERE class.oid = 'public.auth_step_up_action'::pg_catalog.regclass
	`, `{catalog_import_apply,catalog_import_approve,catalog_import_repair,commercial_configuration_activate,mapping_profile_activate,mapping_profile_revoke}`).Scan(
		&owner,
		&rlsEnabled,
		&rlsForced,
		&relationACLCount,
		&policyCount,
		&policyName,
		&policyCommand,
		&policyPermissive,
		&policyOwnerOnly,
		&policyUsing,
		&policyCheck,
		&exactColumnACL,
		&registryRows,
	); err != nil {
		t.Fatal(err)
	}
	keys := []string{
		"catalog_import_apply",
		"catalog_import_approve",
		"catalog_import_repair",
		"commercial_configuration_activate",
		"mapping_profile_activate",
		"mapping_profile_revoke",
	}
	quotedKeys := make([]string, len(keys))
	for index, key := range keys {
		quotedKeys[index] = "'" + key + "'::text"
	}
	expectedPredicate := "(action_key = ANY (ARRAY[" + strings.Join(quotedKeys, ", ") + "]))"
	if owner != applicationRole || !rlsEnabled || rlsForced || relationACLCount != 0 ||
		policyCount != 1 ||
		policyName != "auth_step_up_action_v2026_import_control_room_owner" ||
		policyCommand != "*" || !policyPermissive || !policyOwnerOnly ||
		policyUsing != expectedPredicate || policyCheck != expectedPredicate ||
		!exactColumnACL || registryRows != len(keys) {
		t.Fatalf("V2-026 repository-head authority contract drifted")
	}
}

func TestOpenMigratedStagedSeedsAtBaselineAppliesHeadOnceAndCleans(t *testing.T) {
	clusterURL := os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")
	if clusterURL == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	fixture, cleanup, err := OpenMigratedStaged(ctx, migrationDirectory, "staged-head")
	if err != nil {
		t.Fatal(err)
	}
	cleaned := false
	t.Cleanup(func() {
		if !cleaned {
			_ = cleanup(context.Background())
		}
	})

	const tenantID = "10000000-0000-4000-8000-000000000004"
	const storeID = "20000000-0000-4000-8000-000000000004"
	var databaseName, applicationRole string
	var migrationHead int64
	var superuser, bypassRLS bool
	if err := fixture.Runtime.QueryRow(ctx, `
		SELECT pg_catalog.current_database(), current_user, role.rolsuper, role.rolbypassrls,
			(SELECT max(version_id) FROM goose_db_version WHERE is_applied)
		FROM pg_catalog.pg_roles AS role
		WHERE role.rolname = current_user
	`).Scan(&databaseName, &applicationRole, &superuser, &bypassRLS, &migrationHead); err != nil {
		t.Fatal(err)
	}
	if superuser || bypassRLS || migrationHead != baselineVersion {
		t.Fatalf(
			"staged runtime superuser=%t bypass_rls=%t head=%d",
			superuser,
			bypassRLS,
			migrationHead,
		)
	}
	tx, err := fixture.Runtime.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenantID); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO store (tenant_id, store_id, name, status)
		VALUES ($1::uuid, $2::uuid, 'staged migration fixture', 'active')
	`, tenantID, storeID); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	results := make(chan error, 2)
	for range 2 {
		go func() {
			results <- fixture.ApplyRepositoryHead(ctx)
		}()
	}
	var applied, rejected int
	for range 2 {
		switch err := <-results; {
		case err == nil:
			applied++
		case errors.Is(err, ErrStagedMigrationAlreadyApplied):
			rejected++
		default:
			t.Fatalf("apply staged repository head: %v", err)
		}
	}
	if applied != 1 || rejected != 1 {
		t.Fatalf("staged apply results applied=%d rejected=%d", applied, rejected)
	}
	expectedHead := repositoryMigrationHead(t, migrationDirectory)
	if err := fixture.Runtime.QueryRow(ctx, `
		SELECT max(version_id)
		FROM goose_db_version
		WHERE is_applied
	`).Scan(&migrationHead); err != nil {
		t.Fatal(err)
	}
	if migrationHead != expectedHead {
		t.Fatalf("staged migration head = %d, want %d", migrationHead, expectedHead)
	}
	assertV2026HeadAuthority(t, ctx, fixture.Runtime, applicationRole)
	tx, err = fixture.Runtime.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenantID); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	var storeCount int
	if err := tx.QueryRow(ctx, `
		SELECT count(*)
		FROM store
		WHERE tenant_id = $1::uuid AND store_id = $2::uuid
	`, tenantID, storeID).Scan(&storeCount); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if storeCount != 1 {
		t.Fatalf("staged seed count after head apply = %d, want 1", storeCount)
	}

	if err := cleanup(ctx); err != nil {
		t.Fatal(err)
	}
	if err := cleanup(ctx); err != nil {
		t.Fatalf("idempotent staged cleanup: %v", err)
	}
	cleaned = true
	if err := fixture.ApplyRepositoryHead(ctx); !errors.Is(err, ErrStagedMigrationFixtureClosed) {
		t.Fatalf("staged apply after cleanup = %v", err)
	}

	admin, err := pgx.Connect(ctx, clusterURL)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(ctx) //nolint:errcheck -- assertion failures remain authoritative
	var databaseExists, applicationRoleExists, ownerGrantedToMigrator bool
	if err := admin.QueryRow(ctx, `
		SELECT
			EXISTS (SELECT 1 FROM pg_catalog.pg_database WHERE datname = $1),
			EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = $2),
			EXISTS (
				SELECT 1
				FROM pg_catalog.pg_auth_members AS membership
				JOIN pg_catalog.pg_roles AS granted ON granted.oid = membership.roleid
				JOIN pg_catalog.pg_roles AS member ON member.oid = membership.member
				WHERE granted.rolname = 'zapna_core_owner'
				  AND member.rolname = 'zapna_core_migrator'
			)
	`, databaseName, applicationRole).Scan(
		&databaseExists,
		&applicationRoleExists,
		&ownerGrantedToMigrator,
	); err != nil {
		t.Fatal(err)
	}
	if databaseExists || applicationRoleExists || ownerGrantedToMigrator {
		t.Fatalf(
			"staged cleanup database=%t application_role=%t owner_grant=%t",
			databaseExists,
			applicationRoleExists,
			ownerGrantedToMigrator,
		)
	}
	assertCanonicalTestRuntimeMembership(t, ctx, admin)
	clusterConfig, err := pgx.ParseConfig(clusterURL)
	if err != nil {
		t.Fatal(err)
	}
	releaseLease, err := acquireAuthorityFixtureLease(ctx, clusterConfig)
	if err != nil {
		t.Fatalf("acquire released staged fixture lease: %v", err)
	}
	if err := releaseLease(ctx); err != nil {
		t.Fatalf("release staged fixture lease probe: %v", err)
	}
}

func TestV2033PrivilegeFixtureHeadPreservesBaselineAndReachesRepositoryHead(t *testing.T) {
	if os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL") == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	baseline, cleanupBaseline, err := OpenV2033PrivilegeFixture(ctx, migrationDirectory)
	if err != nil {
		t.Fatal(err)
	}
	var gotBaseline int64
	if err := baseline.Fixture.QueryRow(ctx, `SELECT max(version_id) FROM goose_db_version WHERE is_applied`).Scan(&gotBaseline); err != nil {
		t.Fatal(err)
	}
	if gotBaseline != baselineVersion {
		t.Fatalf("baseline privilege fixture head = %d, want %d", gotBaseline, baselineVersion)
	}
	if err := cleanupBaseline(ctx); err != nil {
		t.Fatal(err)
	}

	head, cleanupHead, err := OpenV2033PrivilegeFixtureHead(ctx, migrationDirectory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cleanupHead(context.Background()) })
	var gotHead int64
	if err := head.Fixture.QueryRow(ctx, `SELECT max(version_id) FROM goose_db_version WHERE is_applied`).Scan(&gotHead); err != nil {
		t.Fatal(err)
	}
	expectedHead := repositoryMigrationHead(t, migrationDirectory)
	if gotHead != expectedHead {
		t.Fatalf("head privilege fixture migration = %d, want %d", gotHead, expectedHead)
	}
}

func TestV2033PrivilegeFixtureCanceledCleanupRestoresRolesBeforeNextFixture(t *testing.T) {
	clusterURL := os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")
	if clusterURL == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	fixture, cleanup, err := OpenV2033PrivilegeFixture(ctx, migrationDirectory)
	if err != nil {
		t.Fatal(err)
	}
	loginNames := []string{
		fixture.Runtime.Config().ConnConfig.User,
		fixture.Raw.Config().ConnConfig.User,
		fixture.Maintenance.Config().ConnConfig.User,
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := cleanup(canceled); err != nil {
		t.Fatal(err)
	}

	admin, err := pgx.Connect(ctx, clusterURL)
	if err != nil {
		t.Fatal(err)
	}
	var remaining int
	if err := admin.QueryRow(ctx, `
		SELECT count(*)
		FROM pg_catalog.pg_roles
		WHERE rolname = ANY($1::text[])
	`, loginNames).Scan(&remaining); err != nil {
		_ = admin.Close(ctx)
		t.Fatal(err)
	}
	if err := admin.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatalf("canceled V2-033 cleanup leaked %d login roles", remaining)
	}

	next, cleanupNext, err := OpenV2033PrivilegeFixture(ctx, migrationDirectory)
	if err != nil {
		t.Fatalf("next V2-033 fixture after canceled cleanup: %v", err)
	}
	next.Fixture.Close()
	if err := cleanupNext(ctx); err != nil {
		t.Fatal(err)
	}
}

func repositoryMigrationHead(t *testing.T, migrationDirectory string) int64 {
	t.Helper()
	entries, err := os.ReadDir(migrationDirectory)
	if err != nil {
		t.Fatal(err)
	}
	pattern := regexp.MustCompile(`^([0-9]+)_[a-z0-9_]+\.sql$`)
	var head int64
	seen := map[int64]string{}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".sql" {
			continue
		}
		matches := pattern.FindStringSubmatch(entry.Name())
		if matches == nil {
			t.Fatalf("invalid migration filename %q", entry.Name())
		}
		version, err := strconv.ParseInt(matches[1], 10, 64)
		if err != nil || version <= 0 {
			t.Fatalf("invalid migration version %q: %v", entry.Name(), err)
		}
		if prior, duplicate := seen[version]; duplicate {
			t.Fatalf("duplicate migration version %d in %q and %q", version, prior, entry.Name())
		}
		seen[version] = entry.Name()
		if version > head {
			head = version
		}
	}
	if head == 0 {
		t.Fatal("repository migration inventory is empty")
	}
	return head
}

func TestOpenMigratedSerializesSharedAuthorityMutationsUntilCleanup(t *testing.T) {
	clusterURL := os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")
	if clusterURL == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	config, err := pgx.ParseConfig(clusterURL)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	releaseFirst, err := acquireAuthorityFixtureLease(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = releaseFirst(context.Background()) })

	const waiterApplicationName = "integrationdb-authority-lease-waiter"
	waiterConfig := config.Copy()
	waiterConfig.RuntimeParams["application_name"] = waiterApplicationName
	type leaseResult struct {
		release func(context.Context) error
		err     error
	}
	secondResult := make(chan leaseResult, 1)
	go func() {
		release, err := acquireAuthorityFixtureLease(ctx, waiterConfig)
		secondResult <- leaseResult{release: release, err: err}
	}()

	probe, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer probe.Close(context.Background()) //nolint:errcheck -- assertion result is authoritative
	deadline := time.Now().Add(5 * time.Second)
	waiting := false
	for !waiting && time.Now().Before(deadline) {
		if err := probe.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM pg_catalog.pg_stat_activity AS activity
				JOIN pg_catalog.pg_locks AS lock ON lock.pid = activity.pid
				WHERE activity.application_name = $1
				  AND lock.locktype = 'advisory'
				  AND NOT lock.granted
			)
		`, waiterApplicationName).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if !waiting {
			time.Sleep(10 * time.Millisecond)
		}
	}
	if !waiting {
		t.Fatal("second authority fixture was not observed waiting on the advisory lease")
	}
	select {
	case result := <-secondResult:
		if result.release != nil {
			_ = result.release(context.Background())
		}
		t.Fatalf("second authority fixture acquired while first held the lease: %v", result.err)
	default:
	}
	if err := releaseFirst(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case result := <-secondResult:
		if result.err != nil {
			t.Fatal(result.err)
		}
		if err := result.release(ctx); err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("second authority fixture did not acquire the released advisory lease")
	}
}

func TestAuthorityFixtureLeaseReleasesWithCanceledCleanupContext(t *testing.T) {
	clusterURL := os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")
	if clusterURL == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	config, err := pgx.ParseConfig(clusterURL)
	if err != nil {
		t.Fatal(err)
	}
	release, err := acquireAuthorityFixtureLease(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := release(canceled); err != nil {
		t.Fatal(err)
	}
	probe, err := pgx.ConnectConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer probe.Close(context.Background()) //nolint:errcheck -- assertion result is authoritative
	var acquired bool
	if err := probe.QueryRow(context.Background(), `SELECT pg_try_advisory_lock($1)`, authorityFixtureLeaseKey).Scan(&acquired); err != nil {
		t.Fatal(err)
	}
	if !acquired {
		t.Fatal("canceled cleanup leaked the authority fixture lease")
	}
	if _, err := probe.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, authorityFixtureLeaseKey); err != nil {
		t.Fatal(err)
	}
}

func TestCanonicalTestRuntimeMembershipSuspensionRestoresWithCanceledContext(t *testing.T) {
	clusterURL := os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")
	if clusterURL == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	config, err := pgx.ParseConfig(clusterURL)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	release, err := acquireAuthorityFixtureLease(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = release(context.Background()) })
	admin, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(context.Background()) //nolint:errcheck -- assertion failures remain authoritative

	restore, err := suspendCanonicalTestRuntimeMembership(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	defer restore(context.Background()) //nolint:errcheck -- test assertion is authoritative
	var suspended bool
	if err := admin.QueryRow(ctx, `
		SELECT NOT EXISTS (
			SELECT 1
			FROM pg_catalog.pg_auth_members AS membership
			JOIN pg_catalog.pg_roles AS granted ON granted.oid = membership.roleid
			JOIN pg_catalog.pg_roles AS member ON member.oid = membership.member
			WHERE granted.rolname = 'zapna_core_runtime'
			  AND member.rolname = $1
		)
	`, canonicalTestRuntimeLogin).Scan(&suspended); err != nil {
		t.Fatal(err)
	}
	if !suspended {
		t.Fatal("canonical test runtime membership remained active during suspension")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := restore(canceled); err != nil {
		t.Fatal(err)
	}
	assertCanonicalTestRuntimeMembership(t, ctx, admin)
}

func TestCanonicalTestRuntimeMembershipSuspensionRejectsAdditionalMembership(t *testing.T) {
	clusterURL := os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")
	if clusterURL == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	config, err := pgx.ParseConfig(clusterURL)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	release, err := acquireAuthorityFixtureLease(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = release(context.Background()) })
	admin, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(context.Background()) //nolint:errcheck -- assertion failures remain authoritative
	suffix, err := randomHex(8)
	if err != nil {
		t.Fatal(err)
	}
	extraRole := "zapna_it_extra_" + suffix
	if _, err := admin.Exec(ctx, "CREATE ROLE "+quoteIdentifier(extraRole)); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = admin.Exec(context.Background(), "REVOKE "+quoteIdentifier(extraRole)+" FROM "+quoteIdentifier(canonicalTestRuntimeLogin))
		_, _ = admin.Exec(context.Background(), "DROP ROLE IF EXISTS "+quoteIdentifier(extraRole))
	}()
	if _, err := admin.Exec(
		ctx,
		"GRANT "+quoteIdentifier(extraRole)+" TO "+quoteIdentifier(canonicalTestRuntimeLogin)+" WITH ADMIN FALSE, INHERIT TRUE, SET FALSE",
	); err != nil {
		t.Fatal(err)
	}
	if _, err := suspendCanonicalTestRuntimeMembership(ctx, admin); err == nil {
		t.Fatal("canonical test runtime with an additional membership was mutated")
	}
	if _, err := admin.Exec(ctx, "REVOKE "+quoteIdentifier(extraRole)+" FROM "+quoteIdentifier(canonicalTestRuntimeLogin)); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, "DROP ROLE "+quoteIdentifier(extraRole)); err != nil {
		t.Fatal(err)
	}
	assertCanonicalTestRuntimeMembership(t, ctx, admin)
}

func TestCanonicalTestRuntimeMembershipSuspensionRequiresMembership(t *testing.T) {
	clusterURL := os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")
	if clusterURL == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	config, err := pgx.ParseConfig(clusterURL)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	release, err := acquireAuthorityFixtureLease(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = release(context.Background()) })
	admin, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(context.Background()) //nolint:errcheck -- assertion failures remain authoritative
	assertCanonicalTestRuntimeMembership(t, ctx, admin)
	restore := func() {
		_, _ = admin.Exec(
			context.Background(),
			"GRANT zapna_core_runtime TO "+quoteIdentifier(canonicalTestRuntimeLogin)+" WITH ADMIN FALSE, INHERIT TRUE, SET FALSE",
		)
	}
	defer restore()
	if _, err := admin.Exec(ctx, "REVOKE zapna_core_runtime FROM "+quoteIdentifier(canonicalTestRuntimeLogin)); err != nil {
		t.Fatal(err)
	}
	if _, err := suspendCanonicalTestRuntimeMembership(ctx, admin); err == nil {
		t.Fatal("missing canonical test runtime membership was accepted")
	}
	restore()
	assertCanonicalTestRuntimeMembership(t, ctx, admin)
}

func assertCanonicalTestRuntimeMembership(t *testing.T, ctx context.Context, admin *pgx.Conn) {
	t.Helper()
	var adminOption, inheritOption, setOption bool
	var membershipCount int
	if err := admin.QueryRow(ctx, `
		SELECT membership.admin_option, membership.inherit_option, membership.set_option,
			(SELECT count(*)
			 FROM pg_catalog.pg_auth_members AS all_membership
			 WHERE all_membership.member = member.oid)
		FROM pg_catalog.pg_roles AS member
		JOIN pg_catalog.pg_auth_members AS membership ON membership.member = member.oid
		JOIN pg_catalog.pg_roles AS granted ON granted.oid = membership.roleid
		WHERE member.rolname = $1
		  AND granted.rolname = 'zapna_core_runtime'
	`, canonicalTestRuntimeLogin).Scan(&adminOption, &inheritOption, &setOption, &membershipCount); err != nil {
		t.Fatal(err)
	}
	if adminOption || !inheritOption || setOption || membershipCount != 1 {
		t.Fatalf(
			"canonical test runtime membership admin=%t inherit=%t set=%t count=%d",
			adminOption,
			inheritOption,
			setOption,
			membershipCount,
		)
	}
}

func TestOpenMigratedCanceledCleanupRestoresAuthorityBeforeNextFixture(t *testing.T) {
	clusterURL := os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")
	if clusterURL == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pool, cleanup, err := OpenMigrated(ctx, "", migrationDirectory, "canceled-cleanup")
	if err != nil {
		t.Fatal(err)
	}
	var databaseName, applicationRole string
	if err := pool.QueryRow(ctx, `SELECT current_database(), current_user`).Scan(&databaseName, &applicationRole); err != nil {
		t.Fatal(err)
	}
	admin, err := pgx.Connect(ctx, clusterURL)
	if err != nil {
		t.Fatal(err)
	}
	var canonicalRuntimeSuspended bool
	if err := admin.QueryRow(ctx, `
		SELECT NOT EXISTS (
			SELECT 1
			FROM pg_catalog.pg_auth_members AS membership
			JOIN pg_catalog.pg_roles AS granted ON granted.oid = membership.roleid
			JOIN pg_catalog.pg_roles AS member ON member.oid = membership.member
			WHERE granted.rolname = 'zapna_core_runtime'
			  AND member.rolname = $1
		)
	`, canonicalTestRuntimeLogin).Scan(&canonicalRuntimeSuspended); err != nil {
		_ = admin.Close(ctx)
		t.Fatal(err)
	}
	if err := admin.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if !canonicalRuntimeSuspended {
		t.Fatal("canonical test runtime membership was restored before fixture cleanup")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := cleanup(canceled); err != nil {
		t.Fatal(err)
	}
	admin, err = pgx.Connect(ctx, clusterURL)
	if err != nil {
		t.Fatal(err)
	}
	var databaseExists, applicationRoleExists, ownerGrantedToMigrator bool
	if err := admin.QueryRow(ctx, `
		SELECT
			EXISTS (SELECT 1 FROM pg_catalog.pg_database WHERE datname = $1),
			EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = $2),
			EXISTS (
				SELECT 1
				FROM pg_catalog.pg_auth_members AS membership
				JOIN pg_catalog.pg_roles AS granted ON granted.oid = membership.roleid
				JOIN pg_catalog.pg_roles AS member ON member.oid = membership.member
				WHERE granted.rolname = 'zapna_core_owner'
				  AND member.rolname = 'zapna_core_migrator'
			)
	`, databaseName, applicationRole).Scan(&databaseExists, &applicationRoleExists, &ownerGrantedToMigrator); err != nil {
		_ = admin.Close(ctx)
		t.Fatal(err)
	}
	assertCanonicalTestRuntimeMembership(t, ctx, admin)
	if err := admin.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if databaseExists || applicationRoleExists || ownerGrantedToMigrator {
		t.Fatalf("canceled cleanup left database=%t role=%t owner_grant=%t", databaseExists, applicationRoleExists, ownerGrantedToMigrator)
	}
	next, cleanupNext, err := OpenMigrated(ctx, "", migrationDirectory, "after-canceled-cleanup")
	if err != nil {
		t.Fatal(err)
	}
	next.Close()
	if err := cleanupNext(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestOpenMigratedRequiresDedicatedAuthorityCluster(t *testing.T) {
	previous, present := os.LookupEnv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")
	_ = os.Unsetenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")
	t.Cleanup(func() {
		if present {
			_ = os.Setenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL", previous)
		}
	})
	tests := []struct {
		name string
		open func() (*pgxpool.Pool, func(context.Context) error, error)
	}{
		{
			name: "accepted_baseline",
			open: func() (*pgxpool.Pool, func(context.Context) error, error) {
				return OpenMigrated(context.Background(), "postgres://shared/must-not-be-used", "../../migrations", "missing")
			},
		},
		{
			name: "repository_head",
			open: func() (*pgxpool.Pool, func(context.Context) error, error) {
				return OpenMigratedHead(context.Background(), "../../migrations", "missing")
			},
		},
		{
			name: "staged_repository_head",
			open: func() (*pgxpool.Pool, func(context.Context) error, error) {
				fixture, cleanup, err := OpenMigratedStaged(context.Background(), "../../migrations", "missing")
				return fixture.Runtime, cleanup, err
			},
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			pool, cleanup, err := testCase.open()
			if err == nil || pool != nil || cleanup != nil {
				t.Fatal("missing dedicated authority cluster was accepted")
			}
		})
	}
}

func TestSanitizePrefixIsBounded(t *testing.T) {
	if got := sanitizePrefix(" V2-029 Upload/Public "); got != "v2-029-upload-public" {
		t.Fatalf("sanitizePrefix = %q", got)
	}
	if got := sanitizePrefix("abcdefghijklmnopqrstuvwxyz0123456789"); len(got) > 24 {
		t.Fatalf("sanitizePrefix length = %d", len(got))
	}
}
