package db

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

type v2033Plan01CPools struct {
	fixture     *pgxpool.Pool
	runtime     *pgxpool.Pool
	raw         *pgxpool.Pool
	maintenance *pgxpool.Pool
}

func openV2033Plan01CPools(t *testing.T, ctx context.Context) v2033Plan01CPools {
	t.Helper()
	allocated, cleanup, err := integrationdb.OpenV2033PrivilegeFixture(ctx, filepath.Join("..", "..", "migrations"))
	return openV2033PoolsFromFixture(t, ctx, allocated, cleanup, err)
}

func openV2033ProfileSourcePools(t *testing.T, ctx context.Context) v2033Plan01CPools {
	t.Helper()
	allocated, cleanup, err := integrationdb.OpenV2033PrivilegeFixtureHead(ctx, filepath.Join("..", "..", "migrations"))
	return openV2033PoolsFromFixture(t, ctx, allocated, cleanup, err)
}

func openV2033PoolsFromFixture(
	t *testing.T,
	ctx context.Context,
	allocated integrationdb.V2033PrivilegeFixture,
	cleanup func(context.Context) error,
	err error,
) v2033Plan01CPools {
	t.Helper()
	if err != nil {
		t.Fatalf("allocate V2-033 privilege fixture: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean V2-033 privilege fixture: %v", err)
		}
	})
	pools := v2033Plan01CPools{
		fixture: allocated.Fixture, runtime: allocated.Runtime, raw: allocated.Raw, maintenance: allocated.Maintenance,
	}
	seen := map[string]bool{}
	for _, identity := range []struct {
		pool  *pgxpool.Pool
		group string
	}{
		{pools.fixture, "zapna_core_runtime"}, {pools.runtime, "zapna_core_runtime"},
		{pools.raw, "zapna_import_parser_raw_executor"}, {pools.maintenance, "zapna_import_parser_maintenance"},
	} {
		login := identity.pool.Config().ConnConfig.User
		if seen[login] {
			t.Fatalf("V2-033 privilege fixture reused login %s", login)
		}
		seen[login] = true
		assertV2033Plan01CIdentity(t, ctx, identity.pool, login, identity.group)
	}
	return pools
}

func assertV2033Plan01CIdentity(t *testing.T, ctx context.Context, pool *pgxpool.Pool, login, soleGroup string) {
	t.Helper()
	var currentUser string
	var canLogin, superuser, bypassRLS, createRole, replication bool
	var runtimeMember, rawMember, maintenanceMember bool
	err := pool.QueryRow(ctx, `
		SELECT current_user, role.rolcanlogin, role.rolsuper, role.rolbypassrls,
			role.rolcreaterole, role.rolreplication,
			pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER'),
			pg_has_role(session_user, 'zapna_import_parser_raw_executor', 'MEMBER'),
			pg_has_role(session_user, 'zapna_import_parser_maintenance', 'MEMBER')
		FROM pg_catalog.pg_roles AS role WHERE role.rolname = current_user
	`).Scan(&currentUser, &canLogin, &superuser, &bypassRLS, &createRole, &replication, &runtimeMember, &rawMember, &maintenanceMember)
	if err != nil {
		t.Fatalf("inspect %s identity: %v", login, err)
	}
	wantMembership := map[string]bool{
		"zapna_core_runtime":               soleGroup == "zapna_core_runtime",
		"zapna_import_parser_raw_executor": soleGroup == "zapna_import_parser_raw_executor",
		"zapna_import_parser_maintenance":  soleGroup == "zapna_import_parser_maintenance",
	}
	if currentUser != login || !canLogin || superuser || bypassRLS || createRole || replication ||
		runtimeMember != wantMembership["zapna_core_runtime"] ||
		rawMember != wantMembership["zapna_import_parser_raw_executor"] ||
		maintenanceMember != wantMembership["zapna_import_parser_maintenance"] {
		t.Fatalf("identity %s attributes or one-group membership drifted", login)
	}
	var roleName string
	var admin, inherit, set bool
	if err := pool.QueryRow(ctx, `
		SELECT role.rolname, membership.admin_option, membership.inherit_option, membership.set_option
		FROM pg_catalog.pg_auth_members AS membership
		JOIN pg_catalog.pg_roles AS role ON role.oid=membership.roleid
		JOIN pg_catalog.pg_roles AS member ON member.oid=membership.member
		WHERE member.rolname=session_user
	`).Scan(&roleName, &admin, &inherit, &set); err != nil {
		t.Fatalf("inspect %s exact membership: %v", login, err)
	}
	if roleName != soleGroup || admin || !inherit || set {
		t.Fatalf("identity %s membership options drifted", login)
	}
}

func withV2033Plan01CContext(ctx context.Context, pool *pgxpool.Pool, tenantID, actorID, requestID string, fn func(pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	for key, value := range map[string]string{
		"app.tenant_id":  tenantID,
		"app.actor_id":   actorID,
		"app.request_id": requestID,
	} {
		if _, err := tx.Exec(ctx, `SELECT set_config($1, $2, true)`, key, value); err != nil {
			return fmt.Errorf("set %s: %w", key, err)
		}
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
