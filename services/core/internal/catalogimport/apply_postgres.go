package catalogimport

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/catalog"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/orderroot"
)

const catalogApplyServiceActorID = "service:catalog-apply"

// postgresApplyTransaction is the only implementation of the coordinator's
// transaction collaborator. Every method receives the same caller-owned tx;
// neither V2-024 nor V2-068 is allowed to open another transaction.
type postgresApplyTransaction struct {
	store   *PostgresStore
	ctx     context.Context
	tx      db.Tx
	queries *db.Queries
	ids     postgresScope
	scope   Scope
	command ApprovedImportCommand
	record  idempotency.Record
	attempt string

	locked       db.LockCatalogImportApprovalAndPendingApplyRow
	run          db.GetCatalogImportRunRow
	approvedRows []db.ListCatalogImportApprovedRowsRow
	bindings     []db.ListCatalogIdentityBindingsForRunRow

	publisher  *catalog.CatalogPublishTransaction
	prepared   *catalog.PreparedCatalogPublish
	verified   *catalog.ApplyIdentityVerification
	stockInput []catalog.CatalogStockRebaseInput
	stockRows  []catalog.CatalogStockProjectionResult
	exceptions int32

	catalogResponse catalog.PublishApplyResponse
	result          ApplyImportResponse
	sealed          SealedApplyResult
	applyingVersion int64
}

func (store *PostgresStore) ApplyApprovedImport(ctx context.Context, scope Scope, command ApprovedImportCommand) (SealedApplyResult, error) {
	var result SealedApplyResult
	err := store.withTenant(ctx, scope, func(ctx context.Context, tx db.Tx, queries *db.Queries, ids postgresScope) error {
		transaction := &postgresApplyTransaction{
			store: store, ctx: ctx, tx: tx, queries: queries, ids: ids, scope: scope, command: command,
		}
		sealed, err := runApplyTransaction(ctx, transaction)
		if err != nil {
			return err
		}
		result = sealed
		return nil
	})
	return result, err
}

func (transaction *postgresApplyTransaction) Begin(ctx context.Context) (SealedApplyResult, bool, error) {
	requestHash, err := approvedImportRequestHash(transaction.scope, transaction.command)
	if err != nil {
		return SealedApplyResult{}, false, err
	}
	if transaction.command.CanonicalRequestHash != "" && transaction.command.CanonicalRequestHash != requestHash {
		return SealedApplyResult{}, false, idempotency.ErrWrongRequestHash
	}
	transaction.command.CanonicalRequestHash = requestHash
	transaction.record = transaction.store.mutationRecord(transaction.scope, applyIdempotencyScope, transaction.command.IdempotencyKey, requestHash, transaction.command.ImportRunID)
	transaction.record.ResourceType = "catalog_import_run"
	transaction.record.ResourceID = transaction.command.ImportRunID
	replayed, attemptID, isReplay, err := beginWorkflowMutation[ApplyImportResponse](
		ctx, transaction.store.idempotency, transaction.tx, transaction.record, 200,
		func(value ApplyImportResponse) bool {
			return value.ImportRunID == transaction.command.ImportRunID &&
				value.ApplyLedgerID == transaction.command.ApplyLedgerID &&
				value.IdentityBindingSetHash == transaction.command.IdentityBindingSetHash &&
				value.State == ImportRunApplied && value.RunVersion > transaction.command.ExpectedRunVersion
		},
	)
	if err != nil {
		return SealedApplyResult{}, false, err
	}
	if isReplay {
		if err := transaction.verifyDurableReplay(ctx, replayed); err != nil {
			return SealedApplyResult{}, false, err
		}
		body := catalogImportReplayBody(ctx)
		if len(body) == 0 {
			var marshalErr error
			body, marshalErr = json.Marshal(replayed)
			if marshalErr != nil {
				return SealedApplyResult{}, false, marshalErr
			}
		}
		sealed, sealErr := NewSealedApplyResult(200, body)
		if sealErr != nil {
			return SealedApplyResult{}, false, sealErr
		}
		transaction.result = replayed
		transaction.sealed = sealed
		return sealed, true, nil
	}
	transaction.attempt = attemptID
	return SealedApplyResult{}, false, nil
}

func (transaction *postgresApplyTransaction) verifyDurableReplay(ctx context.Context, value ApplyImportResponse) error {
	applyLedgerID, err := postgresUUID(transaction.command.ApplyLedgerID)
	if err != nil {
		return err
	}
	outcome, err := transaction.queries.GetCatalogApplyOutcome(ctx, transaction.tx, db.GetCatalogApplyOutcomeParams{
		TenantID: transaction.ids.tenantID, StoreID: transaction.ids.storeID, OutletID: transaction.ids.outletID,
		ApplyLedgerID: applyLedgerID,
	})
	if err != nil {
		return err
	}
	importRunID, err := postgresUUID(transaction.command.ImportRunID)
	if err != nil {
		return err
	}
	run, err := transaction.queries.GetCatalogImportRun(ctx, transaction.tx, db.GetCatalogImportRunParams{
		TenantID: transaction.ids.tenantID, StoreID: transaction.ids.storeID, OutletID: transaction.ids.outletID,
		ImportRunID: importRunID,
	})
	if err != nil {
		return err
	}
	if outcome.ApplyState != "applied" || run.State != string(ImportRunApplied) ||
		postgresUUIDString(outcome.ApplyLedgerID) != transaction.command.ApplyLedgerID || postgresUUIDString(outcome.ImportRunID) != transaction.command.ImportRunID ||
		postgresUUIDString(outcome.CatalogPublishLedgerID) != value.PublishLedgerID || postgresUUIDString(outcome.PublishLedgerID) != value.PublishLedgerID ||
		!outcome.CatalogPublishInputHash.Valid || outcome.CatalogPublishInputHash.String != value.CatalogPublishInputHash ||
		outcome.ApprovedPreviewHash != transaction.command.PreviewHash || outcome.ApprovedDecisionSetHash != transaction.command.ApprovedDecisionSetHash ||
		outcome.ApprovedProvenanceHash != transaction.command.ProvenanceHash || outcome.Version != int64(value.ApplyVersion) ||
		run.Version != int64(value.RunVersion) || run.IdentityBindingSetHash.String != transaction.command.IdentityBindingSetHash ||
		value.Catalog.IdentityBindingSetHash != transaction.command.IdentityBindingSetHash ||
		!outcome.BeforeHash.Valid || outcome.BeforeHash.String != value.Catalog.BeforeHash ||
		!outcome.AfterHash.Valid || outcome.AfterHash.String != value.Catalog.AfterHash {
		return applyFailedProblem()
	}
	return nil
}

