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
		"RevokeCatalogApplyLedgerForApproval", "ReopenRevokedCatalogIdentityBindingsForReview",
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

func TestV2025CatalogIdentityBindingMigrationContract(t *testing.T) {
	source, err := os.ReadFile("../../migrations/202608010025_v2_025_catalog_identity_binding.sql")
	if err != nil {
		t.Fatalf("read V2-025 identity-binding migration: %v", err)
	}
	sql := string(source)
	for _, required := range []string{
		"CREATE TABLE public.catalog_import_identity_binding",
		"CREATE TABLE public.catalog_identity_allocation_registry",
		"catalog_import_run_identity_binding_set_hash_state_check",
		"catalog_publish_approval_v2_025_identity_tuple_check",
		"catalog_apply_ledger_identity_tuple_check",
		"catalog_apply_ledger_one_pending_run_uidx",
		"catalog_import_identity_binding_tenant_isolation",
		"catalog_identity_allocation_registry_tenant_isolation",
		"GRANT SELECT, INSERT, UPDATE ON public.catalog_import_identity_binding, public.catalog_identity_allocation_registry",
		"catalog_import_run_identity_binding_state_guard",
		"catalog_import_run_identity_binding_state_guard_trigger",
		"catalog import identity approval tuple mismatch",
		"v2_025_identity_contract_version",
		"v2_025_identity_binding_set_hash",
		"approved_identity_binding_set_hash",
		"catalog_identity_rebind_marker_v1",
		"reopen_revoked_catalog_identity_bindings_for_review_v1",
		"lifecycle='reserved'",
		"catalog identity binding frozen",
		"app.v2_025_rebind_context",
		"current_user IS DISTINCT FROM 'zapna_core_owner'",
		"SECURITY DEFINER",
		"SET row_security = on",
		"v2_025_catalog_identity_binding_expand_only",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("identity-binding migration missing invariant %q", required)
		}
	}
	for _, forbidden := range []string{
		"CREATE ROLE", "ALTER ROLE", "DROP TABLE", "TRUNCATE",
		"catalog_publish_ledger.identity_binding_set_hash",
		"v2_033", "v2_068",
		"insert_catalog_identity_binding_v1",
		"reserve_catalog_identity_allocation_v1",
		"listing_rename_intent",
		"stock_rename_intent",
	} {
		if strings.Contains(strings.ToLower(sql), strings.ToLower(forbidden)) {
			t.Errorf("identity-binding migration contains forbidden dependency %q", forbidden)
		}
	}
}

func TestV2025CatalogIdentityBindingStagedRowForeignKeyUsesParseRun(t *testing.T) {
	source, err := os.ReadFile("../../migrations/202608010025_v2_025_catalog_identity_binding.sql")
	if err != nil {
		t.Fatalf("read V2-025 identity-binding migration: %v", err)
	}
	sql := string(source)
	want := "REFERENCES public.stock_import_staged_row\n      (tenant_id, store_id, outlet_id, parse_run_id, staged_row_id)"
	if !strings.Contains(sql, want) {
		t.Fatalf("identity binding staged-row FK must reference the parse-run key")
	}
	wrong := "REFERENCES public.stock_import_staged_row\n      (tenant_id, store_id, outlet_id, import_run_id, staged_row_id)"
	if strings.Contains(sql, wrong) {
		t.Fatalf("identity binding staged-row FK must not reference import_run_id")
	}
}

func TestV2025CatalogIdentityBindingQueries(t *testing.T) {
	source, err := os.ReadFile("queries/v2_025_catalog_import.sql")
	if err != nil {
		t.Fatalf("read V2-025 identity-binding queries: %v", err)
	}
	sql := string(source)
	for _, name := range []string{
		"LockCatalogIdentityBindingContext", "InsertCatalogIdentityBinding",
		"InsertCatalogIdentityAllocation", "ListCatalogIdentityBindingsForRun",
		"UpdateCatalogImportIdentityBindingSetHash", "LockCatalogIdentityBindingSetForApproval",
		"LockCatalogImportDecisionByStagedRow", "LockCatalogIdentityBindingForDecision",
		"LockCatalogIdentityAllocationsForBinding", "LockCatalogIdentityBindingSetForRun",
	} {
		if !strings.Contains(sql, "-- name: "+name+" ") {
			t.Errorf("missing identity-binding SQLC operation %s", name)
		}
	}
	for _, required := range []string{
		"identity_contract_version", "approved_identity_binding_set_hash",
		"v2_025_identity_contract_version", "v2_025_identity_binding_set_hash",
		"run.identity_binding_set_hash", "ON CONFLICT (tenant_id, store_id, outlet_id, import_run_id, staged_row_id)\nDO UPDATE SET",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("identity-binding query missing tuple field %q", required)
		}
	}
}
