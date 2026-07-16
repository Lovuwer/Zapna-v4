//go:build integration

package uploads

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"github.com/google/uuid"
	coredb "github.com/zapna/core/internal/db"
)

func TestV2029VariantActivationPostgresBatchRollbackAndResume(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	uploadID := uuid.NewString()
	digests := [][sha256.Size]byte{sha256.Sum256([]byte("legacy-variant-one")), sha256.Sum256([]byte("legacy-variant-two"))}
	seedLegacyVariantActivationRows(t, ctx, pool, fixture, uploadID, digests)

	service, err := NewVariantActivationService(VariantActivationServiceConfig{
		Store: NewPostgresUploadStore(pool), Storage: &memoryVariantActivationStorage{failAtCall: 2},
		Scope: fixture.scope, ActorID: VariantActivationActorID, ImageWorkersStopped: true, BatchSize: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if report, err := service.Activate(ctx, uuid.NewString()); err == nil || report.Activated != 0 {
		t.Fatalf("failed batch report=%+v error=%v", report, err)
	}
	assertVariantActivationAuthorityCount(t, ctx, pool, fixture, 0, 2)

	service, err = NewVariantActivationService(VariantActivationServiceConfig{
		Store: NewPostgresUploadStore(pool), Storage: &memoryVariantActivationStorage{},
		Scope: fixture.scope, ActorID: VariantActivationActorID, ImageWorkersStopped: true, BatchSize: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	report, err := service.Activate(ctx, uuid.NewString())
	if err != nil || !report.Complete || report.Activated != 2 || report.Remaining != 0 {
		t.Fatalf("resumed report=%+v error=%v", report, err)
	}
	assertVariantActivationAuthorityCount(t, ctx, pool, fixture, 2, 0)

	report, err = service.Activate(ctx, uuid.NewString())
	if err != nil || !report.Complete || report.Activated != 0 || report.Remaining != 0 {
		t.Fatalf("idempotent report=%+v error=%v", report, err)
	}
}

func seedLegacyVariantActivationRows(
	t *testing.T,
	ctx context.Context,
	pool coredb.Beginner,
	fixture uploadIntegrationFixture,
	uploadID string,
	digests [][sha256.Size]byte,
) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		now := time.Now().UTC().Truncate(time.Microsecond)
		if _, err := tx.Exec(ctx, `
			INSERT INTO upload_object (
			  tenant_id, store_id, outlet_id, upload_id, kind, state, original_filename,
			  declared_content_type, detected_content_type, final_size_bytes, content_sha256,
			  storage_reference_envelope, scan_state, processing_state, uploaded_by_actor_id,
			  finalized_at, ready_at, created_at, updated_at
			) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, 'product_image', 'ready', 'legacy.png',
			  'image/png', 'image/png', 3, $5, $6, 'clean', 'complete', $7::uuid, $8, $8, $8, $8)
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, uploadID, digests[0][:], []byte("legacy-upload-authority"), fixture.actorID, now); err != nil {
			return err
		}
		for index, digest := range digests {
			name := []VariantName{VariantThumbnail, VariantListing}[index]
			context := storageReferenceContext{Scope: fixture.scope, UploadID: uploadID, Kind: KindProductImage, Phase: storageReferenceFinalized}
			objectKey, err := processedVariantObjectKey("variants", context, processedVariantWrite{Name: name, SHA256: hex.EncodeToString(digest[:])})
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO product_image_variant (
				  tenant_id, store_id, outlet_id, variant_id, parent_upload_id, parent_kind,
				  variant_name, content_sha256, width_pixels, height_pixels, public_reference, created_at
				) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, 'product_image', $6, $7, 10, 10, $8, $9)
			`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, uuid.NewString(), uploadID,
				string(name), digest[:], "/"+objectKey, now); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seed legacy activation rows: %v", err)
	}
}

func assertVariantActivationAuthorityCount(t *testing.T, ctx context.Context, pool coredb.Beginner, fixture uploadIntegrationFixture, active, pending int) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		var observedActive, observedPending int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FILTER (WHERE opaque_reference IS NOT NULL AND storage_reference_envelope IS NOT NULL),
			       count(*) FILTER (WHERE opaque_reference IS NULL OR storage_reference_envelope IS NULL)
			FROM product_image_variant
			WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID).Scan(&observedActive, &observedPending); err != nil {
			return err
		}
		if observedActive != active || observedPending != pending {
			t.Fatalf("authority counts active/pending=%d/%d want=%d/%d", observedActive, observedPending, active, pending)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
