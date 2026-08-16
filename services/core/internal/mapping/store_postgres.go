package mapping

import (
	"context"
	"errors"
	"fmt"
	"strconv"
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
)

type PostgresMappingStore struct {
	beginner    coredb.Beginner
	queries     *v2035sqlc.Queries
	idempotency *idempotency.PostgresStore
	samples     *importparser.PostgresParseRunReadStore
	audit       audit.TxWriter
	enqueuer    MappingProviderEnqueuer
}

func NewPostgresMappingStore(beginner coredb.Beginner, enqueuer MappingProviderEnqueuer) *PostgresMappingStore {
	return &PostgresMappingStore{
		beginner:    beginner,
		queries:     v2035sqlc.New(),
		idempotency: idempotency.NewPostgresStore(beginner),
		samples:     importparser.NewPostgresParseRunReadStore(beginner, nil),
		audit:       audit.NewPostgresWriter(beginner),
		enqueuer:    enqueuer,
	}
}

func (store *PostgresMappingStore) valid() bool {
	return store != nil && store.beginner != nil && store.queries != nil &&
		store.idempotency != nil && store.samples != nil && store.audit != nil &&
		store.enqueuer != nil
}

func (store *PostgresMappingStore) CreateRun(
	ctx context.Context,
	request CreateRunPersistenceRequest,
	build func(importparser.ParseRunSample, GuardSnapshot) (PreparedRun, error),
) (result CreateRunResult, err error) {
	if !store.valid() || !request.Context.valid() ||
		!canonicalMappingUUID(request.ParseRunID) ||
		!validOpaqueMappingKey(request.IdempotencyKey) ||
		request.RequestHash == "" || request.Now.IsZero() || build == nil {
		return CreateRunResult{}, ErrMappingConfiguration
	}
	err = coredb.WithTenant(ctx, store.beginner, coredb.TenantContext{
		TenantID:  request.Context.Scope.TenantID,
		RequestID: request.Context.RequestID,
		ActorID:   request.Context.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		begin, err := store.idempotency.BeginTx(ctx, tx, idempotency.Record{
			TenantID:    request.Context.Scope.TenantID,
			Scope:       MappingCreateIdempotencyScope,
			Key:         request.IdempotencyKey,
			RequestHash: request.RequestHash,
			ActorType:   "operator",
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
			row, err := store.queries.GetV2035MappingRun(ctx, tx, runParams(request.Context.Scope, begin.Record.ResourceID))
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
			parseReadRequest(request.Context, "operator"),
			request.ParseRunID,
			importparser.DefaultParserLimits().MaxRows+1,
			store.audit,
			mappingSampleAuditEntry(request.Context, request.ParseRunID, "mapping.run.create.sample"),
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
		inserted, err := store.queries.CreateV2035MappingRun(ctx, tx, v2035sqlc.CreateV2035MappingRunParams{
			TenantID: request.Context.Scope.TenantID, StoreID: request.Context.Scope.StoreID,
			OutletID: request.Context.Scope.OutletID, MappingRunID: prepared.Run.MappingRunID,
			ParseRunID: prepared.Run.ParseRunID, ImportKind: string(prepared.Run.ImportKind),
			SampleHash: prepared.Run.SampleHash, InputSnapshotHash: prepared.Run.InputSnapshotHash,
			DeterministicRulesVersion: prepared.Run.DeterministicRulesVersion,
			ProviderKey:               string(prepared.Run.ProviderKey), ModelID: prepared.Run.ModelID,
			ResponseSchemaVersion: prepared.Run.ResponseSchemaVersion,
			CreatedByActorID:      prepared.Run.CreatedByActorID, CreatedAt: request.Now.UTC(),
		})
		if err != nil {
			return err
		}
		for _, suggestion := range prepared.Suggestions {
			if err := store.insertSuggestionTx(ctx, tx, suggestion); err != nil {
				return err
			}
		}
		first, err := store.queries.TransitionV2035MappingRun(ctx, tx, transitionParams(
			inserted, RunStateDeterministicSuggested, prepared.Run.ProviderOutcome, "", false,
			nextMappingUpdateTime(request.Now, inserted.UpdatedAt),
		))
		if err != nil {
			return err
		}
		final, err := store.queries.TransitionV2035MappingRun(ctx, tx, transitionParams(
			first, prepared.Run.State, prepared.Run.ProviderOutcome, "", false,
			nextMappingUpdateTime(request.Now, first.UpdatedAt),
		))
		if err != nil {
			return err
		}
		if prepared.ProviderJob != nil {
			if err := store.enqueuer.EnqueueMappingProviderTx(ctx, tx, *prepared.ProviderJob); err != nil {
				return err
			}
		}
		if err := store.idempotency.CompleteResourceTx(ctx, tx, idempotency.ResourceCompletion{
			TenantID: request.Context.Scope.TenantID, Scope: MappingCreateIdempotencyScope,
			Key: request.IdempotencyKey, ResourceType: mappingRunResourceType,
			ResourceID: prepared.Run.MappingRunID,
		}); err != nil {
			return mapMappingIdempotencyError(err)
		}
		run, err := mappingRunFromDB(final)
		if err != nil {
			return err
		}
		result = CreateRunResult{Run: run}
		return nil
	})
	return result, err
}

func (store *PostgresMappingStore) ClaimProvider(
	ctx context.Context,
	request ProviderClaimRequest,
) (claim ProviderClaim, err error) {
	if !store.valid() || !canonicalMappingUUID(request.MappingRunID) ||
		!validOpaqueMappingKey(request.RequestRef) ||
		!validOpaqueMappingKey(request.IdempotencyRef) ||
		request.Now.IsZero() || request.Lease <= 0 {
		return ProviderClaim{}, ErrMappingConfiguration
	}
	requestID := uuid.NewString()
	var scope Scope
	err = coredb.WithPlatformGlobal(ctx, store.beginner, coredb.PlatformContext{
		TenantID: coredb.PlatformTenantID, Action: mappingWorkerResolveAction,
		RequestID: requestID, ActorID: MappingWorkerActor,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if err := store.queries.SetV2035MappingWorkerContext(ctx, tx, request.MappingRunID); err != nil {
			return err
		}
		row, err := store.queries.ResolveV2035MappingWorkerScope(ctx, tx, request.MappingRunID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMappingNotFound
		}
		if err != nil {
			return err
		}
		scope = Scope{TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID}
		if !scope.valid() || row.MappingRunID != request.MappingRunID {
			return ErrMappingConfiguration
		}
		return nil
	})
	if err != nil {
		return ProviderClaim{}, err
	}

	err = coredb.WithTenant(ctx, store.beginner, coredb.TenantContext{
		TenantID: scope.TenantID, RequestID: requestID, ActorID: MappingWorkerActor,
	}, func(ctx context.Context, tx coredb.Tx) error {
		row, err := store.queries.GetV2035MappingRunForUpdate(ctx, tx, runForUpdateParams(scope, request.MappingRunID))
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
		if run.State != RunStateProviderPending {
			if run.ProviderResultHash != "" ||
				run.State == RunStateReviewReady ||
				run.State == RunStateProviderSuggested ||
				run.State == RunStateFailedSchema ||
				run.State == RunStateFailedProvider ||
				run.State == RunStateRejectedSuspicious {
				claim = ProviderClaim{Run: run, AlreadyCompleted: true}
				return nil
			}
			return ErrMappingStaleVersion
		}
		guards, err := store.guardSnapshotTx(ctx, tx, scope)
		if err != nil {
			return err
		}
		if err := guards.allowsProvider(run.ProviderKey); err != nil {
			return err
		}
		sample, err := store.samples.SampleInputTx(
			ctx, tx, parseReadRequest(RequestContext{Scope: scope, ActorID: MappingWorkerActor, RequestID: requestID}, "service"),
			run.ParseRunID, importparser.DefaultParserLimits().MaxRows+1, store.audit,
			mappingSampleAuditEntry(RequestContext{Scope: scope, ActorID: MappingWorkerActor, RequestID: requestID}, run.ParseRunID, "mapping.provider.claim.sample"),
		)
		if err != nil {
			return err
		}
		if !sameMappingSample(run, sample) {
			return ErrMappingSnapshotDrift
		}
		requestHash := providerRequestHash(run)
		idempotencyBegin, err := store.idempotency.BeginTx(ctx, tx, idempotency.Record{
			TenantID: scope.TenantID, Scope: MappingProviderIdempotencyScope,
			Key: request.IdempotencyRef, RequestHash: requestHash,
			ActorType: "service", ActorID: MappingWorkerActor,
			RequestID: uuid.NewString(), ExpiresAt: request.Now.Add(24 * time.Hour),
		})
		if err != nil {
			return mapMappingIdempotencyError(err)
		}
		switch idempotencyBegin.Outcome {
		case idempotency.BeginKeyReuse:
			return ErrMappingIdempotencyConflict
		case idempotency.BeginReplay, idempotency.BeginTerminalReplay:
			claim = ProviderClaim{Run: run, AlreadyCompleted: true}
			return nil
		case idempotency.BeginInProgress:
			if run.ProviderLeaseExpiresAt != nil && request.Now.Before(*run.ProviderLeaseExpiresAt) {
				return ErrMappingInProgress
			}
		case idempotency.BeginStarted:
		default:
			return ErrMappingIdempotencyConflict
		}
		attemptID := uuid.NewString()
		claimTime := nextMappingUpdateTime(request.Now, row.UpdatedAt)
		leased, err := store.queries.ClaimV2035MappingProviderLease(ctx, tx, v2035sqlc.ClaimV2035MappingProviderLeaseParams{
			ProviderAttemptID: attemptID, ProviderLeaseExpiresAt: claimTime.Add(request.Lease),
			UpdatedAt: claimTime, TenantID: scope.TenantID, StoreID: scope.StoreID,
			OutletID: scope.OutletID, MappingRunID: run.MappingRunID,
			ExpectedStateVersion: run.StateVersion,
		})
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
		claim = ProviderClaim{
			Run: leasedRun, Sample: sample, AttemptID: attemptID,
			IdempotencyAttemptID: idempotencyBegin.Record.RequestID,
			IdempotencyKey:       request.IdempotencyRef, RequestHash: requestHash,
		}
		return nil
	})
	return claim, err
}

func (store *PostgresMappingStore) FinishProvider(ctx context.Context, request ProviderFinishRequest) error {
	if !store.valid() || !request.Claim.Run.validIdentity() ||
		!canonicalMappingUUID(request.Claim.AttemptID) ||
		!canonicalMappingUUID(request.Claim.IdempotencyAttemptID) ||
		!validOpaqueMappingKey(request.Claim.IdempotencyKey) ||
		request.Claim.RequestHash == "" || request.Now.IsZero() {
		return ErrMappingConfiguration
	}
	scope := request.Claim.Run.Scope
	requestID := uuid.NewString()
	return coredb.WithTenant(ctx, store.beginner, coredb.TenantContext{
		TenantID: scope.TenantID, RequestID: requestID, ActorID: MappingWorkerActor,
	}, func(ctx context.Context, tx coredb.Tx) error {
		row, err := store.queries.GetV2035MappingRunForUpdate(ctx, tx, runForUpdateParams(scope, request.Claim.Run.MappingRunID))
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
			current.State != RunStateProviderPending {
			return ErrMappingStaleVersion
		}
		sample, err := store.samples.SampleInputTx(
			ctx, tx, parseReadRequest(RequestContext{Scope: scope, ActorID: MappingWorkerActor, RequestID: requestID}, "service"),
			current.ParseRunID, importparser.DefaultParserLimits().MaxRows+1, store.audit,
			mappingSampleAuditEntry(RequestContext{Scope: scope, ActorID: MappingWorkerActor, RequestID: requestID}, current.ParseRunID, "mapping.provider.finish.sample"),
		)
		if err != nil {
			return err
		}
		if !sameMappingSample(current, sample) {
			return ErrMappingSnapshotDrift
		}
		idempotencyCtx := idempotency.ContextWithIdempotencyAttempt(ctx, request.Claim.IdempotencyAttemptID)
		if request.ProviderErr == nil {
			resultHash, err := providerResultHash(request.Suggestions)
			if err != nil {
				return err
			}
			proposals := make([]StoredSuggestion, 0, len(request.Suggestions))
			for _, suggestion := range request.Suggestions {
				if suggestion.ImportKind != current.ImportKind {
					return ErrInvalidSuggestion
				}
				proposals = append(proposals, StoredSuggestion{
					Scope: current.Scope, MappingRunID: current.MappingRunID,
					ParseRunID: current.ParseRunID, SuggestionID: uuid.NewString(),
					SuggestionKey: suggestionKey(current.ProviderKey, suggestion),
					ProviderKey:   current.ProviderKey, ProviderResultHash: resultHash,
					Suggestion: suggestion, ReviewState: ReviewStateSuggested, Version: 1,
					CreatedAt: request.Now.UTC(), UpdatedAt: request.Now.UTC(),
				})
			}
			for _, proposal := range proposals {
				if err := store.insertSuggestionTx(idempotencyCtx, tx, proposal); err != nil {
					return err
				}
			}
			suggested, err := store.queries.TransitionV2035MappingRun(idempotencyCtx, tx, transitionParams(
				row, RunStateProviderSuggested, ProviderOutcomeSuggested, resultHash, true,
				nextMappingUpdateTime(request.Now, row.UpdatedAt),
			))
			if err != nil {
				return err
			}
			if _, err := store.queries.TransitionV2035MappingRun(idempotencyCtx, tx, transitionParams(
				suggested, RunStateReviewReady, ProviderOutcomeSuggested, resultHash, false,
				nextMappingUpdateTime(request.Now, suggested.UpdatedAt),
			)); err != nil {
				return err
			}
		} else {
			state, outcome := providerFailureState(request.ProviderErr)
			if _, err := store.queries.TransitionV2035MappingRun(idempotencyCtx, tx, transitionParams(
				row, state, outcome, "", true, nextMappingUpdateTime(request.Now, row.UpdatedAt),
			)); err != nil {
				return err
			}
		}
		if err := store.idempotency.CompleteResourceTx(idempotencyCtx, tx, idempotency.ResourceCompletion{
			TenantID: scope.TenantID, Scope: MappingProviderIdempotencyScope,
			Key: request.Claim.IdempotencyKey, ResourceType: mappingRunResourceType,
			ResourceID: current.MappingRunID,
		}); err != nil {
			return mapMappingIdempotencyError(err)
		}
		return nil
	})
}

func (store *PostgresMappingStore) guardSnapshotTx(ctx context.Context, tx coredb.Tx, scope Scope) (GuardSnapshot, error) {
	rows, err := store.queries.GetV2035MappingGuardSnapshot(ctx, tx, v2035sqlc.GetV2035MappingGuardSnapshotParams{
		TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID,
	})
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

func (store *PostgresMappingStore) insertSuggestionTx(ctx context.Context, tx coredb.Tx, stored StoredSuggestion) error {
	if stored.Scope.valid() == false || !canonicalMappingUUID(stored.MappingRunID) ||
		!canonicalMappingUUID(stored.ParseRunID) || !canonicalMappingUUID(stored.SuggestionID) ||
		stored.SuggestionKey == "" || stored.ReviewState != ReviewStateSuggested ||
		stored.Version != 1 || stored.Suggestion.ImportKind == "" {
		return ErrMappingConfiguration
	}
	if err := ValidateSuggestion(stored.Suggestion); err != nil {
		return err
	}
	kind, columnIndex, stagedRowID, err := mappingSourceRef(stored.Suggestion.SourceRef)
	if err != nil {
		return err
	}
	return store.queries.InsertV2035MappingSuggestion(ctx, tx, v2035sqlc.InsertV2035MappingSuggestionParams{
		TenantID: stored.Scope.TenantID, StoreID: stored.Scope.StoreID,
		OutletID: stored.Scope.OutletID, MappingRunID: stored.MappingRunID,
		ParseRunID: stored.ParseRunID, SuggestionID: stored.SuggestionID,
		SuggestionKey: stored.SuggestionKey, ProviderKey: string(stored.ProviderKey),
		ProviderResultHash: stored.ProviderResultHash, SuggestionType: string(stored.Suggestion.Type),
		SourceRefKind: kind, SourceColumnIndex: columnIndex, StagedRowID: stagedRowID,
		TargetField: string(stored.Suggestion.Target), SuggestedValue: stored.Suggestion.SuggestedValue,
		Confidence: int32(stored.Suggestion.Confidence), ReasonCode: string(stored.Suggestion.ReasonCode),
		CreatedAt: stored.CreatedAt.UTC(),
	})
}

func validatePreparedRun(request CreateRunPersistenceRequest, prepared PreparedRun) error {
	if !prepared.Run.validIdentity() ||
		prepared.Run.Scope != request.Context.Scope ||
		prepared.Run.ParseRunID != request.ParseRunID ||
		prepared.Run.StateVersion != 3 ||
		(prepared.Run.State != RunStateReviewReady && prepared.Run.State != RunStateProviderPending) {
		return ErrMappingConfiguration
	}
	for _, suggestion := range prepared.Suggestions {
		if suggestion.Scope != prepared.Run.Scope ||
			suggestion.MappingRunID != prepared.Run.MappingRunID ||
			suggestion.ParseRunID != prepared.Run.ParseRunID ||
			suggestion.ProviderKey != ProviderNone ||
			suggestion.Suggestion.ImportKind != prepared.Run.ImportKind {
			return ErrMappingConfiguration
		}
	}
	if prepared.ProviderJob == nil && prepared.Run.State == RunStateProviderPending ||
		prepared.ProviderJob != nil && prepared.Run.State != RunStateProviderPending {
		return ErrMappingConfiguration
	}
	return nil
}

func sameMappingSample(run MappingRun, sample importparser.ParseRunSample) bool {
	return run.ParseRunID == sample.ParseRunID &&
		run.ImportKind == sample.ImportKind &&
		run.SampleHash == sample.SampleHash &&
		run.InputSnapshotHash == sample.InputSnapshotHash
}

func mappingRunFromDB(row v2035sqlc.MappingRun) (MappingRun, error) {
	run := MappingRun{
		Scope:        Scope{TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID},
		MappingRunID: row.MappingRunID, ParseRunID: row.ParseRunID,
		ImportKind: importparser.ImportKind(row.ImportKind), SampleHash: row.SampleHash,
		InputSnapshotHash:         row.InputSnapshotHash,
		DeterministicRulesVersion: row.DeterministicRulesVersion,
		ProviderKey:               ProviderKey(row.ProviderKey), ResponseSchemaVersion: row.ResponseSchemaVersion,
		ProviderOutcome: ProviderOutcome(row.ProviderOutcome), State: RunState(row.State),
		StateVersion: row.StateVersion, CreatedByActorID: row.CreatedByActorID,
		CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(),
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
	if !run.validIdentity() {
		return MappingRun{}, ErrMappingConfiguration
	}
	return run, nil
}

func runParams(scope Scope, mappingRunID string) v2035sqlc.GetV2035MappingRunParams {
	return v2035sqlc.GetV2035MappingRunParams{
		TenantID: scope.TenantID, StoreID: scope.StoreID,
		OutletID: scope.OutletID, MappingRunID: mappingRunID,
	}
}

func runForUpdateParams(scope Scope, mappingRunID string) v2035sqlc.GetV2035MappingRunForUpdateParams {
	return v2035sqlc.GetV2035MappingRunForUpdateParams{
		TenantID: scope.TenantID, StoreID: scope.StoreID,
		OutletID: scope.OutletID, MappingRunID: mappingRunID,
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
		ToState: string(to), ProviderOutcome: string(outcome), ProviderResultHash: resultHash,
		ClearProviderLease: clearLease, UpdatedAt: now.UTC(), TenantID: row.TenantID,
		StoreID: row.StoreID, OutletID: row.OutletID, MappingRunID: row.MappingRunID,
		FromState: row.State, ExpectedStateVersion: row.StateVersion,
	}
}

func parseReadRequest(request RequestContext, actorType string) importparser.ParseRunReadRequest {
	return importparser.ParseRunReadRequest{
		Scope: uploads.Scope{
			TenantID: request.Scope.TenantID,
			StoreID:  request.Scope.StoreID,
			OutletID: request.Scope.OutletID,
		},
		ActorType: actorType, ActorID: request.ActorID, RequestID: request.RequestID,
	}
}

func mappingSampleAuditEntry(request RequestContext, parseRunID, action string) audit.Entry {
	return audit.Entry{
		TenantID: request.Scope.TenantID, RequestID: request.RequestID,
		ActorType: "service", ActorID: request.ActorID,
		Capability: mappingSampleAuditCapability, Action: action,
		TargetType: "import_parse_run", TargetID: parseRunID,
		Decision: "allow", Reason: "scrubbed_mapping_sample",
		RetentionClass: audit.RetentionClassOperationalAudit,
		CreatedAt:      time.Now().UTC(), HighRiskAbortable: true,
	}
}

func mappingSourceRef(sourceRef string) (kind string, columnIndex int32, stagedRowID string, err error) {
	if value, ok := strings.CutPrefix(sourceRef, "column:"); ok {
		index, conversionErr := strconv.ParseInt(value, 10, 32)
		if conversionErr != nil || index < 1 {
			return "", 0, "", ErrInvalidSuggestion
		}
		return "column", int32(index), "", nil
	}
	if value, ok := strings.CutPrefix(sourceRef, "row:"); ok && canonicalMappingUUID(value) {
		return "staged_row", 0, value, nil
	}
	return "", 0, "", ErrInvalidSuggestion
}

func providerFailureState(err error) (RunState, ProviderOutcome) {
	switch {
	case errors.Is(err, ErrProviderUnavailable):
		return RunStateReviewReady, ProviderOutcomeUnavailable
	case errors.Is(err, ErrProviderTimeout):
		return RunStateReviewReady, ProviderOutcomeTimedOut
	case errors.Is(err, ErrPromptInjectionDetected):
		return RunStateRejectedSuspicious, ProviderOutcomeRejected
	case errors.Is(err, ErrStructuredOutputInvalid), errors.Is(err, ErrProviderConfiguration):
		return RunStateFailedSchema, ProviderOutcomeRejected
	default:
		return RunStateFailedProvider, ProviderOutcomeUnavailable
	}
}

func nextMappingUpdateTime(candidate, previous time.Time) time.Time {
	candidate = candidate.UTC()
	previous = previous.UTC()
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
		errors.Is(err, idempotency.ErrTerminalStateProtected):
		return ErrMappingStaleVersion
	default:
		return fmt.Errorf("mapping idempotency: %w", err)
	}
}
