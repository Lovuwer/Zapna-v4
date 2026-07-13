//go:build integration

package uploads

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	coredb "github.com/zapna/core/internal/db"
)

func TestReadyStockSheetSourcePostgresS3Integration(t *testing.T) {
	endpoint := strings.TrimSpace(os.Getenv("ZAPNA_TEST_S3_ENDPOINT"))
	if endpoint == "" {
		t.Skip("ZAPNA_TEST_S3_ENDPOINT is required")
	}
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	keyring := mustStorageReferenceKeyring(t, storageReferenceKey{ID: "primary", Material: bytes.Repeat([]byte{0x73}, 32)})
	storage, err := NewS3Storage(ctx, S3StorageConfig{
		Region: "ap-south-1", Bucket: strings.TrimSpace(os.Getenv("ZAPNA_TEST_S3_BUCKET")),
		KMSKeyID: strings.TrimSpace(os.Getenv("ZAPNA_TEST_S3_KMS_KEY_ID")), RawPrefix: "raw", VariantPrefix: "variants",
		TransferTTL: 10 * time.Minute, Environment: "test", Endpoint: endpoint,
		AddressingStyle: S3AddressingPath, AllowInsecureTestEndpoint: true,
	}, keyring)
	if err != nil {
		t.Fatalf("NewS3Storage: %v", err)
	}

	body := []byte("sku,stock\nopaque,7\n")
	digest := sha256.Sum256(body)
	uploadID := uuid.NewString()
	pendingContext := storageReferenceContext{Scope: fixture.scope, UploadID: uploadID, Kind: KindStockSheet, Phase: storageReferencePending}
	finalizedContext := pendingContext
	finalizedContext.Phase = storageReferenceFinalized
	sealedPending, err := storage.CreatePendingReference(ctx, pendingContext)
	if err != nil {
		t.Fatalf("CreatePendingReference: %v", err)
	}
	target, err := storage.SignTransferTarget(ctx, pendingContext, sealedPending, uploadTransferConstraints{
		ContentType: MIMETextCSV, SizeBytes: int64(len(body)), SHA256: hex.EncodeToString(digest[:]),
	})
	if err != nil {
		t.Fatalf("SignTransferTarget: %v", err)
	}
	if status := submitPresignedPost(t, target, body); status < 200 || status >= 300 {
		t.Fatalf("presigned POST status = %d", status)
	}
	inspection, err := storage.InspectPending(ctx, pendingContext, sealedPending)
	if err != nil {
		t.Fatalf("InspectPending: %v", err)
	}
	sealedFinalized, err := storage.SealFinalizedReference(pendingContext, finalizedContext, sealedPending, inspection.VersionID)
	if err != nil {
		t.Fatalf("SealFinalizedReference: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := storage.DeleteFinalized(cleanupCtx, finalizedContext, sealedFinalized); err != nil {
			t.Errorf("delete finalized integration object: %v", err)
		}
	})

	readyAt := time.Now().UTC().Truncate(time.Microsecond)
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO upload_object (
			  tenant_id, store_id, outlet_id, upload_id, kind, state,
			  original_filename, declared_content_type, detected_content_type,
			  final_size_bytes, content_sha256, storage_reference_envelope,
			  scan_state, processing_state, uploaded_by_actor_id, work_version,
			  finalized_at, ready_at, created_at, updated_at
			) VALUES (
			  $1::uuid, $2::uuid, $3::uuid, $4::uuid, 'stock_sheet', 'ready',
			  'inventory.csv', 'text/csv', 'text/csv', $5, $6::bytea, $7::bytea,
			  'clean', 'complete', $8::uuid, 1, $9, $9, $9, $9
			)
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, uploadID,
			len(body), digest[:], sealedFinalized, fixture.actorID, readyAt)
		return err
	})
	if err != nil {
		t.Fatalf("insert ready stock-sheet source: %v", err)
	}

	request := UploadRequestContext{
		Scope: fixture.scope, ActorType: "service", ActorID: "service:v2-033-parser",
		RequestID: uuid.NewString(), TraceID: uuid.NewString(),
	}
	result, err := NewReadyStockSheetSourceService(NewPostgresUploadStore(pool), storage, time.Now).Open(ctx, request, uploadID)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	got, err := io.ReadAll(result.Body)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if err := result.Body.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if !bytes.Equal(got, body) || result.Readiness.UploadID != uploadID || result.Readiness.ContentSHA256 != hex.EncodeToString(digest[:]) {
		t.Fatalf("ready source bytes/readiness mismatch: bytes=%q readiness=%#v", got, result.Readiness)
	}

	var auditCount int
	if err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*) FROM api_audit_log
			WHERE target_id = $1 AND action = 'upload.ready_stock_sheet_source.open'
		`, uploadID).Scan(&auditCount)
	}); err != nil {
		t.Fatalf("read source audit: %v", err)
	}
	if auditCount != 1 {
		t.Fatalf("source audit count = %d, want 1", auditCount)
	}
}
