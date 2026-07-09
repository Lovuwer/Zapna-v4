package pagination

import (
	"errors"
	"testing"
	"time"
)

func TestCursorRoundTripAndTenantMismatch(t *testing.T) {
	secret := []byte("test-secret")
	payload := CursorPayload{
		OperationID:  "listOrders",
		TenantHash:   "tenant-hash-a",
		FilterHash:   FilterHash(map[string]string{"state": "open"}),
		SortTuple:    []string{"created_at", "id"},
		LastRowTuple: []string{"2026-01-01T00:00:00Z", "order-1"},
		IssuedAtUnix: time.Now().Unix(),
	}
	token, err := EncodeCursor(payload, secret)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeCursor(token, secret, "listOrders", "tenant-hash-b", payload.FilterHash, time.Hour, time.Now()); !errors.Is(err, ErrCursorInvalid) {
		t.Fatalf("expected tenant mismatch to fail, got %v", err)
	}
	if _, err := DecodeCursor(token, secret, "listOrders", payload.TenantHash, payload.FilterHash, time.Hour, time.Now()); err != nil {
		t.Fatalf("expected cursor decode, got %v", err)
	}
}

func TestValidateSortRequiresAllowlistAndIDTiebreaker(t *testing.T) {
	sort, err := ValidateSort([]string{"created_at"}, []SortField{{Name: "created_at", Indexed: true}, {Name: "id", Indexed: true, ImmutableTie: true}})
	if err != nil {
		t.Fatal(err)
	}
	if sort[len(sort)-1] != "id" {
		t.Fatalf("expected id tiebreaker, got %#v", sort)
	}
	if _, err := ValidateSort([]string{"unindexed"}, []SortField{{Name: "id", Indexed: true, ImmutableTie: true}}); !errors.Is(err, ErrSortNotAllowed) {
		t.Fatalf("expected sort not allowed, got %v", err)
	}
}

func TestNormalizeLimitDefaultsAndCaps(t *testing.T) {
	if got := NormalizeLimit(0, 25, 100); got != 25 {
		t.Fatalf("expected default limit, got %d", got)
	}
	if got := NormalizeLimit(250, 25, 100); got != 100 {
		t.Fatalf("expected capped limit, got %d", got)
	}
	if got := NormalizeLimit(250, 25, 200); got != 200 {
		t.Fatalf("expected caller-supplied max limit, got %d", got)
	}
}
