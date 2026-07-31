//go:build integration

package db_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/orderroot"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

const (
	v2068Plan04IdempotencyScope = "v2-068.plan04.stock"
	v2068Plan04TestTimeout      = 5 * time.Minute
	v2068Plan04SourceHash       = "sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
	v2068RebaseSourceHash       = v2068Plan04SourceHash
)

var (
	v2068Plan04Now              = time.Date(2026, 7, 31, 12, 0, 0, 0, time.UTC)
	v2068Plan04Rollback         = errors.New("v2-068 plan04 rollback")
	v2068Plan04Unavailable      = errors.New("v2-068 plan04 stock unavailable")
	v2068Plan04Unknown          = errors.New("v2-068 plan04 source unknown")
	v2068Plan04Ambiguous        = errors.New("v2-068 plan04 commit outcome ambiguous")
	v2068Plan04DuplicateListing = errors.New("v2-068 plan04 duplicate listing")
)

type Tx = coredb.Tx
type LockV2068StockSnapshotParams = coredb.LockV2068StockSnapshotParams
type LockV2068StockSnapshotRow = coredb.LockV2068StockSnapshotRow
type LockV2068StockAccountParams = coredb.LockV2068StockAccountParams
type LockV2068StockAccountRow = coredb.LockV2068StockAccountRow
type UpdateV2068StockAccountRebaseParams = coredb.UpdateV2068StockAccountRebaseParams
type InsertV2068StockOvercommitmentExceptionParams = coredb.InsertV2068StockOvercommitmentExceptionParams
type UpdateV2068StockProjectionParams = coredb.UpdateV2068StockProjectionParams
type VerifyV2068StockRebaseResultParams = coredb.VerifyV2068StockRebaseResultParams

type v2068Plan04FixtureData struct {
	tenantID       string
	storeID        string
	outletID       string
	categoryID     string
	productID      string
	listingID      string
	snapshotID     string
	sourceImportID string
}

type v2068StockFixture = v2068Plan04FixtureData

func New(db any) *coredb.Queries {
	return coredb.New(db)
}

func WithTenant(
	ctx context.Context,
	beginner any,
	tenant coredb.TenantContext,
	fn func(context.Context, coredb.Tx) error,
) error {
	return coredb.WithTenant(ctx, beginner, tenant, fn)
}

type v2068Plan04Trace struct {
	mu    sync.Mutex
	steps []string
}

func (trace *v2068Plan04Trace) add(step string) {
	if trace == nil {
		return
	}
	trace.mu.Lock()
	defer trace.mu.Unlock()
	trace.steps = append(trace.steps, step)
}

func (trace *v2068Plan04Trace) snapshot() []string {
	if trace == nil {
		return nil
	}
	trace.mu.Lock()
	defer trace.mu.Unlock()
	return append([]string(nil), trace.steps...)
}

type v2068Plan04Hooks struct {
	beforeLocks func()
	afterLocks  func()
}

type v2068Plan04Import struct {
	fixture        v2068Plan04FixtureData
	imported       int64
	observedAt     time.Time
	provenanceHash string
	sourceFactID   string
	sourceVersion  int64
	key            string
	trace          *v2068Plan04Trace
	hooks          v2068Plan04Hooks
	fault          error
	attempts       *atomic.Int32
}

type v2068Plan04Writer struct {
	fixture    v2068Plan04FixtureData
	kind       string
	amount     int64
	occurredAt time.Time
	key        string
	trace      *v2068Plan04Trace
	hooks      v2068Plan04Hooks
}

type v2068Plan04State struct {
	imported      int64
	commitments   int64
	consumption   int64
	available     int64
	sourceFact    string
	accountVer    int64
	quantity      string
	stockState    string
	projectionVer int64
	suppressed    bool
}

type v2068Plan04AmbiguousBeginner struct {
	connection *pgxpool.Conn
	commitErr  error
}

func (beginner v2068Plan04AmbiguousBeginner) Begin(
	ctx context.Context,
) (coredb.Tx, error) {
	tx, err := beginner.connection.Begin(ctx)
	if err != nil {
		return nil, err
	}
	return &v2068Plan04AmbiguousTx{
		Tx:        tx,
		commitErr: beginner.commitErr,
	}, nil
}

type v2068Plan04AmbiguousTx struct {
	coredb.Tx
	commitErr error
}

func (tx *v2068Plan04AmbiguousTx) Commit(ctx context.Context) error {
	if err := tx.Tx.Commit(ctx); err != nil {
		return err
	}
	return tx.commitErr
}

type v2068Plan04LockedPair struct {
	fixture  v2068StockFixture
	scope    LockV2068StockSnapshotParams
	snapshot LockV2068StockSnapshotRow
	account  LockV2068StockAccountRow
}

