package authstepup

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/idempotency"
)

func TestSupportRecoveryHTTPHandlerFailsClosedWhenServiceUnavailable(t *testing.T) {
	router := chi.NewRouter()
	handler := NewSupportRecoveryHTTPHandler(nil)
	router.Post("/v1/admin/auth-support-recovery/{case_id}/risk-unlock", handler.RiskUnlock)

	request := httptest.NewRequest(http.MethodPost, "/v1/admin/auth-support-recovery/11111111-1111-4111-8111-111111111111/risk-unlock", strings.NewReader(`{"risk_state_after":"clear","reason_code":"none","evidence_refs":["case-evidence:review-001"]}`))
	request.Header.Set(idempotency.Header, "support-recovery-unavailable")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403: %s", response.Code, response.Body.String())
	}
	var problem api.Problem
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatalf("problem body is not JSON: %v", err)
	}
	if problem.Code != CodeSupportRecoveryNotApproved {
		t.Fatalf("problem code = %q, want %s", problem.Code, CodeSupportRecoveryNotApproved)
	}
}

func TestSupportRecoveryHTTPHandlerPopulatesCaseProofAndIdempotency(t *testing.T) {
	service := &fakeSupportRecoveryService{
		response: SupportRecoveryRiskUnlockResponse{
			CaseID:          "11111111-1111-4111-8111-111111111111",
			Status:          SupportRecoveryStatusExecuted,
			RiskStateBefore: PhoneRiskStateSupportReview,
			RiskStateAfter:  PhoneRiskStateClear,
			ExecutedAt:      time.Date(2026, 6, 30, 9, 30, 0, 0, time.UTC),
		},
	}
	router := chi.NewRouter()
	handler := NewSupportRecoveryHTTPHandler(service)
	router.Post("/v1/admin/auth-support-recovery/{case_id}/risk-unlock", handler.RiskUnlock)

	request := httptest.NewRequest(http.MethodPost, "/v1/admin/auth-support-recovery/11111111-1111-4111-8111-111111111111/risk-unlock", strings.NewReader(`{"risk_state_after":"clear","reason_code":"none","evidence_refs":["case-evidence:review-001"]}`))
	request.Header.Set(idempotency.Header, "support-recovery-risk-unlock-1")
	request.Header.Set("X-Step-Up-Token", "step-up-token")
	request.Header.Set("Authorization", "Bearer current-session-evidence")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if service.request.CaseID != "11111111-1111-4111-8111-111111111111" {
		t.Fatalf("case id = %q", service.request.CaseID)
	}
	if service.request.IdempotencyKey != "support-recovery-risk-unlock-1" || service.request.StepUpToken != "step-up-token" || service.request.RawSessionEvidence == "" {
		t.Fatalf("request facts not populated: %#v", service.request)
	}
	if service.request.Path != "/v1/admin/auth-support-recovery/11111111-1111-4111-8111-111111111111/risk-unlock" ||
		service.request.RoutePattern != SupportRecoveryRiskUnlockRoutePattern {
		t.Fatalf("route facts not populated: %#v", service.request)
	}
}

type fakeSupportRecoveryService struct {
	request  SupportRecoveryRiskUnlockRequest
	response SupportRecoveryRiskUnlockResponse
	err      error
}

func (f *fakeSupportRecoveryService) RiskUnlock(_ context.Context, request SupportRecoveryRiskUnlockRequest) (SupportRecoveryRiskUnlockResponse, error) {
	f.request = request
	if f.err != nil {
		return SupportRecoveryRiskUnlockResponse{}, f.err
	}
	return f.response, nil
}
