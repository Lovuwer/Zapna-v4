package fulfilmentwindows

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/zapna/core/internal/tenantscope"
)

func TestServiceListCustomerWindowsAuthorizesQuoteModeAndGuards(t *testing.T) {
	t.Parallel()

	now := kolkataTime(2026, time.July, 20, 9, 0, 0)
	scope := serviceTestScope()
	openDelivery := serviceTestSlot(
		"10000000-0000-4000-8000-000000000001",
		ModeDelivery,
		SlotOpen,
		now.Add(6*time.Hour),
		2,
		0,
	)
	openPickup := serviceTestSlot(
		"10000000-0000-4000-8000-000000000002",
		ModePickup,
		SlotOpen,
		now.Add(8*time.Hour),
		2,
		0,
	)

	tests := []struct {
		name         string
		auth         AuthorizedRequest
		facts        QuoteWindowFacts
		mode         Mode
		wantErr      error
		wantCode     string
		wantSlotID   string
		wantAdvisory bool
	}{
		{
			name: "own current delivery quote",
			auth: customerAuthorizedRequest(scope, FulfilmentWindowGuards{
				DeliveryEnabled: true,
				PickupEnabled:   true,
			}),
			facts:        serviceTestQuoteFacts(scope, true, 7, true),
			mode:         ModeDelivery,
			wantSlotID:   openDelivery.Snapshot.SlotID,
			wantAdvisory: true,
		},
		{
			name: "own quote required",
			auth: customerAuthorizedRequest(scope, FulfilmentWindowGuards{
				DeliveryEnabled: true,
				PickupEnabled:   true,
			}),
			facts:    serviceTestQuoteFacts(scope, false, 7, true),
			mode:     ModeDelivery,
			wantCode: ProblemQuoteStale,
		},
		{
			name: "current quote version required",
			auth: customerAuthorizedRequest(scope, FulfilmentWindowGuards{
				DeliveryEnabled: true,
				PickupEnabled:   true,
			}),
			facts:    serviceTestQuoteFacts(scope, true, 8, true),
			mode:     ModeDelivery,
			wantCode: ProblemQuoteStale,
		},
		{
			name: "quote scope must match assigned outlet",
			auth: customerAuthorizedRequest(scope, FulfilmentWindowGuards{
				DeliveryEnabled: true,
				PickupEnabled:   true,
			}),
			facts: func() QuoteWindowFacts {
				facts := serviceTestQuoteFacts(scope, true, 7, true)
				facts.Scope.OutletID = "80000000-0000-4000-8000-000000000099"
				return facts
			}(),
			mode:     ModeDelivery,
			wantCode: ProblemQuoteStale,
		},
		{
			name: "delivery requires current serviceability",
			auth: customerAuthorizedRequest(scope, FulfilmentWindowGuards{
				DeliveryEnabled: true,
				PickupEnabled:   true,
			}),
			facts:    serviceTestQuoteFacts(scope, true, 7, false),
			mode:     ModeDelivery,
			wantCode: ProblemUnserviceable,
		},
		{
			name: "pickup bypasses delivery serviceability",
			auth: customerAuthorizedRequest(scope, FulfilmentWindowGuards{
				DeliveryEnabled: true,
				PickupEnabled:   true,
			}),
			facts:        serviceTestQuoteFacts(scope, true, 7, false),
			mode:         ModePickup,
			wantSlotID:   openPickup.Snapshot.SlotID,
			wantAdvisory: true,
		},
		{
			name: "delivery guard fails closed",
			auth: customerAuthorizedRequest(scope, FulfilmentWindowGuards{
				PickupEnabled: true,
			}),
			facts:   serviceTestQuoteFacts(scope, true, 7, true),
			mode:    ModeDelivery,
			wantErr: ErrGuardDisabled,
		},
		{
			name: "pickup guard fails closed",
			auth: customerAuthorizedRequest(scope, FulfilmentWindowGuards{
				DeliveryEnabled: true,
			}),
			facts:   serviceTestQuoteFacts(scope, true, 7, true),
			mode:    ModePickup,
			wantErr: ErrGuardDisabled,
		},
		{
			name: "customer read capability is rechecked",
			auth: func() AuthorizedRequest {
				request := customerAuthorizedRequest(
					scope,
					FulfilmentWindowGuards{
						DeliveryEnabled: true,
						PickupEnabled:   true,
					},
				)
				request.Capabilities = map[string]bool{}
				return request
			}(),
			facts:   serviceTestQuoteFacts(scope, true, 7, true),
			mode:    ModeDelivery,
			wantErr: ErrCapabilityDenied,
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			store := &fakeWindowReadStore{
				materialized: []Slot{openPickup, openDelivery},
			}
			quotes := &fakeQuoteFactsReader{facts: test.facts}
			observer := &recordingWindowObserver{}
			service := newServiceWithReadStore(
				fixedWindowClock{now: now},
				store,
				quotes,
				observer,
			)

			result, err := service.ListCustomerWindows(
				context.Background(),
				CustomerWindowsQuery{
					Request:      test.auth,
					QuoteID:      serviceTestQuoteID,
					QuoteVersion: 7,
					Mode:         test.mode,
				},
			)
			if test.wantErr != nil || test.wantCode != "" {
				if test.wantErr != nil && !errors.Is(err, test.wantErr) {
					t.Fatalf("ListCustomerWindows() error = %v, want %v", err, test.wantErr)
				}
				if test.wantCode != "" {
					assertServiceProblem(t, err, test.wantCode)
				}
				if store.materializeCalls != 0 {
					t.Fatalf("materialization calls = %d, want 0 after rejected trusted facts", store.materializeCalls)
				}
				if len(observer.advisory) != 0 {
					t.Fatalf("advisory observations = %#v, want none after rejection", observer.advisory)
				}
				return
			}
			if err != nil {
				t.Fatalf("ListCustomerWindows() error = %v", err)
			}
			if !result.Advisory || result.Advisory != test.wantAdvisory {
				t.Fatalf("advisory = %v, want true", result.Advisory)
			}
			if result.QuoteVersion != 7 {
				t.Fatalf("quote version = %d, want 7", result.QuoteVersion)
			}
			if len(result.Windows) != 1 ||
				result.Windows[0].Snapshot.SlotID != test.wantSlotID {
				t.Fatalf("windows = %#v, want slot %s", result.Windows, test.wantSlotID)
			}
			if store.materializeCalls != 1 {
				t.Fatalf("materialization calls = %d, want 1", store.materializeCalls)
			}
			if len(observer.advisory) != 1 ||
				observer.advisory[0] != (advisoryObservation{
					mode:   test.mode,
					result: AdvisoryResultAvailable,
				}) {
				t.Fatalf("advisory observations = %#v", observer.advisory)
			}
		})
	}
}

