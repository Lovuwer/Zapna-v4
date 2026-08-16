package db

import (
	"os"
	"strings"
	"testing"
)

const v2068StockAccountMigrationPath = "../../migrations/202607300068_v2_068_stock_account_rebase.sql"

func TestV2068StockAccountSchema(t *testing.T) {
	migration := readV2068StockAccountSource(t, v2068StockAccountMigrationPath)

	for _, required := range []string{
		"CREATE TABLE public.listing_stock_account",
		"CREATE TABLE public.stock_overcommitment_exception",
		"ALTER TABLE public.listing_stock_account FORCE ROW LEVEL SECURITY",
		"ALTER TABLE public.stock_overcommitment_exception FORCE ROW LEVEL SECURITY",
		"CREATE POLICY listing_stock_account_tenant_isolation",
		"CREATE POLICY stock_overcommitment_exception_tenant_isolation",
		"CREATE TRIGGER stock_overcommitment_exception_immutable",
		"CREATE TRIGGER stock_snapshot_v2_068_account_coverage",
		"SECURITY INVOKER",
		"SET search_path = pg_catalog, public",
		"LOCK TABLE public.stock_snapshot IN SHARE ROW EXCLUSIVE MODE",
		"current_setting('transaction_isolation') <> 'read committed'",
		"SET LOCAL ROLE NONE",
		"SET LOCAL ROLE zapna_core_owner",
		"source_provenance_kind IN",
		"source_provenance_hash ~ '^sha256:[0-9a-f]{64}$'",
		"available_to_sell <= imported_on_hand",
		"fulfilled_consumption_after_source_observed_at",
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
		"quantity_available::",
		"freshness_at AS source_observed_at",
	} {
		if strings.Contains(migration, forbidden) {
			t.Errorf("V2-068 focused migration contains forbidden stale authority %q", forbidden)
		}
	}
}

func TestV2068StockAccountQueriesAreGeneratedInputs(t *testing.T) {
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
	for _, forbidden := range []string{"BEGIN", "COMMIT", "ROLLBACK", "http"} {
		if strings.Contains(strings.ToUpper(queries), strings.ToUpper(forbidden)) {
			t.Errorf("V2-068 query source contains transaction/transport authority %q", forbidden)
		}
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
