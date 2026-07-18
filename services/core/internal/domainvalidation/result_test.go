package domainvalidation

import (
	"errors"
	"reflect"
	"testing"
)

type testCode string

func (code testCode) Error() string { return string(code) }

const testInvalid testCode = "test.invalid"

func TestResultProvidesTypedBoundedIssuesWithoutInputEcho(t *testing.T) {
	result := Problem(testInvalid, "display_filename", "invalid_utf8")
	if result.OK() {
		t.Fatal("problem result reported OK")
	}
	want := []Issue[testCode]{{
		ProblemCode: testInvalid,
		Field:       "display_filename",
		ReasonCode:  "invalid_utf8",
	}}
	if !reflect.DeepEqual(result.Issues, want) {
		t.Fatalf("issues = %#v, want %#v", result.Issues, want)
	}
	if got := result.Issues[0].Error(); got != "test.invalid field=display_filename reason=invalid_utf8" {
		t.Fatalf("Issue.Error() = %q", got)
	}
	if !errors.Is(result.Issues[0], testInvalid) {
		t.Fatal("typed issue did not match its problem code")
	}
	if !OK[testCode]().OK() {
		t.Fatal("OK result did not report success")
	}
}

func TestProblemNormalizesBlankDiagnosticDimensions(t *testing.T) {
	result := Problem(testInvalid, "  ", "  ")
	if got := result.Issues[0].Error(); got != "test.invalid" {
		t.Fatalf("Issue.Error() = %q, want bounded code only", got)
	}
}
