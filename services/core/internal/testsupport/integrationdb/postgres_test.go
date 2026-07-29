//go:build integration

package integrationdb

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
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
