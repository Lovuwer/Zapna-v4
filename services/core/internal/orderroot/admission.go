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

const (
	orderAdmissionCapability       = "customer.order.admit"
	orderAdmissionOperationID      = "admitCustomerOrder"
	orderAdmissionIdempotencyScope = "customer.order.admit.v1"
	orderAdmissionPath             = "/v1/customer/orders"
)

var (
	ErrAdmissionUnauthorized      = errors.New("order.admission_unauthorized")
	ErrAdmissionInvalidRequest    = errors.New("order.admission_invalid_request")
	ErrAdmissionUnavailable       = errors.New("order.admission_unavailable")
	ErrAdmissionKeyReuse          = errors.New("idempotency.key_reuse")
	ErrAdmissionInProgress        = errors.New("idempotency.in_progress")
	ErrAdmissionQuoteStale        = errors.New("order.quote_stale")
	ErrAdmissionInsufficientStock = errors.New("order.insufficient_stock")
	ErrAdmissionWindowUnavailable = errors.New("order.window_unavailable")
	ErrAdmissionCartChanged       = errors.New("order.cart_changed")
	ErrAdmissionCatalogChanged    = errors.New("order.catalog_changed")
)

type AdmissionAuthorization struct {
	TenantID   string
	ActorID    string
	ActorType  string
	Capability string
}

type AdmissionCommand struct {
	QuoteID        string `json:"quote_id"`
	IdempotencyKey string `json:"-"`
	RequestID      string `json:"-"`
}

type AdmissionResult struct {
	OrderID          string `json:"order_id"`
	OrderNumber      string `json:"order_number"`
	Status           string `json:"status"`
	SubtotalPaise    int64  `json:"subtotal_paise"`
	DeliveryFeePaise int64  `json:"delivery_fee_paise"`
	TotalPaise       int64  `json:"total_paise"`
	CODDuePaise      int64  `json:"cod_due_paise"`
	Replayed         bool   `json:"-"`
}

type AdmissionPersistenceCommand struct {
	Authorization  AdmissionAuthorization
	QuoteID        string
	IdempotencyKey string
	RequestHash    string
	AttemptID      string
	RequestID      string
	AdmittedAt     time.Time
}

type admissionIdempotencyStore interface {
	BeginTx(context.Context, db.Tx, idempotency.Record) (idempotency.BeginResult, error)
	LoadStoredReplayTx(context.Context, db.Tx, string, string, string, string) (idempotency.Record, error)
	CompleteStoredResponseTx(context.Context, db.Tx, idempotency.StoredResponseCompletion) error
}

type admissionRepository interface {
	AdmitStarted(context.Context, db.Tx, AdmissionPersistenceCommand) (AdmissionResult, error)
}

type AdmissionService struct {
	database         db.Beginner
	idempotencyStore admissionIdempotencyStore
	auditWriter      audit.TxWriter
	repository       admissionRepository
	now              func() time.Time
	hashRequest      func(idempotency.HashInput) (string, error)
}

func NewAdmissionService(
	database db.Beginner,
	idempotencyStore admissionIdempotencyStore,
	auditWriter audit.TxWriter,
	repository admissionRepository,
) *AdmissionService {
	return &AdmissionService{
		database:         database,
		idempotencyStore: idempotencyStore,
		auditWriter:      auditWriter,
		repository:       repository,
	}
}

