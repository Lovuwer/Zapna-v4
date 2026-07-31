//go:build integration

package db

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestV2068StockAccountQueryIntegration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), v2068TestTimeout)
	defer cancel()

	pool, cleanup := openV2068HeadFixture(t, ctx, "v2068-rebase-query")
	defer cleanupV2068Fixture(t, cleanup)
	seedV2068Listing(t, ctx, pool, v2068TenantA, true, true)

	params := v2068RebaseScopeParams(t, v2068TenantA)
	observedAt := time.Date(2026, 7, 31, 9, 0, 0, 0, time.UTC)
	updatedAt := observedAt.Add(time.Hour)
	err := WithTenant(ctx, pool, v2068TenantContext(v2068TenantA), func(ctx context.Context, tx Tx) error {
		if _, err := tx.Exec(ctx, `
			UPDATE public.listing_stock_account
			SET active_unfulfilled_commitments = 3,
			    available_to_sell = 0,
			    online_suppressed_at = $5,
			    online_suppression_reason = 'picker_unavailable',
			    online_suppression_source_producer = 'picker:resolution',
			    online_suppression_source_fact_id = 'picker:unavailable-line'
			WHERE tenant_id = $1
			  AND store_id = $2
			  AND outlet_id = $3
			  AND listing_id = $4
		`,
			v2068TenantA.tenantID,
			v2068TenantA.storeID,
			v2068TenantA.outletID,
			v2068TenantA.listingID,
			observedAt.Add(-time.Hour),
		); err != nil {
			return err
		}
		queries := New(nil)
		snapshot, account, err := lockV2068RebasePair(ctx, queries, tx, params)
		if err != nil {
			return err
		}
		if snapshot.Version != 1 ||
			account.Version != 1 ||
			account.ActiveUnfulfilledCommitments != 3 ||
			!account.OnlineSuppressedAt.Valid ||
			account.OnlineSuppressionReason.String != "picker_unavailable" ||
			account.OnlineSuppressionSourceProducer.String != "picker:resolution" ||
			account.OnlineSuppressionSourceFactID.String != "picker:unavailable-line" {
			return errors.New("unexpected initial stock pair")
		}
		accountResult, err := queries.UpdateV2068StockAccountRebase(ctx, tx, UpdateV2068StockAccountRebaseParams{
			ImportedOnHand:                        2,
			AvailableToSell:                       0,
			SourceObservedAt:                      v2068Timestamptz(observedAt),
			SourceProvenanceKind:                  "source_field",
			SourceProvenanceHash:                  v2068RebaseSourceHash,
			SourceFactID:                          "apply:rebase-query",
			SourceVersion:                         1,
			UpdatedAt:                             v2068Timestamptz(updatedAt),
			TenantID:                              params.TenantID,
			StoreID:                               params.StoreID,
			OutletID:                              params.OutletID,
			ListingID:                             params.ListingID,
			ExpectedVersion:                       account.Version,
			PreservedActiveUnfulfilledCommitments: account.ActiveUnfulfilledCommitments,
			PreservedFulfilledConsumptionAfterSourceObservedAt: account.FulfilledConsumptionAfterSourceObservedAt,
		})
		if err != nil {
			return err
		}
		if accountResult.Version != 2 ||
			accountResult.ActiveUnfulfilledCommitments != 3 ||
			accountResult.FulfilledConsumptionAfterSourceObservedAt != 0 {
			return errors.New("account rebase did not preserve counters and increment once")
		}
		exception, err := queries.InsertV2068StockOvercommitmentException(
			ctx,
			tx,
			v2068ExceptionParams(t, params, "apply:rebase-query"),
		)
		if err != nil {
			return err
		}
		if !exception.ExactMatch {
			return errors.New("new exception did not return an exact match")
		}
		projection, err := queries.UpdateV2068StockProjection(ctx, tx, UpdateV2068StockProjectionParams{
			QuantityAvailable: "0.000",
			StockState:        "paused",
			UpdatedAt:         v2068Timestamptz(updatedAt),
			TenantID:          params.TenantID,
			StoreID:           params.StoreID,
			OutletID:          params.OutletID,
			ListingID:         params.ListingID,
			ExpectedVersion:   snapshot.Version,
		})
		if err != nil {
			return err
		}
		if projection.Version != 2 || projection.QuantityAvailable != "0.000" {
			return errors.New("projection rebase did not increment once")
		}
		verified, err := queries.VerifyV2068StockRebaseResult(ctx, tx, VerifyV2068StockRebaseResultParams(params))
		if err != nil {
			return err
		}
		if verified.AccountVersion != 2 ||
			verified.ProjectionVersion != 2 ||
			verified.ImportedOnHand != 2 ||
			verified.ActiveUnfulfilledCommitments != 3 ||
			verified.QuantityAvailable != "0.000" ||
			verified.StockState != "paused" ||
			verified.OnlineSuppressionReason.String != "picker_unavailable" ||
			verified.OnlineSuppressionSourceProducer.String != "picker:resolution" ||
			verified.OnlineSuppressionSourceFactID.String != "picker:unavailable-line" ||
			verified.SourceImportRunID != snapshot.SourceImportRunID ||
			!verified.FreshnessAt.Time.Equal(snapshot.FreshnessAt.Time) {
			return errors.New("verified stock pair disagrees with accepted rebase")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("apply V2-068 query seam: %v", err)
	}

	err = WithTenant(ctx, pool, v2068TenantContext(v2068TenantA), func(ctx context.Context, tx Tx) error {
		queries := New(nil)
		if _, err := queries.UpdateV2068StockAccountRebase(ctx, tx, UpdateV2068StockAccountRebaseParams{
			ImportedOnHand:                        2,
			AvailableToSell:                       0,
			SourceObservedAt:                      v2068Timestamptz(observedAt),
			SourceProvenanceKind:                  "source_field",
			SourceProvenanceHash:                  v2068RebaseSourceHash,
			SourceFactID:                          "apply:rebase-query",
			SourceVersion:                         1,
			UpdatedAt:                             v2068Timestamptz(updatedAt),
			TenantID:                              params.TenantID,
			StoreID:                               params.StoreID,
			OutletID:                              params.OutletID,
			ListingID:                             params.ListingID,
			ExpectedVersion:                       1,
			PreservedActiveUnfulfilledCommitments: 3,
			PreservedFulfilledConsumptionAfterSourceObservedAt: 0,
		}); !errors.Is(err, pgx.ErrNoRows) {
			return errors.New("stale account CAS unexpectedly succeeded")
		}
		replayed, err := queries.InsertV2068StockOvercommitmentException(
			ctx,
			tx,
			v2068ExceptionParams(t, params, "apply:rebase-query"),
		)
		if err != nil || !replayed.ExactMatch {
			return errors.New("identical exception replay did not resolve to the stored fact")
		}
		existing, err := queries.GetV2068StockOvercommitmentExceptionBySource(
			ctx,
			tx,
			GetV2068StockOvercommitmentExceptionBySourceParams{
				TenantID:     params.TenantID,
				StoreID:      params.StoreID,
				OutletID:     params.OutletID,
				ListingID:    params.ListingID,
				SourceFactID: "apply:rebase-query",
			},
		)
		if err != nil {
			return err
		}
		if existing.SourceProvenanceHash != v2068RebaseSourceHash ||
			existing.ImportedOnHand != 2 ||
			existing.ActiveUnfulfilledCommitments != 3 {
			return errors.New("exception replay did not resolve to the identical stored fact")
		}
		conflicting := v2068ExceptionParams(t, params, "apply:rebase-query")
		conflicting.ImportedOnHand = 1
		conflict, err := queries.InsertV2068StockOvercommitmentException(ctx, tx, conflicting)
		if err != nil {
			return err
		}
		if conflict.ExactMatch {
			return errors.New("conflicting exception fact was accepted as an identical replay")
		}
		if conflict.ImportedOnHand != existing.ImportedOnHand ||
			conflict.SourceProvenanceHash != existing.SourceProvenanceHash {
			return errors.New("conflicting exception reuse mutated immutable evidence")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("verify V2-068 CAS and exception replay: %v", err)
	}

	err = WithTenant(ctx, pool, v2068TenantContext(v2068TenantB), func(ctx context.Context, tx Tx) error {
		_, err := New(nil).LockV2068StockSnapshot(ctx, tx, LockV2068StockSnapshotParams(params))
		return err
	})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("cross-tenant stock lock error = %v, want no rows", err)
	}
}

func TestV2068StockLockOrderIntegration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), v2068TestTimeout)
	defer cancel()

	pool, cleanup := openV2068HeadFixture(t, ctx, "v2068-rebase-lock-order")
	defer cleanupV2068Fixture(t, cleanup)
	seedV2068Listing(t, ctx, pool, v2068TenantA, true, true)
	params := v2068RebaseScopeParams(t, v2068TenantA)

	firstLocked := make(chan struct{})
	releaseFirst := make(chan struct{})
	firstResult := make(chan error, 1)
	go func() {
		firstResult <- WithTenant(ctx, pool, v2068TenantContext(v2068TenantA), func(ctx context.Context, tx Tx) error {
			if _, err := New(nil).LockV2068StockSnapshot(ctx, tx, LockV2068StockSnapshotParams(params)); err != nil {
				return err
			}
			close(firstLocked)
			<-releaseFirst
			return nil
		})
	}()
	select {
	case <-firstLocked:
	case <-ctx.Done():
		t.Fatalf("first snapshot lock: %v", ctx.Err())
	}

	secondResult := make(chan error, 1)
	go func() {
		secondResult <- WithTenant(ctx, pool, v2068TenantContext(v2068TenantA), func(ctx context.Context, tx Tx) error {
			_, _, err := lockV2068RebasePair(ctx, New(nil), tx, params)
			return err
		})
	}()

	accountProbe := make(chan error, 1)
	go func() {
		accountProbe <- WithTenant(ctx, pool, v2068TenantContext(v2068TenantA), func(ctx context.Context, tx Tx) error {
			_, err := New(nil).LockV2068StockAccount(ctx, tx, LockV2068StockAccountParams(params))
			return err
		})
	}()
	select {
	case err := <-accountProbe:
		if err != nil {
			t.Fatalf("account probe while snapshot waiter is blocked: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("snapshot-first waiter reached or blocked the account lock before owning the snapshot")
	}
	select {
	case err := <-secondResult:
		t.Fatalf("second lock pair completed before snapshot release: %v", err)
	default:
	}
	close(releaseFirst)
	if err := <-firstResult; err != nil {
		t.Fatalf("release first snapshot lock: %v", err)
	}
	if err := <-secondResult; err != nil {
		t.Fatalf("second snapshot-account lock pair: %v", err)
	}
}

func TestV2068StockRebaseRollbackIntegration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), v2068TestTimeout)
	defer cancel()

	pool, cleanup := openV2068HeadFixture(t, ctx, "v2068-rebase-rollback")
	defer cleanupV2068Fixture(t, cleanup)
	seedV2068Listing(t, ctx, pool, v2068TenantA, true, true)
	params := v2068RebaseScopeParams(t, v2068TenantA)
	rollbackMarker := errors.New("rollback V2-068 rebase")
	observedAt := time.Date(2026, 7, 31, 9, 0, 0, 0, time.UTC)

	err := WithTenant(ctx, pool, v2068TenantContext(v2068TenantA), func(ctx context.Context, tx Tx) error {
		queries := New(nil)
		snapshot, account, err := lockV2068RebasePair(ctx, queries, tx, params)
		if err != nil {
			return err
		}
		if _, err := queries.UpdateV2068StockAccountRebase(ctx, tx, UpdateV2068StockAccountRebaseParams{
			ImportedOnHand:                        5,
			AvailableToSell:                       5,
			SourceObservedAt:                      v2068Timestamptz(observedAt),
			SourceProvenanceKind:                  "source_field",
			SourceProvenanceHash:                  v2068RebaseSourceHash,
			SourceFactID:                          "apply:rollback",
			SourceVersion:                         1,
			UpdatedAt:                             v2068Timestamptz(observedAt),
			TenantID:                              params.TenantID,
			StoreID:                               params.StoreID,
			OutletID:                              params.OutletID,
			ListingID:                             params.ListingID,
			ExpectedVersion:                       account.Version,
			PreservedActiveUnfulfilledCommitments: account.ActiveUnfulfilledCommitments,
			PreservedFulfilledConsumptionAfterSourceObservedAt: account.FulfilledConsumptionAfterSourceObservedAt,
		}); err != nil {
			return err
		}
		if _, err := queries.UpdateV2068StockProjection(ctx, tx, UpdateV2068StockProjectionParams{
			QuantityAvailable: "5.000",
			StockState:        "in_stock",
			UpdatedAt:         v2068Timestamptz(observedAt),
			TenantID:          params.TenantID,
			StoreID:           params.StoreID,
			OutletID:          params.OutletID,
			ListingID:         params.ListingID,
			ExpectedVersion:   snapshot.Version,
		}); err != nil {
			return err
		}
		return rollbackMarker
	})
	if !errors.Is(err, rollbackMarker) {
		t.Fatalf("rollback transaction error = %v", err)
	}

	err = WithTenant(ctx, pool, v2068TenantContext(v2068TenantA), func(ctx context.Context, tx Tx) error {
		result, err := New(nil).VerifyV2068StockRebaseResult(ctx, tx, VerifyV2068StockRebaseResultParams(params))
		if err != nil {
			return err
		}
		if result.AccountVersion != 1 ||
			result.ProjectionVersion != 1 ||
			result.ImportedOnHand != 0 ||
			result.QuantityAvailable != "9.000" ||
			result.SourceFactID.Valid {
			return errors.New("rolled-back rebase left partial account or projection state")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("verify V2-068 rebase rollback: %v", err)
	}
}

const v2068RebaseSourceHash = "sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"

func v2068RebaseScopeParams(t *testing.T, fixture v2068StockFixture) LockV2068StockSnapshotParams {
	t.Helper()
	return LockV2068StockSnapshotParams{
		TenantID:  v2068UUID(t, fixture.tenantID),
		StoreID:   v2068UUID(t, fixture.storeID),
		OutletID:  v2068UUID(t, fixture.outletID),
		ListingID: v2068UUID(t, fixture.listingID),
	}
}

func lockV2068RebasePair(
	ctx context.Context,
	queries *Queries,
	tx Tx,
	params LockV2068StockSnapshotParams,
) (LockV2068StockSnapshotRow, LockV2068StockAccountRow, error) {
	snapshot, err := queries.LockV2068StockSnapshot(ctx, tx, params)
	if err != nil {
		return LockV2068StockSnapshotRow{}, LockV2068StockAccountRow{}, err
	}
	account, err := queries.LockV2068StockAccount(ctx, tx, LockV2068StockAccountParams(params))
	if err != nil {
		return LockV2068StockSnapshotRow{}, LockV2068StockAccountRow{}, err
	}
	return snapshot, account, nil
}

func v2068ExceptionParams(
	t *testing.T,
	scope LockV2068StockSnapshotParams,
	sourceFactID string,
) InsertV2068StockOvercommitmentExceptionParams {
	t.Helper()
	return InsertV2068StockOvercommitmentExceptionParams{
		TenantID:                     scope.TenantID,
		StoreID:                      scope.StoreID,
		OutletID:                     scope.OutletID,
		ExceptionID:                  v2068UUID(t, "68000000-0000-4000-8000-000000000091"),
		ListingID:                    scope.ListingID,
		SourceFactID:                 sourceFactID,
		SourceProvenanceHash:         v2068RebaseSourceHash,
		ImportedOnHand:               2,
		ActiveUnfulfilledCommitments: 3,
		FulfilledConsumptionAfterSourceObservedAt: 0,
	}
}

func v2068Timestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}
