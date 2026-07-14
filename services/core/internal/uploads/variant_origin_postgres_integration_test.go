//go:build integration

package uploads

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	coredb "github.com/zapna/core/internal/db"
)

func TestVariantOriginPostgresUsesFixedScopeForcedRLSAndClearsPooledContext(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	assertVariantOriginIntegrationRoleCannotBypassRLS(t, ctx, pool)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	body := []byte("postgres-verified-image")
	candidate := seedVariantOriginIntegrationCandidate(t, ctx, pool, fixture, body)
	assertVariantOriginUsesOpaqueReferenceIndex(t, ctx, pool, fixture, candidate.OpaqueReference)
	storage := &variantOriginStorageStub{object: processedVariantObject{
		ContentType: MIMEImagePNG, ContentLength: int64(len(body)), SHA256: candidate.SHA256,
		ETag: `"postgres-etag"`, Body: &variantOriginProviderBody{Reader: bytes.NewReader(body)},
	}}
	service, err := NewVariantOriginService(VariantOriginServiceConfig{
		Store: NewPostgresUploadStore(pool), Storage: storage, Scope: fixture.scope,
		ActorID: VariantOriginActorID, SpoolDirectory: t.TempDir(), Now: time.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.Open(ctx, VariantOriginRequest{OpaqueRef: candidate.OpaqueReference, RequestID: uuid.NewString()})
	if err != nil {
		t.Fatalf("open fixed-scope origin: %v", err)
	}
	got, err := io.ReadAll(result.Body)
	if err != nil || !bytes.Equal(got, body) {
		t.Fatalf("read origin body=%q error=%v", got, err)
	}
	if err := result.Body.Close(); err != nil {
		t.Fatalf("close origin body: %v", err)
	}

	var auditCount int
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM api_audit_log WHERE action = 'upload.variant_origin.read'`).Scan(&auditCount)
	})
	if err != nil || auditCount != 1 {
		t.Fatalf("origin audit count=%d error=%v", auditCount, err)
	}

	wrongScope := fixture.scope
	wrongScope.OutletID = uuid.NewString()
	wrongScopeService, err := NewVariantOriginService(VariantOriginServiceConfig{
		Store: NewPostgresUploadStore(pool), Storage: &variantOriginStorageStub{}, Scope: wrongScope,
		ActorID: VariantOriginActorID, SpoolDirectory: t.TempDir(), Now: time.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result, err := wrongScopeService.Open(ctx, VariantOriginRequest{OpaqueRef: candidate.OpaqueReference, RequestID: uuid.NewString()}); !errors.Is(err, ErrVariantOriginDenied) || result.Body != nil {
		t.Fatalf("wrong-scope result=%#v error=%v", result, err)
	}

	queries := coredb.NewV2029Queries(pool)
	params := coredb.ListV2029VariantOriginCandidatesParams{
		TenantID: fixture.scope.TenantID, StoreID: fixture.scope.StoreID,
		OutletID: fixture.scope.OutletID, OpaqueReference: candidate.OpaqueReference,
	}
	for index := 0; index < 8; index++ {
		rows, err := queries.ListV2029VariantOriginCandidates(ctx, params)
		if err != nil || len(rows) != 0 {
			t.Fatalf("missing tenant context iteration=%d rows=%d error=%v", index, len(rows), err)
		}
	}
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: uuid.NewString(), RequestID: uuid.NewString(), ActorID: VariantOriginActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		rows, err := coredb.NewV2029Queries(tx).ListV2029VariantOriginCandidates(ctx, params)
		if err != nil {
			return err
		}
		if len(rows) != 0 {
			t.Fatalf("wrong tenant context exposed %d rows", len(rows))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("wrong tenant context query: %v", err)
	}
}

func assertVariantOriginUsesOpaqueReferenceIndex(
	t *testing.T,
	ctx context.Context,
	database coredb.Beginner,
	fixture uploadIntegrationFixture,
	opaqueReference string,
) {
	t.Helper()
	err := coredb.WithTenant(ctx, database, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: VariantOriginActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, "SET LOCAL enable_seqscan = off"); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			EXPLAIN (COSTS OFF)
			SELECT variant.variant_id
			FROM product_image_variant variant
			WHERE variant.tenant_id = $1::uuid
			  AND variant.store_id = $2::uuid
			  AND variant.outlet_id = $3::uuid
			  AND variant.opaque_reference = $4::char(64)
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, opaqueReference)
		if err != nil {
			return err
		}
		defer rows.Close()
		var plan strings.Builder
		for rows.Next() {
			var line string
			if err := rows.Scan(&line); err != nil {
				return err
			}
			plan.WriteString(line)
			plan.WriteByte('\n')
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if !strings.Contains(plan.String(), "product_image_variant_opaque_reference_unique") {
			t.Fatalf("variant origin plan did not use opaque-reference index:\n%s", plan.String())
		}
		return nil
	})
	if err != nil {
		t.Fatalf("explain variant origin lookup: %v", err)
	}
}

func TestVariantOriginOpaqueReferenceIsDatabaseUnique(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	body := []byte("unique-token-image")
	candidate := seedVariantOriginIntegrationCandidate(t, ctx, pool, fixture, body)
	digest, err := hex.DecodeString(candidate.SHA256)
	if err != nil {
		t.Fatal(err)
	}
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO product_image_variant (
			  tenant_id, store_id, outlet_id, variant_id, parent_upload_id, parent_kind,
			  variant_name, content_sha256, width_pixels, height_pixels, public_reference,
			  storage_reference_envelope, opaque_reference, created_at
			) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, 'product_image',
			  'detail', $6, 10, 10, $7, $8, $9, now())
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, uuid.NewString(), candidate.UploadID,
			digest, "/variants/staging/"+candidate.OpaqueReference, bytes.Repeat([]byte{0x92}, 96), candidate.OpaqueReference)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "product_image_variant_opaque_reference_unique") {
		t.Fatalf("duplicate opaque reference error=%v", err)
	}
}

func seedVariantOriginIntegrationCandidate(
	t *testing.T,
	ctx context.Context,
	pool coredb.Beginner,
	fixture uploadIntegrationFixture,
	body []byte,
) variantOriginCandidate {
	t.Helper()
	digest := sha256.Sum256(body)
	uploadID := uuid.NewString()
	variantID := uuid.NewString()
	tokenDigest := sha256.Sum256([]byte("variant-origin:" + uploadID + ":" + variantID))
	opaqueReference := hex.EncodeToString(tokenDigest[:])
	candidate := variantOriginCandidate{
		Scope: fixture.scope, UploadID: uploadID, Kind: KindProductImage, State: StateReady,
		ScanState: ScanClean, ProcessingState: ProcessingComplete,
		VariantID: variantID, VariantName: VariantListing, SHA256: hex.EncodeToString(digest[:]),
		PublicReference: "/variants/staging/" + opaqueReference, OpaqueReference: opaqueReference,
		SealedStorageReference: bytes.Repeat([]byte{0x91}, 96),
	}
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
			) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, 'product_image', 'ready', 'image.png',
			  'image/png', 'image/png', $5, $6, $7, 'clean', 'complete', $8::uuid, $9, $9, $9, $9)
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, uploadID, len(body), digest[:],
			[]byte("parent-sealed-authority"), fixture.actorID, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO product_image_variant (
			  tenant_id, store_id, outlet_id, variant_id, parent_upload_id, parent_kind,
			  variant_name, content_sha256, width_pixels, height_pixels, public_reference,
			  storage_reference_envelope, opaque_reference, created_at
			) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, 'product_image',
			  $6, $7, 10, 10, $8, $9, $10, $11)
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, variantID, uploadID,
			string(candidate.VariantName), digest[:], candidate.PublicReference, candidate.SealedStorageReference,
			candidate.OpaqueReference, now); err != nil {
			return err
		}
		_, err := coredb.NewV2029Queries(tx).UpsertV2029UploadGuardPolicy(ctx, coredb.UpsertV2029UploadGuardPolicyParams{
			TenantID: fixture.scope.TenantID, StoreID: fixture.scope.StoreID, OutletID: fixture.scope.OutletID,
			GuardKey: string(GuardPublicVariantsEnabled), Enabled: true, UpdatedByActorID: fixture.actorID, UpdatedAt: now,
		})
		return err
	})
	if err != nil {
		t.Fatalf("seed variant origin candidate: %v", err)
	}
	return candidate
}

func assertVariantOriginIntegrationRoleCannotBypassRLS(t *testing.T, ctx context.Context, database *pgxpool.Pool) {
	t.Helper()
	var roleName string
	var superuser, bypassRLS bool
	if err := database.QueryRow(ctx, `
		SELECT rolname, rolsuper, rolbypassrls FROM pg_roles WHERE rolname = current_user
	`).Scan(&roleName, &superuser, &bypassRLS); err != nil {
		t.Fatalf("inspect integration role: %v", err)
	}
	if superuser || bypassRLS {
		t.Fatalf("integration role %s has superuser=%t bypassrls=%t", roleName, superuser, bypassRLS)
	}
}
