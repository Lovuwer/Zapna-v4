package orderroot

import (
	"os"
	"strings"
	"testing"
)

func TestOrderWindowBookingRuntimeGrantSupportsAdmissionAndFulfilment(t *testing.T) {
	migration, err := os.ReadFile(
		"../../migrations/202608150039_v2_068_order_window_booking_runtime_grant.sql",
	)
	if err != nil {
		t.Fatalf("read order booking runtime grant migration: %v", err)
	}
	sql := string(migration)
	if !strings.Contains(
		sql,
		"GRANT SELECT, INSERT, UPDATE\n  ON TABLE public.fulfilment_window_booking\n  TO zapna_core_runtime",
	) {
		t.Fatal("order booking runtime grant is incomplete")
	}
	for _, forbidden := range []string{
		"GRANT ALL",
		"TO PUBLIC",
		"DISABLE ROW LEVEL SECURITY",
		"NO FORCE ROW LEVEL SECURITY",
	} {
		if strings.Contains(sql, forbidden) {
			t.Fatalf("order booking runtime grant contains %q", forbidden)
		}
	}
}
