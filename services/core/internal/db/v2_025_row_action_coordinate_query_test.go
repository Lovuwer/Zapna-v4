package db

import (
	"context"
	"os"
	"strings"
	"testing"
)

type rowActionCoordinateQueryAPI interface {
	ListCatalogImportRowActionCoordinates(
		context.Context,
		DBTX,
		ListCatalogImportRowActionCoordinatesParams,
	) ([]ListCatalogImportRowActionCoordinatesRow, error)
}

var _ rowActionCoordinateQueryAPI = (*Queries)(nil)

func TestV2025RowActionCoordinateQueryShape(t *testing.T) {
	source, err := os.ReadFile("queries/v2_025_catalog_import.sql")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	const marker = "-- name: ListCatalogImportRowActionCoordinates :many"
	start := strings.Index(text, marker)
	if start < 0 {
		t.Fatalf("query marker %q not found", marker)
	}
	query := text[start:]
	if next := strings.Index(query[len(marker):], "\n-- name:"); next >= 0 {
		query = query[:len(marker)+next]
	}
	for _, want := range []string{
		"SELECT decision.decision_id",
		"decision.import_run_id",
		"decision.staged_row_id",
		"decision.parse_run_id",
		"run.parse_run_id AS run_parse_run_id",
		"staged.parse_run_id AS staged_parse_run_id",
		"FROM public.catalog_import_row_decision AS decision",
		"LEFT JOIN public.catalog_import_run AS run",
		"LEFT JOIN public.stock_import_staged_row AS staged",
		"WHERE decision.tenant_id = @tenant_id::uuid",
		"AND decision.store_id = @store_id::uuid",
		"AND decision.outlet_id = @outlet_id::uuid",
		"AND decision.import_run_id = @import_run_id::uuid",
		"AND decision.staged_row_id = @staged_row_id::uuid",
		"ORDER BY decision.decision_id",
	} {
		if !strings.Contains(query, want) {
			t.Fatalf("query missing %q:\n%s", want, query)
		}
	}
	for _, forbidden := range []string{
		"LIMIT", "FOR UPDATE", "SELECT *", "INSERT", "UPDATE", "DELETE",
		"normalized_approved_json", "normalized_values_json", "actor_id", "idempotency",
	} {
		if strings.Contains(strings.ToUpper(query), strings.ToUpper(forbidden)) {
			t.Fatalf("query contains forbidden %q:\n%s", forbidden, query)
		}
	}
}
