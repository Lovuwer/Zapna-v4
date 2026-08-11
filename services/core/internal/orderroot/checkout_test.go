package orderroot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const (
	checkoutTestAddress = "a1111111-1111-4111-8111-111111111111"
	checkoutTestWindow  = "a2222222-2222-4222-8222-222222222222"
	checkoutTestQuote   = "a3333333-3333-4333-8333-333333333333"
	checkoutTestCart    = "a4444444-4444-4444-8444-444444444444"
)

func TestCheckoutPreviewPersistsOneServerQuoteAndCompletesIdempotency(t *testing.T) {
	order := []string{}
	tx := &admissionRecordingTx{}
	idempotencyStore := &admissionRecordingIdempotency{
		order: &order,
		begin: idempotency.BeginResult{
			Outcome: idempotency.BeginStarted,
			Record:  idempotency.Record{RequestID: "attempt-checkout-1"},
		},
	}
	repository := &checkoutRecordingRepository{
		order: &order,
		quote: checkoutTestQuoteResult(),
	}
	auditWriter := &admissionRecordingAudit{order: &order}
	service := NewCheckoutService(
		&admissionRecordingBeginner{tx: tx},
		idempotencyStore,
		auditWriter,
		repository,
	)
	service.now = func() time.Time {
		return time.Date(2026, 8, 12, 2, 0, 0, 0, time.UTC)
	}
	service.newUUID = func() (string, error) { return checkoutTestQuote, nil }

	result, err := service.Preview(
		context.Background(),
		checkoutTestAuthorization(checkoutPreviewCapability),
		CheckoutPreviewCommand{
			AddressID:         checkoutTestAddress,
			AddressVersion:    1,
			WindowSlotID:      checkoutTestWindow,
			WindowSlotVersion: 1,
			PaymentMethod:     "cod",
			IdempotencyKey:    "customer-checkout-preview-0001",
			RequestID:         admissionTestRequest,
		},
	)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if result.QuoteID != checkoutTestQuote || result.Replayed ||
		result.TotalPaise != 20500 || result.PaymentMethod != "cod" {
		t.Fatalf("result = %#v", result)
	}
	if got, want := order, []string{"begin", "persist", "audit", "complete"}; !equalStrings(got, want) {
		t.Fatalf("order = %#v want %#v", got, want)
	}
	if repository.command.QuoteID != checkoutTestQuote ||
		repository.command.Authorization.ActorID != admissionTestActorID ||
		repository.command.AddressID != checkoutTestAddress ||
		repository.command.WindowSlotID != checkoutTestWindow ||
		!repository.command.ExpiresAt.Equal(service.now().Add(checkoutQuoteTTL)) {
		t.Fatalf("persistence command = %#v", repository.command)
	}
	if idempotencyStore.completion.ResponseStatus != http.StatusCreated {
		t.Fatalf("completion = %#v", idempotencyStore.completion)
	}
	var stored CheckoutQuoteResult
	if err := json.Unmarshal(idempotencyStore.completion.ResponseBody, &stored); err != nil {
		t.Fatalf("decode stored response: %v", err)
	}
	if stored.QuoteID != checkoutTestQuote || stored.Replayed {
		t.Fatalf("stored = %#v", stored)
	}
}

func TestCheckoutPreviewExactReplayNeverCreatesSecondQuote(t *testing.T) {
	order := []string{}
	replay := checkoutTestQuoteResult()
	replayBody, err := json.Marshal(replay)
	if err != nil {
		t.Fatal(err)
	}
	repository := &checkoutRecordingRepository{order: &order}
	service := NewCheckoutService(
		&admissionRecordingBeginner{tx: &admissionRecordingTx{}},
		&admissionRecordingIdempotency{
			order: &order,
			begin: idempotency.BeginResult{Outcome: idempotency.BeginReplay},
			replay: idempotency.Record{
				State:          idempotency.StateCompleted,
				ResponseStatus: http.StatusCreated,
				ResponseBody:   replayBody,
			},
		},
		&admissionRecordingAudit{order: &order},
		repository,
	)
	service.newUUID = func() (string, error) { return checkoutTestQuote, nil }

	result, err := service.Preview(
		context.Background(),
		checkoutTestAuthorization(checkoutPreviewCapability),
		CheckoutPreviewCommand{
			AddressID: checkoutTestAddress, AddressVersion: 1,
			WindowSlotID: checkoutTestWindow, WindowSlotVersion: 1,
			PaymentMethod: "cod", IdempotencyKey: "customer-checkout-preview-0001",
			RequestID: admissionTestRequest,
		},
	)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if !result.Replayed || result.QuoteID != checkoutTestQuote || repository.calls != 0 {
		t.Fatalf("result/repository = %#v/%d", result, repository.calls)
	}
	if got, want := order, []string{"begin", "load", "audit"}; !equalStrings(got, want) {
		t.Fatalf("order = %#v want %#v", got, want)
	}
}

