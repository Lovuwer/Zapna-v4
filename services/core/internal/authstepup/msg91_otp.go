package authstepup

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	defaultMSG91BaseURL = "https://api.msg91.com"
	maxMSG91BodyBytes   = 16 * 1024
)

var (
	ErrMSG91Configuration = errors.New("MSG91 OTP configuration unavailable")
	ErrMSG91Request       = errors.New("MSG91 OTP request invalid")
	ErrMSG91Unavailable   = errors.New("MSG91 OTP provider unavailable")
	ErrMSG91OTPInvalid    = errors.New("MSG91 OTP invalid")
	ErrMSG91OTPExpired    = errors.New("MSG91 OTP expired")

	msg91OTPCodePattern = regexp.MustCompile(`^[0-9]{4,8}$`)
	msg91TokenPattern   = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,256}$`)
)

type MSG91OTPConfig struct {
	BaseURL    string
	AuthKey    string
	WidgetID   string
	HTTPClient *http.Client
}

type MSG91SendResult struct {
	ProviderRequestID string
}

type MSG91OTPClient struct {
	baseURL    *url.URL
	authKey    string
	widgetID   string
	httpClient *http.Client
	normalizer IndiaPhoneNormalizer
}

type msg91OTPResponse struct {
	Type        string `json:"type"`
	Message     string `json:"message"`
	RequestID   string `json:"request_id"`
	AccessToken string `json:"access-token"`
}

func NewMSG91OTPClient(config MSG91OTPConfig) (*MSG91OTPClient, error) {
	baseURL := strings.TrimSpace(config.BaseURL)
	if baseURL == "" {
		baseURL = defaultMSG91BaseURL
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Scheme != "https" && parsed.Scheme != "http" ||
		parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, ErrMSG91Configuration
	}
	if parsed.Scheme != "https" && !isLoopbackMSG91Host(parsed.Hostname()) {
		return nil, ErrMSG91Configuration
	}
	authKey := strings.TrimSpace(config.AuthKey)
	widgetID := strings.TrimSpace(config.WidgetID)
	if len(authKey) < 16 || len(authKey) > 512 ||
		!safeMSG91ConfigurationValue(widgetID, 256) {
		return nil, ErrMSG91Configuration
	}
	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	// MSG91 requests carry the account auth key and OTP/phone material. Do not
	// allow net/http to replay either to a redirect target. Copy the caller's
	// client so this security policy does not mutate a shared client.
	client := *httpClient
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return &MSG91OTPClient{
		baseURL:    parsed,
		authKey:    authKey,
		widgetID:   widgetID,
		httpClient: &client,
		normalizer: NewIndiaPhoneNormalizer(),
	}, nil
}

func (c *MSG91OTPClient) SendOTP(ctx context.Context, phoneE164 string) (MSG91SendResult, error) {
	if c == nil || c.baseURL == nil || c.httpClient == nil {
		return MSG91SendResult{}, ErrMSG91Unavailable
	}
	phone, err := c.normalizer.Normalize(phoneE164)
	if err != nil {
		return MSG91SendResult{}, ErrMSG91Request
	}
	endpoint := c.endpoint("/api/v5/widget/sendOtp")
	payload := map[string]string{
		"widgetId":   c.widgetID,
		"identifier": strings.TrimPrefix(phone.E164, "+"),
	}

	response, err := c.do(ctx, endpoint, payload)
	if err != nil {
		return MSG91SendResult{}, err
	}
	if !strings.EqualFold(strings.TrimSpace(response.Type), "success") {
		return MSG91SendResult{}, classifyMSG91Failure(response.Message)
	}
	providerRequestID := strings.TrimSpace(response.RequestID)
	if providerRequestID == "" {
		providerRequestID = strings.TrimSpace(response.Message)
	}
	if !msg91TokenPattern.MatchString(providerRequestID) {
		return MSG91SendResult{}, ErrMSG91Unavailable
	}
	return MSG91SendResult{ProviderRequestID: providerRequestID}, nil
}

func (c *MSG91OTPClient) VerifyOTP(
	ctx context.Context,
	providerRequestID string,
	phoneE164 string,
	otpCode string,
) error {
	verifiedPhone, err := c.VerifyOTPIdentity(ctx, providerRequestID, otpCode)
	if err != nil {
		return err
	}
	expected, err := c.normalizer.Normalize(phoneE164)
	if err != nil {
		return ErrMSG91Request
	}
	if verifiedPhone.E164 != expected.E164 {
		return ErrMSG91OTPInvalid
	}
	return nil
}

// VerifyOTPIdentity verifies the provider proof and returns only the
// provider-attested normalized phone. Callers compare its keyed digest with
// the durable send decision; raw phone and provider tokens are never stored.
func (c *MSG91OTPClient) VerifyOTPIdentity(
	ctx context.Context,
	providerRequestID string,
	otpCode string,
) (NormalizedPhone, error) {
	if c == nil || c.baseURL == nil || c.httpClient == nil {
		return NormalizedPhone{}, ErrMSG91Unavailable
	}
	providerRequestID = strings.TrimSpace(providerRequestID)
	otpCode = strings.TrimSpace(otpCode)
	if !msg91TokenPattern.MatchString(providerRequestID) ||
		!msg91OTPCodePattern.MatchString(otpCode) {
		return NormalizedPhone{}, ErrMSG91Request
	}
	endpoint := c.endpoint("/api/v5/widget/verifyOtp")
	payload := map[string]string{
		"widgetId": c.widgetID,
		"reqId":    providerRequestID,
		"otp":      otpCode,
	}

	response, err := c.do(ctx, endpoint, payload)
	if err != nil {
		return NormalizedPhone{}, err
	}
	if !strings.EqualFold(strings.TrimSpace(response.Type), "success") {
		return NormalizedPhone{}, classifyMSG91Failure(response.Message)
	}
	accessToken := strings.TrimSpace(response.AccessToken)
	if accessToken == "" {
		accessToken = strings.TrimSpace(response.Message)
	}
	if !safeMSG91AccessToken(accessToken) {
		return NormalizedPhone{}, ErrMSG91Unavailable
	}
	verified, err := c.do(
		ctx,
		c.endpoint("/api/v5/widget/verifyAccessToken"),
		map[string]string{"access-token": accessToken},
	)
	if err != nil {
		return NormalizedPhone{}, err
	}
	if !strings.EqualFold(strings.TrimSpace(verified.Type), "success") {
		return NormalizedPhone{}, classifyMSG91Failure(verified.Message)
	}
	phone, err := c.normalizer.Normalize("+" + strings.TrimSpace(verified.Message))
	if err != nil {
		return NormalizedPhone{}, ErrMSG91OTPInvalid
	}
	return phone, nil
}

func (c *MSG91OTPClient) do(
	ctx context.Context,
	endpoint url.URL,
	payload map[string]string,
) (msg91OTPResponse, error) {
	requestBody, err := json.Marshal(payload)
	if err != nil {
		return msg91OTPResponse{}, ErrMSG91Unavailable
	}
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint.String(),
		bytes.NewReader(requestBody),
	)
	if err != nil {
		return msg91OTPResponse{}, ErrMSG91Unavailable
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("authkey", c.authKey)
	response, err := c.httpClient.Do(request)
	if err != nil {
		return msg91OTPResponse{}, ErrMSG91Unavailable
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, maxMSG91BodyBytes+1))
	if err != nil || len(body) > maxMSG91BodyBytes {
		return msg91OTPResponse{}, ErrMSG91Unavailable
	}
	var decoded msg91OTPResponse
	if len(body) == 0 || json.Unmarshal(body, &decoded) != nil {
		return msg91OTPResponse{}, ErrMSG91Unavailable
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return msg91OTPResponse{}, classifyMSG91Failure(decoded.Message)
	}
	return decoded, nil
}

func (c *MSG91OTPClient) endpoint(path string) url.URL {
	endpoint := *c.baseURL
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + path
	endpoint.RawPath = ""
	return endpoint
}

func classifyMSG91Failure(message string) error {
	message = strings.ToLower(strings.TrimSpace(message))
	switch {
	case strings.Contains(message, "expir"):
		return ErrMSG91OTPExpired
	case strings.Contains(message, "not match"),
		strings.Contains(message, "invalid otp"),
		strings.Contains(message, "incorrect otp"),
		strings.Contains(message, "wrong otp"):
		return ErrMSG91OTPInvalid
	default:
		return ErrMSG91Unavailable
	}
}

func safeMSG91ConfigurationValue(value string, maximum int) bool {
	value = strings.TrimSpace(value)
	return value != "" && len(value) <= maximum && !strings.ContainsAny(value, "\r\n\t")
}

func safeMSG91AccessToken(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) < 32 || len(value) > 4096 {
		return false
	}
	for _, character := range value {
		if character >= 'a' && character <= 'z' ||
			character >= 'A' && character <= 'Z' ||
			character >= '0' && character <= '9' ||
			character == '-' || character == '_' || character == '.' {
			continue
		}
		return false
	}
	return true
}

func isLoopbackMSG91Host(host string) bool {
	host = strings.TrimSpace(strings.ToLower(host))
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}
