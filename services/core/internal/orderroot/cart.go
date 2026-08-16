package orderroot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const (
	cartReadCapability     = "customer.cart.read"
	cartReplaceCapability  = "customer.cart.replace"
	cartReplaceOperationID = "replaceCustomerCart"
	cartReplaceScope       = "customer.cart.replace.v1"
	cartReplacePath        = "/v1/customer/cart"
	maxCartLines           = 99
	maxCartQuantityPerLine = 99
)

var (
	ErrCartUnauthorized    = errors.New("cart.unauthorized")
	ErrCartInvalidRequest  = errors.New("cart.invalid_request")
	ErrCartUnavailable     = errors.New("cart.unavailable")
	ErrCartVersionConflict = errors.New("cart.version_conflict")
	ErrCartCatalogChanged  = errors.New("cart.catalog_changed")
	ErrCartStockChanged    = errors.New("cart.stock_changed")
)

type CartAuthorization struct {
	TenantID   string
	ActorID    string
	ActorType  string
	Capability string
	StoreID    string
	OutletID   string
}

type CartLineRequest struct {
	ListingID string `json:"listing_id"`
	Quantity  int32  `json:"quantity"`
}

type CartReplaceCommand struct {
	ExpectedVersion int64             `json:"expected_version"`
	Lines           []CartLineRequest `json:"lines"`
	IdempotencyKey  string            `json:"-"`
	RequestID       string            `json:"-"`
}

type CartLineSnapshot struct {
	ListingID        string `json:"listing_id"`
	ProductID        string `json:"product_id"`
	DisplayName      string `json:"display_name"`
	PackSize         string `json:"pack_size"`
	UnitOfMeasure    string `json:"unit_of_measure"`
	ImageUploadID    string `json:"image_upload_id"`
	Quantity         int32  `json:"quantity"`
	UnitPricePaise   int64  `json:"unit_price_paise"`
	LineTotalPaise   int64  `json:"line_total_paise"`
	DisplayUnitPrice string `json:"display_unit_price"`
	DisplayLineTotal string `json:"display_line_total"`
	AvailableToSell  int64  `json:"available_to_sell"`
	ListingVersion   int64  `json:"listing_version"`
	StockVersion     int64  `json:"stock_version"`
}

type CartSnapshot struct {
	CartID          string             `json:"cart_id,omitempty"`
	Version         int64              `json:"version"`
	State           string             `json:"state"`
	Lines           []CartLineSnapshot `json:"lines"`
	SubtotalPaise   int64              `json:"subtotal_paise"`
	DisplaySubtotal string             `json:"display_subtotal"`
	Replayed        bool               `json:"-"`
}

type CartReplacePersistenceCommand struct {
	Authorization   CartAuthorization
	CartID          string
	ExpectedVersion int64
	Lines           []CartLineRequest
	UpdatedAt       time.Time
}

type cartRepository interface {
	Read(context.Context, db.Tx, CartAuthorization) (CartSnapshot, error)
	ReplaceStarted(context.Context, db.Tx, CartReplacePersistenceCommand) (CartSnapshot, error)
}

type CartService struct {
	database         db.Beginner
	idempotencyStore admissionIdempotencyStore
	auditWriter      audit.TxWriter
	repository       cartRepository
	now              func() time.Time
	newUUID          func() (uuid.UUID, error)
}

func NewCartService(
	database db.Beginner,
	idempotencyStore admissionIdempotencyStore,
	auditWriter audit.TxWriter,
	repository cartRepository,
) *CartService {
	return &CartService{
		database: database, idempotencyStore: idempotencyStore,
		auditWriter: auditWriter, repository: repository,
	}
}

func (service *CartService) Read(
	ctx context.Context,
	authorization CartAuthorization,
	requestID string,
) (CartSnapshot, error) {
	if err := validateCartAuthorization(authorization, cartReadCapability, requestID); err != nil {
		return CartSnapshot{}, err
	}
	if service == nil || service.database == nil || service.repository == nil {
		return CartSnapshot{}, ErrCartUnavailable
	}
	var result CartSnapshot
	err := db.WithTenant(ctx, service.database, db.TenantContext{
		TenantID: authorization.TenantID, RequestID: requestID, ActorID: authorization.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var err error
		result, err = service.repository.Read(ctx, tx, authorization)
		return err
	})
	if err != nil {
		return CartSnapshot{}, ErrCartUnavailable
	}
	if result.State == "empty" && result.CartID == "" && result.Version == 0 && len(result.Lines) == 0 {
		return presentCartSnapshot(result), nil
	}
	if !validCartSnapshot(result) {
		return CartSnapshot{}, ErrCartUnavailable
	}
	return presentCartSnapshot(result), nil
}

