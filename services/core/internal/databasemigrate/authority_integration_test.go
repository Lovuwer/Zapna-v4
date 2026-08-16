//go:build integration

package databasemigrate

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	coredb "github.com/zapna/core/internal/db"
)

const integrationCandidateSHA = "0000000000000000000000000000000000000000"
const statementLogProbePassword = "v2-004-statement-log-probe-password-7a6f9d3c"

type authorityIntegrationHarness struct {
	clusterConfig       *pgx.ConnConfig
	databaseName        string
	siblingDatabaseName string
	applicationRole     string
	applicationPassword string
	migratorPassword    string
	migrationDirectory  string
	evidenceDirectory   string
}

func TestAuthorityCutoverUpgradesHostileBaselineAndIsIdempotent(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	harness.migratorPassword = statementLogProbePassword
	ctx := context.Background()
	if err := UpToForFixture(ctx, harness.migratorURL(), harness.migrationDirectory, cutoverVersion); err == nil {
		t.Fatal("pre-cutover database satisfied the migration authority contract")
	}
	config := harness.authorityConfig()
	config.randomReader = bytes.NewReader(bytes.Repeat([]byte{0x2a}, 32))
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("cut over hostile baseline: %v", err)
	}
	idempotentConfig := config
	idempotentConfig.EvidenceOut = harness.evidencePath(idempotentConfig.ReleaseID, "authority.json")
	if err := Cutover(ctx, idempotentConfig); err != nil {
		t.Fatalf("idempotent cutover: %v", err)
	}
	if err := UpToForFixture(ctx, harness.migratorURL(), harness.migrationDirectory, cutoverVersion); err != nil {
		t.Fatalf("owner-switching migrator preflight: %v", err)
	}
	assertAuthorityCatalogContract(t, harness)
	assertRuntimeStockContinuityAndAuthorityIsolation(t, harness)
}

func TestAuthorityCutoverGrantsExactV2026RegistryBarrierAndIsIdempotent(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	beforeRows := v2026RegistryRowsJSON(t, harness)
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("cut over V2-026 registry authority: %v", err)
	}
	assertV2026RegistryExactState(t, harness)
	if afterRows := v2026RegistryRowsJSON(t, harness); afterRows != beforeRows {
		t.Fatal("V2-026 registry rows changed during authority cutover")
	}
	config := harness.authorityConfig()
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("idempotent V2-026 registry authority cutover: %v", err)
	}
	assertV2026RegistryExactState(t, harness)
	if afterRows := v2026RegistryRowsJSON(t, harness); afterRows != beforeRows {
		t.Fatal("V2-026 registry rows changed during idempotent cutover")
	}
}

func TestAuthorityCutoverRejectsV2026RegistryAuthorityDriftWithoutMutation(t *testing.T) {
	tests := []struct {
		name                     string
		exact                    bool
		verifyMigrationPreflight bool
		statement                func(*authorityIntegrationHarness) string
	}{
		{name: "broad relation SELECT", statement: func(*authorityIntegrationHarness) string {
			return `GRANT SELECT ON public.auth_step_up_action TO zapna_core_owner`
		}},
		{name: "relation INSERT", statement: func(*authorityIntegrationHarness) string {
			return `GRANT INSERT ON public.auth_step_up_action TO zapna_core_owner`
		}},
		{name: "relation UPDATE", statement: func(*authorityIntegrationHarness) string {
			return `GRANT UPDATE ON public.auth_step_up_action TO zapna_core_owner`
		}},
		{name: "relation DELETE", statement: func(*authorityIntegrationHarness) string {
			return `GRANT DELETE ON public.auth_step_up_action TO zapna_core_owner`
		}},
		{name: "relation TRUNCATE", statement: func(*authorityIntegrationHarness) string {
			return `GRANT TRUNCATE ON public.auth_step_up_action TO zapna_core_owner`
		}},
		{name: "relation REFERENCES", statement: func(*authorityIntegrationHarness) string {
			return `GRANT REFERENCES ON public.auth_step_up_action TO zapna_core_owner`
		}},
		{name: "relation TRIGGER", statement: func(*authorityIntegrationHarness) string {
			return `GRANT TRIGGER ON public.auth_step_up_action TO zapna_core_owner`
		}},
		{name: "legacy RLS enabled", statement: func(*authorityIntegrationHarness) string {
			return `ALTER TABLE public.auth_step_up_action ENABLE ROW LEVEL SECURITY`
		}},
		{name: "legacy FORCE RLS", statement: func(*authorityIntegrationHarness) string {
			return `ALTER TABLE public.auth_step_up_action FORCE ROW LEVEL SECURITY`
		}},
		{name: "legacy extra policy", statement: func(*authorityIntegrationHarness) string {
			return `CREATE POLICY auth_step_up_action_hostile ON public.auth_step_up_action USING (true)`
		}},
		{name: "partial column ACL", exact: true, statement: func(*authorityIntegrationHarness) string {
			return `REVOKE SELECT (action_key) ON public.auth_step_up_action FROM zapna_core_owner`
		}},
		{name: "excess column ACL", exact: true, statement: func(*authorityIntegrationHarness) string {
			return `GRANT SELECT (disabled_at) ON public.auth_step_up_action TO zapna_core_owner`
		}},
		{name: "column grant option", exact: true, statement: func(*authorityIntegrationHarness) string {
			return `GRANT SELECT (action_key) ON public.auth_step_up_action TO zapna_core_owner WITH GRANT OPTION`
		}},
		{name: "wrong column grantee", exact: true, statement: func(*authorityIntegrationHarness) string {
			return `GRANT SELECT (action_key) ON public.auth_step_up_action TO zapna_core_runtime`
		}},
		{name: "default ACL", statement: func(harness *authorityIntegrationHarness) string {
			return `ALTER DEFAULT PRIVILEGES FOR ROLE ` + quoteIdentifier(harness.applicationRole) +
				` GRANT SELECT ON TABLES TO zapna_core_owner`
		}},
		{name: "RLS disabled exact", exact: true, statement: func(*authorityIntegrationHarness) string {
			return `ALTER TABLE public.auth_step_up_action DISABLE ROW LEVEL SECURITY`
		}},
		{name: "FORCE RLS exact", exact: true, statement: func(*authorityIntegrationHarness) string {
			return `ALTER TABLE public.auth_step_up_action FORCE ROW LEVEL SECURITY`
		}},
		{name: "missing policy", exact: true, statement: func(*authorityIntegrationHarness) string {
			return `DROP POLICY auth_step_up_action_v2026_import_control_room_owner ON public.auth_step_up_action`
		}},
		{name: "extra policy", exact: true, statement: func(*authorityIntegrationHarness) string {
			return `CREATE POLICY auth_step_up_action_hostile ON public.auth_step_up_action USING (true)`
		}},
		{name: "wrong policy name", exact: true, statement: func(*authorityIntegrationHarness) string {
			return `ALTER POLICY auth_step_up_action_v2026_import_control_room_owner ON public.auth_step_up_action RENAME TO auth_step_up_action_hostile`
		}},
		{name: "wrong policy role", exact: true, statement: func(*authorityIntegrationHarness) string {
			return `ALTER POLICY auth_step_up_action_v2026_import_control_room_owner ON public.auth_step_up_action TO zapna_core_runtime`
		}},
		{name: "wrong policy command", exact: true, statement: func(*authorityIntegrationHarness) string {
			return `DROP POLICY auth_step_up_action_v2026_import_control_room_owner ON public.auth_step_up_action;
				CREATE POLICY auth_step_up_action_v2026_import_control_room_owner ON public.auth_step_up_action
				AS PERMISSIVE FOR SELECT TO zapna_core_owner USING (true)`
		}},
		{name: "restrictive policy", exact: true, statement: func(*authorityIntegrationHarness) string {
			return `DROP POLICY auth_step_up_action_v2026_import_control_room_owner ON public.auth_step_up_action;
				CREATE POLICY auth_step_up_action_v2026_import_control_room_owner ON public.auth_step_up_action
				AS RESTRICTIVE FOR ALL TO zapna_core_owner USING (true) WITH CHECK (true)`
		}},
		{name: "widened predicate", exact: true, statement: func(*authorityIntegrationHarness) string {
			return `ALTER POLICY auth_step_up_action_v2026_import_control_room_owner
				ON public.auth_step_up_action USING (true) WITH CHECK (true)`
		}},
		{name: "mismatched predicate", exact: true, statement: func(*authorityIntegrationHarness) string {
			return `ALTER POLICY auth_step_up_action_v2026_import_control_room_owner
				ON public.auth_step_up_action USING (action_key = 'catalog_import_apply')
				WITH CHECK (action_key = 'catalog_import_approve')`
		}},
		{
			name:                     "same-name altered check constraint",
			verifyMigrationPreflight: true,
			statement: func(*authorityIntegrationHarness) string {
				return `ALTER TABLE public.auth_step_up_action
					DROP CONSTRAINT auth_step_up_action_registry_version_check;
					ALTER TABLE public.auth_step_up_action
					ADD CONSTRAINT auth_step_up_action_registry_version_check
					CHECK (registry_version >= 0)`
			},
		},
		{
			name:                     "same-name altered index",
			verifyMigrationPreflight: true,
			statement: func(*authorityIntegrationHarness) string {
				return `DROP INDEX public.auth_step_up_action_registry_version_idx;
					CREATE INDEX auth_step_up_action_registry_version_idx
					ON public.auth_step_up_action (registry_version DESC)`
			},
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			harness := newAuthorityIntegrationHarness(t, false)
			if testCase.exact {
				if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
					t.Fatalf("establish exact V2-026 registry authority: %v", err)
				}
			}
			execAuthorityAdmin(t, harness, testCase.statement(harness))
			assertCutoverPreflightRejectsWithoutMutation(t, harness)
			if testCase.verifyMigrationPreflight {
				assertMigrationPreflightRejectsWithoutMutation(t, harness)
			}
		})
	}
}

func TestV2026RegistryOwnerPolicyAllowsSixKeysAndDeniesUnrelatedRows(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("cut over V2-026 registry authority: %v", err)
	}
	assertV2026RegistryOwnerPolicy(t, harness)
}

func TestAuthorityCutoverRollsBackV2026RegistryBarrierAndRetries(t *testing.T) {
	for _, mutationClass := range []string{
		"v2_026_registry_policy",
		"v2_026_registry_rls",
		"v2_026_registry_acl",
	} {
		t.Run(mutationClass, func(t *testing.T) {
			harness := newAuthorityIntegrationHarness(t, false)
			before := authorityStateFingerprint(t, harness)
			config := harness.authorityConfig()
			config.afterMutation = func(observed string) error {
				if observed == mutationClass {
					return errInjectedAuthorityMutation
				}
				return nil
			}
			if err := Cutover(context.Background(), config); !errors.Is(err, errInjectedAuthorityMutation) {
				t.Fatalf("injected %s failure = %v", mutationClass, err)
			}
			if after := authorityStateFingerprint(t, harness); after != before {
				t.Fatalf("%s failure did not roll back V2-026 policy, RLS, ACL, rows, and evidence state", mutationClass)
			}
			config.afterMutation = nil
			if err := Cutover(context.Background(), config); err != nil {
				t.Fatalf("retry %s V2-026 registry cutover: %v", mutationClass, err)
			}
			assertV2026RegistryExactState(t, harness)
		})
	}
}

func TestV2026ImportPermissionsRepositoryHeadFreshAndConflictConvergence(t *testing.T) {
	for _, preseed := range []bool{false, true} {
		name := "fresh"
		if preseed {
			name = "application-owner-preseeded"
		}
		t.Run(name, func(t *testing.T) {
			harness := newAuthorityIntegrationHarness(t, false)
			if preseed {
				preseedV2026RegistryRows(t, harness)
			}
			unrelatedBefore := v2026RegistryUnrelatedRowsJSON(t, harness)
			if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
				t.Fatalf("cut over V2-026 registry authority: %v", err)
			}
			assertV2026RegistryExactState(t, harness)
			if err := Up(context.Background(), harness.migratorURL(), harness.migrationDirectory); err != nil {
				t.Fatalf("migrate V2-026 registry fixture to repository head: %v", err)
			}
			assertV2026RepositoryHeadRows(t, harness)
			assertV2026RegistryExactState(t, harness)
			assertV2026RegistryOwnerPolicy(t, harness)
			if unrelatedAfter := v2026RegistryUnrelatedRowsJSON(t, harness); unrelatedAfter != unrelatedBefore {
				t.Fatal("repository-head convergence mutated unrelated V2-026 registry rows")
			}
			assertV2026MigrationHash(t, harness.migrationDirectory)
		})
	}
}

func TestAuthorityCutoverAdoptsHistoricalCatalogMigrationOwnership(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("establish prior cut-over fixture: %v", err)
	}
	prepareHistoricalCatalogMigrationAuthority(t, harness)

	beforeDatabase, err := sql.Open("pgx", harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	beforeSecurity, err := loadCatalogMigrationSecuritySHA256(ctx, beforeDatabase)
	if err != nil {
		_ = beforeDatabase.Close()
		t.Fatalf("read historical catalog migration security: %v", err)
	}
	if err := validateCatalogMigrationAuthority(
		ctx,
		beforeDatabase,
		harness.applicationRole,
	); err != nil {
		_ = beforeDatabase.Close()
		t.Fatalf("establish exact historical catalog authority: %v", err)
	}
	if err := beforeDatabase.Close(); err != nil {
		t.Fatal(err)
	}

	config := harness.authorityConfig()
	config.ReleaseID = "integration-catalog-adoption"
	config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("adopt historical catalog migration authority: %v", err)
	}

	afterDatabase, err := sql.Open("pgx", harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	defer afterDatabase.Close()
	if err := validateCatalogMigrationAuthority(
		ctx,
		afterDatabase,
		ownerRole,
	); err != nil {
		t.Fatalf("validate adopted catalog migration authority: %v", err)
	}
	assertCatalogMigrationColumnACLIsEmpty(t, ctx, afterDatabase)
	afterSecurity, err := loadCatalogMigrationSecuritySHA256(ctx, afterDatabase)
	if err != nil {
		t.Fatalf("read adopted catalog migration security: %v", err)
	}
	if afterSecurity != beforeSecurity {
		t.Fatal("catalog ownership adoption changed RLS or policy state")
	}

	migrator, err := sql.Open("pgx", harness.migratorURL())
	if err != nil {
		t.Fatal(err)
	}
	defer migrator.Close()
	for _, statement := range []string{
		"SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL READ COMMITTED",
		"SET search_path TO pg_catalog, public, pg_temp",
		"SET row_security = on",
		"SET ROLE " + ownerRole,
	} {
		if _, err := migrator.ExecContext(ctx, statement); err != nil {
			t.Fatalf("establish owner-switching catalog probe: %v", err)
		}
	}
	transaction, err := migrator.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer transaction.Rollback()
	for _, relation := range []string{
		"product",
		"catalog_publish_approval_evidence",
	} {
		if _, err := transaction.ExecContext(
			ctx,
			"ALTER TABLE public."+quoteIdentifier(relation)+
				" ADD COLUMN v2_004_catalog_owner_probe boolean",
		); err != nil {
			t.Fatalf("owner-switching %s DDL probe: %v", relation, err)
		}
	}
}

