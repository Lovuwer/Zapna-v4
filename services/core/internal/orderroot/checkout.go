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
	checkoutPreviewCapability       = "customer.checkout.preview"
	checkoutPreviewOperationID      = "previewCustomerCheckout"
	checkoutPreviewIdempotencyScope = "customer.checkout.preview.v1"
	checkoutPreviewPath             = "/v1/customer/checkout/preview"
	checkoutWindowsPath             = "/v1/customer/fulfilment-windows"
	checkoutQuoteTTL                = 10 * time.Minute
)

var (
	ErrCheckoutUnauthorized      = errors.New("checkout.unauthorized")
	ErrCheckoutInvalidRequest    = errors.New("checkout.invalid_request")
	ErrCheckoutUnavailable       = errors.New("checkout.unavailable")
	ErrCheckoutAddressStale      = errors.New("checkout.address_stale")
	ErrCheckoutUnserviceable     = errors.New("checkout.unserviceable")
	ErrCheckoutCartEmpty         = errors.New("checkout.cart_empty")
	ErrCheckoutCartChanged       = errors.New("checkout.cart_changed")
	ErrCheckoutWindowUnavailable = errors.New("checkout.window_unavailable")
	ErrCheckoutCatalogChanged    = errors.New("checkout.catalog_changed")
	ErrCheckoutInsufficientStock = errors.New("checkout.insufficient_stock")
	ErrCheckoutMinimumNotMet     = errors.New("checkout.minimum_not_met")
)

type CheckoutAuthorization struct {
	TenantID   string
	ActorID    string
	ActorType  string
	Capability string
	StoreID    string
	OutletID   string
}

type CheckoutWindowsQuery struct {
	AddressID      string `json:"address_id"`
	AddressVersion int64  `json:"address_version"`
	RequestID      string `json:"-"`
}

type CheckoutWindow struct {
	SlotID           string    `json:"slot_id"`
	Version          int64     `json:"version"`
	LocalServiceDate string    `json:"local_service_date"`
	StartsAt         time.Time `json:"starts_at"`
	EndsAt           time.Time `json:"ends_at"`
	CutoffAt         time.Time `json:"cutoff_at"`
}

type CheckoutWindowsResult struct {
	AddressID      string           `json:"address_id"`
	AddressVersion int64            `json:"address_version"`
	Windows        []CheckoutWindow `json:"windows"`
}

type CheckoutPreviewCommand struct {
	AddressID         string `json:"address_id"`
	AddressVersion    int64  `json:"address_version"`
	WindowSlotID      string `json:"window_slot_id"`
	WindowSlotVersion int64  `json:"window_slot_version"`
	PaymentMethod     string `json:"payment_method"`
	IdempotencyKey    string `json:"-"`
	RequestID         string `json:"-"`
}

type CheckoutQuoteResult struct {
	QuoteID                        string         `json:"quote_id"`
	CartID                         string         `json:"cart_id"`
	CartVersion                    int64          `json:"cart_version"`
	AddressID                      string         `json:"address_id"`
	AddressVersion                 int64          `json:"address_version"`
	ServiceabilityVersion          int64          `json:"serviceability_version"`
	Window                         CheckoutWindow `json:"window"`
	CommercialConfigurationVersion int64          `json:"commercial_configuration_version"`
	SubtotalPaise                  int64          `json:"subtotal_paise"`
	DeliveryFeePaise               int64          `json:"delivery_fee_paise"`
	TotalPaise                     int64          `json:"total_paise"`
	PaymentMethod                  string         `json:"payment_method"`
	ExpiresAt                      time.Time      `json:"expires_at"`
	Replayed                       bool           `json:"-"`
}

type CheckoutPreviewPersistenceCommand struct {
	Authorization        CheckoutAuthorization
	QuoteID              string
	AddressID            string
	AddressVersion       int64
	WindowSlotID         string
	WindowSlotVersion    int64
	CanonicalPayloadHash string
	CreatedAt            time.Time
	ExpiresAt            time.Time
}

type checkoutRepository interface {
	ListWindows(
		context.Context,
		db.Tx,
		CheckoutAuthorization,
		CheckoutWindowsQuery,
		time.Time,
	) ([]CheckoutWindow, error)
	PreviewStarted(
		context.Context,
		db.Tx,
		CheckoutPreviewPersistenceCommand,
	) (CheckoutQuoteResult, error)
}

