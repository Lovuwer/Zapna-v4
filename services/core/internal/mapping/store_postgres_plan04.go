package mapping

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	v2035sqlc "github.com/zapna/core/internal/db/v2035sqlc"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/importparser"
)

type mappingStoredResponseStore interface {
	BeginTx(context.Context, coredb.Tx, idempotency.Record) (idempotency.BeginResult, error)
	CompleteStoredResponseTx(context.Context, coredb.Tx, idempotency.StoredResponseCompletion) error
	LoadStoredReplayTx(context.Context, coredb.Tx, string, string, string, string) (idempotency.Record, error)
}

func (store *PostgresMappingStore) Run(
	ctx context.Context,
	request RequestContext,
	mappingRunID string,
) (MappingRun, error) {
	if !store.valid() || !request.valid() || !canonicalMappingUUID(mappingRunID) {
		return MappingRun{}, ErrMappingRequest
	}
	var result MappingRun
	err := coredb.WithTenant(ctx, store.beginner, mappingTenantContext(request), func(ctx context.Context, tx coredb.Tx) error {
		row, err := store.queries.GetV2035MappingRun(ctx, tx, runParams(request.Scope, mappingRunID))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMappingNotFound
		}
		if err != nil {
			return err
		}
		result, err = mappingRunFromDB(row)
		return err
	})
	return result, err
}

func (store *PostgresMappingStore) Suggestions(
	ctx context.Context,
	query SuggestionPagePersistenceQuery,
) ([]StoredSuggestion, error) {
	if !store.valid() || !query.Context.valid() ||
		!canonicalMappingUUID(query.MappingRunID) ||
		query.Limit < 1 || query.Limit > MappingSuggestionMaxPageSize+1 {
		return nil, ErrMappingRequest
	}
	var result []StoredSuggestion
	err := coredb.WithTenant(ctx, store.beginner, mappingTenantContext(query.Context), func(ctx context.Context, tx coredb.Tx) error {
		runRow, err := store.queries.GetV2035MappingRun(ctx, tx, runParams(query.Context.Scope, query.MappingRunID))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMappingNotFound
		}
		if err != nil {
			return err
		}
		rows, err := store.queries.ListV2035MappingSuggestionsPage(
			ctx,
			tx,
			v2035sqlc.ListV2035MappingSuggestionsPageParams{
				TenantID: query.Context.Scope.TenantID, StoreID: query.Context.Scope.StoreID,
				OutletID: query.Context.Scope.OutletID, MappingRunID: query.MappingRunID,
				HasCursor:              query.After.SuggestionID != "",
				AfterSourceKind:        query.After.SourceKind,
				AfterSourceColumnIndex: query.After.SourceColumnIndex,
				AfterStagedRowID:       query.After.StagedRowID,
				AfterSuggestionID:      query.After.SuggestionID,
				PageLimit:              int32(query.Limit),
			},
		)
		if err != nil {
			return err
		}
		result, err = mappingSuggestionsFromDB(rows, importparser.ImportKind(runRow.ImportKind))
		return err
	})
	return result, err
}

func (store *PostgresMappingStore) Decide(
	ctx context.Context,
	request DecisionPersistenceRequest,
) (DecisionResult, error) {
	if !store.valid() || !request.Context.valid() ||
		!canonicalMappingUUID(request.SuggestionID) ||
		request.ExpectedVersion < 1 ||
		!validOpaqueMappingKey(request.IdempotencyKey) ||
		request.RequestHash == "" || !request.ReviewState.Valid() ||
		request.ReviewState == ReviewStateSuggested ||
		request.ReviewState == ReviewStateExpired || request.Now.IsZero() {
		return DecisionResult{}, ErrMappingRequest
	}
	var result DecisionResult
	err := coredb.WithTenant(ctx, store.beginner, mappingTenantContext(request.Context), func(ctx context.Context, tx coredb.Tx) error {
		begin, err := store.beginPlan04Tx(
			ctx, tx, request.Context, MappingDecisionIdempotencyScope,
			request.IdempotencyKey, request.RequestHash, request.Now,
		)
		if err != nil {
			return err
		}
		switch begin.Outcome {
		case idempotency.BeginReplay, idempotency.BeginTerminalReplay:
			result, err = store.loadDecisionReplayTx(ctx, tx, request)
			return err
		case idempotency.BeginKeyReuse:
			return ErrMappingIdempotencyConflict
		case idempotency.BeginInProgress:
			return ErrMappingInProgress
		case idempotency.BeginStarted:
		default:
			return ErrMappingIdempotencyConflict
		}

		currentRow, err := store.queries.GetV2035MappingSuggestionForUpdate(
			ctx, tx, suggestionIdentityParams(request.Context.Scope, request.SuggestionID),
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMappingNotFound
		}
		if err != nil {
			return err
		}
		if currentRow.Version != request.ExpectedVersion ||
			currentRow.ReviewState != string(ReviewStateSuggested) {
			return ErrMappingStaleVersion
		}
		if request.ReviewState == ReviewStateEdited &&
			currentRow.SuggestionType == string(SuggestionTypeColumnMapping) {
			return ErrMappingRequest
		}
		updated, err := store.queries.ReviewV2035MappingSuggestion(
			ctx,
			tx,
			v2035sqlc.ReviewV2035MappingSuggestionParams{
				ReviewState:       string(request.ReviewState),
				ReviewedByActorID: request.Context.ActorID,
				EditedValue:       request.EditedValue, UpdatedAt: request.Now.UTC(),
				TenantID: request.Context.Scope.TenantID, StoreID: request.Context.Scope.StoreID,
				OutletID: request.Context.Scope.OutletID, SuggestionID: request.SuggestionID,
				ExpectedVersion: request.ExpectedVersion,
			},
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMappingStaleVersion
		}
		if err != nil {
			return err
		}
		runRow, err := store.queries.GetV2035MappingRun(
			ctx, tx, runParams(request.Context.Scope, updated.MappingRunID),
		)
		if err != nil {
			return err
		}
		result.Suggestion, err = mappingSuggestionFromDB(updated, importparser.ImportKind(runRow.ImportKind))
		if err != nil {
			return err
		}
		if err := audit.RequiredWriteTx(ctx, store.audit, tx, mappingPlan04Audit(
			request.Context, "mapping.suggestion.reviewed", "mapping_suggestion",
			request.SuggestionID, MappingDecisionIdempotencyScope,
			request.IdempotencyKey, request.Now,
			map[string]any{
				"review_state": string(result.Suggestion.ReviewState),
				"version":      result.Suggestion.Version,
			},
		)); err != nil {
			return err
		}
		return store.completePlan04Tx(
			ctx, tx, request.Context.Scope.TenantID, MappingDecisionIdempotencyScope,
			request.IdempotencyKey, begin.Record.RequestID, result, http.StatusOK,
		)
	})
	return result, err
}

