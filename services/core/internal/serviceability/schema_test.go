package serviceability

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServiceabilityMigrationKeepsScopeServerDerivedAndPIITenantScoped(t *testing.T) {
	source, err := os.ReadFile(filepath.Join(
		"..", "..", "migrations",
		"202608110023_v2_014_customer_address_serviceability.sql",
	))
	if err != nil {
		t.Fatal(err)
	}
	sql := string(source)
	for _, required := range []string{
		"ALTER TABLE public.customer_address FORCE ROW LEVEL SECURITY",
		"ALTER TABLE public.customer_serviceability_decision FORCE ROW LEVEL SECURITY",
		"CREATE FUNCTION public.v2_014_configure_outlet_delivery_policy",
		"CREATE FUNCTION public.v2_014_confirm_customer_address",
		"CREATE FUNCTION public.v2_014_grant_customer_phase1_capabilities",
		"selected_store.tenant_id = p_tenant_id",
		"p_customer_actor_id::TEXT IS DISTINCT FROM",
		"v_context_actor IS DISTINCT FROM p_actor_id::text",
		"REVOKE ALL ON TABLE public.outlet_delivery_policy",
		"REVOKE ALL ON FUNCTION public.v2_014_confirm_customer_address",
	} {
		if !strings.Contains(sql, required) {
			t.Fatalf("migration missing %q", required)
		}
	}
	for _, forbidden := range []string{
		"GRANT ALL",
		"REFERENCES public.auth_actor_identity",
		"FROM public.auth_actor_identity",
		"CREATE TRIGGER v2_014_customer_phase1_capabilities",
		"GRANT EXECUTE ON FUNCTION public.v2_014_confirm_customer_address(\n  UUID, UUID, UUID, UUID, TEXT, TEXT, TEXT, TEXT, TEXT, TEXT,\n  INTEGER, INTEGER, UUID, UUID, BIGINT, BIGINT, BOOLEAN, TIMESTAMPTZ\n) TO PUBLIC",
	} {
		if strings.Contains(sql, forbidden) {
			t.Fatalf("migration contains forbidden authority %q", forbidden)
		}
	}
}

func TestServiceabilityPolicyRepairQualifiesActivePolicyPredicates(t *testing.T) {
	source, err := os.ReadFile(filepath.Join(
		"..", "..", "migrations",
		"202608140035_v2_014_serviceability_policy_qualification.sql",
	))
	if err != nil {
		t.Fatal(err)
	}
	sql := string(source)
	for _, required := range []string{
		"CREATE OR REPLACE FUNCTION public.v2_014_configure_outlet_delivery_policy",
		"UPDATE public.outlet_delivery_policy AS existing_policy",
		"WHERE existing_policy.tenant_id = p_tenant_id",
		"AND existing_policy.store_id = v_store_id",
		"AND existing_policy.outlet_id = v_outlet_id",
		"REVOKE ALL ON FUNCTION public.v2_014_configure_outlet_delivery_policy",
		"GRANT EXECUTE ON FUNCTION public.v2_014_configure_outlet_delivery_policy",
	} {
		if !strings.Contains(sql, required) {
			t.Fatalf("serviceability policy repair missing %q", required)
		}
	}
	if strings.Contains(sql, "\n  WHERE tenant_id = p_tenant_id") ||
		strings.Contains(sql, "\n    AND store_id = v_store_id") ||
		strings.Contains(sql, "\n    AND outlet_id = v_outlet_id") {
		t.Fatal("serviceability policy repair retains ambiguous active-policy predicates")
	}
}

func TestPolicyReadUsesTheSameSetupOrActiveScopeAsConfiguration(t *testing.T) {
	source, err := os.ReadFile("postgres.go")
	if err != nil {
		t.Fatal(err)
	}
	sql := string(source)
	for _, required := range []string{
		"selected_store.status IN ('setup', 'active')",
		"selected_outlet.status IN ('setup', 'active')",
	} {
		if !strings.Contains(sql, required) {
			t.Fatalf("policy read query missing %q", required)
		}
	}
	for _, forbidden := range []string{
		"selected_store.status = 'active'",
		"selected_outlet.status = 'active'",
	} {
		if strings.Contains(sql, forbidden) {
			t.Fatalf("policy read query excludes the configured setup scope with %q", forbidden)
		}
	}
}

