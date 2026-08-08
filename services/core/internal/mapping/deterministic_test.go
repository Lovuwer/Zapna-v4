package mapping

import (
	"reflect"
	"slices"
	"testing"

	"github.com/zapna/core/internal/importparser"
)

func TestTargetInventoryMatchesParserCandidates(t *testing.T) {
	if len(TargetFields()) != len(importparser.CandidateKeys()) {
		t.Fatalf("targets=%d candidates=%d", len(TargetFields()), len(importparser.CandidateKeys()))
	}
	for _, candidate := range importparser.CandidateKeys() {
		target, ok := targetForCandidate(candidate)
		if !ok || !target.Valid() {
			t.Fatalf("candidate %q has no valid target", candidate)
		}
	}
}

func TestProfileKindRequirements(t *testing.T) {
	stock, err := RequirementsFor(importparser.ImportKindStockSheet)
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := RequirementsFor(importparser.ImportKindFreshProduceSheet)
	if err != nil {
		t.Fatal(err)
	}
	if reflect.DeepEqual(stock.Required, fresh.Required) {
		t.Fatal("kind-specific requirements are identical")
	}
	if contains(stock.Required, TargetPackSize) || !contains(fresh.Required, TargetPackSize) {
		t.Fatalf("pack requirement stock=%v fresh=%v", stock.Required, fresh.Required)
	}
	if contains(fresh.Required, TargetMRPPaise) || !contains(fresh.Optional, TargetMRPPaise) {
		t.Fatalf("fresh MRP requirement required=%v optional=%v", fresh.Required, fresh.Optional)
	}
}

func TestDeterministicSuggestionsStableAndKindBound(t *testing.T) {
	stockInput, err := newDeterministicInput(trustedSample(importparser.ImportKindStockSheet))
	if err != nil {
		t.Fatal(err)
	}
	first, err := DeterministicSuggestions(stockInput)
	if err != nil {
		t.Fatal(err)
	}
	second, err := DeterministicSuggestions(stockInput)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("unstable suggestions\nfirst=%#v\nsecond=%#v", first, second)
	}
	for index := 1; index < len(first); index++ {
		if first[index-1].SourceRef > first[index].SourceRef {
			t.Fatalf("unstable order: %#v", first)
		}
	}

	freshInput, err := newDeterministicInput(trustedSample(importparser.ImportKindFreshProduceSheet))
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := DeterministicSuggestions(freshInput)
	if err != nil {
		t.Fatal(err)
	}
	if reflect.DeepEqual(first, fresh) {
		t.Fatal("kind-specific result did not bind import kind")
	}
	var foundFreshMRP bool
	for _, suggestion := range fresh {
		if suggestion.Target == TargetMRPPaise {
			foundFreshMRP = suggestion.ReasonCode == ReasonFreshProduceMRPOptional
		}
	}
	if !foundFreshMRP {
		t.Fatalf("fresh MRP suggestion missing kind-specific reason: %#v", fresh)
	}
}

func TestDeterministicRejectsForgedImportKindAndDuplicateRefs(t *testing.T) {
	if _, err := newDeterministicInput(trustedSample(importparser.ImportKind("forged"))); err == nil {
		t.Fatal("forged import kind accepted")
	}
	sample := trustedSample(importparser.ImportKindStockSheet)
	sample.Rows = append(sample.Rows, sample.Rows[0])
	if _, err := newDeterministicInput(sample); err == nil {
		t.Fatal("duplicate staged row ref accepted")
	}
}

