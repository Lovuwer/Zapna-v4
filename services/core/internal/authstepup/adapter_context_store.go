package authstepup

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const (
	DefaultAdapterContextIdempotencyScope = "auth.session.context.v1"
)

type AdapterContextStore interface {
	LookupActiveActorByKratosIdentityHash(context.Context, []byte) (ActorBinding, AuthorizationDecision, error)
	CurrentCapabilitySnapshot(context.Context, ActorBinding, string) (CapabilitySnapshot, error)
	LookupActiveDevice(context.Context, ActorBinding, string, DeviceBindingProof) (DevicePosture, AuthorizationDecision, error)
	UpdateDeviceStatusWithSecurityEventAndIdempotency(context.Context, audit.SecurityEventTxWriter, audit.SecurityEvent, AdapterContextIdempotencyCompletion, ActorBinding, string, string, string, time.Time) error
}

type AdapterContextIdempotencyCompletion struct {
	TenantID string
	Scope    string
	Key      string
	Status   int
	Body     []byte
}

type ZapnaAuthContextAdapter interface {
	ValidateAdapterContext(context.Context, AdapterContextRequest) (AdapterContextResult, error)
	DeviceBindingSecretDigest(deviceBindingID string, secret string) ([]byte, error)
}

type PostgresAdapterContextStore struct {
	DB    any
	Store *Store
}

func NewPostgresAdapterContextStore(database any) *PostgresAdapterContextStore {
	return &PostgresAdapterContextStore{DB: database, Store: NewStore(database)}
}

func (s *PostgresAdapterContextStore) LookupActiveActorByKratosIdentityHash(ctx context.Context, value []byte) (ActorBinding, AuthorizationDecision, error) {
	return s.Store.LookupActiveActorByKratosIdentityHash(ctx, value)
}

func (s *PostgresAdapterContextStore) CurrentCapabilitySnapshot(ctx context.Context, actor ActorBinding, tenantID string) (CapabilitySnapshot, error) {
	if s == nil || s.DB == nil {
		return CapabilitySnapshot{}, ErrAdapterContextStoreUnavailable
	}
	var snapshot CapabilitySnapshot
	err := s.withContext(ctx, actor, tenantID, func(ctx context.Context, tx db.Tx) error {
		var err error
		snapshot, err = NewStore(tx).CurrentCapabilitySnapshot(ctx, actor, tenantID)
		return err
	})
	return snapshot, err
}

func (s *PostgresAdapterContextStore) LookupActiveDevice(ctx context.Context, actor ActorBinding, tenantID string, proof DeviceBindingProof) (DevicePosture, AuthorizationDecision, error) {
	if s == nil || s.DB == nil {
		return DevicePosture{}, denyAuthorization(CodeIdentityAdapterUnavailable, DenialReasonAdapterUnavailable, AuditEventIdentityAdapterDenied, nil), ErrAdapterContextStoreUnavailable
	}
	var posture DevicePosture
	var decision AuthorizationDecision
	err := s.withContext(ctx, actor, tenantID, func(ctx context.Context, tx db.Tx) error {
		var err error
		posture, decision, err = NewStore(tx).LookupActiveDevice(ctx, actor, tenantID, proof)
		return err
	})
	return posture, decision, err
}

func (s *PostgresAdapterContextStore) UpdateDeviceStatusWithSecurityEventAndIdempotency(ctx context.Context, writer audit.SecurityEventTxWriter, event audit.SecurityEvent, completion AdapterContextIdempotencyCompletion, actor ActorBinding, tenantID string, deviceBindingID string, status string, lastSeenAt time.Time) error {
	if s == nil || s.DB == nil {
		return ErrAdapterContextStoreUnavailable
	}
	contextActor := actor.ActorID
	if contextActor == "" {
		contextActor = "service:auth-adapter-context"
	}
	contextRequest := event.RequestID
	if contextRequest == "" {
		contextRequest = "00000000-0000-4000-8000-000000000000"
	}
	run := func(ctx context.Context, tx db.Tx) error {
		txStore := NewStore(tx)
		return RequireAdapterContextMutationSecurityEventTx(ctx, writer, tx, event, func(ctx context.Context, _ db.Tx) error {
			switch status {
			case DeviceStatusRiskLocked, DeviceStatusRevoked:
				if err := ValidateStateTransition(StateMachineKratosAdapterContext, "active", status, StateTransitionGuardData{AuditWritten: true}); err != nil {
					return err
				}
			}
			if err := txStore.UpdateDeviceStatus(ctx, actor, tenantID, deviceBindingID, status, lastSeenAt); err != nil {
				return err
			}
			return completeAdapterContextIdempotencyTx(ctx, tx, completion)
		})
	}
	if tenantID != "" {
		return db.WithTenant(ctx, s.DB, db.TenantContext{TenantID: tenantID, RequestID: contextRequest, ActorID: contextActor}, run)
	}
	return db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.identity_adapter.denied",
		RequestID: contextRequest,
		ActorID:   contextActor,
	}, run)
}