func (transaction *postgresApplyTransaction) LockApprovedInput(ctx context.Context) error {
	importRunID, err := postgresUUID(transaction.command.ImportRunID)
	if err != nil {
		return err
	}
	locked, err := transaction.queries.LockCatalogImportApprovalAndPendingApply(ctx, transaction.tx, db.LockCatalogImportApprovalAndPendingApplyParams{
		TenantID: transaction.ids.tenantID, StoreID: transaction.ids.storeID, OutletID: transaction.ids.outletID, ImportRunID: importRunID,
	})
	if err != nil {
		return err
	}
	transaction.locked = locked
	if !validApplyLock(transaction.command, locked, transaction.scope.ActorID, transaction.store.approvalPolicy) {
		log.Printf("catalog_import_apply rejected phase=approved_lock")
		return stalePreviewProblem()
	}
	transaction.run, err = transaction.queries.GetCatalogImportRun(ctx, transaction.tx, db.GetCatalogImportRunParams{
		TenantID: transaction.ids.tenantID, StoreID: transaction.ids.storeID, OutletID: transaction.ids.outletID, ImportRunID: importRunID,
	})
	if err != nil {
		return err
	}
	rows, err := transaction.queries.ListCatalogImportApprovedRows(ctx, transaction.tx, db.ListCatalogImportApprovedRowsParams{
		TenantID: transaction.ids.tenantID, StoreID: transaction.ids.storeID, OutletID: transaction.ids.outletID, ImportRunID: importRunID,
	})
	if err != nil {
		return err
	}
	bindings, err := transaction.queries.ListCatalogIdentityBindingsForRun(ctx, transaction.tx, db.ListCatalogIdentityBindingsForRunParams{
		TenantID: transaction.ids.tenantID, StoreID: transaction.ids.storeID, OutletID: transaction.ids.outletID, ImportRunID: importRunID,
	})
	if err != nil {
		return err
	}
	transaction.approvedRows, transaction.bindings = rows, bindings
	if int32(len(rows)) != locked.EvidenceApprovedRowCount {
		log.Printf("catalog_import_apply rejected phase=approved_row_count")
		return stalePreviewProblem()
	}
	bindingSetRunVersion, err := applyBindingSetRunVersion(locked.EvidenceImportRunVersion)
	if err != nil {
		log.Printf("catalog_import_apply rejected phase=binding_set_version")
		return err
	}
	if err := validateApplyIdentityRows(transaction.scope, transaction.command, bindingSetRunVersion, rows, bindings); err != nil {
		log.Printf("catalog_import_apply rejected phase=identity_rows")
		return err
	}
	if transaction.run.State == string(ImportRunApplying) {
		if transaction.command.ExpectedAttemptFenceDigest == "" || transaction.command.ExpectedAttemptFenceDigest != locked.AttemptFenceDigest {
			log.Printf("catalog_import_apply rejected phase=recovery_fence")
			return stalePreviewProblem()
		}
		transaction.applyingVersion = transaction.run.Version
		return nil
	}
	applying, err := transaction.transitionRun(ctx, ImportRunApplying, transaction.run.Version)
	if err != nil {
		log.Printf("catalog_import_apply rejected phase=transition_applying")
		return err
	}
	transaction.applyingVersion = applying.Version
	transaction.run.Version = applying.Version
	return nil
}

func (transaction *postgresApplyTransaction) PrepareCatalog(ctx context.Context) error {
	publisher, err := catalog.BindCatalogPublish(ctx, transaction.tx, catalog.PublishApplyScope{
		TenantID: transaction.scope.TenantID, StoreID: transaction.scope.StoreID, OutletID: transaction.scope.OutletID,
		RequestID: transaction.scope.RequestID, ActorID: transaction.locked.ApplyAppliedByActorID,
	})
	if err != nil {
		return err
	}
	transaction.publisher = publisher
	rows, frozen, err := transaction.publishRows()
	if err != nil {
		return err
	}
	approvedAt := transaction.locked.ApprovedAt.Time.UTC()
	command := catalog.CatalogPublishCommand{
		SourceImportRunID:   transaction.command.ImportRunID,
		ApprovedEvidenceRef: transaction.locked.ApprovedEvidenceRef, ApprovedEvidenceHash: transaction.locked.ApprovedEvidenceHash,
		ApprovedByActorID: transaction.locked.EvidenceApprovedByActorID, ApprovedAt: approvedAt,
		ReceiptKeyHash: audit.SafeIdempotencyReference(transaction.command.IdempotencyKey), ApplyLedgerID: transaction.command.ApplyLedgerID,
		IdentityBindingSetHash: transaction.command.IdentityBindingSetHash, FrozenIdentities: frozen, Rows: rows,
	}
	prepared, err := publisher.Prepare(ctx, command)
	if err != nil {
		return err
	}
	transaction.prepared = prepared
	return nil
}

func (transaction *postgresApplyTransaction) RecheckCatalogIdentities(ctx context.Context) error {
	verified, err := transaction.publisher.RecheckFrozenIdentities(ctx, transaction.prepared)
	if err != nil {
		return err
	}
	transaction.verified = verified
	return nil
}

func (transaction *postgresApplyTransaction) ApplyCatalog(ctx context.Context) error {
	return transaction.publisher.ApplyCatalog(ctx, transaction.prepared, transaction.verified)
}

