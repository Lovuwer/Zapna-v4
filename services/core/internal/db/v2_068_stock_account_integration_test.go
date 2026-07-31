//go:build integration

package db

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

const (
	v2068TestTimeout         = 5 * time.Minute
	v2068PreMigrationVersion = 202607300026
)

type v2068StockFixture struct {
	tenantID       string
	storeID        string
	outletID       string
	categoryID     string
	productID      string
	listingID      string
	snapshotID     string
	sourceImportID string
}

var (
	v2068TenantA = v2068StockFixture{
		tenantID:       "68000000-0000-4000-8000-000000000001",
		storeID:        "68000000-0000-4000-8000-000000000011",
		outletID:       "68000000-0000-4000-8000-000000000021",
		categoryID:     "68000000-0000-4000-8000-000000000031",
		productID:      "68000000-0000-4000-8000-000000000041",
		listingID:      "68000000-0000-4000-8000-000000000051",
		snapshotID:     "68000000-0000-4000-8000-000000000061",
		sourceImportID: "68000000-0000-4000-8000-000000000071",
	}
	v2068TenantB = v2068StockFixture{
		tenantID:       "68000000-0000-4000-8000-000000000002",
		storeID:        "68000000-0000-4000-8000-000000000012",
		outletID:       "68000000-0000-4000-8000-000000000022",
		categoryID:     "68000000-0000-4000-8000-000000000032",
		productID:      "68000000-0000-4000-8000-000000000042",
		listingID:      "68000000-0000-4000-8000-000000000052",
		snapshotID:     "68000000-0000-4000-8000-000000000062",
		sourceImportID: "68000000-0000-4000-8000-000000000072",
	}
	v2068TenantPublisherFirst = v2068StockFixture{
		tenantID:       "68000000-0000-4000-8000-000000000003",
		storeID:        "68000000-0000-4000-8000-000000000013",
		outletID:       "68000000-0000-4000-8000-000000000023",
		categoryID:     "68000000-0000-4000-8000-000000000033",
		productID:      "68000000-0000-4000-8000-000000000043",
		listingID:      "68000000-0000-4000-8000-000000000053",
		snapshotID:     "68000000-0000-4000-8000-000000000063",
		sourceImportID: "68000000-0000-4000-8000-000000000073",
	}
	v2068TenantMigrationFirst = v2068StockFixture{
		tenantID:       "68000000-0000-4000-8000-000000000004",
		storeID:        "68000000-0000-4000-8000-000000000014",
		outletID:       "68000000-0000-4000-8000-000000000024",
		categoryID:     "68000000-0000-4000-8000-000000000034",
		productID:      "68000000-0000-4000-8000-000000000044",
		listingID:      "68000000-0000-4000-8000-000000000054",
		snapshotID:     "68000000-0000-4000-8000-000000000064",
		sourceImportID: "68000000-0000-4000-8000-000000000074",
	}
)

func TestV2068StockAccountBootstrap(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), v2068TestTimeout)
	defer cancel()

	staged, cleanup := openV2068StagedFixture(t, ctx, "v2068-bootstrap")
	cleaned := false
	defer func() {
		if !cleaned {
			cleanupV2068Fixture(t, cleanup)
		}
	}()

	assertV2068UnscopedSeedDenied(t, ctx, staged.Runtime)
	seedV2068Listing(t, ctx, staged.Runtime, v2068TenantA, true, true)
	seedV2068Listing(t, ctx, staged.Runtime, v2068TenantB, true, true)
	seedV2068Listing(t, ctx, staged.Runtime, v2068TenantPublisherFirst, true, false)
	assertV2068TenantContextExpiresAtCommit(t, ctx, staged.Runtime, v2068TenantA)
	sourceSecurityBefore := readV2068SourceSecurityFingerprint(t, ctx, staged.Runtime)

	publisherInserted := make(chan struct{})
	releasePublisher := make(chan struct{})
	publisherResult := make(chan error, 1)
	var releasePublisherOnce sync.Once
	releasePublisherFn := func() {
		releasePublisherOnce.Do(func() {
			close(releasePublisher)
		})
	}
	defer releasePublisherFn()

	go func() {
		publisherResult <- WithTenant(
			ctx,
			staged.Runtime,
			v2068TenantContext(v2068TenantPublisherFirst),
			func(ctx context.Context, tx Tx) error {
				if err := upsertV2068Snapshot(ctx, tx, v2068TenantPublisherFirst); err != nil {
					return err
				}
				close(publisherInserted)
				<-releasePublisher
				return nil
			},
		)
	}()
	select {
	case <-publisherInserted:
	case <-ctx.Done():
		t.Fatalf("publisher-first insert did not reach barrier: %v", ctx.Err())
	}

	applyResult := make(chan error, 1)
	go func() {
		applyResult <- staged.ApplyRepositoryHead(ctx)
	}()
	waitV2068DatabasePredicate(t, ctx, staged.Runtime, `
		SELECT EXISTS (
		  SELECT 1
		  FROM pg_catalog.pg_locks
		  WHERE database = (SELECT oid FROM pg_catalog.pg_database WHERE datname = current_database())
		    AND relation = 'public.stock_snapshot'::regclass
		    AND mode = 'ShareRowExclusiveLock'
		    AND NOT granted
		)
	`, "migration waiting behind publisher-first stock_snapshot lock", applyResult)

	releasePublisherFn()
	if err := <-publisherResult; err != nil {
		t.Fatalf("publisher-first stock snapshot commit: %v", err)
	}
	if err := <-applyResult; err != nil {
		t.Fatalf("apply repository head through V2-004 staged authority: %v", err)
	}

	assertV2068UnknownAccount(t, ctx, staged.Runtime, v2068TenantA)
	assertV2068UnknownAccount(t, ctx, staged.Runtime, v2068TenantB)
	assertV2068UnknownAccount(t, ctx, staged.Runtime, v2068TenantPublisherFirst)

	seedV2068Listing(t, ctx, staged.Runtime, v2068TenantMigrationFirst, true, true)
	assertV2068UnknownAccount(t, ctx, staged.Runtime, v2068TenantMigrationFirst)
	assertV2068MigratorGrantsRevoked(t, ctx, staged.Runtime)
	sourceSecurityAfter := readV2068SourceSecurityFingerprint(t, ctx, staged.Runtime)
	if sourceSecurityAfter != sourceSecurityBefore {
		t.Fatalf(
			"stock_snapshot security fingerprint changed across V2-068 bootstrap:\nbefore=%s\nafter=%s",
			sourceSecurityBefore,
			sourceSecurityAfter,
		)
	}
	cleanupV2068Fixture(t, cleanup)
	cleaned = true

	t.Run("parity failure rolls back all V2-068 state", func(t *testing.T) {
		assertV2068ParityFailureRollsBack(t, ctx)
	})
	t.Run("hostile isolation fails before bounded access", func(t *testing.T) {
		assertV2068HostileAuthorityRollsBackAndRetries(t, ctx)
	})
	t.Run("migration-first lock installs coverage before publisher continues", func(t *testing.T) {
		assertV2068MigrationFirstBarrier(t, ctx)
	})
	t.Run("staged runner serializes head application", func(t *testing.T) {
		assertV2068RunnerSerialization(t, ctx)
	})
}

