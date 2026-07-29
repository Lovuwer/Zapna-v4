//go:build integration

package importparser

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/uploads"
)

func TestImportParseWorkerImportKindPostgresExactResolverRuntimeRole(t *testing.T) {
	ctx, pools := openParseRunPrivilegeFixture(t)
	assertParseRunFixtureLogin(t, ctx, pools.Runtime, "zapna_core_runtime")

	fixture := seedParseRunIntegrationFixture(t, ctx, pools.Fixture)
	authority := seedImportParseWorkerRun(t, ctx, pools.Fixture, fixture, time.Now().UTC())
	store := NewPostgresParseRunWorkerStore(pools.Runtime)
	resolved, err := store.ResolveParseRun(ctx, authority.ParseRunID, uuid.NewString(), ParseRunWorkerActor)
	if err != nil || !resolved.sameIdentity(authority) {
		t.Fatalf("exact runtime resolver = %#v / %v", resolved, err)
	}

	directErr := coredb.WithTenant(ctx, pools.Runtime, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE stock_import_parse_run SET state = 'cancelled' WHERE parse_run_id = $1::uuid`, authority.ParseRunID)
		return err
	})
	assertImportParseWorkerPermissionDenied(t, directErr, "runtime direct update")

	tenantResolverErr := coredb.WithTenant(ctx, pools.Runtime, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `SELECT result_parse_run_id FROM public.resolve_import_parse_run_worker_scope_v1($1::uuid)`, authority.ParseRunID).Scan(new(string))
	})
	assertImportParseWorkerPermissionDenied(t, tenantResolverErr, "tenant resolver call")

	wrongID := uuid.NewString()
	wrongExactErr := coredb.WithPlatformGlobal(ctx, pools.Runtime, coredb.PlatformContext{
		TenantID: coredb.PlatformTenantID, Action: parseRunWorkerResolveAction, RequestID: uuid.NewString(), ActorID: ParseRunWorkerActor,
	}, func(ctx context.Context, tx coredb.Tx) error {
		queries := coredb.New(tx)
		if err := queries.SetImportParseRunWorkerContext(ctx, tx, authority.ParseRunID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT result_parse_run_id FROM public.resolve_import_parse_run_worker_scope_v1($1::uuid)`, wrongID).Scan(new(string))
	})
	assertImportParseWorkerPermissionDenied(t, wrongExactErr, "mismatched exact resolver")
}

func TestImportParseWorkerImportKindPostgresConcurrentSameUploadSupersession(t *testing.T) {
	ctx, pools := openParseRunPrivilegeFixture(t)
	fixture := seedParseRunIntegrationFixture(t, ctx, pools.Fixture)
	older := seedImportParseWorkerRun(t, ctx, pools.Fixture, fixture, time.Now().UTC().Add(-time.Minute))
	latest := seedImportParseWorkerRun(t, ctx, pools.Fixture, fixture, time.Now().UTC())
	base := NewPostgresParseRunWorkerStore(pools.Runtime)
	arrived := make(chan struct{}, 2)
	release := make(chan struct{})
	store := &barrierParseRunWorkerStore{PostgresParseRunWorkerStore: base, arrived: arrived, release: release}

	errorsByRun := make(chan error, 2)
	var workers sync.WaitGroup
	for _, authority := range []ParseRunWorkerAuthority{older, latest} {
		authority := authority
		workers.Add(1)
		go func() {
			defer workers.Done()
			source := workerTestSource(t, authority)
			worker := NewParseRunWorker(ParseRunWorkerConfig{
				Store: store, Readiness: &parseWorkerReadinessStub{readiness: source.Readiness},
				Source: &parseWorkerSourceStub{source: source}, TempRoot: t.TempDir(),
			})
			errorsByRun <- worker.Run(ctx, ParseRunWorkerJob{
				ParseRunID: authority.ParseRunID, RequestRef: "request-ref", IdempotencyRef: "idempotency-ref", Attempt: 1, MaxAttempts: 3,
			})
		}()
	}
	for count := 0; count < 2; count++ {
		select {
		case <-arrived:
		case err := <-errorsByRun:
			t.Fatalf("concurrent worker failed before transaction barrier: %v", err)
		case <-time.After(5 * time.Second):
			t.Fatal("concurrent workers did not both reach transaction barrier")
		}
	}
	close(release)
	workers.Wait()
	close(errorsByRun)
	for err := range errorsByRun {
		if err != nil {
			t.Fatalf("concurrent worker: %v", err)
		}
	}
	assertImportParseWorkerState(t, ctx, pools.Fixture, older, RunStateSuperseded, 3, 2, 0, 1)
	assertImportParseWorkerState(t, ctx, pools.Fixture, latest, RunStateStaged, 3, 2, 0, 1)
}

