package fulfilmentwindows

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/tenantscope"
)

const (
	CapabilityCustomerRead   = "fulfilment_windows.customer.read"
	CapabilityOperatorRead   = "fulfilment_windows.operator.read"
	CapabilityOwnerConfigure = "fulfilment_windows.owner.configure"
	CapabilityOperatorClose  = "fulfilment_windows.operator.close"
)

var (
	ErrCapabilityDenied = errors.New("fulfilment window capability denied")
	ErrGuardDisabled    = errors.New("fulfilment window guard disabled")
)

type FulfilmentWindowGuards struct {
	DeliveryEnabled       bool
	PickupEnabled         bool
	OperatorConfigEnabled bool
}

type AuthorizedRequest struct {
	Scope        tenantscope.Scope
	ActorType    string
	ActorID      string
	RequestID    string
	TraceID      string
	Capabilities map[string]bool
	Guards       FulfilmentWindowGuards
}

type Clock interface {
	Now() time.Time
}

type systemClock struct{}

func (systemClock) Now() time.Time {
	return time.Now().UTC()
}

type QuoteWindowFacts struct {
	Scope                 tenantscope.Scope
	QuoteID               string
	QuoteVersion          int64
	OwnedByActor          bool
	ServiceabilityVersion int64
	DeliveryServiceable   bool
}

type QuoteFactsReader interface {
	ReadQuoteWindowFacts(context.Context, AuthorizedRequest, string) (QuoteWindowFacts, error)
}

type AdvisoryResult string

const (
	AdvisoryResultAvailable   AdvisoryResult = "available"
	AdvisoryResultUnavailable AdvisoryResult = "unavailable"
)

type ConfigurationAction string

const (
	ConfigurationActionCreateTemplate ConfigurationAction = "create_template"
	ConfigurationActionCloseWindow    ConfigurationAction = "close_window"
)

type MutationResult string

const (
	MutationResultSucceeded MutationResult = "succeeded"
	MutationResultReplayed  MutationResult = "replayed"
	MutationResultRejected  MutationResult = "rejected"
)

type Observer interface {
	ObserveAdvisory(Mode, AdvisoryResult)
	ObserveConfiguration(ConfigurationAction, MutationResult)
	ObserveMaterializationFailure()
}

type windowReadStore interface {
	MaterializeHorizon(context.Context, storeContext) ([]Slot, error)
	ListTemplates(context.Context, storeContext) ([]Template, error)
	ListSlots(context.Context, storeContext) ([]Slot, error)
}

type Service struct {
	clock            Clock
	database         db.Beginner
	store            windowReadStore
	quoteFacts       QuoteFactsReader
	idempotencyStore *idempotency.PostgresStore
	auditWriter      audit.TxWriter
	observer         Observer
}

func NewService(
	clock Clock,
	database db.Beginner,
	quoteFacts QuoteFactsReader,
	idempotencyStore *idempotency.PostgresStore,
	auditWriter audit.TxWriter,
	observer Observer,
) *Service {
	if clock == nil {
		clock = systemClock{}
	}
	return &Service{
		clock:            clock,
		database:         database,
		store:            newPostgresStore(database),
		quoteFacts:       quoteFacts,
		idempotencyStore: idempotencyStore,
		auditWriter:      auditWriter,
		observer:         observer,
	}
}

func newServiceWithReadStore(
	clock Clock,
	store windowReadStore,
	quoteFacts QuoteFactsReader,
	observer Observer,
) *Service {
	if clock == nil {
		clock = systemClock{}
	}
	return &Service{
		clock:      clock,
		store:      store,
		quoteFacts: quoteFacts,
		observer:   observer,
	}
}

type CustomerWindowsQuery struct {
	Request      AuthorizedRequest
	QuoteID      string
	QuoteVersion int64
	Mode         Mode
}

type CustomerWindow struct {
	Snapshot WindowSnapshot `json:"snapshot"`
}

type CustomerWindowsResult struct {
	Windows      []CustomerWindow `json:"windows"`
	QuoteVersion int64            `json:"quote_version"`
	Advisory     bool             `json:"advisory"`
}

