package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV2035MappingMigrationContract(t *testing.T) {
	path := filepath.Join("..", "..", "migrations", "202607300035_v2_035_mapping_suggestions.sql")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sql := string(raw)
	for _, table := range []string{
		"mapping_run", "mapping_suggestion", "mapping_profile", "mapping_guard_policy",
	} {
		if !strings.Contains(sql, "CREATE TABLE public."+table) ||
			!strings.Contains(sql, "ALTER TABLE public."+table+" FORCE ROW LEVEL SECURITY") ||
			!strings.Contains(sql, "CREATE POLICY "+table+"_tenant_isolation ON public."+table) {
			t.Errorf("%s is missing create/forced-RLS/tenant-policy contract", table)
		}
	}
	for _, composite := range []string{
		"FOREIGN KEY (tenant_id, store_id, outlet_id, parse_run_id)",
		"FOREIGN KEY (tenant_id, store_id, outlet_id, mapping_run_id)",
		"tenant_id, store_id, outlet_id, parse_run_id, staged_row_id",
	} {
		if !strings.Contains(sql, composite) {
			t.Errorf("migration missing scoped reference %q", composite)
		}
	}
	for _, forbidden := range []string{
		"REFERENCES public.product",
		"REFERENCES public.listing",
		"REFERENCES public.stock_snapshot",
		"INSERT INTO public.product",
		"UPDATE public.stock_snapshot",
	} {
		if strings.Contains(sql, forbidden) {
			t.Errorf("migration crossed catalog/stock authority with %q", forbidden)
		}
	}
	if !strings.Contains(sql, "v2_035_mapping_suggestions_expand_only") ||
		strings.Contains(sql[strings.Index(sql, "-- +goose Down"):], "DROP TABLE") {
		t.Fatal("migration down path is not expand-only and fail-closed")
	}
}

func TestV2035MappingACLAndWorkerResolverContract(t *testing.T) {
	path := filepath.Join("..", "..", "migrations", "202607300035_v2_035_mapping_suggestions.sql")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sql := string(raw)
	for _, required := range []string{
		"REVOKE ALL ON public.mapping_run FROM PUBLIC, zapna_core_runtime",
		"REVOKE ALL ON public.mapping_suggestion FROM PUBLIC, zapna_core_runtime",
		"REVOKE ALL ON public.mapping_profile FROM PUBLIC, zapna_core_runtime",
		"REVOKE ALL ON public.mapping_guard_policy FROM PUBLIC, zapna_core_runtime",
		"service:v2-035-mapping-worker",
		"v2_035_mapping_run_resolve",
		"current_setting('app.mapping_run_id', true) = mapping_run_id::text",
		"REVOKE ALL ON FUNCTION public.resolve_mapping_run_worker_scope_v1(uuid)",
		"GRANT EXECUTE ON FUNCTION public.resolve_mapping_run_worker_scope_v1(uuid)",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("migration missing ACL/resolver contract %q", required)
		}
	}
}