func TestServiceListCustomerWindowsFiltersCanonicalAvailability(t *testing.T) {
	t.Parallel()

	now := kolkataTime(2026, time.July, 20, 23, 59, 59)
	scope := serviceTestScope()
	tomorrowStart := kolkataTime(2026, time.July, 21, 10, 0, 0)
	yesterdayStart := kolkataTime(2026, time.July, 19, 10, 0, 0)
	dayAfterStart := kolkataTime(2026, time.July, 22, 10, 0, 0)

	availableTomorrow := serviceTestSlot(
		"20000000-0000-4000-8000-000000000001",
		ModeDelivery,
		SlotOpen,
		tomorrowStart,
		3,
		1,
	)
	wrongMode := serviceTestSlot(
		"20000000-0000-4000-8000-000000000002",
		ModePickup,
		SlotOpen,
		tomorrowStart.Add(2*time.Hour),
		3,
		0,
	)
	disabled := serviceTestSlot(
		"20000000-0000-4000-8000-000000000003",
		ModeDelivery,
		SlotDisabled,
		tomorrowStart.Add(4*time.Hour),
		3,
		0,
	)
	closed := serviceTestSlot(
		"20000000-0000-4000-8000-000000000004",
		ModeDelivery,
		SlotClosed,
		tomorrowStart.Add(6*time.Hour),
		3,
		0,
	)
	cutoff := serviceTestSlot(
		"20000000-0000-4000-8000-000000000005",
		ModeDelivery,
		SlotOpen,
		tomorrowStart.Add(8*time.Hour),
		3,
		0,
	)
	cutoff.Snapshot.CutoffAt = now
	full := serviceTestSlot(
		"20000000-0000-4000-8000-000000000006",
		ModeDelivery,
		SlotOpen,
		tomorrowStart.Add(10*time.Hour),
		2,
		2,
	)
	yesterday := serviceTestSlot(
		"20000000-0000-4000-8000-000000000007",
		ModeDelivery,
		SlotOpen,
		yesterdayStart,
		3,
		0,
	)
	dayAfter := serviceTestSlot(
		"20000000-0000-4000-8000-000000000008",
		ModeDelivery,
		SlotOpen,
		dayAfterStart,
		3,
		0,
	)

	// The request is made after normal store hours. There is intentionally no
	// opening-hours fact: tomorrow's preorder remains controlled by its cutoff.
	store := &fakeWindowReadStore{
		materialized: []Slot{
			full,
			closed,
			availableTomorrow,
			yesterday,
			wrongMode,
			disabled,
			dayAfter,
			cutoff,
		},
	}
	service := newServiceWithReadStore(
		fixedWindowClock{now: now},
		store,
		&fakeQuoteFactsReader{
			facts: serviceTestQuoteFacts(scope, true, 7, true),
		},
		&recordingWindowObserver{},
	)

	first, err := service.ListCustomerWindows(
		context.Background(),
		CustomerWindowsQuery{
			Request: customerAuthorizedRequest(scope, FulfilmentWindowGuards{
				DeliveryEnabled: true,
				PickupEnabled:   true,
			}),
			QuoteID:      serviceTestQuoteID,
			QuoteVersion: 7,
			Mode:         ModeDelivery,
		},
	)
	if err != nil {
		t.Fatalf("first ListCustomerWindows() error = %v", err)
	}
	second, err := service.ListCustomerWindows(
		context.Background(),
		CustomerWindowsQuery{
			Request: customerAuthorizedRequest(scope, FulfilmentWindowGuards{
				DeliveryEnabled: true,
				PickupEnabled:   true,
			}),
			QuoteID:      serviceTestQuoteID,
			QuoteVersion: 7,
			Mode:         ModeDelivery,
		},
	)
	if err != nil {
		t.Fatalf("second ListCustomerWindows() error = %v", err)
	}

	if len(first.Windows) != 1 ||
		first.Windows[0].Snapshot.SlotID != availableTomorrow.Snapshot.SlotID {
		t.Fatalf("available windows = %#v, want only tomorrow preorder", first.Windows)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("deterministic results differ:\nfirst:  %#v\nsecond: %#v", first, second)
	}
	if store.materializeCalls != 2 {
		t.Fatalf("materialization calls = %d, want one per advisory read", store.materializeCalls)
	}
	if store.requests[0].Scope != scope || store.requests[1].Scope != scope {
		t.Fatalf("materialization scopes = %#v, want assigned scope %#v", store.requests, scope)
	}

	payload, err := json.Marshal(first)
	if err != nil {
		t.Fatalf("marshal customer result: %v", err)
	}
	for _, forbidden := range []string{
		"booked_count",
		"tenant_id",
		"store_id",
		"outlet_id",
		"audit_reference",
		"actor_id",
	} {
		if slices.Contains(serviceTestJSONKeys(payload), forbidden) {
			t.Fatalf("customer result contains forbidden field %q: %s", forbidden, payload)
		}
	}
}

