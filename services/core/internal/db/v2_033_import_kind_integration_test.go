//go:build integration

package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/zapna/core/internal/databasemigrate"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

const (
	v2033ImportKindPreCompatibilityHead int64 = 202607260030
	v2033ImportKindMigrationFile              = "202607280033_v2_033_import_kind.sql"
)

func TestV2033ImportKindCompatibility(t *testing.T) {
	ctx := context.Background()
	migrationDir, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatal(err)
	}
	t.Run("exact pre-compatibility upgrade", func(t *testing.T) {
		v2033ExerciseImportKindUpgrade(t, ctx, migrationDir)
	})

	pool, cleanup, err := integrationdb.OpenMigratedHead(ctx, migrationDir, "v2033-import-kind")
	if err != nil {
		t.Fatalf("open V2-033 import-kind fixture: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean V2-033 import-kind fixture: %v", err)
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

	scope := insertV2029UploadTestScope(t, ctx, pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	stockUploadID := v2029TestUUID(t)
	freshUploadID := v2029TestUUID(t)
	productUploadID := v2029TestUUID(t)
	queueV2029Upload(t, ctx, pool, scope, stockUploadID, "stock_sheet", now)
	queueV2029Upload(t, ctx, pool, scope, freshUploadID, "fresh_produce_sheet", now.Add(time.Second))
	queueV2029Upload(t, ctx, pool, scope, productUploadID, "product_image", now.Add(2*time.Second))

	stockRunID := v2029TestUUID(t)
	freshRunID := v2029TestUUID(t)
	stockChecksum := v2033ImportKindChecksum(stockUploadID)
	freshChecksum := v2033ImportKindChecksum(freshUploadID)

	if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
		queries := New(tx)
		created, err := queries.CreateImportParseRun(ctx, tx, v2033ImportKindV1Params(
			t, scope, stockRunID, stockUploadID, stockChecksum,
		))
		if err != nil {
			return err
		}
		if created != mustV2033UUID(t, stockRunID) {
			return fmt.Errorf("v1 create returned parse run %v", created)
		}
		legacy, err := queries.GetImportParseRun(ctx, tx, GetImportParseRunParams{
			TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, scope.storeID),
			OutletID: mustV2033UUID(t, scope.outletID), ParseRunID: mustV2033UUID(t, stockRunID),
		})
		if err != nil {
			return err
		}
		if legacy.State != "created" || legacy.Version != 1 {
			return fmt.Errorf("v1 projection state/version = %s/%d", legacy.State, legacy.Version)
		}
		projected, err := queries.GetImportParseRunV2(ctx, tx, v2033ImportKindGetParams(t, scope, stockRunID))
		if err != nil {
			return err
		}
		if projected.ImportKind != "stock_sheet" || projected.UploadSha256 != stockChecksum {
			return fmt.Errorf("v1 bridge projected kind/checksum = %s/%s", projected.ImportKind, projected.UploadSha256)
		}
		return nil
	}); err != nil {
		t.Fatalf("old-shape insert bridge: %v", err)
	}

	if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
		created, err := New(tx).CreateImportParseRunV2(ctx, tx, v2033ImportKindV2Params(
			t, scope, freshRunID, freshUploadID, freshChecksum, "fresh_produce_sheet",
		))
		if err != nil {
			return err
		}
		if created.ParseRunID != mustV2033UUID(t, freshRunID) || created.ImportKind != "fresh_produce_sheet" {
			return fmt.Errorf("v2 create returned %v/%s", created.ParseRunID, created.ImportKind)
		}
		return nil
	}); err != nil {
		t.Fatalf("v2 exact-lineage insert: %v", err)
	}

	for _, test := range []struct {
		name, uploadID, checksum, kind string
	}{
		{"bare checksum", stockUploadID, strings.TrimPrefix(stockChecksum, "sha256:"), "stock_sheet"},
		{"uppercase checksum", stockUploadID, strings.ToUpper(stockChecksum), "stock_sheet"},
		{"checksum mismatch", stockUploadID, freshChecksum, "stock_sheet"},
		{"kind mismatch", freshUploadID, freshChecksum, "stock_sheet"},
		{"blank kind", freshUploadID, freshChecksum, ""},
		{"product lineage", productUploadID, v2033ImportKindChecksum(productUploadID), "product_image"},
		{"unknown kind", freshUploadID, freshChecksum, "unknown_sheet"},
	} {
		t.Run(test.name, func(t *testing.T) {
			runID := v2029TestUUID(t)
			err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
				_, err := New(tx).CreateImportParseRunV2(ctx, tx, v2033ImportKindV2Params(
					t, scope, runID, test.uploadID, test.checksum, test.kind,
				))
				return err
			})
			assertV2033ImportKindRejected(t, err)
			var count int
			if err := adminDB.QueryRowContext(ctx,
				`SELECT count(*) FROM public.stock_import_parse_run WHERE parse_run_id=$1::uuid`,
				runID,
			).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 0 {
				t.Fatalf("rejected insert left %d parse runs", count)
			}
		})
	}

	runtimeUpdateErr := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE public.stock_import_parse_run
			SET import_kind='fresh_produce_sheet', version=version+1, updated_at=clock_timestamp()
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND parse_run_id=$4::uuid
		`, scope.tenantID, scope.storeID, scope.outletID, stockRunID)
		return err
	})
	var runtimeUpdatePostgresErr *pgconn.PgError
	if !errors.As(runtimeUpdateErr, &runtimeUpdatePostgresErr) ||
		runtimeUpdatePostgresErr.Code != "42501" {
		t.Fatalf("runtime kind update error = %v", runtimeUpdateErr)
	}
	if _, err := adminDB.ExecContext(ctx, `
		UPDATE public.stock_import_parse_run
		SET import_kind='fresh_produce_sheet', version=version+1, updated_at=clock_timestamp()
		WHERE parse_run_id=$1::uuid
	`, stockRunID); err == nil || !strings.Contains(err.Error(), "immutable identity or lineage") {
		t.Fatalf("migration-owner kind update error = %v", err)
	}

	if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
		_, err := New(tx).CreateImportParseRunV2(ctx, tx, v2033ImportKindV2Params(
			t, scope, stockRunID, freshUploadID, freshChecksum, "fresh_produce_sheet",
		))
		return err
	}); err == nil {
		t.Fatal("same-ID conflicting retry unexpectedly replaced the accepted row")
	}
	var persistedKind string
	if err := adminDB.QueryRowContext(ctx,
		`SELECT import_kind FROM public.stock_import_parse_run WHERE parse_run_id=$1::uuid`,
		stockRunID,
	).Scan(&persistedKind); err != nil {
		t.Fatal(err)
	}
	if persistedKind != "stock_sheet" {
		t.Fatalf("same-ID retry changed kind to %s", persistedKind)
	}

	concurrentRunID := v2029TestUUID(t)
	var wait sync.WaitGroup
	results := make(chan error, 2)
	for _, attempt := range []struct {
		uploadID, checksum, kind string
	}{
		{stockUploadID, stockChecksum, "stock_sheet"},
		{freshUploadID, freshChecksum, "fresh_produce_sheet"},
	} {
		wait.Add(1)
		go func(attempt struct{ uploadID, checksum, kind string }) {
			defer wait.Done()
			results <- WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
				_, err := New(tx).CreateImportParseRunV2(ctx, tx, v2033ImportKindV2Params(
					t, scope, concurrentRunID, attempt.uploadID, attempt.checksum, attempt.kind,
				))
				return err
			})
		}(attempt)
	}
	wait.Wait()
	close(results)
	successes := 0
	for result := range results {
		if result == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("concurrent conflicting inserts succeeded %d times, want one", successes)
	}
	var concurrentCount int
	if err := adminDB.QueryRowContext(ctx, `
		SELECT count(*)
		FROM public.stock_import_parse_run
		WHERE parse_run_id=$1::uuid
		  AND import_kind IN ('stock_sheet','fresh_produce_sheet')
	`, concurrentRunID).Scan(&concurrentCount); err != nil {
		t.Fatal(err)
	}
	if concurrentCount != 1 {
		t.Fatalf("concurrent conflicting inserts left %d rows", concurrentCount)
	}

	if err := v2033ExerciseImportKindV2Lifecycle(t, ctx, pool, scope, stockRunID, freshRunID); err != nil {
		t.Fatal(err)
	}

	workerTx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = workerTx.Rollback(context.Background()) }()
	for key, value := range map[string]string{
		"app.tenant_id":           "00000000-0000-0000-0000-000000000000",
		"app.actor_id":            "service:v2-033-import-parser-worker",
		"app.platform_action":     "v2_033_import_parse_run_resolve",
		"app.import_parse_run_id": stockRunID,
	} {
		if _, err := workerTx.Exec(ctx, `SELECT set_config($1,$2,true)`, key, value); err != nil {
			t.Fatal(err)
		}
	}
	workerQueries := New(workerTx)
	resolvedV2, err := workerQueries.ResolveImportParseRunWorkerScopeV2(
		ctx,
		workerTx,
		mustV2033UUID(t, stockRunID),
	)
	if err != nil {
		t.Fatal(err)
	}
	if resolvedV2.ImportKind != "stock_sheet" || resolvedV2.State != "staged" || resolvedV2.Version != 4 {
		t.Fatalf("v2 worker resolve kind/state/version = %s/%s/%d", resolvedV2.ImportKind, resolvedV2.State, resolvedV2.Version)
	}
	resolvedV1, err := workerQueries.ResolveImportParseRunWorkerScope(
		ctx,
		workerTx,
		mustV2033UUID(t, stockRunID),
	)
	if err != nil {
		t.Fatal(err)
	}
	if resolvedV1.State != "staged" || resolvedV1.Version != 4 {
		t.Fatalf("v1 worker resolve state/version = %s/%d", resolvedV1.State, resolvedV1.Version)
	}
	if err := workerTx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	wrongTenantID := v2029TestUUID(t)
	wrongStoreID := v2029TestUUID(t)
	for _, test := range []struct {
		name              string
		contextTenantID   string
		tenantID, storeID string
		outletID          string
	}{
		{"tenant", wrongTenantID, wrongTenantID, scope.storeID, scope.outletID},
		{"store", scope.tenantID, scope.tenantID, wrongStoreID, scope.outletID},
		{"outlet", scope.tenantID, scope.tenantID, scope.storeID, scope.otherOutlet},
	} {
		tenantContext := v2029TenantContext(scope)
		tenantContext.TenantID = test.contextTenantID
		err := WithTenant(ctx, pool, tenantContext, func(ctx context.Context, tx Tx) error {
			_, err := New(tx).GetImportParseRunV2(ctx, tx, GetImportParseRunV2Params{
				TenantID: mustV2033UUID(t, test.tenantID), StoreID: mustV2033UUID(t, test.storeID),
				OutletID: mustV2033UUID(t, test.outletID), ParseRunID: mustV2033UUID(t, stockRunID),
			})
			return err
		})
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("cross-%s get error = %v, want pgx.ErrNoRows", test.name, err)
		}
	}
	if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
		queries := New(tx)
		if _, err := queries.TransitionImportParseRunV2(ctx, tx, TransitionImportParseRunV2Params{
			TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, wrongStoreID),
			OutletID: mustV2033UUID(t, scope.outletID), ParseRunID: mustV2033UUID(t, stockRunID),
			FromState: "staged", ToState: "superseded", ExpectedVersion: 4,
		}); !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("cross-store transition error = %v", err)
		}
		if _, err := queries.ClaimImportParseRunForParsingV2(ctx, tx, ClaimImportParseRunForParsingV2Params{
			TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, scope.storeID),
			OutletID: mustV2033UUID(t, scope.otherOutlet),
		}); !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("cross-outlet claim error = %v", err)
		}
		if _, err := queries.FinalizeImportParseRunCountsV2(ctx, tx, FinalizeImportParseRunCountsV2Params{
			TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, wrongStoreID),
			OutletID: mustV2033UUID(t, scope.outletID), ParseRunID: mustV2033UUID(t, freshRunID),
			ExpectedVersion: 4, RowCountTotal: 0,
		}); !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("cross-store finalize error = %v", err)
		}
		if _, err := queries.GetImportParserHandoffCountsV2(ctx, tx, GetImportParserHandoffCountsV2Params{
			TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, wrongStoreID),
			OutletID: mustV2033UUID(t, scope.outletID), ParseRunID: mustV2033UUID(t, stockRunID),
		}); !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("cross-store handoff error = %v", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	v2033AssertImportKindCatalog(t, ctx, adminDB)
	reapplyPassword := strings.ReplaceAll(v2029TestUUID(t), "-", "")
	if _, err := adminDB.ExecContext(
		ctx,
		"ALTER ROLE zapna_core_migrator PASSWORD '"+reapplyPassword+"'",
	); err != nil {
		t.Fatalf("prepare repository-head reapply identity: %v", err)
	}
	reapplyURL, err := url.Parse(strings.TrimSpace(os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")))
	if err != nil {
		t.Fatalf("parse repository-head reapply URL: %v", err)
	}
	reapplyURL.User = url.UserPassword("zapna_core_migrator", reapplyPassword)
	reapplyURL.Path = "/" + databaseName
	canonicalTestURL, err := url.Parse(strings.TrimSpace(os.Getenv("ZAPNA_TEST_DATABASE_URL")))
	if err != nil {
		t.Fatalf("parse canonical test database URL: %v", err)
	}
	canonicalTestDatabase := strings.Trim(canonicalTestURL.Path, "/")
	if canonicalTestDatabase != "zapna_test" {
		t.Fatalf("canonical test database = %q, want zapna_test", canonicalTestDatabase)
	}
	if err := databasemigrate.Up(ctx, reapplyURL.String(), migrationDir); err != nil {
		t.Fatalf("reapply committed repository head: %v", err)
	}
	siblingRows, err := adminDB.QueryContext(ctx, `
		SELECT datname
		FROM pg_catalog.pg_database
		WHERE datallowconn AND datname <> current_database()
		ORDER BY datname
	`)
	if err != nil {
		t.Fatalf("inspect repository-head reapply boundary: %v", err)
	}
	expectedSiblings := map[string]bool{
		"postgres":            false,
		"template1":           false,
		canonicalTestDatabase: false,
	}
	for siblingRows.Next() {
		var sibling string
		if err := siblingRows.Scan(&sibling); err != nil {
			_ = siblingRows.Close()
			t.Fatalf("scan repository-head reapply boundary: %v", err)
		}
		if _, expected := expectedSiblings[sibling]; !expected {
			_ = siblingRows.Close()
			t.Fatalf("unexpected repository-head reapply sibling %q", sibling)
		}
		siblingURL := *reapplyURL
		siblingURL.Path = "/" + sibling
		siblingURL.RawPath = ""
		siblingConfig, err := pgx.ParseConfig(siblingURL.String())
		if err != nil {
			_ = siblingRows.Close()
			t.Fatalf("build repository-head sibling probe for %q: %v", sibling, err)
		}
		siblingDB := stdlib.OpenDB(*siblingConfig)
		siblingDB.SetMaxOpenConns(1)
		probeContext, cancel := context.WithTimeout(ctx, 3*time.Second)
		probeErr := siblingDB.PingContext(probeContext)
		cancel()
		_ = siblingDB.Close()
		var postgresErr *pgconn.PgError
		if probeErr == nil {
			_ = siblingRows.Close()
			t.Fatalf("repository-head fixture migrator connected to sibling %q", sibling)
		}
		if !errors.As(probeErr, &postgresErr) || (postgresErr.Code != "28000" && postgresErr.Code != "28P01") {
			_ = siblingRows.Close()
			t.Fatalf("repository-head sibling %q rejected outside HBA/auth boundary: %v", sibling, probeErr)
		}
		expectedSiblings[sibling] = true
	}
	if err := siblingRows.Close(); err != nil {
		t.Fatalf("close repository-head reapply boundary: %v", err)
	}
	for sibling, present := range expectedSiblings {
		if !present {
			t.Fatalf("required repository-head reapply sibling %q is absent", sibling)
		}
	}
	v2033AssertImportKindCatalog(t, ctx, adminDB)
	err = integrationdb.DownOneAtExactHeadForFixture(ctx, adminDB, migrationDir, 202607280033)
	var postgresErr *pgconn.PgError
	if !errors.As(err, &postgresErr) || postgresErr.Message != "v2_033_import_kind_expand_only" {
		t.Fatalf("expand-only Down error = %v", err)
	}
	v2033AssertImportKindCatalog(t, ctx, adminDB)
	var afterDownKind string
	if err := adminDB.QueryRowContext(ctx,
		`SELECT import_kind FROM public.stock_import_parse_run WHERE parse_run_id=$1::uuid`,
		stockRunID,
	).Scan(&afterDownKind); err != nil {
		t.Fatal(err)
	}
	if afterDownKind != "stock_sheet" {
		t.Fatalf("failed Down changed persisted kind to %s", afterDownKind)
	}
}

func v2033ExerciseImportKindUpgrade(t *testing.T, ctx context.Context, migrationDir string) {
	t.Helper()
	preCompatibilityDir := v2033PreCompatibilityMigrationDir(t, migrationDir)
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		ctx,
		preCompatibilityDir,
		"v2033-import-kind-upgrade",
	)
	if err != nil {
		t.Fatalf("open exact pre-compatibility fixture: %v", err)
	}
	defer func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean exact pre-compatibility fixture: %v", err)
		}
	}()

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
	defer adminDB.Close()

	var preCompatibilityHead int64
	if err := adminDB.QueryRowContext(ctx, `
		SELECT version_id
		FROM public.goose_db_version
		WHERE is_applied
		ORDER BY id DESC
		LIMIT 1
	`).Scan(&preCompatibilityHead); err != nil {
		t.Fatal(err)
	}
	if preCompatibilityHead != v2033ImportKindPreCompatibilityHead {
		t.Fatalf(
			"pre-compatibility fixture head = %d, want %d",
			preCompatibilityHead,
			v2033ImportKindPreCompatibilityHead,
		)
	}

	scope := insertV2029UploadTestScope(t, ctx, pool)
	crossTenantScope := insertV2029UploadTestScope(t, ctx, pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	stockUploadID := v2029TestUUID(t)
	freshUploadID := v2029TestUUID(t)
	productUploadID := v2029TestUUID(t)
	crossTenantUploadID := v2029TestUUID(t)
	crossOutletUploadID := v2029TestUUID(t)
	queueV2029Upload(t, ctx, pool, scope, stockUploadID, "stock_sheet", now)
	queueV2029Upload(t, ctx, pool, scope, freshUploadID, "fresh_produce_sheet", now.Add(time.Second))
	queueV2029Upload(t, ctx, pool, scope, productUploadID, "product_image", now.Add(2*time.Second))
	queueV2029Upload(
		t,
		ctx,
		pool,
		crossTenantScope,
		crossTenantUploadID,
		"stock_sheet",
		now.Add(3*time.Second),
	)
	v2033QueueUploadAtOutlet(
		t,
		ctx,
		pool,
		scope,
		scope.otherOutlet,
		crossOutletUploadID,
		"stock_sheet",
		now.Add(4*time.Second),
	)

	stockRunID := v2029TestUUID(t)
	freshRunID := v2029TestUUID(t)
	if _, err := adminDB.ExecContext(ctx, `
		INSERT INTO public.stock_import_parse_run (
			tenant_id, store_id, outlet_id, parse_run_id, upload_id,
			upload_sha256, parser_version, state, source_format,
			started_by_actor_id, created_at, updated_at
		) VALUES
			($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6,'v2-033-upgrade','created','csv',$7,now(),now()),
			($1::uuid,$2::uuid,$3::uuid,$8::uuid,$9::uuid,$10,'v2-033-upgrade','created','csv',$7,now(),now())
	`,
		scope.tenantID,
		scope.storeID,
		scope.outletID,
		stockRunID,
		stockUploadID,
		v2033ImportKindChecksum(stockUploadID),
		scope.actorID,
		freshRunID,
		freshUploadID,
		v2033ImportKindChecksum(freshUploadID),
	); err != nil {
		t.Fatalf("seed valid legacy parse runs: %v", err)
	}

	upSQL := v2033ImportKindUpSQL(t, migrationDir)
	invalidCases := []struct {
		name     string
		uploadID string
		checksum string
		prepare  func(*sql.Tx) error
	}{
		{
			name:     "missing upload",
			uploadID: v2029TestUUID(t),
			checksum: v2033ImportKindChecksum(v2029TestUUID(t)),
		},
		{
			name:     "cross tenant upload",
			uploadID: crossTenantUploadID,
			checksum: v2033ImportKindChecksum(crossTenantUploadID),
		},
		{
			name:     "cross store outlet upload",
			uploadID: crossOutletUploadID,
			checksum: v2033ImportKindChecksum(crossOutletUploadID),
		},
		{
			name:     "product image upload",
			uploadID: productUploadID,
			checksum: v2033ImportKindChecksum(productUploadID),
		},
		{
			name:     "checksum mismatch",
			uploadID: stockUploadID,
			checksum: v2033ImportKindChecksum(freshUploadID),
		},
		{
			name:     "duplicate exact lineage",
			uploadID: stockUploadID,
			checksum: v2033ImportKindChecksum(stockUploadID),
			prepare: func(tx *sql.Tx) error {
				if _, err := tx.ExecContext(ctx, `
					ALTER TABLE public.upload_object
					DROP CONSTRAINT upload_object_pkey CASCADE,
					DROP CONSTRAINT upload_object_upload_id_unique CASCADE,
					DROP CONSTRAINT upload_object_scope_kind_unique CASCADE
				`); err != nil {
					return err
				}
				_, err := tx.ExecContext(ctx, `
					INSERT INTO public.upload_object
					SELECT *
					FROM public.upload_object
					WHERE tenant_id=$1::uuid AND store_id=$2::uuid
					  AND outlet_id=$3::uuid AND upload_id=$4::uuid
				`, scope.tenantID, scope.storeID, scope.outletID, stockUploadID)
				return err
			},
		},
	}
	for _, testCase := range invalidCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			runID := v2029TestUUID(t)
			err := v2033ApplyImportKindUp(ctx, adminDB, upSQL, func(tx *sql.Tx) error {
				if testCase.prepare != nil {
					if err := testCase.prepare(tx); err != nil {
						return err
					}
				}
				return v2033InsertLegacyParseRun(
					ctx,
					tx,
					scope,
					runID,
					testCase.uploadID,
					testCase.checksum,
				)
			})
			var postgresErr *pgconn.PgError
			if !errors.As(err, &postgresErr) ||
				postgresErr.Message != "v2_033_import_kind_backfill_rejected" {
				t.Fatalf("invalid legacy lineage upgrade error = %v", err)
			}
			var columnCount int
			if err := adminDB.QueryRowContext(ctx, `
				SELECT count(*)
				FROM information_schema.columns
				WHERE table_schema='public'
				  AND table_name='stock_import_parse_run'
				  AND column_name='import_kind'
			`).Scan(&columnCount); err != nil {
				t.Fatal(err)
			}
			if columnCount != 0 {
				t.Fatalf("failed upgrade left import_kind column count %d", columnCount)
			}
		})
	}

	if err := v2033ApplyImportKindUp(ctx, adminDB, upSQL, nil); err != nil {
		t.Fatalf("apply import-kind migration to valid legacy runs: %v", err)
	}
	rows, err := adminDB.QueryContext(ctx, `
		SELECT parse_run_id::text, import_kind
		FROM public.stock_import_parse_run
		WHERE parse_run_id IN ($1::uuid,$2::uuid)
		ORDER BY parse_run_id
	`, stockRunID, freshRunID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	kinds := map[string]string{}
	for rows.Next() {
		var runID, kind string
		if err := rows.Scan(&runID, &kind); err != nil {
			t.Fatal(err)
		}
		kinds[runID] = kind
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if kinds[stockRunID] != "stock_sheet" || kinds[freshRunID] != "fresh_produce_sheet" {
		t.Fatalf("legacy backfill kinds = %#v", kinds)
	}
}

func v2033PreCompatibilityMigrationDir(t *testing.T, migrationDir string) string {
	t.Helper()
	entries, err := os.ReadDir(migrationDir)
	if err != nil {
		t.Fatal(err)
	}
	target := t.TempDir()
	foundReservedMigration := false
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".sql" {
			continue
		}
		if entry.Name() == v2033ImportKindMigrationFile {
			foundReservedMigration = true
			continue
		}
		source, err := os.ReadFile(filepath.Join(migrationDir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(target, entry.Name()), source, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if !foundReservedMigration {
		t.Fatalf("reserved import-kind migration %s is missing", v2033ImportKindMigrationFile)
	}
	return target
}

func v2033ImportKindUpSQL(t *testing.T, migrationDir string) string {
	t.Helper()
	source, err := os.ReadFile(filepath.Join(migrationDir, v2033ImportKindMigrationFile))
	if err != nil {
		t.Fatal(err)
	}
	upMarker := []byte("-- +goose Up")
	downMarker := []byte("-- +goose Down")
	upIndex := strings.Index(string(source), string(upMarker))
	downIndex := strings.Index(string(source), string(downMarker))
	if upIndex != 0 || downIndex <= len(upMarker) {
		t.Fatal("import-kind migration does not have one ordered Up/Down boundary")
	}
	return string(source[len(upMarker):downIndex])
}

func v2033ApplyImportKindUp(
	ctx context.Context,
	database *sql.DB,
	upSQL string,
	before func(*sql.Tx) error,
) error {
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck -- commit or the returned failure is authoritative
	if before != nil {
		if err := before(tx); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, upSQL); err != nil {
		return err
	}
	return tx.Commit()
}

func v2033InsertLegacyParseRun(
	ctx context.Context,
	tx *sql.Tx,
	scope v2029UploadTestScope,
	runID, uploadID, checksum string,
) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO public.stock_import_parse_run (
			tenant_id, store_id, outlet_id, parse_run_id, upload_id,
			upload_sha256, parser_version, state, source_format,
			started_by_actor_id, created_at, updated_at
		) VALUES (
			$1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,
			$6,'v2-033-upgrade','created','csv',$7,now(),now()
		)
	`,
		scope.tenantID,
		scope.storeID,
		scope.outletID,
		runID,
		uploadID,
		checksum,
		scope.actorID,
	)
	return err
}

