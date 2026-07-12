package uploads

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
)

func TestUploadCreateHandlerReturnsOnlyImmediateEphemeralTargetAndRefreshesReplay(t *testing.T) {
	transactions := newMemoryUploadTransactions(healthyCreateGuards())
	storage := &recordingUploadStorage{}
	creator := newUploadServiceForTest(t, transactions, storage)
	handlers := NewHTTPHandlers(HTTPHandlerConfig{Creator: creator, ResolveRequest: fixedUploadRequestResolver})
	router := chi.NewRouter()
	router.Post("/v1/uploads/stock-sheets", handlers.CreateStockSheet)
	body := `{"original_filename":"stock.csv","content_type":"text/csv","size_bytes":17,"sha256":"` + strings.Repeat("a", 64) + `"}`

	first := performUploadRequest(router, http.MethodPost, "/v1/uploads/stock-sheets", body, true)
	second := performUploadRequest(router, http.MethodPost, "/v1/uploads/stock-sheets", body, true)
	if first.Code != http.StatusCreated || second.Code != http.StatusCreated {
		t.Fatalf("statuses = %d, %d; bodies=%s / %s", first.Code, second.Code, first.Body, second.Body)
	}
	if first.Header().Get("Cache-Control") != "no-store" || second.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("headers first=%v second=%v", first.Header(), second.Header())
	}
	var firstBody, secondBody map[string]any
	if err := json.Unmarshal(first.Body.Bytes(), &firstBody); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(second.Body.Bytes(), &secondBody); err != nil {
		t.Fatal(err)
	}
	firstData := firstBody["data"].(map[string]any)
	secondData := secondBody["data"].(map[string]any)
	if firstData["upload_id"] != secondData["upload_id"] {
		t.Fatalf("upload IDs differ: %#v / %#v", firstData, secondData)
	}
	firstTransfer := firstData["transfer"].(map[string]any)
	secondTransfer := secondData["transfer"].(map[string]any)
	if firstTransfer["url"] == secondTransfer["url"] {
		t.Fatalf("replay reused transfer: %#v / %#v", firstTransfer, secondTransfer)
	}
	for _, response := range []string{first.Body.String(), second.Body.String()} {
		for _, forbidden := range []string{"sealed-pending", "storage_reference", "bucket", "object_key"} {
			if strings.Contains(response, forbidden) {
				t.Fatalf("response leaked %q: %s", forbidden, response)
			}
		}
	}
}

func TestUploadCreateHandlerRejectsMissingKeyAndLargeOrUnknownJSON(t *testing.T) {
	handlers := NewHTTPHandlers(HTTPHandlerConfig{Creator: newUploadServiceForTest(t, newMemoryUploadTransactions(healthyCreateGuards()), &recordingUploadStorage{}), ResolveRequest: fixedUploadRequestResolver})
	router := chi.NewRouter()
	router.Post("/v1/uploads/stock-sheets", handlers.CreateStockSheet)
	validBody := `{"original_filename":"stock.csv","content_type":"text/csv","size_bytes":17,"sha256":"` + strings.Repeat("a", 64) + `"}`

	missing := performUploadRequest(router, http.MethodPost, "/v1/uploads/stock-sheets", validBody, false)
	unknown := performUploadRequest(router, http.MethodPost, "/v1/uploads/stock-sheets", strings.TrimSuffix(validBody, "}")+`,"raw_file":"opaque"}`, true)
	large := performUploadRequest(router, http.MethodPost, "/v1/uploads/stock-sheets", `{"raw":"`+strings.Repeat("x", int(uploadJSONBodyLimit))+`"}`, true)
	if missing.Code != http.StatusBadRequest || unknown.Code != http.StatusBadRequest || large.Code != http.StatusBadRequest {
		t.Fatalf("statuses missing=%d unknown=%d large=%d", missing.Code, unknown.Code, large.Code)
	}
}

