package authstepup

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/idempotency"
)

type StepUpChallengeHTTPHandler struct {
	Service StepUpChallengeAPI
}

func NewStepUpChallengeHTTPHandler(service StepUpChallengeAPI) StepUpChallengeHTTPHandler {
	return StepUpChallengeHTTPHandler{Service: service}
}

func (h StepUpChallengeHTTPHandler) Create(w http.ResponseWriter, r *http.Request) {
	if h.Service == nil {
		writeStepUpChallengeProblem(w, r, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("step-up challenge service unavailable")))
		return
	}
	idempotencyKey := r.Header.Get(idempotency.Header)
	if err := idempotency.ValidateKey(idempotencyKey); err != nil {
		writeStepUpChallengeProblem(w, r, StepUpChallengeProblem(err.Error(), 0, err))
		return
	}
	body, err := readHTTPBody(r)
	if err != nil {
		writeStepUpChallengeProblem(w, r, StepUpChallengeProblem(httpBodyProblemCode(err), 0, err))
		return
	}
	var request StepUpChallengeRequest
	if err := json.Unmarshal(body, &request); err != nil {
		writeStepUpChallengeProblem(w, r, StepUpChallengeProblem("request.invalid_json", 0, err))
		return
	}
	populateStepUpChallengeHTTPFacts(r, &request, body, idempotencyKey)
	response, err := h.Service.CreateStepUpChallenge(r.Context(), request)
	if err != nil {
		writeStepUpChallengeProblem(w, r, err)
		return
	}
	if response.Replayed {
		markSessionIdempotencyReplay(w)
	}
	writeStepUpChallengeJSON(w, http.StatusCreated, response, requestIDFromHTTP(r))
}

func (h StepUpChallengeHTTPHandler) Verify(w http.ResponseWriter, r *http.Request) {
	if h.Service == nil {
		writeStepUpChallengeProblem(w, r, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("step-up challenge service unavailable")))
		return
	}
	idempotencyKey := r.Header.Get(idempotency.Header)
	if err := idempotency.ValidateKey(idempotencyKey); err != nil {
		writeStepUpChallengeProblem(w, r, StepUpChallengeProblem(err.Error(), 0, err))
		return
	}
	body, err := readHTTPBody(r)
	if err != nil {
		writeStepUpChallengeProblem(w, r, StepUpChallengeProblem(httpBodyProblemCode(err), 0, err))
		return
	}
	var request StepUpChallengeVerifyRequest
	if err := json.Unmarshal(body, &request); err != nil {
		writeStepUpChallengeProblem(w, r, StepUpChallengeProblem("request.invalid_json", 0, err))
		return
	}
	populateStepUpChallengeVerifyHTTPFacts(r, &request, body, idempotencyKey)
	response, err := h.Service.VerifyStepUpChallenge(r.Context(), request)
	if err != nil {
		writeStepUpChallengeProblem(w, r, err)
		return
	}
	if response.Replayed {
		markSessionIdempotencyReplay(w)
	}
	writeStepUpChallengeJSON(w, http.StatusOK, response, requestIDFromHTTP(r))
}

func populateStepUpChallengeHTTPFacts(r *http.Request, request *StepUpChallengeRequest, body []byte, idempotencyKey string) {
	request.Method = r.Method
	request.Path = r.URL.Path
	request.RawQuery = r.URL.RawQuery
	request.Body = body
	request.RequestID = requestIDFromHTTP(r)
	request.CorrelationID = r.Header.Get("X-Correlation-ID")
	request.ClientOperationID = r.Header.Get("X-Client-Operation-ID")
	request.IdempotencyKey = idempotencyKey
	request.RawSessionEvidence = currentSessionEvidence(r)
	request.WebSocketCredential = strings.TrimSpace(request.RawSessionEvidence) == "" && websocketCredentialPresent(r)
}

func populateStepUpChallengeVerifyHTTPFacts(r *http.Request, request *StepUpChallengeVerifyRequest, body []byte, idempotencyKey string) {
	request.ChallengeID = chi.URLParam(r, "challenge_id")
	request.Method = r.Method
	request.Path = r.URL.Path
	request.RawQuery = r.URL.RawQuery
	request.Body = body
	request.RequestID = requestIDFromHTTP(r)
	request.CorrelationID = r.Header.Get("X-Correlation-ID")
	request.ClientOperationID = r.Header.Get("X-Client-Operation-ID")
	request.IdempotencyKey = idempotencyKey
	request.RawSessionEvidence = currentSessionEvidence(r)
	request.DeviceBindingProof = strings.TrimSpace(r.Header.Get("X-Device-Binding-Proof"))
	request.WebSocketCredential = strings.TrimSpace(request.RawSessionEvidence) == "" && websocketCredentialPresent(r)
}

func websocketCredentialPresent(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("Upgrade"), "websocket") ||
		strings.TrimSpace(r.Header.Get("Sec-WebSocket-Protocol")) != "" ||
		strings.TrimSpace(r.Header.Get("X-WebSocket-Credential")) != ""
}

func writeStepUpChallengeJSON(w http.ResponseWriter, status int, body any, requestID string) {
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
		RequestID:     requestID,
		APIVersion:    apiversioning.DefaultAPIVersion,
		SchemaVersion: apiversioning.DefaultSchemaVersion,
	})
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(authSuccessEnvelope(body, requestID))
}

func writeStepUpChallengeProblem(w http.ResponseWriter, r *http.Request, err error) {
	problemInfo := StepUpChallengeProblemFromError(err)
	if problemInfo.Code == "" {
		problemInfo.Code = "system.internal"
	}
	if stepUpChallengeProblemReplayed(err) {
		markSessionIdempotencyReplay(w)
	}
	if problemInfo.RetryAfterSeconds > 0 {
		w.Header().Set("Retry-After", fmt.Sprintf("%d", problemInfo.RetryAfterSeconds))
	}
	if status, replayBody, ok := stepUpChallengeProblemReplayBody(err); ok {
		apiversioning.ApplyProblemHeaders(w.Header(), requestIDFromHTTP(r))
		w.WriteHeader(status)
		_, _ = w.Write(replayBody)
		return
	}
	meta := stepUpChallengeProblemMeta(problemInfo)
	if problemInfo.Code == "request.validation_failed" {
		meta = api.SafeValidationMetaFromMap(meta)
	}
	problem := api.NewProblem(problemInfo.Code, requestIDFromHTTP(r), nil, meta)
	apiversioning.ApplyProblemHeaders(w.Header(), problem.RequestID)
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}