func TestAuthorityCutoverAdoptsPriorOutletAuthorityAndRejectsHostileACL(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("establish accepted authority: %v", err)
	}
	execAuthorityAdmin(t, harness, `
		ALTER TABLE public.outlet
			OWNER TO `+quoteIdentifier(harness.applicationRole)+`;
		REVOKE ALL ON TABLE public.outlet
			FROM PUBLIC, `+runtimeRole+`, `+migratorRole+`, `+ownerRole+`,
				`+quoteIdentifier(harness.applicationRole)+`;
		GRANT REFERENCES ON TABLE public.outlet TO `+ownerRole+`;
	`)

	database, err := sql.Open("pgx", harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	beforeSecurity, err := loadCatalogMigrationSecuritySHA256(ctx, database)
	if err != nil {
		_ = database.Close()
		t.Fatalf("read prior outlet security: %v", err)
	}
	if err := validateCatalogMigrationAuthorityOwners(
		ctx,
		database,
		catalogMigrationOwnerForCutoverPhase(
			cutoverOwnershipOutletAdoption,
			harness.applicationRole,
		),
	); err != nil {
		_ = database.Close()
		t.Fatalf("establish exact prior outlet authority: %v", err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	execAuthorityAdmin(t, harness, `GRANT SELECT ON TABLE public.outlet TO PUBLIC`)
	hostileConfig := harness.authorityConfig()
	hostileConfig.ReleaseID = "integration-hostile-outlet-adoption"
	hostileConfig.EvidenceOut = harness.evidencePath(hostileConfig.ReleaseID, "authority.json")
	if err := Cutover(ctx, hostileConfig); err == nil {
		t.Fatal("hostile prior outlet ACL was accepted")
	}
	database, err = sql.Open("pgx", harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	var failedOwner string
	if err := database.QueryRowContext(ctx, `
		SELECT pg_catalog.pg_get_userbyid(class.relowner)
		FROM pg_catalog.pg_class AS class
		WHERE class.oid = 'public.outlet'::pg_catalog.regclass
	`).Scan(&failedOwner); err != nil {
		_ = database.Close()
		t.Fatal(err)
	}
	failedACL, err := loadRelationACL(ctx, database, "outlet")
	if err != nil {
		_ = database.Close()
		t.Fatal(err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}
	if failedOwner != harness.applicationRole || !sameACL(failedACL, []aclState{
		{Grantee: "PUBLIC", Privilege: "SELECT"},
		{Grantee: ownerRole, Privilege: "REFERENCES"},
	}) {
		t.Fatalf("failed outlet adoption mutated owner=%s ACL=%#v", failedOwner, failedACL)
	}

	execAuthorityAdmin(t, harness, `REVOKE SELECT ON TABLE public.outlet FROM PUBLIC`)
	retryConfig := harness.authorityConfig()
	retryConfig.ReleaseID = "integration-outlet-adoption-retry"
	retryConfig.EvidenceOut = harness.evidencePath(retryConfig.ReleaseID, "authority.json")
	if err := Cutover(ctx, retryConfig); err != nil {
		t.Fatalf("adopt exact prior outlet authority after retry: %v", err)
	}

	database, err = sql.Open("pgx", harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := validateCatalogMigrationAuthority(ctx, database, ownerRole); err != nil {
		t.Fatalf("validate adopted outlet authority: %v", err)
	}
	afterSecurity, err := loadCatalogMigrationSecuritySHA256(ctx, database)
	if err != nil {
		t.Fatal(err)
	}
	if afterSecurity != beforeSecurity {
		t.Fatal("outlet adoption changed RLS, policy, or column ACL")
	}
}

func TestAuthorityCutoverAdoptsV2025ApprovalEvidenceAuthority(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("establish accepted prior catalog authority: %v", err)
	}
	execAuthorityAdmin(t, harness, `
		ALTER TABLE public.outlet
			OWNER TO `+quoteIdentifier(harness.applicationRole)+`;
		REVOKE ALL ON TABLE public.outlet
			FROM PUBLIC, `+runtimeRole+`, `+migratorRole+`, `+ownerRole+`,
				`+quoteIdentifier(harness.applicationRole)+`;
		GRANT REFERENCES ON TABLE public.outlet TO `+ownerRole+`;
		ALTER TABLE public.catalog_publish_approval_evidence
			OWNER TO `+quoteIdentifier(harness.applicationRole)+`;
		REVOKE ALL ON TABLE public.catalog_publish_approval_evidence
			FROM PUBLIC, `+runtimeRole+`, `+migratorRole+`, `+ownerRole+`,
				`+quoteIdentifier(harness.applicationRole)+`;
	`)

	database, err := sql.Open("pgx", harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	beforeSecurity, err := loadCatalogMigrationSecuritySHA256(ctx, database)
	if err != nil {
		_ = database.Close()
		t.Fatalf("read prior V2-025 approval-evidence security: %v", err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	config := harness.authorityConfig()
	config.ReleaseID = "integration-v2-025-approval-evidence-adoption"
	config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("adopt V2-025 approval-evidence authority: %v", err)
	}

	database, err = sql.Open("pgx", harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	var owner string
	if err := database.QueryRowContext(ctx, `
		SELECT pg_catalog.pg_get_userbyid(class.relowner)
		FROM pg_catalog.pg_class AS class
		WHERE class.oid =
			'public.catalog_publish_approval_evidence'::pg_catalog.regclass
	`).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	if owner != ownerRole {
		t.Fatalf("approval-evidence owner = %s, want %s", owner, ownerRole)
	}
	acl, err := loadRelationACL(
		ctx,
		database,
		"catalog_publish_approval_evidence",
	)
	if err != nil {
		t.Fatal(err)
	}
	wantACL := []aclState{
		{Grantee: runtimeRole, Privilege: "INSERT"},
		{Grantee: runtimeRole, Privilege: "SELECT"},
		{Grantee: runtimeRole, Privilege: "UPDATE"},
	}
	if !sameACL(acl, wantACL) {
		t.Fatalf("approval-evidence runtime ACL = %#v, want %#v", acl, wantACL)
	}
	afterSecurity, err := loadCatalogMigrationSecuritySHA256(ctx, database)
	if err != nil {
		t.Fatal(err)
	}
	if afterSecurity != beforeSecurity {
		t.Fatal("approval-evidence adoption changed RLS, policy, or column ACL")
	}
}

func TestAuthorityCutoverRejectsCatalogColumnACLAndRetries(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	staleRole := "zapna_stale_" +
		strings.TrimPrefix(harness.siblingDatabaseName, "zapna_sibling_")
	execAuthorityAdmin(t, harness, `
		CREATE ROLE `+quoteIdentifier(staleRole)+`
			NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE
			NOREPLICATION NOINHERIT;
		GRANT SELECT (display_name) ON TABLE public.product TO `+
		quoteIdentifier(staleRole)+`;
	`)
	before := authorityStateFingerprint(t, harness)
	if err := Cutover(ctx, harness.authorityConfig()); err == nil {
		t.Fatal("catalog stale-role column ACL was accepted")
	}
	if after := authorityStateFingerprint(t, harness); after != before {
		t.Fatal("catalog column ACL preflight rejection mutated catalog state")
	}

	execAuthorityAdmin(t, harness, `
		REVOKE SELECT (display_name) ON TABLE public.product FROM `+
		quoteIdentifier(staleRole)+`;
		DROP ROLE `+quoteIdentifier(staleRole)+`;
	`)
	retryConfig := harness.authorityConfig()
	retryConfig.ReleaseID = "integration-catalog-column-acl-retry"
	retryConfig.EvidenceOut = harness.evidencePath(
		retryConfig.ReleaseID,
		"authority.json",
	)
	if err := Cutover(ctx, retryConfig); err != nil {
		t.Fatalf("retry after removing catalog column ACL: %v", err)
	}
	idempotentConfig := harness.authorityConfig()
	idempotentConfig.ReleaseID = "integration-catalog-column-acl-idempotent"
	idempotentConfig.EvidenceOut = harness.evidencePath(
		idempotentConfig.ReleaseID,
		"authority.json",
	)
	if err := Cutover(ctx, idempotentConfig); err != nil {
		t.Fatalf("idempotent catalog column ACL cutover: %v", err)
	}

	database, err := sql.Open("pgx", harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := validateCatalogMigrationAuthority(
		ctx,
		database,
		ownerRole,
	); err != nil {
		t.Fatalf("validate catalog authority after column ACL retry: %v", err)
	}
	assertCatalogMigrationColumnACLIsEmpty(t, ctx, database)
}

func assertCatalogMigrationColumnACLIsEmpty(
	t *testing.T,
	ctx context.Context,
	database *sql.DB,
) {
	t.Helper()
	for _, relation := range catalogMigrationCutoverRelations {
		acl, err := loadColumnACL(ctx, database, relation)
		if err != nil {
			t.Fatalf("read %s column ACL inventory: %v", relation, err)
		}
		if len(acl) != 0 {
			t.Fatalf("%s retained %d column ACL entries", relation, len(acl))
		}
	}
}

func prepareHistoricalCatalogMigrationAuthority(t *testing.T, harness *authorityIntegrationHarness) {
	t.Helper()
	statements := make([]string, 0, len(catalogMigrationCutoverRelations))
	for _, relation := range catalogMigrationCutoverRelations {
		qualifiedRelation := "public." + quoteIdentifier(relation)
		statements = append(
			statements,
			"ALTER TABLE "+qualifiedRelation+
				" OWNER TO "+quoteIdentifier(harness.applicationRole)+";",
			"REVOKE ALL ON TABLE "+qualifiedRelation+
				" FROM PUBLIC, "+runtimeRole+", "+migratorRole+", "+ownerRole+";",
		)
	}
	statements = append(
		statements,
		"GRANT REFERENCES ON TABLE public.listing TO "+ownerRole+";",
	)
	execAuthorityAdmin(t, harness, strings.Join(statements, "\n"))
}

func TestAuthorityCutoverAdoptsExactHistoricalRegistryAuthority(t *testing.T) {
	t.Run("adopts_clean_transition", func(t *testing.T) {
		harness := newAuthorityIntegrationHarness(t, false)
		if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
			t.Fatalf("establish prior cut-over fixture: %v", err)
		}
		prepareHistoricalRegistryAuthority(t, harness)
		if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
			t.Fatalf("adopt historical registry authority: %v", err)
		}
		database, err := sql.Open("pgx", harness.adminTargetURL())
		if err != nil {
			t.Fatal(err)
		}
		defer database.Close()
		if err := validateRegistryAuthority(context.Background(), database, ownerRole); err != nil {
			t.Fatalf("managed registry authority contract: %v", err)
		}
	})

	t.Run("rejects_hostile_non_runtime_grant", func(t *testing.T) {
		harness := newAuthorityIntegrationHarness(t, false)
		if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
			t.Fatalf("establish prior cut-over fixture: %v", err)
		}
		prepareHistoricalRegistryAuthority(t, harness)
		staleRole := "zapna_stale_" + strings.TrimPrefix(harness.siblingDatabaseName, "zapna_sibling_")
		execAuthorityAdmin(t, harness, `
			CREATE ROLE `+quoteIdentifier(staleRole)+` NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT;
			GRANT SELECT ON TABLE public.api_route_version TO `+quoteIdentifier(staleRole)+`;
		`)
		assertCutoverPreflightRejectsWithoutMutation(t, harness)
	})
}

func prepareHistoricalRegistryAuthority(t *testing.T, harness *authorityIntegrationHarness) {
	t.Helper()
	execAuthorityAdmin(t, harness, `
		ALTER TABLE public.api_namespace_registry OWNER TO `+quoteIdentifier(harness.applicationRole)+`;
		ALTER TABLE public.api_route_version OWNER TO `+quoteIdentifier(harness.applicationRole)+`;
		REVOKE ALL ON TABLE public.api_namespace_registry FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
		REVOKE ALL ON TABLE public.api_route_version FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
	`)
}

func prepareV2033AdoptionAuthority(t *testing.T, harness *authorityIntegrationHarness) {
	t.Helper()
	statements := make(
		[]string,
		0,
		len(v2033CutoverRelations)+len(v2033CutoverFunctionSignatures)+3,
	)
	for _, relation := range v2033CutoverRelations {
		statements = append(statements,
			"ALTER TABLE public."+relation+" OWNER TO "+quoteIdentifier(harness.applicationRole)+";",
		)
	}
	for _, signature := range v2033CutoverFunctionSignatures {
		statements = append(statements,
			"ALTER FUNCTION public."+signature+" OWNER TO "+quoteIdentifier(harness.applicationRole)+";",
		)
	}
	statements = append(
		statements,
		"REVOKE ALL ON TABLE public.auth_actor_capability FROM zapna_core_owner;",
		"ALTER TABLE public.catalog_publish_approval_evidence OWNER TO "+
			quoteIdentifier(harness.applicationRole)+";",
		"REVOKE ALL ON TABLE public.catalog_publish_approval_evidence FROM PUBLIC, "+
			"zapna_core_runtime, zapna_core_migrator, zapna_core_owner;",
	)
	execAuthorityAdmin(t, harness, strings.Join(statements, "\n"))
}

func TestAuthorityCutoverPreservesLiveV2033FunctionInvocation(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	invokeV2033 := func() bool {
		database, err := sql.Open("pgx", harness.applicationURL())
		if err != nil {
			t.Fatal(err)
		}
		defer database.Close()
		var safe bool
		if err := database.QueryRowContext(context.Background(), `SELECT public.import_parser_errors_are_safe('[]'::jsonb)`).Scan(&safe); err != nil {
			t.Fatalf("invoke V2-033 validation function: %v", err)
		}
		return safe
	}
	if !invokeV2033() {
		t.Fatal("V2-033 validation function rejected its accepted input before cutover")
	}
	if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
		t.Fatalf("cut over authority: %v", err)
	}
	authorityDatabase, err := sql.Open("pgx", harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	defer authorityDatabase.Close()
	if err := validateV2033ImportParserAuthority(
		context.Background(),
		authorityDatabase,
		ownerRole,
	); err != nil {
		t.Fatalf("V2-033 ownership adoption: %v", err)
	}
	if !invokeV2033() {
		t.Fatal("V2-033 validation function changed behavior after cutover")
	}
}

func TestAuthorityCutoverRollsBackEveryMutationClassAndRetries(t *testing.T) {
	for _, mutationClass := range []string{
		"roles", "memberships_and_settings", "ownership", "database_acl", "schema_acl", "default_acl", "relation_acl",
		"catalog_migration_ownership", "v2_033_ownership",
	} {
		t.Run(mutationClass, func(t *testing.T) {
			harness := newAuthorityIntegrationHarness(t, false)
			if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
				t.Fatalf("establish rollback credential baseline: %v", err)
			}
			if mutationClass == "v2_033_ownership" {
				prepareV2033AdoptionAuthority(t, harness)
				database, err := sql.Open("pgx", harness.adminTargetURL())
				if err != nil {
					t.Fatal(err)
				}
				if err := validateV2033ImportParserAuthority(
					context.Background(),
					database,
					harness.applicationRole,
				); err != nil {
					_ = database.Close()
					t.Fatalf("establish exact V2-033-adoption phase: %v", err)
				}
				_ = database.Close()
			}
			before := authorityStateFingerprint(t, harness)
			oldPassword := harness.migratorPassword
			rotatedPassword := randomIntegrationHex(t, 24)
			config := harness.authorityConfig()
			config.MigratorPassword = rotatedPassword
			config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
			config.afterMutation = func(observed string) error {
				if observed == mutationClass {
					return errInjectedAuthorityMutation
				}
				return nil
			}
			if err := Cutover(context.Background(), config); !errors.Is(err, errInjectedAuthorityMutation) {
				t.Fatalf("injected %s failure = %v", mutationClass, err)
			}
			after := authorityStateFingerprint(t, harness)
			if after != before {
				t.Fatalf("%s failure did not roll back the complete catalog state", mutationClass)
			}
			assertLoginPassword(t, harness, oldPassword, true)
			assertLoginPassword(t, harness, rotatedPassword, false)
			config.afterMutation = nil
			config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
			if err := Cutover(context.Background(), config); err != nil {
				t.Fatalf("retry %s cutover: %v", mutationClass, err)
			}
			harness.migratorPassword = rotatedPassword
			if err := UpToForFixture(context.Background(), harness.migratorURL(), harness.migrationDirectory, cutoverVersion); err != nil {
				t.Fatalf("retry %s migration contract: %v", mutationClass, err)
			}
		})
	}
}

func TestAuthorityCutoverRejectsHostilePreflightWithoutMutation(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*testing.T, *authorityIntegrationHarness) func()
	}{
		{"active_session", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			database, err := sql.Open("pgx", harness.applicationURL())
			if err != nil {
				t.Fatal(err)
			}
			if err := database.PingContext(context.Background()); err != nil {
				t.Fatal(err)
			}
			return func() { _ = database.Close() }
		}},
		{"goose_version", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `INSERT INTO public.goose_db_version (version_id, is_applied) VALUES (999999999999, true)`)
			return func() {}
		}},
		{"mixed_owner", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `ALTER TABLE public.stock_snapshot OWNER TO postgres`)
			return func() {}
		}},
		{"upload_mixed_owner", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `ALTER TABLE public.upload_object OWNER TO postgres`)
			return func() {}
		}},
		{"catalog_mixed_owner", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `ALTER TABLE public.product OWNER TO postgres`)
			return func() {}
		}},
		{"v2_033_relation_mixed_owner", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `ALTER TABLE public.stock_import_parse_run OWNER TO postgres`)
			return func() {}
		}},
		{"v2_033_function_mixed_owner", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `ALTER FUNCTION public.import_parser_errors_are_safe(jsonb) OWNER TO postgres`)
			return func() {}
		}},
		{"source_acl", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `GRANT SELECT ON TABLE public.stock_snapshot TO PUBLIC`)
			return func() {}
		}},
		{"upload_acl", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `GRANT SELECT ON TABLE public.upload_guard_policy TO PUBLIC`)
			return func() {}
		}},
		{"source_force_rls_disabled", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `ALTER TABLE public.stock_snapshot NO FORCE ROW LEVEL SECURITY`)
			return func() {}
		}},
		{"upload_force_rls_disabled", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `ALTER TABLE public.upload_object NO FORCE ROW LEVEL SECURITY`)
			return func() {}
		}},
		{"v2_033_force_rls_disabled", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `ALTER TABLE public.stock_import_staged_row NO FORCE ROW LEVEL SECURITY`)
			return func() {}
		}},
		{"v2_033_acl", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `GRANT SELECT ON TABLE public.stock_import_parse_run TO PUBLIC`)
			return func() {}
		}},
		{"v2_033_missing_select_column_acl", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `REVOKE SELECT (tenant_id) ON public.stock_import_staged_row FROM zapna_core_runtime`)
			return func() {}
		}},
		{"v2_033_missing_insert_column_acl", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `REVOKE INSERT (raw_values_json) ON public.stock_import_staged_row FROM zapna_core_runtime`)
			return func() {}
		}},
		{"source_policy_widened", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `
				DROP POLICY stock_snapshot_tenant_isolation ON public.stock_snapshot;
				CREATE POLICY stock_snapshot_tenant_isolation ON public.stock_snapshot FOR ALL USING (true) WITH CHECK (true);
			`)
			return func() {}
		}},
		{"upload_policy_widened", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `
				DROP POLICY upload_guard_policy_tenant_isolation ON public.upload_guard_policy;
				CREATE POLICY upload_guard_policy_tenant_isolation ON public.upload_guard_policy
				FOR ALL USING (true) WITH CHECK (true);
			`)
			return func() {}
		}},
		{"role_flags", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `ALTER ROLE zapna_core_runtime LOGIN`)
			return func() {}
		}},
		{"required_baseline_role_missing", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `DROP OWNED BY zapna_import_parser_raw_executor; DROP ROLE zapna_import_parser_raw_executor`)
			return func() {}
		}},
		{"role_setting", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `ALTER ROLE zapna_core_runtime SET default_transaction_isolation = 'serializable'`)
			return func() {}
		}},
		{"database_setting", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `ALTER DATABASE `+quoteIdentifier(harness.databaseName)+` SET default_transaction_isolation = 'repeatable read'`)
			return func() {}
		}},
		{"premature_owner_migrator_membership", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `GRANT zapna_core_owner TO zapna_core_migrator WITH ADMIN FALSE, INHERIT FALSE, SET TRUE`)
			return func() {}
		}},
		{"membership", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `
				DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_owner') THEN CREATE ROLE zapna_core_owner NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT; END IF; END $$;
				GRANT zapna_core_owner TO `+quoteIdentifier(harness.applicationRole)+` WITH ADMIN FALSE, INHERIT FALSE, SET TRUE;
			`)
			return func() {}
		}},
		{"raw_role_membership", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			staleRole := "zapna_stale_" + strings.TrimPrefix(harness.siblingDatabaseName, "zapna_sibling_")
			execAuthorityAdmin(t, harness, `
				CREATE ROLE `+quoteIdentifier(staleRole)+` NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT;
				GRANT zapna_import_parser_raw_executor TO `+quoteIdentifier(staleRole)+` WITH ADMIN FALSE, INHERIT FALSE, SET TRUE;
			`)
			return func() {}
		}},
		{"missing_runtime_membership", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `REVOKE zapna_core_runtime FROM `+quoteIdentifier(harness.applicationRole))
			return func() {}
		}},
		{"unmanaged_owner_ownership", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `
				DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_owner') THEN CREATE ROLE zapna_core_owner NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT; END IF; END $$;
				ALTER TABLE public.api_contract_snapshot OWNER TO zapna_core_owner;
			`)
			return func() {}
		}},
		{"unmanaged_owner_grant", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `
				DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_owner') THEN CREATE ROLE zapna_core_owner NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT; END IF; END $$;
				GRANT SELECT ON TABLE public.api_contract_snapshot TO zapna_core_owner;
			`)
			return func() {}
		}},
		{"unmanaged_owner_grant_option", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `
				DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_owner') THEN CREATE ROLE zapna_core_owner NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT; END IF; END $$;
				GRANT SELECT ON TABLE public.api_contract_snapshot TO zapna_core_owner WITH GRANT OPTION;
			`)
			return func() {}
		}},
		{"permanent_migrator_grant", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `GRANT SELECT ON TABLE public.api_route_version TO zapna_core_migrator`)
			return func() {}
		}},
		{"effective_public_grant", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `GRANT SELECT ON TABLE public.api_route_version TO PUBLIC`)
			return func() {}
		}},
		{"migrator_default_grant", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `ALTER DEFAULT PRIVILEGES FOR ROLE `+quoteIdentifier(harness.applicationRole)+` IN SCHEMA public GRANT SELECT ON TABLES TO zapna_core_migrator`)
			return func() {}
		}},
		{"effective_public_default_grant", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `ALTER DEFAULT PRIVILEGES FOR ROLE `+quoteIdentifier(harness.applicationRole)+` GRANT SELECT ON TABLES TO PUBLIC`)
			return func() {}
		}},
		{"function_owner", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `ALTER FUNCTION public.api_add_business_days(timestamp with time zone, integer) OWNER TO postgres`)
			return func() {}
		}},
		{"function_configuration", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `ALTER FUNCTION public.api_add_business_days(timestamp with time zone, integer) SET search_path = public`)
			return func() {}
		}},
		{"function_security", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `ALTER FUNCTION public.api_add_business_days(timestamp with time zone, integer) SECURITY DEFINER`)
			return func() {}
		}},
		{"function_acl", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `REVOKE EXECUTE ON FUNCTION public.api_add_business_days(timestamp with time zone, integer) FROM PUBLIC`)
			return func() {}
		}},
		{"non_public_bypass_security_definer", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `
				CREATE SCHEMA hostile_security;
				CREATE FUNCTION hostile_security.bypass_probe() RETURNS integer
				LANGUAGE sql SECURITY DEFINER AS 'SELECT 1';
				ALTER FUNCTION hostile_security.bypass_probe() OWNER TO postgres;
			`)
			return func() {}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			harness := newAuthorityIntegrationHarness(t, false)
			cleanupMutation := test.mutate(t, harness)
			before := authorityStateFingerprint(t, harness)
			if err := Cutover(context.Background(), harness.authorityConfig()); err == nil {
				cleanupMutation()
				t.Fatal("hostile preflight state was accepted")
			}
			cleanupMutation()
			after := authorityStateFingerprint(t, harness)
			if after != before {
				t.Fatal("preflight rejection mutated catalog state")
			}
		})
	}
}