func (s *Service) ListCustomerWindows(
	ctx context.Context,
	query CustomerWindowsQuery,
) (CustomerWindowsResult, error) {
	if err := validateAuthorizedRequest(query.Request); err != nil {
		return CustomerWindowsResult{}, err
	}
	if !query.Request.Capabilities[CapabilityCustomerRead] {
		return CustomerWindowsResult{}, ErrCapabilityDenied
	}
	if !canonicalUUID(query.QuoteID) || query.QuoteVersion < 0 || !validMode(query.Mode) {
		return CustomerWindowsResult{}, invalid("customer_windows_query", "quote and mode must be valid")
	}
	switch query.Mode {
	case ModeDelivery:
		if !query.Request.Guards.DeliveryEnabled {
			return CustomerWindowsResult{}, ErrGuardDisabled
		}
	case ModePickup:
		if !query.Request.Guards.PickupEnabled {
			return CustomerWindowsResult{}, ErrGuardDisabled
		}
	}
	if s == nil || s.quoteFacts == nil || s.store == nil || s.clock == nil {
		return CustomerWindowsResult{}, idempotency.ErrStoreUnavailable
	}

	facts, err := s.quoteFacts.ReadQuoteWindowFacts(ctx, query.Request, query.QuoteID)
	if err != nil {
		return CustomerWindowsResult{}, err
	}
	if !facts.OwnedByActor ||
		facts.Scope != query.Request.Scope ||
		facts.QuoteID != query.QuoteID ||
		(query.QuoteVersion > 0 && facts.QuoteVersion != query.QuoteVersion) {
		return CustomerWindowsResult{}, errors.New(ProblemQuoteStale)
	}
	if query.Mode == ModeDelivery && !facts.DeliveryServiceable {
		return CustomerWindowsResult{}, errors.New(ProblemUnserviceable)
	}

	slots, err := s.store.MaterializeHorizon(ctx, query.Request.storeContext())
	if err != nil {
		s.observeMaterializationFailure()
		return CustomerWindowsResult{}, err
	}
	now := s.clock.Now().UTC()
	windows := make([]CustomerWindow, 0, len(slots))
	for _, slot := range slots {
		if slot.Snapshot.Mode != query.Mode ||
			slot.Snapshot.State != SlotOpen ||
			!now.Before(slot.Snapshot.CutoffAt) ||
			slot.BookedCount >= slot.Snapshot.Capacity {
			continue
		}
		inHorizon, err := InBookingHorizon(now, slot.Snapshot.LocalServiceDate, outletTimezone)
		if err != nil {
			return CustomerWindowsResult{}, err
		}
		if !inHorizon {
			continue
		}
		windows = append(windows, CustomerWindow{Snapshot: slot.Snapshot})
	}
	sort.Slice(windows, func(i, j int) bool {
		left, right := windows[i].Snapshot, windows[j].Snapshot
		if left.LocalServiceDate != right.LocalServiceDate {
			return left.LocalServiceDate < right.LocalServiceDate
		}
		if !left.StartsAt.Equal(right.StartsAt) {
			return left.StartsAt.Before(right.StartsAt)
		}
		return left.Mode < right.Mode
	})
	result := CustomerWindowsResult{
		Windows:      windows,
		QuoteVersion: facts.QuoteVersion,
		Advisory:     true,
	}
	observation := AdvisoryResultUnavailable
	if len(windows) > 0 {
		observation = AdvisoryResultAvailable
	}
	s.observeAdvisory(query.Mode, observation)
	return result, nil
}

type PageRequest struct {
	Limit  int
	Cursor string
}

type OperatorWindowsQuery struct {
	Request AuthorizedRequest
	Page    PageRequest
}

type OperatorWindow struct {
	Snapshot    WindowSnapshot `json:"snapshot"`
	BookedCount int            `json:"booked_count"`
}

type OperatorWindowPage struct {
	Items      []OperatorWindow `json:"items"`
	NextCursor string           `json:"next_cursor,omitempty"`
}

func (s *Service) ListOperatorWindows(
	ctx context.Context,
	query OperatorWindowsQuery,
) (OperatorWindowPage, error) {
	if err := requireCapability(query.Request, CapabilityOperatorRead); err != nil {
		return OperatorWindowPage{}, err
	}
	if s == nil || s.store == nil {
		return OperatorWindowPage{}, idempotency.ErrStoreUnavailable
	}
	slots, err := s.store.ListSlots(ctx, query.Request.storeContext())
	if err != nil {
		return OperatorWindowPage{}, err
	}
	sort.Slice(slots, func(i, j int) bool {
		left, right := slots[i].Snapshot, slots[j].Snapshot
		if left.LocalServiceDate != right.LocalServiceDate {
			return left.LocalServiceDate < right.LocalServiceDate
		}
		if !left.StartsAt.Equal(right.StartsAt) {
			return left.StartsAt.Before(right.StartsAt)
		}
		return left.Mode < right.Mode
	})
	items := make([]OperatorWindow, len(slots))
	for index, slot := range slots {
		items[index] = OperatorWindow{
			Snapshot:    slot.Snapshot,
			BookedCount: slot.BookedCount,
		}
	}
	start, end, next, err := pageBounds(query.Page, len(items))
	if err != nil {
		return OperatorWindowPage{}, err
	}
	return OperatorWindowPage{Items: items[start:end], NextCursor: next}, nil
}

type OperatorTemplatesQuery struct {
	Request AuthorizedRequest
	Page    PageRequest
}

type OperatorTemplate struct {
	TemplateID            string        `json:"template_id"`
	Version               int64         `json:"version"`
	Mode                  Mode          `json:"mode"`
	LocalStartMinute      int           `json:"local_start_minute"`
	DurationMinutes       int           `json:"duration_minutes"`
	Capacity              int           `json:"capacity"`
	PreparationLeadMinute int           `json:"preparation_lead_minutes"`
	EffectiveFrom         time.Time     `json:"effective_from"`
	EffectiveTo           *time.Time    `json:"effective_to,omitempty"`
	State                 TemplateState `json:"state"`
}

