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

type StoreSettingsAPI interface {
	Read(context.Context, Authorization, string) (StoreSettingsSnapshot, error)
	Update(context.Context, Authorization, UpdateStoreSettingsCommand) (StoreSettingsSnapshot, error)
}

type StoreSettingsHTTPHandler struct {
	service      StoreSettingsAPI
	resolveScope ScopeResolver
	now          func() time.Time
}

type updateStoreSettingsRequest struct {
	ExpectedVersion  int64  `json:"expected_version"`
	LegalName        string `json:"legal_name"`
	SupportPhoneE164 string `json:"support_phone_e164"`
	AddressLine1     string `json:"address_line_1"`
	AddressLine2     string `json:"address_line_2,omitempty"`
	City             string `json:"city"`
	State            string `json:"state"`
	PostalCode       string `json:"postal_code"`
	TimeZone         string `json:"time_zone"`
	OpensAtLocal     string `json:"opens_at_local"`
	ClosesAtLocal    string `json:"closes_at_local"`
}

type storeSettingsEnvelope struct {
	Data StoreSettingsSnapshot `json:"data"`
	Meta api.ResponseMeta      `json:"meta"`
}

func NewStoreSettingsHTTPHandler(
	service StoreSettingsAPI,
	resolveScope ScopeResolver,
	now func() time.Time,
) *StoreSettingsHTTPHandler {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &StoreSettingsHTTPHandler{
		service: service, resolveScope: resolveScope, now: now,
	}
}

func (handler *StoreSettingsHTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != storeSettingsPath ||
		(r.Method != http.MethodGet && r.Method != http.MethodPut) {
		writeProblem(w, r, "object.not_found")
		return
	}
	if handler == nil || handler.service == nil || handler.resolveScope == nil {
		writeProblem(w, r, "system.dependency_unready")
		return
	}
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	capability := readStoreSettingsCapability
	if r.Method == http.MethodPut {
		capability = updateStoreSettingsCapability
	}
	authorization, err := handler.resolveScope(r, capability)
	if err != nil {
		writeProblem(w, r, "auth.capability_denied")
		return
	}
	authorization.Capability = capability

	var result StoreSettingsSnapshot
	if r.Method == http.MethodGet {
		result, err = handler.service.Read(r.Context(), authorization, requestID)
	} else {
		var body updateStoreSettingsRequest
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
		result, err = handler.service.Update(r.Context(), authorization, UpdateStoreSettingsCommand{
			ExpectedVersion: body.ExpectedVersion,
			LegalName:       body.LegalName, SupportPhoneE164: body.SupportPhoneE164,
			AddressLine1: body.AddressLine1, AddressLine2: body.AddressLine2,
			City: body.City, State: body.State, PostalCode: body.PostalCode,
			TimeZone: body.TimeZone, OpensAtLocal: body.OpensAtLocal,
			ClosesAtLocal:  body.ClosesAtLocal,
			IdempotencyKey: strings.TrimSpace(r.Header.Get("Idempotency-Key")),
			RequestID:      requestID,
		})
	}
	if err != nil {
		writeProblem(w, r, problemCode(err))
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
	_ = json.NewEncoder(w).Encode(storeSettingsEnvelope{
		Data: result,
		Meta: api.ResponseMeta{
			RequestID: requestID, ServedAt: handler.now().UTC().Format(time.RFC3339Nano),
			APIVersion:    apiversioning.DefaultAPIVersion,
			SchemaVersion: apiversioning.DefaultSchemaVersion,
		},
	})
}