func (service *AdmissionService) Admit(
	ctx context.Context,
	authorization AdmissionAuthorization,
	command AdmissionCommand,
) (AdmissionResult, error) {
	if err := validateAdmissionRequest(authorization, command); err != nil {
		return AdmissionResult{}, err
	}
	if service == nil || service.database == nil || service.idempotencyStore == nil ||
		service.auditWriter == nil || service.repository == nil {
		return AdmissionResult{}, ErrAdmissionUnavailable
	}

	body, err := json.Marshal(struct {
		QuoteID string `json:"quote_id"`
	}{QuoteID: command.QuoteID})
	if err != nil {
		return AdmissionResult{}, ErrAdmissionUnavailable
	}
	hashRequest := idempotency.CanonicalRequestHash
	if service.hashRequest != nil {
		hashRequest = service.hashRequest
	}
	requestHash, err := hashRequest(idempotency.HashInput{
		Method:      http.MethodPost,
		Path:        orderAdmissionPath,
		Body:        body,
		ActorID:     authorization.ActorID,
		ActorType:   authorization.ActorType,
		TenantID:    authorization.TenantID,
		OperationID: orderAdmissionOperationID,
		Scope:       orderAdmissionIdempotencyScope,
		RequestID:   command.RequestID,
	})
	if err != nil {
		return AdmissionResult{}, ErrAdmissionUnavailable
	}

	var result AdmissionResult
	var committedOutcome error
	err = db.WithTenant(ctx, service.database, db.TenantContext{
		TenantID:  authorization.TenantID,
		RequestID: command.RequestID,
		ActorID:   authorization.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		begin, err := service.idempotencyStore.BeginTx(ctx, tx, idempotency.Record{
			TenantID:    authorization.TenantID,
			Scope:       orderAdmissionIdempotencyScope,
			Key:         command.IdempotencyKey,
			RequestHash: requestHash,
			ActorType:   authorization.ActorType,
			ActorID:     authorization.ActorID,
			RequestID:   command.RequestID,
		})
		if err != nil {
			return ErrAdmissionUnavailable
		}

		switch begin.Outcome {
		case idempotency.BeginKeyReuse:
			if err := service.writeAudit(ctx, tx, authorization, command, command.QuoteID, "deny", "key_reuse"); err != nil {
				return err
			}
			committedOutcome = ErrAdmissionKeyReuse
			return nil
		case idempotency.BeginInProgress:
			if err := service.writeAudit(ctx, tx, authorization, command, command.QuoteID, "deny", "in_progress"); err != nil {
				return err
			}
			committedOutcome = ErrAdmissionInProgress
			return nil
		case idempotency.BeginReplay, idempotency.BeginTerminalReplay:
			stored, err := service.idempotencyStore.LoadStoredReplayTx(
				ctx,
				tx,
				authorization.TenantID,
				orderAdmissionIdempotencyScope,
				command.IdempotencyKey,
				requestHash,
			)
			if err != nil || stored.State != "" && stored.State != idempotency.StateCompleted ||
				stored.ResponseStatus != http.StatusCreated {
				return ErrAdmissionUnavailable
			}
			if err := json.Unmarshal(stored.ResponseBody, &result); err != nil || !validAdmissionResult(result) {
				return ErrAdmissionUnavailable
			}
			result.Replayed = true
			return service.writeAudit(ctx, tx, authorization, command, result.OrderID, "replay", "replay")
		case idempotency.BeginStarted:
			admittedAt := time.Now().UTC()
			if service.now != nil {
				admittedAt = service.now().UTC()
			}
			result, err = service.repository.AdmitStarted(ctx, tx, AdmissionPersistenceCommand{
				Authorization:  authorization,
				QuoteID:        command.QuoteID,
				IdempotencyKey: command.IdempotencyKey,
				RequestHash:    requestHash,
				AttemptID:      begin.Record.RequestID,
				RequestID:      command.RequestID,
				AdmittedAt:     admittedAt,
			})
			if err != nil {
				return err
			}
			if !validAdmissionResult(result) {
				return ErrAdmissionUnavailable
			}
			if err := service.writeAudit(ctx, tx, authorization, command, result.OrderID, "allow", "created"); err != nil {
				return err
			}
			responseBody, err := json.Marshal(result)
			if err != nil {
				return ErrAdmissionUnavailable
			}
			if err := service.idempotencyStore.CompleteStoredResponseTx(ctx, tx, idempotency.StoredResponseCompletion{
				TenantID:       authorization.TenantID,
				Scope:          orderAdmissionIdempotencyScope,
				Key:            command.IdempotencyKey,
				RequestHash:    requestHash,
				AttemptID:      begin.Record.RequestID,
				ResponseStatus: http.StatusCreated,
				ResponseBody:   responseBody,
			}); err != nil {
				return ErrAdmissionUnavailable
			}
			return nil
		default:
			return ErrAdmissionUnavailable
		}
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrAdmissionQuoteStale),
			errors.Is(err, ErrAdmissionInsufficientStock),
			errors.Is(err, ErrAdmissionWindowUnavailable),
			errors.Is(err, ErrAdmissionCartChanged),
			errors.Is(err, ErrAdmissionCatalogChanged):
			return AdmissionResult{}, err
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			return AdmissionResult{}, errors.Join(ErrAdmissionUnavailable, err)
		default:
			return AdmissionResult{}, ErrAdmissionUnavailable
		}
	}
	return result, committedOutcome
}

