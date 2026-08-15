package authstepup

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
)

const (
	MaxAuthHTTPBodyBytes int64 = 64 * 1024

	DefaultSessionContextIdempotencyScope = DefaultAdapterContextIdempotencyScope
	DefaultLogoutIdempotencyScope         = "auth.session.logout.v1"
	DefaultLogoutAllIdempotencyScope      = "auth.session.logout_all.v1"
	DefaultSessionRevokeIdempotencyScope  = "auth.session.revoke.v1"
	DefaultRouteAuthContextScope          = "auth.route.context.v1"

	logoutAdapterContextScope        = "auth.session.logout.adapter_context.v1"
	logoutAllAdapterContextScope     = "auth.session.logout_all.adapter_context.v1"
	sessionListAdapterContextScope   = "auth.session.list.adapter_context.v1"
	sessionRevokeAdapterContextScope = "auth.session.revoke.adapter_context.v1"

	CapabilityAuthSessionContext       = "auth.session.context"
	CapabilityAuthSessionLogoutCurrent = "auth.session.logout_current"
	CapabilityAuthSessionLogoutAllOwn  = "auth.session.logout_all_own"
	CapabilityAuthSessionReadAny       = "auth.session.read_any"
	CapabilityAuthSessionRevokeAny     = "auth.session.revoke_any"

	LogoutAllScopeOwnActor    = "own_actor"
	LogoutAllScopeTargetActor = "target_actor"
)

var ErrAuthHTTPBodyTooLarge = errors.New("auth HTTP body too large")

type SessionAPI interface {
	SessionContext(context.Context, SessionContextRequest) (SessionContextResponse, error)
	Logout(context.Context, LogoutRequest) (LogoutResponse, error)
	LogoutAll(context.Context, LogoutAllRequest) (LogoutAllResponse, error)
	ListSessions(context.Context, SessionListRequest) (SessionListResponse, error)
	RevokeSession(context.Context, SessionRevokeRequest) (SessionRevokeResponse, error)
}

type SessionService struct {
	AdapterContext      ZapnaAuthContextAdapter
	EvidenceResolver    SessionEvidenceResolver
	IdempotencyStore    idempotency.Store
	AuditWriter         audit.Writer
	KratosRevoker       KratosSessionRevoker
	LocalSessionStore   LocalSessionStore
	TargetLoader        *TargetLoader
	ProtectedRouteGuard *ProtectedRouteGuard
	StepUpProofVerifier StepUpProofVerifier
	DeviceEnrollment    DeviceBindingEnrollmentAPI
	Now                 func() time.Time
	NewEventID          func() string
}

func (s *SessionService) EnrollDevice(ctx context.Context, request DeviceBindingEnrollmentRequest) (DeviceBindingEnrollmentResponse, error) {
	if s == nil || s.DeviceEnrollment == nil {
		return DeviceBindingEnrollmentResponse{}, SessionProblem(CodeIdentityAdapterUnavailable, errors.New("device enrollment unavailable"))
	}
	return s.DeviceEnrollment.EnrollDevice(ctx, request)
}

type SessionContextRequest struct {
	ClientSurface      string `json:"client_surface"`
	DeviceBindingProof string `json:"device_binding_proof"`

	Method             string    `json:"-"`
	Path               string    `json:"-"`
	RawQuery           string    `json:"-"`
	Body               []byte    `json:"-"`
	RequestID          string    `json:"-"`
	CorrelationID      string    `json:"-"`
	ClientOperationID  string    `json:"-"`
	IdempotencyKey     string    `json:"-"`
	RawSessionEvidence string    `json:"-"`
	NowHint            time.Time `json:"-"`
}

type SessionContextResponse struct {
	ActorID         string         `json:"actor_id"`
	ActorType       ActorType      `json:"actor_type"`
	TenantID        *string        `json:"tenant_id"`
	SessionID       string         `json:"-"`
	DeviceBindingID string         `json:"device_binding_id"`
	AssuranceLevel  AssuranceLevel `json:"assurance_level"`
	Capabilities    []string       `json:"capabilities"`
	ExpiresAt       time.Time      `json:"expires_at"`
	Replayed        bool           `json:"-"`
}

type RouteAuthContextRequest struct {
	Method             string
	Path               string
	RawQuery           string
	RequestID          string
	CorrelationID      string
	ClientOperationID  string
	RawSessionEvidence string
	DeviceBindingProof string
	ClientSurface      string
	Operation          string
}

type RouteAuthContextResponse struct {
	Context   AuthContext
	ExpiresAt time.Time
	Replayed  bool
}

type routeReadOnlyAuthContextAdapter interface {
	ResolveReadOnlyAdapterContext(context.Context, AdapterContextRequest) (AdapterContextResult, error)
}

type LogoutRequest struct {
	Reason string `json:"reason"`

	Method             string `json:"-"`
	Path               string `json:"-"`
	RawQuery           string `json:"-"`
	Body               []byte `json:"-"`
	RequestID          string `json:"-"`
	CorrelationID      string `json:"-"`
	ClientOperationID  string `json:"-"`
	IdempotencyKey     string `json:"-"`
	RawSessionEvidence string `json:"-"`
}

type LogoutResponse struct {
	Replayed bool `json:"-"`
}

type LogoutAllRequest struct {
	Scope         string  `json:"scope"`
	TargetActorID *string `json:"target_actor_id"`
	CaseID        *string `json:"case_id"`
	Reason        string  `json:"reason"`

	Method             string `json:"-"`
	Path               string `json:"-"`
	RawQuery           string `json:"-"`
	Body               []byte `json:"-"`
	RequestID          string `json:"-"`
	CorrelationID      string `json:"-"`
	ClientOperationID  string `json:"-"`
	IdempotencyKey     string `json:"-"`
	RawSessionEvidence string `json:"-"`
	StepUpToken        string `json:"-"`
}

type LogoutAllResponse struct {
	RevokedSessionIDs        []string `json:"revoked_session_ids"`
	AlreadyRevokedSessionIDs []string `json:"already_revoked_session_ids"`
	Replayed                 bool     `json:"-"`
}

type SessionListRequest struct {
	TargetActorID *string `json:"-"`
	CaseID        *string `json:"-"`

	Method             string `json:"-"`
	Path               string `json:"-"`
	RawQuery           string `json:"-"`
	Body               []byte `json:"-"`
	RequestID          string `json:"-"`
	CorrelationID      string `json:"-"`
	ClientOperationID  string `json:"-"`
	RawSessionEvidence string `json:"-"`
	StepUpToken        string `json:"-"`
}

type SessionRecord struct {
	SessionID       string    `json:"session_id"`
	DeviceBindingID string    `json:"device_binding_id"`
	ClientSurface   string    `json:"client_surface"`
	Status          string    `json:"status"`
	RiskLevel       string    `json:"risk_level"`
	CreatedAt       time.Time `json:"created_at"`
	LastSeenAt      time.Time `json:"last_seen_at"`
	ExpiresAt       time.Time `json:"expires_at"`
	Current         bool      `json:"current"`

	ActorID  string `json:"-"`
	TenantID string `json:"-"`
}

type SessionListResponse struct {
	Sessions []SessionRecord `json:"sessions"`
	Replayed bool            `json:"-"`
}

type SessionRevokeRequest struct {
	SessionID string  `json:"-"`
	CaseID    *string `json:"case_id"`
	Reason    string  `json:"reason"`

	Method             string `json:"-"`
	Path               string `json:"-"`
	RawQuery           string `json:"-"`
	Body               []byte `json:"-"`
	RequestID          string `json:"-"`
	CorrelationID      string `json:"-"`
	ClientOperationID  string `json:"-"`
	IdempotencyKey     string `json:"-"`
	RawSessionEvidence string `json:"-"`
	StepUpToken        string `json:"-"`
}

type SessionRevokeResponse struct {
	SessionID      string    `json:"session_id"`
	Status         string    `json:"status"`
	RevokedAt      time.Time `json:"revoked_at"`
	AlreadyRevoked bool      `json:"already_revoked"`
	Replayed       bool      `json:"-"`
}

type SessionEvidenceRequest struct {
	RawSessionEvidence string
	ClientSurface      string
	DeviceBindingProof string
	RequestID          string
	Operation          string
}

type ResolvedSessionEvidence struct {
	Evidence        KratosEvidence
	TenantID        string
	DeviceBindingID string
}

type SessionEvidenceResolver interface {
	ResolveSessionEvidence(context.Context, SessionEvidenceRequest) (ResolvedSessionEvidence, error)
}

type KratosCurrentSessionRevocation struct {
	Context   AuthContext
	Evidence  KratosEvidence
	Reason    string
	RequestID string
}

type KratosActorSessionRevocation struct {
	Actor           ActorBinding
	CurrentEvidence KratosEvidence
	TargetActorID   string
	TenantID        string
	CaseID          string
	Scope           string
	ActionKey       string
	Reason          string
	RequestID       string
}

type KratosSessionRevocation struct {
	Context         AuthContext
	CurrentEvidence KratosEvidence
	Session         SessionRecord
	TenantID        string
	CaseID          string
	ActionKey       string
	Reason          string
	RequestID       string
}

type KratosSessionRevoker interface {
	RevokeCurrentSession(context.Context, KratosCurrentSessionRevocation) error
	RevokeActorSessions(context.Context, KratosActorSessionRevocation) error
	RevokeSession(context.Context, KratosSessionRevocation) error
}

type LogoutMutation struct {
	Context         AuthContext
	SessionID       string
	DeviceBindingID string
	Reason          string
	RequestID       string
	IdempotencyKey  string
}

type LogoutAllMutation struct {
	Context        AuthContext
	TargetActorID  string
	TenantID       string
	Scope          string
	CaseID         string
	ActionKey      string
	Reason         string
	RequestID      string
	IdempotencyKey string
}

type LogoutAllResult struct {
	RevokedSessionIDs        []string
	AlreadyRevokedSessionIDs []string
}

type SessionListQuery struct {
	Context       AuthContext
	TargetActorID string
	TenantID      string
	CaseID        string
	RequestID     string
}

