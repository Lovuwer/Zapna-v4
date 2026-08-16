//go:build integration

package catalogimport

import (
	"context"
	"reflect"
	"testing"
)

func TestReviewBatchIntegrationIsAtomicReplayableAndRollsBackOnAuditFailure(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "review-batch")
	seedCatalogImportParse(t, ctx, pool)
	service := NewService(
		NewPostgresStore(pool),
		StaticGuards{CreateEnabled: true, ValidateEnabled: true},
		allowingRouteAuthorizer{},
	)
	scope := integrationScope(integrationCreator, "review-batch")

	command := prepareReviewBatchRun(t, ctx, service, scope, "25100000-0000-4000-8000-000000000071")
	result, err := service.ReviewBatch(ctx, scope, command)
	if err != nil {
		t.Fatal(err)
	}
	if result.AcceptedCount != 1 || result.RejectedCount != 0 ||
		result.RunVersion != command.ExpectedRunVersion+2 ||
		!validSHA256Digest(result.DecisionSetHash) ||
		!validSHA256Digest(result.IdentityBindingSetHash) {
		t.Fatalf("review batch result = %#v", result)
	}
	replayed, err := service.ReviewBatch(ctx, scope, command)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replayed, result) {
		t.Fatalf("review batch replay = %#v, want %#v", replayed, result)
	}
	refreshed, err := service.Preview(ctx, scope, PreviewQuery{ImportRunID: command.ImportRunID, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(refreshed.Rows) != 1 {
		t.Fatalf("review batch refreshed rows = %d, want one", len(refreshed.Rows))
	}
	reviewedAgain := command
	reviewedAgain.ExpectedRunVersion = refreshed.RunVersion
	reviewedAgain.ExpectedPreviewHash = refreshed.PreviewHash
	reviewedAgain.AcceptedRows[0].ExpectedRowVersion = refreshed.Rows[0].DecisionVersion
	reviewedAgain.AcceptedRows[0].ApprovedCandidate = refreshed.Rows[0].Candidate
	reviewedAgain.IdempotencyKey = "review-batch-replace-" + command.ImportRunID
	replaced, err := service.ReviewBatch(ctx, scope, reviewedAgain)
	if err != nil {
		t.Fatal(err)
	}
	if replaced.AcceptedCount != 1 || replaced.RejectedCount != 0 ||
		replaced.RunVersion != reviewedAgain.ExpectedRunVersion+2 ||
		!validSHA256Digest(replaced.DecisionSetHash) ||
		!validSHA256Digest(replaced.IdentityBindingSetHash) {
		t.Fatalf("replacement review batch result = %#v", replaced)
	}
	changed := command
	changed.AcceptedRows = nil
	_, err = service.ReviewBatch(ctx, scope, changed)
	assertIdempotencyKeyReuse(t, "review batch", err)

	rollbackCommand := prepareReviewBatchRun(
		t,
		ctx,
		service,
		scope,
		"25100000-0000-4000-8000-000000000072",
	)
	failingScope := scope
	failingScope.RequestID = "invalid-audit-request-id"
	if _, err := service.ReviewBatch(ctx, failingScope, rollbackCommand); err == nil {
		t.Fatal("review batch with invalid required audit unexpectedly committed")
	}
	after, err := service.Preview(ctx, scope, PreviewQuery{
		ImportRunID: rollbackCommand.ImportRunID,
		Limit:       50,
	})
	if err != nil {
		t.Fatal(err)
	}
	if after.RunVersion != rollbackCommand.ExpectedRunVersion ||
		len(after.Rows) != 1 ||
		after.Rows[0].Decision != DecisionHold ||
		after.Rows[0].DecisionVersion != rollbackCommand.AcceptedRows[0].ExpectedRowVersion {
		t.Fatalf("failed review batch changed preview = %#v", after)
	}
}

func prepareReviewBatchRun(
	t *testing.T,
	ctx context.Context,
	service Service,
	scope Scope,
	importRunID string,
) ReviewBatchCommand {
	t.Helper()
	created, err := service.Create(ctx, scope, CreateCommand{
		ImportRunID:       importRunID,
		ParseRunID:        integrationParse,
		ParseRunVersion:   4,
		StockMutationMode: StockMutationModeCatalogOnly,
		IdempotencyKey:    "review-batch-create-" + importRunID,
	})
	if err != nil {
		t.Fatal(err)
	}
	validated, err := service.Validate(ctx, scope, ValidateCommand{
		ImportRunID:        importRunID,
		ExpectedRunVersion: created.Version,
		IdempotencyKey:     "review-batch-validate-" + importRunID,
		Input:              integrationPreviewInput(),
	})
	if err != nil {
		t.Fatal(err)
	}
	page, err := service.Preview(ctx, scope, PreviewQuery{ImportRunID: importRunID, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Rows) != 1 {
		t.Fatalf("review batch preview rows = %d, want one", len(page.Rows))
	}
	selections := integrationIdentitySelections()
	selections.BindingRowID = page.Rows[0].Coordinate.StagedRowID
	return ReviewBatchCommand{
		ImportRunID:         importRunID,
		ExpectedRunVersion:  validated.Version,
		ExpectedPreviewHash: page.PreviewHash,
		AcceptedRows: []ReviewBatchAcceptedRow{{
			StagedRowID:        page.Rows[0].Coordinate.StagedRowID,
			ExpectedRowVersion: page.Rows[0].DecisionVersion,
			ApprovedCandidate:  page.Rows[0].Candidate,
			IdentitySelection:  selections,
		}},
		RejectUnlisted: true,
		IdempotencyKey: "review-batch-" + importRunID,
	}
}
