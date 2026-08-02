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

func TestV2033GeneratedImportKindV2ProjectionsAreAdditive(t *testing.T) {
	for name, value := range map[string]any{
		"CreateImportParseRunV2Row":             CreateImportParseRunV2Row{},
		"GetImportParseRunV2Row":                GetImportParseRunV2Row{},
		"ResolveImportParseRunWorkerScopeV2Row": ResolveImportParseRunWorkerScopeV2Row{},
		"TransitionImportParseRunV2Row":         TransitionImportParseRunV2Row{},
		"ClaimImportParseRunForParsingV2Row":    ClaimImportParseRunForParsingV2Row{},
		"FinalizeImportParseRunCountsV2Row":     FinalizeImportParseRunCountsV2Row{},
		"GetImportParserHandoffCountsV2Row":     GetImportParserHandoffCountsV2Row{},
	} {
		if _, ok := reflect.TypeOf(value).FieldByName("ImportKind"); !ok {
			t.Errorf("%s does not expose ImportKind", name)
		}
	}
	for name, value := range map[string]any{
		"GetImportParseRunRow":                GetImportParseRunRow{},
		"ResolveImportParseRunWorkerScopeRow": ResolveImportParseRunWorkerScopeRow{},
		"TransitionImportParseRunRow":         TransitionImportParseRunRow{},
		"ClaimImportParseRunForParsingRow":    ClaimImportParseRunForParsingRow{},
		"FinalizeImportParseRunCountsRow":     FinalizeImportParseRunCountsRow{},
		"GetImportParserHandoffCountsRow":     GetImportParserHandoffCountsRow{},
	} {
		if _, changed := reflect.TypeOf(value).FieldByName("ImportKind"); changed {
			t.Errorf("legacy generated projection %s changed to expose ImportKind", name)
		}
	}
}

func TestV2033RawEvidenceQueriesUseFixedPrivilegeBoundary(t *testing.T) {
	content, err := os.ReadFile("queries/v2_033_import_parser.sql")
	if err != nil {
		t.Fatalf("read v2_033_import_parser.sql: %v", err)
	}
	sql := string(content)

	insert := queryStatement(t, sql, "InsertImportStagedRow")
	returningAt := strings.Index(strings.ToUpper(insert), "RETURNING")
	if returningAt < 0 {
		t.Fatal("InsertImportStagedRow must declare an explicit RETURNING projection")
	}
	if strings.Contains(insert[returningAt:], "raw_values_json") {
		t.Fatal("InsertImportStagedRow RETURNING exposes raw_values_json")
	}
	if strings.Contains(insert[:returningAt], "created_at") {
		t.Fatal("InsertImportStagedRow must preserve the server-owned created_at default")
	}

	raw := queryStatement(t, sql, "ListImportStagedRowsElevatedRaw")
	for _, required := range []string{
		"FROM public.list_import_parser_raw_values_v1(",
		"@tenant_id::uuid", "@store_id::uuid", "@outlet_id::uuid",
		"@parse_run_id::uuid", "@actor_id::uuid", "@request_id::text",
		"@after_source_sheet_name::text", "@after_source_row_number::integer",
		"@after_staged_row_id::uuid", "@limit_count::integer",
	} {
		if !strings.Contains(raw, required) {
			t.Errorf("elevated raw query missing fixed-boundary fragment %q", required)
		}
	}
	for _, forbidden := range []string{
		"auth_actor_capability", "required_capability", "authorized_actor_id",
		"FROM stock_import_staged_row",
	} {
		if strings.Contains(raw, forbidden) {
			t.Errorf("elevated raw query contains forbidden caller-owned authority %q", forbidden)
		}
	}
}

