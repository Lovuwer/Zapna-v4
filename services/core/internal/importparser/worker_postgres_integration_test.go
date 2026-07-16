//go:build integration

package importparser

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/uploads"
)

func TestImportParseWorkerPostgresAtomicRetryTenantExactRunSupersessionFailureState(t *testing.T) {
	ctx, pool := openParseRunIntegrationPool(t)
	first := seedParseRunIntegrationFixture(t, ctx, pool)
	second := seedParseRunIntegrationFixture(t, ctx, pool)
	firstRun := seedImportParseWorkerRun(t, ctx, pool, first, time.Now().UTC().Add(-time.Minute))
	secondRun := seedImportParseWorkerRun(t, ctx, pool, first, time.Now().UTC())
	otherRun := seedImportParseWorkerRun(t, ctx, pool, second, time.Now().UTC())
	store := NewPostgresParseRunWorkerStore(pool)

	resolved, err := store.ResolveParseRun(ctx, firstRun.ParseRunID, uuid.NewString(), ParseRunWorkerActor)
	if err != nil || !resolved.sameIdentity(firstRun) {
		t.Fatalf("resolve exact first run = %#v / %v", resolved, err)
	}
	if _, err := store.ResolveParseRun(ctx, uuid.NewString(), uuid.NewString(), ParseRunWorkerActor); !errors.Is(err, ErrParseRunWorkerAuthority) {
		t.Fatalf("missing exact run = %v", err)
	}

	runSuccessfulImportParseWorker(t, ctx, store, firstRun)
	runSuccessfulImportParseWorker(t, ctx, store, secondRun)
	assertImportParseWorkerState(t, ctx, pool, firstRun, RunStateSuperseded, 3, 2, 0, 1)
	assertImportParseWorkerState(t, ctx, pool, secondRun, RunStateStaged, 3, 2, 0, 1)

	var crossTenantRows int
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: first.scope.TenantID, RequestID: uuid.NewString(), ActorID: first.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM stock_import_parse_run WHERE parse_run_id = $1::uuid`, otherRun.ParseRunID).Scan(&crossTenantRows)
	})
	if err != nil || crossTenantRows != 0 {
		t.Fatalf("cross-tenant parse rows = %d / %v", crossTenantRows, err)
	}

	failingRun := seedImportParseWorkerRun(t, ctx, pool, second, time.Now().UTC().Add(time.Minute))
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
	assertImportParseWorkerState(t, ctx, pool, failingRun, RunStateCreated, 0, 0, 0, 0)
	assertImportParseWorkerNoIdempotency(t, ctx, pool, failingRun)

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
	assertImportParseWorkerState(t, ctx, pool, failingRun, RunStateFailedParserError, 0, 0, 0, 0)
	assertImportParseWorkerTerminalEvidence(t, ctx, pool, failingRun)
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
		ParserVersion: "v2-033-worker.1", SourceFormat: SourceFormatCSV, State: RunStateCreated, Version: 1,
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
