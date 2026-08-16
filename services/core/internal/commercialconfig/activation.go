package commercialconfig

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/tenantscope"
)

const (
	commercialConfigurationActivationOperationID      = "activateCommercialConfiguration"
	commercialConfigurationActivationIdempotencyScope = "commercial.configuration.activate.v1"
	commercialConfigurationActivationPath             = "/v1/operator/commercial-configuration/activations"
)

var (
	ErrActivationTargetMismatch  = errors.New(authstepup.CodeStepUpTargetMismatch)
	ErrActivationUnavailable     = errors.New("commercial_configuration_activation_unavailable")
	ErrActivationVersionConflict = errors.New("object.version_conflict")
	ErrActivationKeyReuse        = errors.New("idempotency.key_reuse")
	ErrActivationInProgress      = errors.New("idempotency.in_progress")
	ErrActivationInvalidRequest  = errors.New("commercial_configuration_activation_request_invalid")
)

type ActivationCommand struct {
	Scope                              tenantscope.Scope
	ExpectedVersion                    uint64
	MinimumOrderSubtotalPaise          Paise
	DeliveryFeePaise                   Paise
	FreeDeliverySubtotalThresholdPaise Paise
	IdempotencyKey                     string
	RequestID                          string
}

type ActivationResult struct {
	Facts    Facts
	Status   int
	Body     []byte
	Replayed bool
}

type activationIdempotencyStore interface {
	BeginTx(context.Context, db.Tx, idempotency.Record) (idempotency.BeginResult, error)
	LoadStoredReplayTx(context.Context, db.Tx, string, string, string, string) (idempotency.Record, error)
	CompleteStoredResponseTx(context.Context, db.Tx, idempotency.StoredResponseCompletion) error
}

type ActivationService struct {
	database         db.Beginner
	idempotencyStore activationIdempotencyStore
	auditWriter      audit.TxWriter
	hashRequest      func(idempotency.HashInput) (string, error)
	lockScope        func(context.Context, db.Tx, tenantscope.Scope) error
	readCurrent      func(context.Context, db.Tx, ReadCurrentQuery) (Facts, error)
	insertFacts      func(context.Context, db.Tx, Facts, string) error
	marshalResponse  func(Facts, string, time.Time) (int, []byte, error)
	clock            func() time.Time
}

func NewActivationService(
	database db.Beginner,
	idempotencyStore *idempotency.PostgresStore,
	auditWriter audit.TxWriter,
) *ActivationService {
	return &ActivationService{
		database:         database,
		idempotencyStore: idempotencyStore,
		auditWriter:      auditWriter,
	}
}

type commercialConfigurationActivationHashBody struct {
	StoreID                            string `json:"store_id"`
	OutletID                           string `json:"outlet_id"`
	ExpectedVersion                    uint64 `json:"expected_version"`
	MinimumOrderSubtotalPaise          Paise  `json:"minimum_order_subtotal_paise"`
	DeliveryFeePaise                   Paise  `json:"delivery_fee_paise"`
	FreeDeliverySubtotalThresholdPaise Paise  `json:"free_delivery_subtotal_threshold_paise"`
}

type commercialConfigurationActivationResponse struct {
	MinimumOrderSubtotalPaise          Paise `json:"minimum_order_subtotal_paise"`
	DeliveryFeePaise                   Paise `json:"delivery_fee_paise"`
	FreeDeliverySubtotalThresholdPaise Paise `json:"free_delivery_subtotal_threshold_paise"`
	Version                            int64 `json:"version"`
}

