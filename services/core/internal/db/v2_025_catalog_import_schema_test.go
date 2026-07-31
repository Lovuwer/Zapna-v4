package db

import (
	"os"
	"strings"
	"testing"
)

func TestV2025CatalogImportSchemaSourceContract(t *testing.T) {
	source, err := os.ReadFile("../../migrations/202607300025_v2_025_catalog_import_publish.sql")
	if err != nil {
		t.Fatalf("read V2-025 migration: %v", err)
	}
	sql := string(source)
	for _, required := range []string{
		"CREATE TABLE public.catalog_import_run",
		"CREATE TABLE public.catalog_import_row_decision",
		"CREATE TABLE public.catalog_apply_ledger",
		"CREATE TABLE public.catalog_apply_recovery_evidence",
		"ALTER TABLE public.catalog_publish_approval_evidence",
		"ADD COLUMN v2_025_import_run_version",
		"ADD COLUMN apply_ledger_id",
		"ENABLE ROW LEVEL SECURITY",
		"FORCE ROW LEVEL SECURITY",
		"current_setting('app.tenant_id', true)",
		"CREATE FUNCTION public.enforce_catalog_apply_ledger_transition_v1()",
		"REVOKE ALL ON FUNCTION public.enforce_catalog_apply_ledger_transition_v1() FROM PUBLIC, zapna_core_runtime",
		"SECURITY INVOKER",
		"v2_025_catalog_import_publish_expand_only",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("migration missing invariant %q", required)
		}
	}
	for _, forbidden := range []string{
		"SECURITY DEFINER",
		"CREATE ROLE",
		"ALTER ROLE",
		"GRANT zapna_core_runtime TO",
		"DROP TABLE",
		"TRUNCATE",
	} {
		if strings.Contains(strings.ToUpper(sql), strings.ToUpper(forbidden)) {
			t.Errorf("migration contains forbidden fragment %q", forbidden)
		}
	}
}

func TestV2025CatalogImportTransitionAndRecoveryContract(t *testing.T) {
	source, err := os.ReadFile("../../migrations/202607300025_v2_025_catalog_import_publish.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := string(source)
	for _, required := range []string{
		"OLD.apply_state = 'pending' AND NEW.apply_state IN ('applied', 'failed', 'repair_required')",
		"OLD.apply_state = 'failed' AND NEW.apply_state IN ('pending', 'repair_required')",
		"OLD.apply_state = 'repair_required' AND NEW.apply_state IN ('pending', 'rolled_forward')",
		"NEW.version <> OLD.version + 1",
		"confirmed_rollback",
		"ambiguous_or_mismatch",
		"confirmed_committed",
		"receipt_count <> 1",
		"CREATE TRIGGER catalog_apply_recovery_evidence_immutable",
		"CREATE CONSTRAINT TRIGGER catalog_publish_receipt_apply_state_guard",
		"DEFERRABLE INITIALLY DEFERRED",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("migration missing transition/recovery invariant %q", required)
		}
	}
}

func TestV2025CatalogImportQuerySourceContract(t *testing.T) {
	source, err := os.ReadFile("queries/v2_025_catalog_import.sql")
	if err != nil {
		t.Fatalf("read V2-025 query source: %v", err)
	}
	sql := string(source)
	for _, name := range []string{
		"CreateCatalogImportRun", "LockCatalogImportRun", "GetCatalogImportRun",
		"TransitionCatalogImportRun", "ListCatalogImportPreviewRows",
		"UpsertCatalogImportRowDecision", "LockCatalogImportApprovalAndPendingApply",
		"InsertCatalogImportApprovalEvidence", "RevokeCatalogImportApprovalEvidence",
		"SupersedeCatalogImportApprovalEvidence", "CreateCatalogApplyLedger",
		"ListCatalogImportApprovedRows", "InsertCatalogApplyPublishReceipt",
		"LinkCatalogApplyOutcome",
		"GetCatalogApplyOutcome", "InsertCatalogApplyRecoveryEvidence",
		"GetCatalogApplyRecoveryEvidence", "ClassifyCatalogApplyFailure",
		"RetryCatalogApply", "RollForwardCatalogApply",
	} {
		if !strings.Contains(sql, "-- name: "+name+" ") {
			t.Errorf("missing SQLC operation %s", name)
		}
	}
	if strings.Contains(strings.ToUpper(sql), "SELECT *") ||
		strings.Contains(strings.ToUpper(sql), "RETURNING *") {
		t.Fatal("V2-025 queries must use explicit projections")
	}
	if count := strings.Count(sql, `COLLATE "C"`); count != 2 {
		t.Fatalf("preview query has %d bytewise collation bindings, want 2", count)
	}
	if !strings.Contains(sql, "staged.row_state IN ('staged', 'parser_error')") {
		t.Fatal("preview query must filter ignored rows before applying the cursor limit")
	}
}

func TestV2025SQLCConfigIncludesQueries(t *testing.T) {
	source, err := os.ReadFile("../../sqlc.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), "internal/db/queries/v2_025_catalog_import.sql") {
		t.Fatal("services/core/sqlc.yaml must include the V2-025 query source")
	}
}