func (transaction *postgresApplyTransaction) LockStock(ctx context.Context) error {
	inputs, err := transaction.publisher.StockRebaseInputs(transaction.prepared)
	if err != nil {
		return err
	}
	transaction.stockInput = inputs
	return nil
}

func (transaction *postgresApplyTransaction) RebaseStock(ctx context.Context) error {
	byListing := make(map[string]db.ListCatalogImportApprovedRowsRow, len(transaction.approvedRows))
	byDecision := make(map[string]db.ListCatalogIdentityBindingsForRunRow, len(transaction.bindings))
	for _, binding := range transaction.bindings {
		byDecision[postgresUUIDString(binding.DecisionID)] = binding
	}
	for _, row := range transaction.approvedRows {
		binding, ok := byDecision[postgresUUIDString(row.DecisionID)]
		if !ok {
			return applyFailedProblem()
		}
		byListing[catalogIdentityBindingFromListRow(binding).Listing.EntityID] = row
	}
	results := make([]catalog.CatalogStockProjectionResult, 0, len(transaction.stockInput))
	for _, input := range transaction.stockInput {
		listingID, err := postgresUUID(input.ListingID)
		if err != nil {
			return err
		}
		sourceImportRunID, err := postgresUUID(input.SourceImportRunID)
		if err != nil {
			return err
		}
		snapshot, err := transaction.queries.LockV2068StockSnapshot(ctx, transaction.tx, db.LockV2068StockSnapshotParams{TenantID: transaction.ids.tenantID, StoreID: transaction.ids.storeID, OutletID: transaction.ids.outletID, ListingID: listingID})
		if err != nil {
			return err
		}
		if snapshot.ListingID.String() != input.ListingID || snapshot.StockSnapshotID.String() != input.StockSnapshotID || snapshot.Version != input.ExpectedSnapshotVersion {
			return applyFailedProblem()
		}
		account, err := transaction.queries.LockV2068StockAccount(ctx, transaction.tx, db.LockV2068StockAccountParams{TenantID: transaction.ids.tenantID, StoreID: transaction.ids.storeID, OutletID: transaction.ids.outletID, ListingID: listingID})
		if err != nil {
			return err
		}
		row, ok := byListing[input.ListingID]
		if !ok {
			return applyFailedProblem()
		}
		provenance, err := decodeObservation(row.ObservationProvenanceJson)
		if err != nil {
			return err
		}
		if err := VerifyObservationProvenanceHash(provenance, row.ObservationProvenanceHash); err != nil {
			return err
		}
		candidate, err := decodeCandidate(row.NormalizedApprovedJson)
		if err != nil {
			return err
		}
		imported := candidate.Fields[CandidateFieldStockQuantity]
		if imported == "" {
			return invalidDomainValue("stock_quantity", "required")
		}
		current, err := currentStockSource(account)
		if err != nil {
			return err
		}
		sourceFactID, err := deterministicStockFactID(transaction.command.ImportRunID, row.DecisionID.String(), input.ListingID)
		if err != nil {
			return err
		}
		sourceVersion := int64(1)
		if current.Known {
			if current.Fact.Version == math.MaxInt64 {
				return &orderroot.StockRebaseError{Problem: orderroot.StockRebaseArithmeticOverflow}
			}
			sourceVersion = current.Fact.Version + 1
		}
		source := orderroot.StockSourceFact{
			ObservedAt: provenance.NormalizedAt.UTC(), ObservationPrecision: string(provenance.Precision),
			ProvenanceKind: string(provenance.Kind), ProvenanceHash: provenance.EvidenceHash,
			FactID: sourceFactID, Version: sourceVersion,
		}
		decision, err := orderroot.DecideStockRebase(orderroot.StockRebaseInput{
			CurrentSource: current, ImportedOnHand: imported,
			ActiveUnfulfilledCommitments:              formatWholePack(account.ActiveUnfulfilledCommitments),
			FulfilledConsumptionAfterSourceObservedAt: formatWholePack(account.FulfilledConsumptionAfterSourceObservedAt),
			OnlineSuppressed:                          account.OnlineSuppressedAt.Valid,
			AccountVersion:                            account.Version, ProjectionVersion: snapshot.Version,
			Source: source,
		}, transaction.store.currentTime())
		if err != nil {
			return err
		}
		if decision.Replay {
			if err := transaction.verifyStockReplay(ctx, input, account, snapshot, current, decision); err != nil {
				return err
			}
			if decision.Overcommitted {
				transaction.exceptions++
			}
			results = append(results, catalog.CatalogStockProjectionResult{
				ListingID: input.ListingID, ExpectedVersion: decision.ProjectionVersion,
				ExpectedQuantity: decision.ProjectedQuantity, ExpectedStockState: decision.ProjectedStockState,
				SourceFactDigest: catalog.CatalogStockSourceFactDigest(input.SourceImportRunID, input.SourceObservedAt),
			})
			continue
		}
		updatedAccount, err := transaction.queries.UpdateV2068StockAccountRebase(ctx, transaction.tx, db.UpdateV2068StockAccountRebaseParams{
			ImportedOnHand: decision.ImportedOnHand, AvailableToSell: decision.AvailableToSell,
			SourceObservedAt: pgtype.Timestamptz{Time: provenance.NormalizedAt.UTC(), Valid: true}, SourceProvenanceKind: string(provenance.Kind), SourceProvenanceHash: provenance.EvidenceHash, SourceFactID: sourceFactID, SourceVersion: sourceVersion, UpdatedAt: pgtype.Timestamptz{Time: transaction.store.currentTime(), Valid: true},
			TenantID: transaction.ids.tenantID, StoreID: transaction.ids.storeID, OutletID: transaction.ids.outletID, ListingID: listingID, ExpectedVersion: account.Version,
			PreservedActiveUnfulfilledCommitments: decision.ActiveUnfulfilledCommitments, PreservedFulfilledConsumptionAfterSourceObservedAt: decision.FulfilledConsumptionAfterSourceObservedAt,
		})
		if err != nil {
			return err
		}
		if updatedAccount.Version != decision.AccountVersion {
			return applyFailedProblem()
		}
		if decision.Overcommitted {
			exception, insertErr := transaction.queries.InsertV2068StockOvercommitmentException(ctx, transaction.tx, db.InsertV2068StockOvercommitmentExceptionParams{
				TenantID: transaction.ids.tenantID, StoreID: transaction.ids.storeID, OutletID: transaction.ids.outletID, ExceptionID: deterministicStockExceptionUUID(transaction.command.ApplyLedgerID, input.ListingID, sourceFactID), ListingID: listingID, SourceFactID: sourceFactID, SourceProvenanceHash: provenance.EvidenceHash, ImportedOnHand: decision.ImportedOnHand, ActiveUnfulfilledCommitments: decision.ActiveUnfulfilledCommitments, FulfilledConsumptionAfterSourceObservedAt: decision.FulfilledConsumptionAfterSourceObservedAt,
			})
			err = insertErr
			if err != nil {
				return err
			}
			if !exception.ExactMatch {
				return applyFailedProblem()
			}
			transaction.exceptions++
		}
		projection, err := transaction.queries.UpdateV2068StockProjection(ctx, transaction.tx, db.UpdateV2068StockProjectionParams{
			QuantityAvailable: decision.ProjectedQuantity, StockState: decision.ProjectedStockState, SourceImportRunID: sourceImportRunID, FreshnessAt: pgtype.Timestamptz{Time: input.SourceObservedAt.UTC(), Valid: true}, UpdatedAt: pgtype.Timestamptz{Time: transaction.store.currentTime(), Valid: true}, TenantID: transaction.ids.tenantID, StoreID: transaction.ids.storeID, OutletID: transaction.ids.outletID, ListingID: listingID, ExpectedVersion: snapshot.Version,
		})
		if err != nil {
			return err
		}
		if projection.Version != decision.ProjectionVersion {
			return applyFailedProblem()
		}
		verified, err := transaction.queries.VerifyV2068StockRebaseResult(ctx, transaction.tx, db.VerifyV2068StockRebaseResultParams{TenantID: transaction.ids.tenantID, StoreID: transaction.ids.storeID, OutletID: transaction.ids.outletID, ListingID: listingID})
		if err != nil {
			return err
		}
		if verified.AccountVersion != decision.AccountVersion || verified.ProjectionVersion != decision.ProjectionVersion || verified.QuantityAvailable != decision.ProjectedQuantity || verified.StockState != decision.ProjectedStockState {
			return applyFailedProblem()
		}
		results = append(results, catalog.CatalogStockProjectionResult{ListingID: input.ListingID, ExpectedVersion: decision.ProjectionVersion, ExpectedQuantity: decision.ProjectedQuantity, ExpectedStockState: decision.ProjectedStockState, SourceFactDigest: catalog.CatalogStockSourceFactDigest(input.SourceImportRunID, input.SourceObservedAt)})
	}
	transaction.stockRows = results
	return nil
}

