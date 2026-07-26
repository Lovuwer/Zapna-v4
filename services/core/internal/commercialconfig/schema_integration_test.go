//go:build integration

package commercialconfig

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

const v2039MigrationVersion int64 = 202607230039

type commercialRevisionScope struct {
	tenantID string
	storeID  string
	outletID string
}

func TestV2039SchemaIntegration(t *testing.T) {
	if strings.TrimSpace(os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")) == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pool, cleanup, err := integrationdb.OpenMigratedHead(ctx, migrationDirectory, "v2039-commercial")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean up V2-039 fixture: %v", err)
		}
	})

	t.Run("owner_acl_and_rls", func(t *testing.T) {
		assertV2039CatalogContract(t, ctx, pool)
	})

	t.Run("constraints_rls_and_immutable_runtime_surface", func(t *testing.T) {
		assertV2039DataContract(t, ctx, pool)
	})
}

func assertV2039CatalogContract(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()

	var sessionUser, currentUser string
	var superuser, bypassRLS bool
	if err := pool.QueryRow(ctx, `
		SELECT session_user, current_user, role.rolsuper, role.rolbypassrls
		FROM pg_catalog.pg_roles AS role
		WHERE role.rolname = current_user
	`).Scan(&sessionUser, &currentUser, &superuser, &bypassRLS); err != nil {
		t.Fatal(err)
	}
	if sessionUser != currentUser || !strings.HasPrefix(currentUser, "zapna_it_app_") || superuser || bypassRLS {
		t.Fatalf(
			"fixture identity session=%q current=%q superuser=%t bypassrls=%t",
			sessionUser,
			currentUser,
			superuser,
			bypassRLS,
		)
	}

	var head int64
	if err := pool.QueryRow(ctx, `
		SELECT max(version_id)
		FROM goose_db_version
		WHERE is_applied
	`).Scan(&head); err != nil {
		t.Fatal(err)
	}
	if head != v2039MigrationVersion {
		t.Fatalf("migration head = %d, want %d", head, v2039MigrationVersion)
	}

	var owner string
	var rlsEnabled, rlsForced bool
	if err := pool.QueryRow(ctx, `
		SELECT owner.rolname, relation.relrowsecurity, relation.relforcerowsecurity
		FROM pg_catalog.pg_class AS relation
		JOIN pg_catalog.pg_roles AS owner ON owner.oid = relation.relowner
		WHERE relation.oid = 'commerce_configuration_revision'::regclass
	`).Scan(&owner, &rlsEnabled, &rlsForced); err != nil {
		t.Fatal(err)
	}
	if owner != "zapna_core_owner" || !rlsEnabled || !rlsForced {
		t.Fatalf("table owner=%q rls=%t forced=%t", owner, rlsEnabled, rlsForced)
	}

	var command string
	var usingExpression, checkExpression string
	if err := pool.QueryRow(ctx, `
		SELECT policy.polcmd,
			pg_catalog.pg_get_expr(policy.polqual, policy.polrelid),
			pg_catalog.pg_get_expr(policy.polwithcheck, policy.polrelid)
		FROM pg_catalog.pg_policy AS policy
		WHERE policy.polrelid = 'commerce_configuration_revision'::regclass
		  AND policy.polname = 'commerce_configuration_revision_tenant_isolation'
	`).Scan(&command, &usingExpression, &checkExpression); err != nil {
		t.Fatal(err)
	}
	if command != "*" || usingExpression != checkExpression {
		t.Fatalf(
			"tenant policy command=%q using=%q check=%q",
			command,
			usingExpression,
			checkExpression,
		)
	}
	for _, required := range []string{"tenant_id", "NULLIF", "current_setting", "app.tenant_id", "::uuid"} {
		if !strings.Contains(usingExpression, required) {
			t.Fatalf("tenant policy expression %q is missing %q", usingExpression, required)
		}
	}

	tableACL := readV2039ACL(t, ctx, pool, `
		SELECT
			CASE WHEN privilege.grantee = 0 THEN 'PUBLIC' ELSE grantee.rolname END,
			privilege.privilege_type
		FROM pg_catalog.pg_class AS relation
		CROSS JOIN LATERAL pg_catalog.aclexplode(
			COALESCE(relation.relacl, pg_catalog.acldefault('r', relation.relowner))
		) AS privilege
		LEFT JOIN pg_catalog.pg_roles AS grantee ON grantee.oid = privilege.grantee
		WHERE relation.oid = 'commerce_configuration_revision'::regclass
	`)
	wantTableACL := map[string]bool{
		"zapna_core_owner:SELECT":     true,
		"zapna_core_owner:INSERT":     true,
		"zapna_core_owner:UPDATE":     true,
		"zapna_core_owner:DELETE":     true,
		"zapna_core_owner:TRUNCATE":   true,
		"zapna_core_owner:REFERENCES": true,
		"zapna_core_owner:TRIGGER":    true,
		"zapna_core_runtime:SELECT":   true,
		"zapna_core_runtime:INSERT":   true,
	}
	if !reflect.DeepEqual(tableACL, wantTableACL) {
		t.Fatalf("table ACL = %v, want %v", tableACL, wantTableACL)
	}

	functionACL := readV2039ACL(t, ctx, pool, `
		SELECT
			CASE WHEN privilege.grantee = 0 THEN 'PUBLIC' ELSE grantee.rolname END,
			privilege.privilege_type
		FROM pg_catalog.pg_proc AS function
		CROSS JOIN LATERAL pg_catalog.aclexplode(
			COALESCE(function.proacl, pg_catalog.acldefault('f', function.proowner))
		) AS privilege
		LEFT JOIN pg_catalog.pg_roles AS grantee ON grantee.oid = privilege.grantee
		WHERE function.oid =
			'v2_039_prevent_commerce_configuration_revision_mutation()'::regprocedure
	`)
	wantFunctionACL := map[string]bool{"zapna_core_owner:EXECUTE": true}
	if !reflect.DeepEqual(functionACL, wantFunctionACL) {
		t.Fatalf("function ACL = %v, want %v", functionACL, wantFunctionACL)
	}

	var triggerEnabled string
	var functionOwner string
	if err := pool.QueryRow(ctx, `
		SELECT trigger.tgenabled, owner.rolname
		FROM pg_catalog.pg_trigger AS trigger
		JOIN pg_catalog.pg_proc AS function ON function.oid = trigger.tgfoid
		JOIN pg_catalog.pg_roles AS owner ON owner.oid = function.proowner
		WHERE trigger.tgrelid = 'commerce_configuration_revision'::regclass
		  AND trigger.tgname = 'v2_039_commerce_configuration_revision_immutable'
		  AND NOT trigger.tgisinternal
	`).Scan(&triggerEnabled, &functionOwner); err != nil {
		t.Fatal(err)
	}
	if triggerEnabled != "O" || functionOwner != "zapna_core_owner" {
		t.Fatalf("immutable trigger enabled=%q function owner=%q", triggerEnabled, functionOwner)
	}

	for _, privilege := range []string{"SELECT", "INSERT", "UPDATE", "DELETE", "TRUNCATE", "REFERENCES", "TRIGGER"} {
		var applicationAllowed, migratorAllowed bool
		if err := pool.QueryRow(ctx, `
			SELECT
				has_table_privilege(current_user, 'commerce_configuration_revision', $1),
				has_table_privilege('zapna_core_migrator', 'commerce_configuration_revision', $1)
		`, privilege).Scan(&applicationAllowed, &migratorAllowed); err != nil {
			t.Fatal(err)
		}
		wantApplication := privilege == "SELECT" || privilege == "INSERT"
		if applicationAllowed != wantApplication || migratorAllowed {
			t.Fatalf(
				"privilege %s application=%t want=%t migrator=%t",
				privilege,
				applicationAllowed,
				wantApplication,
				migratorAllowed,
			)
		}
	}
}