func TestV2068StockAccountRLS(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), v2068TestTimeout)
	defer cancel()

	pool, cleanup := openV2068HeadFixture(t, ctx, "v2068-rls")
	defer cleanupV2068Fixture(t, cleanup)

	seedV2068Listing(t, ctx, pool, v2068TenantA, true, true)
	seedV2068Listing(t, ctx, pool, v2068TenantB, true, true)
	assertV2068RelationSecurity(t, ctx, pool)
	assertV2068RuntimeACLs(t, ctx, pool)

	var unscopedAccountCount, unscopedExceptionCount int
	if err := pool.QueryRow(ctx, `
		SELECT
		  (SELECT count(*) FROM public.listing_stock_account),
		  (SELECT count(*) FROM public.stock_overcommitment_exception)
	`).Scan(&unscopedAccountCount, &unscopedExceptionCount); err != nil {
		t.Fatalf("unscoped V2-068 read: %v", err)
	}
	if unscopedAccountCount != 0 || unscopedExceptionCount != 0 {
		t.Fatalf(
			"unscoped V2-068 counts account=%d exception=%d, want 0/0",
			unscopedAccountCount,
			unscopedExceptionCount,
		)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO public.listing_stock_account (
		  tenant_id, store_id, outlet_id, listing_id
		)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (tenant_id, store_id, outlet_id, listing_id) DO NOTHING
	`,
		v2068TenantA.tenantID,
		v2068TenantA.storeID,
		v2068TenantA.outletID,
		v2068TenantA.listingID,
	); err == nil {
		t.Fatal("unscoped account write unexpectedly succeeded")
	}

	crossTenantDenied := errors.New("expected cross-tenant exception insert denial")
	err := WithTenant(ctx, pool, v2068TenantContext(v2068TenantA), func(ctx context.Context, tx Tx) error {
		var ownCount, crossTenantCount, missingCount int
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM public.listing_stock_account
			WHERE tenant_id = $1
		`, v2068TenantA.tenantID).Scan(&ownCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM public.listing_stock_account
			WHERE tenant_id = $1
		`, v2068TenantB.tenantID).Scan(&crossTenantCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM public.listing_stock_account
			WHERE tenant_id = $1
			  AND listing_id = '68000000-0000-4000-8000-000000000099'::uuid
		`, v2068TenantA.tenantID).Scan(&missingCount); err != nil {
			return err
		}
		if ownCount != 1 || crossTenantCount != 0 || missingCount != 0 {
			return errors.New("tenant-scoped account projection leaked or omitted rows")
		}

		_, insertErr := tx.Exec(ctx, `
			INSERT INTO public.stock_overcommitment_exception (
			  tenant_id, store_id, outlet_id, exception_id, listing_id,
			  source_fact_id, source_provenance_hash, imported_on_hand,
			  active_unfulfilled_commitments,
			  fulfilled_consumption_after_source_observed_at
			)
			VALUES ($1, $2, $3, $4, $5, 'apply:rls-proof',
			  'sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
			  1, 2, 0)
		`,
			v2068TenantB.tenantID,
			v2068TenantB.storeID,
			v2068TenantB.outletID,
			"68000000-0000-4000-8000-000000000081",
			v2068TenantB.listingID,
		)
		if insertErr == nil {
			return errors.New("cross-tenant overcommitment insert unexpectedly succeeded")
		}
		return crossTenantDenied
	})
	if !errors.Is(err, crossTenantDenied) {
		t.Fatalf("tenant RLS assertions error = %v, want cross-tenant denial marker", err)
	}

	assertV2068UnknownSourceCannotCarryImportedStock(t, ctx, pool)
	assertV2068PartialSourceAndSuppressionDenied(t, ctx, pool)

	const exceptionID = "68000000-0000-4000-8000-000000000082"
	err = WithTenant(ctx, pool, v2068TenantContext(v2068TenantA), func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO public.stock_overcommitment_exception (
			  tenant_id, store_id, outlet_id, exception_id, listing_id,
			  source_fact_id, source_provenance_hash, imported_on_hand,
			  active_unfulfilled_commitments,
			  fulfilled_consumption_after_source_observed_at
			)
			VALUES ($1, $2, $3, $4, $5, 'apply:immutable-proof',
			  'sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb',
			  0, 1, 0)
		`,
			v2068TenantA.tenantID,
			v2068TenantA.storeID,
			v2068TenantA.outletID,
			exceptionID,
			v2068TenantA.listingID,
		)
		return err
	})
	if err != nil {
		t.Fatalf("insert own overcommitment exception: %v", err)
	}

	assertV2068ExceptionMutationDenied(t, ctx, pool, exceptionID, "UPDATE")
	assertV2068ExceptionMutationDenied(t, ctx, pool, exceptionID, "DELETE")

	err = WithTenant(ctx, pool, v2068TenantContext(v2068TenantA), func(ctx context.Context, tx Tx) error {
		var count int
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM public.stock_overcommitment_exception
			WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3 AND exception_id = $4
		`,
			v2068TenantA.tenantID,
			v2068TenantA.storeID,
			v2068TenantA.outletID,
			exceptionID,
		).Scan(&count); err != nil {
			return err
		}
		if count != 1 {
			return errors.New("immutable overcommitment exception was not preserved")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("verify immutable overcommitment exception: %v", err)
	}
}

