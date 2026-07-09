package sourcetruth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHandlerReturnsGuardrailCheckEnvelope(t *testing.T) {
	handler := NewCheckHTTPHandler(func() time.Time {
		return time.Date(2026, 7, 8, 0, 0, 0, 0, time.UTC)
	})
	body := `{"store_id":"11111111-1111-4111-8111-111111111111","outlet_id":"22222222-2222-4222-8222-222222222222","source_spec":"V2-024","current_state":"zapna_published_authority","proposed_action":"checkout_authority","safe_ref":"listing:listing-001"}`
	request := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(body))
	request.Header.Set("X-Request-ID", "11111111-1111-4111-8111-111111111111")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if !strings.HasPrefix(response.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", response.Header().Get("Content-Type"))
	}
	var envelope struct {
		Data CheckResponse `json:"data"`
		Meta struct {
			RequestID string `json:"request_id"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("response is not JSON envelope: %v; body=%s", err, response.Body.String())
	}
	if envelope.Data.Result != CheckResultPassed || envelope.Data.SafeRef != "listing:listing-001" || envelope.Meta.RequestID == "" {
		t.Fatalf("envelope = %#v", envelope)
	}
	if envelope.Data.EvidenceRef != "" {
		t.Fatalf("evidence_ref = %q, want empty from no-store handler", envelope.Data.EvidenceRef)
	}
}

func TestStoredHandlerRecordsGuardrailEventEvidenceRef(t *testing.T) {
	now := time.Date(2026, 7, 8, 0, 0, 0, 0, time.UTC)
	store := &recordingGuardrailEventStore{
		event: GuardrailEvent{
			EventID: "44444444-4444-4444-8444-444444444444",
		},
	}
	handler := NewStoredCheckHTTPHandler(func() time.Time { return now }, nil, store)
	body := `{"store_id":"11111111-1111-4111-8111-111111111111","outlet_id":"22222222-2222-4222-8222-222222222222","source_spec":"V2-024","current_state":"zapna_published_authority","proposed_action":"checkout_authority","safe_ref":"listing:listing-001"}`
	request := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(body))
	request.Header.Set("X-Request-ID", "33333333-3333-4333-8333-333333333333")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", response.Code, response.Body.String())
	}
	var envelope struct {
		Data CheckResponse `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("response is not JSON envelope: %v; body=%s", err, response.Body.String())
	}
	if envelope.Data.EvidenceRef != store.event.EventID {
		t.Fatalf("evidence_ref = %q, want persisted event id %q", envelope.Data.EvidenceRef, store.event.EventID)
	}
	if store.calls != 1 {
		t.Fatalf("event store calls = %d, want 1", store.calls)
	}
	if store.input.RequestID != "33333333-3333-4333-8333-333333333333" ||
		store.input.Request.StoreID != "11111111-1111-4111-8111-111111111111" ||
		store.input.Response.EvidenceRef != "" ||
		store.input.CreatedAt != now {
		t.Fatalf("recorded input = %#v", store.input)
	}
}

