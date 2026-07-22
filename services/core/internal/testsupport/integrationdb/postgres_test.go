//go:build integration

package integrationdb

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"testing"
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
	if err := cleanup(ctx); err != nil {
		t.Fatal(err)
	}
	cleaned = true
}

func TestOpenMigratedRequiresDedicatedAuthorityCluster(t *testing.T) {
	previous, present := os.LookupEnv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")
	_ = os.Unsetenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")
	t.Cleanup(func() {
		if present {
			_ = os.Setenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL", previous)
		}
	})
	pool, cleanup, err := OpenMigrated(context.Background(), "postgres://shared/must-not-be-used", "../../migrations", "missing")
	if err == nil || pool != nil || cleanup != nil {
		t.Fatal("missing dedicated authority cluster was accepted")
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
