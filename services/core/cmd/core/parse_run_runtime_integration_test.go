//go:build integration

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/importparser"
	"github.com/zapna/core/internal/testsupport/integrationdb"
	"github.com/zapna/core/internal/uploads"
)

func TestProductionImportParseWorkerRuntimeBuildsSharedClientAndStopsBeforeClose(t *testing.T) {
	ctx := context.Background()
	migrationDir, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatalf("resolve migration directory: %v", err)
	}
	pool, cleanup, err := integrationdb.OpenMigratedHead(ctx, migrationDir, "parse-runtime")
	if err != nil {
		t.Fatalf("allocate parse runtime database: %v", err)
	}
	closed := false
	t.Cleanup(func() {
		if !closed {
			pool.Close()
		}
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean parse runtime database: %v", err)
		}
	})
	uploadStore := uploads.NewPostgresUploadStore(pool)
	runtime := productionUploadRuntime{
		pool: pool, readiness: uploads.NewUploadReadinessService(uploadStore, time.Now),
		parseRunSource: uploads.NewReadyStockSheetSourceService(uploadStore, nil, time.Now),
	}
	if err := runtime.ConfigureParseRun(ctx, "v2-033-runtime.1"); err != nil {
		t.Fatalf("configure shared parse runtime: %v", err)
	}
	if runtime.parseRunRuntime == nil || runtime.parseRunStarter == nil {
		t.Fatalf("shared runtime/starter = %#v / %#v", runtime.parseRunRuntime, runtime.parseRunStarter)
	}
	stop, err := runtime.StartParseRunWorker(ctx)
	if err != nil {
		t.Fatalf("start parse worker: %v", err)
	}
	closeParseRunBeforeSharedDependencies(stop, func() {
		pool.Close()
		closed = true
	})()
	if !closed {
		t.Fatal("shared pool was not closed after the River worker stopped")
	}
}

func TestProductionImportParseRuntimePropagatesImportKindThroughSharedV2029Authority(t *testing.T) {
	ctx := context.Background()
	migrationDir, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	pool, cleanup, err := integrationdb.OpenMigratedHead(ctx, migrationDir, "parse-runtime-kind")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean parse runtime kind database: %v", err)
		}
	})
	store := uploads.NewPostgresUploadStore(pool)
	readiness := uploads.NewUploadReadinessService(store, time.Now)
	source := uploads.NewReadyStockSheetSourceService(store, nil, time.Now)
	runtime := productionUploadRuntime{pool: pool, readiness: readiness, parseRunSource: source}
	if err := runtime.ConfigureParseRun(ctx, "v2-033-runtime-kind.1"); err != nil {
		t.Fatal(err)
	}
	if runtime.readiness != readiness || runtime.parseRunSource != source || runtime.parseRunRuntime == nil || runtime.parseRunStarter == nil {
		t.Fatal("production runtime replaced a V2-029 authority or River singleton")
	}

	scope, actorID, uploadIDs := seedProductionParseRuntimeKinds(t, ctx, pool)
	request := uploads.UploadRequestContext{
		Scope: scope, ActorType: "tenant_member", ActorID: actorID, RequestID: uuid.NewString(),
	}
	inputs := map[uploads.UploadKind][]byte{
		uploads.KindStockSheet:        []byte("ItemDesc,Rate,Bal\nTea,10,4\n"),
		uploads.KindFreshProduceSheet: []byte("ItemDesc,Rate,Bal\nTomato,20,4.100\n"),
	}
	for uploadKind, body := range inputs {
		candidate, err := readiness.ReadyForParse(ctx, request, uploadIDs[uploadKind])
		if err != nil {
			t.Fatalf("readiness %q: %v", uploadKind, err)
		}
		kind := importparser.ImportKind(candidate.Kind)
		identity, err := importparser.NewKindParserIdentity("v2-033-runtime-kind.1", importparser.HeaderDictionaryVersionV1, kind)
		if err != nil {
			t.Fatalf("identity %q: %v", kind, err)
		}
		consumer := &runtimeParsedRowConsumer{}
		result, err := importparser.ParseCSVWithKind(ctx, importparser.CSVInput{Reader: bytes.NewReader(body), SizeBytes: int64(len(body))}, kind, importparser.CSVParseOptions{
			Identity: identity, Consumer: consumer,
		})
		if err != nil || result.RowCountTotal != 1 || len(consumer.rows) != 1 {
			t.Fatalf("kind-aware parse %q = %#v rows=%d err=%v", kind, result, len(consumer.rows), err)
		}
		if uploadKind == uploads.KindStockSheet && consumer.rows[0].RowState != importparser.RowStateStaged {
			t.Fatalf("stock row state = %q", consumer.rows[0].RowState)
		}
		if uploadKind == uploads.KindFreshProduceSheet && consumer.rows[0].RowState != importparser.RowStateParserError {
			t.Fatalf("fresh row state = %q", consumer.rows[0].RowState)
		}
	}
	stockIdentity, err := importparser.NewKindParserIdentity("v2-033-runtime-kind.1", importparser.HeaderDictionaryVersionV1, importparser.ImportKindStockSheet)
	if err != nil {
		t.Fatal(err)
	}
	freshBody := inputs[uploads.KindFreshProduceSheet]
	if _, err := importparser.ParseCSVWithKind(ctx, importparser.CSVInput{Reader: bytes.NewReader(freshBody), SizeBytes: int64(len(freshBody))}, importparser.ImportKindFreshProduceSheet, importparser.CSVParseOptions{
		Identity: stockIdentity, Consumer: &runtimeParsedRowConsumer{},
	}); err == nil {
		t.Fatal("cross-kind parser identity was accepted")
	}
}

