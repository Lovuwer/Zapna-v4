//go:build integration

package uploads

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/observability"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestV2029UploadCreateConcurrentResourceRefreshPostgres(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	keyring := mustUploadIntegrationKeyring(t, "old", 0x21)
	storage := &postgresIntegrationStorage{keyring: keyring}
	uploadID := uuid.NewString()
	service := NewUploadService(UploadServiceConfig{
		Transactions: NewPostgresUploadStore(pool),
		Storage:      storage,
		Now:          func() time.Time { return time.Now().UTC() },
		NewUploadID:  func() string { return uploadID },
	})
	command := uploadIntegrationCreateCommand(fixture, "v2-029-concurrent-"+uuid.NewString(), uuid.NewString())

	const callers = 16
	start := make(chan struct{})
	results := make(chan CreateUploadResult, callers)
	errorsFound := make(chan error, callers)
	var group sync.WaitGroup
	for range callers {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			result, err := service.Create(ctx, command)
			if err != nil {
				errorsFound <- err
				return
			}
			results <- result
		}()
	}
	close(start)
	group.Wait()
	close(results)
	close(errorsFound)
	for err := range errorsFound {
		t.Errorf("concurrent Create: %v", err)
	}
	if t.Failed() {
		return
	}

	created := 0
	replayed := 0
	targets := map[string]struct{}{}
	for result := range results {
		if result.UploadID != uploadID {
			t.Fatalf("upload ID = %q, want %q", result.UploadID, uploadID)
		}
		if result.Replayed {
			replayed++
		} else {
			created++
		}
		targets[result.Transfer.URL] = struct{}{}
	}
	if created != 1 || replayed != callers-1 {
		t.Fatalf("create/replay results = %d/%d, want 1/%d", created, replayed, callers-1)
	}
	if len(targets) != callers || storage.signCalls.Load() != callers || storage.pendingCalls.Load() != 1 {
		t.Fatalf("unique targets/signs/pending = %d/%d/%d, want %d/%d/1", len(targets), storage.signCalls.Load(), storage.pendingCalls.Load(), callers, callers)
	}
	assertOneUploadResourceLink(t, ctx, pool, fixture, command, uploadID)
}