func (service *ActivationService) Activate(
	ctx context.Context,
	authorization authstepup.ProtectedResourceRouteAuthorization,
	command ActivationCommand,
) (ActivationResult, error) {
	snapshot, facts, err := activationPreflight(authorization, command)
	if err != nil {
		return ActivationResult{}, err
	}
	hashBody, err := json.Marshal(commercialConfigurationActivationHashBody{
		StoreID: command.Scope.StoreID, OutletID: command.Scope.OutletID,
		ExpectedVersion:                    command.ExpectedVersion,
		MinimumOrderSubtotalPaise:          command.MinimumOrderSubtotalPaise,
		DeliveryFeePaise:                   command.DeliveryFeePaise,
		FreeDeliverySubtotalThresholdPaise: command.FreeDeliverySubtotalThresholdPaise,
	})
	if err != nil {
		return ActivationResult{}, ErrActivationUnavailable
	}
	hashRequest := idempotency.CanonicalRequestHash
	if service != nil && service.hashRequest != nil {
		hashRequest = service.hashRequest
	}
	requestHash, err := hashRequest(idempotency.HashInput{
		Method: http.MethodPost, Path: commercialConfigurationActivationPath, RawQuery: "",
		Body: hashBody, ActorID: snapshot.ActorID, ActorType: string(snapshot.ActorType),
		TenantID: snapshot.Scope.TenantID, OperationID: commercialConfigurationActivationOperationID,
		Scope:              commercialConfigurationActivationIdempotencyScope,
		ReplayEvidenceHash: snapshot.TargetHash, RequestID: command.RequestID,
	})
	if err != nil || service == nil || service.database == nil || service.idempotencyStore == nil {
		return ActivationResult{}, ErrActivationUnavailable
	}

	var result ActivationResult
	var committedOutcome error
	err = db.WithTenant(ctx, service.database, db.TenantContext{
		TenantID: snapshot.Scope.TenantID, RequestID: command.RequestID, ActorID: snapshot.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		begin, err := service.idempotencyStore.BeginTx(ctx, tx, idempotency.Record{
			TenantID: snapshot.Scope.TenantID, Scope: commercialConfigurationActivationIdempotencyScope,
			Key: command.IdempotencyKey, RequestHash: requestHash,
			ActorType: string(snapshot.ActorType), ActorID: snapshot.ActorID, RequestID: command.RequestID,
		})
		if err != nil {
			return ErrActivationUnavailable
		}
		switch begin.Outcome {
		case idempotency.BeginKeyReuse:
			if err := service.writeAudit(ctx, tx, snapshot, command, "commercial_configuration.activation.idempotency_conflict", "key_reuse"); err != nil {
				return err
			}
			committedOutcome = ErrActivationKeyReuse
			return nil
		case idempotency.BeginInProgress:
			if err := service.writeAudit(ctx, tx, snapshot, command, "commercial_configuration.activation.idempotency_conflict", "in_progress"); err != nil {
				return err
			}
			committedOutcome = ErrActivationInProgress
			return nil
		case idempotency.BeginReplay, idempotency.BeginTerminalReplay:
			stored, err := service.idempotencyStore.LoadStoredReplayTx(
				ctx, tx, snapshot.Scope.TenantID, commercialConfigurationActivationIdempotencyScope,
				command.IdempotencyKey, requestHash,
			)
			if err != nil {
				return ErrActivationUnavailable
			}
			result = ActivationResult{Status: stored.ResponseStatus, Body: append([]byte(nil), stored.ResponseBody...), Replayed: true}
			if stored.ResponseStatus >= 200 && stored.ResponseStatus < 300 {
				result.Facts, err = activationFactsFromResponse(snapshot.Scope, stored.ResponseBody)
				if err != nil {
					return ErrActivationUnavailable
				}
			}
			return service.writeAudit(ctx, tx, snapshot, command, "commercial_configuration.activation.replayed", "replay")
		case idempotency.BeginStarted:
			return service.activateStarted(ctx, tx, snapshot, command, facts, requestHash, begin.Record.RequestID, &result)
		default:
			return ErrActivationUnavailable
		}
	})
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return ActivationResult{}, errors.Join(ErrActivationUnavailable, err)
		}
		if errors.Is(err, ErrActivationVersionConflict) {
			return ActivationResult{}, ErrActivationVersionConflict
		}
		return ActivationResult{}, ErrActivationUnavailable
	}
	return result, committedOutcome
}