type CheckoutService struct {
	database         db.Beginner
	idempotencyStore admissionIdempotencyStore
	auditWriter      audit.TxWriter
	repository       checkoutRepository
	now              func() time.Time
	newUUID          func() (string, error)
	hashRequest      func(idempotency.HashInput) (string, error)
}

func NewCheckoutService(
	database db.Beginner,
	idempotencyStore admissionIdempotencyStore,
	auditWriter audit.TxWriter,
	repository checkoutRepository,
) *CheckoutService {
	return &CheckoutService{
		database: database, idempotencyStore: idempotencyStore,
		auditWriter: auditWriter, repository: repository,
	}
}

func (service *CheckoutService) ListWindows(
	ctx context.Context,
	authorization CheckoutAuthorization,
	query CheckoutWindowsQuery,
) (CheckoutWindowsResult, error) {
	if err := validateCheckoutRequest(
		authorization,
		query.AddressID,
		query.AddressVersion,
		query.RequestID,
	); err != nil {
		return CheckoutWindowsResult{}, err
	}
	if service == nil || service.database == nil || service.repository == nil {
		return CheckoutWindowsResult{}, ErrCheckoutUnavailable
	}
	now := time.Now().UTC()
	if service.now != nil {
		now = service.now().UTC()
	}
	var windows []CheckoutWindow
	err := db.WithTenant(ctx, service.database, db.TenantContext{
		TenantID: authorization.TenantID, RequestID: query.RequestID,
		ActorID: authorization.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var err error
		windows, err = service.repository.ListWindows(ctx, tx, authorization, query, now)
		return err
	})
	if err != nil {
		if isCheckoutDomainError(err) {
			return CheckoutWindowsResult{}, err
		}
		return CheckoutWindowsResult{}, ErrCheckoutUnavailable
	}
	if windows == nil {
		windows = []CheckoutWindow{}
	}
	for _, window := range windows {
		if !validCheckoutWindow(window, now) {
			return CheckoutWindowsResult{}, ErrCheckoutUnavailable
		}
	}
	return CheckoutWindowsResult{
		AddressID: query.AddressID, AddressVersion: query.AddressVersion,
		Windows: windows,
	}, nil
}

