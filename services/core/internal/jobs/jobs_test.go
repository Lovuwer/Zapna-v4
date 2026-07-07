package jobs

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const (
	testTenantA = "11111111-1111-4111-8111-111111111111"
	testTenantB = "22222222-2222-4222-8222-222222222222"
)

func TestWorkerUnitDerivesTenantFromSourceAndRejectsSpoofedPayloadTenant(t *testing.T) {
	resolver := SourceResolverFunc(func(context.Context, SourceRef) (ResolvedSource, error) {
		return ResolvedSource{TenantID: testTenantA, ObjectID: "receipt_1"}, nil
	})
	runner := &recordingTenantRunner{}
	processor := WorkerProcessorFunc(func(context.Context, WorkerContext, ResolvedSource) error {
		t.Fatal("processor must not run when payload tenant is spoofed")
		return nil
	})

	payload := WorkerPayload{
		Source:           SourceRef{Type: "webhook_receipt", ID: "receipt_1"},
		IdempotencyScope: "webhook.dispatch.v1",
		IdempotencyKey:   "test-event-1",
		ClaimedTenantID:  testTenantB,
	}
	err := RunWorkerUnit(context.Background(), payload, resolver, runner, processor, WorkerRunOptions{
		RequestID:        "33333333-3333-4333-8333-333333333333",
		ActorID:          "system:worker",
		IdempotencyStore: idempotency.NewMemoryStore(),
	})
	if !errors.Is(err, ErrSpoofedTenant) {
		t.Fatalf("RunWorkerUnit error = %v, want ErrSpoofedTenant", err)
	}
	if len(runner.units) != 0 {
		t.Fatalf("tenant runner units = %#v, want none", runner.units)
	}
}

func TestWorkerUnitOpensOneTenantContextFromReloadedSource(t *testing.T) {
	resolver := SourceResolverFunc(func(context.Context, SourceRef) (ResolvedSource, error) {
		return ResolvedSource{TenantID: testTenantA, ObjectID: "receipt_1"}, nil
	})
	runner := &recordingTenantRunner{}
	auditor := &audit.MemoryWriter{}
	var observed WorkerContext
	processor := WorkerProcessorFunc(func(ctx context.Context, wc WorkerContext, source ResolvedSource) error {
		observed = wc
		if source.TenantID != testTenantA {
			t.Fatalf("source tenant = %s, want %s", source.TenantID, testTenantA)
		}
		return nil
	})

	err := RunWorkerUnit(context.Background(), WorkerPayload{
		Source:           SourceRef{Type: "webhook_receipt", ID: "receipt_1"},
		IdempotencyScope: "webhook.dispatch.v1",
		IdempotencyKey:   "test-event-1",
	}, resolver, runner, processor, WorkerRunOptions{
		RequestID:        "33333333-3333-4333-8333-333333333333",
		ActorID:          "system:worker",
		Reason:           "scheduled dispatch",
		IdempotencyStore: idempotency.NewMemoryStore(),
		AuditWriter:      auditor,
	})
	if err != nil {
		t.Fatalf("RunWorkerUnit returned error: %v", err)
	}
	if got := runner.units; !reflect.DeepEqual(got, []string{testTenantA}) {
		t.Fatalf("tenant units = %#v, want one %s", got, testTenantA)
	}
	if observed.RequestID == "" || observed.IdempotencyKey != "test-event-1" || observed.ActorID != "system:worker" {
		t.Fatalf("worker context = %#v, missing request/idempotency/actor linkage", observed)
	}
	assertAuditAction(t, auditor, "worker.processed")
}

func TestBatchWorkerReleasesTenantContextBetweenUnits(t *testing.T) {
	sources := map[string]string{"receipt_a": testTenantA, "receipt_b": testTenantB}
	resolver := SourceResolverFunc(func(ctx context.Context, ref SourceRef) (ResolvedSource, error) {
		return ResolvedSource{TenantID: sources[ref.ID], ObjectID: ref.ID}, nil
	})
	runner := &recordingTenantRunner{}
	processor := WorkerProcessorFunc(func(context.Context, WorkerContext, ResolvedSource) error { return nil })

	err := RunWorkerBatch(context.Background(), []WorkerPayload{
		{Source: SourceRef{Type: "webhook_receipt", ID: "receipt_a"}, IdempotencyScope: "webhook.dispatch.v1", IdempotencyKey: "event-a-1"},
		{Source: SourceRef{Type: "webhook_receipt", ID: "receipt_b"}, IdempotencyScope: "webhook.dispatch.v1", IdempotencyKey: "event-b-1"},
	}, resolver, runner, processor, WorkerRunOptions{
		RequestID:        "33333333-3333-4333-8333-333333333333",
		ActorID:          "system:worker",
		IdempotencyStore: idempotency.NewMemoryStore(),
		AuditWriter:      &audit.MemoryWriter{},
	})
	if err != nil {
		t.Fatalf("RunWorkerBatch returned error: %v", err)
	}
	if got := runner.units; !reflect.DeepEqual(got, []string{testTenantA, testTenantB}) {
		t.Fatalf("tenant units = %#v, want separate tenant transactions", got)
	}
}

