//go:build integration

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/httpserver"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/importparser"
	"github.com/zapna/core/internal/jobs"
	"github.com/zapna/core/internal/testsupport/integrationdb"
	"github.com/zapna/core/internal/testsupport/providerfixture"
	"github.com/zapna/core/internal/uploads"
)

func TestFreshProduceSheetPostgresS3EndToEndIntegration(t *testing.T) {
	ctx, pool := openFreshUploadPublicIntegrationPool(t)
	fixture := seedUploadPublicIntegrationFixture(t, ctx, pool)
	storage := newUploadPublicIntegrationStorage(t, ctx)
	store := uploads.NewPostgresUploadStore(pool)
	auditWriter := audit.NewPostgresWriter(pool)
	access := uploads.NewUploadAccessService(store, time.Now)
	session := &visibilityRouteAuthSessionStub{response: authstepup.RouteAuthContextResponse{Context: authstepup.AuthContext{
		ActorID: fixture.actorID, ActorType: authstepup.ActorTypeTenantMember, TenantID: fixture.tenantID,
		Capabilities: authstepup.CapabilitySnapshot{Capabilities: []string{
			authz.CapabilityUploadRequest,
			authz.CapabilityUploadFinalizeRequest,
			authz.CapabilityUploadMetadataRead,
			authz.CapabilityUploadCancel,
		}},
	}}}
	server := httpserver.NewWithOptions(testBuildInfo(), httpserver.Options{
		Environment:            api.EnvironmentLocal,
		Listener:               api.ListenerPublic,
		IdempotencyStore:       idempotency.NewPostgresStore(pool),
		IdempotencyAuditWriter: auditWriter,
		UploadCreator: uploads.NewUploadService(uploads.UploadServiceConfig{
			Transactions: store,
			Storage:      storage,
		}),
		UploadFinalizer: uploads.NewUploadFinalizer(uploads.UploadFinalizerConfig{
			Store: store, Storage: storage, ExecutorActorID: uuid.NewString(), Now: time.Now,
		}),
		UploadAccess: access,
		UploadRouteSecurityResolver: productionUploadRouteSecurityResolver(
			session, access, uploads.NewExactUploadSupportResolver(pool),
		),
	})

	disabledBody := uploadPublicCreateBody(t, "fresh.csv", uploads.MIMETextCSV, []byte("sku,stock\nopaque,7\n"))
	disabled := performUploadPublicIntegrationJSONRequest(
		t, server, fixture, http.MethodPost, "/v1/uploads/fresh-produce-sheets", "fresh-disabled-"+uuid.NewString(), disabledBody,
	)
	if disabled.Code != http.StatusServiceUnavailable || !strings.Contains(disabled.Body.String(), string(uploads.ProblemFeatureDisabled)) {
		t.Fatalf("default-off fresh create = %d/%s", disabled.Code, disabled.Body.String())
	}

	withUploadPublicTenant(t, ctx, pool, fixture, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO upload_guard_policy (
			  tenant_id, store_id, outlet_id, guard_key, enabled, updated_by_actor_id
			) VALUES ($1::uuid, $2::uuid, $3::uuid, 'uploads.fresh_produce_sheet.enabled', true, $4::uuid)
			ON CONFLICT (tenant_id, store_id, outlet_id, guard_key)
			DO UPDATE SET enabled = EXCLUDED.enabled, updated_by_actor_id = EXCLUDED.updated_by_actor_id
		`, fixture.tenantID, fixture.storeID, fixture.outletID, fixture.actorID)
		return err
	})

	processor, err := uploads.NewUploadWorkerProcessor(uploads.UploadWorkerProcessorConfig{
		Storage: storage, Scanner: uploadPublicCleanScanner{}, AuditWriter: auditWriter,
	})
	if err != nil {
		t.Fatalf("create upload processor: %v", err)
	}
	scheduler, err := jobs.NewUploadProcessScheduler(jobs.UploadProcessSchedulerConfig{
		Store: store, Processor: jobs.TenantUploadProcessUnit{Processor: processor},
		Runner: jobs.DBTenantRunner{Beginner: pool},
		WorkerOptions: jobs.WorkerRunOptions{
			IdempotencyStore: idempotency.NewPostgresStore(pool),
			AuditWriter:      auditWriter,
			IdempotencyTTL:   5 * time.Second,
		},
		BatchSize: 16, Concurrency: 1,
	})
	if err != nil {
		t.Fatalf("create upload scheduler: %v", err)
	}
	readiness := uploads.NewUploadReadinessService(store, time.Now)
	source := uploads.NewReadyStockSheetSourceService(store, storage, time.Now)

	for _, test := range []struct {
		name        string
		filename    string
		contentType string
		body        func(*testing.T) []byte
	}{
		{
			name: "csv", filename: "fresh.csv", contentType: uploads.MIMETextCSV,
			body: func(*testing.T) []byte { return []byte("sku,stock\nopaque,7\n") },
		},
		{
			name: "xlsx", filename: "fresh.xlsx", contentType: uploads.MIMEXLSX,
			body: uploadPublicSafeXLSX,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			body := test.body(t)
			create := performUploadPublicIntegrationJSONRequest(
				t,
				server,
				fixture,
				http.MethodPost,
				"/v1/uploads/fresh-produce-sheets",
				"fresh-create-"+test.name+"-"+uuid.NewString(),
				uploadPublicCreateBody(t, test.filename, test.contentType, body),
			)
			if create.Code != http.StatusCreated || create.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("fresh create = %d headers=%v body=%s", create.Code, create.Header(), create.Body.String())
			}
			var created struct {
				Data struct {
					UploadID string `json:"upload_id"`
					Transfer struct {
						URL    string            `json:"url"`
						Fields map[string]string `json:"fields"`
					} `json:"transfer"`
				} `json:"data"`
			}
			if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
				t.Fatalf("decode fresh create response: %v", err)
			}
			if _, err := uuid.Parse(created.Data.UploadID); err != nil || created.Data.Transfer.URL == "" || len(created.Data.Transfer.Fields) == 0 {
				t.Fatalf("fresh create response = %#v", created.Data)
			}
			if status := submitUploadPublicPresignedPost(t, created.Data.Transfer.URL, created.Data.Transfer.Fields, body); status < 200 || status >= 300 {
				t.Fatalf("fresh transfer status = %d", status)
			}

			finalized := performUploadPublicIntegrationJSONRequest(
				t,
				server,
				fixture,
				http.MethodPost,
				"/v1/uploads/"+created.Data.UploadID+"/finalize",
				"fresh-finalize-"+test.name+"-"+uuid.NewString(),
				[]byte(`{}`),
			)
			if finalized.Code != http.StatusOK || finalized.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("fresh finalize = %d headers=%v body=%s", finalized.Code, finalized.Header(), finalized.Body.String())
			}
			var finalizedEnvelope struct {
				Data struct {
					Kind  string `json:"kind"`
					State string `json:"state"`
				} `json:"data"`
			}
			if err := json.Unmarshal(finalized.Body.Bytes(), &finalizedEnvelope); err != nil {
				t.Fatalf("decode fresh finalize response: %v", err)
			}
			if finalizedEnvelope.Data.Kind != string(uploads.KindFreshProduceSheet) || finalizedEnvelope.Data.State != string(uploads.StateScanQueued) {
				t.Fatalf("fresh finalized metadata = %#v", finalizedEnvelope.Data)
			}

			if err := scheduler.RunOnce(ctx); err != nil {
				t.Fatalf("process fresh scan: %v", err)
			}
			if err := scheduler.RunOnce(ctx); err != nil {
				t.Fatalf("process fresh sheet safety: %v", err)
			}

			request := uploads.UploadRequestContext{
				Scope: uploads.Scope{
					TenantID: fixture.tenantID,
					StoreID:  fixture.storeID,
					OutletID: fixture.outletID,
				},
				ActorType: "service",
				ActorID:   "service:v2-033-parser",
				RequestID: uuid.NewString(),
				TraceID:   uuid.NewString(),
			}
			ready, err := readiness.ReadyForParse(ctx, request, created.Data.UploadID)
			if err != nil {
				t.Fatalf("fresh readiness: %v", err)
			}
			if ready.Kind != uploads.KindFreshProduceSheet || ready.State != uploads.StateReady ||
				ready.DetectedContentType != test.contentType || ready.FinalSizeBytes != int64(len(body)) {
				t.Fatalf("fresh readiness = %#v", ready)
			}

			exact, err := source.Open(ctx, request, created.Data.UploadID)
			if err != nil {
				t.Fatalf("open exact fresh source: %v", err)
			}
			got, readErr := io.ReadAll(exact.Body)
			closeErr := exact.Body.Close()
			if readErr != nil || closeErr != nil {
				t.Fatalf("read/close exact fresh source: %v/%v", readErr, closeErr)
			}
			bodyDigest := sha256.Sum256(body)
			if !bytes.Equal(got, body) || exact.Readiness.Kind != uploads.KindFreshProduceSheet ||
				exact.Readiness.ContentSHA256 != hex.EncodeToString(bodyDigest[:]) {
				t.Fatalf("exact fresh source mismatch: bytes=%d readiness=%#v", len(got), exact.Readiness)
			}

			starter := importparser.NewParseRunStarter(importparser.ParseRunStarterConfig{
				Readiness:     readiness,
				Store:         uploadPublicUnexpectedParseRunStore{},
				ParserVersion: "v2-033-current",
			})
			parserRequest := request
			parserRequest.ActorType = string(authstepup.ActorTypeTenantMember)
			parserRequest.ActorID = fixture.actorID
			parserRequest.RequestID = uuid.NewString()
			_, err = starter.Start(ctx, importparser.ParseRunStartCommand{
				Request: parserRequest,
				Input: importparser.ParseRunCreateInput{
					UploadID: created.Data.UploadID,
					StoreID:  fixture.storeID,
					OutletID: fixture.outletID,
				},
			})
			if !errors.Is(err, importparser.ProblemUploadNotReady) {
				t.Fatalf("current V2-033 fresh-kind result = %v, want %v", err, importparser.ProblemUploadNotReady)
			}
		})
	}
}

func TestUploadPromotedRegressionsCrossPublicHTTPAndPostgres(t *testing.T) {
	ctx, pool := openUploadPublicIntegrationPool(t)
	fixture := seedUploadPublicIntegrationFixture(t, ctx, pool)
	storage := newUploadPublicIntegrationStorage(t, ctx)
	store := uploads.NewPostgresUploadStore(pool)
	access := uploads.NewUploadAccessService(store, time.Now)
	session := &visibilityRouteAuthSessionStub{response: authstepup.RouteAuthContextResponse{Context: authstepup.AuthContext{
		ActorID: fixture.actorID, ActorType: authstepup.ActorTypeTenantMember, TenantID: fixture.tenantID,
		Capabilities: authstepup.CapabilitySnapshot{Capabilities: []string{
			authz.CapabilityUploadFinalizeRequest,
			authz.CapabilityUploadMetadataRead,
			authz.CapabilityUploadCancel,
		}},
	}}}
	server := httpserver.NewWithOptions(testBuildInfo(), httpserver.Options{
		Environment:            api.EnvironmentLocal,
		Listener:               api.ListenerPublic,
		IdempotencyStore:       idempotency.NewPostgresStore(pool),
		IdempotencyAuditWriter: audit.NewPostgresWriter(pool),
		UploadFinalizer: uploads.NewUploadFinalizer(uploads.UploadFinalizerConfig{
			Store: store, Storage: storage, ExecutorActorID: uuid.NewString(), Now: time.Now,
		}),
		UploadAccess: access,
		UploadRouteSecurityResolver: productionUploadRouteSecurityResolver(
			session, access, uploads.NewExactUploadSupportResolver(pool),
		),
	})

	t.Run("persisted rejection resumes without provider access or scan enqueue", func(t *testing.T) {
		key := "public-finalize-" + uuid.NewString()
		first := performUploadPublicIntegrationRequest(t, server, fixture, http.MethodPost, "/v1/uploads/"+fixture.rejectedUploadID+"/finalize", key)
		if first.Code != http.StatusUnsupportedMediaType || first.Header().Get("Cache-Control") != "no-store" || first.Header().Get("Content-Type") != api.ProblemContentType {
			t.Fatalf("first rejected finalize status/headers = %d/%q/%q body=%s", first.Code, first.Header().Get("Cache-Control"), first.Header().Get("Content-Type"), first.Body.String())
		}
		replay := performUploadPublicIntegrationRequest(t, server, fixture, http.MethodPost, "/v1/uploads/"+fixture.rejectedUploadID+"/finalize", key)
		if replay.Code != first.Code || !bytes.Equal(replay.Body.Bytes(), first.Body.Bytes()) || replay.Header().Get("Idempotency-Replayed") != "true" || replay.Header().Get("Cache-Control") != "no-store" || replay.Header().Get("Content-Type") != api.ProblemContentType {
			t.Fatalf("rejected finalize replay = %d headers=%v body=%s; first=%d/%s", replay.Code, replay.Header(), replay.Body.String(), first.Code, first.Body.String())
		}
		var state, failureCode, scanState string
		readUploadPublicRow(t, ctx, pool, fixture, fixture.rejectedUploadID, &state, &failureCode, &scanState)
		if state != string(uploads.StateFailedValidation) || failureCode != "invalid_or_ambiguous_container" || scanState != "failed" {
			t.Fatalf("rejected finalize row = %s/%s/%s", state, failureCode, scanState)
		}
	})

	t.Run("authorization projection and metadata audit compose at public boundary", func(t *testing.T) {
		response := performUploadPublicIntegrationRequest(t, server, fixture, http.MethodGet, "/v1/uploads/"+fixture.metadataUploadID, "")
		if response.Code != http.StatusOK || response.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("metadata status/cache = %d/%q body=%s", response.Code, response.Header().Get("Cache-Control"), response.Body.String())
		}
		var auditCount, metadataAuditCount int
		withUploadPublicTenant(t, ctx, pool, fixture, func(ctx context.Context, tx coredb.Tx) error {
			return tx.QueryRow(ctx, `
				SELECT count(*), count(*) FILTER (WHERE action = 'upload.metadata.read')
				FROM api_audit_log WHERE target_id = $1
			`, fixture.metadataUploadID).Scan(&auditCount, &metadataAuditCount)
		})
		if auditCount != 1 || metadataAuditCount != 1 {
			t.Fatalf("complete metadata target audit set = %d total/%d business-read, want 1/1", auditCount, metadataAuditCount)
		}
	})

	t.Run("transactional cancel response survives commit before replay", func(t *testing.T) {
		key := "public-cancel-" + uuid.NewString()
		first := performUploadPublicIntegrationRequest(t, server, fixture, http.MethodPost, "/v1/uploads/"+fixture.cancelUploadID+"/cancel", key)
		replay := performUploadPublicIntegrationRequest(t, server, fixture, http.MethodPost, "/v1/uploads/"+fixture.cancelUploadID+"/cancel", key)
		if first.Code != http.StatusOK || replay.Code != http.StatusOK || !bytes.Equal(first.Body.Bytes(), replay.Body.Bytes()) {
			t.Fatalf("cancel first/replay = %d/%s and %d/%s", first.Code, first.Body.String(), replay.Code, replay.Body.String())
		}
		if replay.Header().Get("Idempotency-Replayed") != "true" || replay.Header().Get("Cache-Control") != "no-store" || replay.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("cancel replay headers = %v", replay.Header())
		}
		var stored []byte
		withUploadPublicTenant(t, ctx, pool, fixture, func(ctx context.Context, tx coredb.Tx) error {
			return tx.QueryRow(ctx, `SELECT response_body_bytes FROM idempotency_record WHERE scope = 'upload.cancel.v1' AND key = $1`, key).Scan(&stored)
		})
		if !bytes.Equal(stored, first.Body.Bytes()) {
			t.Fatalf("stored cancel bytes = %q, first = %q", stored, first.Body.Bytes())
		}
	})

	t.Run("historical JSONB-only response replays through public route", func(t *testing.T) {
		key := "public-historical-" + uuid.NewString()
		path := "/v1/uploads/" + fixture.historicalUploadID + "/cancel"
		first := performUploadPublicIntegrationRequest(t, server, fixture, http.MethodPost, path, key)
		if first.Code != http.StatusOK {
			t.Fatalf("seed historical response = %d/%s", first.Code, first.Body.String())
		}
		var historicalBytes []byte
		withUploadPublicTenant(t, ctx, pool, fixture, func(ctx context.Context, tx coredb.Tx) error {
			return tx.QueryRow(ctx, `
				UPDATE idempotency_record
				SET response_body_bytes = NULL
				WHERE scope = 'upload.cancel.v1' AND key = $1
				RETURNING convert_to(response_body::text, 'UTF8')
			`, key).Scan(&historicalBytes)
		})
		replay := performUploadPublicIntegrationRequest(t, server, fixture, http.MethodPost, path, key)
		if replay.Code != http.StatusOK || !bytes.Equal(replay.Body.Bytes(), historicalBytes) || replay.Header().Get("Idempotency-Replayed") != "true" || replay.Header().Get("Cache-Control") != "no-store" || replay.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("historical public replay = %d headers=%v body=%q want=%q", replay.Code, replay.Header(), replay.Body.Bytes(), historicalBytes)
		}
	})

	t.Run("recorder mismatch commits canonical Postgres artifact but fails public response closed", func(t *testing.T) {
		testUploadPublicStoredResponseMismatch(t, ctx, pool, fixture)
	})

	t.Run("prepared Postgres completion rollback is not replayable at public boundary", func(t *testing.T) {
		testUploadPublicStoredResponseRollback(t, ctx, pool, fixture)
	})
}

type uploadPublicIntegrationFixture struct {
	tenantID           string
	storeID            string
	outletID           string
	actorID            string
	requestID          string
	rejectedUploadID   string
	metadataUploadID   string
	cancelUploadID     string
	historicalUploadID string
}

func openUploadPublicIntegrationPool(t *testing.T) (context.Context, *pgxpool.Pool) {
	return openUploadPublicIntegrationPoolAtHead(t, false)
}

func openFreshUploadPublicIntegrationPool(t *testing.T) (context.Context, *pgxpool.Pool) {
	return openUploadPublicIntegrationPoolAtHead(t, true)
}

func openUploadPublicIntegrationPoolAtHead(t *testing.T, repositoryHead bool) (context.Context, *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	migrationDir := filepath.Join("..", "..", "migrations")
	var pool *pgxpool.Pool
	var cleanup func(context.Context) error
	var err error
	if repositoryHead {
		pool, cleanup, err = integrationdb.OpenMigratedHead(ctx, migrationDir, "v2029_upload_public_fresh")
	} else {
		pool, cleanup, err = integrationdb.OpenMigrated(ctx, "", migrationDir, "v2029_upload_public")
	}
	if err != nil {
		t.Fatalf("open isolated upload public integration database: %v", err)
	}
	t.Cleanup(func() {
		cleanupContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := cleanup(cleanupContext); err != nil {
			t.Errorf("clean upload public integration database: %v", err)
		}
	})
	return ctx, pool
}

func seedUploadPublicIntegrationFixture(t *testing.T, ctx context.Context, pool *pgxpool.Pool) uploadPublicIntegrationFixture {
	t.Helper()
	fixture := uploadPublicIntegrationFixture{
		tenantID: uuid.NewString(), storeID: uuid.NewString(), outletID: uuid.NewString(), actorID: uuid.NewString(), requestID: uuid.NewString(),
		rejectedUploadID: uuid.NewString(), metadataUploadID: uuid.NewString(), cancelUploadID: uuid.NewString(), historicalUploadID: uuid.NewString(),
	}
	actorDigest := sha256.Sum256([]byte("v2-029-upload-public:" + fixture.actorID))
	if _, err := pool.Exec(ctx, `INSERT INTO auth_actor_identity (actor_id, kratos_identity_id_hash, actor_type, status, created_at, updated_at) VALUES ($1::uuid, $2::bytea, 'tenant_member', 'active', now(), now())`, fixture.actorID, actorDigest[:]); err != nil {
		t.Fatalf("insert public-boundary actor: %v", err)
	}
	withUploadPublicTenant(t, ctx, pool, fixture, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO store (tenant_id, store_id, name, status) VALUES ($1::uuid, $2::uuid, 'V2-029 public test store', 'active')`, fixture.tenantID, fixture.storeID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO outlet (tenant_id, store_id, outlet_id, name, status) VALUES ($1::uuid, $2::uuid, $3::uuid, 'V2-029 public test outlet', 'active')`, fixture.tenantID, fixture.storeID, fixture.outletID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO upload_guard_policy (tenant_id, store_id, outlet_id, guard_key, enabled, updated_by_actor_id) VALUES ($1::uuid, $2::uuid, $3::uuid, 'uploads.stock_sheet.enabled', true, $4::uuid)`, fixture.tenantID, fixture.storeID, fixture.outletID, fixture.actorID); err != nil {
			return err
		}
		for _, uploadID := range []string{fixture.metadataUploadID, fixture.cancelUploadID, fixture.historicalUploadID} {
			if _, err := tx.Exec(ctx, `
				INSERT INTO upload_object (tenant_id, store_id, outlet_id, upload_id, kind, state, original_filename, declared_content_type, storage_reference_envelope, uploaded_by_actor_id)
				VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, 'stock_sheet', 'requested', 'inventory.csv', 'text/csv', $5::bytea, $6::uuid)
			`, fixture.tenantID, fixture.storeID, fixture.outletID, uploadID, []byte("sealed:unused"), fixture.actorID); err != nil {
				return err
			}
		}
		checksum := sha256.Sum256([]byte("persisted rejected upload"))
		_, err := tx.Exec(ctx, `
			INSERT INTO upload_object (
			  tenant_id, store_id, outlet_id, upload_id, kind, state, original_filename, declared_content_type,
			  detected_content_type, final_size_bytes, content_sha256, storage_reference_envelope, scan_state,
			  processing_state, uploaded_by_actor_id, failure_code, finalized_at
			)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, 'stock_sheet', 'finalize_pending', 'rejected.csv', 'text/csv',
			        'text/csv', 25, $5::bytea, $6::bytea, 'not_required', 'not_started', $7::uuid,
			        'invalid_or_ambiguous_container', now())
		`, fixture.tenantID, fixture.storeID, fixture.outletID, fixture.rejectedUploadID, checksum[:], []byte("invalid-envelope-must-not-be-opened"), fixture.actorID)
		return err
	})
	return fixture
}

