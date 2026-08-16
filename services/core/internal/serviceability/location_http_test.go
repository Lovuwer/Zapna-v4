package serviceability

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

func TestLocationHTTPHandlerUsesAuthenticatedCustomerScope(t *testing.T) {
	t.Parallel()

	provider := &recordingLocationProvider{
		suggestions: []PlaceSuggestion{{
			PlaceID: "ChIJpilot", PrimaryText: "Kanjikuzhy",
			SecondaryText: "Kottayam, Kerala, India",
			FullText:      "Kanjikuzhy, Kottayam, Kerala, India",
		}},
	}
	resolvedCapability := ""
	handler := NewLocationHTTPHandler(
		provider,
		func(_ *http.Request, capability string) (Authorization, error) {
			resolvedCapability = capability
			return Authorization{
				TenantID:  "11111111-1111-4111-8111-111111111111",
				ActorID:   "22222222-2222-4222-8222-222222222222",
				ActorType: "customer", Capability: capability,
			}, nil
		},
		func() time.Time {
			return time.Date(2026, 8, 11, 17, 0, 0, 0, time.UTC)
		},
	)
	request := httptest.NewRequest(
		http.MethodPost,
		locationAutocompletePath,
		strings.NewReader(`{
		  "query":"Kanjikuzhy",
		  "session_token":"33333333-3333-4333-8333-333333333333"
		}`),
	)
	request.Header.Set("X-Request-ID", "location-http-test")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
	}
	if resolvedCapability != confirmAddressCapability {
		t.Fatalf("capability = %q", resolvedCapability)
	}
	if provider.autocomplete.Query != "Kanjikuzhy" ||
		provider.autocomplete.SessionToken != "33333333-3333-4333-8333-333333333333" {
		t.Fatalf("provider input = %#v", provider.autocomplete)
	}
	var envelope struct {
		Data struct {
			Suggestions []PlaceSuggestion `json:"suggestions"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if len(envelope.Data.Suggestions) != 1 ||
		envelope.Data.Suggestions[0].PlaceID != "ChIJpilot" {
		t.Fatalf("response = %#v", envelope)
	}
}

func TestLocationHTTPHandlerRoutesPlaceDetailsAndReverseGeocode(t *testing.T) {
	t.Parallel()

	expected := ResolvedPlace{
		ProviderPlaceID:  "ChIJpilot",
		FormattedAddress: "Kanjikuzhy, Kottayam, Kerala 686004, India",
		AddressLine1:     "Kanjikuzhy", City: "Kottayam", State: "Kerala",
		PostalCode: "686004", LatitudeE7: 95916000, LongitudeE7: 765222000,
	}
	for name, testCase := range map[string]struct {
		path   string
		body   string
		assert func(*testing.T, *recordingLocationProvider)
	}{
		"details": {
			path: locationPlaceDetailsPath,
			body: `{"place_id":"ChIJpilot","session_token":"44444444-4444-4444-8444-444444444444"}`,
			assert: func(t *testing.T, provider *recordingLocationProvider) {
				t.Helper()
				if provider.details.PlaceID != "ChIJpilot" {
					t.Fatalf("details input = %#v", provider.details)
				}
			},
		},
		"reverse": {
			path: locationReverseGeocodePath,
			body: `{"latitude_e7":95916000,"longitude_e7":765222000}`,
			assert: func(t *testing.T, provider *recordingLocationProvider) {
				t.Helper()
				if provider.reverse.LatitudeE7 != 95916000 ||
					provider.reverse.LongitudeE7 != 765222000 {
					t.Fatalf("reverse input = %#v", provider.reverse)
				}
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			provider := &recordingLocationProvider{resolved: expected}
			handler := NewLocationHTTPHandler(
				provider,
				func(_ *http.Request, capability string) (Authorization, error) {
					return Authorization{
						TenantID:  "11111111-1111-4111-8111-111111111111",
						ActorID:   "22222222-2222-4222-8222-222222222222",
						ActorType: "customer", Capability: capability,
					}, nil
				},
				nil,
			)
			request := httptest.NewRequest(http.MethodPost, testCase.path, strings.NewReader(testCase.body))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
			}
			testCase.assert(t, provider)
			var envelope struct {
				Data ResolvedPlace `json:"data"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
				t.Fatal(err)
			}
			if envelope.Data.ProviderPlaceID != expected.ProviderPlaceID {
				t.Fatalf("response = %#v", envelope.Data)
			}
		})
	}
}

func TestLocationHTTPHandlerFailsClosedWithoutProviderOrAuthentication(t *testing.T) {
	t.Parallel()

	for name, handler := range map[string]*LocationHTTPHandler{
		"provider_missing": NewLocationHTTPHandler(
			nil,
			func(_ *http.Request, capability string) (Authorization, error) {
				return Authorization{Capability: capability}, nil
			},
			nil,
		),
		"authentication_missing": NewLocationHTTPHandler(
			&recordingLocationProvider{},
			func(*http.Request, string) (Authorization, error) {
				return Authorization{}, errors.New("denied")
			},
			nil,
		),
	} {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(
				http.MethodPost, locationAutocompletePath,
				strings.NewReader(`{"query":"Kottayam","session_token":"55555555-5555-4555-8555-555555555555"}`),
			)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != http.StatusServiceUnavailable &&
				response.Code != http.StatusForbidden {
				t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
			}
		})
	}
}

type recordingLocationProvider struct {
	autocomplete AutocompleteRequest
	details      PlaceDetailsRequest
	reverse      ReverseGeocodeRequest
	suggestions  []PlaceSuggestion
	resolved     ResolvedPlace
	err          error
}

func (provider *recordingLocationProvider) Autocomplete(
	_ context.Context,
	input AutocompleteRequest,
) ([]PlaceSuggestion, error) {
	provider.autocomplete = input
	return provider.suggestions, provider.err
}

func (provider *recordingLocationProvider) PlaceDetails(
	_ context.Context,
	input PlaceDetailsRequest,
) (ResolvedPlace, error) {
	provider.details = input
	return provider.resolved, provider.err
}

func (provider *recordingLocationProvider) ReverseGeocode(
	_ context.Context,
	input ReverseGeocodeRequest,
) (ResolvedPlace, error) {
	provider.reverse = input
	return provider.resolved, provider.err
}