func TestV2068StockAccountConcurrentCreate(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), v2068TestTimeout)
	defer cancel()

	pool, cleanup := openV2068HeadFixture(t, ctx, "v2068-concurrent")
	defer cleanupV2068Fixture(t, cleanup)

	fixture := v2068TenantA
	seedV2068Listing(t, ctx, pool, fixture, true, false)

	firstInserted := make(chan struct{})
	releaseFirst := make(chan struct{})
	firstResult := make(chan error, 1)
	secondResult := make(chan error, 1)
	rollbackMarker := errors.New("rollback first snapshot insert")
	var releaseFirstOnce sync.Once
	releaseFirstFn := func() {
		releaseFirstOnce.Do(func() {
			close(releaseFirst)
		})
	}
	defer releaseFirstFn()

	go func() {
		firstResult <- WithTenant(ctx, pool, v2068TenantContext(fixture), func(ctx context.Context, tx Tx) error {
			if err := upsertV2068Snapshot(ctx, tx, fixture); err != nil {
				return err
			}
			close(firstInserted)
			<-releaseFirst
			return rollbackMarker
		})
	}()
	select {
	case <-firstInserted:
	case <-ctx.Done():
		t.Fatalf("first concurrent insert did not reach barrier: %v", ctx.Err())
	}

	go func() {
		secondResult <- WithTenant(ctx, pool, v2068TenantContext(fixture), func(ctx context.Context, tx Tx) error {
			return upsertV2068Snapshot(ctx, tx, fixture)
		})
	}()
	waitV2068DatabasePredicate(t, ctx, pool, `
		SELECT EXISTS (
		  SELECT 1
		  FROM pg_catalog.pg_locks
		  WHERE locktype = 'transactionid'
		    AND mode = 'ShareLock'
		    AND NOT granted
		)
	`, "second snapshot insert waiting on the first transaction", secondResult)

	releaseFirstFn()
	if err := <-firstResult; !errors.Is(err, rollbackMarker) {
		t.Fatalf("first concurrent create error = %v, want rollback marker", err)
	}
	if err := <-secondResult; err != nil {
		t.Fatalf("second concurrent create retry: %v", err)
	}

	assertV2068UnknownAccount(t, ctx, pool, fixture)
	err := WithTenant(ctx, pool, v2068TenantContext(fixture), func(ctx context.Context, tx Tx) error {
		var snapshotCount, accountCount int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM public.stock_snapshot
			WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3 AND listing_id = $4
		`, fixture.tenantID, fixture.storeID, fixture.outletID, fixture.listingID).Scan(&snapshotCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM public.listing_stock_account
			WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3 AND listing_id = $4
		`, fixture.tenantID, fixture.storeID, fixture.outletID, fixture.listingID).Scan(&accountCount); err != nil {
			return err
		}
		if snapshotCount != 1 || accountCount != 1 {
			return errors.New("concurrent snapshot/account creation did not converge to one scoped pair")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("verify concurrent create result: %v", err)
	}
}

func openV2068StagedFixture(
	t *testing.T,
	ctx context.Context,
	prefix string,
) (integrationdb.StagedMigrationFixture, func(context.Context) error) {
	t.Helper()
	migrationDir, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatalf("resolve migration directory: %v", err)
	}
	fixture, cleanup, err := integrationdb.OpenMigratedStagedAtVersion(
		ctx,
		migrationDir,
		prefix,
		v2068PreMigrationVersion,
	)
	if err != nil {
		t.Fatalf("open staged authority fixture: %v", err)
	}
	return fixture, cleanup
}

func openV2068HeadFixture(
	t *testing.T,
	ctx context.Context,
	prefix string,
) (*pgxpool.Pool, func(context.Context) error) {
	t.Helper()
	migrationDir, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatalf("resolve migration directory: %v", err)
	}
	pool, cleanup, err := integrationdb.OpenMigratedHead(ctx, migrationDir, prefix)
	if err != nil {
		t.Fatalf("open migrated authority fixture: %v", err)
	}
	return pool, cleanup
}

func cleanupV2068Fixture(t *testing.T, cleanup func(context.Context) error) {
	t.Helper()
	cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := cleanup(cleanupCtx); err != nil {
		t.Errorf("clean V2-068 authority fixture: %v", err)
	}
}

func assertV2068ParityFailureRollsBack(t *testing.T, ctx context.Context) {
	t.Helper()
	migrationDir := copyV2068MigrationInventory(t)
	replaceV2068MigrationOnce(
		t,
		migrationDir,
		"FROM public.stock_snapshot AS snapshot\n    ORDER BY",
		"FROM public.stock_snapshot AS snapshot\n    WHERE snapshot.tenant_id <> '"+
			v2068TenantB.tenantID+
			"'::uuid\n    ORDER BY",
	)

	staged, cleanup, err := integrationdb.OpenMigratedStagedAtVersion(
		ctx,
		migrationDir,
		"v2068-parity-rollback",
		v2068PreMigrationVersion,
	)
	if err != nil {
		t.Fatalf("open parity-fault staged fixture: %v", err)
	}
	defer cleanupV2068Fixture(t, cleanup)
	seedV2068Listing(t, ctx, staged.Runtime, v2068TenantA, true, true)
	seedV2068Listing(t, ctx, staged.Runtime, v2068TenantB, true, true)
	sourceSecurityBefore := readV2068SourceSecurityFingerprint(t, ctx, staged.Runtime)

	if err := staged.ApplyRepositoryHead(ctx); err == nil {
		t.Fatal("V2-068 parity-fault migration unexpectedly committed")
	}
	assertV2068MigrationRollbackState(t, ctx, staged.Runtime)
	assertV2068SourceSecurityUnchanged(t, ctx, staged.Runtime, sourceSecurityBefore)
}

