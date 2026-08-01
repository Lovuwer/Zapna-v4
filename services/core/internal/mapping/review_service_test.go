package mapping

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMappingDecisionExpectedVersionCASAndIdempotency(t *testing.T) {
	store := &decisionStoreStub{
		result: DecisionResult{
			Suggestion: StoredSuggestion{
				SuggestionID: uuid.NewString(),
				ReviewState:  ReviewStateAccepted,
				Version:      2,
			},
		},
	}
	service := NewReviewService(ReviewServiceConfig{
		Store: store,
		Now:   func() time.Time { return time.Unix(100, 0).UTC() },
	})
	command := DecisionCommand{
		Context:         validMappingRequestContext(),
		SuggestionID:    store.result.Suggestion.SuggestionID,
		ExpectedVersion: 1,
		IdempotencyKey:  "decision-key-0001",
		Decision:        DecisionAccept,
	}

	first, err := service.Decide(context.Background(), command)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Decide(context.Background(), command)
	if err != nil {
		t.Fatal(err)
	}
	if first.Suggestion.Version != 2 || second.Suggestion.Version != 2 ||
		store.calls != 2 || store.requests[0].RequestHash != store.requests[1].RequestHash {
		t.Fatalf("decision replay/CAS = %#v %#v calls=%d", first, second, store.calls)
	}

	conflict := command
	conflict.Decision = DecisionReject
	if _, err := service.Decide(context.Background(), conflict); !errors.Is(err, ErrMappingIdempotencyConflict) {
		t.Fatalf("conflicting replay error = %v", err)
	}
}

func TestMappingDecisionEditRequiresSafeEditableValue(t *testing.T) {
	store := &decisionStoreStub{}
	service := NewReviewService(ReviewServiceConfig{Store: store})
	base := DecisionCommand{
		Context:         validMappingRequestContext(),
		SuggestionID:    uuid.NewString(),
		ExpectedVersion: 1,
		IdempotencyKey:  "decision-key-0002",
		Decision:        DecisionEdit,
	}
	for _, value := range []string{"", " ", string([]byte{0xff}), string(make([]byte, 513))} {
		command := base
		command.EditedValue = value
		if _, err := service.Decide(context.Background(), command); !errors.Is(err, ErrMappingRequest) {
			t.Fatalf("edit %q error = %v", value, err)
		}
	}
	if store.calls != 0 {
		t.Fatalf("invalid edits reached persistence %d times", store.calls)
	}
}

func TestMappingDecisionEditAllowsOnlyProductSuggestionTypesBeforePersistence(t *testing.T) {
	for _, kind := range []SuggestionType{
		SuggestionTypeRowWarning,
		SuggestionTypeColumnMapping,
		SuggestionType("unknown"),
	} {
		store := &decisionStoreStub{}
		reader := &decisionSuggestionTypeReaderStub{kind: kind}
		service := NewReviewService(ReviewServiceConfig{Store: store, SuggestionTypeReader: reader})
		_, err := service.Decide(context.Background(), DecisionCommand{
			Context: validMappingRequestContext(), SuggestionID: uuid.NewString(),
			ExpectedVersion: 1, IdempotencyKey: "decision-edit-denied-0001",
			Decision: DecisionEdit, EditedValue: "edited", SuggestionType: kind,
		})
		if !errors.Is(err, ErrMappingRequest) || store.calls != 0 || reader.calls != 1 {
			t.Fatalf("kind=%q err=%v storeCalls=%d readerCalls=%d", kind, err, store.calls, reader.calls)
		}
	}
	for _, kind := range []SuggestionType{
		SuggestionTypeDisplayName,
		SuggestionTypeCategory,
		SuggestionTypePackUOM,
	} {
		store := &decisionStoreStub{result: DecisionResult{Suggestion: StoredSuggestion{ReviewState: ReviewStateEdited, Version: 2}}}
		reader := &decisionSuggestionTypeReaderStub{kind: kind}
		service := NewReviewService(ReviewServiceConfig{Store: store, SuggestionTypeReader: reader})
		_, err := service.Decide(context.Background(), DecisionCommand{
			Context: validMappingRequestContext(), SuggestionID: uuid.NewString(),
			ExpectedVersion: 1, IdempotencyKey: "decision-edit-allowed-0001",
			Decision: DecisionEdit, EditedValue: "edited", SuggestionType: kind,
		})
		if err != nil || store.calls != 1 || reader.calls != 1 {
			t.Fatalf("kind=%q err=%v storeCalls=%d readerCalls=%d", kind, err, store.calls, reader.calls)
		}
	}
}

func TestMappingDecisionRejectsMalformedScopeBeforePersistence(t *testing.T) {
	store := &decisionStoreStub{}
	service := NewReviewService(ReviewServiceConfig{Store: store})
	command := DecisionCommand{
		Context:         validMappingRequestContext(),
		SuggestionID:    uuid.NewString(),
		ExpectedVersion: 1,
		IdempotencyKey:  "decision-key-0003",
		Decision:        DecisionReject,
	}
	command.Context.Scope.TenantID = "wrong"
	if _, err := service.Decide(context.Background(), command); !errors.Is(err, ErrMappingRequest) {
		t.Fatalf("malformed scope error = %v", err)
	}
	if store.calls != 0 {
		t.Fatalf("malformed scope reached persistence %d times", store.calls)
	}
}

type decisionStoreStub struct {
	calls       int
	requests    []DecisionPersistenceRequest
	result      DecisionResult
	idempotency map[string]string
}

type decisionSuggestionTypeReaderStub struct {
	kind  SuggestionType
	calls int
}

func (reader *decisionSuggestionTypeReaderStub) SuggestionType(context.Context, RequestContext, string) (SuggestionType, error) {
	reader.calls++
	return reader.kind, nil
}

func (store *decisionStoreStub) Decide(_ context.Context, request DecisionPersistenceRequest) (DecisionResult, error) {
	store.calls++
	store.requests = append(store.requests, request)
	if store.idempotency == nil {
		store.idempotency = map[string]string{}
	}
	if prior, exists := store.idempotency[request.IdempotencyKey]; exists && prior != request.RequestHash {
		return DecisionResult{}, ErrMappingIdempotencyConflict
	}
	store.idempotency[request.IdempotencyKey] = request.RequestHash
	return store.result, nil
}

func validMappingRequestContext() RequestContext {
	return RequestContext{
		Scope: Scope{
			TenantID: uuid.NewString(),
			StoreID:  uuid.NewString(),
			OutletID: uuid.NewString(),
		},
		ActorID:   uuid.NewString(),
		RequestID: uuid.NewString(),
	}
}
