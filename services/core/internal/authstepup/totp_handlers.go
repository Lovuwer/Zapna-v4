package authstepup

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/idempotency"
)

type TOTPAPI interface {
	StartEnrollment(context.Context, TOTPRequestContext) (TOTPEnrollmentStartResponse, error)
	ConfirmEnrollment(context.Context, TOTPRequestContext, string, string) (TOTPEnrollmentConfirmResponse, error)
	CreateEvidence(context.Context, TOTPRequestContext, string, string, string) (TOTPEvidenceResponse, error)
}

type TOTPHTTPHandler struct {
	Service TOTPAPI
}

type TOTPEnrollmentConfirmRequest struct {
	TOTPCode string `json:"totp_code"`
}

type TOTPEvidenceRequest struct {
	ChallengeNonce string `json:"challenge_nonce"`
	TOTPCode       string `json:"totp_code"`
}

func NewTOTPHTTPHandler(service TOTPAPI) TOTPHTTPHandler {
	return TOTPHTTPHandler{Service: service}
}

func (h TOTPHTTPHandler) StartEnrollment(w http.ResponseWriter, r *http.Request) {
	if h.Service == nil {
		writeStepUpChallengeProblem(w, r, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("TOTP service unavailable")))
		return
	}
	request, ok := totpRequestContext(w, r, true)
	if !ok {
		return
	}
	response, err := h.Service.StartEnrollment(r.Context(), request)
	if err != nil {
		writeStepUpChallengeProblem(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeStepUpChallengeJSON(w, http.StatusCreated, response, request.RequestID)
}

func (h TOTPHTTPHandler) ConfirmEnrollment(w http.ResponseWriter, r *http.Request) {
	if h.Service == nil {
		writeStepUpChallengeProblem(w, r, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("TOTP service unavailable")))
		return
	}
	request, ok := totpRequestContext(w, r, false)
	if !ok {
		return
	}
	var body TOTPEnrollmentConfirmRequest
	if err := json.Unmarshal(request.Body, &body); err != nil {
		writeStepUpChallengeProblem(w, r, StepUpChallengeProblem("request.invalid_json", 0, err))
		return
	}
	response, err := h.Service.ConfirmEnrollment(
		r.Context(),
		request,
		chi.URLParam(r, "enrollment_id"),
		body.TOTPCode,
	)
	if err != nil {
		writeStepUpChallengeProblem(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeStepUpChallengeJSON(w, http.StatusOK, response, request.RequestID)
}

func (h TOTPHTTPHandler) CreateEvidence(w http.ResponseWriter, r *http.Request) {
	if h.Service == nil {
		writeStepUpChallengeProblem(w, r, StepUpChallengeProblem(CodeProviderUnavailableFailClosed, 0, errors.New("TOTP service unavailable")))
		return
	}
	request, ok := totpRequestContext(w, r, false)
	if !ok {
		return
	}
	var body TOTPEvidenceRequest
	if err := json.Unmarshal(request.Body, &body); err != nil {
		writeStepUpChallengeProblem(w, r, StepUpChallengeProblem("request.invalid_json", 0, err))
		return
	}
	response, err := h.Service.CreateEvidence(
		r.Context(),
		request,
		chi.URLParam(r, "challenge_id"),
		body.ChallengeNonce,
		body.TOTPCode,
	)
	if err != nil {
		writeStepUpChallengeProblem(w, r, err)
		return
	}
	expiresAt := response.RotatedSessionExpiresAt.UTC()
	http.SetCookie(w, &http.Cookie{
		Name:     "zapna_kratos_session",
		Value:    response.RotatedSession,
		Path:     "/",
		Expires:  expiresAt,
		MaxAge:   max(1, int(time.Until(expiresAt).Seconds())),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
	response.RotatedSession = ""
	response.RotatedSessionExpiresAt = time.Time{}
	w.Header().Set("Cache-Control", "no-store")
	writeStepUpChallengeJSON(w, http.StatusOK, response, request.RequestID)
}

func totpRequestContext(w http.ResponseWriter, r *http.Request, emptyBody bool) (TOTPRequestContext, bool) {
	if r == nil {
		return TOTPRequestContext{}, false
	}
	idempotencyKey := r.Header.Get(idempotency.Header)
	if err := idempotency.ValidateKey(idempotencyKey); err != nil {
		writeStepUpChallengeProblem(w, r, StepUpChallengeProblem(err.Error(), 0, err))
		return TOTPRequestContext{}, false
	}
	body, err := readHTTPBody(r)
	if err != nil {
		writeStepUpChallengeProblem(w, r, StepUpChallengeProblem(httpBodyProblemCode(err), 0, err))
		return TOTPRequestContext{}, false
	}
	if emptyBody && strings.TrimSpace(string(body)) != "" && strings.TrimSpace(string(body)) != "{}" {
		writeStepUpChallengeProblem(w, r, StepUpChallengeProblem("request.invalid", 0, errors.New("empty request body required")))
		return TOTPRequestContext{}, false
	}
	return TOTPRequestContext{
		Method:             r.Method,
		Path:               r.URL.Path,
		Body:               body,
		RequestID:          requestIDFromHTTP(r),
		CorrelationID:      r.Header.Get("X-Correlation-ID"),
		IdempotencyKey:     idempotencyKey,
		RawSessionEvidence: currentSessionEvidence(r),
		DeviceBindingProof: strings.TrimSpace(r.Header.Get("X-Device-Binding-Proof")),
	}, true
}
