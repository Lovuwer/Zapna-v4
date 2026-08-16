package serviceability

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
)

const maxConfirmAddressBodyBytes = 16 << 10

type ConfirmAPI interface {
	ReadSelectedAddress(context.Context, Authorization, string) (SelectedAddressSnapshot, error)
	ConfirmAddress(context.Context, Authorization, ConfirmAddressCommand) (AddressDecision, error)
}

type PolicyConfigurationAPI interface {
	ReadPolicy(context.Context, Authorization, string) (PolicySnapshot, error)
	ConfigurePolicy(context.Context, Authorization, ConfigurePolicyCommand) (PolicySnapshot, error)
}

type ScopeResolver func(*http.Request, string) (Authorization, error)

type HTTPHandler struct {
	service      ConfirmAPI
	resolveScope ScopeResolver
	now          func() time.Time
}

type PolicyHTTPHandler struct {
	service      PolicyConfigurationAPI
	resolveScope ScopeResolver
	now          func() time.Time
}

type confirmAddressRequest struct {
	Label        string `json:"label"`
	AddressLine1 string `json:"address_line_1"`
	AddressLine2 string `json:"address_line_2,omitempty"`
	City         string `json:"city"`
	State        string `json:"state"`
	PostalCode   string `json:"postal_code"`
	LatitudeE7   int32  `json:"latitude_e7"`
	LongitudeE7  int32  `json:"longitude_e7"`
}

type confirmAddressEnvelope struct {
	Data AddressDecision  `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

type selectedAddressEnvelope struct {
	Data SelectedAddressSnapshot `json:"data"`
	Meta api.ResponseMeta        `json:"meta"`
}

type configurePolicyRequest struct {
	ExpectedVersion      int64 `json:"expected_version"`
	CenterLatitudeE7     int32 `json:"center_latitude_e7"`
	CenterLongitudeE7    int32 `json:"center_longitude_e7"`
	DeliveryRadiusMeters int64 `json:"delivery_radius_meters"`
}

type configurePolicyEnvelope struct {
	Data PolicySnapshot   `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

func NewHTTPHandler(service ConfirmAPI, resolveScope ScopeResolver, now func() time.Time) *HTTPHandler {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &HTTPHandler{service: service, resolveScope: resolveScope, now: now}
}

func NewPolicyHTTPHandler(
	service PolicyConfigurationAPI,
	resolveScope ScopeResolver,
	now func() time.Time,
) *PolicyHTTPHandler {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &PolicyHTTPHandler{service: service, resolveScope: resolveScope, now: now}
}

func (handler *HTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.URL.Path == readSelectedAddressPath {
		handler.readSelectedAddress(w, r)
		return
	}
	if r.Method != http.MethodPost || r.URL.Path != confirmAddressPath {
		writeProblem(w, r, "object.not_found")
		return
	}
	if handler == nil || handler.service == nil || handler.resolveScope == nil {
		writeProblem(w, r, "system.dependency_unready")
		return
	}
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	authorization, err := handler.resolveScope(r, confirmAddressCapability)
	if err != nil {
		writeProblem(w, r, "auth.capability_denied")
		return
	}
	authorization.Capability = confirmAddressCapability
	var body confirmAddressRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxConfirmAddressBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		writeProblem(w, r, decodeProblem(err))
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeProblem(w, r, "request.invalid_json")
		return
	}
	result, err := handler.service.ConfirmAddress(r.Context(), authorization, ConfirmAddressCommand{
		Label: body.Label, AddressLine1: body.AddressLine1,
		AddressLine2: body.AddressLine2, City: body.City, State: body.State,
		PostalCode: body.PostalCode, LatitudeE7: body.LatitudeE7,
		LongitudeE7:    body.LongitudeE7,
		IdempotencyKey: strings.TrimSpace(r.Header.Get("Idempotency-Key")),
		RequestID:      requestID,
	})
	if err != nil {
		writeServiceProblem(w, r, err)
		return
	}
	if result.Replayed {
		w.Header().Set("X-Zapna-Idempotency-Replayed", "true")
	}
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
		RequestID: requestID, APIVersion: apiversioning.DefaultAPIVersion,
		SchemaVersion: apiversioning.DefaultSchemaVersion,
	})
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(confirmAddressEnvelope{
		Data: result,
		Meta: api.ResponseMeta{
			RequestID: requestID, ServedAt: handler.now().UTC().Format(time.RFC3339Nano),
			APIVersion:    apiversioning.DefaultAPIVersion,
			SchemaVersion: apiversioning.DefaultSchemaVersion,
		},
	})
}