func (store *PostgresMappingStore) SuggestionType(
	ctx context.Context,
	request RequestContext,
	suggestionID string,
) (SuggestionType, error) {
	if !store.valid() || !request.valid() || !canonicalMappingUUID(suggestionID) {
		return "", ErrMappingRequest
	}
	var suggestionType SuggestionType
	err := coredb.WithTenant(ctx, store.beginner, mappingTenantContext(request), func(ctx context.Context, tx coredb.Tx) error {
		row, err := store.queries.GetV2035MappingSuggestionForUpdate(
			ctx, tx, suggestionIdentityParams(request.Scope, suggestionID),
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMappingNotFound
		}
		if err != nil {
			return err
		}
		suggestionType = SuggestionType(row.SuggestionType)
		return nil
	})
	return suggestionType, err
}

func (store *PostgresMappingStore) CreateProfile(
	ctx context.Context,
	request CreateProfilePersistenceRequest,
) (ProfileMutationResult, error) {
	if !store.valid() || !request.Context.valid() ||
		!canonicalMappingUUID(request.MappingRunID) ||
		!canonicalMappingUUID(request.ProfileID) ||
		!validOpaqueMappingKey(request.IdempotencyKey) ||
		request.RequestHash == "" || request.Now.IsZero() {
		return ProfileMutationResult{}, ErrMappingRequest
	}
	var result ProfileMutationResult
	err := coredb.WithTenant(ctx, store.beginner, mappingTenantContext(request.Context), func(ctx context.Context, tx coredb.Tx) error {
		begin, err := store.beginPlan04Tx(
			ctx, tx, request.Context, MappingProfileCreateIdempotencyScope,
			request.IdempotencyKey, request.RequestHash, request.Now,
		)
		if err != nil {
			return err
		}
		if begin.Outcome == idempotency.BeginReplay ||
			begin.Outcome == idempotency.BeginTerminalReplay {
			result, err = store.loadProfileReplayTx(ctx, tx, profileReplayExpectation{
				Context: request.Context, Scope: MappingProfileCreateIdempotencyScope,
				Key: request.IdempotencyKey, RequestHash: request.RequestHash,
				Status: http.StatusCreated, CreatedFromRunID: request.MappingRunID,
				State: ProfileStateApproved, StateVersion: 1, RestoredMode: "none",
			})
			return err
		}
		if handled, err := rejectNonStartedReplay(begin); handled {
			return err
		}
		if _, err := store.queries.LockV2035MappingProfileScope(
			ctx, tx, profileScopeLockParams(request.Context.Scope),
		); errors.Is(err, pgx.ErrNoRows) {
			return ErrMappingNotFound
		} else if err != nil {
			return err
		}
		runRow, err := store.queries.GetV2035MappingRunForUpdate(
			ctx, tx, runForUpdateParams(request.Context.Scope, request.MappingRunID),
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMappingNotFound
		}
		if err != nil {
			return err
		}
		if runRow.State != string(RunStateReviewReady) {
			return ErrMappingApprovalRequired
		}
		rows, err := store.queries.ListV2035MappingSuggestionsForProfile(
			ctx,
			tx,
			v2035sqlc.ListV2035MappingSuggestionsForProfileParams{
				TenantID: request.Context.Scope.TenantID, StoreID: request.Context.Scope.StoreID,
				OutletID: request.Context.Scope.OutletID, MappingRunID: request.MappingRunID,
			},
		)
		if err != nil {
			return err
		}
		suggestions, err := mappingSuggestionsFromDB(rows, importparser.ImportKind(runRow.ImportKind))
		if err != nil {
			return err
		}
		fieldMap, err := BuildProfileFieldMap(importparser.ImportKind(runRow.ImportKind), suggestions)
		if err != nil {
			return err
		}
		fieldMapJSON, err := json.Marshal(fieldMap)
		if err != nil {
			return err
		}
		nextVersion, err := store.queries.NextV2035MappingProfileVersion(
			ctx,
			tx,
			v2035sqlc.NextV2035MappingProfileVersionParams{
				TenantID: request.Context.Scope.TenantID, StoreID: request.Context.Scope.StoreID,
				OutletID: request.Context.Scope.OutletID, ImportKind: runRow.ImportKind,
			},
		)
		if err != nil {
			return err
		}
		profileRow, err := store.queries.CreateV2035MappingProfile(
			ctx,
			tx,
			v2035sqlc.CreateV2035MappingProfileParams{
				TenantID: request.Context.Scope.TenantID, StoreID: request.Context.Scope.StoreID,
				OutletID: request.Context.Scope.OutletID, MappingProfileID: request.ProfileID,
				ParseRunID: runRow.ParseRunID, ImportKind: runRow.ImportKind,
				ProfileVersion: int64(nextVersion), FieldMapJson: fieldMapJSON,
				CreatedFromRunID:  request.MappingRunID,
				ApprovedByActorID: request.Context.ActorID, CreatedAt: request.Now.UTC(),
			},
		)
		if err != nil {
			return err
		}
		result.Profile, err = mappingProfileFromDB(profileRow)
		if err != nil {
			return err
		}
		if err := audit.RequiredWriteTx(ctx, store.audit, tx, mappingPlan04Audit(
			request.Context, "mapping.profile.created", "mapping_profile",
			result.Profile.MappingProfileID, MappingProfileCreateIdempotencyScope,
			request.IdempotencyKey, request.Now,
			map[string]any{
				"import_kind":     string(result.Profile.ImportKind),
				"profile_version": result.Profile.ProfileVersion,
				"state":           string(result.Profile.State),
			},
		)); err != nil {
			return err
		}
		return store.completePlan04Tx(
			ctx, tx, request.Context.Scope.TenantID, MappingProfileCreateIdempotencyScope,
			request.IdempotencyKey, begin.Record.RequestID, result, http.StatusCreated,
		)
	})
	return result, err
}