func TestStoredHandlerReturnsAuditUnavailableWhenEventPersistenceFails(t *testing.T) {
	handler := NewStoredCheckHTTPHandler(func() time.Time {
		return time.Date(2026, 7, 8, 0, 0, 0, 0, time.UTC)
	}, nil, &recordingGuardrailEventStore{err: errors.New("required audit persistence unavailable")})
	body := `{"store_id":"11111111-1111-4111-8111-111111111111","outlet_id":"22222222-2222-4222-8222-222222222222","source_spec":"V2-029","current_state":"source_evidence_uploaded","proposed_action":"checkout_authority","safe_ref":"upload:batch-001"}`
	request := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(body))
	request.Header.Set("X-Request-ID", "33333333-3333-4333-8333-333333333333")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503: %s", response.Code, response.Body.String())
	}
	if !strings.HasPrefix(response.Header().Get("Content-Type"), "application/problem+json") {
		t.Fatalf("Content-Type = %q, want problem+json", response.Header().Get("Content-Type"))
	}
	var problem struct {
		Code      string `json:"code"`
		Retryable bool   `json:"retryable"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatalf("problem response is not JSON: %v; body=%s", err, response.Body.String())
	}
	if problem.Code != "audit.write_unavailable" || !problem.Retryable {
		t.Fatalf("problem = %#v, want retryable audit.write_unavailable", problem)
	}
}

func TestStoredHandlerReturnsAuditUnavailableWhenEventStoreMissing(t *testing.T) {
	handler := NewStoredCheckHTTPHandler(func() time.Time {
		return time.Date(2026, 7, 8, 0, 0, 0, 0, time.UTC)
	}, nil, nil)
	body := `{"store_id":"11111111-1111-4111-8111-111111111111","outlet_id":"22222222-2222-4222-8222-222222222222","source_spec":"V2-024","current_state":"zapna_published_authority","proposed_action":"checkout_authority","safe_ref":"listing:listing-001"}`
	request := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(body))
	request.Header.Set("X-Request-ID", "33333333-3333-4333-8333-333333333333")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503: %s", response.Code, response.Body.String())
	}
	var problem struct {
		Code      string `json:"code"`
		Retryable bool   `json:"retryable"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatalf("problem response is not JSON: %v; body=%s", err, response.Body.String())
	}
	if problem.Code != "audit.write_unavailable" || !problem.Retryable {
		t.Fatalf("problem = %#v, want retryable audit.write_unavailable", problem)
	}
}

func TestHandlerReturnsProblemJSONForInvalidInput(t *testing.T) {
	handler := NewCheckHTTPHandler(func() time.Time { return time.Date(2026, 7, 8, 0, 0, 0, 0, time.UTC) })
	for _, body := range []string{
		`{"store_id":"11111111-1111-4111-8111-111111111111"`,
		`{"store_id":"","outlet_id":"22222222-2222-4222-8222-222222222222","source_spec":"V2-024","current_state":"zapna_published_authority","proposed_action":"checkout_authority","safe_ref":"listing:listing-001"}`,
		`{"store_id":"11111111-1111-4111-8111-111111111111","outlet_id":"22222222-2222-4222-8222-222222222222","source_spec":"V2-024","current_state":"zapna_published_authority","proposed_action":"checkout_authority","safe_ref":"https://signed.example/raw.csv"}`,
	} {
		request := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(body))
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		if response.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400: %s", response.Code, response.Body.String())
		}
		if !strings.HasPrefix(response.Header().Get("Content-Type"), "application/problem+json") {
			t.Fatalf("Content-Type = %q, want problem+json", response.Header().Get("Content-Type"))
		}
		if strings.Contains(response.Body.String(), "signed.example") {
			t.Fatalf("problem response leaked unsafe input: %s", response.Body.String())
		}
	}
}

func TestHandlerDoesNotReflectUnsafeRequestContextKeys(t *testing.T) {
	handler := NewCheckHTTPHandler(func() time.Time { return time.Date(2026, 7, 8, 0, 0, 0, 0, time.UTC) })
	body := `{"store_id":"11111111-1111-4111-8111-111111111111","outlet_id":"22222222-2222-4222-8222-222222222222","source_spec":"V2-024","current_state":"zapna_published_authority","proposed_action":"checkout_authority","safe_ref":"listing:listing-001","request_context":{"customer@example.com":"unsafe"}}`
	request := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(body))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", response.Code, response.Body.String())
	}
	for _, forbidden := range []string{"customer@example.com", "Authorization", "Bearer"} {
		if strings.Contains(response.Body.String(), forbidden) {
			t.Fatalf("problem response leaked unsafe request_context key fragment %q: %s", forbidden, response.Body.String())
		}
	}
}

type recordingGuardrailEventStore struct {
	event GuardrailEvent
	input GuardrailCheckEventInput
	calls int
	err   error
}

func (s *recordingGuardrailEventStore) RecordCheck(_ context.Context, input GuardrailCheckEventInput) (GuardrailEvent, error) {
	s.calls++
	s.input = input
	return s.event, s.err
}
