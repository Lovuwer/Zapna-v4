package mapping

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	v2035sqlc "github.com/zapna/core/internal/db/v2035sqlc"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/importparser"
	"github.com/zapna/core/internal/uploads"
)

const (
	mappingRunResourceType       = "v2-035.mapping_run"
	mappingWorkerResolveAction   = "v2_035_mapping_run_resolve"
	mappingSampleAuditCapability = "import.mapping.suggestions.read"
	mappingMutationCapability    = "import.mapping.suggestions.write"
)

type PostgresMappingStore struct {
	beginner        coredb.Beginner
	queries         *v2035sqlc.Queries
	idempotency     *idempotency.PostgresStore
	storedResponses mappingStoredResponseStore
	samples         *importparser.PostgresParseRunReadStore
	audit           audit.TxWriter
	enqueuer        MappingProviderEnqueuer
}

func NewPostgresMappingStore(
	beginner coredb.Beginner,
	enqueuer MappingProviderEnqueuer,
) *PostgresMappingStore {
	store := &PostgresMappingStore{
		beginner:    beginner,
		queries:     v2035sqlc.New(),
		idempotency: idempotency.NewPostgresStore(beginner),
		samples:     importparser.NewPostgresParseRunReadStore(beginner, nil),
		audit:       audit.NewPostgresWriter(beginner),
		enqueuer:    enqueuer,
	}
	store.storedResponses = store.idempotency
	return store
}

func (store *PostgresMappingStore) valid() bool {
	return store != nil && store.beginner != nil && store.queries != nil &&
		store.idempotency != nil && store.storedResponses != nil &&
		store.samples != nil && store.audit != nil
}