func v2033QueueUploadAtOutlet(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	scope v2029UploadTestScope,
	outletID, uploadID, kind string,
	now time.Time,
) {
	t.Helper()
	if err := WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
		queries := NewV2029Queries(tx)
		created, err := createV2029RequestedUpload(
			ctx,
			tx,
			scope,
			outletID,
			uploadID,
			kind,
			now.Add(-5*time.Minute),
		)
		if err != nil {
			return err
		}
		uploaded, err := queries.MarkV2029UploadUploaded(ctx, MarkV2029UploadUploadedParams{
			TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: outletID,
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
		finalized, err := queries.MarkV2029UploadFinalizePending(
			ctx,
			MarkV2029UploadFinalizePendingParams{
				TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: outletID,
				UploadID: uploadID, ExpectedWorkVersion: uploaded.WorkVersion,
				DetectedContentType: detectedType, FinalSizeBytes: 256,
				ContentSHA256:            contentHash[:],
				StorageReferenceEnvelope: []byte("sealed:v1:finalized:" + uploadID),
				FinalizedAt:              now.Add(-3 * time.Minute),
			},
		)
		if err != nil {
			return err
		}
		_, err = queries.QueueV2029UploadForScan(ctx, QueueV2029UploadForScanParams{
			TenantID: scope.tenantID, StoreID: scope.storeID, OutletID: outletID,
			UploadID: uploadID, ExpectedWorkVersion: finalized.WorkVersion,
			UpdatedAt: now.Add(-2 * time.Minute),
		})
		return err
	}); err != nil {
		t.Fatalf("create queued V2-033 upload %s: %v", uploadID, err)
	}
}