func (store *PostgresMappingStore) ActivateProfile(
	ctx context.Context,
	request ProfileMutationRequest,
) (ProfileMutationResult, error) {
	return store.mutateProfile(ctx, request, true)
}

func (store *PostgresMappingStore) RevokeProfile(
	ctx context.Context,
	request ProfileMutationRequest,
) (ProfileMutationResult, error) {
	return store.mutateProfile(ctx, request, false)
}

func (store *PostgresMappingStore) mutateProfile(
	ctx context.Context,
	request ProfileMutationRequest,
	activate bool,
) (ProfileMutationResult, error) {
	scope := MappingProfileRevokeIdempotencyScope
	action := "mapping.profile.revoked"
	if activate {
		scope = MappingProfileActivateIdempotencyScope
		action = "mapping.profile.activated"
	}
	if !store.valid() || !request.Context.valid() ||
		!canonicalMappingUUID(request.ProfileID) || request.ExpectedVersion < 1 ||
		!validOpaqueMappingKey(request.IdempotencyKey) ||
		request.RequestHash == "" || request.ProtectedAction == "" ||
		request.Capability == "" || request.AuthorizationTargetHash == "" ||
		request.Now.IsZero() {
		return ProfileMutationResult{}, ErrMappingRequest
	}
	var result ProfileMutationResult
	err := coredb.WithTenant(ctx, store.beginner, mappingTenantContext(request.Context), func(ctx context.Context, tx coredb.Tx) error {
		begin, err := store.beginPlan04Tx(
			ctx, tx, request.Context, scope, request.IdempotencyKey,
			request.RequestHash, request.Now,
		)
		if err != nil {
			return err
		}
		if begin.Outcome == idempotency.BeginReplay ||
			begin.Outcome == idempotency.BeginTerminalReplay {
			state := ProfileStateRevoked
			if activate {
				state = ProfileStateActive
			}
			restoredMode := "active_predecessor_optional"
			if activate {
				restoredMode = "superseded_optional"
			}
			expectation := profileReplayExpectation{
				Context: request.Context, Scope: scope, Key: request.IdempotencyKey,
				RequestHash: request.RequestHash, Status: http.StatusOK,
				ProfileID: request.ProfileID, State: state,
				StateVersion: request.ExpectedVersion + 1, RestoredMode: restoredMode,
			}
			replayedProfile, loadErr := store.queries.GetV2035MappingProfile(
				ctx,
				tx,
				v2035sqlc.GetV2035MappingProfileParams{
					TenantID:         request.Context.Scope.TenantID,
					StoreID:          request.Context.Scope.StoreID,
					OutletID:         request.Context.Scope.OutletID,
					MappingProfileID: request.ProfileID,
				},
			)
			if errors.Is(loadErr, pgx.ErrNoRows) {
				return ErrMappingIdempotencyConflict
			}
			if loadErr != nil {
				return loadErr
			}
			if replayedProfile.ActivationPredecessorProfileID.Valid !=
				replayedProfile.ActivationPredecessorProfileVersion.Valid {
				return ErrMappingIdempotencyConflict
			}
			if replayedProfile.ActivationPredecessorProfileID.Valid {
				expectation.RestoredProfileID =
					replayedProfile.ActivationPredecessorProfileID.String
				expectation.RestoredProfileVersion =
					replayedProfile.ActivationPredecessorProfileVersion.Int64
			}
			result, err = store.loadProfileReplayTx(ctx, tx, expectation)
			return err
		}
		if handled, err := rejectNonStartedReplay(begin); handled {
			return err
		}
		if _, err := store.queries.LockV2035MappingProfileScope(
			ctx, tx, profileScopeLockParams(request.Context.Scope),
		); errors.Is(err, pgx.ErrNoRows) {
			return ErrMappingNotFound
		} else if err != nil {
			return err
		}
		if activate {
			guards, err := store.guardSnapshotTx(ctx, tx, request.Context.Scope)
			if err != nil {
				return err
			}
			if guards[GuardEmergencyStop] {
				return ErrMappingEmergencyStop
			}
			if !guards[GuardProfileActivation] {
				return ErrMappingSuggestionsDisabled
			}
		}
		profileRow, err := store.queries.GetV2035MappingProfileForUpdate(
			ctx, tx, profileIdentityParams(request.Context.Scope, request.ProfileID),
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMappingNotFound
		}
		if err != nil {
			return err
		}
		if profileRow.StateVersion != request.ExpectedVersion {
			return ErrMappingStaleVersion
		}
		if activate {
			if profileRow.State != string(ProfileStateApproved) {
				return ErrMappingStaleVersion
			}
			predecessorID := sql.NullString{}
			predecessorVersion := pgtype.Int8{}
			activeRow, activeErr := store.queries.GetV2035ActiveMappingProfileForUpdate(
				ctx,
				tx,
				v2035sqlc.GetV2035ActiveMappingProfileForUpdateParams{
					TenantID:   request.Context.Scope.TenantID,
					StoreID:    request.Context.Scope.StoreID,
					OutletID:   request.Context.Scope.OutletID,
					ImportKind: profileRow.ImportKind,
				},
			)
			if activeErr == nil {
				superseded, err := store.transitionProfile(
					ctx, tx, activeRow, ProfileStateSuperseded, request.Now,
				)
				if err != nil {
					return err
				}
				restored, err := mappingProfileFromDB(superseded)
				if err != nil {
					return err
				}
				result.Restored = &restored
				predecessorID = sql.NullString{
					String: activeRow.MappingProfileID,
					Valid:  true,
				}
				predecessorVersion = pgtype.Int8{
					Int64: activeRow.ProfileVersion,
					Valid: true,
				}
			} else if !errors.Is(activeErr, pgx.ErrNoRows) {
				return activeErr
			}
			profileRow, err = store.queries.ActivateV2035MappingProfile(
				ctx,
				tx,
				v2035sqlc.ActivateV2035MappingProfileParams{
					ActivationPredecessorProfileID:      predecessorID,
					ActivationPredecessorProfileVersion: predecessorVersion,
					UpdatedAt:                           request.Now,
					TenantID:                            request.Context.Scope.TenantID,
					StoreID:                             request.Context.Scope.StoreID,
					OutletID:                            request.Context.Scope.OutletID,
					MappingProfileID:                    profileRow.MappingProfileID,
					ExpectedStateVersion:                profileRow.StateVersion,
				},
			)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrMappingStaleVersion
			}
			if err != nil {
				return err
			}
		} else {
			if profileRow.State != string(ProfileStateActive) {
				return ErrMappingStaleVersion
			}
			profileRow, err = store.transitionProfile(ctx, tx, profileRow, ProfileStateRevoked, request.Now)
			if err != nil {
				return err
			}
			if profileRow.ActivationPredecessorProfileID.Valid &&
				profileRow.ActivationPredecessorProfileVersion.Valid {
				prior, priorErr := store.queries.GetV2035ActivationPredecessorForUpdate(
					ctx,
					tx,
					v2035sqlc.GetV2035ActivationPredecessorForUpdateParams{
						TenantID: request.Context.Scope.TenantID, StoreID: request.Context.Scope.StoreID,
						OutletID: request.Context.Scope.OutletID, ImportKind: profileRow.ImportKind,
						ActivationPredecessorProfileID: profileRow.ActivationPredecessorProfileID.String,
						ActivationPredecessorProfileVersion: profileRow.
							ActivationPredecessorProfileVersion.Int64,
					},
				)
				if priorErr == nil {
					prior, err = store.transitionProfile(ctx, tx, prior, ProfileStateActive, request.Now)
					if err != nil {
						return err
					}
					restored, err := mappingProfileFromDB(prior)
					if err != nil {
						return err
					}
					result.Restored = &restored
				} else if !errors.Is(priorErr, pgx.ErrNoRows) {
					return priorErr
				}
			}
		}
		result.Profile, err = mappingProfileFromDB(profileRow)
		if err != nil {
			return err
		}
		if err := audit.RequiredWriteTx(ctx, store.audit, tx, mappingPlan04Audit(
			request.Context, action, "mapping_profile", request.ProfileID,
			scope, request.IdempotencyKey, request.Now,
			map[string]any{
				"state":            string(result.Profile.State),
				"state_version":    result.Profile.StateVersion,
				"protected_action": request.ProtectedAction,
				"authorization":    request.AuthorizationDiff,
			},
		)); err != nil {
			return err
		}
		return store.completePlan04Tx(
			ctx, tx, request.Context.Scope.TenantID, scope, request.IdempotencyKey,
			begin.Record.RequestID, result, http.StatusOK,
		)
	})
	return result, err
}

