package owneronboarding

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/google/uuid"
)

const maximumKratosIdentityBodyBytes = 64 * 1024

type KratosIdentityConfig struct {
	AdminURL   string
	AdminToken string
	SchemaID   string
	PhoneTrait string
	Client     *http.Client
}

type KratosIdentityProvisioner struct {
	adminURL   string
	adminToken string
	schemaID   string
	phoneTrait string
	client     *http.Client
}

type kratosIdentity struct {
	ID             string         `json:"id"`
	State          string         `json:"state"`
	MetadataPublic map[string]any `json:"metadata_public"`
}

func NewKratosIdentityProvisioner(config KratosIdentityConfig) (*KratosIdentityProvisioner, error) {
	adminURL, err := normalizedKratosAdminURL(config.AdminURL)
	if err != nil ||
		strings.TrimSpace(config.AdminToken) == "" ||
		!safeKratosSchemaID(config.SchemaID) ||
		!safeKratosTraitName(config.PhoneTrait) ||
		config.Client == nil {
		return nil, ErrSignupIdentity
	}
	return &KratosIdentityProvisioner{
		adminURL:   adminURL,
		adminToken: strings.TrimSpace(config.AdminToken),
		schemaID:   strings.TrimSpace(config.SchemaID),
		phoneTrait: strings.TrimSpace(config.PhoneTrait),
		client:     config.Client,
	}, nil
}

func (p *KratosIdentityProvisioner) ProvisionInitialOwnerIdentity(
	ctx context.Context,
	request InitialOwnerIdentityRequest,
) (InitialOwnerIdentity, error) {
	if p == nil || p.client == nil ||
		!safeOpaqueReference(request.SignupAttemptID) ||
		uuid.Validate(request.OwnerActorID) != nil ||
		uuid.Validate(request.TenantID) != nil ||
		uuid.Validate(request.StoreID) != nil {
		return InitialOwnerIdentity{}, ErrSignupIdentity
	}
	phone := strings.TrimSpace(request.OwnerPhoneE164)
	if !strings.HasPrefix(phone, "+91") || len(phone) != 13 {
		return InitialOwnerIdentity{}, ErrSignupIdentity
	}
	metadata := map[string]any{
		"zapna_actor_id":          request.OwnerActorID,
		"zapna_tenant_id":         request.TenantID,
		"zapna_store_id":          request.StoreID,
		"zapna_signup_attempt_id": request.SignupAttemptID,
	}
	payload := map[string]any{
		"schema_id": p.schemaID,
		"state":     "inactive",
		"traits": map[string]any{
			p.phoneTrait: phone,
		},
		"metadata_public": metadata,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return InitialOwnerIdentity{}, ErrSignupIdentity
	}
	endpoint := p.adminURL + "/admin/identities"
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return InitialOwnerIdentity{}, ErrSignupIdentity
	}
	httpRequest.Header.Set("Authorization", "Bearer "+p.adminToken)
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("Accept", "application/json")
	response, err := p.client.Do(httpRequest)
	if err != nil {
		return InitialOwnerIdentity{}, ErrSignupIdentity
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusCreated:
		identity, err := decodeKratosIdentity(response.Body)
		if err != nil || !kratosIdentityMatches(identity, metadata) {
			return InitialOwnerIdentity{}, ErrSignupIdentity
		}
		return InitialOwnerIdentity{KratosIdentityID: identity.ID}, nil
	case http.StatusConflict:
		return p.lookupIdentity(ctx, phone, metadata)
	default:
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, maximumKratosIdentityBodyBytes))
		return InitialOwnerIdentity{}, fmt.Errorf("%w: create status %d", ErrSignupIdentity, response.StatusCode)
	}
}