func (service *CheckoutService) Preview(
	ctx context.Context,
	authorization CheckoutAuthorization,
	command CheckoutPreviewCommand,
) (CheckoutQuoteResult, error) {
	if err := validateCheckoutPreview(authorization, command); err != nil {
		return CheckoutQuoteResult{}, err
	}
	if service == nil || service.database == nil || service.idempotencyStore == nil ||
		service.auditWriter == nil || service.repository == nil {
		return CheckoutQuoteResult{}, ErrCheckoutUnavailable
	}
	body, err := json.Marshal(struct {
		AddressID         string `json:"address_id"`
		AddressVersion    int64  `json:"address_version"`
		WindowSlotID      string `json:"window_slot_id"`
		WindowSlotVersion int64  `json:"window_slot_version"`
		PaymentMethod     string `json:"payment_method"`
	}{
		AddressID: command.AddressID, AddressVersion: command.AddressVersion,
		WindowSlotID: command.WindowSlotID, WindowSlotVersion: command.WindowSlotVersion,
		PaymentMethod: command.PaymentMethod,
	})
	if err != nil {
		return CheckoutQuoteResult{}, ErrCheckoutUnavailable
	}
	hashRequest := idempotency.CanonicalRequestHash
	if service.hashRequest != nil {
		hashRequest = service.hashRequest
	}
	requestHash, err := hashRequest(idempotency.HashInput{
		Method: http.MethodPost, Path: checkoutPreviewPath, Body: body,
		ActorID: authorization.ActorID, ActorType: authorization.ActorType,
		TenantID: authorization.TenantID, OperationID: checkoutPreviewOperationID,
		Scope: checkoutPreviewIdempotencyScope, RequestID: command.RequestID,
	})
	if err != nil {
		return CheckoutQuoteResult{}, ErrCheckoutUnavailable
	}

	var result CheckoutQuoteResult
	var committedOutcome error
	err = db.WithTenant(ctx, service.database, db.TenantContext{
		TenantID: authorization.TenantID, RequestID: command.RequestID,
		ActorID: authorization.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		begin, err := service.idempotencyStore.BeginTx(ctx, tx, idempotency.Record{
			TenantID: authorization.TenantID, Scope: checkoutPreviewIdempotencyScope,
			Key: command.IdempotencyKey, RequestHash: requestHash,
			ActorType: authorization.ActorType, ActorID: authorization.ActorID,
			RequestID: command.RequestID,
		})
		if err != nil {
			return ErrCheckoutUnavailable
		}
		switch begin.Outcome {
		case idempotency.BeginKeyReuse:
			committedOutcome = ErrAdmissionKeyReuse
			return service.writeAudit(ctx, tx, authorization, command, "", "deny", "key_reuse")
		case idempotency.BeginInProgress:
			committedOutcome = ErrAdmissionInProgress
			return service.writeAudit(ctx, tx, authorization, command, "", "deny", "in_progress")
		case idempotency.BeginReplay, idempotency.BeginTerminalReplay:
			stored, err := service.idempotencyStore.LoadStoredReplayTx(
				ctx, tx, authorization.TenantID, checkoutPreviewIdempotencyScope,
				command.IdempotencyKey, requestHash,
			)
			if err != nil || stored.State != "" && stored.State != idempotency.StateCompleted ||
				stored.ResponseStatus != http.StatusCreated ||
				json.Unmarshal(stored.ResponseBody, &result) != nil ||
				!validCheckoutQuote(result) {
				return ErrCheckoutUnavailable
			}
			result.Replayed = true
			return service.writeAudit(ctx, tx, authorization, command, result.QuoteID, "replay", "replay")
		case idempotency.BeginStarted:
			now := time.Now().UTC()
			if service.now != nil {
				now = service.now().UTC()
			}
			newUUID := func() (string, error) { return uuid.NewString(), nil }
			if service.newUUID != nil {
				newUUID = service.newUUID
			}
			quoteID, err := newUUID()
			if err != nil || !canonicalCheckoutUUID(quoteID) {
				return ErrCheckoutUnavailable
			}
			result, err = service.repository.PreviewStarted(
				ctx,
				tx,
				CheckoutPreviewPersistenceCommand{
					Authorization: authorization, QuoteID: quoteID,
					AddressID: command.AddressID, AddressVersion: command.AddressVersion,
					WindowSlotID:         command.WindowSlotID,
					WindowSlotVersion:    command.WindowSlotVersion,
					CanonicalPayloadHash: requestHash,
					CreatedAt:            now, ExpiresAt: now.Add(checkoutQuoteTTL),
				},
			)
			if err != nil {
				return err
			}
			if !validCheckoutQuote(result) || result.QuoteID != quoteID {
				return ErrCheckoutUnavailable
			}
			if err := service.writeAudit(
				ctx, tx, authorization, command, result.QuoteID, "allow", "created",
			); err != nil {
				return err
			}
			responseBody, err := json.Marshal(result)
			if err != nil {
				return ErrCheckoutUnavailable
			}
			if err := service.idempotencyStore.CompleteStoredResponseTx(
				ctx,
				tx,
				idempotency.StoredResponseCompletion{
					TenantID: authorization.TenantID, Scope: checkoutPreviewIdempotencyScope,
					Key: command.IdempotencyKey, RequestHash: requestHash,
					AttemptID: begin.Record.RequestID, ResponseStatus: http.StatusCreated,
					ResponseBody: responseBody,
				},
			); err != nil {
				return ErrCheckoutUnavailable
			}
			return nil
		default:
			return ErrCheckoutUnavailable
		}
	})
	if err != nil {
		if isCheckoutDomainError(err) {
			return CheckoutQuoteResult{}, err
		}
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return CheckoutQuoteResult{}, errors.Join(ErrCheckoutUnavailable, err)
		}
		return CheckoutQuoteResult{}, ErrCheckoutUnavailable
	}
	return result, committedOutcome
}