func TestServiceListCustomerWindowsKolkataMidnightBoundary(t *testing.T) {
	t.Parallel()

	scope := serviceTestScope()
	tests := []struct {
		name       string
		now        time.Time
		serviceDay time.Time
	}{
		{
			name:       "one second before midnight includes tomorrow",
			now:        kolkataTime(2026, time.July, 20, 23, 59, 59),
			serviceDay: kolkataTime(2026, time.July, 21, 12, 0, 0),
		},
		{
			name:       "midnight advances today",
			now:        kolkataTime(2026, time.July, 21, 0, 0, 0),
			serviceDay: kolkataTime(2026, time.July, 22, 12, 0, 0),
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			slot := serviceTestSlot(
				"30000000-0000-4000-8000-000000000001",
				ModeDelivery,
				SlotOpen,
				test.serviceDay,
				1,
				0,
			)
			service := newServiceWithReadStore(
				fixedWindowClock{now: test.now},
				&fakeWindowReadStore{materialized: []Slot{slot}},
				&fakeQuoteFactsReader{
					facts: serviceTestQuoteFacts(scope, true, 7, true),
				},
				&recordingWindowObserver{},
			)

			result, err := service.ListCustomerWindows(
				context.Background(),
				CustomerWindowsQuery{
					Request: customerAuthorizedRequest(scope, FulfilmentWindowGuards{
						DeliveryEnabled: true,
					}),
					QuoteID:      serviceTestQuoteID,
					QuoteVersion: 7,
					Mode:         ModeDelivery,
				},
			)
			if err != nil {
				t.Fatalf("ListCustomerWindows() error = %v", err)
			}
			if len(result.Windows) != 1 ||
				result.Windows[0].Snapshot.LocalServiceDate !=
					test.serviceDay.In(mustServiceTestKolkata()).Format(time.DateOnly) {
				t.Fatalf("windows = %#v, want boundary service day", result.Windows)
			}
		})
	}
}

