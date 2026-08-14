package serviceability

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestGoogleLocationProviderAutocompleteUsesNewPlacesContract(t *testing.T) {
	t.Parallel()

	var requestBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/places:autocomplete" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("X-Goog-Api-Key"); got != "test-google-key" {
			t.Fatalf("api key header = %q", got)
		}
		if got := r.Header.Get("X-Goog-FieldMask"); got != googleAutocompleteFieldMask {
			t.Fatalf("field mask = %q", got)
		}
		if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
		  "suggestions": [{
		    "placePrediction": {
		      "placeId": "ChIJpilot",
		      "text": {"text": "Kanjikuzhy, Kottayam, Kerala, India"},
		      "structuredFormat": {
		        "mainText": {"text": "Kanjikuzhy"},
		        "secondaryText": {"text": "Kottayam, Kerala, India"}
		      }
		    }
		  }]
		}`))
	}))
	defer server.Close()

	provider := googleProviderForTest(t, server)
	result, err := provider.Autocomplete(context.Background(), AutocompleteRequest{
		Query: "Kanjikuzhy", SessionToken: "11111111-1111-4111-8111-111111111111",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].PlaceID != "ChIJpilot" ||
		result[0].PrimaryText != "Kanjikuzhy" ||
		result[0].SecondaryText != "Kottayam, Kerala, India" {
		t.Fatalf("unexpected suggestions %#v", result)
	}
	if requestBody["input"] != "Kanjikuzhy" ||
		requestBody["sessionToken"] != "11111111-1111-4111-8111-111111111111" ||
		requestBody["languageCode"] != "en" ||
		requestBody["regionCode"] != "in" {
		t.Fatalf("unexpected request body %#v", requestBody)
	}
	regions, ok := requestBody["includedRegionCodes"].([]any)
	if !ok || len(regions) != 1 || regions[0] != "in" {
		t.Fatalf("included regions = %#v", requestBody["includedRegionCodes"])
	}
}

func TestGoogleLocationProviderPlaceDetailsReturnsEditableIndianAddress(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/places/ChIJpilot" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if r.URL.Query().Get("sessionToken") != "22222222-2222-4222-8222-222222222222" ||
			r.URL.Query().Get("languageCode") != "en" ||
			r.URL.Query().Get("regionCode") != "in" {
			t.Fatalf("unexpected query %s", r.URL.RawQuery)
		}
		if got := r.Header.Get("X-Goog-FieldMask"); got != googlePlaceDetailsFieldMask {
			t.Fatalf("field mask = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
		  "id": "ChIJpilot",
		  "formattedAddress": "12 Market Road, Kanjikuzhy, Kottayam, Kerala 686004, India",
		  "location": {"latitude": 9.5916, "longitude": 76.5222},
		  "addressComponents": [
		    {"longText":"12","shortText":"12","types":["street_number"]},
		    {"longText":"Market Road","shortText":"Market Rd","types":["route"]},
		    {"longText":"Kanjikuzhy","shortText":"Kanjikuzhy","types":["sublocality_level_1","political"]},
		    {"longText":"Kottayam","shortText":"Kottayam","types":["locality","political"]},
		    {"longText":"Kerala","shortText":"KL","types":["administrative_area_level_1","political"]},
		    {"longText":"India","shortText":"IN","types":["country","political"]},
		    {"longText":"686004","shortText":"686004","types":["postal_code"]}
		  ]
		}`))
	}))
	defer server.Close()

	provider := googleProviderForTest(t, server)
	result, err := provider.PlaceDetails(context.Background(), PlaceDetailsRequest{
		PlaceID: "ChIJpilot", SessionToken: "22222222-2222-4222-8222-222222222222",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.ProviderPlaceID != "ChIJpilot" ||
		result.AddressLine1 != "12 Market Road" ||
		result.AddressLine2 != "Kanjikuzhy" ||
		result.City != "Kottayam" ||
		result.State != "Kerala" ||
		result.PostalCode != "686004" ||
		result.LatitudeE7 != 95916000 ||
		result.LongitudeE7 != 765222000 {
		t.Fatalf("unexpected place %#v", result)
	}
}

func TestGoogleLocationProviderReverseGeocodesConfirmedPin(t *testing.T) {
	t.Parallel()

	const place = `{
	  "placeId": "ChIJpin",
	  "formattedAddress": "Kanjikuzhy, Kottayam, Kerala 686004, India",
	  "location": {"latitude": 9.5916, "longitude": 76.5222},
	  "addressComponents": [
	    {"longText":"Kanjikuzhy","shortText":"Kanjikuzhy","types":["sublocality_level_1","political"]},
	    {"longText":"Kottayam","shortText":"Kottayam","types":["locality","political"]},
	    {"longText":"Kerala","shortText":"KL","types":["administrative_area_level_1","political"]},
	    {"longText":"India","shortText":"IN","types":["country","political"]},
	    {"longText":"686004","shortText":"686004","types":["postal_code"]}
	  ]
	}`
	for _, testCase := range []struct {
		name string
		body string
	}{
		{name: "live v4 array", body: `[` + place + `]`},
		{name: "legacy results envelope", body: `{"results":[` + place + `]}`},
	} {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet ||
					!strings.HasPrefix(r.URL.Path, "/v4/geocode/location/9.5916,76.5222") {
					t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				if r.URL.Query().Get("languageCode") != "en" || r.URL.Query().Get("regionCode") != "in" {
					t.Fatalf("unexpected query %s", r.URL.RawQuery)
				}
				if got := r.Header.Get("X-Goog-FieldMask"); got != googleReverseGeocodeFieldMask {
					t.Fatalf("field mask = %q", got)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(testCase.body))
			}))
			defer server.Close()

			provider := googleProviderForTest(t, server)
			result, err := provider.ReverseGeocode(context.Background(), ReverseGeocodeRequest{
				LatitudeE7: 95916000, LongitudeE7: 765222000,
			})
			if err != nil {
				t.Fatal(err)
			}
			if result.ProviderPlaceID != "ChIJpin" || result.AddressLine1 != "Kanjikuzhy" ||
				result.City != "Kottayam" || result.PostalCode != "686004" {
				t.Fatalf("unexpected reverse result %#v", result)
			}
		})
	}
}