func (store *PostgresMappingStore) CreateRun(
	ctx context.Context,
	request CreateRunPersistenceRequest,
	build func(importparser.ParseRunSample, GuardSnapshot) (PreparedRun, error),
) (result CreateRunResult, err error) {
	actorType, actorOK := mappingActorType(request.Context.ActorID)
	if !store.valid() || !request.Context.valid() ||
		!actorOK ||
		!canonicalMappingUUID(request.ParseRunID) ||
		!validOpaqueMappingKey(request.IdempotencyKey) ||
		request.RequestHash == "" || request.Now.IsZero() || build == nil {
		return CreateRunResult{}, ErrMappingConfiguration
	}
	err = coredb.WithTenant(
		ctx,
		store.beginner,
		coredb.TenantContext{
			TenantID:  request.Context.Scope.TenantID,
			RequestID: request.Context.RequestID,
			ActorID:   request.Context.ActorID,
		},
		func(ctx context.Context, tx coredb.Tx) error {
			begin, err := store.idempotency.BeginTx(ctx, tx, idempotency.Record{
				TenantID:    request.Context.Scope.TenantID,
				Scope:       MappingCreateIdempotencyScope,
				Key:         request.IdempotencyKey,
				RequestHash: request.RequestHash,
				ActorType:   actorType,
				ActorID:     request.Context.ActorID,
				RequestID:   request.Context.RequestID,
				ExpiresAt:   request.Now.Add(24 * time.Hour),
			})
			if err != nil {
				return mapMappingIdempotencyError(err)
			}
			switch begin.Outcome {
			case idempotency.BeginKeyReuse:
				return ErrMappingIdempotencyConflict
			case idempotency.BeginInProgress:
				return ErrMappingInProgress
			case idempotency.BeginReplay, idempotency.BeginTerminalReplay:
				if begin.Record.ResourceType != mappingRunResourceType ||
					!canonicalMappingUUID(begin.Record.ResourceID) {
					return ErrMappingIdempotencyConflict
				}
				row, err := store.queries.GetV2035MappingRun(
					ctx,
					tx,
					runParams(request.Context.Scope, begin.Record.ResourceID),
				)
				if errors.Is(err, pgx.ErrNoRows) {
					return ErrMappingNotFound
				}
				if err != nil {
					return err
				}
				run, err := mappingRunFromDB(row)
				if err != nil {
					return err
				}
				result = CreateRunResult{Run: run, Replayed: true}
				return nil
			case idempotency.BeginStarted:
			default:
				return ErrMappingIdempotencyConflict
			}

			guards, err := store.guardSnapshotTx(ctx, tx, request.Context.Scope)
			if err != nil {
				return err
			}
			sample, err := store.samples.SampleInputTx(
				ctx,
				tx,
				parseReadRequest(request.Context),
				request.ParseRunID,
				importparser.DefaultParserLimits().MaxRows+1,
				store.audit,
				mappingSampleAuditEntry(
					request.Context,
					request.ParseRunID,
					"mapping.run.create.sample",
					request.Now,
				),
			)
			if err != nil {
				return err
			}
			prepared, err := build(sample, guards)
			if err != nil {
				return err
			}
			if err := validatePreparedRun(request, prepared); err != nil {
				return err
			}

			inserted, err := store.queries.CreateV2035MappingRun(
				ctx,
				tx,
				v2035sqlc.CreateV2035MappingRunParams{
					TenantID:                  request.Context.Scope.TenantID,
					StoreID:                   request.Context.Scope.StoreID,
					OutletID:                  request.Context.Scope.OutletID,
					MappingRunID:              prepared.Run.MappingRunID,
					ParseRunID:                prepared.Run.ParseRunID,
					ImportKind:                string(prepared.Run.ImportKind),
					SampleHash:                prepared.Run.SampleHash,
					InputSnapshotHash:         prepared.Run.InputSnapshotHash,
					DeterministicRulesVersion: prepared.Run.DeterministicRulesVersion,
					ProviderKey:               string(prepared.Run.ProviderKey),
					ModelID:                   prepared.Run.ModelID,
					ResponseSchemaVersion:     prepared.Run.ResponseSchemaVersion,
					CreatedByActorID:          prepared.Run.CreatedByActorID,
					CreatedAt:                 request.Now.UTC(),
				},
			)
			if err != nil {
				return err
			}
			for _, suggestion := range prepared.Suggestions {
				if err := store.insertSuggestionTx(ctx, tx, suggestion); err != nil {
					return err
				}
			}

			deterministic, err := store.queries.TransitionV2035MappingRun(
				ctx,
				tx,
				transitionParams(
					inserted,
					RunStateDeterministicSuggested,
					ProviderOutcomeNotRequested,
					"",
					false,
					nextMappingUpdateTime(request.Now, inserted.UpdatedAt),
				),
			)
			if err != nil {
				return err
			}
			finalRow, err := store.queries.TransitionV2035MappingRun(
				ctx,
				tx,
				transitionParams(
					deterministic,
					prepared.Run.State,
					prepared.Run.ProviderOutcome,
					"",
					false,
					nextMappingUpdateTime(request.Now, deterministic.UpdatedAt),
				),
			)
			if err != nil {
				return err
			}
			if prepared.ProviderJob != nil {
				if store.enqueuer == nil {
					return ErrMappingConfiguration
				}
				if err := store.enqueuer.EnqueueMappingProviderTx(
					ctx,
					tx,
					*prepared.ProviderJob,
				); err != nil {
					return err
				}
			}
			finalRun, err := mappingRunFromDB(finalRow)
			if err != nil {
				return err
			}
			if err := audit.RequiredWriteTx(
				ctx,
				store.audit,
				tx,
				mappingRunCreatedAuditEntry(
					request.Context,
					request.ParseRunID,
					finalRun.MappingRunID,
					request.IdempotencyKey,
					finalRun.State,
					finalRun.StateVersion,
					finalRun.ProviderKey,
					finalRun.ProviderOutcome,
					len(prepared.Suggestions),
					request.Now,
				),
			); err != nil {
				return err
			}
			if err := store.idempotency.CompleteResourceTx(
				ctx,
				tx,
				idempotency.ResourceCompletion{
					TenantID:     request.Context.Scope.TenantID,
					Scope:        MappingCreateIdempotencyScope,
					Key:          request.IdempotencyKey,
					ResourceType: mappingRunResourceType,
					ResourceID:   finalRun.MappingRunID,
				},
			); err != nil {
				return mapMappingIdempotencyError(err)
			}
			result = CreateRunResult{Run: finalRun}
			return nil
		},
	)
	return result, err
}

