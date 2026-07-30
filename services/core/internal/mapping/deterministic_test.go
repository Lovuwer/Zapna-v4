package mapping

import (
	"reflect"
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
	dictionary := importparser.DefaultHeaderDictionary()
	columns := []ColumnSample{
		{SourceRef: "column:2", Header: dictionary.Resolve("Rate")},
		{SourceRef: "column:1", Header: dictionary.Resolve("Name")},
		{SourceRef: "column:3", Header: dictionary.Resolve("MRP")},
	}
	stockInput, err := newDeterministicInput(trustedSample(importparser.ImportKindStockSheet), columns)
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

	freshInput, err := newDeterministicInput(trustedSample(importparser.ImportKindFreshProduceSheet), columns)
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
	dictionary := importparser.DefaultHeaderDictionary()
	if _, err := newDeterministicInput(
		trustedSample(importparser.ImportKind("forged")),
		[]ColumnSample{{SourceRef: "column:1", Header: dictionary.Resolve("Name")}},
	); err == nil {
		t.Fatal("forged import kind accepted")
	}
	input, err := newDeterministicInput(
		trustedSample(importparser.ImportKindStockSheet),
		[]ColumnSample{
			{SourceRef: "column:1", Header: dictionary.Resolve("Name")},
			{SourceRef: "column:1", Header: dictionary.Resolve("Rate")},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DeterministicSuggestions(input); err == nil {
		t.Fatal("duplicate source ref accepted")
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
	}
}