func TestDeterministicAcceptsRowScopedHashesForEquivalentRemovedHeaders(t *testing.T) {
	sample := trustedSample(importparser.ImportKindStockSheet)
	removedHeaderIndex := len(sample.Rows[0].Headers)
	sample.Rows[0].Headers = append(
		sample.Rows[0].Headers,
		importparser.SafeDownstreamValue{
			Name:        "source_header",
			RemovedCode: "empty_removed",
			RemovedHash: sampleRemovedHeaderHash(
				sample.Rows[0].RowHash,
				removedHeaderIndex,
				"empty_removed",
			),
		},
	)
	second := sample.Rows[0]
	second.StagedRowRef = "00000000-0000-4000-8000-000000000134"
	second.RowHash = "sha256:second-row"
	second.Headers = slices.Clone(sample.Rows[0].Headers)
	second.Headers[removedHeaderIndex].RemovedHash = sampleRemovedHeaderHash(
		second.RowHash,
		removedHeaderIndex,
		"empty_removed",
	)
	sample.Rows = append(sample.Rows, second)

	if _, err := newDeterministicInput(sample); err != nil {
		t.Fatalf("equivalent removed headers rejected: %v", err)
	}

	tampered := sample
	tampered.Rows = slices.Clone(sample.Rows)
	tampered.Rows[1].Headers = slices.Clone(sample.Rows[1].Headers)
	tampered.Rows[1].Headers[removedHeaderIndex].RemovedHash = ""
	if _, err := newDeterministicInput(tampered); err == nil {
		t.Fatal("missing row-scoped removal proof accepted")
	}

	drifted := sample
	drifted.Rows = slices.Clone(sample.Rows)
	drifted.Rows[1].Headers = slices.Clone(sample.Rows[1].Headers)
	drifted.Rows[1].Headers[removedHeaderIndex].RemovedCode = "formula_removed"
	drifted.Rows[1].Headers[removedHeaderIndex].RemovedHash = sampleRemovedHeaderHash(
		drifted.Rows[1].RowHash,
		removedHeaderIndex,
		"formula_removed",
	)
	if _, err := newDeterministicInput(drifted); err == nil {
		t.Fatal("removed-header semantic drift accepted")
	}
}

func TestValidationRejectsMissingDuplicateAndUnknownTarget(t *testing.T) {
	valid := []TargetField{TargetDisplayName, TargetSellingPricePaise, TargetStockQuantity}
	if err := ValidateProfile(importparser.ImportKindStockSheet, valid); err != nil {
		t.Fatalf("valid stock profile: %v", err)
	}
	if err := ValidateProfile(importparser.ImportKindStockSheet, valid[:2]); err == nil {
		t.Fatal("missing stock target accepted")
	}
	if err := ValidateProfile(importparser.ImportKindStockSheet, append(valid, TargetDisplayName)); err == nil {
		t.Fatal("duplicate target accepted")
	}
	if err := ValidateProfile(importparser.ImportKindStockSheet, append(valid, TargetField("publish"))); err == nil {
		t.Fatal("unknown target accepted")
	}
}

func TestRunAndProfileTransitionsFailClosed(t *testing.T) {
	if !CanTransitionRun(RunStateCreated, RunStateDeterministicSuggested) ||
		!CanTransitionRun(RunStateDeterministicSuggested, RunStateReviewReady) ||
		!CanTransitionRun(RunStateProviderPending, RunStateReviewReady) {
		t.Fatal("legal run transition rejected")
	}
	for _, transition := range [][2]RunState{
		{RunStateCreated, RunStateReviewReady},
		{RunStateReviewReady, RunStateProviderPending},
		{RunStateFailedProvider, RunStateReviewReady},
	} {
		if CanTransitionRun(transition[0], transition[1]) {
			t.Fatalf("illegal run transition allowed: %v", transition)
		}
	}
	if !CanTransitionProfile(ProfileStateCandidate, ProfileStateApproved) ||
		!CanTransitionProfile(ProfileStateActive, ProfileStateSuperseded) {
		t.Fatal("legal profile transition rejected")
	}
	if CanTransitionProfile(ProfileStateCandidate, ProfileStateActive) ||
		CanTransitionProfile(ProfileStateRevoked, ProfileStateActive) {
		t.Fatal("illegal profile transition allowed")
	}
}

func contains(values []TargetField, wanted TargetField) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func trustedSample(kind importparser.ImportKind) importparser.ParseRunSample {
	return importparser.ParseRunSample{
		ParseRunID: "00000000-0000-4000-8000-000000000035",
		ImportKind: kind, SampleHash: "sha256:sample",
		InputSnapshotHash: "sha256:input",
		Rows: []importparser.ScrubbedSampleRow{{
			StagedRowRef: "00000000-0000-4000-8000-000000000133",
			RowHash:      "sha256:row",
			Headers: []importparser.SafeDownstreamValue{
				{Name: "source_header", Value: "Name"},
				{Name: "source_header", Value: "Rate"},
				{Name: "source_header", Value: "MRP"},
				{Name: "source_header", Value: "Pack"},
				{Name: "source_header", Value: "Unit"},
			},
			Candidates: []importparser.SafeDownstreamValue{
				{Name: string(importparser.CandidateDisplayName), Value: "Tomato"},
				{Name: string(importparser.CandidateCategory), Value: "Vegetables"},
				{Name: string(importparser.CandidatePackSize), Value: "1"},
				{Name: string(importparser.CandidateUnit), Value: "kg"},
			},
			ParserErrorCodes: []string{"ambiguous_price"},
		}},
	}
}