func completeAdapterContextIdempotencyTx(ctx context.Context, tx db.Tx, completion AdapterContextIdempotencyCompletion) error {
	bodyJSON := strings.TrimSpace(string(completion.Body))
	if bodyJSON == "" {
		bodyJSON = "null"
	}
	tag, err := tx.Exec(ctx, `
		UPDATE idempotency_record
		SET state = 'completed',
		    response_status = $4,
		    response_body = $5::jsonb,
		    updated_at = now()
		WHERE tenant_id = $1 AND scope = $2 AND key = $3
	`, completion.TenantID, completion.Scope, completion.Key, completion.Status, bodyJSON)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return idempotency.ErrRecordNotFound
	}
	return nil
}

var ErrAdapterContextStoreUnavailable = errors.New("adapter context store unavailable")

type adapterContextRequestIDKey struct{}

func adapterContextContext(ctx context.Context, requestID string) context.Context {
	if requestID == "" {
		return ctx
	}
	return context.WithValue(ctx, adapterContextRequestIDKey{}, requestID)
}

func adapterContextRequestID(ctx context.Context) string {
	if value, ok := ctx.Value(adapterContextRequestIDKey{}).(string); ok && value != "" {
		return value
	}
	return "00000000-0000-4000-8000-000000000000"
}

func (s *PostgresAdapterContextStore) withContext(ctx context.Context, actor ActorBinding, tenantID string, fn func(context.Context, db.Tx) error) error {
	contextActor := actor.ActorID
	if contextActor == "" {
		contextActor = "service:auth-adapter-context"
	}
	if tenantID != "" {
		return db.WithTenant(ctx, s.DB, db.TenantContext{
			TenantID:  tenantID,
			RequestID: adapterContextRequestID(ctx),
			ActorID:   contextActor,
		}, fn)
	}
	return db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.identity_adapter.context",
		RequestID: adapterContextRequestID(ctx),
		ActorID:   contextActor,
	}, fn)
}

type AdapterContextMetrics interface {
	ObserveAdapterContextValidation(time.Duration)
}

type AdapterContextMetricsFunc func(time.Duration)

func (f AdapterContextMetricsFunc) ObserveAdapterContextValidation(duration time.Duration) {
	f(duration)
}

type AdapterContextLatencyRecorder struct {
	mu        sync.Mutex
	durations []time.Duration
}

func (r *AdapterContextLatencyRecorder) ObserveAdapterContextValidation(duration time.Duration) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.durations = append(r.durations, duration)
}

func (r *AdapterContextLatencyRecorder) Count() int {
	if r == nil {
		return 0
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.durations)
}

func (r *AdapterContextLatencyRecorder) P95() time.Duration {
	if r == nil {
		return 0
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.durations) == 0 {
		return 0
	}
	values := append([]time.Duration(nil), r.durations...)
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	index := int(0.95*float64(len(values))) - 1
	if index < 0 {
		index = 0
	}
	if index >= len(values) {
		index = len(values) - 1
	}
	return values[index]
}

type AdapterContextService struct {
	Store               AdapterContextStore
	IdempotencyStore    idempotency.Store
	SecurityEventWriter audit.SecurityEventWriter
	ReferenceHasher     ReferenceHasher
	Now                 func() time.Time
	NewEventID          func() string
	Metrics             AdapterContextMetrics
}

type AdapterContextRequest struct {
	Method                 string
	Path                   string
	RawQuery               string
	Body                   []byte
	TenantID               string
	DeviceBindingID        string
	DeviceBindingProof     DeviceBindingProof
	RequestID              string
	CorrelationID          string
	ClientOperationID      string
	IdempotencyKey         string
	IdempotencyScope       string
	RequiredAssuranceLevel AssuranceLevel
	Evidence               KratosEvidence
}

type AdapterContextResult struct {
	Context            AuthContext     `json:"identity_context,omitempty"`
	Decision           AdapterDecision `json:"decision"`
	Replayed           bool            `json:"idempotency_replayed,omitempty"`
	IdempotencyOutcome string          `json:"idempotency_outcome,omitempty"`
	Latency            time.Duration   `json:"-"`
}

type adapterContextReplayEnvelope struct {
	Context  AuthContext     `json:"identity_context,omitempty"`
	Decision AdapterDecision `json:"decision"`
}