func TestServiceOperatorReadsRequireAssignedScopeCapabilityAndStablePages(t *testing.T) {
	t.Parallel()

	now := kolkataTime(2026, time.July, 20, 9, 0, 0)
	scope := serviceTestScope()
	auth := operatorAuthorizedRequest(scope)
	store := &fakeWindowReadStore{
		templates: []Template{
			serviceTestTemplate("40000000-0000-4000-8000-000000000003", ModePickup, 600, 3),
			serviceTestTemplate("40000000-0000-4000-8000-000000000001", ModeDelivery, 600, 1),
			serviceTestTemplate("40000000-0000-4000-8000-000000000002", ModeDelivery, 480, 2),
		},
		slots: []Slot{
			serviceTestSlot(
				"50000000-0000-4000-8000-000000000003",
				ModePickup,
				SlotOpen,
				kolkataTime(2026, time.July, 21, 10, 0, 0),
				5,
				2,
			),
			serviceTestSlot(
				"50000000-0000-4000-8000-000000000002",
				ModePickup,
				SlotOpen,
				kolkataTime(2026, time.July, 20, 10, 0, 0),
				4,
				1,
			),
			serviceTestSlot(
				"50000000-0000-4000-8000-000000000001",
				ModeDelivery,
				SlotOpen,
				kolkataTime(2026, time.July, 20, 10, 0, 0),
				3,
				2,
			),
		},
	}
	service := newServiceWithReadStore(
		fixedWindowClock{now: now},
		store,
		&fakeQuoteFactsReader{},
		&recordingWindowObserver{},
	)

	denied := auth
	denied.Capabilities = map[string]bool{}
	if _, err := service.ListOperatorWindows(
		context.Background(),
		OperatorWindowsQuery{
			Request: denied,
			Page:    PageRequest{Limit: 2},
		},
	); !errors.Is(err, ErrCapabilityDenied) {
		t.Fatalf("missing capability error = %v, want ErrCapabilityDenied", err)
	}
	if len(store.requests) != 0 {
		t.Fatalf("store requests after capability denial = %#v, want none", store.requests)
	}

	first, err := service.ListOperatorWindows(
		context.Background(),
		OperatorWindowsQuery{
			Request: auth,
			Page:    PageRequest{Limit: 2},
		},
	)
	if err != nil {
		t.Fatalf("first operator window page: %v", err)
	}
	second, err := service.ListOperatorWindows(
		context.Background(),
		OperatorWindowsQuery{
			Request: auth,
			Page: PageRequest{
				Limit:  2,
				Cursor: first.NextCursor,
			},
		},
	)
	if err != nil {
		t.Fatalf("second operator window page: %v", err)
	}
	if len(first.Items) != 2 || len(second.Items) != 1 || first.NextCursor == "" {
		t.Fatalf("window pages = %#v / %#v, want 2 then 1", first, second)
	}
	gotSlotOrder := []string{
		first.Items[0].Snapshot.SlotID,
		first.Items[1].Snapshot.SlotID,
		second.Items[0].Snapshot.SlotID,
	}
	wantSlotOrder := []string{
		"50000000-0000-4000-8000-000000000001",
		"50000000-0000-4000-8000-000000000002",
		"50000000-0000-4000-8000-000000000003",
	}
	if !slices.Equal(gotSlotOrder, wantSlotOrder) {
		t.Fatalf("slot order = %v, want %v", gotSlotOrder, wantSlotOrder)
	}
	if got := []int{
		first.Items[0].BookedCount,
		first.Items[1].BookedCount,
		second.Items[0].BookedCount,
	}; !slices.Equal(got, []int{2, 1, 2}) {
		t.Fatalf("safe booked counts = %v, want [2 1 2]", got)
	}

	templatePage, err := service.ListOperatorTemplates(
		context.Background(),
		OperatorTemplatesQuery{
			Request: auth,
			Page:    PageRequest{Limit: 3},
		},
	)
	if err != nil {
		t.Fatalf("operator template page: %v", err)
	}
	if got := []int{
		templatePage.Items[0].LocalStartMinute,
		templatePage.Items[1].LocalStartMinute,
		templatePage.Items[2].LocalStartMinute,
	}; !slices.Equal(got, []int{480, 600, 600}) {
		t.Fatalf("template order = %v, want local start then mode", got)
	}
	if got := []Mode{
		templatePage.Items[0].Mode,
		templatePage.Items[1].Mode,
		templatePage.Items[2].Mode,
	}; !slices.Equal(got, []Mode{ModeDelivery, ModeDelivery, ModePickup}) {
		t.Fatalf("template mode order = %v, want delivery before pickup at equal start", got)
	}

	for _, request := range store.requests {
		if request.Scope != scope {
			t.Fatalf("store request scope = %#v, want assigned scope %#v", request.Scope, scope)
		}
	}
	payload, err := json.Marshal(struct {
		Windows   OperatorWindowPage
		Templates OperatorTemplatePage
	}{
		Windows:   first,
		Templates: templatePage,
	})
	if err != nil {
		t.Fatalf("marshal operator pages: %v", err)
	}
	for _, forbidden := range []string{
		"tenant_id",
		"store_id",
		"outlet_id",
		"audit_reference",
		"actor_id",
	} {
		if slices.Contains(serviceTestJSONKeys(payload), forbidden) {
			t.Fatalf("operator result contains forbidden field %q: %s", forbidden, payload)
		}
	}
}

