package catalogimport

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestImportRunPrimaryStateGraph(t *testing.T) {
	path := []ImportRunState{
		ImportRunCreated,
		ImportRunValidating,
		ImportRunPreviewReady,
		ImportRunReviewInProgress,
		ImportRunApproved,
		ImportRunApplying,
		ImportRunApplied,
	}
	for index := 0; index < len(path)-1; index++ {
		if !CanTransitionImportRun(path[index], path[index+1]) {
			t.Fatalf("primary transition %s -> %s rejected", path[index], path[index+1])
		}
	}
}

func TestImportRunExceptionStateGraph(t *testing.T) {
	allowed := [][2]ImportRunState{
		{ImportRunValidating, ImportRunValidationFailed},
		{ImportRunValidationFailed, ImportRunValidating},
		{ImportRunApproved, ImportRunApprovalRevoked},
		{ImportRunApprovalRevoked, ImportRunReviewInProgress},
		{ImportRunApplying, ImportRunApplyFailed},
		{ImportRunApplying, ImportRunRepairRequired},
		{ImportRunApplyFailed, ImportRunRepairRequired},
		{ImportRunRepairRequired, ImportRunApplying},
		{ImportRunCreated, ImportRunCancelled},
		{ImportRunPreviewReady, ImportRunCancelled},
		{ImportRunReviewInProgress, ImportRunSuperseded},
		{ImportRunApproved, ImportRunSuperseded},
	}
	for _, transition := range allowed {
		if !CanTransitionImportRun(transition[0], transition[1]) {
			t.Errorf("exception transition %s -> %s rejected", transition[0], transition[1])
		}
	}

	for _, state := range ImportRunStates() {
		if !state.Valid() {
			t.Errorf("declared state %q is not valid", state)
		}
	}
	for _, state := range []ImportRunState{
		ImportRunApplied,
		ImportRunCancelled,
		ImportRunSuperseded,
	} {
		for _, target := range ImportRunStates() {
			if CanTransitionImportRun(state, target) {
				t.Errorf("terminal transition %s -> %s accepted", state, target)
			}
		}
	}
	for _, transition := range [][2]ImportRunState{
		{ImportRunCreated, ImportRunApplied},
		{ImportRunPreviewReady, ImportRunApplying},
		{ImportRunReviewInProgress, ImportRunApplied},
		{ImportRunState("unknown"), ImportRunCreated},
		{ImportRunCreated, ImportRunState("unknown")},
	} {
		if CanTransitionImportRun(transition[0], transition[1]) {
			t.Errorf("illegal transition %s -> %s accepted", transition[0], transition[1])
		}
	}
}

func TestRowDecisionsAreClosed(t *testing.T) {
	for _, decision := range RowDecisions() {
		if !decision.Valid() {
			t.Errorf("declared decision %q is not valid", decision)
		}
	}
	if RowDecision("approve").Valid() {
		t.Fatal("unknown row decision accepted")
	}
}

func TestApplyCoordinateNormalizesUUIDsAndBindsApprovalHashes(t *testing.T) {
	input := ApplyCoordinate{
		TenantID:             "AAAAAAAA-AAAA-4AAA-8AAA-AAAAAAAAAAAA",
		StoreID:              "BBBBBBBB-BBBB-4BBB-8BBB-BBBBBBBBBBBB",
		OutletID:             "CCCCCCCC-CCCC-4CCC-8CCC-CCCCCCCCCCCC",
		ImportRunID:          "DDDDDDDD-DDDD-4DDD-8DDD-DDDDDDDDDDDD",
		ApplyLedgerID:        "EEEEEEEE-EEEE-4EEE-8EEE-EEEEEEEEEEEE",
		ImportRunVersion:     7,
		PreviewHash:          testDigest("1"),
		ApprovedRowsHash:     testDigest("2"),
		ApprovalEvidenceHash: testDigest("3"),
	}

	got, err := input.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	if got.TenantID != strings.ToLower(input.TenantID) ||
		got.StoreID != strings.ToLower(input.StoreID) ||
		got.OutletID != strings.ToLower(input.OutletID) ||
		got.ImportRunID != strings.ToLower(input.ImportRunID) ||
		got.ApplyLedgerID != strings.ToLower(input.ApplyLedgerID) {
		t.Fatalf("UUIDs were not canonicalized: %#v", got)
	}
	if got.PreviewHash != input.PreviewHash ||
		got.ApprovedRowsHash != input.ApprovedRowsHash ||
		got.ApprovalEvidenceHash != input.ApprovalEvidenceHash {
		t.Fatalf("approval hashes drifted during normalization: %#v", got)
	}

	invalid := input
	invalid.ImportRunVersion = 0
	if _, err := invalid.Normalize(); !errors.Is(err, ErrInvalidDomainValue) {
		t.Fatalf("zero version error = %v, want ErrInvalidDomainValue", err)
	}
	invalid = input
	invalid.PreviewHash = "SHA256:" + strings.Repeat("a", 64)
	if _, err := invalid.Normalize(); !errors.Is(err, ErrInvalidDomainValue) {
		t.Fatalf("non-canonical digest error = %v, want ErrInvalidDomainValue", err)
	}
}

func TestCatalogImportProductionFilesRemainPureAndFloatFree(t *testing.T) {
	pureDomainFiles := []string{
		"doc.go",
		"guards.go",
		"preview.go",
		"problems.go",
		"provenance.go",
		"sealed_result.go",
		"types.go",
	}
	const expectedPureDomainFileCount = 7
	if len(pureDomainFiles) != expectedPureDomainFileCount {
		t.Fatalf("pure-domain allowlist has %d files, want explicit count %d", len(pureDomainFiles), expectedPureDomainFileCount)
	}
	for _, filename := range pureDomainFiles {
		if strings.ContainsAny(filename, "*?[]") || !strings.HasSuffix(filename, ".go") {
			t.Fatalf("pure-domain allowlist entry %q is not an explicit Go filename", filename)
		}
		file, err := parser.ParseFile(token.NewFileSet(), filename, nil, 0)
		if err != nil {
			t.Fatalf("parse pure-domain file %q: %v", filename, err)
		}
		for _, imported := range file.Imports {
			path := strings.Trim(imported.Path.Value, `"`)
			for _, forbidden := range []string{
				"database/sql",
				"net/http",
				"internal/db",
				"internal/httpserver",
				"internal/orderroot",
			} {
				if strings.Contains(path, forbidden) {
					t.Errorf("%s imports forbidden runtime dependency %q", filename, path)
				}
			}
		}
		ast.Inspect(file, func(node ast.Node) bool {
			identifier, ok := node.(*ast.Ident)
			if ok && (identifier.Name == "float32" || identifier.Name == "float64") {
				t.Errorf("%s contains forbidden floating-point type %q", filename, identifier.Name)
			}
			return true
		})
	}
}

func testDigest(token string) string {
	return "sha256:" + strings.Repeat(token, 64)
}
