package db

import (
	"os"
	"strings"
	"testing"
)

func TestPublishedConfirmationLineageQueryShape(t *testing.T) {
	query, err := os.ReadFile("queries/v2_024_catalog.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := string(query)
	start := strings.Index(sql, "-- name: CountPublishedSourceLineage :one")
	if start < 0 {
		t.Fatal("missing CountPublishedSourceLineage query")
	}
	markerEnd := start + len("-- name: CountPublishedSourceLineage :one")
	end := strings.Index(sql[markerEnd:], "-- name:")
	if end <= 0 {
		end = len(sql) - start
	} else {
		end += markerEnd - start
	}
	fragment := sql[start : start+end]
	for _, required := range []string{
		"FROM listing AS l", "FROM stock_snapshot AS s",
		"l.tenant_id = sqlc.arg(tenant_id)::uuid", "l.store_id = sqlc.arg(store_id)::uuid",
		"l.outlet_id = sqlc.arg(outlet_id)::uuid", "l.source_import_run_id = sqlc.arg(source_import_run_id)::uuid",
		"l.status = 'published'",
		"s.tenant_id = sqlc.arg(tenant_id)::uuid", "s.store_id = sqlc.arg(store_id)::uuid",
		"s.outlet_id = sqlc.arg(outlet_id)::uuid", "s.source_import_run_id = sqlc.arg(source_import_run_id)::uuid",
		"COUNT(*)::bigint",
	} {
		if !strings.Contains(fragment, required) {
			t.Fatalf("lineage query missing %q: %s", required, fragment)
		}
	}
	for _, forbidden := range []string{"FOR UPDATE", "INSERT ", "UPDATE ", "DELETE ", "primary_image_state", "image_upload_id"} {
		if strings.Contains(strings.ToUpper(fragment), strings.ToUpper(forbidden)) {
			t.Fatalf("lineage query contains forbidden %q: %s", forbidden, fragment)
		}
	}
	generated, err := os.ReadFile("v2024sqlc/v2_024_catalog.sql.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), "func (q *Queries) CountPublishedSourceLineage") {
		t.Fatal("generated lineage method missing")
	}
}