func TestGoogleLocationProviderFailsClosedForNonIndianOrMalformedResults(t *testing.T) {
	t.Parallel()

	for name, body := range map[string]string{
		"non_indian": `{
		  "id":"ChIJoutside",
		  "formattedAddress":"Mountain View, California, USA",
		  "location":{"latitude":37.422,"longitude":-122.084},
		  "addressComponents":[
		    {"longText":"United States","shortText":"US","types":["country","political"]}
		  ]
		}`,
		"missing_location": `{
		  "id":"ChIJbroken",
		  "formattedAddress":"Kottayam, Kerala, India",
		  "addressComponents":[
		    {"longText":"India","shortText":"IN","types":["country","political"]}
		  ]
		}`,
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(body))
			}))
			defer server.Close()
			provider := googleProviderForTest(t, server)
			_, err := provider.PlaceDetails(context.Background(), PlaceDetailsRequest{
				PlaceID: "ChIJpilot", SessionToken: "33333333-3333-4333-8333-333333333333",
			})
			if !errors.Is(err, ErrLocationProviderResponse) {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func TestNewGoogleLocationProviderRequiresKeyAndBoundedTimeout(t *testing.T) {
	t.Parallel()

	for _, config := range []GoogleLocationProviderConfig{
		{},
		{APIKey: "key", Timeout: 0},
		{APIKey: "key", Timeout: 31 * time.Second},
	} {
		if _, err := NewGoogleLocationProvider(config); !errors.Is(err, ErrLocationProviderConfiguration) {
			t.Fatalf("config %#v error = %v", config, err)
		}
	}
	if _, err := NewGoogleLocationProvider(GoogleLocationProviderConfig{
		APIKey: "key", Timeout: 5 * time.Second,
	}); err != nil {
		t.Fatal(err)
	}
}

func googleProviderForTest(t *testing.T, server *httptest.Server) *GoogleLocationProvider {
	t.Helper()
	endpoint, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	return &GoogleLocationProvider{
		apiKey:         "test-google-key",
		client:         server.Client(),
		placesBaseURL:  endpoint,
		geocodeBaseURL: endpoint,
	}
}
