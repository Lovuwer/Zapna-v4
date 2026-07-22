package orderroot

import (
	"bytes"
	"context"
	"time"

	"github.com/zapna/core/internal/orderlifecycle"
)

type Interface interface {
	GetCart(context.Context, GetCartQuery) (Cart, error)
	SetCartLine(context.Context, SetCartLineCommand) (CartMutationResult, error)
	ReconcileCart(context.Context, ReconcileCartCommand) (CartMutationResult, error)
	PreviewCheckout(context.Context, PreviewCheckoutCommand) (QuoteMutationResult, error)
	PaymentMethods(context.Context, PaymentMethodsQuery) (PaymentMethods, error)
	AdmitOrder(context.Context, AdmitOrderCommand) (AdmitOrderResult, error)
	GetOrder(context.Context, GetOrderQuery) (Order, error)
	ListOrders(context.Context, ListOrdersQuery) (OrderPage, error)
	CancelOrder(context.Context, CancelOrderCommand) (OrderMutationResult, error)
	Reorder(context.Context, ReorderCommand) (CartMutationResult, error)
	ApplyPaymentFact(context.Context, ApplyPaymentFactCommand) (OrderMutationResult, error)
	ApplyFulfilmentFact(context.Context, ApplyFulfilmentFactCommand) (OrderMutationResult, error)
	ExpireAwaitingPayment(context.Context, ExpireAwaitingPaymentCommand) (ExpiryBatchResult, error)
	DispatchOutbox(context.Context, DispatchOutboxCommand) (OutboxBatchResult, error)
}

type SealedResponse struct {
	StatusCode int
	body       []byte
}

func (response SealedResponse) Body() []byte {
	return bytes.Clone(response.body)
}

type CartMutationResult struct {
	Cart           Cart
	SealedResponse SealedResponse
}

type QuoteMutationResult struct {
	Quote          CheckoutQuote
	SealedResponse SealedResponse
}

type OrderMutationResult struct {
	Order          Order
	SealedResponse SealedResponse
}

type AdmitOrderResult struct {
	Order            *Order
	ReplacementQuote *CheckoutQuote
	SealedResponse   SealedResponse
}

type Scope struct {
	TenantID      string
	StoreID       string
	OutletID      string
	ActorID       string
	ActorIDDigest string
	ActorType     string
	RequestID     string
}

type CustomerScope struct {
	Scope
	CustomerID string
}

type GetCartQuery struct {
	CustomerScope
}

type SetCartLineCommand struct {
	CustomerScope
	ListingID            string
	Quantity             string
	ExpectedCartRevision uint64
}

type ReconcileCartCommand struct {
	CustomerScope
	ExpectedCartRevision uint64
}

type PreviewCheckoutCommand struct {
	CustomerScope
	ExpectedCartRevision   uint64
	CustomerContextVersion uint64
	SlotVersion            uint64
	FulfilmentMode         string
	SlotID                 string
}

type PaymentMethodsQuery struct {
	CustomerScope
	QuoteID string
}

type AdmitOrderCommand struct {
	CustomerScope
	QuoteID                string
	SlotID                 string
	PaymentMode            string
	ExpectedQuoteVersion   uint64
	CustomerContextVersion uint64
	SlotVersion            uint64
	ServiceabilityVersion  *uint64
}

type GetOrderQuery struct {
	CustomerScope
	OrderID  string
	Operator bool
	Service  bool
}

type ListOrdersQuery struct {
	CustomerScope
	Operator bool
	Limit    int
	Cursor   string
}

type CancelOrderCommand struct {
	CustomerScope
	OrderID              string
	ExpectedOrderVersion uint64
}

type ReorderCommand struct {
	CustomerScope
	OrderID              string
	ExpectedCartRevision uint64
}

type ApplyPaymentFactCommand struct {
	Scope
	OrderID string
	Fact    orderlifecycle.PaymentCommand
}

type ApplyFulfilmentFactCommand struct {
	Scope
	OrderID    string
	Picking    *orderlifecycle.PickingCommand
	Fulfilment *orderlifecycle.FulfilmentCommand
}

type ExpireAwaitingPaymentCommand struct {
	Scope
	Before time.Time
	Limit  int
	Cursor string
}

type DispatchOutboxCommand struct {
	Scope
	Now           time.Time
	Limit         int
	ClaimOwner    string
	ClaimDuration time.Duration
}

type OrderPage struct {
	Orders     []Order
	NextCursor string
}

type ExpiryBatchResult struct {
	Examined    int
	Expired     int
	NextCursor  string
	OldestDueAt *time.Time
}

type OutboxFactLag struct {
	FactType            string
	OldestUnpublishedAt time.Time
}

type OutboxBatchResult struct {
	Claimed   int
	Published int
	Retried   int
	Lag       []OutboxFactLag
}
