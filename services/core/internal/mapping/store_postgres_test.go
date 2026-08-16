package mapping

import (
	"testing"
	"time"
)

func TestV2035PostgresMappingStoreRequiresDependencies(t *testing.T) {
	store := NewPostgresMappingStore(nil, nil)
	if store == nil {
		t.Fatal("constructor returned nil")
	}
	if store.valid() {
		t.Fatal("store with missing database and enqueuer must be invalid")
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
	for _, invalid := range []string{"column:0", "column:not-a-number", "row:not-a-uuid", "raw:value"} {
		if _, _, _, err := mappingSourceRef(invalid); err == nil {
			t.Fatalf("invalid source %q accepted", invalid)
		}
	}
}

var _ RunPersistence = (*PostgresMappingStore)(nil)