func TestV2029UploadCreateRestartsFailedRetryableSingleWinnerPostgres(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	storage := &postgresIntegrationStorage{
		keyring:        mustUploadIntegrationKeyring(t, "retry", 0x22),
		pendingStarted: make(chan struct{}),
		releasePending: make(chan struct{}),
	}
	uploadID := uuid.NewString()
	service := NewUploadService(UploadServiceConfig{
		Transactions: NewPostgresUploadStore(pool),
		Storage:      storage,
		Now:          func() time.Time { return time.Now().UTC() },
		NewUploadID:  func() string { return uploadID },
	})
	command := uploadIntegrationCreateCommand(fixture, "v2-029-retry-"+uuid.NewString(), uuid.NewString())
	idempotencyStore := idempotency.NewPostgresStore(pool)
	begin, err := idempotencyStore.Begin(ctx, idempotency.Record{
		TenantID: fixture.scope.TenantID, Scope: stockSheetCreateScope, Key: command.IdempotencyKey,
		RequestHash: command.RequestHash, ActorType: command.ActorType, ActorID: command.ActorID,
		RequestID: command.RequestID, ExpiresAt: time.Now().UTC().Add(time.Hour),
	})
	if err != nil || begin.Outcome != idempotency.BeginStarted {
		t.Fatalf("seed retryable begin = %#v, %v", begin, err)
	}
	if result, err := idempotencyStore.MarkFailedRetryable(
		ctx, fixture.scope.TenantID, stockSheetCreateScope, command.IdempotencyKey,
		idempotency.RetryableFailure{
			RequestHash: command.RequestHash, ExpectedAttemptID: begin.Record.RequestID,
			SafeStatus: 503, SafeResponse: []byte(`{"retry":true}`), ProofReference: "reconciled:no-side-effect",
		},
	); err != nil || !result.Won {
		t.Fatalf("seed failed_retryable = %#v, %v", result, err)
	}

	const callers = 8
	results := make(chan CreateUploadResult, callers)
	errorsFound := make(chan error, callers)
	var group sync.WaitGroup
	group.Add(1)
	go func() {
		defer group.Done()
		result, err := service.Create(ctx, command)
		if err != nil {
			errorsFound <- err
			return
		}
		results <- result
	}()
	<-storage.pendingStarted
	for range callers - 1 {
		group.Add(1)
		go func() {
			defer group.Done()
			result, err := service.Create(ctx, command)
			if err != nil {
				errorsFound <- err
				return
			}
			results <- result
		}()
	}
	waiting := waitForUploadScopeLockWaiters(t, ctx, pool)
	close(storage.releasePending)
	group.Wait()
	if waiting == 0 {
		t.Fatal("no retry loser reached the upload scope serialization lock")
	}
	close(results)
	close(errorsFound)
	for err := range errorsFound {
		t.Errorf("retry Create: %v", err)
	}
	if t.Failed() {
		return
	}
	created := 0
	replayed := 0
	for result := range results {
		if result.UploadID != uploadID {
			t.Fatalf("upload ID = %q, want %q", result.UploadID, uploadID)
		}
		if result.Replayed {
			replayed++
		} else {
			created++
		}
	}
	if created != 1 || replayed != callers-1 || storage.pendingCalls.Load() != 1 {
		t.Fatalf("create/replay/pending = %d/%d/%d, want 1/%d/1", created, replayed, storage.pendingCalls.Load(), callers-1)
	}
	assertOneUploadResourceLink(t, ctx, pool, fixture, command, uploadID)
}

func waitForUploadScopeLockWaiters(t *testing.T, ctx context.Context, pool *pgxpool.Pool) int {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var waiting int
		if err := pool.QueryRow(ctx, `
			SELECT count(*)
			FROM pg_locks AS lock
			JOIN pg_stat_activity AS activity ON activity.pid = lock.pid
			WHERE activity.datname = current_database()
			  AND lock.locktype = 'advisory'
			  AND NOT lock.granted
		`).Scan(&waiting); err != nil {
			t.Fatalf("inspect upload scope lock waiters: %v", err)
		}
		if waiting > 0 {
			return waiting
		}
		time.Sleep(10 * time.Millisecond)
	}
	return 0
}

func TestUploadCreatePolicyIssuanceIsOrderedBeforeSourceMaintenancePostgres(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	signStarted := make(chan struct{})
	releaseSign := make(chan struct{})
	storage := &postgresIntegrationStorage{
		keyring:     mustUploadIntegrationKeyring(t, "maintenance-order", 0x2a),
		signStarted: signStarted,
		releaseSign: releaseSign,
	}
	service := NewUploadService(UploadServiceConfig{
		Transactions: NewPostgresUploadStore(pool),
		Storage:      storage,
		NewUploadID:  func() string { return uuid.NewString() },
	})
	command := uploadIntegrationCreateCommand(
		fixture,
		"v2-029-maintenance-order-"+uuid.NewString(),
		uuid.NewString(),
	)
	createErr := make(chan error, 1)
	go func() {
		_, err := service.Create(ctx, command)
		createErr <- err
	}()
	select {
	case <-signStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("transfer signer was not reached")
	}

	maintenance := maintenanceIntegrationRequest(fixture.scope, fixture.actorID)
	coordinator := NewPostgresUploadMaintenanceCoordinator(pool)
	maintenanceErr := make(chan error, 1)
	go func() {
		_, err := coordinator.BeginSourceMaintenance(ctx, maintenance)
		maintenanceErr <- err
	}()
	select {
	case err := <-maintenanceErr:
		close(releaseSign)
		<-createErr
		t.Fatalf("maintenance began while transfer policy issuance was in flight: %v", err)
	case <-time.After(150 * time.Millisecond):
	}
	close(releaseSign)
	if err := <-createErr; err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := <-maintenanceErr; err != nil {
		t.Fatalf("BeginSourceMaintenance() error = %v", err)
	}

	if _, err := service.Create(ctx, command); !errors.Is(err, ErrUploadMaintenanceActive) {
		t.Fatalf("active-maintenance replay error = %v", err)
	}
	if storage.signCalls.Load() != 1 {
		t.Fatalf("sign calls after active-maintenance replay = %d, want 1", storage.signCalls.Load())
	}
}

