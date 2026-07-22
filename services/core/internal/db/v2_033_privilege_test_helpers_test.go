package db

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type v2033Plan01CDSNs struct {
	authorityMigrator string
	baseline          string
	runtime           string
	raw               string
	maintenance       string
}

type v2033Plan01CPools struct {
	migrator    *pgxpool.Pool
	runtime     *pgxpool.Pool
	raw         *pgxpool.Pool
	maintenance *pgxpool.Pool
}

func requireV2033Plan01CDSNs(t *testing.T) v2033Plan01CDSNs {
	t.Helper()
	dsns := v2033Plan01CDSNs{
		authorityMigrator: os.Getenv("ZAPNA_TEST_MIGRATOR_DATABASE_URL"),
		baseline:          os.Getenv("ZAPNA_TEST_NOBYPASS_BASELINE_DATABASE_URL"),
		runtime:           os.Getenv("ZAPNA_TEST_DATABASE_URL"),
		raw:               os.Getenv("ZAPNA_TEST_RAW_EXECUTOR_DATABASE_URL"),
		maintenance:       os.Getenv("ZAPNA_TEST_MAINTENANCE_DATABASE_URL"),
	}
	seen := map[string]string{}
	for name, dsn := range map[string]string{
		"ZAPNA_TEST_MIGRATOR_DATABASE_URL":          dsns.authorityMigrator,
		"ZAPNA_TEST_NOBYPASS_BASELINE_DATABASE_URL": dsns.baseline,
		"ZAPNA_TEST_DATABASE_URL":                   dsns.runtime,
		"ZAPNA_TEST_RAW_EXECUTOR_DATABASE_URL":      dsns.raw,
		"ZAPNA_TEST_MAINTENANCE_DATABASE_URL":       dsns.maintenance,
	} {
		if dsn == "" {
			t.Fatalf("%s is required for %s", name, t.Name())
		}
		if previous := seen[dsn]; previous != "" {
			t.Fatalf("%s and %s must use distinct login DSNs", previous, name)
		}
		seen[dsn] = name
	}
	return dsns
}

func openV2033Plan01CPools(t *testing.T, ctx context.Context) v2033Plan01CPools {
	t.Helper()
	dsns := requireV2033Plan01CDSNs(t)
	open := func(name, dsn string) *pgxpool.Pool {
		pool, err := pgxpool.New(ctx, dsn)
		if err != nil {
			t.Fatalf("connect %s database identity: %v", name, err)
		}
		t.Cleanup(pool.Close)
		return pool
	}
	pools := v2033Plan01CPools{
		migrator:    open("NOBYPASS baseline fixture owner", dsns.baseline),
		runtime:     open("runtime", dsns.runtime),
		raw:         open("raw executor", dsns.raw),
		maintenance: open("maintenance", dsns.maintenance),
	}
	assertV2033Plan01CIdentity(t, ctx, pools.migrator, connectionUser(t, dsns.baseline), "zapna_core_runtime")
	assertV2033Plan01CIdentity(t, ctx, pools.runtime, connectionUser(t, dsns.runtime), "zapna_core_runtime")
	assertV2033Plan01CIdentity(t, ctx, pools.raw, connectionUser(t, dsns.raw), "zapna_import_parser_raw_executor")
	assertV2033Plan01CIdentity(t, ctx, pools.maintenance, connectionUser(t, dsns.maintenance), "zapna_import_parser_maintenance")
	return pools
}

func connectionUser(t *testing.T, dsn string) string {
	t.Helper()
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse integration identity: %v", err)
	}
	return config.User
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
