package authstepup

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const (
	OperatorWebClientSurface                       = "operator_web"
	CustomerAppClientSurface                       = "customer_app"
	PickerAppClientSurface                         = "picker_app"
	RiderAppClientSurface                          = "rider_app"
	CapabilityInitialOperatorOwner                 = "operator.owner"
	DefaultDeviceBindingEnrollmentIdempotencyScope = "auth.session.device_binding.enroll.v1"
)

var customerActorNamespace = uuid.MustParse("5e5154c9-f1e0-4b0f-b6f5-3417026b2c2b")

func CustomerActorIDFromIdentityDigest(identityDigest []byte) string {
	return uuid.NewSHA1(customerActorNamespace, identityDigest).String()
}

type DeviceBindingEnrollmentAPI interface {
	EnrollDevice(context.Context, DeviceBindingEnrollmentRequest) (DeviceBindingEnrollmentResponse, error)
}

type DeviceBindingEnrollmentRequest struct {
	ClientSurface       string `json:"client_surface"`
	DeviceBindingID     string `json:"device_binding_id"`
	DeviceBindingSecret string `json:"device_binding_secret"`
	AppVersion          string `json:"app_version"`
	RuntimeVersion      string `json:"runtime_version"`

	RawSessionEvidence string `json:"-"`
	RequestID          string `json:"-"`
	Method             string `json:"-"`
	Path               string `json:"-"`
	Body               []byte `json:"-"`
	IdempotencyKey     string `json:"-"`
}

type DeviceBindingEnrollmentResponse struct {
	DeviceBindingID string    `json:"device_binding_id"`
	ClientSurface   string    `json:"client_surface"`
	CreatedAt       time.Time `json:"created_at"`
	Replayed        bool      `json:"-"`
}

type DeviceBindingEnrollmentMutation struct {
	Actor           ActorBinding
	TenantID        string
	DeviceBindingID string
	SecretDigest    []byte
	ClientSurface   string
	AppVersion      string
	RuntimeVersion  string
	RequestID       string
	Event           audit.SecurityEvent
	Completion      AdapterContextIdempotencyCompletion
}

type CustomerDeviceBindingEnrollmentMutation struct {
	Actor                ActorBinding
	TenantID             string
	KratosIdentityDigest []byte
	DeviceBindingID      string
	SecretDigest         []byte
	ClientSurface        string
	AppVersion           string
	RuntimeVersion       string
	RequestID            string
	Event                audit.SecurityEvent
	Completion           AdapterContextIdempotencyCompletion
}

type DeviceBindingEnrollmentStore interface {
	LookupActiveActorByKratosIdentityHash(context.Context, []byte) (ActorBinding, AuthorizationDecision, error)
	CurrentCapabilitySnapshot(context.Context, ActorBinding, string) (CapabilitySnapshot, error)
	CreateDeviceBinding(context.Context, audit.SecurityEventTxWriter, DeviceBindingEnrollmentMutation) error
	CreateCustomerDeviceBinding(context.Context, audit.SecurityEventTxWriter, CustomerDeviceBindingEnrollmentMutation) error
}

type DeviceBindingEnrollmentService struct {
	EvidenceResolver    SessionEvidenceResolver
	Store               DeviceBindingEnrollmentStore
	ReferenceHasher     ReferenceHasher
	SecurityEventWriter audit.SecurityEventTxWriter
	IdempotencyStore    idempotency.Store
	CustomerTenantID    string
	Now                 func() time.Time
	NewEventID          func() string
}

