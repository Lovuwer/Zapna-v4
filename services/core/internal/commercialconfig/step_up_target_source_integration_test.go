//go:build integration

package commercialconfig

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/tenantscope"
)

const commercialTenantPolicyExpression = `(tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)`

func TestPostgresStepUpTargetFactsSourceIntegration(t *testing.T) {
	ctx, pool := openCommercialIntegrationFixture(t, "v2039-step-up-target")
	assertCommercialTargetRuntimeAuthority(t, ctx, pool)

	withoutRevision := newCommercialIntegrationScope()
	withRevision := newCommercialIntegrationScope()
	sameIDsOtherTenant := tenantscope.Scope{
		TenantID: uuid.NewString(),
		StoreID:  withRevision.StoreID,
		OutletID: withRevision.OutletID,
	}
	onlyOtherTenant := newCommercialIntegrationScope()
	probeOnlyOtherTenant := tenantscope.Scope{
		TenantID: uuid.NewString(),
		StoreID:  onlyOtherTenant.StoreID,
		OutletID: onlyOtherTenant.OutletID,
	}

	for _, scope := range []tenantscope.Scope{
		withoutRevision,
		withRevision,
		sameIDsOtherTenant,
		onlyOtherTenant,
	} {
		seedCommercialRevisionScope(t, ctx, pool, integrationRevisionScope(scope))
	}
	for _, facts := range []Facts{
		integrationCommercialFacts(withRevision, 1),
		integrationCommercialFacts(withRevision, 9),
		integrationCommercialFacts(withRevision, 4),
		integrationCommercialFacts(sameIDsOtherTenant, 27),
		integrationCommercialFacts(onlyOtherTenant, 31),
	} {
		insertCommercialIntegrationFacts(t, ctx, pool, facts)
	}

	source := NewPostgresStepUpTargetFactsSource(pool)
	t.Run("outlet_absent", func(t *testing.T) {
		absent := withoutRevision
		absent.OutletID = uuid.NewString()
		got, err := source.LoadCommercialConfigurationTargetFacts(
			ctx,
			integrationCommercialTargetLookup(absent),
		)
		if err != nil {
			t.Fatal(err)
		}
		if got != (authstepup.CommercialConfigurationTargetFacts{}) {
			t.Fatal("absent outlet returned nonzero facts")
		}
	})

	t.Run("existing_outlet_without_revision_is_version_zero", func(t *testing.T) {
		got, err := source.LoadCommercialConfigurationTargetFacts(
			ctx,
			integrationCommercialTargetLookup(withoutRevision),
		)
		if err != nil {
			t.Fatal(err)
		}
		if !got.OutletExists ||
			!got.Scope.Matches(withoutRevision) ||
			got.CurrentVersion != 0 {
			t.Fatal("existing outlet without revision returned incorrect facts")
		}
	})

	t.Run("greatest_exact_scope_revision", func(t *testing.T) {
		got, err := source.LoadCommercialConfigurationTargetFacts(
			ctx,
			integrationCommercialTargetLookup(withRevision),
		)
		if err != nil {
			t.Fatal(err)
		}
		if !got.OutletExists ||
			!got.Scope.Matches(withRevision) ||
			got.CurrentVersion != 9 {
			t.Fatal("source did not return the greatest exact-scope revision")
		}
	})

	t.Run("same_store_and_outlet_ids_in_second_tenant_do_not_leak", func(t *testing.T) {
		got, err := source.LoadCommercialConfigurationTargetFacts(
			ctx,
			integrationCommercialTargetLookup(withRevision),
		)
		if err != nil {
			t.Fatal(err)
		}
		if !got.OutletExists || got.CurrentVersion != 9 || !got.Scope.Matches(withRevision) {
			t.Fatal("second-tenant revision changed exact-tenant facts")
		}

		absent, err := source.LoadCommercialConfigurationTargetFacts(
			ctx,
			integrationCommercialTargetLookup(probeOnlyOtherTenant),
		)
		if err != nil {
			t.Fatal(err)
		}
		if absent != (authstepup.CommercialConfigurationTargetFacts{}) {
			t.Fatal("tenant without the same-ID outlet observed another tenant")
		}
	})

	t.Run("cancellation_and_timeout_fail_safely", func(t *testing.T) {
		cancelledContext, cancel := context.WithCancel(ctx)
		cancel()
		_, err := source.LoadCommercialConfigurationTargetFacts(
			cancelledContext,
			integrationCommercialTargetLookup(withRevision),
		)
		assertCommercialTargetContextFailure(t, err, context.Canceled)

		expiredContext, expire := context.WithDeadline(ctx, time.Now().Add(-time.Second))
		defer expire()
		_, err = source.LoadCommercialConfigurationTargetFacts(
			expiredContext,
			integrationCommercialTargetLookup(withRevision),
		)
		assertCommercialTargetContextFailure(t, err, context.DeadlineExceeded)
	})

	t.Run("database_failure_fails_safely", func(t *testing.T) {
		pool.Close()
		_, err := source.LoadCommercialConfigurationTargetFacts(
			ctx,
			integrationCommercialTargetLookup(withRevision),
		)
		if !errors.Is(err, ErrCurrentRead) {
			t.Fatalf("error = %v, want safe database failure", err)
		}
		for _, unsafe := range []string{
			"SELECT ",
			"public.outlet",
			"commerce_configuration_revision",
		} {
			if strings.Contains(err.Error(), unsafe) {
				t.Fatalf("database failure exposed storage detail %q: %v", unsafe, err)
			}
		}
	})
}

