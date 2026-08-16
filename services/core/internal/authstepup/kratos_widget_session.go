package authstepup

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"
)

const maximumKratosWidgetBodyBytes = 256 * 1024

var ErrKratosWidgetSessionUnavailable = errors.New("Kratos Widget session unavailable")

type WidgetIdentitySessionRequest struct {
	Phone             NormalizedPhone
	Account           OTPAccountLookupResult
	RegisterIfMissing bool
}

type WidgetIdentitySession struct {
	SessionToken string
}

type WidgetIdentitySessionIssuer interface {
	IssueWidgetIdentitySession(context.Context, WidgetIdentitySessionRequest) (WidgetIdentitySession, error)
}

type KratosWidgetSessionConfig struct {
	PublicURL   string
	AdminURL    string
	AdminToken  string
	SchemaID    string
	PhoneTrait  string
	HTTPClient  *http.Client
	RandomBytes func(int) ([]byte, error)
}

type KratosWidgetSessionIssuer struct {
	publicURL   string
	adminURL    string
	adminToken  string
	schemaID    string
	phoneTrait  string
	httpClient  *http.Client
	randomBytes func(int) ([]byte, error)
}

type kratosWidgetIdentity struct {
	ID             string         `json:"id"`
	SchemaID       string         `json:"schema_id"`
	State          string         `json:"state"`
	Traits         map[string]any `json:"traits"`
	MetadataPublic map[string]any `json:"metadata_public"`
}

func NewKratosWidgetSessionIssuer(config KratosWidgetSessionConfig) (*KratosWidgetSessionIssuer, error) {
	publicURL, err := normalizedKratosWidgetURL(config.PublicURL)
	if err != nil {
		return nil, ErrKratosWidgetSessionUnavailable
	}
	adminURL, err := normalizedKratosWidgetURL(config.AdminURL)
	if err != nil || strings.TrimSpace(config.AdminToken) == "" ||
		!safeKratosWidgetIdentifier(config.SchemaID, 128) ||
		!safeKratosWidgetIdentifier(config.PhoneTrait, 64) ||
		config.HTTPClient == nil {
		return nil, ErrKratosWidgetSessionUnavailable
	}
	client := *config.HTTPClient
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	randomBytes := config.RandomBytes
	if randomBytes == nil {
		randomBytes = cryptoRandomBytes
	}
	return &KratosWidgetSessionIssuer{
		publicURL:   publicURL,
		adminURL:    adminURL,
		adminToken:  strings.TrimSpace(config.AdminToken),
		schemaID:    strings.TrimSpace(config.SchemaID),
		phoneTrait:  strings.TrimSpace(config.PhoneTrait),
		httpClient:  &client,
		randomBytes: randomBytes,
	}, nil
}

func (i *KratosWidgetSessionIssuer) IssueWidgetIdentitySession(
	ctx context.Context,
	request WidgetIdentitySessionRequest,
) (WidgetIdentitySession, error) {
	if i == nil || i.httpClient == nil || request.Phone.E164 == "" {
		return WidgetIdentitySession{}, ErrKratosWidgetSessionUnavailable
	}
	identity, found, err := i.lookupIdentity(ctx, request.Phone.E164)
	if err != nil {
		return WidgetIdentitySession{}, err
	}
	if !found {
		if !request.RegisterIfMissing || request.Account.ActorType != ActorTypeCustomer {
			return WidgetIdentitySession{}, ErrKratosWidgetSessionUnavailable
		}
		identity, err = i.createCustomerIdentity(ctx, request.Phone.E164)
		if err != nil {
			return WidgetIdentitySession{}, err
		}
	}
	if request.Account.ActorType != ActorTypeCustomer {
		var bound bool
		identity, bound = bindWidgetIdentityAccountMetadata(identity, request.Account)
		if !bound {
			return WidgetIdentitySession{}, ErrKratosWidgetSessionUnavailable
		}
	}
	if !widgetIdentityMatchesAccount(identity, request.Account) {
		return WidgetIdentitySession{}, ErrKratosWidgetSessionUnavailable
	}
	passwordBytes, err := i.randomBytes(32)
	if err != nil || len(passwordBytes) != 32 {
		return WidgetIdentitySession{}, ErrKratosWidgetSessionUnavailable
	}
	password := base64.RawURLEncoding.EncodeToString(passwordBytes)
	if err := i.rotatePassword(ctx, identity, password); err != nil {
		return WidgetIdentitySession{}, err
	}
	return i.loginWithPassword(ctx, request.Phone.E164, password)
}

