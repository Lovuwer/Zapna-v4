package authstepup

import (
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
	defaultMSG91BaseURL = "https://control.msg91.com"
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
	TemplateID string
	HTTPClient *http.Client
}

type MSG91SendResult struct {
	ProviderRequestID string
}

type MSG91OTPClient struct {
	baseURL    *url.URL
	authKey    string
	templateID string
	httpClient *http.Client
	normalizer IndiaPhoneNormalizer
}

type msg91OTPResponse struct {
	Type      string `json:"type"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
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
	authKey := strings.TrimSpace(config.AuthKey)
	templateID := strings.TrimSpace(config.TemplateID)
	if len(authKey) < 16 || len(authKey) > 512 ||
		!safeMSG91ConfigurationValue(templateID, 256) {
		return nil, ErrMSG91Configuration
	}
	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	return &MSG91OTPClient{
		baseURL:    parsed,
		authKey:    authKey,
		templateID: templateID,
		httpClient: httpClient,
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
	endpoint := c.endpoint("/api/v5/otp")
	query := endpoint.Query()
	query.Set("template_id", c.templateID)
	query.Set("mobile", strings.TrimPrefix(phone.E164, "+"))
	endpoint.RawQuery = query.Encode()

	response, err := c.do(ctx, http.MethodPost, endpoint)
	if err != nil {
		return MSG91SendResult{}, err
	}
	if !strings.EqualFold(strings.TrimSpace(response.Type), "success") {
		return MSG91SendResult{}, classifyMSG91Failure(response.Message)
	}
	providerRequestID := strings.TrimSpace(response.RequestID)
	if !msg91TokenPattern.MatchString(providerRequestID) {
		return MSG91SendResult{}, ErrMSG91Unavailable
	}
	return MSG91SendResult{ProviderRequestID: providerRequestID}, nil
}

func (c *MSG91OTPClient) VerifyOTP(ctx context.Context, phoneE164 string, otpCode string) error {
	if c == nil || c.baseURL == nil || c.httpClient == nil {
		return ErrMSG91Unavailable
	}
	phone, err := c.normalizer.Normalize(phoneE164)
	otpCode = strings.TrimSpace(otpCode)
	if err != nil || !msg91OTPCodePattern.MatchString(otpCode) {
		return ErrMSG91Request
	}
	endpoint := c.endpoint("/api/v5/otp/verify")
	query := endpoint.Query()
	query.Set("otp", otpCode)
	query.Set("mobile", strings.TrimPrefix(phone.E164, "+"))
	endpoint.RawQuery = query.Encode()

	response, err := c.do(ctx, http.MethodGet, endpoint)
	if err != nil {
		return err
	}
	if !strings.EqualFold(strings.TrimSpace(response.Type), "success") {
		return classifyMSG91Failure(response.Message)
	}
	return nil
}

func (c *MSG91OTPClient) do(ctx context.Context, method string, endpoint url.URL) (msg91OTPResponse, error) {
	request, err := http.NewRequestWithContext(ctx, method, endpoint.String(), nil)
	if err != nil {
		return msg91OTPResponse{}, ErrMSG91Unavailable
	}
	request.Header.Set("Accept", "application/json")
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