func TestUploadCancelHandlerRejectsSupportCaseTransport(t *testing.T) {
	store := &memoryAccessStore{record: finalizeRequestedRecord()}
	handlers := NewHTTPHandlers(HTTPHandlerConfig{
		Access: NewUploadAccessService(store, time.Now), ResolveRequest: fixedUploadRequestResolver,
	})
	router := chi.NewRouter()
	router.Post("/v1/uploads/{upload_id}/cancel", handlers.Cancel)
	request := httptest.NewRequest(http.MethodPost, "/v1/uploads/"+store.record.UploadID+"/cancel", bytes.NewBufferString(`{}`))
	request.Header.Set("X-Zapna-Support-Case-ID", "00000000-0000-4000-8000-000000000088")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNotFound || store.record.State != StateRequested {
		t.Fatalf("status=%d body=%s state=%s", recorder.Code, recorder.Body, store.record.State)
	}
}

func TestUploadFinalizeMetadataAndCancelHandlersReturnOnlySafeBoundedContracts(t *testing.T) {
	requestID := validFinalizeCommand().Request.RequestID

	finalizeStore := newMemoryFinalizationStore(finalizeRequestedRecord(), healthyCreateGuards())
	finalizeHandlers := NewHTTPHandlers(HTTPHandlerConfig{
		Finalizer:      newUploadFinalizerForTest(finalizeStore, newFinalizerStorage([]byte("sku,qty\nopaque,1\n"))),
		ResolveRequest: fixedUploadRequestResolver,
	})
	finalizeRouter := chi.NewRouter()
	finalizeRouter.Post("/v1/uploads/{upload_id}/finalize", finalizeHandlers.Finalize)
	finalize := performUploadRequest(finalizeRouter, http.MethodPost, "/v1/uploads/"+finalizeStore.record.UploadID+"/finalize", `{}`, false)
	assertUploadHandlerEnvelope(t, finalize, http.StatusOK, requestID, StateScanQueued)

	metadataStore := &memoryAccessStore{record: finalizeRequestedRecord()}
	metadataHandlers := NewHTTPHandlers(HTTPHandlerConfig{Access: NewUploadAccessService(metadataStore, time.Now), ResolveRequest: fixedUploadRequestResolver})
	metadataRouter := chi.NewRouter()
	metadataRouter.Get("/v1/uploads/{upload_id}", metadataHandlers.Metadata)
	metadata := performUploadRequest(metadataRouter, http.MethodGet, "/v1/uploads/"+metadataStore.record.UploadID, "", false)
	assertUploadHandlerEnvelope(t, metadata, http.StatusOK, requestID, StateRequested)

	cancelStore := &memoryAccessStore{record: finalizeRequestedRecord()}
	cancelHandlers := NewHTTPHandlers(HTTPHandlerConfig{Access: NewUploadAccessService(cancelStore, time.Now), ResolveRequest: fixedUploadRequestResolver})
	cancelRouter := chi.NewRouter()
	cancelRouter.Post("/v1/uploads/{upload_id}/cancel", cancelHandlers.Cancel)
	cancel := performUploadRequest(cancelRouter, http.MethodPost, "/v1/uploads/"+cancelStore.record.UploadID+"/cancel", `{}`, false)
	assertUploadHandlerEnvelope(t, cancel, http.StatusOK, requestID, StateCancelled)

	for name, response := range map[string]*httptest.ResponseRecorder{"finalize": finalize, "metadata": metadata, "cancel": cancel} {
		for _, forbidden := range []string{"sealed-pending", "sealed-finalized", "storage_reference", "object_key", "scanner", "signed"} {
			if strings.Contains(response.Body.String(), forbidden) {
				t.Fatalf("%s response leaked %q: %s", name, forbidden, response.Body)
			}
		}
	}
}

