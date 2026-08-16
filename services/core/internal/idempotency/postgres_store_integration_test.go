package idempotency

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

const (
	postgresTestTenantID = "11111111-1111-4111-8111-111111111111"
	postgresTestActorID  = "actor-postgres-idempotency"
)

func TestPostgresIdempotencyStoreAndAuditIntegration(t *testing.T) {
	ctx := context.Background()
	pool := openIdempotencyDatabase(t, ctx)

	scope := "test.idempotency.postgres." + time.Now().UTC().Format("20060102T150405.000000000")
	key := "idem-pg-alpha"
	auditKeyRef := audit.SafeIdempotencyReference(key)
	store := NewPostgresStore(pool)
	auditor := audit.NewPostgresWriter(pool)
	handlerCalls := 0
	handler := Middleware(MiddlewareConfig{
		Store:       store,
		Scope:       scope,
		OperationID: "createPostgresBackedOrder",
		TenantID:    postgresTestTenantID,
		ActorID:     postgresTestActorID,
		ActorType:   "customer",
		TTL:         time.Hour,
		AuditWriter: auditor,
	}, httpHandler(func(status *int, body *[]byte) {
		handlerCalls++
		*status = 201
		*body = []byte(`{"created":true}`)
	}))

	serveIdempotentRequest(t, handler, key, "33333333-3333-4333-8333-333333333331", []byte(`{"sku":"abc","qty":1}`), 201)
	serveIdempotentRequest(t, handler, key, "33333333-3333-4333-8333-333333333332", []byte(`{"qty":1,"sku":"abc"}`), 201)
	serveIdempotentRequest(t, handler, key, "33333333-3333-4333-8333-333333333333", []byte(`{"sku":"abc","qty":2}`), 409)

	if handlerCalls != 1 {
		t.Fatalf("handler calls = %d, want 1", handlerCalls)
	}

	var idempotencyRows int
	var replayAudits int
	var keyReuseAudits int
	var storedJSON string
	var storedBytes []byte
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  postgresTestTenantID,
		RequestID: "33333333-3333-4333-8333-333333333334",
		ActorID:   postgresTestActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `
			SELECT count(*), max(response_body::text), max(encode(response_body_bytes, 'hex'))
			FROM idempotency_record
			WHERE scope = $1 AND key = $2 AND state = 'completed' AND response_status = 201
		`, scope, key).Scan(&idempotencyRows, &storedJSON, &storedBytes); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM api_audit_log
			WHERE idempotency_scope = $1 AND idempotency_key = $2
			  AND action = 'idempotency.replay' AND decision = 'replay'
		`, scope, auditKeyRef).Scan(&replayAudits); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT count(*)
			FROM api_audit_log
			WHERE idempotency_scope = $1 AND idempotency_key = $2
			  AND action = 'idempotency.key_reuse' AND decision = 'deny'
		`, scope, auditKeyRef).Scan(&keyReuseAudits)
	})
	if err != nil {
		t.Fatalf("read durable idempotency/audit evidence: %v", err)
	}
	if idempotencyRows != 1 || replayAudits != 1 || keyReuseAudits != 1 {
		t.Fatalf("durable evidence rows idempotency=%d replay_audit=%d key_reuse_audit=%d, want 1/1/1", idempotencyRows, replayAudits, keyReuseAudits)
	}
	fenced := ContextWithIdempotencyAttempt(ctx, "33333333-3333-4333-8333-333333333331")
	if err := store.CompleteInProgress(fenced, postgresTestTenantID, scope, key, 202, []byte(`{"overwritten":true}`)); !errors.Is(err, ErrTerminalStateProtected) {
		t.Fatalf("outer compare-and-set completion error = %v, want ErrTerminalStateProtected", err)
	}
	if storedJSON != `{"created": true}` || string(storedBytes) != "7b2263726561746564223a747275657d" {
		t.Fatalf("dual-written response json=%q bytes_hex=%q", storedJSON, storedBytes)
	}
}

