package catalogimport

import (
	"context"
	"errors"
	"testing"

	coredb "github.com/zapna/core/internal/db"
)

func unitDecisionObservation() DecisionObservation {
	return DecisionObservation{
		Kind: ObservationKindSourceField, SourceReference: "column:stock_observed_at",
		OriginalValue: "2026-07-30T09:15:00+05:30", Timezone: "Asia/Kolkata",
		Precision:    ObservationPrecisionSecond,
		EvidenceHash: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	}
}

func TestDecisionObservationClaimBindsCanonicalFields(t *testing.T) {
	base := DecisionObservation{
		Kind: ObservationKindSourceField, SourceReference: "column:stock_observed_at",
		OriginalValue: "2026-07-30T09:15:00+05:30", Timezone: "Asia/Kolkata",
		Precision:    ObservationPrecisionSecond,
		EvidenceHash: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	}
	canonical, err := base.canonicalBytes()
	if err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*DecisionObservation){
		"kind":             func(value *DecisionObservation) { value.Kind = ObservationKindSourceExportMetadata },
		"source reference": func(value *DecisionObservation) { value.SourceReference = "column:inventory_date" },
		"original value":   func(value *DecisionObservation) { value.OriginalValue = "2026-07-30T09:16:00+05:30" },
		"timezone":         func(value *DecisionObservation) { value.Timezone = "UTC" },
		"precision":        func(value *DecisionObservation) { value.Precision = ObservationPrecisionMinute },
		"evidence hash": func(value *DecisionObservation) {
			value.EvidenceHash = "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
		},
		"attester": func(value *DecisionObservation) { value.AttestedByActorID = "77777777-7777-4777-8777-777777777777" },
	} {
		t.Run(name, func(t *testing.T) {
			value := base
			mutate(&value)
			changed, err := value.canonicalBytes()
			if err != nil {
				t.Fatal(err)
			}
			if string(changed) == string(canonical) {
				t.Fatal("observation claim mutation did not change canonical bytes")
			}
		})
	}
}

func TestDecisionObservationRejectedForExcludedDecision(t *testing.T) {
	claim := unitDecisionObservation()
	for _, decision := range []RowDecision{DecisionHold, DecisionReject} {
		t.Run(string(decision), func(t *testing.T) {
			store := &recordingWorkflowStore{}
			service := NewService(store, StaticGuards{ValidateEnabled: true}, allowingRouteAuthorizer{})
			_, err := service.Decide(context.Background(), validScope(), DecisionCommand{
				ImportRunID: "44444444-4444-4444-8444-444444444444", StagedRowID: "66666666-6666-4666-8666-666666666666",
				ExpectedRunVersion: 2, ExpectedRowVersion: 1, Decision: decision,
				IdempotencyKey: "decision-observation-excluded-" + string(decision), Observation: &claim,
			})
			if !errors.Is(err, ErrInvalidDomainValue) {
				t.Fatalf("error=%v, want invalid domain value", err)
			}
			if store.decision.ImportRunID != "" {
				t.Fatal("repository called for excluded observation claim")
			}
		})
	}
}

func TestDecisionObservationIsPassedWithoutServerReceipt(t *testing.T) {
	claim := unitDecisionObservation()
	store := &recordingWorkflowStore{}
	service := NewService(store, StaticGuards{ValidateEnabled: true}, allowingRouteAuthorizer{})
	_, err := service.Decide(context.Background(), validScope(), DecisionCommand{
		ImportRunID: "44444444-4444-4444-8444-444444444444", StagedRowID: "66666666-6666-4666-8666-666666666666",
		ExpectedRunVersion: 2, ExpectedRowVersion: 1, Decision: DecisionAccept,
		IdempotencyKey: "decision-observation-accept-1", Observation: &claim,
	})
	if err != nil {
		t.Fatal(err)
	}
	if store.decision.Observation == nil || store.decision.Observation.EvidenceHash != claim.EvidenceHash {
		t.Fatalf("observation claim not passed to repository: %#v", store.decision.Observation)
	}
}

func TestApplyBindingSetRunVersionUsesApprovalEvidenceVersion(t *testing.T) {
	const approvalEvidenceVersion int64 = 6
	bindingVersion, err := applyBindingSetRunVersion(approvalEvidenceVersion)
	if err != nil {
		t.Fatal(err)
	}
	if bindingVersion != 5 {
		t.Fatalf("binding version=%d, want 5", bindingVersion)
	}
	scope := validScope()
	importRunID := "44444444-4444-4444-8444-444444444444"
	frozen, err := ComputeCatalogIdentityBindingSetHash(scope, importRunID, bindingVersion, []CatalogIdentityBinding{})
	if err != nil {
		t.Fatal(err)
	}
	for _, currentRunVersion := range []uint64{6, 7, 8} {
		stillFrozen, hashErr := ComputeCatalogIdentityBindingSetHash(scope, importRunID, bindingVersion, []CatalogIdentityBinding{})
		if hashErr != nil {
			t.Fatal(hashErr)
		}
		if stillFrozen != frozen {
			t.Fatalf("current run version %d changed frozen identity hash", currentRunVersion)
		}
		if currentRunVersion != bindingVersion {
			currentHash, hashErr := ComputeCatalogIdentityBindingSetHash(scope, importRunID, currentRunVersion, []CatalogIdentityBinding{})
			if hashErr != nil {
				t.Fatal(hashErr)
			}
			if currentHash == frozen {
				t.Fatalf("current run version %d unexpectedly matched frozen hash", currentRunVersion)
			}
		}
	}
}

func TestApplyBindingSetRunVersionRejectsMissingOrUnderflowEvidence(t *testing.T) {
	for _, evidenceVersion := range []int64{-1, 0, 1} {
		t.Run(string(rune('0'+evidenceVersion+1)), func(t *testing.T) {
			if _, err := applyBindingSetRunVersion(evidenceVersion); err == nil {
				t.Fatalf("evidence version %d unexpectedly accepted", evidenceVersion)
			}
		})
	}
}

func TestApplyApprovedDecisionRowMatchesSeparatesSourceAndApprovedHashes(t *testing.T) {
	decisionID, err := postgresUUID("77777777-7777-4777-8777-777777777777")
	if err != nil {
		t.Fatal(err)
	}
	stagedRowID, err := postgresUUID("88888888-8888-4888-8888-888888888888")
	if err != nil {
		t.Fatal(err)
	}
	row := coredb.ListCatalogImportApprovedRowsRow{
		DecisionID: decisionID, StagedRowID: stagedRowID, Decision: string(DecisionAccept),
		RowVersion: 4, RowHash: testDigest("source-coordinate"),
	}
	binding := coredb.ListCatalogIdentityBindingsForRunRow{
		DecisionID: decisionID, StagedRowID: stagedRowID, DecisionVersion: 4,
		ApprovedRowHash: testDigest("approved-candidate"),
	}
	if !applyApprovedDecisionRowMatches(row, binding) {
		t.Fatal("distinct source and approved hashes should not invalidate matching coordinates")
	}
	binding.DecisionVersion++
	if applyApprovedDecisionRowMatches(row, binding) {
		t.Fatal("decision version drift was accepted")
	}
	malformed := identityBindingTestFixture()
	malformed.ApprovedRowHash = "not-a-sha256-digest"
	if err := ValidateCatalogIdentityBinding(identityBindingTestScope(), malformed); err == nil {
		t.Fatal("malformed approved binding hash was accepted")
	}
}
