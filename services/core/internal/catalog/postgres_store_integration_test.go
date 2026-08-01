package catalog

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/testsupport/integrationdb"
	"github.com/zapna/core/internal/testsupport/uploadfixture"
)

func TestCatalogImageReadinessPublishPostgresAdapterAppliesThroughModuleInterface(t *testing.T) {
	ctx := context.Background()
	pool := openCatalogPublishDatabase(t, ctx)

	request, scope := catalogPublishPostgresFixture()
	seedCatalogPublishPostgresFixture(t, ctx, pool, request, scope)
	assertCatalogPublishImageReady(t, ctx, pool, request, scope)

	storedResponses := idempotency.NewPostgresStore(pool)
	baseDataSource := NewPublishApplyPostgresDataSource(pool, PublishApplyPostgresRuntime{
		ImageReadinessResolver:  V2029TransactionalImageReadinessResolver{},
		StoredResponseCompleter: storedResponses,
		StoredResponseVerifier:  storedResponses,
	})
	approvalStore, ok := baseDataSource.(PublishApprovalEvidenceStore)
	if !ok {
		t.Fatal("Postgres publish adapter must expose stored approval evidence")
	}
	var applyErr error
	dataSource := catalogPublishCompatibilityFixtureDataSource{
		PublishApplyDataSource: baseDataSource,
		lastErr:                &applyErr,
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

	response := serveCatalogPublishPostgres(t, handler, request, scope, storedResponses)
	if response.Code != http.StatusAccepted {
		t.Fatalf("publish status = %d, want 202: %s; apply error: %v", response.Code, response.Body.String(), applyErr)
	}
	replay, err := storedResponses.LoadStoredReplay(
		ctx,
		scope.TenantID,
		"catalog.publish.apply.v1",
		publishReplayToken,
		request.ApprovedEvidenceHash,
	)
	if err != nil || replay.State != idempotency.StateCompleted ||
		replay.ResponseStatus != http.StatusAccepted ||
		!bytes.Equal(replay.ResponseBody, response.Body.Bytes()) {
		t.Fatalf("stored publish replay = %#v, err = %v", replay, err)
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
		var (
			productCatalogKind       string
			productImageUploadID     string
			listingPrimaryImageState string
			listingOrderable         bool
			listingProductID         string
			listingCategoryID        string
		)
		if err := tx.QueryRow(ctx, `
			SELECT
			  p.catalog_kind,
			  p.image_upload_id::text,
			  l.primary_image_state,
			  l.is_orderable,
			  l.product_id::text,
			  l.category_id::text
			FROM listing l
			JOIN product p
			  ON p.tenant_id = l.tenant_id
			  AND p.store_id = l.store_id
			  AND p.outlet_id = l.outlet_id
			  AND p.product_id = l.product_id
			WHERE l.tenant_id = $1::uuid
			  AND l.store_id = $2::uuid
			  AND l.outlet_id = $3::uuid
			  AND l.listing_id = $4::uuid
		`, scope.TenantID, scope.StoreID, scope.OutletID, request.Rows[0].Listing.ListingID).Scan(
			&productCatalogKind,
			&productImageUploadID,
			&listingPrimaryImageState,
			&listingOrderable,
			&listingProductID,
			&listingCategoryID,
		); err != nil {
			return err
		}
		if productCatalogKind != string(request.Rows[0].Compatibility.CatalogKind) ||
			productImageUploadID != request.Rows[0].Product.ImageUploadID ||
			listingPrimaryImageState != string(request.Rows[0].Compatibility.PrimaryImageState) ||
			!listingOrderable ||
			listingProductID != request.Rows[0].Product.ProductID ||
			listingCategoryID != request.Rows[0].Category.CategoryID {
			t.Fatalf(
				"published product/listing facts kind=%q image=%q image_state=%q orderable=%t product=%q category=%q",
				productCatalogKind,
				productImageUploadID,
				listingPrimaryImageState,
				listingOrderable,
				listingProductID,
				listingCategoryID,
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

	wrongStoreID := uuid.NewString()
	absentListingID := uuid.NewString()
	tenant = coredb.TenantContext{
		TenantID: scope.TenantID, RequestID: scope.RequestID, ActorID: scope.ActorID,
	}
	readSource := NewPublishedReadPostgresDataSource(pool, PublishedReadPostgresRuntime{
		ImageReadinessResolver: V2029TransactionalImageReadinessResolver{},
	})
	if err := readSource.WithTenant(ctx, tenant, func(ctx context.Context, queries PublishedReadQueries) error {
		crossScope, err := queries.ClassifyListingReadMiss(ctx, coredb.GetPublishedListingDetailParams{
			TenantID: scope.TenantID, StoreID: wrongStoreID, OutletID: scope.OutletID,
			ListingID: request.Rows[0].Listing.ListingID,
		})
		if err != nil {
			return err
		}
		absent, err := queries.ClassifyListingReadMiss(ctx, coredb.GetPublishedListingDetailParams{
			TenantID: scope.TenantID, StoreID: wrongStoreID, OutletID: scope.OutletID,
			ListingID: absentListingID,
		})
		if err != nil {
			return err
		}
		if crossScope != ListingReadMissNotFound || crossScope != absent {
			t.Fatalf("live detail cross-scope=%q absent=%q", crossScope, absent)
		}
		return nil
	}); err != nil {
		t.Fatalf("prove live detail miss equivalence: %v", err)
	}
	snapshotSource := NewSnapshotPostgresDataSource(pool, SnapshotPostgresRuntime{
		ImageReadinessResolver: V2029TransactionalImageReadinessResolver{},
	})
	if err := snapshotSource.WithTenant(ctx, tenant, func(ctx context.Context, queries SnapshotQueries) error {
		crossScope, err := queries.ClassifyCheckoutSnapshotMiss(ctx, coredb.ReadCheckoutListingSnapshotParams{
			TenantID: scope.TenantID, StoreID: wrongStoreID, OutletID: scope.OutletID,
			ListingID: request.Rows[0].Listing.ListingID,
		})
		if err != nil {
			return err
		}
		absent, err := queries.ClassifyCheckoutSnapshotMiss(ctx, coredb.ReadCheckoutListingSnapshotParams{
			TenantID: scope.TenantID, StoreID: wrongStoreID, OutletID: scope.OutletID,
			ListingID: absentListingID,
		})
		if err != nil {
			return err
		}
		if crossScope != SnapshotMissNotFound || crossScope != absent {
			t.Fatalf("live snapshot cross-scope=%q absent=%q", crossScope, absent)
		}
		return nil
	}); err != nil {
		t.Fatalf("prove live snapshot miss equivalence: %v", err)
	}
}

func TestCatalogImageReadinessPublishPostgresAdapterRollsBackPartialApplyWithoutRepairAuthority(t *testing.T) {
	ctx := context.Background()
	pool := openCatalogPublishDatabase(t, ctx)

	request, scope := catalogPublishPostgresFixture()
	seedCatalogPublishPostgresFixture(t, ctx, pool, request, scope)
	storedResponses := idempotency.NewPostgresStore(pool)
	base := NewPublishApplyPostgresDataSource(pool, PublishApplyPostgresRuntime{
		ImageReadinessResolver:  V2029TransactionalImageReadinessResolver{},
		StoredResponseCompleter: storedResponses,
		StoredResponseVerifier:  storedResponses,
	})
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

	response := serveCatalogPublishPostgres(t, handler, request, scope, storedResponses)
	if response.Code == http.StatusAccepted {
		t.Fatalf("partial publish unexpectedly accepted: %s", response.Body.String())
	}

	tenant := coredb.TenantContext{
		TenantID:  scope.TenantID,
		RequestID: scope.RequestID,
		ActorID:   scope.ActorID,
	}
	if err := coredb.WithTenant(ctx, pool, tenant, func(ctx context.Context, tx coredb.Tx) error {
		var categories, products, listings, stocks, ledgers, terminalAudits int
		if err := tx.QueryRow(ctx, `
			SELECT
			  (SELECT count(*) FROM category WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid),
			  (SELECT count(*) FROM product WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid),
			  (SELECT count(*) FROM listing WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid),
			  (SELECT count(*) FROM stock_snapshot WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid),
			  (SELECT count(*) FROM catalog_publish_ledger WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid),
			  (SELECT count(*) FROM api_audit_log WHERE tenant_id = $1::uuid AND action IN ('catalog.publish.accepted', 'catalog.publish.repair_required'))
		`, scope.TenantID, scope.StoreID, scope.OutletID).Scan(
			&categories, &products, &listings, &stocks, &ledgers, &terminalAudits,
		); err != nil {
			return err
		}
		if categories != 0 || products != 0 || listings != 0 || stocks != 0 ||
			ledgers != 0 || terminalAudits != 0 {
			t.Fatalf(
				"rollback outcomes category=%d product=%d listing=%d stock=%d ledger=%d terminal_audit=%d",
				categories, products, listings, stocks, ledgers, terminalAudits,
			)
		}
		return nil
	}); err != nil {
		t.Fatalf("verify catalog publish rollback: %v", err)
	}
}

func TestCatalogPublishTransactionPostgresLinksApplyLedgerAndPreservesRollbackAndTenantIsolation(t *testing.T) {
	ctx := context.Background()
	pool := openCatalogPublishDatabase(t, ctx)

	request, scope := catalogPublishPostgresFixture()
	request.IdempotencyKeyHash = publishIdempotencyRef
	seedCatalogPublishPostgresFixture(t, ctx, pool, request, scope)
	applyLedgerID := uuid.NewString()
	seedCatalogApplyLedgerCoordinate(t, ctx, pool, request, scope, applyLedgerID)
	var publishLedgerID string
	tenant := coredb.TenantContext{
		TenantID: scope.TenantID, RequestID: scope.RequestID, ActorID: scope.ActorID,
	}
	err := coredb.WithTenant(ctx, pool, tenant, func(ctx context.Context, tx coredb.Tx) error {
		publisher, err := BindCatalogPublish(ctx, tx, scope, PublishApplyPostgresRuntime{
			ImageReadinessResolver: V2029TransactionalImageReadinessResolver{},
		})
		if err != nil {
			return err
		}
		command := catalogPublishCommandFromLegacy(request)
		command.ApplyLedgerID = applyLedgerID
		prepared, err := publisher.Prepare(ctx, command)
		if err != nil {
			return err
		}
		identityVerification, err := publisher.RecheckFrozenIdentities(ctx, prepared)
		if err != nil {
			return err
		}
		if err := publisher.ApplyCatalog(ctx, prepared, identityVerification); err != nil {
			return err
		}
		inputs, err := publisher.StockRebaseInputs(prepared)
		if err != nil {
			return err
		}
		if len(inputs) != 1 ||
			inputs[0].ExpectedSnapshotVersion != 1 ||
			inputs[0].ExpectedSnapshotState != string(StockStateUnknown) {
			t.Fatalf("live protected stock input = %#v", inputs)
		}
		projectionVerification, err := publisher.applyLegacyStockProjection(ctx, prepared)
		if err != nil {
			return err
		}
		response, err := publisher.Finalize(ctx, prepared, projectionVerification)
		publishLedgerID = response.PublishLedgerID
		if err != nil {
			return err
		}
		return finalizeCatalogApplyLedgerFixture(ctx, tx, scope, applyLedgerID, response)
	})
	if err != nil {
		t.Fatalf("commit linked catalog receipt: %v", err)
	}

	if err := coredb.WithTenant(ctx, pool, tenant, func(ctx context.Context, tx coredb.Tx) error {
		var gotApplyLedgerID string
		if err := tx.QueryRow(ctx, `
			SELECT apply_ledger_id::text
			FROM catalog_publish_ledger
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND publish_ledger_id=$4::uuid
		`, scope.TenantID, scope.StoreID, scope.OutletID, publishLedgerID).Scan(&gotApplyLedgerID); err != nil {
			return err
		}
		if gotApplyLedgerID != applyLedgerID {
			t.Fatalf("linked apply ledger id = %q, want %q", gotApplyLedgerID, applyLedgerID)
		}
		return nil
	}); err != nil {
		t.Fatalf("read linked catalog receipt: %v", err)
	}

	otherTenant := coredb.TenantContext{
		TenantID: uuid.NewString(), RequestID: uuid.NewString(), ActorID: scope.ActorID,
	}
	if err := coredb.WithTenant(ctx, pool, otherTenant, func(ctx context.Context, tx coredb.Tx) error {
		var visible int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM catalog_publish_ledger
			WHERE publish_ledger_id=$1::uuid
		`, publishLedgerID).Scan(&visible); err != nil {
			return err
		}
		if visible != 0 {
			t.Fatalf("cross-tenant catalog receipt visibility = %d, want 0", visible)
		}
		return nil
	}); err != nil {
		t.Fatalf("verify linked receipt tenant isolation: %v", err)
	}

	rollbackRequest, rollbackScope := catalogPublishPostgresFixture()
	rollbackRequest.Rows[0].Product.ImageUploadID = "15151515-1515-4151-8151-151515151515"
	rollbackRequest.IdempotencyKeyHash = publishIdempotencyRef
	seedCatalogPublishPostgresFixture(t, ctx, pool, rollbackRequest, rollbackScope)
	rollbackApplyLedgerID := uuid.NewString()
	seedCatalogApplyLedgerCoordinate(t, ctx, pool, rollbackRequest, rollbackScope, rollbackApplyLedgerID)
	rollbackMarker := errors.New("force linked receipt rollback")
	rollbackTenant := coredb.TenantContext{
		TenantID: rollbackScope.TenantID, RequestID: rollbackScope.RequestID, ActorID: rollbackScope.ActorID,
	}
	err = coredb.WithTenant(ctx, pool, rollbackTenant, func(ctx context.Context, tx coredb.Tx) error {
		publisher, err := BindCatalogPublish(ctx, tx, rollbackScope, PublishApplyPostgresRuntime{
			ImageReadinessResolver: V2029TransactionalImageReadinessResolver{},
		})
		if err != nil {
			return err
		}
		command := catalogPublishCommandFromLegacy(rollbackRequest)
		command.ApplyLedgerID = rollbackApplyLedgerID
		prepared, err := publisher.Prepare(ctx, command)
		if err != nil {
			return err
		}
		identityVerification, err := publisher.RecheckFrozenIdentities(ctx, prepared)
		if err != nil {
			return err
		}
		if err := publisher.ApplyCatalog(ctx, prepared, identityVerification); err != nil {
			return err
		}
		projectionVerification, err := publisher.applyLegacyStockProjection(ctx, prepared)
		if err != nil {
			return err
		}
		response, err := publisher.Finalize(ctx, prepared, projectionVerification)
		if err != nil {
			return err
		}
		if err := finalizeCatalogApplyLedgerFixture(
			ctx,
			tx,
			rollbackScope,
			rollbackApplyLedgerID,
			response,
		); err != nil {
			return err
		}
		return rollbackMarker
	})
	if !errors.Is(err, rollbackMarker) {
		t.Fatalf("linked receipt rollback error = %v, want marker", err)
	}
	if err := coredb.WithTenant(ctx, pool, rollbackTenant, func(ctx context.Context, tx coredb.Tx) error {
		var persisted int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM catalog_publish_ledger
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND apply_ledger_id=$4::uuid
		`, rollbackScope.TenantID, rollbackScope.StoreID, rollbackScope.OutletID, rollbackApplyLedgerID).Scan(&persisted); err != nil {
			return err
		}
		if persisted != 0 {
			t.Fatalf("rolled-back linked receipts = %d, want 0", persisted)
		}
		return nil
	}); err != nil {
		t.Fatalf("verify linked receipt rollback: %v", err)
	}
}

func finalizeCatalogApplyLedgerFixture(
	ctx context.Context,
	tx coredb.Tx,
	scope PublishApplyScope,
	applyLedgerID string,
	response PublishApplyResponse,
) error {
	_, err := tx.Exec(ctx, `
		UPDATE catalog_apply_ledger
		SET apply_state='applied',
		    created_product_count=$1,
		    updated_listing_count=$2,
		    updated_stock_count=$3,
		    stock_rebase_exception_count=0,
		    before_hash=$4,
		    after_hash=$5,
		    applied_at=statement_timestamp(),
		    version=version+1
		WHERE tenant_id=$6::uuid AND store_id=$7::uuid AND outlet_id=$8::uuid
		  AND apply_ledger_id=$9::uuid AND apply_state='pending' AND version=1
	`, response.MutationCounts.Created.Product,
		response.MutationCounts.Updated.Listing+response.MutationCounts.ListingFanoutUpdatedCount(),
		response.MutationCounts.Created.Stock+response.MutationCounts.Updated.Stock,
		response.BeforeHash,
		response.AfterHash,
		scope.TenantID,
		scope.StoreID,
		scope.OutletID,
		applyLedgerID,
	)
	return err
}

func seedCatalogApplyLedgerCoordinate(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	request PublishApplyRequest,
	scope PublishApplyScope,
	applyLedgerID string,
) {
	t.Helper()
	tenant := coredb.TenantContext{
		TenantID: scope.TenantID, RequestID: scope.RequestID, ActorID: scope.ActorID,
	}
	err := coredb.WithTenant(ctx, pool, tenant, func(ctx context.Context, tx coredb.Tx) error {
		uploadID := uuid.NewString()
		parseRunID := uuid.NewString()
		if _, err := tx.Exec(ctx, `
			INSERT INTO upload_object (
			  tenant_id,store_id,outlet_id,upload_id,kind,state,
			  original_filename,declared_content_type,detected_content_type,
			  final_size_bytes,content_sha256,storage_reference_envelope,
			  uploaded_by_actor_id,finalized_at
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,'stock_sheet','finalize_pending',
			  'stock.csv','text/csv','text/csv',128,decode(repeat('a',64),'hex'),
			  decode('01','hex'),$5::uuid,statement_timestamp()
			)
		`, scope.TenantID, scope.StoreID, scope.OutletID, uploadID, request.ApprovedByActorID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO stock_import_parse_run (
			  tenant_id,store_id,outlet_id,parse_run_id,upload_id,upload_sha256,
			  parser_version,state,source_format,started_by_actor_id,version,import_kind
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6,
			  'v2-024-plan14-test','created','csv',$7,1,'stock_sheet'
			)
		`, scope.TenantID, scope.StoreID, scope.OutletID, parseRunID, uploadID,
			"sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			scope.ActorID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO catalog_import_run (
			  tenant_id,store_id,outlet_id,import_run_id,parse_run_id,
			  parse_run_version,stock_mutation_mode,state,version,created_by_actor_id
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,
			  1,'apply_stock','created',1,$6
			)
		`, scope.TenantID, scope.StoreID, scope.OutletID, request.SourceImportRunID,
			parseRunID, scope.ActorID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO catalog_apply_ledger (
			  tenant_id,store_id,outlet_id,apply_ledger_id,import_run_id,
			  import_run_version,apply_state,approved_preview_hash,
			  approved_decision_set_hash,approved_provenance_hash,
			  approved_row_count,source_observed_at_provenance,
			  source_observation_digest,applied_by_actor_id,
			  approved_by_actor_id,attempt_fence_digest,version
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,1,'pending',
			  $6,$7,$8,1,'{}'::jsonb,$9,$10,$11,$12,1
			)
		`, scope.TenantID, scope.StoreID, scope.OutletID, applyLedgerID,
			request.SourceImportRunID, publishSafeHash("catalog-plan14-preview"),
			publishSafeHash("catalog-plan14-decisions"), publishSafeHash("catalog-plan14-provenance"),
			publishSafeHash("catalog-plan14-observation"), scope.ActorID,
			request.ApprovedByActorID, publishSafeHash("catalog-plan14-attempt"))
		return err
	})
	if err != nil {
		t.Fatalf("seed catalog apply ledger coordinate: %v", err)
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
	lastErr *error
}

func (s catalogPublishCompatibilityFixtureDataSource) WithTenant(
	ctx context.Context,
	tenant coredb.TenantContext,
	fn func(context.Context, PublishApplyQueries) error,
) error {
	err := s.PublishApplyDataSource.WithTenant(ctx, tenant, func(ctx context.Context, queries PublishApplyQueries) error {
		return fn(ctx, catalogPublishCompatibilityFixtureQueries{PublishApplyQueries: queries})
	})
	if s.lastErr != nil {
		*s.lastErr = err
	}
	return err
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
	actorDigest := sha256.Sum256([]byte("v2-024-catalog-publish-integration:" + request.ApprovedByActorID))
	if _, err := pool.Exec(ctx, `
		INSERT INTO auth_actor_identity (
		  actor_id, kratos_identity_id_hash, actor_type, status, created_at, updated_at
		) VALUES ($1::uuid, $2::bytea, 'tenant_member', 'active', now(), now())
	`, request.ApprovedByActorID, actorDigest[:]); err != nil {
		t.Fatalf("seed catalog publish actor: %v", err)
	}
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
		if err := seedCatalogPublishReadyImage(ctx, tx, request, scope); err != nil {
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

func seedCatalogPublishReadyImage(
	ctx context.Context,
	tx coredb.Tx,
	request PublishApplyRequest,
	scope PublishApplyScope,
) error {
	readyAt := fixedPublishNow().Add(-time.Minute).UTC()
	image, err := uploadfixture.NewReadyProductImage(request.Rows[0].Product.ImageUploadID, readyAt)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO upload_object (
		  tenant_id, store_id, outlet_id, upload_id, kind, state,
		  original_filename, declared_content_type, detected_content_type,
		  final_size_bytes, content_sha256, storage_reference_envelope,
		  scan_state, processing_state, uploaded_by_actor_id,
		  finalized_at, ready_at, created_at, updated_at
		) VALUES (
		  $1::uuid, $2::uuid, $3::uuid, $4::uuid, 'product_image', 'ready',
		  'catalog-product.jpg', 'image/jpeg', $5, $6, $7, $8,
		  'clean', 'complete', $9::uuid,
		  $10, $10, $10, $10
		)
	`, scope.TenantID, scope.StoreID, scope.OutletID, image.UploadID,
		image.DetectedContentType, image.FinalSizeBytes, image.ContentSHA256,
		[]byte("catalog-integration-sealed-reference"), request.ApprovedByActorID, image.ReadyAt,
	); err != nil {
		return err
	}
	for _, key := range []string{
		"uploads.product_image.enabled",
		"uploads.product_image.public_variants.enabled",
	} {
		if _, err := tx.Exec(ctx, `
			INSERT INTO upload_guard_policy (
			  tenant_id, store_id, outlet_id, guard_key, enabled,
			  updated_by_actor_id, created_at, updated_at
			) VALUES ($1::uuid, $2::uuid, $3::uuid, $4, true, $5::uuid, $6, $6)
		`, scope.TenantID, scope.StoreID, scope.OutletID, key, request.ApprovedByActorID, image.ReadyAt); err != nil {
			return err
		}
	}
	for _, variant := range image.Variants {
		if _, err := tx.Exec(ctx, `
			INSERT INTO product_image_variant (
			  tenant_id, store_id, outlet_id, variant_id, parent_upload_id,
			  parent_kind, variant_name, content_sha256, width_pixels,
			  height_pixels, public_reference, created_at
			) VALUES (
			  $1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid,
			  'product_image', $6, $7, $8, $9, $10, $11
			)
		`, scope.TenantID, scope.StoreID, scope.OutletID, variant.VariantID,
			image.UploadID, variant.Name, variant.ContentSHA256, variant.Width,
			variant.Height, variant.SafePublicRef, image.ReadyAt,
		); err != nil {
			return err
		}
	}
	return nil
}

func assertCatalogPublishImageReady(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	request PublishApplyRequest,
	scope PublishApplyScope,
) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: scope.TenantID, RequestID: scope.RequestID, ActorID: scope.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		readiness, err := (V2029TransactionalImageReadinessResolver{}).Resolve(
			ctx,
			tx,
			CatalogScope{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID},
			request.Rows[0].Product.ImageUploadID,
			ImageReadinessPurposeCatalogPublish,
		)
		if err != nil {
			return err
		}
		if !readiness.Ready || readiness.Reason != ImageReadinessReady {
			return errors.New("catalog publish image readiness was denied")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert live catalog publish image readiness: %v", err)
	}
}

func serveCatalogPublishPostgres(
	t *testing.T,
	handler http.Handler,
	request PublishApplyRequest,
	scope PublishApplyScope,
	store *idempotency.PostgresStore,
) *httptest.ResponseRecorder {
	t.Helper()
	record := idempotency.Record{
		TenantID:    scope.TenantID,
		Scope:       "catalog.publish.apply.v1",
		Key:         publishReplayToken,
		RequestHash: request.ApprovedEvidenceHash,
		ActorType:   "service",
		ActorID:     scope.ActorID,
		RequestID:   scope.RequestID,
		ExpiresAt:   time.Now().UTC().Add(time.Hour),
	}
	begin, err := store.Begin(context.Background(), record)
	if err != nil || begin.Outcome != idempotency.BeginStarted {
		t.Fatalf("begin stored publish response = %#v, err = %v", begin, err)
	}
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal publish request: %v", err)
	}
	httpRequest := httptest.NewRequest(http.MethodPost, "/v1/internal/catalog/publish", bytes.NewReader(body))
	httpRequest.Header.Set(api.RequestIDHeader, scope.RequestID)
	httpRequest.Header.Set(idempotency.Header, publishReplayToken)
	httpRequest = httpRequest.WithContext(idempotency.ContextWithStoredResponseExecution(
		httpRequest.Context(),
		scope.TenantID,
		record.Scope,
		record.Key,
		record.RequestHash,
		record.RequestID,
	))
	httpRequest = httpRequest.WithContext(contextWithPublishApplyCompatibility(httpRequest.Context(), request))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httpRequest)
	return response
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
