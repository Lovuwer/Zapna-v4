package serviceability

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
)

const (
	googlePlacesBaseURL   = "https://places.googleapis.com"
	googleGeocodeBaseURL  = "https://geocode.googleapis.com"
	googleProviderMaxBody = 128 << 10

	googleAutocompleteFieldMask = "suggestions.placePrediction.placeId," +
		"suggestions.placePrediction.text.text," +
		"suggestions.placePrediction.structuredFormat.mainText.text," +
		"suggestions.placePrediction.structuredFormat.secondaryText.text"
	googlePlaceDetailsFieldMask   = "id,formattedAddress,location,addressComponents"
	googleReverseGeocodeFieldMask = "results.placeId,results.formattedAddress," +
		"results.location,results.addressComponents"
)

var (
	ErrLocationProviderConfiguration  = errors.New("serviceability.location_provider_configuration")
	ErrLocationProviderInvalidRequest = errors.New("serviceability.location_provider_invalid_request")
	ErrLocationProviderUnavailable    = errors.New("serviceability.location_provider_unavailable")
	ErrLocationProviderResponse       = errors.New("serviceability.location_provider_response_invalid")
)

type GoogleLocationProviderConfig struct {
	APIKey  string
	Timeout time.Duration
}

type GoogleLocationProvider struct {
	apiKey         string
	client         *http.Client
	placesBaseURL  *url.URL
	geocodeBaseURL *url.URL
}

type AutocompleteRequest struct {
	Query        string
	SessionToken string
}

type PlaceDetailsRequest struct {
	PlaceID      string
	SessionToken string
}

type ReverseGeocodeRequest struct {
	LatitudeE7  int32
	LongitudeE7 int32
}

type PlaceSuggestion struct {
	PlaceID       string `json:"place_id"`
	PrimaryText   string `json:"primary_text"`
	SecondaryText string `json:"secondary_text"`
	FullText      string `json:"full_text"`
}

type ResolvedPlace struct {
	ProviderPlaceID  string `json:"provider_place_id"`
	FormattedAddress string `json:"formatted_address"`
	AddressLine1     string `json:"address_line_1"`
	AddressLine2     string `json:"address_line_2,omitempty"`
	City             string `json:"city"`
	State            string `json:"state"`
	PostalCode       string `json:"postal_code"`
	LatitudeE7       int32  `json:"latitude_e7"`
	LongitudeE7      int32  `json:"longitude_e7"`
}

type LocationProvider interface {
	Autocomplete(context.Context, AutocompleteRequest) ([]PlaceSuggestion, error)
	PlaceDetails(context.Context, PlaceDetailsRequest) (ResolvedPlace, error)
	ReverseGeocode(context.Context, ReverseGeocodeRequest) (ResolvedPlace, error)
}

