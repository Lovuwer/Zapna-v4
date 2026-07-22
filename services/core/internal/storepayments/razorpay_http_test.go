package storepayments

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const (
	testRequestID  = "50000000-0000-0000-0000-000000000005"
	testReceipt    = "zpn_0123456789abcdef0123456789abcdef"
	testOrderID    = "order_safe_created"
	testPaymentID  = "pay_safe_captured"
	testRefundID   = "rfnd_safe_processed"
	testAccountRef = "acct_test_store"
)

func TestRazorpayHTTPCreateOrderExactRequest(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		calls.Add(1)
		if request.Method != http.MethodPost || request.URL.Path != "/v1/orders" || request.URL.RawQuery != "" {
			t.Errorf("unexpected endpoint %s %s", request.Method, request.URL.String())
		}
		username, password, ok := request.BasicAuth()
		if !ok || username != "rzp_test_publickey" || password != "test-secret" {
			t.Error("missing or incorrect Basic Auth")
		}
		if request.Header.Get("Content-Type") != "application/json" {
			t.Errorf("unexpected content type %q", request.Header.Get("Content-Type"))
		}
		var body struct {
			Amount         int64             `json:"amount"`
			Currency       string            `json:"currency"`
			Receipt        string            `json:"receipt"`
			PartialPayment bool              `json:"partial_payment"`
			Notes          map[string]string `json:"notes"`
		}
		decodeTestRequest(t, request, &body)
		want := struct {
			Amount         int64             `json:"amount"`
			Currency       string            `json:"currency"`
			Receipt        string            `json:"receipt"`
			PartialPayment bool              `json:"partial_payment"`
			Notes          map[string]string `json:"notes"`
		}{
			Amount: 12500, Currency: CurrencyINR, Receipt: testReceipt,
			PartialPayment: false, Notes: map[string]string{"zapna_ref": testReceipt},
		}
		if !reflect.DeepEqual(body, want) {
			t.Errorf("create body mismatch: got %#v want %#v", body, want)
		}
		writeFixture(t, response, http.StatusOK, "order-created.json")
	}))
	defer server.Close()

	client := newTestRazorpayHTTPClient(t, server.URL, server.Client())
	result := client.CreateOrder(testProviderContext(t), RazorpayCreateOrderRequest{
		Credentials: testCredentials(),
		RequestID:   testRequestID,
		AmountPaise: 12500,
		Currency:    CurrencyINR,
		Receipt:     testReceipt,
	})
	if result.Kind != VerifiedResult || result.Value.ID != testOrderID ||
		result.Value.ProviderAccountRef != testAccountRef {
		t.Fatalf("unexpected create result: %+v", result)
	}
	if calls.Load() != 1 {
		t.Fatalf("adapter retried create order %d times", calls.Load())
	}
}

func TestRazorpayHTTPCreateOrderClassifiesAmbiguityWithoutRetry(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     string
		want     ProviderResultKind
		wantCode ProviderSafeCode
	}{
		{
			name: "documented validation rejection", status: http.StatusBadRequest,
			body: `{"error":{"code":"BAD_REQUEST_ERROR","reason":"input_validation_failed","field":"amount"}}`,
			want: DefinitiveFailure, wantCode: ProviderCodeRejected,
		},
		{name: "rate limited", status: http.StatusTooManyRequests, body: `{}`, want: AmbiguousOutcome, wantCode: ProviderCodeRateLimited},
		{name: "server error", status: http.StatusBadGateway, body: `{}`, want: AmbiguousOutcome, wantCode: ProviderCodeHTTP5xx},
		{name: "malformed success", status: http.StatusOK, body: fixtureString(t, "malformed.json"), want: AmbiguousOutcome, wantCode: ProviderCodeMalformedResponse},
		{name: "mismatched success", status: http.StatusOK, body: `{"id":"order_other","entity":"order","amount":9999,"amount_paid":0,"amount_due":9999,"currency":"USD","receipt":"zpn_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","status":"created"}`, want: AmbiguousOutcome, wantCode: ProviderCodeFactMismatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewTLSServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
				calls.Add(1)
				response.WriteHeader(tt.status)
				_, _ = io.WriteString(response, tt.body)
			}))
			defer server.Close()
			client := newTestRazorpayHTTPClient(t, server.URL, server.Client())
			result := client.CreateOrder(testProviderContext(t), testCreateOrderRequest())
			if result.Kind != tt.want || result.SafeCode != tt.wantCode {
				t.Fatalf("got kind=%s code=%s, want kind=%s code=%s", result.Kind, result.SafeCode, tt.want, tt.wantCode)
			}
			if result.RequestID != testRequestID || result.Operation != RazorpayOperationCreateOrder {
				t.Fatalf("safe correlation lost: %+v", result)
			}
			if calls.Load() != 1 {
				t.Fatalf("adapter retried %d times", calls.Load())
			}
		})
	}
}

