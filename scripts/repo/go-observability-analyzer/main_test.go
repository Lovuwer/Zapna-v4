package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCanonicalRecorderBindingResolution(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []bool
	}{
		{"canonical alias", `obs.RecordUploadMetric("upload_requests_total", labels)`, []bool{true}},
		{"fake module", `fake.RecordUploadMetric("upload_requests_total", labels)`, []bool{false}},
		{"unqualified", `RecordUploadMetric("upload_requests_total", labels)`, []bool{false}},
		{"typed var", `var obs fakeRecorder; obs.RecordUploadMetric("upload_requests_total", labels)`, []bool{false}},
		{"grouped var", `var ( obs fakeRecorder ); obs.RecordUploadMetric("upload_requests_total", labels)`, []bool{false}},
		{"grouped const", `const ( obs = 1 ); obs.RecordUploadMetric("upload_requests_total", labels)`, []bool{false}},
		{"short declaration", `obs := fakeRecorder{}; obs.RecordUploadMetric("upload_requests_total", labels)`, []bool{false}},
		{"nested active", `{ var obs fakeRecorder; obs.RecordUploadMetric("upload_requests_total", labels) }`, []bool{false}},
		{"nested ended", `{ var obs fakeRecorder; _ = obs }; obs.RecordUploadMetric("upload_requests_total", labels)`, []bool{true}},
		{"if initializer lifetime", `if obs := (fakeRecorder{}); ready { obs.RecordUploadMetric("upload_requests_total", labels) }; obs.RecordUploadMetric("upload_requests_total", labels)`, []bool{false, true}},
		{"for initializer lifetime", `for obs := (fakeRecorder{}); ready; stop() { obs.RecordUploadMetric("upload_requests_total", labels) }; obs.RecordUploadMetric("upload_requests_total", labels)`, []bool{false, true}},
		{"switch initializer lifetime", `switch obs := (fakeRecorder{}); value { default: obs.RecordUploadMetric("upload_requests_total", labels) }; obs.RecordUploadMetric("upload_requests_total", labels)`, []bool{false, true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `package fixture
import obs "github.com/zapna/core/internal/observability"
import fake "example.com/fake/observability"
func record(labels map[string]string) { ` + tt.body + ` }
`
			recordings, err := analyzeSource("fixture.go", []byte(source))
			if err != nil {
				t.Fatal(err)
			}
			if len(recordings) != len(tt.want) {
				t.Fatalf("recordings = %d, want %d", len(recordings), len(tt.want))
			}
			for index, want := range tt.want {
				if recordings[index].Canonical != want {
					t.Fatalf("recording %d canonical = %v, want %v", index, recordings[index].Canonical, want)
				}
			}
		})
	}
}

func TestReceiverGroupedParametersAndPackageBindingsShadowImport(t *testing.T) {
	tests := []string{
		`var obs fakeRecorder; func record(labels map[string]string) { obs.RecordUploadMetric("upload_requests_total", labels) }`,
		`func (obs fakeRecorder) record(labels map[string]string) { obs.RecordUploadMetric("upload_requests_total", labels) }`,
		`func record(obs, other fakeRecorder) { obs.RecordUploadMetric("upload_requests_total", labels) }`,
	}
	for _, declaration := range tests {
		source := `package fixture
import obs "github.com/zapna/core/internal/observability"
` + declaration
		recordings, err := analyzeSource("fixture.go", []byte(source))
		if err != nil {
			t.Fatal(err)
		}
		if len(recordings) != 1 || recordings[0].Canonical {
			t.Fatalf("recordings = %#v", recordings)
		}
	}
}

