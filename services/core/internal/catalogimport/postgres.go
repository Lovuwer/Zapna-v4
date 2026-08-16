package catalogimport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/catalog"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/importparser"
	"github.com/zapna/core/internal/mapping"
	"github.com/zapna/core/internal/uploads"
)

const (
	createIdempotencyScope    = "catalog_import.create"
	validateIdempotencyScope  = "catalog_import.validate"
	decisionIdempotencyScope  = "catalog_import.decision"
	approvalIdempotencyScope  = "catalog_import.approve"
	revokeIdempotencyScope    = "catalog_import.revoke"
	supersedeIdempotencyScope = "catalog_import.supersede"
)

type workflowIdempotency interface {
	BeginTx(context.Context, db.Tx, idempotency.Record) (idempotency.BeginResult, error)
	LoadStoredReplayTx(context.Context, db.Tx, string, string, string, string) (idempotency.Record, error)
	CompleteStoredResponseTx(context.Context, db.Tx, idempotency.StoredResponseCompletion) error
}

type PostgresStore struct {
	database       any
	idempotency    workflowIdempotency
	audit          *audit.PostgresWriter
	now            func() time.Time
	approvalPolicy ApprovalPolicy
}

type ApprovalPolicy struct {
	AllowCreatorApproval bool
}

func (policy ApprovalPolicy) allowsApproval(createdByActorID, approvingActorID string) bool {
	return policy.AllowCreatorApproval || createdByActorID != approvingActorID
}

func NewPostgresStore(database any) *PostgresStore {
	return NewPostgresStoreWithApprovalPolicy(database, ApprovalPolicy{})
}

func NewPostgresStoreWithApprovalPolicy(database any, approvalPolicy ApprovalPolicy) *PostgresStore {
	return &PostgresStore{
		database: database, idempotency: idempotency.NewPostgresStore(database),
		audit: audit.NewPostgresWriter(database), now: func() time.Time { return time.Now().UTC() },
		approvalPolicy: approvalPolicy,
	}
}

var _ WorkflowStore = (*PostgresStore)(nil)
var _ RowActionCoordinateReader = (*PostgresStore)(nil)

func (store *PostgresStore) ReadRun(ctx context.Context, scope Scope, query ReadRunQuery) (ImportRunDetail, error) {
	var result ImportRunDetail
	err := store.withTenant(ctx, scope, func(ctx context.Context, tx db.Tx, queries *db.Queries, ids postgresScope) error {
		importRunID, err := postgresUUID(query.ImportRunID)
		if err != nil {
			return err
		}
		row, err := queries.GetCatalogImportRun(ctx, tx, db.GetCatalogImportRunParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID,
		})
		if err != nil {
			return readRunNotFound(err)
		}
		result, err = readCatalogImportRunDetail(row)
		if err != nil {
			return err
		}
		coordinates, err := queries.ReadCatalogImportActionCoordinates(ctx, tx, db.ReadCatalogImportActionCoordinatesParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID,
		})
		if err != nil {
			return err
		}
		result.ActionCoordinates, err = decodeCatalogImportActionCoordinates(result, actionCoordinateFactsFromDB(coordinates))
		return err
	})
	return result, err
}

// ReadRowActionCoordinate performs the narrow, tenant-scoped read used by
// mutation callers to turn a safe run/staged-row pair into the canonical
// decision coordinate. The query intentionally returns every candidate; the
// decoder rejects duplicates rather than selecting an arbitrary first row.
func (store *PostgresStore) ReadRowActionCoordinate(
	ctx context.Context,
	scope Scope,
	query RowActionCoordinateQuery,
) (RowActionCoordinate, error) {
	var result RowActionCoordinate
	err := store.withTenant(ctx, scope, func(ctx context.Context, tx db.Tx, queries *db.Queries, ids postgresScope) error {
		importRunID, err := postgresUUID(query.ImportRunID)
		if err != nil {
			return err
		}
		stagedRowID, err := postgresUUID(query.StagedRowID)
		if err != nil {
			return err
		}
		rows, err := queries.ListCatalogImportRowActionCoordinates(ctx, tx, db.ListCatalogImportRowActionCoordinatesParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
			ImportRunID: importRunID, StagedRowID: stagedRowID,
		})
		if err != nil {
			return err
		}
		result, err = decodeRowActionCoordinates(rows, postgresUUIDString(importRunID), postgresUUIDString(stagedRowID))
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return RowActionCoordinate{}, ErrImportRunNotFound
	}
	return result, err
}

func decodeRowActionCoordinates(
	rows []db.ListCatalogImportRowActionCoordinatesRow,
	expectedRunID string,
	expectedStagedRowID string,
) (RowActionCoordinate, error) {
	if len(rows) == 0 {
		return RowActionCoordinate{}, ErrImportRunNotFound
	}
	if len(rows) != 1 {
		return RowActionCoordinate{}, ErrImportRunStateCorrupt
	}
	row := rows[0]
	decisionID, decisionOK := canonicalPersistedUUID(row.DecisionID)
	importRunID, importRunOK := canonicalPersistedUUID(row.ImportRunID)
	stagedRowID, stagedRowOK := canonicalPersistedUUID(row.StagedRowID)
	parseRunID, parseRunOK := canonicalPersistedUUID(row.ParseRunID)
	runParseRunID, runParseOK := canonicalPersistedUUID(row.RunParseRunID)
	stagedParseRunID, stagedParseOK := canonicalPersistedUUID(row.StagedParseRunID)
	if decisionID == "" || importRunID == "" || stagedRowID == "" || parseRunID == "" ||
		runParseRunID == "" || stagedParseRunID == "" ||
		!decisionOK || !importRunOK || !stagedRowOK || !parseRunOK || !runParseOK || !stagedParseOK ||
		importRunID != expectedRunID || stagedRowID != expectedStagedRowID ||
		parseRunID != runParseRunID || parseRunID != stagedParseRunID ||
		!row.RunVersion.Valid || row.RunVersion.Int64 <= 0 || row.DecisionVersion <= 0 {
		return RowActionCoordinate{}, ErrImportRunStateCorrupt
	}
	return RowActionCoordinate{
		DecisionID: decisionID, ImportRunID: importRunID, StagedRowID: stagedRowID,
		RunVersion: uint64(row.RunVersion.Int64), DecisionVersion: uint64(row.DecisionVersion),
	}, nil
}

func deactivateCatalogIdentityBindingForDecision(
	ctx context.Context,
	tx db.Tx,
	queries *db.Queries,
	ids postgresScope,
	importRunID pgtype.UUID,
	decisionID pgtype.UUID,
	attemptID pgtype.UUID,
) error {
	binding, err := queries.LockCatalogIdentityBindingForDecision(ctx, tx, db.LockCatalogIdentityBindingForDecisionParams{
		TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
		ImportRunID: importRunID, DecisionID: decisionID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if binding.BindingState != "active" {
		return nil
	}
	allocations, err := queries.LockCatalogIdentityAllocationsForBinding(ctx, tx, db.LockCatalogIdentityAllocationsForBindingParams{
		TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, BindingID: binding.BindingID,
	})
	if err != nil {
		return err
	}
	for _, allocation := range allocations {
		if allocation.Lifecycle != "reserved" {
			continue
		}
		dormant, dormantErr := queries.DormantCatalogIdentityAllocation(ctx, tx, db.DormantCatalogIdentityAllocationParams{
			AttemptID: attemptID,
			TenantID:  ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
			AllocationID: allocation.AllocationID, EntityKind: allocation.EntityKind,
			ImportRunID: importRunID, DecisionID: decisionID, BindingID: binding.BindingID,
			BindingHash: allocation.BindingHash, BindingVersion: allocation.BindingVersion,
		})
		if dormantErr != nil {
			return dormantErr
		}
		if dormant != 1 {
			return catalog.ErrCatalogIdentityAllocationInvalid
		}
	}
	deactivated, err := queries.DeactivateCatalogIdentityBindingForDecision(ctx, tx, db.DeactivateCatalogIdentityBindingForDecisionParams{
		AttemptID: attemptID,
		TenantID:  ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
		ImportRunID: importRunID, DecisionID: decisionID, BindingVersion: binding.BindingVersion,
	})
	if err != nil {
		return err
	}
	if deactivated != 1 {
		return stalePreviewProblem()
	}
	return nil
}

// BindCatalogIdentity persists one fully resolved V2-024 identity decision in
// the caller-owned tenant transaction.  Matching and allocation remain inside
// catalog.BindCatalogIdentity; this adapter only records its returned facts.
func (store *PostgresStore) BindCatalogIdentity(
	ctx context.Context,
	scope Scope,
	command BindCatalogIdentityCommand,
) (CatalogIdentityBindingResult, error) {
	var result CatalogIdentityBindingResult
	err := store.withTenant(ctx, scope, func(ctx context.Context, tx db.Tx, queries *db.Queries, ids postgresScope) error {
		requestHash, err := catalogIdentityBindingRequestHash(scope, command)
		if err != nil {
			return err
		}
		if command.CanonicalRequestHash != "" && command.CanonicalRequestHash != requestHash {
			return idempotency.ErrWrongRequestHash
		}
		record := store.mutationRecord(scope, "catalog_import.identity_binding", command.IdempotencyKey, requestHash, command.ImportRunID)
		replayedResult, attemptID, replayed, err := beginWorkflowMutation[CatalogIdentityBindingResult](
			ctx, store.idempotency, tx, record, 200,
			func(value CatalogIdentityBindingResult) bool {
				if value.Binding.ImportRunID != command.ImportRunID ||
					value.Binding.DecisionID != command.DecisionID ||
					value.Binding.StagedRowID != command.Selections.BindingRowID ||
					value.Binding.DecisionVersion != command.ExpectedRowVersion ||
					value.RunVersion != command.ExpectedRunVersion+1 ||
					!validSHA256Digest(value.IdentityBindingSetHash) {
					return false
				}
				if err := ValidateCatalogIdentityBinding(scope, value.Binding); err != nil {
					return false
				}
				computed, err := ComputeCatalogIdentityBindingHash(scope, value.Binding)
				return err == nil && computed == value.Binding.BindingHash
			},
		)
		if err != nil {
			return err
		}
		if replayed {
			if err := validateCatalogIdentityBindingReplay(ctx, queries, tx, ids, command, replayedResult); err != nil {
				return err
			}
			result = replayedResult
			return nil
		}
		importRunID, err := postgresUUID(command.ImportRunID)
		if err != nil {
			return err
		}
		attemptUUID, err := postgresUUID(attemptID)
		if err != nil {
			return err
		}
		decisionID, err := postgresUUID(command.DecisionID)
		if err != nil {
			return err
		}
		locked, err := queries.LockCatalogIdentityBindingContext(ctx, tx, db.LockCatalogIdentityBindingContextParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
			ImportRunID: importRunID, DecisionID: decisionID,
		})
		if err != nil {
			return err
		}
		if locked.RunVersion != int64(command.ExpectedRunVersion) ||
			locked.DecisionVersion != int64(command.ExpectedRowVersion) ||
			(locked.RunState != string(ImportRunPreviewReady) && locked.RunState != string(ImportRunReviewInProgress)) ||
			(locked.Decision != string(DecisionAccept) && locked.Decision != string(DecisionEditAccept)) {
			return stalePreviewProblem()
		}
		if command.Selections.BindingRowID != postgresUUIDString(locked.StagedRowID) {
			return stalePreviewProblem()
		}
		// The staged decision row hash is not the canonical approved-row hash
		// bound by V2-025 approval.  Rebuild the trusted preview while the run
		// and decision rows remain locked, then persist the exact hash produced by
		// BuildPreview.  Approval later recomputes this same preview and rejects
		// any binding whose tuple does not match it.
		lockedRun, err := queries.LockCatalogImportRun(ctx, tx, db.LockCatalogImportRunParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
			ImportRunID: importRunID,
		})
		if err != nil {
			return err
		}
		trustedPreview, err := loadFullPreview(ctx, tx, queries, ids, importRunID, lockedRun)
		if err != nil {
			return err
		}
		var approvedRowHash string
		for _, row := range trustedPreview.Rows {
			if row.DecisionID != command.DecisionID {
				continue
			}
			if row.Coordinate.StagedRowID != command.Selections.BindingRowID ||
				row.DecisionVersion != command.ExpectedRowVersion ||
				(row.Decision != DecisionAccept && row.Decision != DecisionEditAccept) {
				return stalePreviewProblem()
			}
			approvedRowHash = row.ApprovedRowHash
			break
		}
		if !validSHA256Digest(approvedRowHash) {
			return stalePreviewProblem()
		}
		locked.ApprovedRowHash = pgtype.Text{String: approvedRowHash, Valid: true}
		identityTx, err := catalog.BindCatalogIdentity(ctx, tx, catalog.CatalogScope{
			TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID,
		})
		if err != nil {
			return err
		}
		currentBinding, bindingErr := queries.LockCatalogIdentityBindingForDecision(ctx, tx, db.LockCatalogIdentityBindingForDecisionParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
			ImportRunID: importRunID, DecisionID: decisionID,
		})
		var priorProof catalog.LockedAllocationProof
		var allocationRows []db.LockCatalogIdentityAllocationsForBindingRow
		bindingID := ""
		if bindingErr == nil {
			bindingID = postgresUUIDString(currentBinding.BindingID)
			var allocationErr error
			allocationRows, allocationErr = queries.LockCatalogIdentityAllocationsForBinding(ctx, tx, db.LockCatalogIdentityAllocationsForBindingParams{
				TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
				BindingID: currentBinding.BindingID,
			})
			if allocationErr != nil {
				return allocationErr
			}
			referencedAllocationKeys := make(map[string]struct{}, 4)
			for _, referenced := range []struct {
				disposition string
				kind        string
				id          pgtype.UUID
			}{
				{currentBinding.CategoryDisposition, string(catalog.CatalogEntityCategory), currentBinding.CategoryID},
				{currentBinding.ProductDisposition, string(catalog.CatalogEntityProduct), currentBinding.ProductID},
				{currentBinding.ListingDisposition, string(catalog.CatalogEntityListing), currentBinding.ListingID},
				{currentBinding.StockDisposition, string(catalog.CatalogEntityStock), currentBinding.StockID},
			} {
				if referenced.disposition == string(catalog.CatalogIdentityCreateNew) {
					referencedAllocationKeys[referenced.kind+":"+postgresUUIDString(referenced.id)] = struct{}{}
				}
			}
			facts := make([]catalog.LockedAllocationFact, 0, len(allocationRows))
			for _, allocation := range allocationRows {
				if allocation.Lifecycle != "reserved" && allocation.Lifecycle != "frozen" && allocation.Lifecycle != "dormant" {
					continue
				}
				if _, referenced := referencedAllocationKeys[allocation.EntityKind+":"+postgresUUIDString(allocation.AllocationID)]; !referenced {
					continue
				}
				facts = append(facts, catalog.LockedAllocationFact{
					// V2-024 proof keys are the stable staged-row binding
					// coordinate, while the database binding UUID is only the
					// lock/persistence key.
					BindingID: command.Selections.BindingRowID, BindingHash: allocation.BindingHash,
					BindingVersion: uint64(allocation.BindingVersion),
					EntityKind:     catalog.CatalogEntityKind(allocation.EntityKind),
					EntityID:       postgresUUIDString(allocation.AllocationID),
				})
			}
			priorProof, err = identityTx.SealLockedAllocations(facts)
			if err != nil {
				return err
			}
		} else if !errors.Is(bindingErr, pgx.ErrNoRows) {
			return bindingErr
		}
		resolutions, err := identityTx.Resolve(ctx, []catalog.CatalogRowIdentityRequest{command.Selections}, priorProof)
		if err != nil {
			return err
		}
		if len(resolutions) != 1 {
			return ErrCatalogIdentityBindingInvalid
		}
		if bindingID == "" {
			newBindingID, randomErr := uuid.NewRandom()
			if randomErr != nil {
				return randomErr
			}
			bindingID = newBindingID.String()
		}
		binding := catalogIdentityBindingFromResolution(scope, locked, resolutions[0], bindingID)
		if bindingErr == nil {
			binding.BindingVersion = uint64(currentBinding.BindingVersion)
		}
		binding, err = NormalizeCatalogIdentityBinding(scope, binding)
		if err != nil {
			return err
		}
		insertParams := identityBindingInsertParams(ids, binding)
		insertParams.AttemptID = attemptUUID
		insertParams.ParseRunID = locked.ParseRunID
		desiredAllocations := make(map[string]struct{}, 4)
		for _, allocation := range identityBindingAllocations(binding) {
			desiredAllocations[string(allocation.kind)+":"+allocation.id] = struct{}{}
		}
		inserted, err := queries.InsertCatalogIdentityBinding(ctx, tx, insertParams)
		if err != nil {
			return err
		}
		binding = catalogIdentityBindingFromInsert(inserted)
		retainedAllocations := make(map[string]struct{}, len(allocationRows))
		dormantAllocations := make(map[string]db.LockCatalogIdentityAllocationsForBindingRow, len(allocationRows))
		for _, allocation := range allocationRows {
			key := allocation.EntityKind + ":" + postgresUUIDString(allocation.AllocationID)
			if allocation.Lifecycle == "dormant" {
				dormantAllocations[key] = allocation
				continue
			}
			if allocation.Lifecycle != "reserved" {
				continue
			}
			if _, retained := desiredAllocations[key]; retained {
				retainedAllocations[key] = struct{}{}
				continue
			}
			dormant, dormantErr := queries.DormantCatalogIdentityAllocation(ctx, tx, db.DormantCatalogIdentityAllocationParams{
				AttemptID: attemptUUID,
				TenantID:  ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
				AllocationID: allocation.AllocationID, EntityKind: allocation.EntityKind,
				ImportRunID: importRunID, DecisionID: decisionID, BindingID: allocation.BindingID,
				BindingHash: allocation.BindingHash, BindingVersion: allocation.BindingVersion,
			})
			if dormantErr != nil {
				return dormantErr
			}
			if dormant != 1 {
				return catalog.ErrCatalogIdentityAllocationInvalid
			}
		}
		for _, allocation := range identityBindingAllocations(binding) {
			key := string(allocation.kind) + ":" + allocation.id
			if _, retained := retainedAllocations[key]; retained {
				continue
			}
			if dormant, reusable := dormantAllocations[key]; reusable {
				reactivated, reactivateErr := queries.ReactivateCatalogIdentityAllocation(ctx, tx, db.ReactivateCatalogIdentityAllocationParams{
					AttemptID: attemptUUID,
					TenantID:  ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
					AllocationID: dormant.AllocationID, EntityKind: dormant.EntityKind,
					ImportRunID: importRunID, DecisionID: decisionID, BindingID: inserted.BindingID,
					BindingHash: binding.BindingHash, BindingVersion: int64(binding.BindingVersion),
					PreviousBindingVersion: dormant.BindingVersion,
				})
				if reactivateErr != nil {
					return reactivateErr
				}
				if reactivated != 1 {
					return catalog.ErrCatalogIdentityAllocationInvalid
				}
				continue
			}
			allocationID, err := postgresUUID(allocation.id)
			if err != nil {
				return err
			}
			if _, err := queries.InsertCatalogIdentityAllocation(ctx, tx, db.InsertCatalogIdentityAllocationParams{
				AttemptID: attemptUUID,
				TenantID:  ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
				AllocationID: allocationID, EntityKind: string(allocation.kind),
				ImportRunID: importRunID, DecisionID: decisionID,
				BindingID: inserted.BindingID, BindingHash: binding.BindingHash,
				BindingVersion: int64(binding.BindingVersion),
			}); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return catalog.ErrCatalogIdentityAllocationInvalid
				}
				return err
			}
		}
		refreshed, err := queries.RefreshCatalogIdentityAllocationFactsForBinding(ctx, tx, db.RefreshCatalogIdentityAllocationFactsForBindingParams{
			AttemptID: attemptUUID,
			TenantID:  ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
			BindingID: inserted.BindingID, BindingHash: binding.BindingHash,
			BindingVersion: int64(binding.BindingVersion),
		})
		if err != nil {
			return err
		}
		if refreshed != int64(len(retainedAllocations)) {
			return catalog.ErrCatalogIdentityAllocationInvalid
		}
		rows, err := queries.ListCatalogIdentityBindingsForRun(ctx, tx, db.ListCatalogIdentityBindingsForRunParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID,
		})
		if err != nil {
			return err
		}
		set := make([]CatalogIdentityBinding, 0, len(rows))
		for _, row := range rows {
			set = append(set, catalogIdentityBindingFromListRow(row))
		}
		// The set hash binds the version that is persisted by this mutation.  A
		// later read must be able to recompute the same tuple from the current
		// run row; hashing the stale expected version would make every accepted
		// binding appear corrupted immediately after its write.
		setHash, err := ComputeCatalogIdentityBindingSetHash(scope, command.ImportRunID, uint64(locked.RunVersion+1), set)
		if err != nil {
			return err
		}
		updated, err := queries.UpdateCatalogImportIdentityBindingSetHash(ctx, tx, db.UpdateCatalogImportIdentityBindingSetHashParams{
			IdentityBindingSetHash: setHash, TenantID: ids.tenantID, StoreID: ids.storeID,
			OutletID: ids.outletID, ImportRunID: importRunID, ExpectedVersion: locked.RunVersion,
		})
		if err != nil {
			return err
		}
		result = CatalogIdentityBindingResult{Binding: binding, IdentityBindingSetHash: setHash, RunVersion: uint64(updated.Version)}
		if _, err := completeWorkflowMutation(ctx, store.idempotency, tx, record, attemptID, 200, result); err != nil {
			return err
		}
		return nil
	})
	return result, err
}