func TestRazorpayHTTPTransportAndRedirectRemainAmbiguousAndDoNotRetry(t *testing.T) {
	t.Run("transport reset", func(t *testing.T) {
		var calls atomic.Int32
		httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			calls.Add(1)
			return nil, io.ErrUnexpectedEOF
		})}
		client := newTestRazorpayHTTPClient(t, "https://razorpay.invalid", httpClient)
		result := client.CreateOrder(testProviderContext(t), testCreateOrderRequest())
		if result.Kind != AmbiguousOutcome || result.SafeCode != ProviderCodeTransport || calls.Load() != 1 {
			t.Fatalf("unexpected transport outcome: result=%+v calls=%d", result, calls.Load())
		}
	})

	t.Run("redirect", func(t *testing.T) {
		var calls atomic.Int32
		server := httptest.NewTLSServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			calls.Add(1)
			http.Redirect(response, request, "/redirect-target", http.StatusFound)
		}))
		defer server.Close()
		client := newTestRazorpayHTTPClient(t, server.URL, server.Client())
		result := client.CreateOrder(testProviderContext(t), testCreateOrderRequest())
		if result.Kind != AmbiguousOutcome || result.SafeCode != ProviderCodeTransport || calls.Load() != 1 {
			t.Fatalf("redirect was followed or misclassified: result=%+v calls=%d", result, calls.Load())
		}
	})
}

func TestRazorpayHTTPLocalFailureScrubsInvalidRequestIDAndMakesNoCall(t *testing.T) {
	var calls atomic.Int32
	httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls.Add(1)
		return nil, errors.New("must not execute")
	})}
	client := newTestRazorpayHTTPClient(t, "https://razorpay.invalid", httpClient)
	request := testCreateOrderRequest()
	request.RequestID = "raw\nrequest-id"
	result := client.CreateOrder(testProviderContext(t), request)
	if result.Kind != DefinitiveFailure || result.SafeCode != ProviderCodeInvalidRequest {
		t.Fatalf("invalid request was not rejected locally: %+v", result)
	}
	if result.RequestID != "" {
		t.Fatalf("unsafe request id echoed into result: %q", result.RequestID)
	}
	if calls.Load() != 0 {
		t.Fatalf("invalid request reached provider %d times", calls.Load())
	}
}

func TestRazorpayHTTPRequiresCredentialBoundAccountWithoutProviderCall(t *testing.T) {
	var calls atomic.Int32
	httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls.Add(1)
		return nil, errors.New("must not execute")
	})}
	client := newTestRazorpayHTTPClient(t, "https://razorpay.invalid", httpClient)
	request := testCreateOrderRequest()
	request.Credentials.ProviderAccountRef = ""
	result := client.CreateOrder(testProviderContext(t), request)
	if result.Kind != DefinitiveFailure || result.SafeCode != ProviderCodeInvalidRequest {
		t.Fatalf("unbound credentials were not rejected locally: %+v", result)
	}
	if calls.Load() != 0 {
		t.Fatalf("unbound credentials reached provider %d times", calls.Load())
	}
	if _, exposed := reflect.TypeOf(RazorpayCreateOrderRequest{}).FieldByName("ProviderAccountRef"); exposed {
		t.Fatal("provider account scope remains independently selectable")
	}
}