func (store *PostgresMappingStore) Profile(
	ctx context.Context,
	query ProfilePersistenceQuery,
) (MappingProfile, error) {
	if !store.valid() || !query.Context.valid() ||
		!canonicalMappingUUID(query.ProfileID) {
		return MappingProfile{}, ErrMappingRequest
	}
	var result MappingProfile
	err := coredb.WithTenant(ctx, store.beginner, mappingTenantContext(query.Context), func(ctx context.Context, tx coredb.Tx) error {
		row, err := store.queries.GetV2035MappingProfile(
			ctx, tx, v2035sqlc.GetV2035MappingProfileParams{
				TenantID:         query.Context.Scope.TenantID,
				StoreID:          query.Context.Scope.StoreID,
				OutletID:         query.Context.Scope.OutletID,
				MappingProfileID: query.ProfileID,
			},
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMappingNotFound
		}
		if err != nil {
			return err
		}
		result, err = mappingProfileFromDB(row)
		return err
	})
	return result, err
}

func (store *PostgresMappingStore) ActiveProfile(
	ctx context.Context,
	query ActiveProfilePersistenceQuery,
) (MappingProfile, error) {
	if !store.valid() || !query.Context.valid() {
		return MappingProfile{}, ErrMappingRequest
	}
	if _, err := RequirementsFor(query.ImportKind); err != nil {
		return MappingProfile{}, ErrMappingRequest
	}
	var result MappingProfile
	err := coredb.WithTenant(ctx, store.beginner, mappingTenantContext(query.Context), func(ctx context.Context, tx coredb.Tx) error {
		row, err := store.queries.GetV2035ActiveMappingProfile(
			ctx, tx, activeProfileParams(query.Context.Scope, string(query.ImportKind)),
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMappingNotFound
		}
		if err != nil {
			return err
		}
		result, err = mappingProfileFromDB(row)
		return err
	})
	return result, err
}