// validateCatalogIdentityBindingReplay re-reads the locked durable identity
// rows before returning a stored response.  A response-shape check alone is
// insufficient: a corrupted or stale idempotency payload must never be
// treated as authoritative over the persisted binding tuple and run set hash.
func validateCatalogIdentityBindingReplay(
	ctx context.Context,
	queries *db.Queries,
	tx db.Tx,
	ids postgresScope,
	command BindCatalogIdentityCommand,
	result CatalogIdentityBindingResult,
) error {
	importRunID, err := postgresUUID(command.ImportRunID)
	if err != nil {
		return err
	}
	decisionID, err := postgresUUID(command.DecisionID)
	if err != nil {
		return err
	}
	locked, err := queries.LockCatalogIdentityBindingContext(ctx, tx, db.LockCatalogIdentityBindingContextParams{
		TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
		ImportRunID: importRunID, DecisionID: decisionID,
	})
	if err != nil {
		return idempotency.ErrDurableReplayUnverified
	}
	if locked.RunVersion != int64(result.RunVersion) ||
		!locked.IdentityBindingSetHash.Valid || locked.IdentityBindingSetHash.String != result.IdentityBindingSetHash {
		return idempotency.ErrDurableReplayUnverified
	}
	if _, err := queries.LockCatalogIdentityBindingSetForRun(ctx, tx, db.LockCatalogIdentityBindingSetForRunParams{
		TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID,
	}); err != nil {
		return idempotency.ErrDurableReplayUnverified
	}
	rows, err := queries.ListCatalogIdentityBindingsForRun(ctx, tx, db.ListCatalogIdentityBindingsForRunParams{
		TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID,
	})
	if err != nil {
		return idempotency.ErrDurableReplayUnverified
	}
	bindings := make([]CatalogIdentityBinding, 0, len(rows))
	var persisted CatalogIdentityBinding
	for _, row := range rows {
		binding := catalogIdentityBindingFromListRow(row)
		bindings = append(bindings, binding)
		if binding.BindingID == result.Binding.BindingID {
			persisted = binding
		}
	}
	if persisted.BindingID == "" || persisted != result.Binding {
		return idempotency.ErrDurableReplayUnverified
	}
	setHash, err := ComputeCatalogIdentityBindingSetHash(
		Scope{TenantID: postgresUUIDString(ids.tenantID), StoreID: postgresUUIDString(ids.storeID), OutletID: postgresUUIDString(ids.outletID)},
		command.ImportRunID, uint64(locked.RunVersion), bindings,
	)
	if err != nil || setHash != result.IdentityBindingSetHash {
		return idempotency.ErrDurableReplayUnverified
	}
	return nil
}

func beginWorkflowMutation[T any](
	ctx context.Context,
	dependency workflowIdempotency,
	tx db.Tx,
	record idempotency.Record,
	expectedStatus int,
	validate func(T) bool,
) (T, string, bool, error) {
	var zero T
	if dependency == nil {
		return zero, "", false, idempotency.ErrStoreUnavailable
	}
	begin, err := dependency.BeginTx(ctx, tx, record)
	if err != nil {
		return zero, "", false, err
	}
	switch begin.Outcome {
	case idempotency.BeginStarted:
		if begin.Record.RequestID == "" {
			return zero, "", false, idempotency.ErrStaleAttempt
		}
		return zero, begin.Record.RequestID, false, nil
	case idempotency.BeginReplay:
		replay, loadErr := dependency.LoadStoredReplayTx(
			ctx,
			tx,
			record.TenantID,
			record.Scope,
			record.Key,
			record.RequestHash,
		)
		if loadErr != nil {
			return zero, "", false, loadErr
		}
		if replay.State != idempotency.StateCompleted || replay.ResponseStatus != expectedStatus {
			return zero, "", false, idempotency.ErrDurableReplayUnverified
		}
		var result T
		if decodeErr := decodeCatalogImportStoredResponse(ctx, replay.ResponseBody, &result); decodeErr != nil {
			return zero, "", false, idempotency.ErrDurableReplayUnverified
		}
		if validate != nil && !validate(result) {
			return zero, "", false, idempotency.ErrDurableReplayUnverified
		}
		if state := catalogImportReplayStateFrom(ctx); state != nil {
			state.storedBody = bytes.Clone(replay.ResponseBody)
		}
		markCatalogImportReplayed(ctx)
		return result, "", true, nil
	case idempotency.BeginKeyReuse:
		return zero, "", false, idempotency.ErrWrongRequestHash
	case idempotency.BeginInProgress:
		return zero, "", false, idempotency.ErrRestartNotAllowed
	default:
		return zero, "", false, idempotency.ErrDurableReplayUnverified
	}
}

func workflowRequestHash(domain string, scope Scope, fields ...[]byte) (string, error) {
	scopedFields := make([][]byte, 0, len(fields)+4)
	scopedFields = append(
		scopedFields,
		[]byte(scope.TenantID),
		[]byte(scope.StoreID),
		[]byte(scope.OutletID),
		[]byte(scope.ActorID),
	)
	scopedFields = append(scopedFields, fields...)
	return domainHash(domain, scopedFields...)
}

func decisionRequestHash(scope Scope, command DecisionCommand) (string, error) {
	candidateBytes := []byte("absent")
	if command.ApprovedCandidate != nil {
		var err error
		candidateBytes, err = command.ApprovedCandidate.canonicalBytes()
		if err != nil {
			return "", err
		}
	}
	observationBytes := []byte("absent")
	if command.Observation != nil {
		var err error
		observationBytes, err = command.Observation.canonicalBytes()
		if err != nil {
			return "", err
		}
	}
	fields := [][]byte{
		[]byte(command.ImportRunID),
		[]byte(command.StagedRowID),
		uint64Bytes(command.ExpectedRunVersion),
		uint64Bytes(command.ExpectedRowVersion),
		[]byte(command.Decision),
	}
	if command.DecisionID != "" {
		fields = append(fields, []byte("decision_id:"+command.DecisionID))
	}
	fields = append(
		fields,
		[]byte(fmt.Sprintf("reopen_revoked_approval=%t", command.ReopenRevokedApproval)),
		candidateBytes,
		observationBytes,
	)
	return workflowRequestHash("zapna.catalog-import.decision-request.v1", scope, fields...)
}

