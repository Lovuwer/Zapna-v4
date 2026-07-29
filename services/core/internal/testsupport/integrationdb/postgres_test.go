//go:build integration

package integrationdb

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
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
	if migrationHead != 202607260030 {
		t.Fatalf("OpenMigratedHead head = %d, want 202607260030", migrationHead)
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

func TestOpenMigratedSerializesSharedAuthorityMutationsUntilCleanup(t *testing.T) {
	if os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL") == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	first, cleanupFirst, err := OpenMigrated(ctx, "", migrationDirectory, "lease-first")
	if err != nil {
		t.Fatal(err)
	}
	first.Close()
	type allocation struct {
		pool    *pgxpool.Pool
		cleanup func(context.Context) error
		err     error
	}
	secondResult := make(chan allocation, 1)
	go func() {
		pool, cleanup, err := OpenMigrated(ctx, "", migrationDirectory, "lease-second")
		secondResult <- allocation{pool: pool, cleanup: cleanup, err: err}
	}()
	select {
	case result := <-secondResult:
		if result.pool != nil {
			result.pool.Close()
		}
		if result.cleanup != nil {
			_ = result.cleanup(context.Background())
		}
		t.Fatalf("second authority fixture completed before first cleanup: %v", result.err)
	case <-time.After(200 * time.Millisecond):
	}
	if err := cleanupFirst(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case result := <-secondResult:
		if result.err != nil {
			t.Fatal(result.err)
		}
		result.pool.Close()
		if err := result.cleanup(ctx); err != nil {
			t.Fatal(err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("second authority fixture did not acquire the released lease")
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
