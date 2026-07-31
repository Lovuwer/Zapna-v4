package db

import (
	"os"
	"strings"
	"testing"
)

func TestV2025WorkflowFoundationRepairSourceContract(t *testing.T) {
	source, err := os.ReadFile("../../migrations/202607310025_v2_025_workflow_foundation_repair.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := string(source)
	for _, required := range []string{
		"catalog_import_run_v2_025_active_parse_generation_unique",
		"state NOT IN ('applied', 'cancelled', 'superseded')",
		"CREATE OR REPLACE FUNCTION public.enforce_catalog_import_row_decision_write_v1()",
		"TG_OP = 'DELETE'",
		"catalog_import_decision_approval_active",
		"BEFORE INSERT OR UPDATE OR DELETE",
		"GRANT DELETE ON public.catalog_import_row_decision TO zapna_core_runtime",
		"v2_025_workflow_foundation_repair_expand_only",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("repair migration missing invariant %q", required)
		}
	}
	for _, forbidden := range []string{"SECURITY DEFINER", "DROP TABLE", "TRUNCATE"} {
		if strings.Contains(strings.ToUpper(sql), strings.ToUpper(forbidden)) {
			t.Errorf("repair migration contains forbidden fragment %q", forbidden)
		}
	}
}

func TestV2025WorkflowFoundationRepairQueryContract(t *testing.T) {
	source, err := os.ReadFile("queries/v2_025_catalog_import.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := string(source)
	for _, operation := range []string{
		"LockActiveCatalogImportRunByParseGeneration",
		"DeleteUnapprovedCatalogImportDecisions",
	} {
		if !strings.Contains(sql, "-- name: "+operation+" ") {
			t.Errorf("missing repair SQLC operation %s", operation)
		}
	}
	if !strings.Contains(sql, "AND evidence.state='approved'") {
		t.Fatal("decision replacement must reject an active approval")
	}
	generated, err := os.ReadFile("queries_v2_025.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, operation := range []string{
		"func (q *Queries) LockActiveCatalogImportRunByParseGeneration",
		"func (q *Queries) DeleteUnapprovedCatalogImportDecisions",
	} {
		if !strings.Contains(string(generated), operation) {
			t.Errorf("generated V2-025 bindings missing %s", operation)
		}
	}
}