func testUploadPublicStoredResponseMismatch(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture uploadPublicIntegrationFixture) {
	t.Helper()
	store := idempotency.NewPostgresStore(pool)
	scope := "upload.public.mismatch." + uuid.NewString()
	key := "public-mismatch-" + uuid.NewString()
	canonical := []byte(`{"canonical":true}`)
	handler := idempotency.Middleware(uploadPublicStoredResponseMiddlewareConfig(pool, fixture, scope), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		completion, ok := idempotency.StoredResponseCompletionFromContext(r.Context(), http.StatusOK, canonical)
		if !ok {
			t.Fatal("missing stored-response identity")
		}
		err := coredb.WithTenant(r.Context(), pool, coredb.TenantContext{TenantID: fixture.tenantID, RequestID: fixture.requestID, ActorID: fixture.actorID}, func(ctx context.Context, tx coredb.Tx) error {
			if err := store.CompleteStoredResponseTx(ctx, tx, completion); err != nil {
				return err
			}
			return idempotency.PrepareStoredResponseCompletion(r.Context(), completion)
		})
		if err != nil {
			t.Fatalf("commit canonical mismatch artifact: %v", err)
		}
		if err := idempotency.CommitStoredResponseCompletion(r.Context()); err != nil {
			t.Fatalf("mark canonical mismatch artifact committed: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"different":true}`))
	}))
	first := performRawIdempotentPublicRequest(t, handler, key)
	if first.Code != http.StatusInternalServerError || bytes.Contains(first.Body.Bytes(), []byte("different")) {
		t.Fatalf("mismatched public response = %d/%s", first.Code, first.Body.String())
	}
	replay := performRawIdempotentPublicRequest(t, handler, key)
	if replay.Code != http.StatusOK || !bytes.Equal(replay.Body.Bytes(), canonical) || replay.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("canonical mismatch replay = %d headers=%v body=%s", replay.Code, replay.Header(), replay.Body.String())
	}
}