func (i *KratosWidgetSessionIssuer) lookupIdentity(ctx context.Context, phone string) (kratosWidgetIdentity, bool, error) {
	endpoint, err := url.Parse(i.adminURL + "/admin/identities")
	if err != nil {
		return kratosWidgetIdentity{}, false, ErrKratosWidgetSessionUnavailable
	}
	query := endpoint.Query()
	query.Set("credentials_identifier", phone)
	query.Set("page_size", "2")
	endpoint.RawQuery = query.Encode()
	response, err := i.do(ctx, http.MethodGet, endpoint.String(), nil, true)
	if err != nil {
		return kratosWidgetIdentity{}, false, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		discardKratosWidgetBody(response.Body)
		return kratosWidgetIdentity{}, false, ErrKratosWidgetSessionUnavailable
	}
	var identities []kratosWidgetIdentity
	if err := decodeKratosWidgetJSON(response.Body, &identities); err != nil || len(identities) > 1 {
		return kratosWidgetIdentity{}, false, ErrKratosWidgetSessionUnavailable
	}
	if len(identities) == 0 {
		return kratosWidgetIdentity{}, false, nil
	}
	if !validKratosWidgetIdentity(identities[0]) {
		return kratosWidgetIdentity{}, false, ErrKratosWidgetSessionUnavailable
	}
	return identities[0], true, nil
}

func (i *KratosWidgetSessionIssuer) createCustomerIdentity(ctx context.Context, phone string) (kratosWidgetIdentity, error) {
	body, err := json.Marshal(map[string]any{
		"schema_id": i.schemaID,
		"state":     "active",
		"traits":    map[string]any{i.phoneTrait: phone},
		"metadata_public": map[string]any{
			"zapna_actor_type": string(ActorTypeCustomer),
		},
	})
	if err != nil {
		return kratosWidgetIdentity{}, ErrKratosWidgetSessionUnavailable
	}
	response, err := i.do(ctx, http.MethodPost, i.adminURL+"/admin/identities", body, true)
	if err != nil {
		return kratosWidgetIdentity{}, err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusConflict {
		identity, found, lookupErr := i.lookupIdentity(ctx, phone)
		if lookupErr != nil || !found {
			return kratosWidgetIdentity{}, ErrKratosWidgetSessionUnavailable
		}
		return identity, nil
	}
	if response.StatusCode != http.StatusCreated {
		discardKratosWidgetBody(response.Body)
		return kratosWidgetIdentity{}, ErrKratosWidgetSessionUnavailable
	}
	var identity kratosWidgetIdentity
	if err := decodeKratosWidgetJSON(response.Body, &identity); err != nil ||
		!validKratosWidgetIdentity(identity) {
		return kratosWidgetIdentity{}, ErrKratosWidgetSessionUnavailable
	}
	return identity, nil
}

func (i *KratosWidgetSessionIssuer) rotatePassword(
	ctx context.Context,
	identity kratosWidgetIdentity,
	password string,
) error {
	body, err := json.Marshal(map[string]any{
		"schema_id":       identity.SchemaID,
		"state":           identity.State,
		"traits":          identity.Traits,
		"metadata_public": identity.MetadataPublic,
		"credentials": map[string]any{
			"password": map[string]any{
				"config": map[string]any{"password": password},
			},
		},
	})
	if err != nil {
		return ErrKratosWidgetSessionUnavailable
	}
	response, err := i.do(
		ctx,
		http.MethodPut,
		i.adminURL+"/admin/identities/"+url.PathEscape(identity.ID),
		body,
		true,
	)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		discardKratosWidgetBody(response.Body)
		return ErrKratosWidgetSessionUnavailable
	}
	return nil
}

