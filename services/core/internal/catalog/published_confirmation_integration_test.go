//go:build integration

package catalog

import (
	"context"
	"testing"

	coredb "github.com/zapna/core/internal/db"
)

type integrationConfirmationOutcomeSession struct {
	outcome ApplyOutcomeRead
}

func (s integrationConfirmationOutcomeSession) Read(context.Context, ApplyOutcomeReadQuery) (ApplyOutcomeRead, error) {
	return s.outcome, nil
}

func TestPublishedConfirmationPublishedReadIntegration(t *testing.T) {
	ctx := context.Background()
	pool := openCatalogPublishDatabase(t, ctx)
	request, scope := catalogPublishPostgresFixture()
	seedCatalogPublishPostgresFixture(t, ctx, pool, request, scope)
	seedCatalogIdentityIntegrationRows(t, ctx, pool, request, scope)

	if err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: scope.TenantID, RequestID: scope.RequestID, ActorID: scope.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		// Structural lineage must count rows even when image readiness is pending.
		if _, err := tx.Exec(ctx, `
			UPDATE listing
			SET status = 'published', primary_image_state = 'pending', is_orderable = false
			WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid
		`, scope.TenantID, scope.StoreID, scope.OutletID); err != nil {
			return err
		}

		outcome := confirmedConfirmationOutcome()
		outcome.ImportRunID = request.SourceImportRunID
		outcome.ReceiptCounts.PublishedListings = 1
		outcome.ReceiptCounts.PublishedStock = 1
		binder := func(context.Context, coredb.Tx, PublishedReadScope) (PublishedConfirmationApplyOutcomeReadSession, error) {
			return integrationConfirmationOutcomeSession{outcome: outcome}, nil
		}
		readScope := PublishedReadScope{
			TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID,
			RequestID: scope.RequestID, ActorID: scope.ActorID,
		}
		beforeListings, beforeStock := 0, 0
		if err := tx.QueryRow(ctx, `
			SELECT
			  (SELECT count(*) FROM listing WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid),
			  (SELECT count(*) FROM stock_snapshot WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid)
		`, scope.TenantID, scope.StoreID, scope.OutletID).Scan(&beforeListings, &beforeStock); err != nil {
			return err
		}
		session, err := BindPublishedConfirmationRead(ctx, tx, readScope, binder, enabledPublishedConfirmationGuards())
		if err != nil {
			return err
		}
		first, err := session.Read(ctx, ApplyOutcomeReadQuery{ImportRunID: request.SourceImportRunID})
		if err != nil {
			return err
		}
		second, err := session.Read(ctx, ApplyOutcomeReadQuery{ImportRunID: request.SourceImportRunID})
		if err != nil {
			return err
		}
		if first.ConfirmationState != ConfirmationStateConfirmed || first.ProjectionState != ProjectionStateCurrent ||
			first.Counts == nil || first.Counts.ObservedCurrentListings == nil || *first.Counts.ObservedCurrentListings != 1 ||
			first.Counts.ObservedCurrentStock == nil || *first.Counts.ObservedCurrentStock != 1 || first.Version != second.Version {
			t.Fatalf("confirmation first=%#v second=%#v", first, second)
		}
		afterListings, afterStock := 0, 0
		if err := tx.QueryRow(ctx, `
			SELECT
			  (SELECT count(*) FROM listing WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid),
			  (SELECT count(*) FROM stock_snapshot WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid)
		`, scope.TenantID, scope.StoreID, scope.OutletID).Scan(&afterListings, &afterStock); err != nil {
			return err
		}
		if beforeListings != afterListings || beforeStock != afterStock {
			t.Fatalf("read mutated structural rows before=%d/%d after=%d/%d", beforeListings, beforeStock, afterListings, afterStock)
		}

		queries := coredb.NewV2024Queries(tx)
		wrongStore, err := queries.CountPublishedSourceLineage(ctx, coredb.CountPublishedSourceLineageParams{
			TenantID: scope.TenantID, StoreID: "dddddddd-dddd-4ddd-8ddd-dddddddddddd", OutletID: scope.OutletID,
			SourceImportRunID: request.SourceImportRunID,
		})
		if err != nil || wrongStore.ListingCount != 0 || wrongStore.StockCount != 0 {
			t.Fatalf("wrong-store lineage=%#v err=%v", wrongStore, err)
		}
		wrongTenant, err := queries.CountPublishedSourceLineage(ctx, coredb.CountPublishedSourceLineageParams{
			TenantID: "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee", StoreID: scope.StoreID, OutletID: scope.OutletID,
			SourceImportRunID: request.SourceImportRunID,
		})
		if err != nil || wrongTenant.ListingCount != 0 || wrongTenant.StockCount != 0 {
			t.Fatalf("wrong-tenant lineage=%#v err=%v", wrongTenant, err)
		}
		return nil
	}); err != nil {
		t.Fatalf("published confirmation transaction: %v", err)
	}
}
