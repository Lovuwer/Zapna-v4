package catalogimport

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
)

func TestSealedApplyResultRepresentationIsPrivate(t *testing.T) {
	resultType := reflect.TypeOf(SealedApplyResult{})
	for index := 0; index < resultType.NumField(); index++ {
		field := resultType.Field(index)
		if field.IsExported() {
			t.Errorf("SealedApplyResult field %q is exported", field.Name)
		}
	}
}

func TestSealedApplyResultClonesExactBytes(t *testing.T) {
	body := []byte("{\n  \"import_run_id\": \"run-1\",\n  \"applied\": true\n}\n")
	result, err := NewSealedApplyResult(200, body)
	if err != nil {
		t.Fatal(err)
	}
	body[0] = '['
	if got := result.BodyBytes(); !bytes.Equal(got, []byte("{\n  \"import_run_id\": \"run-1\",\n  \"applied\": true\n}\n")) {
		t.Fatalf("constructor did not seal exact bytes: %q", got)
	}
	first := result.BodyBytes()
	first[0] = '['
	if second := result.BodyBytes(); second[0] != '{' {
		t.Fatalf("BodyBytes exposed mutable storage: %q", second)
	}
	if result.StatusCode() != 200 {
		t.Fatalf("StatusCode() = %d, want 200", result.StatusCode())
	}
	clone := result.Clone()
	clone.body[0] = '['
	if result.body[0] != '{' {
		t.Fatal("Clone exposed the original body")
	}
}

func TestSealedApplyResultMatchesV2004ReplayResponseContract(t *testing.T) {
	for _, testCase := range []struct {
		name   string
		status int
		body   []byte
		valid  bool
	}{
		{name: "informational empty", status: 100, valid: true},
		{name: "informational upper bound empty", status: 199, valid: true},
		{name: "ordinary exact bytes", status: 200, body: []byte(`not-json`), valid: true},
		{name: "no content empty", status: 204, valid: true},
		{name: "reset content empty", status: 205, valid: true},
		{name: "ordinary after no-body statuses", status: 206, body: []byte(`x`), valid: true},
		{name: "not modified empty", status: 304, valid: true},
		{name: "redirect after not-modified", status: 305, body: []byte(`x`), valid: true},
		{name: "upper bound", status: 599, body: []byte(`x`), valid: true},
		{name: "status below range", status: 99, body: []byte(`x`)},
		{name: "status above range", status: 600, body: []byte(`x`)},
		{name: "informational body forbidden", status: 100, body: []byte(`x`)},
		{name: "informational upper bound body forbidden", status: 199, body: []byte(`x`)},
		{name: "ordinary body required", status: 200},
		{name: "no content body forbidden", status: 204, body: []byte(`x`)},
		{name: "reset content body forbidden", status: 205, body: []byte(`x`)},
		{name: "not modified body forbidden", status: 304, body: []byte(`x`)},
		{name: "redirect body required", status: 305},
		{name: "upper bound body required", status: 599},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			result, err := NewSealedApplyResult(testCase.status, testCase.body)
			if testCase.valid {
				if err != nil {
					t.Fatalf("NewSealedApplyResult(%d, %q) error = %v", testCase.status, testCase.body, err)
				}
				if result.StatusCode() != testCase.status || !bytes.Equal(result.BodyBytes(), testCase.body) {
					t.Fatalf("sealed result = (%d, %q), want (%d, %q)", result.StatusCode(), result.BodyBytes(), testCase.status, testCase.body)
				}
				return
			}
			if !errors.Is(err, ErrInvalidSealedResult) {
				t.Fatalf("NewSealedApplyResult(%d, %q) error = %v, want ErrInvalidSealedResult", testCase.status, testCase.body, err)
			}
		})
	}
}