func TestServiceOperatorConfigurationGuardFailsClosed(t *testing.T) {
	t.Parallel()

	auth := operatorAuthorizedRequest(serviceTestScope())
	auth.Capabilities[CapabilityOwnerConfigure] = true
	auth.Guards.OperatorConfigEnabled = false

	service := newServiceWithReadStore(
		fixedWindowClock{now: kolkataTime(2026, time.July, 20, 9, 0, 0)},
		&fakeWindowReadStore{},
		&fakeQuoteFactsReader{},
		&recordingWindowObserver{},
	)
	if err := service.requireConfigurationAccess(auth); !errors.Is(err, ErrGuardDisabled) {
		t.Fatalf("disabled configuration access error = %v, want ErrGuardDisabled", err)
	}

	auth.Guards.OperatorConfigEnabled = true
	if err := service.requireConfigurationAccess(auth); err != nil {
		t.Fatalf("enabled configuration access error = %v", err)
	}
}

func TestServiceObserverIsBestEffortSafeAndCommitAware(t *testing.T) {
	t.Parallel()

	now := kolkataTime(2026, time.July, 20, 9, 0, 0)
	scope := serviceTestScope()
	slot := serviceTestSlot(
		"60000000-0000-4000-8000-000000000001",
		ModeDelivery,
		SlotOpen,
		now.Add(6*time.Hour),
		2,
		0,
	)
	materializeErr := errors.New("synthetic materialization failure")

	t.Run("materialization failure is observed without success", func(t *testing.T) {
		t.Parallel()

		observer := &recordingWindowObserver{}
		service := newServiceWithReadStore(
			fixedWindowClock{now: now},
			&fakeWindowReadStore{materializeErr: materializeErr},
			&fakeQuoteFactsReader{
				facts: serviceTestQuoteFacts(scope, true, 7, true),
			},
			observer,
		)
		_, err := service.ListCustomerWindows(
			context.Background(),
			CustomerWindowsQuery{
				Request: customerAuthorizedRequest(
					scope,
					FulfilmentWindowGuards{DeliveryEnabled: true},
				),
				QuoteID:      serviceTestQuoteID,
				QuoteVersion: 7,
				Mode:         ModeDelivery,
			},
		)
		if !errors.Is(err, materializeErr) {
			t.Fatalf("materialization error = %v, want synthetic error", err)
		}
		if observer.materializationFailures != 1 || len(observer.advisory) != 0 {
			t.Fatalf(
				"observer failures/advisory = %d/%#v, want 1/none",
				observer.materializationFailures,
				observer.advisory,
			)
		}
	})

	t.Run("observer panic cannot change advisory result", func(t *testing.T) {
		t.Parallel()

		service := newServiceWithReadStore(
			fixedWindowClock{now: now},
			&fakeWindowReadStore{materialized: []Slot{slot}},
			&fakeQuoteFactsReader{
				facts: serviceTestQuoteFacts(scope, true, 7, true),
			},
			&recordingWindowObserver{panicOnObserve: true},
		)
		result, err := service.ListCustomerWindows(
			context.Background(),
			CustomerWindowsQuery{
				Request: customerAuthorizedRequest(
					scope,
					FulfilmentWindowGuards{DeliveryEnabled: true},
				),
				QuoteID:      serviceTestQuoteID,
				QuoteVersion: 7,
				Mode:         ModeDelivery,
			},
		)
		if err != nil || len(result.Windows) != 1 {
			t.Fatalf("advisory result/error = %#v/%v, observer panic must be contained", result, err)
		}
	})

	t.Run("rolled back configuration emits no observation", func(t *testing.T) {
		t.Parallel()

		observer := &recordingWindowObserver{}
		service := newServiceWithReadStore(
			fixedWindowClock{now: now},
			&fakeWindowReadStore{},
			&fakeQuoteFactsReader{},
			observer,
		)
		service.observeConfiguration(
			ConfigurationActionCreateTemplate,
			MutationResultSucceeded,
			false,
		)
		if len(observer.configuration) != 0 {
			t.Fatalf("rollback observations = %#v, want none", observer.configuration)
		}
		service.observeConfiguration(
			ConfigurationActionCreateTemplate,
			MutationResultSucceeded,
			true,
		)
		if len(observer.configuration) != 1 {
			t.Fatalf("committed observations = %#v, want one", observer.configuration)
		}
	})

	t.Run("observer interface carries enums only", func(t *testing.T) {
		t.Parallel()

		observerType := reflect.TypeOf((*Observer)(nil)).Elem()
		wantInputs := map[string][]reflect.Type{
			"ObserveAdvisory": {
				reflect.TypeOf(Mode("")),
				reflect.TypeOf(AdvisoryResult("")),
			},
			"ObserveConfiguration": {
				reflect.TypeOf(ConfigurationAction("")),
				reflect.TypeOf(MutationResult("")),
			},
			"ObserveMaterializationFailure": {},
		}
		if observerType.NumMethod() != len(wantInputs) {
			t.Fatalf("Observer methods = %d, want %d closed methods", observerType.NumMethod(), len(wantInputs))
		}
		for name, inputs := range wantInputs {
			method, ok := observerType.MethodByName(name)
			if !ok {
				t.Fatalf("Observer is missing %s", name)
			}
			if method.Type.NumIn() != len(inputs) {
				t.Fatalf("%s inputs = %d, want %d", name, method.Type.NumIn(), len(inputs))
			}
			for index, want := range inputs {
				if got := method.Type.In(index); got != want {
					t.Fatalf("%s input %d = %v, want closed enum %v", name, index, got, want)
				}
			}
		}
	})
}

