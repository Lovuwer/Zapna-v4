package storepayments

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const RazorpayMaxResponseBodyBytes = 256 * 1024

type RazorpayHTTPClient struct {
	baseURL *url.URL
	client  *http.Client
}

func NewRazorpayHTTPClient(baseURL string, client *http.Client) (*RazorpayHTTPClient, error) {
	parsed, err := url.Parse(baseURL)
	if err != nil ||
		parsed.Scheme != "https" ||
		parsed.Host == "" ||
		parsed.User != nil ||
		(parsed.Path != "" && parsed.Path != "/") ||
		parsed.RawQuery != "" ||
		parsed.Fragment != "" {
		return nil, ErrInvariantViolation
	}
	if client == nil {
		client = http.DefaultClient
	}
	cloned := *client
	cloned.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	parsed.Path = ""
	return &RazorpayHTTPClient{baseURL: parsed, client: &cloned}, nil
}

func (client *RazorpayHTTPClient) CreateOrder(
	ctx context.Context,
	request RazorpayCreateOrderRequest,
) ProviderResult[RazorpayOrder] {
	const operation = RazorpayOperationCreateOrder
	if client == nil || !request.valid() {
		return localFailure[RazorpayOrder](operation, request.RequestID)
	}
	notes, err := RazorpayOrderNotes(request.Receipt)
	if err != nil {
		return localFailure[RazorpayOrder](operation, request.RequestID)
	}
	response := client.execute(ctx, operation, request.RequestID, request.Credentials, http.MethodPost, "/v1/orders", nil, struct {
		Amount         int64             `json:"amount"`
		Currency       string            `json:"currency"`
		Receipt        string            `json:"receipt"`
		PartialPayment bool              `json:"partial_payment"`
		Notes          map[string]string `json:"notes"`
	}{
		Amount: request.AmountPaise, Currency: request.Currency, Receipt: request.Receipt,
		PartialPayment: false, Notes: notes,
	}, "")
	if response.failed() {
		kind := AmbiguousOutcome
		if response.statusCode >= http.StatusBadRequest && response.statusCode < http.StatusNotFound &&
			documentedDefinitiveRejection(response.body) {
			kind = DefinitiveFailure
		}
		return providerResult(response, kind, operation, request.RequestID, RazorpayOrder{})
	}
	order, ok := decodeOrder(response.body, request.Credentials.ProviderAccountRef)
	if !ok {
		return providerResult(response, AmbiguousOutcome, operation, request.RequestID, RazorpayOrder{}, ProviderCodeMalformedResponse)
	}
	if order.AmountPaise != request.AmountPaise ||
		order.AmountPaidPaise != 0 ||
		order.AmountDuePaise != request.AmountPaise ||
		order.Currency != request.Currency ||
		order.Receipt != request.Receipt ||
		order.Status != RazorpayOrderCreated {
		return providerResult(response, AmbiguousOutcome, operation, request.RequestID, RazorpayOrder{}, ProviderCodeFactMismatch)
	}
	return providerResult(response, VerifiedResult, operation, request.RequestID, order)
}

func (client *RazorpayHTTPClient) FindOrdersByReceipt(
	ctx context.Context,
	request RazorpayFindOrdersRequest,
) ProviderResult[[]RazorpayOrder] {
	const operation = RazorpayOperationFindOrders
	if client == nil || !request.valid() {
		return localFailure[[]RazorpayOrder](operation, request.RequestID)
	}
	query := url.Values{"receipt": []string{request.Receipt}}
	response := client.execute(ctx, operation, request.RequestID, request.Credentials, http.MethodGet, "/v1/orders", query, nil, "")
	if response.failed() {
		return providerResult(response, AmbiguousOutcome, operation, request.RequestID, []RazorpayOrder{})
	}
	orders, ok := decodeOrderCollection(response.body, request.Credentials.ProviderAccountRef)
	if !ok {
		return providerResult(response, AmbiguousOutcome, operation, request.RequestID, []RazorpayOrder{}, ProviderCodeMalformedResponse)
	}
	for _, order := range orders {
		if order.Receipt != request.Receipt ||
			order.AmountPaise != request.ExpectedAmountPaise ||
			order.Currency != request.Currency {
			return providerResult(response, AmbiguousOutcome, operation, request.RequestID, orders, ProviderCodeFactMismatch)
		}
	}
	switch len(orders) {
	case 0:
		return providerResult(response, AmbiguousOutcome, operation, request.RequestID, orders, ProviderCodeNotFound)
	case 1:
		return providerResult(response, VerifiedResult, operation, request.RequestID, orders)
	default:
		return providerResult(response, AmbiguousOutcome, operation, request.RequestID, orders, ProviderCodeFactMismatch)
	}
}