func (i *KratosWidgetSessionIssuer) loginWithPassword(
	ctx context.Context,
	phone string,
	password string,
) (WidgetIdentitySession, error) {
	response, err := i.do(ctx, http.MethodGet, i.publicURL+"/self-service/login/api", nil, false)
	if err != nil {
		return WidgetIdentitySession{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		discardKratosWidgetBody(response.Body)
		return WidgetIdentitySession{}, ErrKratosWidgetSessionUnavailable
	}
	var flow struct {
		ID string `json:"id"`
	}
	if err := decodeKratosWidgetJSON(response.Body, &flow); err != nil ||
		uuid.Validate(flow.ID) != nil {
		return WidgetIdentitySession{}, ErrKratosWidgetSessionUnavailable
	}
	body, err := json.Marshal(map[string]string{
		"method":     "password",
		"identifier": phone,
		"password":   password,
	})
	if err != nil {
		return WidgetIdentitySession{}, ErrKratosWidgetSessionUnavailable
	}
	response, err = i.do(
		ctx,
		http.MethodPost,
		i.publicURL+"/self-service/login?flow="+url.QueryEscape(flow.ID),
		body,
		false,
	)
	if err != nil {
		return WidgetIdentitySession{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		discardKratosWidgetBody(response.Body)
		return WidgetIdentitySession{}, ErrKratosWidgetSessionUnavailable
	}
	var result struct {
		SessionToken string `json:"session_token"`
		Session      struct {
			Active bool `json:"active"`
		} `json:"session"`
	}
	if err := decodeKratosWidgetJSON(response.Body, &result); err != nil ||
		!result.Session.Active || !safeKratosWidgetToken(result.SessionToken) {
		return WidgetIdentitySession{}, ErrKratosWidgetSessionUnavailable
	}
	return WidgetIdentitySession{SessionToken: result.SessionToken}, nil
}

func (i *KratosWidgetSessionIssuer) do(
	ctx context.Context,
	method string,
	endpoint string,
	body []byte,
	admin bool,
) (*http.Response, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return nil, ErrKratosWidgetSessionUnavailable
	}
	request.Header.Set("Accept", "application/json")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if admin {
		request.Header.Set("Authorization", "Bearer "+i.adminToken)
	}
	response, err := i.httpClient.Do(request)
	if err != nil {
		return nil, ErrKratosWidgetSessionUnavailable
	}
	if response.StatusCode >= http.StatusMultipleChoices && response.StatusCode < http.StatusBadRequest {
		response.Body.Close()
		return nil, ErrKratosWidgetSessionUnavailable
	}
	return response, nil
}

func widgetIdentityMatchesAccount(identity kratosWidgetIdentity, account OTPAccountLookupResult) bool {
	if !validKratosWidgetIdentity(identity) {
		return false
	}
	if account.ActorType == ActorTypeCustomer {
		actorType, _ := identity.MetadataPublic["zapna_actor_type"].(string)
		return actorType == string(ActorTypeCustomer)
	}
	actor, _ := identity.MetadataPublic["zapna_actor_id"].(string)
	tenant, _ := identity.MetadataPublic["zapna_tenant_id"].(string)
	actorType, _ := identity.MetadataPublic["zapna_actor_type"].(string)
	return actorType == string(account.ActorType) &&
		actor == strings.TrimSpace(account.ActorID) &&
		tenant == strings.TrimSpace(account.TenantID)
}

func bindWidgetIdentityAccountMetadata(
	identity kratosWidgetIdentity,
	account OTPAccountLookupResult,
) (kratosWidgetIdentity, bool) {
	expected := widgetAccountMetadata(account)
	if expected == nil || identity.MetadataPublic == nil {
		return kratosWidgetIdentity{}, false
	}
	for key, expectedValue := range expected {
		if existing, ok := identity.MetadataPublic[key]; ok &&
			strings.TrimSpace(fmt.Sprint(existing)) != "" &&
			strings.TrimSpace(fmt.Sprint(existing)) != expectedValue {
			return kratosWidgetIdentity{}, false
		}
	}
	metadata := make(map[string]any, len(identity.MetadataPublic)+len(expected))
	for key, value := range identity.MetadataPublic {
		metadata[key] = value
	}
	for key, value := range expected {
		metadata[key] = value
	}
	identity.MetadataPublic = metadata
	return identity, true
}

func widgetAccountMetadata(account OTPAccountLookupResult) map[string]string {
	actorID := strings.TrimSpace(account.ActorID)
	tenantID := strings.TrimSpace(account.TenantID)
	if account.ActorType == "" ||
		account.ActorType == ActorTypeCustomer ||
		uuidInvalidOrPlatform(actorID) ||
		uuidInvalidOrPlatform(tenantID) {
		return nil
	}
	return map[string]string{
		"zapna_actor_type": string(account.ActorType),
		"zapna_actor_id":   actorID,
		"zapna_tenant_id":  tenantID,
	}
}

func validKratosWidgetIdentity(identity kratosWidgetIdentity) bool {
	return uuid.Validate(strings.TrimSpace(identity.ID)) == nil &&
		safeKratosWidgetIdentifier(identity.SchemaID, 128) &&
		identity.State == "active" &&
		identity.Traits != nil &&
		identity.MetadataPublic != nil
}

func normalizedKratosWidgetURL(value string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(value))
	if err != nil || parsed.Host == "" || parsed.User != nil ||
		parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", ErrKratosWidgetSessionUnavailable
	}
	if parsed.Scheme != "https" &&
		!(parsed.Scheme == "http" && isLoopbackMSG91Host(parsed.Hostname())) {
		return "", ErrKratosWidgetSessionUnavailable
	}
	parsed.Path = strings.TrimSuffix(parsed.Path, "/")
	return strings.TrimSuffix(parsed.String(), "/"), nil
}