type OperatorTemplatePage struct {
	Items      []OperatorTemplate `json:"items"`
	NextCursor string             `json:"next_cursor,omitempty"`
}

func (s *Service) ListOperatorTemplates(
	ctx context.Context,
	query OperatorTemplatesQuery,
) (OperatorTemplatePage, error) {
	if err := requireCapability(query.Request, CapabilityOperatorRead); err != nil {
		return OperatorTemplatePage{}, err
	}
	if s == nil || s.store == nil {
		return OperatorTemplatePage{}, idempotency.ErrStoreUnavailable
	}
	templates, err := s.store.ListTemplates(ctx, query.Request.storeContext())
	if err != nil {
		return OperatorTemplatePage{}, err
	}
	sort.Slice(templates, func(i, j int) bool {
		left, right := templates[i], templates[j]
		if left.LocalStartMinute != right.LocalStartMinute {
			return left.LocalStartMinute < right.LocalStartMinute
		}
		if left.Mode != right.Mode {
			return left.Mode < right.Mode
		}
		if !left.EffectiveFrom.Equal(right.EffectiveFrom) {
			return left.EffectiveFrom.Before(right.EffectiveFrom)
		}
		return left.Version < right.Version
	})
	items := make([]OperatorTemplate, len(templates))
	for index, template := range templates {
		items[index] = safeOperatorTemplate(template)
	}
	start, end, next, err := pageBounds(query.Page, len(items))
	if err != nil {
		return OperatorTemplatePage{}, err
	}
	return OperatorTemplatePage{Items: items[start:end], NextCursor: next}, nil
}

func safeOperatorTemplate(template Template) OperatorTemplate {
	return OperatorTemplate{
		TemplateID:            template.TemplateID,
		Version:               template.Version,
		Mode:                  template.Mode,
		LocalStartMinute:      template.LocalStartMinute,
		DurationMinutes:       template.DurationMinutes,
		Capacity:              template.Capacity,
		PreparationLeadMinute: template.PreparationLeadMinute,
		EffectiveFrom:         template.EffectiveFrom,
		EffectiveTo:           template.EffectiveTo,
		State:                 template.State,
	}
}

func pageBounds(page PageRequest, length int) (int, int, string, error) {
	limit := page.Limit
	if limit == 0 {
		limit = 50
	}
	if limit < 1 || limit > 100 {
		return 0, 0, "", invalid("page.limit", "must be between 1 and 100")
	}
	start := 0
	if page.Cursor != "" {
		parsed, err := strconv.Atoi(page.Cursor)
		if err != nil || parsed < 0 || parsed > length {
			return 0, 0, "", invalid("page.cursor", "must be a valid returned cursor")
		}
		start = parsed
	}
	end := min(start+limit, length)
	next := ""
	if end < length {
		next = strconv.Itoa(end)
	}
	return start, end, next, nil
}

func (s *Service) requireConfigurationAccess(request AuthorizedRequest) error {
	if err := requireCapability(request, CapabilityOwnerConfigure); err != nil {
		return err
	}
	if !request.Guards.OperatorConfigEnabled {
		return ErrGuardDisabled
	}
	return nil
}

func requireCapability(request AuthorizedRequest, capability string) error {
	if err := validateAuthorizedRequest(request); err != nil {
		return err
	}
	if !request.Capabilities[capability] {
		return ErrCapabilityDenied
	}
	return nil
}

func validateAuthorizedRequest(request AuthorizedRequest) error {
	if !request.Scope.CanonicalUUIDs() {
		return invalid("scope", "tenant, store, and outlet must be canonical non-nil UUIDs")
	}
	if !canonicalUUID(request.RequestID) {
		return invalid("request_id", "must be a canonical non-nil UUID")
	}
	if strings.TrimSpace(request.ActorType) == "" || strings.TrimSpace(request.ActorID) == "" {
		return invalid("actor", "type and id must be set")
	}
	return nil
}

func (request AuthorizedRequest) storeContext() storeContext {
	return storeContext{
		Scope:     request.Scope,
		RequestID: request.RequestID,
		ActorID:   request.ActorID,
	}
}

func (s *Service) observeAdvisory(mode Mode, result AdvisoryResult) {
	if s == nil || s.observer == nil {
		return
	}
	safelyObserve(func() {
		s.observer.ObserveAdvisory(mode, result)
	})
}

func (s *Service) observeConfiguration(
	action ConfigurationAction,
	result MutationResult,
	committed bool,
) {
	if !committed || s == nil || s.observer == nil {
		return
	}
	safelyObserve(func() {
		s.observer.ObserveConfiguration(action, result)
	})
}

func (s *Service) observeMaterializationFailure() {
	if s == nil || s.observer == nil {
		return
	}
	safelyObserve(s.observer.ObserveMaterializationFailure)
}

func safelyObserve(observe func()) {
	defer func() {
		_ = recover()
	}()
	observe()
}