func TestStorageReferenceKeyInventoryPostgres(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	oldKeyring := mustUploadIntegrationKeyring(t, "old", 0x31)
	uploadID := uuid.NewString()
	service := NewUploadService(UploadServiceConfig{
		Transactions: NewPostgresUploadStore(pool),
		Storage:      &postgresIntegrationStorage{keyring: oldKeyring},
		NewUploadID:  func() string { return uploadID },
	})
	command := uploadIntegrationCreateCommand(fixture, "v2-029-inventory-"+uuid.NewString(), uuid.NewString())
	if _, err := service.Create(ctx, command); err != nil {
		t.Fatalf("create old-key upload: %v", err)
	}

	rotated, err := NewStorageReferenceKeyring(
		StorageReferenceKeyConfig{ID: "new", Material: repeatedKeyMaterial(0x32)},
		StorageReferenceKeyConfig{ID: "old", Material: repeatedKeyMaterial(0x31)},
	)
	if err != nil {
		t.Fatalf("create rotated keyring: %v", err)
	}
	inventory := NewStorageReferenceInventory(NewPostgresUploadStore(pool), rotated)
	request := UploadRequestContext{Scope: fixture.scope, ActorType: "tenant_member", ActorID: fixture.actorID, RequestID: uuid.NewString()}
	counts, err := inventory.CountsByAuthenticatedKeyID(ctx, request)
	if err != nil {
		t.Fatalf("count authenticated storage references: %v", err)
	}
	if counts["old"] != 1 || counts["new"] != 0 || len(counts) != 1 {
		t.Fatalf("inventory counts = %#v, want old=1 only", counts)
	}
	canRetire, err := inventory.CanRetireDecryptOnlyKey(ctx, request, "old")
	if err != nil {
		t.Fatalf("evaluate old-key retirement: %v", err)
	}
	if canRetire {
		t.Fatal("old decrypt-only key reported safe to retire with one authenticated live envelope")
	}
}

