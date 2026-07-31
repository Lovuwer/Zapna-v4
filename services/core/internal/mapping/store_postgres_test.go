package mapping

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/importparser"
)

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