func v2033ExerciseImportKindV2Lifecycle(
	t *testing.T,
	ctx context.Context,
	pool interface {
		Begin(context.Context) (pgx.Tx, error)
	},
	scope v2029UploadTestScope,
	stockRunID, freshRunID string,
) error {
	t.Helper()
	return WithTenant(ctx, pool, v2029TenantContext(scope), func(ctx context.Context, tx Tx) error {
		queries := New(tx)
		stockVerified, err := queries.TransitionImportParseRunV2(ctx, tx, TransitionImportParseRunV2Params{
			TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, scope.storeID),
			OutletID: mustV2033UUID(t, scope.outletID), ParseRunID: mustV2033UUID(t, stockRunID),
			FromState: "created", ToState: "upload_verified", ExpectedVersion: 1,
		})
		if err != nil {
			return err
		}
		if stockVerified.ImportKind != "stock_sheet" || stockVerified.Version != 2 {
			return fmt.Errorf("stock transition kind/version = %s/%d", stockVerified.ImportKind, stockVerified.Version)
		}
		claimed, err := queries.ClaimImportParseRunForParsingV2(ctx, tx, ClaimImportParseRunForParsingV2Params{
			TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, scope.storeID),
			OutletID: mustV2033UUID(t, scope.outletID),
		})
		if err != nil {
			return err
		}
		if claimed.ImportKind != "stock_sheet" || claimed.State != "parsing" || claimed.Version != 3 {
			return fmt.Errorf("stock claim kind/state/version = %s/%s/%d", claimed.ImportKind, claimed.State, claimed.Version)
		}
		stockFinal, err := queries.FinalizeImportParseRunCountsV2(ctx, tx, FinalizeImportParseRunCountsV2Params{
			TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, scope.storeID),
			OutletID: mustV2033UUID(t, scope.outletID), ParseRunID: mustV2033UUID(t, stockRunID),
			ExpectedVersion: 3, RowCountTotal: 0,
		})
		if err != nil {
			return err
		}
		if stockFinal.ImportKind != "stock_sheet" || stockFinal.State != "staged" || stockFinal.Version != 4 {
			return fmt.Errorf("stock final kind/state/version = %s/%s/%d", stockFinal.ImportKind, stockFinal.State, stockFinal.Version)
		}
		handoff, err := queries.GetImportParserHandoffCountsV2(ctx, tx, v2033ImportKindHandoffParams(t, scope, stockRunID))
		if err != nil {
			return err
		}
		if handoff.ImportKind != "stock_sheet" || handoff.RowRefCount != 0 {
			return fmt.Errorf("stock handoff kind/rows = %s/%d", handoff.ImportKind, handoff.RowRefCount)
		}

		freshVerified, err := queries.TransitionImportParseRunV2(ctx, tx, TransitionImportParseRunV2Params{
			TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, scope.storeID),
			OutletID: mustV2033UUID(t, scope.outletID), ParseRunID: mustV2033UUID(t, freshRunID),
			FromState: "created", ToState: "upload_verified", ExpectedVersion: 1,
		})
		if err != nil {
			return err
		}
		freshParsing, err := queries.TransitionImportParseRunV2(ctx, tx, TransitionImportParseRunV2Params{
			TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, scope.storeID),
			OutletID: mustV2033UUID(t, scope.outletID), ParseRunID: mustV2033UUID(t, freshRunID),
			FromState: "upload_verified", ToState: "parsing", ExpectedVersion: freshVerified.Version,
		})
		if err != nil {
			return err
		}
		freshFinal, err := queries.FinalizeImportParseRunCountsV2(ctx, tx, FinalizeImportParseRunCountsV2Params{
			TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, scope.storeID),
			OutletID: mustV2033UUID(t, scope.outletID), ParseRunID: mustV2033UUID(t, freshRunID),
			ExpectedVersion: freshParsing.Version, RowCountTotal: 0,
		})
		if err != nil {
			return err
		}
		if freshFinal.ImportKind != "fresh_produce_sheet" || freshFinal.State != "staged" {
			return fmt.Errorf("fresh final kind/state = %s/%s", freshFinal.ImportKind, freshFinal.State)
		}
		return nil
	})
}