func (transaction *postgresApplyTransaction) FinalizeCatalog(ctx context.Context) error {
	verification, err := catalog.NewCatalogStockProjectionVerification(catalog.CatalogScope{TenantID: transaction.scope.TenantID, StoreID: transaction.scope.StoreID, OutletID: transaction.scope.OutletID}, transaction.stockRows)
	if err != nil {
		return err
	}
	response, err := transaction.publisher.Finalize(ctx, transaction.prepared, verification)
	if err != nil {
		return err
	}
	transaction.catalogResponse = response
	return nil
}

func (transaction *postgresApplyTransaction) LinkApplyOutcome(ctx context.Context) error {
	applyLedgerID, err := postgresUUID(transaction.command.ApplyLedgerID)
	if err != nil {
		return err
	}
	importRunID, err := postgresUUID(transaction.command.ImportRunID)
	if err != nil {
		return err
	}
	catalogInputHash, err := transaction.publisher.InputHash(transaction.prepared)
	if err != nil {
		return err
	}
	publishLedgerID, err := postgresUUID(transaction.catalogResponse.PublishLedgerID)
	if err != nil {
		return err
	}
	linked, err := transaction.queries.LinkCatalogApplyOutcome(ctx, transaction.tx, db.LinkCatalogApplyOutcomeParams{
		CreatedProductCount: transaction.catalogResponse.MutationCounts.Created.Product, UpdatedListingCount: transaction.catalogResponse.MutationCounts.Updated.Listing + transaction.catalogResponse.MutationCounts.ListingFanoutUpdatedCount(), UpdatedStockCount: transaction.catalogResponse.MutationCounts.Created.Stock + transaction.catalogResponse.MutationCounts.Updated.Stock, StockRebaseExceptionCount: transaction.exceptions, BeforeHash: transaction.catalogResponse.BeforeHash, AfterHash: transaction.catalogResponse.AfterHash, CatalogPublishLedgerID: publishLedgerID, CatalogPublishInputHash: catalogInputHash, AppliedAt: pgtype.Timestamptz{Time: transaction.store.currentTime(), Valid: true}, TenantID: transaction.ids.tenantID, StoreID: transaction.ids.storeID, OutletID: transaction.ids.outletID, ApplyLedgerID: applyLedgerID, ImportRunID: importRunID, ExpectedVersion: transaction.locked.ApplyVersion,
	})
	if err != nil {
		return err
	}
	appliedRun, err := transaction.transitionRun(ctx, ImportRunApplied, transaction.applyingVersion)
	if err != nil {
		return err
	}
	transaction.result = ApplyImportResponse{ImportRunID: transaction.command.ImportRunID, ApplyLedgerID: transaction.command.ApplyLedgerID, PublishLedgerID: transaction.catalogResponse.PublishLedgerID, CatalogPublishInputHash: catalogInputHash, IdentityBindingSetHash: transaction.command.IdentityBindingSetHash, Classification: transaction.catalogResponse.Classification, State: ImportRunApplied, RunVersion: uint64(appliedRun.Version), ApplyVersion: uint64(linked.Version), Catalog: transaction.catalogResponse}
	if err := transaction.store.audit.WriteAuditTx(ctx, transaction.tx, audit.Entry{
		TenantID: transaction.scope.TenantID, RequestID: transaction.scope.RequestID,
		ActorType: "tenant_member", ActorID: transaction.scope.ActorID, Capability: string(CapabilityApply),
		Action: "catalog_import.applied", TargetType: "catalog_import_run", TargetID: transaction.command.ImportRunID,
		Decision: "allow", Reason: "atomic_catalog_stock_apply", IdempotencyScope: applyIdempotencyScope,
		SafeNew: map[string]any{
			"run_version": appliedRun.Version, "apply_version": linked.Version,
			"apply_ledger_id": transaction.command.ApplyLedgerID, "publish_ledger_id": transaction.catalogResponse.PublishLedgerID,
			"catalog_publish_input_hash": catalogInputHash, "identity_binding_set_hash": transaction.command.IdentityBindingSetHash,
			"before_hash": transaction.catalogResponse.BeforeHash, "after_hash": transaction.catalogResponse.AfterHash,
			"approved_row_count": transaction.catalogResponse.RowCounts.Listing, "stock_rebase_exception_count": transaction.exceptions,
		}, RetentionClass: audit.RetentionClassOperationalAudit, CreatedAt: transaction.store.currentTime(),
		OperationID: "catalog_import.apply", HighRiskAbortable: true,
	}); err != nil {
		return err
	}
	return nil
}

