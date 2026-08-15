package catalogimport

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/db"
)

func TestReadRunRequiresReadCapabilityBeforeRepository(t *testing.T) {
	service := NewService(rejectingWorkflowStore{}, StaticGuards{})
	_, err := service.ReadRun(context.Background(), validScope(), ReadRunQuery{ImportRunID: "44444444-4444-4444-8444-444444444444"})
	if !errors.Is(err, ErrCapabilityRequired) {
		t.Fatalf("read error = %v, want capability required", err)
	}
}

func TestReadRunNormalizesRunIDAndDoesNotUseMutationGuard(t *testing.T) {
	store := &recordingWorkflowStore{}
	guards := &recordingGuards{snapshot: GuardSnapshot{EmergencyPaused: true}}
	service := NewService(store, guards, allowingRouteAuthorizer{})
	run, err := service.ReadRun(context.Background(), validScope(), ReadRunQuery{ImportRunID: " 44444444-4444-4444-8444-444444444444 "})
	if err != nil {
		t.Fatal(err)
	}
	if run.ImportRunID != "44444444-4444-4444-8444-444444444444" || guards.calls != 1 {
		t.Fatalf("run=%#v guard_calls=%d", run, guards.calls)
	}
}

func TestReadCatalogImportRunDetailPresenceMatrix(t *testing.T) {
	states := []struct {
		state    ImportRunState
		preview  bool
		approved bool
		identity bool
		summary  bool
	}{
		{ImportRunCreated, false, false, false, false},
		{ImportRunValidating, false, false, false, false},
		{ImportRunValidationFailed, false, false, false, false},
		{ImportRunCancelled, false, false, false, false},
		{ImportRunSuperseded, false, false, false, false},
		{ImportRunPreviewReady, true, true, false, true},
		{ImportRunReviewInProgress, true, true, false, true},
		{ImportRunApprovalRevoked, true, true, false, true},
		{ImportRunApproved, true, true, true, true},
		{ImportRunApplying, true, true, true, true},
		{ImportRunApplied, true, true, true, true},
		{ImportRunApplyFailed, true, true, true, true},
		{ImportRunRepairRequired, true, true, true, true},
	}
	for _, test := range states {
		t.Run(string(test.state), func(t *testing.T) {
			row := validReadRunRow(test.state)
			if test.preview {
				row.PreviewHash = pgtype.Text{String: validHash(), Valid: true}
			}
			if test.approved {
				row.ApprovedDecisionSetHash = pgtype.Text{String: validHash(), Valid: true}
			}
			if test.identity {
				row.IdentityBindingSetHash = pgtype.Text{String: validHash(), Valid: true}
			}
			if test.summary {
				row.PreviewSummaryJson = []byte(`{"accepted":1,"needs_review":0,"rejected":0,"duplicate_candidates":0,"missing_price":0,"missing_stock":0,"suspicious_unit":0,"price_above_mrp":0,"unsafe_image":0,"inactive_rows":0}`)
				row.AcceptedRowCount = 1
			}
			result, err := readCatalogImportRunDetail(row)
			if err != nil {
				t.Fatal(err)
			}
			if (result.PreviewHash != "") != test.preview || (result.ApprovedDecisionSetHash != "") != test.approved || (result.IdentityBindingSetHash != "") != test.identity || (result.Summary != nil) != test.summary {
				t.Fatalf("presence = preview:%t approved:%t identity:%t summary:%t", result.PreviewHash != "", result.ApprovedDecisionSetHash != "", result.IdentityBindingSetHash != "", result.Summary != nil)
			}
		})
	}
}

func TestReadCatalogImportRunDetailAllowsFrozenIdentitySetDuringBatchReview(t *testing.T) {
	row := validReadRunRow(ImportRunReviewInProgress)
	row.PreviewHash = pgtype.Text{String: validHash(), Valid: true}
	row.ApprovedDecisionSetHash = pgtype.Text{String: validHash(), Valid: true}
	row.IdentityBindingSetHash = pgtype.Text{String: validHash(), Valid: true}
	row.PreviewSummaryJson = []byte(`{"accepted":1,"needs_review":0,"rejected":0,"duplicate_candidates":0,"missing_price":0,"missing_stock":0,"suspicious_unit":0,"price_above_mrp":0,"unsafe_image":0,"inactive_rows":0}`)
	row.AcceptedRowCount = 1

	result, err := readCatalogImportRunDetail(row)
	if err != nil {
		t.Fatal(err)
	}
	if result.IdentityBindingSetHash != validHash() {
		t.Fatalf("identity binding set hash = %q", result.IdentityBindingSetHash)
	}
}

func TestReadCatalogImportRunDetailRejectsCorruptPresence(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*db.GetCatalogImportRunRow)
	}{
		{name: "required preview missing", mutate: func(row *db.GetCatalogImportRunRow) { row.PreviewHash = pgtype.Text{} }},
		{name: "forbidden preview present", mutate: func(row *db.GetCatalogImportRunRow) {
			row.State = string(ImportRunCreated)
			row.PreviewHash = pgtype.Text{String: validHash(), Valid: true}
		}},
		{name: "malformed hash", mutate: func(row *db.GetCatalogImportRunRow) {
			row.PreviewHash = pgtype.Text{String: "SHA256:" + "a"[0:1], Valid: true}
		}},
		{name: "partial summary", mutate: func(row *db.GetCatalogImportRunRow) { row.PreviewSummaryJson = []byte(`{"accepted":0}`) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			row := validReadRunRow(ImportRunPreviewReady)
			row.PreviewHash = pgtype.Text{String: validHash(), Valid: true}
			row.PreviewSummaryJson = []byte(`{"accepted":0,"needs_review":0,"rejected":0,"duplicate_candidates":0,"missing_price":0,"missing_stock":0,"suspicious_unit":0,"price_above_mrp":0,"unsafe_image":0,"inactive_rows":0}`)
			test.mutate(&row)
			if _, err := readCatalogImportRunDetail(row); !errors.Is(err, ErrImportRunStateCorrupt) {
				t.Fatalf("error=%v want state corruption", err)
			}
		})
	}
}

func validReadRunRow(state ImportRunState) db.GetCatalogImportRunRow {
	return db.GetCatalogImportRunRow{
		ImportRunID:     pgtype.UUID{Bytes: uuid.MustParse("44444444-4444-4444-8444-444444444444"), Valid: true},
		ParseRunID:      pgtype.UUID{Bytes: uuid.MustParse("55555555-5555-4555-8555-555555555555"), Valid: true},
		ParseRunVersion: 1, State: string(state), Version: 2, StockMutationMode: string(StockMutationModeCatalogOnly),
	}
}