func completeWorkflowMutation[T any](
	ctx context.Context,
	dependency workflowIdempotency,
	tx db.Tx,
	record idempotency.Record,
	attemptID string,
	status int,
	result T,
) ([]byte, error) {
	if dependency == nil {
		return nil, idempotency.ErrStoreUnavailable
	}
	body, err := encodeCatalogImportStoredResponse(ctx, result)
	if err != nil {
		return nil, err
	}
	if err := dependency.CompleteStoredResponseTx(ctx, tx, idempotency.StoredResponseCompletion{
		TenantID:       record.TenantID,
		Scope:          record.Scope,
		Key:            record.Key,
		RequestHash:    record.RequestHash,
		AttemptID:      attemptID,
		ResponseStatus: status,
		ResponseBody:   body,
	}); err != nil {
		return nil, err
	}
	return append([]byte(nil), body...), nil
}

func (store *PostgresStore) mutationRecord(
	scope Scope,
	idempotencyScope string,
	key string,
	requestHash string,
	_ string,
) idempotency.Record {
	return idempotency.Record{
		TenantID:    scope.TenantID,
		Scope:       idempotencyScope,
		Key:         key,
		RequestHash: requestHash,
		ActorType:   "tenant_member",
		ActorID:     scope.ActorID,
		ExpiresAt:   store.currentTime().Add(24 * time.Hour),
	}
}

func (store *PostgresStore) Create(ctx context.Context, scope Scope, command CreateCommand) (ImportRun, error) {
	var result ImportRun
	err := store.withTenant(ctx, scope, func(ctx context.Context, tx db.Tx, queries *db.Queries, ids postgresScope) error {
		requestFields := [][]byte{
			[]byte(command.ImportRunID), []byte(command.ParseRunID),
			uint64Bytes(command.ParseRunVersion), []byte(command.StockMutationMode),
		}
		requestFields = append(requestFields, canonicalMappingFields(command.MappingProfile)...)
		requestHash, err := workflowRequestHash("zapna.catalog-import.create-request.v1", scope, requestFields...)
		if err != nil {
			return err
		}
		record := store.mutationRecord(
			scope,
			createIdempotencyScope,
			command.IdempotencyKey,
			requestHash,
			command.ImportRunID,
		)
		replayedResult, attemptID, replayed, err := beginWorkflowMutation[ImportRun](
			ctx,
			store.idempotency,
			tx,
			record,
			201,
			func(value ImportRun) bool {
				return value.ImportRunID == command.ImportRunID &&
					value.State == ImportRunCreated &&
					value.Version == 1
			},
		)
		if err != nil {
			return err
		}
		if replayed {
			result = replayedResult
			return nil
		}
		parseRunID, err := postgresUUID(command.ParseRunID)
		if err != nil {
			return err
		}
		parseRun, err := queries.GetImportParseRunV2(ctx, tx, db.GetImportParseRunV2Params{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ParseRunID: parseRunID,
		})
		if err != nil {
			return err
		}
		if parseRun.State != "staged" || parseRun.Version != int64(command.ParseRunVersion) {
			return parseRunNotStagedProblem()
		}
		_, err = queries.LockActiveCatalogImportRunByParseGeneration(
			ctx,
			tx,
			db.LockActiveCatalogImportRunByParseGenerationParams{
				TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
				ParseRunID: parseRunID, ParseRunVersion: int64(command.ParseRunVersion),
			},
		)
		if err == nil {
			return stalePreviewProblem()
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		importRunID, err := postgresUUID(command.ImportRunID)
		if err != nil {
			return err
		}
		var mappingProfileID pgtype.UUID
		var mappingProfileVersion pgtype.Int8
		if command.MappingProfile != nil {
			mappingProfileID, err = postgresUUID(command.MappingProfile.ProfileID)
			if err != nil {
				return err
			}
			mappingProfileVersion = pgtype.Int8{Int64: int64(command.MappingProfile.Version), Valid: true}
		}
		created, err := queries.CreateCatalogImportRun(ctx, tx, db.CreateCatalogImportRunParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
			ImportRunID: importRunID, ParseRunID: parseRunID,
			ParseRunVersion: int64(command.ParseRunVersion), MappingProfileID: mappingProfileID,
			MappingProfileVersion: mappingProfileVersion, StockMutationMode: string(command.StockMutationMode),
			CreatedByActorID: scope.ActorID,
		})
		if err != nil {
			return err
		}
		if err := store.writeMutationAudit(
			ctx,
			tx,
			scope,
			CapabilityRunCreate,
			"catalog_import.created",
			command.ImportRunID,
			map[string]any{
				"state": created.State, "run_version": created.Version,
				"parse_run_version": command.ParseRunVersion, "stock_mutation_mode": command.StockMutationMode,
			},
		); err != nil {
			return err
		}
		result = importRunFromCreate(created)
		if _, err := completeWorkflowMutation(
			ctx,
			store.idempotency,
			tx,
			record,
			attemptID,
			201,
			result,
		); err != nil {
			return err
		}
		return nil
	})
	return result, err
}

func (store *PostgresStore) Validate(
	ctx context.Context,
	scope Scope,
	command ValidateCommand,
	preview Preview,
) (ImportRun, error) {
	var result ImportRun
	err := store.withTenant(ctx, scope, func(ctx context.Context, tx db.Tx, queries *db.Queries, ids postgresScope) error {
		provenanceHash, err := previewProvenanceHash(preview)
		if err != nil {
			return err
		}
		requestHash, err := workflowRequestHash(
			"zapna.catalog-import.validate-request.v1",
			scope,
			[]byte(command.ImportRunID),
			uint64Bytes(command.ExpectedRunVersion),
			[]byte(preview.PreviewHash),
			[]byte(preview.ApprovedRowsHash),
			[]byte(provenanceHash),
		)
		if err != nil {
			return err
		}
		record := store.mutationRecord(
			scope,
			validateIdempotencyScope,
			command.IdempotencyKey,
			requestHash,
			command.ImportRunID,
		)
		replayedResult, attemptID, replayed, err := beginWorkflowMutation[ImportRun](
			ctx,
			store.idempotency,
			tx,
			record,
			200,
			func(value ImportRun) bool {
				return value.ImportRunID == command.ImportRunID &&
					value.State == ImportRunPreviewReady &&
					value.Version == command.ExpectedRunVersion+2 &&
					value.PreviewHash == preview.PreviewHash &&
					value.ApprovedDecisionSetHash == preview.ApprovedRowsHash
			},
		)
		if err != nil {
			return err
		}
		if replayed {
			result = replayedResult
			return nil
		}
		importRunID, err := postgresUUID(command.ImportRunID)
		if err != nil {
			return err
		}
		locked, err := queries.LockCatalogImportRun(ctx, tx, db.LockCatalogImportRunParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID,
		})
		if err != nil {
			return err
		}
		if locked.Version != int64(command.ExpectedRunVersion) ||
			locked.ParseRunVersion != int64(preview.ParseRunVersion) ||
			postgresUUIDString(locked.ParseRunID) != preview.ParseRunID ||
			(locked.State != string(ImportRunCreated) && locked.State != string(ImportRunValidationFailed)) {
			return stalePreviewProblem()
		}
		parseRun, err := queries.GetImportParseRunV2(ctx, tx, db.GetImportParseRunV2Params{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ParseRunID: locked.ParseRunID,
		})
		if err != nil {
			return err
		}
		if parseRun.State != "staged" || parseRun.Version != locked.ParseRunVersion {
			return parseRunNotStagedProblem()
		}
		trustedPreview, err := deriveTrustedPreview(ctx, tx, queries, ids, scope, locked, parseRun)
		if err != nil {
			return err
		}
		if trustedPreview.PreviewHash != preview.PreviewHash ||
			trustedPreview.ApprovedRowsHash != preview.ApprovedRowsHash {
			return stalePreviewProblem()
		}
		preview = trustedPreview
		if _, err := queries.TransitionCatalogImportRun(ctx, tx, transitionParams(
			ids,
			importRunID,
			locked.Version,
			ImportRunValidating,
			Preview{},
			"",
		)); err != nil {
			return err
		}
		ready, err := queries.TransitionCatalogImportRun(ctx, tx, transitionParams(
			ids,
			importRunID,
			locked.Version+1,
			ImportRunPreviewReady,
			preview,
			provenanceHash,
		))
		if err != nil {
			return err
		}
		if _, err := queries.DeleteUnapprovedCatalogImportDecisions(
			ctx,
			tx,
			db.DeleteUnapprovedCatalogImportDecisionsParams{
				TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID,
			},
		); err != nil {
			return err
		}
		parseRunID, err := postgresUUID(preview.ParseRunID)
		if err != nil {
			return err
		}
		for _, row := range preview.Rows {
			if _, err := upsertPreviewDecision(ctx, tx, queries, ids, scope, importRunID, parseRunID, row, 0); err != nil {
				return err
			}
		}
		if err := store.writeMutationAudit(ctx, tx, scope, CapabilityValidate, "catalog_import.validated", command.ImportRunID, map[string]any{
			"state": ready.State, "run_version": ready.Version,
			"accepted_row_count": preview.Summary.Accepted, "needs_review_row_count": preview.Summary.NeedsReview,
			"rejected_row_count": preview.Summary.Rejected,
		}); err != nil {
			return err
		}
		result = importRunFromTransition(ready)
		if _, err := completeWorkflowMutation(
			ctx,
			store.idempotency,
			tx,
			record,
			attemptID,
			200,
			result,
		); err != nil {
			return err
		}
		return nil
	})
	return result, err
}

func (store *PostgresStore) Preview(ctx context.Context, scope Scope, query PreviewQuery) (PreviewPage, error) {
	var result PreviewPage
	err := store.withTenant(ctx, scope, func(ctx context.Context, tx db.Tx, queries *db.Queries, ids postgresScope) error {
		importRunID, err := postgresUUID(query.ImportRunID)
		if err != nil {
			return err
		}
		run, err := queries.GetCatalogImportRun(ctx, tx, db.GetCatalogImportRunParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID,
		})
		if err != nil {
			return err
		}
		params := db.ListCatalogImportPreviewRowsParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
			ImportRunID: importRunID, LimitCount: int32(query.Limit),
			AfterStagedRowID: zeroPostgresUUID(),
		}
		if query.After != nil {
			params.AfterSourceSheetName = query.After.SourceSheetName
			if query.After.SourceRowNumber > math.MaxInt32 {
				return invalidDomainValue("after_source_row_number", "outside_database_range")
			}
			params.AfterSourceRowNumber = int32(query.After.SourceRowNumber)
			params.AfterStagedRowID, err = postgresUUID(query.After.StagedRowID)
			if err != nil {
				return err
			}
		}
		rows, err := queries.ListCatalogImportPreviewRows(ctx, tx, params)
		if err != nil {
			return err
		}
		decoded := make([]PreviewRow, 0, len(rows))
		for _, row := range rows {
			previewRow, decodeErr := decodePreviewRow(row)
			if decodeErr != nil {
				return decodeErr
			}
			decoded = append(decoded, previewRow)
		}
		result = PreviewPage{
			ImportRunID: query.ImportRunID, RunVersion: uint64(run.Version), Rows: decoded,
			PreviewHash: run.PreviewHash.String, ApprovedDecisionSetHash: run.ApprovedDecisionSetHash.String,
		}
		if len(run.PreviewSummaryJson) > 0 {
			if err := json.Unmarshal(run.PreviewSummaryJson, &result.Summary); err != nil {
				return fmt.Errorf("decode catalog import preview summary: %w", err)
			}
		}
		if len(rows) == int(query.Limit) && len(decoded) > 0 {
			next := decoded[len(decoded)-1].Coordinate
			result.Next = &next
		}
		return nil
	})
	return result, err
}

func lockDecisionForPublicID(
	ctx context.Context,
	tx db.Tx,
	queries *db.Queries,
	ids postgresScope,
	importRunID pgtype.UUID,
	command DecisionCommand,
) (db.LockCatalogImportDecisionByStagedRowRow, error) {
	stagedRowID, err := postgresUUID(command.StagedRowID)
	if err != nil {
		return db.LockCatalogImportDecisionByStagedRowRow{}, err
	}
	locked, err := queries.LockCatalogImportDecisionByStagedRow(ctx, tx, db.LockCatalogImportDecisionByStagedRowParams{
		TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
		ImportRunID: importRunID, StagedRowID: stagedRowID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.LockCatalogImportDecisionByStagedRowRow{}, ErrDecisionCoordinateCorrupt
		}
		return db.LockCatalogImportDecisionByStagedRowRow{}, err
	}
	if postgresUUIDString(locked.DecisionID) != command.DecisionID {
		return db.LockCatalogImportDecisionByStagedRowRow{}, ErrDecisionCoordinateCorrupt
	}
	return locked, nil
}

