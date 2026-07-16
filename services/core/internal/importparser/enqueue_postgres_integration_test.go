//go:build integration

package importparser

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
	"github.com/zapna/core/internal/databasemigrate"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/uploads"
)

func TestParseRunPostgresAtomicRiverAndTenantIsolation(t *testing.T) {
	ctx, pool := openParseRunIntegrationPool(t)
	t.Run("enqueue failure rolls back parse run audit and completion", func(t *testing.T) {
		fixture := seedParseRunIntegrationFixture(t, ctx, pool)
		starter := integrationParseRunStarter(t, pool, fixture, failingParseRunEnqueuer{}, uuid.NewString())
		_, err := startParseRunIntegration(t, ctx, pool, starter, fixture, "same-parse-key")
		if !errors.Is(err, ErrParseRunEnqueueFailed) {
			t.Fatalf("Start error = %v, want ErrParseRunEnqueueFailed", err)
		}
		assertParseRunIntegrationCounts(t, ctx, pool, fixture, 0, 0, idempotency.StateInProgress)
	})

	t.Run("real readiness and River preserve checksum and tenant isolation", func(t *testing.T) {
		migrator, err := rivermigrate.New(riverpgxv5.New(pool), nil)
		if err != nil {
			t.Fatalf("construct official River migrator: %v", err)
		}
		if _, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
			t.Fatalf("apply official River migrations: %v", err)
		}
		enqueuer, err := NewRiverParseRunEnqueuer()
		if err != nil {
			t.Fatalf("construct River enqueuer: %v", err)
		}
		first := seedParseRunIntegrationFixture(t, ctx, pool)
		second := seedParseRunIntegrationFixture(t, ctx, pool)
		firstRunID := uuid.NewString()
		secondRunID := uuid.NewString()
		firstStarter := integrationParseRunStarter(t, pool, first, enqueuer, firstRunID)
		secondStarter := integrationParseRunStarter(t, pool, second, enqueuer, secondRunID)
		if _, err := startParseRunIntegration(t, ctx, pool, firstStarter, first, "same-parse-key"); err != nil {
			t.Fatalf("start first tenant: %v", err)
		}
		if _, err := startParseRunIntegration(t, ctx, pool, secondStarter, second, "same-parse-key"); err != nil {
			t.Fatalf("start second tenant: %v", err)
		}

		assertParseRunIntegrationCounts(t, ctx, pool, first, 1, 1, idempotency.StateCompleted)
		assertParseRunIntegrationCounts(t, ctx, pool, second, 1, 1, idempotency.StateCompleted)
		var storedChecksum string
		var crossTenantRows int
		err = coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: first.scope.TenantID, RequestID: uuid.NewString(), ActorID: first.actorID}, func(ctx context.Context, tx coredb.Tx) error {
			if err := tx.QueryRow(ctx, `SELECT upload_sha256 FROM stock_import_parse_run WHERE parse_run_id = $1::uuid`, firstRunID).Scan(&storedChecksum); err != nil {
				return err
			}
			return tx.QueryRow(ctx, `SELECT count(*) FROM stock_import_parse_run WHERE parse_run_id = $1::uuid`, secondRunID).Scan(&crossTenantRows)
		})
		if err != nil {
			t.Fatalf("read tenant-isolated parse runs: %v", err)
		}
		if storedChecksum != "sha256:"+first.uploadSHA256 || crossTenantRows != 0 {
			t.Fatalf("stored checksum/cross-tenant rows = %q/%d", storedChecksum, crossTenantRows)
		}
		var jobs int
		var unsafePayloads int
		if err := pool.QueryRow(ctx, `
			SELECT count(*), count(*) FILTER (WHERE args::text ~ 'tenant|store|outlet|checksum|storage')
			FROM river_job
			WHERE kind = $1 AND queue = $2 AND args->>'parse_run_id' IN ($3, $4)
		`, ParseRunRiverJobKind, ParseRunRiverQueue, firstRunID, secondRunID).Scan(&jobs, &unsafePayloads); err != nil {
			t.Fatalf("read River jobs: %v", err)
		}
		if jobs != 2 || unsafePayloads != 0 {
			t.Fatalf("River jobs/unsafe payloads = %d/%d, want 2/0", jobs, unsafePayloads)
		}
	})
}