func (client *RazorpayHTTPClient) FetchOrderPayments(
	ctx context.Context,
	request RazorpayFetchOrderPaymentsRequest,
) ProviderResult[[]RazorpayPayment] {
	const operation = RazorpayOperationFetchOrderPayments
	if client == nil || !request.valid() {
		return localFailure[[]RazorpayPayment](operation, request.RequestID)
	}
	path := "/v1/orders/" + url.PathEscape(request.OrderID) + "/payments"
	response := client.execute(ctx, operation, request.RequestID, request.Credentials, http.MethodGet, path, nil, nil, "")
	if response.failed() {
		return providerResult(response, AmbiguousOutcome, operation, request.RequestID, []RazorpayPayment{})
	}
	payments, ok := decodePaymentCollection(response.body, request.Credentials.ProviderAccountRef)
	if !ok {
		return providerResult(response, AmbiguousOutcome, operation, request.RequestID, []RazorpayPayment{}, ProviderCodeMalformedResponse)
	}
	failed := 0
	captured := false
	for _, payment := range payments {
		if payment.OrderID != request.OrderID ||
			payment.AmountPaise != request.ExpectedAmountPaise ||
			payment.Currency != request.Currency {
			return providerResult(response, AmbiguousOutcome, operation, request.RequestID, payments, ProviderCodeFactMismatch)
		}
		if payment.Status == RazorpayPaymentCaptured && payment.Captured {
			captured = true
		}
		if payment.Status == RazorpayPaymentFailed && !payment.Captured {
			failed++
		}
	}
	if captured {
		return providerResult(response, VerifiedResult, operation, request.RequestID, payments)
	}
	if len(payments) > 0 && failed == len(payments) {
		return providerResult(response, DefinitiveFailure, operation, request.RequestID, payments, ProviderCodeVerifiedFailed)
	}
	return providerResult(response, AmbiguousOutcome, operation, request.RequestID, payments, ProviderCodePending)
}

func (client *RazorpayHTTPClient) FetchPayment(
	ctx context.Context,
	request RazorpayFetchPaymentRequest,
) ProviderResult[RazorpayPayment] {
	const operation = RazorpayOperationFetchPayment
	if client == nil || !request.valid() {
		return localFailure[RazorpayPayment](operation, request.RequestID)
	}
	path := "/v1/payments/" + url.PathEscape(request.PaymentID)
	response := client.execute(ctx, operation, request.RequestID, request.Credentials, http.MethodGet, path, nil, nil, "")
	if response.failed() {
		return providerResult(response, AmbiguousOutcome, operation, request.RequestID, RazorpayPayment{})
	}
	payment, ok := decodePayment(response.body, request.Credentials.ProviderAccountRef)
	if !ok {
		return providerResult(response, AmbiguousOutcome, operation, request.RequestID, RazorpayPayment{}, ProviderCodeMalformedResponse)
	}
	if payment.ID != request.PaymentID ||
		payment.OrderID != request.ExpectedOrderID ||
		payment.AmountPaise != request.ExpectedAmountPaise ||
		payment.Currency != request.Currency {
		return providerResult(response, AmbiguousOutcome, operation, request.RequestID, payment, ProviderCodeFactMismatch)
	}
	switch {
	case payment.Status == RazorpayPaymentCaptured && payment.Captured:
		return providerResult(response, VerifiedResult, operation, request.RequestID, payment)
	case payment.Status == RazorpayPaymentFailed && !payment.Captured:
		return providerResult(response, DefinitiveFailure, operation, request.RequestID, payment, ProviderCodeVerifiedFailed)
	default:
		return providerResult(response, AmbiguousOutcome, operation, request.RequestID, payment, ProviderCodePending)
	}
}

func (client *RazorpayHTTPClient) CreateRefund(
	ctx context.Context,
	request RazorpayCreateRefundRequest,
) ProviderResult[RazorpayRefund] {
	const operation = RazorpayOperationCreateRefund
	if client == nil || !request.valid() {
		return localFailure[RazorpayRefund](operation, request.RequestID)
	}
	path := "/v1/payments/" + url.PathEscape(request.PaymentID) + "/refund"
	response := client.execute(ctx, operation, request.RequestID, request.Credentials, http.MethodPost, path, nil, struct {
		Amount int64  `json:"amount"`
		Speed  string `json:"speed"`
	}{Amount: request.AmountPaise, Speed: "normal"}, request.IdempotencyKey)
	if response.failed() {
		return providerResult(response, AmbiguousOutcome, operation, request.RequestID, RazorpayRefund{})
	}
	refund, ok := decodeRefund(response.body, request.Credentials.ProviderAccountRef)
	if !ok {
		return providerResult(response, AmbiguousOutcome, operation, request.RequestID, RazorpayRefund{}, ProviderCodeMalformedResponse)
	}
	return classifyRefund(response, operation, request.RequestID, refund, request.PaymentID, request.AmountPaise, request.Currency)
}

