package catalogimport

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

const (
	actionRunID    = "11111111-1111-4111-8111-111111111111"
	actionLedgerID = "22222222-2222-4222-8222-222222222222"
	actionReceipt  = "33333333-3333-4333-8333-333333333333"
)

func actionCoordinateDetail(state ImportRunState, version uint64) ImportRunDetail {
	return ImportRunDetail{ImportRunID: actionRunID, State: state, Version: version, PreviewHash: validHash(), ApprovedDecisionSetHash: validHash(), IdentityBindingSetHash: validHash()}
}

func actionCoordinateFactsBase(state string, runVersion, ledgerVersion uint64) actionCoordinateFacts {
	previewHash, decisionHash, catalogRowsHash := validHash(), validHash(), validHash()
	evidenceHash, provenanceHash, identityHash := validHash(), validHash(), validHash()
	count := int32(2)
	approvedAt := time.Date(2026, time.July, 1, 10, 0, 0, 0, time.UTC)
	identityVersion := int16(1)
	return actionCoordinateFacts{
		ImportRunID: actionRunID, ImportRunVersion: runVersion,
		RunPreviewHash: previewHash, RunApprovedDecisionSetHash: decisionHash, RunProvenanceHash: provenanceHash, RunIdentityBindingSetHash: identityHash, RunApprovedByActorID: "approver", RunApprovedAt: &approvedAt,
		SelectedEvidenceCount: 1, SelectedApplyLedgerCount: 1,
		ApprovedEvidenceRef: "approval:operator-1", ApprovalEvidenceHash: evidenceHash, CatalogPublishRowsHash: catalogRowsHash,
		EvidenceImportRunVersion: runVersion, EvidencePreviewHash: previewHash, EvidenceDecisionSetHash: decisionHash, EvidenceProvenanceHash: provenanceHash, EvidenceIdentityBindingSetHash: identityHash, EvidenceApprovedByActorID: "approver", EvidenceApprovedAt: &approvedAt, EvidenceIdentityContractVersion: &identityVersion, EvidenceApplyLedgerID: actionLedgerID,
		ApplyLedgerID: actionLedgerID, ApplyImportRunID: actionRunID, ApplyImportRunVersion: runVersion, ApplyState: state, ApplyLedgerVersion: ledgerVersion, AttemptFenceDigest: validHash(), ApprovedPreviewHash: previewHash, ApprovedDecisionSetHash: decisionHash, ApprovedProvenanceHash: provenanceHash, ApprovedRowCount: &count, ApprovedIdentityBindingSetHash: identityHash, ApplyIdentityContractVersion: &identityVersion, ApplyApprovedByActorID: "approver", ApplyAppliedByActorID: catalogApplyServiceActorID,
	}
}

func TestDecodeCatalogImportActionCoordinatesApplyMatrix(t *testing.T) {
	tests := []struct {
		name    string
		state   ImportRunState
		facts   actionCoordinateFacts
		wantErr bool
		fence   bool
	}{
		{name: "approved", state: ImportRunApproved, facts: actionCoordinateFactsBase(string(ApplyStatePending), 3, 1)},
		{name: "applying resume", state: ImportRunApplying, facts: func() actionCoordinateFacts {
			facts := actionCoordinateFactsBase(string(ApplyStatePending), 3, 2)
			facts.ImportRunVersion = 4
			facts.AttemptFenceDigest = validHash()
			return facts
		}(), fence: true},
		{name: "approved requires same ledger version", state: ImportRunApproved, facts: func() actionCoordinateFacts {
			facts := actionCoordinateFactsBase(string(ApplyStatePending), 2, 1)
			facts.ImportRunVersion = 3
			return facts
		}(), wantErr: true},
		{name: "applying requires current fence", state: ImportRunApplying, facts: func() actionCoordinateFacts {
			facts := actionCoordinateFactsBase(string(ApplyStatePending), 3, 2)
			facts.ImportRunVersion = 4
			facts.AttemptFenceDigest = ""
			return facts
		}(), wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			version := test.facts.ImportRunVersion
			if test.state == ImportRunApplying {
				version = 4
			}
			coordinates, err := decodeCatalogImportActionCoordinates(actionCoordinateDetail(test.state, version), test.facts)
			if test.wantErr {
				if !errors.Is(err, ErrImportRunStateCorrupt) {
					t.Fatalf("error = %v, want state corruption", err)
				}
				return
			}
			if err != nil || coordinates == nil || coordinates.Apply == nil || coordinates.Repair != nil {
				t.Fatalf("coordinates = %#v, err = %v", coordinates, err)
			}
			if (coordinates.Apply.ExpectedAttemptFenceDigest != "") != test.fence {
				t.Fatalf("fence presence = %q, want %v", coordinates.Apply.ExpectedAttemptFenceDigest, test.fence)
			}
			if err := coordinates.ValidActionCoordinates(); err != nil {
				t.Fatalf("valid coordinates: %v", err)
			}
			body, err := json.Marshal(coordinates)
			if err != nil {
				t.Fatal(err)
			}
			for _, forbidden := range []string{"idempotency", "actor", "response_body", "authorization"} {
				if string(body) != "" && containsFold(string(body), forbidden) {
					t.Fatalf("public coordinates contain forbidden %q: %s", forbidden, body)
				}
			}
		})
	}
}

