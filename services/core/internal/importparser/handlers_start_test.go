package importparser

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/uploads"
)

const (
	parseTestTenantID = "11111111-1111-4111-8111-111111111111"
	parseTestStoreID  = "22222222-2222-4222-8222-222222222222"
	parseTestOutletID = "33333333-3333-4333-8333-333333333333"
	parseTestUploadID = "44444444-4444-4444-8444-444444444444"
	parseTestRunID    = "55555555-5555-4555-8555-555555555555"
	parseTestActorID  = "66666666-6666-4666-8666-666666666666"
	parseTestRequest  = "77777777-7777-4777-8777-777777777777"
	parseTestSHA256   = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

type parseStartReadinessStub struct {
	readiness uploads.StockSheetReadiness
	err       error
	calls     int
	entered   chan struct{}
	release   chan struct{}
}

func (stub *parseStartReadinessStub) ReadyForParse(_ context.Context, _ uploads.UploadRequestContext, _ string) (uploads.StockSheetReadiness, error) {
	stub.calls++
	if stub.entered != nil {
		select {
		case stub.entered <- struct{}{}:
		default:
		}
	}
	if stub.release != nil {
		<-stub.release
	}
	return stub.readiness, stub.err
}

type parseStartStoreStub struct {
	guards            GuardSnapshot
	created           []ParseRunRecord
	jobs              []ParseRunJob
	audits            []audit.Entry
	completion        []idempotency.StoredResponseCompletion
	createdKind       ImportKind
	createdVersion    int64
	createdVersionSet bool
	createErr         error
	enqueueErr        error
	auditErr          error
	idem              idempotency.Store
}

type parseStartTxStub struct {
	store   *parseStartStoreStub
	created []ParseRunRecord
	jobs    []ParseRunJob
	audits  []audit.Entry
	done    []idempotency.StoredResponseCompletion
}

func (store *parseStartStoreStub) WithParseRunTenant(ctx context.Context, _ uploads.UploadRequestContext, fn func(context.Context, ParseRunStartTransaction) error) error {
	tx := &parseStartTxStub{store: store}
	if err := fn(ctx, tx); err != nil {
		return err
	}
	store.created = append(store.created, tx.created...)
	store.jobs = append(store.jobs, tx.jobs...)
	store.audits = append(store.audits, tx.audits...)
	store.completion = append(store.completion, tx.done...)
	return idempotency.CommitStoredResponseCompletion(ctx)
}

func (tx *parseStartTxStub) GuardSnapshot(context.Context, uploads.Scope) (GuardSnapshot, error) {
	return tx.store.guards, nil
}

func (tx *parseStartTxStub) CreateParseRun(_ context.Context, record ParseRunRecord) (ParseRunCreated, error) {
	if tx.store.createErr != nil {
		return ParseRunCreated{}, tx.store.createErr
	}
	tx.created = append(tx.created, record)
	if tx.store.createdKind != "" {
		version := tx.store.createdVersion
		if !tx.store.createdVersionSet {
			version = 1
		}
		return ParseRunCreated{ImportKind: tx.store.createdKind, Version: version}, nil
	}
	version := tx.store.createdVersion
	if !tx.store.createdVersionSet {
		version = 1
	}
	return ParseRunCreated{ImportKind: record.ImportKind, Version: version}, nil
}

func (tx *parseStartTxStub) EnqueueParseRun(_ context.Context, job ParseRunJob) error {
	if tx.store.enqueueErr != nil {
		return tx.store.enqueueErr
	}
	tx.jobs = append(tx.jobs, job)
	return nil
}

func (tx *parseStartTxStub) WriteAudit(_ context.Context, entry audit.Entry) error {
	if tx.store.auditErr != nil {
		return tx.store.auditErr
	}
	tx.audits = append(tx.audits, entry)
	return nil
}

func (tx *parseStartTxStub) CompleteStoredResponse(_ context.Context, completion idempotency.StoredResponseCompletion) error {
	tx.done = append(tx.done, completion)
	if tx.store.idem != nil {
		return tx.store.idem.Complete(context.Background(), completion.TenantID, completion.Scope, completion.Key, completion.ResponseStatus, completion.ResponseBody)
	}
	return nil
}

func TestParseRunStartCreatesOneOpaqueJobFromReadyUpload(t *testing.T) {
	readiness := &parseStartReadinessStub{readiness: readyCSVUpload()}
	store := &parseStartStoreStub{guards: enabledParseGuards()}
	starter := NewParseRunStarter(ParseRunStarterConfig{
		Readiness:     readiness,
		Store:         store,
		ParserVersion: "v2-033-test.1",
		NewParseRunID: func() string { return parseTestRunID },
		Now:           func() time.Time { return time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC) },
	})
	ctx := idempotency.ContextWithStoredResponseExecution(context.Background(), parseTestTenantID, ParseRunCreateIdempotencyScope, "parse-key")
	result, err := starter.Start(ctx, ParseRunStartCommand{
		Request: parseStartRequestContext(),
		Input:   ParseRunCreateInput{UploadID: parseTestUploadID, StoreID: parseTestStoreID, OutletID: parseTestOutletID},
	})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if result.ParseRunID != parseTestRunID || result.UploadID != parseTestUploadID || result.State != RunStateCreated ||
		result.SourceFormat != SourceFormatCSV || result.ImportKind != ImportKindStockSheet {
		t.Fatalf("result = %#v", result)
	}
	if result.Version != 1 || !bytes.Contains(result.responseBody, []byte(`"version":1`)) {
		t.Fatalf("persisted version = %d/body=%s", result.Version, result.responseBody)
	}
	if readiness.calls != 1 || len(store.created) != 1 || len(store.jobs) != 1 || len(store.audits) != 1 || len(store.completion) != 1 {
		t.Fatalf("side effects readiness/create/job/audit/completion = %d/%d/%d/%d/%d", readiness.calls, len(store.created), len(store.jobs), len(store.audits), len(store.completion))
	}
	job := store.jobs[0]
	if job.ParseRunID != parseTestRunID || job.RequestRef == "" || job.IdempotencyRef == "" {
		t.Fatalf("job = %#v", job)
	}
	if store.created[0].UploadSHA256 != parseTestSHA256 || store.created[0].ParserVersion != "v2-033-test.1" ||
		store.created[0].ImportKind != ImportKindStockSheet {
		t.Fatalf("created = %#v", store.created[0])
	}
	if store.audits[0].Action != ParseRunCreatedAuditEvent || store.audits[0].TargetID != parseTestRunID {
		t.Fatalf("audit = %#v", store.audits[0])
	}
	if _, ok := idempotency.CommittedStoredResponseFromContext(ctx); !ok {
		t.Fatal("stored response was not committed with the transaction")
	}
}

