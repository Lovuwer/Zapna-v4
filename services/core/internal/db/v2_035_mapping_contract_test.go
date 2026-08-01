package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const v2035MappingMigration = "202607310035_v2_035_mapping_suggestions.sql"
const v2035MappingProfilePredecessorMigration = "202608010035_v2_035_mapping_profile_predecessor.sql"

func TestV2035MappingMigrationContract(t *testing.T) {
	sql := readV2035MappingMigration(t)
	for _, table := range []string{
		"mapping_run", "mapping_suggestion", "mapping_profile", "mapping_guard_policy",
	} {
		for _, contract := range []string{
			"CREATE TABLE public." + table,
			"ALTER TABLE public." + table + " ENABLE ROW LEVEL SECURITY",
			"ALTER TABLE public." + table + " FORCE ROW LEVEL SECURITY",
			"CREATE POLICY " + table + "_tenant_isolation",
		} {
			if !strings.Contains(sql, contract) {
				t.Errorf("%s missing contract %q", table, contract)
			}
		}
	}
	for _, composite := range []string{
		"FOREIGN KEY (tenant_id, store_id, outlet_id)",
		"tenant_id, store_id, outlet_id, mapping_run_id, parse_run_id",
		"tenant_id, store_id, outlet_id, parse_run_id, staged_row_id",
		"tenant_id, store_id, outlet_id, created_from_run_id",
	} {
		if !strings.Contains(sql, composite) {
			t.Errorf("migration missing scoped reference %q", composite)
		}
	}
	for _, invariant := range []string{
		"mapping_profile_one_active_per_kind",
		"mapping_run_lifecycle_guard",
		"mapping_run_provider_recovery",
		"mapping_suggestion_confidence_check",
		"mapping_suggestion_typed_value_check",
		"mapping_run_provider_result_check",
	} {
		if !strings.Contains(sql, invariant) {
			t.Errorf("migration missing invariant %q", invariant)
		}
	}
	for _, forbidden := range []string{
		"REFERENCES public.product",
		"REFERENCES public.listing",
		"REFERENCES public.stock_snapshot",
		"INSERT INTO public.product",
		"UPDATE public.stock_snapshot",
		"CREATE EXTENSION",
		"BYPASSRLS",
	} {
		if strings.Contains(sql, forbidden) {
			t.Errorf("migration crossed forbidden authority with %q", forbidden)
		}
	}
	down := strings.Index(sql, "-- +goose Down")
	if down < 0 ||
		!strings.Contains(sql[down:], "v2_035_mapping_suggestions_expand_only") ||
		strings.Contains(sql[down:], "DROP ") {
		t.Fatal("migration down path is not expand-only and fail-closed")
	}
}

func TestV2035MappingActorReferencesUseValidatedTextConvention(t *testing.T) {
	sql := readV2035MappingMigration(t)
	for _, required := range []string{
		"created_by_actor_id text NOT NULL",
		"reviewed_by_actor_id text",
		"approved_by_actor_id text",
		"updated_by_actor_id text NOT NULL",
		"mapping_run_created_actor_check",
		"mapping_suggestion_reviewed_actor_check",
		"mapping_profile_approved_actor_check",
		"mapping_guard_policy_actor_check",
		"(service|worker|owner|manager|operator|tenant_member|platform_member|human)",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("migration missing actor-reference contract %q", required)
		}
	}
	for _, forbidden := range []string{
		"created_by_actor_id uuid",
		"reviewed_by_actor_id uuid",
		"approved_by_actor_id uuid",
	} {
		if strings.Contains(sql, forbidden) {
			t.Errorf("migration retains UUID-only actor column %q", forbidden)
		}
	}

	query := readV2035MappingQuery(t)
	if !strings.Contains(query, "@created_by_actor_id::text") {
		t.Error("V2-035 SQLC source does not bind created actor as text")
	}
	if strings.Contains(query, "@created_by_actor_id::uuid") {
		t.Error("V2-035 SQLC source retains UUID-only created actor cast")
	}

	generated := readV2035MappingGeneratedQuery(t)
	if !strings.Contains(generated, "'not_requested', 'created', 1, $13::text,") {
		t.Error("V2-035 generated SQLC output does not bind created actor as text")
	}
	if strings.Contains(generated, "'not_requested', 'created', 1, $13::uuid,") {
		t.Error("V2-035 generated SQLC output retains UUID-only created actor cast")
	}
}