func TestV2068ImportSurrogateConcurrency(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), v2068Plan04TestTimeout)
	defer cancel()

	pool, cleanup := v2068Plan04OpenHeadFixture(t, ctx, "v2068-plan04-concurrency")
	defer v2068Plan04CleanupFixture(t, cleanup)

	t.Run("import versus last stock commitment in both arrival orders", func(t *testing.T) {
		for index, importFirst := range []bool{true, false} {
			name := "commitment-first"
			if importFirst {
				name = "import-first"
			}
			t.Run(name, func(t *testing.T) {
				fixture := v2068Plan04Fixture(10 + index)
				seedV2068Listing(t, ctx, pool, fixture, true, true)
				v2068Plan04MustImport(t, ctx, pool, v2068Plan04Import{
					fixture:       fixture,
					imported:      1,
					observedAt:    v2068Plan04Now.Add(-2 * time.Hour),
					sourceFactID:  fmt.Sprintf("apply:plan04-last-stock-initial-%d", index),
					sourceVersion: 1,
					key:           fmt.Sprintf("plan04-initial-last-stock-%d", index),
				})

				importTrace := &v2068Plan04Trace{}
				writerTrace := &v2068Plan04Trace{}
				importCommand := v2068Plan04Import{
					fixture:       fixture,
					imported:      1,
					observedAt:    v2068Plan04Now.Add(-time.Hour),
					sourceFactID:  fmt.Sprintf("apply:plan04-last-stock-final-%d", index),
					sourceVersion: 2,
					key:           fmt.Sprintf("plan04-import-last-stock-%d", index),
					trace:         importTrace,
				}
				writerCommand := v2068Plan04Writer{
					fixture: fixture,
					kind:    "admit",
					amount:  1,
					key:     fmt.Sprintf("plan04-admit-last-stock-%d", index),
					trace:   writerTrace,
				}

				importAction := func(
					ctx context.Context,
					connection *pgxpool.Conn,
					hooks v2068Plan04Hooks,
				) error {
					importCommand.hooks = hooks
					return v2068Plan04RunImport(ctx, connection, importCommand)
				}
				writerAction := func(
					ctx context.Context,
					connection *pgxpool.Conn,
					hooks v2068Plan04Hooks,
				) error {
					writerCommand.hooks = hooks
					return v2068Plan04RunWriter(ctx, connection, writerCommand)
				}
				if importFirst {
					v2068Plan04RunBlockedPair(t, ctx, pool, importAction, writerAction)
				} else {
					v2068Plan04RunBlockedPair(t, ctx, pool, writerAction, importAction)
				}

				state := v2068Plan04ReadState(t, ctx, pool, fixture)
				if state.imported != 1 ||
					state.commitments != 1 ||
					state.consumption != 0 ||
					state.available != 0 ||
					state.quantity != "0.000" ||
					state.stockState != "out_of_stock" ||
					state.sourceFact != importCommand.sourceFactID {
					t.Fatalf("last-stock final state = %+v", state)
				}
				t.Logf("import lock trace: %v", importTrace.snapshot())
				t.Logf("commitment lock trace: %v", writerTrace.snapshot())
			})
		}
	})

	t.Run("picker suppression and nonzero counters survive import", func(t *testing.T) {
		fixture := v2068Plan04Fixture(20)
		seedV2068Listing(t, ctx, pool, fixture, true, true)
		v2068Plan04MustImport(t, ctx, pool, v2068Plan04Import{
			fixture:       fixture,
			imported:      5,
			observedAt:    v2068Plan04Now.Add(-2 * time.Hour),
			sourceFactID:  "apply:plan04-suppression-initial",
			sourceVersion: 1,
			key:           "plan04-suppression-initial",
		})
		v2068Plan04SeedCounters(t, ctx, pool, fixture, 1, 1)

		suppressTrace := &v2068Plan04Trace{}
		importTrace := &v2068Plan04Trace{}
		suppress := v2068Plan04Writer{
			fixture: fixture,
			kind:    "suppress",
			key:     "plan04-picker-unavailable",
			trace:   suppressTrace,
		}
		rebase := v2068Plan04Import{
			fixture:       fixture,
			imported:      6,
			observedAt:    v2068Plan04Now.Add(-time.Hour),
			sourceFactID:  "apply:plan04-suppression-final",
			sourceVersion: 2,
			key:           "plan04-import-suppression",
			trace:         importTrace,
		}
		v2068Plan04RunBlockedPair(
			t,
			ctx,
			pool,
			func(ctx context.Context, connection *pgxpool.Conn, hooks v2068Plan04Hooks) error {
				suppress.hooks = hooks
				return v2068Plan04RunWriter(ctx, connection, suppress)
			},
			func(ctx context.Context, connection *pgxpool.Conn, hooks v2068Plan04Hooks) error {
				rebase.hooks = hooks
				return v2068Plan04RunImport(ctx, connection, rebase)
			},
		)

		state := v2068Plan04ReadState(t, ctx, pool, fixture)
		if state.imported != 6 ||
			state.commitments != 1 ||
			state.consumption != 1 ||
			state.available != 4 ||
			state.quantity != "0.000" ||
			state.stockState != "paused" ||
			!state.suppressed {
			t.Fatalf("suppressed rebase state = %+v", state)
		}
		t.Logf("suppression lock trace: %v", suppressTrace.snapshot())
		t.Logf("suppressed import lock trace: %v", importTrace.snapshot())
	})

	t.Run("cross tenant and wrong outlet cannot block read or mutate", func(t *testing.T) {
		tenantA := v2068Plan04Fixture(30)
		tenantB := tenantA
		tenantB.tenantID = "68400000-0000-4000-8000-00000000030b"
		seedV2068Listing(t, ctx, pool, tenantA, true, true)
		seedV2068Listing(t, ctx, pool, tenantB, true, true)

		connection, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatalf("acquire tenant A lock connection: %v", err)
		}
		defer connection.Release()
		locked := make(chan struct{})
		release := make(chan struct{})
		holderResult := make(chan error, 1)
		go func() {
			holderResult <- WithTenant(ctx, connection, v2068TenantContext(tenantA), func(ctx context.Context, tx Tx) error {
				scope, err := v2068Plan04Scope(tenantA)
				if err != nil {
					return err
				}
				if _, _, err := lockV2068RebasePair(ctx, New(nil), tx, scope); err != nil {
					return err
				}
				close(locked)
				select {
				case <-release:
					return nil
				case <-ctx.Done():
					return ctx.Err()
				}
			})
		}()
		select {
		case <-locked:
		case err := <-holderResult:
			t.Fatalf("tenant A holder ended before barrier: %v", err)
		case <-ctx.Done():
			t.Fatalf("tenant A holder barrier: %v", ctx.Err())
		}

		probeCtx, cancelProbe := context.WithTimeout(ctx, 2*time.Second)
		defer cancelProbe()
		err = WithTenant(probeCtx, pool, v2068TenantContext(tenantB), func(ctx context.Context, tx Tx) error {
			tenantAScope, scopeErr := v2068Plan04Scope(tenantA)
			if scopeErr != nil {
				return scopeErr
			}
			if _, lockErr := New(nil).LockV2068StockAccount(
				ctx,
				tx,
				LockV2068StockAccountParams(tenantAScope),
			); !errors.Is(lockErr, pgx.ErrNoRows) {
				return fmt.Errorf("cross-tenant read error = %v, want no rows", lockErr)
			}
			tag, updateErr := tx.Exec(ctx, `
				UPDATE public.listing_stock_account
				SET active_unfulfilled_commitments = active_unfulfilled_commitments + 1
				WHERE tenant_id = $1
				  AND store_id = $2
				  AND outlet_id = $3
				  AND listing_id = $4
			`,
				tenantA.tenantID,
				tenantA.storeID,
				tenantA.outletID,
				tenantA.listingID,
			)
			if updateErr != nil {
				return updateErr
			}
			if tag.RowsAffected() != 0 {
				return errors.New("cross-tenant mutation changed a row")
			}
			tenantBScope, scopeErr := v2068Plan04Scope(tenantB)
			if scopeErr != nil {
				return scopeErr
			}
			_, _, lockErr := lockV2068RebasePair(ctx, New(nil), tx, tenantBScope)
			return lockErr
		})
		if err != nil {
			t.Fatalf("cross-tenant nonblocking probe: %v", err)
		}

		wrongOutlet := tenantA
		wrongOutlet.outletID = "68400000-0000-4000-8000-00000000030c"
		err = WithTenant(probeCtx, pool, v2068TenantContext(tenantA), func(ctx context.Context, tx Tx) error {
			scope, scopeErr := v2068Plan04Scope(wrongOutlet)
			if scopeErr != nil {
				return scopeErr
			}
			_, lockErr := New(nil).LockV2068StockSnapshot(ctx, tx, scope)
			if !errors.Is(lockErr, pgx.ErrNoRows) {
				return fmt.Errorf("wrong-outlet read error = %v, want no rows", lockErr)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("wrong-outlet nonblocking probe: %v", err)
		}
		close(release)
		if err := <-holderResult; err != nil {
			t.Fatalf("release tenant A holder: %v", err)
		}
	})

	t.Run("rollback leaves no account projection exception or idempotency fragment", func(t *testing.T) {
		fixture := v2068Plan04Fixture(40)
		seedV2068Listing(t, ctx, pool, fixture, true, true)
		v2068Plan04MustImport(t, ctx, pool, v2068Plan04Import{
			fixture:       fixture,
			imported:      5,
			observedAt:    v2068Plan04Now.Add(-2 * time.Hour),
			sourceFactID:  "apply:plan04-rollback-initial",
			sourceVersion: 1,
			key:           "plan04-rollback-initial",
		})
		v2068Plan04SeedCounters(t, ctx, pool, fixture, 2, 1)
		before := v2068Plan04ReadState(t, ctx, pool, fixture)

		command := v2068Plan04Import{
			fixture:       fixture,
			imported:      1,
			observedAt:    v2068Plan04Now.Add(-time.Hour),
			sourceFactID:  "apply:plan04-rollback-final",
			sourceVersion: 2,
			key:           "plan04-rollback-final",
			fault:         v2068Plan04Rollback,
		}
		if err := v2068Plan04RunImport(ctx, pool, command); !errors.Is(err, v2068Plan04Rollback) {
			t.Fatalf("rollback import error = %v", err)
		}
		after := v2068Plan04ReadState(t, ctx, pool, fixture)
		if after != before {
			t.Fatalf("rollback changed stock state: before=%+v after=%+v", before, after)
		}
		if count := v2068Plan04CountExceptions(t, ctx, pool, fixture); count != 0 {
			t.Fatalf("rollback exception count = %d, want 0", count)
		}
		if count := v2068Plan04CountIdempotency(t, ctx, pool, fixture, command.key); count != 0 {
			t.Fatalf("rollback idempotency count = %d, want 0", count)
		}
	})

	t.Run("import versus commitment release preserves exact counters", func(t *testing.T) {
		fixture := v2068Plan04Fixture(50)
		seedV2068Listing(t, ctx, pool, fixture, true, true)
		v2068Plan04MustImport(t, ctx, pool, v2068Plan04Import{
			fixture:       fixture,
			imported:      5,
			observedAt:    v2068Plan04Now.Add(-2 * time.Hour),
			sourceFactID:  "apply:plan04-release-initial",
			sourceVersion: 1,
			key:           "plan04-release-initial",
		})
		v2068Plan04SeedCounters(t, ctx, pool, fixture, 2, 1)
		rebase := v2068Plan04Import{
			fixture:       fixture,
			imported:      6,
			observedAt:    v2068Plan04Now.Add(-time.Hour),
			sourceFactID:  "apply:plan04-release-final",
			sourceVersion: 2,
			key:           "plan04-import-release",
			trace:         &v2068Plan04Trace{},
		}
		release := v2068Plan04Writer{
			fixture: fixture,
			kind:    "release",
			amount:  1,
			key:     "plan04-commitment-release",
			trace:   &v2068Plan04Trace{},
		}
		v2068Plan04RunBlockedPair(
			t,
			ctx,
			pool,
			func(ctx context.Context, connection *pgxpool.Conn, hooks v2068Plan04Hooks) error {
				rebase.hooks = hooks
				return v2068Plan04RunImport(ctx, connection, rebase)
			},
			func(ctx context.Context, connection *pgxpool.Conn, hooks v2068Plan04Hooks) error {
				release.hooks = hooks
				return v2068Plan04RunWriter(ctx, connection, release)
			},
		)
		state := v2068Plan04ReadState(t, ctx, pool, fixture)
		if state.imported != 6 ||
			state.commitments != 1 ||
			state.consumption != 1 ||
			state.available != 4 ||
			state.quantity != "4.000" {
			t.Fatalf("release/rebase final state = %+v", state)
		}
		t.Logf("release import trace: %v", rebase.trace.snapshot())
		t.Logf("release writer trace: %v", release.trace.snapshot())
	})

	t.Run("consumption before equal and after import observation", func(t *testing.T) {
		for index, boundary := range []struct {
			name            string
			offset          time.Duration
			wantConsumption int64
			wantAvailable   int64
		}{
			{name: "before", offset: -time.Nanosecond, wantConsumption: 2, wantAvailable: 7},
			{name: "equal", offset: 0, wantConsumption: 2, wantAvailable: 7},
			{name: "after", offset: time.Nanosecond, wantConsumption: 3, wantAvailable: 6},
		} {
			t.Run(boundary.name, func(t *testing.T) {
				fixture := v2068Plan04Fixture(60 + index)
				seedV2068Listing(t, ctx, pool, fixture, true, true)
				v2068Plan04MustImport(t, ctx, pool, v2068Plan04Import{
					fixture:       fixture,
					imported:      10,
					observedAt:    v2068Plan04Now.Add(-2 * time.Hour),
					sourceFactID:  fmt.Sprintf("apply:plan04-consume-initial-%d", index),
					sourceVersion: 1,
					key:           fmt.Sprintf("plan04-consume-initial-%d", index),
				})
				v2068Plan04SeedCounters(t, ctx, pool, fixture, 2, 2)
				incomingObservation := v2068Plan04Now.Add(-time.Hour)
				rebase := v2068Plan04Import{
					fixture:       fixture,
					imported:      10,
					observedAt:    incomingObservation,
					sourceFactID:  fmt.Sprintf("apply:plan04-consume-final-%d", index),
					sourceVersion: 2,
					key:           fmt.Sprintf("plan04-import-consume-%d", index),
					trace:         &v2068Plan04Trace{},
				}
				consume := v2068Plan04Writer{
					fixture:    fixture,
					kind:       "consume",
					amount:     1,
					occurredAt: incomingObservation.Add(boundary.offset),
					key:        fmt.Sprintf("plan04-consumption-%d", index),
					trace:      &v2068Plan04Trace{},
				}
				v2068Plan04RunBlockedPair(
					t,
					ctx,
					pool,
					func(ctx context.Context, connection *pgxpool.Conn, hooks v2068Plan04Hooks) error {
						rebase.hooks = hooks
						return v2068Plan04RunImport(ctx, connection, rebase)
					},
					func(ctx context.Context, connection *pgxpool.Conn, hooks v2068Plan04Hooks) error {
						consume.hooks = hooks
						return v2068Plan04RunWriter(ctx, connection, consume)
					},
				)
				state := v2068Plan04ReadState(t, ctx, pool, fixture)
				if state.imported != 10 ||
					state.commitments != 1 ||
					state.consumption != boundary.wantConsumption ||
					state.available != boundary.wantAvailable {
					t.Fatalf("%s consumption/rebase state = %+v", boundary.name, state)
				}
				t.Logf("%s consumption trace: %v", boundary.name, consume.trace.snapshot())
			})
		}
	})

	t.Run("lower import records one exception and identical replay is inert", func(t *testing.T) {
		fixture := v2068Plan04Fixture(70)
		seedV2068Listing(t, ctx, pool, fixture, true, true)
		v2068Plan04MustImport(t, ctx, pool, v2068Plan04Import{
			fixture:       fixture,
			imported:      10,
			observedAt:    v2068Plan04Now.Add(-2 * time.Hour),
			sourceFactID:  "apply:plan04-overcommit-initial",
			sourceVersion: 1,
			key:           "plan04-overcommit-initial",
		})
		v2068Plan04SeedCounters(t, ctx, pool, fixture, 7, 2)
		command := v2068Plan04Import{
			fixture:       fixture,
			imported:      5,
			observedAt:    v2068Plan04Now.Add(-time.Hour),
			sourceFactID:  "apply:plan04-overcommit-final",
			sourceVersion: 2,
			key:           "plan04-overcommit-final",
		}
		v2068Plan04MustImport(t, ctx, pool, command)
		applied := v2068Plan04ReadState(t, ctx, pool, fixture)
		if applied.imported != 5 ||
			applied.commitments != 7 ||
			applied.consumption != 2 ||
			applied.available != 0 ||
			applied.quantity != "0.000" ||
			v2068Plan04CountExceptions(t, ctx, pool, fixture) != 1 {
			t.Fatalf("overcommitted rebase state = %+v", applied)
		}
		command.key = "plan04-overcommit-replay"
		v2068Plan04MustImport(t, ctx, pool, command)
		replayed := v2068Plan04ReadState(t, ctx, pool, fixture)
		if replayed != applied {
			t.Fatalf("identical replay changed state: applied=%+v replayed=%+v", applied, replayed)
		}
		if count := v2068Plan04CountExceptions(t, ctx, pool, fixture); count != 1 {
			t.Fatalf("identical replay exception count = %d, want 1", count)
		}
	})

	t.Run("identical import replay during concurrent admission writes only admission", func(t *testing.T) {
		fixture := v2068Plan04Fixture(80)
		seedV2068Listing(t, ctx, pool, fixture, true, true)
		stable := v2068Plan04Import{
			fixture:       fixture,
			imported:      3,
			observedAt:    v2068Plan04Now.Add(-time.Hour),
			sourceFactID:  "apply:plan04-concurrent-replay",
			sourceVersion: 1,
			key:           "plan04-replay-initial",
		}
		v2068Plan04MustImport(t, ctx, pool, stable)
		before := v2068Plan04ReadState(t, ctx, pool, fixture)
		admission := v2068Plan04Writer{
			fixture: fixture,
			kind:    "admit",
			amount:  1,
			key:     "plan04-replay-admission",
			trace:   &v2068Plan04Trace{},
		}
		replay := stable
		replay.key = "plan04-replay-concurrent"
		replay.trace = &v2068Plan04Trace{}
		v2068Plan04RunBlockedPair(
			t,
			ctx,
			pool,
			func(ctx context.Context, connection *pgxpool.Conn, hooks v2068Plan04Hooks) error {
				admission.hooks = hooks
				return v2068Plan04RunWriter(ctx, connection, admission)
			},
			func(ctx context.Context, connection *pgxpool.Conn, hooks v2068Plan04Hooks) error {
				replay.hooks = hooks
				return v2068Plan04RunImport(ctx, connection, replay)
			},
		)
		after := v2068Plan04ReadState(t, ctx, pool, fixture)
		if after.imported != 3 ||
			after.commitments != 1 ||
			after.consumption != 0 ||
			after.available != 2 ||
			after.accountVer != before.accountVer+1 ||
			after.projectionVer != before.projectionVer+1 {
			t.Fatalf("concurrent replay/admission state: before=%+v after=%+v", before, after)
		}
		if strings.Contains(strings.Join(replay.trace.snapshot(), "|"), "account.write:") {
			t.Fatalf("identical replay performed a stock write: %v", replay.trace.snapshot())
		}
		t.Logf("concurrent replay trace: %v", replay.trace.snapshot())
	})

	t.Run("import first still preserves concurrent picker suppression", func(t *testing.T) {
		fixture := v2068Plan04Fixture(81)
		seedV2068Listing(t, ctx, pool, fixture, true, true)
		v2068Plan04MustImport(t, ctx, pool, v2068Plan04Import{
			fixture:       fixture,
			imported:      5,
			observedAt:    v2068Plan04Now.Add(-2 * time.Hour),
			sourceFactID:  "apply:plan04-suppression-reverse-initial",
			sourceVersion: 1,
			key:           "plan04-suppression-reverse-initial",
		})
		v2068Plan04SeedCounters(t, ctx, pool, fixture, 1, 1)
		rebase := v2068Plan04Import{
			fixture:       fixture,
			imported:      6,
			observedAt:    v2068Plan04Now.Add(-time.Hour),
			sourceFactID:  "apply:plan04-suppression-reverse-final",
			sourceVersion: 2,
			key:           "plan04-suppression-reverse-import",
			trace:         &v2068Plan04Trace{},
		}
		suppress := v2068Plan04Writer{
			fixture: fixture,
			kind:    "suppress",
			key:     "plan04-suppression-reverse-picker",
			trace:   &v2068Plan04Trace{},
		}
		v2068Plan04RunBlockedPair(
			t,
			ctx,
			pool,
			func(ctx context.Context, connection *pgxpool.Conn, hooks v2068Plan04Hooks) error {
				rebase.hooks = hooks
				return v2068Plan04RunImport(ctx, connection, rebase)
			},
			func(ctx context.Context, connection *pgxpool.Conn, hooks v2068Plan04Hooks) error {
				suppress.hooks = hooks
				return v2068Plan04RunWriter(ctx, connection, suppress)
			},
		)
		state := v2068Plan04ReadState(t, ctx, pool, fixture)
		if state.imported != 6 ||
			state.commitments != 1 ||
			state.consumption != 1 ||
			state.available != 4 ||
			state.quantity != "0.000" ||
			state.stockState != "paused" ||
			!state.suppressed {
			t.Fatalf("import-first suppression state = %+v", state)
		}
	})

	t.Run("reverse listing inputs normalize before locks and duplicates fail before SQL", func(t *testing.T) {
		firstListing := v2068Plan04Fixture(82)
		secondListing := v2068Plan04Fixture(83)
		secondListing.tenantID = firstListing.tenantID
		secondListing.storeID = firstListing.storeID
		secondListing.outletID = firstListing.outletID
		secondListing.categoryID = firstListing.categoryID
		seedV2068Listing(t, ctx, pool, firstListing, true, true)
		v2068Plan04SeedSiblingListing(t, ctx, pool, secondListing)
		for index, fixture := range []v2068StockFixture{firstListing, secondListing} {
			v2068Plan04MustImport(t, ctx, pool, v2068Plan04Import{
				fixture:       fixture,
				imported:      5,
				observedAt:    v2068Plan04Now.Add(-time.Hour),
				sourceFactID:  fmt.Sprintf("apply:plan04-multi-initial-%d", index),
				sourceVersion: 1,
				key:           fmt.Sprintf("plan04-multi-initial-%d", index),
			})
		}

		reverseTrace := &v2068Plan04Trace{}
		forwardTrace := &v2068Plan04Trace{}
		v2068Plan04RunBlockedPair(
			t,
			ctx,
			pool,
			func(ctx context.Context, connection *pgxpool.Conn, hooks v2068Plan04Hooks) error {
				return v2068Plan04RunMultiAdmission(
					ctx,
					connection,
					[]v2068StockFixture{secondListing, firstListing},
					"plan04-multi-reverse",
					reverseTrace,
					hooks,
				)
			},
			func(ctx context.Context, connection *pgxpool.Conn, hooks v2068Plan04Hooks) error {
				return v2068Plan04RunMultiAdmission(
					ctx,
					connection,
					[]v2068StockFixture{firstListing, secondListing},
					"plan04-multi-forward",
					forwardTrace,
					hooks,
				)
			},
		)
		for _, fixture := range []v2068StockFixture{firstListing, secondListing} {
			state := v2068Plan04ReadState(t, ctx, pool, fixture)
			if state.commitments != 2 || state.available != 3 || state.quantity != "3.000" {
				t.Fatalf("multi-listing admission state for %s = %+v", fixture.listingID, state)
			}
		}
		wantPairOrder := "snapshot:" + firstListing.listingID +
			"|account:" + firstListing.listingID +
			"|snapshot:" + secondListing.listingID +
			"|account:" + secondListing.listingID
		for name, trace := range map[string]*v2068Plan04Trace{
			"reverse": reverseTrace,
			"forward": forwardTrace,
		} {
			joined := strings.Join(trace.snapshot(), "|")
			if !strings.Contains(joined, wantPairOrder) {
				t.Fatalf("%s normalized lock trace = %v, want pair order %s", name, trace.snapshot(), wantPairOrder)
			}
			t.Logf("%s normalized lock trace: %v", name, trace.snapshot())
		}

		duplicateTrace := &v2068Plan04Trace{}
		duplicateKey := "plan04-multi-duplicate"
		err := v2068Plan04RunMultiAdmission(
			ctx,
			pool,
			[]v2068StockFixture{firstListing, firstListing},
			duplicateKey,
			duplicateTrace,
			v2068Plan04Hooks{},
		)
		if !errors.Is(err, v2068Plan04DuplicateListing) {
			t.Fatalf("duplicate listing error = %v", err)
		}
		if len(duplicateTrace.snapshot()) != 0 ||
			v2068Plan04CountIdempotency(t, ctx, pool, firstListing, duplicateKey) != 0 {
			t.Fatalf("duplicate input reached SQL: trace=%v", duplicateTrace.snapshot())
		}
	})

	t.Run("deadlock serialization cancellation and rollback faults are atomic without retry", func(t *testing.T) {
		for index, testCase := range []struct {
			name     string
			fault    error
			sqlState string
		}{
			{
				name:     "deadlock",
				fault:    &pgconn.PgError{Code: "40P01", Message: "injected Plan04 deadlock"},
				sqlState: "40P01",
			},
			{
				name:     "serialization",
				fault:    &pgconn.PgError{Code: "40001", Message: "injected Plan04 serialization"},
				sqlState: "40001",
			},
			{name: "cancellation", fault: context.Canceled},
			{name: "rollback", fault: v2068Plan04Rollback},
		} {
			t.Run(testCase.name, func(t *testing.T) {
				fixture := v2068Plan04Fixture(90 + index)
				seedV2068Listing(t, ctx, pool, fixture, true, true)
				v2068Plan04MustImport(t, ctx, pool, v2068Plan04Import{
					fixture:       fixture,
					imported:      5,
					observedAt:    v2068Plan04Now.Add(-2 * time.Hour),
					sourceFactID:  fmt.Sprintf("apply:plan04-fault-initial-%d", index),
					sourceVersion: 1,
					key:           fmt.Sprintf("plan04-fault-initial-%d", index),
				})
				v2068Plan04SeedCounters(t, ctx, pool, fixture, 2, 1)
				before := v2068Plan04ReadState(t, ctx, pool, fixture)
				var attempts atomic.Int32
				command := v2068Plan04Import{
					fixture:       fixture,
					imported:      1,
					observedAt:    v2068Plan04Now.Add(-time.Hour),
					sourceFactID:  fmt.Sprintf("apply:plan04-fault-final-%d", index),
					sourceVersion: 2,
					key:           fmt.Sprintf("plan04-fault-final-%d", index),
					fault:         testCase.fault,
					attempts:      &attempts,
				}
				err := v2068Plan04RunImport(ctx, pool, command)
				if testCase.sqlState != "" {
					var postgresError *pgconn.PgError
					if !errors.As(err, &postgresError) || postgresError.Code != testCase.sqlState {
						t.Fatalf("%s error = %v, want SQLSTATE %s", testCase.name, err, testCase.sqlState)
					}
				} else if !errors.Is(err, testCase.fault) {
					t.Fatalf("%s error = %v", testCase.name, err)
				}
				if attempts.Load() != 1 {
					t.Fatalf("%s attempts = %d, want exactly one", testCase.name, attempts.Load())
				}
				after := v2068Plan04ReadState(t, ctx, pool, fixture)
				if after != before ||
					v2068Plan04CountExceptions(t, ctx, pool, fixture) != 0 ||
					v2068Plan04CountIdempotency(t, ctx, pool, fixture, command.key) != 0 {
					t.Fatalf(
						"%s left partial result: before=%+v after=%+v exceptions=%d idempotency=%d",
						testCase.name,
						before,
						after,
						v2068Plan04CountExceptions(t, ctx, pool, fixture),
						v2068Plan04CountIdempotency(t, ctx, pool, fixture, command.key),
					)
				}
			})
		}
	})

	t.Run("commit ambiguity is fail closed and leaves one complete atomic outcome", func(t *testing.T) {
		fixture := v2068Plan04Fixture(100)
		seedV2068Listing(t, ctx, pool, fixture, true, true)
		v2068Plan04MustImport(t, ctx, pool, v2068Plan04Import{
			fixture:       fixture,
			imported:      5,
			observedAt:    v2068Plan04Now.Add(-2 * time.Hour),
			sourceFactID:  "apply:plan04-ambiguity-initial",
			sourceVersion: 1,
			key:           "plan04-ambiguity-initial",
		})
		v2068Plan04SeedCounters(t, ctx, pool, fixture, 2, 1)
		connection, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatalf("acquire ambiguity connection: %v", err)
		}
		defer connection.Release()
		var attempts atomic.Int32
		command := v2068Plan04Import{
			fixture:       fixture,
			imported:      1,
			observedAt:    v2068Plan04Now.Add(-time.Hour),
			sourceFactID:  "apply:plan04-ambiguity-final",
			sourceVersion: 2,
			key:           "plan04-ambiguity-final",
			attempts:      &attempts,
		}
		err = v2068Plan04RunImport(
			ctx,
			v2068Plan04AmbiguousBeginner{
				connection: connection,
				commitErr:  v2068Plan04Ambiguous,
			},
			command,
		)
		if !errors.Is(err, v2068Plan04Ambiguous) || attempts.Load() != 1 {
			t.Fatalf("commit ambiguity error=%v attempts=%d", err, attempts.Load())
		}
		state := v2068Plan04ReadState(t, ctx, pool, fixture)
		if state.imported != 1 ||
			state.commitments != 2 ||
			state.consumption != 1 ||
			state.available != 0 ||
			state.quantity != "0.000" ||
			state.sourceFact != command.sourceFactID ||
			v2068Plan04CountExceptions(t, ctx, pool, fixture) != 1 ||
			v2068Plan04CountIdempotency(t, ctx, pool, fixture, command.key) != 1 {
			t.Fatalf("commit ambiguity left partial outcome: %+v", state)
		}
	})

	t.Run("unknown bootstrap rejects admission until provenance valid zero lane apply", func(t *testing.T) {
		fixture := v2068Plan04Fixture(110)
		seedV2068Listing(t, ctx, pool, fixture, true, true)
		unknown := v2068Plan04ReadState(t, ctx, pool, fixture)
		admission := v2068Plan04Writer{
			fixture: fixture,
			kind:    "admit",
			amount:  1,
			key:     "plan04-unknown-admission",
		}
		if err := v2068Plan04RunWriter(ctx, pool, admission); !errors.Is(err, v2068Plan04Unknown) {
			t.Fatalf("unknown bootstrap admission error = %v", err)
		}
		if after := v2068Plan04ReadState(t, ctx, pool, fixture); after != unknown {
			t.Fatalf("unknown admission changed state: before=%+v after=%+v", unknown, after)
		}
		if count := v2068Plan04CountIdempotency(t, ctx, pool, fixture, admission.key); count != 0 {
			t.Fatalf("unknown admission idempotency count = %d, want 0", count)
		}

		invalid := v2068Plan04Import{
			fixture:        fixture,
			imported:       4,
			observedAt:     v2068Plan04Now.Add(-time.Hour),
			provenanceHash: "invalid",
			sourceFactID:   "apply:plan04-invalid-provenance",
			sourceVersion:  1,
			key:            "plan04-invalid-provenance",
		}
		if err := v2068Plan04RunImport(ctx, pool, invalid); !orderroot.IsStockRebaseProblem(
			err,
			orderroot.StockRebaseIncompleteProvenance,
		) {
			t.Fatalf("invalid provenance apply error = %v", err)
		}
		if after := v2068Plan04ReadState(t, ctx, pool, fixture); after != unknown {
			t.Fatalf("invalid provenance changed unknown bootstrap: before=%+v after=%+v", unknown, after)
		}
		if count := v2068Plan04CountIdempotency(t, ctx, pool, fixture, invalid.key); count != 0 {
			t.Fatalf("invalid provenance idempotency count = %d, want 0", count)
		}

		valid := invalid
		valid.provenanceHash = v2068Plan04SourceHash
		valid.sourceFactID = "apply:plan04-valid-provenance"
		valid.key = "plan04-valid-provenance"
		v2068Plan04MustImport(t, ctx, pool, valid)
		applied := v2068Plan04ReadState(t, ctx, pool, fixture)
		if applied.imported != 4 ||
			applied.commitments != 0 ||
			applied.consumption != 0 ||
			applied.available != 4 ||
			applied.quantity != "4.000" ||
			applied.sourceFact != valid.sourceFactID {
			t.Fatalf("valid zero-lane apply state = %+v", applied)
		}
		admission.key = "plan04-known-admission"
		if err := v2068Plan04RunWriter(ctx, pool, admission); err != nil {
			t.Fatalf("post-provenance admission: %v", err)
		}
		known := v2068Plan04ReadState(t, ctx, pool, fixture)
		if known.commitments != 1 || known.available != 3 || known.quantity != "3.000" {
			t.Fatalf("post-provenance admission state = %+v", known)
		}
	})
}