func (handler *HTTPHandler) readSelectedAddress(w http.ResponseWriter, r *http.Request) {
	if handler == nil || handler.service == nil || handler.resolveScope == nil {
		writeProblem(w, r, "system.dependency_unready")
		return
	}
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	authorization, err := handler.resolveScope(r, confirmAddressCapability)
	if err != nil {
		writeProblem(w, r, "auth.capability_denied")
		return
	}
	authorization.Capability = confirmAddressCapability
	result, err := handler.service.ReadSelectedAddress(r.Context(), authorization, requestID)
	if err != nil {
		writeServiceProblem(w, r, err)
		return
	}
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
		RequestID: requestID, APIVersion: apiversioning.DefaultAPIVersion,
		SchemaVersion: apiversioning.DefaultSchemaVersion,
	})
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(selectedAddressEnvelope{
		Data: result,
		Meta: api.ResponseMeta{
			RequestID: requestID, ServedAt: handler.now().UTC().Format(time.RFC3339Nano),
			APIVersion:    apiversioning.DefaultAPIVersion,
			SchemaVersion: apiversioning.DefaultSchemaVersion,
		},
	})
}

func (handler *PolicyHTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != configurePolicyPath ||
		(r.Method != http.MethodGet && r.Method != http.MethodPut) {
		writeProblem(w, r, "object.not_found")
		return
	}
	if handler == nil || handler.service == nil || handler.resolveScope == nil {
		writeProblem(w, r, "system.dependency_unready")
		return
	}
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	if r.Method == http.MethodGet {
		authorization, err := handler.resolveScope(r, readPolicyCapability)
		if err != nil {
			writeProblem(w, r, "auth.capability_denied")
			return
		}
		authorization.Capability = readPolicyCapability
		result, err := handler.service.ReadPolicy(r.Context(), authorization, requestID)
		if err != nil {
			writeProblem(w, r, problemCode(err))
			return
		}
		writePolicyResponse(w, requestID, handler.now, result)
		return
	}
	authorization, err := handler.resolveScope(r, configurePolicyCapability)
	if err != nil {
		writeProblem(w, r, "auth.capability_denied")
		return
	}
	authorization.Capability = configurePolicyCapability
	var body configurePolicyRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxConfirmAddressBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		writeProblem(w, r, decodeProblem(err))
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeProblem(w, r, "request.invalid_json")
		return
	}
	result, err := handler.service.ConfigurePolicy(r.Context(), authorization, ConfigurePolicyCommand{
		ExpectedVersion:      body.ExpectedVersion,
		CenterLatitudeE7:     body.CenterLatitudeE7,
		CenterLongitudeE7:    body.CenterLongitudeE7,
		DeliveryRadiusMeters: body.DeliveryRadiusMeters,
		IdempotencyKey:       strings.TrimSpace(r.Header.Get("Idempotency-Key")),
		RequestID:            requestID,
	})
	if err != nil {
		writeProblem(w, r, problemCode(err))
		return
	}
	if result.Replayed {
		w.Header().Set("X-Zapna-Idempotency-Replayed", "true")
	}
	writePolicyResponse(w, requestID, handler.now, result)
}

func writePolicyResponse(
	w http.ResponseWriter,
	requestID string,
	now func() time.Time,
	result PolicySnapshot,
) {
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
		RequestID: requestID, APIVersion: apiversioning.DefaultAPIVersion,
		SchemaVersion: apiversioning.DefaultSchemaVersion,
	})
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(configurePolicyEnvelope{
		Data: result,
		Meta: api.ResponseMeta{
			RequestID: requestID, ServedAt: now().UTC().Format(time.RFC3339Nano),
			APIVersion:    apiversioning.DefaultAPIVersion,
			SchemaVersion: apiversioning.DefaultSchemaVersion,
		},
	})
}

func decodeProblem(err error) string {
	var maximum *http.MaxBytesError
	if errors.As(err, &maximum) {
		return "request.body_too_large"
	}
	return "request.invalid_json"
}

func problemCode(err error) string {
	switch {
	case errors.Is(err, ErrInvalidRequest):
		return "request.validation_failed"
	case errors.Is(err, ErrUnauthorized):
		return "auth.capability_denied"
	case errors.Is(err, ErrPolicyUnready):
		return "serviceability.policy_unready"
	case errors.Is(err, ErrStoreSettingsUnready):
		return "store_settings.scope_unready"
	case errors.Is(err, ErrVersionConflict):
		return "object.version_conflict"
	case errors.Is(err, ErrKeyReuse):
		return "idempotency.key_reuse"
	case errors.Is(err, ErrRequestInProgress):
		return "idempotency.in_progress"
	default:
		return "system.dependency_unready"
	}
}

func writeServiceProblem(w http.ResponseWriter, r *http.Request, err error) {
	code := problemCode(err)
	if reason := dependencyReason(err); reason != "" {
		requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
		problem := api.NewProblem(code, requestID, nil, map[string]any{
			"field":       "serviceability",
			"reason_code": reason,
		})
		apiversioning.ApplyProblemHeaders(w.Header(), requestID)
		w.WriteHeader(problem.Status)
		_ = json.NewEncoder(w).Encode(problem)
		return
	}
	writeProblem(w, r, code)
}

func writeProblem(w http.ResponseWriter, r *http.Request, code string) {
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	var problem api.Problem
	if code == "request.validation_failed" {
		problem = api.NewValidationProblem(requestID, api.ValidationDiagnostic{})
	} else {
		problem = api.NewProblem(code, requestID, nil, nil)
	}
	apiversioning.ApplyProblemHeaders(w.Header(), requestID)
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}