func (store *PostgresMappingStore) beginPlan04Tx(
	ctx context.Context,
	tx coredb.Tx,
	request RequestContext,
	scope string,
	key string,
	hash string,
	now time.Time,
) (idempotency.BeginResult, error) {
	actorType, ok := mappingActorType(request.ActorID)
	if !ok {
		return idempotency.BeginResult{}, ErrMappingRequest
	}
	begin, err := store.storedResponses.BeginTx(ctx, tx, idempotency.Record{
		TenantID: request.Scope.TenantID, Scope: scope, Key: key,
		RequestHash: hash, ActorType: actorType, ActorID: request.ActorID,
		RequestID: request.RequestID, ExpiresAt: now.UTC().Add(24 * time.Hour),
	})
	if err != nil {
		return idempotency.BeginResult{}, mapMappingIdempotencyError(err)
	}
	return begin, nil
}

func (store *PostgresMappingStore) completePlan04Tx(
	ctx context.Context,
	tx coredb.Tx,
	tenantID string,
	scope string,
	key string,
	attemptID string,
	result any,
	status int,
) error {
	body, err := json.Marshal(result)
	if err != nil {
		return err
	}
	err = store.storedResponses.CompleteStoredResponseTx(
		idempotency.ContextWithIdempotencyAttempt(ctx, attemptID),
		tx,
		idempotency.StoredResponseCompletion{
			TenantID: tenantID, Scope: scope, Key: key,
			AttemptID: attemptID, ResponseStatus: status, ResponseBody: body,
		},
	)
	if err == nil {
		return nil
	}
	return mapMappingIdempotencyError(err)
}

func rejectNonStartedReplay(begin idempotency.BeginResult) (bool, error) {
	switch begin.Outcome {
	case idempotency.BeginKeyReuse:
		return true, ErrMappingIdempotencyConflict
	case idempotency.BeginInProgress:
		return true, ErrMappingInProgress
	case idempotency.BeginStarted:
		return false, nil
	default:
		return true, ErrMappingIdempotencyConflict
	}
}

