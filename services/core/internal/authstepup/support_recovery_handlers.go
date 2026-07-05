package authstepup

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/idempotency"
)

type SupportRecoveryHTTPHandler struct {
	Service SupportRecoveryAPI
}

func NewSupportRecoveryHTTPHandler(service SupportRecoveryAPI) SupportRecoveryHTTPHandler {
	return SupportRecoveryHTTPHandler{Service: service}
}

func (h SupportRecoveryHTTPHandler) RiskUnlock(w http.ResponseWriter, r *http.Request) {
	if h.Service == nil {
		writeSessionProblem(w, r, SessionProblem(CodeSupportRecoveryNotApproved, errors.New("support recovery service unavailable")))
		return
	}
	idempotencyKey := r.Header.Get(idempotency.Header)
	if err := idempotency.ValidateKey(idempotencyKey); err != nil {
		writeSessionProblem(w, r, SessionProblem(err.Error(), err))
		return
	}
	body, err := readHTTPBody(r)
	if err != nil {
		writeSessionProblem(w, r, SessionProblem(httpBodyProblemCode(err), err))
		return
	}
	var request SupportRecoveryRiskUnlockRequest
	if err := json.Unmarshal(body, &request); err != nil {
		writeSessionProblem(w, r, SessionProblem("request.invalid_json", err))
		return
	}
	populateSupportRecoveryRiskUnlockHTTPFacts(r, &request, body, idempotencyKey)
	response, err := h.Service.RiskUnlock(r.Context(), request)
	if err != nil {
		writeSessionProblem(w, r, err)
		return
	}
	if response.Replayed {
		markSessionIdempotencyReplay(w)
	}
	writeSessionJSON(w, http.StatusOK, response, requestIDFromHTTP(r))
}

func populateSupportRecoveryRiskUnlockHTTPFacts(r *http.Request, request *SupportRecoveryRiskUnlockRequest, body []byte, idempotencyKey string) {
	request.Method = r.Method
	request.Path = r.URL.Path
	request.RoutePattern = SupportRecoveryRiskUnlockRoutePattern
	request.RawQuery = r.URL.RawQuery
	request.Body = body
	request.RequestID = requestIDFromHTTP(r)
	request.CorrelationID = r.Header.Get("X-Correlation-ID")
	request.ClientOperationID = r.Header.Get("X-Client-Operation-ID")
	request.IdempotencyKey = idempotencyKey
	request.RawSessionEvidence = currentSessionEvidence(r)
	request.StepUpToken = strings.TrimSpace(r.Header.Get(StepUpTokenHeader))
	request.DeviceBindingProof = strings.TrimSpace(r.Header.Get("X-Device-Binding-Proof"))
	request.CaseID = strings.TrimSpace(chi.URLParam(r, "case_id"))
}
