package serviceability

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
)

const (
	locationAutocompletePath   = "/v1/customer/locations/autocomplete"
	locationPlaceDetailsPath   = "/v1/customer/locations/place-details"
	locationReverseGeocodePath = "/v1/customer/locations/reverse-geocode"
	maxLocationRequestBytes    = 8 << 10
)

type LocationHTTPHandler struct {
	provider     LocationProvider
	resolveScope ScopeResolver
	now          func() time.Time
}

type locationAutocompleteRequest struct {
	Query        string `json:"query"`
	SessionToken string `json:"session_token"`
}

type locationPlaceDetailsRequest struct {
	PlaceID      string `json:"place_id"`
	SessionToken string `json:"session_token"`
}

type locationReverseGeocodeRequest struct {
	LatitudeE7  int32 `json:"latitude_e7"`
	LongitudeE7 int32 `json:"longitude_e7"`
}

type autocompleteResponse struct {
	Suggestions []PlaceSuggestion `json:"suggestions"`
}

type locationEnvelope[T any] struct {
	Data T                `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

func NewLocationHTTPHandler(
	provider LocationProvider,
	resolveScope ScopeResolver,
	now func() time.Time,
) *LocationHTTPHandler {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &LocationHTTPHandler{provider: provider, resolveScope: resolveScope, now: now}
}

func (handler *LocationHTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !locationProviderPath(r.URL.Path) {
		writeProblem(w, r, "object.not_found")
		return
	}
	if handler == nil || handler.provider == nil || handler.resolveScope == nil {
		writeProblem(w, r, "serviceability.location_provider_unavailable")
		return
	}
	authorization, err := handler.resolveScope(r, confirmAddressCapability)
	if err != nil || authorization.ActorType != "customer" ||
		strings.TrimSpace(authorization.TenantID) == "" ||
		strings.TrimSpace(authorization.ActorID) == "" {
		writeProblem(w, r, "auth.capability_denied")
		return
	}

	switch r.URL.Path {
	case locationAutocompletePath:
		handler.autocomplete(w, r)
	case locationPlaceDetailsPath:
		handler.placeDetails(w, r)
	case locationReverseGeocodePath:
		handler.reverseGeocode(w, r)
	default:
		writeProblem(w, r, "object.not_found")
	}
}

func (handler *LocationHTTPHandler) autocomplete(w http.ResponseWriter, r *http.Request) {
	var body locationAutocompleteRequest
	if !decodeLocationRequest(w, r, &body) {
		return
	}
	result, err := handler.provider.Autocomplete(r.Context(), AutocompleteRequest{
		Query: body.Query, SessionToken: body.SessionToken,
	})
	if err != nil {
		writeProblem(w, r, locationProviderProblem(err))
		return
	}
	if result == nil {
		result = []PlaceSuggestion{}
	}
	handler.writeResponse(w, r, autocompleteResponse{Suggestions: result})
}

func (handler *LocationHTTPHandler) placeDetails(w http.ResponseWriter, r *http.Request) {
	var body locationPlaceDetailsRequest
	if !decodeLocationRequest(w, r, &body) {
		return
	}
	result, err := handler.provider.PlaceDetails(r.Context(), PlaceDetailsRequest{
		PlaceID: body.PlaceID, SessionToken: body.SessionToken,
	})
	if err != nil {
		writeProblem(w, r, locationProviderProblem(err))
		return
	}
	handler.writeResponse(w, r, result)
}

func (handler *LocationHTTPHandler) reverseGeocode(w http.ResponseWriter, r *http.Request) {
	var body locationReverseGeocodeRequest
	if !decodeLocationRequest(w, r, &body) {
		return
	}
	result, err := handler.provider.ReverseGeocode(r.Context(), ReverseGeocodeRequest{
		LatitudeE7: body.LatitudeE7, LongitudeE7: body.LongitudeE7,
	})
	if err != nil {
		writeProblem(w, r, locationProviderProblem(err))
		return
	}
	handler.writeResponse(w, r, result)
}

func (handler *LocationHTTPHandler) writeResponse(w http.ResponseWriter, r *http.Request, data any) {
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
		RequestID: requestID, APIVersion: apiversioning.DefaultAPIVersion,
		SchemaVersion: apiversioning.DefaultSchemaVersion,
	})
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(locationEnvelope[any]{
		Data: data,
		Meta: api.ResponseMeta{
			RequestID: requestID, ServedAt: handler.now().UTC().Format(time.RFC3339Nano),
			APIVersion:    apiversioning.DefaultAPIVersion,
			SchemaVersion: apiversioning.DefaultSchemaVersion,
		},
	})
}

func decodeLocationRequest(w http.ResponseWriter, r *http.Request, output any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxLocationRequestBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(output); err != nil {
		writeProblem(w, r, decodeProblem(err))
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeProblem(w, r, "request.invalid_json")
		return false
	}
	return true
}

func locationProviderPath(path string) bool {
	switch path {
	case locationAutocompletePath, locationPlaceDetailsPath, locationReverseGeocodePath:
		return true
	default:
		return false
	}
}

func locationProviderProblem(err error) string {
	switch {
	case errors.Is(err, ErrLocationProviderInvalidRequest):
		return "request.validation_failed"
	case errors.Is(err, ErrLocationProviderUnavailable),
		errors.Is(err, ErrLocationProviderResponse),
		errors.Is(err, ErrLocationProviderConfiguration):
		return "serviceability.location_provider_unavailable"
	default:
		return "serviceability.location_provider_unavailable"
	}
}