func (store *PostgresMappingStore) ClaimProvider(
	ctx context.Context,
	request ProviderClaimRequest,
) (claim ProviderClaim, err error) {
	if !store.valid() || !request.matches(request.MappingRunID) ||
		!request.ExpectedProviderKey.Valid() ||
		request.ExpectedProviderKey == ProviderNone ||
		request.Now.IsZero() || request.Lease <= 0 {
		return ProviderClaim{}, ErrMappingConfiguration
	}
	workerActorType, workerActorOK := mappingActorType(MappingWorkerActor)
	if !workerActorOK {
		return ProviderClaim{}, ErrMappingConfiguration
	}
	requestID := uuid.NewString()
	var scope Scope
	err = coredb.WithPlatformGlobal(
		ctx,
		store.beginner,
		coredb.PlatformContext{
			TenantID:  coredb.PlatformTenantID,
			Action:    mappingWorkerResolveAction,
			RequestID: requestID,
			ActorID:   MappingWorkerActor,
		},
		func(ctx context.Context, tx coredb.Tx) error {
			if err := store.queries.SetV2035MappingWorkerContext(
				ctx,
				tx,
				request.MappingRunID,
			); err != nil {
				return err
			}
			row, err := store.queries.ResolveV2035MappingWorkerScope(
				ctx,
				tx,
				request.MappingRunID,
			)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrMappingNotFound
			}
			if err != nil {
				return err
			}
			scope = Scope{
				TenantID: row.TenantID,
				StoreID:  row.StoreID,
				OutletID: row.OutletID,
			}
			if !scope.valid() || row.MappingRunID != request.MappingRunID {
				return ErrMappingConfiguration
			}
			return nil
		},
	)
	if err != nil {
		return ProviderClaim{}, err
	}

	err = coredb.WithTenant(
		ctx,
		store.beginner,
		coredb.TenantContext{
			TenantID:  scope.TenantID,
			RequestID: requestID,
			ActorID:   MappingWorkerActor,
		},
		func(ctx context.Context, tx coredb.Tx) error {
			row, err := store.queries.GetV2035MappingRunForUpdate(
				ctx,
				tx,
				runForUpdateParams(scope, request.MappingRunID),
			)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrMappingNotFound
			}
			if err != nil {
				return err
			}
			run, err := mappingRunFromDB(row)
			if err != nil {
				return err
			}

			// The provider identity is part of immutable run lineage. Reject a
			// misrouted job before guards, sample reads, idempotency, or leases.
			if request.ExpectedProviderKey != run.ProviderKey {
				return ErrMappingConfiguration
			}
			if providerRunTerminal(run) {
				claim = ProviderClaim{Run: run, AlreadyCompleted: true}
				return nil
			}
			if run.State != RunStateProviderPending {
				return ErrMappingStaleVersion
			}
			guards, err := store.guardSnapshotTx(ctx, tx, scope)
			if err != nil {
				return err
			}
			if err := guards.allowsProvider(run.ProviderKey); err != nil {
				return err
			}
			workerContext := RequestContext{
				Scope:     scope,
				ActorID:   MappingWorkerActor,
				RequestID: requestID,
			}
			sample, err := store.samples.SampleInputTx(
				ctx,
				tx,
				parseReadRequest(workerContext),
				run.ParseRunID,
				importparser.DefaultParserLimits().MaxRows+1,
				store.audit,
				mappingSampleAuditEntry(
					workerContext,
					run.ParseRunID,
					"mapping.provider.claim.sample",
					request.Now,
				),
			)
			if err != nil {
				return err
			}
			if !sameMappingSample(run, sample) {
				return ErrMappingSnapshotDrift
			}

			requestHash := providerRequestHash(run)
			begin, err := store.idempotency.BeginTx(ctx, tx, idempotency.Record{
				TenantID:    scope.TenantID,
				Scope:       MappingProviderIdempotencyScope,
				Key:         request.IdempotencyRef,
				RequestHash: requestHash,
				ActorType:   workerActorType,
				ActorID:     MappingWorkerActor,
				RequestID:   uuid.NewString(),
				ExpiresAt:   request.Now.Add(24 * time.Hour),
			})
			if err != nil {
				return mapMappingIdempotencyError(err)
			}

			attemptRecord := begin.Record
			switch begin.Outcome {
			case idempotency.BeginKeyReuse:
				return ErrMappingIdempotencyConflict
			case idempotency.BeginReplay, idempotency.BeginTerminalReplay:
				return ErrMappingStaleVersion
			case idempotency.BeginStarted:
			case idempotency.BeginInProgress:
				switch begin.Record.State {
				case idempotency.StateFailedRetry:
					restarted, err := store.idempotency.RestartFailedRetryableTx(
						ctx,
						tx,
						scope.TenantID,
						MappingProviderIdempotencyScope,
						request.IdempotencyRef,
						requestHash,
					)
					if err != nil {
						return mapMappingIdempotencyError(err)
					}
					if !restarted.Won {
						return ErrMappingInProgress
					}
					attemptRecord = restarted.Record
				case idempotency.StateInProgress:
					if run.ProviderLeaseExpiresAt == nil ||
						request.Now.Before(*run.ProviderLeaseExpiresAt) {
						return ErrMappingInProgress
					}
					failed, err := store.idempotency.MarkFailedRetryableTx(
						ctx,
						tx,
						scope.TenantID,
						MappingProviderIdempotencyScope,
						request.IdempotencyRef,
						mappingProviderRetryableFailure(
							requestHash,
							begin.Record.RequestID,
						),
					)
					if err != nil {
						return mapMappingIdempotencyError(err)
					}
					if !failed.Won {
						return ErrMappingInProgress
					}
					restarted, err := store.idempotency.RestartFailedRetryableTx(
						ctx,
						tx,
						scope.TenantID,
						MappingProviderIdempotencyScope,
						request.IdempotencyRef,
						requestHash,
					)
					if err != nil {
						return mapMappingIdempotencyError(err)
					}
					if !restarted.Won {
						return ErrMappingInProgress
					}
					attemptRecord = restarted.Record
				default:
					return ErrMappingStaleVersion
				}
			default:
				return ErrMappingIdempotencyConflict
			}
			if !canonicalMappingUUID(attemptRecord.RequestID) {
				return ErrMappingConfiguration
			}

			mappingAttemptID := uuid.NewString()
			claimTime := nextMappingUpdateTime(request.Now, row.UpdatedAt)
			leased, err := store.queries.ClaimV2035MappingProviderLease(
				ctx,
				tx,
				v2035sqlc.ClaimV2035MappingProviderLeaseParams{
					ProviderAttemptID:      mappingAttemptID,
					ProviderLeaseExpiresAt: claimTime.Add(request.Lease),
					UpdatedAt:              claimTime,
					TenantID:               scope.TenantID,
					StoreID:                scope.StoreID,
					OutletID:               scope.OutletID,
					MappingRunID:           run.MappingRunID,
					ExpectedStateVersion:   run.StateVersion,
				},
			)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrMappingInProgress
			}
			if err != nil {
				return err
			}
			leasedRun, err := mappingRunFromDB(leased)
			if err != nil {
				return err
			}
			if err := audit.RequiredWriteTx(
				ctx,
				store.audit,
				tx,
				mappingProviderClaimedAuditEntry(
					workerContext,
					leasedRun,
					request.IdempotencyRef,
					request.Now,
				),
			); err != nil {
				return err
			}
			claim = ProviderClaim{
				Run:                  leasedRun,
				Sample:               sample,
				AttemptID:            mappingAttemptID,
				IdempotencyAttemptID: attemptRecord.RequestID,
				IdempotencyKey:       request.IdempotencyRef,
				RequestHash:          requestHash,
			}
			return nil
		},
	)
	return claim, err
}

