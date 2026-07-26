package commercialconfig

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const v2039MigrationPath = "../../migrations/202607230039_v2_039_commercial_configuration.sql"

func TestV2039MigrationContract(t *testing.T) {
	migration, err := os.ReadFile(v2039MigrationPath)
	if err != nil {
		t.Fatal(err)
	}
	sql := string(migration)
	parts := strings.Split(sql, "-- +goose Down")
	if len(parts) != 2 {
		t.Fatalf("migration has %d Down sections, want 1", len(parts)-1)
	}
	up, down := parts[0], parts[1]

	table := regexp.MustCompile(`(?s)CREATE TABLE public\.commerce_configuration_revision \((.*?)\n\);`).FindStringSubmatch(up)
	if len(table) != 2 {
		t.Fatal("commerce_configuration_revision table definition is missing")
	}
	columnPattern := regexp.MustCompile(`(?m)^  ([a-z][a-z0-9_]*) (?:uuid|bigint|text|timestamptz)\b`)
	var columns []string
	for _, match := range columnPattern.FindAllStringSubmatch(table[1], -1) {
		columns = append(columns, match[1])
	}
	wantColumns := []string{
		"tenant_id",
		"store_id",
		"outlet_id",
		"version",
		"minimum_order_subtotal_paise",
		"delivery_fee_paise",
		"free_delivery_subtotal_threshold_paise",
		"created_by_actor_id",
		"created_at",
	}
	if !slices.Equal(columns, wantColumns) {
		t.Fatalf("columns = %v, want %v", columns, wantColumns)
	}

	constraintPattern := regexp.MustCompile(`CONSTRAINT ([a-z][a-z0-9_]*)`)
	var constraints []string
	for _, match := range constraintPattern.FindAllStringSubmatch(table[1], -1) {
		constraints = append(constraints, match[1])
	}
	wantConstraints := []string{
		"commerce_configuration_revision_pkey",
		"commerce_configuration_revision_outlet_fk",
		"commerce_configuration_revision_version_positive",
		"commerce_configuration_revision_minimum_positive",
		"commerce_configuration_revision_delivery_fee_nonnegative",
		"commerce_configuration_revision_threshold_valid",
		"commerce_configuration_revision_actor_valid",
	}
	if !slices.Equal(constraints, wantConstraints) {
		t.Fatalf("constraints = %v, want %v", constraints, wantConstraints)
	}

	normalizedUp := strings.Join(strings.Fields(up), " ")
	for _, required := range []string{
		"PRIMARY KEY (tenant_id, store_id, outlet_id, version)",
		"FOREIGN KEY (tenant_id, store_id, outlet_id) REFERENCES public.outlet (tenant_id, store_id, outlet_id)",
		"CHECK (version > 0)",
		"CHECK (minimum_order_subtotal_paise > 0)",
		"CHECK (delivery_fee_paise >= 0)",
		"CHECK ( free_delivery_subtotal_threshold_paise >= minimum_order_subtotal_paise )",
		"CHECK ( btrim(created_by_actor_id) <> '' AND octet_length(created_by_actor_id) <= 256 )",
		"ALTER TABLE public.commerce_configuration_revision ENABLE ROW LEVEL SECURITY;",
		"ALTER TABLE public.commerce_configuration_revision FORCE ROW LEVEL SECURITY;",
		"CREATE POLICY commerce_configuration_revision_tenant_isolation ON public.commerce_configuration_revision FOR ALL USING ( tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid ) WITH CHECK ( tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid );",
		"REVOKE ALL PRIVILEGES ON TABLE public.commerce_configuration_revision FROM PUBLIC;",
		"GRANT SELECT, INSERT ON TABLE public.commerce_configuration_revision TO zapna_core_runtime;",
		"REVOKE UPDATE, DELETE, TRUNCATE, REFERENCES, TRIGGER ON TABLE public.commerce_configuration_revision FROM zapna_core_runtime;",
		"CREATE FUNCTION public.v2_039_prevent_commerce_configuration_revision_mutation()",
		"CREATE TRIGGER v2_039_commerce_configuration_revision_immutable BEFORE UPDATE OR DELETE ON public.commerce_configuration_revision",
		"EXECUTE FUNCTION public.v2_039_prevent_commerce_configuration_revision_mutation();",
		"RAISE EXCEPTION 'V2-039 commercial revisions are immutable' USING ERRCODE = '23514';",
		"REVOKE ALL PRIVILEGES ON FUNCTION public.v2_039_prevent_commerce_configuration_revision_mutation() FROM PUBLIC;",
		"REVOKE ALL PRIVILEGES ON FUNCTION public.v2_039_prevent_commerce_configuration_revision_mutation() FROM zapna_core_runtime;",
	} {
		if !strings.Contains(normalizedUp, required) {
			t.Errorf("Up contract missing %q", required)
		}
	}
	for _, unqualified := range []*regexp.Regexp{
		regexp.MustCompile(`\b(?:TABLE|ON|REFERENCES)\s+commerce_configuration_revision\b`),
		regexp.MustCompile(`\bREFERENCES\s+outlet\b`),
		regexp.MustCompile(`\bFUNCTION\s+v2_039_prevent_commerce_configuration_revision_mutation\b`),
	} {
		if unqualified.MatchString(up) {
			t.Errorf("Up contract contains unqualified schema reference %q", unqualified)
		}
	}
	for _, forbidden := range []string{
		"effective_at",
		"jsonb",
		"currency",
		"current_configuration",
		"promotion",
		"coupon",
		"CREATE INDEX",
	} {
		if strings.Contains(strings.ToLower(up), forbidden) {
			t.Errorf("Up contract contains forbidden %q", forbidden)
		}
	}

	normalizedDown := strings.Join(strings.Fields(down), " ")
	if !strings.Contains(normalizedDown, "RAISE EXCEPTION 'V2-039 commercial revisions require a reviewed forward repair' USING ERRCODE = '55000';") {
		t.Error("Down does not refuse with the required SQLSTATE and message")
	}
	for _, destructive := range []string{"DROP ", "DELETE ", "TRUNCATE "} {
		if strings.Contains(strings.ToUpper(down), destructive) {
			t.Errorf("Down contains destructive statement %q", destructive)
		}
	}
}