func (s *DeviceBindingEnrollmentService) EnrollDevice(ctx context.Context, request DeviceBindingEnrollmentRequest) (DeviceBindingEnrollmentResponse, error) {
	if s == nil || s.EvidenceResolver == nil || s.Store == nil || !s.ReferenceHasher.Available() {
		return DeviceBindingEnrollmentResponse{}, deviceEnrollmentAdapterFailure("service_unavailable", errors.New("device enrollment unavailable"))
	}
	if err := idempotency.ValidateKey(request.IdempotencyKey); err != nil {
		return DeviceBindingEnrollmentResponse{}, SessionProblem(err.Error(), err)
	}
	deviceBindingID := strings.TrimSpace(request.DeviceBindingID)
	secret := strings.TrimSpace(request.DeviceBindingSecret)
	clientSurface := strings.TrimSpace(request.ClientSurface)
	if !validDeviceBindingClientSurface(clientSurface) ||
		!validEnrollmentBindingID(deviceBindingID) ||
		!validEnrollmentSecret(secret) ||
		!safeEnrollmentVersion(request.AppVersion) ||
		!safeEnrollmentVersion(request.RuntimeVersion) {
		return DeviceBindingEnrollmentResponse{}, SessionProblem("request.validation_failed", errors.New("device enrollment request invalid"))
	}
	resolved, err := s.EvidenceResolver.ResolveSessionEvidence(ctx, SessionEvidenceRequest{
		RawSessionEvidence: request.RawSessionEvidence,
		ClientSurface:      clientSurface,
		RequestID:          request.RequestID,
		Operation:          "device_binding_enroll",
	})
	if err != nil {
		if SessionProblemFromError(err).Code == CodeIdentityAdapterUnavailable {
			return DeviceBindingEnrollmentResponse{}, deviceEnrollmentAdapterFailure("session_resolver", err)
		}
		return DeviceBindingEnrollmentResponse{}, err
	}
	decision := ValidateKratosEvidence(resolved.Evidence, EvidencePolicy{
		Now:                    s.now(),
		RequiredAssuranceLevel: AssuranceLevel1,
		ReferenceHasher:        s.ReferenceHasher,
	})
	if !decision.Allowed {
		return DeviceBindingEnrollmentResponse{}, SessionProblem(sessionProblemCodeFromDecision(decision), errors.New("device enrollment session denied"))
	}
	identityDigest, err := s.ReferenceHasher.KratosIdentityDigest(resolved.Evidence.KratosIdentityID)
	if err != nil {
		return DeviceBindingEnrollmentResponse{}, deviceEnrollmentAdapterFailure("identity_digest", err)
	}
	tenantID := strings.TrimSpace(resolved.TenantID)
	var actor ActorBinding
	switch clientSurface {
	case OperatorWebClientSurface, PickerAppClientSurface, RiderAppClientSurface:
		if tenantID == "" {
			return DeviceBindingEnrollmentResponse{}, SessionProblem(CodePermissionDenied, errors.New("device enrollment tenant missing"))
		}
		var actorDecision AuthorizationDecision
		actor, actorDecision, err = s.Store.LookupActiveActorByKratosIdentityHash(ctx, identityDigest)
		if err != nil {
			return DeviceBindingEnrollmentResponse{}, SessionProblem(CodeIdentityAdapterUnavailable, err)
		}
		if !actorDecision.Allowed || actor.ActorType != ActorTypeTenantMember {
			return DeviceBindingEnrollmentResponse{}, SessionProblem(CodePermissionDenied, errors.New("device enrollment actor denied"))
		}
		capabilities, capabilityErr := s.Store.CurrentCapabilitySnapshot(ctx, actor, tenantID)
		if capabilityErr != nil {
			return DeviceBindingEnrollmentResponse{}, SessionProblem(CodeIdentityAdapterUnavailable, capabilityErr)
		}
		if !surfaceCapabilityAllowed(capabilities, clientSurface) {
			return DeviceBindingEnrollmentResponse{}, SessionProblem(CodePermissionDenied, errors.New("device enrollment capability denied"))
		}
	case CustomerAppClientSurface:
		tenantID = strings.TrimSpace(s.CustomerTenantID)
		if _, tenantErr := uuid.Parse(tenantID); tenantErr != nil {
			return DeviceBindingEnrollmentResponse{}, deviceEnrollmentAdapterFailure("customer_tenant", errors.New("customer pilot tenant unavailable"))
		}
		if resolvedTenantID := strings.TrimSpace(resolved.TenantID); resolvedTenantID != "" && resolvedTenantID != tenantID {
			return DeviceBindingEnrollmentResponse{}, SessionProblem(CodePermissionDenied, errors.New("customer tenant context mismatch"))
		}
		actor = ActorBinding{
			ActorID:   CustomerActorIDFromIdentityDigest(identityDigest),
			ActorType: ActorTypeCustomer,
		}
	}
	if s.IdempotencyStore == nil {
		return DeviceBindingEnrollmentResponse{}, deviceEnrollmentAdapterFailure("idempotency_store", errors.New("device enrollment idempotency unavailable"))
	}

	secretDigest, err := s.ReferenceHasher.DeviceBindingSecretDigest(deviceBindingID, secret)
	if err != nil {
		return DeviceBindingEnrollmentResponse{}, deviceEnrollmentAdapterFailure("secret_digest", err)
	}
	createdAt := s.now()
	sessionID, err := DeriveZapnaSessionID(s.ReferenceHasher, resolved.Evidence.RawKratosSessionID)
	if err != nil {
		return DeviceBindingEnrollmentResponse{}, deviceEnrollmentAdapterFailure("session_id", err)
	}
	requestHash, err := idempotency.CanonicalRequestHash(idempotency.HashInput{
		Method:             firstNonEmpty(request.Method, http.MethodPost),
		Path:               firstNonEmpty(request.Path, "/v1/auth/session/device-bind"),
		Body:               request.Body,
		ActorID:            actor.ActorID,
		ActorType:          string(actor.ActorType),
		TenantID:           tenantID,
		Scope:              DefaultDeviceBindingEnrollmentIdempotencyScope,
		ReplayEvidenceHash: s.ReferenceHasher.KratosSessionHash(resolved.Evidence.RawKratosSessionID),
		RequestID:          request.RequestID,
	})
	if err != nil {
		return DeviceBindingEnrollmentResponse{}, SessionProblem("request.validation_failed", err)
	}
	begin, err := s.IdempotencyStore.Begin(ctx, idempotency.Record{
		TenantID:    tenantID,
		Scope:       DefaultDeviceBindingEnrollmentIdempotencyScope,
		Key:         request.IdempotencyKey,
		RequestHash: requestHash,
		ActorType:   string(actor.ActorType),
		ActorID:     actor.ActorID,
		RequestID:   request.RequestID,
		ExpiresAt:   createdAt.Add(24 * time.Hour),
	})
	if err != nil {
		return DeviceBindingEnrollmentResponse{}, SessionProblem("system.internal", err)
	}
	switch begin.Outcome {
	case idempotency.BeginReplay:
		var replay DeviceBindingEnrollmentResponse
		if err := json.Unmarshal(begin.Record.ResponseBody, &replay); err != nil {
			return DeviceBindingEnrollmentResponse{}, SessionProblem("system.internal", err)
		}
		replay.Replayed = true
		return replay, nil
	case idempotency.BeginKeyReuse:
		return DeviceBindingEnrollmentResponse{}, SessionProblem("idempotency.key_reuse", errors.New("device enrollment idempotency key reused"))
	case idempotency.BeginInProgress:
		return DeviceBindingEnrollmentResponse{}, SessionProblem("idempotency.in_progress", errors.New("device enrollment in progress"))
	case idempotency.BeginStarted:
	default:
		return DeviceBindingEnrollmentResponse{}, SessionProblem("system.internal", errors.New("device enrollment idempotency outcome invalid"))
	}

	response := DeviceBindingEnrollmentResponse{
		DeviceBindingID: deviceBindingID,
		ClientSurface:   clientSurface,
		CreatedAt:       createdAt,
	}
	responseBody, err := json.Marshal(response)
	if err != nil {
		return DeviceBindingEnrollmentResponse{}, SessionProblem("system.internal", err)
	}
	event, err := NewSecurityEvent(EventAuthIdentityAdapterReconciled, SecurityEventInput{
		EventID:         s.newEventID(),
		TenantID:        tenantID,
		ActorID:         actor.ActorID,
		SessionID:       sessionID,
		DeviceBindingID: deviceBindingID,
		ActionKey:       "auth.device_binding.enroll",
		RequestID:       request.RequestID,
		Result:          "reconciled",
		ReasonCode:      "none",
		RiskLevel:       "low",
		Payload: map[string]any{
			"kratos_identity_id_hash_prefix": hmacReferencePrefix(s.ReferenceHasher.KratosIdentityHash(resolved.Evidence.KratosIdentityID)),
			"kratos_session_id_hash_prefix":  hmacReferencePrefix(s.ReferenceHasher.KratosSessionHash(resolved.Evidence.RawKratosSessionID)),
			"actor_id":                       actor.ActorID,
			"outcome":                        "reconciled",
			"reason_code":                    "none",
			"assurance_level":                safeAssuranceLevel(resolved.Evidence.AssuranceLevel),
			"expires_at":                     safeEventTime(resolved.Evidence.ExpiresAt),
			"identity_state":                 safeIdentityState(resolved.Evidence.IdentityState),
			"session_state":                  safeSessionState(resolved.Evidence.SessionState),
			"operation":                      "device_binding_enrollment",
			"client_surface":                 clientSurface,
			"app_version":                    strings.TrimSpace(request.AppVersion),
			"runtime_version":                strings.TrimSpace(request.RuntimeVersion),
		},
		CreatedAt: createdAt,
	})
	if err != nil {
		return DeviceBindingEnrollmentResponse{}, SessionProblem("auth.audit_unavailable", err)
	}
	completion := AdapterContextIdempotencyCompletion{
		TenantID: tenantID,
		Scope:    DefaultDeviceBindingEnrollmentIdempotencyScope,
		Key:      request.IdempotencyKey,
		Status:   http.StatusCreated,
		Body:     responseBody,
	}
	if clientSurface == CustomerAppClientSurface {
		err = s.Store.CreateCustomerDeviceBinding(ctx, s.SecurityEventWriter, CustomerDeviceBindingEnrollmentMutation{
			Actor:                actor,
			TenantID:             tenantID,
			KratosIdentityDigest: identityDigest,
			DeviceBindingID:      deviceBindingID,
			SecretDigest:         secretDigest,
			ClientSurface:        clientSurface,
			AppVersion:           strings.TrimSpace(request.AppVersion),
			RuntimeVersion:       strings.TrimSpace(request.RuntimeVersion),
			RequestID:            request.RequestID,
			Event:                event,
			Completion:           completion,
		})
	} else {
		err = s.Store.CreateDeviceBinding(ctx, s.SecurityEventWriter, DeviceBindingEnrollmentMutation{
			Actor:           actor,
			TenantID:        tenantID,
			DeviceBindingID: deviceBindingID,
			SecretDigest:    secretDigest,
			ClientSurface:   clientSurface,
			AppVersion:      strings.TrimSpace(request.AppVersion),
			RuntimeVersion:  strings.TrimSpace(request.RuntimeVersion),
			RequestID:       request.RequestID,
			Event:           event,
			Completion:      completion,
		})
	}
	if err != nil {
		if errors.Is(err, audit.ErrAuditWriteFailed) {
			return DeviceBindingEnrollmentResponse{}, SessionProblem("auth.audit_unavailable", err)
		}
		return DeviceBindingEnrollmentResponse{}, deviceEnrollmentAdapterFailure("store_mutation", err)
	}
	return response, nil
}