func (store *PostgresMappingStore) FinishProvider(
	ctx context.Context,
	request ProviderFinishRequest,
) error {
	if !store.valid() || !request.Claim.Run.validIdentity() ||
		!canonicalMappingUUID(request.Claim.AttemptID) ||
		!canonicalMappingUUID(request.Claim.IdempotencyAttemptID) ||
		!validOpaqueMappingKey(request.Claim.IdempotencyKey) ||
		request.Claim.RequestHash == "" || request.Now.IsZero() {
		return ErrMappingConfiguration
	}
	if request.ProviderErr != nil && len(request.Suggestions) != 0 {
		return ErrInvalidSuggestion
	}
	resultHash := ""

	scope := request.Claim.Run.Scope
	requestID := uuid.NewString()
	return coredb.WithTenant(
		ctx,
		store.beginner,
		coredb.TenantContext{
			TenantID:  scope.TenantID,
			RequestID: requestID,
			ActorID:   MappingWorkerActor,
		},
		func(ctx context.Context, tx coredb.Tx) error {
			row, err := store.queries.GetV2035MappingRunForUpdate(
				ctx,
				tx,
				runForUpdateParams(scope, request.Claim.Run.MappingRunID),
			)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrMappingNotFound
			}
			if err != nil {
				return err
			}
			current, err := mappingRunFromDB(row)
			if err != nil {
				return err
			}
			if current.StateVersion != request.Claim.Run.StateVersion ||
				current.ProviderAttemptID != request.Claim.AttemptID ||
				current.State != RunStateProviderPending ||
				current.ProviderKey != request.Claim.Run.ProviderKey {
				return ErrMappingStaleVersion
			}

			workerContext := RequestContext{
				Scope:     scope,
				ActorID:   MappingWorkerActor,
				RequestID: requestID,
			}
			sample, err := store.samples.SampleInputTx(
				ctx,
				tx,
				parseReadRequest(workerContext),
				current.ParseRunID,
				importparser.DefaultParserLimits().MaxRows+1,
				store.audit,
				mappingSampleAuditEntry(
					workerContext,
					current.ParseRunID,
					"mapping.provider.finish.sample",
					request.Now,
				),
			)
			if err != nil {
				return err
			}
			if !sameMappingSample(current, sample) {
				return ErrMappingSnapshotDrift
			}
			if request.ProviderErr == nil {
				resultHash, err = providerResultHashForSample(
					sample,
					request.Suggestions,
				)
				if err != nil {
					return err
				}
			}

			idempotencyCtx := idempotency.ContextWithIdempotencyAttempt(
				ctx,
				request.Claim.IdempotencyAttemptID,
			)
			var finalRow v2035sqlc.MappingRun
			if request.ProviderErr == nil {
				proposals := make([]StoredSuggestion, 0, len(request.Suggestions))
				for _, suggestion := range request.Suggestions {
					if suggestion.ImportKind != current.ImportKind {
						return ErrInvalidSuggestion
					}
					proposals = append(proposals, StoredSuggestion{
						Scope:        current.Scope,
						MappingRunID: current.MappingRunID,
						ParseRunID:   current.ParseRunID,
						SuggestionID: uuid.NewString(),
						SuggestionKey: suggestionKey(
							current.ProviderKey,
							suggestion,
						),
						ProviderKey:        current.ProviderKey,
						ProviderResultHash: resultHash,
						Suggestion:         suggestion,
						ReviewState:        ReviewStateSuggested,
						Version:            1,
						CreatedAt:          request.Now.UTC(),
						UpdatedAt:          request.Now.UTC(),
					})
				}
				for _, proposal := range proposals {
					if err := store.insertSuggestionTx(
						idempotencyCtx,
						tx,
						proposal,
					); err != nil {
						return err
					}
				}
				suggested, err := store.queries.TransitionV2035MappingRun(
					idempotencyCtx,
					tx,
					transitionParams(
						row,
						RunStateProviderSuggested,
						ProviderOutcomeSuggested,
						resultHash,
						true,
						nextMappingUpdateTime(request.Now, row.UpdatedAt),
					),
				)
				if err != nil {
					return err
				}
				finalRow, err = store.queries.TransitionV2035MappingRun(
					idempotencyCtx,
					tx,
					transitionParams(
						suggested,
						RunStateReviewReady,
						ProviderOutcomeSuggested,
						resultHash,
						false,
						nextMappingUpdateTime(request.Now, suggested.UpdatedAt),
					),
				)
				if err != nil {
					return err
				}
			} else {
				state, outcome := providerFailureState(request.ProviderErr)
				finalRow, err = store.queries.TransitionV2035MappingRun(
					idempotencyCtx,
					tx,
					transitionParams(
						row,
						state,
						outcome,
						"",
						true,
						nextMappingUpdateTime(request.Now, row.UpdatedAt),
					),
				)
				if err != nil {
					return err
				}
			}
			finalRun, err := mappingRunFromDB(finalRow)
			if err != nil {
				return err
			}
			if err := audit.RequiredWriteTx(
				idempotencyCtx,
				store.audit,
				tx,
				mappingProviderFinishedAuditEntry(
					workerContext,
					finalRun,
					request.Claim.IdempotencyKey,
					len(request.Suggestions),
					request.Now,
				),
			); err != nil {
				return err
			}
			if err := store.idempotency.CompleteResourceTx(
				idempotencyCtx,
				tx,
				idempotency.ResourceCompletion{
					TenantID:     scope.TenantID,
					Scope:        MappingProviderIdempotencyScope,
					Key:          request.Claim.IdempotencyKey,
					ResourceType: mappingRunResourceType,
					ResourceID:   current.MappingRunID,
				},
			); err != nil {
				return mapMappingIdempotencyError(err)
			}
			return nil
		},
	)
}

