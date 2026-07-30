package catalogimport

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestProblemCodesMatchSpecification(t *testing.T) {
	want := []ProblemCode{
		ProblemParseRunNotStaged,
		ProblemMappingProfileRequired,
		ProblemValidationFailed,
		ProblemPriceAboveMRP,
		ProblemMissingRequiredField,
		ProblemDuplicateIdentity,
		ProblemUnsafeImage,
		ProblemPreviewStale,
		ProblemApprovalRequired,
		ProblemApplyFailed,
		ProblemStockObservationTimeRequired,
		ProblemStockRebaseConflict,
		ProblemFeatureDisabled,
	}
	if got := ProblemCodes(); !reflect.DeepEqual(got, want) {
		t.Fatalf("ProblemCodes() = %#v, want %#v", got, want)
	}
	got := ProblemCodes()
	got[0] = "mutated"
	if ProblemCodes()[0] != ProblemParseRunNotStaged {
		t.Fatal("ProblemCodes exposed mutable package state")
	}
}

func TestProblemSafeFactsAreClosedAndPIISafe(t *testing.T) {
	problem, err := NewProblem(
		ProblemStockObservationTimeRequired,
		ProblemFieldSourceObservation,
		ProblemReasonObservationRequired,
	)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"field":  string(ProblemFieldSourceObservation),
		"reason": string(ProblemReasonObservationRequired),
	}
	if got := problem.SafeFacts(); !reflect.DeepEqual(got, want) {
		t.Fatalf("SafeFacts() = %#v, want %#v", got, want)
	}
	got := problem.SafeFacts()
	got["raw_source"] = "customer@example.test"
	if reflect.DeepEqual(problem.SafeFacts(), got) {
		t.Fatal("SafeFacts exposed mutable package state")
	}
	for _, forbidden := range []string{
		"customer@example.test",
		"11111111-1111-4111-8111-111111111111",
		"operator-actor-42",
		"source-row-reference",
	} {
		if strings.Contains(problem.Error(), forbidden) {
			t.Fatalf("problem error leaked forbidden value %q", forbidden)
		}
		for key, value := range problem.SafeFacts() {
			if strings.Contains(key, forbidden) || strings.Contains(value, forbidden) {
				t.Fatalf("safe fact leaked forbidden value %q", forbidden)
			}
		}
	}
	if !errors.Is(problem, ProblemStockObservationTimeRequired) {
		t.Fatalf("problem does not unwrap to code: %v", problem)
	}
}

func TestProblemRejectsOpenEndedMetadata(t *testing.T) {
	for _, input := range []struct {
		code   ProblemCode
		field  ProblemField
		reason ProblemReason
	}{
		{code: "catalog_import.raw_row", field: ProblemFieldRow, reason: ProblemReasonValidationFailed},
		{code: ProblemValidationFailed, field: "customer_phone", reason: ProblemReasonValidationFailed},
		{code: ProblemValidationFailed, field: ProblemFieldRow, reason: "raw_source_value"},
	} {
		if _, err := NewProblem(input.code, input.field, input.reason); !errors.Is(err, ErrInvalidProblem) {
			t.Errorf("NewProblem(%q, %q, %q) error = %v, want ErrInvalidProblem", input.code, input.field, input.reason, err)
		}
	}
}