func TestPostgresStoreUsesAuditedPlatformContextForPublicRouteRecords(t *testing.T) {
	ctx := context.Background()
	pool := openIdempotencyDatabase(t, ctx)
	store := NewPostgresStore(pool)
	scope := "test.idempotency.platform." + time.Now().UTC().Format("20060102T150405.000000000")
	key := "idem-platform-owner-start"
	requestHash := "sha256:" + strings.Repeat("a", 64)
	requestID := "33333333-3333-4333-8333-333333333335"

	started, err := store.Begin(ctx, Record{
		TenantID:    db.PlatformTenantID,
		Scope:       scope,
		Key:         key,
		RequestHash: requestHash,
		ActorType:   "anonymous",
		ActorID:     "anonymous-auth-client",
		RequestID:   requestID,
		ExpiresAt:   time.Now().UTC().Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("begin platform idempotency record: %v", err)
	}
	if started.Outcome != BeginStarted {
		t.Fatalf("begin platform outcome = %q, want %q", started.Outcome, BeginStarted)
	}

	response := []byte(`{"state":"otp_sent"}`)
	if err := store.CompleteInProgressCAS(
		ctx,
		db.PlatformTenantID,
		scope,
		key,
		requestHash,
		requestID,
		http.StatusAccepted,
		response,
	); err != nil {
		t.Fatalf("complete platform idempotency record: %v", err)
	}

	replay, err := store.LoadStoredReplay(ctx, db.PlatformTenantID, scope, key, requestHash)
	if err != nil {
		t.Fatalf("load platform idempotency replay: %v", err)
	}
	if replay.ResponseStatus != http.StatusAccepted || !bytes.Equal(replay.ResponseBody, response) {
		t.Fatalf("platform replay status/body = %d/%s, want %d/%s", replay.ResponseStatus, replay.ResponseBody, http.StatusAccepted, response)
	}
}

func TestPostgresBeginPreservesExpiredRecordsOnRetentionHold(t *testing.T) {
	ctx := context.Background()
	pool := openIdempotencyDatabase(t, ctx)

	now := time.Now().UTC()
	scope := "test.idempotency.held." + now.Format("20060102T150405.000000000")
	key := "idem-pg-held"
	oldHash := "sha256:held-old"
	newHash := "sha256:held-new"
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  postgresTestTenantID,
		RequestID: "33333333-3333-4333-8333-333333333341",
		ActorID:   postgresTestActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO idempotency_record (
				tenant_id, scope, key, request_hash, state, actor_type, actor_id,
				request_id, response_status, response_body, expires_at, retention_hold_until,
				created_at, updated_at
			)
			VALUES (
				$1, $2, $3, $4, 'completed', 'customer', $5, $6, 201,
				'{"held":true}'::jsonb, $7, $8, now() - interval '2 hours', now() - interval '2 hours'
			)
		`, postgresTestTenantID, scope, key, oldHash, postgresTestActorID, "33333333-3333-4333-8333-333333333342", now.Add(-time.Hour), now.Add(time.Hour))
		return err
	})
	if err != nil {
		t.Fatalf("insert held idempotency fixture: %v", err)
	}

	result, err := NewPostgresStore(pool).Begin(ctx, Record{
		TenantID:    postgresTestTenantID,
		Scope:       scope,
		Key:         key,
		RequestHash: newHash,
		ActorType:   "customer",
		ActorID:     postgresTestActorID,
		RequestID:   "33333333-3333-4333-8333-333333333343",
		ExpiresAt:   now.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("begin against held expired record: %v", err)
	}
	if result.Outcome != BeginKeyReuse || result.Record.RequestHash != oldHash {
		t.Fatalf("held expired record begin = %#v, want key reuse against preserved old record", result)
	}
	historicalReplay, err := NewPostgresStore(pool).Begin(ctx, Record{
		TenantID: postgresTestTenantID, Scope: scope, Key: key, RequestHash: oldHash,
		ActorType: "customer", ActorID: postgresTestActorID,
		RequestID: "33333333-3333-4333-8333-333333333345", ExpiresAt: now.Add(time.Hour),
	})
	if err != nil || historicalReplay.Outcome != BeginReplay || !strings.Contains(string(historicalReplay.Record.ResponseBody), `"held"`) {
		t.Fatalf("historical JSONB fallback = %#v, err=%v", historicalReplay, err)
	}

	var oldRows, newRows int
	err = db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  postgresTestTenantID,
		RequestID: "33333333-3333-4333-8333-333333333344",
		ActorID:   postgresTestActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM idempotency_record
			WHERE tenant_id = $1 AND scope = $2 AND key = $3 AND request_hash = $4
			  AND retention_hold_until > now()
		`, postgresTestTenantID, scope, key, oldHash).Scan(&oldRows); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT count(*) FROM idempotency_record
			WHERE tenant_id = $1 AND scope = $2 AND key = $3 AND request_hash = $4
		`, postgresTestTenantID, scope, key, newHash).Scan(&newRows)
	})
	if err != nil {
		t.Fatalf("inspect held idempotency rows: %v", err)
	}
	if oldRows != 1 || newRows != 0 {
		t.Fatalf("held idempotency rows old=%d new=%d, want preserved old and no replacement", oldRows, newRows)
	}
}

func TestPostgresResourceRefreshCompletionIsTransactionalAndCarriesNoStoredResponse(t *testing.T) {
	ctx := context.Background()
	pool := openIdempotencyDatabase(t, ctx)

	now := time.Now().UTC()
	record := Record{
		TenantID:    postgresTestTenantID,
		Scope:       "upload.create.stock_sheet.v1." + now.Format("20060102T150405.000000000"),
		Key:         "idem-upload-resource-refresh",
		RequestHash: "sha256:resource-refresh",
		ActorType:   "tenant_member",
		ActorID:     postgresTestActorID,
		RequestID:   "33333333-3333-4333-8333-333333333351",
		ExpiresAt:   now.Add(time.Hour),
	}
	store := NewPostgresStore(pool)
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  record.TenantID,
		RequestID: record.RequestID,
		ActorID:   record.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		result, err := store.BeginTx(ctx, tx, record)
		if err != nil {
			return err
		}
		if result.Outcome != BeginStarted {
			t.Fatalf("transactional begin = %#v, want started", result)
		}
		return store.CompleteResourceTx(ctx, tx, ResourceCompletion{
			TenantID:     record.TenantID,
			Scope:        record.Scope,
			Key:          record.Key,
			ResourceType: "upload_object",
			ResourceID:   "55555555-5555-4555-8555-555555555555",
		})
	})
	if err != nil {
		t.Fatalf("complete resource transaction: %v", err)
	}

	replay, err := store.Begin(ctx, record)
	if err != nil {
		t.Fatalf("begin resource replay: %v", err)
	}
	if replay.Outcome != BeginReplay {
		t.Fatalf("resource replay outcome = %q, want replay", replay.Outcome)
	}
	if replay.Record.ResourceType != "upload_object" || replay.Record.ResourceID != "55555555-5555-4555-8555-555555555555" {
		t.Fatalf("resource replay = %#v, want exact upload binding", replay.Record)
	}
	if replay.Record.ResponseStatus != 0 || len(replay.Record.ResponseBody) != 0 {
		t.Fatalf("resource replay persisted response bytes: status=%d body=%q", replay.Record.ResponseStatus, replay.Record.ResponseBody)
	}

	var responseStatus sql.NullInt32
	var responseBody []byte
	err = db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  record.TenantID,
		RequestID: "33333333-3333-4333-8333-333333333352",
		ActorID:   record.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT response_status, response_body
			FROM idempotency_record
			WHERE tenant_id = $1 AND scope = $2 AND key = $3
		`, record.TenantID, record.Scope, record.Key).Scan(&responseStatus, &responseBody)
	})
	if err != nil {
		t.Fatalf("inspect resource replay persistence: %v", err)
	}
	if responseStatus.Valid || responseBody != nil {
		t.Fatalf("resource completion stored response payload: status=%#v body=%q", responseStatus, responseBody)
	}
}

