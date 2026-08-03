package catalogimport

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const (
	recoveryClassificationRollback  = "confirmed_rollback"
	recoveryClassificationCommitted = "confirmed_committed"
	recoveryClassificationAmbiguous = "ambiguous_or_mismatch"
)

// RepairApply is a V2-025-only recovery coordinator. It reconciles durable
// apply/receipt facts and never invokes V2-024 or V2-068. Ambiguous evidence
// fails closed into repair_required; only an explicit, verified classification
// can retry or roll forward a ledger.
func (store *PostgresStore) RepairApply(ctx context.Context, scope Scope, command RepairApplyCommand) (SealedApplyResult, error) {
	var result SealedApplyResult
	err := store.withTenant(ctx, scope, func(ctx context.Context, tx db.Tx, queries *db.Queries, ids postgresScope) error {
		requestHash, err := repairApplyRequestHash(scope, command)
		if err != nil {
			return err
		}
		if command.CanonicalRequestHash != "" && command.CanonicalRequestHash != requestHash {
			return idempotency.ErrWrongRequestHash
		}
		factDigest, err := catalogApplyRecoveryFactDigest(command)
		if err != nil {
			return err
		}
		if command.RecoveryFactDigest != factDigest ||
			command.Agreement.ApplyLedgerID != command.ApplyLedgerID ||
			!validSHA256Digest(command.Agreement.IdentityBindingSetHash) {
			return applyFailedProblem()
		}
		command.CanonicalRequestHash = requestHash
		record := store.mutationRecord(scope, repairIdempotencyScope, command.IdempotencyKey, requestHash, command.ImportRunID)
		record.ResourceType = "catalog_apply_recovery_evidence"
		record.ResourceID = command.RecoveryEvidenceID
		replayed, attemptID, isReplay, err := beginWorkflowMutation[json.RawMessage](
			ctx, store.idempotency, tx, record, 200,
			func(value json.RawMessage) bool { return validRepairReplayPayload(command, value) },
		)
		if err != nil {
			return err
		}
		applyLedgerID, err := postgresUUID(command.ApplyLedgerID)
		if err != nil {
			return err
		}
		importRunID, err := postgresUUID(command.ImportRunID)
		if err != nil {
			return err
		}
		if isReplay {
			if err := verifyRepairReplay(ctx, tx, queries, ids, command, replayed); err != nil {
				return err
			}
			body := catalogImportReplayBody(ctx)
			if len(body) == 0 {
				body = replayed
			}
			result, err = NewSealedApplyResult(200, body)
			return err
		}

		locked, err := queries.LockCatalogApplyRecoveryContext(ctx, tx, db.LockCatalogApplyRecoveryContextParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
			ApplyLedgerID: applyLedgerID, ImportRunID: importRunID,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return applyFailedProblem()
			}
			return err
		}
		if locked.ImportRunVersion != int64(command.ExpectedRunVersion) || locked.Version != int64(command.ExpectedApplyVersion) ||
			postgresUUIDString(locked.ApplyLedgerID) != command.ApplyLedgerID || postgresUUIDString(locked.ImportRunID) != command.ImportRunID ||
			locked.AttemptFenceDigest == "" || locked.CatalogPublishRowsHash != command.CatalogPublishRowsHash {
			return applyFailedProblem()
		}
		run, err := queries.GetCatalogImportRun(ctx, tx, db.GetCatalogImportRunParams{TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID})
		if err != nil {
			return err
		}

		protectedRef := "catalog_import.repair:" + command.RecoveryEvidenceID
		auditDigest, err := domainHash("zapna.catalog-import.repair-audit.v2", []byte(scope.RequestID), []byte(scope.ActorID), []byte(command.RecoveryEvidenceID), []byte(command.RecoveryFactDigest), []byte(command.Classification))
		if err != nil {
			return err
		}
		newFence, err := domainHash("zapna.catalog-import.repair-fence.v2", []byte(locked.AttemptFenceDigest), []byte(command.RecoveryEvidenceID), []byte(command.RecoveryFactDigest), []byte(command.Classification))
		if err != nil {
			return err
		}

		var response RepairApplyResponse
		switch command.Classification {
		case recoveryClassificationAmbiguous:
			noEffect := !locked.PublishLedgerID.Valid && !locked.ReceiptApplyLedgerID.Valid && locked.StoredResponseState != "completed" && len(locked.StoredResponseBody) == 0 && locked.AuditCount == 0
			switch {
			case locked.ApplyState == "pending" && locked.ImportRunState == string(ImportRunApplying) && noEffect:
				if _, err := queries.InsertCatalogApplyRecoveryEvidence(ctx, tx, recoveryEvidenceParams(ids, evidenceID(command.RecoveryEvidenceID), applyLedgerID, importRunID, locked.Version, locked.ApplyImportRunVersion, locked.ApplyState, recoveryClassificationAmbiguous, protectedRef, auditDigest, scope.ActorID, locked.AttemptFenceDigest, pgtype.UUID{}, pgtype.Text{}, "repair_required")); err != nil {
					return err
				}
				classified, err := queries.ClassifyCatalogApplyFailure(ctx, tx, db.ClassifyCatalogApplyFailureParams{
					TargetApplyState: "repair_required", ProtectedActionAuditRef: protectedRef, RecoveryEvidenceID: evidenceID(command.RecoveryEvidenceID),
					TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ApplyLedgerID: applyLedgerID, ImportRunID: importRunID,
					ExpectedVersion: locked.Version, AttemptFenceDigest: locked.AttemptFenceDigest,
				})
				if err != nil {
					return err
				}
				transitioned, err := transitionRecoveryRun(ctx, queries, tx, ids, importRunID, run, ImportRunRepairRequired, pgtype.Timestamptz{})
				if err != nil {
					return err
				}
				response = RepairApplyResponse{ImportRunID: command.ImportRunID, ApplyLedgerID: command.ApplyLedgerID, RecoveryEvidenceID: command.RecoveryEvidenceID, State: ImportRunRepairRequired, RunVersion: uint64(transitioned.Version), ApplyVersion: uint64(classified.Version), Classification: recoveryClassificationAmbiguous}
			case locked.ApplyState == "failed" && locked.ImportRunState == string(ImportRunApplyFailed) && !noEffect && locked.ReceiptApplyLedgerID.Valid && locked.ReceiptSourceImportRunID.Valid && postgresUUIDString(locked.ReceiptApplyLedgerID) == command.ApplyLedgerID && postgresUUIDString(locked.ReceiptSourceImportRunID) == command.ImportRunID && (locked.ReceiptClassification == string(ReceiptFailed) || locked.ReceiptClassification == string(ReceiptRolledBack)) && locked.StoredResponseState != "completed" && len(locked.StoredResponseBody) == 0 && locked.AuditCount == 0:
				if _, err := queries.InsertCatalogApplyRecoveryEvidence(ctx, tx, recoveryEvidenceParams(ids, evidenceID(command.RecoveryEvidenceID), applyLedgerID, importRunID, locked.Version, locked.ApplyImportRunVersion, locked.ApplyState, recoveryClassificationAmbiguous, protectedRef, auditDigest, scope.ActorID, locked.AttemptFenceDigest, pgtype.UUID{}, pgtype.Text{}, "repair_required")); err != nil {
					return err
				}
				classified, err := queries.PromoteFailedCatalogApplyToRepairRequired(ctx, tx, db.PromoteFailedCatalogApplyToRepairRequiredParams{
					ProtectedActionAuditRef: protectedRef, RecoveryEvidenceID: evidenceID(command.RecoveryEvidenceID), TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
					ApplyLedgerID: applyLedgerID, ImportRunID: importRunID, ExpectedVersion: locked.Version, AttemptFenceDigest: locked.AttemptFenceDigest,
				})
				if err != nil {
					return err
				}
				transitioned, err := transitionRecoveryRun(ctx, queries, tx, ids, importRunID, run, ImportRunRepairRequired, pgtype.Timestamptz{})
				if err != nil {
					return err
				}
				response = RepairApplyResponse{ImportRunID: command.ImportRunID, ApplyLedgerID: command.ApplyLedgerID, RecoveryEvidenceID: command.RecoveryEvidenceID, State: ImportRunRepairRequired, RunVersion: uint64(transitioned.Version), ApplyVersion: uint64(classified.Version), Classification: recoveryClassificationAmbiguous}
			case locked.ApplyState == "repair_required" && locked.ImportRunState == string(ImportRunRepairRequired) && locked.ReceiptApplyLedgerID.Valid && locked.ReceiptSourceImportRunID.Valid && postgresUUIDString(locked.ReceiptApplyLedgerID) == command.ApplyLedgerID && postgresUUIDString(locked.ReceiptSourceImportRunID) == command.ImportRunID && locked.ReceiptClassification == string(ReceiptRepairRequired) && locked.StoredResponseState != "completed" && len(locked.StoredResponseBody) == 0 && locked.AuditCount == 0:
				if _, err := queries.InsertCatalogApplyRecoveryEvidence(ctx, tx, recoveryEvidenceParams(ids, evidenceID(command.RecoveryEvidenceID), applyLedgerID, importRunID, locked.Version, locked.ApplyImportRunVersion, locked.ApplyState, recoveryClassificationAmbiguous, protectedRef, auditDigest, scope.ActorID, locked.AttemptFenceDigest, pgtype.UUID{}, pgtype.Text{}, "repair_required")); err != nil {
					return err
				}
				response = RepairApplyResponse{ImportRunID: command.ImportRunID, ApplyLedgerID: command.ApplyLedgerID, RecoveryEvidenceID: command.RecoveryEvidenceID, State: ImportRunRepairRequired, RunVersion: uint64(run.Version), ApplyVersion: uint64(locked.Version), Classification: recoveryClassificationAmbiguous}
			default:
				return applyFailedProblem()
			}

		case recoveryClassificationRollback:
			if locked.PublishLedgerID.Valid || locked.ReceiptApplyLedgerID.Valid ||
				locked.StoredResponseState == "completed" || len(locked.StoredResponseBody) != 0 || locked.AuditCount != 0 ||
				!catalogApplyTerminalFactsAbsent(locked) ||
				(locked.ApplyState != "failed" && locked.ApplyState != "repair_required") || (locked.ImportRunState != string(ImportRunRepairRequired) && locked.ImportRunState != string(ImportRunApplyFailed)) {
				return applyFailedProblem()
			}
			if _, err := queries.InsertCatalogApplyRecoveryEvidence(ctx, tx, recoveryEvidenceParams(ids, evidenceID(command.RecoveryEvidenceID), applyLedgerID, importRunID, locked.Version, locked.ApplyImportRunVersion, locked.ApplyState, recoveryClassificationRollback, protectedRef, auditDigest, scope.ActorID, newFence, pgtype.UUID{}, pgtype.Text{}, "pending")); err != nil {
				return err
			}
			retried, err := queries.RetryCatalogApply(ctx, tx, db.RetryCatalogApplyParams{
				NewAttemptFenceDigest: newFence, ProtectedActionAuditRef: protectedRef, RecoveryEvidenceID: evidenceID(command.RecoveryEvidenceID),
				TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ApplyLedgerID: applyLedgerID, ImportRunID: importRunID,
				ExpectedVersion: locked.Version, PriorAttemptFenceDigest: locked.AttemptFenceDigest,
			})
			if err != nil {
				return err
			}
			transitioned, err := transitionRecoveryRun(ctx, queries, tx, ids, importRunID, run, ImportRunApplying, pgtype.Timestamptz{})
			if err != nil {
				return err
			}
			response = RepairApplyResponse{ImportRunID: command.ImportRunID, ApplyLedgerID: command.ApplyLedgerID, RecoveryEvidenceID: command.RecoveryEvidenceID, State: ImportRunApplying, RunVersion: uint64(transitioned.Version), ApplyVersion: uint64(retried.Version), Classification: recoveryClassificationRollback}

		case recoveryClassificationCommitted:
			if locked.ApplyState != "repair_required" || locked.ImportRunState != string(ImportRunRepairRequired) || !locked.PublishLedgerID.Valid ||
				postgresUUIDString(locked.PublishLedgerID) != command.Agreement.CatalogPublishLedgerID || !locked.CatalogPublishInputHash.Valid || locked.CatalogPublishInputHash.String != command.Agreement.CatalogPublishInputHash ||
				locked.ReceiptBeforeHash != command.BeforeHash || locked.ReceiptAfterHash != command.AfterHash {
				return applyFailedProblem()
			}
			if locked.ImportRunVersion <= 1 || locked.Version <= 1 {
				return applyFailedProblem()
			}
			if _, err := validateCommittedApplyRecovery(locked, command, uint64(locked.ImportRunVersion-1), uint64(locked.Version-1)); err != nil {
				return err
			}
			if _, err := queries.InsertCatalogApplyRecoveryEvidence(ctx, tx, recoveryEvidenceParams(ids, evidenceID(command.RecoveryEvidenceID), applyLedgerID, importRunID, locked.Version, locked.ApplyImportRunVersion, locked.ApplyState, recoveryClassificationCommitted, protectedRef, auditDigest, scope.ActorID, newFence, locked.PublishLedgerID, pgtype.Text{String: command.RecoveryFactDigest, Valid: true}, "rolled_forward")); err != nil {
				return err
			}
			rolled, err := queries.RollForwardCatalogApply(ctx, tx, db.RollForwardCatalogApplyParams{
				NewAttemptFenceDigest: newFence, CreatedProductCount: locked.ProductCreatedCount, UpdatedListingCount: locked.ListingUpdatedCount + locked.ListingFanoutUpdatedCount, UpdatedStockCount: locked.StockCreatedCount + locked.StockUpdatedCount, StockRebaseExceptionCount: locked.StockRebaseExceptionCount.Int32,
				BeforeHash: command.BeforeHash, AfterHash: command.AfterHash, CatalogPublishLedgerID: locked.PublishLedgerID, CatalogPublishInputHash: command.Agreement.CatalogPublishInputHash, AppliedAt: timeValue(locked.AppliedAt), ProtectedActionAuditRef: protectedRef, RecoveryEvidenceID: evidenceID(command.RecoveryEvidenceID),
				TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ApplyLedgerID: applyLedgerID, ImportRunID: importRunID, ExpectedVersion: locked.Version, PriorAttemptFenceDigest: locked.AttemptFenceDigest,
			})
			if err != nil {
				return err
			}
			transitioned, err := transitionRecoveryRun(ctx, queries, tx, ids, importRunID, run, ImportRunApplied, timeValue(locked.AppliedAt))
			if err != nil {
				return err
			}
			response = RepairApplyResponse{ImportRunID: command.ImportRunID, ApplyLedgerID: command.ApplyLedgerID, RecoveryEvidenceID: command.RecoveryEvidenceID, State: ImportRunApplied, RunVersion: uint64(transitioned.Version), ApplyVersion: uint64(rolled.Version), Classification: recoveryClassificationCommitted}
		default:
			return invalidDomainValue("repair", "classification_invalid")
		}
		if err := store.audit.WriteAuditTx(ctx, tx, audit.Entry{
			TenantID: scope.TenantID, RequestID: scope.RequestID, ActorType: "tenant_member", ActorID: scope.ActorID, Capability: string(CapabilityRepair), Action: "catalog_import.repaired", TargetType: "catalog_import_run", TargetID: command.ImportRunID, Decision: "allow", Reason: response.Classification, IdempotencyScope: repairIdempotencyScope,
			SafeNew: map[string]any{"classification": response.Classification, "run_version": response.RunVersion, "apply_version": response.ApplyVersion, "apply_ledger_id": command.ApplyLedgerID, "recovery_evidence_id": command.RecoveryEvidenceID}, RetentionClass: audit.RetentionClassOperationalAudit, CreatedAt: store.currentTime(), OperationID: "catalog_import.repair", HighRiskAbortable: true,
		}); err != nil {
			return err
		}
		body, err := json.Marshal(response)
		if err != nil {
			return err
		}
		body, err = completeWorkflowMutation(ctx, store.idempotency, tx, record, attemptID, 200, json.RawMessage(body))
		if err != nil {
			return err
		}
		result, err = NewSealedApplyResult(200, body)
		return err
	})
	return result, err
}

