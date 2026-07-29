package db

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	integrationdb "github.com/zapna/core/internal/testsupport/integrationdb"
)

type v2029UploadTestScope struct {
	tenantID     string
	storeID      string
	outletID     string
	otherOutlet  string
	actorID      string
	otherActorID string
	requestID    string
}

func TestV2029VariantStorageMigrationContract(t *testing.T) {
	migration, err := os.ReadFile("../../migrations/202607130001_v2_029_variant_storage_reference.sql")
	if err != nil {
		t.Fatalf("read variant storage migration: %v", err)
	}
	migrationSQL := string(migration)
	for _, required := range []string{
		"ADD COLUMN storage_reference_envelope bytea",
		"ADD COLUMN opaque_reference char(64)",
		"octet_length(storage_reference_envelope) BETWEEN 64 AND 4096",
		"opaque_reference ~ '^[0-9a-f]{64}$'",
		"CREATE UNIQUE INDEX product_image_variant_opaque_reference_unique",
		"WHERE opaque_reference IS NOT NULL",
	} {
		if !strings.Contains(migrationSQL, required) {
			t.Errorf("variant storage migration missing %q", required)
		}
	}

	queries, err := os.ReadFile("queries/v2_029_uploads.sql")
	if err != nil {
		t.Fatalf("read V2-029 queries: %v", err)
	}
	querySQL := string(queries)
	for _, required := range []string{
		"storage_reference_envelopes",
		"opaque_references",
		"ListV2029VariantActivationCandidates",
		"ActivateV2029ProductImageVariantAuthority",
		"CountV2029VariantActivationPending",
		"input.storage_reference_envelope IS NULL",
		"octet_length(input.storage_reference_envelope) NOT BETWEEN 64 AND 4096",
		"input.opaque_reference IS NULL",
		"input.opaque_reference !~ '^[0-9a-f]{64}$'",
		"input.public_reference IS NULL",
		"right(input.public_reference, length(input.opaque_reference) + 1) IS DISTINCT FROM '/' || input.opaque_reference",
	} {
		if !strings.Contains(querySQL, required) {
			t.Errorf("variant storage queries missing %q", required)
		}
	}
	if strings.Contains(querySQL, "-- name: ListV2029ProductImageVariants :many\nSELECT *") {
		t.Error("safe product-image variant query selects internal authority with wildcard")
	}
}

func TestV2029VariantInsertRejectsIncompleteOrNoncanonicalAuthorityAtomically(t *testing.T) {
	ctx, pool := openV2029UploadIntegrationPool(t)
	scope := insertV2029UploadTestScope(t, ctx, pool)
	validOpaque := []string{strings.Repeat("a", 64), strings.Repeat("b", 64), strings.Repeat("c", 64)}

	for _, test := range []struct {
		name   string
		mutate func(*InsertV2029ProductImageVariantSetParams)
	}{
		{name: "null first envelope element", mutate: func(value *InsertV2029ProductImageVariantSetParams) { value.StorageReferenceEnvelopes[0] = nil }},
		{name: "null second envelope element", mutate: func(value *InsertV2029ProductImageVariantSetParams) { value.StorageReferenceEnvelopes[1] = nil }},
		{name: "null third envelope element", mutate: func(value *InsertV2029ProductImageVariantSetParams) { value.StorageReferenceEnvelopes[2] = nil }},
		{name: "short envelope element", mutate: func(value *InsertV2029ProductImageVariantSetParams) {
			value.StorageReferenceEnvelopes[1] = make([]byte, 63)
		}},
		{name: "oversized envelope element", mutate: func(value *InsertV2029ProductImageVariantSetParams) {
			value.StorageReferenceEnvelopes[1] = make([]byte, 4097)
		}},
		{name: "missing opaque element", mutate: func(value *InsertV2029ProductImageVariantSetParams) { value.OpaqueReferences[1] = "" }},
		{name: "uppercase opaque element", mutate: func(value *InsertV2029ProductImageVariantSetParams) {
			value.OpaqueReferences[1] = strings.ToUpper(value.OpaqueReferences[1])
		}},
		{name: "short opaque element", mutate: func(value *InsertV2029ProductImageVariantSetParams) {
			value.OpaqueReferences[1] = strings.Repeat("b", 63)
		}},
		{name: "missing public reference element", mutate: func(value *InsertV2029ProductImageVariantSetParams) { value.PublicReferences[1] = "" }},
		{name: "public reference does not end in opaque element", mutate: func(value *InsertV2029ProductImageVariantSetParams) { value.PublicReferences[1] += "/suffix" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			now := time.Now().UTC().Truncate(time.Microsecond)
			uploadID := v2029TestUUID(t)
			queued := prepareV2029ProcessingQueued(t, ctx, pool, scope, uploadID, "product_image", now)
			leaseOwner := "variant-authority-test"
			claimNow := time.Now().UTC().Truncate(time.Microsecond)
			var claimed V2029UploadObject
			if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
				var err error
				claimed, err = NewV2029Queries(tx).ClaimV2029ProcessingWork(ctx, ClaimV2029ProcessingWorkParams{
					TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
					UploadID: uploadID, ExpectedWorkVersion: queued.WorkVersion, LeaseOwner: leaseOwner,
					LeaseExpiresAt: claimNow.Add(2 * time.Minute), NowAt: claimNow,
				})
				return err
			}); err != nil {
				t.Fatalf("claim image processing: %v", err)
			}

			params := InsertV2029ProductImageVariantSetParams{
				CreatedAt: claimNow.Add(time.Second), TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				UploadID: uploadID, ExpectedWorkVersion: claimed.WorkVersion, LeaseOwner: leaseOwner,
				VariantIDs:     []string{v2029TestUUID(t), v2029TestUUID(t), v2029TestUUID(t)},
				VariantNames:   []string{"thumbnail", "listing", "detail"},
				ContentSHA256s: [][]byte{bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32), bytes.Repeat([]byte{0x33}, 32)},
				WidthPixels:    []int32{160, 640, 1280}, HeightPixels: []int32{160, 640, 1280},
				PublicReferences:          []string{"/variants/staging/" + validOpaque[0], "/variants/staging/" + validOpaque[1], "/variants/staging/" + validOpaque[2]},
				OpaqueReferences:          append([]string(nil), validOpaque...),
				StorageReferenceEnvelopes: [][]byte{bytes.Repeat([]byte{0x41}, 96), bytes.Repeat([]byte{0x42}, 96), bytes.Repeat([]byte{0x43}, 96)},
			}
			test.mutate(&params)
			if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
				queries := NewV2029Queries(tx)
				rows, err := queries.InsertV2029ProductImageVariantSet(ctx, params)
				if err != nil {
					return fmt.Errorf("invalid authority reached table constraints: %w", err)
				}
				if len(rows) != 0 {
					return fmt.Errorf("invalid authority inserted %d variant rows", len(rows))
				}
				_, err = queries.CompleteV2029UploadProcessing(ctx, CompleteV2029UploadProcessingParams{
					ReadyAt: claimNow.Add(2 * time.Second), TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
					UploadID: uploadID, ExpectedWorkVersion: claimed.WorkVersion, LeaseOwner: leaseOwner,
				})
				if !errors.Is(err, pgx.ErrNoRows) {
					return fmt.Errorf("invalid authority allowed completion: %w", err)
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestV2029FreshProduceSheetPostgresLifecycleAndRLS(t *testing.T) {
	ctx, pool := openV2029UploadIntegrationPool(t)
	scopeA := insertV2029UploadTestScope(t, ctx, pool)
	scopeB := insertV2029UploadTestScope(t, ctx, pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	uploadID := v2029TestUUID(t)
	queued := prepareV2029ProcessingQueued(t, ctx, pool, scopeA, uploadID, "fresh_produce_sheet", now)
	stockUploadID := v2029TestUUID(t)
	imageUploadID := v2029TestUUID(t)
	queueV2029Upload(t, ctx, pool, scopeA, stockUploadID, "stock_sheet", now)
	queueV2029Upload(t, ctx, pool, scopeA, imageUploadID, "product_image", now)
	sharedChecksum := sha256.Sum256([]byte("v2-029-shared-sheet-image-checksum"))
	if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
		result, err := tx.Exec(ctx, `
			UPDATE upload_object
			SET content_sha256 = $4
			WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3
				AND upload_id IN ($5::uuid, $6::uuid, $7::uuid)
		`, scopeA.tenantID, scopeA.storeID, scopeA.outletID, sharedChecksum[:], uploadID, stockUploadID, imageUploadID)
		if err != nil {
			return err
		}
		if result.RowsAffected() != 3 {
			return fmt.Errorf("shared-checksum update affected %d uploads", result.RowsAffected())
		}
		return nil
	}); err != nil {
		t.Fatalf("coexist fresh, stock, and image checksums: %v", err)
	}
	leaseOwner := "fresh-produce-worker"
	var claimed V2029UploadObject

	if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
		claimNow := time.Now().UTC().Truncate(time.Microsecond)
		var err error
		claimed, err = NewV2029Queries(tx).ClaimV2029ProcessingWork(ctx, ClaimV2029ProcessingWorkParams{
			TenantID: scopeA.tenantID, StoreID: scopeA.storeID, OutletID: scopeA.outletID,
			UploadID: uploadID, ExpectedWorkVersion: queued.WorkVersion, LeaseOwner: leaseOwner,
			LeaseExpiresAt: claimNow.Add(2 * time.Minute), NowAt: claimNow,
		})
		return err
	}); err != nil {
		t.Fatalf("claim fresh-produce processing: %v", err)
	}

	if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
		queries := NewV2029Queries(tx)
		ready, err := queries.CompleteV2029UploadProcessing(ctx, CompleteV2029UploadProcessingParams{
			TenantID: scopeA.tenantID, StoreID: scopeA.storeID, OutletID: scopeA.outletID,
			UploadID: uploadID, ExpectedWorkVersion: claimed.WorkVersion,
			LeaseOwner: leaseOwner, ReadyAt: now.Add(time.Second),
		})
		if err != nil {
			return err
		}
		if ready.Kind != "fresh_produce_sheet" || ready.State != "ready" || ready.ProcessingState != "complete" {
			return fmt.Errorf("completed fresh-produce upload = %s", v2029UploadStateSummary(ready))
		}
		safe, err := queries.GetV2029CleanStockSheetReadiness(ctx, GetV2029CleanStockSheetReadinessParams{
			TenantID: scopeA.tenantID, StoreID: scopeA.storeID, OutletID: scopeA.outletID, UploadID: uploadID,
		})
		if err != nil {
			return err
		}
		if safe.Kind != "fresh_produce_sheet" {
			return fmt.Errorf("safe readiness kind = %q", safe.Kind)
		}
		inventory, err := queries.ListV2029LiveStorageReferenceInventory(ctx, ListV2029LiveStorageReferenceInventoryParams{
			TenantID: scopeA.tenantID, StoreID: scopeA.storeID, OutletID: scopeA.outletID, LimitCount: 100,
		})
		if err != nil {
			return err
		}
		foundLiveReference := false
		for _, item := range inventory {
			if item.UploadID == uploadID && item.Kind == "fresh_produce_sheet" {
				foundLiveReference = true
				break
			}
		}
		if !foundLiveReference {
			return errors.New("fresh-produce upload absent from live storage-reference inventory")
		}
		recovery, err := queries.ListV2029RecoveryInventory(ctx, ListV2029RecoveryInventoryParams{
			TenantID: scopeA.tenantID, StoreID: scopeA.storeID, OutletID: scopeA.outletID,
		})
		if err != nil {
			return err
		}
		for _, item := range recovery {
			if item.UploadID != uploadID || item.Kind != "fresh_produce_sheet" {
				continue
			}
			restoredID, err := queries.ResealV2029RecoveryUploadObject(ctx, ResealV2029RecoveryUploadObjectParams{
				TenantID: scopeA.tenantID, StoreID: scopeA.storeID, OutletID: scopeA.outletID,
				UploadID: uploadID, Kind: item.Kind, Phase: item.Phase,
				OldStorageReferenceEnvelope: item.StorageReferenceEnvelope,
				NewStorageReferenceEnvelope: []byte("sealed:v1:restored:" + uploadID),
			})
			if err != nil {
				return err
			}
			if restoredID != uploadID {
				return fmt.Errorf("restored fresh-produce upload = %q", restoredID)
			}
			return nil
		}
		return errors.New("fresh-produce upload absent from recovery export inventory")
	}); err != nil {
		t.Fatalf("complete and read fresh-produce upload: %v", err)
	}

	readiness := GetV2029CleanStockSheetReadinessParams{
		TenantID: scopeA.tenantID, StoreID: scopeA.storeID, OutletID: scopeA.outletID, UploadID: uploadID,
	}
	if _, err := NewV2029Queries(pool).GetV2029CleanStockSheetReadiness(ctx, readiness); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("unscoped fresh-produce readiness error = %v, want pgx.ErrNoRows", err)
	}
	if err := WithTenant(ctx, pool, v2029TenantContext(scopeB), func(ctx context.Context, tx Tx) error {
		_, err := NewV2029Queries(tx).GetV2029CleanStockSheetReadiness(ctx, readiness)
		return err
	}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("cross-tenant fresh-produce readiness error = %v, want pgx.ErrNoRows", err)
	}
	for name, wrongScope := range map[string]GetV2029CleanStockSheetReadinessParams{
		"store":  {TenantID: scopeA.tenantID, StoreID: v2029TestUUID(t), OutletID: scopeA.outletID, UploadID: uploadID},
		"outlet": {TenantID: scopeA.tenantID, StoreID: scopeA.storeID, OutletID: scopeA.otherOutlet, UploadID: uploadID},
	} {
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).GetV2029CleanStockSheetReadiness(ctx, wrongScope)
			return err
		}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("wrong-%s fresh-produce readiness error = %v, want pgx.ErrNoRows", name, err)
		}
	}
	if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
		_, err := NewV2029Queries(tx).CompleteV2029UploadProcessing(ctx, CompleteV2029UploadProcessingParams{
			TenantID: scopeA.tenantID, StoreID: scopeA.storeID, OutletID: scopeA.outletID,
			UploadID: uploadID, ExpectedWorkVersion: claimed.WorkVersion,
			LeaseOwner: leaseOwner, ReadyAt: now.Add(2 * time.Second),
		})
		return err
	}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("stale fresh-produce completion error = %v, want pgx.ErrNoRows", err)
	}
}

