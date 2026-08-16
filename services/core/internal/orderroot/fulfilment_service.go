package orderroot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const fulfilmentOperationID = "applyOrderFulfilmentAction"

var (
	ErrFulfilmentUnauthorized   = errors.New("order.lifecycle_unauthorized")
	ErrFulfilmentInvalidRequest = errors.New("order.lifecycle_invalid_request")
	ErrFulfilmentUnavailable    = errors.New("order.lifecycle_unavailable")
	ErrFulfilmentNotFound       = errors.New("order.lifecycle_not_found")
)

var fulfilmentCapabilities = map[LifecycleActionKind]string{
	ActionPickerClaim:     "picker.task.claim",
	ActionLinePicked:      "picker.task.update",
	ActionLineUnavailable: "picker.task.update",
	ActionPack:            "picker.task.pack",
	ActionRiderClaim:      "rider.delivery.claim",
	ActionRiderPickup:     "rider.delivery.pickup",
	ActionOutForDelivery:  "rider.delivery.pickup",
	ActionCODCollected:    "rider.delivery.cod.collect",
	ActionDelivered:       "rider.delivery.deliver",
	ActionDeliveryFailed:  "rider.delivery.fail",
}

type FulfilmentAuthorization struct {
	TenantID   string
	ActorID    string
	ActorType  string
	Capability string
}

type FulfilmentCommand struct {
	OrderID        string
	Action         LifecycleActionKind
	OrderLineID    string
	CODPaise       int64
	FailureReason  string
	IdempotencyKey string
	RequestID      string
}

type FulfilmentResult struct {
	OrderID           string `json:"order_id"`
	OrderNumber       string `json:"order_number"`
	Status            string `json:"status"`
	CODDuePaise       int64  `json:"cod_due_paise"`
	CODCollectedPaise int64  `json:"cod_collected_paise"`
	TaskState         string `json:"task_state"`
	Version           int64  `json:"version"`
	Replayed          bool   `json:"-"`
}

type FulfilmentPersistenceCommand struct {
	Authorization FulfilmentAuthorization
	FulfilmentCommand
	RequestHash string
	OccurredAt  time.Time
}

type fulfilmentRepository interface {
	Apply(context.Context, db.Tx, FulfilmentPersistenceCommand) (FulfilmentResult, error)
}

type FulfilmentService struct {
	database         db.Beginner
	idempotencyStore admissionIdempotencyStore
	auditWriter      audit.TxWriter
	repository       fulfilmentRepository
	now              func() time.Time
	hashRequest      func(idempotency.HashInput) (string, error)
}

func NewFulfilmentService(
	database db.Beginner,
	idempotencyStore admissionIdempotencyStore,
	auditWriter audit.TxWriter,
	repository fulfilmentRepository,
) *FulfilmentService {
	return &FulfilmentService{
		database: database, idempotencyStore: idempotencyStore,
		auditWriter: auditWriter, repository: repository,
	}
}