func (store *PostgresStore) Decide(
	ctx context.Context,
	scope Scope,
	command DecisionCommand,
) (DecisionResult, error) {
	var result DecisionResult
	err := store.withTenant(ctx, scope, func(ctx context.Context, tx db.Tx, queries *db.Queries, ids postgresScope) error {
		requestHash, err := decisionRequestHash(scope, command)
		if err != nil {
			return err
		}
		record := store.mutationRecord(
			scope,
			decisionIdempotencyScope,
			command.IdempotencyKey,
			requestHash,
			command.ImportRunID,
		)
		expectedReplayRunVersion := command.ExpectedRunVersion + 1
		if command.ReopenRevokedApproval {
			expectedReplayRunVersion++
		}
		replayedResult, attemptID, replayed, err := beginWorkflowMutation[DecisionResult](
			ctx,
			store.idempotency,
			tx,
			record,
			200,
			func(value DecisionResult) bool {
				return value.Decision == command.Decision &&
					value.RowVersion == command.ExpectedRowVersion+1 &&
					value.RunVersion == expectedReplayRunVersion &&
					validSHA256Digest(value.ApprovedDecisionSetHash)
			},
		)
		if err != nil {
			return err
		}
		if replayed {
			result = replayedResult
			return nil
		}
		importRunID, err := postgresUUID(command.ImportRunID)
		if err != nil {
			return err
		}
		attemptUUID, err := postgresUUID(attemptID)
		if err != nil {
			return err
		}
		locked, err := queries.LockCatalogImportRun(ctx, tx, db.LockCatalogImportRunParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID,
		})
		if err != nil {
			return err
		}
		if command.DecisionID != "" {
			if _, err := lockDecisionForPublicID(ctx, tx, queries, ids, importRunID, command); err != nil {
				return err
			}
		}
		if locked.Version != int64(command.ExpectedRunVersion) ||
			(locked.State != string(ImportRunPreviewReady) && locked.State != string(ImportRunReviewInProgress) &&
				(locked.State != string(ImportRunApprovalRevoked) || !command.ReopenRevokedApproval)) {
			return stalePreviewProblem()
		}
		if command.ReopenRevokedApproval && locked.State != string(ImportRunApprovalRevoked) {
			return stalePreviewProblem()
		}
		reopened := locked.State == string(ImportRunApprovalRevoked) && command.ReopenRevokedApproval
		if reopened {
			if !locked.IdentityBindingSetHash.Valid || !validSHA256Digest(locked.IdentityBindingSetHash.String) {
				return stalePreviewProblem()
			}
			stagedRowID, stagedErr := postgresUUID(command.StagedRowID)
			if stagedErr != nil {
				return stagedErr
			}
			decisionContext, decisionErr := queries.LockCatalogImportDecisionByStagedRow(ctx, tx, db.LockCatalogImportDecisionByStagedRowParams{
				TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
				ImportRunID: importRunID, StagedRowID: stagedRowID,
			})
			if decisionErr != nil {
				return decisionErr
			}
			if decisionContext.RowVersion != int64(command.ExpectedRowVersion) {
				return stalePreviewProblem()
			}
			requestID, parseErr := postgresUUID(scope.RequestID)
			if parseErr != nil {
				return parseErr
			}
			if reopenErr := queries.ReopenRevokedCatalogIdentityBindingsForReview(ctx, tx, db.ReopenRevokedCatalogIdentityBindingsForReviewParams{
				TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
				ImportRunID: importRunID, ExpectedRunVersion: locked.Version,
				DecisionID:              decisionContext.DecisionID,
				ExpectedDecisionVersion: int64(command.ExpectedRowVersion),
				ExpectedBindingSetHash:  locked.IdentityBindingSetHash.String, RequestID: requestID,
			}); reopenErr != nil {
				return reopenErr
			}
			locked, err = queries.LockCatalogImportRun(ctx, tx, db.LockCatalogImportRunParams{
				TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID,
			})
			if err != nil {
				return err
			}
			if locked.Version != int64(command.ExpectedRunVersion+1) || locked.State != string(ImportRunReviewInProgress) {
				return stalePreviewProblem()
			}
			if command.DecisionID != "" {
				if _, err := lockDecisionForPublicID(ctx, tx, queries, ids, importRunID, command); err != nil {
					return err
				}
			}
		}
		preview, err := loadFullPreview(ctx, tx, queries, ids, importRunID, locked)
		if err != nil {
			return err
		}
		rowIndex := slices.IndexFunc(preview.Rows, func(row PreviewRow) bool {
			return row.Coordinate.StagedRowID == command.StagedRowID
		})
		if rowIndex < 0 || preview.Rows[rowIndex].DecisionVersion != command.ExpectedRowVersion {
			return stalePreviewProblem()
		}
		row := preview.Rows[rowIndex]
		row.Decision = command.Decision
		if command.Decision == DecisionEditAccept {
			row.Candidate = *command.ApprovedCandidate
		}
		if command.Decision == DecisionAccept || command.Decision == DecisionEditAccept {
			if StockMutationMode(locked.StockMutationMode) == StockMutationModeApply {
				if command.Observation == nil {
					return invalidDomainValue("observation", "accepted_stock_requires_provenance")
				}
				if command.Observation.Kind == ObservationKindOperatorAttested &&
					strings.TrimSpace(command.Observation.AttestedByActorID) != scope.ActorID {
					return invalidDomainValue("observation", "attester_actor_mismatch")
				}
				observation, observationErr := NormalizeObservation(ObservationInput{
					Kind:              command.Observation.Kind,
					SourceReference:   command.Observation.SourceReference,
					OriginalValue:     command.Observation.OriginalValue,
					Timezone:          command.Observation.Timezone,
					Precision:         command.Observation.Precision,
					EvidenceHash:      command.Observation.EvidenceHash,
					ServerReceivedAt:  store.currentTime(),
					AttestedByActorID: command.Observation.AttestedByActorID,
				})
				if observationErr != nil {
					return observationErr
				}
				row.Observation = &observation
			}
		}
		row.DecisionVersion++
		preview.Rows[rowIndex] = row
		recomputed, err := BuildPreview(PreviewInput{
			TenantID: preview.TenantID, StoreID: preview.StoreID, OutletID: preview.OutletID,
			ParseRunID: preview.ParseRunID, ParseRunVersion: preview.ParseRunVersion,
			MappingProfile: preview.MappingProfile, StockMutationMode: preview.StockMutationMode, Rows: preview.Rows,
		})
		if err != nil {
			return err
		}
		row = recomputed.Rows[rowIndex]
		parseRunID, err := postgresUUID(preview.ParseRunID)
		if err != nil {
			return err
		}
		updated, err := upsertPreviewDecision(
			ctx,
			tx,
			queries,
			ids,
			scope,
			importRunID,
			parseRunID,
			row,
			int64(command.ExpectedRowVersion),
		)
		if err != nil {
			return err
		}
		if err := deactivateCatalogIdentityBindingForDecision(ctx, tx, queries, ids, importRunID, updated.DecisionID, attemptUUID); err != nil {
			return err
		}
		provenanceHash, err := previewProvenanceHash(recomputed)
		if err != nil {
			return err
		}
		currentBindingRows, err := queries.ListCatalogIdentityBindingsForRun(ctx, tx, db.ListCatalogIdentityBindingsForRunParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID,
		})
		if err != nil {
			return err
		}
		currentBindings := make([]CatalogIdentityBinding, 0, len(currentBindingRows))
		for _, bindingRow := range currentBindingRows {
			currentBindings = append(currentBindings, catalogIdentityBindingFromListRow(bindingRow))
		}
		identitySetHash, err := ComputeCatalogIdentityBindingSetHash(
			scope, command.ImportRunID, uint64(locked.Version+1), currentBindings,
		)
		if err != nil {
			return err
		}
		transition := transitionParams(
			ids,
			importRunID,
			locked.Version,
			ImportRunReviewInProgress,
			recomputed,
			provenanceHash,
		)
		transition.IdentityBindingSetHash = pgtype.Text{String: identitySetHash, Valid: true}
		run, err := queries.TransitionCatalogImportRun(ctx, tx, transition)
		if err != nil {
			return err
		}
		if err := store.writeMutationAudit(ctx, tx, scope, CapabilityDecisionWrite, "catalog_import.decision_recorded", command.ImportRunID, map[string]any{
			"decision": command.Decision, "row_version": updated.RowVersion,
			"run_version": run.Version,
		}); err != nil {
			return err
		}
		result = DecisionResult{
			Decision: command.Decision, RowVersion: uint64(updated.RowVersion),
			RunVersion: uint64(run.Version), ApprovedDecisionSetHash: run.ApprovedDecisionSetHash.String,
		}
		if _, err := completeWorkflowMutation(
			ctx,
			store.idempotency,
			tx,
			record,
			attemptID,
			200,
			result,
		); err != nil {
			return err
		}
		return nil
	})
	return result, err
}

func (store *PostgresStore) Approve(
	ctx context.Context,
	scope Scope,
	command ApprovalCommand,
) (ApprovalResult, error) {
	var result ApprovalResult
	err := store.withTenant(ctx, scope, func(ctx context.Context, tx db.Tx, queries *db.Queries, ids postgresScope) error {
		requestHash, err := workflowRequestHash(
			"zapna.catalog-import.approval-request.v1",
			scope,
			[]byte(command.ImportRunID),
			uint64Bytes(command.ExpectedRunVersion),
			[]byte(command.ExpectedPreviewHash),
			[]byte(command.ApprovalEvidenceRef),
			[]byte(command.authorizationHash),
		)
		if err != nil {
			return err
		}
		record := store.mutationRecord(
			scope,
			approvalIdempotencyScope,
			command.IdempotencyKey,
			requestHash,
			command.ImportRunID,
		)
		replayedResult, attemptID, replayed, err := beginWorkflowMutation[ApprovalResult](
			ctx,
			store.idempotency,
			tx,
			record,
			200,
			func(value ApprovalResult) bool {
				_, parseErr := uuid.Parse(value.ApplyLedgerID)
				return parseErr == nil &&
					value.ImportRunID == command.ImportRunID &&
					value.State == ImportRunApproved &&
					value.RunVersion == command.ExpectedRunVersion+1
			},
		)
		if err != nil {
			return err
		}
		if replayed {
			result = replayedResult
			return nil
		}
		importRunID, err := postgresUUID(command.ImportRunID)
		if err != nil {
			return err
		}
		locked, err := queries.LockCatalogImportApprovalAndPendingApply(
			ctx,
			tx,
			db.LockCatalogImportApprovalAndPendingApplyParams{
				TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID,
			},
		)
		if err != nil {
			return err
		}
		if locked.ImportRunVersion != int64(command.ExpectedRunVersion) ||
			locked.PreviewHash.String != command.ExpectedPreviewHash ||
			!canApproveRunState(ImportRunState(locked.State)) ||
			!validSHA256Digest(locked.IdentityBindingSetHash.String) ||
			locked.EvidenceApplyLedgerID.Valid || locked.ApplyLedgerID.Valid {
			return stalePreviewProblem()
		}
		run, err := queries.GetCatalogImportRun(ctx, tx, db.GetCatalogImportRunParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID,
		})
		if err != nil {
			return err
		}
		if !store.approvalPolicy.allowsApproval(run.CreatedByActorID, scope.ActorID) {
			return approvalProblem()
		}
		lockedRows, err := tx.Query(ctx, `
			SELECT staged_row_id
			FROM catalog_import_row_decision
			WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND import_run_id=$4
			ORDER BY staged_row_id
			FOR UPDATE
		`, ids.tenantID, ids.storeID, ids.outletID, importRunID)
		if err != nil {
			return err
		}
		lockedRows.Close()
		preview, err := loadFullPreview(ctx, tx, queries, ids, importRunID, lockRunFromApproval(run))
		if err != nil {
			return err
		}
		if preview.PreviewHash != locked.PreviewHash.String ||
			preview.ApprovedRowsHash != locked.ApprovedDecisionSetHash.String ||
			preview.Summary.NeedsReview != 0 {
			return stalePreviewProblem()
		}
		for _, row := range preview.Rows {
			if (row.Decision == DecisionAccept || row.Decision == DecisionEditAccept) && len(row.Issues) > 0 {
				return validationFailedProblem()
			}
		}
		provenanceHash, err := previewProvenanceHash(preview)
		if err != nil {
			return err
		}
		if provenanceHash != locked.ProvenanceHash.String {
			return stalePreviewProblem()
		}
		identityRows, err := queries.LockCatalogIdentityBindingSetForApproval(ctx, tx, db.LockCatalogIdentityBindingSetForApprovalParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID,
		})
		if err != nil {
			return err
		}
		identityHash, err := verifyCatalogIdentityBindingsForApproval(
			scope, command.ImportRunID, uint64(locked.ImportRunVersion), preview, identityRows,
		)
		if err != nil {
			return err
		}
		if identityHash != locked.IdentityBindingSetHash.String {
			return stalePreviewProblem()
		}
		catalogPublishRowsHash := preview.ApprovedRowsHash
		if preview.StockMutationMode == StockMutationModeApply {
			catalogPublishRowsHash, err = catalogPublishApprovedRowsHashForApproval(command.ImportRunID, preview, identityRows)
			if err != nil {
				return err
			}
		}
		approvalTime := store.currentTime()
		applyLedgerUUID := uuid.New()
		applyLedgerID := postgresUUIDFromGoogle(applyLedgerUUID)
		approvalEvidenceHash, err := domainHash(
			"zapna.catalog-import.approval-evidence.v1",
			[]byte(command.ImportRunID),
			uint64Bytes(command.ExpectedRunVersion+1),
			[]byte(preview.PreviewHash),
			[]byte(preview.ApprovedRowsHash),
			[]byte(provenanceHash),
			[]byte(scope.ActorID),
			[]byte(approvalTime.Format(time.RFC3339Nano)),
		)
		if err != nil {
			return err
		}
		attemptFence, err := domainHash(
			"zapna.catalog-import.apply-attempt-fence.v1",
			[]byte(applyLedgerUUID.String()),
			[]byte(preview.ApprovedRowsHash),
		)
		if err != nil {
			return err
		}
		sourceEvidence, sourceObservedAt, err := approvalSourceEvidence(preview)
		if err != nil {
			return err
		}
		if _, err := queries.CreateCatalogApplyLedger(ctx, tx, db.CreateCatalogApplyLedgerParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
			ApplyLedgerID: applyLedgerID, ImportRunID: importRunID,
			ImportRunVersion:    int64(command.ExpectedRunVersion + 1),
			ApprovedPreviewHash: preview.PreviewHash, ApprovedDecisionSetHash: preview.ApprovedRowsHash,
			ApprovedProvenanceHash: provenanceHash, ApprovedRowCount: boundedInt32(preview.Summary.Accepted),
			SourceObservedAt: sourceObservedAt, SourceObservedAtProvenance: sourceEvidence,
			SourceObservationDigest: provenanceHash, AppliedByActorID: catalogApplyServiceActorID,
			ApprovedByActorID: scope.ActorID, AttemptFenceDigest: attemptFence,
			IdentityContractVersion: 1, IdentityBindingSetHash: identityHash,
		}); err != nil {
			return err
		}
		if _, err := queries.InsertCatalogImportApprovalEvidence(
			ctx,
			tx,
			db.InsertCatalogImportApprovalEvidenceParams{
				TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
				ImportRunID: importRunID, ApprovedEvidenceRef: command.ApprovalEvidenceRef,
				ApprovedEvidenceHash: approvalEvidenceHash, ApprovedRowsHash: catalogPublishRowsHash,
				ApprovedByActorID: scope.ActorID,
				ApprovedAt:        pgtype.Timestamptz{Time: approvalTime, Valid: true},
				ApprovedRowCount:  boundedInt32(preview.Summary.Accepted),
				ImportRunVersion:  int64(command.ExpectedRunVersion + 1),
				PreviewHash:       preview.PreviewHash, ApprovedDecisionSetHash: preview.ApprovedRowsHash,
				ProvenanceHash: provenanceHash, ApplyLedgerID: applyLedgerID,
				IdentityContractVersion: 1, IdentityBindingSetHash: identityHash,
			},
		); err != nil {
			return err
		}
		transition := transitionParams(
			ids,
			importRunID,
			int64(command.ExpectedRunVersion),
			ImportRunApproved,
			preview,
			provenanceHash,
		)
		transition.ApprovedByActorID = pgtype.Text{String: scope.ActorID, Valid: true}
		transition.ApprovedAt = pgtype.Timestamptz{Time: approvalTime, Valid: true}
		approved, err := queries.TransitionCatalogImportRun(ctx, tx, transition)
		if err != nil {
			return err
		}
		if err := store.audit.WriteAuditTx(ctx, tx, audit.Entry{
			TenantID: scope.TenantID, RequestID: scope.RequestID,
			ActorType: "tenant_member", ActorID: scope.ActorID, Capability: string(CapabilityApprove),
			Action: "catalog_import.approved", TargetType: "catalog_import_run",
			TargetID: command.ImportRunID, Decision: "allow", Reason: "protected_approval",
			IdempotencyScope: approvalIdempotencyScope,
			SafeNew: map[string]any{
				"run_version": approved.Version, "approved_row_count": preview.Summary.Accepted,
			},
			RetentionClass: audit.RetentionClassOperationalAudit, CreatedAt: approvalTime,
			OperationID: "catalog_import.approve", HighRiskAbortable: true,
		}); err != nil {
			return err
		}
		result = ApprovalResult{
			ImportRunID: command.ImportRunID, ApplyLedgerID: applyLedgerUUID.String(),
			State: ImportRunApproved, RunVersion: uint64(approved.Version),
		}
		if _, err := completeWorkflowMutation(
			ctx,
			store.idempotency,
			tx,
			record,
			attemptID,
			200,
			result,
		); err != nil {
			return err
		}
		return nil
	})
	return result, err
}