func catalogApplyTerminalFactsAbsent(locked db.LockCatalogApplyRecoveryContextRow) bool {
	return !locked.CreatedProductCount.Valid &&
		!locked.UpdatedListingCount.Valid &&
		!locked.UpdatedStockCount.Valid &&
		!locked.StockRebaseExceptionCount.Valid &&
		!locked.BeforeHash.Valid &&
		!locked.AfterHash.Valid &&
		!locked.AppliedAt.Valid &&
		!locked.CatalogPublishLedgerID.Valid &&
		!locked.CatalogPublishInputHash.Valid
}

func verifyRepairReplay(ctx context.Context, tx db.Tx, queries *db.Queries, ids postgresScope, command RepairApplyCommand, replayed json.RawMessage) error {
	evidenceID, err := postgresUUID(command.RecoveryEvidenceID)
	if err != nil {
		return err
	}
	evidence, err := queries.GetCatalogApplyRecoveryEvidence(ctx, tx, db.GetCatalogApplyRecoveryEvidenceParams{TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, RecoveryEvidenceID: evidenceID})
	if err != nil || evidence.ApplyLedgerID.String() != command.ApplyLedgerID || evidence.ImportRunID.String() != command.ImportRunID || evidence.Classification != command.Classification {
		return applyFailedProblem()
	}
	applyLedgerID, err := postgresUUID(command.ApplyLedgerID)
	if err != nil {
		return err
	}
	importRunID, err := postgresUUID(command.ImportRunID)
	if err != nil {
		return err
	}
	locked, err := queries.LockCatalogApplyRecoveryContext(ctx, tx, db.LockCatalogApplyRecoveryContextParams{
		TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
		ApplyLedgerID: applyLedgerID, ImportRunID: importRunID,
	})
	if err != nil || locked.CatalogPublishRowsHash != command.CatalogPublishRowsHash {
		return applyFailedProblem()
	}
	var response RepairApplyResponse
	if err := decodeCatalogImportJSON(replayed, &response); err != nil ||
		response.ImportRunID != command.ImportRunID ||
		response.ApplyLedgerID != command.ApplyLedgerID ||
		response.RecoveryEvidenceID != command.RecoveryEvidenceID ||
		response.Classification != command.Classification ||
		response.State != recoveryReplayRunState(command.Classification) ||
		locked.Version != int64(response.ApplyVersion) ||
		locked.ImportRunVersion != int64(response.RunVersion) {
		return applyFailedProblem()
	}
	if command.Classification == recoveryClassificationCommitted {
		if locked.ImportRunVersion <= 2 || locked.Version <= 2 {
			return applyFailedProblem()
		}
		if _, err := validateCommittedApplyRecovery(locked, command, uint64(locked.ImportRunVersion-2), uint64(locked.Version-2)); err != nil {
			return err
		}
		if locked.ApplyState != "rolled_forward" || locked.ImportRunState != string(ImportRunApplied) ||
			locked.Version != evidence.PriorLedgerVersion+1 ||
			locked.ApplyImportRunVersion != evidence.PriorImportRunVersion {
			return applyFailedProblem()
		}
	} else if command.Classification == recoveryClassificationAmbiguous && locked.ApplyState == "repair_required" && locked.ImportRunState == string(ImportRunRepairRequired) && locked.ReceiptApplyLedgerID.Valid && locked.ReceiptSourceImportRunID.Valid && postgresUUIDString(locked.ReceiptApplyLedgerID) == command.ApplyLedgerID && postgresUUIDString(locked.ReceiptSourceImportRunID) == command.ImportRunID && (locked.ReceiptClassification == string(ReceiptRepairRequired) || locked.ReceiptClassification == string(ReceiptFailed) || locked.ReceiptClassification == string(ReceiptRolledBack)) && locked.StoredResponseState != "completed" && len(locked.StoredResponseBody) == 0 && locked.AuditCount == 0 {
		// A durable repair-required receipt is already fail-closed. Replay the
		// no-op escalation response without fabricating another transition.
	} else if command.Classification == recoveryClassificationAmbiguous && locked.ApplyState == "repair_required" && locked.ImportRunState == string(ImportRunRepairRequired) &&
		(locked.ReceiptApplyLedgerID.Valid || locked.ReceiptSourceImportRunID.Valid || locked.ReceiptClassification != "") {
		return applyFailedProblem()
	} else if locked.PublishLedgerID.Valid || locked.ReceiptApplyLedgerID.Valid ||
		locked.StoredResponseState == "completed" || len(locked.StoredResponseBody) != 0 || locked.AuditCount != 0 ||
		!locked.IdentityBindingSetHash.Valid || locked.IdentityBindingSetHash.String != command.Agreement.IdentityBindingSetHash {
		return applyFailedProblem()
	} else if locked.ApplyState != recoveryReplayApplyState(command.Classification) {
		return applyFailedProblem()
	}
	return nil
}

