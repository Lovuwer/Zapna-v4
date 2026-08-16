package api

import (
	"reflect"
	"testing"
)

func TestSafeValidationMetaAllowsOnlyClosedDiagnostics(t *testing.T) {
	t.Parallel()

	if got, want := SafeValidationMeta(ValidationDiagnostic{
		Field:      "expected_version",
		ReasonCode: "must_be_positive",
	}), map[string]any{
		"field":       "expected_version",
		"reason_code": "must_be_positive",
	}; !reflect.DeepEqual(got, want) {
		t.Fatalf("safe diagnostic = %#v, want %#v", got, want)
	}

	private := "+917012345678 workbook row secret"
	got := SafeValidationMeta(ValidationDiagnostic{Field: private, ReasonCode: private})
	want := map[string]any{"field": "request", "reason_code": "invalid"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unknown diagnostic = %#v, want %#v", got, want)
	}
}

func TestNewValidationProblemPreservesStableProblemCode(t *testing.T) {
	t.Parallel()

	problem := NewValidationProblem("request-safe-validation", ValidationDiagnostic{
		Field:      "phone_e164",
		ReasonCode: "required",
	})
	if problem.Code != "request.validation_failed" || problem.Status != 400 {
		t.Fatalf("problem = %#v", problem)
	}
	if !reflect.DeepEqual(problem.Meta, map[string]any{
		"field":       "phone_e164",
		"reason_code": "required",
	}) {
		t.Fatalf("problem meta = %#v", problem.Meta)
	}
}

func TestSafeValidationMetaFromMapDropsUnrelatedFacts(t *testing.T) {
	t.Parallel()

	got := SafeValidationMetaFromMap(map[string]any{
		"field":       "otp_code",
		"reason_code": "required",
		"raw_value":   "123456",
	})
	want := map[string]any{"field": "otp_code", "reason_code": "required"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("mapped meta = %#v, want %#v", got, want)
	}
}