func TestWorkerUnitDurablyEnforcesIdempotencyReplayInProgressAndKeyReuse(t *testing.T) {
	resolver := SourceResolverFunc(func(_ context.Context, ref SourceRef) (ResolvedSource, error) {
		return ResolvedSource{TenantID: testTenantA, ObjectID: ref.ID}, nil
	})
	store := idempotency.NewMemoryStore()
	auditor := &audit.MemoryWriter{}
	payload := WorkerPayload{
		Source:           SourceRef{Type: "webhook_receipt", ID: "receipt_idem_1"},
		IdempotencyScope: "webhook.dispatch.v1",
		IdempotencyKey:   "worker-event-1",
	}
	runner := &recordingTenantRunner{}
	processorCalls := 0
	processor := WorkerProcessorFunc(func(context.Context, WorkerContext, ResolvedSource) error {
		processorCalls++
		return nil
	})
	options := WorkerRunOptions{
		RequestID:        "33333333-3333-4333-8333-333333333333",
		ActorID:          "system:worker",
		Reason:           "dispatch verified receipt",
		IdempotencyStore: store,
		AuditWriter:      auditor,
	}

	if err := RunWorkerUnit(context.Background(), payload, resolver, runner, processor, options); err != nil {
		t.Fatalf("first RunWorkerUnit returned error: %v", err)
	}
	if processorCalls != 1 {
		t.Fatalf("processor calls after first run = %d, want 1", processorCalls)
	}

	options.RequestID = "33333333-3333-4333-8333-333333333334"
	if err := RunWorkerUnit(context.Background(), payload, resolver, runner, processor, options); err != nil {
		t.Fatalf("replayed RunWorkerUnit returned error: %v", err)
	}
	if processorCalls != 1 {
		t.Fatalf("processor calls after replay = %d, want still 1", processorCalls)
	}
	assertAuditAction(t, auditor, "idempotency.replay")

	inProgressStore := idempotency.NewMemoryStore()
	inProgressHash := workerIdempotencyHashForTest(t, payload, testTenantA, "system:worker")
	if _, err := inProgressStore.Begin(context.Background(), idempotency.Record{
		TenantID:    testTenantA,
		Scope:       payload.IdempotencyScope,
		Key:         payload.IdempotencyKey,
		RequestHash: inProgressHash,
		ActorType:   "worker",
		ActorID:     "system:worker",
		RequestID:   "33333333-3333-4333-8333-333333333335",
		ExpiresAt:   time.Now().UTC().Add(time.Hour),
	}); err != nil {
		t.Fatalf("seed in-progress idempotency: %v", err)
	}
	inProgressAuditor := &audit.MemoryWriter{}
	options.IdempotencyStore = inProgressStore
	options.AuditWriter = inProgressAuditor
	options.RequestID = "33333333-3333-4333-8333-333333333336"
	err := RunWorkerUnit(context.Background(), payload, resolver, runner, processor, options)
	if !errors.Is(err, ErrWorkerIdempotencyInProgress) {
		t.Fatalf("in-progress RunWorkerUnit error = %v, want ErrWorkerIdempotencyInProgress", err)
	}
	assertAuditAction(t, inProgressAuditor, "idempotency.in_progress")

	reuseAuditor := &audit.MemoryWriter{}
	options.IdempotencyStore = store
	options.AuditWriter = reuseAuditor
	options.RequestID = "33333333-3333-4333-8333-333333333337"
	reusedPayload := payload
	reusedPayload.Source.ID = "receipt_idem_2"
	err = RunWorkerUnit(context.Background(), reusedPayload, resolver, runner, processor, options)
	if !errors.Is(err, ErrWorkerIdempotencyKeyReuse) {
		t.Fatalf("key-reuse RunWorkerUnit error = %v, want ErrWorkerIdempotencyKeyReuse", err)
	}
	assertAuditAction(t, reuseAuditor, "idempotency.key_reuse")
	if processorCalls != 1 {
		t.Fatalf("processor calls after conflicts = %d, want still 1", processorCalls)
	}
}

func TestWorkerUnitRollsBackTenantWorkWhenSuccessAuditFails(t *testing.T) {
	resolver := SourceResolverFunc(func(_ context.Context, ref SourceRef) (ResolvedSource, error) {
		return ResolvedSource{TenantID: testTenantA, ObjectID: ref.ID}, nil
	})
	runner := &transactionalRecordingTenantRunner{}
	processorCalls := 0
	processor := WorkerProcessorFunc(func(context.Context, WorkerContext, ResolvedSource) error {
		processorCalls++
		return nil
	})

	err := RunWorkerUnit(context.Background(), WorkerPayload{
		Source:           SourceRef{Type: "webhook_receipt", ID: "receipt_audit_fail"},
		IdempotencyScope: "webhook.dispatch.v1",
		IdempotencyKey:   "audit-fail-1",
	}, resolver, runner, processor, WorkerRunOptions{
		RequestID:        "33333333-3333-4333-8333-333333333338",
		ActorID:          "system:worker",
		IdempotencyStore: idempotency.NewMemoryStore(),
		AuditWriter:      &audit.MemoryWriter{Err: errors.New("audit sink unavailable")},
	})
	if err == nil {
		t.Fatalf("RunWorkerUnit error = nil, want audit failure")
	}
	if processorCalls != 1 {
		t.Fatalf("processor calls = %d, want one attempted unit before audit failure", processorCalls)
	}
	if runner.committed || !runner.rolledBack {
		t.Fatalf("runner committed=%v rolledBack=%v, want rollback when success audit fails", runner.committed, runner.rolledBack)
	}
}

func TestWorkerUnitRollsBackTenantWorkWhenIdempotencyCompletionFails(t *testing.T) {
	resolver := SourceResolverFunc(func(_ context.Context, ref SourceRef) (ResolvedSource, error) {
		return ResolvedSource{TenantID: testTenantA, ObjectID: ref.ID}, nil
	})
	runner := &transactionalRecordingTenantRunner{}
	processor := WorkerProcessorFunc(func(context.Context, WorkerContext, ResolvedSource) error { return nil })

	err := RunWorkerUnit(context.Background(), WorkerPayload{
		Source:           SourceRef{Type: "webhook_receipt", ID: "receipt_complete_fail"},
		IdempotencyScope: "webhook.dispatch.v1",
		IdempotencyKey:   "complete-fail-1",
	}, resolver, runner, processor, WorkerRunOptions{
		RequestID:        "33333333-3333-4333-8333-333333333339",
		ActorID:          "system:worker",
		IdempotencyStore: &workerCompleteFailingStore{Store: idempotency.NewMemoryStore(), err: errors.New("complete failed")},
		AuditWriter:      &audit.MemoryWriter{},
	})
	if err == nil {
		t.Fatalf("RunWorkerUnit error = nil, want idempotency completion failure")
	}
	if runner.committed || !runner.rolledBack {
		t.Fatalf("runner committed=%v rolledBack=%v, want rollback when idempotency completion fails", runner.committed, runner.rolledBack)
	}
}