func TestDecodeCatalogImportActionCoordinatesRepairClassifications(t *testing.T) {
	rollback := actionCoordinateFactsBase(string(ApplyStateFailed), 3, 4)
	coordinates, err := decodeCatalogImportActionCoordinates(actionCoordinateDetail(ImportRunApplyFailed, 3), rollback)
	if err != nil || coordinates == nil || coordinates.Repair == nil || coordinates.Repair.Classification != actionCoordinateClassificationRollback {
		t.Fatalf("rollback coordinates = %#v, err = %v", coordinates, err)
	}
	if err := coordinates.ValidActionCoordinates(); err != nil {
		t.Fatalf("rollback validity: %v", err)
	}

	noReceiptRepairRequired := actionCoordinateFactsBase(string(ApplyStateRepairRequired), 3, 5)
	coordinates, err = decodeCatalogImportActionCoordinates(actionCoordinateDetail(ImportRunRepairRequired, 3), noReceiptRepairRequired)
	if err != nil || coordinates == nil || coordinates.Repair == nil || coordinates.Repair.Classification != actionCoordinateClassificationRollback {
		t.Fatalf("repair-required rollback coordinates = %#v, err = %v", coordinates, err)
	}
	if err := coordinates.ValidActionCoordinates(); err != nil {
		t.Fatalf("repair-required rollback validity: %v", err)
	}
	for _, test := range []struct {
		name       string
		runState   ImportRunState
		applyState string
		receipt    string
	}{
		{name: "failed receipt", runState: ImportRunApplyFailed, applyState: string(ApplyStateFailed), receipt: string(ReceiptFailed)},
		{name: "rolled back receipt", runState: ImportRunApplyFailed, applyState: string(ApplyStateFailed), receipt: string(ReceiptRolledBack)},
		{name: "repair required receipt", runState: ImportRunRepairRequired, applyState: string(ApplyStateRepairRequired), receipt: string(ReceiptRepairRequired)},
		{name: "failed receipt after escalation", runState: ImportRunRepairRequired, applyState: string(ApplyStateRepairRequired), receipt: string(ReceiptFailed)},
		{name: "rolled back receipt after escalation", runState: ImportRunRepairRequired, applyState: string(ApplyStateRepairRequired), receipt: string(ReceiptRolledBack)},
	} {
		t.Run(test.name, func(t *testing.T) {
			facts := actionCoordinateFactsBase(test.applyState, 3, 5)
			facts.LinkedReceiptCount = 1
			facts.ReceiptPublishLedgerID, facts.ReceiptApplyLedgerID, facts.ReceiptSourceImportRunID = actionReceipt, actionLedgerID, actionRunID
			facts.ReceiptClassification = test.receipt
			coordinates, err := decodeCatalogImportActionCoordinates(actionCoordinateDetail(test.runState, 3), facts)
			if err != nil || coordinates == nil || coordinates.Repair == nil || coordinates.Repair.Classification != actionCoordinateClassificationAmbiguous {
				t.Fatalf("coordinates = %#v, err = %v", coordinates, err)
			}
		})
	}

	committed := actionCoordinateFactsBase(string(ApplyStateRepairRequired), 3, 6)
	input, before, after, response := validHash(), validHash(), validHash(), validHash()
	committed.CatalogPublishLedgerID, committed.CatalogPublishInputHash, committed.ApplyBeforeHash, committed.ApplyAfterHash, committed.StoredResponseHash = actionReceipt, input, before, after, response
	appliedAt := time.Date(2026, time.July, 1, 10, 0, 1, 0, time.UTC)
	committed.ApplyAppliedAt = &appliedAt
	committed.LinkedReceiptCount, committed.StoredRecordCount, committed.StoredCompletedCount, committed.AuditCount = 1, 1, 1, 1
	committed.ReceiptPublishLedgerID, committed.ReceiptApplyLedgerID, committed.ReceiptSourceImportRunID = actionReceipt, actionLedgerID, actionRunID
	committed.ReceiptClassification, committed.ReceiptIdentityBindingSetHash, committed.ReceiptCatalogPublishInputHash, committed.ReceiptBeforeHash, committed.ReceiptAfterHash = string(ReceiptApplied), committed.ApprovedIdentityBindingSetHash, input, before, after
	committed.ReceiptAgreementValid, committed.StoredPayloadValid, committed.AuditPayloadValid, committed.ActorAgreementValid = true, true, true, true
	coordinates, err = decodeCatalogImportActionCoordinates(actionCoordinateDetail(ImportRunRepairRequired, 3), committed)
	if err != nil || coordinates == nil || coordinates.Repair == nil || coordinates.Repair.Classification != actionCoordinateClassificationCommitted {
		t.Fatalf("committed coordinates = %#v, err = %v", coordinates, err)
	}
	if err := coordinates.ValidActionCoordinates(); err != nil {
		t.Fatalf("committed validity: %v", err)
	}
	command := RepairApplyCommand{ImportRunID: actionRunID, ApplyLedgerID: actionLedgerID, ExpectedRunVersion: coordinates.Repair.ExpectedRunVersion, ExpectedApplyVersion: coordinates.Repair.ExpectedApplyVersion, RecoveryEvidenceID: coordinates.Repair.RecoveryEvidenceID, Classification: coordinates.Repair.Classification, Agreement: coordinates.Repair.Agreement, CatalogPublishRowsHash: coordinates.Repair.CatalogPublishRowsHash, BeforeHash: coordinates.Repair.BeforeHash, AfterHash: coordinates.Repair.AfterHash}
	digest, err := catalogApplyRecoveryFactDigest(command)
	if err != nil || digest != coordinates.Repair.RecoveryFactDigest {
		t.Fatalf("recovery fact digest = %q, err = %v", digest, err)
	}

	partial := committed
	partial.StoredPayloadValid = false
	if _, err := decodeCatalogImportActionCoordinates(actionCoordinateDetail(ImportRunRepairRequired, 3), partial); !errors.Is(err, ErrImportRunStateCorrupt) {
		t.Fatalf("partial committed facts err = %v, want state corruption", err)
	}
	for name, mutate := range map[string]func(*actionCoordinateFacts){
		"evidence actor": func(value *actionCoordinateFacts) { value.EvidenceApprovedByActorID = "different" },
		"service actor approved": func(value *actionCoordinateFacts) {
			value.RunApprovedByActorID = catalogApplyServiceActorID
			value.EvidenceApprovedByActorID = catalogApplyServiceActorID
			value.ApplyApprovedByActorID = catalogApplyServiceActorID
		},
		"approval time": func(value *actionCoordinateFacts) {
			changed := value.EvidenceApprovedAt.Add(time.Second)
			value.EvidenceApprovedAt = &changed
		},
		"identity contract":          func(value *actionCoordinateFacts) { bad := int16(2); value.ApplyIdentityContractVersion = &bad },
		"evidence identity contract": func(value *actionCoordinateFacts) { bad := int16(2); value.EvidenceIdentityContractVersion = &bad },
		"run version":                func(value *actionCoordinateFacts) { value.ApplyImportRunVersion++; value.EvidenceImportRunVersion++ },
		"run hash":                   func(value *actionCoordinateFacts) { value.RunPreviewHash = "sha256:" + strings.Repeat("b", 64) },
		"unknown stored response":    func(value *actionCoordinateFacts) { value.StoredPayloadValid = false },
	} {
		t.Run("reject_"+name, func(t *testing.T) {
			candidate := committed
			mutate(&candidate)
			if _, err := decodeCatalogImportActionCoordinates(actionCoordinateDetail(ImportRunRepairRequired, 3), candidate); !errors.Is(err, ErrImportRunStateCorrupt) {
				t.Fatalf("error=%v, want state corruption", err)
			}
		})
	}
}

func TestDecodeCatalogImportActionCoordinatesOmitTerminalAndPreApproval(t *testing.T) {
	for _, state := range []ImportRunState{ImportRunCreated, ImportRunPreviewReady, ImportRunApplied, ImportRunApprovalRevoked, ImportRunCancelled, ImportRunSuperseded} {
		coordinates, err := decodeCatalogImportActionCoordinates(actionCoordinateDetail(state, 1), actionCoordinateFacts{ImportRunID: actionRunID, ImportRunVersion: 1})
		if err != nil || coordinates != nil {
			t.Fatalf("state %s coordinates = %#v, err = %v; want omission", state, coordinates, err)
		}
	}
}

func containsFold(value, needle string) bool {
	for i := 0; i+len(needle) <= len(value); i++ {
		match := true
		for j := range needle {
			left, right := value[i+j], needle[j]
			if left >= 'A' && left <= 'Z' {
				left += 'a' - 'A'
			}
			if right >= 'A' && right <= 'Z' {
				right += 'a' - 'A'
			}
			if left != right {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