func deviceEnrollmentAdapterFailure(stage string, err error) error {
	log.Printf("device binding enrollment adapter failed stage=%s", stage)
	return SessionProblem(CodeIdentityAdapterUnavailable, err)
}

func customerDeviceBindingFailureClass(err error) string {
	switch {
	case errors.Is(err, idempotency.ErrKeyMissing):
		return "idempotency_key_missing"
	case errors.Is(err, idempotency.ErrKeyInvalid):
		return "idempotency_key_invalid"
	case errors.Is(err, idempotency.ErrTenantIdentityInvalid):
		return "idempotency_identity_invalid"
	case errors.Is(err, idempotency.ErrWrongRequestHash):
		return "idempotency_request_hash_invalid"
	case errors.Is(err, idempotency.ErrStaleAttempt):
		return "idempotency_attempt_invalid"
	case errors.Is(err, idempotency.ErrRecordNotFound):
		return "idempotency_record_missing"
	case errors.Is(err, idempotency.ErrStoreUnavailable):
		return "idempotency_store_unavailable"
	}
	switch db.ErrorCode(err) {
	case "tenant.required":
		return "tenant_context_missing"
	case "tenant.invalid":
		return "tenant_context_invalid"
	case "tenant.context_ambiguous":
		return "tenant_context_ambiguous"
	case "platform.action_required":
		return "platform_action_missing"
	}
	var postgresError *pgconn.PgError
	if !errors.As(err, &postgresError) {
		return "unknown"
	}
	switch postgresError.Message {
	case "customer device binding context denied":
		return "context_denied"
	case "customer pilot tenant unavailable":
		return "pilot_unavailable"
	case "customer identity binding conflict":
		return "identity_conflict"
	case "customer device binding conflict":
		return "device_conflict"
	}
	switch postgresError.Code {
	case "42501":
		return "permission_denied"
	case "23503":
		return "reference_missing"
	case "23505":
		return "conflict"
	case "23514":
		return "constraint"
	default:
		return "unknown"
	}
}