func assertV2039DataContract(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()

	tenantA := commercialRevisionScope{
		tenantID: uuid.NewString(),
		storeID:  uuid.NewString(),
		outletID: uuid.NewString(),
	}
	tenantB := commercialRevisionScope{
		tenantID: uuid.NewString(),
		storeID:  uuid.NewString(),
		outletID: uuid.NewString(),
	}
	seedCommercialRevisionScope(t, ctx, pool, tenantA)
	seedCommercialRevisionScope(t, ctx, pool, tenantB)

	if err := insertCommercialRevision(
		ctx,
		pool,
		tenantA,
		1,
		10_000,
		2_500,
		20_000,
		"operator-a",
	); err != nil {
		t.Fatalf("insert valid revision: %v", err)
	}
	if err := insertCommercialRevision(
		ctx,
		pool,
		tenantB,
		1,
		15_000,
		0,
		15_000,
		"operator-b",
	); err != nil {
		t.Fatalf("insert second tenant revision: %v", err)
	}

	if err := withCommercialTenant(ctx, pool, tenantA.tenantID, func(ctx context.Context, tx coredb.Tx) error {
		var version, minimum, fee, threshold int64
		var actor string
		if err := tx.QueryRow(ctx, `
			SELECT version, minimum_order_subtotal_paise, delivery_fee_paise,
				free_delivery_subtotal_threshold_paise, created_by_actor_id
			FROM commerce_configuration_revision
			WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid
		`, tenantA.tenantID, tenantA.storeID, tenantA.outletID).Scan(
			&version,
			&minimum,
			&fee,
			&threshold,
			&actor,
		); err != nil {
			return err
		}
		if version != 1 || minimum != 10_000 || fee != 2_500 || threshold != 20_000 || actor != "operator-a" {
			t.Fatalf(
				"revision version=%d minimum=%d fee=%d threshold=%d actor=%q",
				version,
				minimum,
				fee,
				threshold,
				actor,
			)
		}

		var otherTenantVisible int
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM commerce_configuration_revision
			WHERE tenant_id = $1::uuid
		`, tenantB.tenantID).Scan(&otherTenantVisible); err != nil {
			return err
		}
		if otherTenantVisible != 0 {
			t.Fatalf("tenant A can see %d tenant B revisions", otherTenantVisible)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// The hostile no-context query is intentionally outside WithTenant: forced
	// RLS must return no tenant rows after the transaction-local setting resets.
	var withoutContext int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM commerce_configuration_revision`).Scan(&withoutContext); err != nil {
		t.Fatal(err)
	}
	if withoutContext != 0 {
		t.Fatalf("missing tenant context can see %d revisions", withoutContext)
	}

	assertV2039SQLState(
		t,
		insertCommercialRevisionAsTenant(
			ctx,
			pool,
			tenantA.tenantID,
			tenantB,
			2,
			10_000,
			0,
			10_000,
			"operator-b",
		),
		"42501",
	)

	invalidRevisions := []struct {
		name      string
		version   int64
		minimum   int64
		fee       int64
		threshold int64
		actor     string
	}{
		{"nonpositive_version", 0, 10_000, 0, 10_000, "operator-a"},
		{"nonpositive_minimum", 2, 0, 0, 10_000, "operator-a"},
		{"negative_delivery_fee", 2, 10_000, -1, 10_000, "operator-a"},
		{"threshold_below_minimum", 2, 10_000, 0, 9_999, "operator-a"},
		{"blank_actor", 2, 10_000, 0, 10_000, "   "},
		{"overlong_actor", 2, 10_000, 0, 10_000, strings.Repeat("a", 257)},
	}
	for _, testCase := range invalidRevisions {
		t.Run(testCase.name, func(t *testing.T) {
			assertV2039SQLState(t, insertCommercialRevision(
				ctx,
				pool,
				tenantA,
				testCase.version,
				testCase.minimum,
				testCase.fee,
				testCase.threshold,
				testCase.actor,
			), "23514")
		})
	}

	assertV2039SQLState(
		t,
		insertCommercialRevision(ctx, pool, tenantA, 1, 10_000, 0, 10_000, "duplicate"),
		"23505",
	)

	missingParent := tenantA
	missingParent.outletID = uuid.NewString()
	assertV2039SQLState(
		t,
		insertCommercialRevision(ctx, pool, missingParent, 2, 10_000, 0, 10_000, "operator-a"),
		"23503",
	)

	for _, mutation := range []struct {
		name string
		sql  string
	}{
		{
			"update",
			`UPDATE commerce_configuration_revision
			 SET delivery_fee_paise = delivery_fee_paise + 1
			 WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid`,
		},
		{
			"delete",
			`DELETE FROM commerce_configuration_revision
			 WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid`,
		},
	} {
		t.Run(mutation.name+"_denied", func(t *testing.T) {
			err := withCommercialTenant(ctx, pool, tenantA.tenantID, func(ctx context.Context, tx coredb.Tx) error {
				_, err := tx.Exec(ctx, mutation.sql, tenantA.tenantID, tenantA.storeID, tenantA.outletID)
				return err
			})
			assertV2039SQLState(t, err, "42501")
		})
	}
}

func readV2039ACL(t *testing.T, ctx context.Context, pool *pgxpool.Pool, query string) map[string]bool {
	t.Helper()
	rows, err := pool.Query(ctx, query)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	acl := make(map[string]bool)
	for rows.Next() {
		var role, privilege string
		if err := rows.Scan(&role, &privilege); err != nil {
			t.Fatal(err)
		}
		acl[role+":"+privilege] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return acl
}

func seedCommercialRevisionScope(t *testing.T, ctx context.Context, pool *pgxpool.Pool, scope commercialRevisionScope) {
	t.Helper()
	err := withCommercialTenant(ctx, pool, scope.tenantID, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO store (tenant_id, store_id, name, status)
			VALUES ($1::uuid, $2::uuid, 'V2-039 store', 'active')
		`, scope.tenantID, scope.storeID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO outlet (tenant_id, store_id, outlet_id, name, status)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'V2-039 outlet', 'active')
		`, scope.tenantID, scope.storeID, scope.outletID)
		return err
	})
	if err != nil {
		t.Fatalf("seed commercial revision scope: %v", err)
	}
}

