package owneronboarding

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/idempotency"
)

const maximumSignupStartBodyBytes = 16 * 1024

type SignupAPI interface {
	StartSignup(context.Context, StartSignupRequest) (StartSignupResult, error)
	CompleteSignup(context.Context, CompleteSignupRequest) (CompleteSignupResult, error)
}

type HTTPHandler struct {
	service SignupAPI
	now     func() time.Time
}

type signupStartBody struct {
	InviteSecret   string `json:"invite_secret"`
	OwnerPhoneE164 string `json:"owner_phone_e164"`
	ClientSurface  string `json:"client_surface"`
}

type signupStartData struct {
	SignupAttemptID string `json:"signup_attempt_id"`
	OTPChallengeID  string `json:"otp_challenge_id"`
	DeliveryHint    string `json:"delivery_hint"`
	ExpiresIn       int    `json:"expires_in_seconds"`
	RetryAfter      int    `json:"retry_after_seconds"`
	State           string `json:"state"`
}

type signupStartEnvelope struct {
	Data signupStartData  `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

type signupCompleteBody struct {
	InviteSecret    string `json:"invite_secret"`
	OwnerPhoneE164  string `json:"owner_phone_e164"`
	SignupAttemptID string `json:"signup_attempt_id"`
	OTPChallengeID  string `json:"otp_challenge_id"`
	OTPCode         string `json:"otp_code"`
	ClientSurface   string `json:"client_surface"`
}

type signupCompleteData struct {
	SignupAttemptID string `json:"signup_attempt_id"`
	OwnerActorID    string `json:"owner_actor_id"`
	TenantID        string `json:"tenant_id"`
	StoreID         string `json:"store_id"`
	State           string `json:"state"`
}

type signupCompleteEnvelope struct {
	Data signupCompleteData `json:"data"`
	Meta api.ResponseMeta   `json:"meta"`
}

func NewHTTPHandler(service SignupAPI, now func() time.Time) HTTPHandler {
	if now == nil {
		now = time.Now
	}
	return HTTPHandler{service: service, now: now}
}

func (h HTTPHandler) Start(w http.ResponseWriter, r *http.Request) {
	requestID := ownerSignupRequestID(r)
	if h.service == nil {
		writeOwnerSignupProblem(w, requestID, "onboarding.signup_unavailable")
		return
	}
	idempotencyKey := strings.TrimSpace(r.Header.Get(idempotency.Header))
	if err := idempotency.ValidateKey(idempotencyKey); err != nil {
		writeOwnerSignupProblem(w, requestID, err.Error())
		return
	}
	body := http.MaxBytesReader(w, r.Body, maximumSignupStartBodyBytes)
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	var input signupStartBody
	if err := decoder.Decode(&input); err != nil {
		writeOwnerSignupProblem(w, requestID, ownerSignupBodyProblemCode(err))
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeOwnerSignupProblem(w, requestID, "onboarding.signup_request_invalid")
		return
	}
	result, err := h.service.StartSignup(r.Context(), StartSignupRequest{
		InviteSecret:   input.InviteSecret,
		OwnerPhoneE164: input.OwnerPhoneE164,
		ClientSurface:  input.ClientSurface,
		RequestID:      requestID,
		RemoteAddr:     r.RemoteAddr,
		UserAgent:      r.UserAgent(),
		IdempotencyKey: idempotencyKey,
	})
	if err != nil {
		writeOwnerSignupProblem(w, requestID, ownerSignupProblemCode(err))
		return
	}
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
		RequestID:     requestID,
		APIVersion:    apiversioning.DefaultAPIVersion,
		SchemaVersion: apiversioning.DefaultSchemaVersion,
	})
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(signupStartEnvelope{
		Data: signupStartData{
			SignupAttemptID: result.SignupAttemptID,
			OTPChallengeID:  result.OTPChallengeID,
			DeliveryHint:    result.DeliveryHint,
			ExpiresIn:       result.ExpiresIn,
			RetryAfter:      result.RetryAfter,
			State:           result.State,
		},
		Meta: api.ResponseMeta{
			RequestID:     requestID,
			ServedAt:      h.now().UTC().Format(time.RFC3339Nano),
			APIVersion:    apiversioning.DefaultAPIVersion,
			SchemaVersion: apiversioning.DefaultSchemaVersion,
		},
	})
}

func (h HTTPHandler) Complete(w http.ResponseWriter, r *http.Request) {
	requestID := ownerSignupRequestID(r)
	if h.service == nil {
		writeOwnerSignupProblem(w, requestID, "onboarding.signup_unavailable")
		return
	}
	idempotencyKey := strings.TrimSpace(r.Header.Get(idempotency.Header))
	if err := idempotency.ValidateKey(idempotencyKey); err != nil {
		writeOwnerSignupProblem(w, requestID, err.Error())
		return
	}
	body := http.MaxBytesReader(w, r.Body, maximumSignupStartBodyBytes)
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	var input signupCompleteBody
	if err := decoder.Decode(&input); err != nil {
		writeOwnerSignupProblem(w, requestID, ownerSignupBodyProblemCode(err))
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeOwnerSignupProblem(w, requestID, "onboarding.signup_request_invalid")
		return
	}
	result, err := h.service.CompleteSignup(r.Context(), CompleteSignupRequest{
		VerifySignupOTPRequest: VerifySignupOTPRequest{
			InviteSecret:    input.InviteSecret,
			OwnerPhoneE164:  input.OwnerPhoneE164,
			SignupAttemptID: input.SignupAttemptID,
			OTPChallengeID:  input.OTPChallengeID,
			OTPCode:         input.OTPCode,
			ClientSurface:   input.ClientSurface,
			RequestID:       requestID,
			IdempotencyKey:  idempotencyKey,
		},
	})
	if err != nil {
		writeOwnerSignupProblem(w, requestID, ownerSignupProblemCode(err))
		return
	}
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
		RequestID: requestID, APIVersion: apiversioning.DefaultAPIVersion,
		SchemaVersion: apiversioning.DefaultSchemaVersion,
	})
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(signupCompleteEnvelope{
		Data: signupCompleteData{
			SignupAttemptID: result.SignupAttemptID,
			OwnerActorID:    result.OwnerActorID,
			TenantID:        result.TenantID,
			StoreID:         result.StoreID,
			State:           result.State,
		},
		Meta: api.ResponseMeta{
			RequestID:     requestID,
			ServedAt:      h.now().UTC().Format(time.RFC3339Nano),
			APIVersion:    apiversioning.DefaultAPIVersion,
			SchemaVersion: apiversioning.DefaultSchemaVersion,
		},
	})
}

func ownerSignupRequestID(r *http.Request) string {
	requestID := strings.TrimSpace(r.Header.Get(api.RequestIDHeader))
	if requestID == "" {
		requestID, _ = api.ResolveRequestID("")
	}
	return requestID
}

func ownerSignupBodyProblemCode(err error) string {
	var maximumBytesError *http.MaxBytesError
	if errors.As(err, &maximumBytesError) {
		return "request.body_too_large"
	}
	if errors.Is(err, io.EOF) {
		return "onboarding.signup_request_invalid"
	}
	return "request.invalid_json"
}

func ownerSignupProblemCode(err error) string {
	switch {
	case errors.Is(err, ErrInvalidSignupStart):
		return "onboarding.signup_request_invalid"
	case errors.Is(err, ErrInviteUnavailable):
		return "onboarding.invite_unavailable"
	case errors.Is(err, ErrSignupUnavailable):
		return "onboarding.signup_unavailable"
	case errors.Is(err, ErrSignupIdentity):
		return "onboarding.signup_unavailable"
	case errors.Is(err, ErrSignupOTPInvalid):
		return "auth.otp_invalid"
	case errors.Is(err, ErrSignupOTPExpired):
		return "auth.otp_expired"
	case errors.Is(err, ErrSignupOTPAttempts):
		return "auth.otp_max_attempts"
	default:
		return "system.internal"
	}
}

func writeOwnerSignupProblem(w http.ResponseWriter, requestID string, code string) {
	problem := api.NewProblem(code, requestID, nil, nil)
	apiversioning.ApplyProblemHeaders(w.Header(), requestID)
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}