func TestUploadMutationFirstResponseAndReplayAreByteIdentical(t *testing.T) {
	for _, test := range []struct {
		name       string
		scope      string
		pathSuffix string
		build      func(idempotency.Store) http.Handler
		wantStatus int
	}{
		{
			name: "cancel success", scope: "upload.cancel.v1", pathSuffix: "/cancel", wantStatus: http.StatusOK,
			build: func(idempotencyStore idempotency.Store) http.Handler {
				store := &memoryAccessStore{record: finalizeRequestedRecord(), idempotencyStore: idempotencyStore}
				handlers := NewHTTPHandlers(HTTPHandlerConfig{Access: NewUploadAccessService(store, time.Now), ResolveRequest: fixedUploadRequestResolver})
				router := chi.NewRouter()
				router.Post("/v1/uploads/{upload_id}/cancel", handlers.Cancel)
				return router
			},
		},
		{
			name: "failed validation problem", scope: "upload.finalize.v1", pathSuffix: "/finalize", wantStatus: http.StatusUnsupportedMediaType,
			build: func(idempotencyStore idempotency.Store) http.Handler {
				store := newMemoryFinalizationStore(finalizeRequestedRecord(), healthyCreateGuards())
				store.idempotencyStore = idempotencyStore
				handlers := NewHTTPHandlers(HTTPHandlerConfig{
					Finalizer: newUploadFinalizerForTest(store, newFinalizerStorage([]byte("PK\x03\x04not-an-xlsx"))), ResolveRequest: fixedUploadRequestResolver,
				})
				router := chi.NewRouter()
				router.Post("/v1/uploads/{upload_id}/finalize", handlers.Finalize)
				return router
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := idempotency.NewMemoryStore()
			handler := idempotency.Middleware(idempotency.MiddlewareConfig{
				Store: store, Scope: test.scope, OperationID: "uploadMutation",
				TenantID: validFinalizeCommand().Request.Scope.TenantID, ActorID: validFinalizeCommand().Request.ActorID,
				ActorType: validFinalizeCommand().Request.ActorType, TTL: time.Hour, AuditWriter: &audit.MemoryWriter{},
				ReplayHeaders: func(record idempotency.Record) http.Header {
					contentType := "application/json"
					if record.ResponseStatus >= http.StatusBadRequest {
						contentType = api.ProblemContentType
					}
					return http.Header{"Cache-Control": []string{"no-store"}, "Content-Type": []string{contentType}}
				},
			}, test.build(store))
			path := "/v1/uploads/" + finalizeRequestedRecord().UploadID + test.pathSuffix
			perform := func(requestID string) *httptest.ResponseRecorder {
				request := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(`{}`))
				request.Header.Set("Content-Type", "application/json")
				request.Header.Set(idempotency.Header, "upload-mutation-byte-key")
				request.Header.Set(api.RequestIDHeader, requestID)
				response := httptest.NewRecorder()
				handler.ServeHTTP(response, request)
				return response
			}
			first := perform(validFinalizeCommand().Request.RequestID)
			replay := perform("00000000-0000-4000-8000-000000000071")
			if first.Code != test.wantStatus || replay.Code != test.wantStatus || !bytes.Equal(first.Body.Bytes(), replay.Body.Bytes()) {
				t.Fatalf("first/replay = %d/%q and %d/%q", first.Code, first.Body.Bytes(), replay.Code, replay.Body.Bytes())
			}
			if replay.Header().Get("Idempotency-Replayed") != "true" || (test.wantStatus == http.StatusOK && !bytes.Contains(first.Body.Bytes(), []byte(`"served_at"`))) {
				t.Fatalf("replay headers/body = %v/%s", replay.Header(), replay.Body.String())
			}
			if replay.Header().Get("Cache-Control") != "no-store" || replay.Header().Get("Content-Type") != first.Header().Get("Content-Type") {
				t.Fatalf("replay cache/content type = %q/%q, want no-store/%q", replay.Header().Get("Cache-Control"), replay.Header().Get("Content-Type"), first.Header().Get("Content-Type"))
			}
		})
	}
}

