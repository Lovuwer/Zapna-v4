//go:build integration

package catalogimport

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/zapna/core/internal/db"
)

func TestScopedDecisionCoordinateIntegration(t *testing.T) {
	ctx := context.Background()
	pool := catalogImportIntegrationFixture(t, "decision-coordinate-resolver")
	seedCatalogImportParse(t, ctx, pool)
	service := NewService(NewPostgresStore(pool), StaticGuards{
		CreateEnabled: true, ValidateEnabled: true,
	}, allowingRouteAuthorizer{})
	scope := integrationScope(integrationCreator, "decision-coordinate-resolver")
	runID := "25100000-0000-4000-8000-000000000051"
	created, err := service.Create(ctx, scope, CreateCommand{
		ImportRunID: runID, ParseRunID: integrationParse, ParseRunVersion: 4,
		StockMutationMode: StockMutationModeCatalogOnly, IdempotencyKey: "resolver-create",
	})
	if err != nil {
		t.Fatal(err)
	}
	validated, err := service.Validate(ctx, scope, ValidateCommand{
		ImportRunID: runID, ExpectedRunVersion: created.Version,
		IdempotencyKey: "resolver-validate", Input: integrationPreviewInput(),
	})
	if err != nil {
		t.Fatal(err)
	}
	decided, err := service.Decide(ctx, scope, DecisionCommand{
		ImportRunID: runID, StagedRowID: integrationRow,
		ExpectedRunVersion: validated.Version, ExpectedRowVersion: 1,
		Decision: DecisionAccept, IdempotencyKey: "resolver-decision",
	})
	if err != nil {
		t.Fatal(err)
	}
	page, err := service.Preview(ctx, scope, PreviewQuery{ImportRunID: runID, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Rows) != 1 || page.Rows[0].DecisionID == "" {
		t.Fatalf("preview rows = %#v, want one decision", page.Rows)
	}
	coordinate, err := service.ResolveScopedDecisionCoordinate(ctx, scope, page.Rows[0].DecisionID)
	if err != nil {
		t.Fatal(err)
	}
	if coordinate != (ScopedDecisionCoordinate{
		DecisionID: page.Rows[0].DecisionID, ImportRunID: runID, StagedRowID: integrationRow,
	}) {
		t.Fatalf("coordinate = %#v, want canonical decision triple", coordinate)
	}

	wrongScope := scope
	wrongScope.StoreID = "25100000-0000-4000-8000-000000000099"
	_, err = service.ResolveScopedDecisionCoordinate(ctx, wrongScope, page.Rows[0].DecisionID)
	if !errors.Is(err, ErrDecisionCoordinateNotFound) || strings.Contains(err.Error(), page.Rows[0].DecisionID) {
		t.Fatalf("wrong-scope resolve error = %v, want concealed not found", err)
	}

	tamperedID := "25100000-0000-4000-8000-000000000052"
	_, err = service.Decide(ctx, scope, DecisionCommand{
		DecisionID: tamperedID, ImportRunID: runID, StagedRowID: integrationRow,
		ExpectedRunVersion: decided.RunVersion, ExpectedRowVersion: decided.RowVersion,
		Decision: DecisionAccept, IdempotencyKey: "resolver-tampered",
	})
	if !errors.Is(err, ErrDecisionCoordinateCorrupt) {
		t.Fatalf("tampered public ID error = %v, want coordinate corruption", err)
	}
	var reservations int
	if err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID: scope.TenantID, RequestID: scope.RequestID, ActorID: scope.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*) FROM idempotency_record
			WHERE tenant_id=$1::uuid AND scope='catalog_import.decision' AND key=$2
		`, scope.TenantID, "resolver-tampered").Scan(&reservations)
	}); err != nil {
		t.Fatal(err)
	}
	if reservations != 0 {
		t.Fatalf("tampered idempotency reservations = %d, want rollback", reservations)
	}

	if _, err := service.Decide(ctx, scope, DecisionCommand{
		DecisionID: page.Rows[0].DecisionID, ImportRunID: runID, StagedRowID: integrationRow,
		ExpectedRunVersion: decided.RunVersion, ExpectedRowVersion: decided.RowVersion,
		Decision: DecisionAccept, IdempotencyKey: "resolver-tampered",
	}); err != nil {
		t.Fatalf("retry after rolled-back mismatch: %v", err)
	}
}