func TestV2029FreshProduceDownMigrationCompatibility(t *testing.T) {
	ctx := context.Background()
	migrationDir, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatal(err)
	}
	pool, cleanup, err := integrationdb.OpenMigrated(ctx, "", migrationDir, "v2029-fresh-down")
	if err != nil {
		t.Fatalf("open fresh-produce migration fixture: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("cleanup fresh-produce migration fixture: %v", err)
		}
	})

	var databaseName string
	if err := pool.QueryRow(ctx, `SELECT current_database()`).Scan(&databaseName); err != nil {
		t.Fatal(err)
	}
	adminConfig, err := pgx.ParseConfig(os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL"))
	if err != nil {
		t.Fatal(err)
	}
	adminConfig.Database = databaseName
	adminDB := stdlib.OpenDB(*adminConfig)
	t.Cleanup(func() { _ = adminDB.Close() })

	const ownerMigrationName = "202607260029_v2_029_fresh_produce_sheet.sql"
	ownerMigrationDir := v2029OwnerMigrationInventory(t, migrationDir, ownerMigrationName)
	if _, err := os.Stat(filepath.Join(migrationDir, "202607290024_v2_024_catalog_kind_primary_image_state.sql")); err != nil {
		t.Fatalf("later V2-024 migration must remain present in repository inventory: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ownerMigrationDir, "202607290024_v2_024_catalog_kind_primary_image_state.sql")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("V2-029 owner-scoped rollback inventory included later V2-024 migration: %v", err)
	}
	if err := goose.UpContext(ctx, adminDB, ownerMigrationDir); err != nil {
		t.Fatalf("apply V2-029 owner-scoped migration inventory: %v", err)
	}
	if err := integrationdb.ReapplyOneAtExactHeadForFixture(ctx, adminDB, ownerMigrationDir, nil, 202607260029); err != nil {
		t.Fatalf("empty-compatible fresh-produce down/up: %v", err)
	}

	scope := insertV2029UploadTestScope(t, ctx, pool)
	queueV2029Upload(t, ctx, pool, scope, v2029TestUUID(t), "fresh_produce_sheet", time.Now().UTC().Truncate(time.Microsecond))
	err = integrationdb.DownOneAtExactHeadForFixture(ctx, adminDB, ownerMigrationDir, 202607260029)
	var postgresErr *pgconn.PgError
	if !errors.As(err, &postgresErr) || postgresErr.Code != "23514" ||
		!strings.Contains(postgresErr.Message, "fresh_produce_sheet rows exist") {
		t.Fatalf("fresh-produce down error = %v, want fail-closed 23514", err)
	}
}

func v2029OwnerMigrationInventory(t *testing.T, migrationDir string, migrationNames ...string) string {
	t.Helper()
	ownerMigrationDir := t.TempDir()
	for _, migrationName := range migrationNames {
		ownerMigration, err := os.ReadFile(filepath.Join(migrationDir, migrationName))
		if err != nil {
			t.Fatalf("read V2-029 owner migration %s: %v", migrationName, err)
		}
		if err := os.WriteFile(filepath.Join(ownerMigrationDir, migrationName), ownerMigration, 0o600); err != nil {
			t.Fatalf("write V2-029 owner-scoped migration %s: %v", migrationName, err)
		}
	}
	return ownerMigrationDir
}

func TestV2029UploadRLSLifecycleAndLineage(t *testing.T) {
	ctx, pool := openV2029UploadIntegrationPool(t)
	scopeA := insertV2029UploadTestScope(t, ctx, pool)
	scopeB := insertV2029UploadTestScope(t, ctx, pool)
	now := time.Now().UTC().Truncate(time.Microsecond)

	uploadA := v2029TestUUID(t)
	uploadOtherOutlet := v2029TestUUID(t)
	uploadB := v2029TestUUID(t)
	var createdA V2029UploadObject
	if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
		var err error
		createdA, err = createV2029RequestedUpload(ctx, tx, scopeA, scopeA.outletID, uploadA, "stock_sheet", now.Add(-5*time.Minute))
		if err != nil {
			return err
		}
		if _, err := createV2029RequestedUpload(ctx, tx, scopeA, scopeA.otherOutlet, uploadOtherOutlet, "stock_sheet", now.Add(-5*time.Minute)); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatalf("create tenant A upload fixtures: %v", err)
	}
	if err := WithTenant(ctx, pool, v2029TenantContext(scopeB), func(ctx context.Context, tx Tx) error {
		_, err := createV2029RequestedUpload(ctx, tx, scopeB, scopeB.outletID, uploadB, "stock_sheet", now.Add(-5*time.Minute))
		return err
	}); err != nil {
		t.Fatalf("create tenant B upload fixture: %v", err)
	}

	t.Run("all upload persistence tables force RLS", func(t *testing.T) {
		for _, table := range []string{
			"upload_object",
			"product_image_variant",
			"upload_guard_policy",
			"upload_support_case_scope",
		} {
			var enabled, forced bool
			if err := pool.QueryRow(ctx, `
				SELECT relrowsecurity, relforcerowsecurity
				FROM pg_class
				WHERE oid = $1::regclass
			`, table).Scan(&enabled, &forced); err != nil {
				t.Fatalf("read RLS metadata for %s: %v", table, err)
			}
			if !enabled || !forced {
				t.Fatalf("%s RLS enabled=%t forced=%t, want both true", table, enabled, forced)
			}
		}
	})

	t.Run("no context and cross tenant reads are hidden", func(t *testing.T) {
		var visible int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM upload_object WHERE upload_id = $1::uuid", uploadA).Scan(&visible); err != nil {
			t.Fatalf("read upload without context: %v", err)
		}
		if visible != 0 {
			t.Fatalf("read upload without context returned %d rows, want 0", visible)
		}
		tag, err := pool.Exec(ctx, "UPDATE upload_object SET original_filename = 'forbidden.csv' WHERE upload_id = $1::uuid", uploadA)
		if err != nil {
			t.Fatalf("update upload without context: %v", err)
		}
		if tag.RowsAffected() != 0 {
			t.Fatalf("update upload without context changed %d rows, want 0", tag.RowsAffected())
		}

		var crossTenantErr error
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeB), func(ctx context.Context, tx Tx) error {
			_, crossTenantErr = NewV2029Queries(tx).GetV2029UploadSafeMetadata(ctx, GetV2029UploadSafeMetadataParams{
				TenantID: scopeA.tenantID,
				StoreID:  scopeA.storeID,
				OutletID: scopeA.outletID,
				UploadID: uploadA,
			})
			return crossTenantErr
		}); !errors.Is(err, pgx.ErrNoRows) || !errors.Is(crossTenantErr, pgx.ErrNoRows) {
			t.Fatalf("tenant B read tenant A upload errors = outer %v inner %v, want pgx.ErrNoRows", err, crossTenantErr)
		}
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeB), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).MarkV2029UploadUploaded(ctx, MarkV2029UploadUploadedParams{
				TenantID:            scopeA.tenantID,
				StoreID:             scopeA.storeID,
				OutletID:            scopeA.outletID,
				UploadID:            uploadA,
				UploadedByActorID:   scopeA.actorID,
				ExpectedWorkVersion: createdA.WorkVersion,
				UploadedAt:          now,
			})
			return err
		}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("tenant B transition of tenant A upload error = %v, want pgx.ErrNoRows", err)
		}
	})

	t.Run("ready stock sheet source projection requires exact tenant scope", func(t *testing.T) {
		params := GetV2029ReadyStockSheetSourceCandidateParams{
			TenantID: scopeA.tenantID,
			StoreID:  scopeA.storeID,
			OutletID: scopeA.outletID,
			UploadID: uploadA,
		}
		if _, err := NewV2029Queries(pool).GetV2029ReadyStockSheetSourceCandidate(ctx, params); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("source projection without tenant context error = %v, want pgx.ErrNoRows", err)
		}

		var candidate V2029ReadyStockSheetSourceCandidate
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			var err error
			candidate, err = NewV2029Queries(tx).GetV2029ReadyStockSheetSourceCandidate(ctx, params)
			return err
		}); err != nil {
			t.Fatalf("exact-scope source projection: %v", err)
		}
		if candidate.TenantID != scopeA.tenantID || candidate.StoreID != scopeA.storeID ||
			candidate.OutletID != scopeA.outletID || candidate.UploadID != uploadA || len(candidate.StorageReferenceEnvelope) == 0 {
			t.Fatalf("source candidate scope/id/envelope length = %s/%s/%s/%s/%d, want exact requested scope and non-empty envelope",
				candidate.TenantID, candidate.StoreID, candidate.OutletID, candidate.UploadID, len(candidate.StorageReferenceEnvelope))
		}

		wrongOutlet := params
		wrongOutlet.OutletID = scopeA.otherOutlet
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).GetV2029ReadyStockSheetSourceCandidate(ctx, wrongOutlet)
			return err
		}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("cross-outlet source projection error = %v, want pgx.ErrNoRows", err)
		}

		if err := WithTenant(ctx, pool, v2029TenantContext(scopeB), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).GetV2029ReadyStockSheetSourceCandidate(ctx, params)
			return err
		}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("cross-tenant source projection error = %v, want pgx.ErrNoRows", err)
		}
	})

	t.Run("safe projection is outlet scoped and omits sealed internals", func(t *testing.T) {
		var safe V2029UploadSafeMetadata
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			queries := NewV2029Queries(tx)
			var err error
			safe, err = queries.GetV2029UploadSafeMetadata(ctx, GetV2029UploadSafeMetadataParams{
				TenantID: scopeA.tenantID,
				StoreID:  scopeA.storeID,
				OutletID: scopeA.outletID,
				UploadID: uploadA,
			})
			if err != nil {
				return err
			}
			_, err = queries.GetV2029UploadSafeMetadata(ctx, GetV2029UploadSafeMetadataParams{
				TenantID: scopeA.tenantID,
				StoreID:  scopeA.storeID,
				OutletID: scopeA.otherOutlet,
				UploadID: uploadA,
			})
			return err
		}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("cross-outlet safe read error = %v, want pgx.ErrNoRows", err)
		}
		if safe.UploadID != uploadA || safe.State != "requested" {
			t.Fatalf("safe metadata = %#v, want requested upload %s", safe, uploadA)
		}
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).MarkV2029UploadUploaded(ctx, MarkV2029UploadUploadedParams{
				TenantID:            scopeA.tenantID,
				StoreID:             scopeA.storeID,
				OutletID:            scopeA.otherOutlet,
				UploadID:            uploadA,
				UploadedByActorID:   scopeA.actorID,
				ExpectedWorkVersion: createdA.WorkVersion,
				UploadedAt:          now,
			})
			return err
		}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("cross-outlet upload transition error = %v, want pgx.ErrNoRows", err)
		}
		assertV2029SafeMetadataShape(t)

		var afterContext int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM upload_object WHERE upload_id = $1::uuid", uploadA).Scan(&afterContext); err != nil {
			t.Fatalf("read upload after tenant context: %v", err)
		}
		if afterContext != 0 {
			t.Fatalf("tenant context leaked into pool: visible rows = %d, want 0", afterContext)
		}
	})

	t.Run("authorization projection is minimal and RLS scoped", func(t *testing.T) {
		if got := reflect.TypeOf(V2029UploadAuthorizationProjection{}).NumField(); got != 2 {
			t.Fatalf("authorization projection exposes %d fields, want exactly uploader and state", got)
		}
		var projection V2029UploadAuthorizationProjection
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			var err error
			projection, err = NewV2029Queries(tx).GetV2029UploadAuthorizationProjection(ctx, GetV2029UploadAuthorizationProjectionParams{
				TenantID: scopeA.tenantID, StoreID: scopeA.storeID, OutletID: scopeA.outletID, UploadID: uploadA,
			})
			return err
		}); err != nil {
			t.Fatalf("read same-scope authorization projection: %v", err)
		}
		if projection.UploadedByActorID != scopeA.actorID || projection.State != "requested" {
			t.Fatalf("authorization projection = %#v", projection)
		}
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeB), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).GetV2029UploadAuthorizationProjection(ctx, GetV2029UploadAuthorizationProjectionParams{
				TenantID: scopeA.tenantID, StoreID: scopeA.storeID, OutletID: scopeA.outletID, UploadID: uploadA,
			})
			return err
		}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("cross-tenant authorization projection error = %v, want pgx.ErrNoRows", err)
		}
	})

	t.Run("lifecycle transitions use exact compare and swap", func(t *testing.T) {
		var uploaded, finalized, queued V2029UploadObject
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			queries := NewV2029Queries(tx)
			var err error
			uploaded, err = queries.MarkV2029UploadUploaded(ctx, MarkV2029UploadUploadedParams{
				TenantID:            scopeA.tenantID,
				StoreID:             scopeA.storeID,
				OutletID:            scopeA.outletID,
				UploadID:            uploadA,
				UploadedByActorID:   scopeA.actorID,
				ExpectedWorkVersion: createdA.WorkVersion,
				UploadedAt:          now.Add(-4 * time.Minute),
			})
			return err
		}); err != nil {
			t.Fatalf("mark upload uploaded: %v", err)
		}
		if uploaded.State != "uploaded" || uploaded.WorkVersion != createdA.WorkVersion+1 {
			t.Fatalf("uploaded row state/version = %s/%d, want uploaded/%d", uploaded.State, uploaded.WorkVersion, createdA.WorkVersion+1)
		}
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).MarkV2029UploadUploaded(ctx, MarkV2029UploadUploadedParams{
				TenantID:            scopeA.tenantID,
				StoreID:             scopeA.storeID,
				OutletID:            scopeA.outletID,
				UploadID:            uploadA,
				UploadedByActorID:   scopeA.actorID,
				ExpectedWorkVersion: createdA.WorkVersion,
				UploadedAt:          now.Add(-4 * time.Minute),
			})
			return err
		}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("replayed requested -> uploaded error = %v, want pgx.ErrNoRows", err)
		}

		finalHash := sha256.Sum256([]byte("v2-029-final:" + uploadA))
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			var err error
			finalized, err = NewV2029Queries(tx).MarkV2029UploadFinalizePending(ctx, MarkV2029UploadFinalizePendingParams{
				TenantID:                 scopeA.tenantID,
				StoreID:                  scopeA.storeID,
				OutletID:                 scopeA.outletID,
				UploadID:                 uploadA,
				ExpectedWorkVersion:      uploaded.WorkVersion,
				DetectedContentType:      "text/csv",
				FinalSizeBytes:           128,
				ContentSHA256:            finalHash[:],
				StorageReferenceEnvelope: []byte("sealed:v1:finalized:" + uploadA),
				FinalizedAt:              now.Add(-3 * time.Minute),
			})
			return err
		}); err != nil {
			t.Fatalf("mark upload finalize pending: %v", err)
		}
		if finalized.State != "finalize_pending" || finalized.WorkVersion != uploaded.WorkVersion+1 {
			t.Fatalf("finalized row state/version = %s/%d, want finalize_pending/%d", finalized.State, finalized.WorkVersion, uploaded.WorkVersion+1)
		}
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			var err error
			queued, err = NewV2029Queries(tx).QueueV2029UploadForScan(ctx, QueueV2029UploadForScanParams{
				TenantID:            scopeA.tenantID,
				StoreID:             scopeA.storeID,
				OutletID:            scopeA.outletID,
				UploadID:            uploadA,
				ExpectedWorkVersion: finalized.WorkVersion,
				UpdatedAt:           now.Add(-2 * time.Minute),
			})
			return err
		}); err != nil {
			t.Fatalf("queue upload for scan: %v", err)
		}
		if queued.State != "scan_queued" || queued.ScanState != "queued" || queued.WorkVersion != finalized.WorkVersion+1 {
			t.Fatalf("queued row = %s, want exact scan queue transition", v2029UploadStateSummary(queued))
		}
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).QueueV2029UploadForScan(ctx, QueueV2029UploadForScanParams{
				TenantID:            scopeA.tenantID,
				StoreID:             scopeA.storeID,
				OutletID:            scopeA.outletID,
				UploadID:            uploadA,
				ExpectedWorkVersion: finalized.WorkVersion,
				UpdatedAt:           now,
			})
			return err
		}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("stale finalize_pending -> scan_queued error = %v, want pgx.ErrNoRows", err)
		}
	})

	t.Run("pending cancellation is uploader bound", func(t *testing.T) {
		uploadID := v2029TestUUID(t)
		var pending V2029UploadObject
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			var err error
			pending, err = createV2029RequestedUpload(ctx, tx, scopeA, scopeA.outletID, uploadID, "stock_sheet", now)
			return err
		}); err != nil {
			t.Fatalf("create cancellation fixture: %v", err)
		}
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).CancelV2029PendingUpload(ctx, CancelV2029PendingUploadParams{
				TenantID:            scopeA.tenantID,
				StoreID:             scopeA.storeID,
				OutletID:            scopeA.outletID,
				UploadID:            uploadID,
				UploadedByActorID:   scopeA.otherActorID,
				ExpectedWorkVersion: pending.WorkVersion,
				CancelledAt:         now.Add(time.Second),
			})
			return err
		}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("non-uploader cancellation error = %v, want pgx.ErrNoRows", err)
		}
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			cancelled, err := NewV2029Queries(tx).CancelV2029PendingUpload(ctx, CancelV2029PendingUploadParams{
				TenantID:            scopeA.tenantID,
				StoreID:             scopeA.storeID,
				OutletID:            scopeA.outletID,
				UploadID:            uploadID,
				UploadedByActorID:   scopeA.actorID,
				ExpectedWorkVersion: pending.WorkVersion,
				CancelledAt:         now.Add(time.Second),
			})
			if err != nil {
				return err
			}
			if cancelled.State != "cancelled" {
				return fmt.Errorf("cancelled row = %#v", cancelled)
			}
			return nil
		}); err != nil {
			t.Fatalf("uploader cancellation: %v", err)
		}
	})

	t.Run("persisted rejected verdict cannot enter scan queue", func(t *testing.T) {
		uploadID := v2029TestUUID(t)
		var requested, uploaded, rejected V2029UploadObject
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			queries := NewV2029Queries(tx)
			var err error
			requested, err = createV2029RequestedUpload(ctx, tx, scopeA, scopeA.outletID, uploadID, "stock_sheet", now)
			if err != nil {
				return err
			}
			uploaded, err = queries.MarkV2029UploadUploaded(ctx, MarkV2029UploadUploadedParams{
				TenantID: scopeA.tenantID, StoreID: scopeA.storeID, OutletID: scopeA.outletID, UploadID: uploadID,
				UploadedByActorID: scopeA.actorID, ExpectedWorkVersion: requested.WorkVersion, UploadedAt: now,
			})
			if err != nil {
				return err
			}
			digest := sha256.Sum256([]byte("rejected:" + uploadID))
			rejected, err = queries.MarkV2029UploadFinalizePending(ctx, MarkV2029UploadFinalizePendingParams{
				TenantID: scopeA.tenantID, StoreID: scopeA.storeID, OutletID: scopeA.outletID, UploadID: uploadID,
				ExpectedWorkVersion: uploaded.WorkVersion, DetectedContentType: "application/octet-stream", FinalSizeBytes: 64,
				ContentSHA256: digest[:], StorageReferenceEnvelope: []byte("sealed:rejected:" + uploadID), FinalizedAt: now,
				ValidationFailureCode: "content_validation_failed",
			})
			return err
		}); err != nil {
			t.Fatalf("persist rejected finalize verdict: %v", err)
		}
		if rejected.FailureCode.String != "content_validation_failed" || !rejected.FailureCode.Valid {
			t.Fatalf("rejected verdict = %#v", rejected.FailureCode)
		}
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).QueueV2029UploadForScan(ctx, QueueV2029UploadForScanParams{
				TenantID: scopeA.tenantID, StoreID: scopeA.storeID, OutletID: scopeA.outletID, UploadID: uploadID,
				ExpectedWorkVersion: rejected.WorkVersion, UpdatedAt: now.Add(time.Second),
			})
			return err
		}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("queue rejected finalize verdict error = %v, want pgx.ErrNoRows", err)
		}
	})

	t.Run("variant lineage accepts only same-scope product images", func(t *testing.T) {
		stockUploadID := v2029TestUUID(t)
		imageUploadID := v2029TestUUID(t)
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			if _, err := createV2029RequestedUpload(ctx, tx, scopeA, scopeA.outletID, stockUploadID, "stock_sheet", now); err != nil {
				return err
			}
			_, err := createV2029RequestedUpload(ctx, tx, scopeA, scopeA.outletID, imageUploadID, "product_image", now)
			return err
		}); err != nil {
			t.Fatalf("create variant lineage parents: %v", err)
		}

		stockVariantErr := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO product_image_variant (
					tenant_id, store_id, outlet_id, variant_id, parent_upload_id,
					parent_kind, variant_name, content_sha256, width_pixels,
					height_pixels, public_reference
				) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid,
					'product_image', 'thumbnail', decode(repeat('11', 32), 'hex'),
					64, 64, 'media/test/stock-parent')
			`, scopeA.tenantID, scopeA.storeID, scopeA.outletID, v2029TestUUID(t), stockUploadID)
			return err
		})
		assertV2029PGCode(t, stockVariantErr, "23503", "stock-sheet parent variant")

		crossOutletErr := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO product_image_variant (
					tenant_id, store_id, outlet_id, variant_id, parent_upload_id,
					parent_kind, variant_name, content_sha256, width_pixels,
					height_pixels, public_reference
				) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid,
					'product_image', 'thumbnail', decode(repeat('22', 32), 'hex'),
					64, 64, 'media/test/cross-outlet')
			`, scopeA.tenantID, scopeA.storeID, scopeA.otherOutlet, v2029TestUUID(t), imageUploadID)
			return err
		})
		assertV2029PGCode(t, crossOutletErr, "23503", "cross-outlet image variant")

		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO product_image_variant (
					tenant_id, store_id, outlet_id, variant_id, parent_upload_id,
					parent_kind, variant_name, content_sha256, width_pixels,
					height_pixels, public_reference
				) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid,
					'product_image', 'thumbnail', decode(repeat('33', 32), 'hex'),
					64, 64, 'media/test/image-parent')
			`, scopeA.tenantID, scopeA.storeID, scopeA.outletID, v2029TestUUID(t), imageUploadID)
			return err
		}); err != nil {
			t.Fatalf("insert same-scope product-image variant: %v", err)
		}
	})

	t.Run("ordinary tenant context cannot write support bindings", func(t *testing.T) {
		var visible int
		if err := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			return tx.QueryRow(ctx, "SELECT count(*) FROM upload_support_case_scope").Scan(&visible)
		}); err != nil {
			t.Fatalf("ordinary tenant support binding select: %v", err)
		}
		if visible != 0 {
			t.Fatalf("ordinary tenant saw %d support bindings, want 0", visible)
		}
		bindErr := WithTenant(ctx, pool, v2029TenantContext(scopeA), func(ctx context.Context, tx Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO upload_support_case_scope (
					case_id, tenant_id, store_id, outlet_id, upload_id, status,
					expires_at, binder_actor_id, consumed_bind_request_id,
					consumed_target_hash
				) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid,
					'active', now() + interval '5 minutes', $6::uuid, $7::uuid, $8)
			`, v2029TestUUID(t), scopeA.tenantID, scopeA.storeID, scopeA.outletID,
				uploadA, scopeA.actorID, v2029TestUUID(t), "v1:upload_metadata:"+strings.Repeat("a", 43))
			return err
		})
		assertV2029PGCode(t, bindErr, "42501", "ordinary tenant support binding insert")
	})
}