func TestV2033MigrationDeclaresRawEvidenceAndMaintenancePrivileges(t *testing.T) {
	content, err := os.ReadFile("../../migrations/202607110033_v2_033_import_parser.sql")
	if err != nil {
		t.Fatalf("read V2-033 migration: %v", err)
	}
	sql := string(content)
	for _, required := range []string{
		"'zapna_import_parser_raw_executor'",
		"'zapna_import_parser_maintenance'",
		"to_regrole(required_role_name)",
		"IF required_role_oid IS NULL THEN",
		"CREATE OR REPLACE FUNCTION public.list_import_parser_raw_values_v1(",
		"CREATE OR REPLACE FUNCTION public.cleanup_import_parser_staged_rows_v1(",
		"capability.capability = 'import.parser.raw_values.read'",
		"capability.case_id IS NULL",
		"current_setting('app.request_id', true)",
		"v_context_request IS NULL OR p_request_id IS NULL OR p_request_id = ''",
		"p_limit IS NULL OR p_limit NOT BETWEEN 1 AND 100",
		"app.import_parser_maintenance_marker",
		"v2_033_cleanup_v1",
		"p_action IS NULL OR p_action NOT IN ('retention_cleanup', 'test_fixture_cleanup')",
		"pg_has_role(session_user, 'zapna_import_parser_maintenance', 'MEMBER')",
		"GRANT EXECUTE ON FUNCTION public.list_import_parser_raw_values_v1(uuid, uuid, uuid, uuid, uuid, text, text, integer, uuid, integer) TO zapna_import_parser_raw_executor",
		"GRANT EXECUTE ON FUNCTION public.cleanup_import_parser_staged_rows_v1(uuid, uuid, uuid, uuid, text) TO zapna_import_parser_maintenance",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("V2-033 migration missing raw/maintenance invariant %q", required)
		}
	}
	for _, forbidden := range []string{"CREATE ROLE", "ALTER ROLE", "GRANT zapna_core_runtime TO", "GRANT zapna_import_parser_raw_executor TO", "GRANT zapna_import_parser_maintenance TO"} {
		if strings.Contains(strings.ToUpper(sql), strings.ToUpper(forbidden)) {
			t.Errorf("V2-033 migration steals V2-004 role provisioning with %q", forbidden)
		}
	}
}

func TestV2033MigrationRevokesEveryFunctionFromUntrustedRoles(t *testing.T) {
	content, err := os.ReadFile("../../migrations/202607110033_v2_033_import_parser.sql")
	if err != nil {
		t.Fatalf("read V2-033 migration: %v", err)
	}
	sql := string(content)
	for _, signature := range []string{
		"public.import_parser_jsonb_string_array(jsonb)",
		"public.import_parser_jsonb_string_object(jsonb)",
		"public.import_parser_errors_are_safe(jsonb)",
		"public.seed_import_parser_guards_for_outlet()",
		"public.enforce_stock_import_parse_run_initial_state()",
		"public.protect_stock_import_parse_run_immutable_fields()",
		"public.lock_stock_import_staged_row_parent()",
		"public.reject_stock_import_staged_row_mutation()",
	} {
		want := "REVOKE ALL ON FUNCTION " + signature + " FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance"
		if !strings.Contains(sql, want) {
			t.Errorf("V2-033 migration missing exact function revoke %q", want)
		}
	}
}