func activationPreflight(
	authorization authstepup.ProtectedResourceRouteAuthorization,
	command ActivationCommand,
) (authstepup.ProtectedResourceRouteAuthorizationSnapshot, Facts, error) {
	snapshot, ok := authorization.Snapshot()
	if !ok || !command.Scope.CanonicalUUIDs() || command.ExpectedVersion > math.MaxInt64-1 {
		if !ok {
			return snapshot, Facts{}, ErrActivationTargetMismatch
		}
		if !command.Scope.CanonicalUUIDs() || command.ExpectedVersion > math.MaxInt64-1 {
			return snapshot, Facts{}, ErrActivationInvalidRequest
		}
	}
	facts := Facts{
		Scope: command.Scope, Version: int64(command.ExpectedVersion) + 1,
		MinimumOrderSubtotalPaise:          command.MinimumOrderSubtotalPaise,
		DeliveryFeePaise:                   command.DeliveryFeePaise,
		FreeDeliverySubtotalThresholdPaise: command.FreeDeliverySubtotalThresholdPaise,
	}
	targetID, targetErr := authstepup.CommercialConfigurationTargetID(facts.Scope.StoreID, facts.Scope.OutletID)
	if snapshot.ActionKey != authstepup.StepUpActionCommercialConfigurationActivate ||
		snapshot.Capability != "commercial.configuration.activate" ||
		snapshot.ActorID == "" || snapshot.ActorType != authstepup.ActorTypeTenantMember ||
		!snapshot.Scope.CanonicalUUIDs() || !snapshot.Scope.Matches(facts.Scope) ||
		snapshot.TargetType != authstepup.CommercialConfigurationTargetType ||
		targetErr != nil || snapshot.TargetID != targetID || snapshot.TargetHash == "" ||
		snapshot.ExpectedVersion != command.ExpectedVersion {
		return snapshot, Facts{}, ErrActivationTargetMismatch
	}
	if err := facts.Validate(); err != nil {
		return snapshot, Facts{}, err
	}
	if err := idempotency.ValidateKey(command.IdempotencyKey); err != nil {
		return snapshot, Facts{}, err
	}
	if parsed, err := uuid.Parse(command.RequestID); err != nil || parsed == uuid.Nil || parsed.String() != command.RequestID {
		return snapshot, Facts{}, ErrActivationInvalidRequest
	}
	return snapshot, facts, nil
}

func (service *ActivationService) activateStarted(
	ctx context.Context, tx db.Tx,
	snapshot authstepup.ProtectedResourceRouteAuthorizationSnapshot,
	command ActivationCommand, candidate Facts, requestHash string, attemptID string,
	result *ActivationResult,
) error {
	lockScope := LockScope
	if service.lockScope != nil {
		lockScope = service.lockScope
	}
	if err := lockScope(ctx, tx, candidate.Scope); err != nil {
		return err
	}
	readCurrent := func(ctx context.Context, tx db.Tx, query ReadCurrentQuery) (Facts, error) {
		return NewTransactionReader(tx).ReadCurrent(ctx, query)
	}
	if service.readCurrent != nil {
		readCurrent = service.readCurrent
	}
	current, err := readCurrent(ctx, tx, ReadCurrentQuery{Scope: candidate.Scope, RequestID: command.RequestID, ActorID: snapshot.ActorID})
	if errors.Is(err, ErrCurrentNotFound) {
		current = Facts{}
	} else if err != nil {
		return err
	}
	if current.Version < 0 || uint64(current.Version) != command.ExpectedVersion {
		return ErrActivationVersionConflict
	}
	if current.Version == math.MaxInt64 || candidate.Version != current.Version+1 {
		return ErrActivationVersionConflict
	}
	insertFacts := insertActivationFacts
	if service.insertFacts != nil {
		insertFacts = service.insertFacts
	}
	if err := insertFacts(ctx, tx, candidate, snapshot.ActorID); err != nil {
		return err
	}
	if err := service.writeAudit(ctx, tx, snapshot, command, "commercial_configuration.activation.succeeded", "activated"); err != nil {
		return err
	}
	marshalResponse := marshalActivationResponse
	if service.marshalResponse != nil {
		marshalResponse = service.marshalResponse
	}
	status, body, err := marshalResponse(candidate, command.RequestID, service.now())
	if err != nil {
		return err
	}
	if err := service.idempotencyStore.CompleteStoredResponseTx(ctx, tx, idempotency.StoredResponseCompletion{
		TenantID: snapshot.Scope.TenantID, Scope: commercialConfigurationActivationIdempotencyScope,
		Key: command.IdempotencyKey, RequestHash: requestHash, AttemptID: attemptID,
		ResponseStatus: status, ResponseBody: body,
	}); err != nil {
		return err
	}
	*result = ActivationResult{Facts: candidate, Status: status, Body: append([]byte(nil), body...)}
	return nil
}