func TestParseRunStartPublishesPersistedVersionAndRejectsInvalidVersion(t *testing.T) {
	for _, test := range []struct {
		name    string
		version int64
		wantErr bool
	}{
		{name: "positive version", version: 7},
		{name: "zero version", version: 0, wantErr: true},
		{name: "negative version", version: -1, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := &parseStartStoreStub{guards: enabledParseGuards(), createdKind: ImportKindStockSheet, createdVersion: test.version, createdVersionSet: true}
			result, err := testParseRunStarter(&parseStartReadinessStub{readiness: readyCSVUpload()}, store).Start(
				idempotency.ContextWithStoredResponseExecution(context.Background(), parseTestTenantID, ParseRunCreateIdempotencyScope, "version-key"),
				ParseRunStartCommand{Request: parseStartRequestContext(), Input: ParseRunCreateInput{UploadID: parseTestUploadID, StoreID: parseTestStoreID, OutletID: parseTestOutletID}},
			)
			if test.wantErr {
				if !errors.Is(err, ErrParseRunDependency) {
					t.Fatalf("error = %v, want dependency failure", err)
				}
				if len(store.jobs)+len(store.audits)+len(store.completion) != 0 {
					t.Fatalf("invalid persisted version committed side effects: %#v", store)
				}
				return
			}
			if err != nil || result.Version != uint64(test.version) || !bytes.Contains(result.responseBody, []byte(`"version":7`)) {
				t.Fatalf("result=%#v body=%s err=%v", result, result.responseBody, err)
			}
		})
	}
}