func TestWorkerUnitPostgresFinalizationUsesTenantTransaction(t *testing.T) {
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("ZAPNA_TEST_DATABASE_URL is not set")
	}

	ctx := context.Background()
	runJobsMigrations(t, dsn)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)

	suffix := time.Now().UTC().Format("150405.000000000")
	suffix = strings.NewReplacer(".", "").Replace(suffix)
	payload := WorkerPayload{
		Source:           SourceRef{Type: "webhook_receipt", ID: "receipt_pg_tx_" + suffix},
		IdempotencyScope: "webhook.dispatch.v1",
		IdempotencyKey:   "worker-pg-tx-" + suffix,
	}
	markerAction := "test.worker.tx.marker." + suffix
	requestID := "33333333-3333-4333-8333-333333333340"
	processor := WorkerProcessorFunc(func(unitCtx context.Context, _ WorkerContext, _ ResolvedSource) error {
		tx, ok := TxFromContext(unitCtx)
		if !ok {
			return errors.New("worker unit missing tenant transaction")
		}
		_, err := tx.Exec(unitCtx, `
			INSERT INTO api_audit_log (
				id, tenant_id, request_id, actor_type, actor_id, capability, action,
				target_type, target_id, decision, reason, retention_class, created_at
			)
			VALUES (
				$1::uuid, $2::uuid, $3::uuid, 'worker', 'system:worker',
				'webhook.dispatch.v1', $4, 'worker_test', $5, 'allow',
				'rollback marker', 'security', now()
			)
		`, "77777777-7777-4777-8777-"+suffix[len(suffix)-12:], testTenantA, requestID, markerAction, payload.Source.ID)
		return err
	})
	postgresStore := idempotency.NewPostgresStore(pool)
	failingStore := &completeAfterWriteFailingPostgresStore{
		PostgresStore: postgresStore,
		err:           errors.New("complete failed after write"),
	}

	err = RunWorkerUnit(ctx, payload,
		SourceResolverFunc(func(context.Context, SourceRef) (ResolvedSource, error) {
			return ResolvedSource{TenantID: testTenantA, ObjectID: payload.Source.ID}, nil
		}),
		DBTenantRunner{Beginner: pool},
		processor,
		WorkerRunOptions{
			RequestID:        requestID,
			ActorID:          "system:worker",
			IdempotencyStore: failingStore,
			AuditWriter:      audit.NewPostgresWriter(pool),
		})
	if err == nil {
		t.Fatalf("RunWorkerUnit error = nil, want completion failure")
	}

	var markerCount, processedAuditCount int
	var idempotencyState string
	err = db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  testTenantA,
		RequestID: requestID,
		ActorID:   "system:worker",
	}, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM api_audit_log WHERE action = $1", markerAction).Scan(&markerCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM api_audit_log
			WHERE action = 'worker.processed'
			  AND idempotency_scope = $1
			  AND idempotency_key = $2
		`, payload.IdempotencyScope, audit.SafeIdempotencyReference(payload.IdempotencyKey)).Scan(&processedAuditCount); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT state
			FROM idempotency_record
			WHERE tenant_id = $1 AND scope = $2 AND key = $3
		`, testTenantA, payload.IdempotencyScope, payload.IdempotencyKey).Scan(&idempotencyState)
	})
	if err != nil {
		t.Fatalf("inspect worker transaction rollback evidence: %v", err)
	}
	if markerCount != 0 {
		t.Fatalf("worker transaction marker audit rows = %d, want rollback", markerCount)
	}
	if processedAuditCount != 0 {
		t.Fatalf("worker processed audit rows = %d, want rollback", processedAuditCount)
	}
	if idempotencyState != idempotency.StateInProgress {
		t.Fatalf("idempotency state = %q, want %q after rolled-back completion", idempotencyState, idempotency.StateInProgress)
	}
}

func TestIdempotencyCleanupRequiresDryRunBeforeProductionDelete(t *testing.T) {
	store := &recordingCleanupStore{expired: 3}
	job := IdempotencyCleanupJob{Store: store, Now: fixedNow}

	dryRun, err := job.Run(context.Background(), IdempotencyCleanupOptions{DryRun: true})
	if err != nil {
		t.Fatalf("dry-run cleanup returned error: %v", err)
	}
	if dryRun.Matched != 3 || dryRun.Deleted != 0 {
		t.Fatalf("dry-run result = %#v, want matched 3 deleted 0", dryRun)
	}
	if !store.countFilter.ExcludeRetentionHolds || !store.countFilter.ExcludeReconciliationHolds {
		t.Fatalf("dry-run cleanup filter = %#v, want retention and reconciliation holds excluded", store.countFilter)
	}

	_, err = job.Run(context.Background(), IdempotencyCleanupOptions{DryRun: false})
	if !errors.Is(err, ErrDryRunRequired) {
		t.Fatalf("delete without dry-run error = %v, want ErrDryRunRequired", err)
	}

	deleted, err := job.Run(context.Background(), IdempotencyCleanupOptions{
		DryRun:                    false,
		ConfirmedDryRunCount:      dryRun.Matched,
		ConfirmedDryRunBeforeTime: dryRun.ExpiresBefore,
	})
	if err != nil {
		t.Fatalf("confirmed cleanup returned error: %v", err)
	}
	if deleted.Deleted != 3 {
		t.Fatalf("confirmed cleanup deleted = %d, want 3", deleted.Deleted)
	}
	if !store.deleteFilter.ExcludeRetentionHolds || !store.deleteFilter.ExcludeReconciliationHolds {
		t.Fatalf("delete cleanup filter = %#v, want retention and reconciliation holds excluded", store.deleteFilter)
	}

	store.expired = 4
	_, err = job.Run(context.Background(), IdempotencyCleanupOptions{
		DryRun:                    false,
		ConfirmedDryRunCount:      dryRun.Matched,
		ConfirmedDryRunBeforeTime: dryRun.ExpiresBefore,
	})
	if !errors.Is(err, ErrDryRunMismatch) {
		t.Fatalf("changed cleanup set error = %v, want ErrDryRunMismatch", err)
	}
}

func TestBaseJobDescriptorsAndWebhookAlertFilter(t *testing.T) {
	descriptors := RequiredBaseJobDescriptors()
	wantNames := []string{
		"api.idempotency_cleanup",
		"api.webhook_dead_letter_alert",
		"api.audit_write_health",
		"api.rate_limit_policy_sync",
		"api.eas_rollout_monitor",
		"api.mobile_compatibility_aggregate",
		"api.route_registry_reconcile",
		"api.contract_snapshot_generate",
		"api.deprecation_header_audit",
		"api.sunset_gate_evaluate",
		"api.mobile_policy_deadline_enforcer",
		"auth_proof_dispatcher",
		"auth_phone_risk_refresh",
		"auth_identity_adapter_reconcile",
		"auth_action_registry_drift_check",
		"auth_security_event_export",
		"auth_rate_limit_rollup",
		"auth_two_person_expiry",
		"auth_support_recovery_expiry",
	}
	var gotNames []string
	for _, descriptor := range descriptors {
		gotNames = append(gotNames, descriptor.Name)
		if descriptor.RiverKind == "" || descriptor.Trigger == "" {
			t.Fatalf("descriptor missing river kind or trigger: %#v", descriptor)
		}
	}
	if !reflect.DeepEqual(gotNames, wantNames) {
		t.Fatalf("job names = %#v, want %#v", gotNames, wantNames)
	}

	filter := WebhookDeadLetterAlertJob{}.UnresolvedFilter(fixedNow())
	if filter.State != "tenant_unresolved" ||
		filter.ErrorCode != "webhook.tenant_unresolved" ||
		!filter.ResolvedTenantMustBeNull ||
		!filter.ReceivedBefore.Equal(fixedNow().Add(-15*time.Minute)) {
		t.Fatalf("unresolved alert filter = %#v", filter)
	}
}