func (store *PostgresStore) Revoke(ctx context.Context, scope Scope, command RevokeCommand) (ImportRun, error) {
	return store.endApproval(ctx, scope, command, ImportRunApprovalRevoked)
}

func canApproveRunState(state ImportRunState) bool {
	return state == ImportRunPreviewReady || state == ImportRunReviewInProgress
}

func canSupersedeRunState(state ImportRunState) bool {
	switch state {
	case ImportRunCreated,
		ImportRunValidationFailed,
		ImportRunPreviewReady,
		ImportRunReviewInProgress,
		ImportRunApproved,
		ImportRunApprovalRevoked:
		return true
	default:
		return false
	}
}

func (store *PostgresStore) Supersede(
	ctx context.Context,
	scope Scope,
	command SupersedeCommand,
) (ImportRun, error) {
	return store.endApproval(ctx, scope, RevokeCommand(command), ImportRunSuperseded)
}

func (store *PostgresStore) endApproval(
	ctx context.Context,
	scope Scope,
	command RevokeCommand,
	targetState ImportRunState,
) (ImportRun, error) {
	var result ImportRun
	idempotencyScope := revokeIdempotencyScope
	requestDomain := "zapna.catalog-import.revoke-request.v1"
	if targetState == ImportRunSuperseded {
		idempotencyScope = supersedeIdempotencyScope
		requestDomain = "zapna.catalog-import.supersede-request.v1"
	}
	err := store.withTenant(ctx, scope, func(ctx context.Context, tx db.Tx, queries *db.Queries, ids postgresScope) error {
		requestHash, err := workflowRequestHash(
			requestDomain,
			scope,
			[]byte(command.ImportRunID),
			uint64Bytes(command.ExpectedRunVersion),
			[]byte(command.Reason),
		)
		if err != nil {
			return err
		}
		record := store.mutationRecord(
			scope,
			idempotencyScope,
			command.IdempotencyKey,
			requestHash,
			command.ImportRunID,
		)
		replayedResult, attemptID, replayed, err := beginWorkflowMutation[ImportRun](
			ctx,
			store.idempotency,
			tx,
			record,
			200,
			func(value ImportRun) bool {
				return value.ImportRunID == command.ImportRunID &&
					value.State == targetState &&
					value.Version == command.ExpectedRunVersion+1
			},
		)
		if err != nil {
			return err
		}
		if replayed {
			result = replayedResult
			return nil
		}
		importRunID, err := postgresUUID(command.ImportRunID)
		if err != nil {
			return err
		}
		locked, err := queries.LockCatalogImportApprovalAndPendingApply(
			ctx,
			tx,
			db.LockCatalogImportApprovalAndPendingApplyParams{
				TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID,
			},
		)
		if err != nil {
			return err
		}
		runState := ImportRunState(locked.State)
		if locked.ImportRunVersion != int64(command.ExpectedRunVersion) {
			return stalePreviewProblem()
		}
		if targetState == ImportRunApprovalRevoked {
			if runState != ImportRunApproved ||
				!locked.EvidenceApplyLedgerID.Valid ||
				!locked.ApplyLedgerID.Valid ||
				locked.ApplyState != "pending" {
				return stalePreviewProblem()
			}
		} else if !canSupersedeRunState(runState) {
			return stalePreviewProblem()
		}
		if locked.ApplyLedgerID.Valid && locked.ApplyState != "pending" {
			return stalePreviewProblem()
		}
		run, err := queries.GetCatalogImportRun(ctx, tx, db.GetCatalogImportRunParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, ImportRunID: importRunID,
		})
		if err != nil {
			return err
		}
		switch {
		case targetState == ImportRunApprovalRevoked:
			_, err = queries.RevokeCatalogImportApprovalEvidence(ctx, tx, db.RevokeCatalogImportApprovalEvidenceParams{
				TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
				ImportRunID: importRunID, ApprovedEvidenceRef: locked.ApprovedEvidenceRef,
				ApplyLedgerID: locked.EvidenceApplyLedgerID,
			})
		case runState == ImportRunApproved:
			if !locked.EvidenceApplyLedgerID.Valid ||
				!locked.ApplyLedgerID.Valid ||
				locked.ApplyState != "pending" {
				return stalePreviewProblem()
			}
			_, err = queries.SupersedeCatalogImportApprovalEvidence(ctx, tx, db.SupersedeCatalogImportApprovalEvidenceParams{
				TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
				ImportRunID: importRunID, ApprovedEvidenceRef: locked.ApprovedEvidenceRef,
				ApplyLedgerID: locked.EvidenceApplyLedgerID,
			})
		}
		if err != nil {
			return err
		}
		if targetState == ImportRunApprovalRevoked {
			if !locked.ApplyLedgerID.Valid || !locked.ApplyIdentityBindingSetHash.Valid || !validSHA256Digest(locked.ApplyIdentityBindingSetHash.String) {
				return stalePreviewProblem()
			}
			if _, err := queries.RevokeCatalogApplyLedgerForApproval(ctx, tx, db.RevokeCatalogApplyLedgerForApprovalParams{
				TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
				ImportRunID: importRunID, ApplyLedgerID: locked.ApplyLedgerID,
				ExpectedVersion: locked.ApplyVersion, IdentityBindingSetHash: locked.ApplyIdentityBindingSetHash.String,
			}); err != nil {
				return err
			}
		}
		transitioned, err := queries.TransitionCatalogImportRun(ctx, tx, transitionParams(
			ids,
			importRunID,
			locked.ImportRunVersion,
			targetState,
			Preview{
				PreviewHash: locked.PreviewHash.String, ApprovedRowsHash: locked.ApprovedDecisionSetHash.String,
				Summary: PreviewSummary{
					Accepted: uint64(run.AcceptedRowCount), NeedsReview: uint64(run.NeedsReviewRowCount),
					Rejected:            uint64(run.RejectedRowCount),
					DuplicateCandidates: uint64(run.DuplicateCandidateCount),
					MissingPrice:        uint64(run.MissingPriceCount), MissingStock: uint64(run.MissingStockCount),
					SuspiciousUnit: uint64(run.SuspiciousUnitCount), PriceAboveMRP: uint64(run.PriceAboveMrpCount),
					UnsafeImage: uint64(run.UnsafeImageCount), InactiveRows: uint64(run.InactiveRowCount),
				},
			},
			locked.ProvenanceHash.String,
		))
		if err != nil {
			return err
		}
		if err := store.audit.WriteAuditTx(ctx, tx, audit.Entry{
			TenantID: scope.TenantID, RequestID: scope.RequestID, ActorType: "tenant_member",
			ActorID: scope.ActorID, Capability: string(CapabilityApprove),
			Action: "catalog_import." + string(targetState), TargetType: "catalog_import_run",
			TargetID: command.ImportRunID, Decision: "allow", Reason: "protected_approval_end",
			IdempotencyScope: idempotencyScope,
			SafeOld:          map[string]any{"state": runState, "run_version": command.ExpectedRunVersion},
			SafeNew:          map[string]any{"state": targetState, "run_version": transitioned.Version},
			RetentionClass:   audit.RetentionClassOperationalAudit, CreatedAt: store.currentTime(),
			OperationID: "catalog_import." + string(targetState), HighRiskAbortable: true,
		}); err != nil {
			return err
		}
		result = importRunFromTransition(transitioned)
		if _, err := completeWorkflowMutation(
			ctx,
			store.idempotency,
			tx,
			record,
			attemptID,
			200,
			result,
		); err != nil {
			return err
		}
		return nil
	})
	return result, err
}

type postgresScope struct {
	tenantID pgtype.UUID
	storeID  pgtype.UUID
	outletID pgtype.UUID
}

func (store *PostgresStore) withTenant(
	ctx context.Context,
	scope Scope,
	fn func(context.Context, db.Tx, *db.Queries, postgresScope) error,
) error {
	if store == nil || store.database == nil {
		return errors.New("catalog import postgres store unavailable")
	}
	tenantID, err := postgresUUID(scope.TenantID)
	if err != nil {
		return err
	}
	storeID, err := postgresUUID(scope.StoreID)
	if err != nil {
		return err
	}
	outletID, err := postgresUUID(scope.OutletID)
	if err != nil {
		return err
	}
	return db.WithTenant(ctx, store.database, db.TenantContext{
		TenantID: scope.TenantID, RequestID: scope.RequestID, ActorID: scope.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return fn(ctx, tx, db.New(nil), postgresScope{
			tenantID: tenantID, storeID: storeID, outletID: outletID,
		})
	})
}

func (store *PostgresStore) currentTime() time.Time {
	if store == nil || store.now == nil {
		return time.Now().UTC()
	}
	return store.now().UTC()
}

func (store *PostgresStore) writeMutationAudit(
	ctx context.Context,
	tx db.Tx,
	scope Scope,
	capability Capability,
	action string,
	targetID string,
	safeNew map[string]any,
) error {
	return store.audit.WriteAuditTx(ctx, tx, audit.Entry{
		TenantID: scope.TenantID, RequestID: scope.RequestID,
		ActorType: "tenant_member", ActorID: scope.ActorID,
		Capability: string(capability),
		Action:     action, TargetType: "catalog_import_run", TargetID: targetID,
		Decision: "allow", Reason: "workflow_mutation", SafeNew: safeNew,
		RetentionClass: audit.RetentionClassOperationalAudit, CreatedAt: store.currentTime(),
		OperationID: action, HighRiskAbortable: true,
	})
}

func transitionParams(
	ids postgresScope,
	importRunID pgtype.UUID,
	expectedVersion int64,
	state ImportRunState,
	preview Preview,
	provenanceHash string,
) db.TransitionCatalogImportRunParams {
	params := db.TransitionCatalogImportRunParams{
		NewState: string(state), TenantID: ids.tenantID, StoreID: ids.storeID,
		OutletID: ids.outletID, ImportRunID: importRunID, ExpectedVersion: expectedVersion,
	}
	if preview.PreviewHash == "" {
		return params
	}
	params.PreviewHash = pgtype.Text{String: preview.PreviewHash, Valid: true}
	params.ApprovedDecisionSetHash = pgtype.Text{String: preview.ApprovedRowsHash, Valid: true}
	params.ProvenanceHash = pgtype.Text{String: provenanceHash, Valid: true}
	params.PreviewSummaryJson, _ = json.Marshal(preview.Summary)
	params.AcceptedRowCount = boundedInt32(preview.Summary.Accepted)
	params.NeedsReviewRowCount = boundedInt32(preview.Summary.NeedsReview)
	params.RejectedRowCount = boundedInt32(preview.Summary.Rejected)
	params.DuplicateCandidateCount = boundedInt32(preview.Summary.DuplicateCandidates)
	params.MissingPriceCount = boundedInt32(preview.Summary.MissingPrice)
	params.MissingStockCount = boundedInt32(preview.Summary.MissingStock)
	params.SuspiciousUnitCount = boundedInt32(preview.Summary.SuspiciousUnit)
	params.PriceAboveMrpCount = boundedInt32(preview.Summary.PriceAboveMRP)
	params.UnsafeImageCount = boundedInt32(preview.Summary.UnsafeImage)
	params.InactiveRowCount = boundedInt32(preview.Summary.InactiveRows)
	return params
}

