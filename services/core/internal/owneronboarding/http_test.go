package owneronboarding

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

type recordingSignupAPI struct {
	requests []StartSignupRequest
	result   StartSignupResult
	err      error
}

func (s *recordingSignupAPI) StartSignup(
	_ context.Context,
	request StartSignupRequest,
) (StartSignupResult, error) {
	s.requests = append(s.requests, request)
	return s.result, s.err
}

func TestOwnerSignupHTTPStartReturnsOnlyOpaqueServerIdentifiers(t *testing.T) {
	service := &recordingSignupAPI{result: StartSignupResult{
		SignupAttemptID: "10000000-0000-4000-8000-000000000011",
		OTPChallengeID:  "proof-flow-owner-bootstrap-http",
		DeliveryHint:    "if_allowed",
		ExpiresIn:       300,
		RetryAfter:      30,
		State:           SignupStateOTPSent,
	}}
	now := time.Date(2026, 8, 10, 2, 0, 0, 0, time.UTC)
	handler := NewHTTPHandler(service, func() time.Time { return now })
	body := `{
		"invite_secret":"UlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlI",
		"owner_phone_e164":"+919876543210",
		"client_surface":"owner_portal"
	}`
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/owner/signup/start",
		strings.NewReader(body),
	)
	request.Header.Set("Idempotency-Key", "owner-signup-http-idempotency-v1")
	request.Header.Set("X-Request-ID", "owner-signup-http-request-v1")
	request.Header.Set("User-Agent", "owner-portal-http-test")
	recorder := httptest.NewRecorder()

	handler.Start(recorder, request)

	if recorder.Code != http.StatusAccepted {
		t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if len(service.requests) != 1 {
		t.Fatalf("service calls = %d", len(service.requests))
	}
	gotRequest := service.requests[0]
	if gotRequest.IdempotencyKey != "owner-signup-http-idempotency-v1" ||
		gotRequest.RequestID != "owner-signup-http-request-v1" ||
		gotRequest.ClientSurface != "owner_portal" ||
		gotRequest.OwnerPhoneE164 != "+919876543210" {
		t.Fatalf("service request = %#v", gotRequest)
	}
	var response map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	rendered := recorder.Body.String()
	for _, forbidden := range []string{
		"+919876543210",
		"UlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlI",
	} {
		if strings.Contains(rendered, forbidden) {
			t.Fatalf("HTTP response exposed sensitive input %q", forbidden)
		}
	}
	if recorder.Header().Get("X-Request-ID") != "owner-signup-http-request-v1" {
		t.Fatalf("request id header = %q", recorder.Header().Get("X-Request-ID"))
	}
}

func TestOwnerSignupHTTPStartUsesEnumerationSafeInviteProblem(t *testing.T) {
	for _, serviceError := range []error{
		ErrInviteUnavailable,
		errors.New("wrapped: " + ErrInviteUnavailable.Error()),
	} {
		service := &recordingSignupAPI{err: serviceError}
		if serviceError != ErrInviteUnavailable {
			service.err = errors.Join(errors.New("lookup failed"), ErrInviteUnavailable)
		}
		handler := NewHTTPHandler(service, time.Now)
		request := httptest.NewRequest(
			http.MethodPost,
			"/v1/owner/signup/start",
			strings.NewReader(`{
				"invite_secret":"UlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlI",
				"owner_phone_e164":"+919876543210",
				"client_surface":"owner_portal"
			}`),
		)
		request.Header.Set("Idempotency-Key", "owner-signup-http-idempotency-v2")
		recorder := httptest.NewRecorder()

		handler.Start(recorder, request)

		if recorder.Code != http.StatusNotFound ||
			!strings.Contains(recorder.Body.String(), `"code":"onboarding.invite_unavailable"`) {
			t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
		}
	}
}

func TestOwnerSignupHTTPStartRejectsUnknownFieldsBeforeService(t *testing.T) {
	service := &recordingSignupAPI{}
	handler := NewHTTPHandler(service, time.Now)
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/owner/signup/start",
		strings.NewReader(`{"invite_secret":"value","owner_phone_e164":"+919876543210","client_surface":"owner_portal","raw_provider_payload":"forbidden"}`),
	)
	request.Header.Set("Idempotency-Key", "owner-signup-http-idempotency-v3")
	recorder := httptest.NewRecorder()

	handler.Start(recorder, request)

	if recorder.Code != http.StatusBadRequest ||
		!strings.Contains(recorder.Body.String(), `"code":"request.invalid_json"`) {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if len(service.requests) != 0 {
		t.Fatal("invalid request reached signup service")
	}
}
