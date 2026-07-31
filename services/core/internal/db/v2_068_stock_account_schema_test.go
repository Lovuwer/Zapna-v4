package db

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

const v2068StockAccountMigrationPath = "../../migrations/202607300068_v2_068_stock_account_rebase.sql"

func TestV2068StockAccountSchema(t *testing.T) {
	t.Run("forward migration is the focused current-head contract", func(t *testing.T) {
		migration := readV2068StockAccountSource(t, v2068StockAccountMigrationPath)

		for _, required := range []string{
			"CREATE TABLE public.listing_stock_account",
			"CREATE TABLE public.stock_overcommitment_exception",
			"FOREIGN KEY (tenant_id, store_id, outlet_id, listing_id)",
			"REFERENCES public.listing (tenant_id, store_id, outlet_id, listing_id)",
			"ALTER TABLE public.listing_stock_account ENABLE ROW LEVEL SECURITY",
			"ALTER TABLE public.listing_stock_account FORCE ROW LEVEL SECURITY",
			"ALTER TABLE public.stock_overcommitment_exception ENABLE ROW LEVEL SECURITY",
			"ALTER TABLE public.stock_overcommitment_exception FORCE ROW LEVEL SECURITY",
			"CREATE POLICY listing_stock_account_tenant_isolation",
			"CREATE POLICY stock_overcommitment_exception_tenant_isolation",
			"CREATE TRIGGER stock_overcommitment_exception_immutable",
			"BEFORE UPDATE OR DELETE ON public.stock_overcommitment_exception",
			"CREATE TRIGGER stock_snapshot_v2_068_account_coverage",
			"AFTER INSERT ON public.stock_snapshot",
			"SECURITY INVOKER",
			"SET search_path = pg_catalog, public",
			"source_provenance_kind IS NOT NULL",
			"source_provenance_kind IN",
			"source_provenance_hash IS NOT NULL",
			"source_provenance_hash ~ '^sha256:[0-9a-f]{64}$'",
			"source_fact_id IS NOT NULL",
			"source_version IS NOT NULL",
			"online_suppression_reason IS NOT NULL",
			"online_suppression_source_producer IS NOT NULL",
			"online_suppression_source_fact_id IS NOT NULL",
			"fulfilled_consumption_after_source_observed_at",
			"available_to_sell = GREATEST(",
			"imported_on_hand::NUMERIC",
			"version BIGINT NOT NULL DEFAULT 1",
			"GRANT SELECT, INSERT, UPDATE ON TABLE public.listing_stock_account",
			"GRANT SELECT, INSERT ON TABLE public.stock_overcommitment_exception",
			"REVOKE ALL ON FUNCTION public.v2_068_cover_stock_snapshot_insert()",
		} {
			if !strings.Contains(migration, required) {
				t.Errorf("V2-068 migration missing %q", required)
			}
		}

		for _, forbidden := range []string{
			"CREATE TABLE public.customer_cart",
			"CREATE TABLE public.checkout_quote",
			"CREATE TABLE public.order_root",
			"CREATE TABLE public.stock_commitment",
			"CREATE TABLE public.stock_consumption_ledger",
			"commerce_configuration_revision",
			"quantity_available",
			"freshness_at",
			"SECURITY DEFINER",
			"feature_flag",
			"rollout",
			"DROP TABLE public.listing_stock_account",
			"DROP TABLE public.stock_overcommitment_exception",
		} {
			if strings.Contains(migration, forbidden) {
				t.Errorf("V2-068 focused migration contains forbidden authority %q", forbidden)
			}
		}
	})

	t.Run("bounded bootstrap follows the accepted V2-004 authority order", func(t *testing.T) {
		migration := readV2068StockAccountSource(t, v2068StockAccountMigrationPath)
		for _, required := range []string{
			"session_user <> 'zapna_core_migrator'",
			"current_user <> 'zapna_core_owner'",
			"current_setting('transaction_isolation') <> 'read committed'",
			"current_setting('row_security') <> 'on'",
			"current_setting('search_path') <> 'pg_catalog, public, pg_temp'",
			"LOCK TABLE public.stock_snapshot IN SHARE ROW EXCLUSIVE MODE",
			"GRANT SELECT ON TABLE public.stock_snapshot TO zapna_core_migrator",
			"GRANT SELECT, INSERT ON TABLE public.listing_stock_account TO zapna_core_migrator",
			"SET LOCAL ROLE NONE",
			"current_user <> 'zapna_core_migrator'",
			"rolbypassrls",
			"FROM public.stock_snapshot AS snapshot",
			"ORDER BY",
			"SET LOCAL ROLE zapna_core_owner",
			"REVOKE SELECT ON TABLE public.stock_snapshot FROM zapna_core_migrator",
			"REVOKE SELECT, INSERT ON TABLE public.listing_stock_account",
			"V2-068 bounded bootstrap temporary grants remain",
			"V2-068 stock-account bootstrap parity failed",
		} {
			if !strings.Contains(migration, required) {
				t.Errorf("V2-068 bounded bootstrap missing %q", required)
			}
		}

		requireV2068Ordered(t, migration,
			"LOCK TABLE public.stock_snapshot IN SHARE ROW EXCLUSIVE MODE",
			"GRANT SELECT ON TABLE public.stock_snapshot TO zapna_core_migrator",
			"SET LOCAL ROLE NONE",
			"FROM public.stock_snapshot AS snapshot",
			"SET LOCAL ROLE zapna_core_owner",
			"REVOKE SELECT ON TABLE public.stock_snapshot FROM zapna_core_migrator",
			"CREATE FUNCTION public.v2_068_cover_stock_snapshot_insert()",
			"CREATE TRIGGER stock_snapshot_v2_068_account_coverage",
		)
	})

	t.Run("SQLC owns only scoped reads and locks", func(t *testing.T) {
		config := readV2068StockAccountSource(t, "../../sqlc.yaml")
		if !strings.Contains(config, "internal/db/queries/v2_068_stock_account.sql") {
			t.Fatal("services/core/sqlc.yaml must include the V2-068 stock-account query source")
		}

		queries := readV2068StockAccountSource(t, "queries/v2_068_stock_account.sql")
		for _, required := range []string{
			"-- name: GetV2068StockAccount :one",
			"-- name: LockV2068StockAccount :one",
			"-- name: ListV2068StockOvercommitmentExceptions :many",
			"FOR UPDATE",
			"WHERE tenant_id = @tenant_id",
			"AND store_id = @store_id",
			"AND outlet_id = @outlet_id",
			"AND listing_id = @listing_id",
		} {
			if !strings.Contains(queries, required) {
				t.Errorf("V2-068 query source missing %q", required)
			}
		}
		if regexp.MustCompile(`(?i)\b(BEGIN|COMMIT|ROLLBACK)\b`).MatchString(queries) {
			t.Error("V2-068 query source contains transaction authority")
		}
		if strings.Contains(strings.ToLower(queries), "http") {
			t.Error("V2-068 query source contains transport authority")
		}
	})
}

func requireV2068Ordered(t *testing.T, source string, fragments ...string) {
	t.Helper()
	last := -1
	for _, fragment := range fragments {
		index := strings.Index(source, fragment)
		if index < 0 {
			t.Fatalf("V2-068 ordered contract missing %q", fragment)
		}
		if index <= last {
			t.Fatalf("V2-068 ordered contract places %q out of order", fragment)
		}
		last = index
	}
}

func readV2068StockAccountSource(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(content)
}
