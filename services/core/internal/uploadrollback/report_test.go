package uploadrollback

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestWriteReportExclusiveUsesBoundedExactSchemaAndRefusesOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rollback-drill-report.json")
	report := newReport(strings.Repeat("a", 64), time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC))
	for index := range report.Checks {
		report.Checks[index].OK = true
	}
	report.FinishedAt = report.StartedAt.Add(time.Second)
	finishReport(&report)
	if err := WriteReportExclusive(path, report); err != nil {
		t.Fatal(err)
	}
	if err := WriteReportExclusive(path, report); err == nil {
		t.Fatal("second write unexpectedly overwrote the report")
	}
	if err := WriteReportExclusive(filepath.Join(t.TempDir(), "other.json"), report); err == nil {
		t.Fatal("wrong report basename unexpectedly accepted")
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(decoded))
	for key := range decoded {
		got = append(got, key)
	}
	want := []string{"checks", "failed_rule_ids", "finished_at", "ok", "schema_version", "stack_run_proof_sha256", "started_at"}
	sortStrings(got)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("keys = %v, want %v", got, want)
	}
	if strings.Contains(string(body), "password") || strings.Contains(string(body), drillTenantID) {
		t.Fatal("report contains disallowed operational data")
	}
}

func sortStrings(values []string) {
	for index := 1; index < len(values); index++ {
		for cursor := index; cursor > 0 && values[cursor] < values[cursor-1]; cursor-- {
			values[cursor], values[cursor-1] = values[cursor-1], values[cursor]
		}
	}
}
