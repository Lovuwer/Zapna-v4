package fulfilmentwindows

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
)

const fulfilmentWindowBodyLimit = 64 << 10

type Authorize func(*http.Request, string) (AuthorizedRequest, error)

type ProblemField struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

type ProblemWriter func(
	http.ResponseWriter,
	*http.Request,
	string,
	[]ProblemField,
	map[string]any,
)

type HTTPHandlers struct {
	service   *Service
	authorize Authorize
	problems  ProblemWriter
}

func NewHTTPHandlers(
	service *Service,
	authorize Authorize,
	problems ProblemWriter,
) HTTPHandlers {
	return HTTPHandlers{
		service:   service,
		authorize: authorize,
		problems:  problems,
	}
}

func (handlers HTTPHandlers) ListCustomerFulfilmentWindows(
	w http.ResponseWriter,
	r *http.Request,
) {
	request, ok := handlers.authorized(w, r, CapabilityCustomerRead)
	if !ok {
		return
	}
	mode := Mode(strings.TrimSpace(r.URL.Query().Get("mode")))
	if !validMode(mode) {
		handlers.problem(w, r, "request.validation_failed", "mode", "must be delivery or pickup")
		return
	}
	quoteID := strings.TrimSpace(r.URL.Query().Get("quote_id"))
	if !canonicalUUID(quoteID) {
		handlers.problem(w, r, "request.validation_failed", "quote_id", "must be a canonical UUID")
		return
	}
	if mode == ModeDelivery && !request.Guards.DeliveryEnabled {
		handlers.problem(w, r, ProblemDisabled, "", "")
		return
	}
	if mode == ModePickup && !request.Guards.PickupEnabled {
		handlers.problem(w, r, ProblemPickupDisabled, "", "")
		return
	}
	if handlers.service == nil {
		handlers.problem(w, r, "system.dependency_unready", "", "")
		return
	}
	quoteVersion := int64(0)
	if raw := strings.TrimSpace(r.URL.Query().Get("quote_version")); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			handlers.problem(w, r, "request.validation_failed", "quote_version", "must be positive")
			return
		}
		quoteVersion = parsed
	}
	result, err := handlers.service.ListCustomerWindows(r.Context(), CustomerWindowsQuery{
		Request:      request,
		QuoteID:      quoteID,
		QuoteVersion: quoteVersion,
		Mode:         mode,
	})
	if err != nil {
		handlers.writeServiceError(w, r, err, mode)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (handlers HTTPHandlers) ListOperatorFulfilmentWindowTemplates(
	w http.ResponseWriter,
	r *http.Request,
) {
	request, ok := handlers.authorized(w, r, CapabilityOperatorRead)
	if !ok {
		return
	}
	page, err := pageRequestFromHTTP(r)
	if err != nil {
		handlers.problem(w, r, "request.validation_failed", "limit", "must be between 1 and 100")
		return
	}
	if handlers.service == nil {
		handlers.problem(w, r, "system.dependency_unready", "", "")
		return
	}
	result, err := handlers.service.ListOperatorTemplates(r.Context(), OperatorTemplatesQuery{
		Request: request,
		Page:    page,
	})
	if err != nil {
		handlers.writeServiceError(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (handlers HTTPHandlers) CreateOperatorFulfilmentWindowTemplate(
	w http.ResponseWriter,
	r *http.Request,
) {
	request, ok := handlers.authorized(w, r, CapabilityOwnerConfigure)
	if !ok {
		return
	}
	body, ok := handlers.readBody(w, r)
	if !ok {
		return
	}
	decoded, ok := handlers.decodeTemplateBody(w, r, body)
	if !ok {
		return
	}
	if decoded.Mode == ModeDelivery && !request.Guards.DeliveryEnabled {
		handlers.problem(w, r, ProblemDisabled, "", "")
		return
	}
	if decoded.Mode == ModePickup && !request.Guards.PickupEnabled {
		handlers.problem(w, r, ProblemPickupDisabled, "", "")
		return
	}
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if !handlers.validIdempotencyKey(w, r, key) {
		return
	}
	if handlers.service == nil {
		handlers.problem(w, r, "system.dependency_unready", "", "")
		return
	}
	result, err := handlers.service.ConfigureTemplate(r.Context(), ConfigureTemplateCommand{
		Request:                request,
		IdempotencyKey:         key,
		RequestBody:            body,
		Mode:                   decoded.Mode,
		LocalStartMinute:       decoded.LocalStartMinute,
		Capacity:               decoded.Capacity,
		PreparationLeadMinutes: decoded.PreparationLeadMinutes,
		EffectiveFrom:          decoded.EffectiveFrom,
		EffectiveTo:            decoded.EffectiveTo,
		State:                  decoded.State,
		ExpectedVersion:        decoded.ExpectedVersion,
	})
	if err != nil {
		handlers.writeServiceError(w, r, err, decoded.Mode)
		return
	}
	handlers.writeMutationResponse(w, r, result)
}

func (handlers HTTPHandlers) ListOperatorFulfilmentWindows(
	w http.ResponseWriter,
	r *http.Request,
) {
	request, ok := handlers.authorized(w, r, CapabilityOperatorRead)
	if !ok {
		return
	}
	page, err := pageRequestFromHTTP(r)
	if err != nil {
		handlers.problem(w, r, "request.validation_failed", "limit", "must be between 1 and 100")
		return
	}
	if handlers.service == nil {
		handlers.problem(w, r, "system.dependency_unready", "", "")
		return
	}
	result, err := handlers.service.ListOperatorWindows(r.Context(), OperatorWindowsQuery{
		Request: request,
		Page:    page,
	})
	if err != nil {
		handlers.writeServiceError(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (handlers HTTPHandlers) CloseOperatorFulfilmentWindow(
	w http.ResponseWriter,
	r *http.Request,
) {
	request, ok := handlers.authorized(w, r, CapabilityOperatorClose)
	if !ok {
		return
	}
	slotID := strings.TrimSpace(chi.URLParam(r, "slot_id"))
	if !canonicalUUID(slotID) {
		handlers.problem(
			w,
			r,
			"request.validation_failed",
			"slot_id",
			"must be a canonical UUID",
		)
		return
	}
	body, ok := handlers.readBody(w, r)
	if !ok {
		return
	}
	decoded, ok := handlers.decodeCloseBody(w, r, body)
	if !ok {
		return
	}
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if !handlers.validIdempotencyKey(w, r, key) {
		return
	}
	if handlers.service == nil {
		handlers.problem(w, r, "system.dependency_unready", "", "")
		return
	}
	result, err := handlers.service.CloseWindow(r.Context(), CloseWindowCommand{
		Request:         request,
		IdempotencyKey:  key,
		RequestBody:     body,
		SlotID:          slotID,
		ExpectedVersion: decoded.ExpectedVersion,
	})
	if err != nil {
		handlers.writeServiceError(w, r, err, "")
		return
	}
	handlers.writeMutationResponse(w, r, result)
}

func (handlers HTTPHandlers) authorized(
	w http.ResponseWriter,
	r *http.Request,
	capability string,
) (AuthorizedRequest, bool) {
	if handlers.authorize == nil {
		handlers.problem(w, r, "system.dependency_unready", "", "")
		return AuthorizedRequest{}, false
	}
	request, err := handlers.authorize(r, capability)
	if err != nil || !request.Capabilities[capability] {
		handlers.problem(w, r, "auth.capability_denied", "", "")
		return AuthorizedRequest{}, false
	}
	return request, true
}

type templateHTTPBody struct {
	Mode                   Mode          `json:"mode"`
	LocalStartMinute       *int          `json:"local_start_minute"`
	Capacity               *int          `json:"capacity"`
	PreparationLeadMinutes *int          `json:"preparation_lead_minutes"`
	EffectiveFrom          string        `json:"effective_from"`
	EffectiveTo            *string       `json:"effective_to,omitempty"`
	State                  TemplateState `json:"state"`
	ExpectedVersion        *int64        `json:"expected_version"`
}

type decodedTemplateHTTPBody struct {
	Mode                   Mode
	LocalStartMinute       int
	Capacity               int
	PreparationLeadMinutes *int
	EffectiveFrom          time.Time
	EffectiveTo            *time.Time
	State                  TemplateState
	ExpectedVersion        int64
}

func (handlers HTTPHandlers) decodeTemplateBody(
	w http.ResponseWriter,
	r *http.Request,
	body []byte,
) (decodedTemplateHTTPBody, bool) {
	var wire templateHTTPBody
	if err := decodeStrictJSON(body, &wire); err != nil {
		handlers.problem(w, r, "request.validation_failed", "body", "must match the template schema")
		return decodedTemplateHTTPBody{}, false
	}
	if wire.LocalStartMinute == nil {
		handlers.problem(w, r, "request.validation_failed", "local_start_minute", "is required")
		return decodedTemplateHTTPBody{}, false
	}
	if wire.Capacity == nil {
		handlers.problem(w, r, "request.validation_failed", "capacity", "is required")
		return decodedTemplateHTTPBody{}, false
	}
	if wire.ExpectedVersion == nil {
		handlers.problem(w, r, "request.validation_failed", "expected_version", "is required")
		return decodedTemplateHTTPBody{}, false
	}
	effectiveFrom, err := parseLocalDate(wire.EffectiveFrom)
	if err != nil {
		handlers.problem(w, r, "request.validation_failed", "effective_from", "must be YYYY-MM-DD")
		return decodedTemplateHTTPBody{}, false
	}
	var effectiveTo *time.Time
	if wire.EffectiveTo != nil {
		parsed, err := parseLocalDate(*wire.EffectiveTo)
		if err != nil {
			handlers.problem(w, r, "request.validation_failed", "effective_to", "must be YYYY-MM-DD")
			return decodedTemplateHTTPBody{}, false
		}
		effectiveTo = &parsed
	}
	decoded := decodedTemplateHTTPBody{
		Mode:                   wire.Mode,
		LocalStartMinute:       *wire.LocalStartMinute,
		Capacity:               *wire.Capacity,
		PreparationLeadMinutes: wire.PreparationLeadMinutes,
		EffectiveFrom:          effectiveFrom,
		EffectiveTo:            effectiveTo,
		State:                  wire.State,
		ExpectedVersion:        *wire.ExpectedVersion,
	}
	lead := 60
	if decoded.PreparationLeadMinutes != nil {
		lead = *decoded.PreparationLeadMinutes
	}
	if err := validateCreateTemplateVersion(createTemplateVersionCommand{
		TemplateID:            "00000000-0000-4000-8000-000000000071",
		Mode:                  decoded.Mode,
		LocalStartMinute:      decoded.LocalStartMinute,
		Capacity:              decoded.Capacity,
		PreparationLeadMinute: lead,
		EffectiveFrom:         decoded.EffectiveFrom,
		EffectiveTo:           decoded.EffectiveTo,
		State:                 decoded.State,
		ExpectedVersion:       decoded.ExpectedVersion,
	}); err != nil {
		handlers.problem(w, r, "request.validation_failed", "body", "contains invalid template facts")
		return decodedTemplateHTTPBody{}, false
	}
	return decoded, true
}

type closeHTTPBody struct {
	ExpectedVersion int64 `json:"expected_version"`
}

func (handlers HTTPHandlers) decodeCloseBody(
	w http.ResponseWriter,
	r *http.Request,
	body []byte,
) (closeHTTPBody, bool) {
	var decoded closeHTTPBody
	if err := decodeStrictJSON(body, &decoded); err != nil || decoded.ExpectedVersion <= 0 {
		handlers.problem(w, r, "request.validation_failed", "expected_version", "must be positive")
		return closeHTTPBody{}, false
	}
	return decoded, true
}

func (handlers HTTPHandlers) readBody(
	w http.ResponseWriter,
	r *http.Request,
) ([]byte, bool) {
	body, err := io.ReadAll(io.LimitReader(r.Body, fulfilmentWindowBodyLimit+1))
	if err != nil {
		handlers.problem(w, r, "request.validation_failed", "body", "could not be read")
		return nil, false
	}
	if len(body) > fulfilmentWindowBodyLimit {
		handlers.problem(w, r, "request.body_too_large", "", "")
		return nil, false
	}
	return body, true
}

func decodeStrictJSON(body []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if decoder.Decode(&struct{}{}) != io.EOF {
		return errors.New("trailing JSON value")
	}
	return nil
}

func parseLocalDate(value string) (time.Time, error) {
	location, err := time.LoadLocation(outletTimezone)
	if err != nil {
		return time.Time{}, err
	}
	parsed, err := time.ParseInLocation(time.DateOnly, value, location)
	if err != nil || parsed.Format(time.DateOnly) != value {
		return time.Time{}, errors.New("invalid local date")
	}
	return parsed, nil
}

func (handlers HTTPHandlers) validIdempotencyKey(
	w http.ResponseWriter,
	r *http.Request,
	key string,
) bool {
	if key == "" {
		handlers.problem(w, r, "idempotency.key_missing", "", "")
		return false
	}
	if err := idempotency.ValidateKey(key); err != nil {
		handlers.problem(w, r, "idempotency.key_invalid", "", "")
		return false
	}
	return true
}

func (handlers HTTPHandlers) writeServiceError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
	mode Mode,
) {
	code := serviceProblemCode(err)
	if errors.Is(err, ErrGuardDisabled) {
		code = ProblemDisabled
		if mode == ModePickup {
			code = ProblemPickupDisabled
		}
	}
	handlers.problem(w, r, code, "", "")
}

func serviceProblemCode(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, ErrCapabilityDenied):
		return "auth.capability_denied"
	case errors.Is(err, ErrConfirmedOrdersPresent):
		return ProblemConfirmedOrdersPresent
	case errors.Is(err, ErrVersionConflict):
		return ProblemVersionConflict
	case errors.Is(err, ErrConfigurationNotFuture):
		return "request.validation_failed"
	case errors.Is(err, ErrNotFound):
		return "object.not_found"
	case errors.Is(err, idempotency.ErrKeyMissing):
		return "idempotency.key_missing"
	case errors.Is(err, idempotency.ErrKeyInvalid):
		return "idempotency.key_invalid"
	case errors.Is(err, idempotency.ErrStoreUnavailable):
		return "system.dependency_unready"
	case errors.Is(err, audit.ErrAuditWriteFailed):
		return "audit.write_unavailable"
	}
	for _, code := range []string{
		ProblemDisabled,
		ProblemPickupDisabled,
		ProblemQuoteStale,
		ProblemUnserviceable,
		ProblemFull,
		ProblemCutoffPassed,
		ProblemVersionConflict,
		ProblemClosed,
		ProblemOutsideBookingHorizon,
		ProblemConfirmedOrdersPresent,
	} {
		if err.Error() == code {
			return code
		}
	}
	var validation ValidationError
	if errors.As(err, &validation) {
		return "request.validation_failed"
	}
	return "system.internal"
}

func (handlers HTTPHandlers) problem(
	w http.ResponseWriter,
	r *http.Request,
	code string,
	field string,
	reason string,
) {
	fields := []ProblemField{}
	if field != "" {
		fields = append(fields, ProblemField{Name: field, Reason: reason})
	}
	if handlers.problems != nil {
		handlers.problems(w, r, code, fields, nil)
		return
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusInternalServerError)
	_ = json.NewEncoder(w).Encode(map[string]any{"code": code, "fields": fields})
}

func pageRequestFromHTTP(r *http.Request) (PageRequest, error) {
	page := PageRequest{Cursor: strings.TrimSpace(r.URL.Query().Get("cursor"))}
	values, present := r.URL.Query()["limit"]
	if !present {
		return page, nil
	}
	if len(values) != 1 {
		return PageRequest{}, invalid("page.limit", "must be between 1 and 100")
	}
	limit, err := strconv.Atoi(strings.TrimSpace(values[0]))
	if err != nil || limit < 1 || limit > 100 {
		return PageRequest{}, invalid("page.limit", "must be between 1 and 100")
	}
	page.Limit = limit
	return page, nil
}

func writeMutationResponse(w http.ResponseWriter, response MutationResponse) {
	for name, value := range response.Headers {
		w.Header().Set(name, value)
	}
	w.WriteHeader(response.StatusCode)
	_, _ = w.Write(response.Body)
}

func (handlers HTTPHandlers) writeMutationResponse(
	w http.ResponseWriter,
	r *http.Request,
	response MutationResponse,
) {
	if response.ProblemCode != "" {
		for name, value := range response.Headers {
			w.Header().Set(name, value)
		}
		handlers.problem(w, r, response.ProblemCode, "", "")
		return
	}
	writeMutationResponse(w, response)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

var (
	_ http.HandlerFunc = HTTPHandlers{}.ListCustomerFulfilmentWindows
	_ http.HandlerFunc = HTTPHandlers{}.ListOperatorFulfilmentWindowTemplates
	_ http.HandlerFunc = HTTPHandlers{}.CreateOperatorFulfilmentWindowTemplate
	_ http.HandlerFunc = HTTPHandlers{}.ListOperatorFulfilmentWindows
	_ http.HandlerFunc = HTTPHandlers{}.CloseOperatorFulfilmentWindow
)