func (s *AdapterContextService) ValidateAdapterContext(ctx context.Context, request AdapterContextRequest) (result AdapterContextResult, err error) {
	started := time.Now()
	failureStage := "dependencies"
	defer func() {
		result.Latency = time.Since(started)
		if err != nil {
			log.Printf(
				"adapter context failed stage=%s class=%s",
				failureStage,
				customerDeviceBindingFailureClass(err),
			)
		}
		if s != nil && s.Metrics != nil {
			s.Metrics.ObserveAdapterContextValidation(result.Latency)
		}
		outcome := "accepted"
		if err != nil {
			outcome = "failed"
		} else if !result.Decision.Allowed {
			outcome = "denied"
		}
		reason := authTelemetryReasonCode(string(result.Decision.DenialReason))
		actorType := firstNonEmpty(string(result.Context.ActorType), "unknown")
		assurance := firstNonEmpty(string(result.Context.AssuranceLevel), string(request.Evidence.AssuranceLevel), "unknown")
		recordAuthMetric("auth_identity_adapter_context_total", map[string]string{
			"actor_type":  actorType,
			"outcome":     authTelemetryOutcome(outcome),
			"reason_code": reason,
		})
		recordAuthHistogram("auth_identity_adapter_latency_seconds", map[string]string{"outcome": authTelemetryOutcome(outcome)}, result.Latency.Seconds())
		recordAuthMetric("auth_kratos_session_evidence_total", map[string]string{
			"outcome":         authTelemetryOutcome(outcome),
			"assurance_level": assurance,
		})
		eventName := string(EventAuthIdentityAdapterAccepted)
		if outcome != "accepted" {
			eventName = string(EventAuthIdentityAdapterDenied)
		}
		event := authTelemetryEvent(eventName, request.RequestID, outcome, reason, started)
		event.Provider = "kratos"
		attachAuthTelemetryContext(&event, result.Context)
		emitAuthOperationalTelemetryFromContext(ctx, event, AuthTelemetryMetric{}, AuthTelemetrySpan{
			Name: "auth.identity_adapter.validate",
			Attributes: mergeAuthTelemetryAttributes(map[string]string{
				"request_id":  firstNonEmpty(request.RequestID, "unavailable"),
				"actor_type":  actorType,
				"outcome":     authTelemetryOutcome(outcome),
				"reason_code": reason,
			}, authTelemetryContextAttributes(result.Context)),
		})
		recordAuthTraceSpanFromContext(ctx, "auth.identity_adapter.context", request.RequestID, mergeAuthTelemetryAttributes(map[string]string{
			"actor_type":  actorType,
			"outcome":     authTelemetryOutcome(outcome),
			"reason_code": reason,
		}, authTelemetryContextAttributes(result.Context)))
	}()

	if s == nil {
		return AdapterContextResult{}, ErrAdapterContextStoreUnavailable
	}
	if s.Store == nil || s.IdempotencyStore == nil {
		decision := AdapterDecision{
			Code:         CodeIdentityAdapterUnavailable,
			DenialReason: DenialReasonAdapterUnavailable,
			AuditEvent:   AuditEventIdentityAdapterDenied,
			SafeAuditFields: map[string]any{
				"safe_denial_reason": "adapter_context_store",
			},
		}
		if emitErr := s.emitIdentityAdapterEvent(ctx, EventAuthIdentityAdapterDenied, request, AuthContext{DenialReason: decision.DenialReason}, decision); emitErr != nil {
			return AdapterContextResult{}, emitErr
		}
		return AdapterContextResult{Decision: decision}, nil
	}
	ctx = adapterContextContext(ctx, request.RequestID)
	now := s.now()
	policy := EvidencePolicy{
		Now:                    now,
		RequiredAssuranceLevel: request.RequiredAssuranceLevel,
		ReferenceHasher:        s.ReferenceHasher,
	}
	evidenceDecision := ValidateKratosEvidence(request.Evidence, policy)
	if !evidenceDecision.Allowed {
		failureStage = "denied_evidence_audit"
		result, err = s.handleDeniedEvidence(ctx, request, evidenceDecision)
		return result, err
	}

	failureStage = "actor_lookup"
	actor, actorDecision, err := s.lookupActor(ctx, request.Evidence.KratosIdentityID)
	if err != nil {
		return AdapterContextResult{}, err
	}
	if !actorDecision.Allowed {
		decision := adapterDecisionFromAuthorization(actorDecision)
		failureStage = "actor_denial_audit"
		if emitErr := s.emitIdentityAdapterEvent(ctx, EventAuthIdentityAdapterDenied, request, AuthContext{}, decision); emitErr != nil {
			return AdapterContextResult{}, emitErr
		}
		return AdapterContextResult{Decision: decision}, nil
	}

	failureStage = "request_hash"
	hash, err := s.requestHash(request, actor)
	if err != nil {
		return AdapterContextResult{}, err
	}
	failureStage = "idempotency_begin"
	begin, err := s.beginIdempotency(ctx, request, actor, hash)
	if err != nil {
		return AdapterContextResult{}, err
	}
	failureStage = "replay_decode"
	if replay, ok, err := adapterContextReplay(begin); ok || err != nil {
		if err != nil {
			return AdapterContextResult{}, err
		}
		replay.Replayed = true
		replay.IdempotencyOutcome = begin.Outcome
		return replay, nil
	}
	if begin.Outcome == idempotency.BeginKeyReuse {
		failureStage = "idempotency_denial"
		return s.idempotencyDenial(ctx, request, actor, begin.Outcome)
	}
	if begin.Outcome == idempotency.BeginInProgress {
		failureStage = "idempotency_denial"
		return s.idempotencyDenial(ctx, request, actor, begin.Outcome)
	}

	proof := request.DeviceBindingProof
	if proof.DeviceBindingID == "" {
		proof.DeviceBindingID = request.DeviceBindingID
	}
	failureStage = "device_lookup"
	device, deviceDecision, err := s.Store.LookupActiveDevice(ctx, actor, request.TenantID, proof)
	if err != nil {
		return AdapterContextResult{}, err
	}
	if !deviceDecision.Allowed {
		decision := adapterDecisionFromAuthorization(deviceDecision)
		authContext := s.authContext(request, actor, CapabilitySnapshot{}, DevicePosture{}, decision.DenialReason)
		failureStage = "device_denial_audit"
		if emitErr := s.emitIdentityAdapterEvent(ctx, EventAuthIdentityAdapterDenied, request, authContext, decision); emitErr != nil {
			return AdapterContextResult{}, emitErr
		}
		result = AdapterContextResult{Context: authContext, Decision: decision}
		failureStage = "device_denial_complete"
		return result, s.completeIdempotency(ctx, request, result)
	}

	failureStage = "capability_snapshot"
	capabilities, err := s.Store.CurrentCapabilitySnapshot(ctx, actor, request.TenantID)
	if err != nil {
		return AdapterContextResult{}, err
	}
	authContext := s.authContext(request, actor, capabilities, device, DenialReasonNone)
	decision := AdapterDecision{
		Allowed:         true,
		AuditEvent:      AuditEventIdentityAdapterAccepted,
		SafeAuditFields: authContext.SafeAuditFields(),
	}
	failureStage = "accepted_audit"
	if emitErr := s.emitAcceptedAndReconciled(ctx, request, authContext, decision); emitErr != nil {
		return AdapterContextResult{}, emitErr
	}
	result = AdapterContextResult{Context: authContext, Decision: decision}
	failureStage = "complete"
	return result, s.completeIdempotency(ctx, request, result)
}

