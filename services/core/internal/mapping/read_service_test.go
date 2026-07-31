package mapping

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/importparser"
	"github.com/zapna/core/internal/pagination"
)

func TestMappingSuggestionListUsesOpaqueScopeRunVersionBoundCursor(t *testing.T) {
	request := validMappingRequestContext()
	runID := uuid.NewString()
	store := &mappingReadStoreStub{
		run: MappingRun{
			Scope: request.Scope, MappingRunID: runID,
			ImportKind: importparser.ImportKindStockSheet,
			State:      RunStateReviewReady, StateVersion: 7,
		},
		suggestions: []StoredSuggestion{
			listSuggestion(request.Scope, runID, "column:1"),
			listSuggestion(request.Scope, runID, "column:2"),
			listSuggestion(request.Scope, runID, "column:3"),
		},
	}
	now := time.Unix(500, 0).UTC()
	service := NewMappingReadService(MappingReadServiceConfig{
		Store: store, CursorSecret: []byte(strings.Repeat("c", 32)),
		Now: func() time.Time { return now },
	})
	first, err := service.Suggestions(context.Background(), SuggestionListQuery{
		Context: request, MappingRunID: runID, Limit: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Suggestions) != 2 || first.NextCursor == "" ||
		strings.Contains(first.NextCursor, first.Suggestions[1].SuggestionID) {
		t.Fatalf("first page = %#v", first)
	}

	store.suggestions = store.suggestions[2:]
	second, err := service.Suggestions(context.Background(), SuggestionListQuery{
		Context: request, MappingRunID: runID, Limit: 2, Cursor: first.NextCursor,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Suggestions) != 1 || second.NextCursor != "" ||
		store.lastQuery.After.SuggestionID != first.Suggestions[1].SuggestionID {
		t.Fatalf("second page/query = %#v %#v", second, store.lastQuery)
	}

	otherRun := runID
	store.run.StateVersion++
	if _, err := service.Suggestions(context.Background(), SuggestionListQuery{
		Context: request, MappingRunID: otherRun, Cursor: first.NextCursor,
	}); !errors.Is(err, pagination.ErrCursorInvalid) {
		t.Fatalf("stale-version cursor error = %v", err)
	}
}

func TestMappingSuggestionListEnforcesMaximumPageSizeBeforeStore(t *testing.T) {
	request := validMappingRequestContext()
	runID := uuid.NewString()
	store := &mappingReadStoreStub{run: MappingRun{
		Scope: request.Scope, MappingRunID: runID,
		ImportKind: importparser.ImportKindStockSheet,
		State:      RunStateReviewReady, StateVersion: 1,
	}}
	service := NewMappingReadService(MappingReadServiceConfig{
		Store: store, CursorSecret: []byte(strings.Repeat("d", 32)),
	})
	_, err := service.Suggestions(context.Background(), SuggestionListQuery{
		Context: request, MappingRunID: runID, Limit: MappingSuggestionMaxPageSize + 1,
	})
	if !errors.Is(err, ErrMappingRequest) {
		t.Fatalf("oversized page error = %v", err)
	}
	if store.listCalls != 0 {
		t.Fatalf("oversized page reached list store %d times", store.listCalls)
	}
}

func listSuggestion(scope Scope, runID, sourceRef string) StoredSuggestion {
	return StoredSuggestion{
		Scope: scope, MappingRunID: runID, ParseRunID: uuid.NewString(),
		SuggestionID: uuid.NewString(), ProviderKey: ProviderNone,
		Suggestion: Suggestion{
			Type: SuggestionTypeColumnMapping, SourceRef: sourceRef,
			Target: TargetDisplayName, Confidence: 100,
			ReasonCode: ReasonHeaderExact, ImportKind: importparser.ImportKindStockSheet,
		},
		ReviewState: ReviewStateSuggested, Version: 1,
		CreatedAt: time.Unix(1, 0).UTC(), UpdatedAt: time.Unix(1, 0).UTC(),
	}
}

type mappingReadStoreStub struct {
	run         MappingRun
	suggestions []StoredSuggestion
	listCalls   int
	lastQuery   SuggestionPagePersistenceQuery
}

func (store *mappingReadStoreStub) Run(_ context.Context, _ RequestContext, _ string) (MappingRun, error) {
	return store.run, nil
}

func (store *mappingReadStoreStub) Suggestions(
	_ context.Context,
	query SuggestionPagePersistenceQuery,
) ([]StoredSuggestion, error) {
	store.listCalls++
	store.lastQuery = query
	return append([]StoredSuggestion(nil), store.suggestions...), nil
}