func TestMigrationAuthorityRejectsNonPublicAdditiveRelation(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("establish cut-over fixture: %v", err)
	}
	migrationDirectory := t.TempDir()
	migration := `-- +goose Up
CREATE SCHEMA v2_004_non_public;
CREATE TABLE v2_004_non_public.added_relation (id integer PRIMARY KEY);

-- +goose Down
DROP SCHEMA v2_004_non_public CASCADE;
`
	if err := os.WriteFile(filepath.Join(migrationDirectory, "202607190051_v2_004_non_public_relation.sql"), []byte(migration), 0o600); err != nil {
		t.Fatal(err)
	}
	err := Up(ctx, harness.migratorURL(), migrationDirectory)
	if err == nil || !strings.Contains(err.Error(), "non-public schema") {
		t.Fatalf("non-public additive relation error=%v", err)
	}
	var relationExists bool
	database, openErr := sql.Open("pgx", harness.adminTargetURL())
	if openErr != nil {
		t.Fatal(openErr)
	}
	defer database.Close()
	if queryErr := database.QueryRowContext(ctx, `SELECT pg_catalog.to_regclass('v2_004_non_public.added_relation') IS NOT NULL`).Scan(&relationExists); queryErr != nil {
		t.Fatal(queryErr)
	}
	if !relationExists {
		t.Fatal("postflight rejection did not prove the hostile Goose DDL committed")
	}
}

func TestCutoverRejectsMigratorPrivilegeOnNonPublicSchema(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	execAuthorityAdmin(t, harness, `
		CREATE SCHEMA v2_004_private AUTHORIZATION zapna_import_parser_raw_executor;
		REVOKE ALL ON SCHEMA v2_004_private FROM PUBLIC;
		GRANT USAGE ON SCHEMA v2_004_private TO zapna_core_migrator;
	`)
	assertCutoverPreflightRejectsWithoutMutation(t, harness)
}

func TestCutoverRejectsOwnerAuthorityOnNonPublicSchema(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	execAuthorityAdmin(t, harness, `
		CREATE SCHEMA v2_004_private AUTHORIZATION zapna_core_owner;
		REVOKE ALL ON SCHEMA v2_004_private FROM PUBLIC;
	`)
	assertCutoverPreflightRejectsWithoutMutation(t, harness)
}

func TestMigrationAuthorityRejectsRuntimeDefaultACL(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
		t.Fatalf("establish cut-over fixture: %v", err)
	}
	execAuthorityAdmin(t, harness, `
		ALTER DEFAULT PRIVILEGES FOR ROLE zapna_core_runtime
		REVOKE DELETE ON TABLES FROM zapna_core_runtime
	`)
	assertMigrationPreflightRejectsWithoutMutation(t, harness)
}

func TestMigrationAuthorityRejectsTemporarySchemaShadowing(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
		t.Fatalf("establish cut-over fixture: %v", err)
	}
	hostileURL, err := url.Parse(harness.migratorURL())
	if err != nil {
		t.Fatal(err)
	}
	query := hostileURL.Query()
	query.Set("search_path", "pg_temp, public")
	hostileURL.RawQuery = query.Encode()
	database, err := openSingleConnectionDatabase(hostileURL.String())
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)
	ctx := context.Background()
	if err := database.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	var startupPath string
	if err := database.QueryRowContext(ctx, `SELECT pg_catalog.current_setting('search_path')`).Scan(&startupPath); err != nil {
		t.Fatal(err)
	}
	if startupPath != "pg_temp, public" {
		t.Fatalf("hostile startup search path=%q", startupPath)
	}
	for _, statement := range []string{
		"SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL READ COMMITTED",
		"SET search_path TO pg_catalog, public, pg_temp",
		"SET row_security = on",
	} {
		if _, err := database.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	snapshot, err := loadMigrationSnapshot(ctx, database)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateMigrationSnapshot(snapshot, migrationPhaseAuthenticated); err != nil {
		t.Fatalf("overwritten startup path failed attestation: %v", err)
	}
	if _, err := database.ExecContext(ctx, "SET ROLE "+ownerRole); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`CREATE TABLE public.v2_004_shadow_probe (marker text NOT NULL)`,
		`INSERT INTO public.v2_004_shadow_probe (marker) VALUES ('public')`,
		`CREATE TEMP TABLE v2_004_shadow_probe (marker text NOT NULL)`,
		`INSERT INTO pg_temp.v2_004_shadow_probe (marker) VALUES ('temporary')`,
	} {
		if _, err := database.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	var resolvesPublic bool
	var marker string
	if err := database.QueryRowContext(ctx, `
		SELECT pg_catalog.to_regclass('v2_004_shadow_probe') = 'public.v2_004_shadow_probe'::pg_catalog.regclass,
			(SELECT marker FROM v2_004_shadow_probe)
	`).Scan(&resolvesPublic, &marker); err != nil {
		t.Fatal(err)
	}
	if !resolvesPublic || marker != "public" {
		t.Fatalf("unqualified resolution selected marker=%q public=%t", marker, resolvesPublic)
	}
}

func TestMigrationAuthorityRejectsOwnerAuthorityOnNonPublicSchema(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
		t.Fatalf("establish cut-over fixture: %v", err)
	}
	execAuthorityAdmin(t, harness, `
		CREATE SCHEMA v2_004_private AUTHORIZATION zapna_core_owner;
		CREATE TYPE v2_004_private.hostile_type AS ENUM ('unsafe');
		CREATE DOMAIN v2_004_private.hostile_domain AS text;
		REVOKE ALL ON SCHEMA v2_004_private FROM PUBLIC;
	`)
	assertMigrationPreflightRejectsWithoutMutation(t, harness)
}

func TestMigrationAuthorityRejectsUnsafeEffectiveOwnerDefaults(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
		t.Fatalf("establish cut-over fixture: %v", err)
	}
	execAuthorityAdmin(t, harness, `
		ALTER DEFAULT PRIVILEGES FOR ROLE zapna_core_owner GRANT EXECUTE ON FUNCTIONS TO PUBLIC;
		ALTER DEFAULT PRIVILEGES FOR ROLE zapna_core_owner IN SCHEMA public GRANT USAGE ON TYPES TO PUBLIC;
	`)
	assertMigrationPreflightRejectsWithoutMutation(t, harness)
}

func TestCutoverAcceptsLegacyMissingOwnerDefaults(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	if got := ownerDefaultACLCount(t, harness); got != 0 {
		t.Fatalf("legacy owner default ACL rows=%d want 0", got)
	}
	if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
		t.Fatalf("legacy missing owner defaults rejected: %v", err)
	}
	if got := ownerDefaultACLCount(t, harness); got != 2 {
		t.Fatalf("cut-over owner default ACL rows=%d want 2", got)
	}
}

func TestCutoverAcceptsSafeOwnerDefaultsIdempotently(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	execAuthorityAdmin(t, harness, `
		ALTER DEFAULT PRIVILEGES FOR ROLE zapna_core_owner REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;
		ALTER DEFAULT PRIVILEGES FOR ROLE zapna_core_owner REVOKE USAGE ON TYPES FROM PUBLIC;
	`)
	if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
		t.Fatalf("safe owner defaults rejected: %v", err)
	}
	config := harness.authorityConfig()
	config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
	if err := Cutover(context.Background(), config); err != nil {
		t.Fatalf("safe owner defaults idempotent retry rejected: %v", err)
	}
}

func TestCutoverRejectsHostileDefaultACLBeforeMutation(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	execAuthorityAdmin(t, harness, `
		ALTER DEFAULT PRIVILEGES FOR ROLE zapna_core_owner REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC
	`)
	assertCutoverPreflightRejectsWithoutMutation(t, harness)
}

func TestMigrationAuthorityRejectsPermanentMigratorRelationAuthority(t *testing.T) {
	for _, test := range []struct {
		name      string
		statement func(*authorityIntegrationHarness) string
	}{
		{"direct_grant", func(*authorityIntegrationHarness) string {
			return `GRANT SELECT ON TABLE public.api_route_version TO zapna_core_migrator`
		}},
		{"public_grant", func(*authorityIntegrationHarness) string {
			return `GRANT SELECT ON TABLE public.api_route_version TO PUBLIC`
		}},
		{"migrator_default_grant", func(harness *authorityIntegrationHarness) string {
			return `ALTER DEFAULT PRIVILEGES FOR ROLE ` + quoteIdentifier(harness.applicationRole) + ` IN SCHEMA public GRANT SELECT ON TABLES TO zapna_core_migrator`
		}},
		{"public_default_grant", func(harness *authorityIntegrationHarness) string {
			return `ALTER DEFAULT PRIVILEGES FOR ROLE ` + quoteIdentifier(harness.applicationRole) + ` GRANT SELECT ON TABLES TO PUBLIC`
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			harness := newAuthorityIntegrationHarness(t, false)
			if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
				t.Fatalf("establish cut-over fixture: %v", err)
			}
			execAuthorityAdmin(t, harness, test.statement(harness))
			before := authorityStateFingerprint(t, harness)
			if err := UpToForFixture(context.Background(), harness.migratorURL(), harness.migrationDirectory, cutoverVersion); err == nil {
				t.Fatal("migration authority accepted permanent relation authority")
			}
			if after := authorityStateFingerprint(t, harness); after != before {
				t.Fatal("migration preflight rejection mutated catalog state")
			}
		})
	}
}

func TestMigrationAuthorityRejectsOwnerOwnedV2033NameOverloadBeforeMutation(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
		t.Fatalf("establish cut-over fixture: %v", err)
	}
	execAuthorityAdmin(t, harness, `
		CREATE FUNCTION public.import_parser_errors_are_safe(value text)
		RETURNS boolean
		LANGUAGE sql
		IMMUTABLE
		AS 'SELECT true';
		ALTER FUNCTION public.import_parser_errors_are_safe(text) OWNER TO zapna_core_owner;
		REVOKE ALL ON FUNCTION public.import_parser_errors_are_safe(text) FROM PUBLIC;
	`)
	assertMigrationPreflightRejectsWithoutMutation(t, harness)
}

func TestAuthorityCutoverRejectsV2033DependencyACLDriftWithoutMutation(t *testing.T) {
	for _, test := range []struct {
		name      string
		statement string
	}{
		{"missing", `REVOKE SELECT ON TABLE public.auth_actor_capability FROM zapna_core_owner`},
		{"excess", `GRANT UPDATE ON TABLE public.auth_actor_capability TO zapna_core_owner`},
		{"grant_option", `GRANT SELECT ON TABLE public.auth_actor_capability TO zapna_core_owner WITH GRANT OPTION`},
		{"runtime_direct", `GRANT SELECT ON TABLE public.auth_actor_capability TO zapna_core_runtime`},
	} {
		t.Run(test.name, func(t *testing.T) {
			harness := newAuthorityIntegrationHarness(t, false)
			if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
				t.Fatalf("establish cut-over fixture: %v", err)
			}
			database, err := sql.Open("pgx", harness.adminTargetURL())
			if err != nil {
				t.Fatal(err)
			}
			var runtimeSelect, rlsEnabled, rlsForced bool
			if err := database.QueryRowContext(context.Background(), `
				SELECT
					pg_catalog.has_table_privilege('zapna_core_runtime', 'public.auth_actor_capability', 'SELECT'),
					relrowsecurity,
					relforcerowsecurity
				FROM pg_catalog.pg_class
				WHERE oid = 'public.auth_actor_capability'::pg_catalog.regclass
			`).Scan(&runtimeSelect, &rlsEnabled, &rlsForced); err != nil {
				_ = database.Close()
				t.Fatal(err)
			}
			_ = database.Close()
			if runtimeSelect || !rlsEnabled || !rlsForced {
				t.Fatal("V2-033 dependency widened runtime access or weakened forced RLS")
			}
			execAuthorityAdmin(t, harness, test.statement)
			assertCutoverPreflightRejectsWithoutMutation(t, harness)
		})
	}
}

