package authstepup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOTPVerifiedHandoffRefreshMigrationGrantsOnlyMutableColumns(t *testing.T) {
	migrationPath := filepath.Join(
		"..",
		"..",
		"migrations",
		"202608150040_v2_026_otp_verified_handoff_refresh_grant.sql",
	)
	body, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatal(err)
	}
	sql := strings.Join(strings.Fields(string(body)), " ")
	required := []string{
		"REVOKE UPDATE ON TABLE public.auth_otp_verified_handoff FROM PUBLIC, zapna_core_runtime;",
		"GRANT UPDATE ( session_id, assurance_level, risk_level, verified_at, expires_at ) ON TABLE public.auth_otp_verified_handoff TO zapna_core_runtime;",
	}
	for _, fragment := range required {
		if !strings.Contains(sql, fragment) {
			t.Fatalf("migration missing exact runtime refresh authority %q", fragment)
		}
	}
	if strings.Contains(sql, "GRANT UPDATE ON TABLE public.auth_otp_verified_handoff") {
		t.Fatal("migration grants broad table UPDATE instead of the exact refresh columns")
	}
}