func (transaction *postgresApplyTransaction) SealResponse(ctx context.Context) (SealedApplyResult, error) {
	body, err := completeWorkflowMutation(ctx, transaction.store.idempotency, transaction.tx, transaction.record, transaction.attempt, 200, transaction.result)
	if err != nil {
		return SealedApplyResult{}, err
	}
	sealed, err := NewSealedApplyResult(200, body)
	if err != nil {
		return SealedApplyResult{}, err
	}
	transaction.sealed = sealed
	return sealed, nil
}

func validApplyLock(command ApprovedImportCommand, locked db.LockCatalogImportApprovalAndPendingApplyRow, actorID string, approvalPolicy ApprovalPolicy) bool {
	validRunState := locked.State == string(ImportRunApproved) || locked.State == string(ImportRunApplying)
	if locked.State == string(ImportRunApplying) && (command.ExpectedAttemptFenceDigest == "" || command.ExpectedAttemptFenceDigest != locked.AttemptFenceDigest) {
		return false
	}
	validEvidenceVersion := locked.EvidenceImportRunVersion == int64(command.ExpectedRunVersion) && locked.ApplyImportRunVersion == int64(command.ExpectedRunVersion)
	if locked.State == string(ImportRunApplying) {
		// Recovery increments the run CAS version but keeps the immutable
		// approval/ledger import version unchanged.  Bind both facts to the
		// ledger's original approval version while requiring a current fenced
		// applying version above it.
		validEvidenceVersion = locked.EvidenceImportRunVersion > 0 &&
			locked.EvidenceImportRunVersion == locked.ApplyImportRunVersion &&
			locked.ApplyImportRunVersion < int64(command.ExpectedRunVersion)
	}
	validOperatorSeparation := approvalPolicy.AllowCreatorApproval ||
		(locked.ApprovedByActorID.String != actorID && locked.EvidenceApprovedByActorID != actorID)
	return validRunState && locked.ApplyState == "pending" &&
		locked.ImportRunVersion == int64(command.ExpectedRunVersion) && locked.ApplyVersion == int64(command.ExpectedApplyVersion) &&
		locked.PreviewHash.Valid && locked.PreviewHash.String == command.PreviewHash &&
		locked.ApprovedDecisionSetHash.Valid && locked.ApprovedDecisionSetHash.String == command.ApprovedRowsHash &&
		locked.ApprovedDecisionSetHash.String == command.ApprovedDecisionSetHash &&
		locked.ApprovedRowsHash == command.CatalogPublishRowsHash &&
		locked.ProvenanceHash.Valid && locked.ProvenanceHash.String == command.ProvenanceHash &&
		locked.IdentityBindingSetHash.Valid && locked.IdentityBindingSetHash.String == command.IdentityBindingSetHash &&
		locked.ApprovedEvidenceHash == command.ApprovalEvidenceHash &&
		locked.EvidencePreviewHash == command.PreviewHash && locked.EvidenceDecisionSetHash == command.ApprovedDecisionSetHash &&
		locked.EvidenceProvenanceHash == command.ProvenanceHash && validEvidenceVersion &&
		locked.EvidenceIdentityContractVersion.Valid && locked.EvidenceIdentityContractVersion.Int16 == 1 &&
		locked.EvidenceIdentityBindingSetHash.Valid && locked.EvidenceIdentityBindingSetHash.String == command.IdentityBindingSetHash &&
		locked.ApplyIdentityContractVersion.Valid && locked.ApplyIdentityContractVersion.Int16 == 1 &&
		locked.ApplyIdentityBindingSetHash.Valid && locked.ApplyIdentityBindingSetHash.String == command.IdentityBindingSetHash &&
		locked.EvidenceApplyLedgerID.Valid && locked.ApplyLedgerID.Valid &&
		postgresUUIDString(locked.EvidenceApplyLedgerID) == command.ApplyLedgerID && postgresUUIDString(locked.ApplyLedgerID) == command.ApplyLedgerID &&
		locked.ApprovedByActorID.Valid && locked.ApprovedByActorID.String == locked.EvidenceApprovedByActorID &&
		locked.ApplyAppliedByActorID == catalogApplyServiceActorID &&
		locked.ApplyAppliedByActorID != locked.ApprovedByActorID.String &&
		validOperatorSeparation &&
		locked.ApprovedAt.Valid && locked.EvidenceApprovedAt.Valid && locked.ApprovedAt.Time.Equal(locked.EvidenceApprovedAt.Time)
}