func (store *PostgresMappingStore) guardSnapshotTx(
	ctx context.Context,
	tx coredb.Tx,
	scope Scope,
) (GuardSnapshot, error) {
	rows, err := store.queries.GetV2035MappingGuardSnapshot(
		ctx,
		tx,
		v2035sqlc.GetV2035MappingGuardSnapshotParams{
			TenantID: scope.TenantID,
			StoreID:  scope.StoreID,
			OutletID: scope.OutletID,
		},
	)
	if err != nil {
		return nil, err
	}
	snapshot := GuardSnapshot{
		GuardSuggestionsEnabled: false,
		GuardGeminiEnabled:      false,
		GuardProfileActivation:  false,
		GuardEmergencyStop:      false,
	}
	for _, row := range rows {
		key := GuardKey(row.GuardKey)
		if _, ok := snapshot[key]; !ok {
			return nil, ErrMappingConfiguration
		}
		snapshot[key] = row.Enabled
	}
	return snapshot, nil
}

func (store *PostgresMappingStore) insertSuggestionTx(
	ctx context.Context,
	tx coredb.Tx,
	stored StoredSuggestion,
) error {
	if !stored.Scope.valid() ||
		!canonicalMappingUUID(stored.MappingRunID) ||
		!canonicalMappingUUID(stored.ParseRunID) ||
		!canonicalMappingUUID(stored.SuggestionID) ||
		stored.SuggestionKey == "" ||
		!stored.ProviderKey.Valid() ||
		stored.ReviewState != ReviewStateSuggested ||
		stored.ReviewedByActorID != "" ||
		stored.Version != 1 ||
		stored.CreatedAt.IsZero() ||
		stored.UpdatedAt.IsZero() ||
		stored.Suggestion.ImportKind == "" {
		return ErrMappingConfiguration
	}
	if stored.ProviderKey == ProviderNone {
		if stored.ProviderResultHash != "" {
			return ErrMappingConfiguration
		}
	} else if !strings.HasPrefix(stored.ProviderResultHash, "sha256:") {
		return ErrMappingConfiguration
	}
	if err := ValidateSuggestion(stored.Suggestion); err != nil {
		return err
	}
	kind, columnIndex, stagedRowID, err := mappingSourceRef(
		stored.Suggestion.SourceRef,
	)
	if err != nil {
		return err
	}
	return store.queries.InsertV2035MappingSuggestion(
		ctx,
		tx,
		v2035sqlc.InsertV2035MappingSuggestionParams{
			TenantID:           stored.Scope.TenantID,
			StoreID:            stored.Scope.StoreID,
			OutletID:           stored.Scope.OutletID,
			MappingRunID:       stored.MappingRunID,
			ParseRunID:         stored.ParseRunID,
			SuggestionID:       stored.SuggestionID,
			SuggestionKey:      stored.SuggestionKey,
			ProviderKey:        string(stored.ProviderKey),
			ProviderResultHash: stored.ProviderResultHash,
			SuggestionType:     string(stored.Suggestion.Type),
			SourceRefKind:      kind,
			SourceColumnIndex:  columnIndex,
			StagedRowID:        stagedRowID,
			TargetField:        string(stored.Suggestion.Target),
			SuggestedValue:     stored.Suggestion.SuggestedValue,
			Confidence:         int32(stored.Suggestion.Confidence),
			ReasonCode:         string(stored.Suggestion.ReasonCode),
			CreatedAt:          stored.CreatedAt.UTC(),
		},
	)
}