func upsertPreviewDecision(
	ctx context.Context,
	tx db.Tx,
	queries *db.Queries,
	ids postgresScope,
	scope Scope,
	importRunID pgtype.UUID,
	parseRunID pgtype.UUID,
	row PreviewRow,
	expectedRowVersion int64,
) (db.UpsertCatalogImportRowDecisionRow, error) {
	stagedRowID, err := postgresUUID(row.Coordinate.StagedRowID)
	if err != nil {
		return db.UpsertCatalogImportRowDecisionRow{}, err
	}
	candidateJSON, err := json.Marshal(row.Candidate)
	if err != nil {
		return db.UpsertCatalogImportRowDecisionRow{}, err
	}
	issuesJSON, err := json.Marshal(row.Issues)
	if err != nil {
		return db.UpsertCatalogImportRowDecisionRow{}, err
	}
	duplicatesJSON, err := json.Marshal(row.DuplicateCandidates)
	if err != nil {
		return db.UpsertCatalogImportRowDecisionRow{}, err
	}
	observationJSON := []byte("{}")
	observationHash, err := domainHash(observationHashDomain, []byte("absent"))
	if err != nil {
		return db.UpsertCatalogImportRowDecisionRow{}, err
	}
	if row.Observation != nil {
		observationJSON, err = json.Marshal(row.Observation)
		if err != nil {
			return db.UpsertCatalogImportRowDecisionRow{}, err
		}
		observationHash, err = row.Observation.Hash()
		if err != nil {
			return db.UpsertCatalogImportRowDecisionRow{}, err
		}
	}
	var reviewer pgtype.Text
	if row.Decision != DecisionAccept || expectedRowVersion > 0 {
		reviewer = pgtype.Text{String: scope.ActorID, Valid: true}
	}
	var approvedRowHash pgtype.Text
	if validSHA256Digest(row.ApprovedRowHash) {
		approvedRowHash = pgtype.Text{String: row.ApprovedRowHash, Valid: true}
	}
	return queries.UpsertCatalogImportRowDecision(ctx, tx, db.UpsertCatalogImportRowDecisionParams{
		TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
		ImportRunID: importRunID, ParseRunID: parseRunID,
		DecisionID: postgresUUIDFromGoogle(uuid.New()), StagedRowID: stagedRowID,
		Decision: string(row.Decision), NormalizedApprovedJson: candidateJSON,
		ValidationErrorsJson: issuesJSON, WarningsJson: duplicatesJSON,
		ObservationProvenanceJson: observationJSON, ObservationProvenanceHash: observationHash,
		ReviewedByActorID: reviewer, RowHash: row.Coordinate.RowSHA256,
		ApprovedRowHash:    approvedRowHash,
		ExpectedRowVersion: expectedRowVersion,
	})
}

func loadFullPreview(
	ctx context.Context,
	tx db.Tx,
	queries *db.Queries,
	ids postgresScope,
	importRunID pgtype.UUID,
	run db.LockCatalogImportRunRow,
) (Preview, error) {
	input := PreviewInput{
		TenantID: postgresUUIDString(ids.tenantID), StoreID: postgresUUIDString(ids.storeID),
		OutletID: postgresUUIDString(ids.outletID), ParseRunID: postgresUUIDString(run.ParseRunID),
		ParseRunVersion: uint64(run.ParseRunVersion), StockMutationMode: StockMutationMode(run.StockMutationMode),
	}
	if run.MappingProfileID.Valid {
		input.MappingProfile = &MappingProfileBinding{
			ProfileID: postgresUUIDString(run.MappingProfileID), Version: uint64(run.MappingProfileVersion.Int64),
		}
	}
	cursor := db.ListCatalogImportPreviewRowsParams{
		TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
		ImportRunID: importRunID, AfterStagedRowID: zeroPostgresUUID(), LimitCount: 500,
	}
	for {
		rows, err := queries.ListCatalogImportPreviewRows(ctx, tx, cursor)
		if err != nil {
			return Preview{}, err
		}
		for _, value := range rows {
			row, decodeErr := decodePreviewRow(value)
			if decodeErr != nil {
				return Preview{}, decodeErr
			}
			input.Rows = append(input.Rows, row)
		}
		if len(rows) < int(cursor.LimitCount) {
			break
		}
		last := rows[len(rows)-1]
		cursor.AfterSourceSheetName = last.SourceSheetName
		cursor.AfterSourceRowNumber = last.SourceRowNumber
		cursor.AfterStagedRowID = last.StagedRowID
	}
	return BuildPreview(input)
}

func decodePreviewRow(row db.ListCatalogImportPreviewRowsRow) (PreviewRow, error) {
	result := PreviewRow{
		Coordinate: RowCoordinate{
			SourceSheetName: row.SourceSheetName, SourceRowNumber: uint64(row.SourceRowNumber),
			StagedRowID: postgresUUIDString(row.StagedRowID), RowSHA256: row.RowHash,
		},
		DecisionID: postgresUUIDString(row.DecisionID),
		Decision:   DecisionHold, DecisionVersion: 1,
	}
	if len(row.NormalizedApprovedJson) > 0 {
		if err := json.Unmarshal(row.NormalizedApprovedJson, &result.Candidate); err != nil {
			return PreviewRow{}, fmt.Errorf("decode catalog import candidate: %w", err)
		}
	} else if err := json.Unmarshal(row.NormalizedValuesJson, &result.Candidate.Fields); err != nil {
		return PreviewRow{}, fmt.Errorf("decode staged catalog candidate: %w", err)
	}
	if row.Decision.Valid {
		result.Decision = RowDecision(row.Decision.String)
	}
	if row.RowVersion.Valid {
		result.DecisionVersion = uint64(row.RowVersion.Int64)
	}
	if len(row.ValidationErrorsJson) > 0 {
		if err := json.Unmarshal(row.ValidationErrorsJson, &result.Issues); err != nil {
			return PreviewRow{}, fmt.Errorf("decode catalog import issues: %w", err)
		}
	}
	if len(row.WarningsJson) > 0 {
		if err := json.Unmarshal(row.WarningsJson, &result.DuplicateCandidates); err != nil {
			return PreviewRow{}, fmt.Errorf("decode catalog import duplicate coordinates: %w", err)
		}
	}
	if row.ObservationProvenanceHash.Valid && len(row.ObservationProvenanceJson) > 0 {
		absentHash, err := domainHash(observationHashDomain, []byte("absent"))
		if err != nil {
			return PreviewRow{}, err
		}
		if row.ObservationProvenanceHash.String == absentHash &&
			string(row.ObservationProvenanceJson) == "{}" {
			return result, nil
		}
		var observation ObservationProvenance
		if err := json.Unmarshal(row.ObservationProvenanceJson, &observation); err != nil {
			return PreviewRow{}, fmt.Errorf("decode catalog import observation: %w", err)
		}
		hash, err := observation.Hash()
		if err != nil {
			return PreviewRow{}, err
		}
		if hash != row.ObservationProvenanceHash.String {
			return PreviewRow{}, ErrObservationHashMismatch
		}
		result.Observation = &observation
	}
	return result, nil
}

func previewProvenanceHash(preview Preview) (string, error) {
	fields := make([][]byte, 0, len(preview.Rows))
	for _, row := range preview.Rows {
		if row.Observation == nil {
			continue
		}
		hash, err := row.Observation.Hash()
		if err != nil {
			return "", err
		}
		fields = append(fields, []byte(hash))
	}
	return domainHash("zapna.catalog-import.preview-provenance.v1", fields...)
}

const stagedEvidencePageSize int32 = 200

func deriveTrustedPreview(
	ctx context.Context,
	tx db.Tx,
	queries *db.Queries,
	ids postgresScope,
	scope Scope,
	run db.LockCatalogImportRunRow,
	parseRun db.GetImportParseRunV2Row,
) (Preview, error) {
	input := PreviewInput{
		TenantID:          postgresUUIDString(ids.tenantID),
		StoreID:           postgresUUIDString(ids.storeID),
		OutletID:          postgresUUIDString(ids.outletID),
		ParseRunID:        postgresUUIDString(run.ParseRunID),
		ParseRunVersion:   uint64(run.ParseRunVersion),
		StockMutationMode: StockMutationMode(run.StockMutationMode),
	}
	var profile *mapping.ActiveProfileCoordinate
	var sourceValuesByRow map[string]map[string]string
	if run.MappingProfileID.Valid {
		var err error
		profile, sourceValuesByRow, err = loadTrustedMappingProfile(
			ctx, tx, ids, scope, run, parseRun,
		)
		if err != nil {
			return Preview{}, mappingProfileRequiredProblem()
		}
		profileID := postgresUUIDString(run.MappingProfileID)
		if profile.ProfileID != profileID ||
			profile.ProfileVersion != run.MappingProfileVersion.Int64 ||
			profile.ParseRunID != postgresUUIDString(run.ParseRunID) ||
			profile.ImportKind != importparser.ImportKind(parseRun.ImportKind) {
			return Preview{}, mappingProfileRequiredProblem()
		}
		input.MappingProfile = &MappingProfileBinding{
			ProfileID: profile.ProfileID,
			Version:   uint64(profile.ProfileVersion),
		}
	}
	cursor := db.ListImportStagedRowsSafeParams{
		TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
		ParseRunID: run.ParseRunID, AfterStagedRowID: zeroPostgresUUID(),
		LimitCount: stagedEvidencePageSize,
	}
	for {
		rows, err := queries.ListImportStagedRowsSafe(ctx, tx, cursor)
		if err != nil {
			return Preview{}, err
		}
		for _, row := range rows {
			if row.RowState != "staged" && row.RowState != "parser_error" {
				continue
			}
			var previewRow PreviewRow
			var err error
			if profile == nil {
				previewRow, err = trustedPreviewRow(ctx, tx, ids, row)
			} else {
				values, ok := sourceValuesByRow[postgresUUIDString(row.StagedRowID)]
				if !ok {
					return Preview{}, mappingProfileRequiredProblem()
				}
				previewRow, err = trustedProfilePreviewRow(ctx, tx, ids, row, *profile, values)
			}
			if err != nil {
				return Preview{}, err
			}
			input.Rows = append(input.Rows, previewRow)
		}
		if len(rows) < int(stagedEvidencePageSize) {
			break
		}
		last := rows[len(rows)-1]
		cursor.AfterSourceSheetName = last.SourceSheetName
		cursor.AfterSourceRowNumber = last.SourceRowNumber
		cursor.AfterStagedRowID = last.StagedRowID
	}
	return BuildPreview(input)
}

func loadTrustedMappingProfile(
	ctx context.Context,
	tx db.Tx,
	ids postgresScope,
	scope Scope,
	run db.LockCatalogImportRunRow,
	parseRun db.GetImportParseRunV2Row,
) (*mapping.ActiveProfileCoordinate, map[string]map[string]string, error) {
	if !run.MappingProfileID.Valid || !run.MappingProfileVersion.Valid ||
		run.MappingProfileVersion.Int64 < 1 ||
		postgresUUIDString(run.ParseRunID) == "" ||
		postgresUUIDString(parseRun.ResultParseRunID) != postgresUUIDString(run.ParseRunID) {
		return nil, nil, mappingProfileRequiredProblem()
	}
	kind := importparser.ImportKind(parseRun.ImportKind)
	if kind != importparser.ImportKindStockSheet && kind != importparser.ImportKindFreshProduceSheet {
		return nil, nil, mappingProfileRequiredProblem()
	}
	profileID := postgresUUIDString(run.MappingProfileID)
	request := mapping.RequestContext{
		Scope: mapping.Scope{
			TenantID: postgresUUIDString(ids.tenantID),
			StoreID:  postgresUUIDString(ids.storeID),
			OutletID: postgresUUIDString(ids.outletID),
		},
		ActorID:   scope.ActorID,
		RequestID: scope.RequestID,
	}
	profileSession := mapping.NewActiveProfileReadSession(tx)
	if profileSession == nil {
		return nil, nil, mappingProfileRequiredProblem()
	}
	profile, err := profileSession.ReadActiveProfile(
		ctx, request, kind, profileID, run.MappingProfileVersion.Int64,
	)
	if err != nil {
		return nil, nil, err
	}
	if profile.ProfileID != profileID || profile.ProfileVersion != run.MappingProfileVersion.Int64 ||
		profile.ImportKind != kind || profile.ParseRunID != postgresUUIDString(run.ParseRunID) {
		return nil, nil, mappingProfileRequiredProblem()
	}
	refs := make([]string, 0, len(profile.FieldMap))
	for _, sourceRef := range profile.FieldMap {
		if strings.TrimSpace(sourceRef) != sourceRef || !canonicalProfileColumnRef(sourceRef) {
			return nil, nil, mappingProfileRequiredProblem()
		}
		refs = append(refs, sourceRef)
	}
	if len(refs) == 0 {
		return nil, nil, mappingProfileRequiredProblem()
	}
	sourceSession, err := importparser.BindProfileSourceValues(ctx, tx, uploads.Scope{
		TenantID: postgresUUIDString(ids.tenantID),
		StoreID:  postgresUUIDString(ids.storeID),
		OutletID: postgresUUIDString(ids.outletID),
	})
	if err != nil {
		return nil, nil, err
	}
	sourceRows, err := sourceSession.Read(ctx, importparser.ProfileSourceValuesQuery{
		ParseRunID: postgresUUIDString(run.ParseRunID),
		SourceRefs: refs,
	})
	if err != nil {
		return nil, nil, err
	}
	sourceValuesByRow := make(map[string]map[string]string, len(sourceRows))
	for _, sourceRow := range sourceRows {
		if sourceRow.StagedRowID == "" {
			return nil, nil, mappingProfileRequiredProblem()
		}
		if _, exists := sourceValuesByRow[sourceRow.StagedRowID]; exists {
			return nil, nil, mappingProfileRequiredProblem()
		}
		sourceValuesByRow[sourceRow.StagedRowID] = sourceRow.SourceValues
	}
	return &profile, sourceValuesByRow, nil
}

func canonicalProfileColumnRef(value string) bool {
	if !strings.HasPrefix(value, "column:") {
		return false
	}
	index := strings.TrimPrefix(value, "column:")
	if index == "" || strings.TrimLeft(index, "0123456789") != "" {
		return false
	}
	parsed, err := strconv.ParseUint(index, 10, 32)
	return err == nil && parsed > 0 && strconv.FormatUint(parsed, 10) == index
}