func (transaction *postgresApplyTransaction) transitionRun(ctx context.Context, state ImportRunState, expected int64) (db.TransitionCatalogImportRunRow, error) {
	appliedAt := pgtype.Timestamptz{}
	if state == ImportRunApplied {
		appliedAt = pgtype.Timestamptz{Time: transaction.store.currentTime(), Valid: true}
	}
	return transaction.queries.TransitionCatalogImportRun(ctx, transaction.tx, db.TransitionCatalogImportRunParams{
		NewState:                string(state),
		PreviewHash:             transaction.locked.PreviewHash,
		ApprovedDecisionSetHash: transaction.locked.ApprovedDecisionSetHash,
		ProvenanceHash:          transaction.locked.ProvenanceHash,
		PreviewSummaryJson:      transaction.run.PreviewSummaryJson,
		AcceptedRowCount:        transaction.run.AcceptedRowCount,
		NeedsReviewRowCount:     transaction.run.NeedsReviewRowCount,
		RejectedRowCount:        transaction.run.RejectedRowCount,
		DuplicateCandidateCount: transaction.run.DuplicateCandidateCount,
		MissingPriceCount:       transaction.run.MissingPriceCount,
		MissingStockCount:       transaction.run.MissingStockCount,
		SuspiciousUnitCount:     transaction.run.SuspiciousUnitCount,
		PriceAboveMrpCount:      transaction.run.PriceAboveMrpCount,
		UnsafeImageCount:        transaction.run.UnsafeImageCount,
		InactiveRowCount:        transaction.run.InactiveRowCount,
		ApprovedByActorID:       transaction.run.ApprovedByActorID,
		ApprovedAt:              transaction.run.ApprovedAt,
		AppliedAt:               appliedAt,
		TenantID:                transaction.ids.tenantID,
		StoreID:                 transaction.ids.storeID,
		OutletID:                transaction.ids.outletID,
		ImportRunID:             transaction.locked.ImportRunID,
		ExpectedVersion:         expected,
	})
}

func applyBindingSetRunVersion(evidenceImportRunVersion int64) (uint64, error) {
	if evidenceImportRunVersion <= 1 {
		return 0, stalePreviewProblem()
	}
	return uint64(evidenceImportRunVersion - 1), nil
}

func validateApplyIdentityRows(scope Scope, command ApprovedImportCommand, bindingSetRunVersion uint64, rows []db.ListCatalogImportApprovedRowsRow, bindings []db.ListCatalogIdentityBindingsForRunRow) error {
	if len(rows) == 0 || len(rows) != len(bindings) {
		return stalePreviewProblem()
	}
	byDecision := make(map[string]db.ListCatalogIdentityBindingsForRunRow, len(bindings))
	for _, raw := range bindings {
		if raw.BindingState != "frozen" && raw.BindingState != "active" {
			return stalePreviewProblem()
		}
		binding := catalogIdentityBindingFromListRow(raw)
		if err := ValidateCatalogIdentityBinding(scope, binding); err != nil {
			return stalePreviewProblem()
		}
		byDecision[postgresUUIDString(raw.DecisionID)] = raw
	}
	for _, row := range rows {
		raw, ok := byDecision[postgresUUIDString(row.DecisionID)]
		if !ok || !applyApprovedDecisionRowMatches(row, raw) {
			return stalePreviewProblem()
		}
	}
	if bindingSetRunVersion == 0 {
		return stalePreviewProblem()
	}
	computed, err := ComputeCatalogIdentityBindingSetHash(scope, command.ImportRunID, bindingSetRunVersion, func() []CatalogIdentityBinding {
		values := make([]CatalogIdentityBinding, 0, len(bindings))
		for _, raw := range bindings {
			values = append(values, catalogIdentityBindingFromListRow(raw))
		}
		return values
	}())
	if err != nil || computed != command.IdentityBindingSetHash {
		return stalePreviewProblem()
	}
	return nil
}

// applyApprovedDecisionRowMatches compares only the durable decision
// coordinates. RowHash is the source-coordinate hash; binding.ApprovedRowHash
// is the canonical approved candidate hash and intentionally belongs to a
// different domain.
func applyApprovedDecisionRowMatches(row db.ListCatalogImportApprovedRowsRow, binding db.ListCatalogIdentityBindingsForRunRow) bool {
	return (row.Decision == string(DecisionAccept) || row.Decision == string(DecisionEditAccept)) &&
		row.RowVersion == binding.DecisionVersion &&
		row.StagedRowID.String() == binding.StagedRowID.String() &&
		row.RowHash != ""
}

func (transaction *postgresApplyTransaction) publishRows() ([]catalog.PublishApplyRow, catalog.FrozenCatalogIdentitySet, error) {
	byDecision := make(map[string]db.ListCatalogIdentityBindingsForRunRow, len(transaction.bindings))
	for _, binding := range transaction.bindings {
		byDecision[postgresUUIDString(binding.DecisionID)] = binding
	}
	rows := make([]catalog.PublishApplyRow, 0, len(transaction.approvedRows))
	frozen := catalog.FrozenCatalogIdentitySet{IdentityBindingSetHash: transaction.command.IdentityBindingSetHash, Rows: make([]catalog.FrozenCatalogIdentityRow, 0, len(transaction.bindings))}
	for _, approved := range transaction.approvedRows {
		binding, ok := byDecision[postgresUUIDString(approved.DecisionID)]
		if !ok {
			return nil, catalog.FrozenCatalogIdentitySet{}, stalePreviewProblem()
		}
		candidate, err := decodeCandidate(approved.NormalizedApprovedJson)
		if err != nil {
			return nil, catalog.FrozenCatalogIdentitySet{}, err
		}
		provenance, err := decodeObservation(approved.ObservationProvenanceJson)
		if err != nil {
			return nil, catalog.FrozenCatalogIdentitySet{}, err
		}
		if err := VerifyObservationProvenanceHash(provenance, approved.ObservationProvenanceHash); err != nil {
			return nil, catalog.FrozenCatalogIdentitySet{}, err
		}
		bindingValue := catalogIdentityBindingFromListRow(binding)
		row, err := buildPublishRow(transaction.command.ImportRunID, bindingValue, candidate, provenance)
		if err != nil {
			return nil, catalog.FrozenCatalogIdentitySet{}, err
		}
		rows = append(rows, row)
		frozen.Rows = append(frozen.Rows, catalog.FrozenCatalogIdentityRow{BindingID: bindingValue.BindingID, BindingHash: bindingValue.BindingHash, BindingVersion: bindingValue.BindingVersion, ApprovedRowHash: bindingValue.ApprovedRowHash, Category: frozenEntity(bindingValue.Category), Product: frozenEntity(bindingValue.Product), Listing: frozenEntity(bindingValue.Listing), Stock: frozenEntity(bindingValue.Stock)})
	}
	return rows, frozen, nil
}