func assertV2068HostileAuthorityRollsBackAndRetries(t *testing.T, ctx context.Context) {
	t.Helper()
	for _, testCase := range []struct {
		name        string
		needle      string
		replacement string
	}{
		{
			name:        "hostile isolation",
			needle:      "-- +goose Up\n",
			replacement: "-- +goose Up\nSET TRANSACTION ISOLATION LEVEL REPEATABLE READ;\n",
		},
		{
			name:        "hostile role",
			needle:      "DO $v2_068_bounded_preflight$",
			replacement: "SET LOCAL ROLE NONE;\nDO $v2_068_bounded_preflight$",
		},
		{
			name:        "hostile search path",
			needle:      "DO $v2_068_bounded_preflight$",
			replacement: "SET LOCAL search_path = public, pg_catalog;\nDO $v2_068_bounded_preflight$",
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			migrationDir := copyV2068MigrationInventory(t)
			replaceV2068MigrationOnce(t, migrationDir, testCase.needle, testCase.replacement)

			staged, cleanup, err := integrationdb.OpenMigratedStagedAtVersion(
				ctx,
				migrationDir,
				"v2068-"+strings.ReplaceAll(testCase.name, " ", "-"),
				v2068PreMigrationVersion,
			)
			if err != nil {
				t.Fatalf("open hostile-authority staged fixture: %v", err)
			}
			cleaned := false
			defer func() {
				if !cleaned {
					cleanupV2068Fixture(t, cleanup)
				}
			}()
			sourceSecurityBefore := readV2068SourceSecurityFingerprint(t, ctx, staged.Runtime)

			applyErr := staged.ApplyRepositoryHead(ctx)
			if applyErr == nil {
				t.Fatalf("%s migration unexpectedly committed", testCase.name)
			}
			if !strings.Contains(applyErr.Error(), "V2-068 bounded bootstrap requires") {
				t.Fatalf("%s error = %v, want V2-068 authority rejection", testCase.name, applyErr)
			}
			assertV2068MigrationRollbackState(t, ctx, staged.Runtime)
			assertV2068SourceSecurityUnchanged(t, ctx, staged.Runtime, sourceSecurityBefore)
			cleanupV2068Fixture(t, cleanup)
			cleaned = true

			replaceV2068MigrationOnce(t, migrationDir, testCase.replacement, testCase.needle)
			retry, retryCleanup, err := integrationdb.OpenMigratedStagedAtVersion(
				ctx,
				migrationDir,
				"v2068-"+strings.ReplaceAll(testCase.name, " ", "-")+"-retry",
				v2068PreMigrationVersion,
			)
			if err != nil {
				t.Fatalf("%s open clean retry fixture: %v", testCase.name, err)
			}
			defer cleanupV2068Fixture(t, retryCleanup)
			if err := retry.ApplyRepositoryHead(ctx); err != nil {
				t.Fatalf("%s clean retry after rollback: %v", testCase.name, err)
			}
			assertV2068MigratorGrantsRevoked(t, ctx, retry.Runtime)
		})
	}
}

func assertV2068MigrationFirstBarrier(t *testing.T, ctx context.Context) {
	t.Helper()
	migrationDir := copyV2068MigrationInventory(t)
	const advisoryKey int64 = 20680068
	replaceV2068MigrationOnce(
		t,
		migrationDir,
		"LOCK TABLE public.stock_snapshot IN SHARE ROW EXCLUSIVE MODE;\n\n  IF current_setting",
		"LOCK TABLE public.stock_snapshot IN SHARE ROW EXCLUSIVE MODE;\n"+
			"  PERFORM pg_catalog.pg_advisory_xact_lock(20680068);\n\n"+
			"  IF current_setting",
	)

	staged, cleanup, err := integrationdb.OpenMigratedStagedAtVersion(
		ctx,
		migrationDir,
		"v2068-migration-first",
		v2068PreMigrationVersion,
	)
	if err != nil {
		t.Fatalf("open migration-first staged fixture: %v", err)
	}
	defer cleanupV2068Fixture(t, cleanup)
	seedV2068Listing(t, ctx, staged.Runtime, v2068TenantMigrationFirst, true, false)

	blocker, err := staged.Runtime.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire migration-first advisory blocker: %v", err)
	}
	defer blocker.Release()
	if _, err := blocker.Exec(ctx, "SELECT pg_catalog.pg_advisory_lock($1)", advisoryKey); err != nil {
		t.Fatalf("hold migration-first advisory barrier: %v", err)
	}
	advisoryHeld := true
	releaseAdvisory := func() {
		if !advisoryHeld {
			return
		}
		if _, unlockErr := blocker.Exec(context.Background(), "SELECT pg_catalog.pg_advisory_unlock($1)", advisoryKey); unlockErr != nil {
			t.Errorf("release migration-first advisory barrier: %v", unlockErr)
		}
		advisoryHeld = false
	}
	defer releaseAdvisory()

	applyResult := make(chan error, 1)
	go func() {
		applyResult <- staged.ApplyRepositoryHead(ctx)
	}()
	waitV2068DatabasePredicate(t, ctx, staged.Runtime, `
		SELECT EXISTS (
		  SELECT 1
		  FROM pg_catalog.pg_locks
		  WHERE database = (SELECT oid FROM pg_catalog.pg_database WHERE datname = current_database())
		    AND relation = 'public.stock_snapshot'::regclass
		    AND mode = 'ShareRowExclusiveLock'
		    AND granted
		)
	`, "migration holding stock_snapshot before trigger installation", applyResult)

	publisherResult := make(chan error, 1)
	go func() {
		publisherResult <- WithTenant(
			ctx,
			staged.Runtime,
			v2068TenantContext(v2068TenantMigrationFirst),
			func(ctx context.Context, tx Tx) error {
				return upsertV2068Snapshot(ctx, tx, v2068TenantMigrationFirst)
			},
		)
	}()
	waitV2068DatabasePredicate(t, ctx, staged.Runtime, `
		SELECT EXISTS (
		  SELECT 1
		  FROM pg_catalog.pg_locks
		  WHERE database = (SELECT oid FROM pg_catalog.pg_database WHERE datname = current_database())
		    AND relation = 'public.stock_snapshot'::regclass
		    AND mode = 'RowExclusiveLock'
		    AND NOT granted
		)
	`, "publisher waiting behind migration-first stock_snapshot lock", publisherResult)

	releaseAdvisory()
	if err := <-applyResult; err != nil {
		t.Fatalf("migration-first head apply: %v", err)
	}
	if err := <-publisherResult; err != nil {
		t.Fatalf("migration-first publisher commit: %v", err)
	}
	assertV2068UnknownAccount(t, ctx, staged.Runtime, v2068TenantMigrationFirst)
}

func assertV2068RunnerSerialization(t *testing.T, ctx context.Context) {
	t.Helper()
	staged, cleanup := openV2068StagedFixture(t, ctx, "v2068-runner-serialization")
	defer cleanupV2068Fixture(t, cleanup)

	results := make(chan error, 2)
	for range 2 {
		go func() {
			results <- staged.ApplyRepositoryHead(ctx)
		}()
	}
	var applied, rejected int
	for range 2 {
		switch err := <-results; {
		case err == nil:
			applied++
		case errors.Is(err, integrationdb.ErrStagedMigrationAlreadyApplied):
			rejected++
		default:
			t.Fatalf("serialized staged head apply: %v", err)
		}
	}
	if applied != 1 || rejected != 1 {
		t.Fatalf("serialized staged head results applied=%d rejected=%d, want 1/1", applied, rejected)
	}
}