func seedProductionParseRuntimeKinds(t *testing.T, ctx context.Context, pool *pgxpool.Pool) (uploads.Scope, string, map[uploads.UploadKind]string) {
	t.Helper()
	scope := uploads.Scope{TenantID: uuid.NewString(), StoreID: uuid.NewString(), OutletID: uuid.NewString()}
	actorID := uuid.NewString()
	actorDigest := sha256.Sum256([]byte("parse-runtime-actor:" + actorID))
	if _, err := pool.Exec(ctx, `INSERT INTO auth_actor_identity (actor_id, kratos_identity_id_hash, actor_type, status, created_at, updated_at) VALUES ($1::uuid, $2::bytea, 'tenant_member', 'active', now(), now())`, actorID, actorDigest[:]); err != nil {
		t.Fatal(err)
	}
	uploadIDs := map[uploads.UploadKind]string{
		uploads.KindStockSheet: uuid.NewString(), uploads.KindFreshProduceSheet: uuid.NewString(),
	}
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: scope.TenantID, RequestID: uuid.NewString(), ActorID: actorID}, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO store (tenant_id, store_id, name, status) VALUES ($1::uuid, $2::uuid, 'runtime store', 'active')`, scope.TenantID, scope.StoreID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO outlet (tenant_id, store_id, outlet_id, name, status) VALUES ($1::uuid, $2::uuid, $3::uuid, 'runtime outlet', 'active')`, scope.TenantID, scope.StoreID, scope.OutletID); err != nil {
			return err
		}
		for kind, uploadID := range uploadIDs {
			body := []byte("ItemDesc,Rate,Bal\nTea,10,4\n")
			digest := sha256.Sum256(body)
			if _, err := tx.Exec(ctx, `
				INSERT INTO upload_object (
					tenant_id, store_id, outlet_id, upload_id, kind, state, original_filename,
					declared_content_type, detected_content_type, final_size_bytes, content_sha256,
					storage_reference_envelope, scan_state, processing_state, uploaded_by_actor_id, finalized_at, ready_at
				) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5, 'ready', 'runtime.csv',
					'text/csv', 'text/csv', $6, $7::bytea, $8::bytea, 'clean', 'complete', $9::uuid, now(), now())
			`, scope.TenantID, scope.StoreID, scope.OutletID, uploadID, string(kind), len(body), digest[:], []byte("sealed:test-only"), actorID); err != nil {
				return fmt.Errorf("insert %s upload: %w", kind, err)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return scope, actorID, uploadIDs
}

type runtimeParsedRowConsumer struct{ rows []importparser.ParsedRow }

func (consumer *runtimeParsedRowConsumer) Consume(_ context.Context, row importparser.ParsedRow) error {
	consumer.rows = append(consumer.rows, row)
	return nil
}
func (*runtimeParsedRowConsumer) Commit(context.Context) error { return nil }
func (*runtimeParsedRowConsumer) Abort(context.Context, error) {}
