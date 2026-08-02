package db

import (
	"os"
	"strings"
	"testing"
)

func TestV2025ApplyOutcomeReadQueryShape(t *testing.T) {
	source, err := os.ReadFile("queries/v2_025_catalog_import.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := string(source)
	start := strings.Index(sql, "-- name: ReadCatalogImportApplyOutcome :one")
	if start < 0 {
		t.Fatal("apply-outcome read query boundary missing")
	}
	end := strings.Index(sql[start:], "-- name: ReadCatalogImportActionCoordinates :one")
	if end < 0 {
		t.Fatal("apply-outcome read query end missing")
	}
	query := sql[start : start+end]
	for _, required := range []string{
		"run.tenant_id=sqlc.arg(tenant_id)::uuid",
		"run.store_id=sqlc.arg(store_id)::uuid",
		"run.outlet_id=sqlc.arg(outlet_id)::uuid",
		"run.import_run_id=sqlc.arg(import_run_id)::uuid",
		"evidence.v2_025_apply_ledger_id",
		"evidence.v2_025_apply_ledger_id IS NOT NULL",
		"evidence.state='approved'",
		"evidence.state='revoked'",
		"ORDER BY evidence.created_at DESC, evidence.approved_evidence_ref DESC",
		"selected_evidence_count",
		"selected_apply_ledger_count",
		"linked_receipt_count",
		"catalog_publish_input_hash",
		"receipt_listing_fanout_updated_count",
	} {
		if !strings.Contains(query, required) {
			t.Errorf("query missing %q", required)
		}
	}
	for _, forbidden := range []string{
		"FOR UPDATE", "INSERT INTO", "UPDATE catalog_", "DELETE FROM",
		"actor_id", "idempotency", "response_body", "recovery_evidence",
		"SELECT apply.*", "SELECT evidence.*", "SELECT receipt.*",
	} {
		if strings.Contains(strings.ToUpper(query), strings.ToUpper(forbidden)) {
			t.Errorf("query contains forbidden fragment %q", forbidden)
		}
	}

	generated, err := os.ReadFile("queries_v2_025.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), "func (q *Queries) ReadCatalogImportApplyOutcome") {
		t.Fatal("generated apply-outcome method missing")
	}
}
