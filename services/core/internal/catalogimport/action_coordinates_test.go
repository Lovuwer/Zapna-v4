package catalogimport

import (
	"encoding/json"
	"errors"
	"testing"
)

const (
	actionRunID    = "11111111-1111-4111-8111-111111111111"
	actionLedgerID = "22222222-2222-4222-8222-222222222222"
	actionReceipt  = "33333333-3333-4333-8333-333333333333"
)

func actionCoordinateDetail(state ImportRunState, version uint64) ImportRunDetail {
	return ImportRunDetail{ImportRunID: actionRunID, State: state, Version: version}
}

func actionCoordinateFactsBase(state string, runVersion, ledgerVersion uint64) actionCoordinateFacts {
	previewHash, decisionHash, catalogRowsHash := validHash(), validHash(), validHash()
	evidenceHash, provenanceHash, identityHash := validHash(), validHash(), validHash()
	count := int32(2)
	return actionCoordinateFacts{
		ImportRunID: actionRunID, ImportRunVersion: runVersion,
		SelectedEvidenceCount: 1, SelectedApplyLedgerCount: 1,
		ApprovedEvidenceRef: "approval:operator-1", ApprovalEvidenceHash: evidenceHash, CatalogPublishRowsHash: catalogRowsHash,
		EvidenceImportRunVersion: runVersion, EvidencePreviewHash: previewHash, EvidenceDecisionSetHash: decisionHash, EvidenceProvenanceHash: provenanceHash, EvidenceIdentityBindingSetHash: identityHash, EvidenceApplyLedgerID: actionLedgerID,
		ApplyLedgerID: actionLedgerID, ApplyImportRunID: actionRunID, ApplyImportRunVersion: runVersion, ApplyState: state, ApplyLedgerVersion: ledgerVersion, ApprovedPreviewHash: previewHash, ApprovedDecisionSetHash: decisionHash, ApprovedProvenanceHash: provenanceHash, ApprovedRowCount: &count, ApprovedIdentityBindingSetHash: identityHash,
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

	ambiguous := actionCoordinateFactsBase(string(ApplyStatePending), 3, 5)
	coordinates, err = decodeCatalogImportActionCoordinates(actionCoordinateDetail(ImportRunRepairRequired, 3), ambiguous)
	if err != nil || coordinates == nil || coordinates.Repair == nil || coordinates.Repair.Classification != actionCoordinateClassificationAmbiguous {
		t.Fatalf("ambiguous coordinates = %#v, err = %v", coordinates, err)
	}

	committed := actionCoordinateFactsBase(string(ApplyStateRepairRequired), 3, 6)
	input, before, after, response := validHash(), validHash(), validHash(), validHash()
	committed.CatalogPublishLedgerID, committed.CatalogPublishInputHash, committed.ApplyBeforeHash, committed.ApplyAfterHash, committed.StoredResponseHash = actionReceipt, input, before, after, response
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