func validDeviceBindingClientSurface(surface string) bool {
	switch surface {
	case OperatorWebClientSurface, CustomerAppClientSurface, PickerAppClientSurface, RiderAppClientSurface:
		return true
	default:
		return false
	}
}

func surfaceCapabilityAllowed(capabilities CapabilitySnapshot, surface string) bool {
	switch surface {
	case OperatorWebClientSurface:
		return capabilities.RequireExactCapability(CapabilityInitialOperatorOwner).Allowed ||
			capabilities.RequireExactCapability(authz.CapabilityCommercialConfigurationRead).Allowed ||
			capabilities.RequireExactCapability(authz.CapabilityOperatorOrderRead).Allowed
	case PickerAppClientSurface:
		return capabilities.RequireExactCapability(authz.CapabilityPickerTaskRead).Allowed
	case RiderAppClientSurface:
		return capabilities.RequireExactCapability(authz.CapabilityRiderDeliveryRead).Allowed
	default:
		return false
	}
}

func (s *DeviceBindingEnrollmentService) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *DeviceBindingEnrollmentService) newEventID() string {
	if s != nil && s.NewEventID != nil {
		return strings.TrimSpace(s.NewEventID())
	}
	return uuid.NewString()
}

func safeEnrollmentVersion(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 64 {
		return false
	}
	for _, character := range value {
		if character < 0x21 || character > 0x7e {
			return false
		}
	}
	return true
}

