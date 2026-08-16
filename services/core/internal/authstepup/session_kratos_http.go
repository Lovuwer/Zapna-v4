package authstepup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

type KratosHTTPSessionResolver struct {
	PublicURL        string
	Client           *http.Client
	CustomerTenantID string
}

type KratosHTTPSessionRevoker struct {
	AdminURL        string
	AdminBearer     string
	ReferenceHasher ReferenceHasher
	Client          *http.Client
}

func (r KratosHTTPSessionResolver) ResolveSessionEvidence(ctx context.Context, request SessionEvidenceRequest) (ResolvedSessionEvidence, error) {
	var proofDeviceBindingID string
	if strings.TrimSpace(request.DeviceBindingProof) != "" {
		deviceProof, err := ParseDeviceBindingProof(request.DeviceBindingProof)
		if err != nil {
			return ResolvedSessionEvidence{}, SessionProblem("auth.device_binding_failed", errors.New("device binding proof invalid"))
		}
		proofDeviceBindingID = deviceProof.DeviceBindingID
	}
	client := r.Client
	if client == nil {
		client = http.DefaultClient
	}
	endpoint, err := joinKratosURL(r.PublicURL, "/sessions/whoami")
	if err != nil {
		return ResolvedSessionEvidence{}, SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return ResolvedSessionEvidence{}, SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	attachKratosSessionEvidence(httpRequest, request.RawSessionEvidence)
	response, err := client.Do(httpRequest)
	if err != nil {
		return ResolvedSessionEvidence{}, SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden || response.StatusCode == http.StatusNotFound {
		return ResolvedSessionEvidence{}, SessionProblem(CodeIdentitySessionInvalid, errors.New("kratos session invalid"))
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return ResolvedSessionEvidence{}, SessionProblem(CodeIdentityAdapterUnavailable, fmt.Errorf("kratos whoami status %d", response.StatusCode))
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return ResolvedSessionEvidence{}, SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	session, err := parseKratosWhoami(body)
	if err != nil {
		return ResolvedSessionEvidence{}, SessionProblem(CodeIdentitySessionInvalid, err)
	}
	evidence, err := KratosEvidenceFromSession(session.Evidence)
	if err != nil {
		return ResolvedSessionEvidence{}, SessionProblem(CodeIdentitySessionInvalid, err)
	}
	metadataDeviceBindingID := session.DeviceBindingID
	if proofDeviceBindingID != "" && metadataDeviceBindingID != "" && proofDeviceBindingID != metadataDeviceBindingID {
		return ResolvedSessionEvidence{}, SessionProblem("auth.device_binding_failed", errors.New("device binding proof mismatch"))
	}
	tenantID := strings.TrimSpace(session.TenantID)
	if tenantID == "" &&
		session.ActorType == string(ActorTypeCustomer) &&
		!uuidInvalidOrPlatform(strings.TrimSpace(r.CustomerTenantID)) {
		tenantID = strings.TrimSpace(r.CustomerTenantID)
	}
	return ResolvedSessionEvidence{
		Evidence:        evidence,
		TenantID:        tenantID,
		DeviceBindingID: firstNonEmpty(metadataDeviceBindingID, proofDeviceBindingID),
	}, nil
}

func (r KratosHTTPSessionRevoker) RevokeCurrentSession(ctx context.Context, revocation KratosCurrentSessionRevocation) error {
	return r.disableAdminSession(ctx, revocation.Evidence.RawKratosSessionID, "kratos revoke status")
}

func (r KratosHTTPSessionRevoker) RevokeActorSessions(ctx context.Context, revocation KratosActorSessionRevocation) error {
	targetActorID := strings.TrimSpace(revocation.TargetActorID)
	if revocation.Scope == LogoutAllScopeOwnActor && targetActorID == strings.TrimSpace(revocation.Actor.ActorID) {
		identityID := strings.TrimSpace(revocation.CurrentEvidence.KratosIdentityID)
		if identityID == "" {
			return SessionProblem(CodeIdentityAdapterUnavailable, errors.New("kratos identity id missing"))
		}
		client := r.Client
		if client == nil {
			client = http.DefaultClient
		}
		endpoint, err := joinKratosURL(r.AdminURL, "/admin/identities/"+url.PathEscape(identityID)+"/sessions")
		if err != nil {
			return SessionProblem(CodeIdentityAdapterUnavailable, err)
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
		if err != nil {
			return SessionProblem(CodeIdentityAdapterUnavailable, err)
		}
		attachKratosAdminAuth(request, r.AdminBearer)
		response, err := client.Do(request)
		if err != nil {
			return SessionProblem(CodeIdentityAdapterUnavailable, err)
		}
		defer response.Body.Close()
		if response.StatusCode == http.StatusNotFound {
			return nil
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return SessionProblem(CodeIdentityAdapterUnavailable, fmt.Errorf("kratos revoke identity sessions status %d", response.StatusCode))
		}
		return nil
	}
	if strings.TrimSpace(revocation.CaseID) == "" || revocation.ActionKey != StepUpActionSessionRevokeAny || targetActorID == "" {
		return SessionProblem(CodeIdentityAdapterUnavailable, errors.New("kratos target actor-wide revocation requires case-scoped authority"))
	}
	sessionIDs, err := r.resolveAuthoritativeActorSessionIDs(ctx, revocation)
	if err != nil {
		return err
	}
	for _, sessionID := range sessionIDs {
		if err := r.disableAdminSession(ctx, sessionID, "kratos revoke target actor sessions status"); err != nil {
			return err
		}
	}
	return nil
}

func (r KratosHTTPSessionRevoker) RevokeSession(ctx context.Context, revocation KratosSessionRevocation) error {
	if revocation.Session.ActorID == revocation.Context.ActorID && isCurrentSessionRecord(revocation.Session, revocation.Context) {
		return r.RevokeCurrentSession(ctx, KratosCurrentSessionRevocation{
			Context:   revocation.Context,
			Evidence:  revocation.CurrentEvidence,
			Reason:    revocation.Reason,
			RequestID: revocation.RequestID,
		})
	}
	targetSessionID, err := r.resolveAuthoritativeSessionID(ctx, revocation)
	if err != nil {
		return err
	}
	return r.disableAdminSession(ctx, targetSessionID, "kratos revoke mapped session status")
}

type kratosWhoamiSession struct {
	ID                       string                   `json:"id"`
	Active                   bool                     `json:"active"`
	ExpiresAt                string                   `json:"expires_at"`
	AuthenticatedAt          string                   `json:"authenticated_at"`
	AuthenticatorAssurance   string                   `json:"authenticator_assurance_level"`
	AuthenticationMethods    []kratosWhoamiAuthMethod `json:"authentication_methods"`
	Identity                 kratosWhoamiIdentity     `json:"identity"`
	AuthenticationMethodsAlt []kratosWhoamiAuthMethod `json:"amr"`
	MetadataPublic           map[string]any           `json:"metadata_public"`
}

type kratosWhoamiIdentity struct {
	ID             string         `json:"id"`
	State          string         `json:"state"`
	MetadataPublic map[string]any `json:"metadata_public"`
}

type kratosWhoamiAuthMethod struct {
	Method      string `json:"method"`
	CompletedAt string `json:"completed_at"`
}

type parsedKratosWhoami struct {
	Evidence        KratosSessionEvidence
	ActorID         string
	ActorType       string
	TenantID        string
	DeviceBindingID string
}

func parseKratosWhoami(body []byte) (parsedKratosWhoami, error) {
	var payload kratosWhoamiSession
	if err := json.Unmarshal(body, &payload); err != nil {
		return parsedKratosWhoami{}, err
	}
	return parseKratosSessionPayload(payload)
}

func parseKratosSessionPayload(payload kratosWhoamiSession) (parsedKratosWhoami, error) {
	authenticatedAt, err := parseKratosTime(payload.AuthenticatedAt)
	if err != nil {
		return parsedKratosWhoami{}, err
	}
	expiresAt, err := parseKratosTime(payload.ExpiresAt)
	if err != nil {
		return parsedKratosWhoami{}, err
	}
	methods := payload.AuthenticationMethods
	if len(methods) == 0 {
		methods = payload.AuthenticationMethodsAlt
	}
	activeMethods := make([]string, 0, len(methods))
	authTime := authenticatedAt
	for _, method := range methods {
		name := strings.TrimSpace(method.Method)
		if name == "" {
			continue
		}
		activeMethods = append(activeMethods, name)
		if completedAt, err := parseKratosTime(method.CompletedAt); err == nil && completedAt.Before(authTime) {
			authTime = completedAt
		}
	}
	state := SessionStateActive
	if !payload.Active {
		state = SessionStateRevoked
	}
	return parsedKratosWhoami{
		Evidence: KratosSessionEvidence{
			KratosIdentityID:   payload.Identity.ID,
			RawKratosSessionID: payload.ID,
			AssuranceLevel:     payload.AuthenticatorAssurance,
			AuthTime:           authTime,
			AuthenticatedAt:    authenticatedAt,
			ExpiresAt:          expiresAt,
			ActiveMethods:      activeMethods,
			IdentityState:      firstNonEmpty(payload.Identity.State, string(IdentityStateActive)),
			SessionState:       string(state),
		},
		ActorID:         firstNonEmpty(kratosMetadataString(payload.MetadataPublic, "actor_id", "zapna_actor_id"), kratosMetadataString(payload.Identity.MetadataPublic, "actor_id", "zapna_actor_id")),
		ActorType:       firstNonEmpty(kratosMetadataString(payload.MetadataPublic, "actor_type", "zapna_actor_type"), kratosMetadataString(payload.Identity.MetadataPublic, "actor_type", "zapna_actor_type")),
		TenantID:        firstNonEmpty(kratosMetadataString(payload.MetadataPublic, "tenant_id", "zapna_tenant_id"), kratosMetadataString(payload.Identity.MetadataPublic, "tenant_id", "zapna_tenant_id")),
		DeviceBindingID: firstNonEmpty(kratosMetadataString(payload.MetadataPublic, "device_binding_id", "zapna_device_binding_id"), kratosMetadataString(payload.Identity.MetadataPublic, "device_binding_id", "zapna_device_binding_id")),
	}, nil
}

func (r KratosHTTPSessionRevoker) disableAdminSession(ctx context.Context, sessionID string, failureMessage string) error {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return SessionProblem(CodeIdentityAdapterUnavailable, errors.New("kratos session id missing"))
	}
	client := r.Client
	if client == nil {
		client = http.DefaultClient
	}
	endpoint, err := joinKratosURL(r.AdminURL, "/admin/sessions/"+url.PathEscape(sessionID))
	if err != nil {
		return SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	attachKratosAdminAuth(request, r.AdminBearer)
	response, err := client.Do(request)
	if err != nil {
		return SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return nil
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return SessionProblem(CodeIdentityAdapterUnavailable, fmt.Errorf("%s %d", failureMessage, response.StatusCode))
	}
	return nil
}

func (r KratosHTTPSessionRevoker) resolveAuthoritativeSessionID(ctx context.Context, revocation KratosSessionRevocation) (string, error) {
	endpoint, err := r.sessionLookupEndpoint(revocation)
	if err != nil {
		return "", err
	}
	sessions, err := r.listAdminSessions(ctx, endpoint)
	if err != nil {
		return "", err
	}
	matches := make([]string, 0, 1)
	for _, payload := range sessions {
		parsed, err := parseKratosSessionPayload(payload)
		if err != nil {
			continue
		}
		if kratosSessionMatchesRevocation(parsed, revocation, r.ReferenceHasher) {
			matches = append(matches, strings.TrimSpace(parsed.Evidence.RawKratosSessionID))
		}
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		return "", SessionProblem(CodeIdentityAdapterUnavailable, errors.New("kratos mapped session not found"))
	default:
		return "", SessionProblem(CodeIdentityAdapterUnavailable, errors.New("kratos mapped session ambiguous"))
	}
}

func (r KratosHTTPSessionRevoker) resolveAuthoritativeActorSessionIDs(ctx context.Context, revocation KratosActorSessionRevocation) ([]string, error) {
	endpoint, err := joinKratosURL(r.AdminURL, "/admin/sessions")
	if err != nil {
		return nil, SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	sessions, err := r.listAdminSessions(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	seen := map[string]struct{}{}
	matches := make([]string, 0, len(sessions))
	for _, payload := range sessions {
		parsed, err := parseKratosSessionPayload(payload)
		if err != nil {
			continue
		}
		if !kratosSessionMatchesActorRevocation(parsed, revocation) {
			continue
		}
		sessionID := strings.TrimSpace(parsed.Evidence.RawKratosSessionID)
		if _, ok := seen[sessionID]; ok {
			continue
		}
		seen[sessionID] = struct{}{}
		matches = append(matches, sessionID)
	}
	if len(matches) == 0 {
		return nil, SessionProblem(CodeIdentityAdapterUnavailable, errors.New("kratos mapped actor sessions not found"))
	}
	return matches, nil
}

func (r KratosHTTPSessionRevoker) sessionLookupEndpoint(revocation KratosSessionRevocation) (string, error) {
	if revocation.Session.ActorID == revocation.Context.ActorID {
		identityID := strings.TrimSpace(revocation.CurrentEvidence.KratosIdentityID)
		if identityID == "" {
			return "", SessionProblem(CodeIdentityAdapterUnavailable, errors.New("kratos identity id missing"))
		}
		return joinKratosURL(r.AdminURL, "/admin/identities/"+url.PathEscape(identityID)+"/sessions")
	}
	if strings.TrimSpace(revocation.CaseID) == "" || revocation.ActionKey != StepUpActionSessionRevokeAny {
		return "", SessionProblem(CodeIdentityAdapterUnavailable, errors.New("kratos target session revocation requires case-scoped authority"))
	}
	return joinKratosURL(r.AdminURL, "/admin/sessions")
}

func (r KratosHTTPSessionRevoker) listAdminSessions(ctx context.Context, endpoint string) ([]kratosWhoamiSession, error) {
	client := r.Client
	if client == nil {
		client = http.DefaultClient
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	attachKratosAdminAuth(request, r.AdminBearer)
	response, err := client.Do(request)
	if err != nil {
		return nil, SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, SessionProblem(CodeIdentityAdapterUnavailable, fmt.Errorf("kratos list sessions status %d", response.StatusCode))
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return nil, SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	var sessions []kratosWhoamiSession
	if err := json.Unmarshal(body, &sessions); err != nil {
		return nil, SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	return sessions, nil
}

func kratosSessionMatchesActorRevocation(candidate parsedKratosWhoami, revocation KratosActorSessionRevocation) bool {
	if strings.TrimSpace(candidate.Evidence.RawKratosSessionID) == "" || candidate.Evidence.SessionState != string(SessionStateActive) {
		return false
	}
	if candidate.ActorID != strings.TrimSpace(revocation.TargetActorID) {
		return false
	}
	if tenantID := strings.TrimSpace(revocation.TenantID); tenantID != "" && candidate.TenantID != tenantID {
		return false
	}
	return true
}

func kratosSessionMatchesRevocation(candidate parsedKratosWhoami, revocation KratosSessionRevocation, hasher ReferenceHasher) bool {
	if strings.TrimSpace(candidate.Evidence.RawKratosSessionID) == "" {
		return false
	}
	if strings.TrimSpace(revocation.Session.DeviceBindingID) != "" && candidate.DeviceBindingID != revocation.Session.DeviceBindingID {
		return false
	}
	if strings.TrimSpace(revocation.TenantID) != "" && candidate.TenantID != revocation.TenantID {
		return false
	}
	if sessionID := strings.TrimSpace(revocation.Session.SessionID); sessionID != "" {
		if candidate.DeviceBindingID != "" && zapnaSessionIDFromLocalBinding(candidate.DeviceBindingID) == sessionID {
			return true
		}
		if hasher.Available() {
			derived, err := DeriveZapnaSessionID(hasher, candidate.Evidence.RawKratosSessionID)
			if err == nil && derived == sessionID {
				return true
			}
		}
		return false
	}
	return candidate.DeviceBindingID != ""
}

func attachKratosSessionEvidence(request *http.Request, evidence string) {
	evidence = strings.TrimSpace(evidence)
	switch {
	case strings.HasPrefix(evidence, "Bearer "):
		request.Header.Set("Authorization", evidence)
	case strings.Contains(evidence, "="):
		request.Header.Set("Cookie", evidence)
	case evidence != "":
		request.Header.Set("X-Session-Token", evidence)
	}
}

func attachKratosAdminAuth(request *http.Request, bearer string) {
	bearer = strings.TrimSpace(bearer)
	if bearer != "" {
		request.Header.Set("Authorization", "Bearer "+bearer)
	}
}

func joinKratosURL(baseURL string, suffix string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", errors.New("kratos url is invalid")
	}
	parsed.Path = path.Join(parsed.Path, suffix)
	return parsed.String(), nil
}

func parseKratosTime(value string) (time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return time.Time{}, errors.New("kratos timestamp missing")
	}
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, err
	}
	return parsed.UTC(), nil
}

func kratosMetadataString(metadata map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := metadata[key]; ok {
			switch typed := value.(type) {
			case string:
				if trimmed := strings.TrimSpace(typed); trimmed != "" {
					return trimmed
				}
			case map[string]any:
				if nested := kratosMetadataString(typed, keys...); nested != "" {
					return nested
				}
			}
		}
	}
	for _, value := range metadata {
		if nested, ok := value.(map[string]any); ok {
			if found := kratosMetadataString(nested, keys...); found != "" {
				return found
			}
		}
	}
	return ""
}