func TestUploadCreateResourceRefreshSentinelPersistencePostgres(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	sentinels := []string{
		"https://signed.invalid/private-transfer-sentinel",
		"policy-sentinel-v2029", "signature-sentinel-v2029", "credential-sentinel-v2029",
		"token-sentinel-v2029", "bucket-sentinel-v2029", "object-key-sentinel-v2029", "form-secret-sentinel-v2029",
	}
	storage := &postgresIntegrationStorage{
		keyring:   mustUploadIntegrationKeyring(t, "primary", 0x41),
		signedURL: sentinels[0],
		signedFields: map[string]string{
			"policy": sentinels[1], "x-amz-signature": sentinels[2], "x-amz-credential": sentinels[3],
			"x-amz-security-token": sentinels[4], "bucket": sentinels[5], "key": sentinels[6], "form-secret": sentinels[7],
		},
	}
	service := NewUploadService(UploadServiceConfig{
		Transactions: NewPostgresUploadStore(pool), Storage: storage, NewUploadID: func() string { return uuid.NewString() },
	})
	observability.ResetRuntimeTraceSpansForTest()
	command := uploadIntegrationCreateCommand(fixture, "v2-029-sentinel-"+uuid.NewString(), uuid.NewString())
	var logOutput bytes.Buffer
	previousLogWriter := log.Writer()
	log.SetOutput(&logOutput)
	result, err := service.Create(ctx, command)
	log.SetOutput(previousLogWriter)
	if err != nil {
		t.Fatalf("create sentinel upload: %v", err)
	}
	responseMaterial := result.Transfer.URL + fmt.Sprint(result.Transfer.Fields)
	for _, sentinel := range sentinels {
		if !strings.Contains(responseMaterial, sentinel) {
			t.Fatalf("immediate transfer response is missing sentinel %q", sentinel)
		}
	}

	var durableRows string
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT concat_ws('|',
			  (SELECT COALESCE(string_agg(row_to_json(idem)::text, '|'), '') FROM idempotency_record idem),
			  (SELECT COALESCE(string_agg(row_to_json(upload_row)::text, '|'), '') FROM upload_object upload_row),
			  (SELECT COALESCE(string_agg(row_to_json(audit_row)::text, '|'), '') FROM api_audit_log audit_row),
			  (SELECT COALESCE(string_agg(row_to_json(event_row)::text, '|'), '') FROM auth_security_event event_row)
			)
		`).Scan(&durableRows)
	})
	if err != nil {
		t.Fatalf("read sentinel persistence surfaces: %v", err)
	}
	traceMaterial := fmt.Sprintf("%#v", observability.RuntimeTraceSpans())
	for _, sentinel := range sentinels {
		if strings.Contains(durableRows, sentinel) {
			t.Fatalf("durable upload surface persisted signed sentinel %q", sentinel)
		}
		if strings.Contains(traceMaterial, sentinel) {
			t.Fatalf("runtime trace persisted signed sentinel %q", sentinel)
		}
		if strings.Contains(logOutput.String(), sentinel) {
			t.Fatalf("runtime log persisted signed sentinel %q", sentinel)
		}
	}
}

func TestUploadCancelCommitsTerminalStateWithStoredResponseAtomicallyPostgres(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	uploadID := uuid.NewString()
	creator := NewUploadService(UploadServiceConfig{
		Transactions: NewPostgresUploadStore(pool),
		Storage:      &postgresIntegrationStorage{keyring: mustUploadIntegrationKeyring(t, "primary", 0x61)},
		NewUploadID:  func() string { return uploadID },
	})
	if _, err := creator.Create(ctx, uploadIntegrationCreateCommand(fixture, "create-"+uuid.NewString(), uuid.NewString())); err != nil {
		t.Fatalf("create upload for cancellation: %v", err)
	}
	request := UploadRequestContext{
		Scope: fixture.scope, ActorType: "tenant_member", ActorID: fixture.actorID, RequestID: uuid.NewString(),
	}
	access := NewUploadAccessService(NewPostgresUploadStore(pool), time.Now)

	missingCompletion := idempotency.ContextWithStoredResponseExecution(ctx, fixture.scope.TenantID, "upload.cancel.v1", "missing-cancel-record")
	if _, err := access.Cancel(missingCompletion, request, uploadID); !errors.Is(err, ErrUploadDependency) {
		t.Fatalf("cancel without durable record error = %v", err)
	}
	assertUploadLifecycleState(t, ctx, pool, fixture, uploadID, StateRequested)

	key := "cancel-" + uuid.NewString()
	begin, err := idempotency.NewPostgresStore(pool).Begin(ctx, idempotency.Record{
		TenantID: fixture.scope.TenantID, Scope: "upload.cancel.v1", Key: key,
		RequestHash: "sha256:" + strings.Repeat("7", 64), ActorType: request.ActorType,
		ActorID: request.ActorID, RequestID: request.RequestID, ExpiresAt: time.Now().UTC().Add(time.Hour),
	})
	if err != nil || begin.Outcome != idempotency.BeginStarted {
		t.Fatalf("begin cancel idempotency = %#v, %v", begin, err)
	}
	completionContext := idempotency.ContextWithStoredResponseExecution(ctx, fixture.scope.TenantID, "upload.cancel.v1", key)
	metadata, err := access.Cancel(completionContext, request, uploadID)
	if err != nil || metadata.State != StateCancelled {
		t.Fatalf("atomic cancel metadata=%#v error=%v", metadata, err)
	}
	committed, ok := idempotency.CommittedStoredResponseFromContext(completionContext)
	if !ok {
		t.Fatal("committed cancellation response artifact is missing after transaction commit")
	}
	replay, err := idempotency.NewPostgresStore(pool).Begin(ctx, idempotency.Record{
		TenantID: fixture.scope.TenantID, Scope: "upload.cancel.v1", Key: key,
		RequestHash: "sha256:" + strings.Repeat("7", 64), ActorType: request.ActorType,
		ActorID: request.ActorID, RequestID: uuid.NewString(), ExpiresAt: time.Now().UTC().Add(time.Hour),
	})
	if err != nil || replay.Outcome != idempotency.BeginReplay || replay.Record.ResponseStatus != committed.ResponseStatus || !bytes.Equal(replay.Record.ResponseBody, committed.ResponseBody) {
		t.Fatalf("commit-before-flush replay = %#v error=%v committed=%#v", replay, err, committed)
	}

	var state string
	var status int
	var body string
	var exactBody []byte
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT state, response_status, response_body::text, response_body_bytes
			FROM idempotency_record
			WHERE tenant_id = $1::uuid AND scope = 'upload.cancel.v1' AND key = $2
		`, fixture.scope.TenantID, key).Scan(&state, &status, &body, &exactBody)
	})
	if err != nil {
		t.Fatalf("read atomic cancel completion: %v", err)
	}
	if state != idempotency.StateCompleted || status != 200 || !strings.Contains(body, `"state": "cancelled"`) || !bytes.Equal(exactBody, committed.ResponseBody) {
		t.Fatalf("stored cancel response state/status/body = %q/%d/%s", state, status, body)
	}
}