func buildPublishRow(importRunID string, binding CatalogIdentityBinding, candidate NormalizedCandidate, provenance ObservationProvenance) (catalog.PublishApplyRow, error) {
	get := func(field CandidateField) (string, error) {
		value := strings.TrimSpace(candidate.Fields[field])
		if value == "" {
			return "", invalidDomainValue(string(field), "required")
		}
		return value, nil
	}
	categoryName := binding.Category.ApprovedName
	if binding.Category.Disposition == catalog.CatalogIdentityCreateNew {
		var err error
		categoryName, err = get(CandidateFieldCategoryHint)
		if err != nil {
			return catalog.PublishApplyRow{}, err
		}
	}
	productName := binding.Product.ApprovedName
	if binding.Product.Disposition == catalog.CatalogIdentityCreateNew {
		var err error
		productName, err = get(CandidateFieldProductName)
		if err != nil {
			return catalog.PublishApplyRow{}, err
		}
	}
	packSize, err := get(CandidateFieldPackSize)
	if err != nil {
		return catalog.PublishApplyRow{}, err
	}
	unit, err := get(CandidateFieldUnitOfMeasure)
	if err != nil {
		return catalog.PublishApplyRow{}, err
	}
	sellingText, err := get(CandidateFieldSellingPricePaise)
	if err != nil {
		return catalog.PublishApplyRow{}, err
	}
	selling, err := strconv.ParseInt(sellingText, 10, 64)
	if err != nil {
		return catalog.PublishApplyRow{}, err
	}
	mrpText := strings.TrimSpace(candidate.Fields[CandidateFieldMRPPaise])
	var mrp *int64
	if mrpText != "" {
		value, parseErr := strconv.ParseInt(mrpText, 10, 64)
		if parseErr != nil {
			return catalog.PublishApplyRow{}, parseErr
		}
		mrp = &value
	}
	quantity, err := get(CandidateFieldStockQuantity)
	if err != nil {
		return catalog.PublishApplyRow{}, err
	}
	kindText, err := get(CandidateFieldCatalogKind)
	if err != nil {
		return catalog.PublishApplyRow{}, err
	}
	imageState := strings.TrimSpace(candidate.Fields[CandidateFieldPrimaryImageState])
	if imageState == "" {
		imageState = string(catalog.PrimaryImageStatePending)
	}
	active := true
	if value := strings.TrimSpace(candidate.Fields[CandidateFieldActive]); value != "" {
		active, err = strconv.ParseBool(value)
		if err != nil {
			return catalog.PublishApplyRow{}, err
		}
	}
	imageReady := imageState == string(catalog.PrimaryImageStateReady) &&
		strings.TrimSpace(candidate.Fields[CandidateFieldImageUploadID]) != ""
	version := func(expected uint64) int64 {
		if expected == 0 {
			return 1
		}
		return int64(expected)
	}
	return catalog.PublishApplyRow{BindingID: binding.BindingID, ApprovedRowHash: binding.ApprovedRowHash, Category: catalog.PublishCategoryInput{CategoryID: binding.Category.EntityID, DisplayName: categoryName, Status: string(catalog.CategoryStatusActive)}, Product: catalog.PublishProductInput{ProductID: binding.Product.EntityID, DisplayName: productName, Brand: candidate.Fields[CandidateFieldBrand], PackSize: packSize, UnitOfMeasure: unit, Barcode: candidate.Fields[CandidateFieldBarcode], LocalSKU: candidate.Fields[CandidateFieldItemCode], ImageUploadID: candidate.Fields[CandidateFieldImageUploadID], Status: string(catalog.ProductStatusPublished)}, Listing: catalog.PublishListingInput{ListingID: binding.Listing.EntityID, ProductID: binding.Product.EntityID, CategoryID: binding.Category.EntityID, MRPPaise: mrp, SellingPricePaise: &selling, IsOrderable: active && imageReady, Status: func() string {
		if active {
			return string(catalog.ListingStatusPublished)
		}
		return string(catalog.ListingStatusHidden)
	}(), Version: version(binding.Listing.ExpectedVersion)}, Stock: catalog.PublishStockInput{StockSnapshotID: binding.Stock.EntityID, ListingID: binding.Listing.EntityID, QuantityAvailable: quantity, StockState: string(catalog.StockStateUnknown), FreshnessAt: provenance.NormalizedAt.UTC(), Version: version(binding.Stock.ExpectedVersion)}, Compatibility: catalog.PublishApplyCompatibilityFacts{CatalogKind: catalog.CatalogKind(kindText), PrimaryImageState: catalog.PrimaryImageState(imageState)}}, nil
}

func frozenEntity(entity CatalogEntityBinding) catalog.CatalogResolvedEntity {
	return catalog.CatalogResolvedEntity{Disposition: entity.Disposition, EntityID: entity.EntityID, ExpectedStateHash: entity.ExpectedStateHash, ExpectedVersion: entity.ExpectedVersion, RenameIntent: entity.RenameIntent, ApprovedName: entity.ApprovedName, ProductID: entity.ProductID, CategoryID: entity.CategoryID, ListingID: entity.ListingID}
}

