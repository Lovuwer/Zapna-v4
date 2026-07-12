package idempotency

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
)

const (
	postgresTestTenantID = "11111111-1111-4111-8111-111111111111"
	postgresTestActorID  = "actor-postgres-idempotency"
)

func TestPostgresIdempotencyStoreAndAuditIntegration(t *testing.T) {
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("ZAPNA_TEST_DATABASE_URL is not set")
	}

	ctx := context.Background()
	runPostgresMigrations(t, dsn)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)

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
	err = db.WithTenant(ctx, pool, db.TenantContext{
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
	if err := store.CompleteInProgress(ctx, postgresTestTenantID, scope, key, 202, []byte(`{"overwritten":true}`)); !errors.Is(err, ErrRecordNotFound) {
		t.Fatalf("outer compare-and-set completion error = %v, want ErrRecordNotFound", err)
	}
	if storedJSON != `{"created": true}` || string(storedBytes) != "7b2263726561746564223a747275657d" {
		t.Fatalf("dual-written response json=%q bytes_hex=%q", storedJSON, storedBytes)
	}
}

func TestPostgresBeginPreservesExpiredRecordsOnRetentionHold(t *testing.T) {
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("ZAPNA_TEST_DATABASE_URL is not set")
	}

	ctx := context.Background()
	runPostgresMigrations(t, dsn)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)

	now := time.Now().UTC()
	scope := "test.idempotency.held." + now.Format("20060102T150405.000000000")
	key := "idem-pg-held"
	oldHash := "sha256:held-old"
	newHash := "sha256:held-new"
	err = db.WithTenant(ctx, pool, db.TenantContext{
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
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("ZAPNA_TEST_DATABASE_URL is not set")
	}

	ctx := context.Background()
	runPostgresMigrations(t, dsn)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)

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
	err = db.WithTenant(ctx, pool, db.TenantContext{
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

func runPostgresMigrations(t *testing.T, dsn string) {
	t.Helper()

	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open migration database: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("set goose dialect: %v", err)
	}
	if err := goose.Up(sqlDB, filepath.Join("..", "..", "migrations")); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
}
