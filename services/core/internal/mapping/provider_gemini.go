package mapping

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

const (
	geminiHost             = "generativelanguage.googleapis.com"
	maxGeminiResponseBytes = 1 << 20
)

type GeminiConfig struct {
	Model         string
	AllowedModels []string
	APIKey        string
	Timeout       time.Duration
	Transport     http.RoundTripper
}

type GeminiProvider struct {
	model  string
	apiKey string
	client *http.Client
}

func NewGeminiProvider(config GeminiConfig) (*GeminiProvider, error) {
	if config.Model == "" || !slices.Contains(config.AllowedModels, config.Model) ||
		strings.TrimSpace(config.APIKey) == "" {
		return nil, ErrProviderConfiguration
	}
	endpoint := geminiEndpoint(config.Model)
	if err := validateGeminiEndpoint(endpoint, config.AllowedModels); err != nil {
		return nil, err
	}
	timeout := config.Timeout
	if timeout <= 0 || timeout > 30*time.Second {
		return nil, ErrProviderConfiguration
	}
	transport := config.Transport
	if transport == nil {
		transport = secureGeminiTransport()
	}
	return &GeminiProvider{
		model: config.Model, apiKey: config.APIKey,
		client: &http.Client{
			Transport: transport, Timeout: timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

func (*GeminiProvider) Key() ProviderKey { return ProviderGemini }

func (provider *GeminiProvider) Suggest(ctx context.Context, input ProviderInput) ([]Suggestion, error) {
	if provider == nil || provider.client == nil {
		return nil, ErrProviderConfiguration
	}
	if err := ValidatePromptInput(input); err != nil {
		return nil, err
	}
	endpoint := geminiEndpoint(provider.model)
	if err := validateGeminiEndpoint(endpoint, []string{provider.model}); err != nil {
		return nil, err
	}
	inputJSON, err := json.Marshal(input)
	if err != nil {
		return nil, ErrProviderConfiguration
	}
	requestBody, err := json.Marshal(map[string]any{
		"contents": []any{map[string]any{
			"role": "user",
			"parts": []any{map[string]string{
				"text": "Return only the required JSON schema for these scrubbed mapping columns:\n" + string(inputJSON),
			}},
		}},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
		},
	})
	if err != nil {
		return nil, ErrProviderConfiguration
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(requestBody))
	if err != nil {
		return nil, ErrProviderConfiguration
	}
	if err := validateGeminiEndpoint(request.URL, []string{provider.model}); err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("x-goog-api-key", provider.apiKey)
	response, err := provider.client.Do(request)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return nil, ErrProviderTimeout
		}
		return nil, ErrProviderUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, ErrProviderUnavailable
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, maxGeminiResponseBytes+1))
	if err != nil || len(raw) > maxGeminiResponseBytes {
		return nil, ErrStructuredOutputInvalid
	}
	structured, err := extractGeminiStructuredText(raw)
	if err != nil {
		return nil, err
	}
	return DecodeStructuredOutput(structured, input)
}

func geminiEndpoint(model string) *url.URL {
	return &url.URL{
		Scheme: "https", Host: geminiHost,
		Path: "/v1beta/models/" + model + ":generateContent",
	}
}

func validateGeminiEndpoint(endpoint *url.URL, allowedModels []string) error {
	if endpoint == nil || endpoint.Scheme != "https" || endpoint.Host != geminiHost ||
		endpoint.Hostname() != geminiHost || endpoint.Port() != "" ||
		endpoint.User != nil || endpoint.RawQuery != "" || endpoint.Fragment != "" ||
		endpoint.RawPath != "" || net.ParseIP(endpoint.Hostname()) != nil {
		return ErrProviderConfiguration
	}
	const prefix = "/v1beta/models/"
	const suffix = ":generateContent"
	if !strings.HasPrefix(endpoint.Path, prefix) || !strings.HasSuffix(endpoint.Path, suffix) {
		return ErrProviderConfiguration
	}
	model := strings.TrimSuffix(strings.TrimPrefix(endpoint.Path, prefix), suffix)
	if model == "" || strings.ContainsAny(model, "/\\%?#@") ||
		!slices.Contains(allowedModels, model) {
		return ErrProviderConfiguration
	}
	return nil
}

func secureGeminiTransport() *http.Transport {
	dialer := &net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}
	return &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil || host != geminiHost || port != "443" {
				return nil, ErrProviderConfiguration
			}
			addresses, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil || len(addresses) == 0 {
				return nil, ErrProviderUnavailable
			}
			for _, address := range addresses {
				if unsafeProviderIP(address.IP) {
					return nil, ErrProviderConfiguration
				}
			}
			return dialer.DialContext(ctx, network, net.JoinHostPort(addresses[0].IP.String(), port))
		},
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
		ForceAttemptHTTP2:     true,
	}
}

func unsafeProviderIP(ip net.IP) bool {
	return ip == nil || ip.IsUnspecified() || ip.IsLoopback() || ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast()
}

func extractGeminiStructuredText(raw []byte) ([]byte, error) {
	var envelope struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil ||
		len(envelope.Candidates) != 1 ||
		len(envelope.Candidates[0].Content.Parts) != 1 ||
		envelope.Candidates[0].Content.Parts[0].Text == "" {
		return nil, ErrStructuredOutputInvalid
	}
	return []byte(envelope.Candidates[0].Content.Parts[0].Text), nil
}