func v2033ImportKindV1Params(
	t *testing.T,
	scope v2029UploadTestScope,
	runID, uploadID, checksum string,
) CreateImportParseRunParams {
	t.Helper()
	return CreateImportParseRunParams{
		TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, scope.storeID),
		OutletID: mustV2033UUID(t, scope.outletID), ParseRunID: mustV2033UUID(t, runID),
		UploadID: mustV2033UUID(t, uploadID), UploadSha256: checksum,
		ParserVersion: "v2-033-plan24", SourceFormat: "csv", StartedByActorID: scope.actorID,
	}
}

func v2033ImportKindV2Params(
	t *testing.T,
	scope v2029UploadTestScope,
	runID, uploadID, checksum, kind string,
) CreateImportParseRunV2Params {
	t.Helper()
	return CreateImportParseRunV2Params{
		TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, scope.storeID),
		OutletID: mustV2033UUID(t, scope.outletID), ParseRunID: mustV2033UUID(t, runID),
		UploadID: mustV2033UUID(t, uploadID), UploadSha256: checksum,
		ParserVersion: "v2-033-plan24", SourceFormat: "csv", ImportKind: kind,
		StartedByActorID: scope.actorID,
	}
}

func v2033ImportKindGetParams(t *testing.T, scope v2029UploadTestScope, runID string) GetImportParseRunV2Params {
	t.Helper()
	return GetImportParseRunV2Params{
		TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, scope.storeID),
		OutletID: mustV2033UUID(t, scope.outletID), ParseRunID: mustV2033UUID(t, runID),
	}
}