func TestPostgresStoreRLSRejectsCrossTenantRecord(t *testing.T) {
	ctx := context.Background()
	store, record := startedPostgresRecord(t, ctx, "rls-cross-tenant")
	_, err := store.LoadStoredReplay(ctx, "22222222-2222-4222-8222-222222222222", record.Scope, record.Key, record.RequestHash)
	if !errors.Is(err, ErrRecordNotFound) {
		t.Fatalf("cross-tenant load error = %v", err)
	}
}

func TestPostgresStoreRequiresTenantContext(t *testing.T) {
	ctx := context.Background()
	store, record := startedPostgresRecord(t, ctx, "requires-context")
	var count int
	err := store.DB.(*pgxpool.Pool).QueryRow(ctx, `
		SELECT count(*) FROM idempotency_record WHERE scope = $1 AND key = $2
	`, record.Scope, record.Key).Scan(&count)
	if err == nil && count != 0 {
		t.Fatalf("unscoped query exposed %d rows", count)
	}
}

func TestPostgresStoreTwoTenantsSameScopeKeyAreIsolated(t *testing.T) {
	ctx := context.Background()
	store, recordA := startedPostgresRecord(t, ctx, "two-tenants")
	recordB := recordA
	recordB.TenantID = "22222222-2222-4222-8222-222222222222"
	recordB.RequestID = "44444444-4444-4444-8444-444444444444"
	result, err := store.Begin(ctx, recordB)
	if err != nil || result.Outcome != BeginStarted {
		t.Fatalf("tenant B begin = %#v err=%v", result, err)
	}
}