func validEnrollmentBindingID(value string) bool {
	parsed, err := uuid.Parse(strings.TrimSpace(value))
	return err == nil && parsed.Version() == 4
}

func validEnrollmentSecret(value string) bool {
	decoded, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(value))
	return err == nil && len(decoded) == 32
}

func (s *PostgresAdapterContextStore) CreateDeviceBinding(ctx context.Context, writer audit.SecurityEventTxWriter, mutation DeviceBindingEnrollmentMutation) error {
	if s == nil || s.DB == nil || mutation.Actor.ActorType != ActorTypeTenantMember {
		return ErrAdapterContextStoreUnavailable
	}
	return s.withContext(adapterContextContext(ctx, mutation.RequestID), mutation.Actor, mutation.TenantID, func(ctx context.Context, tx db.Tx) error {
		return RequireAdapterContextMutationSecurityEventTx(ctx, writer, tx, mutation.Event, func(ctx context.Context, tx db.Tx) error {
			var enrolledID string
			err := tx.QueryRow(ctx, `
				SELECT public.tenant_member_device_bind($1::uuid, $2::uuid, $3::uuid, $4::bytea, $5::text, $6::text, $7::text)
			`, mutation.Actor.ActorID, mutation.TenantID, mutation.DeviceBindingID, mutation.SecretDigest, mutation.ClientSurface, mutation.AppVersion, mutation.RuntimeVersion).Scan(&enrolledID)
			if err != nil {
				return err
			}
			if enrolledID != mutation.DeviceBindingID {
				return fmt.Errorf("device binding enrollment mismatch")
			}
			return completeAdapterContextIdempotencyTx(ctx, tx, mutation.Completion)
		})
	})
}