func TestWebhookDeadLetterAlertJobRunsAndReturnsPIISafeEvidence(t *testing.T) {
	now := fixedNow()
	store := &recordingWebhookDeadLetterAlertStore{receipts: []WebhookDeadLetterAlertReceipt{
		{
			ID:              "55555555-5555-4555-8555-555555555555",
			Provider:        "testpay",
			ProviderEventID: "+919876543210",
			RawBodyHash:     "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			State:           "tenant_unresolved",
			ErrorCode:       "webhook.tenant_unresolved",
			ReceivedAt:      now.Add(-20 * time.Minute),
		},
		{
			ID:          "66666666-6666-4666-8666-666666666666",
			Provider:    "testpay",
			ObjectRefID: "Flat 12, MG Road, Bengaluru 560001",
			RawBodyHash: "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
			State:       "dead_lettered",
			ErrorCode:   "webhook.dispatch_failed",
			ReceivedAt:  now.Add(-30 * time.Minute),
		},
	}}
	emitter := &recordingWebhookDeadLetterAlertEmitter{}
	job := WebhookDeadLetterAlertJob{
		Store:   store,
		Emitter: emitter,
		Now:     func() time.Time { return now },
	}

	result, err := job.Run(context.Background())
	if err != nil {
		t.Fatalf("dead-letter alert run returned error: %v", err)
	}
	if result.AlertCount != 2 || !result.ShouldAlert {
		t.Fatalf("dead-letter alert result = %#v, want two alerting receipts", result)
	}
	if len(emitter.evidence) != 1 {
		t.Fatalf("emitted evidence count = %d, want one", len(emitter.evidence))
	}
	if !reflect.DeepEqual(store.filter.States, []string{"tenant_unresolved", "dead_lettered"}) ||
		store.filter.ErrorCode != "webhook.tenant_unresolved" ||
		!store.filter.ReceivedBefore.Equal(now.Add(-15*time.Minute)) {
		t.Fatalf("alert store filter = %#v, want unresolved and dead-letter states older than SLA", store.filter)
	}
	encoded, err := json.Marshal(result.Evidence)
	if err != nil {
		t.Fatalf("marshal alert evidence: %v", err)
	}
	evidence := string(encoded)
	for _, unsafe := range []string{"+919876543210", "9876543210", "Bengaluru", "560001", "provider_event_id", "object_ref_id"} {
		if strings.Contains(evidence, unsafe) {
			t.Fatalf("alert evidence contains unsafe field/value %q: %s", unsafe, evidence)
		}
	}
	if len(result.Evidence.Receipts) != 2 ||
		result.Evidence.Receipts[0].RawBodyHash == "" ||
		result.Evidence.Receipts[0].Provider != "testpay" {
		t.Fatalf("alert evidence receipts = %#v, want safe provider/raw-hash receipt evidence", result.Evidence.Receipts)
	}
}

func TestWebhookDeadLetterAlertJobRunsThroughDBQueryAdapter(t *testing.T) {
	now := fixedNow()
	queries := &recordingWebhookDeadLetterAlertQueries{rows: []db.SelectWebhookDeadLetterAlertReceiptsRow{
		{
			ID:          "55555555-5555-4555-8555-555555555555",
			Provider:    "testpay",
			RawBodyHash: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			State:       "tenant_unresolved",
			ErrorCode:   "webhook.tenant_unresolved",
			ReceivedAt:  now.Add(-20 * time.Minute),
		},
	}}
	job := WebhookDeadLetterAlertJob{
		Store: NewWebhookDeadLetterAlertQueryStore(queries),
		Now:   func() time.Time { return now },
	}

	result, err := job.Run(context.Background())
	if err != nil {
		t.Fatalf("dead-letter alert run returned error: %v", err)
	}
	if !result.ShouldAlert || result.AlertCount != 1 {
		t.Fatalf("dead-letter alert result = %#v, want one query-backed alert", result)
	}
	if !queries.arg.OlderThan.Equal(now.Add(-15 * time.Minute)) {
		t.Fatalf("query arg older_than = %s, want SLA cutoff", queries.arg.OlderThan)
	}
	if result.Evidence.Receipts[0].RawBodyHash == "" || result.Evidence.Receipts[0].Provider != "testpay" {
		t.Fatalf("query-backed evidence = %#v, want safe provider/hash fields", result.Evidence.Receipts)
	}
}

func TestWebhookDeadLetterAlertQueryCoversDeadLetteredWithoutPIIColumns(t *testing.T) {
	path := filepath.Join("..", "db", "queries", "v2_004_base.sql")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read v2_004_base.sql: %v", err)
	}
	sql := string(body)
	start := strings.Index(sql, "-- name: SelectWebhookDeadLetterAlertReceipts")
	if start < 0 {
		t.Fatalf("v2_004_base.sql missing SelectWebhookDeadLetterAlertReceipts query:\n%s", sql)
	}
	query := sql[start:]
	if next := strings.Index(query[len("-- name: "):], "-- name: "); next >= 0 {
		query = query[:len("-- name: ")+next]
	}
	for _, required := range []string{"tenant_unresolved", "dead_lettered", "raw_body_hash", "resolved_tenant_id IS NULL"} {
		if !strings.Contains(query, required) {
			t.Fatalf("alert query missing %q:\n%s", required, query)
		}
	}
	for _, forbidden := range []string{"provider_event_id", "object_ref_id"} {
		if strings.Contains(query, forbidden) {
			t.Fatalf("alert query includes PII-risk column %q:\n%s", forbidden, query)
		}
	}
}

func TestCompatibilityAggregateAndDeprecationHeaderAuditJobHelpersUseCompleteWindowsAndIdempotencyKeys(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 31, 0, 0, time.UTC)
	aggregate := MobileCompatibilityAggregateJob{Now: func() time.Time { return now }}
	window := aggregate.NextWindow()
	if !window.Start.Equal(time.Date(2026, 6, 29, 10, 15, 0, 0, time.UTC)) ||
		!window.End.Equal(time.Date(2026, 6, 29, 10, 30, 0, 0, time.UTC)) {
		t.Fatalf("aggregate window = %#v, want previous complete 15-minute UTC window", window)
	}
	if got := window.IdempotencyKey("policy-1"); got != "mobile_compatibility_aggregate/2026-06-29T10:15:00Z/policy-1" {
		t.Fatalf("aggregate idempotency key = %q", got)
	}

	deprecation := DeprecationHeaderAuditJob{}
	filter := deprecation.SampleFilter(now)
	if filter.RouteStatus != "deprecated" || !filter.SampleBefore.Equal(now.Add(-1*time.Hour)) {
		t.Fatalf("deprecation header audit filter = %#v", filter)
	}

	deadline := MobilePolicyDeadlineEnforcerJob{Now: func() time.Time { return now }}
	signals := deadline.Signals([]MobilePolicyDeadline{
		{PolicyID: "policy-due", App: "customer", Platform: "android", GraceDeadlineAt: now.Add(72 * time.Hour)},
		{PolicyID: "policy-ready", App: "rider", Platform: "ios", GraceDeadlineAt: now.Add(-time.Hour)},
	})
	if len(signals) != 2 || signals[0].Signal != "due_soon" || signals[1].Signal != "force_upgrade_ready" {
		t.Fatalf("deadline signals = %#v", signals)
	}
}

