package authstepup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegistrySeedMigrationContainsExactV2026Rows(t *testing.T) {
	body := readRegistryMigration(t)
	for _, row := range expectedStepUpRegistryRows() {
		for _, value := range []string{
			row.ActionKey,
			row.OwnerSpecID,
			row.Capability,
			string(row.ProofPolicy),
			string(row.TargetBinding),
			string(row.TwoPersonPolicy),
			row.RoutePatterns[0],
			string(EventAuthStepUpDenied),
			"'shadow'",
		} {
			if !strings.Contains(body, value) {
				t.Fatalf("migration seed for %s missing %q", row.ActionKey, value)
			}
		}
		if !strings.Contains(body, "'"+row.ActionKey+"'") {
			t.Fatalf("migration seed missing quoted action key %s", row.ActionKey)
		}
	}
}

func TestRegistrySeedMigrationExcludesBlockedActions(t *testing.T) {
	body := readRegistryMigration(t)
	for _, blocked := range blockedStepUpActionKeys() {
		if strings.Contains(body, "'"+blocked+"'") {
			t.Fatalf("blocked action %q appears in active registry seed", blocked)
		}
	}
	if strings.Contains(strings.ToLower(body), "phonepe") {
		t.Fatalf("registry seed must not contain legacy PhonePe action naming")
	}
}

func readRegistryMigration(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "migrations", "202606290053_v2_026_auth_step_up_hardening.sql"))
	if err != nil {
		t.Fatalf("read registry migration: %v", err)
	}
	return string(body)
}
