package catalog

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
)

func TestCatalogPublishPostgresAdapterAppliesThroughModuleInterface(t *testing.T) {
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("ZAPNA_TEST_DATABASE_URL is not set")
	}
	runCatalogPublishMigrations(t, dsn)

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("open catalog publish database: %v", err)
	}
	t.Cleanup(pool.Close)

	request, scope := catalogPublishPostgresFixture()
	seedCatalogPublishPostgresFixture(t, ctx, pool, request, scope)

	dataSource := NewPublishApplyPostgresDataSource(pool)
	approvalStore, ok := dataSource.(PublishApprovalEvidenceStore)
	if !ok {
		t.Fatal("Postgres publish adapter must expose stored approval evidence")
	}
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
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("ZAPNA_TEST_DATABASE_URL is not set")
	}
	runCatalogPublishMigrations(t, dsn)

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("open catalog publish database: %v", err)
	}
	t.Cleanup(pool.Close)

	request, scope := catalogPublishPostgresFixture()
	seedCatalogPublishPostgresFixture(t, ctx, pool, request, scope)
	base := NewPublishApplyPostgresDataSource(pool)
	approvalStore, ok := base.(PublishApprovalEvidenceStore)
	if !ok {
		t.Fatal("Postgres publish adapter must expose stored approval evidence")
	}
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: catalogPublishFailProductDataSource{
			PublishApplyDataSource: base,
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

func runCatalogPublishMigrations(t *testing.T, dsn string) {
	t.Helper()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open catalog migration database: %v", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("set goose dialect: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), "SELECT pg_advisory_lock(2024, 4)"); err != nil {
		t.Fatalf("lock catalog migrations: %v", err)
	}
	defer func() {
		if _, err := db.ExecContext(context.Background(), "SELECT pg_advisory_unlock(2024, 4)"); err != nil {
			t.Fatalf("unlock catalog migrations: %v", err)
		}
	}()
	if err := goose.Up(db, filepath.Join("..", "..", "migrations")); err != nil {
		t.Fatalf("run catalog migrations: %v", err)
	}
}