func TestCompatibilityAggregateProducesPersistableFifteenMinuteHLLBuckets(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 31, 0, 0, time.UTC)
	compatStore := &recordingCompatibilityAggregateStore{installCount: 60}
	aggregate := MobileCompatibilityAggregateJob{
		Store: compatStore,
		Now:   func() time.Time { return now },
	}
	result, err := aggregate.Run(context.Background(), "route-v1-meta-routes")
	if err != nil {
		t.Fatalf("mobile compatibility aggregate run returned error: %v", err)
	}
	if result.PersistedBuckets != 1 {
		t.Fatalf("persisted buckets = %d, want 1", result.PersistedBuckets)
	}
	if !compatStore.persisted.WindowStart.Equal(time.Date(2026, 6, 29, 10, 15, 0, 0, time.UTC)) ||
		!compatStore.persisted.WindowEnd.Equal(time.Date(2026, 6, 29, 10, 30, 0, 0, time.UTC)) {
		t.Fatalf("persisted window = %s..%s, want previous complete 15-minute window", compatStore.persisted.WindowStart, compatStore.persisted.WindowEnd)
	}
	if len(compatStore.persisted.Buckets) != 1 {
		t.Fatalf("bucket count = %d, want 1", len(compatStore.persisted.Buckets))
	}
	bucket := compatStore.persisted.Buckets[0]
	if bucket.BucketDurationMinutes != 15 || !bucket.SourceWindowStart.Equal(compatStore.persisted.WindowStart) || !bucket.SourceWindowEnd.Equal(compatStore.persisted.WindowEnd) {
		t.Fatalf("bucket window = %#v, want persistable 15-minute aggregate", bucket)
	}
	if len(bucket.DistinctInstallHLL) == 0 || string(bucket.DistinctInstallHLL) == "restricted-hll-sketch" {
		t.Fatalf("distinct install HLL was not a real restricted sketch: %#v", bucket.DistinctInstallHLL)
	}
	if bucket.DistinctInstallHLLCardinality < 50 || !bucket.PrivacyThresholdMet || bucket.DistinctInstallCountRounded < 50 {
		t.Fatalf("privacy/cardinality fields = cardinality %d rounded %d threshold %v", bucket.DistinctInstallHLLCardinality, bucket.DistinctInstallCountRounded, bucket.PrivacyThresholdMet)
	}
}

func TestCompatibilityAggregateAlertsForConfiguredActiveSurfaceWithoutTelemetry(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 31, 0, 0, time.UTC)
	compatStore := &recordingCompatibilityAggregateStore{
		installCount:    60,
		telemetryCounts: map[string]int{"customer/android": 5},
	}
	aggregate := MobileCompatibilityAggregateJob{
		Store:       compatStore,
		Environment: apiversioning.EnvironmentProduction,
		ActiveSurfaces: []ActiveMobileSurface{
			{App: apiversioning.MobileAppCustomer, Platform: apiversioning.MobilePlatformAndroid},
			{App: apiversioning.MobileAppPicker, Platform: apiversioning.MobilePlatformAndroid},
		},
		Now: func() time.Time { return now },
	}

	result, err := aggregate.Run(context.Background(), "route-v1-meta-routes")
	if err != nil {
		t.Fatalf("mobile compatibility aggregate run returned error: %v", err)
	}
	if !result.NoTelemetryAlert {
		t.Fatalf("NoTelemetryAlert = false, want true for configured picker/android surface without telemetry")
	}
	metrics := apiversioning.PrometheusMetricText()
	if !strings.Contains(metrics, `api_version_active_mobile_telemetry_present{app="customer",platform="android",environment="production"} 1`) {
		t.Fatalf("Prometheus metrics missing present customer/android telemetry signal: %s", metrics)
	}
	if !strings.Contains(metrics, `api_version_active_mobile_telemetry_present{app="picker",platform="android",environment="production"} 0`) {
		t.Fatalf("Prometheus metrics missing absent picker/android telemetry signal: %s", metrics)
	}
}

func TestSunsetGateEvaluateJobPersistsTrustedEvidenceBeforeActivation(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	store := newRecordingSunsetGateEvaluateStore(now)
	job := SunsetGateEvaluateJob{Store: store, Now: func() time.Time { return now }}
	result, err := job.Run(context.Background())
	if err != nil {
		t.Fatalf("sunset gate evaluate run returned error: %v", err)
	}
	if result.EvaluatedRoutes != 1 || result.PersistedEvidence != 1 || !result.AllPassed {
		t.Fatalf("sunset gate evaluate result = %#v, want one passing persisted route", result)
	}
	if len(store.persisted) != 1 {
		t.Fatalf("persisted evidence count = %d, want 1", len(store.persisted))
	}
	persisted := store.persisted[0]
	if persisted.RouteVersionID != "route-v1-customer-orders" || persisted.EvidenceID == "" {
		t.Fatalf("persisted evidence = %#v, want route id and evidence id", persisted)
	}
	if !persisted.Evidence.Valid() {
		t.Fatalf("persisted evidence should be valid for admin activation: %#v", persisted.Evidence)
	}
	if store.auditEvents[0] != "api.sunset_gate_evaluate" {
		t.Fatalf("audit events = %#v, want sunset gate evaluation audit", store.auditEvents)
	}
}

func TestSunsetGateEvaluateJobBlocksWhenCandidateApprovalsAreMissing(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	store := newRecordingSunsetGateEvaluateStore(now)
	store.candidate.ReleaseApproved = false
	store.candidate.PlatformApproved = false
	job := SunsetGateEvaluateJob{Store: store, Now: func() time.Time { return now }}

	result, err := job.Run(context.Background())
	if err != nil {
		t.Fatalf("sunset gate evaluate run returned error: %v", err)
	}
	if result.AllPassed {
		t.Fatalf("sunset gate evaluate must not pass without real candidate approvals: %#v", result)
	}
	if len(store.persisted) != 1 {
		t.Fatalf("persisted evidence count = %d, want 1 failing evidence record", len(store.persisted))
	}
	reasons := store.persisted[0].Result.BlockReasons
	if !strings.Contains(strings.Join(reasons, ","), "release_owner_approval_missing") ||
		!strings.Contains(strings.Join(reasons, ","), "api_platform_owner_approval_missing") {
		t.Fatalf("block reasons = %#v, want missing release and API platform approvals", reasons)
	}
	if store.persisted[0].Evidence.Valid() {
		t.Fatalf("missing approval evidence must not be valid for activation: %#v", store.persisted[0].Evidence)
	}
}

