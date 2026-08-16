package orderroot

import (
	"os"
	"strings"
	"testing"
)

func TestCheckoutWindowSnapshotUsesPostgresCanonicalJSON(t *testing.T) {
	source, err := os.ReadFile("checkout_postgres.go")
	if err != nil {
		t.Fatalf("read checkout repository: %v", err)
	}
	sql := string(source)
	for _, required := range []string{
		"pg_catalog.jsonb_build_object(",
		"'slot_id', $1::uuid",
		"'starts_at', $2::timestamptz",
		"'ends_at', $3::timestamptz",
		"'version', $4::bigint",
	} {
		if !strings.Contains(sql, required) {
			t.Fatalf("checkout window snapshot is missing %q", required)
		}
	}
	if strings.Contains(sql, "json.Marshal(map[string]any{") {
		t.Fatal("checkout window snapshot must not use Go timestamp serialization")
	}
}
