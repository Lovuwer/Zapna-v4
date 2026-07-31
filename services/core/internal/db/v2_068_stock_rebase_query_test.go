package db

import (
	"regexp"
	"strings"
	"testing"
)

func TestV2068StockAccountQuery(t *testing.T) {
	source := readV2068StockAccountSource(t, "queries/v2_068_stock_account.sql")
	for _, required := range []string{
		"-- name: LockV2068StockSnapshot :one",
		"-- name: LockV2068StockAccount :one",
		"-- name: UpdateV2068StockAccountRebase :one",
		"-- name: UpdateV2068StockProjection :one",
		"-- name: InsertV2068StockOvercommitmentException :one",
		"-- name: GetV2068StockOvercommitmentExceptionBySource :one",
		"-- name: VerifyV2068StockRebaseResult :one",
		"AND version = @expected_version::bigint",
		"AND active_unfulfilled_commitments = @preserved_active_unfulfilled_commitments::bigint",
		"@preserved_fulfilled_consumption_after_source_observed_at::bigint",
		"ON CONFLICT (",
		") DO NOTHING",
		"true AS exact_match",
		"AS exact_match",
	} {
		if !strings.Contains(source, required) {
			t.Errorf("V2-068 rebase query source missing %q", required)
		}
	}
}

func TestV2068StockLockOrder(t *testing.T) {
	source := readV2068StockAccountSource(t, "queries/v2_068_stock_account.sql")
	snapshot := strings.Index(source, "-- name: LockV2068StockSnapshot :one")
	account := strings.Index(source, "-- name: LockV2068StockAccount :one")
	if snapshot < 0 || account < 0 {
		t.Fatal("V2-068 lock query inventory is incomplete")
	}
	for _, query := range []string{"LockV2068StockSnapshot", "LockV2068StockAccount"} {
		block := regexp.MustCompile(`(?s)-- name: ` + query + ` :one.*?FOR UPDATE;`).FindString(source)
		if block == "" {
			t.Fatalf("%s is not an exact row lock", query)
		}
		for _, scope := range []string{
			"tenant_id = @tenant_id",
			"store_id = @store_id",
			"outlet_id = @outlet_id",
			"listing_id = @listing_id",
		} {
			if !strings.Contains(block, scope) {
				t.Errorf("%s missing scope predicate %q", query, scope)
			}
		}
	}
}

func TestV2068StockRebaseRollback(t *testing.T) {
	source := readV2068StockAccountSource(t, "queries/v2_068_stock_account.sql")
	if regexp.MustCompile(`(?i)\b(BEGIN|COMMIT|ROLLBACK|SAVEPOINT)\b`).MatchString(source) {
		t.Fatal("V2-068 transaction-bound query seam contains transaction ownership")
	}
	if strings.Contains(strings.ToLower(source), "http") {
		t.Fatal("V2-068 transaction-bound query seam contains transport authority")
	}
}