func TestV2050JobsRunWithPersistenceAuditAndIdempotency(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 31, 0, 0, time.UTC)
	compatStore := &recordingCompatibilityAggregateStore{}
	aggregate := MobileCompatibilityAggregateJob{
		Store: compatStore,
		Now:   func() time.Time { return now },
	}
	aggregateResult, err := aggregate.Run(context.Background(), "route-v1-meta-routes")
	if err != nil {
		t.Fatalf("mobile compatibility aggregate run returned error: %v", err)
	}
	if aggregateResult.IdempotencyKey != "mobile_compatibility_aggregate/2026-06-29T10:15:00Z/route-v1-meta-routes" ||
		compatStore.persisted.IdempotencyKey != aggregateResult.IdempotencyKey ||
		compatStore.auditEvents[0] != "api.mobile_compatibility_aggregate" ||
		!compatStore.deletedBefore.Equal(now.Add(-24*time.Hour)) {
		t.Fatalf("aggregate persistence/audit/idempotency result = %#v store=%#v", aggregateResult, compatStore)
	}
	if aggregateResult.NoTelemetryAlert {
		t.Fatalf("aggregate should not alert when active app telemetry is present: %#v", aggregateResult)
	}

	reconcileStore := &recordingRouteRegistryReconcileStore{mismatches: []string{"runtime_missing_registry"}}
	reconcile, err := (RouteRegistryReconcileJob{Store: reconcileStore}).Run(context.Background(), "production", now)
	if err != nil {
		t.Fatalf("route registry reconcile run returned error: %v", err)
	}
	if !reconcile.Alert || reconcileStore.auditEvents[0] != "api.route_registry_reconcile" {
		t.Fatalf("reconcile result/audit = %#v/%#v", reconcile, reconcileStore.auditEvents)
	}
	if reconcile.IdempotencyKey != "api_route_registry_reconcile/2026-06-29T10:00:00Z/production" {
		t.Fatalf("reconcile idempotency key = %q", reconcile.IdempotencyKey)
	}

	snapshotStore := &recordingContractSnapshotStore{}
	snapshot, err := (ContractSnapshotGenerateJob{
		Store:  snapshotStore,
		Now:    func() time.Time { return now },
		GitSHA: "git-sha-v2-050",
	}).Run(context.Background())
	if err != nil {
		t.Fatalf("contract snapshot run returned error: %v", err)
	}
	if snapshot.GeneratedTargets != 1 || snapshotStore.auditEvents[0] != "api.contract_snapshot_generate" {
		t.Fatalf("snapshot result/audit = %#v/%#v", snapshot, snapshotStore.auditEvents)
	}
	if snapshot.IdempotencyKey != "api_contract_snapshot_generate/2026-06-29T10:00:00Z/git-sha-v2-050" {
		t.Fatalf("snapshot idempotency key = %q", snapshot.IdempotencyKey)
	}

	deprecationStore := &recordingDeprecationHeaderAuditStore{missing: []DeprecationHeaderAuditMiss{{RoutePattern: "/v1/_meta/routes", Method: "GET"}}}
	deprecation, err := (DeprecationHeaderAuditJob{Store: deprecationStore}).Run(context.Background(), now)
	if err != nil {
		t.Fatalf("deprecation audit run returned error: %v", err)
	}
	if deprecation.MissingHeaderCount != 1 || deprecationStore.auditEvents[0] != "api.deprecation_header_audit" {
		t.Fatalf("deprecation result/audit = %#v/%#v", deprecation, deprecationStore.auditEvents)
	}
	if deprecation.IdempotencyKey != "api_deprecation_header_audit/2026-06-29T10:00:00Z/deprecated-routes" {
		t.Fatalf("deprecation idempotency key = %q", deprecation.IdempotencyKey)
	}

	deadlineStore := &recordingMobilePolicyDeadlineStore{deadlines: []MobilePolicyDeadline{
		{PolicyID: "policy-ready", App: "customer", Platform: "android", GraceDeadlineAt: now.Add(-time.Hour)},
	}}
	deadline, err := (MobilePolicyDeadlineEnforcerJob{Store: deadlineStore, Now: func() time.Time { return now }}).Run(context.Background())
	if err != nil {
		t.Fatalf("deadline enforcer run returned error: %v", err)
	}
	if deadline.EmittedSignals != 1 || deadlineStore.auditEvents[0] != "api.mobile_policy_deadline_enforcer" {
		t.Fatalf("deadline result/audit = %#v/%#v", deadline, deadlineStore.auditEvents)
	}
	if deadline.IdempotencyKey != "mobile_policy_deadline_enforcer/2026-06-29T10:00:00Z/mobile-policies" {
		t.Fatalf("deadline idempotency key = %q", deadline.IdempotencyKey)
	}
}

func TestAuditWriteHealthAndRateLimitPolicySyncHelpers(t *testing.T) {
	probe := AuditWriteHealthProbe("33333333-3333-4333-8333-333333333333")
	if probe.ContainsPII || probe.Action != "api.audit_write_health" || probe.RequestID == "" {
		t.Fatalf("audit write health probe = %#v, want non-PII readiness probe", probe)
	}

	auditStore := &recordingAuditWriteHealthStore{}
	auditJob := AuditWriteHealthJob{
		Store: auditStore,
		Now:   fixedNow,
	}
	auditResult, err := auditJob.Run(context.Background(), AuditWriteHealthOptions{
		RequestID: "33333333-3333-4333-8333-333333333333",
	})
	if err != nil {
		t.Fatalf("audit write health job returned error: %v", err)
	}
	if !auditResult.Writable || auditStore.recorded.Action != "api.audit_write_health" || auditStore.recorded.ContainsPII {
		t.Fatalf("audit write health result=%#v store=%#v, want non-PII writable proof", auditResult, auditStore.recorded)
	}

	result := RateLimitPolicySyncJob{}.Compare(RateLimitPolicyVersions{
		Committed: map[string]int{"provider.webhook.default.v1": 1},
		Runtime:   map[string]int{"provider.webhook.default.v1": 2},
	})
	if result.InSync || len(result.Mismatches) != 1 {
		t.Fatalf("rate-limit sync result = %#v, want one mismatch", result)
	}

	runtime := &recordingRateLimitRuntime{versions: map[string]int{
		"provider.webhook.default.v1": 1,
		"system.worker.default.v1":    1,
	}}
	queryStore := NewRateLimitPolicyQueryStore(&recordingRateLimitPolicyQueries{rows: []db.RateLimitPolicy{
		{PolicyKey: "provider.webhook.default.v1", PolicyVersion: 1},
		{PolicyKey: "system.worker.default.v1", PolicyVersion: 2},
	}})
	syncResult, err := (RateLimitPolicySyncJob{
		Store:   queryStore,
		Runtime: runtime,
	}).Run(context.Background())
	if err != nil {
		t.Fatalf("rate-limit sync job returned error: %v", err)
	}
	if syncResult.InSync || len(syncResult.Mismatches) != 1 || syncResult.Mismatches[0].PolicyKey != "system.worker.default.v1" {
		t.Fatalf("query-backed rate-limit sync result = %#v, want one concrete runtime mismatch", syncResult)
	}
}

func fixedNow() time.Time {
	return time.Date(2026, 6, 28, 10, 30, 0, 0, time.UTC)
}

type recordingTenantRunner struct {
	active bool
	units  []string
}

func (r *recordingTenantRunner) WithTenant(ctx context.Context, work TenantWork, fn func(context.Context) error) error {
	if r.active {
		return errors.New("tenant context leaked between worker units")
	}
	r.active = true
	r.units = append(r.units, work.TenantID)
	err := fn(ctx)
	r.active = false
	return err
}

type transactionalRecordingTenantRunner struct {
	committed  bool
	rolledBack bool
}

func (r *transactionalRecordingTenantRunner) WithTenant(ctx context.Context, work TenantWork, fn func(context.Context) error) error {
	err := fn(ctx)
	if err != nil {
		r.rolledBack = true
		return err
	}
	r.committed = true
	return nil
}