func validatePreparedRun(
	request CreateRunPersistenceRequest,
	prepared PreparedRun,
) error {
	if !prepared.Run.validIdentity() ||
		prepared.Run.Scope != request.Context.Scope ||
		prepared.Run.ParseRunID != request.ParseRunID ||
		prepared.Run.StateVersion != 3 ||
		(prepared.Run.State != RunStateReviewReady &&
			prepared.Run.State != RunStateProviderPending) {
		return ErrMappingConfiguration
	}
	seen := make(map[string]struct{}, len(prepared.Suggestions))
	for _, suggestion := range prepared.Suggestions {
		if suggestion.Scope != prepared.Run.Scope ||
			suggestion.MappingRunID != prepared.Run.MappingRunID ||
			suggestion.ParseRunID != prepared.Run.ParseRunID ||
			suggestion.ProviderKey != ProviderNone ||
			suggestion.ProviderResultHash != "" ||
			suggestion.Suggestion.ImportKind != prepared.Run.ImportKind {
			return ErrMappingConfiguration
		}
		if _, duplicate := seen[suggestion.SuggestionKey]; duplicate {
			return ErrInvalidSuggestion
		}
		seen[suggestion.SuggestionKey] = struct{}{}
	}
	if prepared.ProviderJob == nil &&
		prepared.Run.State == RunStateProviderPending ||
		prepared.ProviderJob != nil &&
			prepared.Run.State != RunStateProviderPending {
		return ErrMappingConfiguration
	}
	if prepared.ProviderJob != nil &&
		(!prepared.ProviderJob.valid() ||
			prepared.ProviderJob.MappingRunID != prepared.Run.MappingRunID) {
		return ErrMappingConfiguration
	}
	return nil
}

func sameMappingSample(
	run MappingRun,
	sample importparser.ParseRunSample,
) bool {
	return run.ParseRunID == sample.ParseRunID &&
		run.ImportKind == sample.ImportKind &&
		run.SampleHash == sample.SampleHash &&
		run.InputSnapshotHash == sample.InputSnapshotHash
}

func mappingRunFromDB(row v2035sqlc.MappingRun) (MappingRun, error) {
	run := MappingRun{
		Scope: Scope{
			TenantID: row.TenantID,
			StoreID:  row.StoreID,
			OutletID: row.OutletID,
		},
		MappingRunID:              row.MappingRunID,
		ParseRunID:                row.ParseRunID,
		ImportKind:                importparser.ImportKind(row.ImportKind),
		SampleHash:                row.SampleHash,
		InputSnapshotHash:         row.InputSnapshotHash,
		DeterministicRulesVersion: row.DeterministicRulesVersion,
		ProviderKey:               ProviderKey(row.ProviderKey),
		ResponseSchemaVersion:     row.ResponseSchemaVersion,
		ProviderOutcome:           ProviderOutcome(row.ProviderOutcome),
		State:                     RunState(row.State),
		StateVersion:              row.StateVersion,
		CreatedByActorID:          row.CreatedByActorID,
		CreatedAt:                 row.CreatedAt.UTC(),
		UpdatedAt:                 row.UpdatedAt.UTC(),
	}
	if row.ModelID.Valid {
		run.ModelID = row.ModelID.String
	}
	if row.ProviderResultHash.Valid {
		run.ProviderResultHash = row.ProviderResultHash.String
	}
	if row.ProviderAttemptID.Valid {
		run.ProviderAttemptID = row.ProviderAttemptID.String
	}
	if row.ProviderLeaseExpiresAt.Valid {
		value := row.ProviderLeaseExpiresAt.Time.UTC()
		run.ProviderLeaseExpiresAt = &value
	}
	if !run.validIdentity() ||
		run.ProviderAttemptID != "" &&
			!canonicalMappingUUID(run.ProviderAttemptID) {
		return MappingRun{}, ErrMappingConfiguration
	}
	return run, nil
}