func TestUploadFinalizeRejectedVerdictResumesWithoutProviderReplayPostgres(t *testing.T) {
	for _, test := range []struct {
		name               string
		body               []byte
		providerMismatch   bool
		interruptWithAudit bool
		wantFailureCode    string
	}{
		{name: "content rejection after idempotency completion failure", body: []byte("PK\x03\x04not-an-xlsx"), wantFailureCode: "invalid_or_ambiguous_container"},
		{name: "content rejection after audit failure", body: []byte("PK\x03\x04not-an-xlsx"), interruptWithAudit: true, wantFailureCode: "invalid_or_ambiguous_container"},
		{name: "provider truth rejection after idempotency completion failure", body: []byte("sku,qty\nopaque,1\n"), providerMismatch: true, wantFailureCode: "provider_truth_mismatch"},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, pool := openUploadIntegrationPool(t)
			fixture := seedUploadIntegrationScope(t, ctx, pool)
			uploadID := uuid.NewString()
			creator := NewUploadService(UploadServiceConfig{
				Transactions: NewPostgresUploadStore(pool),
				Storage:      &postgresIntegrationStorage{keyring: mustUploadIntegrationKeyring(t, "primary", 0x62)},
				NewUploadID:  func() string { return uploadID },
			})
			if _, err := creator.Create(ctx, uploadIntegrationCreateCommand(fixture, "create-"+uuid.NewString(), uuid.NewString())); err != nil {
				t.Fatalf("create finalize fixture: %v", err)
			}

			store := NewPostgresUploadStore(pool)
			storage := newFinalizerStorage(test.body)
			if test.providerMismatch {
				storage.inspection.DeclaredContentType = MIMEImagePNG
			}
			key := "finalize-" + uuid.NewString()
			request := UploadRequestContext{Scope: fixture.scope, ActorType: "tenant_member", ActorID: fixture.actorID, RequestID: uuid.NewString()}
			command := FinalizeUploadCommand{Request: request, UploadID: uploadID}
			completionContext := idempotency.ContextWithStoredResponseExecution(ctx, fixture.scope.TenantID, "upload.finalize.v1", key)
			idempotencyStore := idempotency.NewPostgresStore(pool)
			if test.interruptWithAudit {
				beginUploadFinalizeIdempotency(t, ctx, idempotencyStore, request, key)
				store.audit = selectiveFailingAuditWriter{inner: audit.NewPostgresWriter(pool), action: "upload.finalize.rejected"}
			}
			finalizer := NewUploadFinalizer(UploadFinalizerConfig{
				Store: store, Storage: storage, ExecutorActorID: "00000000-0000-4000-8000-000000000029", Now: time.Now,
			})
			if _, err := finalizer.Finalize(completionContext, command); !errors.Is(err, ErrUploadDependency) {
				t.Fatalf("interrupted Finalize error = %v", err)
			}
			assertUploadFinalizeVerdict(t, ctx, pool, fixture, uploadID, StateFinalizePending, test.wantFailureCode)
			if storage.inspectCalls != 1 || storage.openCalls != 1 {
				t.Fatalf("initial provider calls inspect=%d open=%d", storage.inspectCalls, storage.openCalls)
			}

			if test.interruptWithAudit {
				store.audit = audit.NewPostgresWriter(pool)
			} else {
				beginUploadFinalizeIdempotency(t, ctx, idempotencyStore, request, key)
			}
			result, err := finalizer.Finalize(completionContext, command)
			if !errors.Is(err, ErrUploadValidationFailed) || result.Metadata.State != StateFailedValidation {
				t.Fatalf("resumed Finalize result=%#v error=%v", result, err)
			}
			assertUploadFinalizeVerdict(t, ctx, pool, fixture, uploadID, StateFailedValidation, test.wantFailureCode)
			if storage.inspectCalls != 1 || storage.openCalls != 1 {
				t.Fatalf("retry repeated provider work inspect=%d open=%d", storage.inspectCalls, storage.openCalls)
			}
		})
	}
}