func TestRazorpayHTTPRequiresCallerDeadlineBeforeProviderCall(t *testing.T) {
	var calls atomic.Int32
	httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls.Add(1)
		return nil, errors.New("must not execute")
	})}
	client := newTestRazorpayHTTPClient(t, "https://razorpay.invalid", httpClient)
	result := client.CreateOrder(context.Background(), testCreateOrderRequest())
	if result.Kind != DefinitiveFailure || result.SafeCode != ProviderCodeInvalidRequest {
		t.Fatalf("missing deadline was not rejected locally: %+v", result)
	}
	if calls.Load() != 0 {
		t.Fatalf("deadline-free request reached provider %d times", calls.Load())
	}
}

func TestRazorpayHTTPFindOrdersByReceiptUsesPluralExactLookup(t *testing.T) {
	order := fixtureString(t, "order-created.json")
	server := httptest.NewTLSServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet || request.URL.Path != "/v1/orders" ||
			request.URL.Query().Get("receipt") != testReceipt || len(request.URL.Query()) != 1 {
			t.Errorf("unexpected receipt lookup %s %s", request.Method, request.URL.String())
		}
		_, _ = io.WriteString(response, `{"entity":"collection","count":1,"items":[`+order+`]}`)
	}))
	defer server.Close()
	client := newTestRazorpayHTTPClient(t, server.URL, server.Client())
	result := client.FindOrdersByReceipt(testProviderContext(t), RazorpayFindOrdersRequest{
		Credentials: testCredentials(), RequestID: testRequestID,
		Receipt: testReceipt, ExpectedAmountPaise: 12500, Currency: CurrencyINR,
	})
	if result.Kind != VerifiedResult || len(result.Value) != 1 || result.Value[0].ID != testOrderID {
		t.Fatalf("unexpected receipt lookup result: %+v", result)
	}
}

func TestRazorpayHTTPFetchOrderPaymentsRequiresCapturedProof(t *testing.T) {
	tests := []struct {
		name    string
		fixture string
		want    ProviderResultKind
	}{
		{name: "captured", fixture: "payment-captured.json", want: VerifiedResult},
		{name: "authorized", fixture: "payment-authorized.json", want: AmbiguousOutcome},
		{name: "failed", fixture: "payment-failed.json", want: DefinitiveFailure},
		{name: "mismatched", fixture: "mismatched-facts.json", want: AmbiguousOutcome},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payment := fixtureString(t, tt.fixture)
			server := httptest.NewTLSServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
				if request.Method != http.MethodGet || request.URL.Path != "/v1/orders/"+testOrderID+"/payments" {
					t.Errorf("unexpected order payments endpoint %s %s", request.Method, request.URL.String())
				}
				_, _ = io.WriteString(response, `{"entity":"collection","count":1,"items":[`+payment+`]}`)
			}))
			defer server.Close()
			client := newTestRazorpayHTTPClient(t, server.URL, server.Client())
			result := client.FetchOrderPayments(testProviderContext(t), RazorpayFetchOrderPaymentsRequest{
				Credentials: testCredentials(), RequestID: testRequestID,
				OrderID: testOrderID, ExpectedAmountPaise: 12500, Currency: CurrencyINR,
			})
			if result.Kind != tt.want {
				t.Fatalf("got %s, want %s: %+v", result.Kind, tt.want, result)
			}
		})
	}
}

func TestRazorpayHTTPFetchOrderPaymentsValidatesEveryCollectionItem(t *testing.T) {
	captured := fixtureString(t, "payment-captured.json")
	mismatched := fixtureString(t, "mismatched-facts.json")
	server := httptest.NewTLSServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		_, _ = io.WriteString(response, `{"entity":"collection","count":2,"items":[`+captured+`,`+mismatched+`]}`)
	}))
	defer server.Close()
	client := newTestRazorpayHTTPClient(t, server.URL, server.Client())
	result := client.FetchOrderPayments(testProviderContext(t), RazorpayFetchOrderPaymentsRequest{
		Credentials: testCredentials(), RequestID: testRequestID,
		OrderID: testOrderID, ExpectedAmountPaise: 12500, Currency: CurrencyINR,
	})
	if result.Kind != AmbiguousOutcome || result.SafeCode != ProviderCodeFactMismatch {
		t.Fatalf("captured item hid a later fact mismatch: %+v", result)
	}
}

