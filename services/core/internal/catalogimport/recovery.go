package catalogimport

import (
	"context"
	"strings"

	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/tenantscope"
)

type RepairApplyCommand struct {
	ImportRunID            string
	ApplyLedgerID          string
	ExpectedRunVersion     uint64
	ExpectedApplyVersion   uint64
	RecoveryEvidenceID     string
	RecoveryFactDigest     string
	Classification         string
	Agreement              ApplyLedgerIdentityAgreement
	CatalogPublishRowsHash string
	BeforeHash             string
	AfterHash              string
	IdempotencyKey         string
	Authorization          authstepup.ProtectedResourceRouteAuthorization
	authorizationHash      string
	CanonicalRequestHash   string
}

type RepairApplyResponse struct {
	ImportRunID        string         `json:"import_run_id"`
	ApplyLedgerID      string         `json:"apply_ledger_id"`
	RecoveryEvidenceID string         `json:"recovery_evidence_id"`
	State              ImportRunState `json:"state"`
	RunVersion         uint64         `json:"run_version"`
	ApplyVersion       uint64         `json:"apply_version"`
	Classification     string         `json:"classification"`
}

type ApplyRepairer interface {
	RepairApply(context.Context, Scope, RepairApplyCommand) (SealedApplyResult, error)
}

type repairApplyStore interface {
	RepairApply(context.Context, Scope, RepairApplyCommand) (SealedApplyResult, error)
}

func (service *workflowService) RepairApply(
	ctx context.Context,
	scope Scope,
	command RepairApplyCommand,
) (SealedApplyResult, error) {
	normalizedScope, err := scope.normalize()
	if err != nil {
		return SealedApplyResult{}, err
	}
	snapshot, authorized := command.Authorization.Snapshot()
	if !authorized {
		return SealedApplyResult{}, applyAuthorizationProblem()
	}
	if command.ImportRunID, err = normalizeUUID("import_run_id", command.ImportRunID); err != nil {
		return SealedApplyResult{}, err
	}
	if command.ApplyLedgerID, err = normalizeUUID("apply_ledger_id", command.ApplyLedgerID); err != nil {
		return SealedApplyResult{}, err
	}
	if command.RecoveryEvidenceID, err = normalizeUUID("recovery_evidence_id", command.RecoveryEvidenceID); err != nil {
		return SealedApplyResult{}, err
	}
	expectedScope := tenantscope.Scope{TenantID: normalizedScope.TenantID, StoreID: normalizedScope.StoreID, OutletID: normalizedScope.OutletID}
	if snapshot.ActionKey != authstepup.StepUpActionCatalogImportRepair ||
		snapshot.Capability != string(CapabilityRepair) || snapshot.ActorID != normalizedScope.ActorID ||
		snapshot.ActorType != authstepup.ActorTypeTenantMember || snapshot.Scope != expectedScope ||
		snapshot.TargetType != "catalog_import_run" || snapshot.TargetID != command.ImportRunID ||
		snapshot.ExpectedVersion != command.ExpectedRunVersion {
		return SealedApplyResult{}, applyAuthorizationProblem()
	}
	if _, err := authstepup.ParseTargetHash(snapshot.TargetHash); err != nil {
		return SealedApplyResult{}, applyAuthorizationProblem()
	}
	command.authorizationHash = snapshot.TargetHash
	if command.ExpectedRunVersion == 0 || command.ExpectedApplyVersion == 0 {
		return SealedApplyResult{}, invalidDomainValue("repair", "versions_required")
	}
	command.RecoveryFactDigest = strings.TrimSpace(command.RecoveryFactDigest)
	command.Classification = strings.TrimSpace(command.Classification)
	command.Agreement.ApplyLedgerID = strings.TrimSpace(command.Agreement.ApplyLedgerID)
	command.Agreement.IdentityBindingSetHash = strings.TrimSpace(command.Agreement.IdentityBindingSetHash)
	command.Agreement.CatalogPublishInputHash = strings.TrimSpace(command.Agreement.CatalogPublishInputHash)
	command.Agreement.CatalogPublishLedgerID = strings.TrimSpace(command.Agreement.CatalogPublishLedgerID)
	command.Agreement.StoredResponseHash = strings.TrimSpace(command.Agreement.StoredResponseHash)
	command.CatalogPublishRowsHash = strings.TrimSpace(command.CatalogPublishRowsHash)
	command.BeforeHash = strings.TrimSpace(command.BeforeHash)
	command.AfterHash = strings.TrimSpace(command.AfterHash)
	command.IdempotencyKey = strings.TrimSpace(command.IdempotencyKey)
	if command.Agreement.ApplyLedgerID, err = normalizeUUID("agreement.apply_ledger_id", command.Agreement.ApplyLedgerID); err != nil {
		return SealedApplyResult{}, err
	}
	if command.Agreement.ApplyLedgerID != command.ApplyLedgerID || !validSHA256Digest(command.Agreement.IdentityBindingSetHash) {
		return SealedApplyResult{}, invalidDomainValue("repair", "identity_agreement_required")
	}
	if command.IdempotencyKey == "" || !validSHA256Digest(command.CatalogPublishRowsHash) ||
		(command.Classification != "confirmed_rollback" && command.Classification != "confirmed_committed" && command.Classification != "ambiguous_or_mismatch") {
		return SealedApplyResult{}, invalidDomainValue("repair", "evidence_and_idempotency_required")
	}
	if command.Classification == "confirmed_committed" {
		if command.Agreement.CatalogPublishLedgerID, err = normalizeUUID("agreement.catalog_publish_ledger_id", command.Agreement.CatalogPublishLedgerID); err != nil {
			return SealedApplyResult{}, err
		}
		if !validSHA256Digest(command.Agreement.CatalogPublishInputHash) ||
			!validSHA256Digest(command.Agreement.StoredResponseHash) ||
			!validSHA256Digest(command.BeforeHash) || !validSHA256Digest(command.AfterHash) {
			return SealedApplyResult{}, invalidDomainValue("repair", "committed_receipt_required")
		}
	} else if command.Agreement.CatalogPublishLedgerID != "" || command.Agreement.CatalogPublishInputHash != "" ||
		command.Agreement.StoredResponseHash != "" || command.BeforeHash != "" || command.AfterHash != "" {
		return SealedApplyResult{}, invalidDomainValue("repair", "unexpected_committed_facts")
	}
	expectedFactDigest, err := catalogApplyRecoveryFactDigest(command)
	if err != nil {
		return SealedApplyResult{}, err
	}
	if command.RecoveryFactDigest != expectedFactDigest {
		return SealedApplyResult{}, invalidDomainValue("repair", "recovery_fact_digest_mismatch")
	}
	command.CanonicalRequestHash, err = repairApplyRequestHash(normalizedScope, command)
	if err != nil {
		return SealedApplyResult{}, err
	}
	guardedScope, err := service.guardNormalizedScope(ctx, normalizedScope, GuardedActionRepair)
	if err != nil {
		return SealedApplyResult{}, err
	}
	store, ok := service.store.(repairApplyStore)
	if !ok {
		return SealedApplyResult{}, idempotencyStoreUnavailable()
	}
	return store.RepairApply(ctx, guardedScope, command)
}

