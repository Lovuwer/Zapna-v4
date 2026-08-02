package db

import (
	"os"
	"strings"
	"testing"
)

func TestV2025ActionCoordinateQueryShape(t *testing.T) {
	source, err := os.ReadFile("queries/v2_025_catalog_import.sql")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	start := strings.Index(text, "-- name: ReadCatalogImportActionCoordinates :one")
	if start < 0 {
		t.Fatal("action-coordinate query marker missing")
	}
	query := text[start:]
	if end := strings.Index(query[len("-- name: ReadCatalogImportActionCoordinates :one"):], "\n-- name:"); end >= 0 {
		query = query[:len("-- name: ReadCatalogImportActionCoordinates :one")+end]
	}
	for _, required := range []string{
		"run.tenant_id=sqlc.arg(tenant_id)::uuid",
		"run.store_id=sqlc.arg(store_id)::uuid",
		"run.outlet_id=sqlc.arg(outlet_id)::uuid",
		"run.import_run_id=sqlc.arg(import_run_id)::uuid",
		"evidence.v2_025_apply_ledger_id",
		"evidence_approved_by_actor_id",
		"evidence_identity_contract_version",
		"apply_identity_contract_version",
		"run_preview_hash",
		"run_approved_by_actor_id",
		"run_approved_at",
		"response_run_version",
		"response_apply_version",
		"response_applied_at",
		"jsonb_object_keys(material.response_body)",
		"?& ARRAY[",
		"receipt_listing_updated",
		"selected_evidence_count",
		"selected_apply_ledger_count",
		"linked_receipt_count",
		"stored_record_count",
		"stored_response_body",
		"stored_projection_body",
		"audit_count",
		"receipt_agreement_valid",
	} {
		if !strings.Contains(query, required) {
			t.Errorf("query missing %q", required)
		}
	}
	for _, forbidden := range []string{"FOR UPDATE", "INSERT INTO", "UPDATE CATALOG_", "DELETE FROM", "SELECT *", "JSONB_OBJECT_LENGTH"} {
		if strings.Contains(strings.ToUpper(query), forbidden) {
			t.Errorf("query contains forbidden %q", forbidden)
		}
	}
	if !strings.Contains(string(mustReadGeneratedActionQuery(t)), "ReadCatalogImportActionCoordinates") {
		t.Fatal("generated action-coordinate method missing")
	}
}

func mustReadGeneratedActionQuery(t *testing.T) []byte {
	t.Helper()
	generated, err := os.ReadFile("queries_v2_025.go")
	if err != nil {
		t.Fatal(err)
	}
	return generated
}