func TestRazorpayHTTPFetchPaymentRequiresExactCapturedFacts(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet || request.URL.Path != "/v1/payments/"+testPaymentID {
			t.Errorf("unexpected payment endpoint %s %s", request.Method, request.URL.String())
		}
		writeFixture(t, response, http.StatusOK, "payment-captured.json")
	}))
	defer server.Close()
	client := newTestRazorpayHTTPClient(t, server.URL, server.Client())
	result := client.FetchPayment(testProviderContext(t), RazorpayFetchPaymentRequest{
		Credentials: testCredentials(), RequestID: testRequestID,
		PaymentID: testPaymentID, ExpectedOrderID: testOrderID,
		ExpectedAmountPaise: 12500, Currency: CurrencyINR,
	})
	if result.Kind != VerifiedResult || !result.Value.Captured || result.Value.Status != RazorpayPaymentCaptured {
		t.Fatalf("captured payment not verified: %+v", result)
	}
}

func TestRazorpayHTTPFetchPaymentModelsKnownNonTerminalStatuses(t *testing.T) {
	tests := []struct {
		name     string
		status   RazorpayPaymentStatus
		captured bool
	}{
		{name: "created", status: "created", captured: false},
		{name: "refunded", status: "refunded", captured: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
				_ = json.NewEncoder(response).Encode(map[string]any{
					"id": testPaymentID, "entity": "payment", "order_id": testOrderID,
					"amount": 12500, "currency": CurrencyINR, "status": tt.status, "captured": tt.captured,
				})
			}))
			defer server.Close()
			client := newTestRazorpayHTTPClient(t, server.URL, server.Client())
			result := client.FetchPayment(testProviderContext(t), RazorpayFetchPaymentRequest{
				Credentials: testCredentials(), RequestID: testRequestID,
				PaymentID: testPaymentID, ExpectedOrderID: testOrderID,
				ExpectedAmountPaise: 12500, Currency: CurrencyINR,
			})
			if result.Kind != AmbiguousOutcome || result.SafeCode != ProviderCodePending {
				t.Fatalf("known %s status was not modeled conservatively: %+v", tt.status, result)
			}
		})
	}
}

func TestRazorpayHTTPCreateRefundSendsExplicitAmountAndIdempotency(t *testing.T) {
	idempotency := "zpn_rf_0123456789abcdef0123456789abcdef01234567"
	server := httptest.NewTLSServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != "/v1/payments/"+testPaymentID+"/refund" {
			t.Errorf("unexpected refund endpoint %s %s", request.Method, request.URL.String())
		}
		if request.Header.Get("X-Refund-Idempotency") != idempotency {
			t.Errorf("missing refund idempotency header")
		}
		var body struct {
			Amount int64  `json:"amount"`
			Speed  string `json:"speed"`
		}
		decodeTestRequest(t, request, &body)
		if body.Amount != 2500 || body.Speed != "normal" {
			t.Errorf("unsafe refund body: %+v", body)
		}
		writeFixture(t, response, http.StatusOK, "refund-processed.json")
	}))
	defer server.Close()
	client := newTestRazorpayHTTPClient(t, server.URL, server.Client())
	result := client.CreateRefund(testProviderContext(t), RazorpayCreateRefundRequest{
		Credentials: testCredentials(), RequestID: testRequestID,
		PaymentID: testPaymentID, AmountPaise: 2500,
		Currency: CurrencyINR, IdempotencyKey: idempotency,
	})
	if result.Kind != VerifiedResult || result.Value.Status != RazorpayRefundProcessed {
		t.Fatalf("processed refund not verified: %+v", result)
	}
}