func TestLabelMapEscapeToFunctionMakesRecordingUnresolved(t *testing.T) {
	source := `package fixture
import obs "github.com/zapna/core/internal/observability"
func poison(labels map[string]string) { labels["env"] = "customer-controlled" }
func record() {
	labels := map[string]string{"env": "staging"}
	poison(labels)
	obs.RecordUploadMetric("upload_requests_total", labels)
}`
	recordings, err := analyzeSource("fixture.go", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if len(recordings) != 1 || recordings[0].Resolved {
		t.Fatalf("recordings = %#v", recordings)
	}
}

func TestPackageLabelMapMakesRecordingUnresolved(t *testing.T) {
	source := `package fixture
import obs "github.com/zapna/core/internal/observability"
var labels = map[string]string{"env": "staging"}
func record() { obs.RecordUploadMetric("upload_requests_total", labels) }
`
	recordings, err := analyzeSource("fixture.go", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if len(recordings) != 1 || recordings[0].Resolved {
		t.Fatalf("recordings = %#v", recordings)
	}
}

func TestLabelMapDeclarationMustShareExactEnclosingFunction(t *testing.T) {
	tests := []struct {
		name         string
		declarations string
		wantResolved bool
	}{
		{
			name: "same function local",
			declarations: `func record() {
	labels := map[string]string{"env": "staging"}
	obs.RecordUploadMetric("upload_requests_total", labels)
}`,
			wantResolved: true,
		},
		{
			name: "same closure local",
			declarations: `func record() { func() {
	labels := map[string]string{"env": "staging"}
	obs.RecordUploadMetric("upload_requests_total", labels)
}() }`,
			wantResolved: true,
		},
		{
			name: "captured outer local",
			declarations: `func record() {
	labels := map[string]string{"env": "staging"}
	func() { obs.RecordUploadMetric("upload_requests_total", labels) }()
}`,
			wantResolved: false,
		},
		{
			name: "package initializer call",
			declarations: `var labels = map[string]string{"env": "staging"}
var recorded = obs.RecordUploadMetric("upload_requests_total", labels)`,
			wantResolved: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `package fixture
import obs "github.com/zapna/core/internal/observability"
` + tt.declarations
			recordings, err := analyzeSource("fixture.go", []byte(source))
			if err != nil {
				t.Fatal(err)
			}
			if len(recordings) != 1 || recordings[0].Resolved != tt.wantResolved {
				t.Fatalf("recordings = %#v, want resolved=%v", recordings, tt.wantResolved)
			}
		})
	}
}

func TestCrossFileMutationCannotMakePackageLabelMapLookImmutable(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "services", "core", "internal", "uploads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"telemetry.go": `package uploads
import obs "github.com/zapna/core/internal/observability"
var labels = map[string]string{"env": "staging"}
func record() { obs.RecordUploadMetric("upload_requests_total", labels) }
`,
		"mutation.go": `package uploads
func mutate() { labels["env"] = "customer-controlled" }
`,
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	recordings, err := analyzeRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(recordings) != 1 || recordings[0].Resolved {
		t.Fatalf("recordings = %#v", recordings)
	}
}

func TestLabelMapEscapeMatrixMakesRecordingsUnresolved(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"short alias", `alias := labels; poison(alias)`},
		{"var alias", `var alias = labels; poison(alias)`},
		{"method call", `sink{}.poison(labels)`},
		{"interface call", `var target interface{ poison(map[string]string) }; target.poison(labels)`},
		{"goroutine call", `go poison(labels)`},
		{"deferred call", `defer poison(labels)`},
		{"channel send", `ch := make(chan map[string]string, 1); ch <- labels`},
		{"interface assignment", `var escaped any = labels; _ = escaped`},
		{"aggregate assignment", `escaped := []any{labels}; _ = escaped`},
		{"closure capture", `escaped := func() { poison(labels) }; _ = escaped`},
		{"nested composite index", `poison([]map[string]string{labels}[0])`},
		{"nested keyed selector", `poison(struct{ Labels map[string]string }{Labels: labels}.Labels)`},
		{"nested slice index", `poison([]map[string]string{labels}[:][0])`},
		{"nested star unary", `poison(*(&labels))`},
		{"nested type assertion", `poison(any(labels).(map[string]string))`},
		{"nested function literal", `poison((func() map[string]string { return labels })())`},
		{"nested index list", `poison(first[map[string]string, string](labels))`},
		{"nested keyed map index", `poison(map[string]map[string]string{"nested": labels}["nested"])`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `package fixture
import obs "github.com/zapna/core/internal/observability"
func poison(labels map[string]string) { labels["env"] = "customer-controlled" }
func first[A any, B any](value A) A { return value }
type sink struct{}
func (sink) poison(labels map[string]string) { labels["env"] = "customer-controlled" }
func record() {
	labels := map[string]string{"env": "staging"}
	` + tt.body + `
	obs.RecordUploadMetric("upload_requests_total", labels)
}`
			recordings, err := analyzeSource("fixture.go", []byte(source))
			if err != nil {
				t.Fatal(err)
			}
			if len(recordings) != 1 || recordings[0].Resolved {
				t.Fatalf("recordings = %#v", recordings)
			}
		})
	}
}

func TestReadOnlyLenDoesNotInvalidateLabelMap(t *testing.T) {
	source := `package fixture
import obs "github.com/zapna/core/internal/observability"
func record() {
	labels := map[string]string{"env": "staging"}
	count := len([]map[string]string{labels})
	_ = count
	obs.RecordUploadMetric("upload_requests_total", labels)
}`
	recordings, err := analyzeSource("fixture.go", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if len(recordings) != 1 || !recordings[0].Resolved {
		t.Fatalf("recordings = %#v", recordings)
	}
}

func TestRecorderResultAssignmentDoesNotCountAsEscape(t *testing.T) {
	source := `package fixture
import obs "github.com/zapna/core/internal/observability"
func record() {
	labels := map[string]string{"env": "staging"}
	_ = obs.RecordUploadMetric("upload_requests_total", labels)
}`
	recordings, err := analyzeSource("fixture.go", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if len(recordings) != 1 || !recordings[0].Resolved {
		t.Fatalf("recordings = %#v", recordings)
	}
}

func TestCanonicalRecorderCallIsTheOnlyReusableRecorderSink(t *testing.T) {
	source := `package fixture
import obs "github.com/zapna/core/internal/observability"
func record() {
	labels := map[string]string{"env": "staging"}
	_ = obs.RecordUploadMetric("upload_requests_total", labels)
	_ = obs.RecordUploadMetric("upload_ready_checks_total", labels)
}`
	recordings, err := analyzeSource("fixture.go", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if len(recordings) != 2 || !recordings[0].Resolved || !recordings[1].Resolved {
		t.Fatalf("recordings = %#v", recordings)
	}
}

func TestReturningLabelMapBeforeRecordingMakesRecordingUnresolved(t *testing.T) {
	source := `package fixture
import obs "github.com/zapna/core/internal/observability"
func record(stop bool) map[string]string {
	labels := map[string]string{"env": "staging"}
	if stop { return labels }
	obs.RecordUploadMetric("upload_requests_total", labels)
	return nil
}`
	recordings, err := analyzeSource("fixture.go", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if len(recordings) != 1 || recordings[0].Resolved {
		t.Fatalf("recordings = %#v", recordings)
	}
}

func TestAnalyzeRootUsesDeclaredLinuxAmd64ProductionBuildContext(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "services", "core", "internal", "uploads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, constraint, metric string) {
		t.Helper()
		source := constraint + `package uploads
import obs "github.com/zapna/core/internal/observability"
func record` + metric + `() { obs.RecordUploadMetric("` + metric + `", map[string]string{"env": "staging"}) }
`
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("active.go", "", "upload_requests_total")
	write("ignored.go", "//go:build ignore\n\n", "upload_ready_checks_total")
	write("custom.go", "//go:build v2029custom\n\n", "upload_scan_transitions_total")
	write("integration.go", "//go:build integration\n\n", "upload_emergency_pause_active")
	write("production_linux.go", "", "upload_scan_transitions_total")
	write("production_linux_amd64.go", "", "upload_ready_checks_total")
	write("excluded_windows.go", "", "upload_finalize_rejections_total")
	write("excluded_linux_arm64.go", "", "upload_scanner_up")

	recordings, err := analyzeRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	metrics := map[string]bool{}
	for _, recording := range recordings {
		metrics[recording.Metric] = true
	}
	if len(recordings) != 3 || !metrics["upload_requests_total"] || !metrics["upload_scan_transitions_total"] || !metrics["upload_ready_checks_total"] {
		t.Fatalf("recordings = %#v", recordings)
	}
}