func runParams(
	scope Scope,
	mappingRunID string,
) v2035sqlc.GetV2035MappingRunParams {
	return v2035sqlc.GetV2035MappingRunParams{
		TenantID:     scope.TenantID,
		StoreID:      scope.StoreID,
		OutletID:     scope.OutletID,
		MappingRunID: mappingRunID,
	}
}

func runForUpdateParams(
	scope Scope,
	mappingRunID string,
) v2035sqlc.GetV2035MappingRunForUpdateParams {
	return v2035sqlc.GetV2035MappingRunForUpdateParams{
		TenantID:     scope.TenantID,
		StoreID:      scope.StoreID,
		OutletID:     scope.OutletID,
		MappingRunID: mappingRunID,
	}
}

func transitionParams(
	row v2035sqlc.MappingRun,
	to RunState,
	outcome ProviderOutcome,
	resultHash string,
	clearLease bool,
	now time.Time,
) v2035sqlc.TransitionV2035MappingRunParams {
	return v2035sqlc.TransitionV2035MappingRunParams{
		ToState:              string(to),
		ProviderOutcome:      string(outcome),
		ProviderResultHash:   resultHash,
		ClearProviderLease:   clearLease,
		UpdatedAt:            now.UTC(),
		TenantID:             row.TenantID,
		StoreID:              row.StoreID,
		OutletID:             row.OutletID,
		MappingRunID:         row.MappingRunID,
		FromState:            row.State,
		ExpectedStateVersion: row.StateVersion,
	}
}

func parseReadRequest(request RequestContext) importparser.ParseRunReadRequest {
	actorType, _ := mappingActorType(request.ActorID)
	return importparser.ParseRunReadRequest{
		Scope: uploads.Scope{
			TenantID: request.Scope.TenantID,
			StoreID:  request.Scope.StoreID,
			OutletID: request.Scope.OutletID,
		},
		ActorType: actorType,
		ActorID:   request.ActorID,
		RequestID: request.RequestID,
	}
}

func mappingSampleAuditEntry(
	request RequestContext,
	parseRunID string,
	action string,
	now time.Time,
) audit.Entry {
	actorType, _ := mappingActorType(request.ActorID)
	return audit.Entry{
		TenantID:          request.Scope.TenantID,
		RequestID:         request.RequestID,
		ActorType:         actorType,
		ActorID:           request.ActorID,
		Capability:        mappingSampleAuditCapability,
		Action:            action,
		TargetType:        "import_parse_run",
		TargetID:          parseRunID,
		Decision:          "allow",
		Reason:            "scrubbed_mapping_sample",
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         now.UTC(),
		HighRiskAbortable: true,
	}
}

func mappingRunCreatedAuditEntry(
	request RequestContext,
	parseRunID string,
	mappingRunID string,
	idempotencyKey string,
	state RunState,
	stateVersion int64,
	providerKey ProviderKey,
	providerOutcome ProviderOutcome,
	suggestionCount int,
	now time.Time,
) audit.Entry {
	actorType, _ := mappingActorType(request.ActorID)
	return audit.Entry{
		TenantID:         request.Scope.TenantID,
		RequestID:        request.RequestID,
		ActorType:        actorType,
		ActorID:          request.ActorID,
		Capability:       mappingMutationCapability,
		Action:           "mapping.run.created",
		TargetType:       "mapping_run",
		TargetID:         mappingRunID,
		Decision:         "allow",
		Reason:           "mapping_run_created",
		IdempotencyScope: MappingCreateIdempotencyScope,
		IdempotencyKey:   audit.SafeIdempotencyReference(idempotencyKey),
		SafeNew: map[string]any{
			"parse_run_id":     parseRunID,
			"state":            string(state),
			"state_version":    stateVersion,
			"provider_key":     string(providerKey),
			"provider_outcome": string(providerOutcome),
			"suggestion_count": suggestionCount,
		},
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         now.UTC(),
		HighRiskAbortable: true,
	}
}