func TestCustomerAddressConfirmationUsesConfiguredSetupOrActivePolicy(t *testing.T) {
	source, err := os.ReadFile(filepath.Join(
		"..", "..", "migrations",
		"202608150037_v2_014_customer_address_setup_policy.sql",
	))
	if err != nil {
		t.Fatal(err)
	}
	sql := string(source)
	for _, required := range []string{
		"CREATE OR REPLACE FUNCTION public.v2_014_confirm_customer_address",
		"selected_store.status IN ('setup', 'active')",
		"selected_outlet.status IN ('setup', 'active')",
		"REVOKE ALL ON FUNCTION public.v2_014_confirm_customer_address",
		"GRANT EXECUTE ON FUNCTION public.v2_014_confirm_customer_address",
	} {
		if !strings.Contains(sql, required) {
			t.Fatalf("customer address policy repair missing %q", required)
		}
	}
	for _, forbidden := range []string{
		"selected_store.status = 'active'",
		"selected_outlet.status = 'active'",
	} {
		if strings.Contains(sql, forbidden) {
			t.Fatalf("customer address policy repair excludes setup scope with %q", forbidden)
		}
	}
}

func TestPhase1StoreSettingsMigrationKeepsOneServerScopedPIIProfile(t *testing.T) {
	source, err := os.ReadFile(filepath.Join(
		"..", "..", "migrations",
		"202608130033_v2_013_phase1_store_settings.sql",
	))
	if err != nil {
		t.Fatal(err)
	}
	sql := string(source)
	for _, required := range []string{
		"CREATE TABLE public.phase1_store_settings",
		"PRIMARY KEY (tenant_id, store_id, outlet_id)",
		"support_phone_e164 ~ '^\\+91[6-9][0-9]{9}$'",
		"postal_code ~ '^[0-9]{6}$'",
		"time_zone = 'Asia/Kolkata'",
		"ALTER TABLE public.phase1_store_settings FORCE ROW LEVEL SECURITY",
		"CREATE FUNCTION public.v2_013_upsert_phase1_store_settings",
		"selected_store.tenant_id = p_tenant_id",
		"selected_outlet.outlet_id",
		"p_actor_id::TEXT IS DISTINCT FROM",
		"REVOKE ALL ON TABLE public.phase1_store_settings",
	} {
		if !strings.Contains(sql, required) {
			t.Fatalf("migration missing %q", required)
		}
	}
	for _, forbidden := range []string{
		"GRANT ALL",
		"support_phone_e164 IN",
		"address_line_1 IN",
		"legal_name IN",
		"CREATE TABLE public.store_settings_revision",
	} {
		if strings.Contains(sql, forbidden) {
			t.Fatalf("migration contains forbidden complexity or PII logging %q", forbidden)
		}
	}
}

func TestPhase1StoreSettingsConflictRepairUsesTheNamedPrimaryKey(t *testing.T) {
	source, err := os.ReadFile(filepath.Join(
		"..", "..", "migrations",
		"202608140036_v2_013_store_settings_conflict_repair.sql",
	))
	if err != nil {
		t.Fatal(err)
	}
	sql := string(source)
	for _, required := range []string{
		"CREATE OR REPLACE FUNCTION public.v2_013_upsert_phase1_store_settings",
		"ON CONFLICT ON CONSTRAINT phase1_store_settings_pkey DO UPDATE",
		"REVOKE ALL ON FUNCTION public.v2_013_upsert_phase1_store_settings",
		"GRANT EXECUTE ON FUNCTION public.v2_013_upsert_phase1_store_settings",
	} {
		if !strings.Contains(sql, required) {
			t.Fatalf("store-settings conflict repair missing %q", required)
		}
	}
	if strings.Contains(sql, "ON CONFLICT (tenant_id, store_id, outlet_id)") {
		t.Fatal("store-settings conflict repair retains PL/pgSQL output-column ambiguity")
	}
}