func validateCheckoutPreview(
	authorization CheckoutAuthorization,
	command CheckoutPreviewCommand,
) error {
	if err := validateCheckoutRequest(
		authorization,
		command.AddressID,
		command.AddressVersion,
		command.RequestID,
	); err != nil {
		return err
	}
	if !canonicalCheckoutUUID(command.WindowSlotID) ||
		command.WindowSlotVersion <= 0 ||
		command.PaymentMethod != "cod" ||
		idempotency.ValidateKey(command.IdempotencyKey) != nil {
		return ErrCheckoutInvalidRequest
	}
	return nil
}

func validateCheckoutRequest(
	authorization CheckoutAuthorization,
	addressID string,
	addressVersion int64,
	requestID string,
) error {
	if !canonicalCheckoutUUID(authorization.TenantID) ||
		!canonicalCheckoutUUID(authorization.ActorID) ||
		!canonicalCheckoutUUID(authorization.StoreID) ||
		!canonicalCheckoutUUID(authorization.OutletID) ||
		!canonicalCheckoutUUID(addressID) ||
		!canonicalCheckoutUUID(requestID) ||
		addressVersion <= 0 {
		return ErrCheckoutInvalidRequest
	}
	if authorization.ActorType != "customer" ||
		authorization.Capability != checkoutPreviewCapability {
		return ErrCheckoutUnauthorized
	}
	return nil
}

func canonicalCheckoutUUID(value string) bool {
	parsed, err := uuid.Parse(strings.TrimSpace(value))
	return err == nil && parsed != uuid.Nil && parsed.String() == value
}

func validCheckoutWindow(window CheckoutWindow, now time.Time) bool {
	return canonicalCheckoutUUID(window.SlotID) &&
		window.Version > 0 &&
		strings.TrimSpace(window.LocalServiceDate) != "" &&
		window.StartsAt.After(now) &&
		window.EndsAt.After(window.StartsAt) &&
		window.CutoffAt.After(now) &&
		!window.CutoffAt.After(window.StartsAt)
}

func validCheckoutQuote(result CheckoutQuoteResult) bool {
	return canonicalCheckoutUUID(result.QuoteID) &&
		canonicalCheckoutUUID(result.CartID) &&
		result.CartVersion > 0 &&
		canonicalCheckoutUUID(result.AddressID) &&
		result.AddressVersion > 0 &&
		result.ServiceabilityVersion > 0 &&
		validCheckoutWindow(result.Window, result.ExpiresAt.Add(-checkoutQuoteTTL)) &&
		result.CommercialConfigurationVersion > 0 &&
		result.SubtotalPaise >= 0 &&
		result.DeliveryFeePaise >= 0 &&
		result.TotalPaise == result.SubtotalPaise+result.DeliveryFeePaise &&
		result.PaymentMethod == "cod" &&
		!result.ExpiresAt.IsZero()
}

func isCheckoutDomainError(err error) bool {
	for _, target := range []error{
		ErrCheckoutUnauthorized,
		ErrCheckoutInvalidRequest,
		ErrCheckoutAddressStale,
		ErrCheckoutUnserviceable,
		ErrCheckoutCartEmpty,
		ErrCheckoutCartChanged,
		ErrCheckoutWindowUnavailable,
		ErrCheckoutCatalogChanged,
		ErrCheckoutInsufficientStock,
		ErrCheckoutMinimumNotMet,
	} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}

func (service *CheckoutService) writeAudit(
	ctx context.Context,
	tx db.Tx,
	authorization CheckoutAuthorization,
	command CheckoutPreviewCommand,
	targetID string,
	decision string,
	outcome string,
) error {
	return audit.RequiredWriteTx(ctx, service.auditWriter, tx, audit.Entry{
		TenantID: authorization.TenantID, RequestID: command.RequestID,
		ActorType: authorization.ActorType, ActorID: authorization.ActorID,
		Capability: authorization.Capability, Action: "customer.checkout.preview",
		TargetType: "checkout_quote", TargetID: targetID,
		Decision: decision, Reason: outcome,
		IdempotencyScope:  checkoutPreviewIdempotencyScope,
		IdempotencyKey:    audit.SafeIdempotencyReference(command.IdempotencyKey),
		SafeNew:           map[string]any{"outcome": outcome},
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         time.Now().UTC(),
		OperationID:       checkoutPreviewOperationID,
		HighRiskAbortable: true,
	})
}
