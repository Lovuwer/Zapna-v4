package api

import (
	"os"
	"path/filepath"
	"regexp"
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
	for _, migration := range migrations {
		body, readErr := os.ReadFile(migration)
		if readErr != nil {
			t.Fatalf("read migration %s: %v", filepath.Base(migration), readErr)
		}
		source.Write(body)
		source.WriteByte('\n')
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
}