type fixedWindowClock struct {
	now time.Time
}

func (c fixedWindowClock) Now() time.Time {
	return c.now
}

type fakeWindowReadStore struct {
	materialized     []Slot
	templates        []Template
	slots            []Slot
	materializeErr   error
	listTemplatesErr error
	listSlotsErr     error

	materializeCalls int
	requests         []storeContext
}

func (s *fakeWindowReadStore) MaterializeHorizon(
	_ context.Context,
	request storeContext,
) ([]Slot, error) {
	s.materializeCalls++
	s.requests = append(s.requests, request)
	return slices.Clone(s.materialized), s.materializeErr
}

func (s *fakeWindowReadStore) ListTemplates(
	_ context.Context,
	request storeContext,
) ([]Template, error) {
	s.requests = append(s.requests, request)
	return slices.Clone(s.templates), s.listTemplatesErr
}

func (s *fakeWindowReadStore) ListSlots(
	_ context.Context,
	request storeContext,
) ([]Slot, error) {
	s.requests = append(s.requests, request)
	return slices.Clone(s.slots), s.listSlotsErr
}

type fakeQuoteFactsReader struct {
	facts QuoteWindowFacts
	err   error
}

func (r *fakeQuoteFactsReader) ReadQuoteWindowFacts(
	_ context.Context,
	_ AuthorizedRequest,
	_ string,
) (QuoteWindowFacts, error) {
	return r.facts, r.err
}