func (s *AdapterContextService) ResolveReadOnlyAdapterContext(ctx context.Context, request AdapterContextRequest) (result AdapterContextResult, err error) {
	started := time.Now()
	defer func() {
		result.Latency = time.Since(started)
		if s != nil && s.Metrics != nil {
			s.Metrics.ObserveAdapterContextValidation(result.Latency)
		}
		outcome := "accepted"
		if err != nil {
			outcome = "failed"
		} else if !result.Decision.Allowed {
			outcome = "denied"
		}
		reason := authTelemetryReasonCode(string(result.Decision.DenialReason))
		actorType := firstNonEmpty(string(result.Context.ActorType), "unknown")
		assurance := firstNonEmpty(string(result.Context.AssuranceLevel), string(request.Evidence.AssuranceLevel), "unknown")
		recordAuthMetric("auth_identity_adapter_context_total", map[string]string{
			"actor_type":  actorType,
			"outcome":     authTelemetryOutcome(outcome),
			"reason_code": reason,
		})
		recordAuthHistogram("auth_identity_adapter_latency_seconds", map[string]string{"outcome": authTelemetryOutcome(outcome)}, result.Latency.Seconds())
		recordAuthMetric("auth_kratos_session_evidence_total", map[string]string{
			"outcome":         authTelemetryOutcome(outcome),
			"assurance_level": assurance,
		})
		eventName := string(EventAuthIdentityAdapterAccepted)
		if outcome != "accepted" {
			eventName = string(EventAuthIdentityAdapterDenied)
		}
		event := authTelemetryEvent(eventName, request.RequestID, outcome, reason, started)
		event.Provider = "kratos"
		attachAuthTelemetryContext(&event, result.Context)
		emitAuthOperationalTelemetryFromContext(ctx, event, AuthTelemetryMetric{}, AuthTelemetrySpan{
			Name: "auth.identity_adapter.read_only",
			Attributes: mergeAuthTelemetryAttributes(map[string]string{
				"request_id":  firstNonEmpty(request.RequestID, "unavailable"),
				"actor_type":  actorType,
				"outcome":     authTelemetryOutcome(outcome),
				"reason_code": reason,
			}, authTelemetryContextAttributes(result.Context)),
		})
		recordAuthTraceSpanFromContext(ctx, "auth.identity_adapter.read_only", request.RequestID, mergeAuthTelemetryAttributes(map[string]string{
			"actor_type":  actorType,
			"outcome":     authTelemetryOutcome(outcome),
			"reason_code": reason,
		}, authTelemetryContextAttributes(result.Context)))
	}()

	if s == nil || s.Store == nil {
		decision := AdapterDecision{
			Code:         CodeIdentityAdapterUnavailable,
			DenialReason: DenialReasonAdapterUnavailable,
			AuditEvent:   AuditEventIdentityAdapterDenied,
			SafeAuditFields: map[string]any{
				"safe_denial_reason": "adapter_context_store",
			},
		}
		return AdapterContextResult{Context: AuthContext{DenialReason: decision.DenialReason}, Decision: decision}, nil
	}
	ctx = adapterContextContext(ctx, request.RequestID)
	now := s.now()
	policy := EvidencePolicy{
		Now:                    now,
		RequiredAssuranceLevel: request.RequiredAssuranceLevel,
		ReferenceHasher:        s.ReferenceHasher,
	}
	evidenceDecision := ValidateKratosEvidence(request.Evidence, policy)
	if !evidenceDecision.Allowed {
		authContext := AuthContext{DenialReason: evidenceDecision.DenialReason}
		return AdapterContextResult{Context: authContext, Decision: evidenceDecision}, nil
	}
	actor, actorDecision, err := s.lookupActor(ctx, request.Evidence.KratosIdentityID)
	if err != nil {
		return AdapterContextResult{}, err
	}
	if !actorDecision.Allowed {
		decision := adapterDecisionFromAuthorization(actorDecision)
		return AdapterContextResult{Decision: decision}, nil
	}
	proof := request.DeviceBindingProof
	if proof.DeviceBindingID == "" {
		proof.DeviceBindingID = request.DeviceBindingID
	}
	device, deviceDecision, err := s.Store.LookupActiveDevice(ctx, actor, request.TenantID, proof)
	if err != nil {
		return AdapterContextResult{}, err
	}
	if !deviceDecision.Allowed {
		decision := adapterDecisionFromAuthorization(deviceDecision)
		authContext := s.authContext(request, actor, CapabilitySnapshot{}, DevicePosture{}, decision.DenialReason)
		return AdapterContextResult{Context: authContext, Decision: decision}, nil
	}
	capabilities, err := s.Store.CurrentCapabilitySnapshot(ctx, actor, request.TenantID)
	if err != nil {
		return AdapterContextResult{}, err
	}
	authContext := s.authContext(request, actor, capabilities, device, DenialReasonNone)
	decision := AdapterDecision{
		Allowed:         true,
		AuditEvent:      AuditEventIdentityAdapterValidated,
		SafeAuditFields: authContext.SafeAuditFields(),
	}
	return AdapterContextResult{Context: authContext, Decision: decision}, nil
}