func TestPostgresStoreMarkFailedRetryableCASAndRollback(t *testing.T) {
	ctx := context.Background()
	store, record := startedPostgresRecord(t, ctx, "mark-rollback")
	if _, err := store.MarkFailedRetryable(ctx, record.TenantID, record.Scope, record.Key, RetryableFailure{
		RequestHash: record.RequestHash, ExpectedAttemptID: "not-a-uuid",
		SafeStatus: 503, SafeResponse: []byte(`{"retry":true}`), ProofReference: "reconciled:no-side-effect",
	}); !errors.Is(err, ErrStaleAttempt) {
		t.Fatalf("invalid attempt mark error = %v", err)
	}
	sentinel := errors.New("rollback")
	err := db.WithTenant(ctx, store.DB, db.TenantContext{TenantID: record.TenantID, RequestID: record.RequestID, ActorID: record.ActorID}, func(ctx context.Context, tx db.Tx) error {
		result, err := store.MarkFailedRetryableTx(ctx, tx, record.TenantID, record.Scope, record.Key, RetryableFailure{
			RequestHash: record.RequestHash, ExpectedAttemptID: record.RequestID, SafeStatus: 503, SafeResponse: []byte(`{"retry":true}`), ProofReference: "reconciled:no-side-effect",
		})
		if err != nil || !result.Won {
			t.Fatalf("mark result = %#v err=%v", result, err)
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("rollback error = %v", err)
	}
	result, err := store.Begin(ctx, record)
	if err != nil || result.Outcome != BeginInProgress {
		t.Fatalf("rollback state = %#v err=%v", result, err)
	}
	marked, err := store.MarkFailedRetryable(ctx, record.TenantID, record.Scope, record.Key, RetryableFailure{
		RequestHash: record.RequestHash, ExpectedAttemptID: record.RequestID, SafeStatus: 503, SafeResponse: []byte(`{"retry":true}`), ProofReference: "reconciled:no-side-effect",
	})
	if err != nil || !marked.Won || marked.Record.State != StateFailedRetry {
		t.Fatalf("durable mark = %#v err=%v", marked, err)
	}
}

func TestPostgresStoreRestartFailedRetryableSingleWinner(t *testing.T) {
	ctx := context.Background()
	store, record := retryablePostgresRecord(t, ctx, "restart-concurrent")
	var winners atomic.Int32
	var wg sync.WaitGroup
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := store.RestartFailedRetryable(ctx, record.TenantID, record.Scope, record.Key, record.RequestHash)
			if err != nil {
				t.Errorf("restart: %v", err)
			} else if result.Won {
				winners.Add(1)
			}
		}()
	}
	wg.Wait()
	if winners.Load() != 1 {
		t.Fatalf("restart winners = %d", winners.Load())
	}
	current, err := store.Begin(ctx, record)
	if err != nil || current.Outcome != BeginInProgress {
		t.Fatalf("current attempt = %#v err=%v", current, err)
	}
	if _, err := store.MarkFailedRetryable(ctx, record.TenantID, record.Scope, record.Key, RetryableFailure{
		RequestHash: record.RequestHash, ExpectedAttemptID: current.Record.RequestID,
		SafeStatus: 503, SafeResponse: []byte(`{"retry":true}`), ProofReference: "reconciled:no-side-effect",
	}); err != nil {
		t.Fatal(err)
	}
	next, err := store.RestartFailedRetryable(ctx, record.TenantID, record.Scope, record.Key, record.RequestHash)
	if err != nil || !next.Won || next.Record.RequestID == current.Record.RequestID || next.Record.RequestID == record.RequestID {
		t.Fatalf("next generation = %#v err=%v", next, err)
	}
	if err := store.CompleteInProgressCAS(ctx, record.TenantID, record.Scope, record.Key, record.RequestHash, current.Record.RequestID, 200, []byte(`{"stale":true}`)); !errors.Is(err, ErrStaleAttempt) {
		t.Fatalf("prior generation completion error = %v", err)
	}
}