func safeKratosWidgetIdentifier(value string, maximum int) bool {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > maximum {
		return false
	}
	for _, character := range value {
		if (character < 'a' || character > 'z') &&
			(character < 'A' || character > 'Z') &&
			(character < '0' || character > '9') &&
			!strings.ContainsRune("._:-", character) {
			return false
		}
	}
	return true
}

func safeKratosWidgetToken(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) < 16 || len(value) > 4096 {
		return false
	}
	for _, character := range value {
		if (character < 'a' || character > 'z') &&
			(character < 'A' || character > 'Z') &&
			(character < '0' || character > '9') &&
			!strings.ContainsRune("._~-", character) {
			return false
		}
	}
	return true
}

func decodeKratosWidgetJSON(reader io.Reader, destination any) error {
	body, err := io.ReadAll(io.LimitReader(reader, maximumKratosWidgetBodyBytes+1))
	if err != nil || len(body) > maximumKratosWidgetBodyBytes {
		return ErrKratosWidgetSessionUnavailable
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return ErrKratosWidgetSessionUnavailable
	}
	return nil
}

func discardKratosWidgetBody(reader io.Reader) {
	_, _ = io.Copy(io.Discard, io.LimitReader(reader, maximumKratosWidgetBodyBytes))
}

func cryptoRandomBytes(size int) ([]byte, error) {
	if size <= 0 || size > 128 {
		return nil, fmt.Errorf("%w: random size", ErrKratosWidgetSessionUnavailable)
	}
	value := make([]byte, size)
	if _, err := rand.Read(value); err != nil {
		return nil, ErrKratosWidgetSessionUnavailable
	}
	return value, nil
}