func TestAuthorityCutoverRejectsOwnerBootstrapDependencyACLDriftWithoutMutation(t *testing.T) {
	for _, test := range []struct {
		name      string
		statement string
	}{
		{"identity_missing_insert", `REVOKE INSERT ON TABLE public.auth_actor_identity FROM zapna_core_owner`},
		{"identity_missing_select", `REVOKE SELECT ON TABLE public.auth_actor_identity FROM zapna_core_owner`},
		{"device_binding_missing_insert", `REVOKE INSERT ON TABLE public.auth_device_binding FROM zapna_core_owner`},
		{"device_binding_missing_select", `REVOKE SELECT ON TABLE public.auth_device_binding FROM zapna_core_owner`},
		{"store_missing_insert", `REVOKE INSERT ON TABLE public.store FROM zapna_core_owner`},
		{"store_excess_update", `GRANT UPDATE ON TABLE public.store TO zapna_core_owner`},
	} {
		t.Run(test.name, func(t *testing.T) {
			harness := newAuthorityIntegrationHarness(t, false)
			if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
				t.Fatalf("establish cut-over fixture: %v", err)
			}
			execAuthorityAdmin(t, harness, test.statement)
			assertCutoverPreflightRejectsWithoutMutation(t, harness)
		})
	}
}

func TestAuthorityCutoverUpgradesExactLegacyOwnerBootstrapDependencyACL(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
		t.Fatalf("establish cut-over fixture: %v", err)
	}
	execAuthorityAdmin(t, harness, `
		REVOKE SELECT ON TABLE public.auth_actor_identity FROM zapna_core_owner;
		REVOKE SELECT, INSERT ON TABLE public.auth_device_binding FROM zapna_core_owner;
	`)
	if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
		t.Fatalf("upgrade exact legacy owner-bootstrap dependency ACL: %v", err)
	}
	database, err := sql.Open("pgx", harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := validateOwnerBootstrapDependencyACL(context.Background(), database); err != nil {
		t.Fatalf("validate upgraded owner-bootstrap dependency ACL: %v", err)
	}
}

func TestAuthorityCutoverReattestsExactLegacyOwnerBootstrapHead(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("establish original authority boundary: %v", err)
	}
	if err := UpToForStagedFixture(
		ctx,
		harness.migratorURL(),
		harness.migrationDirectory,
		ownerBootstrapAuthorityLegacyHead,
	); err != nil {
		t.Fatalf("apply exact legacy owner-bootstrap head: %v", err)
	}
	execAuthorityAdmin(t, harness, `
		REVOKE INSERT ON TABLE public.auth_actor_identity FROM zapna_core_owner;
		REVOKE INSERT ON TABLE public.auth_actor_capability FROM zapna_core_owner;
		REVOKE INSERT ON TABLE public.store FROM zapna_core_owner;
	`)
	config := harness.authorityConfig()
	config.ReleaseID = "integration-authority-legacy-owner-bootstrap-head"
	config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("reattest exact legacy owner-bootstrap head: %v", err)
	}
}

func TestAuthorityCutoverReattestsExactCurrentOwnerBootstrapHead(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("establish original authority boundary: %v", err)
	}
	if err := UpToForStagedFixture(
		ctx,
		harness.migratorURL(),
		harness.migrationDirectory,
		ownerBootstrapAuthorityCurrentHead,
	); err != nil {
		t.Fatalf("apply exact current owner-bootstrap head: %v", err)
	}
	config := harness.authorityConfig()
	config.ReleaseID = "integration-authority-current-owner-bootstrap-head"
	config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("reattest exact current owner-bootstrap head: %v", err)
	}
}

func TestAuthorityCutoverReattestsExactWidgetLoginHead(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("establish original authority boundary: %v", err)
	}
	if err := UpToForStagedFixture(
		ctx,
		harness.migratorURL(),
		harness.migrationDirectory,
		ownerBootstrapAuthorityWidgetLoginHead,
	); err != nil {
		t.Fatalf("apply exact widget-login head: %v", err)
	}
	config := harness.authorityConfig()
	config.ReleaseID = "integration-authority-widget-login-head"
	config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("reattest exact widget-login head: %v", err)
	}
}

func TestAuthorityCutoverReattestsExactOTPReissueHead(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("establish original authority boundary: %v", err)
	}
	if err := UpToForStagedFixture(
		ctx,
		harness.migratorURL(),
		harness.migrationDirectory,
		ownerBootstrapAuthorityOTPReissueHead,
	); err != nil {
		t.Fatalf("apply exact OTP-reissue head: %v", err)
	}
	config := harness.authorityConfig()
	config.ReleaseID = "integration-authority-otp-reissue-head"
	config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("reattest exact OTP-reissue head: %v", err)
	}
}

func TestAuthorityCutoverReattestsExactRepeatOTPReissueHead(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("establish original authority boundary: %v", err)
	}
	if err := UpToForStagedFixture(
		ctx,
		harness.migratorURL(),
		harness.migrationDirectory,
		ownerBootstrapAuthorityRepeatOTPReissueHead,
	); err != nil {
		t.Fatalf("apply exact repeat OTP-reissue head: %v", err)
	}
	config := harness.authorityConfig()
	config.ReleaseID = "integration-authority-repeat-otp-reissue-head"
	config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("reattest exact repeat OTP-reissue head: %v", err)
	}
}

func TestAuthorityCutoverReattestsExactPhase1RuntimeGrantsHead(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("establish original authority boundary: %v", err)
	}
	if err := UpToForStagedFixture(
		ctx,
		harness.migratorURL(),
		harness.migrationDirectory,
		phase1RuntimeGrantsAuthorityHead,
	); err != nil {
		t.Fatalf("apply exact Phase 1 runtime grants head: %v", err)
	}
	config := harness.authorityConfig()
	config.ReleaseID = "integration-authority-phase1-runtime-grants-head"
	config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("reattest exact Phase 1 runtime grants head: %v", err)
	}
}

func TestAuthorityCutoverReattestsExactServiceabilityPolicyRepairHead(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("establish original authority boundary: %v", err)
	}
	if err := UpToForStagedFixture(
		ctx,
		harness.migratorURL(),
		harness.migrationDirectory,
		serviceabilityPolicyRepairAuthorityHead,
	); err != nil {
		t.Fatalf("apply exact serviceability policy repair head: %v", err)
	}
	config := harness.authorityConfig()
	config.ReleaseID = "integration-authority-serviceability-policy-repair-head"
	config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("reattest exact serviceability policy repair head: %v", err)
	}
}

func TestAuthorityCutoverReattestsExactStoreSettingsConflictRepairHead(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("establish original authority boundary: %v", err)
	}
	if err := UpToForStagedFixture(
		ctx,
		harness.migratorURL(),
		harness.migrationDirectory,
		storeSettingsConflictRepairAuthorityHead,
	); err != nil {
		t.Fatalf("apply exact store-settings conflict repair head: %v", err)
	}
	config := harness.authorityConfig()
	config.ReleaseID = "integration-authority-store-settings-conflict-repair-head"
	config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("reattest exact store-settings conflict repair head: %v", err)
	}
}

func TestAuthorityCutoverReattestsExactCustomerAddressSetupPolicyHead(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("establish original authority boundary: %v", err)
	}
	if err := UpToForStagedFixture(
		ctx,
		harness.migratorURL(),
		harness.migrationDirectory,
		customerAddressSetupPolicyAuthorityHead,
	); err != nil {
		t.Fatalf("apply exact customer-address setup-policy head: %v", err)
	}
	config := harness.authorityConfig()
	config.ReleaseID = "integration-authority-customer-address-setup-policy-head"
	config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("reattest exact customer-address setup-policy head: %v", err)
	}
}

func TestAuthorityCutoverReattestsExactCustomerCartSetupPolicyHead(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("establish original authority boundary: %v", err)
	}
	if err := UpToForStagedFixture(
		ctx,
		harness.migratorURL(),
		harness.migrationDirectory,
		customerCartSetupPolicyAuthorityHead,
	); err != nil {
		t.Fatalf("apply exact customer-cart setup-policy head: %v", err)
	}
	config := harness.authorityConfig()
	config.ReleaseID = "integration-authority-customer-cart-setup-policy-head"
	config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("reattest exact customer-cart setup-policy head: %v", err)
	}
}

func TestAuthorityCutoverReattestsExactOrderWindowBookingRuntimeGrantHead(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("establish original authority boundary: %v", err)
	}
	if err := UpToForStagedFixture(
		ctx,
		harness.migratorURL(),
		harness.migrationDirectory,
		orderWindowBookingRuntimeGrantAuthorityHead,
	); err != nil {
		t.Fatalf("apply exact order-window booking runtime-grant head: %v", err)
	}
	config := harness.authorityConfig()
	config.ReleaseID = "integration-authority-order-window-booking-runtime-grant-head"
	config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("reattest exact order-window booking runtime-grant head: %v", err)
	}
}

func TestAuthorityCutoverReattestsExactOTPVerifiedHandoffRefreshGrantHead(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("establish original authority boundary: %v", err)
	}
	if err := UpToForStagedFixture(
		ctx,
		harness.migratorURL(),
		harness.migrationDirectory,
		otpVerifiedHandoffRefreshGrantAuthorityHead,
	); err != nil {
		t.Fatalf("apply exact OTP verified-handoff refresh-grant head: %v", err)
	}
	config := harness.authorityConfig()
	config.ReleaseID = "integration-authority-otp-verified-handoff-refresh-grant-head"
	config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("reattest exact OTP verified-handoff refresh-grant head: %v", err)
	}
}

func TestAuthorityCutoverReattestsExactPhase1RouteRegistryHead(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("establish original authority boundary: %v", err)
	}
	if err := UpToForStagedFixture(
		ctx,
		harness.migratorURL(),
		harness.migrationDirectory,
		phase1RouteRegistryAuthorityHead,
	); err != nil {
		t.Fatalf("apply exact Phase 1 route-registry head: %v", err)
	}
	config := harness.authorityConfig()
	config.ReleaseID = "integration-authority-phase1-route-registry-head"
	config.EvidenceOut = harness.evidencePath(config.ReleaseID, "authority.json")
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("reattest exact Phase 1 route-registry head: %v", err)
	}
}

func TestAuthorityCutoverRejectsV2033DependencySecurityDriftAndRetries(t *testing.T) {
	const tenantPolicyPredicate = `
		tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
		OR (
			tenant_id IS NULL
			AND NULLIF(current_setting('app.tenant_id', true), '')::uuid =
				'00000000-0000-0000-0000-000000000000'::uuid
		)
	`
	for _, test := range []struct {
		name    string
		mutate  func(*testing.T, *authorityIntegrationHarness)
		restore func(*testing.T, *authorityIntegrationHarness)
	}{
		{
			name: "unexpected_owner",
			mutate: func(t *testing.T, harness *authorityIntegrationHarness) {
				execAuthorityAdmin(t, harness, `ALTER TABLE public.auth_actor_capability OWNER TO `+rawRole)
			},
			restore: func(t *testing.T, harness *authorityIntegrationHarness) {
				execAuthorityAdmin(t, harness, `ALTER TABLE public.auth_actor_capability OWNER TO `+quoteIdentifier(harness.applicationRole))
			},
		},
		{
			name: "rls_disabled",
			mutate: func(t *testing.T, harness *authorityIntegrationHarness) {
				execAuthorityAdmin(t, harness, `ALTER TABLE public.auth_actor_capability DISABLE ROW LEVEL SECURITY`)
			},
			restore: func(t *testing.T, harness *authorityIntegrationHarness) {
				execAuthorityAdmin(t, harness, `ALTER TABLE public.auth_actor_capability ENABLE ROW LEVEL SECURITY`)
			},
		},
		{
			name: "force_rls_disabled",
			mutate: func(t *testing.T, harness *authorityIntegrationHarness) {
				execAuthorityAdmin(t, harness, `ALTER TABLE public.auth_actor_capability NO FORCE ROW LEVEL SECURITY`)
			},
			restore: func(t *testing.T, harness *authorityIntegrationHarness) {
				execAuthorityAdmin(t, harness, `ALTER TABLE public.auth_actor_capability FORCE ROW LEVEL SECURITY`)
			},
		},
		{
			name: "policy_dropped",
			mutate: func(t *testing.T, harness *authorityIntegrationHarness) {
				execAuthorityAdmin(t, harness, `DROP POLICY auth_actor_capability_tenant_isolation ON public.auth_actor_capability`)
			},
			restore: func(t *testing.T, harness *authorityIntegrationHarness) {
				execAuthorityAdmin(t, harness, `
					CREATE POLICY auth_actor_capability_tenant_isolation
					ON public.auth_actor_capability
					USING (`+tenantPolicyPredicate+`)
					WITH CHECK (`+tenantPolicyPredicate+`)
				`)
			},
		},
		{
			name: "permissive_policy_added",
			mutate: func(t *testing.T, harness *authorityIntegrationHarness) {
				execAuthorityAdmin(t, harness, `
					CREATE POLICY auth_actor_capability_hostile_permissive
					ON public.auth_actor_capability USING (true)
				`)
			},
			restore: func(t *testing.T, harness *authorityIntegrationHarness) {
				execAuthorityAdmin(t, harness, `DROP POLICY auth_actor_capability_hostile_permissive ON public.auth_actor_capability`)
			},
		},
		{
			name: "policy_predicate_altered",
			mutate: func(t *testing.T, harness *authorityIntegrationHarness) {
				execAuthorityAdmin(t, harness, `
					ALTER POLICY auth_actor_capability_tenant_isolation
					ON public.auth_actor_capability USING (true) WITH CHECK (true)
				`)
			},
			restore: func(t *testing.T, harness *authorityIntegrationHarness) {
				execAuthorityAdmin(t, harness, `
					ALTER POLICY auth_actor_capability_tenant_isolation
					ON public.auth_actor_capability
					USING (`+tenantPolicyPredicate+`)
					WITH CHECK (`+tenantPolicyPredicate+`)
				`)
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			harness := newAuthorityIntegrationHarness(t, false)
			test.mutate(t, harness)
			assertCutoverPreflightRejectsWithoutMutation(t, harness)
			test.restore(t, harness)
			if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
				t.Fatalf("retry after restoring exact V2-033 dependency security: %v", err)
			}
		})
	}
}

func TestAuthorityCutoverRejectsMissingCutoverAuthorityWithoutMutation(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*testing.T, *authorityIntegrationHarness) func()
	}{
		{"owner_membership", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			execAuthorityAdmin(t, harness, `REVOKE zapna_core_owner FROM zapna_core_migrator`)
			return func() {
				execAuthorityAdmin(t, harness, `GRANT zapna_core_owner TO zapna_core_migrator WITH ADMIN FALSE, INHERIT FALSE, SET TRUE`)
			}
		}},
		{"migrator_role", func(t *testing.T, harness *authorityIntegrationHarness) func() {
			renamedRole := "zapna_core_migrator_missing_" + randomIntegrationHex(t, 8)
			execAuthorityAdmin(t, harness, `ALTER ROLE zapna_core_migrator RENAME TO `+quoteIdentifier(renamedRole))
			return func() {
				execAuthorityAdmin(t, harness, `ALTER ROLE `+quoteIdentifier(renamedRole)+` RENAME TO zapna_core_migrator`)
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			harness := newAuthorityIntegrationHarness(t, false)
			if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
				t.Fatalf("establish cut-over fixture: %v", err)
			}
			restore := test.mutate(t, harness)
			defer restore()
			before := authorityStateFingerprint(t, harness)
			if err := Cutover(context.Background(), harness.authorityConfig()); err == nil {
				t.Fatal("missing cut-over authority was silently restored")
			}
			if after := authorityStateFingerprint(t, harness); after != before {
				t.Fatal("cut-over authority rejection mutated catalog state")
			}
		})
	}
}

func TestMigrationAuthoritySerializesConcurrentJobs(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("cut over authority: %v", err)
	}
	blocker, err := sql.Open("pgx", harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	blocker.SetMaxOpenConns(1)
	blocker.SetMaxIdleConns(1)
	defer blocker.Close()
	if _, err := blocker.ExecContext(ctx, "SELECT pg_catalog.pg_advisory_lock($1)", advisoryLockID); err != nil {
		t.Fatalf("hold migration advisory lock: %v", err)
	}
	waitContext, cancel := context.WithTimeout(ctx, 2*time.Second)
	err = UpToForFixture(waitContext, harness.migratorURL(), harness.migrationDirectory, cutoverVersion)
	cancel()
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("colliding migration error = %v, want deadline", err)
	}
	if _, err := blocker.ExecContext(ctx, "SELECT pg_catalog.pg_advisory_unlock($1)", advisoryLockID); err != nil {
		t.Fatalf("release migration advisory lock: %v", err)
	}
	if err := UpToForFixture(ctx, harness.migratorURL(), harness.migrationDirectory, cutoverVersion); err != nil {
		t.Fatalf("serialized retry: %v", err)
	}
}

