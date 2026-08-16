package orderroot

import (
	"os"
	"strings"
	"testing"
)

func TestCustomerCartReplacementAcceptsConfiguredPilotScope(t *testing.T) {
	migration, err := os.ReadFile("../../migrations/202608150038_v2_068_customer_cart_setup_policy.sql")
	if err != nil {
		t.Fatalf("read customer cart setup-policy migration: %v", err)
	}
	sql := string(migration)
	required := []string{
		"CREATE OR REPLACE FUNCTION public.v2_068_replace_customer_cart",
		"SECURITY INVOKER",
		"store.status IN ('setup', 'active')",
		"outlet.status IN ('setup', 'active')",
		"REVOKE ALL ON FUNCTION public.v2_068_replace_customer_cart",
		"TO zapna_core_runtime",
	}
	for _, fragment := range required {
		if !strings.Contains(sql, fragment) {
			t.Fatalf("customer cart setup-policy migration missing %q", fragment)
		}
	}
}
