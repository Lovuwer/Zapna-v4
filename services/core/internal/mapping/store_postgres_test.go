package mapping

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/importparser"
)

func TestV2035Plan04ReplayLoadsVerifiedStoredBytesAndRejectsIdentityDrift(t *testing.T) {
	request := DecisionPersistenceRequest{
		Context: RequestContext{
			Scope: Scope{
				TenantID: "00000000-0000-4000-8000-000000000301",
				StoreID:  "00000000-0000-4000-8000-000000000302",
				OutletID: "00000000-0000-4000-8000-000000000303",
			},
			ActorID:   "00000000-0000-4000-8000-000000000304",
			RequestID: "00000000-0000-4000-8000-000000000305",
		},
		SuggestionID:    "00000000-0000-4000-8000-000000000306",
		ExpectedVersion: 4,
		IdempotencyKey:  "plan04-replay-verified-0001",
		RequestHash:     "sha256:" + strings.Repeat("a", 64),
		ReviewState:     ReviewStateAccepted,
	}
	trusted := DecisionResult{Suggestion: StoredSuggestion{
		Scope: request.Context.Scope, SuggestionID: request.SuggestionID,
		MappingRunID:  "00000000-0000-4000-8000-000000000307",
		ParseRunID:    "00000000-0000-4000-8000-000000000308",
		SuggestionKey: "column:1:display_name", ProviderKey: ProviderNone,
		Suggestion: Suggestion{
			Type: SuggestionTypeColumnMapping, SourceRef: "column:1",
			Target: TargetDisplayName, Confidence: 100,
			ReasonCode: ReasonHeaderExact, ImportKind: importparser.ImportKindStockSheet,
		},
		ReviewState: request.ReviewState, ReviewedByActorID: request.Context.ActorID,
		Version: request.ExpectedVersion + 1,
	}}
	body, err := json.Marshal(trusted)
	if err != nil {
		t.Fatal(err)
	}
	replays := &mappingReplayStoreStub{record: idempotency.Record{
		TenantID: request.Context.Scope.TenantID,
		Scope:    MappingDecisionIdempotencyScope, Key: request.IdempotencyKey,
		RequestHash: request.RequestHash, ResponseStatus: http.StatusOK,
		ResponseBody: body, State: idempotency.StateCompleted,
		ActorType: "operator", ActorID: request.Context.ActorID,
	}}
	store := &PostgresMappingStore{storedResponses: replays}
	result, err := store.loadDecisionReplayTx(context.Background(), nil, request)
	if err != nil {
		t.Fatal(err)
	}
	if replays.loadCalls != 1 || !result.Replayed ||
		result.Suggestion.SuggestionID != request.SuggestionID ||
		result.Suggestion.Version != request.ExpectedVersion+1 {
		t.Fatalf("verified replay calls/result = %d/%#v", replays.loadCalls, result)
	}

	replays.record.ResponseStatus = http.StatusCreated
	if _, err := store.loadDecisionReplayTx(context.Background(), nil, request); !errors.Is(err, ErrMappingIdempotencyConflict) {
		t.Fatalf("status-drift replay error = %v", err)
	}
	replays.record.ResponseStatus = http.StatusOK
	replays.record.ActorID = "00000000-0000-4000-8000-000000000399"
	if _, err := store.loadDecisionReplayTx(context.Background(), nil, request); !errors.Is(err, ErrMappingIdempotencyConflict) {
		t.Fatalf("actor-drift replay error = %v", err)
	}
	replays.record.ActorID = request.Context.ActorID
	for _, test := range []struct {
		name string
		body []byte
	}{
		{name: "unknown field", body: replayBodyWithUnknownField(t, body)},
		{name: "trailing value", body: append(append([]byte(nil), body...), []byte(` {}`)...)},
		{name: "identity drift", body: func() []byte {
			drifted := trusted
			drifted.Suggestion.SuggestionID = "00000000-0000-4000-8000-000000000399"
			return mustReplayJSON(t, drifted)
		}()},
		{name: "version drift", body: func() []byte {
			drifted := trusted
			drifted.Suggestion.Version++
			return mustReplayJSON(t, drifted)
		}()},
	} {
		t.Run(test.name, func(t *testing.T) {
			replays.record.ResponseBody = test.body
			if _, err := store.loadDecisionReplayTx(context.Background(), nil, request); !errors.Is(err, ErrMappingIdempotencyConflict) {
				t.Fatalf("decision replay error = %v", err)
			}
		})
	}
}