func v2068Plan04RunImport(
	ctx context.Context,
	beginner any,
	command v2068Plan04Import,
) error {
	scope, err := v2068Plan04Scope(command.fixture)
	if err != nil {
		return err
	}
	if command.attempts != nil {
		command.attempts.Add(1)
	}
	return WithTenant(
		ctx,
		beginner,
		v2068TenantContext(command.fixture),
		func(ctx context.Context, tx Tx) error {
			replay, err := v2068Plan04BindIdempotency(
				ctx,
				tx,
				command.fixture,
				command.key,
				command.trace,
			)
			if err != nil || replay {
				return err
			}
			if command.hooks.beforeLocks != nil {
				command.hooks.beforeLocks()
			}
			queries := New(nil)
			command.trace.add("snapshot:" + command.fixture.listingID)
			snapshot, err := queries.LockV2068StockSnapshot(ctx, tx, scope)
			if err != nil {
				return err
			}
			command.trace.add("account:" + command.fixture.listingID)
			account, err := queries.LockV2068StockAccount(
				ctx,
				tx,
				LockV2068StockAccountParams(scope),
			)
			if err != nil {
				return err
			}
			if command.hooks.afterLocks != nil {
				command.hooks.afterLocks()
			}
			command.trace.add("recheck")

			current := orderroot.CurrentStockSource{}
			if account.SourceFactID.Valid {
				current = orderroot.CurrentStockSource{
					Known:          true,
					ImportedOnHand: v2068Plan04Quantity(account.ImportedOnHand),
					Fact: orderroot.StockSourceFact{
						ObservedAt:     account.SourceObservedAt.Time.UTC(),
						ProvenanceKind: account.SourceProvenanceKind.String,
						ProvenanceHash: account.SourceProvenanceHash.String,
						FactID:         account.SourceFactID.String,
						Version:        account.SourceVersion.Int64,
					},
				}
			}
			provenanceHash := command.provenanceHash
			if provenanceHash == "" {
				provenanceHash = v2068RebaseSourceHash
			}
			source := orderroot.StockSourceFact{
				ObservedAt:           command.observedAt.UTC(),
				ObservationPrecision: "instant",
				ProvenanceKind:       "source_field",
				ProvenanceHash:       provenanceHash,
				FactID:               command.sourceFactID,
				Version:              command.sourceVersion,
			}
			decision, err := orderroot.DecideStockRebase(orderroot.StockRebaseInput{
				CurrentSource:                             current,
				ImportedOnHand:                            v2068Plan04Quantity(command.imported),
				ActiveUnfulfilledCommitments:              v2068Plan04Quantity(account.ActiveUnfulfilledCommitments),
				FulfilledConsumptionAfterSourceObservedAt: v2068Plan04Quantity(account.FulfilledConsumptionAfterSourceObservedAt),
				OnlineSuppressed:                          account.OnlineSuppressedAt.Valid,
				AccountVersion:                            account.Version,
				ProjectionVersion:                         snapshot.Version,
				Source:                                    source,
			}, v2068Plan04Now)
			if err != nil {
				return err
			}
			if !decision.Replay {
				command.trace.add("account.write:" + command.fixture.listingID)
				if _, err := queries.UpdateV2068StockAccountRebase(
					ctx,
					tx,
					UpdateV2068StockAccountRebaseParams{
						ImportedOnHand:                        decision.ImportedOnHand,
						AvailableToSell:                       decision.AvailableToSell,
						SourceObservedAt:                      v2068Timestamptz(source.ObservedAt),
						SourceProvenanceKind:                  source.ProvenanceKind,
						SourceProvenanceHash:                  source.ProvenanceHash,
						SourceFactID:                          source.FactID,
						SourceVersion:                         source.Version,
						UpdatedAt:                             v2068Timestamptz(v2068Plan04Now),
						TenantID:                              scope.TenantID,
						StoreID:                               scope.StoreID,
						OutletID:                              scope.OutletID,
						ListingID:                             scope.ListingID,
						ExpectedVersion:                       account.Version,
						PreservedActiveUnfulfilledCommitments: account.ActiveUnfulfilledCommitments,
						PreservedFulfilledConsumptionAfterSourceObservedAt: account.FulfilledConsumptionAfterSourceObservedAt,
					},
				); err != nil {
					return err
				}
				if decision.Overcommitted {
					command.trace.add("exception.write:" + command.fixture.listingID)
					exceptionID, err := v2068Plan04UUID(command.fixture.snapshotID)
					if err != nil {
						return err
					}
					result, err := queries.InsertV2068StockOvercommitmentException(
						ctx,
						tx,
						InsertV2068StockOvercommitmentExceptionParams{
							TenantID:                     scope.TenantID,
							StoreID:                      scope.StoreID,
							OutletID:                     scope.OutletID,
							ExceptionID:                  exceptionID,
							ListingID:                    scope.ListingID,
							SourceFactID:                 source.FactID,
							SourceProvenanceHash:         source.ProvenanceHash,
							ImportedOnHand:               decision.ImportedOnHand,
							ActiveUnfulfilledCommitments: decision.ActiveUnfulfilledCommitments,
							FulfilledConsumptionAfterSourceObservedAt: decision.FulfilledConsumptionAfterSourceObservedAt,
						},
					)
					if err != nil {
						return err
					}
					if !result.ExactMatch {
						return errors.New("overcommitment exception conflict")
					}
				}
				command.trace.add("projection.write:" + command.fixture.listingID)
				if _, err := queries.UpdateV2068StockProjection(
					ctx,
					tx,
					UpdateV2068StockProjectionParams{
						QuantityAvailable: decision.ProjectedQuantity,
						StockState:        decision.ProjectedStockState,
						UpdatedAt:         v2068Timestamptz(v2068Plan04Now),
						TenantID:          scope.TenantID,
						StoreID:           scope.StoreID,
						OutletID:          scope.OutletID,
						ListingID:         scope.ListingID,
						ExpectedVersion:   snapshot.Version,
					},
				); err != nil {
					return err
				}
			}
			if err := v2068Plan04CompleteIdempotency(ctx, tx, command.fixture, command.key, command.trace); err != nil {
				return err
			}
			return v2068Plan04InjectFault(ctx, tx, command.fault)
		},
	)
}