type workerCompleteFailingStore struct {
	idempotency.Store
	err error
}

func (s *workerCompleteFailingStore) Complete(context.Context, string, string, string, int, []byte) error {
	return s.err
}

type completeAfterWriteFailingPostgresStore struct {
	*idempotency.PostgresStore
	err error
}

func (s *completeAfterWriteFailingPostgresStore) Complete(ctx context.Context, tenantID string, scope string, key string, status int, body []byte) error {
	if err := s.PostgresStore.Complete(ctx, tenantID, scope, key, status, body); err != nil {
		return err
	}
	return s.err
}

func (s *completeAfterWriteFailingPostgresStore) CompleteTx(ctx context.Context, tx db.Tx, tenantID string, scope string, key string, status int, body []byte) error {
	if err := s.PostgresStore.CompleteTx(ctx, tx, tenantID, scope, key, status, body); err != nil {
		return err
	}
	return s.err
}

func runJobsMigrations(t *testing.T, dsn string) {
	t.Helper()
	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open migration database: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("set goose dialect: %v", err)
	}
	if err := goose.Up(sqlDB, filepath.Join("..", "..", "migrations")); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
}

type recordingCleanupStore struct {
	expired      int64
	deleted      bool
	countFilter  IdempotencyCleanupFilter
	deleteFilter IdempotencyCleanupFilter
}

func (r *recordingCleanupStore) CountExpired(ctx context.Context, filter IdempotencyCleanupFilter) (int64, error) {
	r.countFilter = filter
	return r.expired, nil
}

func (r *recordingCleanupStore) DeleteExpired(ctx context.Context, filter IdempotencyCleanupFilter) (int64, error) {
	r.deleted = true
	r.deleteFilter = filter
	return r.expired, nil
}

type recordingWebhookDeadLetterAlertStore struct {
	filter   WebhookDeadLetterAlertFilter
	receipts []WebhookDeadLetterAlertReceipt
}

func (r *recordingWebhookDeadLetterAlertStore) SelectWebhookDeadLetterAlertReceipts(ctx context.Context, filter WebhookDeadLetterAlertFilter) ([]WebhookDeadLetterAlertReceipt, error) {
	r.filter = filter
	return append([]WebhookDeadLetterAlertReceipt(nil), r.receipts...), nil
}

type recordingWebhookDeadLetterAlertEmitter struct {
	evidence []WebhookDeadLetterAlertEvidence
}

func (r *recordingWebhookDeadLetterAlertEmitter) EmitWebhookDeadLetterAlert(ctx context.Context, evidence WebhookDeadLetterAlertEvidence) error {
	r.evidence = append(r.evidence, evidence)
	return nil
}

type recordingWebhookDeadLetterAlertQueries struct {
	arg  db.SelectWebhookDeadLetterAlertReceiptsParams
	rows []db.SelectWebhookDeadLetterAlertReceiptsRow
}

func (r *recordingWebhookDeadLetterAlertQueries) SelectWebhookDeadLetterAlertReceipts(ctx context.Context, arg db.SelectWebhookDeadLetterAlertReceiptsParams) ([]db.SelectWebhookDeadLetterAlertReceiptsRow, error) {
	r.arg = arg
	return append([]db.SelectWebhookDeadLetterAlertReceiptsRow(nil), r.rows...), nil
}

type recordingAuditWriteHealthStore struct {
	recorded AuditWriteHealth
}

func (r *recordingAuditWriteHealthStore) RecordAuditWriteHealth(_ context.Context, proof AuditWriteHealth) error {
	r.recorded = proof
	return nil
}

type recordingRateLimitPolicyQueries struct {
	rows []db.RateLimitPolicy
}

func (r *recordingRateLimitPolicyQueries) ListRateLimitPolicies(context.Context) ([]db.RateLimitPolicy, error) {
	return append([]db.RateLimitPolicy(nil), r.rows...), nil
}

type recordingRateLimitRuntime struct {
	versions map[string]int
}

func (r *recordingRateLimitRuntime) RuntimeRateLimitPolicyVersions(context.Context) (map[string]int, error) {
	result := map[string]int{}
	for key, version := range r.versions {
		result[key] = version
	}
	return result, nil
}

type recordingCompatibilityAggregateStore struct {
	persisted       CompatibilityAggregatePersistence
	auditEvents     []string
	deletedBefore   time.Time
	installCount    int
	telemetryCounts map[string]int
}

func (r *recordingCompatibilityAggregateStore) ReadRawCompatibilityObservations(context.Context, CompatibilityAggregateWindow) ([]apiversioning.RawCompatibilityObservation, error) {
	windowStart := time.Date(2026, 6, 29, 10, 15, 0, 0, time.UTC)
	count := r.installCount
	if count <= 0 {
		count = 1
	}
	result := make([]apiversioning.RawCompatibilityObservation, 0, count)
	for install := 0; install < count; install++ {
		result = append(result, apiversioning.RawCompatibilityObservation{
			ObservedAt:       windowStart.Add(time.Minute),
			InstallID:        "install-" + strconv.Itoa(install+1),
			App:              "customer",
			Platform:         "android",
			NativeVersion:    mustParseSemVerForJobs("2.7.1"),
			RuntimeVersion:   mustParseSemVerForJobs("2.7.0"),
			APIClientVersion: mustParseSemVerForJobs("1.14.2"),
			UpdateChannel:    "production",
			RoutePattern:     "/v1/_meta/routes",
			Method:           "GET",
			Decision:         "allow",
			CohortType:       "active_install",
			RequestCount:     1,
		})
	}
	return result, nil
}

func (r *recordingCompatibilityAggregateStore) PersistCompatibilityAggregate(_ context.Context, persistence CompatibilityAggregatePersistence) error {
	r.persisted = persistence
	return nil
}

func (r *recordingCompatibilityAggregateStore) CountActiveMobileTelemetrySince(context.Context, time.Time) (map[string]int, error) {
	if r.telemetryCounts != nil {
		result := map[string]int{}
		for surface, count := range r.telemetryCounts {
			result[surface] = count
		}
		return result, nil
	}
	return map[string]int{"customer/android": 1}, nil
}

func (r *recordingCompatibilityAggregateStore) DeleteRawCompatibilityObservationsBefore(_ context.Context, before time.Time) error {
	r.deletedBefore = before
	return nil
}

func (r *recordingCompatibilityAggregateStore) RecordCompatibilityAggregateAudit(_ context.Context, event string, _ CompatibilityAggregateRunResult) error {
	r.auditEvents = append(r.auditEvents, event)
	return nil
}

type recordingSunsetGateEvaluateStore struct {
	now         time.Time
	candidate   SunsetGateCandidate
	persisted   []SunsetGateEvidencePersistence
	auditEvents []string
}

