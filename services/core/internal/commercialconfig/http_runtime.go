package commercialconfig

// The commercial configuration HTTP adapter projects trusted route context
// into the product reader/activation seams. It does not own the transaction,
// idempotency record, or commercial validation rules.

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/tenantscope"
)

const commercialHTTPBodyLimit = int64(32 * 1024)

type HTTPRequest struct {
	Scope          tenantscope.Scope
	Actor          authz.Actor
	AuthContext    authstepup.AuthContext
	ActorTenantIDs []string
	RequestID      string
}

type HTTPRequestResolver func(*http.Request) (HTTPRequest, error)

type HTTPHandlerConfig struct {
	Reader         Reader
	SnapshotReader CurrentSnapshotReader
	Activation     *ActivationService
	Guard          *authstepup.ProtectedRouteGuard
	ResolveRequest HTTPRequestResolver
	Now            func() time.Time
}

type HTTPHandlers struct {
	config HTTPHandlerConfig
}

func NewHTTPHandlers(config HTTPHandlerConfig) *HTTPHandlers {
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	return &HTTPHandlers{config: config}
}

type commercialEnvelope[T any] struct {
	Data T                `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

type commercialStateWire struct {
	Configured                         bool   `json:"configured"`
	Version                            int64  `json:"version"`
	MinimumOrderSubtotalPaise          *Paise `json:"minimum_order_subtotal_paise,omitempty"`
	DeliveryFeePaise                   *Paise `json:"delivery_fee_paise,omitempty"`
	FreeDeliverySubtotalThresholdPaise *Paise `json:"free_delivery_subtotal_threshold_paise,omitempty"`
}

type activationBody struct {
	ExpectedVersion                    uint64 `json:"expected_version"`
	MinimumOrderSubtotalPaise          Paise  `json:"minimum_order_subtotal_paise"`
	DeliveryFeePaise                   Paise  `json:"delivery_fee_paise"`
	FreeDeliverySubtotalThresholdPaise Paise  `json:"free_delivery_subtotal_threshold_paise"`
}

func (handlers *HTTPHandlers) ReadCurrent(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, authz.CapabilityCommercialConfigurationRead)
	if !ok {
		return
	}
	if handlers.config.SnapshotReader == nil && handlers.config.Reader == nil {
		writeCommercialProblem(w, request.RequestID, "system.dependency_unready")
		return
	}
	query := ReadCurrentQuery{Scope: request.Scope, RequestID: request.RequestID, ActorID: request.Actor.ID}
	state, err := handlers.readState(r, query)
	if err != nil {
		writeCommercialError(w, request.RequestID, err)
		return
	}
	writeCommercialJSON(w, http.StatusOK, commercialEnvelope[commercialStateWire]{Data: state, Meta: handlers.meta(request.RequestID)})
}

func (handlers *HTTPHandlers) Activate(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, authz.CapabilityCommercialConfigurationActivate)
	if !ok {
		return
	}
	if handlers.config.Activation == nil {
		writeCommercialProblem(w, request.RequestID, "system.dependency_unready")
		return
	}
	var body activationBody
	if !decodeCommercialBody(w, request.RequestID, r, &body) {
		return
	}
	if body.ExpectedVersion > uint64(^uint64(0)>>1) {
		writeCommercialProblem(w, request.RequestID, "request.validation_failed")
		return
	}
	key := strings.TrimSpace(r.Header.Get(idempotency.Header))
	if err := idempotency.ValidateKey(key); err != nil {
		code := "idempotency.key_missing"
		if errors.Is(err, idempotency.ErrKeyInvalid) {
			code = "idempotency.key_invalid"
		}
		writeCommercialProblem(w, request.RequestID, code)
		return
	}
	targetID, err := authstepup.CommercialConfigurationTargetID(request.Scope.StoreID, request.Scope.OutletID)
	if err != nil {
		writeCommercialProblem(w, request.RequestID, "request.validation_failed")
		return
	}
	authorization, ok := handlers.authorizeProtected(w, r, request, authstepup.StepUpActionCommercialConfigurationActivate, authz.CapabilityCommercialConfigurationActivate, targetID, body.ExpectedVersion)
	if !ok {
		return
	}
	result, err := handlers.config.Activation.Activate(r.Context(), authorization, ActivationCommand{
		Scope: request.Scope, ExpectedVersion: body.ExpectedVersion,
		MinimumOrderSubtotalPaise: body.MinimumOrderSubtotalPaise, DeliveryFeePaise: body.DeliveryFeePaise,
		FreeDeliverySubtotalThresholdPaise: body.FreeDeliverySubtotalThresholdPaise,
		IdempotencyKey:                     key, RequestID: request.RequestID,
	})
	if err != nil {
		writeCommercialError(w, request.RequestID, err)
		return
	}
	if result.Status < 100 || result.Status > 599 || len(result.Body) == 0 {
		writeCommercialProblem(w, request.RequestID, "system.dependency_unready")
		return
	}
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{RequestID: request.RequestID, APIVersion: "v1", SchemaVersion: "1.0.0"})
	w.Header().Set("Cache-Control", "no-store")
	if result.Replayed {
		w.Header().Set("Idempotency-Replayed", "true")
		w.Header().Set("X-Zapna-Idempotency-Replayed", "true")
	}
	w.WriteHeader(result.Status)
	_, _ = w.Write(result.Body)
}

func (handlers *HTTPHandlers) readState(r *http.Request, query ReadCurrentQuery) (commercialStateWire, error) {
	if handlers.config.SnapshotReader != nil {
		snapshot, err := handlers.config.SnapshotReader.ReadCurrentSnapshot(r.Context(), query)
		if err != nil {
			return commercialStateWire{}, err
		}
		if !snapshot.OutletExists {
			return commercialStateWire{}, ErrCurrentNotFound
		}
		if !snapshot.Configured {
			return commercialStateWire{Configured: false, Version: 0}, nil
		}
		return commercialFactsState(snapshot.Facts), nil
	}
	facts, err := handlers.config.Reader.ReadCurrent(r.Context(), query)
	if err != nil {
		return commercialStateWire{}, err
	}
	return commercialFactsState(facts), nil
}

func commercialFactsState(facts Facts) commercialStateWire {
	minimum, delivery, threshold := facts.MinimumOrderSubtotalPaise, facts.DeliveryFeePaise, facts.FreeDeliverySubtotalThresholdPaise
	return commercialStateWire{Configured: true, Version: facts.Version, MinimumOrderSubtotalPaise: &minimum, DeliveryFeePaise: &delivery, FreeDeliverySubtotalThresholdPaise: &threshold}
}

func (handlers *HTTPHandlers) authorized(w http.ResponseWriter, r *http.Request, capability string) (HTTPRequest, bool) {
	requestID := requestIDFromCommercialRequest(r)
	if handlers == nil || handlers.config.ResolveRequest == nil {
		writeCommercialProblem(w, requestID, "system.dependency_unready")
		return HTTPRequest{}, false
	}
	request, err := handlers.config.ResolveRequest(r)
	if request.RequestID == "" {
		request.RequestID = requestID
	}
	if err != nil || !request.Scope.CanonicalUUIDs() || request.Actor.ID == "" || request.Actor.ID != request.AuthContext.ActorID || !request.Actor.HasTenantMembership(request.Scope.TenantID) {
		writeCommercialProblem(w, requestID, "object.not_found")
		return HTTPRequest{}, false
	}
	if err := authz.RequireCapability(request.Actor, capability); err != nil {
		writeCommercialProblem(w, request.RequestID, "auth.capability_denied")
		return HTTPRequest{}, false
	}
	return request, true
}

func (handlers *HTTPHandlers) authorizeProtected(w http.ResponseWriter, r *http.Request, request HTTPRequest, action, capability, targetID string, expectedVersion uint64) (authstepup.ProtectedResourceRouteAuthorization, bool) {
	if handlers.config.Guard == nil {
		writeCommercialProblem(w, request.RequestID, authstepup.CodeStepUpUnavailable)
		return authstepup.ProtectedResourceRouteAuthorization{}, false
	}
	authorization, decision, err := handlers.config.Guard.AuthorizeProtectedResourceRoute(r.Context(), authstepup.ProtectedRouteGuardRequest{
		AuthContext: request.AuthContext, RouteMethod: http.MethodPost, RoutePattern: "/v1/operator/commercial-configuration/activations",
		ActionKey: action, Capability: capability, TargetType: authstepup.CommercialConfigurationTargetType, TargetID: targetID,
		ExpectedVersion: &expectedVersion, ActorTenantIDs: append([]string(nil), request.ActorTenantIDs...),
		StepUpToken: strings.TrimSpace(r.Header.Get(authstepup.StepUpTokenHeader)), RequestID: request.RequestID,
	})
	if err != nil || !decision.Allowed {
		code := decision.Code
		if code == "" {
			code = authstepup.CodeStepUpUnavailable
		}
		writeCommercialProblem(w, request.RequestID, code)
		return authstepup.ProtectedResourceRouteAuthorization{}, false
	}
	return authorization, true
}

func decodeCommercialBody(w http.ResponseWriter, requestID string, r *http.Request, target any) bool {
	if r == nil || r.Body == nil {
		writeCommercialProblem(w, requestID, "request.validation_failed")
		return false
	}
	decoder := json.NewDecoder(io.LimitReader(r.Body, commercialHTTPBodyLimit+1))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeCommercialProblem(w, requestID, "request.validation_failed")
		return false
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		writeCommercialProblem(w, requestID, "request.validation_failed")
		return false
	}
	return true
}

func writeCommercialJSON(w http.ResponseWriter, status int, value any) {
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{APIVersion: "v1", SchemaVersion: "1.0.0"})
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeCommercialProblem(w http.ResponseWriter, requestID, code string) {
	problem := api.NewProblem(code, requestID, nil, nil)
	apiversioning.ApplyProblemHeaders(w.Header(), requestID)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}

func writeCommercialError(w http.ResponseWriter, requestID string, err error) {
	code := "system.dependency_unready"
	switch {
	case errors.Is(err, ErrCurrentNotFound):
		code = "object.not_found"
	case errors.Is(err, ErrInvalidScope), errors.Is(err, ErrInvalidReadQuery), errors.Is(err, ErrActivationInvalidRequest):
		code = "request.validation_failed"
	case errors.Is(err, ErrActivationTargetMismatch):
		code = authstepup.CodeStepUpTargetMismatch
	case errors.Is(err, ErrActivationVersionConflict):
		code = "object.version_conflict"
	case errors.Is(err, ErrActivationKeyReuse):
		code = "idempotency.key_reuse"
	case errors.Is(err, ErrActivationInProgress):
		code = "idempotency.in_progress"
	case errors.Is(err, idempotency.ErrStoreUnavailable), errors.Is(err, ErrCurrentCorrupt), errors.Is(err, ErrCurrentRead), errors.Is(err, ErrActivationUnavailable):
		code = "system.dependency_unready"
	}
	writeCommercialProblem(w, requestID, code)
}

func requestIDFromCommercialRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	return strings.TrimSpace(r.Header.Get(api.RequestIDHeader))
}

func (handlers *HTTPHandlers) meta(requestID string) api.ResponseMeta {
	return api.ResponseMeta{RequestID: requestID, ServedAt: handlers.config.Now().UTC().Format(time.RFC3339Nano), APIVersion: "v1", SchemaVersion: "1.0.0"}
}
