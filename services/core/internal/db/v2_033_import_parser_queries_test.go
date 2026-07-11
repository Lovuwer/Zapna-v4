package db

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestV2033ImportParserSQLCConfigIncludesQueries(t *testing.T) {
	content, err := os.ReadFile("../../sqlc.yaml")
	if err != nil {
		t.Fatalf("read sqlc config: %v", err)
	}
	if !strings.Contains(string(content), "internal/db/queries/v2_033_import_parser.sql") {
		t.Fatalf("services/core/sqlc.yaml must include internal/db/queries/v2_033_import_parser.sql")
	}
}

func TestV2033GeneratedProjectionTypesSeparateRawEvidence(t *testing.T) {
	safeType := reflect.TypeOf(ListImportStagedRowsSafeRow{})
	if _, exposed := safeType.FieldByName("RawValuesJson"); exposed {
		t.Fatalf("generated safe staged-row projection exposes RawValuesJson")
	}
	elevatedType := reflect.TypeOf(ListImportStagedRowsElevatedRawRow{})
	if _, present := elevatedType.FieldByName("RawValuesJson"); !present {
		t.Fatalf("generated elevated staged-row projection must include RawValuesJson")
	}
}

func TestV2033DownstreamRowQueriesRequireStagedSameScopeParent(t *testing.T) {
	content, err := os.ReadFile("queries/v2_033_import_parser.sql")
	if err != nil {
		t.Fatalf("read v2_033_import_parser.sql: %v", err)
	}
	sql := string(content)
	for _, queryName := range []string{
		"ListImportParserScrubbedSampleInput",
		"ListImportParserHandoffRefs",
	} {
		statement := queryStatement(t, sql, queryName)
		for _, required := range []string{
			"JOIN stock_import_parse_run AS parent",
			"parent.tenant_id = staged.tenant_id",
			"parent.store_id = staged.store_id",
			"parent.outlet_id = staged.outlet_id",
			"parent.parse_run_id = staged.parse_run_id",
			"parent.state = 'staged'",
		} {
			if !strings.Contains(statement, required) {
				t.Errorf("%s missing staged-parent fragment %q", queryName, required)
			}
		}
	}
}

func TestV2033ImportParserQuerySurfaceSeparatesRawEvidence(t *testing.T) {
	content, err := os.ReadFile("queries/v2_033_import_parser.sql")
	if err != nil {
		t.Fatalf("read v2_033_import_parser.sql: %v", err)
	}
	sql := string(content)
	for _, queryName := range []string{
		"CreateImportParseRun", "GetImportParseRun", "TransitionImportParseRun",
		"ClaimImportParseRunForParsing", "FinalizeImportParseRunCounts",
		"InsertImportStagedRow", "ListImportStagedRowsSafe",
		"ListImportStagedRowsElevatedRaw", "ListImportParserScrubbedSampleInput",
		"ListImportParserHandoffRefs", "GetImportParserHandoffCounts",
		"GetImportParserGuardSnapshot",
	} {
		if !strings.Contains(sql, "-- name: "+queryName+" ") {
			t.Errorf("missing SQLC operation %s", queryName)
		}
	}

	safeStatement := queryStatement(t, sql, "ListImportStagedRowsSafe")
	if strings.Contains(safeStatement, "raw_values_json") {
		t.Fatalf("safe staged-row projection exposes raw_values_json")
	}
	rawStatement := queryStatement(t, sql, "ListImportStagedRowsElevatedRaw")
	for _, required := range []string{"raw_values_json", "auth_actor_capability", "required_capability", "authorized_actor_id"} {
		if !strings.Contains(rawStatement, required) {
			t.Errorf("elevated raw projection missing authorization fragment %q", required)
		}
	}
	for _, safeQuery := range []string{"ListImportParserScrubbedSampleInput", "ListImportParserHandoffRefs", "GetImportParserHandoffCounts"} {
		if strings.Contains(queryStatement(t, sql, safeQuery), "raw_values_json") {
			t.Errorf("%s exposes raw_values_json", safeQuery)
		}
	}
}

func TestV2033FinalizeUsesLockedDatabaseFunction(t *testing.T) {
	content, err := os.ReadFile("queries/v2_033_import_parser.sql")
	if err != nil {
		t.Fatalf("read v2_033_import_parser.sql: %v", err)
	}
	statement := queryStatement(t, string(content), "FinalizeImportParseRunCounts")
	if !strings.Contains(statement, "FROM public.finalize_import_parse_run_v1(") {
		t.Fatalf("FinalizeImportParseRunCounts must call the migration-owned finalizer")
	}
	for _, forbidden := range []string{"WITH row_counts", "UPDATE stock_import_parse_run"} {
		if strings.Contains(statement, forbidden) {
			t.Errorf("FinalizeImportParseRunCounts bypasses the finalizer with %q", forbidden)
		}
	}
}

func TestV2033RowPagesUseUUIDTupleKeysets(t *testing.T) {
	content, err := os.ReadFile("queries/v2_033_import_parser.sql")
	if err != nil {
		t.Fatalf("read v2_033_import_parser.sql: %v", err)
	}
	sql := string(content)
	for _, queryName := range []string{
		"ListImportStagedRowsSafe",
		"ListImportStagedRowsElevatedRaw",
		"ListImportParserScrubbedSampleInput",
		"ListImportParserHandoffRefs",
	} {
		statement := queryStatement(t, sql, queryName)
		for _, forbidden := range []string{"staged_row_id::text", "CAST(staged_row_id AS text)", "OFFSET"} {
			if strings.Contains(strings.ToUpper(statement), strings.ToUpper(forbidden)) {
				t.Errorf("%s contains forbidden pagination fragment %q", queryName, forbidden)
			}
		}
	}

	for _, queryName := range []string{"ListImportStagedRowsSafe", "ListImportStagedRowsElevatedRaw"} {
		statement := queryStatement(t, sql, queryName)
		if !strings.Contains(statement, "@after_staged_row_id::uuid") {
			t.Errorf("%s must use a typed UUID tuple keyset", queryName)
		}
	}
}

func queryStatement(t *testing.T, sql, name string) string {
	t.Helper()
	startMarker := "-- name: " + name + " "
	start := strings.Index(sql, startMarker)
	if start < 0 {
		t.Fatalf("query %s not found", name)
	}
	rest := sql[start:]
	if next := strings.Index(rest[len(startMarker):], "-- name: "); next >= 0 {
		return rest[:len(startMarker)+next]
	}
	return rest
}