func TestV2029UploadSchedulingWindowsFailClosed(t *testing.T) {
	ctx, pool := openV2029UploadIntegrationPool(t)
	scope := insertV2029UploadTestScope(t, ctx, pool)
	now := time.Now().UTC().Truncate(time.Microsecond)

	for _, test := range []struct {
		name           string
		observedAt     time.Time
		leaseExpiresAt time.Time
	}{
		{name: "already expired lease", observedAt: now, leaseExpiresAt: now.Add(-time.Second)},
		{name: "lease below fixed two minute duration", observedAt: now, leaseExpiresAt: now.Add(time.Minute)},
		{name: "lease exceeds two minute bound", observedAt: now, leaseExpiresAt: now.Add(2*time.Minute + time.Second)},
		{name: "stale caller clock", observedAt: now.Add(-time.Minute), leaseExpiresAt: now.Add(time.Minute)},
		{name: "future caller clock", observedAt: now.Add(time.Minute), leaseExpiresAt: now.Add(90 * time.Second)},
	} {
		t.Run(test.name, func(t *testing.T) {
			uploadID := v2029TestUUID(t)
			queued := queueV2029Upload(t, ctx, pool, scope, uploadID, "stock_sheet", now)
			err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
				_, err := NewV2029Queries(tx).ClaimV2029ScanWork(ctx, ClaimV2029ScanWorkParams{
					TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
					UploadID: uploadID, ExpectedWorkVersion: queued.WorkVersion,
					LeaseOwner: "invalid-window", LeaseExpiresAt: test.leaseExpiresAt, NowAt: test.observedAt,
				})
				return err
			})
			if !errors.Is(err, pgx.ErrNoRows) {
				t.Fatalf("invalid claim error = %v, want pgx.ErrNoRows", err)
			}
		})
	}

	for _, test := range []struct {
		name          string
		nextAttemptAt time.Time
	}{
		{name: "retry below five seconds", nextAttemptAt: now.Add(4 * time.Second)},
		{name: "retry above five minutes", nextAttemptAt: now.Add(5*time.Minute + time.Second)},
	} {
		t.Run(test.name, func(t *testing.T) {
			uploadID := v2029TestUUID(t)
			queued := queueV2029Upload(t, ctx, pool, scope, uploadID, "stock_sheet", now)
			var claimed V2029UploadObject
			if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
				var err error
				claimed, err = NewV2029Queries(tx).ClaimV2029ScanWork(ctx, ClaimV2029ScanWorkParams{
					TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
					UploadID: uploadID, ExpectedWorkVersion: queued.WorkVersion,
					LeaseOwner: "retry-window", LeaseExpiresAt: now.Add(2 * time.Minute), NowAt: now,
				})
				return err
			}); err != nil {
				t.Fatalf("claim retry-window fixture: %v", err)
			}
			err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
				_, err := NewV2029Queries(tx).RequeueV2029ScannerTimeout(ctx, RequeueV2029ScannerTimeoutParams{
					TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
					UploadID: uploadID, ExpectedWorkVersion: claimed.WorkVersion,
					LeaseOwner: "retry-window", FailureCode: "scanner_timeout",
					NextAttemptAt: test.nextAttemptAt, UpdatedAt: now,
				})
				return err
			})
			if !errors.Is(err, pgx.ErrNoRows) {
				t.Fatalf("invalid retry error = %v, want pgx.ErrNoRows", err)
			}
		})
	}

	t.Run("expired worker cannot authorize with a stale update timestamp", func(t *testing.T) {
		uploadID := v2029TestUUID(t)
		queued := queueV2029Upload(t, ctx, pool, scope, uploadID, "stock_sheet", now)
		var claimed V2029UploadObject
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			var err error
			claimed, err = NewV2029Queries(tx).ClaimV2029ScanWork(ctx, ClaimV2029ScanWorkParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				UploadID: uploadID, ExpectedWorkVersion: queued.WorkVersion,
				LeaseOwner: "stale-worker", LeaseExpiresAt: now.Add(2 * time.Minute), NowAt: now,
			})
			return err
		}); err != nil {
			t.Fatalf("claim stale-worker fixture: %v", err)
		}
		setV2029UploadLeaseExpiryForTest(t, ctx, pool, scope, uploadID, now.Add(-time.Second))
		err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).MarkV2029UploadScanClean(ctx, MarkV2029UploadScanCleanParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				UploadID: uploadID, ExpectedWorkVersion: claimed.WorkVersion,
				LeaseOwner: "stale-worker", UpdatedAt: now.Add(-time.Minute),
			})
			return err
		})
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("stale worker commit error = %v, want pgx.ErrNoRows", err)
		}
	})
}