func TestV2035Plan04ProfileReplaysLoadVerifiedStoredBytesForEveryMutation(t *testing.T) {
	request := validMappingRequestContext()
	profileID := "00000000-0000-4000-8000-000000000321"
	runID := "00000000-0000-4000-8000-000000000322"
	baseProfile := MappingProfile{
		Scope: request.Scope, MappingProfileID: profileID,
		ParseRunID: "00000000-0000-4000-8000-000000000323",
		ImportKind: importparser.ImportKindStockSheet, ProfileVersion: 1,
		FieldMap: map[TargetField]string{
			TargetDisplayName:       "column:1",
			TargetSellingPricePaise: "column:2",
			TargetStockQuantity:     "column:3",
		},
		CreatedFromRunID: runID, ApprovedByActorID: request.ActorID,
		State: ProfileStateApproved, StateVersion: 1,
		CreatedAt: time.Unix(100, 0).UTC(), UpdatedAt: time.Unix(100, 0).UTC(),
	}
	tests := []struct {
		name     string
		scope    string
		status   int
		expected profileReplayExpectation
		result   ProfileMutationResult
	}{
		{
			name: "create", scope: MappingProfileCreateIdempotencyScope, status: http.StatusCreated,
			expected: profileReplayExpectation{
				Context: request, Scope: MappingProfileCreateIdempotencyScope,
				Key: "profile-create-replay", RequestHash: "sha256:" + strings.Repeat("b", 64),
				Status: http.StatusCreated, CreatedFromRunID: runID,
				State: ProfileStateApproved, StateVersion: 1, RestoredMode: "none",
			},
			result: ProfileMutationResult{Profile: baseProfile},
		},
		{
			name: "activate", scope: MappingProfileActivateIdempotencyScope, status: http.StatusOK,
			expected: profileReplayExpectation{
				Context: request, Scope: MappingProfileActivateIdempotencyScope,
				Key: "profile-activate-replay", RequestHash: "sha256:" + strings.Repeat("c", 64),
				Status: http.StatusOK, ProfileID: profileID,
				State: ProfileStateActive, StateVersion: 4, RestoredMode: "superseded_optional",
			},
			result: ProfileMutationResult{Profile: func() MappingProfile {
				profile := baseProfile
				profile.State = ProfileStateActive
				profile.StateVersion = 4
				return profile
			}()},
		},
		{
			name: "revoke", scope: MappingProfileRevokeIdempotencyScope, status: http.StatusOK,
			expected: profileReplayExpectation{
				Context: request, Scope: MappingProfileRevokeIdempotencyScope,
				Key: "profile-revoke-replay", RequestHash: "sha256:" + strings.Repeat("d", 64),
				Status: http.StatusOK, ProfileID: profileID,
				State: ProfileStateRevoked, StateVersion: 5, RestoredMode: "active_predecessor_optional",
			},
			result: ProfileMutationResult{Profile: func() MappingProfile {
				profile := baseProfile
				profile.State = ProfileStateRevoked
				profile.StateVersion = 5
				return profile
			}()},
		},
		{
			name:  "activate nonmonotonic predecessor",
			scope: MappingProfileActivateIdempotencyScope, status: http.StatusOK,
			expected: profileReplayExpectation{
				Context: request, Scope: MappingProfileActivateIdempotencyScope,
				Key:         "profile-activate-nonmonotonic-replay",
				RequestHash: "sha256:" + strings.Repeat("e", 64),
				Status:      http.StatusOK, ProfileID: profileID,
				State: ProfileStateActive, StateVersion: 2,
				RestoredMode:           "superseded_optional",
				RestoredProfileID:      "00000000-0000-4000-8000-000000000324",
				RestoredProfileVersion: 3,
			},
			result: func() ProfileMutationResult {
				profile := baseProfile
				profile.ProfileVersion = 2
				profile.State = ProfileStateActive
				profile.StateVersion = 2
				restored := baseProfile
				restored.MappingProfileID = "00000000-0000-4000-8000-000000000324"
				restored.ProfileVersion = 3
				restored.State = ProfileStateSuperseded
				restored.StateVersion = 2
				return ProfileMutationResult{Profile: profile, Restored: &restored}
			}(),
		},
		{
			name:  "revoke gapped predecessor",
			scope: MappingProfileRevokeIdempotencyScope, status: http.StatusOK,
			expected: profileReplayExpectation{
				Context: request, Scope: MappingProfileRevokeIdempotencyScope,
				Key:         "profile-revoke-gapped-replay",
				RequestHash: "sha256:" + strings.Repeat("f", 64),
				Status:      http.StatusOK, ProfileID: profileID,
				State: ProfileStateRevoked, StateVersion: 3,
				RestoredMode:           "active_predecessor_optional",
				RestoredProfileID:      "00000000-0000-4000-8000-000000000325",
				RestoredProfileVersion: 1,
			},
			result: func() ProfileMutationResult {
				profile := baseProfile
				profile.ProfileVersion = 3
				profile.State = ProfileStateRevoked
				profile.StateVersion = 3
				restored := baseProfile
				restored.MappingProfileID = "00000000-0000-4000-8000-000000000325"
				restored.State = ProfileStateActive
				restored.StateVersion = 4
				return ProfileMutationResult{Profile: profile, Restored: &restored}
			}(),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			body, err := json.Marshal(test.result)
			if err != nil {
				t.Fatal(err)
			}
			replays := &mappingReplayStoreStub{record: idempotency.Record{
				TenantID: request.Scope.TenantID, Scope: test.scope,
				Key: test.expected.Key, RequestHash: test.expected.RequestHash,
				ResponseStatus: test.status, ResponseBody: body,
				State: idempotency.StateCompleted, ActorType: "operator",
				ActorID: request.ActorID,
			}}
			store := &PostgresMappingStore{storedResponses: replays}
			result, err := store.loadProfileReplayTx(context.Background(), nil, test.expected)
			if err != nil {
				t.Fatal(err)
			}
			if replays.loadCalls != 1 || !result.Replayed ||
				result.Profile.MappingProfileID != profileID {
				t.Fatalf("verified profile replay calls/result = %d/%#v", replays.loadCalls, result)
			}
			replays.record.ResponseStatus = http.StatusAccepted
			if _, err := store.loadProfileReplayTx(context.Background(), nil, test.expected); !errors.Is(err, ErrMappingIdempotencyConflict) {
				t.Fatalf("status drift error = %v", err)
			}
			replays.record.ResponseStatus = test.status
			var drifted ProfileMutationResult
			if err := json.Unmarshal(body, &drifted); err != nil {
				t.Fatal(err)
			}
			drifted.Profile.StateVersion++
			replays.record.ResponseBody, err = json.Marshal(drifted)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := store.loadProfileReplayTx(context.Background(), nil, test.expected); !errors.Is(err, ErrMappingIdempotencyConflict) {
				t.Fatalf("version drift error = %v", err)
			}
			for _, adversary := range []struct {
				name string
				body []byte
			}{
				{name: "unknown field", body: replayBodyWithUnknownField(t, body)},
				{name: "trailing value", body: append(append([]byte(nil), body...), []byte(` []`)...)},
				{name: "identity drift", body: func() []byte {
					drifted := test.result
					if test.name == "create" {
						drifted.Profile.CreatedFromRunID = "00000000-0000-4000-8000-000000000399"
					} else {
						drifted.Profile.MappingProfileID = "00000000-0000-4000-8000-000000000399"
					}
					return mustReplayJSON(t, drifted)
				}()},
				{name: "restored profile drift", body: func() []byte {
					drifted := test.result
					restored := drifted.Profile
					restored.MappingProfileID = "00000000-0000-4000-8000-000000000398"
					restored.State = ProfileStateActive
					restored.ProfileVersion = drifted.Profile.ProfileVersion
					drifted.Restored = &restored
					return mustReplayJSON(t, drifted)
				}()},
			} {
				t.Run(adversary.name, func(t *testing.T) {
					replays.record.ResponseBody = adversary.body
					if _, err := store.loadProfileReplayTx(context.Background(), nil, test.expected); !errors.Is(err, ErrMappingIdempotencyConflict) {
						t.Fatalf("profile replay error = %v", err)
					}
				})
			}
		})
	}
}

