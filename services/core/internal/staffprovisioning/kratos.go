package staffprovisioning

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

const maximumStaffKratosIdentityBodyBytes = 64 * 1024

type KratosConfig struct {
	AdminURL   string
	AdminToken string
	SchemaID   string
	PhoneTrait string
	Client     *http.Client
}

type KratosProvisioner struct {
	adminURL   string
	adminToken string
	schemaID   string
	phoneTrait string
	client     *http.Client
}

type staffKratosIdentity struct {
	ID             string         `json:"id"`
	State          string         `json:"state"`
	MetadataPublic map[string]any `json:"metadata_public"`
}

func NewKratosProvisioner(config KratosConfig) (*KratosProvisioner, error) {
	adminURL, err := normalizedStaffKratosAdminURL(config.AdminURL)
	if err != nil ||
		strings.TrimSpace(config.AdminToken) == "" ||
		!safeStaffKratosIdentifier(config.SchemaID, 128) ||
		!safeStaffKratosTraitName(config.PhoneTrait) ||
		config.Client == nil {
		return nil, ErrIdentityUnavailable
	}
	return &KratosProvisioner{
		adminURL:   adminURL,
		adminToken: strings.TrimSpace(config.AdminToken),
		schemaID:   strings.TrimSpace(config.SchemaID),
		phoneTrait: strings.TrimSpace(config.PhoneTrait),
		client:     config.Client,
	}, nil
}

func (p *KratosProvisioner) Prepare(
	ctx context.Context,
	request IdentityRequest,
) (Identity, error) {
	if p == nil || p.client == nil || !validStaffIdentityRequest(request) {
		return Identity{}, ErrIdentityUnavailable
	}
	metadata := staffIdentityMetadata(request)
	body, err := json.Marshal(map[string]any{
		"schema_id":       p.schemaID,
		"state":           "inactive",
		"traits":          map[string]any{p.phoneTrait: request.PhoneE164},
		"metadata_public": metadata,
	})
	if err != nil {
		return Identity{}, ErrIdentityUnavailable
	}
	response, err := p.doJSON(
		ctx,
		http.MethodPost,
		p.adminURL+"/admin/identities",
		body,
	)
	if err != nil {
		return Identity{}, ErrIdentityUnavailable
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusCreated:
		identity, err := decodeStaffKratosIdentity(response.Body)
		if err != nil || !staffKratosIdentityMatches(identity, metadata) {
			return Identity{}, ErrIdentityUnavailable
		}
		return Identity{KratosIdentityID: identity.ID}, nil
	case http.StatusConflict:
		return p.lookupExactIdentity(ctx, request.PhoneE164, metadata)
	default:
		discardStaffKratosBody(response.Body)
		return Identity{}, fmt.Errorf(
			"%w: create status %d",
			ErrIdentityUnavailable,
			response.StatusCode,
		)
	}
}

func (p *KratosProvisioner) Activate(
	ctx context.Context,
	identity Identity,
	request IdentityRequest,
) error {
	identityID := strings.TrimSpace(identity.KratosIdentityID)
	if p == nil || p.client == nil ||
		uuid.Validate(identityID) != nil ||
		!validStaffIdentityRequest(request) {
		return ErrIdentityUnavailable
	}
	metadata := staffIdentityMetadata(request)
	body, err := json.Marshal(map[string]any{
		"schema_id":       p.schemaID,
		"state":           "active",
		"traits":          map[string]any{p.phoneTrait: request.PhoneE164},
		"metadata_public": metadata,
	})
	if err != nil {
		return ErrIdentityUnavailable
	}
	response, err := p.doJSON(
		ctx,
		http.MethodPut,
		p.adminURL+"/admin/identities/"+url.PathEscape(identityID),
		body,
	)
	if err != nil {
		return ErrIdentityUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		discardStaffKratosBody(response.Body)
		return fmt.Errorf(
			"%w: activate status %d",
			ErrIdentityUnavailable,
			response.StatusCode,
		)
	}
	activated, err := decodeStaffKratosIdentity(response.Body)
	if err != nil ||
		activated.ID != identityID ||
		activated.State != StateActive ||
		!staffKratosIdentityMatches(activated, metadata) {
		return ErrIdentityUnavailable
	}
	return nil
}