type advisoryObservation struct {
	mode   Mode
	result AdvisoryResult
}

type configurationObservation struct {
	action ConfigurationAction
	result MutationResult
}

type recordingWindowObserver struct {
	advisory                []advisoryObservation
	configuration           []configurationObservation
	materializationFailures int
	panicOnObserve          bool
}

func (o *recordingWindowObserver) ObserveAdvisory(mode Mode, result AdvisoryResult) {
	if o.panicOnObserve {
		panic("synthetic observer exporter failure")
	}
	o.advisory = append(o.advisory, advisoryObservation{mode: mode, result: result})
}

func (o *recordingWindowObserver) ObserveConfiguration(
	action ConfigurationAction,
	result MutationResult,
) {
	if o.panicOnObserve {
		panic("synthetic observer exporter failure")
	}
	o.configuration = append(
		o.configuration,
		configurationObservation{action: action, result: result},
	)
}

func (o *recordingWindowObserver) ObserveMaterializationFailure() {
	if o.panicOnObserve {
		panic("synthetic observer exporter failure")
	}
	o.materializationFailures++
}

const (
	serviceTestQuoteID = "70000000-0000-4000-8000-000000000001"
)

func customerAuthorizedRequest(
	scope tenantscope.Scope,
	guards FulfilmentWindowGuards,
) AuthorizedRequest {
	return AuthorizedRequest{
		Scope:     scope,
		ActorType: "customer",
		ActorID:   "sha256:customer-test",
		RequestID: "70000000-0000-4000-8000-000000000002",
		TraceID:   "70000000-0000-4000-8000-000000000003",
		Capabilities: map[string]bool{
			CapabilityCustomerRead: true,
		},
		Guards: guards,
	}
}