func v2068Plan04InjectFault(
	ctx context.Context,
	tx Tx,
	fault error,
) error {
	if fault == nil {
		return nil
	}
	var postgresError *pgconn.PgError
	if errors.As(fault, &postgresError) {
		switch postgresError.Code {
		case "40P01":
			_, err := tx.Exec(ctx, `
				DO $plan04$
				BEGIN
				  RAISE EXCEPTION 'injected Plan04 deadlock'
				    USING ERRCODE = '40P01';
				END
				$plan04$
			`)
			return err
		case "40001":
			_, err := tx.Exec(ctx, `
				DO $plan04$
				BEGIN
				  RAISE EXCEPTION 'injected Plan04 serialization failure'
				    USING ERRCODE = '40001';
				END
				$plan04$
			`)
			return err
		}
	}
	if errors.Is(fault, context.Canceled) {
		canceledContext, cancel := context.WithCancel(ctx)
		cancel()
		_, err := tx.Exec(canceledContext, "SELECT 1")
		if err == nil {
			return context.Canceled
		}
		return err
	}
	return fault
}

func v2068Plan04RunWriter(
	ctx context.Context,
	beginner any,
	command v2068Plan04Writer,
) error {
	scope, err := v2068Plan04Scope(command.fixture)
	if err != nil {
		return err
	}
	return WithTenant(
		ctx,
		beginner,
		v2068TenantContext(command.fixture),
		func(ctx context.Context, tx Tx) error {
			replay, err := v2068Plan04BindIdempotency(
				ctx,
				tx,
				command.fixture,
				command.key,
				command.trace,
			)
			if err != nil || replay {
				return err
			}
			if command.hooks.beforeLocks != nil {
				command.hooks.beforeLocks()
			}
			queries := New(nil)
			command.trace.add("snapshot:" + command.fixture.listingID)
			snapshot, err := queries.LockV2068StockSnapshot(ctx, tx, scope)
			if err != nil {
				return err
			}
			command.trace.add("account:" + command.fixture.listingID)
			account, err := queries.LockV2068StockAccount(
				ctx,
				tx,
				LockV2068StockAccountParams(scope),
			)
			if err != nil {
				return err
			}
			if command.hooks.afterLocks != nil {
				command.hooks.afterLocks()
			}
			command.trace.add("recheck")

			commitments := account.ActiveUnfulfilledCommitments
			consumption := account.FulfilledConsumptionAfterSourceObservedAt
			available := account.AvailableToSell
			suppressed := account.OnlineSuppressedAt.Valid
			switch command.kind {
			case "admit":
				if !account.SourceFactID.Valid {
					return v2068Plan04Unknown
				}
				if command.amount <= 0 || available < command.amount {
					return v2068Plan04Unavailable
				}
				commitments += command.amount
				available -= command.amount
			case "release":
				if command.amount <= 0 || commitments < command.amount {
					return v2068Plan04Unavailable
				}
				commitments -= command.amount
				available = account.ImportedOnHand - commitments - consumption
				if available < 0 {
					available = 0
				}
			case "consume":
				if !account.SourceFactID.Valid {
					return v2068Plan04Unknown
				}
				if command.amount <= 0 || commitments < command.amount {
					return v2068Plan04Unavailable
				}
				postObservation, err := orderroot.SumConsumptionStrictlyAfter(
					account.SourceObservedAt.Time.UTC(),
					[]orderroot.StockConsumptionFact{{
						OccurredAt: command.occurredAt.UTC(),
						Quantity:   v2068Plan04Quantity(command.amount),
					}},
				)
				if err != nil {
					return err
				}
				commitments -= command.amount
				consumption += postObservation
				available = account.ImportedOnHand - commitments - consumption
				if available < 0 {
					available = 0
				}
			case "suppress":
				suppressed = true
			default:
				return fmt.Errorf("unsupported Plan04 writer %q", command.kind)
			}

			command.trace.add("account.write:" + command.fixture.listingID)
			var version int64
			if command.kind == "suppress" {
				err = tx.QueryRow(ctx, `
					UPDATE public.listing_stock_account
					SET online_suppressed_at = $1,
					    online_suppression_reason = 'picker_unavailable',
					    online_suppression_source_producer = 'picker:plan04',
					    online_suppression_source_fact_id = $2,
					    version = version + 1,
					    updated_at = $1
					WHERE tenant_id = $3
					  AND store_id = $4
					  AND outlet_id = $5
					  AND listing_id = $6
					  AND version = $7
					RETURNING version
				`,
					v2068Plan04Now,
					"picker:unavailable:"+command.key,
					command.fixture.tenantID,
					command.fixture.storeID,
					command.fixture.outletID,
					command.fixture.listingID,
					account.Version,
				).Scan(&version)
			} else {
				err = tx.QueryRow(ctx, `
					UPDATE public.listing_stock_account
					SET active_unfulfilled_commitments = $1,
					    fulfilled_consumption_after_source_observed_at = $2,
					    available_to_sell = $3,
					    version = version + 1,
					    updated_at = $4
					WHERE tenant_id = $5
					  AND store_id = $6
					  AND outlet_id = $7
					  AND listing_id = $8
					  AND version = $9
					RETURNING version
				`,
					commitments,
					consumption,
					available,
					v2068Plan04Now,
					command.fixture.tenantID,
					command.fixture.storeID,
					command.fixture.outletID,
					command.fixture.listingID,
					account.Version,
				).Scan(&version)
			}
			if err != nil {
				return err
			}
			if version != account.Version+1 {
				return errors.New("writer account version did not increment once")
			}
			projected := available
			state := "out_of_stock"
			if suppressed {
				projected = 0
				state = "paused"
			} else if projected > 0 {
				state = "in_stock"
			}
			command.trace.add("projection.write:" + command.fixture.listingID)
			if _, err := queries.UpdateV2068StockProjection(
				ctx,
				tx,
				UpdateV2068StockProjectionParams{
					QuantityAvailable: v2068Plan04Quantity(projected),
					StockState:        state,
					UpdatedAt:         v2068Timestamptz(v2068Plan04Now),
					TenantID:          scope.TenantID,
					StoreID:           scope.StoreID,
					OutletID:          scope.OutletID,
					ListingID:         scope.ListingID,
					ExpectedVersion:   snapshot.Version,
				},
			); err != nil {
				return err
			}
			return v2068Plan04CompleteIdempotency(ctx, tx, command.fixture, command.key, command.trace)
		},
	)
}