func (s *AdapterContextService) DeviceBindingSecretDigest(deviceBindingID string, secret string) ([]byte, error) {
	if s == nil {
		return nil, ErrReferenceHashKeyRequired
	}
	return s.ReferenceHasher.DeviceBindingSecretDigest(deviceBindingID, secret)
}

func (s *AdapterContextService) handleDeniedEvidence(ctx context.Context, request AdapterContextRequest, decision AdapterDecision) (AdapterContextResult, error) {
	actor, actorDecision, actorErr := s.lookupActor(ctx, request.Evidence.KratosIdentityID)
	if actorErr != nil || !actorDecision.Allowed {
		authContext := AuthContext{DenialReason: decision.DenialReason}
		if emitErr := s.emitIdentityAdapterEvent(ctx, EventAuthIdentityAdapterDenied, request, authContext, decision); emitErr != nil {
			return AdapterContextResult{}, emitErr
		}
		return AdapterContextResult{Context: authContext, Decision: decision}, actorErr
	}

	hash, err := s.requestHash(request, actor)
	if err != nil {
		return AdapterContextResult{}, err
	}
	begin, err := s.beginIdempotency(ctx, request, actor, hash)
	if err != nil {
		return AdapterContextResult{}, err
	}
	if replay, ok, err := adapterContextReplay(begin); ok || err != nil {
		if err != nil {
			return AdapterContextResult{}, err
		}
		replay.Replayed = true
		replay.IdempotencyOutcome = begin.Outcome
		return replay, nil
	}
	if begin.Outcome == idempotency.BeginKeyReuse {
		return s.idempotencyDenial(ctx, request, actor, begin.Outcome)
	}
	if begin.Outcome == idempotency.BeginInProgress {
		return s.idempotencyDenial(ctx, request, actor, begin.Outcome)
	}

	authContext := s.authContext(request, actor, CapabilitySnapshot{}, DevicePosture{DeviceBindingID: request.DeviceBindingID}, decision.DenialReason)
	if status := unsafeEvidenceDeviceStatus(request.Evidence, decision); status != "" && request.DeviceBindingID != "" {
		event, err := s.identityAdapterEvent(EventAuthIdentityAdapterDenied, request, authContext, decision)
		if err != nil {
			return AdapterContextResult{}, err
		}
		result := AdapterContextResult{Context: authContext, Decision: decision}
		completion, err := adapterContextCompletion(request, result)
		if err != nil {
			return AdapterContextResult{}, err
		}
		if err := s.Store.UpdateDeviceStatusWithSecurityEventAndIdempotency(ctx, securityEventTxWriter(s.SecurityEventWriter), event, completion, actor, request.TenantID, request.DeviceBindingID, status, s.now()); err != nil {
			return AdapterContextResult{}, err
		}
		return result, nil
	} else if emitErr := s.emitIdentityAdapterEvent(ctx, EventAuthIdentityAdapterDenied, request, authContext, decision); emitErr != nil {
		return AdapterContextResult{}, emitErr
	}
	result := AdapterContextResult{Context: authContext, Decision: decision}
	return result, s.completeIdempotency(ctx, request, result)
}