type selectiveFailingAuditWriter struct {
	inner  audit.TxWriter
	action string
}

func (writer selectiveFailingAuditWriter) WriteAuditTx(ctx context.Context, tx coredb.Tx, entry audit.Entry) error {
	if entry.Action == writer.action {
		return errors.New("injected audit failure")
	}
	return writer.inner.WriteAuditTx(ctx, tx, entry)
}

func beginUploadFinalizeIdempotency(t *testing.T, ctx context.Context, store *idempotency.PostgresStore, request UploadRequestContext, key string) {
	t.Helper()
	result, err := store.Begin(ctx, idempotency.Record{
		TenantID: request.Scope.TenantID, Scope: "upload.finalize.v1", Key: key,
		RequestHash: "sha256:" + strings.Repeat("8", 64), ActorType: request.ActorType,
		ActorID: request.ActorID, RequestID: request.RequestID, ExpiresAt: time.Now().UTC().Add(time.Hour),
	})
	if err != nil || result.Outcome != idempotency.BeginStarted {
		t.Fatalf("begin finalize idempotency = %#v, %v", result, err)
	}
}

func assertUploadFinalizeVerdict(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture uploadIntegrationFixture, uploadID string, wantState LifecycleState, wantFailureCode string) {
	t.Helper()
	var state, failureCode string
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `SELECT state, COALESCE(failure_code, '') FROM upload_object WHERE upload_id = $1::uuid`, uploadID).Scan(&state, &failureCode)
	})
	if err != nil {
		t.Fatalf("read finalize verdict: %v", err)
	}
	if LifecycleState(state) != wantState || failureCode != wantFailureCode {
		t.Fatalf("finalize verdict state/code = %s/%s, want %s/%s", state, failureCode, wantState, wantFailureCode)
	}
}