func TestUploadAccessHandlersHideWrongScopeOwnershipAndNonCancellableStates(t *testing.T) {
	for _, test := range []struct {
		name       string
		state      LifecycleState
		actorID    string
		wrongScope bool
		auditFail  bool
		wantCode   string
		wantStatus int
	}{
		{name: "other uploader", state: StateRequested, actorID: "00000000-0000-4000-8000-000000000099", wantCode: "object.not_found", wantStatus: http.StatusNotFound},
		{name: "ready", state: StateReady, wantCode: "object.not_found", wantStatus: http.StatusNotFound},
		{name: "cancelled", state: StateCancelled, wantCode: "object.not_found", wantStatus: http.StatusNotFound},
		{name: "quarantined", state: StateQuarantined, wantCode: "object.not_found", wantStatus: http.StatusNotFound},
		{name: "deleted", state: StateDeleted, wantCode: "object.not_found", wantStatus: http.StatusNotFound},
		{name: "wrong scope", state: StateRequested, wrongScope: true, wantCode: "object.not_found", wantStatus: http.StatusNotFound},
		{name: "audit failure", state: StateRequested, auditFail: true, wantCode: "system.dependency_unready", wantStatus: http.StatusServiceUnavailable},
	} {
		t.Run(test.name, func(t *testing.T) {
			record := finalizeRequestedRecord()
			record.State = test.state
			store := &memoryAccessStore{record: record, auditFail: test.auditFail}
			resolver := func(*http.Request) (UploadRequestContext, error) {
				request := validFinalizeCommand().Request
				if test.actorID != "" {
					request.ActorID = test.actorID
				}
				if test.wrongScope {
					request.Scope.OutletID = "00000000-0000-4000-8000-000000000098"
				}
				return request, nil
			}
			handlers := NewHTTPHandlers(HTTPHandlerConfig{Access: NewUploadAccessService(store, time.Now), ResolveRequest: resolver})
			router := chi.NewRouter()
			router.Post("/v1/uploads/{upload_id}/cancel", handlers.Cancel)
			response := performUploadRequest(router, http.MethodPost, "/v1/uploads/"+record.UploadID+"/cancel", `{}`, false)
			assertUploadHandlerProblem(t, response, test.wantStatus, test.wantCode)
			if store.record.State != test.state {
				t.Fatalf("denied cancellation changed state to %s", store.record.State)
			}
		})
	}
}

func TestUploadMutationHandlersRejectNonEmptyOrOversizedBodiesBeforeService(t *testing.T) {
	finalizeStore := newMemoryFinalizationStore(finalizeRequestedRecord(), healthyCreateGuards())
	handlers := NewHTTPHandlers(HTTPHandlerConfig{
		Finalizer:      newUploadFinalizerForTest(finalizeStore, newFinalizerStorage([]byte("sku,qty\nopaque,1\n"))),
		Access:         NewUploadAccessService(&memoryAccessStore{record: finalizeRequestedRecord()}, time.Now),
		ResolveRequest: fixedUploadRequestResolver,
	})
	router := chi.NewRouter()
	router.Post("/v1/uploads/{upload_id}/finalize", handlers.Finalize)
	router.Post("/v1/uploads/{upload_id}/cancel", handlers.Cancel)
	for _, path := range []string{
		"/v1/uploads/" + finalizeStore.record.UploadID + "/finalize",
		"/v1/uploads/" + finalizeStore.record.UploadID + "/cancel",
	} {
		for _, body := range []string{`{"client_state":"ready"}`, `{"raw":"` + strings.Repeat("x", int(uploadJSONBodyLimit)) + `"}`} {
			response := performUploadRequest(router, http.MethodPost, path, body, false)
			assertUploadHandlerProblem(t, response, http.StatusBadRequest, "request.validation_failed")
		}
	}
	if finalizeStore.record.State != StateRequested {
		t.Fatalf("invalid finalize body changed state to %s", finalizeStore.record.State)
	}
}

