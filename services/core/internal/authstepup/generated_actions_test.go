package authstepup

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGeneratedActionsMatchCanonicalRegistryRows(t *testing.T) {
	rows := expectedStepUpRegistryRows()
	keys := GeneratedStepUpActionKeys()
	if got, want := len(keys), len(rows); got != want {
		t.Fatalf("generated action count = %d, want %d", got, want)
	}
	if !slices.IsSorted(keys) {
		t.Fatalf("GeneratedStepUpActionKeys() must return a stable sorted list: %#v", keys)
	}

	for _, expected := range rows {
		got, ok := GeneratedStepUpActions[expected.ActionKey]
		if !ok {
			t.Fatalf("generated action %q missing", expected.ActionKey)
		}
		if got.ActionKey != expected.ActionKey ||
			got.OwnerSpecID != expected.OwnerSpecID ||
			got.Capability != expected.Capability ||
			got.ProofPolicy != expected.ProofPolicy ||
			got.TTLSeconds != expected.TTLSeconds ||
			got.TargetBinding != expected.TargetBinding ||
			got.TwoPersonPolicy != expected.TwoPersonPolicy ||
			got.AuditEvent != expected.AuditEvent ||
			got.RegistryVersion != expected.RegistryVersion {
			t.Fatalf("generated action %q scalar metadata drifted: got %#v want %#v", expected.ActionKey, got, expected)
		}
		if !reflect.DeepEqual(got.AllowedActorTypes, expected.AllowedActorTypes) {
			t.Fatalf("generated action %q actors = %#v, want %#v", expected.ActionKey, got.AllowedActorTypes, expected.AllowedActorTypes)
		}
		if !reflect.DeepEqual(got.RoutePatterns, expected.RoutePatterns) {
			t.Fatalf("generated action %q routes = %#v, want %#v", expected.ActionKey, got.RoutePatterns, expected.RoutePatterns)
		}
	}
}

func TestGeneratedActionsPreserveV2026BaseMigrationAsSubset(t *testing.T) {
	baseRows := parseGeneratedActionMigrationFile(t, filepath.Join("..", "..", "migrations", "202606290053_v2_026_auth_step_up_hardening.sql"))
	wantRows := expectedV2026BaseStepUpRegistryRows()
	if got, want := len(baseRows), len(wantRows); got != want {
		t.Fatalf("V2-026 base migration action count = %d, want %d", got, want)
	}
	for _, expected := range wantRows {
		actual, ok := baseRows[expected.ActionKey]
		if !ok {
			t.Fatalf("V2-026 base migration action %q missing", expected.ActionKey)
		}
		assertGeneratedActionRow(t, "V2-026 base migration", GeneratedStepUpActionMetadata{
			ActionKey:         expected.ActionKey,
			OwnerSpecID:       expected.OwnerSpecID,
			Capability:        expected.Capability,
			AllowedActorTypes: expected.AllowedActorTypes,
			ProofPolicy:       expected.ProofPolicy,
			TTLSeconds:        expected.TTLSeconds,
			TargetBinding:     expected.TargetBinding,
			TwoPersonPolicy:   expected.TwoPersonPolicy,
			RoutePatterns:     expected.RoutePatterns,
			AuditEvent:        expected.AuditEvent,
			RegistryVersion:   expected.RegistryVersion,
		}, actual)
	}
}

func TestGeneratedActionsMatchRegistrySpecAndMigrationSeed(t *testing.T) {
	specRows := parseGeneratedActionMarkdownRows(t)
	migrationRows := parseGeneratedActionMigrationRows(t)

	if got, want := sortedGeneratedActionKeys(specRows), GeneratedStepUpActionKeys(); !reflect.DeepEqual(got, want) {
		t.Fatalf("generated action keys differ from specs/_step_up_action_registry.md:\ngot  %#v\nwant %#v", got, want)
	}
	if got, want := sortedGeneratedActionKeys(migrationRows), GeneratedStepUpActionKeys(); !reflect.DeepEqual(got, want) {
		t.Fatalf("generated action keys differ from auth_step_up_action migration seed:\ngot  %#v\nwant %#v", got, want)
	}

	for actionKey, fromSpec := range specRows {
		generated := GeneratedStepUpActions[actionKey]
		assertGeneratedActionRow(t, "Markdown registry", generated, fromSpec)
		assertGeneratedActionRow(t, "migration seed", generated, migrationRows[actionKey])
	}
}

