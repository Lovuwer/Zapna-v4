package catalogimport

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type recordingReviewBatchStore struct {
	rejectingWorkflowStore
	calls   int
	scope   Scope
	command ReviewBatchCommand
	result  ReviewBatchResult
}

func (store *recordingReviewBatchStore) ReviewBatch(
	_ context.Context,
	scope Scope,
	command ReviewBatchCommand,
) (ReviewBatchResult, error) {
	store.calls++
	store.scope = scope
	store.command = command
	return store.result, nil
}

func TestReviewBatchDefaultDenyPrecedesRepository(t *testing.T) {
	store := &recordingReviewBatchStore{}
	service := NewService(store, StaticGuards{ValidateEnabled: true})

	_, err := service.ReviewBatch(context.Background(), validScope(), validReviewBatchCommand())

	if !errors.Is(err, ErrCapabilityRequired) {
		t.Fatalf("ReviewBatch() error = %v, want capability denial", err)
	}
	if store.calls != 0 {
		t.Fatalf("ReviewBatch() store calls = %d, want zero", store.calls)
	}
}

func TestReviewBatchRequiresRejectUnlistedAndUniqueRows(t *testing.T) {
	store := &recordingReviewBatchStore{}
	service := NewService(store, StaticGuards{ValidateEnabled: true}, allowingRouteAuthorizer{})

	command := validReviewBatchCommand()
	command.RejectUnlisted = false
	if _, err := service.ReviewBatch(context.Background(), validScope(), command); !errors.Is(err, ErrInvalidDomainValue) {
		t.Fatalf("ReviewBatch() reject_unlisted error = %v, want invalid domain value", err)
	}

	command = validReviewBatchCommand()
	command.AcceptedRows = append(command.AcceptedRows, command.AcceptedRows[0])
	if _, err := service.ReviewBatch(context.Background(), validScope(), command); !errors.Is(err, ErrInvalidDomainValue) {
		t.Fatalf("ReviewBatch() duplicate row error = %v, want invalid domain value", err)
	}
	if store.calls != 0 {
		t.Fatalf("ReviewBatch() store calls = %d, want zero", store.calls)
	}
}

func TestReviewBatchNormalizesBeforeSingleStoreCall(t *testing.T) {
	store := &recordingReviewBatchStore{
		result: ReviewBatchResult{
			AcceptedCount:          1,
			RejectedCount:          2,
			RunVersion:             4,
			DecisionSetHash:        validHash(),
			IdentityBindingSetHash: validHash(),
		},
	}
	service := NewService(store, StaticGuards{ValidateEnabled: true}, allowingRouteAuthorizer{})
	command := validReviewBatchCommand()
	command.ImportRunID = strings.ToUpper(command.ImportRunID)
	command.AcceptedRows[0].ApprovedCandidate.Fields[CandidateFieldProductName] = "  Chai  "

	result, err := service.ReviewBatch(context.Background(), validScope(), command)
	if err != nil {
		t.Fatal(err)
	}
	if store.calls != 1 {
		t.Fatalf("ReviewBatch() store calls = %d, want one", store.calls)
	}
	if store.command.ImportRunID != strings.ToLower(command.ImportRunID) {
		t.Fatalf("ReviewBatch() import run = %q", store.command.ImportRunID)
	}
	if got := store.command.AcceptedRows[0].ApprovedCandidate.Fields[CandidateFieldProductName]; got != "Chai" {
		t.Fatalf("ReviewBatch() normalized product name = %q", got)
	}
	if result != store.result {
		t.Fatalf("ReviewBatch() result = %#v, want %#v", result, store.result)
	}
}

func validReviewBatchCommand() ReviewBatchCommand {
	selections := identityBindingSelectionsFixture()
	return ReviewBatchCommand{
		ImportRunID:         identityBindingTestFixture().ImportRunID,
		ExpectedRunVersion:  2,
		ExpectedPreviewHash: validHash(),
		AcceptedRows: []ReviewBatchAcceptedRow{{
			StagedRowID:        selections.BindingRowID,
			ExpectedRowVersion: 1,
			ApprovedCandidate: NormalizedCandidate{Fields: map[CandidateField]string{
				CandidateFieldProductName:       "Chai",
				CandidateFieldSellingPricePaise: "1250",
				CandidateFieldStockQuantity:     "4",
			}},
			IdentitySelection: selections,
		}},
		RejectUnlisted: true,
		IdempotencyKey: "review-batch-1",
	}
}