func TestParseRunStartUsesOnlyV2029ReadinessImportKind(t *testing.T) {
	for _, test := range []struct {
		name       string
		uploadKind uploads.UploadKind
		wantKind   ImportKind
	}{
		{name: "stock", uploadKind: uploads.KindStockSheet, wantKind: ImportKindStockSheet},
		{name: "fresh produce", uploadKind: uploads.KindFreshProduceSheet, wantKind: ImportKindFreshProduceSheet},
	} {
		t.Run(test.name, func(t *testing.T) {
			readiness := withReadiness(readyCSVUpload(), func(value *uploads.StockSheetReadiness) {
				value.Kind = test.uploadKind
			})
			store := &parseStartStoreStub{guards: enabledParseGuards()}
			result, err := testParseRunStarter(&parseStartReadinessStub{readiness: readiness}, store).Start(
				idempotency.ContextWithStoredResponseExecution(
					context.Background(), parseTestTenantID, ParseRunCreateIdempotencyScope, "kind-authority",
				),
				ParseRunStartCommand{
					Request: parseStartRequestContext(),
					Input: ParseRunCreateInput{
						UploadID: parseTestUploadID, StoreID: parseTestStoreID, OutletID: parseTestOutletID,
					},
				},
			)
			if err != nil {
				t.Fatalf("Start: %v", err)
			}
			if result.ImportKind != test.wantKind || len(store.created) != 1 || store.created[0].ImportKind != test.wantKind {
				t.Fatalf("result/record = %#v/%#v, want %s", result, store.created, test.wantKind)
			}
			if got := store.audits[0].SafeNew["import_kind"]; got != string(test.wantKind) {
				t.Fatalf("audit import_kind = %#v, want %s", got, test.wantKind)
			}
			if store.jobs[0] != (ParseRunJob{
				ParseRunID: parseTestRunID,
				RequestRef: store.jobs[0].RequestRef, IdempotencyRef: store.jobs[0].IdempotencyRef,
			}) {
				t.Fatalf("job gained source authority: %#v", store.jobs[0])
			}
		})
	}
}

func TestParseRunStartRejectsDatabaseKindMismatchBeforeSideEffects(t *testing.T) {
	store := &parseStartStoreStub{guards: enabledParseGuards(), createdKind: ImportKindFreshProduceSheet}
	_, err := testParseRunStarter(&parseStartReadinessStub{readiness: readyCSVUpload()}, store).Start(
		idempotency.ContextWithStoredResponseExecution(
			context.Background(), parseTestTenantID, ParseRunCreateIdempotencyScope, "kind-mismatch",
		),
		ParseRunStartCommand{
			Request: parseStartRequestContext(),
			Input: ParseRunCreateInput{
				UploadID: parseTestUploadID, StoreID: parseTestStoreID, OutletID: parseTestOutletID,
			},
		},
	)
	if !errors.Is(err, ErrParseRunDependency) {
		t.Fatalf("Start error = %v, want ErrParseRunDependency", err)
	}
	if len(store.created)+len(store.jobs)+len(store.audits)+len(store.completion) != 0 {
		t.Fatalf("kind mismatch committed side effects: %#v", store)
	}
}

func TestParseRunCreateRejectsClientImportKind(t *testing.T) {
	handler, store := parseRunIdempotencyHarness(t, &parseStartReadinessStub{readiness: readyCSVUpload()})
	body := []byte(`{"upload_id":"` + parseTestUploadID + `","store_id":"` + parseTestStoreID +
		`","outlet_id":"` + parseTestOutletID + `","import_kind":"fresh_produce_sheet"}`)
	response := serveParseRunRequest(handler, "client-kind", body)
	if response.Code != http.StatusBadRequest ||
		!bytes.Contains(response.Body.Bytes(), []byte(`"code":"request.validation_failed"`)) {
		t.Fatalf("response = %d %s", response.Code, response.Body.String())
	}
	if len(store.created)+len(store.jobs)+len(store.audits)+len(store.completion) != 0 {
		t.Fatalf("client kind committed side effects: %#v", store)
	}
}