func trustedPreviewRow(
	ctx context.Context,
	tx db.Tx,
	ids postgresScope,
	row db.ListImportStagedRowsSafeRow,
) (PreviewRow, error) {
	decoder := json.NewDecoder(bytes.NewReader(row.NormalizedValuesJson))
	decoder.DisallowUnknownFields()
	var fields map[CandidateField]string
	if err := decoder.Decode(&fields); err != nil {
		return PreviewRow{}, mappingProfileRequiredProblem()
	}
	var trailing struct{}
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return PreviewRow{}, mappingProfileRequiredProblem()
	}
	candidate, err := NormalizeCandidate(NormalizedCandidate{Fields: fields})
	if err != nil {
		return PreviewRow{}, mappingProfileRequiredProblem()
	}
	return trustedPreviewRowFromCandidate(ctx, tx, ids, row, candidate)
}

func trustedProfilePreviewRow(
	ctx context.Context,
	tx db.Tx,
	ids postgresScope,
	row db.ListImportStagedRowsSafeRow,
	profile mapping.ActiveProfileCoordinate,
	sourceValues map[string]string,
) (PreviewRow, error) {
	catalogKind, ok := catalogKindForImportKind(profile.ImportKind)
	if !ok {
		return PreviewRow{}, mappingProfileRequiredProblem()
	}
	fields := make(map[CandidateField]string, len(profile.FieldMap))
	for target, sourceRef := range profile.FieldMap {
		candidateField, ok := candidateFieldForMappingTarget(target)
		if !ok || !canonicalProfileColumnRef(sourceRef) {
			return PreviewRow{}, mappingProfileRequiredProblem()
		}
		value, exists := sourceValues[sourceRef]
		if !exists {
			return PreviewRow{}, mappingProfileRequiredProblem()
		}
		normalizedValue, err := normalizeProfileSourceValue(candidateField, value)
		if err != nil {
			allowed, allowErr := parserErrorAllowsOmittedMappedValue(row, candidateField, sourceRef)
			if allowErr != nil {
				return PreviewRow{}, allowErr
			}
			if allowed {
				continue
			}
			return PreviewRow{}, mappingProfileRequiredProblem()
		}
		if candidateField == CandidateFieldStockQuantity &&
			catalogKind == catalog.CatalogKindPackaged &&
			!strings.HasSuffix(normalizedValue, ".000") {
			allowed, allowErr := parserErrorAllowsOmittedMappedValue(row, candidateField, sourceRef)
			if allowErr != nil {
				return PreviewRow{}, allowErr
			}
			if allowed {
				continue
			}
		}
		fields[candidateField] = normalizedValue
	}
	// Catalog kind is derived from the server-stored parse import kind. It is
	// never read from profile source values or accepted from the caller.
	fields[CandidateFieldCatalogKind] = string(catalogKind)
	candidate, err := NormalizeCandidate(NormalizedCandidate{Fields: fields})
	if err != nil {
		return PreviewRow{}, mappingProfileRequiredProblem()
	}
	return trustedPreviewRowFromCandidate(ctx, tx, ids, row, candidate)
}

func parserErrorAllowsOmittedMappedValue(
	row db.ListImportStagedRowsSafeRow,
	field CandidateField,
	sourceRef string,
) (bool, error) {
	if row.RowState != string(importparser.RowStateParserError) {
		return false, nil
	}
	var allowedCodes map[string]struct{}
	switch field {
	case CandidateFieldSellingPricePaise, CandidateFieldMRPPaise:
		allowedCodes = map[string]struct{}{
			"import_parser." + string(importparser.ErrorReasonInvalidMoney): {},
		}
	case CandidateFieldStockQuantity:
		allowedCodes = map[string]struct{}{
			"import_parser." + string(importparser.ErrorReasonInvalidQuantity):           {},
			"import_parser." + string(importparser.ErrorReasonWholePackQuantityRequired): {},
		}
	default:
		return false, nil
	}
	columnIndex, err := strconv.ParseUint(strings.TrimPrefix(sourceRef, "column:"), 10, 32)
	if err != nil || columnIndex == 0 {
		return false, mappingProfileRequiredProblem()
	}
	expectedFieldPath := fmt.Sprintf("raw_values[%d]", columnIndex-1)
	var parserErrors []importparser.SafeParserError
	decoder := json.NewDecoder(bytes.NewReader(row.ParserErrorsJson))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&parserErrors); err != nil {
		return false, mappingProfileRequiredProblem()
	}
	var trailing struct{}
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return false, mappingProfileRequiredProblem()
	}
	for _, parserError := range parserErrors {
		if _, allowed := allowedCodes[parserError.Code]; allowed &&
			parserError.FieldPath == expectedFieldPath {
			return true, nil
		}
	}
	return false, nil
}

func normalizeProfileSourceValue(field CandidateField, value string) (string, error) {
	switch field {
	case CandidateFieldSellingPricePaise, CandidateFieldMRPPaise:
		normalized, err := importparser.NormalizeMoneyPaise(value)
		if err != nil {
			return "", err
		}
		if normalized == nil {
			return "", nil
		}
		return *normalized, nil
	case CandidateFieldStockQuantity:
		normalized, err := importparser.NormalizeQuantity(value)
		if err != nil {
			return "", err
		}
		if normalized == nil {
			return "", nil
		}
		return *normalized, nil
	default:
		return value, nil
	}
}

func catalogKindForImportKind(kind importparser.ImportKind) (catalog.CatalogKind, bool) {
	switch kind {
	case importparser.ImportKindStockSheet:
		return catalog.CatalogKindPackaged, true
	case importparser.ImportKindFreshProduceSheet:
		return catalog.CatalogKindFreshProduce, true
	default:
		return "", false
	}
}

func candidateFieldForMappingTarget(target mapping.TargetField) (CandidateField, bool) {
	switch target {
	case mapping.TargetItemCode:
		return CandidateFieldItemCode, true
	case mapping.TargetBarcode:
		return CandidateFieldBarcode, true
	case mapping.TargetDisplayName:
		return CandidateFieldProductName, true
	case mapping.TargetBrand:
		return CandidateFieldBrand, true
	case mapping.TargetCategory:
		return CandidateFieldCategoryHint, true
	case mapping.TargetPackSize:
		return CandidateFieldPackSize, true
	case mapping.TargetUnit:
		return CandidateFieldUnitOfMeasure, true
	case mapping.TargetMRPPaise:
		return CandidateFieldMRPPaise, true
	case mapping.TargetSellingPricePaise:
		return CandidateFieldSellingPricePaise, true
	case mapping.TargetStockQuantity:
		return CandidateFieldStockQuantity, true
	case mapping.TargetTaxHints:
		return CandidateFieldTaxHint, true
	case mapping.TargetActiveMarker:
		return CandidateFieldActive, true
	case mapping.TargetImageReference:
		return CandidateFieldImageUploadID, true
	default:
		return "", false
	}
}

func trustedPreviewRowFromCandidate(
	ctx context.Context,
	tx db.Tx,
	ids postgresScope,
	row db.ListImportStagedRowsSafeRow,
	candidate NormalizedCandidate,
) (PreviewRow, error) {
	delete(candidate.Fields, CandidateFieldPrimaryImageState)
	delete(candidate.Fields, CandidateFieldImageReadinessHash)
	if imageUploadID := candidate.Fields[CandidateFieldImageUploadID]; imageUploadID != "" {
		readiness, err := uploads.NewProductImageReadinessResolver(tx).Resolve(
			ctx,
			uploads.Scope{
				TenantID: postgresUUIDString(ids.tenantID),
				StoreID:  postgresUUIDString(ids.storeID),
				OutletID: postgresUUIDString(ids.outletID),
			},
			imageUploadID,
			uploads.ProductImageReadinessPurposeCatalogPublish,
		)
		if err != nil {
			problem, _ := NewProblem(ProblemUnsafeImage, ProblemFieldImage, ProblemReasonUnsafeImage)
			return PreviewRow{}, problem
		}
		readinessHash, err := trustedImageReadinessHash(readiness)
		if err != nil {
			return PreviewRow{}, err
		}
		candidate.Fields[CandidateFieldPrimaryImageState] = "ready"
		candidate.Fields[CandidateFieldImageReadinessHash] = readinessHash
	}
	var parserErrors []json.RawMessage
	if err := json.Unmarshal(row.ParserErrorsJson, &parserErrors); err != nil {
		return PreviewRow{}, mappingProfileRequiredProblem()
	}
	var issues []IssueCode
	if len(parserErrors) > 0 {
		issues = []IssueCode{IssueMissingRequiredField}
	}
	return PreviewRow{
		Coordinate: RowCoordinate{
			StagedRowID:     postgresUUIDString(row.StagedRowID),
			SourceSheetName: row.SourceSheetName,
			SourceRowNumber: uint64(row.SourceRowNumber),
			RowSHA256:       row.RowHash,
		},
		Candidate: candidate, Issues: issues,
		Decision: DecisionHold, DecisionVersion: 1,
	}, nil
}

func trustedImageReadinessHash(readiness uploads.ProductImageReadiness) (string, error) {
	encoded, err := json.Marshal(struct {
		TenantID      string                          `json:"tenant_id"`
		StoreID       string                          `json:"store_id"`
		OutletID      string                          `json:"outlet_id"`
		UploadID      string                          `json:"upload_id"`
		ContentSHA256 string                          `json:"content_sha256"`
		ReadyAt       time.Time                       `json:"ready_at"`
		Variants      []uploads.ImageReadinessVariant `json:"variants"`
	}{
		TenantID: readiness.Scope.TenantID, StoreID: readiness.Scope.StoreID,
		OutletID: readiness.Scope.OutletID, UploadID: readiness.UploadID,
		ContentSHA256: readiness.ContentSHA256, ReadyAt: readiness.ReadyAt.UTC(),
		Variants: readiness.Variants,
	})
	if err != nil {
		return "", err
	}
	return domainHash("zapna.catalog-import.image-readiness.v1", encoded)
}

func mappingProfileRequiredProblem() error {
	problem, _ := NewProblem(
		ProblemMappingProfileRequired,
		ProblemFieldMappingProfile,
		ProblemReasonMappingRequired,
	)
	return problem
}

func approvalSourceEvidence(preview Preview) ([]byte, pgtype.Timestamptz, error) {
	hashes := make([]string, 0, len(preview.Rows))
	var observedAt time.Time
	for _, row := range preview.Rows {
		if row.Decision != DecisionAccept && row.Decision != DecisionEditAccept {
			continue
		}
		if row.Observation == nil {
			continue
		}
		hash, err := row.Observation.Hash()
		if err != nil {
			return nil, pgtype.Timestamptz{}, err
		}
		hashes = append(hashes, hash)
		if observedAt.IsZero() || row.Observation.NormalizedAt.Before(observedAt) {
			observedAt = row.Observation.NormalizedAt
		}
	}
	slices.Sort(hashes)
	encoded, err := json.Marshal(map[string]any{
		"schema": "catalog-import-approved-observation-set-v1",
		"hashes": hashes,
	})
	if err != nil {
		return nil, pgtype.Timestamptz{}, err
	}
	value := pgtype.Timestamptz{}
	if !observedAt.IsZero() {
		value = pgtype.Timestamptz{Time: observedAt.UTC(), Valid: true}
	}
	return encoded, value, nil
}

func lockRunFromApproval(run db.GetCatalogImportRunRow) db.LockCatalogImportRunRow {
	return db.LockCatalogImportRunRow{
		ImportRunID: run.ImportRunID, ParseRunID: run.ParseRunID,
		ParseRunVersion: run.ParseRunVersion, MappingProfileID: run.MappingProfileID,
		MappingProfileVersion: run.MappingProfileVersion, StockMutationMode: run.StockMutationMode,
		State: run.State, Version: run.Version, PreviewHash: run.PreviewHash,
		ApprovedDecisionSetHash: run.ApprovedDecisionSetHash, ProvenanceHash: run.ProvenanceHash,
		IdentityBindingSetHash: run.IdentityBindingSetHash,
		ApprovedByActorID:      run.ApprovedByActorID, ApprovedAt: run.ApprovedAt, AppliedAt: run.AppliedAt,
	}
}

func postgresUUID(value string) (pgtype.UUID, error) {
	parsed, err := uuid.Parse(value)
	if err != nil {
		return pgtype.UUID{}, err
	}
	return postgresUUIDFromGoogle(parsed), nil
}

func postgresUUIDFromGoogle(value uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: [16]byte(value), Valid: true}
}

func zeroPostgresUUID() pgtype.UUID {
	return postgresUUIDFromGoogle(uuid.Nil)
}

func postgresUUIDString(value pgtype.UUID) string {
	if !value.Valid {
		return ""
	}
	return uuid.UUID(value.Bytes).String()
}

func boundedInt32(value uint64) int32 {
	if value > math.MaxInt32 {
		return math.MaxInt32
	}
	return int32(value)
}

func importRunFromCreate(row db.CreateCatalogImportRunRow) ImportRun {
	return ImportRun{
		ImportRunID: postgresUUIDString(row.ImportRunID), State: ImportRunState(row.State), Version: uint64(row.Version),
	}
}

func importRunFromTransition(row db.TransitionCatalogImportRunRow) ImportRun {
	return ImportRun{
		ImportRunID: postgresUUIDString(row.ImportRunID), State: ImportRunState(row.State),
		Version: uint64(row.Version), PreviewHash: row.PreviewHash.String,
		ApprovedDecisionSetHash: row.ApprovedDecisionSetHash.String,
		IdentityBindingSetHash:  row.IdentityBindingSetHash.String,
	}
}

