package authstepup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegistrySeedMigrationsContainExactCanonicalRows(t *testing.T) {
	body := readRegistryMigration(t)
	for _, row := range expectedV2026BaseStepUpRegistryRows() {
		assertRegistrySeedContainsRow(t, body, row)
	}

	allBodies := readAllRegistryMigrations(t)
	for _, row := range expectedStepUpRegistryRows() {
		assertRegistrySeedContainsRow(t, allBodies, row)
	}
}

func assertRegistrySeedContainsRow(t *testing.T, body string, row StepUpAction) {
	t.Helper()
	for _, value := range []string{
		row.ActionKey,
		row.OwnerSpecID,
		row.Capability,
		string(row.ProofPolicy),
		string(row.TargetBinding),
		string(row.TwoPersonPolicy),
		row.RoutePatterns[0],
		row.AuditEvent,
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

func TestRegistrySeedMigrationExcludesBlockedActions(t *testing.T) {
	body := readAllRegistryMigrations(t)
	for _, blocked := range blockedStepUpActionKeys() {
		if strings.Contains(body, "'"+blocked+"'") {
			t.Fatalf("blocked action %q appears in active registry seed", blocked)
		}
	}
	if strings.Contains(strings.ToLower(body), "phonepe") {
		t.Fatalf("registry seed must not contain legacy PhonePe action naming")
	}
}

func readAllRegistryMigrations(t *testing.T) string {
	t.Helper()
	directory := filepath.Join("..", "..", "migrations")
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatalf("read registry migration directory: %v", err)
	}
	var bodies strings.Builder
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		body, err := os.ReadFile(filepath.Join(directory, entry.Name()))
		if err != nil {
			t.Fatalf("read registry migration %s: %v", entry.Name(), err)
		}
		if strings.Contains(string(body), "INSERT INTO auth_step_up_action") {
			bodies.Write(body)
		}
	}
	return bodies.String()
}

func readRegistryMigration(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "migrations", "202606290053_v2_026_auth_step_up_hardening.sql"))
	if err != nil {
		t.Fatalf("read registry migration: %v", err)
	}
	return string(body)
}