func decodeCandidate(raw []byte) (NormalizedCandidate, error) {
	var candidate NormalizedCandidate
	if err := decodeStrict(raw, &candidate); err != nil {
		return NormalizedCandidate{}, err
	}
	return NormalizeCandidate(candidate)
}
func decodeObservation(raw []byte) (ObservationProvenance, error) {
	var value ObservationProvenance
	if len(bytes.TrimSpace(raw)) == 0 {
		return value, invalidDomainValue("observation", "required")
	}
	if err := decodeStrict(raw, &value); err != nil {
		return value, err
	}
	if err := value.Validate(); err != nil {
		return value, err
	}
	return value, nil
}

func deterministicStockFactID(importRunID, decisionID, listingID string) (string, error) {
	importRunID = strings.TrimSpace(importRunID)
	decisionID = strings.TrimSpace(decisionID)
	listingID = strings.TrimSpace(listingID)
	if importRunID == "" || decisionID == "" || listingID == "" {
		return "", invalidDomainValue("stock_source_fact", "coordinates_required")
	}
	data := []byte("zapna.catalog-import.stock-source-fact.v1\x00" + importRunID + "\x00" + decisionID + "\x00" + listingID)
	sum := sha256.Sum256(data)
	return "v2068:" + hex.EncodeToString(sum[:]), nil
}

func deterministicStockExceptionUUID(applyLedgerID, listingID, sourceFactID string) pgtype.UUID {
	name := "zapna.catalog-import.stock-overcommitment.v1\x00" + strings.TrimSpace(applyLedgerID) + "\x00" + strings.TrimSpace(listingID) + "\x00" + strings.TrimSpace(sourceFactID)
	return postgresUUIDFromGoogle(uuid.NewSHA1(uuid.NameSpaceURL, []byte(name)))
}

func (transaction *postgresApplyTransaction) verifyStockReplay(
	ctx context.Context,
	input catalog.CatalogStockRebaseInput,
	account db.LockV2068StockAccountRow,
	snapshot db.LockV2068StockSnapshotRow,
	current orderroot.CurrentStockSource,
	decision orderroot.StockRebaseDecision,
) error {
	if !current.Known || account.Version != decision.AccountVersion || snapshot.Version != decision.ProjectionVersion ||
		account.ImportedOnHand != decision.ImportedOnHand || account.ActiveUnfulfilledCommitments != decision.ActiveUnfulfilledCommitments ||
		account.FulfilledConsumptionAfterSourceObservedAt != decision.FulfilledConsumptionAfterSourceObservedAt ||
		account.AvailableToSell != decision.AvailableToSell || snapshot.QuantityAvailable != decision.ProjectedQuantity ||
		snapshot.StockState != decision.ProjectedStockState || current.Fact.FactID != decision.Source.FactID ||
		current.Fact.ProvenanceHash != decision.Source.ProvenanceHash || current.Fact.ProvenanceKind != decision.Source.ProvenanceKind ||
		current.Fact.Version != decision.Source.Version || !current.Fact.ObservedAt.Equal(decision.Source.ObservedAt) ||
		!snapshot.SourceImportRunID.Valid || snapshot.SourceImportRunID.String() != input.SourceImportRunID ||
		!snapshot.FreshnessAt.Valid || !snapshot.FreshnessAt.Time.UTC().Equal(input.SourceObservedAt.UTC()) {
		return applyFailedProblem()
	}
	if decision.Overcommitted {
		listingID, err := postgresUUID(input.ListingID)
		if err != nil {
			return err
		}
		exception, err := transaction.queries.GetV2068StockOvercommitmentExceptionBySource(ctx, transaction.tx, db.GetV2068StockOvercommitmentExceptionBySourceParams{
			TenantID: transaction.ids.tenantID, StoreID: transaction.ids.storeID, OutletID: transaction.ids.outletID,
			ListingID: listingID, SourceFactID: decision.Source.FactID,
		})
		if err != nil || exception.SourceProvenanceHash != decision.Source.ProvenanceHash || exception.ImportedOnHand != decision.ImportedOnHand ||
			exception.ActiveUnfulfilledCommitments != decision.ActiveUnfulfilledCommitments || exception.FulfilledConsumptionAfterSourceObservedAt != decision.FulfilledConsumptionAfterSourceObservedAt {
			return applyFailedProblem()
		}
	}
	return nil
}

func decodeStrict(raw []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err != nil {
			return err
		}
		return errors.New("trailing JSON value")
	}
	return nil
}
func formatWholePack(value int64) string { return strconv.FormatInt(value, 10) + ".000" }
func currentStockSource(account db.LockV2068StockAccountRow) (orderroot.CurrentStockSource, error) {
	present := account.SourceObservedAt.Valid || account.SourceProvenanceKind.Valid || account.SourceProvenanceHash.Valid || account.SourceFactID.Valid || account.SourceVersion.Valid
	if !present {
		return orderroot.CurrentStockSource{Known: false, ImportedOnHand: formatWholePack(account.ImportedOnHand)}, nil
	}
	if !account.SourceObservedAt.Valid || !account.SourceProvenanceKind.Valid || !account.SourceProvenanceHash.Valid || !account.SourceFactID.Valid || !account.SourceVersion.Valid {
		return orderroot.CurrentStockSource{}, applyFailedProblem()
	}
	return orderroot.CurrentStockSource{Known: true, ImportedOnHand: formatWholePack(account.ImportedOnHand), Fact: orderroot.StockSourceFact{ObservedAt: account.SourceObservedAt.Time.UTC(), ObservationPrecision: "instant", ProvenanceKind: account.SourceProvenanceKind.String, ProvenanceHash: account.SourceProvenanceHash.String, FactID: account.SourceFactID.String, Version: account.SourceVersion.Int64}}, nil
}