type parseRunIntegrationFixture struct {
	scope        uploads.Scope
	actorID      string
	requestID    string
	uploadID     string
	uploadSHA256 string
}

type failingParseRunEnqueuer struct{}

func (failingParseRunEnqueuer) EnqueueParseRunTx(context.Context, coredb.Tx, ParseRunJob) error {
	return errors.New("injected enqueue failure")
}

func openParseRunIntegrationPool(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("ZAPNA_TEST_DATABASE_URL"))
	if dsn == "" {
		t.Fatal("ZAPNA_TEST_DATABASE_URL is required for Plan 09 parse-run integration evidence")
	}
	ctx := context.Background()
	migrationDSN := strings.TrimSpace(os.Getenv("ZAPNA_TEST_MIGRATOR_DATABASE_URL"))
	if migrationDSN == "" {
		migrationDSN = dsn
	}
	migrationDir, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatalf("resolve migration directory: %v", err)
	}
	if err := databasemigrate.Up(ctx, migrationDSN, migrationDir); err != nil {
		t.Fatalf("migrate parse-run integration database: %v", err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("open parse-run integration database: %v", err)
	}
	t.Cleanup(pool.Close)
	return ctx, pool
}

func openParseRunIntegrationMigratorPool(t *testing.T, ctx context.Context) *pgxpool.Pool {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("ZAPNA_TEST_MIGRATOR_DATABASE_URL"))
	if dsn == "" {
		t.Fatal("ZAPNA_TEST_MIGRATOR_DATABASE_URL is required for distinct-role integration evidence")
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("open parse-run migrator database: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func seedParseRunIntegrationFixture(t *testing.T, ctx context.Context, pool *pgxpool.Pool) parseRunIntegrationFixture {
	t.Helper()
	fixture := parseRunIntegrationFixture{
		scope:   uploads.Scope{TenantID: uuid.NewString(), StoreID: uuid.NewString(), OutletID: uuid.NewString()},
		actorID: uuid.NewString(), requestID: uuid.NewString(), uploadID: uuid.NewString(),
	}
	digest := sha256.Sum256([]byte("parse-upload:" + fixture.uploadID))
	fixture.uploadSHA256 = fmt.Sprintf("%x", digest[:])
	actorDigest := sha256.Sum256([]byte("parse-actor:" + fixture.actorID))
	if _, err := pool.Exec(ctx, `INSERT INTO auth_actor_identity (actor_id, kratos_identity_id_hash, actor_type, status, created_at, updated_at) VALUES ($1::uuid, $2::bytea, 'tenant_member', 'active', now(), now())`, fixture.actorID, actorDigest[:]); err != nil {
		t.Fatalf("insert parse-run actor: %v", err)
	}
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: fixture.scope.TenantID, RequestID: fixture.requestID, ActorID: fixture.actorID}, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO store (tenant_id, store_id, name, status) VALUES ($1::uuid, $2::uuid, 'parse store', 'active')`, fixture.scope.TenantID, fixture.scope.StoreID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO outlet (tenant_id, store_id, outlet_id, name, status) VALUES ($1::uuid, $2::uuid, $3::uuid, 'parse outlet', 'active')`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE upload_guard_policy SET enabled = CASE WHEN guard_key = 'uploads.stock_sheet.enabled' THEN true ELSE enabled END, updated_by_actor_id = $4::uuid WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, fixture.actorID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE import_parser_guard_policy SET enabled = CASE WHEN guard_key = 'import.parser.enabled' THEN true WHEN guard_key = 'import.parser.emergency_stop' THEN false ELSE enabled END, updated_by_actor_id = $4 WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, fixture.actorID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO upload_object (tenant_id, store_id, outlet_id, upload_id, kind, state, original_filename, declared_content_type, detected_content_type, final_size_bytes, content_sha256, storage_reference_envelope, scan_state, processing_state, uploaded_by_actor_id, finalized_at, ready_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, 'stock_sheet', 'ready', 'inventory.csv', 'text/csv', 'text/csv', 128, decode($5, 'hex'), $6::bytea, 'clean', 'complete', $7::uuid, now(), now())
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, fixture.uploadID, fixture.uploadSHA256, []byte("sealed:test-only"), fixture.actorID)
		return err
	})
	if err != nil {
		t.Fatalf("seed parse-run fixture: %v", err)
	}
	return fixture
}