func (p *KratosProvisioner) lookupExactIdentity(
	ctx context.Context,
	phoneE164 string,
	metadata map[string]any,
) (Identity, error) {
	endpoint, err := url.Parse(p.adminURL + "/admin/identities")
	if err != nil {
		return Identity{}, ErrIdentityUnavailable
	}
	query := endpoint.Query()
	query.Set("credentials_identifier", phoneE164)
	query.Set("page_size", "2")
	endpoint.RawQuery = query.Encode()
	response, err := p.doJSON(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return Identity{}, ErrIdentityUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		discardStaffKratosBody(response.Body)
		return Identity{}, fmt.Errorf(
			"%w: lookup status %d",
			ErrIdentityUnavailable,
			response.StatusCode,
		)
	}
	var identities []staffKratosIdentity
	decoder := json.NewDecoder(io.LimitReader(
		response.Body,
		maximumStaffKratosIdentityBodyBytes,
	))
	if err := decoder.Decode(&identities); err != nil ||
		len(identities) != 1 ||
		!staffKratosIdentityMatches(identities[0], metadata) {
		return Identity{}, ErrIdentityUnavailable
	}
	return Identity{KratosIdentityID: identities[0].ID}, nil
}

func (p *KratosProvisioner) doJSON(
	ctx context.Context,
	method string,
	endpoint string,
	body []byte,
) (*http.Response, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+p.adminToken)
	request.Header.Set("Accept", "application/json")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	return p.client.Do(request)
}

func validStaffIdentityRequest(request IdentityRequest) bool {
	return uuid.Validate(strings.TrimSpace(request.ActorID)) == nil &&
		uuid.Validate(strings.TrimSpace(request.TenantID)) == nil &&
		uuid.Validate(strings.TrimSpace(request.StoreID)) == nil &&
		uuid.Validate(strings.TrimSpace(request.OutletID)) == nil &&
		validRole(request.Role) &&
		strings.HasPrefix(request.PhoneE164, "+91") &&
		len(request.PhoneE164) == 13
}

func staffIdentityMetadata(request IdentityRequest) map[string]any {
	return map[string]any{
		"zapna_actor_id":   request.ActorID,
		"zapna_tenant_id":  request.TenantID,
		"zapna_store_id":   request.StoreID,
		"zapna_outlet_id":  request.OutletID,
		"zapna_staff_role": string(request.Role),
	}
}

func decodeStaffKratosIdentity(reader io.Reader) (staffKratosIdentity, error) {
	var identity staffKratosIdentity
	decoder := json.NewDecoder(io.LimitReader(
		reader,
		maximumStaffKratosIdentityBodyBytes,
	))
	if err := decoder.Decode(&identity); err != nil {
		return staffKratosIdentity{}, err
	}
	if uuid.Validate(strings.TrimSpace(identity.ID)) != nil {
		return staffKratosIdentity{}, errors.New("Kratos identity ID invalid")
	}
	return identity, nil
}

func staffKratosIdentityMatches(
	identity staffKratosIdentity,
	expected map[string]any,
) bool {
	if uuid.Validate(strings.TrimSpace(identity.ID)) != nil ||
		identity.MetadataPublic == nil {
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

func normalizedStaffKratosAdminURL(raw string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" ||
		(parsed.Scheme != "https" && parsed.Scheme != "http") {
		return "", ErrIdentityUnavailable
	}
	if parsed.Scheme == "http" && !staffKratosLoopbackHost(parsed.Hostname()) {
		return "", ErrIdentityUnavailable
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

func staffKratosLoopbackHost(host string) bool {
	switch strings.ToLower(strings.TrimSpace(host)) {
	case "localhost", "127.0.0.1", "::1":
		return true
	default:
		return false
	}
}

func safeStaffKratosIdentifier(value string, maximum int) bool {
	value = strings.TrimSpace(value)
	return len(value) >= 2 &&
		len(value) <= maximum &&
		!strings.ContainsAny(value, "\r\n\t")
}

func safeStaffKratosTraitName(value string) bool {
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

func discardStaffKratosBody(reader io.Reader) {
	_, _ = io.Copy(io.Discard, io.LimitReader(
		reader,
		maximumStaffKratosIdentityBodyBytes,
	))
}