func (s *PostgresAdapterContextStore) CreateCustomerDeviceBinding(ctx context.Context, writer audit.SecurityEventTxWriter, mutation CustomerDeviceBindingEnrollmentMutation) error {
	if s == nil || s.DB == nil || mutation.Actor.ActorType != ActorTypeCustomer {
		return ErrAdapterContextStoreUnavailable
	}
	return s.withContext(adapterContextContext(ctx, mutation.RequestID), mutation.Actor, mutation.TenantID, func(ctx context.Context, tx db.Tx) error {
		return RequireAdapterContextMutationSecurityEventTx(ctx, writer, tx, mutation.Event, func(ctx context.Context, tx db.Tx) error {
			var enrolledActorID string
			var enrolledDeviceID string
			err := tx.QueryRow(ctx, `
				SELECT actor_id::text, device_binding_id::text
				FROM public.customer_app_device_bind($1::uuid, $2::uuid, $3::bytea, $4::uuid, $5::bytea, $6::text, $7::text)
			`,
				mutation.Actor.ActorID,
				mutation.TenantID,
				mutation.KratosIdentityDigest,
				mutation.DeviceBindingID,
				mutation.SecretDigest,
				mutation.AppVersion,
				mutation.RuntimeVersion,
			).Scan(&enrolledActorID, &enrolledDeviceID)
			if err != nil {
				log.Printf("customer device binding mutation failed stage=bind class=%s", customerDeviceBindingFailureClass(err))
				return err
			}
			if enrolledActorID != mutation.Actor.ActorID || enrolledDeviceID != mutation.DeviceBindingID {
				log.Printf("customer device binding mutation failed stage=bind_mismatch")
				return fmt.Errorf("customer device binding enrollment mismatch")
			}
			if _, err := tx.Exec(ctx, `
				SELECT public.v2_014_grant_customer_phase1_capabilities($1::uuid, $2::uuid)
			`, mutation.Actor.ActorID, mutation.TenantID); err != nil {
				log.Printf("customer device binding mutation failed stage=capability_grant")
				return err
			}
			if err := completeAdapterContextIdempotencyTx(ctx, tx, mutation.Completion); err != nil {
				log.Printf("customer device binding mutation failed stage=idempotency_completion")
				return err
			}
			return nil
		})
	})
}

type DeviceBindingEnrollmentHTTPHandler struct {
	Service DeviceBindingEnrollmentAPI
}

func NewDeviceBindingEnrollmentHTTPHandler(service DeviceBindingEnrollmentAPI) DeviceBindingEnrollmentHTTPHandler {
	return DeviceBindingEnrollmentHTTPHandler{Service: service}
}

func (h DeviceBindingEnrollmentHTTPHandler) Enroll(w http.ResponseWriter, r *http.Request) {
	if h.Service == nil {
		writeSessionProblem(w, r, SessionProblem(CodeIdentityAdapterUnavailable, errors.New("device enrollment service unavailable")))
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
	var request DeviceBindingEnrollmentRequest
	if err := json.Unmarshal(body, &request); err != nil {
		writeSessionProblem(w, r, SessionProblem("request.invalid_json", err))
		return
	}
	request.RawSessionEvidence = currentSessionEvidence(r)
	request.RequestID = requestIDFromHTTP(r)
	request.Method = r.Method
	request.Path = r.URL.Path
	request.Body = body
	request.IdempotencyKey = idempotencyKey
	response, err := h.Service.EnrollDevice(r.Context(), request)
	if err != nil {
		writeSessionProblem(w, r, err)
		return
	}
	if response.Replayed {
		markSessionIdempotencyReplay(w)
	}
	writeSessionJSON(w, http.StatusCreated, response, request.RequestID)
}
