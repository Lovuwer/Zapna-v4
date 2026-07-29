//go:build integration

package uploads

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/testsupport/integrationdb"
	"github.com/zapna/core/internal/testsupport/uploadfixture"
)

func TestV2029UploadReadinessPostgresUsesScopedSafeProjectionsAndAudit(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	readyAt := time.Now().UTC().Truncate(time.Microsecond)
	if err := enableReadinessIntegrationGuards(ctx, pool, fixture); err != nil {
		t.Fatalf("enable readiness guards: %v", err)
	}
	stockID := seedReadyUpload(t, ctx, pool, fixture, KindStockSheet, readyAt)
	imageID := seedReadyUpload(t, ctx, pool, fixture, KindProductImage, readyAt.Add(time.Second))
	service := NewUploadReadinessService(NewPostgresUploadStore(pool), time.Now)
	request := UploadRequestContext{
		Scope: fixture.scope, ActorType: "service", ActorID: fixture.actorID, RequestID: uuid.NewString(), TraceID: "trace-safe",
	}

	stock, err := service.ReadyForParse(ctx, request, stockID)
	if err != nil {
		t.Fatalf("ReadyForParse: %v", err)
	}
	if stock.UploadID != stockID || stock.Kind != KindStockSheet || stock.State != StateReady || stock.ReadyAt != readyAt ||
		stock.Scope != fixture.scope || stock.DetectedContentType != MIMETextCSV || stock.FinalSizeBytes != 128 || len(stock.ContentSHA256) != 64 {
		t.Fatalf("stock readiness = %#v", stock)
	}

	request.RequestID = uuid.NewString()
	image, err := service.ReadyImage(ctx, request, imageID)
	if err != nil {
		t.Fatalf("ReadyImage: %v", err)
	}
	if image.UploadID != imageID || image.Scope != fixture.scope || image.ReadyAt != readyAt.Add(time.Second) || len(image.Variants) != 3 {
		t.Fatalf("image readiness = %#v", image)
	}
	for index, name := range []VariantName{VariantThumbnail, VariantListing, VariantDetail} {
		if image.Variants[index].Name != name || !strings.HasPrefix(image.Variants[index].SafePublicRef, "/variants/") {
			t.Fatalf("variant[%d] = %#v", index, image.Variants[index])
		}
	}

	wrongScope := request
	wrongScope.Scope.OutletID = uuid.NewString()
	if _, err := service.ReadyForParse(ctx, wrongScope, stockID); !errors.Is(err, ErrUploadNotFound) {
		t.Fatalf("wrong-scope readiness error = %v", err)
	}

	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		var parseAudits, imageAudits int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM api_audit_log WHERE target_id = $1 AND action = 'upload.ready_for_parse.read'`, stockID).Scan(&parseAudits); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM api_audit_log WHERE target_id = $1 AND action = 'upload.ready_image.read'`, imageID).Scan(&imageAudits); err != nil {
			return err
		}
		if parseAudits != 1 || imageAudits != 1 {
			return fmt.Errorf("readiness audits = %d/%d, want 1/1", parseAudits, imageAudits)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("verify readiness audit: %v", err)
	}
	var registered int
	if err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM api_route_version route
		JOIN api_namespace_registry namespace ON namespace.namespace_id = route.namespace_id
		WHERE route.method = 'GET' AND route.auth_class = 'service' AND namespace.path_prefix = '/v1/internal'
		  AND route.route_pattern IN (
		    '/v1/internal/uploads/{upload_id}/ready-for-parse',
		    '/v1/internal/uploads/{upload_id}/ready-image'
		  )
	`).Scan(&registered); err != nil || registered != 2 {
		t.Fatalf("readiness route registry count = %d, %v", registered, err)
	}
}

func TestFreshProduceReadinessPostgres(t *testing.T) {
	ctx := context.Background()
	pool, cleanup, err := integrationdb.OpenMigratedHead(ctx, filepath.Join("..", "..", "migrations"), "v2029_fresh_readiness")
	if err != nil {
		t.Fatalf("open fresh-produce readiness database: %v", err)
	}
	t.Cleanup(func() {
		cleanupContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := cleanup(cleanupContext); err != nil {
			t.Errorf("clean fresh-produce readiness database: %v", err)
		}
	})
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	readyAt := time.Now().UTC().Truncate(time.Microsecond)
	if err := enableReadinessIntegrationGuards(ctx, pool, fixture); err != nil {
		t.Fatalf("enable readiness guards: %v", err)
	}
	uploadID := seedReadyUpload(t, ctx, pool, fixture, KindFreshProduceSheet, readyAt)
	service := NewUploadReadinessService(NewPostgresUploadStore(pool), time.Now)
	request := UploadRequestContext{
		Scope: fixture.scope, ActorType: "service", ActorID: fixture.actorID,
		RequestID: uuid.NewString(), TraceID: "trace-fresh-produce",
	}

	ready, err := service.ReadyForParse(ctx, request, uploadID)
	if err != nil {
		t.Fatalf("fresh-produce ReadyForParse: %v", err)
	}
	if ready.UploadID != uploadID || ready.Kind != KindFreshProduceSheet || ready.State != StateReady ||
		ready.Scope != fixture.scope || ready.ReadyAt != readyAt {
		t.Fatalf("fresh-produce readiness = %#v", ready)
	}

	request.Scope.OutletID = uuid.NewString()
	request.RequestID = uuid.NewString()
	if _, err := service.ReadyForParse(ctx, request, uploadID); !errors.Is(err, ErrUploadNotFound) {
		t.Fatalf("wrong-scope fresh-produce readiness error = %v", err)
	}
}

func TestV2029UploadReadinessUpgradeAddsReadyAtToExistingSafeView(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	readyAt := time.Now().UTC().Truncate(time.Microsecond)
	if err := enableReadinessIntegrationGuards(ctx, pool, fixture); err != nil {
		t.Fatalf("enable readiness guards: %v", err)
	}
	stockID := seedReadyUpload(t, ctx, pool, fixture, KindStockSheet, readyAt)
	imageID := seedReadyUpload(t, ctx, pool, fixture, KindProductImage, readyAt.Add(time.Second))

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin upgrade simulation: %v", err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx) })
	if _, err := tx.Exec(ctx, `
		DROP VIEW v2029_upload_safe_metadata;
		CREATE VIEW v2029_upload_safe_metadata
		WITH (security_barrier = true, security_invoker = true)
		AS
		SELECT upload_id, tenant_id, store_id, outlet_id, kind, state,
		  original_filename, declared_content_type, detected_content_type,
		  final_size_bytes, content_sha256, scan_state, processing_state,
		  uploaded_by_actor_id, created_at, updated_at
		FROM upload_object
		WHERE state <> 'deleted'
		  AND deleted_at IS NULL;
	`); err != nil {
		t.Fatalf("install pre-Plan06 safe view: %v", err)
	}
	migration, err := os.ReadFile(filepath.Join("..", "..", "migrations", "202607100032_v2_029_internal_route_registry.sql"))
	if err != nil {
		t.Fatalf("read readiness upgrade migration: %v", err)
	}
	upgradeSQL, _, found := strings.Cut(string(migration), "INSERT INTO api_route_version")
	if !found {
		t.Fatal("readiness upgrade migration is missing its route registry boundary")
	}
	upgradeSQL = strings.Replace(upgradeSQL, "-- +goose Up", "", 1)
	if _, err := tx.Exec(ctx, upgradeSQL); err != nil {
		t.Fatalf("apply readiness safe-view upgrade: %v", err)
	}

	service := NewUploadReadinessService(NewPostgresUploadStore(tx), time.Now)
	request := UploadRequestContext{
		Scope: fixture.scope, ActorType: "service", ActorID: "service:v2-033-parser",
		RequestID: uuid.NewString(), TraceID: "trace-upgrade",
	}
	if _, err := service.ReadyForParse(ctx, request, stockID); err != nil {
		t.Fatalf("ready-for-parse after upgrade: %v", err)
	}
	request.ActorID = "service:v2-025-image"
	request.RequestID = uuid.NewString()
	if _, err := service.ReadyImage(ctx, request, imageID); err != nil {
		t.Fatalf("ready-image after upgrade: %v", err)
	}
}

func enableReadinessIntegrationGuards(ctx context.Context, pool coredb.Beginner, fixture uploadIntegrationFixture) error {
	return coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		queries := coredb.NewV2029Queries(tx)
		for _, key := range []GuardKey{GuardFreshProduceSheetEnabled, GuardProductImageEnabled, GuardPublicVariantsEnabled} {
			if _, err := queries.UpsertV2029UploadGuardPolicy(ctx, coredb.UpsertV2029UploadGuardPolicyParams{
				TenantID: fixture.scope.TenantID, StoreID: fixture.scope.StoreID, OutletID: fixture.scope.OutletID,
				GuardKey: string(key), Enabled: true, UpdatedByActorID: fixture.actorID, UpdatedAt: time.Now().UTC(),
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func seedReadyUpload(t *testing.T, ctx context.Context, pool coredb.Beginner, fixture uploadIntegrationFixture, kind UploadKind, readyAt time.Time) string {
	t.Helper()
	uploadID := uuid.NewString()
	command := uploadIntegrationCreateCommand(fixture, "ready-"+string(kind)+"-"+uuid.NewString(), uuid.NewString())
	command.Creation.Kind = kind
	if kind == KindProductImage {
		command.Creation.OriginalFilename = "product.jpg"
		command.Creation.ContentType = MIMEImageJPEG
	}
	creator := NewUploadService(UploadServiceConfig{
		Transactions: NewPostgresUploadStore(pool),
		Storage:      &postgresIntegrationStorage{keyring: mustUploadIntegrationKeyring(t, "ready", 0x71)},
		NewUploadID:  func() string { return uploadID },
	})
	if _, err := creator.Create(ctx, command); err != nil {
		t.Fatalf("create ready %s fixture: %v", kind, err)
	}
	digest := sha256.Sum256([]byte("ready:" + uploadID))
	var imageFixture uploadfixture.ProductImage
	if kind == KindProductImage {
		var fixtureErr error
		imageFixture, fixtureErr = uploadfixture.NewReadyProductImage(uploadID, readyAt)
		if fixtureErr != nil {
			t.Fatalf("build ready product-image fixture: %v", fixtureErr)
		}
		copy(digest[:], imageFixture.ContentSHA256)
	}
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		detectedType := MIMETextCSV
		if kind == KindProductImage {
			detectedType = imageFixture.DetectedContentType
		}
		if _, err := tx.Exec(ctx, `
			UPDATE upload_object
			SET state = 'ready', scan_state = 'clean', processing_state = 'complete',
			    detected_content_type = $2, final_size_bytes = $5, content_sha256 = $3,
			    finalized_at = $4, ready_at = $4, updated_at = $4
			WHERE upload_id = $1::uuid
		`, uploadID, detectedType, digest[:], readyAt, func() int64 {
			if kind == KindProductImage {
				return imageFixture.FinalSizeBytes
			}
			return 128
		}()); err != nil {
			return err
		}
		if kind != KindProductImage {
			return nil
		}
		for _, variant := range imageFixture.Variants {
			if _, err := tx.Exec(ctx, `
				INSERT INTO product_image_variant (
				  tenant_id, store_id, outlet_id, variant_id, parent_upload_id, parent_kind,
				  variant_name, content_sha256, width_pixels, height_pixels, public_reference, created_at
				) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, 'product_image', $6, $7, $8, $9, $10, $11)
			`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, variant.VariantID, uploadID,
				variant.Name, variant.ContentSHA256, variant.Width, variant.Height, variant.SafePublicRef, readyAt); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seed ready %s fixture: %v", kind, err)
	}
	return uploadID
}