func TestPostgresStoreTerminalRowsAreProtectedAndReplayExactBytes(t *testing.T) {
	ctx := context.Background()
	store, record := startedPostgresRecord(t, ctx, "terminal-protected")
	body := []byte("{\"safe\":true}\n")
	if err := forcePostgresState(t, ctx, store, record, StateFailedTerminal, 422, body); err != nil {
		t.Fatal(err)
	}
	if _, err := store.RestartFailedRetryable(ctx, record.TenantID, record.Scope, record.Key, record.RequestHash); !errors.Is(err, ErrRestartNotAllowed) {
		t.Fatalf("restart error = %v", err)
	}
	replay, err := store.LoadStoredReplay(ctx, record.TenantID, record.Scope, record.Key, record.RequestHash)
	if err != nil || replay.ResponseStatus != 422 || !bytes.Equal(replay.ResponseBody, body) {
		t.Fatalf("terminal replay = %#v err=%v", replay, err)
	}
}

func TestPostgresStoreBeginReturnsTerminalReplayOutcome(t *testing.T) {
	ctx := context.Background()
	store, record := startedPostgresRecord(t, ctx, "terminal-begin")
	if err := forcePostgresState(t, ctx, store, record, StateFailedTerminal, 409, []byte(`{"safe":true}`)); err != nil {
		t.Fatal(err)
	}
	result, err := store.Begin(ctx, record)
	if err != nil || result.Outcome != BeginTerminalReplay {
		t.Fatalf("terminal begin = %#v err=%v", result, err)
	}
}

func TestPostgresStoreLegacyCompleteBindsCurrentRequestHashAndProtectsTerminal(t *testing.T) {
	ctx := context.Background()
	store, record := startedPostgresRecord(t, ctx, "legacy-complete")
	if err := store.Complete(ctx, record.TenantID, record.Scope, record.Key, 200, []byte(`{"ok":true}`)); err != nil {
		t.Fatal(err)
	}
	if err := store.Complete(ctx, record.TenantID, record.Scope, record.Key, 201, []byte(`{"overwrite":true}`)); !errors.Is(err, ErrTerminalStateProtected) {
		t.Fatalf("terminal overwrite error = %v", err)
	}
}

