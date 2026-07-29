package catalog

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestCatalogPublishPostgresAdapterAppliesThroughModuleInterface(t *testing.T) {
	ctx := context.Background()
	pool := openCatalogPublishDatabase(t, ctx)

	request, scope := catalogPublishPostgresFixture()
	seedCatalogPublishPostgresFixture(t, ctx, pool, request, scope)

	baseDataSource := NewPublishApplyPostgresDataSource(pool)
	approvalStore, ok := baseDataSource.(PublishApprovalEvidenceStore)
	if !ok {
		t.Fatal("Postgres publish adapter must expose stored approval evidence")
	}
	dataSource := catalogPublishCompatibilityFixtureDataSource{PublishApplyDataSource: baseDataSource}
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: dataSource,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver: func(*http.Request) (PublishApplyScope, error) {
			return scope, nil
		},
		ApprovalVerifier: NewStoredPublishApprovalVerifier(approvalStore),
		AuditWriter:      audit.NewPostgresWriter(pool),
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return uuid.NewString() },
	})

	response := serveCatalogPublish(t, handler, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("publish status = %d, want 202: %s", response.Code, response.Body.String())
	}

	tenant := coredb.TenantContext{
		TenantID:  scope.TenantID,
		RequestID: scope.RequestID,
		ActorID:   scope.ActorID,
	}
	if err := coredb.WithTenant(ctx, pool, tenant, func(ctx context.Context, tx coredb.Tx) error {
		var categories, products, listings, stocks, ledgers, audits int
		if err := tx.QueryRow(ctx, `
			SELECT
			  (SELECT count(*) FROM category WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid),
			  (SELECT count(*) FROM product WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid),
			  (SELECT count(*) FROM listing WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid),
			  (SELECT count(*) FROM stock_snapshot WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid),
			  (SELECT count(*) FROM catalog_publish_ledger WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid),
			  (SELECT count(*) FROM api_audit_log WHERE tenant_id = $1::uuid AND action = 'catalog.publish.accepted')
		`, scope.TenantID, scope.StoreID, scope.OutletID).Scan(
			&categories, &products, &listings, &stocks, &ledgers, &audits,
		); err != nil {
			return err
		}
		if categories != 1 || products != 1 || listings != 1 || stocks != 1 || ledgers != 1 || audits != 1 {
			t.Fatalf(
				"published outcomes category=%d product=%d listing=%d stock=%d ledger=%d audit=%d",
				categories, products, listings, stocks, ledgers, audits,
			)
		}
		queries := coredb.NewV2024Queries(tx)
		lookup := coredb.CatalogListingLookupParams{
			TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID,
			ListingID: request.Rows[0].Listing.ListingID,
		}
		publication, err := queries.ReadCatalogListingPublicationState(ctx, lookup)
		if err != nil || publication.ListingStatus != "published" ||
			!publication.ProductStatus.Valid || publication.ProductStatus.String != "published" ||
			!publication.CategoryStatus.Valid || publication.CategoryStatus.String != "active" {
			t.Fatalf("generated publication classification = %+v, err = %v", publication, err)
		}
		checkout, err := queries.ReadCatalogCheckoutClassificationState(ctx, lookup)
		if err != nil || checkout.ListingStatus != "published" || !checkout.IsOrderable ||
			!checkout.ProductStatus.Valid || checkout.ProductStatus.String != "published" ||
			!checkout.CategoryStatus.Valid || checkout.CategoryStatus.String != "active" {
			t.Fatalf("generated checkout classification = %+v, err = %v", checkout, err)
		}
		visibility, err := queries.ReadCatalogListingVisibilityState(ctx, lookup)
		if err != nil || visibility.Listing.ListingID != lookup.ListingID ||
			visibility.Listing.PrimaryImageState != string(PrimaryImageStateReady) {
			t.Fatalf("generated visibility state = %+v, err = %v", visibility, err)
		}
		tenantListingCount, err := queries.CountTenantCatalogListingByID(ctx, coredb.CountTenantCatalogListingByIDParams{
			TenantID: scope.TenantID, ListingID: lookup.ListingID,
		})
		if err != nil || tenantListingCount != 1 {
			t.Fatalf("generated tenant listing count = %d, err = %v", tenantListingCount, err)
		}
		return nil
	}); err != nil {
		t.Fatalf("read published outcomes: %v", err)
	}

	otherTenant := coredb.TenantContext{
		TenantID:  uuid.NewString(),
		RequestID: uuid.NewString(),
		ActorID:   publishActorID,
	}
	if err := coredb.WithTenant(ctx, pool, otherTenant, func(ctx context.Context, tx coredb.Tx) error {
		var visible int
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM listing
			WHERE tenant_id = $1::uuid
			  AND store_id = $2::uuid
			  AND outlet_id = $3::uuid
		`, scope.TenantID, scope.StoreID, scope.OutletID).Scan(&visible); err != nil {
			return err
		}
		if visible != 0 {
			t.Fatalf("wrong tenant can see %d published listings", visible)
		}
		return nil
	}); err != nil {
		t.Fatalf("verify catalog publish tenant isolation: %v", err)
	}
}

func TestCatalogPublishPostgresAdapterRollsBackPartialApply(t *testing.T) {
	ctx := context.Background()
	pool := openCatalogPublishDatabase(t, ctx)

	request, scope := catalogPublishPostgresFixture()
	seedCatalogPublishPostgresFixture(t, ctx, pool, request, scope)
	base := NewPublishApplyPostgresDataSource(pool)
	approvalStore, ok := base.(PublishApprovalEvidenceStore)
	if !ok {
		t.Fatal("Postgres publish adapter must expose stored approval evidence")
	}
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: catalogPublishFailProductDataSource{
			PublishApplyDataSource: catalogPublishCompatibilityFixtureDataSource{PublishApplyDataSource: base},
		},
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver: func(*http.Request) (PublishApplyScope, error) {
			return scope, nil
		},
		ApprovalVerifier: NewStoredPublishApprovalVerifier(approvalStore),
		AuditWriter:      audit.NewPostgresWriter(pool),
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return uuid.NewString() },
	})

	response := serveCatalogPublish(t, handler, request)
	if response.Code == http.StatusAccepted {
		t.Fatalf("partial publish unexpectedly accepted: %s", response.Body.String())
	}

	tenant := coredb.TenantContext{
		TenantID:  scope.TenantID,
		RequestID: scope.RequestID,
		ActorID:   scope.ActorID,
	}
	if err := coredb.WithTenant(ctx, pool, tenant, func(ctx context.Context, tx coredb.Tx) error {
		var categories, products, listings, stocks, repairLedgers, repairAudits int
		if err := tx.QueryRow(ctx, `
			SELECT
			  (SELECT count(*) FROM category WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid),
			  (SELECT count(*) FROM product WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid),
			  (SELECT count(*) FROM listing WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid),
			  (SELECT count(*) FROM stock_snapshot WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid),
			  (SELECT count(*) FROM catalog_publish_ledger WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid AND classification = 'repair_required'),
			  (SELECT count(*) FROM api_audit_log WHERE tenant_id = $1::uuid AND action = 'catalog.publish.repair_required')
		`, scope.TenantID, scope.StoreID, scope.OutletID).Scan(
			&categories, &products, &listings, &stocks, &repairLedgers, &repairAudits,
		); err != nil {
			return err
		}
		if categories != 0 || products != 0 || listings != 0 || stocks != 0 ||
			repairLedgers != 1 || repairAudits != 1 {
			t.Fatalf(
				"rollback outcomes category=%d product=%d listing=%d stock=%d repair_ledger=%d repair_audit=%d",
				categories, products, listings, stocks, repairLedgers, repairAudits,
			)
		}
		return nil
	}); err != nil {
		t.Fatalf("verify catalog publish rollback: %v", err)
	}
}

type catalogPublishFailProductDataSource struct {
	PublishApplyDataSource
}

// catalogPublishCompatibilityFixtureDataSource supplies the explicit
// compatibility facts that the pre-Plan-12 HTTP fixture cannot yet express.
// It is deliberately test-only; production normalization remains owned by the
// later V2-024 runtime checkpoint.
type catalogPublishCompatibilityFixtureDataSource struct {
	PublishApplyDataSource
}

func (s catalogPublishCompatibilityFixtureDataSource) WithTenant(
	ctx context.Context,
	tenant coredb.TenantContext,
	fn func(context.Context, PublishApplyQueries) error,
) error {
	return s.PublishApplyDataSource.WithTenant(ctx, tenant, func(ctx context.Context, queries PublishApplyQueries) error {
		return fn(ctx, catalogPublishCompatibilityFixtureQueries{PublishApplyQueries: queries})
	})
}

type catalogPublishCompatibilityFixtureQueries struct {
	PublishApplyQueries
}

func (q catalogPublishCompatibilityFixtureQueries) UpsertCatalogProduct(
	ctx context.Context,
	arg coredb.UpsertCatalogProductParams,
) (coredb.CatalogProduct, error) {
	arg.CatalogKind = string(CatalogKindPackaged)
	return q.PublishApplyQueries.UpsertCatalogProduct(ctx, arg)
}

func (q catalogPublishCompatibilityFixtureQueries) UpsertCatalogListing(
	ctx context.Context,
	arg coredb.UpsertCatalogListingParams,
) (coredb.CatalogListing, error) {
	arg.PrimaryImageState = string(PrimaryImageStateReady)
	return q.PublishApplyQueries.UpsertCatalogListing(ctx, arg)
}

func (q catalogPublishCompatibilityFixtureQueries) InsertCatalogPublishLedger(
	ctx context.Context,
	arg coredb.InsertCatalogPublishLedgerParams,
) (coredb.CatalogPublishLedger, error) {
	arg.ApprovedRowCount = 1
	return q.PublishApplyQueries.InsertCatalogPublishLedger(ctx, arg)
}

func (s catalogPublishFailProductDataSource) WithTenant(
	ctx context.Context,
	tenant coredb.TenantContext,
	fn func(context.Context, PublishApplyQueries) error,
) error {
	return s.PublishApplyDataSource.WithTenant(ctx, tenant, func(ctx context.Context, queries PublishApplyQueries) error {
		return fn(ctx, catalogPublishFailProductQueries{PublishApplyQueries: queries})
	})
}

type catalogPublishFailProductQueries struct {
	PublishApplyQueries
}

func (q catalogPublishFailProductQueries) UpsertCatalogProduct(
	context.Context,
	coredb.UpsertCatalogProductParams,
) (coredb.CatalogProduct, error) {
	return coredb.CatalogProduct{}, errors.New("forced product upsert failure")
}

func catalogPublishPostgresFixture() (PublishApplyRequest, PublishApplyScope) {
	request := validCatalogPublishRequest()
	request.StoreID = uuid.NewString()
	request.OutletID = uuid.NewString()
	request.SourceImportRunID = uuid.NewString()
	request.ApprovedEvidenceRef = publishApprovalRef
	request.ApprovedByActorID = uuid.NewString()
	request.Rows[0].Category.CategoryID = uuid.NewString()
	request.Rows[0].Product.ProductID = uuid.NewString()
	request.Rows[0].Listing.ListingID = uuid.NewString()
	request.Rows[0].Listing.ProductID = request.Rows[0].Product.ProductID
	request.Rows[0].Listing.CategoryID = request.Rows[0].Category.CategoryID
	request.Rows[0].Stock.StockSnapshotID = uuid.NewString()
	request.Rows[0].Stock.ListingID = request.Rows[0].Listing.ListingID
	request.ApprovedEvidenceHash = publishSafeHash(
		"v2-025:preview:" + request.SourceImportRunID + ":" + request.ApprovedEvidenceRef,
	)
	return request, PublishApplyScope{
		TenantID:  uuid.NewString(),
		StoreID:   request.StoreID,
		OutletID:  request.OutletID,
		RequestID: publishRequestID,
		ActorID:   publishActorID,
	}
}

func seedCatalogPublishPostgresFixture(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	request PublishApplyRequest,
	scope PublishApplyScope,
) {
	t.Helper()
	tenant := coredb.TenantContext{
		TenantID:  scope.TenantID,
		RequestID: scope.RequestID,
		ActorID:   scope.ActorID,
	}
	if err := coredb.WithTenant(ctx, pool, tenant, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO store (tenant_id, store_id, name, status)
			VALUES ($1::uuid, $2::uuid, 'Catalog integration store', 'active')
		`, scope.TenantID, scope.StoreID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO outlet (tenant_id, store_id, outlet_id, name, status)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'Catalog integration outlet', 'active')
		`, scope.TenantID, scope.StoreID, scope.OutletID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO catalog_publish_approval_evidence (
			  tenant_id, store_id, outlet_id, source_import_run_id,
			  approved_evidence_ref, approved_evidence_hash, approved_rows_hash,
			  approved_by_actor_id, approved_at, approved_row_count, state
			) VALUES (
			  $1::uuid, $2::uuid, $3::uuid, $4::uuid,
			  $5, $6, $7, $8, $9, $10, 'approved'
			)
		`,
			scope.TenantID,
			scope.StoreID,
			scope.OutletID,
			request.SourceImportRunID,
			request.ApprovedEvidenceRef,
			request.ApprovedEvidenceHash,
			ComputePublishApprovedRowsHash(request.Rows),
			request.ApprovedByActorID,
			request.ApprovedAt,
			len(request.Rows),
		)
		return err
	}); err != nil {
		t.Fatalf("seed catalog publish fixture: %v", err)
	}
}

func openCatalogPublishDatabase(t *testing.T, ctx context.Context) *pgxpool.Pool {
	t.Helper()
	pool, cleanup, err := integrationdb.OpenMigratedHead(ctx, filepath.Join("..", "..", "migrations"), "catalog-publish")
	if err != nil {
		t.Fatalf("allocate catalog publish database: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean catalog publish database: %v", err)
		}
	})
	return pool
}