func integrationParseRunStarter(t *testing.T, pool *pgxpool.Pool, fixture parseRunIntegrationFixture, enqueuer ParseRunEnqueuer, runID string) *ParseRunStarter {
	t.Helper()
	return NewParseRunStarter(ParseRunStarterConfig{
		Readiness: uploads.NewUploadReadinessService(uploads.NewPostgresUploadStore(pool), time.Now),
		Store:     NewPostgresParseRunStartStore(pool, enqueuer), ParserVersion: "v2-033-integration.1",
		NewParseRunID: func() string { return runID }, Now: time.Now,
	})
}

func startParseRunIntegration(t *testing.T, ctx context.Context, pool *pgxpool.Pool, starter *ParseRunStarter, fixture parseRunIntegrationFixture, key string) (ParseRunCreateResult, error) {
	t.Helper()
	begin, err := idempotency.NewPostgresStore(pool).Begin(ctx, idempotency.Record{
		TenantID: fixture.scope.TenantID, Scope: ParseRunCreateIdempotencyScope, Key: key,
		RequestHash: "sha256:" + strings.Repeat("9", 64), ActorType: "tenant_member", ActorID: fixture.actorID,
		RequestID: fixture.requestID, ExpiresAt: time.Now().UTC().Add(time.Hour),
	})
	if err != nil || begin.Outcome != idempotency.BeginStarted {
		t.Fatalf("begin parse-run idempotency = %#v, %v", begin, err)
	}
	executionCtx := idempotency.ContextWithStoredResponseExecution(ctx, fixture.scope.TenantID, ParseRunCreateIdempotencyScope, key)
	return starter.Start(executionCtx, ParseRunStartCommand{
		Request: uploads.UploadRequestContext{Scope: fixture.scope, ActorType: "tenant_member", ActorID: fixture.actorID, RequestID: fixture.requestID},
		Input:   ParseRunCreateInput{UploadID: fixture.uploadID, StoreID: fixture.scope.StoreID, OutletID: fixture.scope.OutletID},
	})
}

func assertParseRunIntegrationCounts(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture parseRunIntegrationFixture, wantRuns, wantCreatedAudits int, wantIdempotencyState string) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID}, func(ctx context.Context, tx coredb.Tx) error {
		var runs, audits int
		var state string
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM stock_import_parse_run WHERE upload_id = $1::uuid`, fixture.uploadID).Scan(&runs); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM api_audit_log WHERE action = $1 AND target_type = 'stock_import_parse_run'`, ParseRunCreatedAuditEvent).Scan(&audits); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT state FROM idempotency_record WHERE tenant_id = $1::uuid AND scope = $2 AND key = 'same-parse-key'`, fixture.scope.TenantID, ParseRunCreateIdempotencyScope).Scan(&state); err != nil {
			return err
		}
		if runs != wantRuns || audits != wantCreatedAudits || state != wantIdempotencyState {
			return fmt.Errorf("runs/audits/idempotency = %d/%d/%s, want %d/%d/%s", runs, audits, state, wantRuns, wantCreatedAudits, wantIdempotencyState)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert parse-run transaction: %v", err)
	}
}