func TestUploadCreateHandlersMapValidationGuardProviderAndKeyReuse(t *testing.T) {
	validHash := strings.Repeat("a", 64)
	for _, test := range []struct {
		name     string
		body     string
		guards   GuardSnapshot
		storage  *recordingUploadStorage
		wantCode string
		status   int
	}{
		{name: "content type", body: `{"original_filename":"stock.exe","content_type":"application/octet-stream","size_bytes":17,"sha256":"` + validHash + `"}`, guards: healthyCreateGuards(), storage: &recordingUploadStorage{}, wantCode: "upload.content_type_not_allowed", status: http.StatusUnsupportedMediaType},
		{name: "size", body: `{"original_filename":"stock.csv","content_type":"text/csv","size_bytes":0,"sha256":"` + validHash + `"}`, guards: healthyCreateGuards(), storage: &recordingUploadStorage{}, wantCode: "upload.size_limit_exceeded", status: http.StatusRequestEntityTooLarge},
		{name: "checksum", body: `{"original_filename":"stock.csv","content_type":"text/csv","size_bytes":17,"sha256":"bad"}`, guards: healthyCreateGuards(), storage: &recordingUploadStorage{}, wantCode: "upload.checksum_mismatch", status: http.StatusUnprocessableEntity},
		{name: "guard", body: `{"original_filename":"stock.csv","content_type":"text/csv","size_bytes":17,"sha256":"` + validHash + `"}`, guards: GuardSnapshot{}, storage: &recordingUploadStorage{}, wantCode: "upload.feature_disabled", status: http.StatusServiceUnavailable},
		{name: "provider", body: `{"original_filename":"stock.csv","content_type":"text/csv","size_bytes":17,"sha256":"` + validHash + `"}`, guards: healthyCreateGuards(), storage: &recordingUploadStorage{signErrors: []error{errors.New("provider unavailable")}}, wantCode: "system.dependency_unready", status: http.StatusServiceUnavailable},
	} {
		t.Run(test.name, func(t *testing.T) {
			handlers := NewHTTPHandlers(HTTPHandlerConfig{
				Creator: newUploadServiceForTest(t, newMemoryUploadTransactions(test.guards), test.storage), ResolveRequest: fixedUploadRequestResolver,
			})
			router := chi.NewRouter()
			router.Post("/v1/uploads/stock-sheets", handlers.CreateStockSheet)
			response := performUploadRequest(router, http.MethodPost, "/v1/uploads/stock-sheets", test.body, true)
			assertUploadHandlerProblem(t, response, test.status, test.wantCode)
		})
	}

	transactions := newMemoryUploadTransactions(healthyCreateGuards())
	handlers := NewHTTPHandlers(HTTPHandlerConfig{Creator: newUploadServiceForTest(t, transactions, &recordingUploadStorage{}), ResolveRequest: fixedUploadRequestResolver})
	router := chi.NewRouter()
	router.Post("/v1/uploads/stock-sheets", handlers.CreateStockSheet)
	firstBody := `{"original_filename":"stock.csv","content_type":"text/csv","size_bytes":17,"sha256":"` + validHash + `"}`
	secondBody := `{"original_filename":"other.csv","content_type":"text/csv","size_bytes":17,"sha256":"` + validHash + `"}`
	if response := performUploadRequest(router, http.MethodPost, "/v1/uploads/stock-sheets", firstBody, true); response.Code != http.StatusCreated {
		t.Fatalf("first key use status=%d body=%s", response.Code, response.Body)
	}
	assertUploadHandlerProblem(t, performUploadRequest(router, http.MethodPost, "/v1/uploads/stock-sheets", secondBody, true), http.StatusConflict, "idempotency.key_reuse")
}

func assertUploadHandlerEnvelope(t *testing.T, response *httptest.ResponseRecorder, status int, requestID string, state LifecycleState) {
	t.Helper()
	if response.Code != status || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("response status/cache = %d/%q body=%s", response.Code, response.Header().Get("Cache-Control"), response.Body)
	}
	var envelope struct {
		Data struct {
			State LifecycleState `json:"state"`
		} `json:"data"`
		Meta struct {
			RequestID string `json:"request_id"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode upload envelope: %v", err)
	}
	if envelope.Data.State != state || envelope.Meta.RequestID != requestID {
		t.Fatalf("upload envelope = %#v, want state=%s request=%s", envelope, state, requestID)
	}
}

func assertUploadHandlerProblem(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if response.Code != status || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("problem status/cache = %d/%q body=%s", response.Code, response.Header().Get("Cache-Control"), response.Body)
	}
	var problem struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil || problem.Code != code {
		t.Fatalf("problem = %#v err=%v, want %s", problem, err, code)
	}
}

func fixedUploadRequestResolver(*http.Request) (UploadRequestContext, error) {
	return validFinalizeCommand().Request, nil
}

func performUploadRequest(handler http.Handler, method string, path string, body string, withKey bool) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	if withKey {
		request.Header.Set("Idempotency-Key", "upload-create-key-0001")
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}