func assertUploadLifecycleState(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture uploadIntegrationFixture, uploadID string, want LifecycleState) {
	t.Helper()
	var state string
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `SELECT state FROM upload_object WHERE upload_id = $1::uuid`, uploadID).Scan(&state)
	})
	if err != nil {
		t.Fatalf("read upload lifecycle state: %v", err)
	}
	if LifecycleState(state) != want {
		t.Fatalf("upload lifecycle state = %s, want %s", state, want)
	}
}

type uploadIntegrationFixture struct {
	scope   Scope
	actorID string
}

func openUploadIntegrationPool(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	pool, cleanup, err := integrationdb.OpenMigrated(ctx, "", filepath.Join("..", "..", "migrations"), "v2029_upload")
	if err != nil {
		t.Fatalf("open isolated upload integration database: %v", err)
	}
	t.Cleanup(func() {
		cleanupContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := cleanup(cleanupContext); err != nil {
			t.Errorf("clean upload integration database: %v", err)
		}
	})
	return ctx, pool
}

func seedUploadIntegrationScope(t *testing.T, ctx context.Context, pool *pgxpool.Pool) uploadIntegrationFixture {
	t.Helper()
	fixture := uploadIntegrationFixture{
		scope:   Scope{TenantID: uuid.NewString(), StoreID: uuid.NewString(), OutletID: uuid.NewString()},
		actorID: uuid.NewString(),
	}
	actorDigest := sha256.Sum256([]byte("v2-029-upload-integration:" + fixture.actorID))
	if _, err := pool.Exec(ctx, `
		INSERT INTO auth_actor_identity (actor_id, kratos_identity_id_hash, actor_type, status, created_at, updated_at)
		VALUES ($1::uuid, $2::bytea, 'tenant_member', 'active', now(), now())
	`, fixture.actorID, actorDigest[:]); err != nil {
		t.Fatalf("insert upload integration actor: %v", err)
	}
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO store (tenant_id, store_id, name, status, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, 'V2-029 upload integration store', 'active', now(), now())
		`, fixture.scope.TenantID, fixture.scope.StoreID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO outlet (tenant_id, store_id, outlet_id, name, status, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'V2-029 upload integration outlet', 'active', now(), now())
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID); err != nil {
			return err
		}
		_, err := coredb.NewV2029Queries(tx).UpsertV2029UploadGuardPolicy(ctx, coredb.UpsertV2029UploadGuardPolicyParams{
			TenantID: fixture.scope.TenantID, StoreID: fixture.scope.StoreID, OutletID: fixture.scope.OutletID,
			GuardKey: string(GuardStockSheetEnabled), Enabled: true, UpdatedByActorID: fixture.actorID, UpdatedAt: time.Now().UTC(),
		})
		return err
	})
	if err != nil {
		t.Fatalf("seed upload integration scope: %v", err)
	}
	return fixture
}

func uploadIntegrationCreateCommand(fixture uploadIntegrationFixture, idempotencyKey string, requestID string) CreateUploadCommand {
	return CreateUploadCommand{
		Creation: CreationInput{
			Scope: fixture.scope, Kind: KindStockSheet, OriginalFilename: "inventory.csv",
			ContentType: "text/csv", SizeBytes: 18, SHA256: fmt.Sprintf("%064x", 1),
		},
		ActorType: "tenant_member", ActorID: fixture.actorID, RequestID: requestID,
		IdempotencyKey: idempotencyKey, RequestHash: fmt.Sprintf("sha256:%064x", 2),
	}
}

func assertOneUploadResourceLink(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture uploadIntegrationFixture, command CreateUploadCommand, uploadID string) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		var uploads, links, audits int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM upload_object WHERE upload_id = $1::uuid`, uploadID).Scan(&uploads); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM idempotency_record
			WHERE tenant_id = $1::uuid AND scope = $2 AND key = $3
			  AND state = 'completed' AND resource_type = 'upload_object' AND resource_id = $4
		`, fixture.scope.TenantID, stockSheetCreateScope, command.IdempotencyKey, uploadID).Scan(&links); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM api_audit_log WHERE target_id = $1 AND action = $2`, uploadID, uploadCreateAuditAction).Scan(&audits); err != nil {
			return err
		}
		if uploads != 1 || links != 1 || audits != 1 {
			return fmt.Errorf("upload/resource-link/audit counts = %d/%d/%d", uploads, links, audits)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert atomic upload resource link: %v", err)
	}
}