func (store *PostgresMappingStore) loadDecisionReplayTx(
	ctx context.Context,
	tx coredb.Tx,
	request DecisionPersistenceRequest,
) (DecisionResult, error) {
	record, err := store.storedResponses.LoadStoredReplayTx(
		ctx, tx, request.Context.Scope.TenantID, MappingDecisionIdempotencyScope,
		request.IdempotencyKey, request.RequestHash,
	)
	if err != nil {
		return DecisionResult{}, mapMappingReplayError(err)
	}
	if !mappingReplayRecordMatches(
		record, request.Context, MappingDecisionIdempotencyScope,
		request.IdempotencyKey, request.RequestHash, http.StatusOK,
	) {
		return DecisionResult{}, ErrMappingIdempotencyConflict
	}
	var result DecisionResult
	if err := decodeStrictMappingReplay(record.ResponseBody, &result); err != nil ||
		result.Replayed ||
		result.Suggestion.Scope != request.Context.Scope ||
		result.Suggestion.SuggestionID != request.SuggestionID ||
		result.Suggestion.ReviewState != request.ReviewState ||
		result.Suggestion.Version != request.ExpectedVersion+1 ||
		!validDecodedMappingSuggestion(result.Suggestion) {
		return DecisionResult{}, ErrMappingIdempotencyConflict
	}
	if request.ReviewState == ReviewStateEdited &&
		result.Suggestion.Suggestion.SuggestedValue != request.EditedValue {
		return DecisionResult{}, ErrMappingIdempotencyConflict
	}
	result.Replayed = true
	return result, nil
}

type profileReplayExpectation struct {
	Context                RequestContext
	Scope                  string
	Key                    string
	RequestHash            string
	Status                 int
	ProfileID              string
	CreatedFromRunID       string
	State                  ProfileState
	StateVersion           int64
	RestoredMode           string
	RestoredProfileID      string
	RestoredProfileVersion int64
}

func (store *PostgresMappingStore) loadProfileReplayTx(
	ctx context.Context,
	tx coredb.Tx,
	expected profileReplayExpectation,
) (ProfileMutationResult, error) {
	record, err := store.storedResponses.LoadStoredReplayTx(
		ctx, tx, expected.Context.Scope.TenantID, expected.Scope,
		expected.Key, expected.RequestHash,
	)
	if err != nil {
		return ProfileMutationResult{}, mapMappingReplayError(err)
	}
	if !mappingReplayRecordMatches(
		record, expected.Context, expected.Scope, expected.Key,
		expected.RequestHash, expected.Status,
	) {
		return ProfileMutationResult{}, ErrMappingIdempotencyConflict
	}
	var result ProfileMutationResult
	if err := decodeStrictMappingReplay(record.ResponseBody, &result); err != nil ||
		result.Replayed ||
		result.Profile.Scope != expected.Context.Scope ||
		result.Profile.State != expected.State ||
		result.Profile.StateVersion != expected.StateVersion ||
		expected.ProfileID != "" && result.Profile.MappingProfileID != expected.ProfileID ||
		expected.CreatedFromRunID != "" && result.Profile.CreatedFromRunID != expected.CreatedFromRunID ||
		!validDecodedMappingProfile(result.Profile) {
		return ProfileMutationResult{}, ErrMappingIdempotencyConflict
	}
	if result.Restored != nil &&
		(result.Restored.Scope != expected.Context.Scope ||
			result.Restored.ImportKind != result.Profile.ImportKind ||
			!validDecodedMappingProfile(*result.Restored)) {
		return ProfileMutationResult{}, ErrMappingIdempotencyConflict
	}
	switch expected.RestoredMode {
	case "none":
		if result.Restored != nil {
			return ProfileMutationResult{}, ErrMappingIdempotencyConflict
		}
	case "superseded_optional":
		if result.Restored != nil &&
			(result.Restored.MappingProfileID == result.Profile.MappingProfileID ||
				result.Restored.State != ProfileStateSuperseded ||
				result.Restored.ProfileVersion == result.Profile.ProfileVersion) {
			return ProfileMutationResult{}, ErrMappingIdempotencyConflict
		}
	case "active_predecessor_optional":
		if result.Restored != nil &&
			(result.Restored.MappingProfileID == result.Profile.MappingProfileID ||
				result.Restored.State != ProfileStateActive ||
				result.Restored.ProfileVersion == result.Profile.ProfileVersion) {
			return ProfileMutationResult{}, ErrMappingIdempotencyConflict
		}
	default:
		return ProfileMutationResult{}, ErrMappingIdempotencyConflict
	}
	if expected.RestoredProfileID != "" &&
		(result.Restored == nil ||
			result.Restored.MappingProfileID != expected.RestoredProfileID ||
			result.Restored.ProfileVersion != expected.RestoredProfileVersion) {
		return ProfileMutationResult{}, ErrMappingIdempotencyConflict
	}
	result.Replayed = true
	return result, nil
}

func decodeStrictMappingReplay(body []byte, destination any) error {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("mapping replay contains a trailing JSON value")
		}
		return err
	}
	return nil
}