func (client *RazorpayHTTPClient) FetchRefund(
	ctx context.Context,
	request RazorpayFetchRefundRequest,
) ProviderResult[RazorpayRefund] {
	const operation = RazorpayOperationFetchRefund
	if client == nil || !request.valid() {
		return localFailure[RazorpayRefund](operation, request.RequestID)
	}
	path := "/v1/refunds/" + url.PathEscape(request.RefundID)
	response := client.execute(ctx, operation, request.RequestID, request.Credentials, http.MethodGet, path, nil, nil, "")
	if response.failed() {
		return providerResult(response, AmbiguousOutcome, operation, request.RequestID, RazorpayRefund{})
	}
	refund, ok := decodeRefund(response.body, request.Credentials.ProviderAccountRef)
	if !ok {
		return providerResult(response, AmbiguousOutcome, operation, request.RequestID, RazorpayRefund{}, ProviderCodeMalformedResponse)
	}
	if refund.ID != request.RefundID {
		return providerResult(response, AmbiguousOutcome, operation, request.RequestID, refund, ProviderCodeFactMismatch)
	}
	return classifyRefund(
		response, operation, request.RequestID, refund,
		request.ExpectedPaymentID, request.ExpectedAmountPaise, request.Currency,
	)
}

type razorpayHTTPResponse struct {
	statusCode  int
	statusClass string
	body        []byte
	safeCode    ProviderSafeCode
}

func (response razorpayHTTPResponse) failed() bool {
	return response.safeCode != "" || response.statusCode < 200 || response.statusCode >= 300
}

func providerResult[T any](
	response razorpayHTTPResponse,
	kind ProviderResultKind,
	operation RazorpayOperation,
	requestID string,
	value T,
	override ...ProviderSafeCode,
) ProviderResult[T] {
	if response.statusClass == "local" {
		kind = DefinitiveFailure
	}
	code := response.safeCode
	if len(override) > 0 {
		code = override[0]
	}
	return ProviderResult[T]{
		Kind: kind, Operation: operation, RequestID: safeRequestID(requestID),
		StatusClass: response.statusClass, SafeCode: code, Value: value,
	}
}

func localFailure[T any](operation RazorpayOperation, requestID string) ProviderResult[T] {
	return ProviderResult[T]{
		Kind: DefinitiveFailure, Operation: operation, RequestID: safeRequestID(requestID),
		StatusClass: "local", SafeCode: ProviderCodeInvalidRequest,
	}
}

func (client *RazorpayHTTPClient) execute(
	ctx context.Context,
	_ RazorpayOperation,
	_ string,
	credentials RazorpayCredentials,
	method string,
	path string,
	query url.Values,
	body any,
	refundIdempotency string,
) razorpayHTTPResponse {
	if ctx == nil {
		return razorpayHTTPResponse{statusClass: "local", safeCode: ProviderCodeInvalidRequest}
	}
	deadline, ok := ctx.Deadline()
	if !ok || !deadline.After(time.Now()) {
		return razorpayHTTPResponse{statusClass: "local", safeCode: ProviderCodeInvalidRequest}
	}
	endpoint := *client.baseURL
	endpoint.Path = path
	if query != nil {
		endpoint.RawQuery = query.Encode()
	}
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return razorpayHTTPResponse{statusClass: "local", safeCode: ProviderCodeInvalidRequest}
		}
		reader = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint.String(), reader)
	if err != nil {
		return razorpayHTTPResponse{statusClass: "local", safeCode: ProviderCodeInvalidRequest}
	}
	request.Header.Set("Accept", "application/json")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if refundIdempotency != "" {
		request.Header.Set("X-Refund-Idempotency", refundIdempotency)
	}
	request.SetBasicAuth(credentials.KeyID, string(credentials.KeySecret))
	response, err := client.client.Do(request)
	request.Header.Del("Authorization")
	if err != nil {
		if response != nil && response.Body != nil {
			_ = response.Body.Close()
		}
		return razorpayHTTPResponse{statusClass: "transport", safeCode: ProviderCodeTransport}
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(response.Body, RazorpayMaxResponseBodyBytes+1))
	if err != nil {
		return razorpayHTTPResponse{
			statusCode: response.StatusCode, statusClass: statusClass(response.StatusCode),
			safeCode: ProviderCodeTransport,
		}
	}
	if len(raw) > RazorpayMaxResponseBodyBytes {
		return razorpayHTTPResponse{
			statusCode: response.StatusCode, statusClass: statusClass(response.StatusCode),
			safeCode: ProviderCodeResponseTooLarge,
		}
	}
	result := razorpayHTTPResponse{
		statusCode:  response.StatusCode,
		statusClass: statusClass(response.StatusCode),
		body:        raw,
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		result.safeCode = safeHTTPFailureCode(response.StatusCode)
	}
	return result
}