type postgresIntegrationStorage struct {
	keyring        *StorageReferenceKeyring
	signedURL      string
	signedFields   map[string]string
	pendingCalls   atomic.Int64
	signCalls      atomic.Int64
	pendingStarted chan struct{}
	releasePending chan struct{}
	signStarted    chan struct{}
	releaseSign    chan struct{}
}

func (storage *postgresIntegrationStorage) CreatePendingReference(_ context.Context, referenceContext storageReferenceContext) ([]byte, error) {
	storage.pendingCalls.Add(1)
	if storage.pendingStarted != nil {
		close(storage.pendingStarted)
		<-storage.releasePending
	}
	return storage.keyring.seal(referenceContext, storageReference{
		Provider: "s3", Bucket: "v2-029-private", ObjectKey: "pending/" + referenceContext.UploadID,
	})
}

func (storage *postgresIntegrationStorage) SignTransferTarget(_ context.Context, _ storageReferenceContext, sealed []byte, _ uploadTransferConstraints) (signedTransferTarget, error) {
	if len(sealed) == 0 {
		return signedTransferTarget{}, errors.New("missing sealed reference")
	}
	call := storage.signCalls.Add(1)
	if storage.signStarted != nil {
		close(storage.signStarted)
		<-storage.releaseSign
	}
	url := storage.signedURL
	if url == "" {
		url = "https://upload.invalid/transfer/" + fmt.Sprint(call)
	}
	fields := cloneStringMap(storage.signedFields)
	if fields == nil {
		fields = map[string]string{"opaque": fmt.Sprint(call)}
	}
	return signedTransferTarget{
		URL: url, Fields: fields, ExpiresAt: time.Now().UTC().Add(10 * time.Minute),
	}, nil
}

func (*postgresIntegrationStorage) InspectPending(context.Context, storageReferenceContext, []byte) (uploadObjectInspection, error) {
	return uploadObjectInspection{}, errors.New("not used")
}

func (*postgresIntegrationStorage) SealFinalizedReference(storageReferenceContext, storageReferenceContext, []byte, string) ([]byte, error) {
	return nil, errors.New("not used")
}

func (*postgresIntegrationStorage) OpenFinalized(context.Context, storageReferenceContext, []byte, int64) (io.ReadCloser, error) {
	return nil, errors.New("not used")
}

func (*postgresIntegrationStorage) PutProcessedVariant(context.Context, storageReferenceContext, processedVariantWrite) (processedVariantWriteResult, error) {
	return processedVariantWriteResult{}, errors.New("not used")
}

func (*postgresIntegrationStorage) OpenProcessedVariant(context.Context, variantStorageReferenceContext, []byte, int64) (processedVariantObject, error) {
	return processedVariantObject{}, errStorageReferenceInvalid
}

func (*postgresIntegrationStorage) AbandonPending(context.Context, storageReferenceContext, []byte, string) error {
	return errors.New("not used")
}

func (*postgresIntegrationStorage) DeleteFinalized(context.Context, storageReferenceContext, []byte) error {
	return errors.New("not used")
}

func mustUploadIntegrationKeyring(t *testing.T, keyID string, fill byte) *StorageReferenceKeyring {
	t.Helper()
	keyring, err := NewStorageReferenceKeyring(StorageReferenceKeyConfig{ID: keyID, Material: repeatedKeyMaterial(fill)})
	if err != nil {
		t.Fatalf("create integration keyring: %v", err)
	}
	return keyring
}

func repeatedKeyMaterial(fill byte) []byte {
	material := make([]byte, 32)
	for index := range material {
		material[index] = fill
	}
	return material
}
