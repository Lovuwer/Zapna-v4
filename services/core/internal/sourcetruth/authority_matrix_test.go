package sourcetruth

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type authorityMatrixFixture struct {
	SchemaVersion string                `json:"schema_version"`
	StoreID       string                `json:"store_id"`
	OutletID      string                `json:"outlet_id"`
	Cases         []authorityMatrixCase `json:"cases"`
}

type authorityMatrixCase struct {
	Name              string            `json:"name"`
	SourceSpec        SourceSpec        `json:"source_spec"`
	CurrentState      AuthorityState    `json:"current_state"`
	ProposedAction    string            `json:"proposed_action"`
	SafeRef           string            `json:"safe_ref"`
	RequestContext    map[string]string `json:"request_context"`
	WantResult        CheckResultKind   `json:"want_result"`
	WantGuardrailCode GuardrailCode     `json:"want_guardrail_code"`
}

func TestAuthorityMatrix(t *testing.T) {
	matrix := loadAuthorityMatrixFixture(t)
	if matrix.SchemaVersion != "v2-032.authority-matrix.v1" {
		t.Fatalf("schema_version = %q, want v2-032.authority-matrix.v1", matrix.SchemaVersion)
	}
	if matrix.StoreID == "" || matrix.OutletID == "" {
		t.Fatal("authority matrix must declare store_id and outlet_id")
	}
	if len(matrix.Cases) == 0 {
		t.Fatal("authority matrix must include at least one case")
	}

	coveredGuardrailCodes := map[GuardrailCode]bool{}
	for _, matrixCase := range matrix.Cases {
		t.Run(matrixCase.Name, func(t *testing.T) {
			result, err := EvaluateCheck(CheckRequest{
				StoreID:        matrix.StoreID,
				OutletID:       matrix.OutletID,
				SourceSpec:     matrixCase.SourceSpec,
				CurrentState:   matrixCase.CurrentState,
				ProposedAction: matrixCase.ProposedAction,
				SafeRef:        matrixCase.SafeRef,
				RequestContext: matrixCase.RequestContext,
			})
			if err != nil {
				t.Fatalf("EvaluateCheck returned error: %v", err)
			}
			if result.Result != matrixCase.WantResult {
				t.Fatalf("result = %q, want %q; response = %#v", result.Result, matrixCase.WantResult, result)
			}
			if result.GuardrailCode != matrixCase.WantGuardrailCode {
				t.Fatalf("guardrail_code = %q, want %q; response = %#v", result.GuardrailCode, matrixCase.WantGuardrailCode, result)
			}
			if result.SafeRef != matrixCase.SafeRef {
				t.Fatalf("safe_ref = %q, want %q", result.SafeRef, matrixCase.SafeRef)
			}
			if result.EvidenceRef != "" {
				t.Fatalf("evidence_ref = %q, want empty for pure matrix policy evaluation", result.EvidenceRef)
			}
		})
		coveredGuardrailCodes[matrixCase.WantGuardrailCode] = true
	}

	for _, code := range GuardrailCodes() {
		if !coveredGuardrailCodes[code] {
			t.Fatalf("authority matrix does not cover stable guardrail code %q", code)
		}
	}
}

func loadAuthorityMatrixFixture(t *testing.T) authorityMatrixFixture {
	t.Helper()

	path := filepath.Join("fixtures", "authority_matrix.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	var matrix authorityMatrixFixture
	if err := json.Unmarshal(data, &matrix); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return matrix
}