func TestParseRunStartStoreUsesPlan24V2Creation(t *testing.T) {
	source, err := os.ReadFile("enqueue.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	if !strings.Contains(text, "transaction.queries.CreateImportParseRunV2(") {
		t.Fatal("parse start does not use the Plan 24 v2 create projection")
	}
	if strings.Contains(text, "transaction.queries.CreateImportParseRun(") {
		t.Fatal("parse start still has a production v1 create caller")
	}
}

func TestParseRunStartRejectsInvalidReadinessBeforeSideEffects(t *testing.T) {
	tests := []struct {
		name        string
		readiness   uploads.StockSheetReadiness
		readErr     error
		wantProblem ProblemCode
	}{
		{name: "pending", readErr: uploads.ProblemScanPending, wantProblem: ProblemUploadNotReady},
		{name: "quarantined", readErr: uploads.ProblemQuarantined, wantProblem: ProblemUploadNotReady},
		{name: "deleted", readErr: uploads.ProblemDeleted, wantProblem: ProblemUploadNotReady},
		{name: "wrong kind", readiness: withReadiness(readyCSVUpload(), func(r *uploads.StockSheetReadiness) { r.Kind = uploads.KindProductImage }), wantProblem: ProblemUploadNotReady},
		{name: "unknown kind", readiness: withReadiness(readyCSVUpload(), func(r *uploads.StockSheetReadiness) { r.Kind = uploads.UploadKind("unknown") }), wantProblem: ProblemUploadNotReady},
		{name: "wrong scope", readiness: withReadiness(readyCSVUpload(), func(r *uploads.StockSheetReadiness) { r.Scope.OutletID = "88888888-8888-4888-8888-888888888888" }), wantProblem: ProblemWrongStoreOrOutlet},
		{name: "unsupported type", readiness: withReadiness(readyCSVUpload(), func(r *uploads.StockSheetReadiness) { r.DetectedContentType = "application/pdf" }), wantProblem: ProblemUnsupportedFileType},
		{name: "oversize", readiness: withReadiness(readyCSVUpload(), func(r *uploads.StockSheetReadiness) { r.FinalSizeBytes = DefaultParserLimits().MaxFileBytes + 1 }), wantProblem: ProblemFileTooLarge},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := &parseStartStoreStub{guards: enabledParseGuards()}
			starter := testParseRunStarter(&parseStartReadinessStub{readiness: test.readiness, err: test.readErr}, store)
			_, err := starter.Start(context.Background(), ParseRunStartCommand{Request: parseStartRequestContext(), Input: ParseRunCreateInput{
				UploadID: parseTestUploadID, StoreID: parseTestStoreID, OutletID: parseTestOutletID,
			}})
			if !IsProblem(err, test.wantProblem) {
				t.Fatalf("Start error = %v, want %s", err, test.wantProblem)
			}
			if len(store.created)+len(store.jobs)+len(store.audits) != 0 {
				t.Fatalf("invalid readiness committed side effects: %#v", store)
			}
		})
	}
}

func TestParseRunStartHidesUploadNotFoundAsWrongStoreOrOutlet(t *testing.T) {
	store := &parseStartStoreStub{guards: enabledParseGuards()}
	starter := testParseRunStarter(&parseStartReadinessStub{err: uploads.ErrUploadNotFound}, store)
	_, err := starter.Start(context.Background(), ParseRunStartCommand{
		Request: parseStartRequestContext(),
		Input:   ParseRunCreateInput{UploadID: parseTestUploadID, StoreID: parseTestStoreID, OutletID: parseTestOutletID},
	})
	if !IsProblem(err, ProblemWrongStoreOrOutlet) {
		t.Fatalf("Start error = %v, want existence-hiding %s", err, ProblemWrongStoreOrOutlet)
	}
	if len(store.created)+len(store.jobs)+len(store.audits) != 0 {
		t.Fatalf("not-found readiness committed side effects: %#v", store)
	}
	handler, _ := parseRunIdempotencyHarness(t, &parseStartReadinessStub{err: uploads.ErrUploadNotFound})
	response := serveParseRunRequest(handler, "not-found-hidden", parseRunRequestBody(parseTestUploadID))
	if response.Code != http.StatusNotFound || !bytes.Contains(response.Body.Bytes(), []byte(`"code":"import_parser.wrong_store_or_outlet"`)) {
		t.Fatalf("response = %d %s, want existence-hiding 404", response.Code, response.Body.String())
	}
}

func TestParseRunStartRejectsMalformedClientIDsAsValidation(t *testing.T) {
	starter := testParseRunStarter(&parseStartReadinessStub{readiness: readyCSVUpload()}, &parseStartStoreStub{guards: enabledParseGuards()})
	for _, test := range []struct {
		name   string
		mutate func(*ParseRunCreateInput)
	}{
		{name: "missing upload", mutate: func(input *ParseRunCreateInput) { input.UploadID = "" }},
		{name: "malformed upload", mutate: func(input *ParseRunCreateInput) { input.UploadID = "not-a-uuid" }},
		{name: "missing store", mutate: func(input *ParseRunCreateInput) { input.StoreID = "" }},
		{name: "malformed store", mutate: func(input *ParseRunCreateInput) { input.StoreID = "not-a-uuid" }},
		{name: "missing outlet", mutate: func(input *ParseRunCreateInput) { input.OutletID = "" }},
		{name: "malformed outlet", mutate: func(input *ParseRunCreateInput) { input.OutletID = "not-a-uuid" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := ParseRunCreateInput{UploadID: parseTestUploadID, StoreID: parseTestStoreID, OutletID: parseTestOutletID}
			test.mutate(&input)
			command := ParseRunStartCommand{Request: parseStartRequestContext(), Input: input}
			if _, err := starter.Start(context.Background(), command); !errors.Is(err, ErrParseRunRequestValidation) {
				t.Fatalf("Start error = %v, want ErrParseRunRequestValidation", err)
			}
		})
	}

	handler, _ := parseRunIdempotencyHarness(t, &parseStartReadinessStub{readiness: readyCSVUpload()})
	response := serveParseRunRequest(handler, "malformed-client-id", parseRunRequestBody("not-a-uuid"))
	if response.Code != http.StatusBadRequest || !bytes.Contains(response.Body.Bytes(), []byte(`"code":"request.validation_failed"`)) {
		t.Fatalf("response = %d %s, want registered client validation problem", response.Code, response.Body.String())
	}
}