func (service *FulfilmentService) Apply(
	ctx context.Context,
	authorization FulfilmentAuthorization,
	command FulfilmentCommand,
) (FulfilmentResult, error) {
	if err := validateFulfilmentRequest(authorization, command); err != nil {
		return FulfilmentResult{}, err
	}
	if service == nil || service.database == nil || service.idempotencyStore == nil ||
		service.auditWriter == nil || service.repository == nil {
		return FulfilmentResult{}, ErrFulfilmentUnavailable
	}
	body, err := json.Marshal(struct {
		OrderID       string              `json:"order_id"`
		Action        LifecycleActionKind `json:"action"`
		OrderLineID   string              `json:"order_line_id,omitempty"`
		CODPaise      int64               `json:"cod_paise,omitempty"`
		FailureReason string              `json:"failure_reason,omitempty"`
	}{
		OrderID: command.OrderID, Action: command.Action,
		OrderLineID: command.OrderLineID, CODPaise: command.CODPaise,
		FailureReason: command.FailureReason,
	})
	if err != nil {
		return FulfilmentResult{}, ErrFulfilmentUnavailable
	}
	scope := "order.fulfilment.action.v1"
	hashRequest := idempotency.CanonicalRequestHash
	if service.hashRequest != nil {
		hashRequest = service.hashRequest
	}
	requestHash, err := hashRequest(idempotency.HashInput{
		Method: http.MethodPost, Path: fulfilmentPath(command),
		Body: body, ActorID: authorization.ActorID, ActorType: authorization.ActorType,
		TenantID: authorization.TenantID, OperationID: fulfilmentOperationID,
		Scope: scope, RequestID: command.RequestID,
	})
	if err != nil {
		return FulfilmentResult{}, ErrFulfilmentUnavailable
	}

	var result FulfilmentResult
	var committedOutcome error
	err = db.WithTenant(ctx, service.database, db.TenantContext{
		TenantID: authorization.TenantID, RequestID: command.RequestID,
		ActorID: authorization.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		begin, err := service.idempotencyStore.BeginTx(ctx, tx, idempotency.Record{
			TenantID: authorization.TenantID, Scope: scope, Key: command.IdempotencyKey,
			RequestHash: requestHash, ActorType: authorization.ActorType,
			ActorID: authorization.ActorID, RequestID: command.RequestID,
		})
		if err != nil {
			return ErrFulfilmentUnavailable
		}
		switch begin.Outcome {
		case idempotency.BeginKeyReuse:
			committedOutcome = ErrAdmissionKeyReuse
			return service.writeAudit(ctx, tx, authorization, command, "deny", "key_reuse", scope)
		case idempotency.BeginInProgress:
			committedOutcome = ErrAdmissionInProgress
			return service.writeAudit(ctx, tx, authorization, command, "deny", "in_progress", scope)
		case idempotency.BeginReplay, idempotency.BeginTerminalReplay:
			stored, err := service.idempotencyStore.LoadStoredReplayTx(
				ctx, tx, authorization.TenantID, scope, command.IdempotencyKey, requestHash,
			)
			if err != nil || stored.ResponseStatus != http.StatusOK ||
				json.Unmarshal(stored.ResponseBody, &result) != nil ||
				!validFulfilmentResult(result) {
				return ErrFulfilmentUnavailable
			}
			result.Replayed = true
			return service.writeAudit(ctx, tx, authorization, command, "replay", "replay", scope)
		case idempotency.BeginStarted:
			occurredAt := time.Now().UTC()
			if service.now != nil {
				occurredAt = service.now().UTC()
			}
			result, err = service.repository.Apply(ctx, tx, FulfilmentPersistenceCommand{
				Authorization: authorization, FulfilmentCommand: command,
				RequestHash: requestHash, OccurredAt: occurredAt,
			})
			if err != nil {
				return err
			}
			if !validFulfilmentResult(result) {
				return ErrFulfilmentUnavailable
			}
			if err := service.writeAudit(ctx, tx, authorization, command, "allow", string(command.Action), scope); err != nil {
				return err
			}
			responseBody, err := json.Marshal(result)
			if err != nil {
				return ErrFulfilmentUnavailable
			}
			return service.idempotencyStore.CompleteStoredResponseTx(
				ctx, tx, idempotency.StoredResponseCompletion{
					TenantID: authorization.TenantID, Scope: scope,
					Key: command.IdempotencyKey, RequestHash: requestHash,
					AttemptID: begin.Record.RequestID, ResponseStatus: http.StatusOK,
					ResponseBody: responseBody,
				},
			)
		default:
			return ErrFulfilmentUnavailable
		}
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrLifecycleTransition),
			errors.Is(err, ErrLifecycleActorMismatch),
			errors.Is(err, ErrLifecycleLineMissing),
			errors.Is(err, ErrLifecycleCODMismatch),
			errors.Is(err, ErrLifecycleCODRequired),
			errors.Is(err, ErrFulfilmentNotFound):
			return FulfilmentResult{}, err
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			return FulfilmentResult{}, errors.Join(ErrFulfilmentUnavailable, err)
		default:
			return FulfilmentResult{}, ErrFulfilmentUnavailable
		}
	}
	return result, committedOutcome
}

