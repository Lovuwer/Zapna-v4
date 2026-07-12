package main

import "testing"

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