func TestPostgresStoreCompletionCASRejectsStaleHash(t *testing.T) {
	ctx := context.Background()
	store, record := startedPostgresRecord(t, ctx, "stale-complete")
	if err := store.CompleteInProgressCAS(ctx, record.TenantID, record.Scope, record.Key, record.RequestHash, "not-a-uuid", 200, []byte(`{"ok":true}`)); !errors.Is(err, ErrStaleAttempt) {
		t.Fatalf("invalid completion attempt error = %v", err)
	}
	if err := store.CompleteInProgressCAS(ctx, record.TenantID, record.Scope, record.Key, "stale", record.RequestID, 200, []byte(`{"ok":true}`)); !errors.Is(err, ErrWrongRequestHash) {
		t.Fatalf("stale completion error = %v", err)
	}
	restarted := store
	restartRecord := record
	restartRecord.Scope += ".stale-attempt"
	restartRecord.Key = "idem-stale-attempt"
	restartRecord.RequestHash = "sha256:stale-attempt"
	started, err := restarted.Begin(ctx, restartRecord)
	if err != nil || started.Outcome != BeginStarted {
		t.Fatalf("restart fixture begin = %#v err=%v", started, err)
	}
	if _, err := restarted.MarkFailedRetryable(ctx, restartRecord.TenantID, restartRecord.Scope, restartRecord.Key, RetryableFailure{
		RequestHash: restartRecord.RequestHash, ExpectedAttemptID: restartRecord.RequestID,
		SafeStatus: 503, SafeResponse: []byte(`{"retry":true}`), ProofReference: "reconciled:no-side-effect",
	}); err != nil {
		t.Fatalf("restart fixture mark: %v", err)
	}
	restartResult, err := restarted.RestartFailedRetryable(ctx, restartRecord.TenantID, restartRecord.Scope, restartRecord.Key, restartRecord.RequestHash)
	if err != nil {
		t.Fatal(err)
	}
	nextAttempt := restartResult.Record.RequestID
	if err := restarted.Complete(ctx, restartRecord.TenantID, restartRecord.Scope, restartRecord.Key, 200, []byte(`{"stale":true}`)); !errors.Is(err, ErrStaleAttempt) {
		t.Fatalf("unfenced stale legacy completion error = %v", err)
	}
	if _, err := restarted.MarkFailedRetryable(ctx, restartRecord.TenantID, restartRecord.Scope, restartRecord.Key, RetryableFailure{
		RequestHash: restartRecord.RequestHash, ExpectedAttemptID: restartRecord.RequestID,
		SafeStatus: 503, SafeResponse: []byte(`{"retry":true}`), ProofReference: "reconciled:no-side-effect",
	}); !errors.Is(err, ErrStaleAttempt) {
		t.Fatalf("stale attempt failure mark error = %v", err)
	}
	if err := restarted.CompleteInProgressCAS(ctx, restartRecord.TenantID, restartRecord.Scope, restartRecord.Key, restartRecord.RequestHash, restartRecord.RequestID, 200, []byte(`{"stale":true}`)); !errors.Is(err, ErrStaleAttempt) {
		t.Fatalf("stale attempt completion error = %v", err)
	}
	err = db.WithTenant(ctx, restarted.DB, db.TenantContext{TenantID: restartRecord.TenantID, RequestID: restartRecord.RequestID, ActorID: restartRecord.ActorID}, func(ctx context.Context, tx db.Tx) error {
		return restarted.CompleteResourceTx(ctx, tx, ResourceCompletion{
			TenantID: restartRecord.TenantID, Scope: restartRecord.Scope, Key: restartRecord.Key,
			ResourceType: "upload", ResourceID: "stale-resource",
		})
	})
	if !errors.Is(err, ErrStaleAttempt) {
		t.Fatalf("stale resource completion error = %v", err)
	}
	if err := restarted.CompleteInProgressCAS(ctx, restartRecord.TenantID, restartRecord.Scope, restartRecord.Key, restartRecord.RequestHash, nextAttempt, 200, []byte(`{"winner":true}`)); err != nil {
		t.Fatalf("winner completion: %v", err)
	}
}

func TestPostgresStorePreparedOnlyNeverPublishesSuccess(t *testing.T) {
	ctx := context.Background()
	store, record := startedPostgresRecord(t, ctx, "prepared-only")
	execution := ContextWithStoredResponseExecution(ctx, record.TenantID, record.Scope, record.Key, record.RequestHash)
	completion, _ := StoredResponseCompletionFromContext(execution, 200, []byte(`{"prepared":true}`))
	if err := PrepareStoredResponseCompletion(execution, completion); err != nil {
		t.Fatal(err)
	}
	result, err := store.Begin(ctx, record)
	if err != nil || result.Outcome != BeginInProgress {
		t.Fatalf("prepared state = %#v err=%v", result, err)
	}
}