func repairApplyRequestHash(scope Scope, command RepairApplyCommand) (string, error) {
	return workflowRequestHash(
		"zapna.catalog-import.repair-request.v1", scope,
		[]byte(command.ImportRunID), []byte(command.ApplyLedgerID),
		uint64Bytes(command.ExpectedRunVersion), uint64Bytes(command.ExpectedApplyVersion),
		[]byte(command.RecoveryEvidenceID), []byte(command.RecoveryFactDigest),
		[]byte(command.Classification), []byte(command.Agreement.ApplyLedgerID), []byte(command.Agreement.IdentityBindingSetHash),
		[]byte(command.Agreement.CatalogPublishInputHash), []byte(command.Agreement.CatalogPublishLedgerID),
		[]byte(command.Agreement.StoredResponseHash), []byte(command.CatalogPublishRowsHash),
		[]byte(command.BeforeHash), []byte(command.AfterHash),
		[]byte(command.authorizationHash),
	)
}

func catalogApplyRecoveryFactDigest(command RepairApplyCommand) (string, error) {
	return domainHash(
		"zapna.catalog-import.apply-recovery-fact.v1",
		[]byte(command.ImportRunID), []byte(command.ApplyLedgerID),
		uint64Bytes(command.ExpectedRunVersion), uint64Bytes(command.ExpectedApplyVersion),
		[]byte(command.RecoveryEvidenceID), []byte(command.Classification),
		[]byte(command.Agreement.ApplyLedgerID), []byte(command.Agreement.IdentityBindingSetHash),
		[]byte(command.Agreement.CatalogPublishInputHash), []byte(command.Agreement.CatalogPublishLedgerID),
		[]byte(command.Agreement.StoredResponseHash), []byte(command.CatalogPublishRowsHash),
		[]byte(command.BeforeHash), []byte(command.AfterHash),
	)
}

func storedApplyResponseHash(body []byte) (string, error) {
	return domainHash("zapna.catalog-import.apply-stored-response.v1", body)
}
