package orderroot

import (
	"os"
	"strings"
	"testing"
)

const v2068OrderAdmissionMigrationPath = "../../migrations/202608110021_v2_068_cod_order_admission.sql"

func TestV2068CODOrderAdmissionSchema(t *testing.T) {
	migration, err := os.ReadFile(v2068OrderAdmissionMigrationPath)
	if err != nil {
		t.Fatalf("read V2-068 COD admission migration: %v", err)
	}
	sql := string(migration)

	for _, required := range []string{
		"-- +goose Up",
		"CREATE TABLE public.customer_cart",
		"CREATE TABLE public.customer_cart_line",
		"CREATE TABLE public.checkout_quote",
		"CREATE TABLE public.commerce_order",
		"CREATE TABLE public.commerce_order_line",
		"CREATE TABLE public.stock_commitment",
		"CREATE TABLE public.order_status_event",
		"REFERENCES public.listing",
		"REFERENCES public.fulfilment_window_slot",
		"REFERENCES public.commerce_order",
		"payment_method = 'cod'",
		"subtotal_paise >= 0",
		"delivery_fee_paise >= 0",
		"total_paise >= 0",
		"quantity > 0",
		"unit_price_paise >= 0",
		"line_total_paise = unit_price_paise * quantity",
		"state IN ('reserved', 'fulfilled', 'unavailable', 'released')",
		"ALTER TABLE public.customer_cart FORCE ROW LEVEL SECURITY",
		"ALTER TABLE public.customer_cart_line FORCE ROW LEVEL SECURITY",
		"ALTER TABLE public.checkout_quote FORCE ROW LEVEL SECURITY",
		"ALTER TABLE public.commerce_order FORCE ROW LEVEL SECURITY",
		"ALTER TABLE public.commerce_order_line FORCE ROW LEVEL SECURITY",
		"ALTER TABLE public.stock_commitment FORCE ROW LEVEL SECURITY",
		"ALTER TABLE public.order_status_event FORCE ROW LEVEL SECURITY",
		"CREATE POLICY customer_cart_tenant_isolation",
		"CREATE POLICY commerce_order_tenant_isolation",
		"CREATE TRIGGER commerce_order_line_snapshot_immutable",
		"CREATE TRIGGER order_status_event_append_only",
		"CREATE TRIGGER checkout_quote_snapshot_immutable",
		"CREATE TRIGGER stock_commitment_identity_immutable",
		"GRANT SELECT, INSERT, UPDATE ON TABLE public.customer_cart",
		"GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.customer_cart_line",
		"GRANT SELECT, INSERT ON TABLE public.checkout_quote",
		"GRANT SELECT, INSERT, UPDATE ON TABLE public.commerce_order",
		"GRANT SELECT, INSERT, UPDATE ON TABLE public.commerce_order_line",
		"GRANT SELECT, INSERT, UPDATE ON TABLE public.stock_commitment",
		"GRANT SELECT, INSERT ON TABLE public.order_status_event",
		"GRANT SELECT, INSERT ON TABLE public.fulfilment_window_template",
		"GRANT SELECT, INSERT, UPDATE ON TABLE public.fulfilment_window_slot",
		"GRANT SELECT, UPDATE ON TABLE public.stock_snapshot",
		"CREATE FUNCTION public.v2_068_admit_cod_order(",
		"SECURITY INVOKER",
		"p_customer_actor_id IS DISTINCT FROM",
		"FOR UPDATE OF account, snapshot",
		"ORDER BY cart_line.listing_id",
		"listing.primary_image_state <> 'ready'",
		"product.image_upload_id IS NULL",
		"account.available_to_sell < cart_line.quantity",
		"configuration_row.version <> quote_row.commercial_configuration_version",
		"quote_row.window_snapshot IS DISTINCT FROM expected_window_snapshot",
		"INSERT INTO public.commerce_order (",
		"INSERT INTO public.commerce_order_line (",
		"UPDATE public.listing_stock_account AS account",
		"UPDATE public.stock_snapshot AS snapshot",
		"INSERT INTO public.stock_commitment (",
		"UPDATE public.fulfilment_window_slot AS slot",
		"INSERT INTO public.fulfilment_window_booking (",
		"INSERT INTO public.order_status_event (",
		"UPDATE public.customer_cart AS cart",
		"REVOKE ALL ON FUNCTION public.v2_068_admit_cod_order(",
		"GRANT EXECUTE ON FUNCTION public.v2_068_admit_cod_order(",
		"Any rollback or repair requires a new reviewed forward migration",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("V2-068 COD admission migration missing %q", required)
		}
	}

	for _, forbidden := range []string{
		"payment_method IN ('cod',",
		"razorpay",
		"pickup",
		"coupon",
		"discount",
		"DROP TABLE public.customer_cart",
		"DROP TABLE public.checkout_quote",
		"DROP TABLE public.commerce_order",
		"DROP TABLE public.stock_commitment",
	} {
		if strings.Contains(strings.ToLower(sql), strings.ToLower(forbidden)) {
			t.Errorf("V2-068 Phase 1 COD admission migration contains forbidden scope %q", forbidden)
		}
	}
}