type SessionLookupQuery struct {
	Context   AuthContext
	SessionID string
	TenantID  string
	ActorID   string
	RequestID string
}

type SessionRevokeMutation struct {
	Context        AuthContext
	Session        SessionRecord
	TenantID       string
	CaseID         string
	ActionKey      string
	Reason         string
	RequestID      string
	IdempotencyKey string
	RevokedAt      time.Time
}

type SessionRevokeResult struct {
	SessionID      string
	Status         string
	RevokedAt      time.Time
	AlreadyRevoked bool
}

type sessionRevokeScope struct {
	TargetActorID string
	TenantID      string
	CaseID        string
	CrossActor    bool
}

type LocalSessionStore interface {
	RevokeCurrentSession(context.Context, LogoutMutation) error
	ActiveDeviceCount(context.Context, ActorBinding, string) (int, error)
	RevokeActorSessions(context.Context, LogoutAllMutation) (LogoutAllResult, error)
	ListSessions(context.Context, SessionListQuery) ([]SessionRecord, error)
	LookupSession(context.Context, SessionLookupQuery) (SessionRecord, error)
	RevokeSession(context.Context, SessionRevokeMutation) (SessionRevokeResult, error)
}

type StepUpProofRequest struct {
	ActorID         string
	ActorType       ActorType
	ActionKey       string
	Capability      string
	RouteMethod     string
	RoutePattern    string
	TargetActorID   string
	TargetType      string
	TargetID        string
	TargetHash      string
	TenantID        string
	CaseID          string
	SessionID       string
	DeviceBindingID string
	StepUpToken     string
	RequestID       string
}

type StepUpProofVerifier interface {
	VerifyStepUpProof(context.Context, StepUpProofRequest) (AuthorizationDecision, error)
}

type sessionStepUpRequirement struct {
	RouteMethod   string
	RoutePattern  string
	ActionKey     string
	Capability    string
	TargetActorID string
	TargetType    string
	TargetID      string
	CaseID        string
	StepUpToken   string
	RequestID     string
}

type SessionProblemInfo struct {
	Code              string
	RetryAfterSeconds int
}

type sessionProblemError struct {
	problem SessionProblemInfo
	err     error
	replay  bool
}

func (e sessionProblemError) Error() string {
	if e.err != nil {
		return e.err.Error()
	}
	return e.problem.Code
}

func (e sessionProblemError) Unwrap() error {
	return e.err
}

func SessionProblem(code string, err error) error {
	return sessionProblemError{problem: SessionProblemInfo{Code: code}, err: err}
}

func SessionProblemWithRetry(code string, retryAfterSeconds int, err error) error {
	return sessionProblemError{problem: SessionProblemInfo{Code: code, RetryAfterSeconds: retryAfterSeconds}, err: err}
}

func SessionProblemFromError(err error) SessionProblemInfo {
	var problem sessionProblemError
	if errors.As(err, &problem) {
		return problem.problem
	}
	if err == nil {
		return SessionProblemInfo{}
	}
	return SessionProblemInfo{Code: "system.internal"}
}

func sessionProblemReplayed(err error) bool {
	var problem sessionProblemError
	return errors.As(err, &problem) && problem.replay
}

type authenticatedSession struct {
	context  AuthContext
	evidence KratosEvidence
}

func (s *SessionService) SessionContext(ctx context.Context, request SessionContextRequest) (SessionContextResponse, error) {
	if err := idempotency.ValidateKey(request.IdempotencyKey); err != nil {
		return SessionContextResponse{}, SessionProblem(err.Error(), err)
	}
	authenticated, result, err := s.authenticate(ctx, sessionAuthRequest{
		Method:             firstNonEmpty(request.Method, http.MethodPost),
		Path:               firstNonEmpty(request.Path, "/v1/auth/session/context"),
		RawQuery:           request.RawQuery,
		Body:               requestBodyOrMarshal(request.Body, request),
		RequestID:          request.RequestID,
		CorrelationID:      request.CorrelationID,
		ClientOperationID:  request.ClientOperationID,
		IdempotencyKey:     request.IdempotencyKey,
		IdempotencyScope:   DefaultSessionContextIdempotencyScope,
		RawSessionEvidence: request.RawSessionEvidence,
		ClientSurface:      request.ClientSurface,
		DeviceBindingProof: request.DeviceBindingProof,
		Operation:          "session_context",
	})
	if err != nil {
		return SessionContextResponse{}, err
	}
	if !result.Decision.Allowed {
		return SessionContextResponse{}, SessionProblem(sessionProblemCodeFromDecision(result.Decision), errors.New("session context denied"))
	}
	response := publicSessionContext(authenticated.context, authenticated.evidence.ExpiresAt)
	response.Replayed = result.Replayed
	return response, nil
}

func (s *SessionService) RouteAuthContext(ctx context.Context, request RouteAuthContextRequest) (RouteAuthContextResponse, error) {
	authenticated, result, err := s.authenticateRouteReadOnly(ctx, sessionAuthRequest{
		Method:             firstNonEmpty(request.Method, http.MethodGet),
		Path:               request.Path,
		RawQuery:           request.RawQuery,
		Body:               []byte("{}"),
		RequestID:          request.RequestID,
		CorrelationID:      request.CorrelationID,
		ClientOperationID:  request.ClientOperationID,
		RawSessionEvidence: request.RawSessionEvidence,
		ClientSurface:      request.ClientSurface,
		DeviceBindingProof: request.DeviceBindingProof,
		Operation:          firstNonEmpty(request.Operation, "route_auth"),
	})
	if err != nil {
		return RouteAuthContextResponse{}, err
	}
	if !result.Decision.Allowed {
		return RouteAuthContextResponse{}, SessionProblem(sessionProblemCodeFromDecision(result.Decision), errors.New("route auth context denied"))
	}
	return RouteAuthContextResponse{
		Context:   authenticated.context,
		ExpiresAt: authenticated.evidence.ExpiresAt,
		Replayed:  result.Replayed,
	}, nil
}