func TestImportParseWorkerImportKindPostgresAtomicRetryTenantExactRunSupersessionFailureState(t *testing.T) {
	ctx, pools := openParseRunPrivilegeFixture(t)
	first := seedParseRunIntegrationFixture(t, ctx, pools.Fixture)
	second := seedParseRunIntegrationFixture(t, ctx, pools.Fixture)
	firstRun := seedImportParseWorkerRun(t, ctx, pools.Fixture, first, time.Now().UTC().Add(-time.Minute))
	secondRun := seedImportParseWorkerRun(t, ctx, pools.Fixture, first, time.Now().UTC())
	otherRun := seedImportParseWorkerRun(t, ctx, pools.Fixture, second, time.Now().UTC())
	store := NewPostgresParseRunWorkerStore(pools.Runtime)

	resolved, err := store.ResolveParseRun(ctx, firstRun.ParseRunID, uuid.NewString(), ParseRunWorkerActor)
	if err != nil || !resolved.sameIdentity(firstRun) {
		t.Fatalf("resolve exact first run = %#v / %v", resolved, err)
	}
	if _, err := store.ResolveParseRun(ctx, uuid.NewString(), uuid.NewString(), ParseRunWorkerActor); !errors.Is(err, ErrParseRunWorkerAuthority) {
		t.Fatalf("missing exact run = %v", err)
	}

	runSuccessfulImportParseWorker(t, ctx, store, firstRun)
	runSuccessfulImportParseWorker(t, ctx, store, secondRun)
	assertImportParseWorkerState(t, ctx, pools.Fixture, firstRun, RunStateSuperseded, 3, 2, 0, 1)
	assertImportParseWorkerState(t, ctx, pools.Fixture, secondRun, RunStateStaged, 3, 2, 0, 1)

	var crossTenantRows int
	err = coredb.WithTenant(ctx, pools.Runtime, coredb.TenantContext{
		TenantID: first.scope.TenantID, RequestID: uuid.NewString(), ActorID: first.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM stock_import_parse_run WHERE parse_run_id = $1::uuid`, otherRun.ParseRunID).Scan(&crossTenantRows)
	})
	if err != nil || crossTenantRows != 0 {
		t.Fatalf("cross-tenant parse rows = %d / %v", crossTenantRows, err)
	}

	failingRun := seedImportParseWorkerRun(t, ctx, pools.Fixture, second, time.Now().UTC().Add(time.Minute))
	readiness := workerTestReadiness(failingRun)
	worker := NewParseRunWorker(ParseRunWorkerConfig{
		Store: store, Readiness: &parseWorkerReadinessStub{readiness: readiness},
		Source: &parseWorkerSourceStub{source: uploads.ReadyStockSheetSource{
			Readiness: readiness, Body: &trackingReadCloser{Reader: strings.NewReader("Rate, rate\n10,20\n")},
		}}, TempRoot: t.TempDir(),
	})
	job := ParseRunWorkerJob{ParseRunID: failingRun.ParseRunID, RequestRef: "request-ref", IdempotencyRef: "idempotency-ref", Attempt: 1, MaxAttempts: 3}
	if err := worker.Run(ctx, job); err == nil {
		t.Fatal("retryable parser failure unexpectedly succeeded")
	}
	assertImportParseWorkerState(t, ctx, pools.Fixture, failingRun, RunStateCreated, 0, 0, 0, 0)
	assertImportParseWorkerNoIdempotency(t, ctx, pools.Fixture, failingRun)

	worker = NewParseRunWorker(ParseRunWorkerConfig{
		Store: store, Readiness: &parseWorkerReadinessStub{readiness: readiness},
		Source: &parseWorkerSourceStub{source: uploads.ReadyStockSheetSource{
			Readiness: readiness, Body: &trackingReadCloser{Reader: strings.NewReader("Rate, rate\n10,20\n")},
		}}, TempRoot: t.TempDir(),
	})
	job.Attempt = 3
	if err := worker.Run(ctx, job); err != nil {
		t.Fatalf("exhausted parser failure terminal recovery: %v", err)
	}
	assertImportParseWorkerState(t, ctx, pools.Fixture, failingRun, RunStateFailedParserError, 0, 0, 0, 0)
	assertImportParseWorkerTerminalEvidence(t, ctx, pools.Fixture, failingRun)
}

func TestImportParseWorkerImportKindPostgresLegacyIdempotencyFenceAcrossRollout(t *testing.T) {
	ctx, pools := openParseRunPrivilegeFixture(t)
	fixture := seedParseRunIntegrationFixture(t, ctx, pools.Fixture)
	completedRun := seedImportParseWorkerRun(t, ctx, pools.Fixture, fixture, time.Now().UTC())
	inProgressRun := seedImportParseWorkerRun(t, ctx, pools.Fixture, fixture, time.Now().UTC().Add(time.Second))
	idempotencyStore := idempotency.NewPostgresStore(pools.Runtime)

	seed := func(authority ParseRunWorkerAuthority, complete bool) {
		t.Helper()
		requestID := uuid.NewString()
		record := parseRunWorkerIdempotencyRecord(authority, requestID, time.Now().UTC())
		begin, err := idempotencyStore.Begin(ctx, record)
		if err != nil || begin.Outcome != idempotency.BeginStarted {
			t.Fatalf("seed legacy worker fence = %#v / %v", begin, err)
		}
		if complete {
			if err := idempotencyStore.CompleteInProgress(
				ctx,
				authority.Scope.TenantID,
				ParseRunWorkerIdempotencyScope,
				record.Key,
				http.StatusOK,
				[]byte(`{"worker_processed":true}`),
			); err != nil {
				t.Fatalf("complete legacy worker fence: %v", err)
			}
		}
	}
	seed(completedRun, true)
	seed(inProgressRun, false)

	worker := NewParseRunWorker(ParseRunWorkerConfig{
		Store:     NewPostgresParseRunWorkerStore(pools.Runtime),
		Readiness: &parseWorkerReadinessStub{err: errors.New("must not read source after durable fence")},
		Source:    &parseWorkerSourceStub{},
		TempRoot:  t.TempDir(),
	})
	job := func(authority ParseRunWorkerAuthority) ParseRunWorkerJob {
		return ParseRunWorkerJob{
			ParseRunID: authority.ParseRunID, RequestRef: "request-ref", IdempotencyRef: "idempotency-ref",
			Attempt: 1, MaxAttempts: 3,
		}
	}
	if err := worker.Run(ctx, job(completedRun)); err != nil {
		t.Fatalf("completed legacy fence did not replay: %v", err)
	}
	if err := worker.Run(ctx, job(inProgressRun)); !errors.Is(err, errParseRunWorkerInProgress) {
		t.Fatalf("in-progress legacy fence = %v, want %v", err, errParseRunWorkerInProgress)
	}
	for _, authority := range []ParseRunWorkerAuthority{completedRun, inProgressRun} {
		var state string
		err := coredb.WithTenant(ctx, pools.Runtime, coredb.TenantContext{
			TenantID: authority.Scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
		}, func(ctx context.Context, tx coredb.Tx) error {
			return tx.QueryRow(ctx, `
				SELECT state
				FROM stock_import_parse_run
				WHERE parse_run_id = $1::uuid
			`, authority.ParseRunID).Scan(&state)
		})
		if err != nil {
			t.Fatal(err)
		}
		if state != string(RunStateCreated) {
			t.Fatalf("legacy fence changed run %s to %s", authority.ParseRunID, state)
		}
	}
}

func assertImportParseWorkerNoIdempotency(t *testing.T, ctx context.Context, pool coredb.Beginner, authority ParseRunWorkerAuthority) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: authority.Scope.TenantID, RequestID: uuid.NewString(), ActorID: ParseRunWorkerActor,
	}, func(ctx context.Context, tx coredb.Tx) error {
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM idempotency_record WHERE tenant_id = $1::uuid AND scope = $2 AND key = $3`, authority.Scope.TenantID, ParseRunWorkerIdempotencyScope, parseRunWorkerIdempotencyKey(authority)).Scan(&count); err != nil {
			return err
		}
		if count != 0 {
			t.Fatalf("retry stranded %d worker idempotency rows", count)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("read retry idempotency: %v", err)
	}
}

func seedImportParseWorkerRun(t *testing.T, ctx context.Context, pool coredb.Beginner, fixture parseRunIntegrationFixture, createdAt time.Time) ParseRunWorkerAuthority {
	t.Helper()
	authority := ParseRunWorkerAuthority{
		ParseRunID: uuid.NewString(), Scope: fixture.scope, UploadID: fixture.uploadID, UploadSHA256: fixture.uploadSHA256,
		ImportKind: parseRunFixtureImportKind(fixture), ParserVersion: "v2-033-worker.1", SourceFormat: SourceFormatCSV, State: RunStateCreated, Version: 1,
	}
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO stock_import_parse_run (
				tenant_id, store_id, outlet_id, parse_run_id, upload_id, upload_sha256,
				parser_version, state, source_format, started_by_actor_id, created_at, updated_at
			) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, $6, $7, 'created', 'csv', $8, $9, $9)
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, authority.ParseRunID, fixture.uploadID,
			"sha256:"+fixture.uploadSHA256, authority.ParserVersion, fixture.actorID, createdAt)
		return err
	})
	if err != nil {
		t.Fatalf("seed worker parse run: %v", err)
	}
	return authority
}