func mappingReplayRecordMatches(
	record idempotency.Record,
	request RequestContext,
	scope string,
	key string,
	hash string,
	status int,
) bool {
	actorType, ok := mappingActorType(request.ActorID)
	return ok &&
		record.TenantID == request.Scope.TenantID &&
		record.Scope == scope &&
		record.Key == key &&
		record.RequestHash == hash &&
		record.ResponseStatus == status &&
		record.State == idempotency.StateCompleted &&
		record.ActorType == actorType &&
		record.ActorID == request.ActorID &&
		len(record.ResponseBody) > 0
}

func validDecodedMappingProfile(profile MappingProfile) bool {
	if !profile.Scope.valid() ||
		!canonicalMappingUUID(profile.MappingProfileID) ||
		!canonicalMappingUUID(profile.ParseRunID) ||
		!canonicalMappingUUID(profile.CreatedFromRunID) ||
		profile.ProfileVersion < 1 || profile.StateVersion < 1 ||
		!profile.State.Valid() ||
		!validMappingActorRef(profile.ApprovedByActorID) {
		return false
	}
	targets := make([]TargetField, 0, len(profile.FieldMap))
	for target, sourceRef := range profile.FieldMap {
		if sourceRef == "" {
			return false
		}
		targets = append(targets, target)
	}
	return ValidateProfile(profile.ImportKind, targets) == nil
}

func validDecodedMappingSuggestion(suggestion StoredSuggestion) bool {
	if !suggestion.Scope.valid() ||
		!canonicalMappingUUID(suggestion.MappingRunID) ||
		!canonicalMappingUUID(suggestion.ParseRunID) ||
		!canonicalMappingUUID(suggestion.SuggestionID) ||
		suggestion.SuggestionKey == "" ||
		!suggestion.ProviderKey.Valid() ||
		!suggestion.ReviewState.Valid() ||
		suggestion.ReviewState == ReviewStateSuggested ||
		suggestion.ReviewState == ReviewStateExpired ||
		!validMappingActorRef(suggestion.ReviewedByActorID) ||
		suggestion.Version < 2 {
		return false
	}
	if suggestion.ProviderKey == ProviderNone {
		if suggestion.ProviderResultHash != "" {
			return false
		}
	} else if !strings.HasPrefix(suggestion.ProviderResultHash, "sha256:") {
		return false
	}
	return ValidateSuggestion(suggestion.Suggestion) == nil
}

func mapMappingReplayError(err error) error {
	switch {
	case errors.Is(err, idempotency.ErrWrongRequestHash),
		errors.Is(err, idempotency.ErrDurableReplayUnverified),
		errors.Is(err, idempotency.ErrRecordNotFound):
		return ErrMappingIdempotencyConflict
	default:
		return err
	}
}

func mappingSuggestionFromDB(
	row v2035sqlc.MappingSuggestion,
	kind importparser.ImportKind,
) (StoredSuggestion, error) {
	sourceRef := ""
	switch row.SourceRefKind {
	case "column":
		if !row.SourceColumnIndex.Valid {
			return StoredSuggestion{}, ErrMappingConfiguration
		}
		sourceRef = fmt.Sprintf("column:%d", row.SourceColumnIndex.Int32)
	case "staged_row":
		if !row.StagedRowID.Valid {
			return StoredSuggestion{}, ErrMappingConfiguration
		}
		sourceRef = "row:" + row.StagedRowID.String
	default:
		return StoredSuggestion{}, ErrMappingConfiguration
	}
	result := StoredSuggestion{
		Scope:        Scope{TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID},
		MappingRunID: row.MappingRunID, ParseRunID: row.ParseRunID,
		SuggestionID: row.SuggestionID, SuggestionKey: row.SuggestionKey,
		ProviderKey: ProviderKey(row.ProviderKey),
		Suggestion: Suggestion{
			Type: SuggestionType(row.SuggestionType), SourceRef: sourceRef,
			Confidence: int(row.Confidence), ReasonCode: ReasonCode(row.ReasonCode),
			ImportKind: kind,
		},
		ReviewState: ReviewState(row.ReviewState), Version: row.Version,
		CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(),
	}
	if row.ProviderResultHash.Valid {
		result.ProviderResultHash = row.ProviderResultHash.String
	}
	if row.TargetField.Valid {
		result.Suggestion.Target = TargetField(row.TargetField.String)
	}
	if row.SuggestedValue.Valid {
		result.Suggestion.SuggestedValue = row.SuggestedValue.String
	}
	if row.ReviewedByActorID.Valid {
		result.ReviewedByActorID = row.ReviewedByActorID.String
	}
	if err := ValidateSuggestion(result.Suggestion); err != nil {
		return StoredSuggestion{}, err
	}
	if !result.ReviewState.Valid() || result.Version < 1 {
		return StoredSuggestion{}, ErrMappingConfiguration
	}
	return result, nil
}

func mappingSuggestionsFromDB(
	rows []v2035sqlc.MappingSuggestion,
	kind importparser.ImportKind,
) ([]StoredSuggestion, error) {
	result := make([]StoredSuggestion, 0, len(rows))
	for _, row := range rows {
		suggestion, err := mappingSuggestionFromDB(row, kind)
		if err != nil {
			return nil, err
		}
		result = append(result, suggestion)
	}
	return result, nil
}