func TestGeneratedActionsDoNotPublishBlockedCandidates(t *testing.T) {
	for _, blocked := range blockedStepUpActionKeys() {
		if _, ok := GeneratedStepUpActions[blocked]; ok {
			t.Fatalf("blocked action key %q must not be exported as generated metadata", blocked)
		}
	}
}

type parsedGeneratedActionRow struct {
	ActionKey         string
	OwnerSpecID       string
	Capability        string
	AllowedActorTypes []ActorType
	ProofPolicy       ProofPolicy
	TTLSeconds        int
	TargetBinding     TargetBinding
	TwoPersonPolicy   TwoPersonPolicy
	RoutePatterns     []string
	AuditEvent        string
	RegistryVersion   int
}

func assertGeneratedActionRow(t *testing.T, source string, got GeneratedStepUpActionMetadata, want parsedGeneratedActionRow) {
	t.Helper()
	if got.ActionKey != want.ActionKey ||
		got.OwnerSpecID != want.OwnerSpecID ||
		got.Capability != want.Capability ||
		got.ProofPolicy != want.ProofPolicy ||
		got.TTLSeconds != want.TTLSeconds ||
		got.TargetBinding != want.TargetBinding ||
		got.TwoPersonPolicy != want.TwoPersonPolicy ||
		got.AuditEvent != want.AuditEvent ||
		got.RegistryVersion != want.RegistryVersion {
		t.Fatalf("%s row %q drifted: got %#v want %#v", source, want.ActionKey, got, want)
	}
	if !reflect.DeepEqual(got.AllowedActorTypes, want.AllowedActorTypes) {
		t.Fatalf("%s row %q actors = %#v, want %#v", source, want.ActionKey, got.AllowedActorTypes, want.AllowedActorTypes)
	}
	if !reflect.DeepEqual(got.RoutePatterns, want.RoutePatterns) {
		t.Fatalf("%s row %q route patterns = %#v, want %#v", source, want.ActionKey, got.RoutePatterns, want.RoutePatterns)
	}
}

