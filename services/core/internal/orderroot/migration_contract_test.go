package orderroot

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const orderRootMigrationName = "202607200068_v2_068_order_root.sql"

var orderRootTables = []string{
	"commerce_configuration_revision", "customer_cart", "customer_cart_line",
	"checkout_quote", "checkout_quote_line", "order_root", "order_line",
	"order_applied_fact", "order_timeline_event", "listing_stock_account",
	"stock_commitment_group", "stock_commitment", "stock_consumption_ledger",
	"stock_overcommitment_exception", "order_root_outbox_event",
}

func TestMigrationContract(t *testing.T) {
	migration := readOrderRootMigration(t)

	for _, table := range orderRootTables {
		t.Run("table_"+table, func(t *testing.T) {
			requireMigrationFragment(t, migration, "CREATE TABLE "+table+" (")
		})
	}

	t.Run("constraints", func(t *testing.T) {
		for _, name := range []string{
			"commerce_configuration_revision_outlet_fkey", "commerce_configuration_revision_version_positive",
			"commerce_configuration_revision_minimum_positive", "commerce_configuration_revision_fee_nonnegative",
			"commerce_configuration_revision_threshold_valid", "customer_cart_outlet_fkey",
			"customer_cart_version_positive", "customer_cart_reconciled_digest_exact",
			"customer_cart_line_cart_fkey", "customer_cart_line_listing_fkey", "customer_cart_line_quantity_positive",
			"checkout_quote_cart_fkey", "checkout_quote_version_positive", "checkout_quote_mode_check",
			"checkout_quote_money_nonnegative", "checkout_quote_terminal_once", "checkout_quote_consumed_pair",
			"checkout_quote_superseded_pair", "checkout_quote_line_quote_fkey", "checkout_quote_line_listing_fkey",
			"checkout_quote_line_quantity_positive", "checkout_quote_line_money_valid", "checkout_quote_line_versions_positive",
			"order_root_quote_fkey", "order_root_version_positive", "order_root_legal_state_check",
			"order_root_payment_state_check", "order_root_refund_state_check", "order_root_payment_mode_check",
			"order_root_fulfilment_mode_check", "order_root_money_nonnegative", "order_root_refund_amounts_ordered",
			"order_root_expiry_required", "order_line_order_fkey", "order_line_listing_fkey",
			"order_line_quantity_positive", "order_line_money_valid", "order_line_revision_positive", "order_line_state_check",
			"checkout_quote_superseded_quote_fkey", "checkout_quote_consumed_order_fkey",
			"order_applied_fact_order_identity_key", "order_applied_fact_order_fkey",
			"order_applied_fact_versions_valid", "order_applied_fact_fingerprint_check",
			"order_timeline_event_order_fkey", "order_timeline_event_fact_fkey",
			"order_timeline_event_version_positive", "order_timeline_event_previous_state_check",
			"order_timeline_event_next_state_check", "listing_stock_account_listing_fkey",
			"listing_stock_account_counts_nonnegative", "listing_stock_account_version_positive",
			"listing_stock_account_source_complete", "listing_stock_account_suppression_complete",
			"stock_commitment_group_order_fkey", "stock_commitment_group_state_check",
			"stock_commitment_group_release_pair", "stock_commitment_group_fkey",
			"stock_commitment_account_fkey", "stock_commitment_order_line_fkey",
			"stock_commitment_quantity_positive", "stock_commitment_state_check",
			"stock_commitment_terminal_fact_check", "stock_consumption_ledger_order_fkey",
			"stock_consumption_ledger_account_fkey", "stock_consumption_ledger_order_line_fkey",
			"stock_consumption_ledger_quantity_positive", "stock_consumption_ledger_effect_check",
			"stock_overcommitment_exception_account_fkey", "stock_overcommitment_exception_counts_nonnegative",
			"order_root_outbox_aggregate_fkey", "order_root_outbox_version_positive",
			"order_root_outbox_state_check", "order_root_outbox_attempt_nonnegative",
			"order_root_outbox_error_code_check", "order_root_outbox_state_fields",
			"order_root_outbox_fact_type_check", "order_root_outbox_payload_nonempty",
			"order_root_outbox_payload_object_check",
		} {
			requireMigrationFragment(t, migration, "CONSTRAINT "+name)
		}
	})

	t.Run("indexes", func(t *testing.T) {
		for _, name := range []string{
			"commerce_configuration_revision_effective_idx", "customer_cart_one_active_idx",
			"checkout_quote_one_current_per_cart_idx", "order_root_customer_created_idx",
			"order_root_due_payment_expiry_idx", "stock_consumption_ledger_rebase_idx",
			"order_root_outbox_due_queued_idx", "order_root_outbox_due_claimed_idx",
		} {
			requireMigrationFragment(t, migration, name)
		}
	})

	t.Run("functions_triggers_and_view", func(t *testing.T) {
		for _, fragment := range []string{
			"orderroot_lock_commercial_revision",
			"LANGUAGE plpgsql SECURITY INVOKER SET search_path = pg_catalog, public",
			"configured_tenant_id := nullif(current_setting('app.tenant_id',true),'')::uuid",
			"pg_has_role(session_user,'zapna_core_runtime','MEMBER')",
			"pg_advisory_xact_lock(hashtextextended(p_tenant_id::text || ':' || p_store_id::text || ':' || p_outlet_id::text,68039))",
			"orderroot_reject_quote_business_update", "orderroot_reject_all_update",
			"orderroot_guard_root_update", "orderroot_guard_line_update", "orderroot_guard_cart_update",
			"orderroot_reject_closed_cart_line() RETURNS trigger LANGUAGE plpgsql SET search_path = pg_catalog, public",
			"FROM public.customer_cart WHERE tenant_id=t AND cart_id=k AND closed_at IS NULL",
			"orderroot_guard_outbox_update",
			"orderroot_guard_commitment_group_update", "orderroot_guard_commitment_update",
			"CREATE VIEW orderroot_catalog_stock_projection WITH (security_invoker=true)",
		} {
			requireMigrationFragment(t, migration, fragment)
		}
		const outboxMutableFields = "ARRAY['payload_sha256','state','attempt_count','next_attempt_at','claim_owner','claim_expires_at','last_error_code','published_at']"
		if got := strings.Count(migration, outboxMutableFields); got != 2 {
			t.Errorf("outbox generated-hash-safe comparison count = %d, want 2", got)
		}
	})

	t.Run("goose_statement_annotations", func(t *testing.T) {
		const annotationPairs = 11
		if got := strings.Count(migration, "-- +goose StatementBegin"); got != annotationPairs {
			t.Errorf("StatementBegin count = %d, want %d", got, annotationPairs)
		}
		if got := strings.Count(migration, "-- +goose StatementEnd"); got != annotationPairs {
			t.Errorf("StatementEnd count = %d, want %d", got, annotationPairs)
		}
		for _, statement := range []string{
			"CREATE OR REPLACE FUNCTION orderroot_lock_commercial_revision(",
			"CREATE OR REPLACE FUNCTION orderroot_reject_quote_business_update()",
			"CREATE OR REPLACE FUNCTION orderroot_guard_root_update()",
			"CREATE OR REPLACE FUNCTION orderroot_guard_line_update()",
			"CREATE OR REPLACE FUNCTION orderroot_guard_cart_update()",
			"CREATE OR REPLACE FUNCTION orderroot_reject_closed_cart_line()",
			"CREATE OR REPLACE FUNCTION orderroot_guard_outbox_update()",
			"CREATE OR REPLACE FUNCTION orderroot_guard_commitment_group_update()",
			"CREATE OR REPLACE FUNCTION orderroot_guard_commitment_update()",
			"DO $rls$",
		} {
			requireMigrationFragment(t, migration, "-- +goose StatementBegin "+statement)
		}
	})

	t.Run("runtime_acl", func(t *testing.T) {
		for _, fragment := range []string{
			"REVOKE ALL ON public.commerce_configuration_revision, public.customer_cart, public.customer_cart_line, public.checkout_quote, public.checkout_quote_line, public.order_root, public.order_line, public.order_applied_fact, public.order_timeline_event, public.listing_stock_account, public.stock_commitment_group, public.stock_commitment, public.stock_consumption_ledger, public.stock_overcommitment_exception, public.order_root_outbox_event FROM PUBLIC, zapna_core_runtime",
			"GRANT SELECT,INSERT ON public.commerce_configuration_revision, public.checkout_quote_line, public.order_applied_fact, public.order_timeline_event, public.stock_consumption_ledger, public.stock_overcommitment_exception TO zapna_core_runtime",
			"GRANT SELECT,INSERT,UPDATE ON public.customer_cart, public.checkout_quote, public.order_root, public.order_line, public.listing_stock_account, public.stock_commitment_group, public.stock_commitment, public.order_root_outbox_event TO zapna_core_runtime",
			"GRANT SELECT,INSERT,UPDATE,DELETE ON public.customer_cart_line TO zapna_core_runtime",
			"REVOKE ALL ON public.orderroot_catalog_stock_projection FROM PUBLIC, zapna_core_runtime",
			"GRANT SELECT ON public.orderroot_catalog_stock_projection TO zapna_core_runtime",
			"REVOKE ALL ON FUNCTION public.orderroot_lock_commercial_revision(UUID,UUID,UUID)",
			"FROM PUBLIC, zapna_core_runtime",
			"GRANT EXECUTE ON FUNCTION public.orderroot_lock_commercial_revision(UUID,UUID,UUID) TO zapna_core_runtime",
		} {
			requireMigrationFragment(t, migration, fragment)
		}
		for _, forbidden := range []string{"GRANT ALL", "ALL TABLES", "ALL SEQUENCES", "ALL FUNCTIONS"} {
			if strings.Contains(migration, forbidden) {
				t.Errorf("migration contains forbidden blanket ACL %q", forbidden)
			}
		}
	})

	t.Run("forced_rls", func(t *testing.T) {
		requireMigrationFragment(t, migration, "ALTER TABLE %I ENABLE ROW LEVEL SECURITY")
		requireMigrationFragment(t, migration, "ALTER TABLE %I FORCE ROW LEVEL SECURITY")
		requireMigrationFragment(t, migration, "current_setting(''app.tenant_id'',true)")
		for _, table := range orderRootTables {
			requireMigrationFragment(t, migration, "'"+table+"'")
		}
	})

	t.Run("commercial_money_and_outbox", func(t *testing.T) {
		for _, fragment := range []string{
			"minimum_order_subtotal_paise BIGINT NOT NULL", "delivery_fee_paise BIGINT NOT NULL",
			"free_delivery_subtotal_threshold_paise BIGINT NOT NULL", "quantity_whole_packs BIGINT NOT NULL",
			"payload BYTEA NOT NULL", "payload_sha256 TEXT GENERATED ALWAYS AS (encode(sha256(payload),'hex')) STORED",
			"orderroot.payment_initiation.authorize.v1", "orderroot.picking_task.cancel.v1", "orderroot.completion.emit.v1",
		} {
			requireMigrationFragment(t, migration, fragment)
		}
	})

	t.Run("expand_only_down", func(t *testing.T) {
		requireMigrationFragment(t, migration, "-- +goose Down -- +goose StatementBegin DO $$ BEGIN RAISE EXCEPTION 'V2-068 order-root schema is expand-only; use a reviewed forward repair'; END $$; -- +goose StatementEnd")
	})
}