func v2068Plan04RunMultiAdmission(
	ctx context.Context,
	beginner any,
	fixtures []v2068StockFixture,
	key string,
	trace *v2068Plan04Trace,
	hooks v2068Plan04Hooks,
) error {
	normalized, err := v2068Plan04NormalizeFixtures(fixtures)
	if err != nil {
		return err
	}
	return WithTenant(
		ctx,
		beginner,
		v2068TenantContext(normalized[0]),
		func(ctx context.Context, tx Tx) error {
			replay, err := v2068Plan04BindIdempotency(
				ctx,
				tx,
				normalized[0],
				key,
				trace,
			)
			if err != nil || replay {
				return err
			}
			if hooks.beforeLocks != nil {
				hooks.beforeLocks()
			}
			queries := New(nil)
			locked := make([]v2068Plan04LockedPair, 0, len(normalized))
			for _, fixture := range normalized {
				scope, err := v2068Plan04Scope(fixture)
				if err != nil {
					return err
				}
				trace.add("snapshot:" + fixture.listingID)
				snapshot, err := queries.LockV2068StockSnapshot(ctx, tx, scope)
				if err != nil {
					return err
				}
				trace.add("account:" + fixture.listingID)
				account, err := queries.LockV2068StockAccount(
					ctx,
					tx,
					LockV2068StockAccountParams(scope),
				)
				if err != nil {
					return err
				}
				locked = append(locked, v2068Plan04LockedPair{
					fixture:  fixture,
					scope:    scope,
					snapshot: snapshot,
					account:  account,
				})
			}
			if hooks.afterLocks != nil {
				hooks.afterLocks()
			}
			trace.add("recheck")
			for _, pair := range locked {
				if !pair.account.SourceFactID.Valid {
					return v2068Plan04Unknown
				}
				if pair.account.AvailableToSell < 1 {
					return v2068Plan04Unavailable
				}
			}
			for _, pair := range locked {
				trace.add("account.write:" + pair.fixture.listingID)
				var version int64
				if err := tx.QueryRow(ctx, `
					UPDATE public.listing_stock_account
					SET active_unfulfilled_commitments =
					      active_unfulfilled_commitments + 1,
					    available_to_sell = available_to_sell - 1,
					    version = version + 1,
					    updated_at = $1
					WHERE tenant_id = $2
					  AND store_id = $3
					  AND outlet_id = $4
					  AND listing_id = $5
					  AND version = $6
					RETURNING version
				`,
					v2068Plan04Now,
					pair.fixture.tenantID,
					pair.fixture.storeID,
					pair.fixture.outletID,
					pair.fixture.listingID,
					pair.account.Version,
				).Scan(&version); err != nil {
					return err
				}
				if version != pair.account.Version+1 {
					return errors.New("multi-admission account version did not increment once")
				}
				trace.add("projection.write:" + pair.fixture.listingID)
				available := pair.account.AvailableToSell - 1
				state := "out_of_stock"
				if available > 0 {
					state = "in_stock"
				}
				if _, err := queries.UpdateV2068StockProjection(
					ctx,
					tx,
					UpdateV2068StockProjectionParams{
						QuantityAvailable: v2068Plan04Quantity(available),
						StockState:        state,
						UpdatedAt:         v2068Timestamptz(v2068Plan04Now),
						TenantID:          pair.scope.TenantID,
						StoreID:           pair.scope.StoreID,
						OutletID:          pair.scope.OutletID,
						ListingID:         pair.scope.ListingID,
						ExpectedVersion:   pair.snapshot.Version,
					},
				); err != nil {
					return err
				}
			}
			return v2068Plan04CompleteIdempotency(
				ctx,
				tx,
				normalized[0],
				key,
				trace,
			)
		},
	)
}

