package db

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestV2035MappingPostgresMigrationUpgradeRLSAndACL(t *testing.T) {
	ctx := context.Background()
	fixture, cleanup, err := integrationdb.OpenMigratedStaged(
		ctx,
		filepath.Join("..", "..", "migrations"),
		"v2035-mapping-upgrade",
	)
	if err != nil {
		t.Fatalf("allocate V2-035 staged migration fixture: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean V2-035 staged migration fixture: %v", err)
		}
	})

	tenantA := uuid.NewString()
	storeA := uuid.NewString()
	oldOutletA := uuid.NewString()
	actorA := uuid.NewString()
	requestA := uuid.NewString()
	insertV2035StoreOutlet(t, ctx, fixture.Runtime, tenantA, storeA, oldOutletA, actorA, requestA)

	var before any
	if err := fixture.Runtime.QueryRow(ctx, `SELECT to_regclass('public.mapping_run')`).Scan(&before); err != nil {
		t.Fatalf("inspect pre-upgrade mapping table: %v", err)
	}
	if before != nil {
		t.Fatalf("mapping_run existed at predecessor boundary: %v", before)
	}

	if err := fixture.ApplyRepositoryHead(ctx); err != nil {
		t.Fatalf("apply repository head from predecessor: %v", err)
	}
	const migrationVersion int64 = 202607310035
	var head int64
	var migrationApplied bool
	if err := fixture.Runtime.QueryRow(ctx, `
		SELECT
		  max(version_id) FILTER (WHERE is_applied),
		  bool_or(version_id=$1 AND is_applied)
		FROM goose_db_version
	`, migrationVersion).Scan(&head, &migrationApplied); err != nil {
		t.Fatalf("read upgraded migration head: %v", err)
	}
	if !migrationApplied || head < migrationVersion {
		t.Fatalf(
			"migration applied/head = %t/%d, want true/>=%d",
			migrationApplied,
			head,
			migrationVersion,
		)
	}

	assertV2035MappingCatalogSecurity(t, ctx, fixture.Runtime)

	err = WithTenant(ctx, fixture.Runtime, TenantContext{
		TenantID: tenantA, ActorID: actorA, RequestID: uuid.NewString(),
	}, func(ctx context.Context, tx Tx) error {
		var rows int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM public.mapping_guard_policy
			WHERE store_id=$1::uuid AND outlet_id=$2::uuid
		`, storeA, oldOutletA).Scan(&rows); err != nil {
			return err
		}
		if rows != 0 {
			return fmt.Errorf("pre-existing outlet guard rows=%d, want fail-closed absence", rows)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("inspect upgraded existing outlet: %v", err)
	}

	newOutletA := uuid.NewString()
	err = WithTenant(ctx, fixture.Runtime, TenantContext{
		TenantID: tenantA, ActorID: actorA, RequestID: uuid.NewString(),
	}, func(ctx context.Context, tx Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.outlet (tenant_id, store_id, outlet_id, name, status)
			VALUES ($1::uuid,$2::uuid,$3::uuid,'mapping new outlet','active')
		`, tenantA, storeA, newOutletA); err != nil {
			return err
		}
		var rows, enabled int
		if err := tx.QueryRow(ctx, `
			SELECT count(*), count(*) FILTER (WHERE enabled)
			FROM public.mapping_guard_policy
			WHERE store_id=$1::uuid AND outlet_id=$2::uuid
		`, storeA, newOutletA).Scan(&rows, &enabled); err != nil {
			return err
		}
		if rows != 0 || enabled != 0 {
			return fmt.Errorf("new outlet guard rows/enabled=%d/%d, want fail-closed absence", rows, enabled)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.mapping_guard_policy (
			  tenant_id,store_id,outlet_id,guard_key,enabled,updated_by_actor_id
			)
			SELECT $1::uuid,$2::uuid,$3::uuid,configured.guard_key,false,$4
			FROM (VALUES
			  ('mapping.suggestions.enabled'),
			  ('mapping.gemini.enabled'),
			  ('mapping.profile.activation.enabled'),
			  ('mapping.emergency_stop')
			) AS configured(guard_key)
		`, tenantA, storeA, newOutletA, actorA); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatalf("verify and configure fail-closed guards for new outlet: %v", err)
	}

	tenantB := uuid.NewString()
	storeB := uuid.NewString()
	outletB := uuid.NewString()
	actorB := uuid.NewString()
	insertV2035StoreOutlet(t, ctx, fixture.Runtime, tenantB, storeB, outletB, actorB, uuid.NewString())
	err = WithTenant(ctx, fixture.Runtime, TenantContext{
		TenantID: tenantB, ActorID: actorB, RequestID: uuid.NewString(),
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO public.mapping_guard_policy (
			  tenant_id,store_id,outlet_id,guard_key,enabled,updated_by_actor_id
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,'mapping.suggestions.enabled',true,$4
			)
		`, tenantB, storeB, outletB, actorB)
		return err
	})
	if err != nil {
		t.Fatalf("configure cross-tenant mapping guard: %v", err)
	}

	var noContextRows int
	if err := fixture.Runtime.QueryRow(ctx, `SELECT count(*) FROM public.mapping_guard_policy`).Scan(&noContextRows); err != nil {
		t.Fatalf("mapping guard read without tenant context: %v", err)
	}
	if noContextRows != 0 {
		t.Fatalf("mapping guard rows without context=%d, want 0", noContextRows)
	}

	err = WithTenant(ctx, fixture.Runtime, TenantContext{
		TenantID: tenantA, ActorID: actorA, RequestID: uuid.NewString(),
	}, func(ctx context.Context, tx Tx) error {
		var ownRows, crossRows int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM public.mapping_guard_policy
			WHERE tenant_id=$1::uuid AND outlet_id=$2::uuid
		`, tenantA, newOutletA).Scan(&ownRows); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM public.mapping_guard_policy
			WHERE tenant_id=$1::uuid AND outlet_id=$2::uuid
		`, tenantB, outletB).Scan(&crossRows); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE public.mapping_guard_policy
			SET enabled=true, version=version+1, updated_at=now()
			WHERE tenant_id=$1::uuid AND outlet_id=$2::uuid
		`, tenantB, outletB)
		if err != nil {
			return err
		}
		if ownRows != 4 || crossRows != 0 || tag.RowsAffected() != 0 {
			return fmt.Errorf(
				"tenant/cross/update rows=%d/%d/%d, want 4/0/0",
				ownRows,
				crossRows,
				tag.RowsAffected(),
			)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("mapping guard cross-tenant isolation: %v", err)
	}

	_, err = fixture.Runtime.Exec(ctx, `
		INSERT INTO public.mapping_guard_policy (
			tenant_id,store_id,outlet_id,guard_key,enabled,updated_by_actor_id
		) VALUES ($1::uuid,$2::uuid,$3::uuid,'mapping.suggestions.enabled',true,$4)
	`, tenantA, storeA, oldOutletA, actorA)
	if sqlStateV2035(err) != "42501" {
		t.Fatalf("mapping guard insert without context SQLSTATE=%q: %v", sqlStateV2035(err), err)
	}

	_, err = fixture.Runtime.Exec(ctx, `
		SELECT * FROM public.resolve_mapping_run_worker_scope_v1($1::uuid)
	`, uuid.NewString())
	if sqlStateV2035(err) != "42501" {
		t.Fatalf("worker resolver without exact platform context SQLSTATE=%q: %v", sqlStateV2035(err), err)
	}
}

func assertV2035MappingCatalogSecurity(t *testing.T, ctx context.Context, database Beginner) {
	t.Helper()
	pool, ok := database.(interface {
		Query(context.Context, string, ...any) (pgx.Rows, error)
		QueryRow(context.Context, string, ...any) pgx.Row
	})
	if !ok {
		t.Fatalf("unexpected V2-035 database fixture %T", database)
	}
	rows, err := pool.Query(ctx, `
		SELECT class.relname, owner.rolname, class.relrowsecurity,
			class.relforcerowsecurity
		FROM pg_catalog.pg_class AS class
		JOIN pg_catalog.pg_namespace AS namespace
		  ON namespace.oid=class.relnamespace
		JOIN pg_catalog.pg_roles AS owner ON owner.oid=class.relowner
		WHERE namespace.nspname='public'
		  AND class.relname = ANY($1::text[])
		ORDER BY class.relname
	`, []string{"mapping_guard_policy", "mapping_profile", "mapping_run", "mapping_suggestion"})
	if err != nil {
		t.Fatalf("query V2-035 relation security: %v", err)
	}
	defer rows.Close()
	seen := 0
	for rows.Next() {
		var table, owner string
		var rls, forced bool
		if err := rows.Scan(&table, &owner, &rls, &forced); err != nil {
			t.Fatalf("scan V2-035 relation security: %v", err)
		}
		if owner != "zapna_core_owner" || !rls || !forced {
			t.Errorf("%s owner/RLS/forced=%s/%t/%t", table, owner, rls, forced)
		}
		seen++
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate V2-035 relation security: %v", err)
	}
	if seen != 4 {
		t.Fatalf("V2-035 relation security rows=%d, want 4", seen)
	}

	actorColumns := map[string]struct{}{
		"mapping_guard_policy.updated_by_actor_id": {},
		"mapping_profile.approved_by_actor_id":     {},
		"mapping_run.created_by_actor_id":          {},
		"mapping_suggestion.reviewed_by_actor_id":  {},
	}
	rows, err = pool.Query(ctx, `
		SELECT table_name, column_name, data_type
		FROM information_schema.columns
		WHERE table_schema='public'
		  AND (table_name || '.' || column_name) = ANY($1::text[])
		ORDER BY table_name, column_name
	`, []string{
		"mapping_guard_policy.updated_by_actor_id",
		"mapping_profile.approved_by_actor_id",
		"mapping_run.created_by_actor_id",
		"mapping_suggestion.reviewed_by_actor_id",
	})
	if err != nil {
		t.Fatalf("query V2-035 actor-reference columns: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var table, column, dataType string
		if err := rows.Scan(&table, &column, &dataType); err != nil {
			t.Fatalf("scan V2-035 actor-reference column: %v", err)
		}
		key := table + "." + column
		if _, exists := actorColumns[key]; !exists {
			t.Errorf("unexpected V2-035 actor-reference column %q", key)
			continue
		}
		if dataType != "text" {
			t.Errorf("%s type=%q, want text", key, dataType)
		}
		delete(actorColumns, key)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate V2-035 actor-reference columns: %v", err)
	}
	if len(actorColumns) != 0 {
		t.Fatalf("missing V2-035 actor-reference columns: %v", actorColumns)
	}

	var actorConstraints int
	if err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM pg_catalog.pg_constraint
		WHERE conname = ANY($1::text[])
	`, []string{
		"mapping_guard_policy_actor_check",
		"mapping_profile_approved_actor_check",
		"mapping_run_created_actor_check",
		"mapping_suggestion_reviewed_actor_check",
	}).Scan(&actorConstraints); err != nil {
		t.Fatalf("inspect V2-035 actor-reference constraints: %v", err)
	}
	if actorConstraints != 4 {
		t.Fatalf("V2-035 actor-reference constraints=%d, want 4", actorConstraints)
	}

	for _, table := range []string{"mapping_run", "mapping_suggestion", "mapping_profile", "mapping_guard_policy"} {
		var publicAny, runtimeSelect, runtimeInsert, runtimeDelete, runtimeTruncate bool
		if err := pool.QueryRow(ctx, `
			SELECT
			  EXISTS (
			    SELECT 1
			    FROM aclexplode(
			      COALESCE(class.relacl, acldefault('r', class.relowner))
			    ) AS privilege
			    WHERE privilege.grantee=0
			  ),
			  has_table_privilege('zapna_core_runtime', 'public.' || $1, 'SELECT'),
			  has_table_privilege('zapna_core_runtime', 'public.' || $1, 'INSERT'),
			  has_table_privilege('zapna_core_runtime', 'public.' || $1, 'DELETE'),
			  has_table_privilege('zapna_core_runtime', 'public.' || $1, 'TRUNCATE')
			FROM pg_catalog.pg_class AS class
			JOIN pg_catalog.pg_namespace AS namespace
			  ON namespace.oid=class.relnamespace
			WHERE namespace.nspname='public' AND class.relname=$1
		`, table).Scan(&publicAny, &runtimeSelect, &runtimeInsert, &runtimeDelete, &runtimeTruncate); err != nil {
			t.Fatalf("inspect %s ACL: %v", table, err)
		}
		if publicAny || !runtimeSelect || !runtimeInsert || runtimeDelete || runtimeTruncate {
			t.Errorf(
				"%s public/select/insert/delete/truncate=%t/%t/%t/%t/%t",
				table,
				publicAny,
				runtimeSelect,
				runtimeInsert,
				runtimeDelete,
				runtimeTruncate,
			)
		}
	}
	var publicExecute, runtimeExecute bool
	if err := pool.QueryRow(ctx, `
		SELECT
		  EXISTS (
		    SELECT 1
		    FROM pg_catalog.pg_proc AS procedure
		    CROSS JOIN LATERAL aclexplode(
		      COALESCE(procedure.proacl, acldefault('f', procedure.proowner))
		    ) AS privilege
		    WHERE procedure.oid =
		      'public.resolve_mapping_run_worker_scope_v1(uuid)'::regprocedure
		      AND privilege.grantee=0
		      AND privilege.privilege_type='EXECUTE'
		  ),
		  has_function_privilege('zapna_core_runtime', 'public.resolve_mapping_run_worker_scope_v1(uuid)', 'EXECUTE')
	`).Scan(&publicExecute, &runtimeExecute); err != nil {
		t.Fatalf("inspect V2-035 worker resolver ACL: %v", err)
	}
	if publicExecute || !runtimeExecute {
		t.Fatalf("worker resolver public/runtime execute=%t/%t", publicExecute, runtimeExecute)
	}
}

func insertV2035StoreOutlet(
	t *testing.T,
	ctx context.Context,
	database Beginner,
	tenantID, storeID, outletID, actorID, requestID string,
) {
	t.Helper()
	err := WithTenant(ctx, database, TenantContext{
		TenantID: tenantID, ActorID: actorID, RequestID: requestID,
	}, func(ctx context.Context, tx Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.store (tenant_id,store_id,name,status)
			VALUES ($1::uuid,$2::uuid,'mapping store','active')
		`, tenantID, storeID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO public.outlet (tenant_id,store_id,outlet_id,name,status)
			VALUES ($1::uuid,$2::uuid,$3::uuid,'mapping outlet','active')
		`, tenantID, storeID, outletID)
		return err
	})
	if err != nil {
		t.Fatalf("insert V2-035 store/outlet fixture: %v", err)
	}
}

func sqlStateV2035(err error) string {
	if err == nil {
		return ""
	}
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		return postgresError.Code
	}
	return ""
}