func operatorAuthorizedRequest(scope tenantscope.Scope) AuthorizedRequest {
	return AuthorizedRequest{
		Scope:     scope,
		ActorType: "operator",
		ActorID:   "sha256:operator-test",
		RequestID: "70000000-0000-4000-8000-000000000004",
		TraceID:   "70000000-0000-4000-8000-000000000005",
		Capabilities: map[string]bool{
			CapabilityOperatorRead: true,
		},
		Guards: FulfilmentWindowGuards{
			DeliveryEnabled:       true,
			PickupEnabled:         true,
			OperatorConfigEnabled: true,
		},
	}
}

func serviceTestQuoteFacts(
	scope tenantscope.Scope,
	owned bool,
	version int64,
	deliveryServiceable bool,
) QuoteWindowFacts {
	return QuoteWindowFacts{
		Scope:                 scope,
		QuoteID:               serviceTestQuoteID,
		QuoteVersion:          version,
		OwnedByActor:          owned,
		ServiceabilityVersion: 4,
		DeliveryServiceable:   deliveryServiceable,
	}
}

func serviceTestScope() tenantscope.Scope {
	return tenantscope.Scope{
		TenantID: "80000000-0000-4000-8000-000000000001",
		StoreID:  "80000000-0000-4000-8000-000000000002",
		OutletID: "80000000-0000-4000-8000-000000000003",
	}
}

func serviceTestSlot(
	slotID string,
	mode Mode,
	state SlotState,
	start time.Time,
	capacity int,
	bookedCount int,
) Slot {
	return Slot{
		TemplateID:      "90000000-0000-4000-8000-000000000001",
		TemplateVersion: 1,
		BookedCount:     bookedCount,
		Snapshot: WindowSnapshot{
			SlotID:           slotID,
			SlotVersion:      1,
			LocalServiceDate: start.In(mustServiceTestKolkata()).Format(time.DateOnly),
			StartsAt:         start.UTC(),
			EndsAt:           start.Add(2 * time.Hour).UTC(),
			Mode:             mode,
			Capacity:         capacity,
			CutoffAt:         start.Add(-time.Hour).UTC(),
			PickingReleaseAt: start.Add(-time.Hour).UTC(),
			State:            state,
			DisplayLabel: start.In(mustServiceTestKolkata()).Format("3:04 PM") +
				"-" +
				start.Add(2*time.Hour).In(mustServiceTestKolkata()).Format("3:04 PM"),
		},
	}
}

func serviceTestTemplate(
	templateID string,
	mode Mode,
	localStartMinute int,
	version int64,
) Template {
	return Template{
		TemplateID:            templateID,
		TenantID:              "hidden-tenant",
		StoreID:               "hidden-store",
		OutletID:              "hidden-outlet",
		Version:               version,
		Mode:                  mode,
		LocalStartMinute:      localStartMinute,
		DurationMinutes:       120,
		Capacity:              5,
		PreparationLeadMinute: 60,
		EffectiveFrom:         time.Date(2026, time.July, 20, 0, 0, 0, 0, time.UTC),
		State:                 TemplateEnabled,
		AuditReference:        "hidden-audit-reference",
	}
}

func kolkataTime(
	year int,
	month time.Month,
	day int,
	hour int,
	minute int,
	second int,
) time.Time {
	return time.Date(
		year,
		month,
		day,
		hour,
		minute,
		second,
		0,
		mustServiceTestKolkata(),
	)
}

func mustServiceTestKolkata() *time.Location {
	location, err := time.LoadLocation(outletTimezone)
	if err != nil {
		panic(err)
	}
	return location
}

func assertServiceProblem(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || err.Error() != want {
		t.Fatalf("problem error = %v, want %q", err, want)
	}
}

func serviceTestJSONKeys(payload []byte) []string {
	var value any
	if err := json.Unmarshal(payload, &value); err != nil {
		panic(err)
	}
	keys := make([]string, 0)
	var walk func(any)
	walk = func(current any) {
		switch typed := current.(type) {
		case map[string]any:
			for key, child := range typed {
				keys = append(keys, key)
				walk(child)
			}
		case []any:
			for _, child := range typed {
				walk(child)
			}
		}
	}
	walk(value)
	return keys
}