func TestSchemaIntegrationDuplicateCartUsesRealDigest(t *testing.T) {
	source := readOrderRootTestSource(t, "schema_integration_test.go")
	legacyDigest := sha256.New().Sum(nil)
	if len(legacyDigest) != sha256.Size {
		t.Fatalf("sha256.New().Sum(nil) length = %d, want %d", len(legacyDigest), sha256.Size)
	}
	if strings.Contains(source, "sha256.New().Sum(nil)") {
		t.Fatalf("duplicate-cart fixture uses ambiguous sha256.New().Sum(nil); require explicit sha256.Sum256 and the customer_cart_one_active_idx assertion")
	}
	for _, fragment := range []string{
		"duplicateCartDigest := sha256.Sum256(nil)",
		`expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "customer_cart_one_active_idx"`,
		"fixture.customerID, duplicateCartDigest[:]",
	} {
		if !strings.Contains(source, fragment) {
			t.Errorf("schema integration duplicate-cart case missing %q", fragment)
		}
	}
}

func readOrderRootMigration(t *testing.T) string {
	t.Helper()
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate migration contract test")
	}
	path := filepath.Join(filepath.Dir(currentFile), "..", "..", "migrations", orderRootMigrationName)
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", orderRootMigrationName, err)
	}
	return strings.Join(strings.Fields(string(contents)), " ")
}

func readOrderRootTestSource(t *testing.T, name string) string {
	t.Helper()
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate orderroot contract test")
	}
	contents, err := os.ReadFile(filepath.Join(filepath.Dir(currentFile), name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(contents)
}

func requireMigrationFragment(t *testing.T, migration, fragment string) {
	t.Helper()
	fragment = strings.Join(strings.Fields(fragment), " ")
	if !strings.Contains(migration, fragment) {
		t.Errorf("%s missing %q", orderRootMigrationName, fragment)
	}
}
