package uploads

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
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
