//go:build integration

package catalogimport

import (
	"context"
	"testing"
)

func TestCatalogImportActionCoordinatesReadIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "run-action-coordinates")
	seedCatalogImportParse(t, ctx, pool)
	service := NewService(NewPostgresStore(pool), StaticGuards{CreateEnabled: true, ValidateEnabled: true}, allowingRouteAuthorizer{})
	scope := integrationScope(integrationCreator, "run-action-coordinates")
	runID := "25100000-0000-4000-8000-000000000071"
	created, err := service.Create(ctx, scope, CreateCommand{
		ImportRunID: runID, ParseRunID: integrationParse, ParseRunVersion: 4,
		StockMutationMode: StockMutationModeCatalogOnly, IdempotencyKey: "run-coordinate-create",
	})
	if err != nil {
		t.Fatal(err)
	}
	detail, err := service.ReadRun(ctx, scope, ReadRunQuery{ImportRunID: runID})
	if err != nil {
		t.Fatal(err)
	}
	if detail.ImportRunID != runID || detail.State != ImportRunCreated || detail.Version != created.Version || detail.ActionCoordinates != nil {
		t.Fatalf("created run detail = %#v, want no action coordinates", detail)
	}
}