func (service *ActivationService) writeAudit(
	ctx context.Context, tx db.Tx,
	snapshot authstepup.ProtectedResourceRouteAuthorizationSnapshot,
	command ActivationCommand, action string, outcome string,
) error {
	decision := "allow"
	switch outcome {
	case "replay":
		decision = "replay"
	case "key_reuse", "in_progress":
		decision = "deny"
	}
	return audit.RequiredWriteTx(ctx, service.auditWriter, tx, audit.Entry{
		TenantID: snapshot.Scope.TenantID, RequestID: command.RequestID,
		ActorType: string(snapshot.ActorType), ActorID: snapshot.ActorID,
		Capability: snapshot.Capability, Action: action,
		TargetType: snapshot.TargetType, TargetID: snapshot.TargetHash,
		Decision: decision, IdempotencyScope: commercialConfigurationActivationIdempotencyScope,
		IdempotencyKey: audit.SafeIdempotencyReference(command.IdempotencyKey),
		SafeNew:        map[string]any{"outcome": outcome},
		RetentionClass: audit.RetentionClassOperationalAudit, CreatedAt: time.Now().UTC(),
		OperationID: commercialConfigurationActivationOperationID, HighRiskAbortable: true,
	})
}

func marshalActivationResponse(facts Facts, requestID string, servedAt time.Time) (int, []byte, error) {
	body, err := json.Marshal(commercialEnvelope[commercialConfigurationActivationResponse]{
		Data: commercialConfigurationActivationResponse{
			MinimumOrderSubtotalPaise:          facts.MinimumOrderSubtotalPaise,
			DeliveryFeePaise:                   facts.DeliveryFeePaise,
			FreeDeliverySubtotalThresholdPaise: facts.FreeDeliverySubtotalThresholdPaise,
			Version:                            facts.Version,
		},
		Meta: api.ResponseMeta{
			RequestID:     requestID,
			ServedAt:      servedAt.UTC().Format(time.RFC3339Nano),
			APIVersion:    "v1",
			SchemaVersion: "1.0.0",
		},
	})
	return http.StatusOK, body, err
}

func activationFactsFromResponse(scope tenantscope.Scope, body []byte) (Facts, error) {
	var envelope commercialEnvelope[commercialConfigurationActivationResponse]
	if err := json.Unmarshal(body, &envelope); err != nil {
		return Facts{}, err
	}
	if strings.TrimSpace(envelope.Meta.RequestID) == "" ||
		envelope.Meta.APIVersion != "v1" ||
		envelope.Meta.SchemaVersion != "1.0.0" {
		return Facts{}, ErrActivationUnavailable
	}
	if _, err := time.Parse(time.RFC3339Nano, envelope.Meta.ServedAt); err != nil {
		return Facts{}, ErrActivationUnavailable
	}
	response := envelope.Data
	facts := Facts{
		Scope: scope, Version: response.Version,
		MinimumOrderSubtotalPaise:          response.MinimumOrderSubtotalPaise,
		DeliveryFeePaise:                   response.DeliveryFeePaise,
		FreeDeliverySubtotalThresholdPaise: response.FreeDeliverySubtotalThresholdPaise,
	}
	if err := facts.Validate(); err != nil {
		return Facts{}, err
	}
	return facts, nil
}

func (service *ActivationService) now() time.Time {
	if service != nil && service.clock != nil {
		return service.clock().UTC()
	}
	return time.Now().UTC()
}