func insertCommercialRevision(
	ctx context.Context,
	pool *pgxpool.Pool,
	scope commercialRevisionScope,
	version, minimum, fee, threshold int64,
	actor string,
) error {
	return insertCommercialRevisionAsTenant(
		ctx,
		pool,
		scope.tenantID,
		scope,
		version,
		minimum,
		fee,
		threshold,
		actor,
	)
}

func insertCommercialRevisionAsTenant(
	ctx context.Context,
	pool *pgxpool.Pool,
	tenantID string,
	scope commercialRevisionScope,
	version, minimum, fee, threshold int64,
	actor string,
) error {
	return withCommercialTenant(ctx, pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO commerce_configuration_revision (
				tenant_id,
				store_id,
				outlet_id,
				version,
				minimum_order_subtotal_paise,
				delivery_fee_paise,
				free_delivery_subtotal_threshold_paise,
				created_by_actor_id
			)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6, $7, $8)
		`, scope.tenantID, scope.storeID, scope.outletID, version, minimum, fee, threshold, actor)
		return err
	})
}

func withCommercialTenant(
	ctx context.Context,
	pool *pgxpool.Pool,
	tenantID string,
	fn func(context.Context, coredb.Tx) error,
) error {
	return coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID:  tenantID,
		RequestID: uuid.NewString(),
		ActorID:   "v2-039-schema-test",
	}, fn)
}

func assertV2039SQLState(t *testing.T, err error, want string) {
	t.Helper()
	var postgresError *pgconn.PgError
	if !errors.As(err, &postgresError) {
		t.Fatalf("error = %v, want PostgreSQL SQLSTATE %s", err, want)
	}
	if postgresError.Code != want {
		t.Fatalf("SQLSTATE = %s (%v), want %s", postgresError.Code, err, want)
	}
}