func testUploadPublicStoredResponseRollback(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture uploadPublicIntegrationFixture) {
	t.Helper()
	store := idempotency.NewPostgresStore(pool)
	scope := "upload.public.rollback." + uuid.NewString()
	key := "public-rollback-" + uuid.NewString()
	rolledBack := []byte(`{"must_not_escape":true}`)
	handler := idempotency.Middleware(uploadPublicStoredResponseMiddlewareConfig(pool, fixture, scope), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		completion, ok := idempotency.StoredResponseCompletionFromContext(r.Context(), http.StatusOK, rolledBack)
		if !ok {
			t.Fatal("missing stored-response identity")
		}
		err := coredb.WithTenant(r.Context(), pool, coredb.TenantContext{TenantID: fixture.tenantID, RequestID: fixture.requestID, ActorID: fixture.actorID}, func(ctx context.Context, tx coredb.Tx) error {
			if err := store.CompleteStoredResponseTx(ctx, tx, completion); err != nil {
				return err
			}
			if err := idempotency.PrepareStoredResponseCompletion(r.Context(), completion); err != nil {
				return err
			}
			return errors.New("injected transaction rollback")
		})
		if err == nil {
			t.Fatal("injected rollback unexpectedly committed")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(rolledBack)
	}))
	first := performRawIdempotentPublicRequest(t, handler, key)
	if first.Code != http.StatusInternalServerError || bytes.Contains(first.Body.Bytes(), []byte("must_not_escape")) {
		t.Fatalf("rolled-back public response = %d/%s", first.Code, first.Body.String())
	}
	retry := performRawIdempotentPublicRequest(t, handler, key)
	if retry.Code != http.StatusConflict || retry.Header().Get("Retry-After") != "1" || bytes.Contains(retry.Body.Bytes(), rolledBack) {
		t.Fatalf("rolled-back public retry = %d headers=%v body=%s", retry.Code, retry.Header(), retry.Body.String())
	}
	var state string
	var responseBytes []byte
	withUploadPublicTenant(t, ctx, pool, fixture, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `SELECT state, response_body_bytes FROM idempotency_record WHERE scope = $1 AND key = $2`, scope, key).Scan(&state, &responseBytes)
	})
	if state != idempotency.StateInProgress || responseBytes != nil {
		t.Fatalf("rolled-back durable record = %s/%q", state, responseBytes)
	}
}