func mappingProfileFromDB(row v2035sqlc.MappingProfile) (MappingProfile, error) {
	fieldMap := make(map[TargetField]string)
	if err := json.Unmarshal(row.FieldMapJson, &fieldMap); err != nil {
		return MappingProfile{}, ErrMappingConfiguration
	}
	result := MappingProfile{
		Scope:            Scope{TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID},
		MappingProfileID: row.MappingProfileID, ParseRunID: row.ParseRunID,
		ImportKind:     importparser.ImportKind(row.ImportKind),
		ProfileVersion: row.ProfileVersion, FieldMap: fieldMap,
		CreatedFromRunID: row.CreatedFromRunID, State: ProfileState(row.State),
		StateVersion: row.StateVersion, CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(),
	}
	if row.ApprovedByActorID.Valid {
		result.ApprovedByActorID = row.ApprovedByActorID.String
	}
	if !result.Scope.valid() || !canonicalMappingUUID(result.MappingProfileID) ||
		!canonicalMappingUUID(result.ParseRunID) ||
		!canonicalMappingUUID(result.CreatedFromRunID) ||
		!result.State.Valid() || result.StateVersion < 1 || result.ProfileVersion < 1 ||
		!validMappingActorRef(result.ApprovedByActorID) {
		return MappingProfile{}, ErrMappingConfiguration
	}
	targets := make([]TargetField, 0, len(fieldMap))
	for target, sourceRef := range fieldMap {
		if sourceRef == "" {
			return MappingProfile{}, ErrMappingConfiguration
		}
		targets = append(targets, target)
	}
	if err := ValidateProfile(result.ImportKind, targets); err != nil {
		return MappingProfile{}, err
	}
	return result, nil
}

func (store *PostgresMappingStore) transitionProfile(
	ctx context.Context,
	tx coredb.Tx,
	row v2035sqlc.MappingProfile,
	to ProfileState,
	now time.Time,
) (v2035sqlc.MappingProfile, error) {
	updated, err := store.queries.TransitionV2035MappingProfile(
		ctx,
		tx,
		v2035sqlc.TransitionV2035MappingProfileParams{
			ToState: string(to), UpdatedAt: nextMappingUpdateTime(now, row.UpdatedAt),
			TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID,
			MappingProfileID: row.MappingProfileID, FromState: row.State,
			ExpectedStateVersion: row.StateVersion,
		},
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return v2035sqlc.MappingProfile{}, ErrMappingStaleVersion
	}
	return updated, err
}

func mappingTenantContext(request RequestContext) coredb.TenantContext {
	return coredb.TenantContext{
		TenantID:  request.Scope.TenantID,
		RequestID: request.RequestID,
		ActorID:   request.ActorID,
	}
}

func suggestionIdentityParams(
	scope Scope,
	suggestionID string,
) v2035sqlc.GetV2035MappingSuggestionForUpdateParams {
	return v2035sqlc.GetV2035MappingSuggestionForUpdateParams{
		TenantID: scope.TenantID, StoreID: scope.StoreID,
		OutletID: scope.OutletID, SuggestionID: suggestionID,
	}
}

func profileScopeLockParams(scope Scope) v2035sqlc.LockV2035MappingProfileScopeParams {
	return v2035sqlc.LockV2035MappingProfileScopeParams{
		TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID,
	}
}

func profileIdentityParams(
	scope Scope,
	profileID string,
) v2035sqlc.GetV2035MappingProfileForUpdateParams {
	return v2035sqlc.GetV2035MappingProfileForUpdateParams{
		TenantID: scope.TenantID, StoreID: scope.StoreID,
		OutletID: scope.OutletID, MappingProfileID: profileID,
	}
}

func activeProfileParams(
	scope Scope,
	kind string,
) v2035sqlc.GetV2035ActiveMappingProfileParams {
	return v2035sqlc.GetV2035ActiveMappingProfileParams{
		TenantID: scope.TenantID, StoreID: scope.StoreID,
		OutletID: scope.OutletID, ImportKind: kind,
	}
}

func mappingPlan04Audit(
	request RequestContext,
	action string,
	targetType string,
	targetID string,
	idempotencyScope string,
	idempotencyKey string,
	now time.Time,
	safeNew map[string]any,
) audit.Entry {
	actorType, _ := mappingActorType(request.ActorID)
	return audit.Entry{
		TenantID: request.Scope.TenantID, RequestID: request.RequestID,
		ActorType: actorType, ActorID: request.ActorID,
		Capability: mappingMutationCapability, Action: action,
		TargetType: targetType, TargetID: targetID,
		Decision: "allow", Reason: "mapping_operator_decision",
		IdempotencyScope: idempotencyScope,
		IdempotencyKey:   audit.SafeIdempotencyReference(idempotencyKey),
		SafeNew:          safeNew, RetentionClass: audit.RetentionClassOperationalAudit,
		CreatedAt: now.UTC(), HighRiskAbortable: true,
	}
}
