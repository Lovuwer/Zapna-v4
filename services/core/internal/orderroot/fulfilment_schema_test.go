package orderroot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV2003FulfilmentMigrationOwnsOnePersistedLifecycle(t *testing.T) {
	t.Parallel()
	path := filepath.Join("..", "..", "migrations", "202608110024_v2_003_cod_fulfilment.sql")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	sql := string(body)
	for _, required := range []string{
		"CREATE TABLE public.picking_task",
		"CREATE TABLE public.delivery_task",
		"CREATE FUNCTION public.v2_003_apply_fulfilment_action",
		"'line_unavailable'",
		"active_unfulfilled_commitments",
		"fulfilled_consumption_after_source_observed_at",
		"cod_collected_paise",
		"FORCE ROW LEVEL SECURITY",
		"GRANT EXECUTE ON FUNCTION public.v2_003_apply_fulfilment_action",
	} {
		if !strings.Contains(sql, required) {
			t.Fatalf("migration missing %q", required)
		}
	}
	for _, forbidden := range []string{
		"proof_photo",
		"delivery_otp",
		"substitution",
		"route_optimization",
	} {
		if strings.Contains(strings.ToLower(sql), forbidden) {
			t.Fatalf("migration includes deferred surface %q", forbidden)
		}
	}
}