func sortedGeneratedActionKeys(rows map[string]parsedGeneratedActionRow) []string {
	keys := make([]string, 0, len(rows))
	for key := range rows {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func parseGeneratedActionMarkdownRows(t *testing.T) map[string]parsedGeneratedActionRow {
	t.Helper()
	path := filepath.Join("..", "..", "..", "..", "specs", "_step_up_action_registry.md")
	text := readGeneratedActionFixture(t, path)
	rows := map[string]parsedGeneratedActionRow{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "## Blocked Candidate Actions" {
			break
		}
		if !strings.HasPrefix(line, "| `") {
			continue
		}
		cells := markdownCells(line)
		if len(cells) != 10 {
			t.Fatalf("registry Markdown row has %d cells, want 10: %s", len(cells), line)
		}
		key := trimBackticks(cells[0])
		rows[key] = parsedGeneratedActionRow{
			ActionKey:         key,
			OwnerSpecID:       cells[1],
			Capability:        trimBackticks(cells[2]),
			AllowedActorTypes: parseActorTypes(cells[3]),
			ProofPolicy:       ProofPolicy(trimBackticks(cells[4])),
			TTLSeconds:        mustAtoi(t, cells[5]),
			TargetBinding:     TargetBinding(cells[6]),
			TwoPersonPolicy:   TwoPersonPolicy(trimBackticks(cells[7])),
			RoutePatterns:     parseMarkdownRoutePatterns(cells[8]),
			AuditEvent:        trimBackticks(cells[9]),
			RegistryVersion:   1,
		}
	}
	return rows
}

func parseGeneratedActionMigrationRows(t *testing.T) map[string]parsedGeneratedActionRow {
	t.Helper()
	directory := filepath.Join("..", "..", "migrations")
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatalf("read %s: %v", directory, err)
	}
	rows := map[string]parsedGeneratedActionRow{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		path := filepath.Join(directory, entry.Name())
		text := readGeneratedActionFixture(t, path)
		if !strings.Contains(text, "INSERT INTO auth_step_up_action") {
			continue
		}
		for actionKey, row := range parseGeneratedActionMigrationText(t, path, text) {
			if _, exists := rows[actionKey]; exists {
				t.Fatalf("auth_step_up_action %q is seeded by more than one migration", actionKey)
			}
			rows[actionKey] = row
		}
	}
	return rows
}

func parseGeneratedActionMigrationFile(t *testing.T, path string) map[string]parsedGeneratedActionRow {
	t.Helper()
	return parseGeneratedActionMigrationText(t, path, readGeneratedActionFixture(t, path))
}

func parseGeneratedActionMigrationText(t *testing.T, path string, text string) map[string]parsedGeneratedActionRow {
	t.Helper()
	rowPattern := regexp.MustCompile(`(?s)\(\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*ARRAY\[(.*?)\]::TEXT\[\]\s*,\s*'([^']+)'\s*,\s*([0-9]+)\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*ARRAY\[(.*?)\]::TEXT\[\]\s*,\s*'([^']+)'\s*,\s*false\s*,\s*'shadow'\s*,\s*([0-9]+)\s*\)`)
	rows := map[string]parsedGeneratedActionRow{}
	for _, match := range rowPattern.FindAllStringSubmatch(text, -1) {
		if _, exists := rows[match[1]]; exists {
			t.Fatalf("%s seeds auth_step_up_action %q more than once", path, match[1])
		}
		rows[match[1]] = parsedGeneratedActionRow{
			ActionKey:         match[1],
			OwnerSpecID:       match[2],
			Capability:        match[3],
			AllowedActorTypes: parseSQLTextArray(match[4]),
			ProofPolicy:       ProofPolicy(match[5]),
			TTLSeconds:        mustAtoi(t, match[6]),
			TargetBinding:     TargetBinding(match[7]),
			TwoPersonPolicy:   TwoPersonPolicy(match[8]),
			RoutePatterns:     parseSQLStringArray(match[9]),
			AuditEvent:        match[10],
			RegistryVersion:   mustAtoi(t, match[11]),
		}
	}
	return rows
}

func readGeneratedActionFixture(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(content)
}

func markdownCells(line string) []string {
	trimmed := strings.Trim(line, "|")
	parts := strings.Split(trimmed, "|")
	cells := make([]string, 0, len(parts))
	for _, part := range parts {
		cells = append(cells, strings.TrimSpace(part))
	}
	return cells
}

func trimBackticks(value string) string {
	return strings.Trim(strings.TrimSpace(value), "`")
}

func parseActorTypes(value string) []ActorType {
	values := strings.Split(value, ",")
	actors := make([]ActorType, 0, len(values))
	for _, item := range values {
		actors = append(actors, ActorType(strings.TrimSpace(item)))
	}
	return actors
}

func parseMarkdownRoutePatterns(value string) []string {
	values := strings.Split(value, ",")
	routes := make([]string, 0, len(values))
	for _, item := range values {
		item = trimBackticks(item)
		if item != "" {
			routes = append(routes, item)
		}
	}
	return routes
}

func parseSQLTextArray(value string) []ActorType {
	parts := parseSQLStringArray(value)
	actors := make([]ActorType, 0, len(parts))
	for _, part := range parts {
		actors = append(actors, ActorType(part))
	}
	return actors
}

func parseSQLStringArray(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		items = append(items, strings.Trim(strings.TrimSpace(part), "'"))
	}
	return items
}

func mustAtoi(t *testing.T, value string) int {
	t.Helper()
	number, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		t.Fatalf("parse integer %q: %v", value, err)
	}
	return number
}