func v2068Plan04NormalizeFixtures(
	fixtures []v2068StockFixture,
) ([]v2068StockFixture, error) {
	if len(fixtures) == 0 {
		return nil, errors.New("v2-068 plan04 listing input is empty")
	}
	normalized := append([]v2068StockFixture(nil), fixtures...)
	seen := make(map[string]struct{}, len(normalized))
	first := normalized[0]
	for _, fixture := range normalized {
		if fixture.tenantID != first.tenantID ||
			fixture.storeID != first.storeID ||
			fixture.outletID != first.outletID {
			return nil, errors.New("v2-068 plan04 listing scope mismatch")
		}
		if _, exists := seen[fixture.listingID]; exists {
			return nil, v2068Plan04DuplicateListing
		}
		seen[fixture.listingID] = struct{}{}
	}
	sort.Slice(normalized, func(left, right int) bool {
		return normalized[left].listingID < normalized[right].listingID
	})
	return normalized, nil
}

func v2068Plan04RunBlockedPair(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	first func(context.Context, *pgxpool.Conn, v2068Plan04Hooks) error,
	second func(context.Context, *pgxpool.Conn, v2068Plan04Hooks) error,
) {
	t.Helper()
	firstConnection, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire first independent connection: %v", err)
	}
	defer firstConnection.Release()
	secondConnection, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire second independent connection: %v", err)
	}
	defer secondConnection.Release()
	var firstPID, secondPID int
	if err := firstConnection.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&firstPID); err != nil {
		t.Fatalf("read first backend pid: %v", err)
	}
	if err := secondConnection.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&secondPID); err != nil {
		t.Fatalf("read second backend pid: %v", err)
	}
	if firstPID == secondPID {
		t.Fatalf("concurrent actors reused backend pid %d", firstPID)
	}

	firstLocked := make(chan struct{})
	releaseFirst := make(chan struct{})
	firstResult := make(chan error, 1)
	go func() {
		firstResult <- first(ctx, firstConnection, v2068Plan04Hooks{
			afterLocks: func() {
				close(firstLocked)
				select {
				case <-releaseFirst:
				case <-ctx.Done():
				}
			},
		})
	}()
	select {
	case <-firstLocked:
	case err := <-firstResult:
		t.Fatalf("first actor ended before lock barrier: %v", err)
	case <-ctx.Done():
		t.Fatalf("first actor lock barrier: %v", ctx.Err())
	}

	secondAttempting := make(chan struct{})
	secondResult := make(chan error, 1)
	go func() {
		secondResult <- second(ctx, secondConnection, v2068Plan04Hooks{
			beforeLocks: func() {
				close(secondAttempting)
			},
		})
	}()
	select {
	case <-secondAttempting:
	case err := <-secondResult:
		t.Fatalf("second actor ended before lock attempt: %v", err)
	case <-ctx.Done():
		t.Fatalf("second actor lock attempt: %v", ctx.Err())
	}
	v2068Plan04WaitForBackendLock(t, ctx, pool, secondPID, secondResult)
	select {
	case err := <-firstResult:
		t.Fatalf("first actor ended before release: %v", err)
	default:
	}
	close(releaseFirst)
	if err := <-firstResult; err != nil {
		t.Fatalf("first actor result: %v", err)
	}
	if err := <-secondResult; err != nil {
		t.Fatalf("second actor result: %v", err)
	}
}