func newRecordingSunsetGateEvaluateStore(now time.Time) *recordingSunsetGateEvaluateStore {
	return &recordingSunsetGateEvaluateStore{now: now, candidate: SunsetGateCandidate{
		RouteVersionID:   "route-v1-customer-orders",
		RoutePattern:     "/v1/customer/orders",
		Method:           "GET",
		ReleaseApproved:  true,
		PlatformApproved: true,
		AffectedSurfaces: []apiversioning.SunsetGateSurface{{
			App:                           apiversioning.MobileAppCustomer,
			Platform:                      apiversioning.MobilePlatformAndroid,
			MinCompatibleNativeVersion:    mustParseSemVerForJobs("2.7.0"),
			MinCompatibleAPIClientVersion: mustParseSemVerForJobs("1.14.0"),
		}},
	}}
}

func (r *recordingSunsetGateEvaluateStore) ListSunsetGateCandidates(context.Context) ([]SunsetGateCandidate, error) {
	return []SunsetGateCandidate{r.candidate}, nil
}

func (r *recordingSunsetGateEvaluateStore) ReadSunsetGateObservationWindows(context.Context, SunsetGateCandidate, time.Time, time.Time) ([]apiversioning.CompatibilityObservationWindow, error) {
	windowEnd := r.now.Truncate(24 * time.Hour)
	var windows []apiversioning.CompatibilityObservationWindow
	for day := windowEnd.AddDate(0, 0, -28); day.Before(windowEnd); day = day.AddDate(0, 0, 1) {
		sketch, cardinality := restrictedHLLForInstallRange("compatible", 1, 60)
		windows = append(windows, apiversioning.CompatibilityObservationWindow{
			RoutePattern:                  "/v1/customer/orders",
			Method:                        "GET",
			App:                           apiversioning.MobileAppCustomer,
			Platform:                      apiversioning.MobilePlatformAndroid,
			NativeVersionBucket:           "2.7.x",
			APIClientVersionBucket:        "1.14.x",
			CohortType:                    apiversioning.CompatibilityCohortActiveInstall,
			SourceWindowStart:             day,
			SourceWindowEnd:               day.Add(24 * time.Hour),
			RequestCount:                  60,
			DistinctInstallHLL:            sketch,
			DistinctInstallHLLCardinality: cardinality,
			DistinctInstallCountRounded:   60,
			PrivacyThresholdMet:           true,
		})
		if !day.Before(windowEnd.AddDate(0, 0, -14)) {
			windows = append(windows, apiversioning.CompatibilityObservationWindow{
				RoutePattern:                  "/v1/customer/orders",
				Method:                        "GET",
				App:                           apiversioning.MobileAppCustomer,
				Platform:                      apiversioning.MobilePlatformAndroid,
				CohortType:                    apiversioning.CompatibilityCohortRouteRequest,
				SourceWindowStart:             day,
				SourceWindowEnd:               day.Add(24 * time.Hour),
				RequestCount:                  10000,
				UnsupportedRequestCount:       0,
				DistinctInstallHLL:            sketch,
				DistinctInstallHLLCardinality: cardinality,
				DistinctInstallCountRounded:   60,
				PrivacyThresholdMet:           true,
			})
		}
	}
	return windows, nil
}

func (r *recordingSunsetGateEvaluateStore) PersistSunsetGateEvidence(_ context.Context, persistence SunsetGateEvidencePersistence) error {
	r.persisted = append(r.persisted, persistence)
	return nil
}

func (r *recordingSunsetGateEvaluateStore) RecordSunsetGateEvaluateAudit(_ context.Context, event string, _ SunsetGateEvaluateRunResult) error {
	r.auditEvents = append(r.auditEvents, event)
	return nil
}

func restrictedHLLForInstallRange(prefix string, start, end int) ([]byte, int64) {
	sketch := apiversioning.NewCompatibilityHLLSketch()
	for install := start; install <= end; install++ {
		sketch.Add(prefix + "-install-" + strconv.Itoa(install))
	}
	return sketch.MarshalBinary(), sketch.Cardinality()
}

type recordingRouteRegistryReconcileStore struct {
	mismatches  []string
	auditEvents []string
}

func (r *recordingRouteRegistryReconcileStore) CompareRouteRegistry(context.Context, RouteRegistryReconcilePlan) ([]string, error) {
	return r.mismatches, nil
}

func (r *recordingRouteRegistryReconcileStore) RecordRouteRegistryReconcileAudit(_ context.Context, event string, _ RouteRegistryReconcileResult) error {
	r.auditEvents = append(r.auditEvents, event)
	return nil
}

type recordingContractSnapshotStore struct {
	auditEvents []string
}

func (r *recordingContractSnapshotStore) GenerateContractSnapshot(context.Context, ContractSnapshotTarget) error {
	return nil
}

func (r *recordingContractSnapshotStore) RecordContractSnapshotAudit(_ context.Context, event string, _ ContractSnapshotRunResult) error {
	r.auditEvents = append(r.auditEvents, event)
	return nil
}

type recordingDeprecationHeaderAuditStore struct {
	missing     []DeprecationHeaderAuditMiss
	auditEvents []string
}

func (r *recordingDeprecationHeaderAuditStore) AuditDeprecatedRouteHeaders(context.Context, DeprecationHeaderAuditFilter) ([]DeprecationHeaderAuditMiss, error) {
	return r.missing, nil
}

func (r *recordingDeprecationHeaderAuditStore) RecordDeprecationHeaderAudit(_ context.Context, event string, _ DeprecationHeaderAuditResult) error {
	r.auditEvents = append(r.auditEvents, event)
	return nil
}

type recordingMobilePolicyDeadlineStore struct {
	deadlines   []MobilePolicyDeadline
	auditEvents []string
}

func (r *recordingMobilePolicyDeadlineStore) ListMobilePolicyDeadlines(context.Context) ([]MobilePolicyDeadline, error) {
	return r.deadlines, nil
}

func (r *recordingMobilePolicyDeadlineStore) EmitMobilePolicyDeadlineSignal(context.Context, MobilePolicyDeadlineSignal) error {
	return nil
}

func (r *recordingMobilePolicyDeadlineStore) RecordMobilePolicyDeadlineAudit(_ context.Context, event string, _ MobilePolicyDeadlineRunResult) error {
	r.auditEvents = append(r.auditEvents, event)
	return nil
}

func mustParseSemVerForJobs(input string) apiversioning.SemVer {
	value, err := apiversioning.ParseSemVer(input)
	if err != nil {
		panic(err)
	}
	return value
}

func workerIdempotencyHashForTest(t *testing.T, payload WorkerPayload, tenantID string, actorID string) string {
	t.Helper()
	hash, err := WorkerIdempotencyRequestHash(payload, tenantID, actorID)
	if err != nil {
		t.Fatalf("worker idempotency hash: %v", err)
	}
	return hash
}

func assertAuditAction(t *testing.T, writer *audit.MemoryWriter, action string) {
	t.Helper()
	for _, entry := range writer.Entries {
		if entry.Action == action {
			return
		}
	}
	t.Fatalf("audit entries = %#v, missing action %s", writer.Entries, action)
}