func TestParseRunStartGuardsAndFailuresRollbackCreate(t *testing.T) {
	tests := []struct {
		name     string
		guards   GuardSnapshot
		storeMut func(*parseStartStoreStub)
	}{
		{name: "parser disabled", guards: GuardSnapshot{}},
		{name: "emergency stop", guards: GuardSnapshot{GuardParserEnabled: true, GuardEmergencyStop: true}},
		{name: "enqueue failure", guards: enabledParseGuards(), storeMut: func(store *parseStartStoreStub) { store.enqueueErr = errors.New("queue unavailable") }},
		{name: "audit failure", guards: enabledParseGuards(), storeMut: func(store *parseStartStoreStub) { store.auditErr = errors.New("audit unavailable") }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := &parseStartStoreStub{guards: test.guards}
			if test.storeMut != nil {
				test.storeMut(store)
			}
			starter := testParseRunStarter(&parseStartReadinessStub{readiness: readyCSVUpload()}, store)
			_, err := starter.Start(context.Background(), ParseRunStartCommand{Request: parseStartRequestContext(), Input: ParseRunCreateInput{
				UploadID: parseTestUploadID, StoreID: parseTestStoreID, OutletID: parseTestOutletID,
			}})
			if err == nil {
				t.Fatal("Start returned nil error")
			}
			if len(store.created)+len(store.jobs)+len(store.audits) != 0 {
				t.Fatalf("failed transaction committed side effects: %#v", store)
			}
		})
	}
}

func TestParseRunCreateReplayExact(t *testing.T) {
	handler, store := parseRunIdempotencyHarness(t, &parseStartReadinessStub{readiness: readyCSVUpload()})
	first := serveParseRunRequest(handler, "parse-replay-key", parseRunRequestBody(parseTestUploadID))
	second := serveParseRunRequest(handler, "parse-replay-key", parseRunRequestBody(parseTestUploadID))
	if first.Code != http.StatusCreated || second.Code != http.StatusCreated {
		t.Fatalf("statuses = %d/%d: %s / %s", first.Code, second.Code, first.Body.String(), second.Body.String())
	}
	if !bytes.Equal(first.Body.Bytes(), second.Body.Bytes()) {
		t.Fatalf("replay body differs:\nfirst=%q\nsecond=%q", first.Body.Bytes(), second.Body.Bytes())
	}
	if second.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("replay header = %#v", second.Header())
	}
	if len(store.created) != 1 || len(store.jobs) != 1 || len(store.audits) != 1 {
		t.Fatalf("replay side effects create/job/audit = %d/%d/%d", len(store.created), len(store.jobs), len(store.audits))
	}
}

func TestParseRunCreateConflictDifferentRequest(t *testing.T) {
	handler, store := parseRunIdempotencyHarness(t, &parseStartReadinessStub{readiness: readyCSVUpload()})
	first := serveParseRunRequest(handler, "parse-conflict-key", parseRunRequestBody(parseTestUploadID))
	conflict := serveParseRunRequest(handler, "parse-conflict-key", parseRunRequestBody("88888888-8888-4888-8888-888888888888"))
	if first.Code != http.StatusCreated || conflict.Code != http.StatusConflict {
		t.Fatalf("statuses = %d/%d: %s / %s", first.Code, conflict.Code, first.Body.String(), conflict.Body.String())
	}
	if !bytes.Contains(conflict.Body.Bytes(), []byte(`"code":"idempotency.key_reuse"`)) {
		t.Fatalf("conflict body = %s", conflict.Body.String())
	}
	if len(store.created) != 1 || len(store.jobs) != 1 {
		t.Fatalf("conflict side effects create/job = %d/%d", len(store.created), len(store.jobs))
	}
}