func v2068Plan04WaitForBackendLock(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	pid int,
	earlyResult <-chan error,
) {
	t.Helper()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case err := <-earlyResult:
			t.Fatalf("backend %d ended before lock wait: %v", pid, err)
		default:
		}
		var waiting bool
		if err := pool.QueryRow(ctx, `
			SELECT EXISTS (
			  SELECT 1
			  FROM pg_catalog.pg_locks
			  WHERE pid = $1
			    AND NOT granted
			)
		`, pid).Scan(&waiting); err != nil {
			t.Fatalf("inspect backend %d lock wait: %v", pid, err)
		}
		if waiting {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("backend %d did not enter lock wait: %v", pid, ctx.Err())
		case <-ticker.C:
		}
	}
}

func v2068Plan04BindIdempotency(
	ctx context.Context,
	tx Tx,
	fixture v2068StockFixture,
	key string,
	trace *v2068Plan04Trace,
) (bool, error) {
	trace.add("idempotency:" + key)
	hash := "sha256:" + fmt.Sprintf("%064x", len(key))
	if _, err := tx.Exec(ctx, `
		INSERT INTO public.idempotency_record (
		  tenant_id, scope, key, request_hash, state,
		  actor_type, actor_id, request_id, expires_at, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, 'in_progress',
		  'service', 'service:v2-068-plan04', $5, $6, $7, $7)
		ON CONFLICT (tenant_id, scope, key) DO NOTHING
	`,
		fixture.tenantID,
		v2068Plan04IdempotencyScope,
		key,
		hash,
		fixture.sourceImportID,
		v2068Plan04Now.Add(24*time.Hour),
		v2068Plan04Now,
	); err != nil {
		return false, err
	}
	var storedHash, state string
	if err := tx.QueryRow(ctx, `
		SELECT request_hash, state
		FROM public.idempotency_record
		WHERE tenant_id = $1
		  AND scope = $2
		  AND key = $3
		FOR UPDATE
	`,
		fixture.tenantID,
		v2068Plan04IdempotencyScope,
		key,
	).Scan(&storedHash, &state); err != nil {
		return false, err
	}
	if storedHash != hash {
		return false, errors.New("idempotency request hash mismatch")
	}
	switch state {
	case "in_progress":
		return false, nil
	case "completed":
		trace.add("idempotency.replay:" + key)
		return true, nil
	default:
		return false, fmt.Errorf("unexpected idempotency state %q", state)
	}
}

func v2068Plan04CompleteIdempotency(
	ctx context.Context,
	tx Tx,
	fixture v2068StockFixture,
	key string,
	trace *v2068Plan04Trace,
) error {
	trace.add("idempotency.complete:" + key)
	tag, err := tx.Exec(ctx, `
		UPDATE public.idempotency_record
		SET state = 'completed',
		    response_status = 200,
		    response_body = '{"ok":true}'::jsonb,
		    response_body_bytes = convert_to('{"ok":true}', 'UTF8'),
		    updated_at = $4
		WHERE tenant_id = $1
		  AND scope = $2
		  AND key = $3
		  AND state = 'in_progress'
	`,
		fixture.tenantID,
		v2068Plan04IdempotencyScope,
		key,
		v2068Plan04Now,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errors.New("idempotency completion did not update exactly one row")
	}
	return nil
}

func v2068Plan04SeedCounters(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	fixture v2068StockFixture,
	commitments int64,
	consumption int64,
) {
	t.Helper()
	err := WithTenant(ctx, pool, v2068TenantContext(fixture), func(ctx context.Context, tx Tx) error {
		scope, err := v2068Plan04Scope(fixture)
		if err != nil {
			return err
		}
		snapshot, account, err := lockV2068RebasePair(ctx, New(nil), tx, scope)
		if err != nil {
			return err
		}
		available := account.ImportedOnHand - commitments - consumption
		if available < 0 {
			available = 0
		}
		var version int64
		if err := tx.QueryRow(ctx, `
			UPDATE public.listing_stock_account
			SET active_unfulfilled_commitments = $1,
			    fulfilled_consumption_after_source_observed_at = $2,
			    available_to_sell = $3,
			    version = version + 1,
			    updated_at = $4
			WHERE tenant_id = $5
			  AND store_id = $6
			  AND outlet_id = $7
			  AND listing_id = $8
			  AND version = $9
			RETURNING version
		`,
			commitments,
			consumption,
			available,
			v2068Plan04Now,
			fixture.tenantID,
			fixture.storeID,
			fixture.outletID,
			fixture.listingID,
			account.Version,
		).Scan(&version); err != nil {
			return err
		}
		state := "out_of_stock"
		if available > 0 {
			state = "in_stock"
		}
		_, err = New(nil).UpdateV2068StockProjection(ctx, tx, UpdateV2068StockProjectionParams{
			QuantityAvailable: v2068Plan04Quantity(available),
			StockState:        state,
			UpdatedAt:         v2068Timestamptz(v2068Plan04Now),
			TenantID:          scope.TenantID,
			StoreID:           scope.StoreID,
			OutletID:          scope.OutletID,
			ListingID:         scope.ListingID,
			ExpectedVersion:   snapshot.Version,
		})
		return err
	})
	if err != nil {
		t.Fatalf("seed Plan04 counters: %v", err)
	}
}

func v2068Plan04ReadState(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	fixture v2068StockFixture,
) v2068Plan04State {
	t.Helper()
	var state v2068Plan04State
	err := WithTenant(ctx, pool, v2068TenantContext(fixture), func(ctx context.Context, tx Tx) error {
		scope, err := v2068Plan04Scope(fixture)
		if err != nil {
			return err
		}
		result, err := New(nil).VerifyV2068StockRebaseResult(
			ctx,
			tx,
			VerifyV2068StockRebaseResultParams(scope),
		)
		if err != nil {
			return err
		}
		state = v2068Plan04State{
			imported:      result.ImportedOnHand,
			commitments:   result.ActiveUnfulfilledCommitments,
			consumption:   result.FulfilledConsumptionAfterSourceObservedAt,
			available:     result.AvailableToSell,
			accountVer:    result.AccountVersion,
			quantity:      result.QuantityAvailable,
			stockState:    result.StockState,
			projectionVer: result.ProjectionVersion,
			suppressed:    result.OnlineSuppressedAt.Valid,
		}
		if result.SourceFactID.Valid {
			state.sourceFact = result.SourceFactID.String
		}
		return nil
	})
	if err != nil {
		t.Fatalf("read Plan04 stock state: %v", err)
	}
	return state
}