type razorpayOrderJSON struct {
	ID         string              `json:"id"`
	Entity     string              `json:"entity"`
	Amount     int64               `json:"amount"`
	AmountPaid int64               `json:"amount_paid"`
	AmountDue  int64               `json:"amount_due"`
	Currency   string              `json:"currency"`
	Receipt    string              `json:"receipt"`
	Status     RazorpayOrderStatus `json:"status"`
}

type razorpayPaymentJSON struct {
	ID       string                `json:"id"`
	Entity   string                `json:"entity"`
	OrderID  string                `json:"order_id"`
	Amount   int64                 `json:"amount"`
	Currency string                `json:"currency"`
	Status   RazorpayPaymentStatus `json:"status"`
	Captured bool                  `json:"captured"`
}

type razorpayRefundJSON struct {
	ID        string               `json:"id"`
	Entity    string               `json:"entity"`
	PaymentID string               `json:"payment_id"`
	Amount    int64                `json:"amount"`
	Currency  string               `json:"currency"`
	Status    RazorpayRefundStatus `json:"status"`
}

type razorpayCollectionJSON[T any] struct {
	Entity string `json:"entity"`
	Count  int    `json:"count"`
	Items  []T    `json:"items"`
}

func decodeOrder(raw []byte, accountRef string) (RazorpayOrder, bool) {
	var provider razorpayOrderJSON
	if !decodeExactJSON(raw, &provider) ||
		provider.Entity != "order" ||
		!safeRefPattern.MatchString(provider.ID) ||
		provider.Amount <= 0 ||
		provider.AmountPaid < 0 ||
		provider.AmountDue < 0 ||
		provider.AmountPaid > provider.Amount ||
		provider.AmountDue > provider.Amount ||
		provider.AmountPaid+provider.AmountDue != provider.Amount ||
		!providerCurrencyPattern.MatchString(provider.Currency) ||
		!receiptPattern.MatchString(provider.Receipt) ||
		!provider.Status.valid() {
		return RazorpayOrder{}, false
	}
	return RazorpayOrder{
		ID: provider.ID, ProviderAccountRef: accountRef,
		AmountPaise: provider.Amount, AmountPaidPaise: provider.AmountPaid,
		AmountDuePaise: provider.AmountDue, Currency: provider.Currency,
		Receipt: provider.Receipt, Status: provider.Status,
	}, true
}

func decodeOrderCollection(raw []byte, accountRef string) ([]RazorpayOrder, bool) {
	var collection razorpayCollectionJSON[razorpayOrderJSON]
	if !decodeExactJSON(raw, &collection) ||
		collection.Entity != "collection" ||
		collection.Count != len(collection.Items) ||
		collection.Count < 0 {
		return nil, false
	}
	orders := make([]RazorpayOrder, 0, len(collection.Items))
	for _, item := range collection.Items {
		encoded, err := json.Marshal(item)
		if err != nil {
			return nil, false
		}
		order, ok := decodeOrder(encoded, accountRef)
		if !ok {
			return nil, false
		}
		orders = append(orders, order)
	}
	return orders, true
}

func decodePayment(raw []byte, accountRef string) (RazorpayPayment, bool) {
	var provider razorpayPaymentJSON
	if !decodeExactJSON(raw, &provider) ||
		provider.Entity != "payment" ||
		!safeRefPattern.MatchString(provider.ID) ||
		!safeRefPattern.MatchString(provider.OrderID) ||
		provider.Amount <= 0 ||
		!providerCurrencyPattern.MatchString(provider.Currency) ||
		!provider.Status.valid() ||
		(provider.Status == RazorpayPaymentCaptured || provider.Status == RazorpayPaymentRefunded) != provider.Captured {
		return RazorpayPayment{}, false
	}
	return RazorpayPayment{
		ID: provider.ID, ProviderAccountRef: accountRef, OrderID: provider.OrderID,
		AmountPaise: provider.Amount, Currency: provider.Currency,
		Status: provider.Status, Captured: provider.Captured,
	}, true
}