func (p *KratosIdentityProvisioner) ActivateInitialOwnerIdentity(
	ctx context.Context,
	identity InitialOwnerIdentity,
	request InitialOwnerIdentityRequest,
) error {
	identityID := strings.TrimSpace(identity.KratosIdentityID)
	if p == nil || p.client == nil ||
		uuid.Validate(identityID) != nil ||
		!safeOpaqueReference(request.SignupAttemptID) ||
		uuid.Validate(request.OwnerActorID) != nil ||
		uuid.Validate(request.TenantID) != nil ||
		uuid.Validate(request.StoreID) != nil {
		return ErrSignupIdentity
	}
	phone := strings.TrimSpace(request.OwnerPhoneE164)
	if !strings.HasPrefix(phone, "+91") || len(phone) != 13 {
		return ErrSignupIdentity
	}
	metadata := map[string]any{
		"zapna_actor_id":          request.OwnerActorID,
		"zapna_tenant_id":         request.TenantID,
		"zapna_store_id":          request.StoreID,
		"zapna_signup_attempt_id": request.SignupAttemptID,
	}
	body, err := json.Marshal(map[string]any{
		"schema_id": p.schemaID,
		"state":     "active",
		"traits": map[string]any{
			p.phoneTrait: phone,
		},
		"metadata_public": metadata,
	})
	if err != nil {
		return ErrSignupIdentity
	}
	endpoint := p.adminURL + "/admin/identities/" + url.PathEscape(identityID)
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPut, endpoint, bytes.NewReader(body))
	if err != nil {
		return ErrSignupIdentity
	}
	httpRequest.Header.Set("Authorization", "Bearer "+p.adminToken)
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("Accept", "application/json")
	response, err := p.client.Do(httpRequest)
	if err != nil {
		return ErrSignupIdentity
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, maximumKratosIdentityBodyBytes))
		return fmt.Errorf("%w: activate status %d", ErrSignupIdentity, response.StatusCode)
	}
	activated, err := decodeKratosIdentity(response.Body)
	if err != nil || activated.ID != identityID || activated.State != "active" ||
		!kratosIdentityMatches(activated, metadata) {
		return ErrSignupIdentity
	}
	return nil
}

func (p *KratosIdentityProvisioner) lookupIdentity(
	ctx context.Context,
	phone string,
	expectedMetadata map[string]any,
) (InitialOwnerIdentity, error) {
	parsed, err := url.Parse(p.adminURL + "/admin/identities")
	if err != nil {
		return InitialOwnerIdentity{}, ErrSignupIdentity
	}
	query := parsed.Query()
	query.Set("credentials_identifier", phone)
	query.Set("page_size", "2")
	parsed.RawQuery = query.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return InitialOwnerIdentity{}, ErrSignupIdentity
	}
	request.Header.Set("Authorization", "Bearer "+p.adminToken)
	request.Header.Set("Accept", "application/json")
	response, err := p.client.Do(request)
	if err != nil {
		return InitialOwnerIdentity{}, ErrSignupIdentity
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, maximumKratosIdentityBodyBytes))
		return InitialOwnerIdentity{}, fmt.Errorf("%w: lookup status %d", ErrSignupIdentity, response.StatusCode)
	}
	var identities []kratosIdentity
	decoder := json.NewDecoder(io.LimitReader(response.Body, maximumKratosIdentityBodyBytes))
	if err := decoder.Decode(&identities); err != nil || len(identities) != 1 ||
		!kratosIdentityMatches(identities[0], expectedMetadata) {
		return InitialOwnerIdentity{}, ErrSignupIdentity
	}
	return InitialOwnerIdentity{KratosIdentityID: identities[0].ID}, nil
}

func decodeKratosIdentity(reader io.Reader) (kratosIdentity, error) {
	var identity kratosIdentity
	decoder := json.NewDecoder(io.LimitReader(reader, maximumKratosIdentityBodyBytes))
	if err := decoder.Decode(&identity); err != nil {
		return kratosIdentity{}, err
	}
	if uuid.Validate(strings.TrimSpace(identity.ID)) != nil {
		return kratosIdentity{}, errors.New("kratos identity id invalid")
	}
	return identity, nil
}

func kratosIdentityMatches(identity kratosIdentity, expected map[string]any) bool {
	if uuid.Validate(strings.TrimSpace(identity.ID)) != nil || identity.MetadataPublic == nil {
		return false
	}
	for key, expectedValue := range expected {
		value, ok := identity.MetadataPublic[key].(string)
		if !ok || value != expectedValue {
			return false
		}
	}
	return true
}

func normalizedKratosAdminURL(raw string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" ||
		(parsed.Scheme != "https" && parsed.Scheme != "http") {
		return "", ErrSignupIdentity
	}
	if parsed.Scheme == "http" && !isLoopbackHost(parsed.Hostname()) {
		return "", ErrSignupIdentity
	}
	cleanPath := path.Clean(parsed.Path)
	if cleanPath == "." || cleanPath == "/" {
		cleanPath = ""
	}
	parsed.Path = strings.TrimSuffix(cleanPath, "/")
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return strings.TrimSuffix(parsed.String(), "/"), nil
}

func isLoopbackHost(host string) bool {
	switch strings.ToLower(strings.TrimSpace(host)) {
	case "localhost", "127.0.0.1", "::1":
		return true
	default:
		return false
	}
}

func safeKratosSchemaID(value string) bool {
	value = strings.TrimSpace(value)
	return len(value) >= 2 && len(value) <= 128 && !strings.ContainsAny(value, "\r\n\t")
}

func safeKratosTraitName(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) < 2 || len(value) > 64 {
		return false
	}
	for _, character := range value {
		if (character < 'a' || character > 'z') &&
			(character < '0' || character > '9') &&
			character != '_' {
			return false
		}
	}
	return true
}
