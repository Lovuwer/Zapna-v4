package orderroot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAdmissionHTTPHandlerUsesTrustedScopeAndReturnsServerOrder(t *testing.T) {
	service := &admissionHTTPStub{
		result: AdmissionResult{
			OrderID:          admissionTestOrderID,
			OrderNumber:      "ZP-444444444444",
			Status:           "confirmed",
			SubtotalPaise:    15000,
			DeliveryFeePaise: 500,
			TotalPaise:       15500,
			CODDuePaise:      15500,
		},
	}
	handler := NewHTTPHandler(HTTPConfig{
		Admission: service,
		ScopeResolver: func(*http.Request, string) (AdmissionAuthorization, error) {
			return admissionTestAuthorization(), nil
		},
		Now: func() time.Time {
			return time.Date(2026, 8, 11, 16, 0, 0, 0, time.UTC)
		},
	})
	request := httptest.NewRequest(http.MethodPost, "/v1/customer/orders", strings.NewReader(
		`{"quote_id":"33333333-3333-4333-8333-333333333333"}`,
	))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "customer-order-admission-0001")
	request.Header.Set("X-Request-ID", admissionTestRequest)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if service.calls != 1 ||
		service.authorization != admissionTestAuthorization() ||
		service.command.QuoteID != admissionTestQuoteID ||
		service.command.IdempotencyKey != "customer-order-admission-0001" ||
		service.command.RequestID != admissionTestRequest {
		t.Fatalf("service call = %#v / %#v", service.authorization, service.command)
	}
	var envelope struct {
		Data AdmissionResult `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if envelope.Data.OrderID != admissionTestOrderID || envelope.Data.TotalPaise != 15500 {
		t.Fatalf("response = %#v", envelope.Data)
	}
}

func TestAdmissionHTTPHandlerMapsProtectedFailuresWithoutLeakingInternals(t *testing.T) {
	for _, testCase := range []struct {
		name       string
		serviceErr error
		wantStatus int
		wantCode   string
	}{
		{name: "quote stale", serviceErr: ErrAdmissionQuoteStale, wantStatus: http.StatusConflict, wantCode: "order.quote_stale"},
		{name: "stock", serviceErr: ErrAdmissionInsufficientStock, wantStatus: http.StatusConflict, wantCode: "order.insufficient_stock"},
		{name: "window", serviceErr: ErrAdmissionWindowUnavailable, wantStatus: http.StatusConflict, wantCode: "order.window_unavailable"},
		{name: "key reuse", serviceErr: ErrAdmissionKeyReuse, wantStatus: http.StatusConflict, wantCode: "idempotency.key_reuse"},
		{name: "unauthorized", serviceErr: ErrAdmissionUnauthorized, wantStatus: http.StatusForbidden, wantCode: "auth.capability_denied"},
		{name: "unavailable", serviceErr: errors.New("database password=secret"), wantStatus: http.StatusServiceUnavailable, wantCode: "system.dependency_unready"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			handler := NewHTTPHandler(HTTPConfig{
				Admission: &admissionHTTPStub{err: testCase.serviceErr},
				ScopeResolver: func(*http.Request, string) (AdmissionAuthorization, error) {
					return admissionTestAuthorization(), nil
				},
			})
			request := httptest.NewRequest(http.MethodPost, "/v1/customer/orders", strings.NewReader(
				`{"quote_id":"33333333-3333-4333-8333-333333333333"}`,
			))
			request.Header.Set("Idempotency-Key", "customer-order-admission-0001")
			request.Header.Set("X-Request-ID", admissionTestRequest)
			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, request)

			if recorder.Code != testCase.wantStatus {
				t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
			}
			if !strings.Contains(recorder.Body.String(), `"`+testCase.wantCode+`"`) {
				t.Fatalf("body = %s, want code %q", recorder.Body.String(), testCase.wantCode)
			}
			if strings.Contains(recorder.Body.String(), "password") || strings.Contains(recorder.Body.String(), "secret") {
				t.Fatalf("response leaked internal error: %s", recorder.Body.String())
			}
		})
	}
}

func TestAdmissionHTTPHandlerRejectsMalformedOrTrailingJSON(t *testing.T) {
	service := &admissionHTTPStub{}
	handler := NewHTTPHandler(HTTPConfig{
		Admission: service,
		ScopeResolver: func(*http.Request, string) (AdmissionAuthorization, error) {
			return admissionTestAuthorization(), nil
		},
	})
	for _, body := range []string{
		`{"quote_id":`,
		`{"quote_id":"33333333-3333-4333-8333-333333333333"} {}`,
		`{"quote_id":"33333333-3333-4333-8333-333333333333","extra":true}`,
	} {
		request := httptest.NewRequest(http.MethodPost, "/v1/customer/orders", strings.NewReader(body))
		request.Header.Set("Idempotency-Key", "customer-order-admission-0001")
		request.Header.Set("X-Request-ID", admissionTestRequest)
		recorder := httptest.NewRecorder()

		handler.ServeHTTP(recorder, request)

		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("body=%q status=%d response=%s", body, recorder.Code, recorder.Body.String())
		}
	}
	if service.calls != 0 {
		t.Fatalf("service calls = %d", service.calls)
	}
}

func TestCartHTTPReadAndReplaceUseServerSnapshot(t *testing.T) {
	service := &cartHTTPStub{snapshot: cartTestSnapshot(2)}
	handler := NewHTTPHandler(HTTPConfig{
		Cart: service,
		CartScopeResolver: func(_ *http.Request, capability string) (CartAuthorization, error) {
			return CartAuthorization{
				TenantID: admissionTestTenantID, ActorID: admissionTestActorID,
				ActorType: "customer", Capability: capability,
				StoreID:  "66666666-6666-4666-8666-666666666666",
				OutletID: "77777777-7777-4777-8777-777777777777",
			}, nil
		},
	})

	read := httptest.NewRequest(http.MethodGet, "/v1/customer/cart", nil)
	read.Header.Set("X-Request-ID", admissionTestRequest)
	readRecorder := httptest.NewRecorder()
	handler.ServeHTTP(readRecorder, read)
	if readRecorder.Code != http.StatusOK || service.readCalls != 1 ||
		!strings.Contains(readRecorder.Body.String(), `"subtotal_paise":19800`) {
		t.Fatalf("read status/body/calls = %d %s %d", readRecorder.Code, readRecorder.Body.String(), service.readCalls)
	}

	replace := httptest.NewRequest(http.MethodPut, "/v1/customer/cart", strings.NewReader(
		`{"expected_version":1,"lines":[{"listing_id":"88888888-8888-4888-8888-888888888888","quantity":2}]}`,
	))
	replace.Header.Set("Idempotency-Key", "customer-cart-replace-0001")
	replace.Header.Set("X-Request-ID", admissionTestRequest)
	replaceRecorder := httptest.NewRecorder()
	handler.ServeHTTP(replaceRecorder, replace)
	if replaceRecorder.Code != http.StatusOK || service.replaceCalls != 1 ||
		service.command.ExpectedVersion != 1 ||
		service.command.Lines[0].ListingID != "88888888-8888-4888-8888-888888888888" {
		t.Fatalf("replace status/body/calls/command = %d %s %d %#v", replaceRecorder.Code, replaceRecorder.Body.String(), service.replaceCalls, service.command)
	}
}

func TestCartHTTPReadReturnsTruthfulEmptyStateWithoutInventingCartIdentity(t *testing.T) {
	service := &cartHTTPStub{snapshot: CartSnapshot{
		State: "empty",
		Lines: []CartLineSnapshot{},
	}}
	handler := NewHTTPHandler(HTTPConfig{
		Cart: service,
		CartScopeResolver: func(_ *http.Request, capability string) (CartAuthorization, error) {
			return CartAuthorization{
				TenantID: admissionTestTenantID, ActorID: admissionTestActorID,
				ActorType: "customer", Capability: capability,
				StoreID:  "66666666-6666-4666-8666-666666666666",
				OutletID: "77777777-7777-4777-8777-777777777777",
			}, nil
		},
	})
	request := httptest.NewRequest(http.MethodGet, "/v1/customer/cart", nil)
	request.Header.Set("X-Request-ID", admissionTestRequest)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if strings.Contains(recorder.Body.String(), `"cart_id"`) ||
		!strings.Contains(recorder.Body.String(), `"state":"empty"`) ||
		!strings.Contains(recorder.Body.String(), `"version":0`) {
		t.Fatalf("empty cart response = %s", recorder.Body.String())
	}
}

func TestCheckoutWindowsHTTPUsesTrustedScopeAndReturnsServerSlotVersions(t *testing.T) {
	service := &checkoutHTTPStub{result: CheckoutWindowsResult{
		AddressID:      "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		AddressVersion: 3,
		Windows: []CheckoutWindow{{
			SlotID:           "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
			Version:          2,
			LocalServiceDate: "2026-08-14",
			StartsAt:         time.Date(2026, 8, 14, 4, 30, 0, 0, time.UTC),
			EndsAt:           time.Date(2026, 8, 14, 6, 30, 0, 0, time.UTC),
			CutoffAt:         time.Date(2026, 8, 14, 3, 30, 0, 0, time.UTC),
		}},
	}}
	wantAuthorization := CheckoutAuthorization{
		TenantID: admissionTestTenantID, ActorID: admissionTestActorID,
		ActorType: "customer", Capability: checkoutPreviewCapability,
		StoreID:  "66666666-6666-4666-8666-666666666666",
		OutletID: "77777777-7777-4777-8777-777777777777",
	}
	handler := NewHTTPHandler(HTTPConfig{
		Checkout: service,
		CheckoutScopeResolver: func(_ *http.Request, capability string) (CheckoutAuthorization, error) {
			authorization := wantAuthorization
			authorization.Capability = capability
			return authorization, nil
		},
		Now: func() time.Time {
			return time.Date(2026, 8, 13, 12, 0, 0, 0, time.UTC)
		},
	})
	request := httptest.NewRequest(
		http.MethodGet,
		"/v1/customer/fulfilment-windows?address_id=aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa&address_version=3",
		nil,
	)
	request.Header.Set("X-Request-ID", admissionTestRequest)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if service.calls != 1 || service.authorization != wantAuthorization ||
		service.query.AddressID != "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" ||
		service.query.AddressVersion != 3 ||
		service.query.RequestID != admissionTestRequest {
		t.Fatalf("checkout service call = %#v / %#v", service.authorization, service.query)
	}
	if !strings.Contains(recorder.Body.String(), `"slot_id":"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"`) ||
		!strings.Contains(recorder.Body.String(), `"version":2`) {
		t.Fatalf("checkout windows response = %s", recorder.Body.String())
	}
}

func TestCheckoutPreviewHTTPUsesTrustedScopeAndReturnsServerQuote(t *testing.T) {
	service := &checkoutHTTPStub{quote: CheckoutQuoteResult{
		QuoteID:               "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
		CartID:                "dddddddd-dddd-4ddd-8ddd-dddddddddddd",
		CartVersion:           4,
		AddressID:             "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		AddressVersion:        3,
		ServiceabilityVersion: 5,
		Window: CheckoutWindow{
			SlotID:           "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
			Version:          2,
			LocalServiceDate: "2026-08-14",
			StartsAt:         time.Date(2026, 8, 14, 4, 30, 0, 0, time.UTC),
			EndsAt:           time.Date(2026, 8, 14, 6, 30, 0, 0, time.UTC),
			CutoffAt:         time.Date(2026, 8, 14, 3, 30, 0, 0, time.UTC),
		},
		CommercialConfigurationVersion: 6,
		SubtotalPaise:                  15000,
		DeliveryFeePaise:               500,
		TotalPaise:                     15500,
		PaymentMethod:                  "cod",
		ExpiresAt:                      time.Date(2026, 8, 14, 3, 20, 0, 0, time.UTC),
	}}
	wantAuthorization := CheckoutAuthorization{
		TenantID: admissionTestTenantID, ActorID: admissionTestActorID,
		ActorType: "customer", Capability: checkoutPreviewCapability,
		StoreID:  "66666666-6666-4666-8666-666666666666",
		OutletID: "77777777-7777-4777-8777-777777777777",
	}
	handler := NewHTTPHandler(HTTPConfig{
		Checkout: service,
		CheckoutScopeResolver: func(_ *http.Request, capability string) (CheckoutAuthorization, error) {
			authorization := wantAuthorization
			authorization.Capability = capability
			return authorization, nil
		},
	})
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/customer/checkout/preview",
		strings.NewReader(`{
			"address_id":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
			"address_version":3,
			"window_slot_id":"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
			"window_slot_version":2,
			"payment_method":"cod"
		}`),
	)
	request.Header.Set("Idempotency-Key", "customer-checkout-preview-0001")
	request.Header.Set("X-Request-ID", admissionTestRequest)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if service.previewCalls != 1 ||
		service.previewAuthorization != wantAuthorization ||
		service.previewCommand.AddressID != "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" ||
		service.previewCommand.AddressVersion != 3 ||
		service.previewCommand.WindowSlotID != "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb" ||
		service.previewCommand.WindowSlotVersion != 2 ||
		service.previewCommand.PaymentMethod != "cod" ||
		service.previewCommand.IdempotencyKey != "customer-checkout-preview-0001" ||
		service.previewCommand.RequestID != admissionTestRequest {
		t.Fatalf(
			"checkout preview call = %d %#v %#v",
			service.previewCalls,
			service.previewAuthorization,
			service.previewCommand,
		)
	}
	if !strings.Contains(recorder.Body.String(), `"quote_id":"cccccccc-cccc-4ccc-8ccc-cccccccccccc"`) ||
		!strings.Contains(recorder.Body.String(), `"total_paise":15500`) {
		t.Fatalf("checkout preview response = %s", recorder.Body.String())
	}
}

func TestFulfilmentHTTPUsesOnePersistedProjectionAndActionSurface(t *testing.T) {
	mutation := &fulfilmentHTTPStub{result: FulfilmentResult{
		OrderID: admissionTestOrderID, OrderNumber: "ZP-444444444444",
		Status: "picking", CODDuePaise: 15500, TaskState: "claimed", Version: 2,
	}}
	read := &orderReadHTTPStub{results: []OrderProjection{{
		OrderID: admissionTestOrderID, OrderNumber: "ZP-444444444444",
		Status: "picking", PickerTaskID: "99999999-9999-4999-8999-999999999999",
		PickerTaskState: "claimed",
	}}}
	handler := NewHTTPHandler(HTTPConfig{
		Fulfilment: mutation,
		FulfilmentScopeResolver: func(_ *http.Request, capability string) (FulfilmentAuthorization, error) {
			return FulfilmentAuthorization{
				TenantID: admissionTestTenantID, ActorID: admissionTestActorID,
				ActorType: "picker", Capability: capability,
			}, nil
		},
		OrderRead: read,
		OrderReadScopeResolver: func(_ *http.Request, capability string) (OrderReadAuthorization, error) {
			return OrderReadAuthorization{
				TenantID: admissionTestTenantID, ActorID: admissionTestActorID,
				ActorType: "picker", Capability: capability,
			}, nil
		},
	})

	queue := httptest.NewRequest(http.MethodGet, "/v1/picker/tasks", nil)
	queue.Header.Set("X-Request-ID", admissionTestRequest)
	queueRecorder := httptest.NewRecorder()
	handler.ServeHTTP(queueRecorder, queue)
	if queueRecorder.Code != http.StatusOK ||
		!strings.Contains(queueRecorder.Body.String(), `"picker_task_id":"99999999-9999-4999-8999-999999999999"`) ||
		read.authorization.Capability != "picker.task.read" {
		t.Fatalf("queue status/body/auth = %d %s %#v", queueRecorder.Code, queueRecorder.Body.String(), read.authorization)
	}

	claim := httptest.NewRequest(
		http.MethodPost,
		"/v1/picker/orders/"+admissionTestOrderID+"/actions",
		strings.NewReader(`{"action":"picker_claim"}`),
	)
	claim.Header.Set("Idempotency-Key", "picker-claim-order-0001")
	claim.Header.Set("X-Request-ID", admissionTestRequest)
	claimRecorder := httptest.NewRecorder()
	handler.ServeHTTP(claimRecorder, claim)
	if claimRecorder.Code != http.StatusOK ||
		mutation.authorization.Capability != "picker.task.claim" ||
		mutation.command.Action != ActionPickerClaim ||
		mutation.command.OrderID != admissionTestOrderID {
		t.Fatalf("claim status/body/call = %d %s %#v %#v", claimRecorder.Code, claimRecorder.Body.String(), mutation.authorization, mutation.command)
	}
}

func TestFulfilmentHTTPRejectsCrossSurfaceActionBeforeAuthorization(t *testing.T) {
	mutation := &fulfilmentHTTPStub{}
	resolverCalls := 0
	handler := NewHTTPHandler(HTTPConfig{
		Fulfilment: mutation,
		FulfilmentScopeResolver: func(_ *http.Request, capability string) (FulfilmentAuthorization, error) {
			resolverCalls++
			return FulfilmentAuthorization{Capability: capability}, nil
		},
	})
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/picker/orders/"+admissionTestOrderID+"/actions",
		strings.NewReader(`{"action":"rider_claim"}`),
	)
	request.Header.Set("Idempotency-Key", "cross-surface-action-0001")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest || resolverCalls != 0 || mutation.calls != 0 {
		t.Fatalf("status/resolver/mutation = %d/%d/%d body=%s", recorder.Code, resolverCalls, mutation.calls, recorder.Body.String())
	}
}

type admissionHTTPStub struct {
	calls         int
	authorization AdmissionAuthorization
	command       AdmissionCommand
	result        AdmissionResult
	err           error
}

type cartHTTPStub struct {
	readCalls    int
	replaceCalls int
	command      CartReplaceCommand
	snapshot     CartSnapshot
}

type fulfilmentHTTPStub struct {
	calls         int
	authorization FulfilmentAuthorization
	command       FulfilmentCommand
	result        FulfilmentResult
	err           error
}

type checkoutHTTPStub struct {
	calls                int
	authorization        CheckoutAuthorization
	query                CheckoutWindowsQuery
	result               CheckoutWindowsResult
	err                  error
	previewCalls         int
	previewAuthorization CheckoutAuthorization
	previewCommand       CheckoutPreviewCommand
	quote                CheckoutQuoteResult
	previewErr           error
}

func (stub *checkoutHTTPStub) ListWindows(
	_ context.Context,
	authorization CheckoutAuthorization,
	query CheckoutWindowsQuery,
) (CheckoutWindowsResult, error) {
	stub.calls++
	stub.authorization = authorization
	stub.query = query
	return stub.result, stub.err
}

func (stub *checkoutHTTPStub) Preview(
	_ context.Context,
	authorization CheckoutAuthorization,
	command CheckoutPreviewCommand,
) (CheckoutQuoteResult, error) {
	stub.previewCalls++
	stub.previewAuthorization = authorization
	stub.previewCommand = command
	return stub.quote, stub.previewErr
}

func (stub *fulfilmentHTTPStub) Apply(
	_ context.Context,
	authorization FulfilmentAuthorization,
	command FulfilmentCommand,
) (FulfilmentResult, error) {
	stub.calls++
	stub.authorization = authorization
	stub.command = command
	return stub.result, stub.err
}

type orderReadHTTPStub struct {
	authorization OrderReadAuthorization
	results       []OrderProjection
	err           error
}

func (stub *orderReadHTTPStub) List(
	_ context.Context,
	authorization OrderReadAuthorization,
	_ string,
) ([]OrderProjection, error) {
	stub.authorization = authorization
	return stub.results, stub.err
}

func (stub *cartHTTPStub) Read(context.Context, CartAuthorization, string) (CartSnapshot, error) {
	stub.readCalls++
	return stub.snapshot, nil
}

func (stub *cartHTTPStub) Replace(
	_ context.Context,
	_ CartAuthorization,
	command CartReplaceCommand,
) (CartSnapshot, error) {
	stub.replaceCalls++
	stub.command = command
	return stub.snapshot, nil
}

func (stub *admissionHTTPStub) Admit(
	_ context.Context,
	authorization AdmissionAuthorization,
	command AdmissionCommand,
) (AdmissionResult, error) {
	stub.calls++
	stub.authorization = authorization
	stub.command = command
	return stub.result, stub.err
}