func (s *SessionService) Logout(ctx context.Context, request LogoutRequest) (LogoutResponse, error) {
	if err := idempotency.ValidateKey(request.IdempotencyKey); err != nil {
		return LogoutResponse{}, SessionProblem(err.Error(), err)
	}
	authenticated, adapterResult, err := s.authenticate(ctx, sessionAuthRequest{
		Method:             firstNonEmpty(request.Method, http.MethodPost),
		Path:               firstNonEmpty(request.Path, "/v1/auth/logout"),
		RawQuery:           request.RawQuery,
		Body:               requestBodyOrMarshal(request.Body, request),
		RequestID:          request.RequestID,
		CorrelationID:      request.CorrelationID,
		ClientOperationID:  request.ClientOperationID,
		IdempotencyKey:     request.IdempotencyKey,
		IdempotencyScope:   logoutAdapterContextScope,
		RawSessionEvidence: request.RawSessionEvidence,
		Operation:          "logout",
	})
	if err != nil {
		return LogoutResponse{}, err
	}
	if !adapterResult.Decision.Allowed {
		return LogoutResponse{}, SessionProblem(sessionProblemCodeFromDecision(adapterResult.Decision), errors.New("session logout denied"))
	}
	begin, err := s.beginIdempotency(ctx, sessionIdempotencyRequest{
		Method:             firstNonEmpty(request.Method, http.MethodPost),
		Path:               firstNonEmpty(request.Path, "/v1/auth/logout"),
		RawQuery:           request.RawQuery,
		Body:               requestBodyOrMarshal(request.Body, request),
		Context:            authenticated.context,
		Evidence:           authenticated.evidence,
		IdempotencyKey:     request.IdempotencyKey,
		IdempotencyScope:   DefaultLogoutIdempotencyScope,
		RequestID:          request.RequestID,
		CorrelationID:      request.CorrelationID,
		ClientOperationID:  request.ClientOperationID,
		ReplayEvidenceHash: s.replayEvidenceHash(authenticated.evidence),
	})
	if err != nil {
		return LogoutResponse{}, err
	}
	if begin.Outcome == idempotency.BeginReplay {
		if err := replayedSessionProblem(begin.Record); err != nil {
			return LogoutResponse{Replayed: true}, err
		}
		return LogoutResponse{Replayed: true}, nil
	}
	if begin.Outcome != idempotency.BeginStarted {
		return LogoutResponse{}, SessionProblem(sessionProblemCodeFromIdempotency(begin.Outcome), errors.New(begin.Outcome))
	}

	if err := s.writeLogoutAudit(ctx, authenticated.context, DefaultLogoutIdempotencyScope, request.IdempotencyKey, "auth.session.logout", "auth_session", authenticated.context.SessionID, firstNonEmpty(request.Reason, "user_logout"), request.RequestID, nil); err != nil {
		return LogoutResponse{}, s.completeIdempotencyFailure(ctx, authenticated.context.TenantID, DefaultLogoutIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	if s.KratosRevoker == nil || s.LocalSessionStore == nil {
		err := SessionProblem(CodeIdentityAdapterUnavailable, errors.New("session logout dependencies unavailable"))
		return LogoutResponse{}, s.completeIdempotencyFailure(ctx, authenticated.context.TenantID, DefaultLogoutIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	if err := s.KratosRevoker.RevokeCurrentSession(ctx, KratosCurrentSessionRevocation{Context: authenticated.context, Evidence: authenticated.evidence, Reason: firstNonEmpty(request.Reason, "user_logout"), RequestID: request.RequestID}); err != nil {
		err := SessionProblem(CodeIdentityAdapterUnavailable, err)
		return LogoutResponse{}, s.completeIdempotencyFailure(ctx, authenticated.context.TenantID, DefaultLogoutIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	if err := s.LocalSessionStore.RevokeCurrentSession(ctx, LogoutMutation{
		Context:         authenticated.context,
		SessionID:       authenticated.context.SessionID,
		DeviceBindingID: authenticated.context.DeviceBindingID,
		Reason:          firstNonEmpty(request.Reason, "user_logout"),
		RequestID:       request.RequestID,
		IdempotencyKey:  request.IdempotencyKey,
	}); err != nil {
		err := SessionProblem(CodeIdentityAdapterUnavailable, err)
		return LogoutResponse{}, s.completeIdempotencyFailure(ctx, authenticated.context.TenantID, DefaultLogoutIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	if err := s.IdempotencyStore.Complete(ctx, authenticated.context.TenantID, DefaultLogoutIdempotencyScope, request.IdempotencyKey, http.StatusNoContent, nil); err != nil {
		return LogoutResponse{}, SessionProblem("system.internal", err)
	}
	return LogoutResponse{}, nil
}

func (s *SessionService) LogoutAll(ctx context.Context, request LogoutAllRequest) (LogoutAllResponse, error) {
	if err := idempotency.ValidateKey(request.IdempotencyKey); err != nil {
		return LogoutAllResponse{}, SessionProblem(err.Error(), err)
	}
	authenticated, adapterResult, err := s.authenticate(ctx, sessionAuthRequest{
		Method:             firstNonEmpty(request.Method, http.MethodPost),
		Path:               firstNonEmpty(request.Path, "/v1/auth/logout-all"),
		RawQuery:           request.RawQuery,
		Body:               requestBodyOrMarshal(request.Body, request),
		RequestID:          request.RequestID,
		CorrelationID:      request.CorrelationID,
		ClientOperationID:  request.ClientOperationID,
		IdempotencyKey:     request.IdempotencyKey,
		IdempotencyScope:   logoutAllAdapterContextScope,
		RawSessionEvidence: request.RawSessionEvidence,
		Operation:          "logout_all",
	})
	if err != nil {
		return LogoutAllResponse{}, err
	}
	if !adapterResult.Decision.Allowed {
		return LogoutAllResponse{}, SessionProblem(sessionProblemCodeFromDecision(adapterResult.Decision), errors.New("session logout-all denied"))
	}
	scope := firstNonEmpty(request.Scope, LogoutAllScopeOwnActor)
	begin, err := s.beginIdempotency(ctx, sessionIdempotencyRequest{
		Method:             firstNonEmpty(request.Method, http.MethodPost),
		Path:               firstNonEmpty(request.Path, "/v1/auth/logout-all"),
		RawQuery:           request.RawQuery,
		Body:               requestBodyOrMarshal(request.Body, request),
		Context:            authenticated.context,
		Evidence:           authenticated.evidence,
		IdempotencyKey:     request.IdempotencyKey,
		IdempotencyScope:   DefaultLogoutAllIdempotencyScope,
		RequestID:          request.RequestID,
		CorrelationID:      request.CorrelationID,
		ClientOperationID:  request.ClientOperationID,
		ReplayEvidenceHash: s.replayEvidenceHash(authenticated.evidence) + "\n" + safeStepUpTokenHash(request.StepUpToken),
	})
	if err != nil {
		return LogoutAllResponse{}, err
	}
	if begin.Outcome == idempotency.BeginReplay {
		if err := replayedSessionProblem(begin.Record); err != nil {
			return LogoutAllResponse{Replayed: true}, err
		}
		var replay LogoutAllResponse
		if err := json.Unmarshal(begin.Record.ResponseBody, &replay); err != nil {
			return LogoutAllResponse{}, SessionProblem("system.internal", err)
		}
		replay.Replayed = true
		return replay, nil
	}
	if begin.Outcome != idempotency.BeginStarted {
		return LogoutAllResponse{}, SessionProblem(sessionProblemCodeFromIdempotency(begin.Outcome), errors.New(begin.Outcome))
	}

	targetActorID, targetTenantID, actionKey, _, caseID, err := s.authorizeLogoutAll(ctx, authenticated.context, scope, request)
	if err != nil {
		return LogoutAllResponse{}, s.completeIdempotencyFailure(ctx, authenticated.context.TenantID, DefaultLogoutAllIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}

	auditContext := authenticated.context
	if targetTenantID != "" {
		auditContext.TenantID = targetTenantID
	}
	if err := s.writeLogoutAudit(ctx, auditContext, DefaultLogoutAllIdempotencyScope, request.IdempotencyKey, "auth.session.logout_all", "auth_actor", targetActorID, firstNonEmpty(request.Reason, "user_requested"), request.RequestID, map[string]any{
		"scope":      scope,
		"action_key": actionKey,
		"case_id":    caseID,
	}); err != nil {
		return LogoutAllResponse{}, s.completeIdempotencyFailure(ctx, authenticated.context.TenantID, DefaultLogoutAllIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	if s.KratosRevoker == nil || s.LocalSessionStore == nil {
		err := SessionProblem(CodeIdentityAdapterUnavailable, errors.New("session logout-all dependencies unavailable"))
		return LogoutAllResponse{}, s.completeIdempotencyFailure(ctx, authenticated.context.TenantID, DefaultLogoutAllIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	if err := s.KratosRevoker.RevokeActorSessions(ctx, KratosActorSessionRevocation{
		Actor:           ActorBinding{ActorID: authenticated.context.ActorID, ActorType: authenticated.context.ActorType},
		CurrentEvidence: authenticated.evidence,
		TargetActorID:   targetActorID,
		TenantID:        targetTenantID,
		CaseID:          caseID,
		Scope:           scope,
		ActionKey:       actionKey,
		Reason:          firstNonEmpty(request.Reason, "user_requested"),
		RequestID:       request.RequestID,
	}); err != nil {
		err := SessionProblem(CodeIdentityAdapterUnavailable, err)
		return LogoutAllResponse{}, s.completeIdempotencyFailure(ctx, authenticated.context.TenantID, DefaultLogoutAllIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	result, err := s.LocalSessionStore.RevokeActorSessions(ctx, LogoutAllMutation{
		Context:        authenticated.context,
		TargetActorID:  targetActorID,
		TenantID:       targetTenantID,
		Scope:          scope,
		CaseID:         caseID,
		ActionKey:      actionKey,
		Reason:         firstNonEmpty(request.Reason, "user_requested"),
		RequestID:      request.RequestID,
		IdempotencyKey: request.IdempotencyKey,
	})
	if err != nil {
		err := SessionProblem(CodeIdentityAdapterUnavailable, err)
		return LogoutAllResponse{}, s.completeIdempotencyFailure(ctx, authenticated.context.TenantID, DefaultLogoutAllIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	response := LogoutAllResponse{
		RevokedSessionIDs:        safeSessionIDs(result.RevokedSessionIDs),
		AlreadyRevokedSessionIDs: safeSessionIDs(result.AlreadyRevokedSessionIDs),
	}
	body, err := json.Marshal(response)
	if err != nil {
		return LogoutAllResponse{}, SessionProblem("system.internal", err)
	}
	if err := s.IdempotencyStore.Complete(ctx, authenticated.context.TenantID, DefaultLogoutAllIdempotencyScope, request.IdempotencyKey, http.StatusOK, body); err != nil {
		return LogoutAllResponse{}, SessionProblem("system.internal", err)
	}
	return response, nil
}

func (s *SessionService) ListSessions(ctx context.Context, request SessionListRequest) (SessionListResponse, error) {
	authenticated, adapterResult, err := s.authenticate(ctx, sessionAuthRequest{
		Method:             firstNonEmpty(request.Method, http.MethodGet),
		Path:               firstNonEmpty(request.Path, "/v1/auth/sessions"),
		RawQuery:           request.RawQuery,
		Body:               requestBodyOrMarshal(request.Body, map[string]any{}),
		RequestID:          request.RequestID,
		CorrelationID:      request.CorrelationID,
		ClientOperationID:  request.ClientOperationID,
		IdempotencyKey:     firstNonEmpty(request.ClientOperationID, "session-list:"+firstNonEmpty(request.RequestID, "anonymous")),
		IdempotencyScope:   sessionListAdapterContextScope,
		RawSessionEvidence: request.RawSessionEvidence,
		Operation:          "session_list",
	})
	if err != nil {
		return SessionListResponse{}, err
	}
	if !adapterResult.Decision.Allowed {
		return SessionListResponse{}, SessionProblem(sessionProblemCodeFromDecision(adapterResult.Decision), errors.New("session list denied"))
	}
	if s.LocalSessionStore == nil {
		return SessionListResponse{}, SessionProblem(CodeIdentityAdapterUnavailable, errors.New("session store unavailable"))
	}
	targetActorID, targetTenantID, caseID, crossActor, err := s.authorizeSessionList(ctx, authenticated.context, request)
	if err != nil {
		return SessionListResponse{}, err
	}
	if crossActor {
		auditContext := authenticated.context
		auditContext.TenantID = targetTenantID
		if err := s.writeLogoutAudit(ctx, auditContext, "auth.session.read.v1", firstNonEmpty(request.RequestID, "session-list"), "auth.session.read_any", "auth_actor", targetActorID, "support_case_read", request.RequestID, map[string]any{
			"case_id":    caseID,
			"action_key": StepUpActionSessionReadAny,
		}); err != nil {
			return SessionListResponse{}, err
		}
	}
	sessions, err := s.LocalSessionStore.ListSessions(ctx, SessionListQuery{
		Context:       authenticated.context,
		TargetActorID: targetActorID,
		TenantID:      targetTenantID,
		CaseID:        caseID,
		RequestID:     request.RequestID,
	})
	if err != nil {
		return SessionListResponse{}, SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	return SessionListResponse{Sessions: publicSessionRecords(sessions, authenticated.context)}, nil
}

func (s *SessionService) RevokeSession(ctx context.Context, request SessionRevokeRequest) (SessionRevokeResponse, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if !safeZapnaSessionID(sessionID) {
		return SessionRevokeResponse{}, SessionProblem("request.validation_failed", errors.New("unsafe session reference"))
	}
	if err := idempotency.ValidateKey(request.IdempotencyKey); err != nil {
		return SessionRevokeResponse{}, SessionProblem(err.Error(), err)
	}
	authenticated, adapterResult, err := s.authenticate(ctx, sessionAuthRequest{
		Method:             firstNonEmpty(request.Method, http.MethodDelete),
		Path:               firstNonEmpty(request.Path, "/v1/auth/sessions/"+sessionID),
		RawQuery:           request.RawQuery,
		Body:               requestBodyOrMarshal(request.Body, request),
		RequestID:          request.RequestID,
		CorrelationID:      request.CorrelationID,
		ClientOperationID:  request.ClientOperationID,
		IdempotencyKey:     request.IdempotencyKey,
		IdempotencyScope:   sessionRevokeAdapterContextScope,
		RawSessionEvidence: request.RawSessionEvidence,
		Operation:          "session_revoke",
	})
	if err != nil {
		return SessionRevokeResponse{}, err
	}
	if !adapterResult.Decision.Allowed {
		return SessionRevokeResponse{}, SessionProblem(sessionProblemCodeFromDecision(adapterResult.Decision), errors.New("session revoke denied"))
	}
	scope, err := s.preflightSessionRevokeScope(ctx, authenticated.context, request)
	if err != nil {
		return SessionRevokeResponse{}, err
	}
	idempotencyContext := authenticated.context
	idempotencyContext.TenantID = scope.TenantID
	idempotencyTenantID := idempotencyContext.TenantID
	begin, err := s.beginIdempotency(ctx, sessionIdempotencyRequest{
		Method:             firstNonEmpty(request.Method, http.MethodDelete),
		Path:               firstNonEmpty(request.Path, "/v1/auth/sessions/"+sessionID),
		RawQuery:           request.RawQuery,
		Body:               requestBodyOrMarshal(request.Body, request),
		Context:            idempotencyContext,
		Evidence:           authenticated.evidence,
		IdempotencyKey:     request.IdempotencyKey,
		IdempotencyScope:   DefaultSessionRevokeIdempotencyScope,
		RequestID:          request.RequestID,
		CorrelationID:      request.CorrelationID,
		ClientOperationID:  request.ClientOperationID,
		ReplayEvidenceHash: s.replayEvidenceHash(authenticated.evidence) + "\n" + safeStepUpTokenHash(request.StepUpToken),
	})
	if err != nil {
		return SessionRevokeResponse{}, err
	}
	if begin.Outcome == idempotency.BeginReplay {
		if err := replayedSessionProblem(begin.Record); err != nil {
			return SessionRevokeResponse{Replayed: true}, err
		}
		var replay SessionRevokeResponse
		if err := json.Unmarshal(begin.Record.ResponseBody, &replay); err != nil {
			return SessionRevokeResponse{}, SessionProblem("system.internal", err)
		}
		replay.Replayed = true
		return replay, nil
	}
	if begin.Outcome != idempotency.BeginStarted {
		return SessionRevokeResponse{}, SessionProblem(sessionProblemCodeFromIdempotency(begin.Outcome), errors.New(begin.Outcome))
	}

	if s.LocalSessionStore == nil || s.KratosRevoker == nil {
		err := SessionProblem(CodeIdentityAdapterUnavailable, errors.New("session revoke dependencies unavailable"))
		return SessionRevokeResponse{}, s.completeIdempotencyFailure(ctx, idempotencyTenantID, DefaultSessionRevokeIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	lookup := SessionLookupQuery{
		Context:   authenticated.context,
		SessionID: sessionID,
		TenantID:  scope.TenantID,
		ActorID:   scope.TargetActorID,
		RequestID: request.RequestID,
	}
	session, err := s.LocalSessionStore.LookupSession(ctx, lookup)
	if err != nil {
		if errors.Is(err, ErrDeviceBindingNotFound) && scope.CrossActor {
			err = SessionProblem(CodeCapabilityDenied, err)
		} else if errors.Is(err, ErrDeviceBindingNotFound) {
			err = SessionProblem("object.not_found", err)
		} else {
			err = SessionProblem(CodeIdentityAdapterUnavailable, err)
		}
		return SessionRevokeResponse{}, s.completeIdempotencyFailure(ctx, idempotencyTenantID, DefaultSessionRevokeIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	if err := validateSessionRevokeScope(authenticated.context, session, scope); err != nil {
		return SessionRevokeResponse{}, s.completeIdempotencyFailure(ctx, idempotencyTenantID, DefaultSessionRevokeIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	targetTenantID := scope.TenantID
	caseID := scope.CaseID
	actionKey, err := s.authorizeSessionRevokeProof(ctx, authenticated.context, session, request, caseID, scope.CrossActor)
	if err != nil {
		return SessionRevokeResponse{}, s.completeIdempotencyFailure(ctx, idempotencyTenantID, DefaultSessionRevokeIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	auditContext := authenticated.context
	auditContext.TenantID = targetTenantID
	if err := s.writeLogoutAudit(ctx, auditContext, DefaultSessionRevokeIdempotencyScope, request.IdempotencyKey, "auth.session.revoked", "auth_session", sessionID, firstNonEmpty(request.Reason, "user_requested"), request.RequestID, map[string]any{
		"case_id":    caseID,
		"action_key": actionKey,
	}); err != nil {
		return SessionRevokeResponse{}, s.completeIdempotencyFailure(ctx, idempotencyTenantID, DefaultSessionRevokeIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	if err := s.KratosRevoker.RevokeSession(ctx, KratosSessionRevocation{
		Context:         authenticated.context,
		CurrentEvidence: authenticated.evidence,
		Session:         session,
		TenantID:        targetTenantID,
		CaseID:          caseID,
		ActionKey:       actionKey,
		Reason:          firstNonEmpty(request.Reason, "user_requested"),
		RequestID:       request.RequestID,
	}); err != nil {
		err := SessionProblem(CodeIdentityAdapterUnavailable, err)
		return SessionRevokeResponse{}, s.completeIdempotencyFailure(ctx, idempotencyTenantID, DefaultSessionRevokeIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	now := s.now()
	result, err := s.LocalSessionStore.RevokeSession(ctx, SessionRevokeMutation{
		Context:        authenticated.context,
		Session:        session,
		TenantID:       targetTenantID,
		CaseID:         caseID,
		ActionKey:      actionKey,
		Reason:         firstNonEmpty(request.Reason, "user_requested"),
		RequestID:      request.RequestID,
		IdempotencyKey: request.IdempotencyKey,
		RevokedAt:      now,
	})
	if err != nil {
		err := SessionProblem(CodeIdentityAdapterUnavailable, err)
		return SessionRevokeResponse{}, s.completeIdempotencyFailure(ctx, idempotencyTenantID, DefaultSessionRevokeIdempotencyScope, request.IdempotencyKey, request.RequestID, err)
	}
	response := SessionRevokeResponse{
		SessionID:      sessionID,
		Status:         firstNonEmpty(result.Status, "revoked"),
		RevokedAt:      firstNonZeroTime(result.RevokedAt, now),
		AlreadyRevoked: result.AlreadyRevoked,
	}
	if safeZapnaSessionID(result.SessionID) {
		response.SessionID = result.SessionID
	}
	body, err := json.Marshal(response)
	if err != nil {
		return SessionRevokeResponse{}, SessionProblem("system.internal", err)
	}
	if err := s.IdempotencyStore.Complete(ctx, idempotencyTenantID, DefaultSessionRevokeIdempotencyScope, request.IdempotencyKey, http.StatusOK, body); err != nil {
		return SessionRevokeResponse{}, SessionProblem("system.internal", err)
	}
	return response, nil
}

type sessionAuthRequest struct {
	Method             string
	Path               string
	RawQuery           string
	Body               []byte
	RequestID          string
	CorrelationID      string
	ClientOperationID  string
	IdempotencyKey     string
	IdempotencyScope   string
	RawSessionEvidence string
	ClientSurface      string
	DeviceBindingProof string
	Operation          string
}

func (s *SessionService) authenticate(ctx context.Context, request sessionAuthRequest) (authenticatedSession, AdapterContextResult, error) {
	if s == nil || s.AdapterContext == nil || s.EvidenceResolver == nil {
		return authenticatedSession{}, AdapterContextResult{}, SessionProblem(CodeIdentityAdapterUnavailable, errors.New("session adapter unavailable"))
	}
	if strings.TrimSpace(request.RawSessionEvidence) == "" {
		return authenticatedSession{}, AdapterContextResult{}, SessionProblem(CodeIdentitySessionInvalid, errors.New("session evidence missing"))
	}
	resolved, err := s.EvidenceResolver.ResolveSessionEvidence(ctx, SessionEvidenceRequest{
		RawSessionEvidence: request.RawSessionEvidence,
		ClientSurface:      request.ClientSurface,
		DeviceBindingProof: request.DeviceBindingProof,
		RequestID:          request.RequestID,
		Operation:          request.Operation,
	})
	if err != nil {
		return authenticatedSession{}, AdapterContextResult{}, normalizeSessionError(err, CodeIdentityAdapterUnavailable)
	}
	deviceProof, err := s.deviceBindingProofForAdapter(request.DeviceBindingProof, resolved.DeviceBindingID, request.Operation)
	if err != nil {
		return authenticatedSession{}, AdapterContextResult{}, err
	}
	adapterResult, err := s.AdapterContext.ValidateAdapterContext(ctx, AdapterContextRequest{
		Method:                 request.Method,
		Path:                   request.Path,
		RawQuery:               request.RawQuery,
		Body:                   request.Body,
		TenantID:               resolved.TenantID,
		DeviceBindingID:        resolved.DeviceBindingID,
		DeviceBindingProof:     deviceProof,
		RequestID:              request.RequestID,
		CorrelationID:          request.CorrelationID,
		ClientOperationID:      request.ClientOperationID,
		IdempotencyKey:         request.IdempotencyKey,
		IdempotencyScope:       request.IdempotencyScope,
		RequiredAssuranceLevel: AssuranceLevel1,
		Evidence:               resolved.Evidence,
	})
	if err != nil {
		return authenticatedSession{}, AdapterContextResult{}, normalizeSessionError(err, CodeIdentityAdapterUnavailable)
	}
	if !adapterResult.Decision.Allowed {
		return authenticatedSession{}, adapterResult, nil
	}
	return authenticatedSession{context: adapterResult.Context, evidence: resolved.Evidence}, adapterResult, nil
}

func (s *SessionService) authenticateRouteReadOnly(ctx context.Context, request sessionAuthRequest) (authenticatedSession, AdapterContextResult, error) {
	if s == nil || s.AdapterContext == nil || s.EvidenceResolver == nil {
		return authenticatedSession{}, AdapterContextResult{}, SessionProblem(CodeIdentityAdapterUnavailable, errors.New("session adapter unavailable"))
	}
	adapter, ok := s.AdapterContext.(routeReadOnlyAuthContextAdapter)
	if !ok || adapter == nil {
		return authenticatedSession{}, AdapterContextResult{}, SessionProblem(CodeIdentityAdapterUnavailable, errors.New("read-only session adapter unavailable"))
	}
	if strings.TrimSpace(request.RawSessionEvidence) == "" {
		return authenticatedSession{}, AdapterContextResult{}, SessionProblem(CodeIdentitySessionInvalid, errors.New("session evidence missing"))
	}
	resolved, err := s.EvidenceResolver.ResolveSessionEvidence(ctx, SessionEvidenceRequest{
		RawSessionEvidence: request.RawSessionEvidence,
		ClientSurface:      request.ClientSurface,
		DeviceBindingProof: request.DeviceBindingProof,
		RequestID:          request.RequestID,
		Operation:          request.Operation,
	})
	if err != nil {
		return authenticatedSession{}, AdapterContextResult{}, normalizeSessionError(err, CodeIdentityAdapterUnavailable)
	}
	deviceProof, err := s.deviceBindingProofForAdapter(request.DeviceBindingProof, resolved.DeviceBindingID, request.Operation)
	if err != nil {
		return authenticatedSession{}, AdapterContextResult{}, err
	}
	adapterResult, err := adapter.ResolveReadOnlyAdapterContext(ctx, AdapterContextRequest{
		Method:                 request.Method,
		Path:                   request.Path,
		RawQuery:               request.RawQuery,
		Body:                   request.Body,
		TenantID:               resolved.TenantID,
		DeviceBindingID:        resolved.DeviceBindingID,
		DeviceBindingProof:     deviceProof,
		RequestID:              request.RequestID,
		CorrelationID:          request.CorrelationID,
		ClientOperationID:      request.ClientOperationID,
		RequiredAssuranceLevel: AssuranceLevel1,
		Evidence:               resolved.Evidence,
	})
	if err != nil {
		return authenticatedSession{}, AdapterContextResult{}, normalizeSessionError(err, CodeIdentityAdapterUnavailable)
	}
	if !adapterResult.Decision.Allowed {
		return authenticatedSession{}, adapterResult, nil
	}
	return authenticatedSession{context: adapterResult.Context, evidence: resolved.Evidence}, adapterResult, nil
}

func (s *SessionService) deviceBindingProofForAdapter(rawProof string, resolvedDeviceBindingID string, operation string) (DeviceBindingProof, error) {
	if strings.TrimSpace(rawProof) == "" && strings.TrimSpace(resolvedDeviceBindingID) != "" {
		if !operationAllowsTrustedDeviceBinding(operation) {
			return DeviceBindingProof{}, SessionProblem("auth.device_binding_failed", errors.New("device binding proof required"))
		}
		return DeviceBindingProof{
			DeviceBindingID:    strings.TrimSpace(resolvedDeviceBindingID),
			AllowMissingSecret: true,
		}, nil
	}
	parsed, err := ParseDeviceBindingProof(rawProof)
	if err != nil {
		return DeviceBindingProof{}, SessionProblem("auth.device_binding_failed", err)
	}
	if strings.TrimSpace(resolvedDeviceBindingID) != "" && strings.TrimSpace(resolvedDeviceBindingID) != parsed.DeviceBindingID {
		return DeviceBindingProof{}, SessionProblem("auth.device_binding_failed", errors.New("device proof binding mismatch"))
	}
	if s == nil || s.AdapterContext == nil {
		return DeviceBindingProof{}, SessionProblem(CodeIdentityAdapterUnavailable, errors.New("session adapter unavailable"))
	}
	secretHash, err := s.AdapterContext.DeviceBindingSecretDigest(parsed.DeviceBindingID, parsed.Secret)
	if err != nil {
		return DeviceBindingProof{}, SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	return DeviceBindingProof{DeviceBindingID: parsed.DeviceBindingID, SecretHash: secretHash}, nil
}

func operationAllowsTrustedDeviceBinding(operation string) bool {
	switch strings.TrimSpace(operation) {
	case "logout", "logout_all", "session_list", "session_revoke":
		return true
	case "catalog_read":
		return true
	case StepUpActionSupportRecoveryRiskUnlock:
		return true
	default:
		return false
	}
}

type sessionIdempotencyRequest struct {
	Method             string
	Path               string
	RawQuery           string
	Body               []byte
	Context            AuthContext
	Evidence           KratosEvidence
	IdempotencyKey     string
	IdempotencyScope   string
	RequestID          string
	CorrelationID      string
	ClientOperationID  string
	ReplayEvidenceHash string
}

func (s *SessionService) beginIdempotency(ctx context.Context, request sessionIdempotencyRequest) (idempotency.BeginResult, error) {
	if s == nil || s.IdempotencyStore == nil {
		return idempotency.BeginResult{}, SessionProblem(CodeIdentityAdapterUnavailable, errors.New("idempotency store unavailable"))
	}
	requestHash, err := idempotency.CanonicalRequestHash(idempotency.HashInput{
		Method:             request.Method,
		Path:               request.Path,
		RawQuery:           request.RawQuery,
		Body:               request.Body,
		ActorID:            request.Context.ActorID,
		ActorType:          string(request.Context.ActorType),
		TenantID:           request.Context.TenantID,
		Scope:              request.IdempotencyScope,
		ReplayEvidenceHash: request.ReplayEvidenceHash,
		RequestID:          request.RequestID,
		CorrelationID:      request.CorrelationID,
		ClientOperationID:  request.ClientOperationID,
	})
	if err != nil {
		return idempotency.BeginResult{}, SessionProblem("request.validation_failed", err)
	}
	begin, err := s.IdempotencyStore.Begin(ctx, idempotency.Record{
		TenantID:    request.Context.TenantID,
		Scope:       request.IdempotencyScope,
		Key:         request.IdempotencyKey,
		RequestHash: requestHash,
		ActorType:   string(request.Context.ActorType),
		ActorID:     request.Context.ActorID,
		RequestID:   request.RequestID,
		ExpiresAt:   s.now().Add(24 * time.Hour),
	})
	if err != nil {
		return idempotency.BeginResult{}, SessionProblem("system.internal", err)
	}
	return begin, nil
}

func (s *SessionService) authorizeLogoutAll(ctx context.Context, authContext AuthContext, scope string, request LogoutAllRequest) (targetActorID string, targetTenantID string, actionKey string, capability string, caseID string, err error) {
	switch scope {
	case LogoutAllScopeOwnActor:
		targetActorID = authContext.ActorID
		if request.TargetActorID != nil && *request.TargetActorID != "" && *request.TargetActorID != authContext.ActorID {
			return "", "", "", "", "", SessionProblem(CodeCapabilityDenied, errors.New("own actor logout-all cannot target another actor"))
		}
		targetTenantID = authContext.TenantID
		actionKey = StepUpActionSessionLogoutAll
		capability = CapabilityAuthSessionLogoutAllOwn
		if s.LocalSessionStore == nil {
			return "", "", "", "", "", SessionProblem(CodeIdentityAdapterUnavailable, errors.New("session store unavailable"))
		}
		count, countErr := s.LocalSessionStore.ActiveDeviceCount(ctx, ActorBinding{ActorID: authContext.ActorID, ActorType: authContext.ActorType}, authContext.TenantID)
		if countErr != nil {
			return "", "", "", "", "", SessionProblem(CodeIdentityAdapterUnavailable, countErr)
		}
		if count > 1 {
			if err := s.requireStepUp(ctx, authContext, sessionStepUpRequirement{
				RouteMethod:   http.MethodPost,
				RoutePattern:  "/v1/auth/logout-all",
				ActionKey:     actionKey,
				Capability:    capability,
				TargetActorID: targetActorID,
				TargetType:    "actor",
				TargetID:      targetActorID,
				StepUpToken:   request.StepUpToken,
				RequestID:     request.RequestID,
			}); err != nil {
				return "", "", "", "", "", err
			}
		}
		return targetActorID, targetTenantID, actionKey, capability, "", nil
	case LogoutAllScopeTargetActor:
		if request.TargetActorID == nil || strings.TrimSpace(*request.TargetActorID) == "" {
			return "", "", "", "", "", SessionProblem(CodeCapabilityDenied, errors.New("target actor is required"))
		}
		targetActorID = strings.TrimSpace(*request.TargetActorID)
		if request.CaseID == nil || strings.TrimSpace(*request.CaseID) == "" {
			return "", "", "", "", "", SessionProblem(CodeCaseRequired, errors.New("case context is required"))
		}
		caseID = strings.TrimSpace(*request.CaseID)
		if authContext.ActorType != ActorTypePlatformMember {
			return "", "", "", "", "", SessionProblem(CodeCapabilityDenied, errors.New("session revoke capability denied"))
		}
		actionKey = StepUpActionSessionRevokeAny
		capability = CapabilityAuthSessionRevokeAny
		if s.TargetLoader == nil {
			return "", "", "", "", "", SessionProblem(CodeIdentityAdapterUnavailable, errors.New("case target loader unavailable"))
		}
		target, decision, err := s.TargetLoader.Load(ctx, TargetLoadRequest{
			ActionKey:       actionKey,
			ActorID:         authContext.ActorID,
			TenantID:        authContext.TenantID,
			Binding:         TargetBindingCase,
			RouteTargetType: "actor",
			RouteTargetID:   targetActorID,
			CaseID:          caseID,
			Capability:      capability,
			Now:             s.now(),
		})
		if err != nil {
			return "", "", "", "", "", SessionProblem(CodeIdentityAdapterUnavailable, err)
		}
		if !decision.Allowed {
			return "", "", "", "", "", SessionProblem(sessionProblemCodeFromTargetDecision(decision), errors.New("case does not authorize target actor"))
		}
		targetTenantID = firstNonEmpty(target.AuthorizedTenantID, authContext.TenantID)
		if err := s.requireStepUp(ctx, authContext, sessionStepUpRequirement{
			RouteMethod:   http.MethodPost,
			RoutePattern:  "/v1/auth/logout-all",
			ActionKey:     actionKey,
			Capability:    capability,
			TargetActorID: targetActorID,
			TargetType:    "actor",
			TargetID:      targetActorID,
			CaseID:        caseID,
			StepUpToken:   request.StepUpToken,
			RequestID:     request.RequestID,
		}); err != nil {
			return "", "", "", "", "", err
		}
		return targetActorID, targetTenantID, actionKey, capability, caseID, nil
	default:
		return "", "", "", "", "", SessionProblem(CodeCapabilityDenied, errors.New("logout-all scope is unsupported"))
	}
}

func (s *SessionService) authorizeSessionList(ctx context.Context, authContext AuthContext, request SessionListRequest) (targetActorID string, targetTenantID string, caseID string, crossActor bool, err error) {
	targetActorID = authContext.ActorID
	if request.TargetActorID != nil && strings.TrimSpace(*request.TargetActorID) != "" {
		targetActorID = strings.TrimSpace(*request.TargetActorID)
	}
	if targetActorID == authContext.ActorID {
		return targetActorID, authContext.TenantID, "", false, nil
	}
	if request.CaseID == nil || strings.TrimSpace(*request.CaseID) == "" {
		return "", "", "", false, SessionProblem(CodeCaseRequired, errors.New("case context is required"))
	}
	caseID = strings.TrimSpace(*request.CaseID)
	if authContext.ActorType != ActorTypePlatformMember {
		return "", "", "", false, SessionProblem(CodeCapabilityDenied, errors.New("session read capability denied"))
	}
	if s.TargetLoader == nil {
		return "", "", "", false, SessionProblem(CodeIdentityAdapterUnavailable, errors.New("case target loader unavailable"))
	}
	target, decision, err := s.TargetLoader.Load(ctx, TargetLoadRequest{
		ActionKey:       StepUpActionSessionReadAny,
		ActorID:         authContext.ActorID,
		TenantID:        authContext.TenantID,
		Binding:         TargetBindingCase,
		RouteTargetType: "actor",
		RouteTargetID:   targetActorID,
		CaseID:          caseID,
		Capability:      CapabilityAuthSessionReadAny,
		Now:             s.now(),
	})
	if err != nil {
		return "", "", "", false, SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	if !decision.Allowed {
		return "", "", "", false, SessionProblem(sessionProblemCodeFromTargetDecision(decision), errors.New("case does not authorize target actor"))
	}
	targetTenantID = strings.TrimSpace(target.AuthorizedTenantID)
	if targetTenantID == "" {
		return "", "", "", false, SessionProblem(CodeCapabilityDenied, errors.New("case must authorize target tenant for session list"))
	}
	if err := s.requireStepUp(ctx, authContext, sessionStepUpRequirement{
		RouteMethod:   http.MethodGet,
		RoutePattern:  "/v1/auth/sessions",
		ActionKey:     StepUpActionSessionReadAny,
		Capability:    CapabilityAuthSessionReadAny,
		TargetActorID: targetActorID,
		TargetType:    "actor",
		TargetID:      targetActorID,
		CaseID:        caseID,
		StepUpToken:   request.StepUpToken,
		RequestID:     request.RequestID,
	}); err != nil {
		return "", "", "", false, err
	}
	return targetActorID, targetTenantID, caseID, true, nil
}

func (s *SessionService) preflightSessionRevokeScope(ctx context.Context, authContext AuthContext, request SessionRevokeRequest) (sessionRevokeScope, error) {
	caseID := ""
	if request.CaseID != nil {
		caseID = strings.TrimSpace(*request.CaseID)
	}
	if caseID == "" {
		if authContext.ActorType == ActorTypePlatformMember && strings.TrimSpace(request.SessionID) != authContext.SessionID {
			return sessionRevokeScope{}, SessionProblem(CodeCaseRequired, errors.New("case context is required"))
		}
		return sessionRevokeScope{
			TargetActorID: authContext.ActorID,
			TenantID:      authContext.TenantID,
			CrossActor:    false,
		}, nil
	}
	if authContext.ActorType != ActorTypePlatformMember {
		return sessionRevokeScope{}, SessionProblem(CodeCapabilityDenied, errors.New("session revoke capability denied"))
	}
	if s == nil || s.TargetLoader == nil || s.TargetLoader.sources.Cases == nil || s.TargetLoader.sources.Capabilities == nil {
		return sessionRevokeScope{}, SessionProblem(CodeIdentityAdapterUnavailable, errors.New("case target loader unavailable"))
	}
	platformCase, err := s.TargetLoader.sources.Cases.LoadStepUpPlatformCaseTarget(ctx, caseID)
	if err != nil {
		return sessionRevokeScope{}, SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	now := s.now()
	if !platformCase.Exists || platformCase.CaseID != caseID || (!platformCase.ExpiresAt.IsZero() && !platformCase.ExpiresAt.After(now)) || !containsExactString(platformCase.AssignedActorIDs, authContext.ActorID) {
		return sessionRevokeScope{}, SessionProblem(CodeCapabilityDenied, errors.New("case does not authorize session revoke"))
	}
	decision, err := s.TargetLoader.sources.Capabilities.LookupCaseCapability(ctx, authContext.ActorBinding(), caseID, CapabilityAuthSessionRevokeAny)
	if err != nil {
		return sessionRevokeScope{}, SessionProblem(CodeIdentityAdapterUnavailable, err)
	}
	if !decision.Allowed {
		return sessionRevokeScope{}, SessionProblem(sessionProblemCodeFromTargetDecision(decision), errors.New("case capability denied"))
	}
	targetActorID, targetTenantID, ok := singleCaseActorTarget(platformCase)
	if !ok || targetTenantID == "" {
		return sessionRevokeScope{}, SessionProblem(CodeCapabilityDenied, errors.New("case must authorize exactly one actor and tenant for session revoke"))
	}
	return sessionRevokeScope{
		TargetActorID: targetActorID,
		TenantID:      targetTenantID,
		CaseID:        caseID,
		CrossActor:    targetActorID != authContext.ActorID,
	}, nil
}

func validateSessionRevokeScope(authContext AuthContext, session SessionRecord, scope sessionRevokeScope) error {
	if scope.TargetActorID != "" && session.ActorID != scope.TargetActorID {
		return SessionProblem(CodeCapabilityDenied, errors.New("session target actor is not authorized"))
	}
	if !scope.CrossActor && session.ActorID != authContext.ActorID {
		return SessionProblem(CodeCapabilityDenied, errors.New("own session revoke cannot target another actor"))
	}
	if scope.TenantID != "" && session.TenantID != "" && session.TenantID != scope.TenantID {
		return SessionProblem(CodeCapabilityDenied, errors.New("session target tenant is not authorized"))
	}
	return nil
}

func singleCaseActorTarget(platformCase PlatformCaseTarget) (actorID string, tenantID string, ok bool) {
	for _, target := range platformCase.AuthorizedTargets {
		if target.TargetType != "actor" || strings.TrimSpace(target.TargetID) == "" {
			continue
		}
		if actorID != "" && actorID != target.TargetID {
			return "", "", false
		}
		actorID = target.TargetID
		if strings.TrimSpace(target.TenantID) != "" {
			if tenantID != "" && tenantID != target.TenantID {
				return "", "", false
			}
			tenantID = target.TenantID
		}
	}
	return actorID, tenantID, actorID != ""
}

func containsExactString(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func (s *SessionService) authorizeSessionRevokeProof(ctx context.Context, authContext AuthContext, session SessionRecord, request SessionRevokeRequest, caseID string, crossActor bool) (actionKey string, err error) {
	if !crossActor {
		actionKey = CapabilityAuthSessionLogoutCurrent
		if !isCurrentSessionRecord(session, authContext) {
			return actionKey, nil
		}
		if s.LocalSessionStore == nil {
			return "", SessionProblem(CodeIdentityAdapterUnavailable, errors.New("session store unavailable"))
		}
		count, countErr := s.LocalSessionStore.ActiveDeviceCount(ctx, authContext.ActorBinding(), firstNonEmpty(session.TenantID, authContext.TenantID))
		if countErr != nil {
			return "", SessionProblem(CodeIdentityAdapterUnavailable, countErr)
		}
		if count <= 1 {
			if err := s.requireStepUp(ctx, authContext, sessionStepUpRequirement{
				RouteMethod:   http.MethodDelete,
				RoutePattern:  "/v1/auth/sessions/{session_id}",
				ActionKey:     StepUpActionSessionLogoutAll,
				Capability:    CapabilityAuthSessionLogoutAllOwn,
				TargetActorID: authContext.ActorID,
				TargetType:    "actor",
				TargetID:      authContext.ActorID,
				StepUpToken:   request.StepUpToken,
				RequestID:     request.RequestID,
			}); err != nil {
				return "", err
			}
			actionKey = StepUpActionSessionLogoutAll
		}
		return actionKey, nil
	}
	if err := s.requireStepUp(ctx, authContext, sessionStepUpRequirement{
		RouteMethod:   http.MethodDelete,
		RoutePattern:  "/v1/auth/sessions/{session_id}",
		ActionKey:     StepUpActionSessionRevokeAny,
		Capability:    CapabilityAuthSessionRevokeAny,
		TargetActorID: session.ActorID,
		TargetType:    "actor",
		TargetID:      session.ActorID,
		CaseID:        caseID,
		StepUpToken:   request.StepUpToken,
		RequestID:     request.RequestID,
	}); err != nil {
		return "", err
	}
	return StepUpActionSessionRevokeAny, nil
}

func isCurrentSessionRecord(session SessionRecord, authContext AuthContext) bool {
	return session.Current ||
		(strings.TrimSpace(session.SessionID) != "" && session.SessionID == authContext.SessionID) ||
		(strings.TrimSpace(session.DeviceBindingID) != "" && session.DeviceBindingID == authContext.DeviceBindingID)
}

func publicSessionRecords(sessions []SessionRecord, authContext AuthContext) []SessionRecord {
	result := make([]SessionRecord, 0, len(sessions))
	for _, session := range sessions {
		if !safeZapnaSessionID(session.SessionID) {
			continue
		}
		session.ActorID = ""
		session.TenantID = ""
		session.Current = session.Current || isCurrentSessionRecord(session, authContext)
		session.CreatedAt = session.CreatedAt.UTC()
		session.LastSeenAt = session.LastSeenAt.UTC()
		session.ExpiresAt = session.ExpiresAt.UTC()
		result = append(result, session)
	}
	return result
}

func sessionProblemCodeFromTargetDecision(decision AuthorizationDecision) string {
	switch decision.Code {
	case "":
		return "system.internal"
	case CodeCaseRequired:
		return CodeCaseRequired
	case CodeIdentityAdapterUnavailable, CodeStepUpUnavailable:
		return CodeIdentityAdapterUnavailable
	default:
		return CodeCapabilityDenied
	}
}

func (s *SessionService) requireStepUp(ctx context.Context, authContext AuthContext, requirement sessionStepUpRequirement) error {
	if s != nil && s.ProtectedRouteGuard != nil {
		decision, err := s.ProtectedRouteGuard.GuardProtectedRoute(ctx, ProtectedRouteGuardRequest{
			AuthContext:   authContext,
			RouteMethod:   requirement.RouteMethod,
			RoutePattern:  requirement.RoutePattern,
			ActionKey:     requirement.ActionKey,
			Capability:    requirement.Capability,
			TargetActorID: requirement.TargetActorID,
			TargetType:    requirement.TargetType,
			TargetID:      requirement.TargetID,
			CaseID:        requirement.CaseID,
			StepUpToken:   requirement.StepUpToken,
			RequestID:     requirement.RequestID,
		})
		if err != nil {
			if !decision.Allowed && decision.Code != "" {
				return SessionProblem(sessionProblemCodeFromAuthorizationDecision(decision), err)
			}
			return normalizeSessionError(err, CodeStepUpRequired)
		}
		if !decision.Allowed {
			return SessionProblem(sessionProblemCodeFromAuthorizationDecision(decision), errors.New("step-up proof required"))
		}
		return nil
	}
	return SessionProblem(CodeStepUpUnavailable, errors.New("protected route guard unavailable"))
}

func (s *SessionService) writeLogoutAudit(ctx context.Context, authContext AuthContext, scope string, key string, action string, targetType string, targetID string, reason string, requestID string, safeDiff map[string]any) error {
	if safeDiff == nil {
		safeDiff = map[string]any{}
	}
	safeDiff["reason_code"] = safeReasonCode(reason)
	if err := audit.RequiredWrite(ctx, s.AuditWriter, audit.Entry{
		TenantID:          authContext.TenantID,
		RequestID:         requestID,
		ActorType:         string(authContext.ActorType),
		ActorID:           authContext.ActorID,
		Capability:        action,
		Action:            action,
		TargetType:        targetType,
		TargetID:          targetID,
		Decision:          "allow",
		Reason:            safeReasonCode(reason),
		IdempotencyScope:  scope,
		IdempotencyKey:    audit.SafeIdempotencyReference(key),
		SafeDiff:          safeDiff,
		RetentionClass:    audit.RetentionClassSecurity,
		CreatedAt:         s.now(),
		OperationID:       action,
		HighRiskAbortable: true,
	}); err != nil {
		recordAuthAuditWriteFailureFromContext(ctx, action)
		return normalizeSessionError(err, "auth.audit_unavailable")
	}
	return nil
}

func (s *SessionService) completeIdempotencyFailure(ctx context.Context, tenantID string, scope string, key string, requestID string, original error) error {
	problemInfo := SessionProblemFromError(original)
	problem := api.NewProblem(problemInfo.Code, requestID, nil, sessionProblemMeta(problemInfo))
	body, err := json.Marshal(problem)
	if err != nil {
		return original
	}
	if err := s.IdempotencyStore.Complete(ctx, tenantID, scope, key, problem.Status, body); err != nil {
		return SessionProblem("system.internal", fmt.Errorf("complete idempotency failure response: %w", err))
	}
	return original
}

func replayedSessionProblem(record idempotency.Record) error {
	if record.ResponseStatus < 400 {
		return nil
	}
	var problem api.Problem
	if len(record.ResponseBody) > 0 && json.Unmarshal(record.ResponseBody, &problem) == nil && strings.TrimSpace(problem.Code) != "" {
		return sessionProblemError{
			problem: SessionProblemInfo{Code: problem.Code, RetryAfterSeconds: retryAfterSecondsFromProblemMeta(problem.Meta)},
			err:     errors.New("idempotency replayed error response"),
			replay:  true,
		}
	}
	return sessionProblemError{
		problem: SessionProblemInfo{Code: "system.internal"},
		err:     errors.New("idempotency replayed error response"),
		replay:  true,
	}
}

func publicSessionContext(authContext AuthContext, expiresAt time.Time) SessionContextResponse {
	var tenantID *string
	if authContext.TenantID != "" {
		value := authContext.TenantID
		tenantID = &value
	}
	capabilities := append([]string(nil), authContext.Capabilities.Capabilities...)
	sort.Strings(capabilities)
	return SessionContextResponse{
		ActorID:         authContext.ActorID,
		ActorType:       authContext.ActorType,
		TenantID:        tenantID,
		SessionID:       authContext.SessionID,
		DeviceBindingID: authContext.DeviceBindingID,
		AssuranceLevel:  authContext.AssuranceLevel,
		Capabilities:    capabilities,
		ExpiresAt:       expiresAt.UTC(),
	}
}

func sessionProblemMeta(problem SessionProblemInfo) map[string]any {
	if problem.Code == "request.validation_failed" {
		return api.SafeValidationMeta(api.ValidationDiagnostic{})
	}
	if problem.RetryAfterSeconds <= 0 {
		return nil
	}
	return map[string]any{"retry_after_seconds": problem.RetryAfterSeconds}
}

func (s *SessionService) replayEvidenceHash(evidence KratosEvidence) string {
	methods := make([]string, 0, len(evidence.ActiveMethods))
	for _, method := range evidence.ActiveMethods {
		methods = append(methods, string(method))
	}
	sort.Strings(methods)
	material := strings.Join([]string{
		evidence.KratosIdentityID,
		evidence.RawKratosSessionID,
		string(evidence.AssuranceLevel),
		string(evidence.IdentityState),
		string(evidence.SessionState),
		evidenceHashTime(evidence.AuthenticatedAt),
		evidenceHashTime(evidence.ExpiresAt),
		strings.Join(methods, ","),
	}, "\n")
	sum := sha256.Sum256([]byte("auth-session-evidence-v1\x00" + material))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func sessionProblemCodeFromDecision(decision AdapterDecision) string {
	switch decision.Code {
	case "":
		return "system.internal"
	case CodeDeviceRiskLocked:
		return "auth.device_binding_failed"
	case CodePermissionDenied:
		return "auth.capability_denied"
	default:
		return decision.Code
	}
}

func sessionProblemCodeFromAuthorizationDecision(decision AuthorizationDecision) string {
	switch decision.Code {
	case "":
		return "system.internal"
	case CodeDeviceRiskLocked:
		return "auth.device_binding_failed"
	case CodePermissionDenied:
		return "auth.capability_denied"
	default:
		return decision.Code
	}
}

func sessionProblemCodeFromIdempotency(outcome string) string {
	switch outcome {
	case idempotency.BeginKeyReuse:
		return "idempotency.key_reuse"
	case idempotency.BeginInProgress:
		return "idempotency.in_progress"
	default:
		return "system.internal"
	}
}

func normalizeSessionError(err error, fallbackCode string) error {
	if err == nil {
		return nil
	}
	if problem := SessionProblemFromError(err); problem.Code != "system.internal" {
		return err
	}
	if errors.Is(err, audit.ErrAuditWriteFailed) {
		return SessionProblem("auth.audit_unavailable", err)
	}
	return SessionProblem(fallbackCode, err)
}

func requestBodyOrMarshal(body []byte, request any) []byte {
	if len(bytes.TrimSpace(body)) > 0 {
		return body
	}
	data, err := json.Marshal(request)
	if err != nil {
		return []byte("{}")
	}
	return data
}

func safeReasonCode(reason string) string {
	switch strings.TrimSpace(reason) {
	case "user_logout", "user_requested", "support_case_revocation", "support_case_read", "lost_device", "risk_recheck", "admin_revoked", "refresh_reuse", "tenant_suspended", "membership_removed", "risk_locked":
		return strings.TrimSpace(reason)
	default:
		return "user_requested"
	}
}

func safeSessionIDs(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if safeZapnaSessionID(value) {
			result = append(result, value)
		}
	}
	return result
}

func safeStepUpTokenHash(token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("step-up-token-present-v1\x00" + token))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func firstNonZeroTime(values ...time.Time) time.Time {
	for _, value := range values {
		if !value.IsZero() {
			return value.UTC()
		}
	}
	return time.Time{}
}

func (s *SessionService) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

type SessionHTTPHandler struct {
	Service SessionAPI
}

func NewSessionHTTPHandler(service SessionAPI) SessionHTTPHandler {
	return SessionHTTPHandler{Service: service}
}

func (h SessionHTTPHandler) Context(w http.ResponseWriter, r *http.Request) {
	if h.Service == nil {
		writeSessionProblem(w, r, SessionProblem(CodeIdentityAdapterUnavailable, errors.New("session service unavailable")))
		return
	}
	idempotencyKey := r.Header.Get(idempotency.Header)
	if err := idempotency.ValidateKey(idempotencyKey); err != nil {
		writeSessionProblem(w, r, SessionProblem(err.Error(), err))
		return
	}
	body, err := readHTTPBody(r)
	if err != nil {
		writeSessionProblem(w, r, SessionProblem(httpBodyProblemCode(err), err))
		return
	}
	var request SessionContextRequest
	if err := json.Unmarshal(body, &request); err != nil {
		writeSessionProblem(w, r, SessionProblem("request.invalid_json", err))
		return
	}
	populateSessionContextHTTPFacts(r, &request, body, idempotencyKey)
	response, err := h.Service.SessionContext(r.Context(), request)
	if err != nil {
		writeSessionProblem(w, r, err)
		return
	}
	if response.Replayed {
		markSessionIdempotencyReplay(w)
	}
	writeSessionJSON(w, http.StatusOK, response, requestIDFromHTTP(r))
}

func (h SessionHTTPHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if h.Service == nil {
		writeSessionProblem(w, r, SessionProblem(CodeIdentityAdapterUnavailable, errors.New("session service unavailable")))
		return
	}
	idempotencyKey := r.Header.Get(idempotency.Header)
	if err := idempotency.ValidateKey(idempotencyKey); err != nil {
		writeSessionProblem(w, r, SessionProblem(err.Error(), err))
		return
	}
	body, err := readHTTPBody(r)
	if err != nil {
		writeSessionProblem(w, r, SessionProblem(httpBodyProblemCode(err), err))
		return
	}
	var request LogoutRequest
	if err := json.Unmarshal(body, &request); err != nil {
		writeSessionProblem(w, r, SessionProblem("request.invalid_json", err))
		return
	}
	populateLogoutHTTPFacts(r, &request, body, idempotencyKey)
	response, err := h.Service.Logout(r.Context(), request)
	if err != nil {
		writeSessionProblem(w, r, err)
		return
	}
	if response.Replayed {
		markSessionIdempotencyReplay(w)
	}
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
		RequestID:     requestIDFromHTTP(r),
		APIVersion:    apiversioning.DefaultAPIVersion,
		SchemaVersion: apiversioning.DefaultSchemaVersion,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (h SessionHTTPHandler) LogoutAll(w http.ResponseWriter, r *http.Request) {
	if h.Service == nil {
		writeSessionProblem(w, r, SessionProblem(CodeIdentityAdapterUnavailable, errors.New("session service unavailable")))
		return
	}
	idempotencyKey := r.Header.Get(idempotency.Header)
	if err := idempotency.ValidateKey(idempotencyKey); err != nil {
		writeSessionProblem(w, r, SessionProblem(err.Error(), err))
		return
	}
	body, err := readHTTPBody(r)
	if err != nil {
		writeSessionProblem(w, r, SessionProblem(httpBodyProblemCode(err), err))
		return
	}
	var request LogoutAllRequest
	if err := json.Unmarshal(body, &request); err != nil {
		writeSessionProblem(w, r, SessionProblem("request.invalid_json", err))
		return
	}
	populateLogoutAllHTTPFacts(r, &request, body, idempotencyKey)
	request.StepUpToken = strings.TrimSpace(r.Header.Get("X-Step-Up-Token"))
	response, err := h.Service.LogoutAll(r.Context(), request)
	if err != nil {
		writeSessionProblem(w, r, err)
		return
	}
	if response.Replayed {
		markSessionIdempotencyReplay(w)
	}
	writeSessionJSON(w, http.StatusOK, response, requestIDFromHTTP(r))
}

func (h SessionHTTPHandler) ListSessions(w http.ResponseWriter, r *http.Request) {
	if h.Service == nil {
		writeSessionProblem(w, r, SessionProblem(CodeIdentityAdapterUnavailable, errors.New("session service unavailable")))
		return
	}
	request := SessionListRequest{}
	populateSessionListHTTPFacts(r, &request)
	request.StepUpToken = strings.TrimSpace(r.Header.Get("X-Step-Up-Token"))
	response, err := h.Service.ListSessions(r.Context(), request)
	if err != nil {
		writeSessionProblem(w, r, err)
		return
	}
	if response.Replayed {
		markSessionIdempotencyReplay(w)
	}
	writeSessionJSON(w, http.StatusOK, response, requestIDFromHTTP(r))
}

func (h SessionHTTPHandler) RevokeSession(w http.ResponseWriter, r *http.Request) {
	if h.Service == nil {
		writeSessionProblem(w, r, SessionProblem(CodeIdentityAdapterUnavailable, errors.New("session service unavailable")))
		return
	}
	idempotencyKey := r.Header.Get(idempotency.Header)
	if err := idempotency.ValidateKey(idempotencyKey); err != nil {
		writeSessionProblem(w, r, SessionProblem(err.Error(), err))
		return
	}
	body, err := readHTTPBody(r)
	if err != nil {
		writeSessionProblem(w, r, SessionProblem(httpBodyProblemCode(err), err))
		return
	}
	var request SessionRevokeRequest
	if err := json.Unmarshal(body, &request); err != nil {
		writeSessionProblem(w, r, SessionProblem("request.invalid_json", err))
		return
	}
	populateSessionRevokeHTTPFacts(r, &request, body, idempotencyKey)
	request.StepUpToken = strings.TrimSpace(r.Header.Get("X-Step-Up-Token"))
	response, err := h.Service.RevokeSession(r.Context(), request)
	if err != nil {
		writeSessionProblem(w, r, err)
		return
	}
	if response.Replayed {
		markSessionIdempotencyReplay(w)
	}
	writeSessionJSON(w, http.StatusOK, response, requestIDFromHTTP(r))
}

func readHTTPBody(r *http.Request) ([]byte, error) {
	var body bytes.Buffer
	if _, err := body.ReadFrom(io.LimitReader(r.Body, MaxAuthHTTPBodyBytes+1)); err != nil {
		return nil, err
	}
	if int64(body.Len()) > MaxAuthHTTPBodyBytes {
		return nil, ErrAuthHTTPBodyTooLarge
	}
	data := bytes.TrimSpace(body.Bytes())
	if len(data) == 0 {
		return []byte("{}"), nil
	}
	return data, nil
}

func httpBodyProblemCode(err error) string {
	if errors.Is(err, ErrAuthHTTPBodyTooLarge) {
		return "request.body_too_large"
	}
	return "request.invalid_json"
}

func populateSessionContextHTTPFacts(r *http.Request, request *SessionContextRequest, body []byte, idempotencyKey string) {
	request.Method = r.Method
	request.Path = r.URL.Path
	request.RawQuery = r.URL.RawQuery
	request.Body = body
	request.RequestID = requestIDFromHTTP(r)
	request.CorrelationID = r.Header.Get("X-Correlation-ID")
	request.ClientOperationID = r.Header.Get("X-Client-Operation-ID")
	request.IdempotencyKey = idempotencyKey
	request.RawSessionEvidence = currentSessionEvidence(r)
}

func populateLogoutHTTPFacts(r *http.Request, request *LogoutRequest, body []byte, idempotencyKey string) {
	request.Method = r.Method
	request.Path = r.URL.Path
	request.RawQuery = r.URL.RawQuery
	request.Body = body
	request.RequestID = requestIDFromHTTP(r)
	request.CorrelationID = r.Header.Get("X-Correlation-ID")
	request.ClientOperationID = r.Header.Get("X-Client-Operation-ID")
	request.IdempotencyKey = idempotencyKey
	request.RawSessionEvidence = currentSessionEvidence(r)
}

func populateLogoutAllHTTPFacts(r *http.Request, request *LogoutAllRequest, body []byte, idempotencyKey string) {
	request.Method = r.Method
	request.Path = r.URL.Path
	request.RawQuery = r.URL.RawQuery
	request.Body = body
	request.RequestID = requestIDFromHTTP(r)
	request.CorrelationID = r.Header.Get("X-Correlation-ID")
	request.ClientOperationID = r.Header.Get("X-Client-Operation-ID")
	request.IdempotencyKey = idempotencyKey
	request.RawSessionEvidence = currentSessionEvidence(r)
}

func populateSessionListHTTPFacts(r *http.Request, request *SessionListRequest) {
	request.Method = r.Method
	request.Path = r.URL.Path
	request.RawQuery = r.URL.RawQuery
	request.Body = []byte("{}")
	request.RequestID = requestIDFromHTTP(r)
	request.CorrelationID = r.Header.Get("X-Correlation-ID")
	request.ClientOperationID = r.Header.Get("X-Client-Operation-ID")
	request.RawSessionEvidence = currentSessionEvidence(r)
	if value := strings.TrimSpace(r.URL.Query().Get("target_actor_id")); value != "" {
		request.TargetActorID = &value
	}
	if value := strings.TrimSpace(r.URL.Query().Get("case_id")); value != "" {
		request.CaseID = &value
	}
}

func populateSessionRevokeHTTPFacts(r *http.Request, request *SessionRevokeRequest, body []byte, idempotencyKey string) {
	request.Method = r.Method
	request.Path = r.URL.Path
	request.RawQuery = r.URL.RawQuery
	request.Body = body
	request.RequestID = requestIDFromHTTP(r)
	request.CorrelationID = r.Header.Get("X-Correlation-ID")
	request.ClientOperationID = r.Header.Get("X-Client-Operation-ID")
	request.IdempotencyKey = idempotencyKey
	request.RawSessionEvidence = currentSessionEvidence(r)
	request.SessionID = strings.TrimSpace(chi.URLParam(r, "session_id"))
}

func writeSessionJSON(w http.ResponseWriter, status int, body any, requestID string) {
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
		RequestID:     requestID,
		APIVersion:    apiversioning.DefaultAPIVersion,
		SchemaVersion: apiversioning.DefaultSchemaVersion,
	})
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(authSuccessEnvelope(body, requestID))
}

func writeSessionProblem(w http.ResponseWriter, r *http.Request, err error) {
	problemInfo := SessionProblemFromError(err)
	if problemInfo.Code == "" {
		problemInfo.Code = "system.internal"
	}
	problem := api.NewProblem(problemInfo.Code, requestIDFromHTTP(r), nil, sessionProblemMeta(problemInfo))
	if sessionProblemReplayed(err) {
		markSessionIdempotencyReplay(w)
	}
	if problemInfo.RetryAfterSeconds > 0 {
		w.Header().Set("Retry-After", fmt.Sprintf("%d", problemInfo.RetryAfterSeconds))
	}
	apiversioning.ApplyProblemHeaders(w.Header(), problem.RequestID)
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}

func markSessionIdempotencyReplay(w http.ResponseWriter) {
	w.Header().Set("X-Zapna-Idempotency-Replayed", "true")
	w.Header().Set("Idempotency-Replayed", "true")
}