func validRepairReplayPayload(command RepairApplyCommand, payload json.RawMessage) bool {
	var response RepairApplyResponse
	return decodeCatalogImportJSON(payload, &response) == nil &&
		response.ImportRunID == command.ImportRunID &&
		response.ApplyLedgerID == command.ApplyLedgerID &&
		response.RecoveryEvidenceID == command.RecoveryEvidenceID &&
		response.Classification == command.Classification &&
		response.State == recoveryReplayRunState(command.Classification)
}

func recoveryReplayRunState(classification string) ImportRunState {
	switch classification {
	case recoveryClassificationAmbiguous:
		return ImportRunRepairRequired
	case recoveryClassificationRollback:
		return ImportRunApplying
	case recoveryClassificationCommitted:
		return ImportRunApplied
	default:
		return ""
	}
}

func recoveryReplayApplyState(classification string) string {
	switch classification {
	case recoveryClassificationAmbiguous:
		return "repair_required"
	case recoveryClassificationRollback:
		return "pending"
	case recoveryClassificationCommitted:
		return "rolled_forward"
	default:
		return ""
	}
}

type durableApplyAuditFacts struct {
	RunVersion                int64  `json:"run_version"`
	ApplyVersion              int64  `json:"apply_version"`
	ApplyLedgerID             string `json:"apply_ledger_id"`
	PublishLedgerID           string `json:"publish_ledger_id"`
	CatalogPublishInputHash   string `json:"catalog_publish_input_hash"`
	IdentityBindingSetHash    string `json:"identity_binding_set_hash"`
	BeforeHash                string `json:"before_hash"`
	AfterHash                 string `json:"after_hash"`
	ApprovedRowCount          int32  `json:"approved_row_count"`
	StockRebaseExceptionCount int32  `json:"stock_rebase_exception_count"`
}