func TestMigrationAuthorityEvidenceArtifacts(t *testing.T) {
	outputDirectory := strings.TrimSpace(os.Getenv("ZAPNA_AUTHORITY_IMPLEMENTATION_EVIDENCE_DIR"))
	candidateSHA := strings.TrimSpace(os.Getenv("ZAPNA_CANDIDATE_SHA"))
	if outputDirectory == "" || !filepath.IsAbs(outputDirectory) || !hex40Pattern.MatchString(candidateSHA) {
		t.Fatal("absolute ZAPNA_AUTHORITY_IMPLEMENTATION_EVIDENCE_DIR and exact ZAPNA_CANDIDATE_SHA are required")
	}
	harness := newAuthorityIntegrationHarness(t, false)
	config := harness.authorityConfig()
	config.CandidateSHA = candidateSHA
	config.ReleaseID = "v2-004-foundation-evidence"
	config.EvidenceHashSalt = randomIntegrationHex(t, 32)
	attemptDirectory := filepath.Join(outputDirectory, config.ReleaseID)
	config.EvidenceOut = filepath.Join(attemptDirectory, "authority.json")
	ctx := context.Background()
	if err := Cutover(ctx, config); err != nil {
		t.Fatalf("write authority evidence: %v", err)
	}
	migrationConfig := MigrationConfig{
		DatabaseURL: harness.migratorURL(), MigrationDirectory: harness.migrationDirectory,
		CandidateSHA: candidateSHA, ReleaseID: config.ReleaseID, EvidenceHashSalt: config.EvidenceHashSalt,
		EvidenceOut: filepath.Join(attemptDirectory, "migration.json"),
	}
	if err := RunToForFixture(ctx, migrationConfig, cutoverVersion); err != nil {
		t.Fatalf("write migration evidence: %v", err)
	}
	for _, name := range []string{"authority.json", "migration.json"} {
		path := filepath.Join(attemptDirectory, name)
		payload, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var record evidenceRecord
		if err := json.Unmarshal(payload, &record); err != nil {
			t.Fatalf("decode %s: %v", name, err)
		}
		wantBoundary := "passed"
		if name == "authority.json" {
			wantBoundary = "failed"
		}
		if record.CandidateSHA != candidateSHA || record.ExitCode != 0 || record.ConnectionBoundaryContract != wantBoundary || record.ErrorClass != nil {
			t.Fatalf("invalid %s evidence status", name)
		}
		for _, forbidden := range []string{"postgres://", harness.databaseName, harness.applicationPassword, harness.migratorPassword, config.EvidenceHashSalt} {
			if strings.Contains(string(payload), forbidden) {
				t.Fatalf("%s evidence contains forbidden material", name)
			}
		}
	}
}

func TestMigrationAuthorityAllowsOwnerOwnedAdditiveFunctionAndRetries(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("cut over additive-function fixture: %v", err)
	}
	migrationDirectory := t.TempDir()
	migration := `-- +goose Up
CREATE FUNCTION public.v2_004_additive_function() RETURNS integer
LANGUAGE sql IMMUTABLE AS $$ SELECT 1 $$;
REVOKE ALL ON FUNCTION public.v2_004_additive_function() FROM PUBLIC;
CREATE TABLE public.v2_004_additive_relation (id integer PRIMARY KEY);

-- +goose Down
DROP TABLE public.v2_004_additive_relation;
DROP FUNCTION public.v2_004_additive_function();
`
	if err := os.WriteFile(filepath.Join(migrationDirectory, "202607190051_v2_004_additive_function.sql"), []byte(migration), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Up(ctx, harness.migratorURL(), migrationDirectory); err != nil {
		t.Fatalf("apply owner-owned additive function: %v", err)
	}
	if err := Up(ctx, harness.migratorURL(), migrationDirectory); err != nil {
		t.Fatalf("retry owner-owned additive function migration: %v", err)
	}
	database, err := sql.Open("pgx", harness.migratorURL())
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	var owner string
	if err := database.QueryRowContext(ctx, `
		SELECT pg_catalog.pg_get_userbyid(procedure.proowner)
		FROM pg_catalog.pg_proc AS procedure
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid=procedure.pronamespace
		WHERE namespace.nspname='public' AND procedure.proname='v2_004_additive_function'
	`).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	if owner != ownerRole {
		t.Fatalf("additive function owner=%s want %s", owner, ownerRole)
	}
	if err := database.QueryRowContext(ctx, `
		SELECT pg_catalog.pg_get_userbyid(class.relowner)
		FROM pg_catalog.pg_class AS class
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid=class.relnamespace
		WHERE namespace.nspname='public' AND class.relname='v2_004_additive_relation'
	`).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	if owner != ownerRole {
		t.Fatalf("additive relation owner=%s want %s", owner, ownerRole)
	}
}

func TestMigrationAuthorityRejectsMigratorOwnedAdditiveRelation(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("cut over hostile-relation fixture: %v", err)
	}
	migrationDirectory := t.TempDir()
	migration := `-- +goose Up
GRANT CREATE ON SCHEMA public TO zapna_core_migrator;
RESET ROLE;
CREATE TABLE public.v2_004_migrator_owned_relation (id integer PRIMARY KEY);
SET ROLE zapna_core_owner;
REVOKE CREATE ON SCHEMA public FROM zapna_core_migrator;

-- +goose Down
DROP TABLE public.v2_004_migrator_owned_relation;
`
	if err := os.WriteFile(filepath.Join(migrationDirectory, "202607190051_v2_004_migrator_owned_relation.sql"), []byte(migration), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Up(ctx, harness.migratorURL(), migrationDirectory); err == nil || !strings.Contains(err.Error(), "migrator owns PostgreSQL objects") {
		t.Fatalf("migrator-owned additive relation postflight error=%v", err)
	}
	database, err := sql.Open("pgx", harness.migratorURL())
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	var owner string
	if err := database.QueryRowContext(ctx, `
		SELECT pg_catalog.pg_get_userbyid(class.relowner)
		FROM pg_catalog.pg_class AS class
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid=class.relnamespace
		WHERE namespace.nspname='public' AND class.relname='v2_004_migrator_owned_relation'
	`).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	if owner != migratorRole {
		t.Fatalf("hostile additive relation owner=%s want %s", owner, migratorRole)
	}
	if err := Up(ctx, harness.migratorURL(), migrationDirectory); err == nil || !strings.Contains(err.Error(), "migrator owns PostgreSQL objects") {
		t.Fatalf("retry accepted a committed migrator-owned relation: %v", err)
	}
}

func TestMigrationAuthorityRejectsMigratorOwnedNonRelationObject(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	ctx := context.Background()
	if err := Cutover(ctx, harness.authorityConfig()); err != nil {
		t.Fatalf("cut over hostile-type fixture: %v", err)
	}
	migrationDirectory := t.TempDir()
	migration := `-- +goose Up
GRANT CREATE ON SCHEMA public TO zapna_core_migrator;
RESET ROLE;
CREATE TYPE public.v2_004_migrator_owned_type AS ENUM ('unsafe');
SET ROLE zapna_core_owner;
REVOKE CREATE ON SCHEMA public FROM zapna_core_migrator;

-- +goose Down
DROP TYPE public.v2_004_migrator_owned_type;
`
	if err := os.WriteFile(filepath.Join(migrationDirectory, "202607190051_v2_004_migrator_owned_type.sql"), []byte(migration), 0o600); err != nil {
		t.Fatal(err)
	}
	for attempt := 1; attempt <= 2; attempt++ {
		if err := Up(ctx, harness.migratorURL(), migrationDirectory); err == nil || !strings.Contains(err.Error(), "migrator owns PostgreSQL objects") {
			t.Fatalf("attempt %d accepted a migrator-owned type: %v", attempt, err)
		}
	}
}

func TestExistingBaselineVerificationDoesNotRepairMissingRiverState(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	database, err := sql.Open("pgx", harness.applicationURL())
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if _, err := database.ExecContext(context.Background(), `DROP TABLE public.river_job CASCADE`); err != nil {
		t.Fatalf("remove River sentinel: %v", err)
	}
	if err := PrepareLegacyBaselineForFixture(context.Background(), harness.applicationURL(), harness.migrationDirectory); err == nil {
		t.Fatal("existing baseline silently repaired missing River state")
	}
	var present bool
	if err := database.QueryRowContext(context.Background(), `SELECT pg_catalog.to_regclass('public.river_job') IS NOT NULL`).Scan(&present); err != nil {
		t.Fatal(err)
	}
	if present {
		t.Fatal("existing baseline verification recreated River state")
	}
}

func TestExistingBaselineVerificationIsInventoryIdentical(t *testing.T) {
	harness := newAuthorityIntegrationHarness(t, false)
	before := authorityStateFingerprint(t, harness)
	if err := PrepareLegacyBaselineForFixture(context.Background(), harness.applicationURL(), harness.migrationDirectory); err != nil {
		t.Fatalf("verify existing exact baseline: %v", err)
	}
	if after := authorityStateFingerprint(t, harness); after != before {
		t.Fatal("existing exact baseline verification mutated catalog inventory")
	}
}

