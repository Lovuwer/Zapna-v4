package importparser

import (
	"os"
	"strings"
	"testing"
)

func TestImportParseWorkerDatabaseContractExactResolverAndAtomicSupersession(t *testing.T) {
	migration, err := os.ReadFile("../../migrations/202607160033_v2_033_parse_worker.sql")
	if err != nil {
		t.Fatalf("read worker migration: %v", err)
	}
	query, err := os.ReadFile("../db/queries/v2_033_import_parser.sql")
	if err != nil {
		t.Fatalf("read worker query source: %v", err)
	}
	for _, required := range []string{
		"stock_import_parse_run_worker_id_uidx",
		"stock_import_parse_run_platform_worker_resolve_select",
		"app.import_parse_run_id",
		"pg_advisory_xact_lock",
		"ORDER BY candidate.created_at DESC, candidate.parse_run_id DESC",
		"state = 'superseded'",
		"parser_version ~ '^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$'",
	} {
		if !strings.Contains(string(migration), required) {
			t.Errorf("worker migration missing %q", required)
		}
	}
	for _, required := range []string{
		"-- name: SetImportParseRunWorkerContext :exec",
		"-- name: ResolveImportParseRunWorkerScope :one",
		"WHERE parse_record.parse_run_id = @parse_run_id",
	} {
		if !strings.Contains(string(query), required) {
			t.Errorf("worker query source missing %q", required)
		}
	}
	if strings.Contains(string(query), "ResolveImportParseRunWorkerScope :many") {
		t.Fatal("exact worker resolver is ambiguous or reuses the queue-wide claim")
	}
}