func validateAdmissionRequest(authorization AdmissionAuthorization, command AdmissionCommand) error {
	tenantID, tenantErr := uuid.Parse(strings.TrimSpace(authorization.TenantID))
	actorID, actorErr := uuid.Parse(strings.TrimSpace(authorization.ActorID))
	quoteID, quoteErr := uuid.Parse(strings.TrimSpace(command.QuoteID))
	requestID, requestErr := uuid.Parse(strings.TrimSpace(command.RequestID))
	if tenantErr != nil || actorErr != nil || quoteErr != nil || requestErr != nil ||
		tenantID == uuid.Nil || actorID == uuid.Nil || quoteID == uuid.Nil || requestID == uuid.Nil ||
		tenantID.String() != authorization.TenantID ||
		actorID.String() != authorization.ActorID ||
		quoteID.String() != command.QuoteID ||
		requestID.String() != command.RequestID {
		return ErrAdmissionInvalidRequest
	}
	if authorization.ActorType != "customer" || authorization.Capability != orderAdmissionCapability {
		return ErrAdmissionUnauthorized
	}
	if err := idempotency.ValidateKey(command.IdempotencyKey); err != nil {
		return ErrAdmissionInvalidRequest
	}
	return nil
}

func validAdmissionResult(result AdmissionResult) bool {
	orderID, err := uuid.Parse(result.OrderID)
	return err == nil &&
		orderID != uuid.Nil &&
		orderID.String() == result.OrderID &&
		strings.TrimSpace(result.OrderNumber) != "" &&
		result.Status == "confirmed" &&
		result.SubtotalPaise >= 0 &&
		result.DeliveryFeePaise >= 0 &&
		result.TotalPaise == result.SubtotalPaise+result.DeliveryFeePaise &&
		result.CODDuePaise == result.TotalPaise
}

func (service *AdmissionService) writeAudit(
	ctx context.Context,
	tx db.Tx,
	authorization AdmissionAuthorization,
	command AdmissionCommand,
	targetID string,
	decision string,
	outcome string,
) error {
	return audit.RequiredWriteTx(ctx, service.auditWriter, tx, audit.Entry{
		TenantID:          authorization.TenantID,
		RequestID:         command.RequestID,
		ActorType:         authorization.ActorType,
		ActorID:           authorization.ActorID,
		Capability:        authorization.Capability,
		Action:            "customer.order.admission",
		TargetType:        "commerce_order",
		TargetID:          targetID,
		Decision:          decision,
		Reason:            outcome,
		IdempotencyScope:  orderAdmissionIdempotencyScope,
		IdempotencyKey:    audit.SafeIdempotencyReference(command.IdempotencyKey),
		SafeNew:           map[string]any{"outcome": outcome},
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         time.Now().UTC(),
		OperationID:       orderAdmissionOperationID,
		HighRiskAbortable: true,
	})
}
