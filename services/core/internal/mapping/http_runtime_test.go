package mapping

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/authz"
)

func TestRuntimeHTTPHandlersOperationProjectionAndUnknownFailClosed(t *testing.T) {
	fixture := newMappingHandlerFixture()
	runtime := NewRuntimeHTTPHandlers(fixture.handlers.config)
	for _, operationID := range []string{
		"createMappingRun", "getMappingRun", "listMappingSuggestions", "reviewMappingSuggestion",
		"createMappingProfile", "activateMappingProfile", "revokeMappingProfile",
		"getMappingProfile",
		"internalGetMappingRun", "internalGetMappingProfile",
	} {
		if runtime.Handler(operationID) == nil {
			t.Fatalf("operation %q has no runtime handler", operationID)
		}
	}
	if runtime.Handler("unknownMappingOperation") != nil {
		t.Fatal("unknown operation returned a handler")
	}
	if (*RuntimeHTTPHandlers)(nil).Handler("reviewMappingSuggestion") != nil {
		t.Fatal("nil runtime handler returned a function")
	}
}

func TestRuntimeHTTPHandlersAuthorizationMalformedReplayAndRedaction(t *testing.T) {
	fixture := newMappingHandlerFixture()
	runtime := NewRuntimeHTTPHandlers(fixture.handlers.config)
	suggestionID := uuid.NewString()
	newRequest := func(body string, key string) *http.Request {
		request := httptest.NewRequest(http.MethodPost, "/v1/mapping/suggestions/"+suggestionID+"/decision", bytes.NewBufferString(body))
		request.Header.Set("Idempotency-Key", key)
		return withMappingURLParam(request, "suggestion_id", suggestionID)
	}

	fixture.request.Actor.Capabilities = nil
	response := httptest.NewRecorder()
	runtime.Handler("reviewMappingSuggestion")(response, newRequest(`{"decision":"accept","expected_version":1}`, "runtime-http-denied-1"))
	if response.Code != http.StatusForbidden || fixture.review.calls != 0 {
		t.Fatalf("capability denial response=%d calls=%d body=%s", response.Code, fixture.review.calls, response.Body.String())
	}

	fixture.request.Actor.Capabilities = []string{authz.CapabilityMappingSuggestionReview}
	response = httptest.NewRecorder()
	runtime.Handler("reviewMappingSuggestion")(response, newRequest(`{"decision":"accept","expected_version":1,"unknown":"secret"}`, "runtime-http-malformed-1"))
	if response.Code != http.StatusBadRequest || fixture.review.calls != 0 || bytes.Contains(response.Body.Bytes(), []byte("secret")) {
		t.Fatalf("malformed response=%d calls=%d body=%s", response.Code, fixture.review.calls, response.Body.String())
	}

	fixture.review.result.Replayed = true
	fixture.review.result.Suggestion = StoredSuggestion{SuggestionID: suggestionID, ReviewState: ReviewStateEdited, Version: 2}
	response = httptest.NewRecorder()
	runtime.Handler("reviewMappingSuggestion")(response, newRequest(`{"decision":"accept","expected_version":1}`, "runtime-http-replay-1"))
	if response.Code != http.StatusOK || response.Header().Get("Idempotency-Replayed") != "true" || response.Header().Get("X-Zapna-Idempotency-Replayed") != "true" {
		t.Fatalf("replay response=%d headers=%v body=%s", response.Code, response.Header(), response.Body.String())
	}
}
