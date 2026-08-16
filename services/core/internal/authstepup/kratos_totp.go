package authstepup

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

const kratosTOTPResponseLimit = 1 << 20

var (
	totpCodePattern   = regexp.MustCompile(`^[0-9]{6}$`)
	totpSecretPattern = regexp.MustCompile(`^[A-Z2-7]{16,128}$`)
)

type TOTPEnrollmentStartResponse struct {
	EnrollmentID     string `json:"enrollment_id"`
	ProvisioningURI  string `json:"provisioning_uri"`
	ExpiresInSeconds int    `json:"expires_in_seconds"`
}

type KratosTOTPProvider struct {
	PublicURL string
	Client    *http.Client
	Now       func() time.Time
}

func (p KratosTOTPProvider) StartEnrollment(ctx context.Context, rawSessionEvidence string) (TOTPEnrollmentStartResponse, error) {
	token, err := kratosSessionToken(rawSessionEvidence)
	if err != nil {
		return TOTPEnrollmentStartResponse{}, err
	}
	endpoint, err := joinKratosURL(p.PublicURL, "/self-service/settings/api")
	if err != nil {
		return TOTPEnrollmentStartResponse{}, err
	}
	body, err := p.requestJSON(ctx, http.MethodGet, endpoint, token, nil)
	if err != nil {
		return TOTPEnrollmentStartResponse{}, err
	}
	var flow struct {
		ID        string    `json:"id"`
		ExpiresAt time.Time `json:"expires_at"`
		UI        struct {
			Nodes []struct {
				Attributes struct {
					ID   string `json:"id"`
					Text struct {
						Context struct {
							Secret string `json:"secret"`
						} `json:"context"`
					} `json:"text"`
				} `json:"attributes"`
			} `json:"nodes"`
		} `json:"ui"`
	}
	if json.Unmarshal(body, &flow) != nil || uuid.Validate(flow.ID) != nil {
		return TOTPEnrollmentStartResponse{}, errors.New("Kratos TOTP enrollment response invalid")
	}
	secret := ""
	for _, node := range flow.UI.Nodes {
		if node.Attributes.ID == "totp_secret_key" {
			secret = strings.TrimSpace(node.Attributes.Text.Context.Secret)
			break
		}
	}
	if !totpSecretPattern.MatchString(secret) {
		return TOTPEnrollmentStartResponse{}, errors.New("Kratos TOTP enrollment response invalid")
	}
	now := time.Now().UTC()
	if p.Now != nil {
		now = p.Now().UTC()
	}
	expiresIn := int(flow.ExpiresAt.Sub(now).Seconds())
	if expiresIn < 1 || expiresIn > 3600 {
		return TOTPEnrollmentStartResponse{}, errors.New("Kratos TOTP enrollment response expired")
	}
	provisioningURI := "otpauth://totp/" + url.PathEscape("Zapna Pilot") +
		"?secret=" + url.QueryEscape(secret) + "&issuer=" + url.QueryEscape("Zapna") +
		"&algorithm=SHA1&digits=6&period=30"
	return TOTPEnrollmentStartResponse{
		EnrollmentID:     flow.ID,
		ProvisioningURI:  provisioningURI,
		ExpiresInSeconds: expiresIn,
	}, nil
}

func (p KratosTOTPProvider) ConfirmEnrollment(ctx context.Context, rawSessionEvidence, enrollmentID, code string) error {
	token, err := kratosSessionToken(rawSessionEvidence)
	if err != nil {
		return err
	}
	if uuid.Validate(strings.TrimSpace(enrollmentID)) != nil || !totpCodePattern.MatchString(strings.TrimSpace(code)) {
		return errors.New("Kratos TOTP enrollment confirmation invalid")
	}
	endpoint, err := joinKratosURL(p.PublicURL, "/self-service/settings")
	if err != nil {
		return err
	}
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return err
	}
	query := parsed.Query()
	query.Set("flow", strings.TrimSpace(enrollmentID))
	parsed.RawQuery = query.Encode()
	_, err = p.requestJSON(ctx, http.MethodPost, parsed.String(), token, map[string]string{
		"method":    "totp",
		"totp_code": strings.TrimSpace(code),
	})
	return err
}

func (p KratosTOTPProvider) ElevateToAAL2(ctx context.Context, rawSessionEvidence, code string) (string, error) {
	token, err := kratosSessionToken(rawSessionEvidence)
	if err != nil {
		return "", err
	}
	if !totpCodePattern.MatchString(strings.TrimSpace(code)) {
		return "", errors.New("Kratos TOTP code invalid")
	}
	endpoint, err := joinKratosURL(p.PublicURL, "/self-service/login/api")
	if err != nil {
		return "", err
	}
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	query := parsed.Query()
	query.Set("aal", "aal2")
	query.Set("refresh", "true")
	parsed.RawQuery = query.Encode()
	body, err := p.requestJSON(ctx, http.MethodGet, parsed.String(), token, nil)
	if err != nil {
		return "", err
	}
	var flow struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(body, &flow) != nil || uuid.Validate(flow.ID) != nil {
		return "", errors.New("Kratos TOTP AAL2 flow invalid")
	}
	complete, err := joinKratosURL(p.PublicURL, "/self-service/login")
	if err != nil {
		return "", err
	}
	parsed, err = url.Parse(complete)
	if err != nil {
		return "", err
	}
	query = parsed.Query()
	query.Set("flow", flow.ID)
	parsed.RawQuery = query.Encode()
	body, err = p.requestJSON(ctx, http.MethodPost, parsed.String(), token, map[string]string{
		"method":    "totp",
		"totp_code": strings.TrimSpace(code),
	})
	if err != nil {
		return "", err
	}
	var completed struct {
		SessionToken string `json:"session_token"`
	}
	if json.Unmarshal(body, &completed) != nil {
		return "", errors.New("Kratos TOTP AAL2 response invalid")
	}
	rotated := strings.TrimSpace(completed.SessionToken)
	if !safeKratosSessionToken(rotated) {
		return "", errors.New("Kratos TOTP AAL2 response invalid")
	}
	return rotated, nil
}

func (p KratosTOTPProvider) requestJSON(
	ctx context.Context,
	method, endpoint, token string,
	payload any,
) ([]byte, error) {
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("X-Session-Token", token)
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	client := p.Client
	if client == nil {
		client = http.DefaultClient
	}
	boundedClient := *client
	boundedClient.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	response, err := boundedClient.Do(request)
	if err != nil {
		return nil, errors.New("Kratos TOTP provider unavailable")
	}
	defer response.Body.Close()
	data, readErr := io.ReadAll(io.LimitReader(response.Body, kratosTOTPResponseLimit+1))
	if readErr != nil || len(data) > kratosTOTPResponseLimit {
		return nil, errors.New("Kratos TOTP provider response invalid")
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("Kratos TOTP provider status %d", response.StatusCode)
	}
	return data, nil
}

func kratosSessionToken(rawSessionEvidence string) (string, error) {
	value := strings.TrimSpace(rawSessionEvidence)
	if strings.HasPrefix(strings.ToLower(value), "bearer ") {
		value = strings.TrimSpace(value[len("Bearer "):])
	}
	if !safeKratosSessionToken(value) {
		return "", errors.New("Kratos session evidence invalid")
	}
	return value, nil
}

func safeKratosSessionToken(value string) bool {
	if len(value) < 32 || len(value) > 4096 {
		return false
	}
	for _, character := range value {
		if character <= 0x20 || character == 0x7f {
			return false
		}
	}
	return true
}