func validateFulfilmentRequest(
	authorization FulfilmentAuthorization,
	command FulfilmentCommand,
) error {
	tenantID, tenantErr := uuid.Parse(strings.TrimSpace(authorization.TenantID))
	actorID, actorErr := uuid.Parse(strings.TrimSpace(authorization.ActorID))
	orderID, orderErr := uuid.Parse(strings.TrimSpace(command.OrderID))
	requestID, requestErr := uuid.Parse(strings.TrimSpace(command.RequestID))
	if tenantErr != nil || actorErr != nil || orderErr != nil || requestErr != nil ||
		tenantID == uuid.Nil || actorID == uuid.Nil || orderID == uuid.Nil || requestID == uuid.Nil ||
		tenantID.String() != authorization.TenantID ||
		actorID.String() != authorization.ActorID ||
		orderID.String() != command.OrderID ||
		requestID.String() != command.RequestID ||
		idempotency.ValidateKey(command.IdempotencyKey) != nil {
		return ErrFulfilmentInvalidRequest
	}
	requiredCapability, ok := fulfilmentCapabilities[command.Action]
	if !ok || authorization.Capability != requiredCapability {
		return ErrFulfilmentUnauthorized
	}
	if strings.HasPrefix(string(command.Action), "picker_") ||
		command.Action == ActionLinePicked ||
		command.Action == ActionLineUnavailable ||
		command.Action == ActionPack {
		if authorization.ActorType != "picker" {
			return ErrFulfilmentUnauthorized
		}
	} else if authorization.ActorType != "rider" {
		return ErrFulfilmentUnauthorized
	}
	if command.Action == ActionLinePicked || command.Action == ActionLineUnavailable {
		lineID, err := uuid.Parse(strings.TrimSpace(command.OrderLineID))
		if err != nil || lineID == uuid.Nil || lineID.String() != command.OrderLineID {
			return ErrFulfilmentInvalidRequest
		}
	} else if strings.TrimSpace(command.OrderLineID) != "" {
		return ErrFulfilmentInvalidRequest
	}
	if command.Action == ActionCODCollected {
		if command.CODPaise < 0 {
			return ErrFulfilmentInvalidRequest
		}
	} else if command.CODPaise != 0 {
		return ErrFulfilmentInvalidRequest
	}
	if command.Action == ActionDeliveryFailed {
		if !allowedDeliveryFailure(command.FailureReason) {
			return ErrFulfilmentInvalidRequest
		}
	} else if strings.TrimSpace(command.FailureReason) != "" {
		return ErrFulfilmentInvalidRequest
	}
	return nil
}

func validFulfilmentResult(result FulfilmentResult) bool {
	orderID, err := uuid.Parse(result.OrderID)
	return err == nil && orderID != uuid.Nil && orderID.String() == result.OrderID &&
		strings.TrimSpace(result.OrderNumber) != "" &&
		strings.TrimSpace(result.Status) != "" && strings.TrimSpace(result.TaskState) != "" &&
		result.CODDuePaise >= 0 && result.CODCollectedPaise >= 0 &&
		result.CODCollectedPaise <= result.CODDuePaise && result.Version > 0
}

func fulfilmentPath(command FulfilmentCommand) string {
	return "/v1/" + commandActorSurface(command.Action) + "/orders/" +
		command.OrderID + "/actions"
}

func commandActorSurface(action LifecycleActionKind) string {
	if action == ActionPickerClaim || action == ActionLinePicked ||
		action == ActionLineUnavailable || action == ActionPack {
		return "picker"
	}
	return "rider"
}

func (service *FulfilmentService) writeAudit(
	ctx context.Context,
	tx db.Tx,
	authorization FulfilmentAuthorization,
	command FulfilmentCommand,
	decision string,
	outcome string,
	scope string,
) error {
	return audit.RequiredWriteTx(ctx, service.auditWriter, tx, audit.Entry{
		TenantID: authorization.TenantID, RequestID: command.RequestID,
		ActorType: authorization.ActorType, ActorID: authorization.ActorID,
		Capability: authorization.Capability, Action: "order.fulfilment." + string(command.Action),
		TargetType: "commerce_order", TargetID: command.OrderID,
		Decision: decision, Reason: outcome, IdempotencyScope: scope,
		IdempotencyKey: audit.SafeIdempotencyReference(command.IdempotencyKey),
		SafeNew:        map[string]any{"action": command.Action, "outcome": outcome},
		RetentionClass: audit.RetentionClassOperationalAudit,
		CreatedAt:      time.Now().UTC(), OperationID: fulfilmentOperationID,
		HighRiskAbortable: true,
	})
}
