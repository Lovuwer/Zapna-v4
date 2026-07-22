package storepayments

import (
	"context"
	"regexp"

	"github.com/google/uuid"
)

type ProviderResultKind string

const (
	VerifiedResult    ProviderResultKind = "verified"
	DefinitiveFailure ProviderResultKind = "definitive_failure"
	AmbiguousOutcome  ProviderResultKind = "ambiguous"
)

type RazorpayOperation string

const (
	RazorpayOperationCreateOrder        RazorpayOperation = "create_order"
	RazorpayOperationFindOrders         RazorpayOperation = "find_orders_by_receipt"
	RazorpayOperationFetchOrderPayments RazorpayOperation = "fetch_order_payments"
	RazorpayOperationFetchPayment       RazorpayOperation = "fetch_payment"
	RazorpayOperationCreateRefund       RazorpayOperation = "create_refund"
	RazorpayOperationFetchRefund        RazorpayOperation = "fetch_refund"
)

type ProviderSafeCode string

const (
	ProviderCodeInvalidRequest    ProviderSafeCode = "provider.invalid_request"
	ProviderCodeRejected          ProviderSafeCode = "provider.rejected"
	ProviderCodeRateLimited       ProviderSafeCode = "provider.rate_limited"
	ProviderCodeHTTP5xx           ProviderSafeCode = "provider.http_5xx"
	ProviderCodeTransport         ProviderSafeCode = "provider.transport"
	ProviderCodeMalformedResponse ProviderSafeCode = "provider.malformed_response"
	ProviderCodeResponseTooLarge  ProviderSafeCode = "provider.response_too_large"
	ProviderCodeFactMismatch      ProviderSafeCode = "provider.fact_mismatch"
	ProviderCodeNotFound          ProviderSafeCode = "provider.not_found"
	ProviderCodePending           ProviderSafeCode = "provider.pending"
	ProviderCodeVerifiedFailed    ProviderSafeCode = "provider.verified_failed"
)

type ProviderResult[T any] struct {
	Kind        ProviderResultKind
	Operation   RazorpayOperation
	RequestID   string
	StatusClass string
	SafeCode    ProviderSafeCode
	Value       T
}

type RazorpayCredentials struct {
	ProviderAccountRef string
	KeyID              string
	KeySecret          []byte
}

func (credentials RazorpayCredentials) valid() bool {
	return safeRefPattern.MatchString(credentials.ProviderAccountRef) &&
		keyIDPattern.MatchString(credentials.KeyID) &&
		len(credentials.KeySecret) > 0 &&
		len(credentials.KeySecret) <= 4096
}

type RazorpayOrderStatus string

const (
	RazorpayOrderCreated   RazorpayOrderStatus = "created"
	RazorpayOrderAttempted RazorpayOrderStatus = "attempted"
	RazorpayOrderPaid      RazorpayOrderStatus = "paid"
)

func (status RazorpayOrderStatus) valid() bool {
	switch status {
	case RazorpayOrderCreated, RazorpayOrderAttempted, RazorpayOrderPaid:
		return true
	default:
		return false
	}
}

type RazorpayPaymentStatus string

const (
	RazorpayPaymentCreated    RazorpayPaymentStatus = "created"
	RazorpayPaymentAuthorized RazorpayPaymentStatus = "authorized"
	RazorpayPaymentCaptured   RazorpayPaymentStatus = "captured"
	RazorpayPaymentRefunded   RazorpayPaymentStatus = "refunded"
	RazorpayPaymentFailed     RazorpayPaymentStatus = "failed"
)

func (status RazorpayPaymentStatus) valid() bool {
	switch status {
	case RazorpayPaymentCreated, RazorpayPaymentAuthorized, RazorpayPaymentCaptured,
		RazorpayPaymentRefunded, RazorpayPaymentFailed:
		return true
	default:
		return false
	}
}

type RazorpayRefundStatus string

const (
	RazorpayRefundPending   RazorpayRefundStatus = "pending"
	RazorpayRefundProcessed RazorpayRefundStatus = "processed"
	RazorpayRefundFailed    RazorpayRefundStatus = "failed"
)

func (status RazorpayRefundStatus) valid() bool {
	switch status {
	case RazorpayRefundPending, RazorpayRefundProcessed, RazorpayRefundFailed:
		return true
	default:
		return false
	}
}

type RazorpayOrder struct {
	ID                 string
	ProviderAccountRef string
	AmountPaise        int64
	AmountPaidPaise    int64
	AmountDuePaise     int64
	Currency           string
	Receipt            string
	Status             RazorpayOrderStatus
}

type RazorpayPayment struct {
	ID                 string
	ProviderAccountRef string
	OrderID            string
	AmountPaise        int64
	Currency           string
	Status             RazorpayPaymentStatus
	Captured           bool
}