func validateCommittedApplyRecovery(locked db.LockCatalogApplyRecoveryContextRow, command RepairApplyCommand, expectedRunVersion, expectedApplyVersion uint64) (ApplyImportResponse, error) {
	fail := func() (ApplyImportResponse, error) { return ApplyImportResponse{}, applyFailedProblem() }
	if command.Agreement.ApplyLedgerID != command.ApplyLedgerID ||
		locked.CatalogPublishRowsHash != command.CatalogPublishRowsHash ||
		postgresUUIDString(locked.ApplyLedgerID) != command.Agreement.ApplyLedgerID ||
		!locked.IdentityBindingSetHash.Valid || locked.IdentityBindingSetHash.String != command.Agreement.IdentityBindingSetHash ||
		!locked.ReceiptApplyLedgerID.Valid || postgresUUIDString(locked.ReceiptApplyLedgerID) != command.Agreement.ApplyLedgerID ||
		!locked.ReceiptSourceImportRunID.Valid || postgresUUIDString(locked.ReceiptSourceImportRunID) != command.ImportRunID ||
		!locked.ReceiptIdentityBindingSetHash.Valid || locked.ReceiptIdentityBindingSetHash.String != command.Agreement.IdentityBindingSetHash ||
		!locked.ReceiptCatalogPublishInputHash.Valid || locked.ReceiptCatalogPublishInputHash.String != command.Agreement.CatalogPublishInputHash ||
		!locked.PublishLedgerID.Valid || postgresUUIDString(locked.PublishLedgerID) != command.Agreement.CatalogPublishLedgerID ||
		!locked.CatalogPublishLedgerID.Valid || postgresUUIDString(locked.CatalogPublishLedgerID) != command.Agreement.CatalogPublishLedgerID ||
		locked.ReceiptClassification != "applied" ||
		locked.ReceiptActorID != locked.AppliedByActorID ||
		!locked.ApprovedByActorID.Valid || locked.ReceiptApprovedByActorID != locked.ApprovedByActorID.String ||
		!locked.ApprovedAt.Valid || !locked.ReceiptApprovedAt.Valid || !locked.ApprovedAt.Time.Equal(locked.ReceiptApprovedAt.Time) ||
		!locked.ReceiptCreatedAt.Valid || !locked.AppliedAt.Valid ||
		locked.ReceiptBeforeHash != command.BeforeHash || locked.ReceiptAfterHash != command.AfterHash ||
		!locked.BeforeHash.Valid || locked.BeforeHash.String != command.BeforeHash ||
		!locked.AfterHash.Valid || locked.AfterHash.String != command.AfterHash ||
		locked.ReceiptApprovedRowCount != locked.ApprovedRowCount ||
		!locked.CreatedProductCount.Valid || locked.ProductCreatedCount != locked.CreatedProductCount.Int32 ||
		!locked.UpdatedListingCount.Valid || locked.ListingUpdatedCount+locked.ListingFanoutUpdatedCount != locked.UpdatedListingCount.Int32 ||
		!locked.UpdatedStockCount.Valid || locked.StockCreatedCount+locked.StockUpdatedCount != locked.UpdatedStockCount.Int32 ||
		!locked.StockRebaseExceptionCount.Valid ||
		locked.StoredResponseState != "completed" || locked.StoredResponseStatus.Int32 != 200 ||
		len(locked.StoredResponseBody) == 0 || locked.AuditCount != 1 ||
		locked.ApplyAuditActorID != locked.StoredResponseActorID {
		return fail()
	}
	storedHash, err := storedApplyResponseHash(locked.StoredResponseBody)
	if err != nil || storedHash != command.Agreement.StoredResponseHash {
		return fail()
	}
	stored, err := decodeStoredApplyResponse(locked.StoredResponseBody)
	if err != nil {
		return fail()
	}
	appliedAt, err := time.Parse(time.RFC3339Nano, stored.Catalog.AppliedAt)
	if err != nil ||
		stored.ImportRunID != command.ImportRunID ||
		stored.ApplyLedgerID != command.Agreement.ApplyLedgerID ||
		stored.PublishLedgerID != command.Agreement.CatalogPublishLedgerID ||
		stored.CatalogPublishInputHash != command.Agreement.CatalogPublishInputHash ||
		stored.IdentityBindingSetHash != command.Agreement.IdentityBindingSetHash ||
		stored.Classification != "applied" || stored.State != ImportRunApplied ||
		expectedRunVersion == 0 || expectedApplyVersion == 0 || stored.RunVersion != expectedRunVersion || stored.ApplyVersion != expectedApplyVersion ||
		stored.Catalog.PublishLedgerID != command.Agreement.CatalogPublishLedgerID ||
		stored.Catalog.SourceImportRunID != command.ImportRunID ||
		stored.Catalog.IdentityBindingSetHash != command.Agreement.IdentityBindingSetHash ||
		stored.Catalog.BeforeHash != command.BeforeHash || stored.Catalog.AfterHash != command.AfterHash ||
		!appliedAt.Equal(locked.AppliedAt.Time.Truncate(time.Second)) ||
		stored.Catalog.RowCounts.Listing != locked.ReceiptApprovedRowCount ||
		stored.Catalog.MutationCounts.Created.Product != locked.ProductCreatedCount ||
		stored.Catalog.MutationCounts.Updated.Listing+locked.ListingFanoutUpdatedCount != locked.UpdatedListingCount.Int32 ||
		stored.Catalog.MutationCounts.Created.Stock+stored.Catalog.MutationCounts.Updated.Stock != locked.UpdatedStockCount.Int32 {
		return fail()
	}
	var auditFacts durableApplyAuditFacts
	if err := json.Unmarshal(locked.ApplyAuditSafeNew, &auditFacts); err != nil ||
		auditFacts.RunVersion != int64(stored.RunVersion) ||
		auditFacts.ApplyVersion != int64(stored.ApplyVersion) ||
		auditFacts.ApplyLedgerID != command.Agreement.ApplyLedgerID ||
		auditFacts.PublishLedgerID != command.Agreement.CatalogPublishLedgerID ||
		auditFacts.CatalogPublishInputHash != command.Agreement.CatalogPublishInputHash ||
		auditFacts.IdentityBindingSetHash != command.Agreement.IdentityBindingSetHash ||
		auditFacts.BeforeHash != command.BeforeHash || auditFacts.AfterHash != command.AfterHash ||
		auditFacts.ApprovedRowCount != locked.ApprovedRowCount ||
		auditFacts.StockRebaseExceptionCount != locked.StockRebaseExceptionCount.Int32 {
		return fail()
	}
	return stored, nil
}

