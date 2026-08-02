//go:build integration

package catalogimport

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestRowActionCoordinateIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "row-action-coordinate")
	seedCatalogImportParse(t, ctx, pool)
	service := NewService(NewPostgresStore(pool), StaticGuards{
		CreateEnabled: true, ValidateEnabled: true,
	}, allowingRouteAuthorizer{})
	scope := integrationScope(integrationCreator, "row-action-coordinate")
	runID := "25100000-0000-4000-8000-000000000061"
	created, err := service.Create(ctx, scope, CreateCommand{
		ImportRunID: runID, ParseRunID: integrationParse, ParseRunVersion: 4,
		StockMutationMode: StockMutationModeCatalogOnly, IdempotencyKey: "row-coordinate-create",
	})
	if err != nil {
		t.Fatal(err)
	}
	validated, err := service.Validate(ctx, scope, ValidateCommand{
		ImportRunID: runID, ExpectedRunVersion: created.Version,
		IdempotencyKey: "row-coordinate-validate", Input: integrationPreviewInput(),
	})
	if err != nil {
		t.Fatal(err)
	}
	decided, err := service.Decide(ctx, scope, DecisionCommand{
		ImportRunID: runID, StagedRowID: integrationRow,
		ExpectedRunVersion: validated.Version, ExpectedRowVersion: 1,
		Decision: DecisionAccept, IdempotencyKey: "row-coordinate-decision",
	})
	if err != nil {
		t.Fatal(err)
	}

	coordinate, err := service.ReadRowActionCoordinate(ctx, scope, RowActionCoordinateQuery{
		ImportRunID: runID, StagedRowID: integrationRow,
	})
	if err != nil {
		t.Fatal(err)
	}
	if coordinate.DecisionID == "" || coordinate.DecisionID == integrationRow ||
		coordinate.ImportRunID != runID || coordinate.StagedRowID != integrationRow ||
		coordinate.RunVersion != decided.RunVersion || coordinate.DecisionVersion != decided.RowVersion {
		t.Fatalf("row action coordinate = %#v, decision result = %#v", coordinate, decided)
	}
	resolved, err := service.ResolveScopedDecisionCoordinate(ctx, scope, coordinate.DecisionID)
	if err != nil {
		t.Fatal(err)
	}
	if resolved != (ScopedDecisionCoordinate{
		DecisionID: coordinate.DecisionID, ImportRunID: runID, StagedRowID: integrationRow,
	}) {
		t.Fatalf("mutation resolver coordinate = %#v", resolved)
	}

	wrongScope := scope
	wrongScope.StoreID = "25100000-0000-4000-8000-000000000099"
	_, err = service.ReadRowActionCoordinate(ctx, wrongScope, RowActionCoordinateQuery{
		ImportRunID: runID, StagedRowID: integrationRow,
	})
	if !errors.Is(err, ErrImportRunNotFound) || strings.Contains(err.Error(), runID) {
		t.Fatalf("wrong-scope row coordinate error = %v, want concealed not found", err)
	}
	_, err = service.ReadRowActionCoordinate(ctx, scope, RowActionCoordinateQuery{
		ImportRunID: runID, StagedRowID: "25100000-0000-4000-8000-000000000099",
	})
	if !errors.Is(err, ErrImportRunNotFound) || strings.Contains(err.Error(), runID) {
		t.Fatalf("missing-row coordinate error = %v, want concealed not found", err)
	}
}