func TestBoundedGlobalMigrationAuthorityCompatibility(t *testing.T) {
	t.Run("non_read_committed_fails_before_grants", func(t *testing.T) {
		harness, _ := newBoundedGlobalHarness(t)
		err := runBoundedGlobal(context.Background(), harness, sql.LevelSerializable, boundedGlobalOptions{})
		if !errors.Is(err, errBoundedGlobalIsolation) {
			t.Fatalf("non-READ COMMITTED block error = %v", err)
		}
		assertBoundedGlobalState(t, harness, 0, false)
	})
	t.Run("rollback_retry_revokes_temporary_authority", func(t *testing.T) {
		harness, runtime := newBoundedGlobalHarness(t)
		err := runBoundedGlobal(context.Background(), harness, sql.LevelReadCommitted, boundedGlobalOptions{failAfterData: true})
		if !errors.Is(err, errInjectedBoundedGlobal) {
			t.Fatalf("injected bounded-global error = %v", err)
		}
		assertBoundedGlobalState(t, harness, 0, false)
		if err := runBoundedGlobal(context.Background(), harness, sql.LevelReadCommitted, boundedGlobalOptions{}); err != nil {
			t.Fatalf("bounded-global retry: %v", err)
		}
		assertBoundedGlobalState(t, harness, 2, true)
		assertBoundedKeySetsEqual(t, harness)
		assertBoundedGlobalRuntimeIsolation(t, runtime)
	})
	t.Run("publisher_first_commit_is_visible_after_lock", func(t *testing.T) {
		harness, runtime := newBoundedGlobalHarness(t)
		publisher, err := runtime.Begin(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		defer publisher.Rollback(context.Background()) //nolint:errcheck -- commit path is asserted
		setTenantGUCs(t, publisher, "10000000-0000-4000-8000-000000000001")
		if _, err := publisher.Exec(context.Background(), `
			INSERT INTO public.authority_source (tenant_id, item_key, payload)
			VALUES ('10000000-0000-4000-8000-000000000001', 'publisher-first', 'committed-before-lock')
		`); err != nil {
			t.Fatal(err)
		}
		migrationURL := withIntegrationApplicationName(t, harness.migratorURL(), "v2-004-publisher-first")
		migrationDB, err := sql.Open("pgx", migrationURL)
		if err != nil {
			t.Fatal(err)
		}
		defer migrationDB.Close()
		result := make(chan error, 1)
		go func() {
			result <- runBoundedGlobalWithDB(context.Background(), migrationDB, sql.LevelReadCommitted, boundedGlobalOptions{})
		}()
		waitForApplicationLock(t, harness, "v2-004-publisher-first")
		if err := publisher.Commit(context.Background()); err != nil {
			t.Fatal(err)
		}
		if err := <-result; err != nil {
			t.Fatalf("publisher-first bounded migration: %v", err)
		}
		assertBoundedGlobalState(t, harness, 3, true)
		assertBoundedKeySetsEqual(t, harness)
	})
	t.Run("source_write_fencing_and_continuous_coverage", func(t *testing.T) {
		harness, runtime := newBoundedGlobalHarness(t)
		locked := make(chan struct{})
		release := make(chan struct{})
		var once sync.Once
		migrationResult := make(chan error, 1)
		go func() {
			migrationResult <- runBoundedGlobal(context.Background(), harness, sql.LevelReadCommitted, boundedGlobalOptions{
				afterLock: func() {
					once.Do(func() { close(locked) })
					<-release
				},
			})
		}()
		<-locked
		publisherConfig, err := pgxpool.ParseConfig(harness.applicationURL())
		if err != nil {
			t.Fatal(err)
		}
		publisherConfig.ConnConfig.RuntimeParams["application_name"] = "v2-004-source-writer"
		publisherPool, err := pgxpool.NewWithConfig(context.Background(), publisherConfig)
		if err != nil {
			t.Fatal(err)
		}
		defer publisherPool.Close()
		publisherResult := make(chan error, 1)
		go func() {
			publisherResult <- coredb.WithTenant(context.Background(), publisherPool, coredb.TenantContext{
				TenantID: "10000000-0000-4000-8000-000000000002", RequestID: "90000000-0000-4000-8000-000000000004", ActorID: "integration:v2-004",
			}, func(ctx context.Context, tx coredb.Tx) error {
				_, err := tx.Exec(ctx, `
					INSERT INTO public.authority_source (tenant_id, item_key, payload)
					VALUES ('10000000-0000-4000-8000-000000000002', 'writer-fenced', 'covered-by-trigger')
				`)
				return err
			})
		}()
		waitForApplicationLock(t, harness, "v2-004-source-writer")
		close(release)
		if err := <-migrationResult; err != nil {
			t.Fatalf("source-fencing migration: %v", err)
		}
		if err := <-publisherResult; err != nil {
			t.Fatalf("source-fencing publisher: %v", err)
		}
		assertBoundedGlobalState(t, harness, 3, true)
		assertBoundedKeySetsEqual(t, harness)
		assertBoundedGlobalRuntimeIsolation(t, runtime)
	})
}

type boundedGlobalOptions struct {
	failAfterData bool
	afterLock     func()
}

var (
	errBoundedGlobalIsolation = errors.New("bounded global migration requires READ COMMITTED")
	errInjectedBoundedGlobal  = errors.New("injected bounded global failure")
)

func newBoundedGlobalHarness(t *testing.T) (*authorityIntegrationHarness, *pgxpool.Pool) {
	t.Helper()
	harness := newAuthorityIntegrationHarness(t, false)
	if err := Cutover(context.Background(), harness.authorityConfig()); err != nil {
		t.Fatalf("cut over bounded-global fixture: %v", err)
	}
	migrator, err := sql.Open("pgx", harness.migratorURL())
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		"SET ROLE " + ownerRole,
		`CREATE TABLE public.authority_source (
			tenant_id uuid NOT NULL, item_key text NOT NULL, payload text NOT NULL,
			PRIMARY KEY (tenant_id, item_key)
		)`,
		`CREATE TABLE public.authority_target (
			tenant_id uuid NOT NULL, item_key text NOT NULL, payload text NOT NULL,
			PRIMARY KEY (tenant_id, item_key)
		)`,
		`ALTER TABLE public.authority_source ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE public.authority_source FORCE ROW LEVEL SECURITY`,
		`ALTER TABLE public.authority_target ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE public.authority_target FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY authority_source_tenant ON public.authority_source FOR ALL
			USING (tenant_id = NULLIF(pg_catalog.current_setting('app.tenant_id', true), '')::uuid)
			WITH CHECK (tenant_id = NULLIF(pg_catalog.current_setting('app.tenant_id', true), '')::uuid)`,
		`CREATE POLICY authority_target_tenant ON public.authority_target FOR ALL
			USING (tenant_id = NULLIF(pg_catalog.current_setting('app.tenant_id', true), '')::uuid)
			WITH CHECK (tenant_id = NULLIF(pg_catalog.current_setting('app.tenant_id', true), '')::uuid)`,
		`GRANT SELECT, INSERT, UPDATE ON TABLE public.authority_source TO zapna_core_runtime`,
		`GRANT SELECT, INSERT, UPDATE ON TABLE public.authority_target TO zapna_core_runtime`,
		"RESET ROLE",
	} {
		if _, err := migrator.ExecContext(context.Background(), statement); err != nil {
			_ = migrator.Close()
			t.Fatalf("prepare bounded-global fixture: %v", err)
		}
	}
	if err := migrator.Close(); err != nil {
		t.Fatal(err)
	}
	runtime, err := pgxpool.New(context.Background(), harness.applicationURL())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(runtime.Close)
	for _, fixture := range []struct{ tenant, key string }{
		{"10000000-0000-4000-8000-000000000001", "tenant-a"},
		{"10000000-0000-4000-8000-000000000002", "tenant-b"},
	} {
		err := coredb.WithTenant(context.Background(), runtime, coredb.TenantContext{
			TenantID: fixture.tenant, RequestID: "90000000-0000-4000-8000-000000000005", ActorID: "integration:v2-004",
		}, func(ctx context.Context, tx coredb.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO public.authority_source (tenant_id, item_key, payload) VALUES ($1::uuid, $2, 'seeded')`, fixture.tenant, fixture.key)
			return err
		})
		if err != nil {
			t.Fatalf("seed bounded-global fixture: %v", err)
		}
	}
	return harness, runtime
}

func runBoundedGlobal(ctx context.Context, harness *authorityIntegrationHarness, isolation sql.IsolationLevel, options boundedGlobalOptions) error {
	database, err := sql.Open("pgx", harness.migratorURL())
	if err != nil {
		return err
	}
	defer database.Close()
	return runBoundedGlobalWithDB(ctx, database, isolation, options)
}

func runBoundedGlobalWithDB(ctx context.Context, database *sql.DB, isolation sql.IsolationLevel, options boundedGlobalOptions) error {
	transaction, err := database.BeginTx(ctx, &sql.TxOptions{Isolation: isolation})
	if err != nil {
		return err
	}
	defer transaction.Rollback() //nolint:errcheck -- primary operation is authoritative
	for _, statement := range []string{"SET LOCAL search_path TO pg_catalog, public", "SET LOCAL row_security = on"} {
		if _, err := transaction.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	var observedIsolation string
	if err := transaction.QueryRowContext(ctx, `SELECT pg_catalog.current_setting('transaction_isolation')`).Scan(&observedIsolation); err != nil {
		return err
	}
	if observedIsolation != "read committed" {
		return errBoundedGlobalIsolation
	}
	if _, err := transaction.ExecContext(ctx, "SET LOCAL ROLE "+ownerRole); err != nil {
		return err
	}
	var sessionUser, currentUser string
	var ownerBypass bool
	if err := transaction.QueryRowContext(ctx, `
		SELECT session_user, current_user, role.rolbypassrls
		FROM pg_catalog.pg_roles AS role WHERE role.rolname = current_user
	`).Scan(&sessionUser, &currentUser, &ownerBypass); err != nil {
		return err
	}
	if sessionUser != migratorRole || currentUser != ownerRole || ownerBypass {
		return errors.New("bounded global owner identity failed")
	}
	if _, err := transaction.ExecContext(ctx, `LOCK TABLE public.authority_source IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		return err
	}
	if options.afterLock != nil {
		options.afterLock()
	}
	for _, statement := range []string{
		`GRANT SELECT ON TABLE public.authority_source TO zapna_core_migrator`,
		`GRANT SELECT, INSERT, UPDATE ON TABLE public.authority_target TO zapna_core_migrator`,
		`SET LOCAL ROLE NONE`,
	} {
		if _, err := transaction.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	var bypass bool
	if err := transaction.QueryRowContext(ctx, `
		SELECT role.rolbypassrls FROM pg_catalog.pg_roles AS role
		WHERE session_user = current_user AND role.rolname = current_user
	`).Scan(&bypass); err != nil || !bypass {
		return errors.New("bounded global migrator identity failed")
	}
	if _, err := transaction.ExecContext(ctx, `
		INSERT INTO public.authority_target (tenant_id, item_key, payload)
		SELECT tenant_id, item_key, payload FROM public.authority_source
	`); err != nil {
		return err
	}
	var parity bool
	if err := transaction.QueryRowContext(ctx, `
		SELECT NOT EXISTS (
			(SELECT tenant_id, item_key FROM public.authority_source EXCEPT SELECT tenant_id, item_key FROM public.authority_target)
			UNION ALL
			(SELECT tenant_id, item_key FROM public.authority_target EXCEPT SELECT tenant_id, item_key FROM public.authority_source)
		)
	`).Scan(&parity); err != nil || !parity {
		return errors.New("bounded global parity failed")
	}
	if options.failAfterData {
		return errInjectedBoundedGlobal
	}
	for _, statement := range []string{
		"SET LOCAL ROLE " + ownerRole,
		`REVOKE SELECT ON TABLE public.authority_source FROM zapna_core_migrator`,
		`REVOKE SELECT, INSERT, UPDATE ON TABLE public.authority_target FROM zapna_core_migrator`,
		`CREATE FUNCTION public.authority_source_mirror_v1() RETURNS trigger
			LANGUAGE plpgsql SET search_path = pg_catalog, public AS $function$
			BEGIN
				INSERT INTO public.authority_target (tenant_id, item_key, payload)
				VALUES (NEW.tenant_id, NEW.item_key, NEW.payload)
				ON CONFLICT (tenant_id, item_key) DO UPDATE SET payload = EXCLUDED.payload;
				RETURN NEW;
			END
			$function$`,
		`CREATE TRIGGER authority_source_continuous_coverage
			AFTER INSERT OR UPDATE ON public.authority_source
			FOR EACH ROW EXECUTE FUNCTION public.authority_source_mirror_v1()`,
	} {
		if _, err := transaction.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return transaction.Commit()
}

func assertBoundedGlobalState(t *testing.T, harness *authorityIntegrationHarness, wantRows int, wantTrigger bool) {
	t.Helper()
	config, err := pgx.ParseConfig(harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	database, err := pgx.ConnectConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close(context.Background()) //nolint:errcheck -- assertions are authoritative
	var rows int
	var trigger bool
	var sourceSelect, targetSelect, targetInsert, targetUpdate bool
	err = database.QueryRow(context.Background(), `
		SELECT
			(SELECT pg_catalog.count(*) FROM public.authority_target),
			EXISTS (SELECT 1 FROM pg_catalog.pg_trigger WHERE tgrelid = 'public.authority_source'::pg_catalog.regclass AND tgname = 'authority_source_continuous_coverage' AND NOT tgisinternal),
			pg_catalog.has_table_privilege('zapna_core_migrator', 'public.authority_source', 'SELECT'),
			pg_catalog.has_table_privilege('zapna_core_migrator', 'public.authority_target', 'SELECT'),
			pg_catalog.has_table_privilege('zapna_core_migrator', 'public.authority_target', 'INSERT'),
			pg_catalog.has_table_privilege('zapna_core_migrator', 'public.authority_target', 'UPDATE')
	`).Scan(&rows, &trigger, &sourceSelect, &targetSelect, &targetInsert, &targetUpdate)
	if err != nil {
		t.Fatal(err)
	}
	if rows != wantRows || trigger != wantTrigger || sourceSelect || targetSelect || targetInsert || targetUpdate {
		t.Fatalf("bounded-global state rows=%d trigger=%t temporary_acl=%t/%t/%t/%t", rows, trigger, sourceSelect, targetSelect, targetInsert, targetUpdate)
	}
}

func assertBoundedKeySetsEqual(t *testing.T, harness *authorityIntegrationHarness) {
	t.Helper()
	config, err := pgx.ParseConfig(harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	database, err := pgx.ConnectConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close(context.Background()) //nolint:errcheck -- assertion is authoritative
	var equal bool
	if err := database.QueryRow(context.Background(), `
		SELECT NOT EXISTS (
			(SELECT tenant_id, item_key FROM public.authority_source EXCEPT SELECT tenant_id, item_key FROM public.authority_target)
			UNION ALL
			(SELECT tenant_id, item_key FROM public.authority_target EXCEPT SELECT tenant_id, item_key FROM public.authority_source)
		)
	`).Scan(&equal); err != nil || !equal {
		t.Fatalf("bounded key sets equal=%t, err=%v", equal, err)
	}
}

func assertBoundedGlobalRuntimeIsolation(t *testing.T, runtime *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	for _, relation := range []string{"authority_source", "authority_target"} {
		var count int
		if err := runtime.QueryRow(ctx, "SELECT pg_catalog.count(*) FROM public."+relation).Scan(&count); err != nil {
			t.Fatalf("count %s without tenant context: %v", relation, err)
		}
		if count != 0 {
			t.Fatalf("%s exposed %d rows without tenant context", relation, count)
		}
		_, err := runtime.Exec(ctx, "INSERT INTO public."+relation+" (tenant_id, item_key, payload) VALUES ('10000000-0000-4000-8000-000000000001', $1, 'no-context')", "no-context-"+relation)
		assertIntegrationSQLState(t, err, "42501", "insert into "+relation+" without tenant context")
	}

	tenantA := coredb.TenantContext{
		TenantID: "10000000-0000-4000-8000-000000000001", RequestID: "90000000-0000-4000-8000-000000000006", ActorID: "integration:v2-004",
	}
	if err := coredb.WithTenant(ctx, runtime, tenantA, func(ctx context.Context, tx coredb.Tx) error {
		for _, relation := range []string{"authority_source", "authority_target"} {
			var tenantAVisible, tenantBVisible int
			if err := tx.QueryRow(ctx, "SELECT pg_catalog.count(*) FROM public."+relation+" WHERE item_key = 'tenant-a'").Scan(&tenantAVisible); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, "SELECT pg_catalog.count(*) FROM public."+relation+" WHERE item_key = 'tenant-b'").Scan(&tenantBVisible); err != nil {
				return err
			}
			if tenantAVisible != 1 || tenantBVisible != 0 {
				return fmt.Errorf("%s tenant isolation visible=%d cross_tenant=%d", relation, tenantAVisible, tenantBVisible)
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("tenant A visibility: %v", err)
	}

	for _, relation := range []string{"authority_source", "authority_target"} {
		err := coredb.WithTenant(ctx, runtime, tenantA, func(ctx context.Context, tx coredb.Tx) error {
			_, err := tx.Exec(ctx, "INSERT INTO public."+relation+" (tenant_id, item_key, payload) VALUES ('10000000-0000-4000-8000-000000000002', $1, 'cross-tenant')", "cross-tenant-"+relation)
			return err
		})
		assertIntegrationSQLState(t, err, "42501", "cross-tenant insert into "+relation)
	}
}

func assertIntegrationSQLState(t *testing.T, err error, want, action string) {
	t.Helper()
	var state interface{ SQLState() string }
	if !errors.As(err, &state) || state.SQLState() != want {
		t.Fatalf("%s error=%v SQLSTATE=%v, want %s", action, err, state, want)
	}
}

func waitForApplicationLock(t *testing.T, harness *authorityIntegrationHarness, applicationName string) {
	t.Helper()
	config, err := pgx.ParseConfig(harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	database, err := pgx.ConnectConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close(context.Background()) //nolint:errcheck -- wait assertion is authoritative
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var waiting bool
		if err := database.QueryRow(context.Background(), `
			SELECT coalesce(pg_catalog.bool_or(wait_event_type = 'Lock'), false)
			FROM pg_catalog.pg_stat_activity
			WHERE datname = $1 AND application_name = $2
		`, harness.databaseName, applicationName).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("%s did not wait on the source lock", applicationName)
}

func setTenantGUCs(t *testing.T, transaction pgx.Tx, tenantID string) {
	t.Helper()
	for key, value := range map[string]string{
		"app.tenant_id": tenantID, "app.request_id": "90000000-0000-4000-8000-000000000006", "app.actor_id": "integration:v2-004",
	} {
		if _, err := transaction.Exec(context.Background(), `SELECT pg_catalog.set_config($1, $2, true)`, key, value); err != nil {
			t.Fatal(err)
		}
	}
}

func withIntegrationApplicationName(t *testing.T, raw, applicationName string) string {
	t.Helper()
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set("application_name", applicationName)
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func newAuthorityIntegrationHarness(t *testing.T, hostile bool) *authorityIntegrationHarness {
	t.Helper()
	clusterURL := strings.TrimSpace(os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL"))
	if clusterURL == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	clusterConfig, err := pgx.ParseConfig(clusterURL)
	if err != nil {
		t.Fatalf("parse authority cluster URL: %v", err)
	}
	suffix := randomIntegrationHex(t, 12)
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatalf("resolve migrations: %v", err)
	}
	harness := &authorityIntegrationHarness{
		clusterConfig: clusterConfig, databaseName: "zapna_it_" + randomIntegrationHex(t, 16),
		siblingDatabaseName: "zapna_sibling_" + suffix,
		applicationRole:     "zapna_it_app_" + suffix,
		applicationPassword: randomIntegrationHex(t, 24),
		migratorPassword:    randomIntegrationHex(t, 24),
		migrationDirectory:  migrationDirectory,
		evidenceDirectory:   filepath.Join(t.TempDir(), "implementation"),
	}
	if err := os.Mkdir(harness.evidenceDirectory, 0o700); err != nil {
		t.Fatalf("create evidence implementation directory: %v", err)
	}
	ctx := context.Background()
	admin, err := pgx.ConnectConfig(ctx, clusterConfig)
	if err != nil {
		t.Fatalf("connect authority cluster: %v", err)
	}
	defer admin.Close(ctx) //nolint:errcheck -- setup failure is authoritative
	for _, statement := range []string{
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_owner') THEN CREATE ROLE zapna_core_owner; END IF; END $$`,
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_migrator') THEN CREATE ROLE zapna_core_migrator; END IF; END $$`,
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_runtime') THEN CREATE ROLE zapna_core_runtime; END IF; END $$`,
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_import_parser_raw_executor') THEN CREATE ROLE zapna_import_parser_raw_executor; END IF; END $$`,
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_import_parser_maintenance') THEN CREATE ROLE zapna_import_parser_maintenance; END IF; END $$`,
		`ALTER ROLE zapna_core_owner NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
		`ALTER ROLE zapna_core_migrator LOGIN NOSUPERUSER BYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
		`ALTER ROLE zapna_core_runtime NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
		`ALTER ROLE zapna_import_parser_raw_executor NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
		`ALTER ROLE zapna_import_parser_maintenance NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
		`REVOKE zapna_core_owner FROM zapna_core_migrator`,
		`ALTER ROLE zapna_core_owner RESET ALL`,
		`ALTER ROLE zapna_core_migrator RESET ALL`,
		`ALTER ROLE zapna_core_runtime RESET ALL`,
		`ALTER ROLE zapna_import_parser_raw_executor RESET ALL`,
		`ALTER ROLE zapna_import_parser_maintenance RESET ALL`,
		"CREATE ROLE " + quoteIdentifier(harness.applicationRole) + " LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION INHERIT PASSWORD " + quoteLiteral(harness.applicationPassword),
		"GRANT zapna_core_runtime TO " + quoteIdentifier(harness.applicationRole) + " WITH ADMIN FALSE, INHERIT TRUE, SET FALSE",
		"CREATE DATABASE " + quoteIdentifier(harness.databaseName) + " OWNER " + quoteIdentifier(harness.applicationRole),
		"CREATE DATABASE " + quoteIdentifier(harness.siblingDatabaseName),
		"GRANT CONNECT ON DATABASE " + quoteIdentifier(harness.siblingDatabaseName) + " TO PUBLIC",
	} {
		if _, err := admin.Exec(ctx, statement); err != nil {
			t.Fatalf("prepare authority baseline: %v", err)
		}
	}
	t.Cleanup(func() { harness.cleanup(t) })
	legacy, err := sql.Open("pgx", harness.applicationURL())
	if err != nil {
		t.Fatalf("open legacy baseline: %v", err)
	}
	legacy.SetMaxOpenConns(1)
	legacy.SetMaxIdleConns(1)
	if _, err := legacy.ExecContext(ctx, "ALTER SCHEMA public OWNER TO "+quoteIdentifier(harness.applicationRole)); err != nil {
		_ = legacy.Close()
		t.Fatalf("establish legacy schema owner: %v", err)
	}
	if err := legacy.Close(); err != nil {
		t.Fatalf("close legacy baseline: %v", err)
	}
	if err := PrepareLegacyBaselineForFixture(ctx, harness.applicationURL(), harness.migrationDirectory); err != nil {
		t.Fatalf("apply accepted legacy baseline: %v", err)
	}
	if hostile {
		harness.makeRoleAndSettingStateHostile(t, admin)
	}
	return harness
}

func (h *authorityIntegrationHarness) makeRoleAndSettingStateHostile(t *testing.T, admin *pgx.Conn) {
	t.Helper()
	ctx := context.Background()
	staleRole := "zapna_stale_" + strings.TrimPrefix(h.siblingDatabaseName, "zapna_sibling_")
	for _, statement := range []string{
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_owner') THEN CREATE ROLE zapna_core_owner; END IF; END $$`,
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_migrator') THEN CREATE ROLE zapna_core_migrator; END IF; END $$`,
		`ALTER ROLE zapna_core_owner LOGIN BYPASSRLS INHERIT`,
		`ALTER ROLE zapna_core_migrator LOGIN BYPASSRLS INHERIT PASSWORD ` + quoteLiteral(h.migratorPassword),
		"CREATE ROLE " + quoteIdentifier(staleRole) + " NOLOGIN NOBYPASSRLS",
		"GRANT zapna_core_migrator TO " + quoteIdentifier(staleRole) + " WITH ADMIN TRUE, INHERIT TRUE, SET TRUE",
		"GRANT zapna_import_parser_maintenance TO " + quoteIdentifier(h.applicationRole) + " WITH ADMIN FALSE, INHERIT TRUE, SET TRUE",
		`ALTER ROLE zapna_core_migrator SET default_transaction_isolation = 'serializable'`,
		"ALTER ROLE " + quoteIdentifier(h.applicationRole) + " IN DATABASE " + quoteIdentifier(h.databaseName) + " SET search_path = public",
		"ALTER DATABASE " + quoteIdentifier(h.databaseName) + " SET default_transaction_isolation = 'repeatable read'",
		"ALTER DATABASE " + quoteIdentifier(h.databaseName) + " SET standard_conforming_strings = off",
	} {
		if _, err := admin.Exec(ctx, statement); err != nil {
			t.Fatalf("prepare hostile role state: %v", err)
		}
	}
}

func (h *authorityIntegrationHarness) authorityConfig() AuthorityConfig {
	return AuthorityConfig{
		AdminDatabaseURL: h.adminTargetURL(), MigratorPassword: h.migratorPassword, ApplicationRole: h.applicationRole,
		CandidateSHA: integrationCandidateSHA, ReleaseID: "integration-authority",
		EvidenceHashSalt: strings.Repeat("i", 32), EvidenceOut: h.evidencePath("integration-authority", "authority.json"),
	}
}

func (h *authorityIntegrationHarness) evidencePath(releaseID, name string) string {
	return filepath.Join(h.evidenceDirectory, releaseID, name)
}

func (h *authorityIntegrationHarness) applicationURL() string {
	return integrationConnectionString(h.clusterConfig, h.databaseName, h.applicationRole, h.applicationPassword)
}

func (h *authorityIntegrationHarness) migratorURL() string {
	return integrationConnectionString(h.clusterConfig, h.databaseName, migratorRole, h.migratorPassword)
}

func (h *authorityIntegrationHarness) adminTargetURL() string {
	return integrationConnectionString(h.clusterConfig, h.databaseName, h.clusterConfig.User, h.clusterConfig.Password)
}

func (h *authorityIntegrationHarness) cleanup(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	admin, err := pgx.ConnectConfig(ctx, h.clusterConfig)
	if err != nil {
		t.Errorf("connect authority cleanup: %v", err)
		return
	}
	defer admin.Close(ctx) //nolint:errcheck -- cleanup assertions report statements
	for _, database := range []string{h.databaseName, h.siblingDatabaseName} {
		_, _ = admin.Exec(ctx, `SELECT pg_catalog.pg_terminate_backend(pid) FROM pg_catalog.pg_stat_activity WHERE datname = $1 AND pid <> pg_catalog.pg_backend_pid()`, database)
		if _, err := admin.Exec(ctx, "DROP DATABASE IF EXISTS "+quoteIdentifier(database)); err != nil {
			t.Errorf("drop integration database: %v", err)
		}
	}
	staleRole := "zapna_stale_" + strings.TrimPrefix(h.siblingDatabaseName, "zapna_sibling_")
	for _, role := range []string{h.applicationRole, staleRole} {
		_, _ = admin.Exec(ctx, "DROP OWNED BY "+quoteIdentifier(role))
		if _, err := admin.Exec(ctx, "DROP ROLE IF EXISTS "+quoteIdentifier(role)); err != nil {
			t.Errorf("drop integration role: %v", err)
		}
	}
	if _, err := admin.Exec(ctx, `REVOKE zapna_core_owner FROM zapna_core_migrator`); err != nil {
		t.Errorf("restore authority-test cluster membership baseline: %v", err)
	}
}

func assertV2026RegistryExactState(t *testing.T, harness *authorityIntegrationHarness) {
	t.Helper()
	database, err := sql.Open("pgx", harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	state, err := loadV2026RegistryAuthority(context.Background(), database)
	if err != nil {
		t.Fatal(err)
	}
	phase, err := validateV2026RegistryAuthority(state, harness.applicationRole)
	if err != nil || phase != v2026RegistryAuthorityExact {
		t.Fatalf("V2-026 registry exact authority phase=%v err=%v", phase, err)
	}
}

func v2026RegistryRowsJSON(t *testing.T, harness *authorityIntegrationHarness) string {
	t.Helper()
	database, err := sql.Open("pgx", harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	var rows string
	if err := database.QueryRowContext(context.Background(), `
		SELECT COALESCE(pg_catalog.jsonb_agg(pg_catalog.to_jsonb(action) ORDER BY action.action_key), '[]'::jsonb)::text
		FROM public.auth_step_up_action AS action
	`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	return rows
}

func v2026RegistryUnrelatedRowsJSON(t *testing.T, harness *authorityIntegrationHarness) string {
	t.Helper()
	database, err := sql.Open("pgx", harness.applicationURL())
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	var rows string
	if err := database.QueryRowContext(context.Background(), `
		SELECT COALESCE(pg_catalog.jsonb_agg(pg_catalog.to_jsonb(action) ORDER BY action.action_key), '[]'::jsonb)::text
		FROM public.auth_step_up_action AS action
		WHERE action.action_key <> ALL($1::text[])
	`, pqTextArray(v2026RegistryActionKeys)).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	return rows
}

func preseedV2026RegistryRows(t *testing.T, harness *authorityIntegrationHarness) {
	t.Helper()
	database, err := sql.Open("pgx", harness.applicationURL())
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	for _, actionKey := range v2026RegistryActionKeys {
		if _, err := database.ExecContext(context.Background(), `
			INSERT INTO public.auth_step_up_action (
				action_key, owner_spec_id, capability, allowed_actor_types, proof_policy,
				ttl_seconds, target_binding, two_person_policy, route_patterns, audit_event,
				enabled, enforcement_mode, registry_version
			) VALUES (
				$1, 'V2-999', 'stale.capability', ARRAY['tenant_member']::text[],
				'customer_otp_device', 60, 'none', 'not_required',
				ARRAY['POST /stale']::text[], 'auth.step_up.denied', false, 'shadow', 99
			)
		`, actionKey); err != nil {
			t.Fatalf("preseed stale V2-026 registry row %s: %v", actionKey, err)
		}
	}
}

func assertV2026RepositoryHeadRows(t *testing.T, harness *authorityIntegrationHarness) {
	t.Helper()
	database, err := sql.Open("pgx", harness.applicationURL())
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	var head int64
	if err := database.QueryRowContext(context.Background(), `
		SELECT pg_catalog.max(version_id) FILTER (WHERE is_applied)
		FROM public.goose_db_version
	`).Scan(&head); err != nil || head != 202607300026 {
		t.Fatalf("repository migration head=%d err=%v, want 202607300026", head, err)
	}
	var exactRows int
	if err := database.QueryRowContext(context.Background(), `
		WITH expected (
			action_key, owner_spec_id, capability, route_pattern
		) AS (VALUES
			('catalog_import_apply', 'V2-025', 'catalog.import.apply', 'POST /v1/catalog-import/runs/{import_run_id}/apply'),
			('catalog_import_approve', 'V2-025', 'catalog.import.approve', 'POST /v1/catalog-import/runs/{import_run_id}/approve'),
			('catalog_import_repair', 'V2-025', 'catalog.import.repair', 'POST /v1/catalog-import/runs/{import_run_id}/repair'),
			('commercial_configuration_activate', 'V2-039', 'commercial.configuration.activate', 'POST /v1/operator/commercial-configuration/activations'),
			('mapping_profile_activate', 'V2-035', 'mapping.profile.activate', 'POST /v1/mapping/profiles/{mapping_profile_id}/activate'),
			('mapping_profile_revoke', 'V2-035', 'mapping.profile.revoke', 'POST /v1/mapping/profiles/{mapping_profile_id}/revoke')
		)
		SELECT pg_catalog.count(*)
		FROM expected
		JOIN public.auth_step_up_action AS action USING (action_key)
		WHERE action.owner_spec_id = expected.owner_spec_id
			AND action.capability = expected.capability
			AND action.allowed_actor_types = ARRAY['tenant_member']::text[]
			AND action.proof_policy = 'staff_totp_or_webauthn'
			AND action.ttl_seconds = 120
			AND action.target_binding = 'resource'
			AND action.two_person_policy = 'not_required'
			AND action.route_patterns = ARRAY[expected.route_pattern]::text[]
			AND action.audit_event = 'auth.step_up.denied'
			AND NOT action.enabled
			AND action.enforcement_mode = 'shadow'
			AND action.registry_version = 1
			AND action.disabled_at IS NULL
			AND action.disabled_reason IS NULL
			AND action.disabled_by_actor_id IS NULL
	`).Scan(&exactRows); err != nil || exactRows != len(v2026RegistryActionKeys) {
		t.Fatalf("exact V2-026 repository-head rows=%d err=%v, want %d", exactRows, err, len(v2026RegistryActionKeys))
	}
}

func assertV2026MigrationHash(t *testing.T, migrationDirectory string) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(
		migrationDirectory,
		"202607300026_v2_026_import_control_room_permissions.sql",
	))
	if err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprintf("%X", sha256.Sum256(body))
	const want = "3D32E403308478494454703274644E3F8F7ED3654E164326A5A6C4B5D87729D8"
	if got != want {
		t.Fatalf("immutable V2-026 migration SHA-256=%s, want %s", got, want)
	}
}

func assertV2026RegistryOwnerPolicy(t *testing.T, harness *authorityIntegrationHarness) {
	t.Helper()
	ctx := context.Background()
	application, err := sql.Open("pgx", harness.applicationURL())
	if err != nil {
		t.Fatal(err)
	}
	defer application.Close()
	var unrelatedKey string
	if err := application.QueryRowContext(ctx, `
		SELECT action_key
		FROM public.auth_step_up_action
		WHERE action_key <> ALL($1::text[])
		ORDER BY action_key
		LIMIT 1
	`, pqTextArray(v2026RegistryActionKeys)).Scan(&unrelatedKey); err != nil {
		t.Fatalf("select application-owner unrelated V2-026 registry row: %v", err)
	}

	owner, err := sql.Open("pgx", harness.migratorURL())
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	owner.SetMaxOpenConns(1)
	owner.SetMaxIdleConns(1)
	for _, statement := range []string{
		"SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL READ COMMITTED",
		"SET search_path TO pg_catalog, public, pg_temp",
		"SET row_security = on",
		"SET ROLE " + ownerRole,
	} {
		if _, err := owner.ExecContext(ctx, statement); err != nil {
			t.Fatalf("prepare V2-026 owner-policy session: %v", err)
		}
	}
	upsert := `
		INSERT INTO public.auth_step_up_action (
			action_key, owner_spec_id, capability, allowed_actor_types, proof_policy,
			ttl_seconds, target_binding, two_person_policy, route_patterns, audit_event,
			enabled, enforcement_mode, registry_version
		) VALUES (
			$1, 'V2-999', 'registry.policy.probe', ARRAY['tenant_member']::text[],
			'staff_totp_or_webauthn', 120, 'resource', 'not_required',
			ARRAY['POST /registry-policy-probe']::text[], 'auth.step_up.denied',
			false, 'shadow', 1
		)
		ON CONFLICT (action_key) DO UPDATE
		SET owner_spec_id = EXCLUDED.owner_spec_id,
			capability = EXCLUDED.capability,
			allowed_actor_types = EXCLUDED.allowed_actor_types,
			proof_policy = EXCLUDED.proof_policy,
			ttl_seconds = EXCLUDED.ttl_seconds,
			target_binding = EXCLUDED.target_binding,
			two_person_policy = EXCLUDED.two_person_policy,
			route_patterns = EXCLUDED.route_patterns,
			audit_event = EXCLUDED.audit_event,
			enabled = EXCLUDED.enabled,
			enforcement_mode = EXCLUDED.enforcement_mode,
			registry_version = EXCLUDED.registry_version,
			disabled_at = NULL,
			disabled_reason = NULL,
			disabled_by_actor_id = NULL
	`
	transaction, err := owner.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		t.Fatal(err)
	}
	for _, actionKey := range v2026RegistryActionKeys {
		if _, err := transaction.ExecContext(ctx, upsert, actionKey); err != nil {
			_ = transaction.Rollback()
			t.Fatalf("insert allowed V2-026 registry key %s: %v", actionKey, err)
		}
		if _, err := transaction.ExecContext(ctx, upsert, actionKey); err != nil {
			_ = transaction.Rollback()
			t.Fatalf("conflict-update allowed V2-026 registry key %s: %v", actionKey, err)
		}
	}
	var visible int
	if err := transaction.QueryRowContext(ctx, `
		SELECT pg_catalog.count(*) FROM public.auth_step_up_action
	`).Scan(&visible); err != nil {
		_ = transaction.Rollback()
		t.Fatal(err)
	}
	if visible != len(v2026RegistryActionKeys) {
		_ = transaction.Rollback()
		t.Fatalf("V2-026 owner visible rows=%d, want %d", visible, len(v2026RegistryActionKeys))
	}
	if _, err := transaction.ExecContext(ctx, `
		UPDATE public.auth_step_up_action
		SET capability = capability
		WHERE action_key = ANY($1::text[])
	`, pqTextArray(v2026RegistryActionKeys)); err != nil {
		_ = transaction.Rollback()
		t.Fatalf("update allowed V2-026 registry keys: %v", err)
	}
	if err := transaction.Rollback(); err != nil {
		t.Fatal(err)
	}

	var unrelatedVisible int
	if err := owner.QueryRowContext(ctx, `
		SELECT pg_catalog.count(*) FROM public.auth_step_up_action WHERE action_key = $1
	`, unrelatedKey).Scan(&unrelatedVisible); err != nil || unrelatedVisible != 0 {
		t.Fatalf("owner unrelated visibility=%d err=%v, want zero", unrelatedVisible, err)
	}
	result, err := owner.ExecContext(ctx, `
		UPDATE public.auth_step_up_action SET capability = 'hostile.update' WHERE action_key = $1
	`, unrelatedKey)
	if err != nil {
		t.Fatalf("RLS-hidden unrelated update returned unexpected error: %v", err)
	}
	if affected, err := result.RowsAffected(); err != nil || affected != 0 {
		t.Fatalf("unrelated update rows=%d err=%v, want zero", affected, err)
	}
	err = func() error {
		_, err := owner.ExecContext(ctx, upsert, "v2026_unrelated_new")
		return err
	}()
	assertIntegrationSQLState(t, err, "42501", "unrelated V2-026 registry insert")
	err = func() error {
		_, err := owner.ExecContext(ctx, upsert, unrelatedKey)
		return err
	}()
	assertIntegrationSQLState(t, err, "42501", "unrelated V2-026 registry conflict update")

	var applicationVisible int
	if err := application.QueryRowContext(ctx, `
		SELECT pg_catalog.count(*) FROM public.auth_step_up_action WHERE action_key = $1
	`, unrelatedKey).Scan(&applicationVisible); err != nil || applicationVisible != 1 {
		t.Fatalf("application-owner unrelated visibility=%d err=%v, want one", applicationVisible, err)
	}
	applicationTransaction, err := application.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := applicationTransaction.ExecContext(ctx, upsert, "v2026_application_owner_probe"); err != nil {
		_ = applicationTransaction.Rollback()
		t.Fatalf("application-owner insert behavior changed: %v", err)
	}
	if err := applicationTransaction.Rollback(); err != nil {
		t.Fatal(err)
	}
}

func assertAuthorityCatalogContract(t *testing.T, harness *authorityIntegrationHarness) {
	t.Helper()
	database, err := sql.Open("pgx", harness.migratorURL())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	ctx := context.Background()
	for _, statement := range []string{
		"SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL READ COMMITTED",
		"SET search_path TO pg_catalog, public, pg_temp",
		"SET row_security = on",
	} {
		if _, err := database.ExecContext(ctx, statement); err != nil {
			t.Fatalf("establish catalog assertion session: %v", err)
		}
	}
	snapshot, err := loadMigrationSnapshot(ctx, database)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateMigrationSnapshot(snapshot, migrationPhaseAuthenticated); err != nil {
		t.Fatalf("catalog contract: %v", err)
	}
	if err := validateManagedUploadAuthority(ctx, database); err != nil {
		t.Fatalf("managed upload authority contract: %v", err)
	}
	if err := validateCatalogMigrationAuthority(ctx, database, ownerRole); err != nil {
		t.Fatalf("managed catalog migration authority contract: %v", err)
	}
	if err := validateV2033ImportParserAuthority(ctx, database, ownerRole); err != nil {
		t.Fatalf("managed V2-033 authority contract: %v", err)
	}
	if _, err := database.ExecContext(ctx, "SET ROLE "+ownerRole); err != nil {
		t.Fatalf("assume owner for Goose version assertion: %v", err)
	}
	var version int64
	if err := database.QueryRowContext(ctx, `SELECT pg_catalog.max(version_id) FILTER (WHERE is_applied) FROM public.goose_db_version`).Scan(&version); err != nil || version != cutoverVersion {
		t.Fatalf("goose version = %d, err=%v", version, err)
	}
	if _, err := database.ExecContext(ctx, "RESET ROLE"); err != nil {
		t.Fatalf("reset owner after Goose version assertion: %v", err)
	}
	var bypassOwnedSecurityDefiners int
	if err := database.QueryRowContext(ctx, `
		SELECT pg_catalog.count(*)
		FROM pg_catalog.pg_proc AS procedure
		JOIN pg_catalog.pg_roles AS owner ON owner.oid = procedure.proowner
		WHERE procedure.prosecdef AND owner.rolbypassrls
	`).Scan(&bypassOwnedSecurityDefiners); err != nil || bypassOwnedSecurityDefiners != 0 {
		t.Fatalf("bypass-owned security definers = %d, err=%v", bypassOwnedSecurityDefiners, err)
	}
}

func authorityStateFingerprint(t *testing.T, harness *authorityIntegrationHarness) string {
	t.Helper()
	ctx := context.Background()
	config, err := pgx.ParseConfig(harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	database, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close(ctx) //nolint:errcheck -- fingerprint error is authoritative
	var fingerprint string
	err = database.QueryRow(ctx, `
		SELECT pg_catalog.jsonb_build_object(
			'database', (
				SELECT pg_catalog.jsonb_build_array(pg_catalog.pg_get_userbyid(datdba), COALESCE(datacl::text, ''))
				FROM pg_catalog.pg_database WHERE datname = pg_catalog.current_database()
			),
			'schema', (
				SELECT COALESCE(pg_catalog.jsonb_agg(pg_catalog.jsonb_build_array(
					namespace.nspname, pg_catalog.pg_get_userbyid(namespace.nspowner), COALESCE(namespace.nspacl::text, '')
				) ORDER BY namespace.nspname), '[]'::jsonb)
				FROM pg_catalog.pg_namespace AS namespace
				WHERE namespace.nspname <> 'pg_catalog'
					AND namespace.nspname <> 'information_schema'
					AND namespace.nspname !~ '^pg_toast'
					AND namespace.nspname !~ '^pg_temp_'
			),
			'roles', (
				SELECT COALESCE(pg_catalog.jsonb_agg(pg_catalog.jsonb_build_array(
					rolname, rolcanlogin, rolsuper, rolbypassrls, rolcreatedb, rolcreaterole, rolreplication, rolinherit
				) ORDER BY rolname), '[]'::jsonb)
				FROM pg_catalog.pg_roles
				WHERE rolname IN ('zapna_core_owner', 'zapna_core_migrator', 'zapna_core_runtime',
					'zapna_import_parser_raw_executor', 'zapna_import_parser_maintenance', $1)
					OR rolname LIKE 'zapna_stale_%'
			),
			'memberships', (
				SELECT COALESCE(pg_catalog.jsonb_agg(pg_catalog.jsonb_build_array(
					role.rolname, member.rolname, membership.admin_option, membership.inherit_option, membership.set_option
				) ORDER BY role.rolname, member.rolname), '[]'::jsonb)
				FROM pg_catalog.pg_auth_members AS membership
				JOIN pg_catalog.pg_roles AS role ON role.oid = membership.roleid
				JOIN pg_catalog.pg_roles AS member ON member.oid = membership.member
				WHERE role.rolname IN ('zapna_core_owner', 'zapna_core_migrator', 'zapna_core_runtime',
					'zapna_import_parser_raw_executor', 'zapna_import_parser_maintenance', $1)
					OR member.rolname IN ('zapna_core_owner', 'zapna_core_migrator', 'zapna_core_runtime',
					'zapna_import_parser_raw_executor', 'zapna_import_parser_maintenance', $1)
				),
			'settings', (
				SELECT COALESCE(pg_catalog.jsonb_agg(pg_catalog.jsonb_build_array(
					COALESCE(role.rolname, ''), COALESCE(target.datname, ''), setting.setconfig::text
				) ORDER BY COALESCE(role.rolname, ''), COALESCE(target.datname, '')), '[]'::jsonb)
				FROM pg_catalog.pg_db_role_setting AS setting
				LEFT JOIN pg_catalog.pg_roles AS role ON role.oid = setting.setrole
				LEFT JOIN pg_catalog.pg_database AS target ON target.oid = setting.setdatabase
				WHERE role.rolname IN ('zapna_core_owner', 'zapna_core_migrator', 'zapna_core_runtime',
					'zapna_import_parser_raw_executor', 'zapna_import_parser_maintenance', $1)
					OR target.datname = pg_catalog.current_database()
			),
			'default_acl', (
				SELECT COALESCE(pg_catalog.jsonb_agg(pg_catalog.jsonb_build_array(
					owner.rolname, COALESCE(namespace.nspname, ''), defaults.defaclobjtype, defaults.defaclacl::text
				) ORDER BY owner.rolname, COALESCE(namespace.nspname, ''), defaults.defaclobjtype), '[]'::jsonb)
				FROM pg_catalog.pg_default_acl AS defaults
				JOIN pg_catalog.pg_roles AS owner ON owner.oid = defaults.defaclrole
				LEFT JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = defaults.defaclnamespace
			),
			'relations', (
				SELECT COALESCE(pg_catalog.jsonb_agg(pg_catalog.jsonb_build_array(
					namespace.nspname, class.relname, class.relkind, pg_catalog.pg_get_userbyid(class.relowner),
					class.relrowsecurity, class.relforcerowsecurity, COALESCE(class.relacl::text, '')
				) ORDER BY namespace.nspname, class.relname, class.relkind), '[]'::jsonb)
				FROM pg_catalog.pg_class AS class
				JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
				WHERE namespace.nspname <> 'pg_catalog'
					AND namespace.nspname <> 'information_schema'
					AND namespace.nspname !~ '^pg_toast'
					AND namespace.nspname !~ '^pg_temp_'
			),
			'columns', (
				SELECT COALESCE(pg_catalog.jsonb_agg(pg_catalog.jsonb_build_array(
					namespace.nspname, class.relname, attribute.attname, COALESCE(attribute.attacl::text, '')
				) ORDER BY namespace.nspname, class.relname, attribute.attnum), '[]'::jsonb)
				FROM pg_catalog.pg_attribute AS attribute
				JOIN pg_catalog.pg_class AS class ON class.oid = attribute.attrelid
				JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
				WHERE namespace.nspname = 'public'
					AND attribute.attnum > 0
					AND NOT attribute.attisdropped
			),
			'policies', (
				SELECT COALESCE(pg_catalog.jsonb_agg(pg_catalog.jsonb_build_array(
					class.relname, policy.polname, policy.polcmd, policy.polpermissive,
					policy.polroles::text,
					COALESCE(pg_catalog.pg_get_expr(policy.polqual, policy.polrelid), ''),
					COALESCE(pg_catalog.pg_get_expr(policy.polwithcheck, policy.polrelid), '')
				) ORDER BY class.relname, policy.polname), '[]'::jsonb)
				FROM pg_catalog.pg_policy AS policy
				JOIN pg_catalog.pg_class AS class ON class.oid = policy.polrelid
				JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
				WHERE namespace.nspname = 'public'
			),
			'triggers', (
				SELECT COALESCE(pg_catalog.jsonb_agg(pg_catalog.jsonb_build_array(
					class.relname, trigger.tgname, trigger.tgenabled,
					pg_catalog.pg_get_triggerdef(trigger.oid, true),
					trigger.tgfoid::pg_catalog.regprocedure::text
				) ORDER BY class.relname, trigger.tgname), '[]'::jsonb)
				FROM pg_catalog.pg_trigger AS trigger
				JOIN pg_catalog.pg_class AS class ON class.oid = trigger.tgrelid
				JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
				WHERE namespace.nspname = 'public' AND NOT trigger.tgisinternal
			),
			'functions', (
				SELECT COALESCE(pg_catalog.jsonb_agg(pg_catalog.jsonb_build_array(
					pg_catalog.format('%I.%I(%s)', namespace.nspname, procedure.proname, pg_catalog.pg_get_function_identity_arguments(procedure.oid)),
					owner.rolname, procedure.prosecdef, procedure.prokind, pg_catalog.pg_get_functiondef(procedure.oid),
					COALESCE(procedure.proconfig::text, ''), COALESCE(procedure.proacl::text, '')
				) ORDER BY procedure.oid), '[]'::jsonb)
				FROM pg_catalog.pg_proc AS procedure
				JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = procedure.pronamespace
				JOIN pg_catalog.pg_roles AS owner ON owner.oid = procedure.proowner
				WHERE namespace.nspname = 'public'
			),
			'version', (SELECT pg_catalog.max(version_id) FILTER (WHERE is_applied) FROM public.goose_db_version)
		)::text
	`, harness.applicationRole).Scan(&fingerprint)
	if err != nil {
		t.Fatalf("capture authority state fingerprint: %v", err)
	}
	return fingerprint
}

func assertLoginPassword(t *testing.T, harness *authorityIntegrationHarness, password string, wantSuccess bool) {
	t.Helper()
	database, err := sql.Open("pgx", integrationConnectionString(harness.clusterConfig, harness.databaseName, migratorRole, password))
	if err != nil {
		t.Fatal(err)
	}
	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(0)
	err = database.PingContext(context.Background())
	_ = database.Close()
	if (err == nil) != wantSuccess {
		t.Fatalf("migrator credential success=%t, want %t", err == nil, wantSuccess)
	}
}

func execAuthorityAdmin(t *testing.T, harness *authorityIntegrationHarness, statement string) {
	t.Helper()
	config, err := pgx.ParseConfig(harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	database, err := pgx.ConnectConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close(context.Background()) //nolint:errcheck -- statement error is authoritative
	if _, err := database.Exec(context.Background(), statement); err != nil {
		t.Fatalf("mutate authority preflight fixture: %v", err)
	}
}

func assertCutoverPreflightRejectsWithoutMutation(t *testing.T, harness *authorityIntegrationHarness) {
	t.Helper()
	before := authorityStateFingerprint(t, harness)
	if err := Cutover(context.Background(), harness.authorityConfig()); err == nil {
		t.Fatal("hostile cutover preflight state was accepted")
	}
	if after := authorityStateFingerprint(t, harness); after != before {
		t.Fatal("cutover preflight rejection mutated catalog state")
	}
}

func assertMigrationPreflightRejectsWithoutMutation(t *testing.T, harness *authorityIntegrationHarness) {
	t.Helper()
	before := authorityStateFingerprint(t, harness)
	if err := UpToForFixture(context.Background(), harness.migratorURL(), harness.migrationDirectory, cutoverVersion); err == nil {
		t.Fatal("hostile migration preflight state was accepted")
	}
	if after := authorityStateFingerprint(t, harness); after != before {
		t.Fatal("migration preflight rejection mutated catalog state")
	}
}

func ownerDefaultACLCount(t *testing.T, harness *authorityIntegrationHarness) int {
	t.Helper()
	database, err := sql.Open("pgx", harness.adminTargetURL())
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	var count int
	if err := database.QueryRowContext(context.Background(), `
		SELECT pg_catalog.count(*)
		FROM pg_catalog.pg_default_acl AS defaults
		JOIN pg_catalog.pg_roles AS owner ON owner.oid = defaults.defaclrole
		WHERE owner.rolname = 'zapna_core_owner'
	`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func assertRuntimeStockContinuityAndAuthorityIsolation(t *testing.T, harness *authorityIntegrationHarness) {
	t.Helper()
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, harness.applicationURL())
	if err != nil {
		t.Fatalf("open runtime pool: %v", err)
	}
	t.Cleanup(pool.Close)
	tenantA := authorityStockFixture{
		tenantID: "10000000-0000-4000-8000-000000000001", storeID: "20000000-0000-4000-8000-000000000001",
		outletID: "30000000-0000-4000-8000-000000000001", categoryID: "40000000-0000-4000-8000-000000000001",
		productID: "50000000-0000-4000-8000-000000000001", listingID: "60000000-0000-4000-8000-000000000001",
		stockID: "70000000-0000-4000-8000-000000000001", importID: "80000000-0000-4000-8000-000000000001",
	}
	tenantB := authorityStockFixture{
		tenantID: "10000000-0000-4000-8000-000000000002", storeID: "20000000-0000-4000-8000-000000000002",
		outletID: "30000000-0000-4000-8000-000000000002", categoryID: "40000000-0000-4000-8000-000000000002",
		productID: "50000000-0000-4000-8000-000000000002", listingID: "60000000-0000-4000-8000-000000000002",
		stockID: "70000000-0000-4000-8000-000000000002", importID: "80000000-0000-4000-8000-000000000002",
	}
	seedAuthorityStockFixture(t, ctx, pool, tenantA)
	seedAuthorityStockFixture(t, ctx, pool, tenantB)
	for _, fixture := range []authorityStockFixture{tenantA, tenantB} {
		err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
			TenantID: fixture.tenantID, RequestID: "90000000-0000-4000-8000-000000000001", ActorID: "integration:v2-004",
		}, func(ctx context.Context, tx coredb.Tx) error {
			var visible int
			if err := tx.QueryRow(ctx, `SELECT pg_catalog.count(*) FROM public.stock_snapshot`).Scan(&visible); err != nil {
				return err
			}
			if visible != 1 {
				return errors.New("tenant runtime visibility drifted")
			}
			return nil
		})
		if err != nil {
			t.Fatalf("tenant runtime continuity: %v", err)
		}
	}
	var withoutContext int
	if err := pool.QueryRow(ctx, `SELECT pg_catalog.count(*) FROM public.stock_snapshot`).Scan(&withoutContext); err != nil || withoutContext != 0 {
		t.Fatalf("stock rows without tenant context = %d, err=%v", withoutContext, err)
	}
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: tenantA.tenantID, RequestID: "90000000-0000-4000-8000-000000000002", ActorID: "integration:v2-004",
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO public.stock_snapshot (
				tenant_id, store_id, outlet_id, stock_snapshot_id, listing_id,
				quantity_available, stock_state, source_import_run_id, freshness_at
			) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, '1.000', 'in_stock', $6::uuid, now())
		`, tenantB.tenantID, tenantB.storeID, tenantB.outletID, "70000000-0000-4000-8000-000000000003", tenantB.listingID, tenantB.importID)
		return err
	})
	if err == nil {
		t.Fatal("cross-tenant runtime stock insert succeeded")
	}
	for _, statement := range []string{
		`CREATE TABLE public.runtime_must_not_create (id integer)`,
		`ALTER TABLE public.stock_snapshot ADD COLUMN runtime_must_not_alter integer`,
		`SET ROLE zapna_core_runtime`,
		`SET ROLE zapna_core_owner`,
		`SET ROLE zapna_core_migrator`,
	} {
		if _, err := pool.Exec(ctx, statement); err == nil {
			t.Fatalf("runtime authority escape succeeded")
		}
	}
	migrator, err := sql.Open("pgx", harness.migratorURL())
	if err != nil {
		t.Fatal(err)
	}
	defer migrator.Close()
	if _, err := migrator.ExecContext(ctx, "SET ROLE "+ownerRole); err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.ExecContext(ctx, `CREATE TABLE public.authority_owned_probe (id integer)`); err != nil {
		t.Fatalf("create owner probe: %v", err)
	}
	if _, err := migrator.ExecContext(ctx, "RESET ROLE"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `ALTER TABLE public.authority_owned_probe ADD COLUMN forbidden integer`); err == nil {
		t.Fatal("runtime altered owner-created object")
	}
}

type authorityStockFixture struct {
	tenantID, storeID, outletID, categoryID, productID, listingID, stockID, importID string
}

func seedAuthorityStockFixture(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture authorityStockFixture) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.tenantID, RequestID: "90000000-0000-4000-8000-000000000003", ActorID: "integration:v2-004",
	}, func(ctx context.Context, tx coredb.Tx) error {
		for _, statement := range []struct {
			query string
			args  []any
		}{
			{`INSERT INTO public.store (tenant_id, store_id, name, status) VALUES ($1::uuid, $2::uuid, 'Authority store', 'active')`, []any{fixture.tenantID, fixture.storeID}},
			{`INSERT INTO public.outlet (tenant_id, store_id, outlet_id, name, status) VALUES ($1::uuid, $2::uuid, $3::uuid, 'Authority outlet', 'active')`, []any{fixture.tenantID, fixture.storeID, fixture.outletID}},
			{`INSERT INTO public.category (tenant_id, store_id, outlet_id, category_id, display_name, status) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, 'Authority category', 'active')`, []any{fixture.tenantID, fixture.storeID, fixture.outletID, fixture.categoryID}},
			{`INSERT INTO public.product (tenant_id, store_id, outlet_id, product_id, display_name, pack_size, unit_of_measure, status) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, 'Authority product', '1', 'each', 'published')`, []any{fixture.tenantID, fixture.storeID, fixture.outletID, fixture.productID}},
			{`INSERT INTO public.listing (tenant_id, store_id, outlet_id, listing_id, product_id, category_id, mrp_paise, selling_price_paise, is_orderable, status, source_import_run_id) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, $6::uuid, 1000, 900, true, 'published', $7::uuid)`, []any{fixture.tenantID, fixture.storeID, fixture.outletID, fixture.listingID, fixture.productID, fixture.categoryID, fixture.importID}},
			{`INSERT INTO public.stock_snapshot (tenant_id, store_id, outlet_id, stock_snapshot_id, listing_id, quantity_available, stock_state, source_import_run_id, freshness_at) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, '5.000', 'in_stock', $6::uuid, now())`, []any{fixture.tenantID, fixture.storeID, fixture.outletID, fixture.stockID, fixture.listingID, fixture.importID}},
		} {
			if _, err := tx.Exec(ctx, statement.query, statement.args...); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seed runtime stock fixture: %v", err)
	}
}

func integrationConnectionString(base *pgx.ConnConfig, database, user, password string) string {
	parsed, err := url.Parse(base.ConnString())
	if err != nil {
		panic(err)
	}
	parsed.User = url.UserPassword(user, password)
	parsed.Path = "/" + url.PathEscape(database)
	parsed.RawPath = ""
	return parsed.String()
}

func randomIntegrationHex(t *testing.T, size int) string {
	t.Helper()
	value := make([]byte, size)
	if _, err := rand.Read(value); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(value)
}

var errInjectedAuthorityMutation = errors.New("injected authority mutation failure")