func TestCheckoutWindowsAndPreviewFailClosedOnWrongActorOrAddress(t *testing.T) {
	repository := &checkoutRecordingRepository{
		windows: []CheckoutWindow{checkoutTestWindowResult()},
	}
	service := NewCheckoutService(
		&admissionRecordingBeginner{tx: &admissionRecordingTx{}},
		&admissionRecordingIdempotency{order: &[]string{}},
		&admissionRecordingAudit{order: &[]string{}},
		repository,
	)
	now := time.Date(2026, 8, 12, 2, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }

	result, err := service.ListWindows(
		context.Background(),
		checkoutTestAuthorization(checkoutPreviewCapability),
		CheckoutWindowsQuery{
			AddressID: checkoutTestAddress, AddressVersion: 1,
			RequestID: admissionTestRequest,
		},
	)
	if err != nil {
		t.Fatalf("list windows: %v", err)
	}
	if len(result.Windows) != 1 || result.Windows[0].SlotID != checkoutTestWindow {
		t.Fatalf("windows = %#v", result.Windows)
	}
	if !repository.windowsNow.Equal(now) ||
		repository.windowsAuthorization.ActorID != admissionTestActorID {
		t.Fatalf("repository scope/time = %#v %s", repository.windowsAuthorization, repository.windowsNow)
	}

	authorization := checkoutTestAuthorization(checkoutPreviewCapability)
	authorization.ActorType = "operator"
	if _, err := service.ListWindows(context.Background(), authorization, CheckoutWindowsQuery{
		AddressID: checkoutTestAddress, AddressVersion: 1, RequestID: admissionTestRequest,
	}); !errors.Is(err, ErrCheckoutUnauthorized) {
		t.Fatalf("wrong actor error = %v", err)
	}

	repository.windowsErr = ErrCheckoutAddressStale
	if _, err := service.ListWindows(
		context.Background(),
		checkoutTestAuthorization(checkoutPreviewCapability),
		CheckoutWindowsQuery{
			AddressID: checkoutTestAddress, AddressVersion: 1,
			RequestID: admissionTestRequest,
		},
	); !errors.Is(err, ErrCheckoutAddressStale) {
		t.Fatalf("stale address error = %v", err)
	}
}

type checkoutRecordingRepository struct {
	order                *[]string
	windows              []CheckoutWindow
	windowsErr           error
	windowsAuthorization CheckoutAuthorization
	windowsNow           time.Time
	quote                CheckoutQuoteResult
	err                  error
	command              CheckoutPreviewPersistenceCommand
	calls                int
}

func (repository *checkoutRecordingRepository) ListWindows(
	_ context.Context,
	_ db.Tx,
	authorization CheckoutAuthorization,
	_ CheckoutWindowsQuery,
	now time.Time,
) ([]CheckoutWindow, error) {
	repository.windowsAuthorization = authorization
	repository.windowsNow = now
	return repository.windows, repository.windowsErr
}

func (repository *checkoutRecordingRepository) PreviewStarted(
	_ context.Context,
	_ db.Tx,
	command CheckoutPreviewPersistenceCommand,
) (CheckoutQuoteResult, error) {
	if repository.order != nil {
		*repository.order = append(*repository.order, "persist")
	}
	repository.calls++
	repository.command = command
	return repository.quote, repository.err
}

func checkoutTestAuthorization(capability string) CheckoutAuthorization {
	return CheckoutAuthorization{
		TenantID: admissionTestTenantID, ActorID: admissionTestActorID,
		ActorType: "customer", Capability: capability,
		StoreID:  "66666666-6666-4666-8666-666666666666",
		OutletID: "77777777-7777-4777-8777-777777777777",
	}
}

func checkoutTestWindowResult() CheckoutWindow {
	return CheckoutWindow{
		SlotID: checkoutTestWindow, Version: 1,
		LocalServiceDate: "2026-08-12",
		StartsAt:         time.Date(2026, 8, 12, 4, 0, 0, 0, time.UTC),
		EndsAt:           time.Date(2026, 8, 12, 6, 0, 0, 0, time.UTC),
		CutoffAt:         time.Date(2026, 8, 12, 3, 0, 0, 0, time.UTC),
	}
}

func checkoutTestQuoteResult() CheckoutQuoteResult {
	return CheckoutQuoteResult{
		QuoteID: checkoutTestQuote, CartID: checkoutTestCart, CartVersion: 1,
		AddressID: checkoutTestAddress, AddressVersion: 1, ServiceabilityVersion: 1,
		Window: checkoutTestWindowResult(), CommercialConfigurationVersion: 1,
		SubtotalPaise: 20000, DeliveryFeePaise: 500, TotalPaise: 20500,
		PaymentMethod: "cod",
		ExpiresAt:     time.Date(2026, 8, 12, 2, 10, 0, 0, time.UTC),
	}
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}