func TestRazorpayHTTPRefundNonSuccessAndPendingRemainAmbiguous(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		fixture  string
		refundID string
		want     ProviderResultKind
		wantCode ProviderSafeCode
	}{
		{name: "pending object", status: http.StatusOK, fixture: "refund-pending.json", refundID: "rfnd_safe_pending", want: AmbiguousOutcome, wantCode: ProviderCodePending},
		{name: "terminal failed object", status: http.StatusOK, fixture: "refund-failed.json", refundID: "rfnd_safe_failed", want: DefinitiveFailure, wantCode: ProviderCodeVerifiedFailed},
		{name: "concurrent operation", status: http.StatusBadRequest, fixture: "refund-concurrent-operation.json", refundID: testRefundID, want: AmbiguousOutcome, wantCode: ProviderCodeRejected},
		{name: "duplicate idempotency", status: http.StatusBadRequest, fixture: "refund-duplicate-idempotency.json", refundID: testRefundID, want: AmbiguousOutcome, wantCode: ProviderCodeRejected},
		{name: "not found", status: http.StatusNotFound, fixture: "refund-not-found.json", refundID: testRefundID, want: AmbiguousOutcome, wantCode: ProviderCodeNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
				writeFixture(t, response, tt.status, tt.fixture)
			}))
			defer server.Close()
			client := newTestRazorpayHTTPClient(t, server.URL, server.Client())
			result := client.FetchRefund(testProviderContext(t), RazorpayFetchRefundRequest{
				Credentials: testCredentials(), RequestID: testRequestID,
				RefundID: tt.refundID, ExpectedPaymentID: testPaymentID,
				ExpectedAmountPaise: 2500, Currency: CurrencyINR,
			})
			if result.Kind != tt.want || result.SafeCode != tt.wantCode {
				t.Fatalf("got kind=%s code=%s, want kind=%s code=%s", result.Kind, result.SafeCode, tt.want, tt.wantCode)
			}
		})
	}
}

func TestRazorpayHTTPFetchRefundClassifiesMalformedResponseSafely(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		writeFixture(t, response, http.StatusOK, "malformed.json")
	}))
	defer server.Close()
	client := newTestRazorpayHTTPClient(t, server.URL, server.Client())
	result := client.FetchRefund(testProviderContext(t), RazorpayFetchRefundRequest{
		Credentials: testCredentials(), RequestID: testRequestID,
		RefundID: testRefundID, ExpectedPaymentID: testPaymentID,
		ExpectedAmountPaise: 2500, Currency: CurrencyINR,
	})
	if result.Kind != AmbiguousOutcome || result.SafeCode != ProviderCodeMalformedResponse {
		t.Fatalf("malformed refund response misclassified: %+v", result)
	}
}

func TestRazorpayHTTPBoundsResponsesAndRejectsNonTLSBaseURL(t *testing.T) {
	if _, err := NewRazorpayHTTPClient("http://api.razorpay.test", &http.Client{}); err == nil {
		t.Fatal("non-TLS provider URL accepted")
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		_, _ = io.WriteString(response, strings.Repeat("x", RazorpayMaxResponseBodyBytes+1))
	}))
	defer server.Close()
	client := newTestRazorpayHTTPClient(t, server.URL, server.Client())
	result := client.FetchPayment(testProviderContext(t), RazorpayFetchPaymentRequest{
		Credentials: testCredentials(), RequestID: testRequestID,
		PaymentID: testPaymentID, ExpectedOrderID: testOrderID,
		ExpectedAmountPaise: 12500, Currency: CurrencyINR,
	})
	if result.Kind != AmbiguousOutcome || result.SafeCode != ProviderCodeResponseTooLarge {
		t.Fatalf("oversized response was not safely rejected: %+v", result)
	}
}

func newTestRazorpayHTTPClient(t *testing.T, baseURL string, httpClient *http.Client) *RazorpayHTTPClient {
	t.Helper()
	client, err := NewRazorpayHTTPClient(baseURL, httpClient)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func testProviderContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func testCredentials() RazorpayCredentials {
	return RazorpayCredentials{
		ProviderAccountRef: testAccountRef,
		KeyID:              "rzp_test_publickey",
		KeySecret:          []byte("test-secret"),
	}
}

func testCreateOrderRequest() RazorpayCreateOrderRequest {
	return RazorpayCreateOrderRequest{
		Credentials: testCredentials(), RequestID: testRequestID,
		AmountPaise: 12500, Currency: CurrencyINR, Receipt: testReceipt,
	}
}

func fixtureString(t *testing.T, name string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", "razorpay", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func writeFixture(t *testing.T, response http.ResponseWriter, status int, name string) {
	t.Helper()
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_, _ = io.WriteString(response, fixtureString(t, name))
}

func decodeTestRequest(t *testing.T, request *http.Request, target any) {
	t.Helper()
	decoder := json.NewDecoder(request.Body)
	if err := decoder.Decode(target); err != nil {
		t.Fatal(err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		t.Fatalf("request has trailing JSON: %v", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}