func TestParseRunCreateConcurrentDuplicate(t *testing.T) {
	readiness := &parseStartReadinessStub{readiness: readyCSVUpload(), entered: make(chan struct{}, 1), release: make(chan struct{})}
	handler, store := parseRunIdempotencyHarness(t, readiness)
	const requests = 8
	responses := make(chan *httptest.ResponseRecorder, requests)
	var wait sync.WaitGroup
	for index := 0; index < requests; index++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			responses <- serveParseRunRequest(handler, "parse-concurrent-key", parseRunRequestBody(parseTestUploadID))
		}()
	}
	<-readiness.entered
	close(readiness.release)
	wait.Wait()
	close(responses)
	createdResponses := 0
	for response := range responses {
		if response.Code == http.StatusCreated {
			createdResponses++
			continue
		}
		if response.Code != http.StatusConflict {
			t.Fatalf("concurrent status = %d: %s", response.Code, response.Body.String())
		}
	}
	if createdResponses < 1 || len(store.created) != 1 || len(store.jobs) != 1 || len(store.audits) != 1 {
		t.Fatalf("created responses/create/job/audit = %d/%d/%d/%d", createdResponses, len(store.created), len(store.jobs), len(store.audits))
	}
}

func parseRunIdempotencyHarness(t *testing.T, readiness *parseStartReadinessStub) (http.Handler, *parseStartStoreStub) {
	t.Helper()
	idem := idempotency.NewMemoryStore()
	store := &parseStartStoreStub{guards: enabledParseGuards(), idem: idem}
	starter := testParseRunStarter(readiness, store)
	handlers := NewParseRunHTTPHandlers(ParseRunHTTPHandlerConfig{
		Starter:        starter,
		ResolveRequest: func(*http.Request) (uploads.UploadRequestContext, error) { return parseStartRequestContext(), nil },
	})
	return idempotency.Middleware(idempotency.MiddlewareConfig{
		Store: idem, Scope: ParseRunCreateIdempotencyScope, OperationID: parseRunCreateOperationID,
		Identity: func(*http.Request) idempotency.Identity {
			return idempotency.Identity{TenantID: parseTestTenantID, ActorID: parseTestActorID, ActorType: "tenant_operator"}
		},
		TTL: time.Hour, AuditWriter: &audit.MemoryWriter{},
	}, http.HandlerFunc(handlers.Create)), store
}

func serveParseRunRequest(handler http.Handler, key string, body []byte) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/v1/imports/parse-runs", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Request-ID", parseTestRequest)
	request.Header.Set(idempotency.Header, key)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func parseRunRequestBody(uploadID string) []byte {
	return []byte(`{"upload_id":"` + uploadID + `","store_id":"` + parseTestStoreID + `","outlet_id":"` + parseTestOutletID + `"}`)
}

func testParseRunStarter(readiness UploadReadinessReader, store ParseRunStartStore) *ParseRunStarter {
	return NewParseRunStarter(ParseRunStarterConfig{
		Readiness: readiness, Store: store, ParserVersion: "v2-033-test.1",
		NewParseRunID: func() string { return parseTestRunID },
		Now:           func() time.Time { return time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC) },
	})
}

func parseStartRequestContext() uploads.UploadRequestContext {
	return uploads.UploadRequestContext{
		Scope:     uploads.Scope{TenantID: parseTestTenantID, StoreID: parseTestStoreID, OutletID: parseTestOutletID},
		ActorType: "tenant_operator", ActorID: parseTestActorID, RequestID: parseTestRequest,
	}
}

func readyCSVUpload() uploads.StockSheetReadiness {
	return uploads.StockSheetReadiness{
		Scope:    uploads.Scope{TenantID: parseTestTenantID, StoreID: parseTestStoreID, OutletID: parseTestOutletID},
		UploadID: parseTestUploadID, Kind: uploads.KindStockSheet, State: uploads.StateReady,
		DetectedContentType: "text/csv", FinalSizeBytes: 128, ContentSHA256: parseTestSHA256,
		ReadyAt: time.Date(2026, 7, 16, 11, 0, 0, 0, time.UTC),
	}
}

func enabledParseGuards() GuardSnapshot {
	return GuardSnapshot{GuardParserEnabled: true, GuardEmergencyStop: false}
}

func withReadiness(readiness uploads.StockSheetReadiness, mutate func(*uploads.StockSheetReadiness)) uploads.StockSheetReadiness {
	mutate(&readiness)
	return readiness
}