func TestV2033PrivateValidationHelpersRetainChecksAndRuntimeOnlyExecute(t *testing.T) {
	content, err := os.ReadFile("../../migrations/202607110033_v2_033_import_parser.sql")
	if err != nil {
		t.Fatalf("read V2-033 migration: %v", err)
	}
	sql := string(content)
	for _, required := range []string{
		"CONSTRAINT stock_import_staged_row_source_columns_check\n    CHECK (import_parser_jsonb_string_array(source_columns_json))",
		"CONSTRAINT stock_import_staged_row_raw_values_check\n    CHECK (import_parser_jsonb_string_object(raw_values_json))",
		"CONSTRAINT stock_import_staged_row_parser_errors_check\n    CHECK (import_parser_errors_are_safe(parser_errors_json))",
		"GRANT EXECUTE ON FUNCTION public.import_parser_jsonb_string_array(jsonb) TO zapna_core_runtime",
		"GRANT EXECUTE ON FUNCTION public.import_parser_jsonb_string_object(jsonb) TO zapna_core_runtime",
		"GRANT EXECUTE ON FUNCTION public.import_parser_errors_are_safe(jsonb) TO zapna_core_runtime",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("V2-033 migration missing private validation invariant %q", required)
		}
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

func TestV2033ProfileSourceValuesQueryUsesFixedRuntimeFunction(t *testing.T) {
	content, err := os.ReadFile("queries/v2_033_import_parser.sql")
	if err != nil {
		t.Fatalf("read v2_033_import_parser.sql: %v", err)
	}
	statement := queryStatement(t, string(content), "ListImportProfileSourceValues")
	for _, required := range []string{
		"public.list_import_profile_source_values_v1(",
		"@tenant_id::uuid", "@store_id::uuid", "@outlet_id::uuid",
		"@parse_run_id::uuid", "@source_refs::text[]",
		"source_values_json", "source_layout_digest",
	} {
		if !strings.Contains(statement, required) {
			t.Errorf("profile source-value query missing fixed-function fragment %q", required)
		}
	}
	for _, forbidden := range []string{
		"FROM stock_import_staged_row", "FROM public.stock_import_staged_row",
		"JOIN stock_import_parse_run", "JOIN public.stock_import_parse_run",
		"source_columns_json", "raw_values_json",
	} {
		if strings.Contains(statement, forbidden) {
			t.Errorf("profile source-value query bypasses fixed function with %q", forbidden)
		}
	}
}

func TestV2033ProfileSourceValuesMigrationDeclaresRuntimeOnlyAuthority(t *testing.T) {
	content, err := os.ReadFile("../../migrations/202608020033_v2_033_profile_source_values.sql")
	if err != nil {
		t.Fatalf("read V2-033 profile source-values migration: %v", err)
	}
	sql := string(content)
	for _, required := range []string{
		"CREATE OR REPLACE FUNCTION public.list_import_profile_source_values_v1(",
		"SET search_path = pg_catalog, pg_temp",
		"LANGUAGE plpgsql VOLATILE SECURITY DEFINER",
		"current_setting('app.tenant_id', true)",
		"current_setting('app.actor_id', true)",
		"current_setting('app.request_id', true)",
		"catalog.import.validate",
		"parent.state = 'staged'",
		"staged.row_state IN ('staged', 'parser_error')",
		"source_values_json jsonb",
		"source_layout_digest text",
		"^column:[1-9][0-9]*$",
		"REVOKE ALL ON FUNCTION public.list_import_profile_source_values_v1(uuid, uuid, uuid, uuid, text[])",
		"GRANT EXECUTE ON FUNCTION public.list_import_profile_source_values_v1(uuid, uuid, uuid, uuid, text[])",
		"TO zapna_core_runtime",
		"v2_033_profile_source_values_expand_only",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("profile source-values migration missing authority fragment %q", required)
		}
	}
	for _, forbidden := range []string{
		"GRANT EXECUTE ON FUNCTION public.list_import_profile_source_values_v1(uuid, uuid, uuid, uuid, text[]) TO PUBLIC",
		"GRANT EXECUTE ON FUNCTION public.list_import_profile_source_values_v1(uuid, uuid, uuid, uuid, text[]) TO zapna_import_parser_raw_executor",
		"GRANT EXECUTE ON FUNCTION public.list_import_profile_source_values_v1(uuid, uuid, uuid, uuid, text[]) TO zapna_import_parser_maintenance",
	} {
		if strings.Contains(sql, forbidden) {
			t.Errorf("profile source-values migration widens function authority with %q", forbidden)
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
	for _, required := range []string{"raw_values_json", "public.list_import_parser_raw_values_v1", "actor_id", "request_id"} {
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

func TestV2033RuntimeMutationsUseFixedDefinerFunctions(t *testing.T) {
	content, err := os.ReadFile("queries/v2_033_import_parser.sql")
	if err != nil {
		t.Fatalf("read v2_033_import_parser.sql: %v", err)
	}
	sql := string(content)
	for queryName, signature := range map[string]string{
		"TransitionImportParseRun":      "FROM public.transition_import_parse_run_v1(",
		"ClaimImportParseRunForParsing": "FROM public.claim_import_parse_run_for_parsing_v1(",
		"FinalizeImportParseRunCounts":  "FROM public.finalize_import_parse_run_v1(",
	} {
		statement := queryStatement(t, sql, queryName)
		if !strings.Contains(statement, signature) {
			t.Errorf("%s must call %s", queryName, signature)
		}
		if strings.Contains(strings.ToUpper(statement), "UPDATE STOCK_IMPORT_PARSE_RUN") {
			t.Errorf("%s contains forbidden direct parse-run UPDATE", queryName)
		}
	}
}

func TestV2033MigrationDeclaresRuntimeMutationACLAndInsertInvariant(t *testing.T) {
	content, err := os.ReadFile("../../migrations/202607110033_v2_033_import_parser.sql")
	if err != nil {
		t.Fatalf("read V2-033 migration: %v", err)
	}
	sql := string(content)
	for _, required := range []string{
		"'zapna_core_runtime'",
		"to_regrole(required_role_name)",
		"CREATE OR REPLACE FUNCTION public.transition_import_parse_run_v1(",
		"CREATE OR REPLACE FUNCTION public.claim_import_parse_run_for_parsing_v1(",
		"CREATE OR REPLACE FUNCTION public.finalize_import_parse_run_v1(",
		"SECURITY DEFINER",
		"pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER')",
		"REVOKE UPDATE ON public.stock_import_parse_run FROM PUBLIC, zapna_core_runtime",
		"REVOKE ALL ON FUNCTION public.transition_import_parse_run_v1(",
		"GRANT EXECUTE ON FUNCTION public.transition_import_parse_run_v1(",
		"BEFORE INSERT ON stock_import_parse_run",
		"NEW.state <> 'created'",
		"NEW.row_count_total <> 0",
		"NEW.version <> 1",
		"NEW.started_at IS NOT NULL",
		"NEW.completed_at IS NOT NULL",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("V2-033 migration missing runtime mutation invariant %q", required)
		}
	}
}

func TestV2033ImportKindMigrationContract(t *testing.T) {
	content, err := os.ReadFile("../../migrations/202607280033_v2_033_import_kind.sql")
	if err != nil {
		t.Fatalf("read V2-033 import-kind migration: %v", err)
	}
	sql := string(content)

	for _, required := range []string{
		"ALTER TABLE public.stock_import_parse_run",
		"ADD COLUMN import_kind text",
		"CREATE FUNCTION public.enforce_stock_import_parse_run_import_kind_lineage()",
		"RETURNS trigger",
		"SECURITY DEFINER",
		"SET search_path = pg_catalog, pg_temp",
		"BEFORE INSERT ON public.stock_import_parse_run",
		"upload.tenant_id = NEW.tenant_id",
		"upload.store_id = NEW.store_id",
		"upload.outlet_id = NEW.outlet_id",
		"upload.upload_id = NEW.upload_id",
		"'sha256:' || encode(upload.content_sha256, 'hex')",
		"NEW.import_kind IS DISTINCT FROM matched_import_kind",
		"ALTER COLUMN import_kind SET NOT NULL",
		"CHECK (import_kind IN ('stock_sheet', 'fresh_produce_sheet'))",
		"CREATE OR REPLACE FUNCTION public.protect_stock_import_parse_run_immutable_fields()",
		"NEW.import_kind IS DISTINCT FROM OLD.import_kind",
		"CREATE FUNCTION public.resolve_import_parse_run_worker_scope_v2(",
		"CREATE FUNCTION public.transition_import_parse_run_v2(",
		"CREATE FUNCTION public.claim_import_parse_run_for_parsing_v2(",
		"CREATE FUNCTION public.finalize_import_parse_run_v2(",
		"REVOKE ALL ON FUNCTION public.resolve_import_parse_run_worker_scope_v2(",
		"GRANT EXECUTE ON FUNCTION public.resolve_import_parse_run_worker_scope_v2(",
		"v2_033_import_kind_expand_only",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("V2-033 import-kind migration missing invariant %q", required)
		}
	}
	for _, forbidden := range []string{
		"ADD COLUMN import_kind text DEFAULT",
		"CREATE OR REPLACE FUNCTION public.resolve_import_parse_run_worker_scope_v1(",
		"CREATE OR REPLACE FUNCTION public.transition_import_parse_run_v1(",
		"CREATE OR REPLACE FUNCTION public.claim_import_parse_run_for_parsing_v1(",
		"CREATE OR REPLACE FUNCTION public.finalize_import_parse_run_v1(",
	} {
		if strings.Contains(sql, forbidden) {
			t.Errorf("V2-033 import-kind migration contains forbidden fragment %q", forbidden)
		}
	}
}

func TestV2033ImportKindV2QuerySurfaceIsAdditive(t *testing.T) {
	content, err := os.ReadFile("queries/v2_033_import_parser.sql")
	if err != nil {
		t.Fatalf("read v2_033_import_parser.sql: %v", err)
	}
	sql := string(content)

	for queryName, required := range map[string]string{
		"CreateImportParseRunV2":             "import_kind",
		"GetImportParseRunV2":                "import_kind",
		"ResolveImportParseRunWorkerScopeV2": "public.resolve_import_parse_run_worker_scope_v2(",
		"TransitionImportParseRunV2":         "public.transition_import_parse_run_v2(",
		"ClaimImportParseRunForParsingV2":    "public.claim_import_parse_run_for_parsing_v2(",
		"FinalizeImportParseRunCountsV2":     "public.finalize_import_parse_run_v2(",
		"GetImportParserHandoffCountsV2":     "import_kind",
	} {
		statement := queryStatement(t, sql, queryName)
		if !strings.Contains(statement, required) {
			t.Errorf("%s missing import-kind v2 fragment %q", queryName, required)
		}
	}
	for _, forbidden := range []string{
		"SELECT *",
		"RETURNING *",
		"created.*",
		"parse_record.*",
		"resolved.*",
		"transitioned.*",
		"claimed.*",
		"finalized.*",
		"client_import_kind",
		"stock_import_parse_run_v2",
	} {
		if strings.Contains(sql, forbidden) {
			t.Errorf("V2-033 query source contains forbidden additive surface %q", forbidden)
		}
	}

	for _, queryName := range []string{
		"CreateImportParseRun",
		"GetImportParseRun",
		"ResolveImportParseRunWorkerScope",
		"TransitionImportParseRun",
		"ClaimImportParseRunForParsing",
		"FinalizeImportParseRunCounts",
		"GetImportParserHandoffCounts",
	} {
		if strings.Contains(queryStatement(t, sql, queryName), "import_kind") {
			t.Errorf("legacy query %s changed to expose import_kind", queryName)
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