// decodeStoredApplyResponse verifies the durable apply response projection
// without changing the bytes used by the stored-response hash. HTTP apply
// records are sealed as CatalogImportApplyEnvelope; older in-process callers
// may still have a raw ApplyImportResponse, so both forms are accepted.
func decodeStoredApplyResponse(body []byte) (ApplyImportResponse, error) {
	var fields map[string]json.RawMessage
	if err := decodeCatalogImportJSON(body, &fields); err != nil {
		return ApplyImportResponse{}, err
	}
	if _, enveloped := fields["data"]; enveloped {
		var envelope struct {
			Data json.RawMessage  `json:"data"`
			Meta api.ResponseMeta `json:"meta"`
		}
		if err := decodeCatalogImportJSON(body, &envelope); err != nil ||
			len(envelope.Data) == 0 || envelope.Meta.APIVersion == "" || envelope.Meta.SchemaVersion == "" {
			if err == nil {
				err = errors.New("catalog import apply envelope metadata or data missing")
			}
			return ApplyImportResponse{}, err
		}
		body = envelope.Data
	}
	var stored ApplyImportResponse
	if err := decodeCatalogImportJSON(body, &stored); err != nil {
		return ApplyImportResponse{}, err
	}
	return stored, nil
}

func recoveryEvidenceParams(ids postgresScope, evidenceID, applyLedgerID, importRunID pgtype.UUID, ledgerVersion, runVersion int64, priorState, classification, protectedRef, auditDigest, actorID, fence string, linked pgtype.UUID, fact pgtype.Text, target string) db.InsertCatalogApplyRecoveryEvidenceParams {
	return db.InsertCatalogApplyRecoveryEvidenceParams{TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, RecoveryEvidenceID: evidenceID, ApplyLedgerID: applyLedgerID, ImportRunID: importRunID, PriorLedgerVersion: ledgerVersion, PriorImportRunVersion: runVersion, PriorApplyState: priorState, Classification: classification, ProtectedActionAuditRef: protectedRef, ProtectedActionAuditDigest: auditDigest, AssertedByActorID: actorID, AttemptFenceDigest: fence, LinkedPublishLedgerID: linked, ResultFactDigest: fact, TargetApplyState: target}
}