func assertV2068MigrationRollbackState(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	var accountRelationPresent, exceptionRelationPresent, gooseVersionPresent bool
	if err := pool.QueryRow(ctx, `
		SELECT
		  to_regclass('public.listing_stock_account') IS NOT NULL,
		  to_regclass('public.stock_overcommitment_exception') IS NOT NULL,
		  EXISTS (
		    SELECT 1
		    FROM public.goose_db_version
		    WHERE version_id = 202607300068
		      AND is_applied
		  )
	`).Scan(&accountRelationPresent, &exceptionRelationPresent, &gooseVersionPresent); err != nil {
		t.Fatalf("inspect V2-068 migration rollback: %v", err)
	}
	if accountRelationPresent || exceptionRelationPresent || gooseVersionPresent {
		t.Fatalf(
			"V2-068 rollback left account=%t exception=%t goose=%t",
			accountRelationPresent,
			exceptionRelationPresent,
			gooseVersionPresent,
		)
	}
	assertV2068MigratorSourceGrantRevoked(t, ctx, pool)
}

func copyV2068MigrationInventory(t *testing.T) string {
	t.Helper()
	sourceDir, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatalf("resolve source migration directory: %v", err)
	}
	targetDir := t.TempDir()
	entries, err := os.ReadDir(sourceDir)
	if err != nil {
		t.Fatalf("read source migration directory: %v", err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		content, err := os.ReadFile(filepath.Join(sourceDir, entry.Name()))
		if err != nil {
			t.Fatalf("read migration %s: %v", entry.Name(), err)
		}
		if err := os.WriteFile(filepath.Join(targetDir, entry.Name()), content, 0o600); err != nil {
			t.Fatalf("copy migration %s: %v", entry.Name(), err)
		}
	}
	return targetDir
}

func replaceV2068MigrationOnce(t *testing.T, migrationDir, needle, replacement string) {
	t.Helper()
	targetPath := filepath.Join(
		migrationDir,
		"202607300068_v2_068_stock_account_rebase.sql",
	)
	targetBytes, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatalf("read copied V2-068 migration: %v", err)
	}
	target := string(targetBytes)
	if strings.Count(target, needle) != 1 {
		t.Fatalf("copied V2-068 migration fault seam %q count = %d, want 1", needle, strings.Count(target, needle))
	}
	target = strings.Replace(target, needle, replacement, 1)
	if err := os.WriteFile(targetPath, []byte(target), 0o600); err != nil {
		t.Fatalf("write fault-injected V2-068 migration: %v", err)
	}
}

func seedV2068Listing(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	fixture v2068StockFixture,
	headCompatibility bool,
	withSnapshot bool,
) {
	t.Helper()
	err := WithTenant(ctx, pool, v2068TenantContext(fixture), func(ctx context.Context, tx Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.store (tenant_id, store_id, name, status)
			VALUES ($1, $2, 'V2-068 Store', 'active')
		`, fixture.tenantID, fixture.storeID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.outlet (tenant_id, store_id, outlet_id, name, status)
			VALUES ($1, $2, $3, 'V2-068 Outlet', 'active')
		`, fixture.tenantID, fixture.storeID, fixture.outletID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.category (
			  tenant_id, store_id, outlet_id, category_id,
			  display_name, sort_order, status
			)
			VALUES ($1, $2, $3, $4, 'Produce', 0, 'active')
		`, fixture.tenantID, fixture.storeID, fixture.outletID, fixture.categoryID); err != nil {
			return err
		}
		if headCompatibility {
			if _, err := tx.Exec(ctx, `
				INSERT INTO public.product (
				  tenant_id, store_id, outlet_id, product_id, display_name,
				  pack_size, unit_of_measure, status, catalog_kind
				)
				VALUES ($1, $2, $3, $4, 'Tomatoes', '1 pack', 'pack', 'published', 'packaged')
			`, fixture.tenantID, fixture.storeID, fixture.outletID, fixture.productID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO public.listing (
				  tenant_id, store_id, outlet_id, listing_id, product_id,
				  category_id, selling_price_paise, is_orderable, status,
				  source_import_run_id, primary_image_state
				)
				VALUES ($1, $2, $3, $4, $5, $6, 1000, false, 'published', $7, 'pending')
			`,
				fixture.tenantID,
				fixture.storeID,
				fixture.outletID,
				fixture.listingID,
				fixture.productID,
				fixture.categoryID,
				fixture.sourceImportID,
			); err != nil {
				return err
			}
		} else {
			if _, err := tx.Exec(ctx, `
				INSERT INTO public.product (
				  tenant_id, store_id, outlet_id, product_id, display_name,
				  pack_size, unit_of_measure, status
				)
				VALUES ($1, $2, $3, $4, 'Tomatoes', '1 pack', 'pack', 'published')
			`, fixture.tenantID, fixture.storeID, fixture.outletID, fixture.productID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO public.listing (
				  tenant_id, store_id, outlet_id, listing_id, product_id,
				  category_id, selling_price_paise, is_orderable, status,
				  source_import_run_id
				)
				VALUES ($1, $2, $3, $4, $5, $6, 1000, false, 'published', $7)
			`,
				fixture.tenantID,
				fixture.storeID,
				fixture.outletID,
				fixture.listingID,
				fixture.productID,
				fixture.categoryID,
				fixture.sourceImportID,
			); err != nil {
				return err
			}
		}
		if withSnapshot {
			return upsertV2068Snapshot(ctx, tx, fixture)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seed V2-068 listing %s: %v", fixture.listingID, err)
	}
}

func upsertV2068Snapshot(ctx context.Context, tx Tx, fixture v2068StockFixture) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO public.stock_snapshot (
		  tenant_id, store_id, outlet_id, stock_snapshot_id, listing_id,
		  quantity_available, stock_state, source_import_run_id, freshness_at
		)
		VALUES ($1, $2, $3, $4, $5, '9.000', 'in_stock', $6, now())
		ON CONFLICT (tenant_id, store_id, outlet_id, listing_id) DO UPDATE
		SET quantity_available = EXCLUDED.quantity_available,
		    stock_state = EXCLUDED.stock_state,
		    source_import_run_id = EXCLUDED.source_import_run_id,
		    freshness_at = EXCLUDED.freshness_at,
		    version = public.stock_snapshot.version + 1,
		    updated_at = now()
	`,
		fixture.tenantID,
		fixture.storeID,
		fixture.outletID,
		fixture.snapshotID,
		fixture.listingID,
		fixture.sourceImportID,
	)
	return err
}

func assertV2068UnscopedSeedDenied(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(ctx, `
		INSERT INTO public.store (tenant_id, store_id, name, status)
		VALUES ($1, $2, 'V2-068 unscoped seed', 'active')
	`, v2068TenantA.tenantID, v2068TenantA.storeID); err == nil {
		t.Fatal("unscoped V2-068 fixture seed unexpectedly succeeded")
	}
}

func assertV2068TenantContextExpiresAtCommit(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	fixture v2068StockFixture,
) {
	t.Helper()
	connection, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire tenant-context expiry connection: %v", err)
	}
	defer connection.Release()

	err = WithTenant(ctx, connection, v2068TenantContext(fixture), func(ctx context.Context, tx Tx) error {
		var count int
		return tx.QueryRow(ctx, `
			SELECT count(*)
			FROM public.stock_snapshot
			WHERE tenant_id = $1
		`, fixture.tenantID).Scan(&count)
	})
	if err != nil {
		t.Fatalf("run scoped tenant-context expiry probe: %v", err)
	}

	var tenantSetting string
	var unscopedCount int
	if err := connection.QueryRow(ctx, `
		SELECT
		  COALESCE(current_setting('app.tenant_id', true), ''),
		  (SELECT count(*) FROM public.stock_snapshot)
	`).Scan(&tenantSetting, &unscopedCount); err != nil {
		t.Fatalf("read post-commit tenant context: %v", err)
	}
	if tenantSetting != "" || unscopedCount != 0 {
		t.Fatalf(
			"post-commit tenant context setting=%q unscoped_count=%d, want empty/0",
			tenantSetting,
			unscopedCount,
		)
	}
}