func assertCommercialTargetRuntimeAuthority(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	t.Helper()

	var sessionUser, currentUser string
	var canLogin, superuser, inherit, createRole, createDB, replication, bypassRLS bool
	if err := pool.QueryRow(ctx, `
		SELECT session_user, current_user, role.rolcanlogin, role.rolsuper,
			role.rolinherit, role.rolcreaterole, role.rolcreatedb,
			role.rolreplication, role.rolbypassrls
		FROM pg_catalog.pg_roles AS role
		WHERE role.rolname = current_user
	`).Scan(
		&sessionUser,
		&currentUser,
		&canLogin,
		&superuser,
		&inherit,
		&createRole,
		&createDB,
		&replication,
		&bypassRLS,
	); err != nil {
		t.Fatal(err)
	}
	if sessionUser != currentUser ||
		!strings.HasPrefix(currentUser, "zapna_it_app_") ||
		!canLogin ||
		superuser ||
		!inherit ||
		createRole ||
		createDB ||
		replication ||
		bypassRLS {
		t.Fatal("commercial target fixture is not the production application/runtime identity")
	}

	var grantedRole string
	var adminOption, inheritOption, setOption bool
	var membershipCount int
	if err := pool.QueryRow(ctx, `
		SELECT granted.rolname, membership.admin_option,
			membership.inherit_option, membership.set_option,
			(SELECT count(*)
			 FROM pg_catalog.pg_auth_members AS all_membership
			 WHERE all_membership.member = member.oid)
		FROM pg_catalog.pg_roles AS member
		JOIN pg_catalog.pg_auth_members AS membership
			ON membership.member = member.oid
		JOIN pg_catalog.pg_roles AS granted
			ON granted.oid = membership.roleid
		WHERE member.rolname = current_user
	`).Scan(
		&grantedRole,
		&adminOption,
		&inheritOption,
		&setOption,
		&membershipCount,
	); err != nil {
		t.Fatal(err)
	}
	if grantedRole != "zapna_core_runtime" ||
		adminOption ||
		!inheritOption ||
		setOption ||
		membershipCount != 1 {
		t.Fatal("commercial target fixture runtime membership is not exact")
	}

	var riskyReachability int
	if err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM pg_catalog.pg_roles AS risky
		WHERE risky.rolname <> current_user
			AND (
				risky.rolname IN ('zapna_core_owner', 'zapna_core_migrator')
				OR risky.rolname LIKE '%admin%'
				OR risky.rolsuper
				OR risky.rolbypassrls
			)
			AND (
				pg_catalog.pg_has_role(session_user, risky.rolname, 'MEMBER')
				OR pg_catalog.pg_has_role(session_user, risky.rolname, 'SET')
			)
	`).Scan(&riskyReachability); err != nil {
		t.Fatal(err)
	}
	if riskyReachability != 0 {
		t.Fatal("commercial target fixture can reach a privileged role")
	}
	assertCommercialTargetCannotSetRole(t, ctx, pool, "zapna_core_owner")
	assertCommercialTargetCannotSetRole(t, ctx, pool, "zapna_core_migrator")

	assertCommercialTargetRelationAuthority(t, ctx, pool, commercialTargetRelationAuthority{
		relation:   "public.outlet",
		policyName: "outlet_tenant_isolation",
		privileges: []string{"INSERT", "SELECT", "UPDATE"},
	})
	assertCommercialTargetRelationAuthority(t, ctx, pool, commercialTargetRelationAuthority{
		relation:   "public.commerce_configuration_revision",
		policyName: "commerce_configuration_revision_tenant_isolation",
		privileges: []string{"INSERT", "SELECT"},
	})
}

type commercialTargetRelationAuthority struct {
	relation   string
	policyName string
	privileges []string
}

func assertCommercialTargetRelationAuthority(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	want commercialTargetRelationAuthority,
) {
	t.Helper()

	var owner string
	var rowSecurity, forceRowSecurity bool
	if err := pool.QueryRow(ctx, `
		SELECT owner.rolname, relation.relrowsecurity, relation.relforcerowsecurity
		FROM pg_catalog.pg_class AS relation
		JOIN pg_catalog.pg_roles AS owner ON owner.oid = relation.relowner
		WHERE relation.oid = $1::regclass
	`, want.relation).Scan(&owner, &rowSecurity, &forceRowSecurity); err != nil {
		t.Fatal(err)
	}
	if owner != "zapna_core_owner" ||
		owner == currentCommercialTargetUser(t, ctx, pool) ||
		!rowSecurity ||
		!forceRowSecurity {
		t.Fatalf("relation %s does not preserve non-owner forced-RLS authority", want.relation)
	}

	privilegeRows, err := pool.Query(ctx, `
		SELECT grantee.rolname, privilege.privilege_type, privilege.is_grantable
		FROM pg_catalog.pg_class AS relation
		CROSS JOIN LATERAL pg_catalog.aclexplode(
			COALESCE(relation.relacl, pg_catalog.acldefault('r', relation.relowner))
		) AS privilege
		JOIN pg_catalog.pg_roles AS grantee ON grantee.oid = privilege.grantee
		WHERE relation.oid = $1::regclass
			AND privilege.grantee <> relation.relowner
		ORDER BY grantee.rolname, privilege.privilege_type
	`, want.relation)
	if err != nil {
		t.Fatal(err)
	}
	defer privilegeRows.Close()
	var gotPrivileges []string
	for privilegeRows.Next() {
		var grantee, privilege string
		var grantable bool
		if err := privilegeRows.Scan(&grantee, &privilege, &grantable); err != nil {
			t.Fatal(err)
		}
		if grantee != "zapna_core_runtime" || grantable {
			t.Fatalf("relation %s has an unexpected non-owner grant", want.relation)
		}
		gotPrivileges = append(gotPrivileges, privilege)
	}
	if err := privilegeRows.Err(); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(gotPrivileges) != fmt.Sprint(want.privileges) {
		t.Fatalf("relation %s runtime privileges are not exact", want.relation)
	}
	for _, privilege := range []string{
		"SELECT",
		"INSERT",
		"UPDATE",
		"DELETE",
		"TRUNCATE",
		"REFERENCES",
		"TRIGGER",
	} {
		var allowed bool
		if err := pool.QueryRow(
			ctx,
			`SELECT pg_catalog.has_table_privilege(current_user, $1, $2)`,
			want.relation,
			privilege,
		).Scan(&allowed); err != nil {
			t.Fatal(err)
		}
		if allowed != containsCommercialTargetPrivilege(want.privileges, privilege) {
			t.Fatalf("relation %s effective %s privilege is not exact", want.relation, privilege)
		}
	}

	var policyCount int
	var policyName string
	var command string
	var permissive, publicOnly bool
	var usingExpression, checkExpression string
	if err := pool.QueryRow(ctx, `
		SELECT count(*) OVER (), policy.polname, policy.polcmd, policy.polpermissive,
			policy.polroles = ARRAY[0::oid],
			pg_catalog.pg_get_expr(policy.polqual, policy.polrelid),
			pg_catalog.pg_get_expr(policy.polwithcheck, policy.polrelid)
		FROM pg_catalog.pg_policy AS policy
		WHERE policy.polrelid = $1::regclass
	`, want.relation).Scan(
		&policyCount,
		&policyName,
		&command,
		&permissive,
		&publicOnly,
		&usingExpression,
		&checkExpression,
	); err != nil {
		t.Fatal(err)
	}
	if policyCount != 1 ||
		policyName != want.policyName ||
		command != "*" ||
		!permissive ||
		!publicOnly ||
		usingExpression != commercialTenantPolicyExpression ||
		checkExpression != commercialTenantPolicyExpression {
		t.Fatalf("relation %s tenant policy is not exact", want.relation)
	}
}

func assertCommercialTargetCannotSetRole(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	role string,
) {
	t.Helper()
	connection, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Release()
	_, setRoleErr := connection.Exec(ctx, "SET ROLE "+role)
	if setRoleErr == nil {
		_, _ = connection.Exec(ctx, "RESET ROLE")
		t.Fatalf("commercial target fixture can SET ROLE %s", role)
	}
	var postgresError *pgconn.PgError
	if !errors.As(setRoleErr, &postgresError) || postgresError.Code != "42501" {
		t.Fatalf("SET ROLE %s failed without the expected denial", role)
	}
}

func currentCommercialTargetUser(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
) string {
	t.Helper()
	var currentUser string
	if err := pool.QueryRow(ctx, `SELECT current_user`).Scan(&currentUser); err != nil {
		t.Fatal(err)
	}
	return currentUser
}

func containsCommercialTargetPrivilege(privileges []string, candidate string) bool {
	for _, privilege := range privileges {
		if privilege == candidate {
			return true
		}
	}
	return false
}

func integrationCommercialFacts(scope tenantscope.Scope, version int64) Facts {
	return Facts{
		Scope:                              scope,
		Version:                            version,
		MinimumOrderSubtotalPaise:          10_000,
		DeliveryFeePaise:                   500,
		FreeDeliverySubtotalThresholdPaise: 20_000,
	}
}

func integrationCommercialTargetLookup(
	scope tenantscope.Scope,
) authstepup.CommercialConfigurationTargetFactsLookup {
	return authstepup.CommercialConfigurationTargetFactsLookup{
		Scope:     scope,
		RequestID: uuid.NewString(),
		ActorID:   "integration:v2-039-step-up-target",
	}
}

func assertCommercialTargetContextFailure(t *testing.T, err error, cause error) {
	t.Helper()
	if !errors.Is(err, ErrCurrentRead) || !errors.Is(err, cause) {
		t.Fatalf("context failure did not preserve its stable safe classification")
	}
	for _, unsafe := range []string{
		"SELECT ",
		"public.outlet",
		"commerce_configuration_revision",
	} {
		if strings.Contains(err.Error(), unsafe) {
			t.Fatal("context failure exposed commercial target storage details")
		}
	}
}