func v2033ImportKindHandoffParams(t *testing.T, scope v2029UploadTestScope, runID string) GetImportParserHandoffCountsV2Params {
	t.Helper()
	return GetImportParserHandoffCountsV2Params{
		TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, scope.storeID),
		OutletID: mustV2033UUID(t, scope.outletID), ParseRunID: mustV2033UUID(t, runID),
	}
}

func v2033ImportKindChecksum(uploadID string) string {
	sum := sha256.Sum256([]byte("v2-029-final:" + uploadID))
	return fmt.Sprintf("sha256:%x", sum)
}

func assertV2033ImportKindRejected(t *testing.T, err error) {
	t.Helper()
	var postgresErr *pgconn.PgError
	if !errors.As(err, &postgresErr) || postgresErr.Code != "55000" ||
		postgresErr.Message != "v2_033_import_kind_lineage_rejected" {
		t.Fatalf("lineage rejection = %v", err)
	}
}

func v2033AssertImportKindCatalog(t *testing.T, ctx context.Context, database *sql.DB) {
	t.Helper()
	var (
		nullable, defaultExpression string
		triggerCount, functionCount int
	)
	if err := database.QueryRowContext(ctx, `
		SELECT target_column.is_nullable, COALESCE(target_column.column_default, '')
		FROM information_schema.columns AS target_column
		WHERE target_column.table_schema='public'
		  AND target_column.table_name='stock_import_parse_run'
		  AND target_column.column_name='import_kind'
	`).Scan(&nullable, &defaultExpression); err != nil {
		t.Fatal(err)
	}
	if nullable != "NO" || defaultExpression != "" {
		t.Fatalf("import_kind nullable/default = %s/%q", nullable, defaultExpression)
	}
	if err := database.QueryRowContext(ctx, `
		SELECT count(*)
		FROM pg_catalog.pg_trigger
		WHERE tgrelid='public.stock_import_parse_run'::regclass
		  AND tgname='stock_import_parse_run_import_kind_lineage'
		  AND NOT tgisinternal
	`).Scan(&triggerCount); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRowContext(ctx, `
		SELECT count(*)
		FROM pg_catalog.pg_proc
		WHERE oid IN (
		  'public.resolve_import_parse_run_worker_scope_v2(uuid)'::regprocedure,
		  'public.transition_import_parse_run_v2(uuid,uuid,uuid,uuid,text,text,bigint)'::regprocedure,
		  'public.claim_import_parse_run_for_parsing_v2(uuid,uuid,uuid)'::regprocedure,
		  'public.finalize_import_parse_run_v2(uuid,uuid,uuid,uuid,bigint,integer)'::regprocedure
		)
		  AND prosecdef
		  AND proconfig @> ARRAY['search_path=pg_catalog, pg_temp']
		  AND has_function_privilege('zapna_core_runtime', oid, 'EXECUTE')
		  AND NOT has_function_privilege('public', oid, 'EXECUTE')
	`).Scan(&functionCount); err != nil {
		t.Fatal(err)
	}
	if triggerCount != 1 || functionCount != 4 {
		t.Fatalf("import-kind catalog trigger/functions = %d/%d", triggerCount, functionCount)
	}
}