func evidenceID(value string) pgtype.UUID {
	parsed, _ := postgresUUID(value)
	return parsed
}

func timeValue(value pgtype.Timestamptz) pgtype.Timestamptz {
	return value
}

func transitionRecoveryRun(ctx context.Context, queries *db.Queries, tx db.Tx, ids postgresScope, importRunID pgtype.UUID, run db.GetCatalogImportRunRow, state ImportRunState, appliedAt pgtype.Timestamptz) (db.TransitionCatalogImportRunRow, error) {
	return queries.TransitionCatalogImportRun(ctx, tx, db.TransitionCatalogImportRunParams{NewState: string(state), PreviewHash: run.PreviewHash, ApprovedDecisionSetHash: run.ApprovedDecisionSetHash, ProvenanceHash: run.ProvenanceHash, PreviewSummaryJson: run.PreviewSummaryJson, AcceptedRowCount: run.AcceptedRowCount, NeedsReviewRowCount: run.NeedsReviewRowCount, RejectedRowCount: run.RejectedRowCount, DuplicateCandidateCount: run.DuplicateCandidateCount, MissingPriceCount: run.MissingPriceCount, MissingStockCount: run.MissingStockCount, SuspiciousUnitCount: run.SuspiciousUnitCount, PriceAboveMrpCount: run.PriceAboveMrpCount, UnsafeImageCount: run.UnsafeImageCount, InactiveRowCount: run.InactiveRowCount, ApprovedByActorID: run.ApprovedByActorID, ApprovedAt: run.ApprovedAt, AppliedAt: appliedAt, TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID, ExpectedVersion: run.Version})
}