func mappingProviderClaimedAuditEntry(
	request RequestContext,
	run MappingRun,
	idempotencyKey string,
	now time.Time,
) audit.Entry {
	actorType, _ := mappingActorType(request.ActorID)
	return audit.Entry{
		TenantID:         request.Scope.TenantID,
		RequestID:        request.RequestID,
		ActorType:        actorType,
		ActorID:          request.ActorID,
		Capability:       mappingMutationCapability,
		Action:           "mapping.provider.claimed",
		TargetType:       "mapping_run",
		TargetID:         run.MappingRunID,
		Decision:         "allow",
		Reason:           "mapping_provider_claimed",
		IdempotencyScope: MappingProviderIdempotencyScope,
		IdempotencyKey:   audit.SafeIdempotencyReference(idempotencyKey),
		SafeNew: map[string]any{
			"state":               string(run.State),
			"state_version":       run.StateVersion,
			"provider_key":        string(run.ProviderKey),
			"provider_attempt_id": run.ProviderAttemptID,
		},
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         now.UTC(),
		HighRiskAbortable: true,
	}
}

func mappingProviderFinishedAuditEntry(
	request RequestContext,
	run MappingRun,
	idempotencyKey string,
	suggestionCount int,
	now time.Time,
) audit.Entry {
	actorType, _ := mappingActorType(request.ActorID)
	return audit.Entry{
		TenantID:         request.Scope.TenantID,
		RequestID:        request.RequestID,
		ActorType:        actorType,
		ActorID:          request.ActorID,
		Capability:       mappingMutationCapability,
		Action:           "mapping.provider.finished",
		TargetType:       "mapping_run",
		TargetID:         run.MappingRunID,
		Decision:         "allow",
		Reason:           "mapping_provider_finished",
		IdempotencyScope: MappingProviderIdempotencyScope,
		IdempotencyKey:   audit.SafeIdempotencyReference(idempotencyKey),
		SafeNew: map[string]any{
			"state":                string(run.State),
			"state_version":        run.StateVersion,
			"provider_key":         string(run.ProviderKey),
			"provider_outcome":     string(run.ProviderOutcome),
			"provider_result_hash": run.ProviderResultHash,
			"suggestion_count":     suggestionCount,
		},
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         now.UTC(),
		HighRiskAbortable: true,
	}
}

func providerFailureState(err error) (RunState, ProviderOutcome) {
	switch {
	case errors.Is(err, ErrProviderUnavailable):
		return RunStateReviewReady, ProviderOutcomeUnavailable
	case errors.Is(err, ErrProviderTimeout):
		return RunStateReviewReady, ProviderOutcomeTimedOut
	case errors.Is(err, ErrPromptInjectionDetected):
		return RunStateRejectedSuspicious, ProviderOutcomeRejected
	case errors.Is(err, ErrStructuredOutputInvalid),
		errors.Is(err, ErrProviderConfiguration):
		return RunStateFailedSchema, ProviderOutcomeRejected
	default:
		return RunStateFailedProvider, ProviderOutcomeUnavailable
	}
}

func providerRunTerminal(run MappingRun) bool {
	switch run.State {
	case RunStateReviewReady,
		RunStateFailedSchema,
		RunStateFailedProvider,
		RunStateRejectedSuspicious,
		RunStateCancelled,
		RunStateExpired:
		return true
	default:
		return false
	}
}

func mappingProviderRetryableFailure(
	requestHash string,
	expectedAttemptID string,
) idempotency.RetryableFailure {
	return idempotency.RetryableFailure{
		RequestHash:       requestHash,
		ExpectedAttemptID: expectedAttemptID,
		SafeStatus:        503,
		SafeResponse:      []byte(`{"retryable":true}`),
		ProofReference:    "mapping-provider-lease-expired-v1",
	}
}

func nextMappingUpdateTime(candidate, previous time.Time) time.Time {
	candidate = candidate.UTC().Truncate(time.Microsecond)
	previous = previous.UTC().Truncate(time.Microsecond)
	if !candidate.After(previous) {
		return previous.Add(time.Microsecond)
	}
	return candidate
}

func mapMappingIdempotencyError(err error) error {
	switch {
	case errors.Is(err, idempotency.ErrWrongRequestHash):
		return ErrMappingIdempotencyConflict
	case errors.Is(err, idempotency.ErrRecordNotFound):
		return ErrMappingNotFound
	case errors.Is(err, idempotency.ErrStaleAttempt),
		errors.Is(err, idempotency.ErrTerminalStateProtected),
		errors.Is(err, idempotency.ErrRestartNotAllowed):
		return ErrMappingStaleVersion
	default:
		return fmt.Errorf("mapping idempotency: %w", err)
	}
}