func parseRunFixtureImportKind(fixture parseRunIntegrationFixture) ImportKind {
	if fixture.kind == uploads.KindFreshProduceSheet {
		return ImportKindFreshProduceSheet
	}
	return ImportKindStockSheet
}

func runSuccessfulImportParseWorker(t *testing.T, ctx context.Context, store *PostgresParseRunWorkerStore, authority ParseRunWorkerAuthority) {
	t.Helper()
	source := workerTestSource(t, authority)
	worker := NewParseRunWorker(ParseRunWorkerConfig{
		Store: store, Readiness: &parseWorkerReadinessStub{readiness: source.Readiness},
		Source: &parseWorkerSourceStub{source: source}, TempRoot: t.TempDir(),
	})
	if err := worker.Run(ctx, ParseRunWorkerJob{
		ParseRunID: authority.ParseRunID, RequestRef: "request-ref", IdempotencyRef: "idempotency-ref", Attempt: 1, MaxAttempts: 3,
	}); err != nil {
		t.Fatalf("run successful parse worker: %v", err)
	}
}

func assertImportParseWorkerState(t *testing.T, ctx context.Context, pool coredb.Beginner, authority ParseRunWorkerAuthority, wantState RunState, total, staged, parserErrors, ignored int) {
	t.Helper()
	var state string
	var gotTotal, gotStaged, gotErrors, gotIgnored int
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: authority.Scope.TenantID, RequestID: uuid.NewString(), ActorID: ParseRunWorkerActor,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT run.state, run.row_count_total, run.row_count_staged, run.row_count_error,
			       count(*) FILTER (WHERE row.staged_row_id IS NOT NULL AND row.row_state = 'ignored_blank')
			FROM stock_import_parse_run AS run
			LEFT JOIN stock_import_staged_row AS row
			  ON row.tenant_id = run.tenant_id AND row.store_id = run.store_id
			 AND row.outlet_id = run.outlet_id AND row.parse_run_id = run.parse_run_id
			WHERE run.parse_run_id = $1::uuid
			GROUP BY run.state, run.row_count_total, run.row_count_staged, run.row_count_error
		`, authority.ParseRunID).Scan(&state, &gotTotal, &gotStaged, &gotErrors, &gotIgnored)
	})
	if err != nil {
		t.Fatalf("read worker state: %v", err)
	}
	if RunState(state) != wantState || gotTotal != total || gotStaged != staged || gotErrors != parserErrors || gotIgnored != ignored {
		t.Fatalf("worker state/counts = %s/%d/%d/%d/%d, want %s/%d/%d/%d/%d", state, gotTotal, gotStaged, gotErrors, gotIgnored, wantState, total, staged, parserErrors, ignored)
	}
}

func assertImportParseWorkerTerminalEvidence(t *testing.T, ctx context.Context, pool coredb.Beginner, authority ParseRunWorkerAuthority) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: authority.Scope.TenantID, RequestID: uuid.NewString(), ActorID: ParseRunWorkerActor,
	}, func(ctx context.Context, tx coredb.Tx) error {
		var idempotencyState string
		var auditCount int
		if err := tx.QueryRow(ctx, `SELECT state FROM idempotency_record WHERE tenant_id = $1::uuid AND scope = $2 AND key = $3`, authority.Scope.TenantID, ParseRunWorkerIdempotencyScope, parseRunWorkerIdempotencyKey(authority)).Scan(&idempotencyState); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM api_audit_log WHERE target_id = $1 AND action = 'import.parser.worker.terminal'`, authority.ParseRunID).Scan(&auditCount); err != nil {
			return err
		}
		if idempotencyState != "completed" || auditCount != 1 {
			t.Fatalf("terminal idempotency/audit = %s/%d", idempotencyState, auditCount)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("read terminal evidence: %v", err)
	}
}

type barrierParseRunWorkerStore struct {
	*PostgresParseRunWorkerStore
	arrived chan<- struct{}
	release <-chan struct{}
}

func (store *barrierParseRunWorkerStore) WithParseRunTenant(
	ctx context.Context,
	authority ParseRunWorkerAuthority,
	requestID, actorID string,
	fn func(context.Context, ParseRunWorkerTransaction) error,
) error {
	store.arrived <- struct{}{}
	select {
	case <-store.release:
		return store.PostgresParseRunWorkerStore.WithParseRunTenant(ctx, authority, requestID, actorID, fn)
	case <-ctx.Done():
		return ctx.Err()
	}
}

func assertImportParseWorkerPermissionDenied(t *testing.T, err error, action string) {
	t.Helper()
	var pgErr interface{ SQLState() string }
	if !errors.As(err, &pgErr) || pgErr.SQLState() != "42501" {
		t.Fatalf("%s error = %v, want SQLSTATE 42501", action, err)
	}
}