func v2068Plan04CountExceptions(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	fixture v2068StockFixture,
) int {
	t.Helper()
	var count int
	err := WithTenant(ctx, pool, v2068TenantContext(fixture), func(ctx context.Context, tx Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*)
			FROM public.stock_overcommitment_exception
			WHERE tenant_id = $1
			  AND store_id = $2
			  AND outlet_id = $3
			  AND listing_id = $4
		`,
			fixture.tenantID,
			fixture.storeID,
			fixture.outletID,
			fixture.listingID,
		).Scan(&count)
	})
	if err != nil {
		t.Fatalf("count Plan04 exceptions: %v", err)
	}
	return count
}

func v2068Plan04CountIdempotency(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	fixture v2068StockFixture,
	key string,
) int {
	t.Helper()
	var count int
	err := WithTenant(ctx, pool, v2068TenantContext(fixture), func(ctx context.Context, tx Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*)
			FROM public.idempotency_record
			WHERE tenant_id = $1
			  AND scope = $2
			  AND key = $3
		`,
			fixture.tenantID,
			v2068Plan04IdempotencyScope,
			key,
		).Scan(&count)
	})
	if err != nil {
		t.Fatalf("count Plan04 idempotency: %v", err)
	}
	return count
}

func v2068Plan04MustImport(
	t *testing.T,
	ctx context.Context,
	beginner any,
	command v2068Plan04Import,
) {
	t.Helper()
	if err := v2068Plan04RunImport(ctx, beginner, command); err != nil {
		t.Fatalf("apply Plan04 import %s: %v", command.sourceFactID, err)
	}
}

func v2068Plan04Scope(
	fixture v2068StockFixture,
) (LockV2068StockSnapshotParams, error) {
	tenantID, err := v2068Plan04UUID(fixture.tenantID)
	if err != nil {
		return LockV2068StockSnapshotParams{}, err
	}
	storeID, err := v2068Plan04UUID(fixture.storeID)
	if err != nil {
		return LockV2068StockSnapshotParams{}, err
	}
	outletID, err := v2068Plan04UUID(fixture.outletID)
	if err != nil {
		return LockV2068StockSnapshotParams{}, err
	}
	listingID, err := v2068Plan04UUID(fixture.listingID)
	if err != nil {
		return LockV2068StockSnapshotParams{}, err
	}
	return LockV2068StockSnapshotParams{
		TenantID:  tenantID,
		StoreID:   storeID,
		OutletID:  outletID,
		ListingID: listingID,
	}, nil
}

func v2068Plan04UUID(value string) (pgtype.UUID, error) {
	var result pgtype.UUID
	if err := result.Scan(value); err != nil {
		return pgtype.UUID{}, fmt.Errorf("parse Plan04 UUID %q: %w", value, err)
	}
	return result, nil
}

func v2068Plan04Fixture(index int) v2068StockFixture {
	id := func(offset int) string {
		return fmt.Sprintf(
			"68400000-0000-4000-8000-%012x",
			index*16+offset,
		)
	}
	return v2068StockFixture{
		tenantID:       id(1),
		storeID:        id(2),
		outletID:       id(3),
		categoryID:     id(4),
		productID:      id(5),
		listingID:      id(6),
		snapshotID:     id(7),
		sourceImportID: id(8),
	}
}

func v2068Plan04OpenHeadFixture(
	t *testing.T,
	ctx context.Context,
	prefix string,
) (*pgxpool.Pool, func(context.Context) error) {
	t.Helper()
	migrationDir, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatalf("resolve Plan04 migration directory: %v", err)
	}
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		ctx,
		migrationDir,
		prefix,
	)
	if err != nil {
		t.Fatalf("open Plan04 migrated authority fixture: %v", err)
	}
	return pool, cleanup
}

func v2068Plan04CleanupFixture(
	t *testing.T,
	cleanup func(context.Context) error,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := cleanup(ctx); err != nil {
		t.Errorf("clean Plan04 authority fixture: %v", err)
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
	if !headCompatibility || !withSnapshot {
		t.Fatal("Plan04 fixture requires repository-head schema and a stock snapshot")
	}
	err := WithTenant(ctx, pool, v2068TenantContext(fixture), func(ctx context.Context, tx Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.store (tenant_id, store_id, name, status)
			VALUES ($1, $2, 'V2-068 Plan04 Store', 'active')
		`, fixture.tenantID, fixture.storeID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.outlet (tenant_id, store_id, outlet_id, name, status)
			VALUES ($1, $2, $3, 'V2-068 Plan04 Outlet', 'active')
		`, fixture.tenantID, fixture.storeID, fixture.outletID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.category (
			  tenant_id, store_id, outlet_id, category_id,
			  display_name, sort_order, status
			)
			VALUES ($1, $2, $3, $4, 'Plan04', 0, 'active')
		`,
			fixture.tenantID,
			fixture.storeID,
			fixture.outletID,
			fixture.categoryID,
		); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.product (
			  tenant_id, store_id, outlet_id, product_id, display_name,
			  pack_size, unit_of_measure, status, catalog_kind
			)
			VALUES (
			  $1, $2, $3, $4, 'Plan04 product',
			  '1 pack', 'pack', 'published', 'packaged'
			)
		`,
			fixture.tenantID,
			fixture.storeID,
			fixture.outletID,
			fixture.productID,
		); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.listing (
			  tenant_id, store_id, outlet_id, listing_id, product_id,
			  category_id, selling_price_paise, is_orderable, status,
			  source_import_run_id, primary_image_state
			)
			VALUES (
			  $1, $2, $3, $4, $5,
			  $6, 1000, false, 'published',
			  $7, 'pending'
			)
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
		_, err := tx.Exec(ctx, `
			INSERT INTO public.stock_snapshot (
			  tenant_id, store_id, outlet_id, stock_snapshot_id, listing_id,
			  quantity_available, stock_state, source_import_run_id, freshness_at
			)
			VALUES ($1, $2, $3, $4, $5, '9.000', 'in_stock', $6, $7)
		`,
			fixture.tenantID,
			fixture.storeID,
			fixture.outletID,
			fixture.snapshotID,
			fixture.listingID,
			fixture.sourceImportID,
			v2068Plan04Now.Add(-3*time.Hour),
		)
		return err
	})
	if err != nil {
		t.Fatalf("seed Plan04 listing %s: %v", fixture.listingID, err)
	}
}

func v2068Plan04SeedSiblingListing(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	fixture v2068StockFixture,
) {
	t.Helper()
	err := WithTenant(ctx, pool, v2068TenantContext(fixture), func(ctx context.Context, tx Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.product (
			  tenant_id, store_id, outlet_id, product_id, display_name,
			  pack_size, unit_of_measure, status, catalog_kind
			)
			VALUES (
			  $1, $2, $3, $4, 'Plan04 sibling product',
			  '1 pack', 'pack', 'published', 'packaged'
			)
		`,
			fixture.tenantID,
			fixture.storeID,
			fixture.outletID,
			fixture.productID,
		); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.listing (
			  tenant_id, store_id, outlet_id, listing_id, product_id,
			  category_id, selling_price_paise, is_orderable, status,
			  source_import_run_id, primary_image_state
			)
			VALUES (
			  $1, $2, $3, $4, $5,
			  $6, 1000, false, 'published',
			  $7, 'pending'
			)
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
		_, err := tx.Exec(ctx, `
			INSERT INTO public.stock_snapshot (
			  tenant_id, store_id, outlet_id, stock_snapshot_id, listing_id,
			  quantity_available, stock_state, source_import_run_id, freshness_at
			)
			VALUES ($1, $2, $3, $4, $5, '9.000', 'in_stock', $6, $7)
		`,
			fixture.tenantID,
			fixture.storeID,
			fixture.outletID,
			fixture.snapshotID,
			fixture.listingID,
			fixture.sourceImportID,
			v2068Plan04Now.Add(-3*time.Hour),
		)
		return err
	})
	if err != nil {
		t.Fatalf("seed Plan04 sibling listing %s: %v", fixture.listingID, err)
	}
}

func lockV2068RebasePair(
	ctx context.Context,
	queries *coredb.Queries,
	tx Tx,
	params LockV2068StockSnapshotParams,
) (LockV2068StockSnapshotRow, LockV2068StockAccountRow, error) {
	snapshot, err := queries.LockV2068StockSnapshot(ctx, tx, params)
	if err != nil {
		return LockV2068StockSnapshotRow{}, LockV2068StockAccountRow{}, err
	}
	account, err := queries.LockV2068StockAccount(
		ctx,
		tx,
		LockV2068StockAccountParams(params),
	)
	if err != nil {
		return LockV2068StockSnapshotRow{}, LockV2068StockAccountRow{}, err
	}
	return snapshot, account, nil
}

func v2068TenantContext(fixture v2068StockFixture) coredb.TenantContext {
	return coredb.TenantContext{
		TenantID:  fixture.tenantID,
		RequestID: "request-v2-068-plan04-" + fixture.tenantID,
		ActorID:   "actor-v2-068-plan04",
	}
}

func v2068Timestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}

func v2068Plan04Quantity(value int64) string {
	return fmt.Sprintf("%d.000", value)
}