func replayBodyWithUnknownField(t *testing.T, body []byte) []byte {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	decoded["unexpected_replay_field"] = true
	return mustReplayJSON(t, decoded)
}

func mustReplayJSON(t *testing.T, value any) []byte {
	t.Helper()
	body, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

type mappingReplayStoreStub struct {
	record    idempotency.Record
	loadCalls int
}

func (*mappingReplayStoreStub) BeginTx(context.Context, coredb.Tx, idempotency.Record) (idempotency.BeginResult, error) {
	return idempotency.BeginResult{}, nil
}

func (*mappingReplayStoreStub) CompleteStoredResponseTx(
	context.Context,
	coredb.Tx,
	idempotency.StoredResponseCompletion,
) error {
	return nil
}

func (store *mappingReplayStoreStub) LoadStoredReplayTx(
	context.Context,
	coredb.Tx,
	string,
	string,
	string,
	string,
) (idempotency.Record, error) {
	store.loadCalls++
	return store.record, nil
}

func TestV2035PostgresMappingStoreRequiresOnlyUsedDependencies(t *testing.T) {
	store := NewPostgresMappingStore(nil, nil)
	if store == nil {
		t.Fatal("constructor returned nil")
	}
	if store.valid() {
		t.Fatal("store with missing database must be invalid")
	}
	store = NewPostgresMappingStore(struct{}{}, nil)
	if !store.valid() {
		t.Fatal("deterministic mapping persistence must not require a provider enqueuer")
	}
}

func TestV2035PostgresMappingUpdateTimeAlwaysAdvances(t *testing.T) {
	previous := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	if got := nextMappingUpdateTime(previous, previous); !got.After(previous) {
		t.Fatalf("equal candidate did not advance: %s", got)
	}
	if got := nextMappingUpdateTime(previous.Add(-time.Hour), previous); !got.After(previous) {
		t.Fatalf("stale candidate did not advance: %s", got)
	}
	candidate := previous.Add(time.Second)
	if got := nextMappingUpdateTime(candidate, previous); !got.Equal(candidate) {
		t.Fatalf("fresh candidate changed: got %s want %s", got, candidate)
	}
	subMicrosecondCandidate := previous.Add(500 * time.Nanosecond)
	if got := nextMappingUpdateTime(subMicrosecondCandidate, previous); !got.Equal(previous.Add(time.Microsecond)) {
		t.Fatalf(
			"sub-microsecond candidate does not survive PostgreSQL encoding: got %s want %s",
			got,
			previous.Add(time.Microsecond),
		)
	}
}

func TestV2035PostgresMappingSourceReferencesAreTyped(t *testing.T) {
	kind, column, rowID, err := mappingSourceRef("column:3")
	if err != nil || kind != "column" || column != 3 || rowID != "" {
		t.Fatalf("column source = %q/%d/%q/%v", kind, column, rowID, err)
	}
	const stagedRowID = "00000000-0000-4000-8000-000000000133"
	kind, column, rowID, err = mappingSourceRef("row:" + stagedRowID)
	if err != nil || kind != "staged_row" || column != 0 || rowID != stagedRowID {
		t.Fatalf("row source = %q/%d/%q/%v", kind, column, rowID, err)
	}
	for _, invalid := range []string{
		"column:0", "column:01", "column:not-a-number", "column:+1",
		"row:not-a-uuid", "raw:value",
	} {
		if _, _, _, err := mappingSourceRef(invalid); !errors.Is(err, ErrInvalidSuggestion) {
			t.Fatalf("invalid source %q error = %v", invalid, err)
		}
	}
}

func TestV2035MappingProviderResultRejectsDuplicateSuggestions(t *testing.T) {
	suggestion := Suggestion{
		Type: SuggestionTypeColumnMapping, SourceRef: "column:1",
		Target: TargetDisplayName, Confidence: 90,
		ReasonCode: ReasonProviderHeaderMatch,
		ImportKind: importparser.ImportKindStockSheet,
	}
	if _, err := providerResultHash([]Suggestion{suggestion, suggestion}); !errors.Is(err, ErrInvalidSuggestion) {
		t.Fatalf("duplicate provider result error = %v", err)
	}
}

func TestV2035MappingAuditEntriesHashIdempotencyAndUseInjectedTime(t *testing.T) {
	request := validCreateRunCommand()
	now := fixedMappingNow()
	entry := mappingRunCreatedAuditEntry(
		request.Context,
		request.ParseRunID,
		"00000000-0000-4000-8000-000000000370",
		request.IdempotencyKey,
		RunStateReviewReady,
		3,
		ProviderNone,
		ProviderOutcomeNotRequested,
		4,
		now,
	)
	if entry.IdempotencyScope != MappingCreateIdempotencyScope ||
		entry.IdempotencyKey != audit.SafeIdempotencyReference(request.IdempotencyKey) ||
		!entry.CreatedAt.Equal(now) ||
		entry.Action != "mapping.run.created" ||
		entry.SafeNew["state"] != string(RunStateReviewReady) {
		t.Fatalf("mapping create audit entry = %#v", entry)
	}
	if err := audit.ValidateEntry(entry); err != nil {
		t.Fatalf("mapping create audit unsafe: %v", err)
	}
	for _, actor := range []struct {
		id       string
		wantType string
	}{
		{id: "00000000-0000-4000-8000-000000000304", wantType: "operator"},
		{id: "service:catalog-import", wantType: "service"},
		{id: "worker:catalog-import", wantType: "worker"},
	} {
		request.Context.ActorID = actor.id
		entry = mappingRunCreatedAuditEntry(
			request.Context,
			request.ParseRunID,
			"00000000-0000-4000-8000-000000000370",
			request.IdempotencyKey,
			RunStateReviewReady,
			3,
			ProviderNone,
			ProviderOutcomeNotRequested,
			4,
			now,
		)
		if entry.ActorType != actor.wantType {
			t.Errorf(
				"mapping create actor type for %q = %q, want %q",
				actor.id,
				entry.ActorType,
				actor.wantType,
			)
		}
	}
}

func TestV2035MappingRetryableFailureIsSafeAndAttemptBound(t *testing.T) {
	failure := mappingProviderRetryableFailure(
		"sha256:"+strings.Repeat("a", 64),
		"00000000-0000-4000-8000-000000000371",
	)
	if failure.ExpectedAttemptID == "" ||
		failure.SafeStatus != 503 ||
		len(failure.SafeResponse) == 0 ||
		failure.ProofReference != "mapping-provider-lease-expired-v1" {
		t.Fatalf("retryable failure = %#v", failure)
	}
	if failure.RequestHash == "" {
		t.Fatal("retryable failure omitted request hash")
	}
}

var _ RunPersistence = (*PostgresMappingStore)(nil)