func catalogIdentityBindingFromResolution(scope Scope, locked db.LockCatalogIdentityBindingContextRow, resolution catalog.CatalogIdentityResolution, bindingID string) CatalogIdentityBinding {
	return CatalogIdentityBinding{
		BindingID: bindingID, ImportRunID: postgresUUIDString(locked.ImportRunID),
		DecisionID: postgresUUIDString(locked.DecisionID), StagedRowID: postgresUUIDString(locked.StagedRowID),
		DecisionVersion: uint64(locked.DecisionVersion), ApprovedRowHash: locked.ApprovedRowHash.String,
		Category:        catalogEntityBindingFromResolved(resolution.Category),
		Product:         catalogEntityBindingFromResolved(resolution.Product),
		Listing:         catalogEntityBindingFromResolved(resolution.Listing),
		Stock:           catalogEntityBindingFromResolved(resolution.Stock),
		ResolverVersion: resolution.ResolverVersion, BindingVersion: 1,
	}
}

func catalogEntityBindingFromResolved(entity catalog.CatalogResolvedEntity) CatalogEntityBinding {
	return CatalogEntityBinding{
		Disposition: entity.Disposition, EntityID: entity.EntityID,
		ExpectedStateHash: entity.ExpectedStateHash, ExpectedVersion: entity.ExpectedVersion,
		RenameIntent: entity.RenameIntent, ApprovedName: entity.ApprovedName,
		ProductID: entity.ProductID, CategoryID: entity.CategoryID, ListingID: entity.ListingID,
	}
}

func catalogIdentityBindingFromInsert(row db.InsertCatalogIdentityBindingRow) CatalogIdentityBinding {
	return CatalogIdentityBinding{
		BindingID: postgresUUIDString(row.BindingID), ImportRunID: postgresUUIDString(row.ImportRunID),
		DecisionID: postgresUUIDString(row.DecisionID), StagedRowID: postgresUUIDString(row.StagedRowID),
		DecisionVersion: uint64(row.DecisionVersion), ApprovedRowHash: row.ApprovedRowHash,
		Category:        catalogEntityBindingFromPersisted(row.CategoryDisposition, row.CategoryID, row.CategoryExpectedStateHash, row.CategoryExpectedVersion, row.CategoryRenameIntent, row.CategoryApprovedName, "", "", ""),
		Product:         catalogEntityBindingFromPersisted(row.ProductDisposition, row.ProductID, row.ProductExpectedStateHash, row.ProductExpectedVersion, row.ProductRenameIntent, row.ProductApprovedName, "", "", ""),
		Listing:         catalogEntityBindingFromPersisted(row.ListingDisposition, row.ListingID, row.ListingExpectedStateHash, row.ListingExpectedVersion, "not_applicable", pgtype.Text{}, postgresUUIDString(row.ListingProductID), postgresUUIDString(row.ListingCategoryID), ""),
		Stock:           catalogEntityBindingFromPersisted(row.StockDisposition, row.StockID, row.StockExpectedStateHash, row.StockExpectedVersion, "not_applicable", pgtype.Text{}, "", "", postgresUUIDString(row.StockListingID)),
		ResolverVersion: row.ResolverVersion, BindingHash: row.BindingHash,
		BindingVersion: uint64(row.BindingVersion),
	}
}

func catalogIdentityBindingFromListRow(row db.ListCatalogIdentityBindingsForRunRow) CatalogIdentityBinding {
	return CatalogIdentityBinding{
		BindingID: postgresUUIDString(row.BindingID), ImportRunID: postgresUUIDString(row.ImportRunID),
		DecisionID: postgresUUIDString(row.DecisionID), StagedRowID: postgresUUIDString(row.StagedRowID),
		DecisionVersion: uint64(row.DecisionVersion), ApprovedRowHash: row.ApprovedRowHash,
		Category:        catalogEntityBindingFromPersisted(row.CategoryDisposition, row.CategoryID, row.CategoryExpectedStateHash, row.CategoryExpectedVersion, row.CategoryRenameIntent, row.CategoryApprovedName, "", "", ""),
		Product:         catalogEntityBindingFromPersisted(row.ProductDisposition, row.ProductID, row.ProductExpectedStateHash, row.ProductExpectedVersion, row.ProductRenameIntent, row.ProductApprovedName, "", "", ""),
		Listing:         catalogEntityBindingFromPersisted(row.ListingDisposition, row.ListingID, row.ListingExpectedStateHash, row.ListingExpectedVersion, "not_applicable", pgtype.Text{}, postgresUUIDString(row.ListingProductID), postgresUUIDString(row.ListingCategoryID), ""),
		Stock:           catalogEntityBindingFromPersisted(row.StockDisposition, row.StockID, row.StockExpectedStateHash, row.StockExpectedVersion, "not_applicable", pgtype.Text{}, "", "", postgresUUIDString(row.StockListingID)),
		ResolverVersion: row.ResolverVersion, BindingHash: row.BindingHash,
		BindingVersion: uint64(row.BindingVersion),
	}
}

func catalogIdentityBindingFromApprovalRow(row db.LockCatalogIdentityBindingSetForApprovalRow) CatalogIdentityBinding {
	return CatalogIdentityBinding{
		BindingID: postgresUUIDString(row.BindingID), ImportRunID: postgresUUIDString(row.ImportRunID),
		DecisionID: postgresUUIDString(row.DecisionID), StagedRowID: postgresUUIDString(row.StagedRowID),
		DecisionVersion: uint64(row.DecisionVersion), ApprovedRowHash: row.ApprovedRowHash,
		Category:        catalogEntityBindingFromPersisted(row.CategoryDisposition, row.CategoryID, row.CategoryExpectedStateHash, row.CategoryExpectedVersion, row.CategoryRenameIntent, row.CategoryApprovedName, "", "", ""),
		Product:         catalogEntityBindingFromPersisted(row.ProductDisposition, row.ProductID, row.ProductExpectedStateHash, row.ProductExpectedVersion, row.ProductRenameIntent, row.ProductApprovedName, "", "", ""),
		Listing:         catalogEntityBindingFromPersisted(row.ListingDisposition, row.ListingID, row.ListingExpectedStateHash, row.ListingExpectedVersion, "not_applicable", pgtype.Text{}, postgresUUIDString(row.ListingProductID), postgresUUIDString(row.ListingCategoryID), ""),
		Stock:           catalogEntityBindingFromPersisted(row.StockDisposition, row.StockID, row.StockExpectedStateHash, row.StockExpectedVersion, "not_applicable", pgtype.Text{}, "", "", postgresUUIDString(row.StockListingID)),
		ResolverVersion: row.ResolverVersion, BindingHash: row.BindingHash,
		BindingVersion: uint64(row.BindingVersion),
	}
}

func verifyCatalogIdentityBindingsForApproval(
	scope Scope,
	importRunID string,
	runVersion uint64,
	preview Preview,
	rows []db.LockCatalogIdentityBindingSetForApprovalRow,
) (string, error) {
	accepted := make(map[string]PreviewRow)
	for _, row := range preview.Rows {
		if row.Decision != DecisionAccept && row.Decision != DecisionEditAccept {
			continue
		}
		if row.DecisionID == "" {
			return "", stalePreviewProblem()
		}
		if _, exists := accepted[row.DecisionID]; exists {
			return "", stalePreviewProblem()
		}
		accepted[row.DecisionID] = row
	}
	if len(accepted) != len(rows) {
		return "", stalePreviewProblem()
	}
	bindings := make([]CatalogIdentityBinding, 0, len(rows))
	for _, row := range rows {
		binding := catalogIdentityBindingFromApprovalRow(row)
		acceptedRow, exists := accepted[binding.DecisionID]
		if !exists || binding.ImportRunID != importRunID ||
			binding.StagedRowID != acceptedRow.Coordinate.StagedRowID ||
			binding.DecisionVersion != acceptedRow.DecisionVersion ||
			binding.ApprovedRowHash != acceptedRow.ApprovedRowHash ||
			!validSHA256Digest(binding.ApprovedRowHash) {
			return "", stalePreviewProblem()
		}
		if err := ValidateCatalogIdentityBinding(scope, binding); err != nil {
			return "", stalePreviewProblem()
		}
		bindings = append(bindings, binding)
	}
	identityHash, err := ComputeCatalogIdentityBindingSetHash(scope, importRunID, runVersion, bindings)
	if err != nil {
		return "", stalePreviewProblem()
	}
	return identityHash, nil
}

func catalogPublishApprovedRowsHashForApproval(
	importRunID string,
	preview Preview,
	rows []db.LockCatalogIdentityBindingSetForApprovalRow,
) (string, error) {
	previewByDecision := make(map[string]PreviewRow, len(preview.Rows))
	for _, row := range preview.Rows {
		if row.Decision != DecisionAccept && row.Decision != DecisionEditAccept {
			continue
		}
		previewByDecision[row.DecisionID] = row
	}
	publishRows := make([]catalog.PublishApplyRow, 0, len(rows))
	for _, raw := range rows {
		binding := catalogIdentityBindingFromApprovalRow(raw)
		previewRow, ok := previewByDecision[binding.DecisionID]
		if !ok || previewRow.Observation == nil {
			return "", stalePreviewProblem()
		}
		publishRow, err := buildPublishRow(importRunID, binding, previewRow.Candidate, *previewRow.Observation)
		if err != nil {
			return "", err
		}
		publishRows = append(publishRows, publishRow)
	}
	return catalog.ComputePublishApprovedRowsHash(publishRows), nil
}

func catalogEntityBindingFromPersisted(disposition string, id pgtype.UUID, stateHash string, version int64, rename string, approvedName pgtype.Text, productID, categoryID, listingID string) CatalogEntityBinding {
	return CatalogEntityBinding{
		Disposition: catalog.CatalogIdentityDisposition(disposition), EntityID: postgresUUIDString(id),
		ExpectedStateHash: stateHash, ExpectedVersion: uint64(version),
		RenameIntent: catalog.CatalogRenameIntent(rename), ApprovedName: approvedName.String,
		ProductID: productID, CategoryID: categoryID, ListingID: listingID,
	}
}

func identityBindingInsertParams(ids postgresScope, binding CatalogIdentityBinding) db.InsertCatalogIdentityBindingParams {
	categoryApprovedName := pgtype.Text{}
	if binding.Category.ApprovedName != "" {
		categoryApprovedName = pgtype.Text{String: binding.Category.ApprovedName, Valid: true}
	}
	productApprovedName := pgtype.Text{}
	if binding.Product.ApprovedName != "" {
		productApprovedName = pgtype.Text{String: binding.Product.ApprovedName, Valid: true}
	}
	return db.InsertCatalogIdentityBindingParams{
		TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
		ImportRunID: postgresUUIDFromStringUnchecked(binding.ImportRunID), ParseRunID: pgtype.UUID{},
		DecisionID: postgresUUIDFromStringUnchecked(binding.DecisionID), StagedRowID: postgresUUIDFromStringUnchecked(binding.StagedRowID),
		BindingID: postgresUUIDFromStringUnchecked(binding.BindingID), DecisionVersion: int64(binding.DecisionVersion),
		ApprovedRowHash:     binding.ApprovedRowHash,
		CategoryDisposition: string(binding.Category.Disposition), ProductDisposition: string(binding.Product.Disposition),
		ListingDisposition: string(binding.Listing.Disposition), StockDisposition: string(binding.Stock.Disposition),
		CategoryID: postgresUUIDFromStringUnchecked(binding.Category.EntityID), ProductID: postgresUUIDFromStringUnchecked(binding.Product.EntityID),
		ListingID: postgresUUIDFromStringUnchecked(binding.Listing.EntityID), StockID: postgresUUIDFromStringUnchecked(binding.Stock.EntityID),
		CategoryExpectedStateHash: binding.Category.ExpectedStateHash, ProductExpectedStateHash: binding.Product.ExpectedStateHash,
		ListingExpectedStateHash: binding.Listing.ExpectedStateHash, StockExpectedStateHash: binding.Stock.ExpectedStateHash,
		CategoryExpectedVersion: int64(binding.Category.ExpectedVersion), ProductExpectedVersion: int64(binding.Product.ExpectedVersion),
		ListingExpectedVersion: int64(binding.Listing.ExpectedVersion), StockExpectedVersion: int64(binding.Stock.ExpectedVersion),
		CategoryRenameIntent: string(binding.Category.RenameIntent), ProductRenameIntent: string(binding.Product.RenameIntent),
		CategoryApprovedName: categoryApprovedName, ProductApprovedName: productApprovedName,
		ListingProductID: postgresUUIDFromStringUnchecked(binding.Listing.ProductID), ListingCategoryID: postgresUUIDFromStringUnchecked(binding.Listing.CategoryID),
		StockListingID: postgresUUIDFromStringUnchecked(binding.Stock.ListingID), ResolverVersion: binding.ResolverVersion,
		BindingHash: binding.BindingHash, BindingVersion: int64(binding.BindingVersion), BindingState: "active",
	}
}

func postgresUUIDFromStringUnchecked(value string) pgtype.UUID {
	parsed, _ := uuid.Parse(value)
	return postgresUUIDFromGoogle(parsed)
}

type identityBindingAllocation struct {
	kind catalog.CatalogEntityKind
	id   string
}

func identityBindingAllocations(binding CatalogIdentityBinding) []identityBindingAllocation {
	allocations := make([]identityBindingAllocation, 0, 4)
	for _, entity := range []struct {
		kind  catalog.CatalogEntityKind
		value CatalogEntityBinding
	}{
		{catalog.CatalogEntityCategory, binding.Category}, {catalog.CatalogEntityProduct, binding.Product},
		{catalog.CatalogEntityListing, binding.Listing}, {catalog.CatalogEntityStock, binding.Stock},
	} {
		if entity.value.Disposition == catalog.CatalogIdentityCreateNew {
			allocations = append(allocations, identityBindingAllocation{kind: entity.kind, id: entity.value.EntityID})
		}
	}
	return allocations
}

func parseRunNotStagedProblem() error {
	problem, _ := NewProblem(ProblemParseRunNotStaged, ProblemFieldParseRun, ProblemReasonParseRunNotStaged)
	return problem
}

func stalePreviewProblem() error {
	problem, _ := NewProblem(ProblemPreviewStale, ProblemFieldPreview, ProblemReasonPreviewStale)
	return problem
}

func validationFailedProblem() error {
	problem, _ := NewProblem(ProblemValidationFailed, ProblemFieldRow, ProblemReasonValidationFailed)
	return problem
}