func TestPostgresStoreAmbiguousCommitFailsClosed(t *testing.T) {
	ctx := context.Background()
	store, record := startedPostgresRecord(t, ctx, "ambiguous")
	sentinel := errors.New("ambiguous transaction result")
	err := db.WithTenant(ctx, store.DB, db.TenantContext{TenantID: record.TenantID, RequestID: record.RequestID, ActorID: record.ActorID}, func(ctx context.Context, tx db.Tx) error {
		if err := store.CompleteInProgressCASTx(ctx, tx, record.TenantID, record.Scope, record.Key, record.RequestHash, record.RequestID, 200, []byte(`{"ok":true}`)); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("ambiguous error = %v", err)
	}
	result, err := store.Begin(ctx, record)
	if err != nil || result.Outcome != BeginInProgress {
		t.Fatalf("ambiguous rollback state = %#v err=%v", result, err)
	}
}

func TestPostgresLegacyStoredResponseCompletionBindsDigestAndReplaysExactBytes(t *testing.T) {
	ctx := context.Background()
	store, record := startedPostgresRecord(t, ctx, "legacy-stored-response")
	body := []byte("{\"ok\":true}\n")
	err := db.WithTenant(ctx, store.DB, db.TenantContext{TenantID: record.TenantID, RequestID: record.RequestID, ActorID: record.ActorID}, func(ctx context.Context, tx db.Tx) error {
		return store.CompleteStoredResponseTx(ctx, tx, StoredResponseCompletion{
			TenantID: record.TenantID, Scope: record.Scope, Key: record.Key,
			ResponseStatus: 200, ResponseBody: body,
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	replay, err := store.LoadStoredReplay(ctx, record.TenantID, record.Scope, record.Key, record.RequestHash)
	if err != nil || !bytes.Equal(replay.ResponseBody, body) || len(replay.ExecutionDigest) != 32 {
		t.Fatalf("legacy replay = %#v err=%v", replay, err)
	}
}

func startedPostgresRecord(t *testing.T, ctx context.Context, suffix string) (*PostgresStore, Record) {
	t.Helper()
	store := NewPostgresStore(openIdempotencyDatabase(t, ctx))
	now := time.Now().UTC()
	record := Record{
		TenantID: postgresTestTenantID, Scope: "test.idempotency.retry." + suffix + "." + now.Format("20060102T150405.000000000"),
		Key: "idem-" + suffix, RequestHash: "sha256:" + suffix, ActorType: "tenant_member",
		ActorID: postgresTestActorID, RequestID: "33333333-3333-4333-8333-333333333390", ExpiresAt: now.Add(time.Hour),
	}
	result, err := store.Begin(ctx, record)
	if err != nil || result.Outcome != BeginStarted {
		t.Fatalf("begin = %#v err=%v", result, err)
	}
	return store, record
}

func retryablePostgresRecord(t *testing.T, ctx context.Context, suffix string) (*PostgresStore, Record) {
	t.Helper()
	store, record := startedPostgresRecord(t, ctx, suffix)
	result, err := store.MarkFailedRetryable(ctx, record.TenantID, record.Scope, record.Key, RetryableFailure{
		RequestHash: record.RequestHash, ExpectedAttemptID: record.RequestID, SafeStatus: 503, SafeResponse: []byte(`{"retry":true}`), ProofReference: "reconciled:no-side-effect",
	})
	if err != nil || !result.Won {
		t.Fatalf("mark retryable = %#v err=%v", result, err)
	}
	return store, record
}

func forcePostgresState(t *testing.T, ctx context.Context, store *PostgresStore, record Record, state string, status int, body []byte) error {
	t.Helper()
	return db.WithTenant(ctx, store.DB, db.TenantContext{TenantID: record.TenantID, RequestID: record.RequestID, ActorID: record.ActorID}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE idempotency_record
			SET state = $4, response_status = $5, response_body = $6::jsonb,
			    response_body_bytes = $7::bytea, updated_at = now()
			WHERE tenant_id = $1 AND scope = $2 AND key = $3
		`, record.TenantID, record.Scope, record.Key, state, status, replayBodyJSON(body), body)
		return err
	})
}

type handlerWriter func(status *int, body *[]byte)

func httpHandler(fn handlerWriter) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		status := 200
		body := []byte(`{}`)
		fn(&status, &body)
		w.WriteHeader(status)
		_, _ = w.Write(body)
	})
}

func serveIdempotentRequest(t *testing.T, handler http.Handler, key string, requestID string, body []byte, wantStatus int) {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/v1/customer/orders", strings.NewReader(string(body)))
	req.Header.Set(Header, key)
	req.Header.Set(api.RequestIDHeader, requestID)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != wantStatus {
		t.Fatalf("status for request %s = %d, want %d; body=%s", requestID, rec.Code, wantStatus, rec.Body.String())
	}
}

func openIdempotencyDatabase(t *testing.T, ctx context.Context) *pgxpool.Pool {
	t.Helper()
	pool, cleanup, err := integrationdb.OpenMigrated(ctx, "", filepath.Join("..", "..", "migrations"), "idempotency")
	if err != nil {
		t.Fatalf("allocate idempotency database: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean idempotency database: %v", err)
		}
	})
	return pool
}