func (service *CartService) Replace(
	ctx context.Context,
	authorization CartAuthorization,
	command CartReplaceCommand,
) (CartSnapshot, error) {
	lines, err := validateAndCanonicalizeCartReplace(authorization, command)
	if err != nil {
		return CartSnapshot{}, err
	}
	if service == nil || service.database == nil || service.idempotencyStore == nil ||
		service.auditWriter == nil || service.repository == nil {
		return CartSnapshot{}, ErrCartUnavailable
	}
	body, err := json.Marshal(struct {
		ExpectedVersion int64             `json:"expected_version"`
		Lines           []CartLineRequest `json:"lines"`
	}{ExpectedVersion: command.ExpectedVersion, Lines: lines})
	if err != nil {
		return CartSnapshot{}, ErrCartUnavailable
	}
	requestHash, err := idempotency.CanonicalRequestHash(idempotency.HashInput{
		Method: http.MethodPut, Path: cartReplacePath, Body: body,
		ActorID: authorization.ActorID, ActorType: authorization.ActorType,
		TenantID: authorization.TenantID, OperationID: cartReplaceOperationID,
		Scope: cartReplaceScope, RequestID: command.RequestID,
	})
	if err != nil {
		return CartSnapshot{}, ErrCartUnavailable
	}
	newUUID := uuid.NewRandom
	if service.newUUID != nil {
		newUUID = service.newUUID
	}
	cartID, err := newUUID()
	if err != nil || cartID == uuid.Nil {
		return CartSnapshot{}, ErrCartUnavailable
	}

	var result CartSnapshot
	var committedOutcome error
	err = db.WithTenant(ctx, service.database, db.TenantContext{
		TenantID: authorization.TenantID, RequestID: command.RequestID, ActorID: authorization.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		begin, err := service.idempotencyStore.BeginTx(ctx, tx, idempotency.Record{
			TenantID: authorization.TenantID, Scope: cartReplaceScope, Key: command.IdempotencyKey,
			RequestHash: requestHash, ActorType: authorization.ActorType, ActorID: authorization.ActorID,
			RequestID: command.RequestID,
		})
		if err != nil {
			return ErrCartUnavailable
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
				ctx, tx, authorization.TenantID, cartReplaceScope, command.IdempotencyKey, requestHash,
			)
			if err != nil || stored.ResponseStatus != http.StatusOK ||
				json.Unmarshal(stored.ResponseBody, &result) != nil || !validCartSnapshot(result) {
				return ErrCartUnavailable
			}
			result.Replayed = true
			return service.writeAudit(ctx, tx, authorization, command, result.CartID, "replay", "replay")
		case idempotency.BeginStarted:
			updatedAt := time.Now().UTC()
			if service.now != nil {
				updatedAt = service.now().UTC()
			}
			result, err = service.repository.ReplaceStarted(ctx, tx, CartReplacePersistenceCommand{
				Authorization: authorization, CartID: cartID.String(),
				ExpectedVersion: command.ExpectedVersion, Lines: lines, UpdatedAt: updatedAt,
			})
			if err != nil {
				return err
			}
			if !validCartSnapshot(result) {
				return ErrCartUnavailable
			}
			result = presentCartSnapshot(result)
			if err := service.writeAudit(ctx, tx, authorization, command, result.CartID, "allow", "replaced"); err != nil {
				return err
			}
			responseBody, err := json.Marshal(result)
			if err != nil {
				return ErrCartUnavailable
			}
			return service.idempotencyStore.CompleteStoredResponseTx(ctx, tx, idempotency.StoredResponseCompletion{
				TenantID: authorization.TenantID, Scope: cartReplaceScope, Key: command.IdempotencyKey,
				RequestHash: requestHash, AttemptID: begin.Record.RequestID,
				ResponseStatus: http.StatusOK, ResponseBody: responseBody,
			})
		default:
			return ErrCartUnavailable
		}
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrCartVersionConflict), errors.Is(err, ErrCartCatalogChanged), errors.Is(err, ErrCartStockChanged):
			return CartSnapshot{}, err
		default:
			return CartSnapshot{}, ErrCartUnavailable
		}
	}
	return result, committedOutcome
}