func uploadPublicStoredResponseMiddlewareConfig(pool *pgxpool.Pool, fixture uploadPublicIntegrationFixture, scope string) idempotency.MiddlewareConfig {
	return idempotency.MiddlewareConfig{
		Store: idempotency.NewPostgresStore(pool), Scope: scope, OperationID: "uploadPublicStoredResponseProbe",
		TenantID: fixture.tenantID, ActorID: fixture.actorID, ActorType: "tenant_member", TTL: time.Hour,
		AuditWriter: audit.NewPostgresWriter(pool), ReplayHeaders: func(record idempotency.Record) http.Header {
			return http.Header{"Cache-Control": []string{"no-store"}, "Content-Type": []string{"application/json"}}
		},
	}
}

func performRawIdempotentPublicRequest(t *testing.T, handler http.Handler, key string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/v1/uploads/public-stored-response-probe", strings.NewReader(`{}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(api.RequestIDHeader, uuid.NewString())
	request.Header.Set(idempotency.Header, key)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func newUploadPublicIntegrationStorage(t *testing.T, ctx context.Context) uploads.UploadStorage {
	t.Helper()
	provider, err := providerfixture.LoadFromEnvironment()
	if err != nil {
		t.Fatal("provider fixture is required")
	}
	keyring, err := uploads.NewStorageReferenceKeyring(uploads.StorageReferenceKeyConfig{ID: "public-test", Material: bytes.Repeat([]byte{0x29}, 32)})
	if err != nil {
		t.Fatal(err)
	}
	storage, err := uploads.NewS3Storage(ctx, uploads.S3StorageConfig{
		Region: "us-east-1", Bucket: provider.Bucket, KMSKeyID: provider.KMSKeyID, RawPrefix: "raw", VariantPrefix: "variants",
		TransferTTL: 10 * time.Minute, Environment: api.EnvironmentLocal, Endpoint: provider.Endpoint, AddressingStyle: uploads.S3AddressingPath,
		TLSCAFile: provider.TLSCAFile,
	}, keyring)
	if err != nil {
		t.Fatalf("create public-boundary S3 adapter: %v", err)
	}
	return storage
}

func performUploadPublicIntegrationRequest(t *testing.T, handler http.Handler, fixture uploadPublicIntegrationFixture, method string, path string, key string) *httptest.ResponseRecorder {
	t.Helper()
	body := []byte(nil)
	if method == http.MethodPost {
		body = []byte(`{}`)
	}
	return performUploadPublicIntegrationJSONRequest(t, handler, fixture, method, path, key, body)
}

func performUploadPublicIntegrationJSONRequest(t *testing.T, handler http.Handler, fixture uploadPublicIntegrationFixture, method string, path string, key string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	request.Header.Set("Authorization", "Bearer public-upload-integration")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(api.RequestIDHeader, fixture.requestID)
	request.Header.Set("X-Zapna-Store-ID", fixture.storeID)
	request.Header.Set("X-Zapna-Outlet-ID", fixture.outletID)
	if key != "" {
		request.Header.Set(idempotency.Header, key)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func uploadPublicCreateBody(t *testing.T, filename string, contentType string, body []byte) []byte {
	t.Helper()
	digest := sha256.Sum256(body)
	encoded, err := json.Marshal(map[string]any{
		"original_filename": filename,
		"content_type":      contentType,
		"size_bytes":        len(body),
		"sha256":            hex.EncodeToString(digest[:]),
	})
	if err != nil {
		t.Fatalf("encode public upload create body: %v", err)
	}
	return encoded
}

func submitUploadPublicPresignedPost(t *testing.T, targetURL string, fields map[string]string, body []byte) int {
	t.Helper()
	var requestBody bytes.Buffer
	writer := multipart.NewWriter(&requestBody)
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatalf("write presigned field: %v", err)
		}
	}
	file, err := writer.CreateFormFile("file", "upload.bin")
	if err != nil {
		t.Fatalf("create presigned file field: %v", err)
	}
	if _, err := file.Write(body); err != nil {
		t.Fatalf("write presigned file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close presigned multipart body: %v", err)
	}
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, targetURL, &requestBody)
	if err != nil {
		t.Fatalf("create presigned request: %v", err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	provider, err := providerfixture.LoadFromEnvironment()
	if err != nil {
		t.Fatal("provider fixture is required")
	}
	response, err := provider.HTTPClient.Do(request)
	if err != nil {
		t.Fatalf("submit presigned request: %v", err)
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
	return response.StatusCode
}

func uploadPublicSafeXLSX(t *testing.T) []byte {
	t.Helper()
	workbook := excelize.NewFile()
	t.Cleanup(func() {
		if err := workbook.Close(); err != nil {
			t.Errorf("close XLSX fixture: %v", err)
		}
	})
	if err := workbook.SetCellValue("Sheet1", "A1", "opaque"); err != nil {
		t.Fatalf("write XLSX fixture: %v", err)
	}
	buffer, err := workbook.WriteToBuffer()
	if err != nil {
		t.Fatalf("encode XLSX fixture: %v", err)
	}
	return buffer.Bytes()
}

type uploadPublicCleanScanner struct{}

func (uploadPublicCleanScanner) Scan(_ context.Context, source io.Reader) (uploads.ScanResult, error) {
	if _, err := io.Copy(io.Discard, source); err != nil {
		return uploads.ScanResult{}, err
	}
	return uploads.ScanResult{
		Outcome:         uploads.ScannerClean,
		EngineVersion:   "integration",
		DatabaseVersion: "integration",
		SignatureAt:     time.Now().UTC(),
	}, nil
}

type uploadPublicUnexpectedParseRunStore struct{}

func (uploadPublicUnexpectedParseRunStore) WithParseRunTenant(
	context.Context,
	uploads.UploadRequestContext,
	func(context.Context, importparser.ParseRunStartTransaction) error,
) error {
	return errors.New("fresh produce must be rejected before V2-033 persistence")
}

func withUploadPublicTenant(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture uploadPublicIntegrationFixture, operation func(context.Context, coredb.Tx) error) {
	t.Helper()
	if err := coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: fixture.tenantID, RequestID: fixture.requestID, ActorID: fixture.actorID}, operation); err != nil {
		t.Fatalf("public-boundary tenant transaction: %v", err)
	}
}

func readUploadPublicRow(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture uploadPublicIntegrationFixture, uploadID string, state *string, failureCode *string, scanState *string) {
	t.Helper()
	withUploadPublicTenant(t, ctx, pool, fixture, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `SELECT state, COALESCE(failure_code, ''), scan_state FROM upload_object WHERE upload_id = $1::uuid`, uploadID).Scan(state, failureCode, scanState)
	})
}