func assertV2068UnknownAccount(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	fixture v2068StockFixture,
) {
	t.Helper()
	err := WithTenant(ctx, pool, v2068TenantContext(fixture), func(ctx context.Context, tx Tx) error {
		params := GetV2068StockAccountParams{
			TenantID:  v2068UUID(t, fixture.tenantID),
			StoreID:   v2068UUID(t, fixture.storeID),
			OutletID:  v2068UUID(t, fixture.outletID),
			ListingID: v2068UUID(t, fixture.listingID),
		}
		queries := New(nil)
		account, err := queries.GetV2068StockAccount(ctx, tx, params)
		if err != nil {
			return err
		}
		locked, err := queries.LockV2068StockAccount(ctx, tx, LockV2068StockAccountParams(params))
		if err != nil {
			return err
		}
		if account.ImportedOnHand != 0 ||
			account.ActiveUnfulfilledCommitments != 0 ||
			account.FulfilledConsumptionAfterSourceObservedAt != 0 ||
			account.AvailableToSell != 0 ||
			account.Version != 1 ||
			account.SourceObservedAt.Valid ||
			account.SourceProvenanceKind.Valid ||
			account.SourceProvenanceHash.Valid ||
			account.SourceFactID.Valid ||
			account.SourceVersion.Valid ||
			account.OnlineSuppressedAt.Valid ||
			account.OnlineSuppressionReason.Valid ||
			account.OnlineSuppressionSourceProducer.Valid ||
			account.OnlineSuppressionSourceFactID.Valid ||
			locked.SourceObservedAt.Valid ||
			locked.SourceProvenanceKind.Valid ||
			locked.SourceProvenanceHash.Valid ||
			locked.SourceFactID.Valid ||
			locked.SourceVersion.Valid ||
			locked.OnlineSuppressedAt.Valid ||
			locked.OnlineSuppressionReason.Valid ||
			locked.OnlineSuppressionSourceProducer.Valid ||
			locked.OnlineSuppressionSourceFactID.Valid {
			return errors.New("stock account is not the exact zero/unknown/version-one bootstrap")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("read zero/unknown account for %s: %v", fixture.listingID, err)
	}
}

func v2068UUID(t *testing.T, value string) pgtype.UUID {
	t.Helper()
	var result pgtype.UUID
	if err := result.Scan(value); err != nil {
		t.Fatalf("parse V2-068 UUID %q: %v", value, err)
	}
	return result
}

func assertV2068UnknownSourceCannotCarryImportedStock(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	t.Helper()
	err := WithTenant(ctx, pool, v2068TenantContext(v2068TenantA), func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE public.listing_stock_account
			SET imported_on_hand = 1,
			    available_to_sell = 1
			WHERE tenant_id = $1
			  AND store_id = $2
			  AND outlet_id = $3
			  AND listing_id = $4
		`,
			v2068TenantA.tenantID,
			v2068TenantA.storeID,
			v2068TenantA.outletID,
			v2068TenantA.listingID,
		)
		return err
	})
	if err == nil {
		t.Fatal("stock account accepted imported stock without source provenance")
	}
	assertV2068UnknownAccount(t, ctx, pool, v2068TenantA)
}

func assertV2068PartialSourceAndSuppressionDenied(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	t.Helper()
	for _, testCase := range []struct {
		name string
		set  string
	}{
		{
			name: "partial source provenance",
			set:  "source_observed_at = now()",
		},
		{
			name: "partial suppression provenance",
			set:  "online_suppressed_at = now()",
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			err := WithTenant(ctx, pool, v2068TenantContext(v2068TenantA), func(ctx context.Context, tx Tx) error {
				_, updateErr := tx.Exec(ctx, `
					UPDATE public.listing_stock_account
					SET `+testCase.set+`
					WHERE tenant_id = $1
					  AND store_id = $2
					  AND outlet_id = $3
					  AND listing_id = $4
				`,
					v2068TenantA.tenantID,
					v2068TenantA.storeID,
					v2068TenantA.outletID,
					v2068TenantA.listingID,
				)
				return updateErr
			})
			if err == nil {
				t.Fatalf("%s unexpectedly satisfied completeness constraint", testCase.name)
			}
		})
	}
}

func assertV2068ExceptionMutationDenied(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	exceptionID string,
	operation string,
) {
	t.Helper()
	var statement string
	switch operation {
	case "UPDATE":
		statement = `
			UPDATE public.stock_overcommitment_exception
			SET detected_at = now()
			WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3 AND exception_id = $4
		`
	case "DELETE":
		statement = `
			DELETE FROM public.stock_overcommitment_exception
			WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3 AND exception_id = $4
		`
	default:
		t.Fatalf("unsupported immutable mutation probe %q", operation)
	}
	err := WithTenant(ctx, pool, v2068TenantContext(v2068TenantA), func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, statement,
			v2068TenantA.tenantID,
			v2068TenantA.storeID,
			v2068TenantA.outletID,
			exceptionID,
		)
		return err
	})
	if err == nil {
		t.Fatalf("immutable overcommitment exception %s unexpectedly succeeded", operation)
	}
}

func assertV2068MigratorGrantsRevoked(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	t.Helper()
	var directGrantCount int
	err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM pg_catalog.pg_class AS relation
		CROSS JOIN LATERAL pg_catalog.aclexplode(
		  COALESCE(relation.relacl, pg_catalog.acldefault('r', relation.relowner))
		) AS privilege
		JOIN pg_catalog.pg_roles AS grantee ON grantee.oid = privilege.grantee
		WHERE relation.oid IN (
		  'public.stock_snapshot'::regclass,
		  'public.listing_stock_account'::regclass
		)
		  AND grantee.rolname = 'zapna_core_migrator'
	`).Scan(&directGrantCount)
	if err != nil {
		t.Fatalf("inspect migrator grants: %v", err)
	}
	if directGrantCount != 0 {
		t.Fatalf("temporary migrator relation grants remaining = %d, want 0", directGrantCount)
	}
}

func assertV2068MigratorSourceGrantRevoked(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	t.Helper()
	var directGrantCount int
	err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM pg_catalog.pg_class AS relation
		CROSS JOIN LATERAL pg_catalog.aclexplode(
		  COALESCE(relation.relacl, pg_catalog.acldefault('r', relation.relowner))
		) AS privilege
		JOIN pg_catalog.pg_roles AS grantee ON grantee.oid = privilege.grantee
		WHERE relation.oid = 'public.stock_snapshot'::regclass
		  AND grantee.rolname = 'zapna_core_migrator'
	`).Scan(&directGrantCount)
	if err != nil {
		t.Fatalf("inspect source migrator grants: %v", err)
	}
	if directGrantCount != 0 {
		t.Fatalf("temporary stock_snapshot migrator grants remaining = %d, want 0", directGrantCount)
	}
}

func assertV2068RelationSecurity(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	var relationCount, policyCount int
	err := pool.QueryRow(ctx, `
		SELECT
		  (
		    SELECT count(*)
		    FROM pg_catalog.pg_class AS relation
		    JOIN pg_catalog.pg_namespace AS namespace
		      ON namespace.oid = relation.relnamespace
		    JOIN pg_catalog.pg_roles AS owner_role
		      ON owner_role.oid = relation.relowner
		    WHERE namespace.nspname = 'public'
		      AND relation.relname IN (
		        'listing_stock_account',
		        'stock_overcommitment_exception'
		      )
		      AND relation.relkind = 'r'
		      AND owner_role.rolname = 'zapna_core_owner'
		      AND relation.relrowsecurity
		      AND relation.relforcerowsecurity
		  ),
		  (
		    SELECT count(*)
		    FROM pg_catalog.pg_policy AS policy
		    WHERE (
		      (
		        policy.polrelid = 'public.listing_stock_account'::regclass
		        AND policy.polname = 'listing_stock_account_tenant_isolation'
		      ) OR (
		        policy.polrelid = 'public.stock_overcommitment_exception'::regclass
		        AND policy.polname = 'stock_overcommitment_exception_tenant_isolation'
		      )
		    )
		    AND policy.polpermissive
		    AND policy.polcmd = '*'
		    AND policy.polroles = ARRAY[0::oid]
		    AND policy.polqual IS NOT NULL
		    AND policy.polwithcheck IS NOT NULL
		  )
	`).Scan(&relationCount, &policyCount)
	if err != nil {
		t.Fatalf("inspect V2-068 owner/RLS/policies: %v", err)
	}
	if relationCount != 2 || policyCount != 2 {
		t.Fatalf("V2-068 relation security count relation=%d policy=%d, want 2/2", relationCount, policyCount)
	}
}

func assertV2068RuntimeACLs(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	var (
		accountSelect, accountInsert, accountUpdate                       bool
		accountDelete, accountTruncate, accountReferences, accountTrigger bool
		exceptionSelect, exceptionInsert                                  bool
		exceptionUpdate, exceptionDelete, exceptionTruncate               bool
		exceptionReferences, exceptionTrigger                             bool
		forbiddenDirectGrants, grantOptions, columnGrants                 int
		forbiddenFunctionGrants                                           int
	)
	err := pool.QueryRow(ctx, `
		SELECT
		  has_table_privilege('zapna_core_runtime', 'public.listing_stock_account', 'SELECT'),
		  has_table_privilege('zapna_core_runtime', 'public.listing_stock_account', 'INSERT'),
		  has_table_privilege('zapna_core_runtime', 'public.listing_stock_account', 'UPDATE'),
		  has_table_privilege('zapna_core_runtime', 'public.listing_stock_account', 'DELETE'),
		  has_table_privilege('zapna_core_runtime', 'public.listing_stock_account', 'TRUNCATE'),
		  has_table_privilege('zapna_core_runtime', 'public.listing_stock_account', 'REFERENCES'),
		  has_table_privilege('zapna_core_runtime', 'public.listing_stock_account', 'TRIGGER'),
		  has_table_privilege('zapna_core_runtime', 'public.stock_overcommitment_exception', 'SELECT'),
		  has_table_privilege('zapna_core_runtime', 'public.stock_overcommitment_exception', 'INSERT'),
		  has_table_privilege('zapna_core_runtime', 'public.stock_overcommitment_exception', 'UPDATE'),
		  has_table_privilege('zapna_core_runtime', 'public.stock_overcommitment_exception', 'DELETE'),
		  has_table_privilege('zapna_core_runtime', 'public.stock_overcommitment_exception', 'TRUNCATE'),
		  has_table_privilege('zapna_core_runtime', 'public.stock_overcommitment_exception', 'REFERENCES'),
		  has_table_privilege('zapna_core_runtime', 'public.stock_overcommitment_exception', 'TRIGGER'),
		  (
		    SELECT count(*)
		    FROM pg_catalog.pg_class AS relation
		    CROSS JOIN LATERAL pg_catalog.aclexplode(relation.relacl) AS privilege
		    LEFT JOIN pg_catalog.pg_roles AS grantee ON grantee.oid = privilege.grantee
		    WHERE relation.oid IN (
		      'public.listing_stock_account'::regclass,
		      'public.stock_overcommitment_exception'::regclass
		    )
		      AND (
		        privilege.grantee = 0
		        OR grantee.rolname = 'zapna_core_migrator'
		      )
		  ),
		  (
		    SELECT count(*)
		    FROM pg_catalog.pg_class AS relation
		    CROSS JOIN LATERAL pg_catalog.aclexplode(relation.relacl) AS privilege
		    WHERE relation.oid IN (
		      'public.listing_stock_account'::regclass,
		      'public.stock_overcommitment_exception'::regclass
		    )
		      AND privilege.is_grantable
		  ),
		  (
		    SELECT count(*)
		    FROM pg_catalog.pg_attribute AS attribute
		    WHERE attribute.attrelid IN (
		      'public.listing_stock_account'::regclass,
		      'public.stock_overcommitment_exception'::regclass
		    )
		      AND attribute.attacl IS NOT NULL
		  ),
		  (
		    SELECT count(*)
		    FROM pg_catalog.pg_proc AS function
		    CROSS JOIN LATERAL pg_catalog.aclexplode(function.proacl) AS privilege
		    LEFT JOIN pg_catalog.pg_roles AS grantee ON grantee.oid = privilege.grantee
		    WHERE function.oid IN (
		      'public.v2_068_reject_overcommitment_exception_mutation()'::regprocedure,
		      'public.v2_068_cover_stock_snapshot_insert()'::regprocedure
		    )
		      AND (
		        privilege.grantee = 0
		        OR grantee.rolname IN ('zapna_core_runtime', 'zapna_core_migrator')
		      )
		  )
	`).Scan(
		&accountSelect,
		&accountInsert,
		&accountUpdate,
		&accountDelete,
		&accountTruncate,
		&accountReferences,
		&accountTrigger,
		&exceptionSelect,
		&exceptionInsert,
		&exceptionUpdate,
		&exceptionDelete,
		&exceptionTruncate,
		&exceptionReferences,
		&exceptionTrigger,
		&forbiddenDirectGrants,
		&grantOptions,
		&columnGrants,
		&forbiddenFunctionGrants,
	)
	if err != nil {
		t.Fatalf("inspect V2-068 runtime ACLs: %v", err)
	}
	if !accountSelect ||
		!accountInsert ||
		!accountUpdate ||
		accountDelete ||
		accountTruncate ||
		accountReferences ||
		accountTrigger ||
		!exceptionSelect ||
		!exceptionInsert ||
		exceptionUpdate ||
		exceptionDelete ||
		exceptionTruncate ||
		exceptionReferences ||
		exceptionTrigger ||
		forbiddenDirectGrants != 0 ||
		grantOptions != 0 ||
		columnGrants != 0 ||
		forbiddenFunctionGrants != 0 {
		t.Fatalf(
			"V2-068 ACL mismatch account=%t/%t/%t/%t/%t/%t/%t exception=%t/%t/%t/%t/%t/%t/%t direct=%d grant_options=%d columns=%d functions=%d",
			accountSelect,
			accountInsert,
			accountUpdate,
			accountDelete,
			accountTruncate,
			accountReferences,
			accountTrigger,
			exceptionSelect,
			exceptionInsert,
			exceptionUpdate,
			exceptionDelete,
			exceptionTruncate,
			exceptionReferences,
			exceptionTrigger,
			forbiddenDirectGrants,
			grantOptions,
			columnGrants,
			forbiddenFunctionGrants,
		)
	}
}

func assertV2068SourceSecurityUnchanged(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	before string,
) {
	t.Helper()
	after := readV2068SourceSecurityFingerprint(t, ctx, pool)
	if after != before {
		t.Fatalf("stock_snapshot security changed after failed V2-068 migration:\nbefore=%s\nafter=%s", before, after)
	}
}

func readV2068SourceSecurityFingerprint(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
) string {
	t.Helper()
	var fingerprint string
	err := pool.QueryRow(ctx, `
		SELECT concat_ws(
		  '|',
		  owner_role.rolname,
		  source_relation.relrowsecurity::text,
		  source_relation.relforcerowsecurity::text,
		  COALESCE(source_relation.relacl::text, '<null>'),
		  COALESCE(
		    (
		      SELECT string_agg(
		        concat_ws(
		          ':',
		          policy.polname,
		          policy.polpermissive::text,
		          policy.polcmd,
		          policy.polroles::text,
		          pg_catalog.pg_get_expr(policy.polqual, policy.polrelid),
		          pg_catalog.pg_get_expr(policy.polwithcheck, policy.polrelid)
		        ),
		        ','
		        ORDER BY policy.polname
		      )
		      FROM pg_catalog.pg_policy AS policy
		      WHERE policy.polrelid = source_relation.oid
		    ),
		    '<none>'
		  )
		)
		FROM pg_catalog.pg_class AS source_relation
		JOIN pg_catalog.pg_namespace AS source_namespace
		  ON source_namespace.oid = source_relation.relnamespace
		JOIN pg_catalog.pg_roles AS owner_role
		  ON owner_role.oid = source_relation.relowner
		WHERE source_namespace.nspname = 'public'
		  AND source_relation.relname = 'stock_snapshot'
		  AND source_relation.relkind = 'r'
	`).Scan(&fingerprint)
	if err != nil {
		t.Fatalf("read stock_snapshot security fingerprint: %v", err)
	}
	return fingerprint
}

func waitV2068DatabasePredicate(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	query string,
	description string,
	earlyResult <-chan error,
) {
	t.Helper()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case err := <-earlyResult:
			t.Fatalf("%s ended before the expected barrier: %v", description, err)
		default:
		}
		var ready bool
		if err := pool.QueryRow(ctx, query).Scan(&ready); err != nil {
			t.Fatalf("inspect %s: %v", description, err)
		}
		if ready {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("timed out waiting for %s: %v", description, ctx.Err())
		case <-ticker.C:
		}
	}
}

func v2068TenantContext(fixture v2068StockFixture) TenantContext {
	return TenantContext{
		TenantID:  fixture.tenantID,
		RequestID: "request-v2-068-" + fixture.tenantID,
		ActorID:   "actor-v2-068",
	}
}