func presentCartSnapshot(snapshot CartSnapshot) CartSnapshot {
	snapshot.DisplaySubtotal = displayINR(snapshot.SubtotalPaise)
	for index := range snapshot.Lines {
		snapshot.Lines[index].DisplayUnitPrice = displayINR(snapshot.Lines[index].UnitPricePaise)
		snapshot.Lines[index].DisplayLineTotal = displayINR(snapshot.Lines[index].LineTotalPaise)
	}
	return snapshot
}

func displayINR(paise int64) string {
	return fmt.Sprintf("₹%d.%02d", paise/100, paise%100)
}

func validateAndCanonicalizeCartReplace(
	authorization CartAuthorization,
	command CartReplaceCommand,
) ([]CartLineRequest, error) {
	if err := validateCartAuthorization(authorization, cartReplaceCapability, command.RequestID); err != nil {
		return nil, err
	}
	if command.ExpectedVersion < 0 || len(command.Lines) > maxCartLines ||
		idempotency.ValidateKey(command.IdempotencyKey) != nil {
		return nil, ErrCartInvalidRequest
	}
	lines := append([]CartLineRequest(nil), command.Lines...)
	sort.Slice(lines, func(i, j int) bool { return lines[i].ListingID < lines[j].ListingID })
	for index := range lines {
		parsed, err := uuid.Parse(strings.TrimSpace(lines[index].ListingID))
		if err != nil || parsed == uuid.Nil || parsed.String() != lines[index].ListingID ||
			lines[index].Quantity < 1 || lines[index].Quantity > maxCartQuantityPerLine ||
			index > 0 && lines[index-1].ListingID == lines[index].ListingID {
			return nil, ErrCartInvalidRequest
		}
	}
	return lines, nil
}

func validateCartAuthorization(authorization CartAuthorization, capability, requestID string) error {
	for _, value := range []string{
		authorization.TenantID, authorization.ActorID, authorization.StoreID,
		authorization.OutletID, requestID,
	} {
		parsed, err := uuid.Parse(strings.TrimSpace(value))
		if err != nil || parsed == uuid.Nil || parsed.String() != value {
			return ErrCartInvalidRequest
		}
	}
	if authorization.ActorType != "customer" || authorization.Capability != capability {
		return ErrCartUnauthorized
	}
	return nil
}

func validCartSnapshot(snapshot CartSnapshot) bool {
	cartID, err := uuid.Parse(snapshot.CartID)
	if err != nil || cartID == uuid.Nil || cartID.String() != snapshot.CartID ||
		snapshot.Version < 1 || snapshot.State != "active" || snapshot.SubtotalPaise < 0 ||
		len(snapshot.Lines) > maxCartLines {
		return false
	}
	var subtotal int64
	for _, line := range snapshot.Lines {
		if line.Quantity < 1 || line.UnitPricePaise < 0 ||
			line.LineTotalPaise != line.UnitPricePaise*int64(line.Quantity) ||
			line.AvailableToSell < 0 || line.ListingVersion < 1 || line.StockVersion < 1 ||
			strings.TrimSpace(line.DisplayName) == "" || strings.TrimSpace(line.ImageUploadID) == "" {
			return false
		}
		subtotal += line.LineTotalPaise
	}
	return subtotal == snapshot.SubtotalPaise
}

func (service *CartService) writeAudit(
	ctx context.Context,
	tx db.Tx,
	authorization CartAuthorization,
	command CartReplaceCommand,
	targetID string,
	decision string,
	outcome string,
) error {
	return audit.RequiredWriteTx(ctx, service.auditWriter, tx, audit.Entry{
		TenantID: authorization.TenantID, RequestID: command.RequestID,
		ActorType: authorization.ActorType, ActorID: authorization.ActorID,
		Capability: authorization.Capability, Action: "customer.cart.replace",
		TargetType: "customer_cart", TargetID: targetID, Decision: decision, Reason: outcome,
		IdempotencyScope: cartReplaceScope,
		IdempotencyKey:   audit.SafeIdempotencyReference(command.IdempotencyKey),
		SafeNew:          map[string]any{"outcome": outcome, "line_count": len(command.Lines)},
		RetentionClass:   audit.RetentionClassOperationalAudit,
		CreatedAt:        time.Now().UTC(), OperationID: cartReplaceOperationID,
		HighRiskAbortable: true,
	})
}