func (s *AdapterContextService) lookupActor(ctx context.Context, rawIdentityID string) (ActorBinding, AuthorizationDecision, error) {
	digest, err := s.ReferenceHasher.KratosIdentityDigest(rawIdentityID)
	if err != nil {
		return ActorBinding{}, denyAuthorization(CodeIdentityAdapterUnavailable, DenialReasonReferenceUnavailable, AuditEventIdentityAdapterDenied, nil), nil
	}
	return s.Store.LookupActiveActorByKratosIdentityHash(ctx, digest)
}

func (s *AdapterContextService) authContext(request AdapterContextRequest, actor ActorBinding, capabilities CapabilitySnapshot, device DevicePosture, reason DenialReason) AuthContext {
	sessionID, _ := DeriveZapnaSessionID(s.ReferenceHasher, request.Evidence.RawKratosSessionID)
	return AuthContext{
		ActorID:             actor.ActorID,
		ActorType:           actor.ActorType,
		TenantID:            request.TenantID,
		KratosSessionIDHash: s.ReferenceHasher.KratosSessionHash(request.Evidence.RawKratosSessionID),
		SessionID:           sessionID,
		DeviceBindingID:     firstNonEmpty(device.DeviceBindingID, request.DeviceBindingID),
		ClientSurface:       strings.TrimSpace(device.ClientSurface),
		AuthenticatedAt:     request.Evidence.AuthenticatedAt.UTC(),
		AssuranceLevel:      request.Evidence.AssuranceLevel,
		ProofMethods:        append([]ProofMethod(nil), request.Evidence.ActiveMethods...),
		Capabilities:        capabilities,
		DenialReason:        reason,
	}
}

func (s *AdapterContextService) requestHash(request AdapterContextRequest, actor ActorBinding) (string, error) {
	return idempotency.CanonicalRequestHash(idempotency.HashInput{
		Method:             request.Method,
		Path:               request.Path,
		RawQuery:           request.RawQuery,
		Body:               request.Body,
		ActorID:            actor.ActorID,
		ActorType:          string(actor.ActorType),
		TenantID:           request.TenantID,
		Scope:              adapterContextScope(request),
		ReplayEvidenceHash: s.replayEvidenceHash(request),
		RequestID:          request.RequestID,
		CorrelationID:      request.CorrelationID,
		ClientOperationID:  request.ClientOperationID,
	})
}

