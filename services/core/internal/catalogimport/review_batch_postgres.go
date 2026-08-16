package catalogimport

import (
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/catalog"
	"github.com/zapna/core/internal/db"
)

const reviewBatchIdempotencyScope = "catalog_import.review_batch"

type reviewBatchPriorIdentity struct {
	binding     db.LockCatalogIdentityBindingForDecisionRow
	allocations []db.LockCatalogIdentityAllocationsForBindingRow
}

func (store *PostgresStore) ReviewBatch(
	ctx context.Context,
	scope Scope,
	command ReviewBatchCommand,
) (ReviewBatchResult, error) {
	var result ReviewBatchResult
	err := store.withTenant(ctx, scope, func(ctx context.Context, tx db.Tx, queries *db.Queries, ids postgresScope) error {
		requestHash, err := reviewBatchRequestHash(scope, command)
		if err != nil {
			return err
		}
		record := store.mutationRecord(
			scope,
			reviewBatchIdempotencyScope,
			command.IdempotencyKey,
			requestHash,
			command.ImportRunID,
		)
		replayed, attemptID, isReplay, err := beginWorkflowMutation[ReviewBatchResult](
			ctx,
			store.idempotency,
			tx,
			record,
			200,
			func(value ReviewBatchResult) bool {
				return value.RunVersion == command.ExpectedRunVersion+2 &&
					value.AcceptedCount == uint64(len(command.AcceptedRows)) &&
					validSHA256Digest(value.DecisionSetHash) &&
					validSHA256Digest(value.IdentityBindingSetHash)
			},
		)
		if err != nil {
			return err
		}
		if isReplay {
			result = replayed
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
		if locked.Version != int64(command.ExpectedRunVersion) ||
			locked.PreviewHash.String != command.ExpectedPreviewHash ||
			(locked.State != string(ImportRunPreviewReady) && locked.State != string(ImportRunReviewInProgress)) {
			return stalePreviewProblem()
		}
		preview, err := loadFullPreview(ctx, tx, queries, ids, importRunID, locked)
		if err != nil {
			return err
		}
		if len(preview.Rows) == 0 || len(preview.Rows) > MaxReviewBatchRows {
			return invalidDomainValue("review_batch", "row_count_outside_limit")
		}
		accepted := make(map[string]ReviewBatchAcceptedRow, len(command.AcceptedRows))
		for _, row := range command.AcceptedRows {
			accepted[row.StagedRowID] = row
		}
		expectedVersions := make(map[string]uint64, len(preview.Rows))
		for index := range preview.Rows {
			row := &preview.Rows[index]
			expectedVersions[row.Coordinate.StagedRowID] = row.DecisionVersion
			selected, include := accepted[row.Coordinate.StagedRowID]
			if !include {
				row.Decision = DecisionReject
				row.Observation = nil
				row.DecisionVersion++
				continue
			}
			if selected.ExpectedRowVersion != row.DecisionVersion ||
				len(row.Issues) != 0 ||
				len(row.DuplicateCandidates) != 0 {
				return validationFailedProblem()
			}
			row.Decision = DecisionEditAccept
			row.Candidate = selected.ApprovedCandidate
			if preview.StockMutationMode == StockMutationModeApply {
				if selected.Observation == nil {
					return invalidDomainValue("observation", "accepted_stock_requires_provenance")
				}
				if selected.Observation.Kind == ObservationKindOperatorAttested &&
					selected.Observation.AttestedByActorID != scope.ActorID {
					return invalidDomainValue("observation", "attester_actor_mismatch")
				}
				observation, normalizeErr := NormalizeObservation(ObservationInput{
					Kind: selected.Observation.Kind, SourceReference: selected.Observation.SourceReference,
					OriginalValue: selected.Observation.OriginalValue, Timezone: selected.Observation.Timezone,
					Precision: selected.Observation.Precision, EvidenceHash: selected.Observation.EvidenceHash,
					ServerReceivedAt: store.currentTime(), AttestedByActorID: selected.Observation.AttestedByActorID,
				})
				if normalizeErr != nil {
					return normalizeErr
				}
				row.Observation = &observation
			}
			row.DecisionVersion++
			delete(accepted, row.Coordinate.StagedRowID)
		}
		if len(accepted) != 0 {
			return stalePreviewProblem()
		}
		recomputed, err := BuildPreview(PreviewInput{
			TenantID: preview.TenantID, StoreID: preview.StoreID, OutletID: preview.OutletID,
			ParseRunID: preview.ParseRunID, ParseRunVersion: preview.ParseRunVersion,
			MappingProfile: preview.MappingProfile, StockMutationMode: preview.StockMutationMode, Rows: preview.Rows,
		})
		if err != nil {
			return err
		}
		parseRunID, err := postgresUUID(preview.ParseRunID)
		if err != nil {
			return err
		}
		decisionIDs := make(map[string]string, len(recomputed.Rows))
		priorIdentities := make(map[string]reviewBatchPriorIdentity, len(command.AcceptedRows))
		for _, row := range recomputed.Rows {
			updated, updateErr := upsertPreviewDecision(
				ctx, tx, queries, ids, scope, importRunID, parseRunID, row,
				int64(expectedVersions[row.Coordinate.StagedRowID]),
			)
			if updateErr != nil {
				return updateErr
			}
			decisionIDs[row.Coordinate.StagedRowID] = postgresUUIDString(updated.DecisionID)
			if row.Decision == DecisionEditAccept {
				currentBinding, bindingErr := queries.LockCatalogIdentityBindingForDecision(ctx, tx, db.LockCatalogIdentityBindingForDecisionParams{
					TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
					ImportRunID: importRunID, DecisionID: updated.DecisionID,
				})
				if bindingErr == nil {
					allocationRows, allocationErr := queries.LockCatalogIdentityAllocationsForBinding(ctx, tx, db.LockCatalogIdentityAllocationsForBindingParams{
						TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
						BindingID: currentBinding.BindingID,
					})
					if allocationErr != nil {
						return allocationErr
					}
					priorIdentities[row.Coordinate.StagedRowID] = reviewBatchPriorIdentity{
						binding: currentBinding, allocations: allocationRows,
					}
				} else if !errors.Is(bindingErr, pgx.ErrNoRows) {
					return bindingErr
				}
				continue
			}
			if deactivateErr := deactivateCatalogIdentityBindingForDecision(
				ctx, tx, queries, ids, importRunID, updated.DecisionID, attemptUUID,
			); deactivateErr != nil {
				return deactivateErr
			}
		}
		provenanceHash, err := previewProvenanceHash(recomputed)
		if err != nil {
			return err
		}
		emptyIdentityHash, err := ComputeCatalogIdentityBindingSetHash(
			scope, command.ImportRunID, command.ExpectedRunVersion+1, []CatalogIdentityBinding{},
		)
		if err != nil {
			return err
		}
		transition := transitionParams(
			ids, importRunID, locked.Version, ImportRunReviewInProgress, recomputed, provenanceHash,
		)
		transition.IdentityBindingSetHash.String = emptyIdentityHash
		transition.IdentityBindingSetHash.Valid = true
		run, err := queries.TransitionCatalogImportRun(ctx, tx, transition)
		if err != nil {
			return err
		}
		orderedAccepted := append([]ReviewBatchAcceptedRow(nil), command.AcceptedRows...)
		slices.SortFunc(orderedAccepted, func(left, right ReviewBatchAcceptedRow) int {
			if left.StagedRowID < right.StagedRowID {
				return -1
			}
			if left.StagedRowID > right.StagedRowID {
				return 1
			}
			return 0
		})
		identityRequests := make([]catalog.CatalogRowIdentityRequest, 0, len(orderedAccepted))
		for _, selected := range orderedAccepted {
			identityRequests = append(identityRequests, selected.IdentitySelection)
		}
		resolutions := make([]catalog.CatalogIdentityResolution, 0, len(identityRequests))
		if len(identityRequests) != 0 {
			identityTx, bindErr := catalog.BindCatalogIdentity(ctx, tx, catalog.CatalogScope{
				TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID,
			})
			if bindErr != nil {
				return bindErr
			}
			priorFacts := make([]catalog.LockedAllocationFact, 0, len(identityRequests)*4)
			for _, selected := range orderedAccepted {
				prior, exists := priorIdentities[selected.StagedRowID]
				if !exists {
					continue
				}
				priorFacts = append(priorFacts, reviewBatchPriorAllocationFacts(
					selected.IdentitySelection,
					prior.binding,
					prior.allocations,
				)...)
			}
			priorProof := catalog.LockedAllocationProof{}
			if len(priorFacts) != 0 {
				priorProof, bindErr = identityTx.SealLockedAllocations(priorFacts)
				if bindErr != nil {
					return bindErr
				}
			}
			resolutions, bindErr = identityTx.Resolve(ctx, identityRequests, priorProof)
			if bindErr != nil {
				return bindErr
			}
			if len(resolutions) != len(orderedAccepted) {
				return ErrCatalogIdentityBindingInvalid
			}
		}
		recomputedRows := make(map[string]PreviewRow, len(recomputed.Rows))
		for _, row := range recomputed.Rows {
			recomputedRows[row.Coordinate.StagedRowID] = row
		}
		bindings := make([]CatalogIdentityBinding, 0, len(orderedAccepted))
		for index, selected := range orderedAccepted {
			row, exists := recomputedRows[selected.StagedRowID]
			if !exists || !validSHA256Digest(row.ApprovedRowHash) {
				return stalePreviewProblem()
			}
			decisionID, parseErr := postgresUUID(decisionIDs[selected.StagedRowID])
			if parseErr != nil {
				return parseErr
			}
			stagedRowID, parseErr := postgresUUID(selected.StagedRowID)
			if parseErr != nil {
				return parseErr
			}
			prior, hasPrior := priorIdentities[selected.StagedRowID]
			bindingID := ""
			if hasPrior {
				bindingID = postgresUUIDString(prior.binding.BindingID)
			} else {
				newBindingID, randomErr := uuid.NewRandom()
				if randomErr != nil {
					return randomErr
				}
				bindingID = newBindingID.String()
			}
			binding := catalogIdentityBindingFromResolution(scope, db.LockCatalogIdentityBindingContextRow{
				ImportRunID: importRunID, ParseRunID: parseRunID, RunVersion: run.Version,
				RunState: string(ImportRunReviewInProgress), DecisionID: decisionID, StagedRowID: stagedRowID,
				DecisionVersion: int64(row.DecisionVersion),
				ApprovedRowHash: pgtype.Text{String: row.ApprovedRowHash, Valid: true},
				Decision:        string(row.Decision),
			}, resolutions[index], bindingID)
			if hasPrior {
				binding.BindingVersion = uint64(prior.binding.BindingVersion)
			}
			binding, parseErr = NormalizeCatalogIdentityBinding(scope, binding)
			if parseErr != nil {
				return parseErr
			}
			insertParams := identityBindingInsertParams(ids, binding)
			insertParams.AttemptID = attemptUUID
			insertParams.ParseRunID = parseRunID
			inserted, insertErr := queries.InsertCatalogIdentityBinding(ctx, tx, insertParams)
			if insertErr != nil {
				return insertErr
			}
			binding = catalogIdentityBindingFromInsert(inserted)
			desiredAllocations := make(map[string]struct{}, 4)
			for _, allocation := range identityBindingAllocations(binding) {
				desiredAllocations[string(allocation.kind)+":"+allocation.id] = struct{}{}
			}
			retainedAllocations := make(map[string]struct{}, len(prior.allocations))
			dormantAllocations := make(map[string]db.LockCatalogIdentityAllocationsForBindingRow, len(prior.allocations))
			for _, allocation := range prior.allocations {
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
				allocationID, allocationErr := postgresUUID(allocation.id)
				if allocationErr != nil {
					return allocationErr
				}
				if _, allocationErr = queries.InsertCatalogIdentityAllocation(ctx, tx, db.InsertCatalogIdentityAllocationParams{
					AttemptID: attemptUUID, TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
					AllocationID: allocationID, EntityKind: string(allocation.kind),
					ImportRunID: importRunID, DecisionID: decisionID, BindingID: inserted.BindingID,
					BindingHash: binding.BindingHash, BindingVersion: int64(binding.BindingVersion),
				}); allocationErr != nil {
					if errors.Is(allocationErr, pgx.ErrNoRows) {
						return catalog.ErrCatalogIdentityAllocationInvalid
					}
					return allocationErr
				}
			}
			refreshed, refreshErr := queries.RefreshCatalogIdentityAllocationFactsForBinding(ctx, tx, db.RefreshCatalogIdentityAllocationFactsForBindingParams{
				AttemptID: attemptUUID,
				TenantID:  ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID,
				BindingID: inserted.BindingID, BindingHash: binding.BindingHash,
				BindingVersion: int64(binding.BindingVersion),
			})
			if refreshErr != nil {
				return refreshErr
			}
			if refreshed != int64(len(retainedAllocations)) {
				return catalog.ErrCatalogIdentityAllocationInvalid
			}
			bindings = append(bindings, binding)
		}
		finalRunVersion := uint64(run.Version + 1)
		identitySetHash, err := ComputeCatalogIdentityBindingSetHash(
			scope, command.ImportRunID, finalRunVersion, bindings,
		)
		if err != nil {
			return err
		}
		updated, err := queries.UpdateCatalogImportIdentityBindingSetHash(ctx, tx, db.UpdateCatalogImportIdentityBindingSetHashParams{
			IdentityBindingSetHash: identitySetHash, TenantID: ids.tenantID, StoreID: ids.storeID,
			OutletID: ids.outletID, ImportRunID: importRunID, ExpectedVersion: run.Version,
		})
		if err != nil {
			return err
		}
		if uint64(updated.Version) != finalRunVersion {
			return stalePreviewProblem()
		}
		result = ReviewBatchResult{
			AcceptedCount: uint64(len(command.AcceptedRows)),
			RejectedCount: uint64(len(recomputed.Rows) - len(command.AcceptedRows)),
			RunVersion:    finalRunVersion, DecisionSetHash: recomputed.ApprovedRowsHash,
			IdentityBindingSetHash: identitySetHash,
		}
		if err := store.writeMutationAudit(
			ctx, tx, scope, CapabilityDecisionWrite, "catalog_import.review_batch_recorded", command.ImportRunID,
			map[string]any{
				"accepted_count": result.AcceptedCount, "rejected_count": result.RejectedCount,
				"decision_set_hash":         result.DecisionSetHash,
				"identity_binding_set_hash": result.IdentityBindingSetHash,
			},
		); err != nil {
			return err
		}
		if _, err := completeWorkflowMutation(ctx, store.idempotency, tx, record, attemptID, 200, result); err != nil {
			return err
		}
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ReviewBatchResult{}, stalePreviewProblem()
	}
	return result, err
}

var _ reviewBatchStore = (*PostgresStore)(nil)

func reviewBatchPriorAllocationFacts(
	request catalog.CatalogRowIdentityRequest,
	binding db.LockCatalogIdentityBindingForDecisionRow,
	allocations []db.LockCatalogIdentityAllocationsForBindingRow,
) []catalog.LockedAllocationFact {
	requestByKind := map[catalog.CatalogEntityKind]catalog.CatalogEntityIdentityRequest{
		catalog.CatalogEntityCategory: request.Category,
		catalog.CatalogEntityProduct:  request.Product,
		catalog.CatalogEntityListing:  request.Listing,
		catalog.CatalogEntityStock:    request.Stock,
	}
	referenced := map[catalog.CatalogEntityKind]struct {
		disposition string
		id          pgtype.UUID
	}{
		catalog.CatalogEntityCategory: {disposition: binding.CategoryDisposition, id: binding.CategoryID},
		catalog.CatalogEntityProduct:  {disposition: binding.ProductDisposition, id: binding.ProductID},
		catalog.CatalogEntityListing:  {disposition: binding.ListingDisposition, id: binding.ListingID},
		catalog.CatalogEntityStock:    {disposition: binding.StockDisposition, id: binding.StockID},
	}
	allocationByKey := make(map[string]db.LockCatalogIdentityAllocationsForBindingRow, len(allocations))
	for _, allocation := range allocations {
		if allocation.Lifecycle != "reserved" &&
			allocation.Lifecycle != "frozen" &&
			allocation.Lifecycle != "dormant" {
			continue
		}
		allocationByKey[allocation.EntityKind+":"+postgresUUIDString(allocation.AllocationID)] = allocation
	}
	facts := make([]catalog.LockedAllocationFact, 0, 4)
	for kind, current := range referenced {
		if requestByKind[kind].Disposition != catalog.CatalogIdentityCreateNew ||
			current.disposition != string(catalog.CatalogIdentityCreateNew) {
			continue
		}
		allocation, exists := allocationByKey[string(kind)+":"+postgresUUIDString(current.id)]
		if !exists {
			continue
		}
		facts = append(facts, catalog.LockedAllocationFact{
			BindingID: request.BindingRowID, BindingHash: allocation.BindingHash,
			BindingVersion: uint64(allocation.BindingVersion),
			EntityKind:     kind, EntityID: postgresUUIDString(allocation.AllocationID),
		})
	}
	return facts
}