func NewGoogleLocationProvider(config GoogleLocationProviderConfig) (*GoogleLocationProvider, error) {
	apiKey := strings.TrimSpace(config.APIKey)
	if apiKey == "" || config.Timeout <= 0 || config.Timeout > 30*time.Second {
		return nil, ErrLocationProviderConfiguration
	}
	places, err := url.Parse(googlePlacesBaseURL)
	if err != nil {
		return nil, ErrLocationProviderConfiguration
	}
	geocode, err := url.Parse(googleGeocodeBaseURL)
	if err != nil {
		return nil, ErrLocationProviderConfiguration
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{
		Timeout:   min(config.Timeout, 5*time.Second),
		KeepAlive: 30 * time.Second,
	}).DialContext
	transport.ResponseHeaderTimeout = config.Timeout
	transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	return &GoogleLocationProvider{
		apiKey: apiKey,
		client: &http.Client{
			Transport: transport,
			Timeout:   config.Timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		placesBaseURL: places, geocodeBaseURL: geocode,
	}, nil
}

func (provider *GoogleLocationProvider) Autocomplete(
	ctx context.Context,
	input AutocompleteRequest,
) ([]PlaceSuggestion, error) {
	query := strings.TrimSpace(input.Query)
	sessionToken := strings.TrimSpace(input.SessionToken)
	if provider == nil || provider.client == nil || !validSearchInput(query) ||
		!validSessionToken(sessionToken) {
		return nil, ErrLocationProviderInvalidRequest
	}
	endpoint := *provider.placesBaseURL
	endpoint.Path = "/v1/places:autocomplete"
	body := map[string]any{
		"input":               query,
		"includedRegionCodes": []string{"in"},
		"languageCode":        "en",
		"regionCode":          "in",
		"sessionToken":        sessionToken,
	}
	var response struct {
		Suggestions []struct {
			PlacePrediction struct {
				PlaceID string `json:"placeId"`
				Text    struct {
					Text string `json:"text"`
				} `json:"text"`
				StructuredFormat struct {
					MainText struct {
						Text string `json:"text"`
					} `json:"mainText"`
					SecondaryText struct {
						Text string `json:"text"`
					} `json:"secondaryText"`
				} `json:"structuredFormat"`
			} `json:"placePrediction"`
		} `json:"suggestions"`
	}
	if err := provider.executeJSON(
		ctx, http.MethodPost, endpoint.String(), body,
		googleAutocompleteFieldMask, &response,
	); err != nil {
		return nil, err
	}
	if len(response.Suggestions) > 5 {
		return nil, ErrLocationProviderResponse
	}
	result := make([]PlaceSuggestion, 0, len(response.Suggestions))
	for _, suggestion := range response.Suggestions {
		prediction := suggestion.PlacePrediction
		item := PlaceSuggestion{
			PlaceID:       strings.TrimSpace(prediction.PlaceID),
			PrimaryText:   strings.TrimSpace(prediction.StructuredFormat.MainText.Text),
			SecondaryText: strings.TrimSpace(prediction.StructuredFormat.SecondaryText.Text),
			FullText:      strings.TrimSpace(prediction.Text.Text),
		}
		if !validPlaceID(item.PlaceID) ||
			!validProviderText(item.PrimaryText, 180, true) ||
			!validProviderText(item.SecondaryText, 256, false) ||
			!validProviderText(item.FullText, 320, true) {
			return nil, ErrLocationProviderResponse
		}
		result = append(result, item)
	}
	return result, nil
}

func (provider *GoogleLocationProvider) PlaceDetails(
	ctx context.Context,
	input PlaceDetailsRequest,
) (ResolvedPlace, error) {
	placeID := strings.TrimSpace(input.PlaceID)
	sessionToken := strings.TrimSpace(input.SessionToken)
	if provider == nil || provider.client == nil || !validPlaceID(placeID) ||
		!validSessionToken(sessionToken) {
		return ResolvedPlace{}, ErrLocationProviderInvalidRequest
	}
	endpoint := *provider.placesBaseURL
	endpoint.Path = "/v1/places/" + placeID
	query := endpoint.Query()
	query.Set("languageCode", "en")
	query.Set("regionCode", "in")
	query.Set("sessionToken", sessionToken)
	endpoint.RawQuery = query.Encode()
	var response googlePlacePayload
	if err := provider.executeJSON(
		ctx, http.MethodGet, endpoint.String(), nil,
		googlePlaceDetailsFieldMask, &response,
	); err != nil {
		return ResolvedPlace{}, err
	}
	return resolvedGooglePlace(response)
}

func (provider *GoogleLocationProvider) ReverseGeocode(
	ctx context.Context,
	input ReverseGeocodeRequest,
) (ResolvedPlace, error) {
	if provider == nil || provider.client == nil ||
		!validCoordinates(input.LatitudeE7, input.LongitudeE7) {
		return ResolvedPlace{}, ErrLocationProviderInvalidRequest
	}
	endpoint := *provider.geocodeBaseURL
	latitude := strconv.FormatFloat(float64(input.LatitudeE7)/1e7, 'f', -1, 64)
	longitude := strconv.FormatFloat(float64(input.LongitudeE7)/1e7, 'f', -1, 64)
	endpoint.Path = "/v4/geocode/location/" + latitude + "," + longitude
	query := endpoint.Query()
	query.Set("languageCode", "en")
	query.Set("regionCode", "in")
	endpoint.RawQuery = query.Encode()
	var response googleReverseGeocodePayload
	if err := provider.executeJSON(
		ctx, http.MethodGet, endpoint.String(), nil,
		googleReverseGeocodeFieldMask, &response,
	); err != nil {
		return ResolvedPlace{}, err
	}
	if len(response) == 0 {
		return ResolvedPlace{}, ErrLocationProviderResponse
	}
	return resolvedGooglePlace(response[0])
}

type googlePlacePayload struct {
	ID                string                   `json:"id"`
	PlaceID           string                   `json:"placeId"`
	FormattedAddress  string                   `json:"formattedAddress"`
	Location          *googleLocation          `json:"location"`
	AddressComponents []googleAddressComponent `json:"addressComponents"`
}

type googleReverseGeocodePayload []googlePlacePayload

func (response *googleReverseGeocodePayload) UnmarshalJSON(raw []byte) error {
	var direct []googlePlacePayload
	if err := json.Unmarshal(raw, &direct); err == nil {
		*response = direct
		return nil
	}

	var envelope struct {
		Results []googlePlacePayload `json:"results"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return err
	}
	*response = envelope.Results
	return nil
}

type googleLocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type googleAddressComponent struct {
	LongText  string   `json:"longText"`
	ShortText string   `json:"shortText"`
	Types     []string `json:"types"`
}

func resolvedGooglePlace(payload googlePlacePayload) (ResolvedPlace, error) {
	placeID := strings.TrimSpace(payload.ID)
	if placeID == "" {
		placeID = strings.TrimSpace(payload.PlaceID)
	}
	if payload.Location == nil {
		return ResolvedPlace{}, ErrLocationProviderResponse
	}
	latitudeE7, latitudeOK := coordinateE7(payload.Location.Latitude, 90)
	longitudeE7, longitudeOK := coordinateE7(payload.Location.Longitude, 180)
	components := googleComponentIndex(payload.AddressComponents)
	if !validPlaceID(placeID) || !latitudeOK || !longitudeOK ||
		!strings.EqualFold(components.short("country"), "IN") {
		return ResolvedPlace{}, ErrLocationProviderResponse
	}

	addressLine1 := joinAddressParts(
		components.long("subpremise"),
		components.long("premise"),
		components.long("street_number"),
		components.long("route"),
	)
	if addressLine1 == "" {
		addressLine1 = firstNonBlank(
			components.long("sublocality_level_1"),
			components.long("neighborhood"),
			firstFormattedAddressPart(payload.FormattedAddress),
		)
	}
	city := firstNonBlank(
		components.long("locality"),
		components.long("postal_town"),
		components.long("administrative_area_level_3"),
		components.long("administrative_area_level_2"),
	)
	addressLine2 := joinAddressParts(
		distinctAddressPart(components.long("sublocality_level_1"), addressLine1, city),
		distinctAddressPart(components.long("sublocality_level_2"), addressLine1, city),
		distinctAddressPart(components.long("neighborhood"), addressLine1, city),
	)
	result := ResolvedPlace{
		ProviderPlaceID:  placeID,
		FormattedAddress: strings.TrimSpace(payload.FormattedAddress),
		AddressLine1:     addressLine1,
		AddressLine2:     addressLine2,
		City:             city,
		State:            components.long("administrative_area_level_1"),
		PostalCode:       components.long("postal_code"),
		LatitudeE7:       latitudeE7,
		LongitudeE7:      longitudeE7,
	}
	if !validProviderText(result.FormattedAddress, 320, true) ||
		!validProviderText(result.AddressLine1, 180, true) ||
		!validProviderText(result.AddressLine2, 180, false) ||
		!validProviderText(result.City, 100, false) ||
		!validProviderText(result.State, 100, false) ||
		(result.PostalCode != "" && !validIndianPostalCode(result.PostalCode)) {
		return ResolvedPlace{}, ErrLocationProviderResponse
	}
	return result, nil
}

func (provider *GoogleLocationProvider) executeJSON(
	ctx context.Context,
	method string,
	endpoint string,
	body any,
	fieldMask string,
	output any,
) error {
	if ctx == nil {
		return ErrLocationProviderInvalidRequest
	}
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return ErrLocationProviderInvalidRequest
		}
		reader = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return ErrLocationProviderInvalidRequest
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("X-Goog-Api-Key", provider.apiKey)
	request.Header.Set("X-Goog-FieldMask", fieldMask)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := provider.client.Do(request)
	if err != nil {
		return ErrLocationProviderUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return ErrLocationProviderUnavailable
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, googleProviderMaxBody+1))
	if err != nil {
		return ErrLocationProviderUnavailable
	}
	if len(raw) == 0 || len(raw) > googleProviderMaxBody ||
		json.Unmarshal(raw, output) != nil {
		return ErrLocationProviderResponse
	}
	return nil
}

type googleComponents map[string]googleAddressComponent

func googleComponentIndex(components []googleAddressComponent) googleComponents {
	indexed := make(googleComponents, len(components))
	for _, component := range components {
		for _, componentType := range component.Types {
			if _, exists := indexed[componentType]; !exists {
				indexed[componentType] = component
			}
		}
	}
	return indexed
}

func (components googleComponents) long(componentType string) string {
	return strings.TrimSpace(components[componentType].LongText)
}

func (components googleComponents) short(componentType string) string {
	return strings.TrimSpace(components[componentType].ShortText)
}

func validSearchInput(value string) bool {
	return validProviderText(value, 120, true) && len([]rune(value)) >= 2
}

func validSessionToken(value string) bool {
	parsed, err := uuid.Parse(value)
	return err == nil && parsed != uuid.Nil
}

func validPlaceID(value string) bool {
	if len(value) < 5 || len(value) > 256 {
		return false
	}
	for _, character := range value {
		if (character >= 'a' && character <= 'z') ||
			(character >= 'A' && character <= 'Z') ||
			(character >= '0' && character <= '9') ||
			character == '-' || character == '_' {
			continue
		}
		return false
	}
	return true
}

func validProviderText(value string, maximum int, required bool) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return !required
	}
	if len([]rune(value)) > maximum {
		return false
	}
	return strings.IndexFunc(value, unicode.IsControl) < 0
}

func validCoordinates(latitudeE7, longitudeE7 int32) bool {
	return latitudeE7 >= -900000000 && latitudeE7 <= 900000000 &&
		longitudeE7 >= -1800000000 && longitudeE7 <= 1800000000
}

func coordinateE7(value float64, maximum float64) (int32, bool) {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < -maximum || value > maximum {
		return 0, false
	}
	scaled := math.Round(value * 1e7)
	if scaled < math.MinInt32 || scaled > math.MaxInt32 {
		return 0, false
	}
	return int32(scaled), true
}

func validIndianPostalCode(value string) bool {
	if len(value) != 6 {
		return false
	}
	for _, character := range value {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}

func joinAddressParts(values ...string) string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		duplicate := false
		for _, current := range result {
			if strings.EqualFold(current, value) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			result = append(result, value)
		}
	}
	return strings.Join(result, " ")
}

func distinctAddressPart(value string, excluded ...string) string {
	value = strings.TrimSpace(value)
	for _, other := range excluded {
		if strings.EqualFold(value, strings.TrimSpace(other)) {
			return ""
		}
	}
	return value
}

func firstNonBlank(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func firstFormattedAddressPart(value string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(value), ",")
	return strings.TrimSpace(first)
}