func TestV2035MappingACLAndWorkerResolverContract(t *testing.T) {
	sql := readV2035MappingMigration(t)
	for _, required := range []string{
		"REVOKE ALL ON TABLE public.mapping_run FROM PUBLIC, zapna_core_runtime",
		"REVOKE ALL ON TABLE public.mapping_suggestion FROM PUBLIC, zapna_core_runtime",
		"REVOKE ALL ON TABLE public.mapping_profile FROM PUBLIC, zapna_core_runtime",
		"REVOKE ALL ON TABLE public.mapping_guard_policy FROM PUBLIC, zapna_core_runtime",
		"service:v2-035-mapping-worker",
		"v2_035_mapping_run_resolve",
		"current_setting('app.mapping_run_id', true)",
		"REVOKE ALL ON FUNCTION public.resolve_mapping_run_worker_scope_v1(uuid)",
		"GRANT EXECUTE ON FUNCTION public.resolve_mapping_run_worker_scope_v1(uuid)",
		"GRANT SELECT, INSERT ON TABLE public.mapping_run TO zapna_core_runtime",
		"GRANT SELECT, INSERT ON TABLE public.mapping_suggestion TO zapna_core_runtime",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("migration missing ACL/resolver contract %q", required)
		}
	}
	resolverStart := strings.Index(
		sql,
		"CREATE FUNCTION public.resolve_mapping_run_worker_scope_v1(",
	)
	if resolverStart < 0 {
		t.Fatal("migration omits mapping worker resolver body")
	}
	resolverEnd := strings.Index(sql[resolverStart:], "$function$;")
	if resolverEnd < 0 {
		t.Fatal("migration mapping worker resolver body is unterminated")
	}
	resolver := sql[resolverStart : resolverStart+resolverEnd]
	if !strings.Contains(resolver, "SET search_path = pg_catalog, pg_temp") {
		t.Error("mapping worker SECURITY DEFINER resolver does not pin a trusted search path")
	}
	if strings.Contains(resolver, "SET search_path = pg_catalog, public") {
		t.Error("mapping worker SECURITY DEFINER resolver trusts the mutable public schema")
	}
}

func TestV2035MappingMigrationIdentifierIsUnique(t *testing.T) {
	matches, err := filepath.Glob(filepath.Join("..", "..", "migrations", "202607310035_*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 || filepath.Base(matches[0]) != v2035MappingMigration {
		t.Fatalf("V2-035 migration identifier files = %v", matches)
	}
}

func TestV2035MappingProfilePredecessorMigrationAndQueryContract(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(
		"..", "..", "migrations", v2035MappingProfilePredecessorMigration,
	))
	if err != nil {
		t.Fatal(err)
	}
	migration := string(raw)
	for _, required := range []string{
		"activation_predecessor_profile_id uuid",
		"activation_predecessor_profile_version bigint",
		"mapping_profile_activation_predecessor_fkey",
		"protect_mapping_profile_activation_predecessor",
		"GRANT UPDATE (\n  activation_predecessor_profile_id, activation_predecessor_profile_version",
	} {
		if !strings.Contains(migration, required) {
			t.Errorf("profile-predecessor migration missing %q", required)
		}
	}
	query := readV2035MappingQuery(t)
	for _, required := range []string{
		"sqlc.narg(activation_predecessor_profile_id)::uuid",
		"sqlc.narg(activation_predecessor_profile_version)::bigint",
		"mapping_profile_id = @activation_predecessor_profile_id::uuid",
		"profile_version = @activation_predecessor_profile_version::bigint",
	} {
		if !strings.Contains(query, required) {
			t.Errorf("profile-predecessor query missing %q", required)
		}
	}
	if strings.Contains(query, "profile_version - 1") {
		t.Error("profile revoke still guesses predecessor using profile_version - 1")
	}
}

func readV2035MappingMigration(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "migrations", v2035MappingMigration))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func readV2035MappingQuery(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("queries", "v2_035_mapping.sql"))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func readV2035MappingGeneratedQuery(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("v2035sqlc", "v2_035_mapping.sql.go"))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