func decodePaymentCollection(raw []byte, accountRef string) ([]RazorpayPayment, bool) {
	var collection razorpayCollectionJSON[razorpayPaymentJSON]
	if !decodeExactJSON(raw, &collection) ||
		collection.Entity != "collection" ||
		collection.Count != len(collection.Items) ||
		collection.Count < 0 {
		return nil, false
	}
	payments := make([]RazorpayPayment, 0, len(collection.Items))
	for _, item := range collection.Items {
		encoded, err := json.Marshal(item)
		if err != nil {
			return nil, false
		}
		payment, ok := decodePayment(encoded, accountRef)
		if !ok {
			return nil, false
		}
		payments = append(payments, payment)
	}
	return payments, true
}

func decodeRefund(raw []byte, accountRef string) (RazorpayRefund, bool) {
	var provider razorpayRefundJSON
	if !decodeExactJSON(raw, &provider) ||
		provider.Entity != "refund" ||
		!safeRefPattern.MatchString(provider.ID) ||
		!safeRefPattern.MatchString(provider.PaymentID) ||
		provider.Amount <= 0 ||
		!providerCurrencyPattern.MatchString(provider.Currency) ||
		!provider.Status.valid() {
		return RazorpayRefund{}, false
	}
	return RazorpayRefund{
		ID: provider.ID, ProviderAccountRef: accountRef, PaymentID: provider.PaymentID,
		AmountPaise: provider.Amount, Currency: provider.Currency, Status: provider.Status,
	}, true
}

func classifyRefund(
	response razorpayHTTPResponse,
	operation RazorpayOperation,
	requestID string,
	refund RazorpayRefund,
	expectedPaymentID string,
	expectedAmountPaise int64,
	currency string,
) ProviderResult[RazorpayRefund] {
	if refund.PaymentID != expectedPaymentID ||
		refund.AmountPaise != expectedAmountPaise ||
		refund.Currency != currency {
		return providerResult(response, AmbiguousOutcome, operation, requestID, refund, ProviderCodeFactMismatch)
	}
	switch refund.Status {
	case RazorpayRefundProcessed:
		return providerResult(response, VerifiedResult, operation, requestID, refund)
	case RazorpayRefundFailed:
		return providerResult(response, DefinitiveFailure, operation, requestID, refund, ProviderCodeVerifiedFailed)
	default:
		return providerResult(response, AmbiguousOutcome, operation, requestID, refund, ProviderCodePending)
	}
}

func decodeExactJSON(raw []byte, target any) bool {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if err := decoder.Decode(target); err != nil {
		return false
	}
	var trailing any
	return decoder.Decode(&trailing) == io.EOF
}

func documentedDefinitiveRejection(raw []byte) bool {
	var envelope struct {
		Error struct {
			Code   string `json:"code"`
			Reason string `json:"reason"`
			Field  string `json:"field"`
		} `json:"error"`
	}
	if !decodeExactJSON(raw, &envelope) || envelope.Error.Code != "BAD_REQUEST_ERROR" {
		return false
	}
	switch envelope.Error.Reason {
	case "input_validation_failed", "authentication_failed", "payment_method_not_enabled":
	default:
		return false
	}
	switch envelope.Error.Field {
	case "", "amount", "currency", "receipt":
		return true
	default:
		return false
	}
}

func safeHTTPFailureCode(status int) ProviderSafeCode {
	switch {
	case status >= 300 && status < 400:
		return ProviderCodeTransport
	case status == http.StatusNotFound:
		return ProviderCodeNotFound
	case status == http.StatusRequestTimeout:
		return ProviderCodeTransport
	case status == http.StatusTooManyRequests:
		return ProviderCodeRateLimited
	case status >= 500:
		return ProviderCodeHTTP5xx
	default:
		return ProviderCodeRejected
	}
}

func statusClass(status int) string {
	switch {
	case status >= 200 && status < 300:
		return "2xx"
	case status >= 300 && status < 400:
		return "3xx"
	case status >= 400 && status < 500:
		return "4xx"
	case status >= 500:
		return "5xx"
	default:
		return strings.TrimSpace(http.StatusText(status))
	}
}

var _ RazorpayClient = (*RazorpayHTTPClient)(nil)
