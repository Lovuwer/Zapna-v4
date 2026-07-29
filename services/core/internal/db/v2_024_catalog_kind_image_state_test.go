package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const v2024CatalogCompatibilityMigration = "202607290024_v2_024_catalog_kind_primary_image_state.sql"

func TestV2024CatalogKindPrimaryImageMigrationContract(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("../../migrations", v2024CatalogCompatibilityMigration))
	if err != nil {
		t.Fatalf("read V2-024 catalog compatibility migration: %v", err)
	}
	sql := string(source)
	for _, required := range []string{
		"ALTER TABLE product ADD COLUMN catalog_kind TEXT",
		"SET catalog_kind = 'packaged'",
		"product_catalog_kind_check",
		"catalog_kind IN ('packaged', 'fresh_produce')",
		"ALTER COLUMN catalog_kind SET NOT NULL",
		"ALTER COLUMN catalog_kind DROP DEFAULT",
		"ALTER TABLE listing ADD COLUMN primary_image_state TEXT",
		"SET primary_image_state = 'pending'",
		"is_orderable = false",
		"version = version + 1",
		"listing_primary_image_state_check",
		"primary_image_state IN ('pending', 'ready', 'blocked')",
		"listing_orderable_requires_ready_image_check",
		"NOT is_orderable OR primary_image_state = 'ready'",
		"ALTER COLUMN primary_image_state SET NOT NULL",
		"ALTER COLUMN primary_image_state DROP DEFAULT",
		"approved_row_count INTEGER",
		"listing_fanout_updated_count INTEGER",
		"catalog_publish_ledger_compatibility_counts_non_negative_check",
		"v2_024_catalog_compatibility_expand_only",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("compatibility migration missing %q", required)
		}
	}
	if strings.Count(sql, "-- +goose Up") != 1 || strings.Count(sql, "-- +goose Down") != 1 {
		t.Fatal("compatibility migration must have exactly one ordered Goose Up/Down boundary")
	}
	if strings.Contains(sql, "catalog_publish_ledger_repair_mutation_counts_match_check") {
		t.Fatal("compatibility migration must not retroactively constrain historical repair evidence")
	}
	down := sql[strings.Index(sql, "-- +goose Down"):]
	if strings.Contains(down, "DROP COLUMN") || strings.Contains(down, "DROP CONSTRAINT") {
		t.Fatal("expand-only Down must raise before any destructive mutation")
	}
}

func TestV2024CatalogCompatibilityQuerySourceContract(t *testing.T) {
	source, err := os.ReadFile("queries/v2_024_catalog.sql")
	if err != nil {
		t.Fatalf("read V2-024 query source: %v", err)
	}
	sql := string(source)
	for _, required := range []string{
		"p.catalog_kind",
		"l.primary_image_state",
		"l.primary_image_state = 'ready'",
		"p.image_upload_id IS NOT NULL",
		"-- name: LockCatalogPublishScope :one",
		"-- name: LockCatalogProducts :many",
		"ORDER BY product_id::text",
		"-- name: ListCatalogProductSiblingListingIDs :many",
		"ORDER BY product_id::text, listing_id::text",
		"-- name: LockCatalogListings :many",
		"ORDER BY listing_id::text",
		"FOR UPDATE",
		"image_upload_id,\n  catalog_kind",
		"@expected_version::bigint",
		"@force_visible_version_bump::boolean",
		"listing.primary_image_state IS DISTINCT FROM EXCLUDED.primary_image_state",
		"-- name: UpdateCatalogSiblingListingsForProductCompatibility :many",
		"listing_fanout_updated_count",
		"approved_row_count",
		"-- name: GetCatalogPublishLedgerForRecovery :one",
		"-- name: ListCatalogPublishLedgersForRecovery :many",
		"-- name: ReclassifyCatalogPublishLedgerRepairRequired :one",
		"classification = 'repair_required'",
		"classification = 'applied'",
		"-- name: RecoverCatalogPublishLedgerApplied :one",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("V2-024 query source missing %q", required)
		}
	}
	if strings.Contains(strings.ToUpper(sql), "SELECT *") {
		t.Fatal("V2-024 queries must keep explicit projections")
	}
}
