package api

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/zapna/core/internal/buildinfo"
)

func TestV2050MigrationInventoryCoversEveryExternalRuntimeRoute(t *testing.T) {
	migrations, err := filepath.Glob(filepath.Join("..", "..", "migrations", "*.sql"))
	if err != nil || len(migrations) == 0 {
		t.Fatalf("load migration inventory: paths=%d err=%v", len(migrations), err)
	}
	var source strings.Builder
	var phase1RuntimeSeed string
	for _, migration := range migrations {
		body, readErr := os.ReadFile(migration)
		if readErr != nil {
			t.Fatalf("read migration %s: %v", filepath.Base(migration), readErr)
		}
		source.Write(body)
		source.WriteByte('\n')
		if filepath.Base(migration) == "202608150041_v2_050_phase1_runtime_route_registry.sql" {
			phase1RuntimeSeed = string(body)
		}
	}
	if phase1RuntimeSeed == "" {
		t.Fatal("load Phase 1 runtime route registry migration")
	}

	for _, record := range RuntimeRouteRecords(buildinfo.Info{Service: "core", Version: "test"}) {
		if record.Internal || record.Hidden || record.APIMajor != 1 || !strings.HasPrefix(record.Path, "/v1/") ||
			record.Path == "/v1/version" {
			continue
		}
		pattern := regexp.MustCompile(
			`(?s)\(\s*'[0-9a-f-]{36}'\s*,\s*'[0-9a-f-]{36}'\s*,\s*'` +
				regexp.QuoteMeta(record.Path) +
				`'\s*,\s*'` + regexp.QuoteMeta(record.Method) + `'\s*,`,
		)
		if !pattern.MatchString(source.String()) {
			t.Errorf("route registry migrations do not seed %s %s", record.Method, record.Path)
		}
	}

	assertPhase1RuntimeRouteSeedContracts(t, phase1RuntimeSeed)
}

func assertPhase1RuntimeRouteSeedContracts(t *testing.T, migration string) {
	t.Helper()
	seededRoutes := 0
	for _, record := range RuntimeRouteRecords(buildinfo.Info{Service: "core", Version: "test"}) {
		if record.Internal || record.Hidden || record.APIMajor != 1 || !strings.HasPrefix(record.Path, "/v1/") {
			continue
		}
		routePattern := regexp.MustCompile(
			`(?s)\(\s*'[0-9a-f-]{36}'\s*,\s*'[0-9a-f-]{36}'\s*,\s*'` +
				regexp.QuoteMeta(record.Path) +
				`'\s*,\s*'` + regexp.QuoteMeta(record.Method) + `'\s*,`,
		)
		if !routePattern.MatchString(migration) {
			continue
		}
		seededRoutes++
		idempotencyRequired := record.IdempotencyScope != ""
		contractPattern := regexp.MustCompile(
			`(?s)\(\s*'[0-9a-f-]{36}'\s*,\s*'[0-9a-f-]{36}'\s*,\s*'` +
				regexp.QuoteMeta(record.Path) +
				`'\s*,\s*'` + regexp.QuoteMeta(record.Method) +
				`'\s*,\s*` + strconv.Itoa(record.APIMajor) +
				`\s*,\s*'` + regexp.QuoteMeta(record.SchemaVersion) +
				`'\s*,\s*'` + regexp.QuoteMeta(record.LifecycleStatus) +
				`'\s*,\s*'` + regexp.QuoteMeta(record.AuthClass) +
				`'\s*,\s*` + strconv.FormatBool(idempotencyRequired) +
				`\s*,\s*` + strconv.FormatBool(record.ForceUpgradeAllowed) +
				`\s*,\s*` + strconv.FormatBool(record.KillSwitchAllowed) +
				`\s*,`,
		)
		if !contractPattern.MatchString(migration) {
			t.Errorf(
				"Phase 1 route seed does not match the normalized runtime contract for %s %s (auth=%s idempotency=%t force_upgrade=%t kill_switch=%t)",
				record.Method,
				record.Path,
				record.AuthClass,
				idempotencyRequired,
				record.ForceUpgradeAllowed,
				record.KillSwitchAllowed,
			)
		}
	}
	if seededRoutes != 28 {
		t.Errorf("Phase 1 runtime route seed count = %d, want 28", seededRoutes)
	}
}