func TestV2029UploadLeaseRecoveryAndFencing(t *testing.T) {
	ctx, pool := openV2029UploadIntegrationPool(t)
	scope := insertV2029UploadTestScope(t, ctx, pool)
	now := time.Now().UTC().Truncate(time.Microsecond)

	t.Run("concurrent scan claim has one winner and stale fences cannot commit", func(t *testing.T) {
		uploadID := v2029TestUUID(t)
		queued := queueV2029Upload(t, ctx, pool, scope, uploadID, "stock_sheet", now)
		type claimResult struct {
			owner string
			row   V2029UploadObject
			err   error
		}
		start := make(chan struct{})
		results := make(chan claimResult, 2)
		claimNow := time.Now().UTC().Truncate(time.Microsecond)
		for _, owner := range []string{"scanner-a", "scanner-b"} {
			owner := owner
			go func() {
				<-start
				var row V2029UploadObject
				err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
					var err error
					row, err = NewV2029Queries(tx).ClaimV2029ScanWork(ctx, ClaimV2029ScanWorkParams{
						TenantID:            scope.tenantID,
						StoreID:             scope.storeID,
						OutletID:            scope.outletID,
						UploadID:            uploadID,
						ExpectedWorkVersion: queued.WorkVersion,
						LeaseOwner:          owner,
						LeaseExpiresAt:      claimNow.Add(2 * time.Minute),
						NowAt:               claimNow,
					})
					return err
				})
				results <- claimResult{owner: owner, row: row, err: err}
			}()
		}
		close(start)
		first, second := <-results, <-results
		var winner claimResult
		wins := 0
		for _, result := range []claimResult{first, second} {
			if result.err == nil {
				winner = result
				wins++
				continue
			}
			if !errors.Is(result.err, pgx.ErrNoRows) {
				t.Fatalf("concurrent scan claim %s error = %v, want nil or pgx.ErrNoRows", result.owner, result.err)
			}
		}
		if wins != 1 {
			t.Fatalf(
				"concurrent scan claims produced %d winners, want 1; first=%s err=%v second=%s err=%v",
				wins,
				v2029UploadStateSummary(first.row),
				first.err,
				v2029UploadStateSummary(second.row),
				second.err,
			)
		}
		if winner.row.State != "scanning" || winner.row.WorkVersion != queued.WorkVersion+1 || winner.row.AttemptCount != 1 {
			t.Fatalf("winning scan claim = %s, want scanning with next fence and one attempt", v2029UploadStateSummary(winner.row))
		}

		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).MarkV2029UploadScanClean(ctx, MarkV2029UploadScanCleanParams{
				TenantID:            scope.tenantID,
				StoreID:             scope.storeID,
				OutletID:            scope.outletID,
				UploadID:            uploadID,
				ExpectedWorkVersion: queued.WorkVersion,
				LeaseOwner:          winner.owner,
				UpdatedAt:           time.Now().UTC().Truncate(time.Microsecond),
			})
			return err
		}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("stale scan fence completion error = %v, want pgx.ErrNoRows", err)
		}

		var requeued V2029UploadObject
		requeueNow := time.Now().UTC().Truncate(time.Microsecond)
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			var err error
			requeued, err = NewV2029Queries(tx).RequeueV2029ScannerTimeout(ctx, RequeueV2029ScannerTimeoutParams{
				TenantID:            scope.tenantID,
				StoreID:             scope.storeID,
				OutletID:            scope.outletID,
				UploadID:            uploadID,
				ExpectedWorkVersion: winner.row.WorkVersion,
				LeaseOwner:          winner.owner,
				NextAttemptAt:       requeueNow.Add(5 * time.Second),
				FailureCode:         "scanner_timeout",
				UpdatedAt:           requeueNow,
			})
			return err
		}); err != nil {
			t.Fatalf("requeue scanner timeout: %v", err)
		}
		if requeued.State != "scan_queued" || requeued.ScanState != "queued" || requeued.LeaseOwner.Valid || requeued.WorkVersion != winner.row.WorkVersion+1 {
			t.Fatalf("scanner timeout requeue = %s, want newly fenced unleased queue row", v2029UploadStateSummary(requeued))
		}
		setV2029UploadNextAttemptForTest(t, ctx, pool, scope, uploadID, time.Now().UTC().Add(-time.Second))
		replayNow := time.Now().UTC().Truncate(time.Microsecond)
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).RequeueV2029ScannerTimeout(ctx, RequeueV2029ScannerTimeoutParams{
				TenantID:            scope.tenantID,
				StoreID:             scope.storeID,
				OutletID:            scope.outletID,
				UploadID:            uploadID,
				ExpectedWorkVersion: winner.row.WorkVersion,
				LeaseOwner:          winner.owner,
				NextAttemptAt:       replayNow.Add(5 * time.Second),
				FailureCode:         "scanner_timeout",
				UpdatedAt:           replayNow,
			})
			return err
		}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("replayed scanner timeout error = %v, want pgx.ErrNoRows", err)
		}
		retryNow := time.Now().UTC().Truncate(time.Microsecond)
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			retryClaim, err := NewV2029Queries(tx).ClaimV2029ScanWork(ctx, ClaimV2029ScanWorkParams{
				TenantID:            scope.tenantID,
				StoreID:             scope.storeID,
				OutletID:            scope.outletID,
				UploadID:            uploadID,
				ExpectedWorkVersion: requeued.WorkVersion,
				LeaseOwner:          "scanner-retry",
				LeaseExpiresAt:      retryNow.Add(2 * time.Minute),
				NowAt:               retryNow,
			})
			if err != nil {
				return err
			}
			if retryClaim.State != "scanning" || retryClaim.WorkVersion != requeued.WorkVersion+1 {
				return fmt.Errorf("requeued scanner pickup = %s", v2029UploadStateSummary(retryClaim))
			}
			return nil
		}); err != nil {
			t.Fatalf("pick up scanner timeout requeue: %v", err)
		}
	})

	t.Run("expired scanning lease can be taken over with a new fence", func(t *testing.T) {
		uploadID := v2029TestUUID(t)
		queued := queueV2029Upload(t, ctx, pool, scope, uploadID, "stock_sheet", now)
		var expiredClaim V2029UploadObject
		claimNow := time.Now().UTC().Truncate(time.Microsecond)
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			var err error
			expiredClaim, err = NewV2029Queries(tx).ClaimV2029ScanWork(ctx, ClaimV2029ScanWorkParams{
				TenantID:            scope.tenantID,
				StoreID:             scope.storeID,
				OutletID:            scope.outletID,
				UploadID:            uploadID,
				ExpectedWorkVersion: queued.WorkVersion,
				LeaseOwner:          "scanner-dead",
				LeaseExpiresAt:      claimNow.Add(2 * time.Minute),
				NowAt:               claimNow,
			})
			return err
		}); err != nil {
			t.Fatalf("claim expiring scan work: %v", err)
		}
		setV2029UploadLeaseExpiryForTest(t, ctx, pool, scope, uploadID, time.Now().UTC().Add(-time.Second))
		var takeover V2029UploadObject
		takeoverNow := time.Now().UTC().Truncate(time.Microsecond)
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			var err error
			takeover, err = NewV2029Queries(tx).TakeOverV2029ExpiredScanWork(ctx, TakeOverV2029ExpiredScanWorkParams{
				TenantID:            scope.tenantID,
				StoreID:             scope.storeID,
				OutletID:            scope.outletID,
				UploadID:            uploadID,
				ExpectedWorkVersion: expiredClaim.WorkVersion,
				LeaseOwner:          "scanner-recovery",
				LeaseExpiresAt:      takeoverNow.Add(2 * time.Minute),
				NowAt:               takeoverNow,
			})
			return err
		}); err != nil {
			t.Fatalf("take over expired scan lease: %v", err)
		}
		if takeover.LeaseOwner.String != "scanner-recovery" || takeover.WorkVersion != expiredClaim.WorkVersion+1 || takeover.AttemptCount != expiredClaim.AttemptCount+1 {
			t.Fatalf("expired scan takeover = %s, want new owner/fence/attempt", v2029UploadStateSummary(takeover))
		}
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).MarkV2029UploadScanClean(ctx, MarkV2029UploadScanCleanParams{
				TenantID:            scope.tenantID,
				StoreID:             scope.storeID,
				OutletID:            scope.outletID,
				UploadID:            uploadID,
				ExpectedWorkVersion: expiredClaim.WorkVersion,
				LeaseOwner:          "scanner-dead",
				UpdatedAt:           time.Now().UTC().Truncate(time.Microsecond),
			})
			return err
		}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("expired scanner stale completion error = %v, want pgx.ErrNoRows", err)
		}
	})

	t.Run("processing queue, recovery, and blocked image work remain reclaimable", func(t *testing.T) {
		stockID := v2029TestUUID(t)
		processingQueued := prepareV2029ProcessingQueued(t, ctx, pool, scope, stockID, "stock_sheet", now)
		var firstClaim V2029UploadObject
		firstClaimNow := time.Now().UTC().Truncate(time.Microsecond)
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			var err error
			firstClaim, err = NewV2029Queries(tx).ClaimV2029ProcessingWork(ctx, ClaimV2029ProcessingWorkParams{
				TenantID:            scope.tenantID,
				StoreID:             scope.storeID,
				OutletID:            scope.outletID,
				UploadID:            stockID,
				ExpectedWorkVersion: processingQueued.WorkVersion,
				LeaseOwner:          "processor-a",
				LeaseExpiresAt:      firstClaimNow.Add(2 * time.Minute),
				NowAt:               firstClaimNow,
			})
			return err
		}); err != nil {
			t.Fatalf("claim queued processing work: %v", err)
		}
		if firstClaim.ProcessingState != "in_progress" || firstClaim.WorkVersion != processingQueued.WorkVersion+1 {
			t.Fatalf("processing queue claim = %s, want in_progress with next fence", v2029UploadStateSummary(firstClaim))
		}

		var requeued V2029UploadObject
		processingRequeueNow := time.Now().UTC().Truncate(time.Microsecond)
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			var err error
			requeued, err = NewV2029Queries(tx).RequeueV2029ProcessingFailure(ctx, RequeueV2029ProcessingFailureParams{
				TenantID:            scope.tenantID,
				StoreID:             scope.storeID,
				OutletID:            scope.outletID,
				UploadID:            stockID,
				ExpectedWorkVersion: firstClaim.WorkVersion,
				LeaseOwner:          "processor-a",
				NextAttemptAt:       processingRequeueNow.Add(5 * time.Second),
				FailureCode:         "provider_unavailable",
				UpdatedAt:           processingRequeueNow,
			})
			return err
		}); err != nil {
			t.Fatalf("requeue processing failure: %v", err)
		}
		if requeued.ProcessingState != "queued" || requeued.LeaseOwner.Valid || requeued.WorkVersion != firstClaim.WorkVersion+1 {
			t.Fatalf("processing requeue = %s, want newly fenced unleased queue", v2029UploadStateSummary(requeued))
		}
		setV2029UploadNextAttemptForTest(t, ctx, pool, scope, stockID, time.Now().UTC().Add(-time.Second))

		var expiredClaim V2029UploadObject
		expiredClaimNow := time.Now().UTC().Truncate(time.Microsecond)
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			var err error
			expiredClaim, err = NewV2029Queries(tx).ClaimV2029ProcessingWork(ctx, ClaimV2029ProcessingWorkParams{
				TenantID:            scope.tenantID,
				StoreID:             scope.storeID,
				OutletID:            scope.outletID,
				UploadID:            stockID,
				ExpectedWorkVersion: requeued.WorkVersion,
				LeaseOwner:          "processor-dead",
				LeaseExpiresAt:      expiredClaimNow.Add(2 * time.Minute),
				NowAt:               expiredClaimNow,
			})
			return err
		}); err != nil {
			t.Fatalf("claim processing work with expiring lease: %v", err)
		}
		setV2029UploadLeaseExpiryForTest(t, ctx, pool, scope, stockID, time.Now().UTC().Add(-time.Second))
		var takeover V2029UploadObject
		processingTakeoverNow := time.Now().UTC().Truncate(time.Microsecond)
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			var err error
			takeover, err = NewV2029Queries(tx).TakeOverV2029ExpiredProcessingWork(ctx, TakeOverV2029ExpiredProcessingWorkParams{
				TenantID:            scope.tenantID,
				StoreID:             scope.storeID,
				OutletID:            scope.outletID,
				UploadID:            stockID,
				ExpectedWorkVersion: expiredClaim.WorkVersion,
				LeaseOwner:          "processor-recovery",
				LeaseExpiresAt:      processingTakeoverNow.Add(2 * time.Minute),
				NowAt:               processingTakeoverNow,
			})
			return err
		}); err != nil {
			t.Fatalf("take over expired processing lease: %v", err)
		}
		if takeover.LeaseOwner.String != "processor-recovery" || takeover.WorkVersion != expiredClaim.WorkVersion+1 {
			t.Fatalf("processing takeover = %s, want new owner and fence", v2029UploadStateSummary(takeover))
		}
		staleRequeueNow := time.Now().UTC().Truncate(time.Microsecond)
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).RequeueV2029ProcessingFailure(ctx, RequeueV2029ProcessingFailureParams{
				TenantID:            scope.tenantID,
				StoreID:             scope.storeID,
				OutletID:            scope.outletID,
				UploadID:            stockID,
				ExpectedWorkVersion: expiredClaim.WorkVersion,
				LeaseOwner:          "processor-dead",
				NextAttemptAt:       staleRequeueNow.Add(5 * time.Second),
				FailureCode:         "provider_unavailable",
				UpdatedAt:           staleRequeueNow,
			})
			return err
		}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("expired processor stale requeue error = %v, want pgx.ErrNoRows", err)
		}

		imageID := v2029TestUUID(t)
		imageQueued := prepareV2029ProcessingQueued(t, ctx, pool, scope, imageID, "product_image", now)
		var imageClaim, blocked, blockedClaim, blockedTakeover, released, reclaimed, resumed V2029UploadObject
		imageClaimNow := time.Now().UTC().Truncate(time.Microsecond)
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			queries := NewV2029Queries(tx)
			var err error
			imageClaim, err = queries.ClaimV2029ProcessingWork(ctx, ClaimV2029ProcessingWorkParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				UploadID: imageID, ExpectedWorkVersion: imageQueued.WorkVersion,
				LeaseOwner: "image-a", LeaseExpiresAt: imageClaimNow.Add(2 * time.Minute), NowAt: imageClaimNow,
			})
			if err != nil {
				return err
			}
			blockedAt := time.Now().UTC().Truncate(time.Microsecond)
			blocked, err = queries.MarkV2029UploadProcessingBlocked(ctx, MarkV2029UploadProcessingBlockedParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				UploadID: imageID, ExpectedWorkVersion: imageClaim.WorkVersion,
				LeaseOwner: "image-a", NextAttemptAt: blockedAt.Add(5 * time.Second),
				FailureCode: "public_variants_disabled", UpdatedAt: blockedAt,
			})
			return err
		}); err != nil {
			t.Fatalf("block image processing: %v", err)
		}
		if blocked.ProcessingState != "blocked_by_policy" || blocked.LeaseOwner.Valid {
			t.Fatalf("blocked image row = %s, want due unleased blocked work", v2029UploadStateSummary(blocked))
		}
		setV2029UploadNextAttemptForTest(t, ctx, pool, scope, imageID, time.Now().UTC().Add(-time.Second))
		blockedClaimNow := time.Now().UTC().Truncate(time.Microsecond)
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			queries := NewV2029Queries(tx)
			var err error
			blockedClaim, err = queries.ClaimV2029BlockedImageWork(ctx, ClaimV2029BlockedImageWorkParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				UploadID: imageID, ExpectedWorkVersion: blocked.WorkVersion,
				LeaseOwner: "image-b", LeaseExpiresAt: blockedClaimNow.Add(2 * time.Minute), NowAt: blockedClaimNow,
			})
			return err
		}); err != nil {
			t.Fatalf("claim blocked image work: %v", err)
		}
		setV2029UploadLeaseExpiryForTest(t, ctx, pool, scope, imageID, time.Now().UTC().Add(-time.Second))
		recoveryNow := time.Now().UTC().Truncate(time.Microsecond)
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			queries := NewV2029Queries(tx)
			var err error
			blockedTakeover, err = queries.TakeOverV2029ExpiredBlockedImageWork(ctx, TakeOverV2029ExpiredBlockedImageWorkParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				UploadID: imageID, ExpectedWorkVersion: blockedClaim.WorkVersion,
				LeaseOwner: "image-recovery", LeaseExpiresAt: recoveryNow.Add(2 * time.Minute), NowAt: recoveryNow,
			})
			if err != nil {
				return err
			}
			releasedAt := time.Now().UTC().Truncate(time.Microsecond)
			released, err = queries.ReleaseV2029BlockedImageWork(ctx, ReleaseV2029BlockedImageWorkParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				UploadID: imageID, ExpectedWorkVersion: blockedTakeover.WorkVersion,
				LeaseOwner: "image-recovery", NextAttemptAt: releasedAt.Add(5 * time.Second), UpdatedAt: releasedAt,
			})
			return err
		}); err != nil {
			t.Fatalf("take over crashed blocked lease and release still-disabled image work: %v", err)
		}
		if blockedTakeover.LeaseOwner.String != "image-recovery" || blockedTakeover.WorkVersion != blockedClaim.WorkVersion+1 {
			t.Fatalf("blocked image takeover = %s, want new owner and fence", v2029UploadStateSummary(blockedTakeover))
		}
		if released.LeaseOwner.Valid || released.WorkVersion != blockedTakeover.WorkVersion+1 {
			t.Fatalf("released image work = %s, want unleased next fence", v2029UploadStateSummary(released))
		}
		setV2029UploadNextAttemptForTest(t, ctx, pool, scope, imageID, time.Now().UTC().Add(-time.Second))
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).ResumeV2029BlockedImageProcessing(ctx, ResumeV2029BlockedImageProcessingParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				UploadID: imageID, ExpectedWorkVersion: blockedClaim.WorkVersion,
				LeaseOwner: "image-b", UpdatedAt: time.Now().UTC().Truncate(time.Microsecond),
			})
			return err
		}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("released image stale resume error = %v, want pgx.ErrNoRows", err)
		}
		reclaimNow := time.Now().UTC().Truncate(time.Microsecond)
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			queries := NewV2029Queries(tx)
			var err error
			reclaimed, err = queries.ClaimV2029BlockedImageWork(ctx, ClaimV2029BlockedImageWorkParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				UploadID: imageID, ExpectedWorkVersion: released.WorkVersion,
				LeaseOwner: "image-c", LeaseExpiresAt: reclaimNow.Add(2 * time.Minute), NowAt: reclaimNow,
			})
			if err != nil {
				return err
			}
			resumed, err = queries.ResumeV2029BlockedImageProcessing(ctx, ResumeV2029BlockedImageProcessingParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				UploadID: imageID, ExpectedWorkVersion: reclaimed.WorkVersion,
				LeaseOwner: "image-c", UpdatedAt: time.Now().UTC().Truncate(time.Microsecond),
			})
			return err
		}); err != nil {
			t.Fatalf("reclaim and resume enabled image work: %v", err)
		}
		if resumed.ProcessingState != "in_progress" || resumed.WorkVersion != reclaimed.WorkVersion+1 {
			t.Fatalf("resumed image work = %s, want in_progress next fence", v2029UploadStateSummary(resumed))
		}
		assertImageCompletionRejected := func(label string) {
			t.Helper()
			err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
				_, err := NewV2029Queries(tx).CompleteV2029UploadProcessing(ctx, CompleteV2029UploadProcessingParams{
					TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
					UploadID: imageID, ExpectedWorkVersion: resumed.WorkVersion,
					LeaseOwner: "image-c", ReadyAt: recoveryNow.Add(2 * time.Second),
				})
				return err
			})
			if !errors.Is(err, pgx.ErrNoRows) {
				t.Fatalf("%s image completion error = %v, want pgx.ErrNoRows", label, err)
			}
		}
		assertImageCompletionRejected("zero-variant")
		partialVariantID := v2029TestUUID(t)
		partialHash := sha256.Sum256([]byte("partial-variant:" + imageID))
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO product_image_variant (
				  tenant_id, store_id, outlet_id, variant_id, parent_upload_id,
				  parent_kind, variant_name, content_sha256, width_pixels,
				  height_pixels, public_reference, created_at
				)
				VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid,
				        'product_image', 'thumbnail', $6, 128, 128, 'variant:partial', $7)
			`, scope.tenantID, scope.storeID, scope.outletID, partialVariantID, imageID, partialHash[:], recoveryNow)
			return err
		}); err != nil {
			t.Fatalf("insert partial image variant: %v", err)
		}
		assertImageCompletionRejected("partial-variant")
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			_, err := tx.Exec(ctx, `
				DELETE FROM product_image_variant
				WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid
				  AND variant_id = $4::uuid
			`, scope.tenantID, scope.storeID, scope.outletID, partialVariantID)
			return err
		}); err != nil {
			t.Fatalf("remove partial image variant fixture: %v", err)
		}

		variantIDs := []string{v2029TestUUID(t), v2029TestUUID(t), v2029TestUUID(t)}
		variantHashes := make([][]byte, 3)
		variantOpaqueReferences := make([]string, 3)
		variantStorageReferences := make([][]byte, 3)
		for i := range variantHashes {
			hash := sha256.Sum256([]byte(fmt.Sprintf("variant:%s:%d", imageID, i)))
			variantHashes[i] = hash[:]
			opaque := sha256.Sum256([]byte(fmt.Sprintf("opaque:%s:%d", imageID, i)))
			variantOpaqueReferences[i] = hex.EncodeToString(opaque[:])
			variantStorageReferences[i] = []byte(strings.Repeat(fmt.Sprintf("%d", i+1), 96))
		}
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			queries := NewV2029Queries(tx)
			variants, err := queries.InsertV2029ProductImageVariantSet(ctx, InsertV2029ProductImageVariantSetParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				UploadID: imageID, ExpectedWorkVersion: resumed.WorkVersion, LeaseOwner: "image-c",
				VariantIDs: variantIDs, VariantNames: []string{"thumbnail", "listing", "detail"},
				ContentSHA256s: variantHashes, WidthPixels: []int32{64, 320, 1024},
				HeightPixels: []int32{64, 320, 1024},
				PublicReferences: []string{
					"/variants/staging/" + variantOpaqueReferences[0],
					"/variants/staging/" + variantOpaqueReferences[1],
					"/variants/staging/" + variantOpaqueReferences[2],
				},
				OpaqueReferences: variantOpaqueReferences, StorageReferenceEnvelopes: variantStorageReferences,
				CreatedAt: now.Add(4 * time.Second),
			})
			if err != nil {
				return err
			}
			if len(variants) != 3 {
				return fmt.Errorf("inserted variants = %d, want 3", len(variants))
			}
			ready, err := queries.CompleteV2029UploadProcessing(ctx, CompleteV2029UploadProcessingParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				UploadID: imageID, ExpectedWorkVersion: resumed.WorkVersion,
				LeaseOwner: "image-c", ReadyAt: now.Add(5 * time.Second),
			})
			if err != nil {
				return err
			}
			if ready.State != "ready" || ready.ProcessingState != "complete" {
				return fmt.Errorf("completed image = %s", v2029UploadStateSummary(ready))
			}
			_, err = queries.GetV2029CleanProductImageReadiness(ctx, GetV2029CleanProductImageReadinessParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID, UploadID: imageID,
			})
			return err
		}); err != nil {
			t.Fatalf("persist exact image variants and read ready image: %v", err)
		}
	})

	t.Run("platform discovery and resolution are purpose and row bound", func(t *testing.T) {
		dueID := v2029TestUUID(t)
		leasedID := v2029TestUUID(t)
		due := queueV2029Upload(t, ctx, pool, scope, dueID, "stock_sheet", now)
		leased := queueV2029Upload(t, ctx, pool, scope, leasedID, "stock_sheet", now)
		activeClaimNow := time.Now().UTC().Truncate(time.Microsecond)
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).ClaimV2029ScanWork(ctx, ClaimV2029ScanWorkParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				UploadID: leasedID, ExpectedWorkVersion: leased.WorkVersion,
				LeaseOwner: "scanner-active", LeaseExpiresAt: activeClaimNow.Add(2 * time.Minute), NowAt: activeClaimNow,
			})
			return err
		}); err != nil {
			t.Fatalf("claim active lease fixture: %v", err)
		}

		var candidates []V2029UploadWorkerCandidate
		if err := WithPlatformGlobal(ctx, pool, PlatformContext{
			TenantID: PlatformTenantID, Action: "v2_029_upload_worker_discover",
			RequestID: scope.requestID, ActorID: "service:v2-029-upload-worker",
		}, func(ctx context.Context, tx Tx) error {
			var visibleWithoutLock int
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM upload_object WHERE upload_id = $1::uuid", dueID).Scan(&visibleWithoutLock); err != nil {
				return err
			}
			if visibleWithoutLock != 1 {
				return fmt.Errorf("discover SELECT policy exposed %d due rows without a lock, want 1", visibleWithoutLock)
			}
			var err error
			candidates, err = NewV2029Queries(tx).DiscoverV2029UploadWorkCandidates(ctx, DiscoverV2029UploadWorkCandidatesParams{
				NowAt: now, LimitCount: 1000,
			})
			return err
		}); err != nil {
			t.Fatalf("discover upload work candidates: %v", err)
		}
		if !containsV2029Candidate(candidates, dueID) {
			t.Fatalf("due queued upload %s absent from discovery: %#v", dueID, candidates)
		}
		if containsV2029Candidate(candidates, leasedID) {
			t.Fatalf("actively leased upload %s appeared in discovery", leasedID)
		}
		if due.WorkVersion == 0 {
			t.Fatalf("queued discovery fixture has unexpected zero work version")
		}

		if err := WithPlatformGlobal(ctx, pool, PlatformContext{
			TenantID: PlatformTenantID, Action: "v2_029_upload_worker_resolve",
			RequestID: scope.requestID, ActorID: "service:v2-029-upload-worker",
		}, func(ctx context.Context, tx Tx) error {
			queries := NewV2029Queries(tx)
			if err := queries.SetV2029UploadWorkerContext(ctx, dueID); err != nil {
				return err
			}
			resolved, err := queries.ResolveV2029UploadWorkerScope(ctx, dueID)
			if err != nil {
				return err
			}
			if resolved.UploadID != dueID || resolved.TenantID != scope.tenantID {
				return fmt.Errorf("resolved worker scope = %#v", resolved)
			}
			_, err = queries.ResolveV2029UploadWorkerScope(ctx, leasedID)
			if !errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("resolve upload outside row-bound context error = %v, want pgx.ErrNoRows", err)
			}
			return nil
		}); err != nil {
			t.Fatalf("resolve exact worker scope: %v", err)
		}
	})

	t.Run("invalid durable worker states are rejected before discovery", func(t *testing.T) {
		stockUploadID := v2029TestUUID(t)
		processing := prepareV2029ProcessingQueued(t, ctx, pool, scope, stockUploadID, "stock_sheet", now)

		err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			_, err := tx.Exec(ctx, `
				UPDATE upload_object
				SET processing_state = 'blocked_by_policy', updated_at = $5
				WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3 AND upload_id = $4
			`, scope.tenantID, scope.storeID, scope.outletID, stockUploadID, now.Add(time.Minute))
			return err
		})
		assertV2029PGCode(t, err, "23514", "stock-sheet blocked worker state")

		var persistedProcessingState string
		var persistedWorkVersion int64
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			return tx.QueryRow(ctx, `
				SELECT processing_state, work_version
				FROM upload_object
				WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3 AND upload_id = $4
			`, scope.tenantID, scope.storeID, scope.outletID, stockUploadID).Scan(&persistedProcessingState, &persistedWorkVersion)
		}); err != nil {
			t.Fatalf("read worker state after rejected mutation: %v", err)
		}
		if persistedProcessingState != "queued" || persistedWorkVersion != processing.WorkVersion {
			t.Fatalf("rejected worker mutation persisted state=%s work_version=%d, want queued/%d", persistedProcessingState, persistedWorkVersion, processing.WorkVersion)
		}
	})
}

func TestV2029GuardProvisioning(t *testing.T) {
	ctx, pool := openV2029UploadIntegrationPool(t)
	scope := insertV2029UploadTestScope(t, ctx, pool)
	now := time.Now().UTC().Truncate(time.Microsecond)

	t.Run("healthy missing snapshot is empty and remains scope local", func(t *testing.T) {
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			guards, err := NewV2029Queries(tx).ListV2029UploadGuardSnapshot(ctx, ListV2029UploadGuardSnapshotParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
			})
			if err != nil {
				return err
			}
			if len(guards) != 0 {
				return fmt.Errorf("missing guard snapshot returned %d rows, want empty", len(guards))
			}
			return nil
		}); err != nil {
			t.Fatalf("read healthy missing guard snapshot: %v", err)
		}
	})

	t.Run("scoped provisioning is idempotent and does not invent other outlets", func(t *testing.T) {
		var first, second V2029UploadGuardPolicy
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			queries := NewV2029Queries(tx)
			var err error
			first, err = queries.UpsertV2029UploadGuardPolicy(ctx, UpsertV2029UploadGuardPolicyParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				GuardKey: "uploads.scan.enforce", Enabled: true,
				UpdatedByActorID: scope.actorID, UpdatedAt: now,
			})
			if err != nil {
				return err
			}
			second, err = queries.UpsertV2029UploadGuardPolicy(ctx, UpsertV2029UploadGuardPolicyParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				GuardKey: "uploads.scan.enforce", Enabled: true,
				UpdatedByActorID: scope.actorID, UpdatedAt: now.Add(time.Second),
			})
			return err
		}); err != nil {
			t.Fatalf("idempotent guard provisioning: %v", err)
		}
		if first.GuardKey != "uploads.scan.enforce" || !first.Enabled || !second.Enabled || !second.CreatedAt.Equal(first.CreatedAt) {
			t.Fatalf("guard upsert rows = first %#v second %#v", first, second)
		}

		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			guards, err := NewV2029Queries(tx).ListV2029UploadGuardSnapshot(ctx, ListV2029UploadGuardSnapshotParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.otherOutlet,
			})
			if err != nil {
				return err
			}
			if len(guards) != 0 {
				return fmt.Errorf("other outlet guard snapshot returned %#v, want empty", guards)
			}
			return nil
		}); err != nil {
			t.Fatalf("read other outlet guard snapshot: %v", err)
		}
	})

	t.Run("malformed provisioning and dependency errors roll back", func(t *testing.T) {
		invalidErr := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			_, err := NewV2029Queries(tx).UpsertV2029UploadGuardPolicy(ctx, UpsertV2029UploadGuardPolicyParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				GuardKey: "uploads.scan.disable", Enabled: false,
				UpdatedByActorID: scope.actorID, UpdatedAt: now,
			})
			return err
		})
		assertV2029PGCode(t, invalidErr, "23514", "invalid guard key")

		rollbackKey := "uploads.emergency_pause"
		rollbackErr := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			if _, err := NewV2029Queries(tx).UpsertV2029UploadGuardPolicy(ctx, UpsertV2029UploadGuardPolicyParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
				GuardKey: rollbackKey, Enabled: true,
				UpdatedByActorID: scope.actorID, UpdatedAt: now,
			}); err != nil {
				return err
			}
			return errors.New("synthetic guard dependency failure")
		})
		if rollbackErr == nil || !strings.Contains(rollbackErr.Error(), "synthetic guard dependency failure") {
			t.Fatalf("guard dependency rollback error = %v", rollbackErr)
		}
		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			guards, err := NewV2029Queries(tx).ListV2029UploadGuardSnapshot(ctx, ListV2029UploadGuardSnapshotParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
			})
			if err != nil {
				return err
			}
			for _, guard := range guards {
				if guard.GuardKey == rollbackKey {
					return fmt.Errorf("rolled-back guard unexpectedly persisted: %#v", guard)
				}
			}
			return nil
		}); err != nil {
			t.Fatalf("verify guard dependency rollback: %v", err)
		}

		var noContext int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM upload_guard_policy WHERE tenant_id = $1::uuid", scope.tenantID).Scan(&noContext); err != nil {
			t.Fatalf("read guard policy without context: %v", err)
		}
		if noContext != 0 {
			t.Fatalf("guard tenant context leaked into pool: visible rows = %d, want 0", noContext)
		}

		if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
			cancelledCtx, cancel := context.WithCancel(ctx)
			cancel()
			_, readErr := NewV2029Queries(tx).ListV2029UploadGuardSnapshot(cancelledCtx, ListV2029UploadGuardSnapshotParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
			})
			if readErr == nil {
				return errors.New("cancelled guard read unexpectedly succeeded")
			}
			return nil
		}); err != nil {
			t.Fatalf("guard dependency failure behavior: %v", err)
		}
	})
}

func openV2029UploadIntegrationPool(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		requireRLSIntegrationDatabaseOrSkip(t)
	}
	ctx := context.Background()
	runMigrations(t, dsn)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect V2-029 integration database: %v", err)
	}
	pool.Config().MaxConns = 8
	t.Cleanup(pool.Close)
	assertRLSRoleCannotBypass(t, ctx, pool)
	return ctx, pool
}

func insertV2029UploadTestScope(t *testing.T, ctx context.Context, pool *pgxpool.Pool) v2029UploadTestScope {
	t.Helper()
	scope := v2029UploadTestScope{
		tenantID:     v2029TestUUID(t),
		storeID:      v2029TestUUID(t),
		outletID:     v2029TestUUID(t),
		otherOutlet:  v2029TestUUID(t),
		actorID:      v2029TestUUID(t),
		otherActorID: v2029TestUUID(t),
		requestID:    v2029TestUUID(t),
	}
	actorHash := sha256.Sum256([]byte("v2-029-actor:" + scope.actorID))
	otherActorHash := sha256.Sum256([]byte("v2-029-actor:" + scope.otherActorID))
	if _, err := pool.Exec(ctx, `
		INSERT INTO auth_actor_identity (
			actor_id, kratos_identity_id_hash, actor_type, status, created_at, updated_at
		) VALUES
			($1::uuid, $2::bytea, 'tenant_member', 'active', now(), now()),
			($3::uuid, $4::bytea, 'tenant_member', 'active', now(), now())
	`, scope.actorID, actorHash[:], scope.otherActorID, otherActorHash[:]); err != nil {
		t.Fatalf("insert V2-029 actor identities: %v", err)
	}
	if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO store (tenant_id, store_id, name, status, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, 'V2-029 integration store', 'active', now(), now())
		`, scope.tenantID, scope.storeID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO outlet (tenant_id, store_id, outlet_id, name, status, created_at, updated_at)
			VALUES
				($1::uuid, $2::uuid, $3::uuid, 'V2-029 primary outlet', 'active', now(), now()),
				($1::uuid, $2::uuid, $4::uuid, 'V2-029 other outlet', 'active', now(), now())
		`, scope.tenantID, scope.storeID, scope.outletID, scope.otherOutlet)
		return err
	}); err != nil {
		t.Fatalf("insert V2-029 tenant/store/outlet scope: %v", err)
	}
	return scope
}

func v2029TenantContext(scope v2029UploadTestScope) TenantContext {
	return TenantContext{
		TenantID:  scope.tenantID,
		RequestID: scope.requestID,
		ActorID:   scope.actorID,
	}
}

func createV2029RequestedUpload(
	ctx context.Context,
	tx Tx,
	scope v2029UploadTestScope,
	outletID string,
	uploadID string,
	kind string,
	createdAt time.Time,
) (V2029UploadObject, error) {
	declaredType := "text/csv"
	filename := "stock.csv"
	if kind == "product_image" {
		declaredType = "image/jpeg"
		filename = "product.jpg"
	}
	return NewV2029Queries(tx).CreateV2029UploadObject(ctx, CreateV2029UploadObjectParams{
		TenantID:                 scope.tenantID,
		StoreID:                  scope.storeID,
		OutletID:                 outletID,
		UploadID:                 uploadID,
		Kind:                     kind,
		OriginalFilename:         filename,
		DeclaredContentType:      declaredType,
		StorageReferenceEnvelope: []byte("sealed:v1:pending:" + uploadID),
		UploadedByActorID:        scope.actorID,
		CreatedAt:                createdAt,
	})
}

func queueV2029Upload(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	scope v2029UploadTestScope,
	uploadID string,
	kind string,
	now time.Time,
) V2029UploadObject {
	t.Helper()
	var queued V2029UploadObject
	if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
		queries := NewV2029Queries(tx)
		created, err := createV2029RequestedUpload(ctx, tx, scope, scope.outletID, uploadID, kind, now.Add(-5*time.Minute))
		if err != nil {
			return err
		}
		uploaded, err := queries.MarkV2029UploadUploaded(ctx, MarkV2029UploadUploadedParams{
			TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
			UploadID: uploadID, UploadedByActorID: scope.actorID,
			ExpectedWorkVersion: created.WorkVersion, UploadedAt: now.Add(-4 * time.Minute),
		})
		if err != nil {
			return err
		}
		contentHash := sha256.Sum256([]byte("v2-029-final:" + uploadID))
		detectedType := "text/csv"
		if kind == "product_image" {
			detectedType = "image/jpeg"
		}
		finalized, err := queries.MarkV2029UploadFinalizePending(ctx, MarkV2029UploadFinalizePendingParams{
			TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
			UploadID: uploadID, ExpectedWorkVersion: uploaded.WorkVersion,
			DetectedContentType: detectedType, FinalSizeBytes: 256,
			ContentSHA256: contentHash[:], StorageReferenceEnvelope: []byte("sealed:v1:finalized:" + uploadID),
			FinalizedAt: now.Add(-3 * time.Minute),
		})
		if err != nil {
			return err
		}
		queued, err = queries.QueueV2029UploadForScan(ctx, QueueV2029UploadForScanParams{
			TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
			UploadID: uploadID, ExpectedWorkVersion: finalized.WorkVersion,
			UpdatedAt: now.Add(-2 * time.Minute),
		})
		return err
	}); err != nil {
		t.Fatalf("create queued V2-029 upload %s: %v", uploadID, err)
	}
	return queued
}

func prepareV2029ProcessingQueued(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	scope v2029UploadTestScope,
	uploadID string,
	kind string,
	now time.Time,
) V2029UploadObject {
	t.Helper()
	queued := queueV2029Upload(t, ctx, pool, scope, uploadID, kind, now)
	var processing V2029UploadObject
	if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
		queries := NewV2029Queries(tx)
		claimNow := time.Now().UTC().Truncate(time.Microsecond)
		claimed, err := queries.ClaimV2029ScanWork(ctx, ClaimV2029ScanWorkParams{
			TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
			UploadID: uploadID, ExpectedWorkVersion: queued.WorkVersion,
			LeaseOwner: "scanner-prepare", LeaseExpiresAt: claimNow.Add(2 * time.Minute), NowAt: claimNow,
		})
		if err != nil {
			return err
		}
		processing, err = queries.MarkV2029UploadScanClean(ctx, MarkV2029UploadScanCleanParams{
			TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: scope.outletID,
			UploadID: uploadID, ExpectedWorkVersion: claimed.WorkVersion,
			LeaseOwner: "scanner-prepare", UpdatedAt: time.Now().UTC().Truncate(time.Microsecond),
		})
		return err
	}); err != nil {
		t.Fatalf("prepare queued processing upload %s: %v", uploadID, err)
	}
	return processing
}

func setV2029UploadLeaseExpiryForTest(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	scope v2029UploadTestScope,
	uploadID string,
	expiresAt time.Time,
) {
	t.Helper()
	if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE upload_object
			SET lease_expires_at = $5
			WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3 AND upload_id = $4
		`, scope.tenantID, scope.storeID, scope.outletID, uploadID, expiresAt)
		return err
	}); err != nil {
		t.Fatalf("set V2-029 test lease expiry: %v", err)
	}
}

