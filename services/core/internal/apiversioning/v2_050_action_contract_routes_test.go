package apiversioning

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const v2050ActionContractRouteMigration = "202608020041_v2_050_operator_import_action_contract_routes.sql"

func TestV2050ActionContractRouteMigrationIsAdditiveAndExact(t *testing.T) {
	migrationPath := filepath.Join("..", "..", "migrations", v2050ActionContractRouteMigration)
	body, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("read V2-050 action-contract migration: %v", err)
	}
	sql := string(body)
	for _, required := range []string{
		"00000000-0000-0000-0000-000000050320",
		"00000000-0000-0000-0000-000000050321",
		"'/v1/mapping/profiles/{mapping_profile_id}'",
		"'/v1/catalog-import/runs/{import_run_id}/rows/{staged_row_id}/action-coordinate'",
		"'bearer', false, false, false",
		"ON CONFLICT (route_pattern, method, api_major) DO UPDATE",
		"-- +goose Down",
	} {
		if !strings.Contains(sql, required) {
			t.Fatalf("V2-050 action-contract migration missing %q", required)
		}
	}
	if strings.Contains(sql, "DELETE FROM api_route_version") || strings.Contains(sql, "DROP TABLE") {
		t.Fatal("V2-050 action-contract migration must remain additive")
	}

	allMigrations, err := filepath.Glob(filepath.Join("..", "..", "migrations", "*.sql"))
	if err != nil {
		t.Fatalf("glob migrations: %v", err)
	}
	for _, routeID := range []string{
		"00000000-0000-0000-0000-000000050320",
		"00000000-0000-0000-0000-000000050321",
	} {
		count := 0
		for _, candidate := range allMigrations {
			candidateBody, readErr := os.ReadFile(candidate)
			if readErr != nil {
				t.Fatalf("read migration %s: %v", candidate, readErr)
			}
			count += strings.Count(string(candidateBody), routeID)
		}
		if count != 1 {
			t.Fatalf("route ID %s appears %d times across migrations, want exactly once", routeID, count)
		}
	}
}
