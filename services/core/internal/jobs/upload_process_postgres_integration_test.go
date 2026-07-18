//go:build integration

package jobs

import (
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/testsupport/integrationdb"
	"github.com/zapna/core/internal/uploads"
)

func TestUploadProcessConcurrentPostgresUsesDurableClaimAndWorkerFoundation(t *testing.T) {
	ctx, pool := openJobsUploadIntegrationPool(t)
	fixture := seedJobsUploadScope(t, ctx, pool)
	uploadID := uuid.NewString()
	insertJobsQueuedUpload(t, ctx, pool, fixture, uploadID)

	store := uploads.NewPostgresUploadStore(pool)
	processor := &postgresUploadProcessUnit{auditWriter: audit.NewPostgresWriter(pool)}
	scheduler, err := NewUploadProcessScheduler(UploadProcessSchedulerConfig{
		Store: store, Processor: processor, Runner: DBTenantRunner{Beginner: pool},
		WorkerOptions: WorkerRunOptions{
			IdempotencyStore: idempotency.NewPostgresStore(pool), AuditWriter: audit.NewPostgresWriter(pool),
			IdempotencyTTL: 5 * time.Second,
		},
		Now: time.Now, NewID: uuid.NewString, BatchSize: 16, Concurrency: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	candidates, err := store.DiscoverUploadWork(ctx, uploads.WorkerPlatformContext{
		RequestID: uuid.NewString(), ActorID: uploads.UploadWorkerActorID,
	}, time.Now().UTC(), 16)
	if err != nil {
		t.Fatal(err)
	}
	var candidate uploads.WorkCandidate
	for _, found := range candidates {
		if found.UploadID == uploadID {
			candidate = found
		}
	}
	if candidate.UploadID == "" {
		t.Fatalf("upload %s was not discovered", uploadID)
	}

	start := make(chan struct{})
	errorsFound := make(chan error, 2)
	var group sync.WaitGroup
	for range 2 {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			errorsFound <- scheduler.runCandidate(ctx, candidate)
		}()
	}
	close(start)
	group.Wait()
	close(errorsFound)
	winners, conflicts := 0, 0
	for runErr := range errorsFound {
		switch {
		case runErr == nil:
			winners++
		case errors.Is(runErr, uploads.ErrUploadStateConflict):
			conflicts++
		default:
			t.Fatalf("scheduler run error = %v", runErr)
		}
	}
	if winners != 1 || conflicts != 1 {
		t.Fatalf("concurrent scheduler outcomes winners=%d conflicts=%d", winners, conflicts)
	}

	var state, scanState, processingState string
	var workVersion int64
	var claimAudits, processedAudits, completedKeys int
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.tenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if err := tx.QueryRow(ctx, `
			SELECT state, scan_state, processing_state, work_version
			FROM upload_object WHERE upload_id = $1::uuid
		`, uploadID).Scan(&state, &scanState, &processingState, &workVersion); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM api_audit_log WHERE target_id = $1 AND action = 'upload.work.claimed'`, uploadID).Scan(&claimAudits); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM api_audit_log WHERE action = 'worker.processed' AND idempotency_scope = $1`, uploads.UploadWorkerIdempotencyScope).Scan(&processedAudits); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT count(*) FROM idempotency_record
			WHERE tenant_id = $1::uuid AND scope = $2 AND state = 'completed'
		`, fixture.tenantID, uploads.UploadWorkerIdempotencyScope).Scan(&completedKeys)
	})
	if err != nil {
		t.Fatal(err)
	}
	if state != string(uploads.StateProcessing) || scanState != string(uploads.ScanClean) ||
		processingState != string(uploads.ProcessingQueued) || workVersion != 3 ||
		claimAudits != 1 || processedAudits != 1 || completedKeys != 1 {
		t.Fatalf("state=%s/%s/%s version=%d audits=%d/%d completed=%d", state, scanState, processingState, workVersion, claimAudits, processedAudits, completedKeys)
	}
}

type postgresUploadProcessUnit struct {
	auditWriter *audit.PostgresWriter
}

func (unit *postgresUploadProcessUnit) ClaimUploadWork(ctx context.Context, candidate uploads.WorkCandidate, owner string, requestID string) (uploads.WorkCandidate, error) {
	tx, ok := TxFromContext(ctx)
	if !ok {
		return uploads.WorkCandidate{}, errors.New("claim transaction missing")
	}
	now := time.Now().UTC()
	row, err := coredb.NewV2029Queries(tx).ClaimV2029ScanWork(ctx, coredb.ClaimV2029ScanWorkParams{
		LeaseOwner: owner, LeaseExpiresAt: now.Add(2 * time.Minute), NowAt: now,
		TenantID: candidate.Scope.TenantID, StoreID: candidate.Scope.StoreID, OutletID: candidate.Scope.OutletID,
		UploadID: candidate.UploadID, ExpectedWorkVersion: candidate.WorkVersion,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return uploads.WorkCandidate{}, uploads.ErrUploadStateConflict
	}
	if err != nil {
		return uploads.WorkCandidate{}, err
	}
	if err := audit.RequiredWriteTx(ctx, unit.auditWriter, tx, audit.Entry{
		TenantID: row.TenantID, RequestID: requestID, ActorType: "worker", ActorID: uploads.UploadWorkerActorID,
		Capability: uploads.UploadWorkerIdempotencyScope, Action: "upload.work.claimed",
		TargetType: "upload_object", TargetID: row.UploadID, Decision: "allow", Reason: "fenced_upload_work_claimed",
		SafeDiff:       map[string]any{"kind": row.Kind, "state": row.State, "work_version": row.WorkVersion},
		RetentionClass: audit.RetentionClassSecurity, CreatedAt: now,
		OperationID: uploads.UploadWorkerIdempotencyScope, HighRiskAbortable: true,
	}); err != nil {
		return uploads.WorkCandidate{}, err
	}
	return uploads.WorkCandidate{
		Scope:    uploads.Scope{TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID},
		UploadID: row.UploadID, Kind: uploads.UploadKind(row.Kind), State: uploads.LifecycleState(row.State),
		ScanState: uploads.ScanState(row.ScanState), ProcessingState: uploads.ProcessingState(row.ProcessingState),
		WorkVersion: row.WorkVersion, LeaseExpiresAt: row.LeaseExpiresAt.Time,
	}, nil
}

func (*postgresUploadProcessUnit) ProcessClaimedUploadWork(ctx context.Context, candidate uploads.WorkCandidate, owner string, _ string) error {
	tx, ok := TxFromContext(ctx)
	if !ok {
		return errors.New("processing transaction missing")
	}
	_, err := coredb.NewV2029Queries(tx).MarkV2029UploadScanClean(ctx, coredb.MarkV2029UploadScanCleanParams{
		UpdatedAt: time.Now().UTC(), TenantID: candidate.Scope.TenantID, StoreID: candidate.Scope.StoreID,
		OutletID: candidate.Scope.OutletID, UploadID: candidate.UploadID,
		ExpectedWorkVersion: candidate.WorkVersion, LeaseOwner: owner,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return uploads.ErrUploadStateConflict
	}
	return err
}

type jobsUploadFixture struct {
	tenantID string
	storeID  string
	outletID string
	actorID  string
}

func openJobsUploadIntegrationPool(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Fatal("ZAPNA_TEST_DATABASE_URL is required for V2-029 jobs integration evidence")
	}
	ctx := context.Background()
	pool, cleanup, err := integrationdb.OpenMigrated(ctx, dsn, filepath.Join("..", "..", "migrations"), "v2029_jobs_upload")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := cleanup(cleanupCtx); err != nil {
			t.Errorf("cleanup integration database: %v", err)
		}
	})
	return ctx, pool
}

func seedJobsUploadScope(t *testing.T, ctx context.Context, pool *pgxpool.Pool) jobsUploadFixture {
	t.Helper()
	fixture := jobsUploadFixture{tenantID: uuid.NewString(), storeID: uuid.NewString(), outletID: uuid.NewString(), actorID: uuid.NewString()}
	digest := sha256.Sum256([]byte("v2-029-jobs:" + fixture.actorID))
	if _, err := pool.Exec(ctx, `
		INSERT INTO auth_actor_identity (actor_id, kratos_identity_id_hash, actor_type, status, created_at, updated_at)
		VALUES ($1::uuid, $2::bytea, 'tenant_member', 'active', now(), now())
	`, fixture.actorID, digest[:]); err != nil {
		t.Fatal(err)
	}
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: fixture.tenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID}, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO store (tenant_id, store_id, name, status, created_at, updated_at) VALUES ($1::uuid, $2::uuid, 'Worker store', 'active', now(), now())`, fixture.tenantID, fixture.storeID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO outlet (tenant_id, store_id, outlet_id, name, status, created_at, updated_at) VALUES ($1::uuid, $2::uuid, $3::uuid, 'Worker outlet', 'active', now(), now())`, fixture.tenantID, fixture.storeID, fixture.outletID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return fixture
}

func insertJobsQueuedUpload(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture jobsUploadFixture, uploadID string) {
	t.Helper()
	digest := make([]byte, 32)
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: fixture.tenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO upload_object (
			  tenant_id, store_id, outlet_id, upload_id, kind, state,
			  original_filename, declared_content_type, detected_content_type,
			  final_size_bytes, content_sha256, storage_reference_envelope,
			  scan_state, processing_state, uploaded_by_actor_id, work_version,
			  finalized_at, created_at, updated_at
			) VALUES (
			  $1::uuid, $2::uuid, $3::uuid, $4::uuid, 'stock_sheet', 'scan_queued',
			  'inventory.csv', 'text/csv', 'text/csv', 1, $5::bytea, $6::bytea,
			  'queued', 'not_started', $7::uuid, 1, now(), now(), now()
			)
		`, fixture.tenantID, fixture.storeID, fixture.outletID, uploadID, digest, []byte("sealed"), fixture.actorID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