func setV2029UploadNextAttemptForTest(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	scope v2029UploadTestScope,
	uploadID string,
	nextAttemptAt time.Time,
) {
	t.Helper()
	if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE upload_object
			SET next_attempt_at = $5
			WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3 AND upload_id = $4
		`, scope.tenantID, scope.storeID, scope.outletID, uploadID, nextAttemptAt)
		return err
	}); err != nil {
		t.Fatalf("set V2-029 test next-attempt time: %v", err)
	}
}

func assertV2029SafeMetadataShape(t *testing.T) {
	t.Helper()
	typ := reflect.TypeOf(V2029UploadSafeMetadata{})
	for i := 0; i < typ.NumField(); i++ {
		name := strings.ToLower(typ.Field(i).Name)
		for _, forbidden := range []string{"storage", "envelope", "lease", "signed", "publicreference"} {
			if strings.Contains(name, forbidden) {
				t.Fatalf("safe metadata exposes forbidden field %q", typ.Field(i).Name)
			}
		}
	}
}

func containsV2029Candidate(candidates []V2029UploadWorkerCandidate, uploadID string) bool {
	for _, candidate := range candidates {
		if candidate.UploadID == uploadID {
			return true
		}
	}
	return false
}

func v2029UploadStateSummary(upload V2029UploadObject) string {
	return fmt.Sprintf(
		"upload=%s state=%s scan=%s processing=%s fence=%d attempts=%d lease_valid=%t lease_owner=%q",
		upload.UploadID,
		upload.State,
		upload.ScanState,
		upload.ProcessingState,
		upload.WorkVersion,
		upload.AttemptCount,
		upload.LeaseOwner.Valid,
		upload.LeaseOwner.String,
	)
}

func assertV2029PGCode(t *testing.T, err error, wantCode string, operation string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s succeeded, want PostgreSQL error %s", operation, wantCode)
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("%s error = %v, want PostgreSQL error %s", operation, err, wantCode)
	}
	if pgErr.Code != wantCode {
		t.Fatalf("%s PostgreSQL code = %s (%v), want %s", operation, pgErr.Code, pgErr, wantCode)
	}
}

func v2029TestUUID(t *testing.T) string {
	t.Helper()
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		t.Fatalf("generate V2-029 test UUID: %v", err)
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(raw[:])
	return encoded[0:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:32]
}