func (s *AdapterContextService) replayEvidenceHash(request AdapterContextRequest) string {
	methods := make([]string, 0, len(request.Evidence.ActiveMethods))
	for _, method := range request.Evidence.ActiveMethods {
		methods = append(methods, string(method))
	}
	sort.Strings(methods)
	parts := []string{
		s.ReferenceHasher.KratosIdentityHash(request.Evidence.KratosIdentityID),
		s.ReferenceHasher.KratosSessionHash(request.Evidence.RawKratosSessionID),
		string(request.Evidence.AssuranceLevel),
		string(request.RequiredAssuranceLevel),
		evidenceHashTime(request.Evidence.AuthTime),
		evidenceHashTime(request.Evidence.AuthenticatedAt),
		evidenceHashTime(request.Evidence.ExpiresAt),
		strings.Join(methods, ","),
		string(request.Evidence.IdentityState),
		string(request.Evidence.SessionState),
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\n")))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func evidenceHashTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339Nano)
}

func (s *AdapterContextService) beginIdempotency(ctx context.Context, request AdapterContextRequest, actor ActorBinding, requestHash string) (idempotency.BeginResult, error) {
	if err := idempotency.ValidateKey(request.IdempotencyKey); err != nil {
		return idempotency.BeginResult{}, err
	}
	return s.IdempotencyStore.Begin(ctx, idempotency.Record{
		TenantID:    request.TenantID,
		Scope:       adapterContextScope(request),
		Key:         request.IdempotencyKey,
		RequestHash: requestHash,
		ActorType:   string(actor.ActorType),
		ActorID:     actor.ActorID,
		RequestID:   request.RequestID,
		ExpiresAt:   s.now().Add(24 * time.Hour),
	})
}

func (s *AdapterContextService) completeIdempotency(ctx context.Context, request AdapterContextRequest, result AdapterContextResult) error {
	completion, err := adapterContextCompletion(request, result)
	if err != nil {
		return err
	}
	return s.IdempotencyStore.Complete(ctx, completion.TenantID, completion.Scope, completion.Key, completion.Status, completion.Body)
}

func adapterContextCompletion(request AdapterContextRequest, result AdapterContextResult) (AdapterContextIdempotencyCompletion, error) {
	body, err := json.Marshal(adapterContextReplayEnvelope{Context: result.Context, Decision: result.Decision})
	if err != nil {
		return AdapterContextIdempotencyCompletion{}, err
	}
	return AdapterContextIdempotencyCompletion{
		TenantID: request.TenantID,
		Scope:    adapterContextScope(request),
		Key:      request.IdempotencyKey,
		Status:   adapterContextStatus(result.Decision),
		Body:     body,
	}, nil
}

func (s *AdapterContextService) emitIdentityAdapterEvent(ctx context.Context, name SecurityEventName, request AdapterContextRequest, authContext AuthContext, decision AdapterDecision) error {
	event, err := s.identityAdapterEvent(name, request, authContext, decision)
	if err != nil {
		return err
	}
	if err := audit.RequiredSecurityEventWrite(ctx, s.SecurityEventWriter, event); err != nil {
		recordAuthAuditWriteFailureFromContext(ctx, "identity_adapter")
		return err
	}
	return nil
}

func (s *AdapterContextService) emitAcceptedAndReconciled(ctx context.Context, request AdapterContextRequest, authContext AuthContext, decision AdapterDecision) error {
	if err := s.emitIdentityAdapterEvent(ctx, EventAuthIdentityAdapterAccepted, request, authContext, decision); err != nil {
		return err
	}
	return s.emitIdentityAdapterEvent(ctx, EventAuthIdentityAdapterReconciled, request, authContext, decision)
}

func (s *AdapterContextService) idempotencyDenial(ctx context.Context, request AdapterContextRequest, actor ActorBinding, outcome string) (AdapterContextResult, error) {
	code := "idempotency.in_progress"
	if outcome == idempotency.BeginKeyReuse {
		code = "idempotency.key_reuse"
	}
	decision := AdapterDecision{
		Code:         code,
		DenialReason: DenialReasonSessionUnsupported,
		AuditEvent:   AuditEventIdentityAdapterDenied,
		SafeAuditFields: map[string]any{
			"idempotency_outcome": outcome,
			"safe_denial_reason":  DenialReasonSessionUnsupported,
		},
	}
	authContext := s.authContext(request, actor, CapabilitySnapshot{}, DevicePosture{DeviceBindingID: request.DeviceBindingID}, decision.DenialReason)
	if err := s.emitIdentityAdapterEvent(ctx, EventAuthIdentityAdapterDenied, request, authContext, decision); err != nil {
		return AdapterContextResult{}, err
	}
	return AdapterContextResult{
		Context:            authContext,
		Decision:           decision,
		IdempotencyOutcome: outcome,
	}, nil
}

func (s *AdapterContextService) identityAdapterEvent(name SecurityEventName, request AdapterContextRequest, authContext AuthContext, decision AdapterDecision) (audit.SecurityEvent, error) {
	result := "denied"
	if name == EventAuthIdentityAdapterAccepted {
		result = "accepted"
	}
	if name == EventAuthIdentityAdapterReconciled {
		result = "reconciled"
	}
	reasonCode := securityReasonCode(decision.DenialReason)
	if decision.Allowed {
		reasonCode = "none"
	}

	return NewSecurityEvent(name, SecurityEventInput{
		EventID:                  s.newEventID(),
		TenantID:                 request.TenantID,
		ActorID:                  authContext.ActorID,
		SessionID:                authContext.SessionID,
		DeviceBindingID:          authContext.DeviceBindingID,
		RequestID:                request.RequestID,
		IdempotencyRecordRefHash: idempotencyRecordRefHash(request.TenantID, adapterContextScope(request), request.IdempotencyKey),
		Result:                   result,
		ReasonCode:               reasonCode,
		RiskLevel:                "low",
		CreatedAt:                s.now(),
		Payload: map[string]any{
			"kratos_identity_id_hash_prefix": hmacReferencePrefix(s.ReferenceHasher.KratosIdentityHash(request.Evidence.KratosIdentityID)),
			"kratos_session_id_hash_prefix":  hmacReferencePrefix(s.ReferenceHasher.KratosSessionHash(request.Evidence.RawKratosSessionID)),
			"actor_id":                       firstNonEmpty(authContext.ActorID, "unmapped"),
			"outcome":                        result,
			"reason_code":                    reasonCode,
			"assurance_level":                safeAssuranceLevel(request.Evidence.AssuranceLevel),
			"expires_at":                     safeEventTime(request.Evidence.ExpiresAt),
			"identity_state":                 safeIdentityState(request.Evidence.IdentityState),
			"session_state":                  safeSessionState(request.Evidence.SessionState),
		},
	})
}

func adapterContextReplay(begin idempotency.BeginResult) (AdapterContextResult, bool, error) {
	if begin.Outcome != idempotency.BeginReplay {
		return AdapterContextResult{}, false, nil
	}
	var envelope adapterContextReplayEnvelope
	if err := json.Unmarshal(begin.Record.ResponseBody, &envelope); err != nil {
		return AdapterContextResult{}, true, err
	}
	return AdapterContextResult{Context: envelope.Context, Decision: envelope.Decision}, true, nil
}

func adapterDecisionFromAuthorization(decision AuthorizationDecision) AdapterDecision {
	return AdapterDecision{
		Allowed:         decision.Allowed,
		Code:            decision.Code,
		DenialReason:    decision.DenialReason,
		AuditEvent:      decision.AuditEvent,
		SafeAuditFields: decision.SafeDiff,
	}
}

func adapterContextScope(request AdapterContextRequest) string {
	if strings.TrimSpace(request.IdempotencyScope) != "" {
		return request.IdempotencyScope
	}
	return DefaultAdapterContextIdempotencyScope
}

func adapterContextStatus(decision AdapterDecision) int {
	if decision.Allowed {
		return 200
	}
	switch decision.Code {
	case CodeIdentityAdapterUnavailable:
		return 503
	case "idempotency.key_reuse":
		return 409
	case CodeIdentitySessionInvalid:
		return 401
	default:
		return 403
	}
}

func unsafeEvidenceDeviceStatus(evidence KratosEvidence, decision AdapterDecision) string {
	switch evidence.SessionState {
	case SessionStateRevoked, SessionStateReused:
		return DeviceStatusRevoked
	case SessionStateDowngraded:
		return DeviceStatusRiskLocked
	}
	switch decision.DenialReason {
	case DenialReasonIdentityUnsafe:
		return DeviceStatusRiskLocked
	default:
		return ""
	}
}

func securityReasonCode(reason DenialReason) string {
	switch reason {
	case DenialReasonNone:
		return "none"
	case DenialReasonSessionExpired:
		return "session_expired"
	case DenialReasonSessionRevoked, DenialReasonSessionReused:
		return "session_revoked"
	case DenialReasonSessionDowngraded:
		return "assurance_downgraded"
	case DenialReasonAdapterUnavailable:
		return "kratos_unavailable"
	case DenialReasonReferenceUnavailable:
		return "kms_unavailable"
	case DenialReasonIdentityAmbiguous:
		return "identity_ambiguous"
	case DenialReasonDeviceRiskLocked:
		return "device_binding_failed"
	default:
		return "reauth_required"
	}
}

func (s *AdapterContextService) deniedResult(code string, reason DenialReason, safeReason string) AdapterContextResult {
	return AdapterContextResult{
		Decision: AdapterDecision{
			Code:         code,
			DenialReason: reason,
			AuditEvent:   AuditEventIdentityAdapterDenied,
			SafeAuditFields: map[string]any{
				"safe_denial_reason": safeReason,
			},
		},
	}
}

func (s *AdapterContextService) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *AdapterContextService) newEventID() string {
	if s != nil && s.NewEventID != nil {
		return s.NewEventID()
	}
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d", time.Now().UnixNano())))
		return uuidFromBytes(sum[:16])
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return uuidFromBytes(b[:])
}

func uuidFromBytes(b []byte) string {
	if len(b) < 16 {
		return "00000000-0000-4000-8000-000000000000"
	}
	encoded := hex.EncodeToString(b[:16])
	return encoded[0:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:32]
}

func hmacReferencePrefix(reference string) string {
	if reference == "" {
		return "unavailable"
	}
	const prefix = "hmac-sha256:"
	if !strings.HasPrefix(reference, prefix) {
		return "unavailable"
	}
	value := strings.TrimPrefix(reference, prefix)
	if len(value) < 12 {
		return "unavailable"
	}
	return prefix + value[:12]
}

func idempotencyRecordRefHash(tenantID string, scope string, key string) []byte {
	if tenantID == "" && scope == "" && key == "" {
		return nil
	}
	sum := sha256.Sum256([]byte(tenantID + "\x00" + scope + "\x00" + key))
	return sum[:]
}

func safeEventTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func IsLocalRefreshAuthorityError(err error) bool {
	return errors.Is(err, ErrZapnaSessionIDUnavailable)
}

func securityEventTxWriter(writer audit.SecurityEventWriter) audit.SecurityEventTxWriter {
	if txWriter, ok := writer.(audit.SecurityEventTxWriter); ok {
		return txWriter
	}
	return nil
}