type RazorpayRefund struct {
	ID                 string
	ProviderAccountRef string
	PaymentID          string
	AmountPaise        int64
	Currency           string
	Status             RazorpayRefundStatus
}

type RazorpayCreateOrderRequest struct {
	Credentials RazorpayCredentials
	RequestID   string
	AmountPaise int64
	Currency    string
	Receipt     string
}

func (request RazorpayCreateOrderRequest) valid() bool {
	return requestBaseValid(request.Credentials, request.RequestID) &&
		request.AmountPaise > 0 &&
		request.Currency == CurrencyINR &&
		receiptPattern.MatchString(request.Receipt)
}

type RazorpayFindOrdersRequest struct {
	Credentials         RazorpayCredentials
	RequestID           string
	Receipt             string
	ExpectedAmountPaise int64
	Currency            string
}

func (request RazorpayFindOrdersRequest) valid() bool {
	return requestBaseValid(request.Credentials, request.RequestID) &&
		receiptPattern.MatchString(request.Receipt) &&
		request.ExpectedAmountPaise > 0 &&
		request.Currency == CurrencyINR
}

type RazorpayFetchOrderPaymentsRequest struct {
	Credentials         RazorpayCredentials
	RequestID           string
	OrderID             string
	ExpectedAmountPaise int64
	Currency            string
}

func (request RazorpayFetchOrderPaymentsRequest) valid() bool {
	return requestBaseValid(request.Credentials, request.RequestID) &&
		safeRefPattern.MatchString(request.OrderID) &&
		request.ExpectedAmountPaise > 0 &&
		request.Currency == CurrencyINR
}

type RazorpayFetchPaymentRequest struct {
	Credentials         RazorpayCredentials
	RequestID           string
	PaymentID           string
	ExpectedOrderID     string
	ExpectedAmountPaise int64
	Currency            string
}

func (request RazorpayFetchPaymentRequest) valid() bool {
	return requestBaseValid(request.Credentials, request.RequestID) &&
		safeRefPattern.MatchString(request.PaymentID) &&
		safeRefPattern.MatchString(request.ExpectedOrderID) &&
		request.ExpectedAmountPaise > 0 &&
		request.Currency == CurrencyINR
}

type RazorpayCreateRefundRequest struct {
	Credentials    RazorpayCredentials
	RequestID      string
	PaymentID      string
	AmountPaise    int64
	Currency       string
	IdempotencyKey string
}

func (request RazorpayCreateRefundRequest) valid() bool {
	return requestBaseValid(request.Credentials, request.RequestID) &&
		safeRefPattern.MatchString(request.PaymentID) &&
		request.AmountPaise > 0 &&
		request.Currency == CurrencyINR &&
		refundIdempotencyPattern.MatchString(request.IdempotencyKey)
}

type RazorpayFetchRefundRequest struct {
	Credentials         RazorpayCredentials
	RequestID           string
	RefundID            string
	ExpectedPaymentID   string
	ExpectedAmountPaise int64
	Currency            string
}

func (request RazorpayFetchRefundRequest) valid() bool {
	return requestBaseValid(request.Credentials, request.RequestID) &&
		safeRefPattern.MatchString(request.RefundID) &&
		safeRefPattern.MatchString(request.ExpectedPaymentID) &&
		request.ExpectedAmountPaise > 0 &&
		request.Currency == CurrencyINR
}

type RazorpayClient interface {
	CreateOrder(context.Context, RazorpayCreateOrderRequest) ProviderResult[RazorpayOrder]
	FindOrdersByReceipt(context.Context, RazorpayFindOrdersRequest) ProviderResult[[]RazorpayOrder]
	FetchOrderPayments(context.Context, RazorpayFetchOrderPaymentsRequest) ProviderResult[[]RazorpayPayment]
	FetchPayment(context.Context, RazorpayFetchPaymentRequest) ProviderResult[RazorpayPayment]
	CreateRefund(context.Context, RazorpayCreateRefundRequest) ProviderResult[RazorpayRefund]
	FetchRefund(context.Context, RazorpayFetchRefundRequest) ProviderResult[RazorpayRefund]
}

var (
	refundIdempotencyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{10,128}$`)
	providerCurrencyPattern  = regexp.MustCompile(`^[A-Z]{3}$`)
)

func requestBaseValid(credentials RazorpayCredentials, requestID string) bool {
	_, requestIDError := uuid.Parse(requestID)
	return credentials.valid() &&
		requestIDError == nil
}

func safeRequestID(value string) string {
	parsed, err := uuid.Parse(value)
	if err != nil {
		return ""
	}
	return parsed.String()
}
