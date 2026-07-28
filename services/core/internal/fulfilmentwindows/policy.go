package fulfilmentwindows

import (
	"fmt"
	"time"
)

const outletTimezone = "Asia/Kolkata"

const (
	ProblemDisabled              = "fulfilment_window.disabled"
	ProblemPickupDisabled        = "fulfilment_window.pickup_disabled"
	ProblemQuoteStale            = "fulfilment_window.quote_stale"
	ProblemUnserviceable         = "fulfilment_window.unserviceable"
	ProblemFull                  = "fulfilment_window.full"
	ProblemCutoffPassed          = "fulfilment_window.cutoff_passed" // #nosec G101 -- public problem code, not credential material.
	ProblemVersionConflict       = "fulfilment_window.version_conflict"
	ProblemClosed                = "fulfilment_window.closed"
	ProblemOutsideBookingHorizon = "fulfilment_window.outside_booking_horizon"
)

type Mode string

const (
	ModeDelivery Mode = "delivery"
	ModePickup   Mode = "pickup"
)

type SlotState string

const (
	SlotOpen     SlotState = "open"
	SlotClosed   SlotState = "closed"
	SlotDisabled SlotState = "disabled"
)

type BookingState string

const (
	BookingActive   BookingState = "active"
	BookingReleased BookingState = "released"
)

type ReleaseReason string

const (
	ReleasePaymentExpired      ReleaseReason = "payment_expired"
	ReleaseCustomerCancelled   ReleaseReason = "customer_cancelled_pre_pick"
	ReleaseAllLinesUnavailable ReleaseReason = "all_lines_unavailable"
)

type WindowSnapshot struct {
	SlotID           string    `json:"slot_id"`
	SlotVersion      int64     `json:"slot_version"`
	LocalServiceDate string    `json:"local_service_date"`
	StartsAt         time.Time `json:"starts_at"`
	EndsAt           time.Time `json:"ends_at"`
	Mode             Mode      `json:"mode"`
	Capacity         int       `json:"capacity"`
	CutoffAt         time.Time `json:"cutoff_at"`
	PickingReleaseAt time.Time `json:"picking_release_at"`
	State            SlotState `json:"state"`
	DisplayLabel     string    `json:"display_label"`
}

type WindowSelection struct {
	SlotID      string `json:"slot_id"`
	SlotVersion int64  `json:"slot_version"`
	Mode        Mode   `json:"mode"`
}

type CurrentSelectionFacts struct {
	QuoteVersion          int64  `json:"quote_version"`
	SlotID                string `json:"slot_id"`
	SlotVersion           int64  `json:"slot_version"`
	Mode                  Mode   `json:"mode"`
	ServiceabilityVersion int64  `json:"serviceability_version,omitempty"`
	DeliveryServiceable   bool   `json:"delivery_serviceable"`
}

type AdmissionFacts struct {
	NowAfterLock                 time.Time       `json:"now_after_lock"`
	OutletTimezone               string          `json:"outlet_timezone"`
	Quoted                       WindowSelection `json:"quoted"`
	QuotedQuoteVersion           int64           `json:"quoted_quote_version"`
	QuotedServiceabilityVersion  int64           `json:"quoted_serviceability_version"`
	CurrentQuoteVersion          int64           `json:"current_quote_version"`
	CurrentServiceabilityVersion int64           `json:"current_serviceability_version"`
	DeliveryServiceable          bool            `json:"delivery_serviceable"`
	DeliveryEnabled              bool            `json:"delivery_enabled"`
	PickupEnabled                bool            `json:"pickup_enabled"`
	BookedCount                  int             `json:"booked_count"`
	Slot                         WindowSnapshot  `json:"slot"`
}

type AdmissionDecision struct {
	Accepted     bool                   `json:"accepted"`
	ProblemCode  string                 `json:"problem_code,omitempty"`
	CurrentFacts *CurrentSelectionFacts `json:"current_facts,omitempty"`
}

type ReleaseFacts struct {
	BookingState BookingState  `json:"booking_state"`
	Legal        bool          `json:"legal"`
	Reason       ReleaseReason `json:"reason"`
}

type ReleaseDecision struct {
	Decrement bool `json:"decrement"`
	Replay    bool `json:"replay"`
}

type ValidationError struct {
	Field  string
	Reason string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Reason)
}

func FreezeWindow(
	serviceDate time.Time,
	localStartMinute int,
	capacity int,
	preparationLead time.Duration,
	mode Mode,
) (WindowSnapshot, error) {
	if localStartMinute < 0 || localStartMinute > 22*60 {
		return WindowSnapshot{}, invalid("local_start_minute", "must be between 0 and 1320")
	}
	if capacity < 0 {
		return WindowSnapshot{}, invalid("capacity", "must be nonnegative")
	}
	if preparationLead < 0 {
		return WindowSnapshot{}, invalid("preparation_lead", "must be nonnegative")
	}
	if !validMode(mode) {
		return WindowSnapshot{}, invalid("mode", "must be delivery or pickup")
	}

	location, err := time.LoadLocation(outletTimezone)
	if err != nil {
		return WindowSnapshot{}, fmt.Errorf("load outlet timezone: %w", err)
	}
	year, month, day := serviceDate.Date()
	startsAt := time.Date(
		year,
		month,
		day,
		localStartMinute/60,
		localStartMinute%60,
		0,
		0,
		location,
	)
	endsAt := startsAt.Add(2 * time.Hour)

	return WindowSnapshot{
		LocalServiceDate: startsAt.Format(time.DateOnly),
		StartsAt:         startsAt.UTC(),
		EndsAt:           endsAt.UTC(),
		Mode:             mode,
		Capacity:         capacity,
		CutoffAt:         startsAt.Add(-preparationLead).UTC(),
		PickingReleaseAt: startsAt.Add(-time.Hour).UTC(),
		State:            SlotOpen,
		DisplayLabel:     startsAt.Format("3:04 PM") + "-" + endsAt.Format("3:04 PM"),
	}, nil
}

func InBookingHorizon(nowUTC time.Time, localServiceDate string, timezone string) (bool, error) {
	if nowUTC.IsZero() {
		return false, invalid("now", "must be set")
	}
	if timezone != outletTimezone {
		return false, invalid("outlet_timezone", "must be Asia/Kolkata")
	}
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return false, invalid("outlet_timezone", "must be a known timezone")
	}
	serviceDate, err := time.ParseInLocation(time.DateOnly, localServiceDate, location)
	if err != nil || serviceDate.Format(time.DateOnly) != localServiceDate {
		return false, invalid("local_service_date", "must be YYYY-MM-DD")
	}
	nowLocal := nowUTC.In(location)
	today := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, location)
	return serviceDate.Equal(today) || serviceDate.Equal(today.AddDate(0, 0, 1)), nil
}

func DecideAdmission(facts AdmissionFacts) (AdmissionDecision, error) {
	if err := validateAdmissionFacts(facts); err != nil {
		return AdmissionDecision{}, err
	}

	switch facts.Quoted.Mode {
	case ModeDelivery:
		if !facts.DeliveryEnabled {
			return rejection(ProblemDisabled, nil), nil
		}
	case ModePickup:
		if !facts.PickupEnabled {
			return rejection(ProblemPickupDisabled, nil), nil
		}
	}

	current := currentSelectionFacts(facts)
	if facts.QuotedQuoteVersion != facts.CurrentQuoteVersion ||
		facts.Quoted.SlotID != facts.Slot.SlotID ||
		facts.Quoted.Mode != facts.Slot.Mode ||
		(facts.Quoted.Mode == ModeDelivery &&
			facts.QuotedServiceabilityVersion != facts.CurrentServiceabilityVersion) {
		return rejection(ProblemQuoteStale, &current), nil
	}
	if facts.Quoted.Mode == ModeDelivery && !facts.DeliveryServiceable {
		return rejection(ProblemUnserviceable, &current), nil
	}

	inHorizon, err := InBookingHorizon(
		facts.NowAfterLock,
		facts.Slot.LocalServiceDate,
		facts.OutletTimezone,
	)
	if err != nil {
		return AdmissionDecision{}, err
	}
	if !inHorizon {
		return rejection(ProblemOutsideBookingHorizon, nil), nil
	}
	if facts.Slot.State == SlotDisabled {
		return rejection(ProblemDisabled, nil), nil
	}
	if facts.Slot.State == SlotClosed {
		return rejection(ProblemClosed, nil), nil
	}
	if facts.Quoted.SlotVersion != facts.Slot.SlotVersion {
		return rejection(ProblemVersionConflict, nil), nil
	}
	if !facts.NowAfterLock.Before(facts.Slot.CutoffAt) {
		return rejection(ProblemCutoffPassed, nil), nil
	}
	if facts.BookedCount >= facts.Slot.Capacity {
		return rejection(ProblemFull, nil), nil
	}
	return AdmissionDecision{Accepted: true}, nil
}

func DecideRelease(facts ReleaseFacts) (ReleaseDecision, error) {
	if !validBookingState(facts.BookingState) {
		return ReleaseDecision{}, invalid("booking_state", "must be active or released")
	}
	if !validReleaseReason(facts.Reason) {
		return ReleaseDecision{}, invalid("reason", "release reason is not accepted")
	}
	if facts.BookingState == BookingReleased {
		return ReleaseDecision{Replay: true}, nil
	}
	if !facts.Legal {
		return ReleaseDecision{}, invalid("legal", "release transition is not legal")
	}
	return ReleaseDecision{Decrement: true}, nil
}

func validateAdmissionFacts(facts AdmissionFacts) error {
	if facts.NowAfterLock.IsZero() {
		return invalid("now_after_lock", "must be set")
	}
	if facts.OutletTimezone != outletTimezone {
		return invalid("outlet_timezone", "must be Asia/Kolkata")
	}
	if facts.Quoted.SlotID == "" || facts.Slot.SlotID == "" {
		return invalid("slot_id", "must be set")
	}
	if !validMode(facts.Quoted.Mode) || !validMode(facts.Slot.Mode) {
		return invalid("mode", "must be delivery or pickup")
	}
	if !validSlotState(facts.Slot.State) {
		return invalid("slot_state", "must be open, closed, or disabled")
	}
	if facts.Quoted.SlotVersion <= 0 || facts.Slot.SlotVersion <= 0 {
		return invalid("slot_version", "must be positive")
	}
	if facts.QuotedQuoteVersion <= 0 || facts.CurrentQuoteVersion <= 0 {
		return invalid("quote_version", "must be positive")
	}
	if facts.Quoted.Mode == ModeDelivery &&
		(facts.QuotedServiceabilityVersion <= 0 || facts.CurrentServiceabilityVersion <= 0) {
		return invalid("serviceability_version", "must be positive for delivery")
	}
	if facts.Quoted.Mode == ModePickup &&
		(facts.QuotedServiceabilityVersion < 0 || facts.CurrentServiceabilityVersion < 0) {
		return invalid("serviceability_version", "must be nonnegative for pickup")
	}
	if facts.Slot.Capacity < 0 {
		return invalid("capacity", "must be nonnegative")
	}
	if facts.BookedCount < 0 || facts.BookedCount > facts.Slot.Capacity {
		return invalid("booked_count", "must be between zero and capacity")
	}
	if facts.Slot.StartsAt.IsZero() ||
		facts.Slot.EndsAt.Sub(facts.Slot.StartsAt) != 2*time.Hour {
		return invalid("slot_time", "must describe one two-hour window")
	}
	location, err := time.LoadLocation(facts.OutletTimezone)
	if err != nil {
		return invalid("outlet_timezone", "must be a known timezone")
	}
	if facts.Slot.StartsAt.In(location).Format(time.DateOnly) != facts.Slot.LocalServiceDate {
		return invalid("local_service_date", "must match the window start date")
	}
	if facts.Slot.CutoffAt.IsZero() || facts.Slot.CutoffAt.After(facts.Slot.StartsAt) {
		return invalid("cutoff_at", "must be at or before window start")
	}
	if !facts.Slot.PickingReleaseAt.Equal(facts.Slot.StartsAt.Add(-time.Hour)) {
		return invalid("picking_release_at", "must be one hour before window start")
	}
	if _, err := InBookingHorizon(
		facts.NowAfterLock,
		facts.Slot.LocalServiceDate,
		facts.OutletTimezone,
	); err != nil {
		return err
	}
	return nil
}

func currentSelectionFacts(facts AdmissionFacts) CurrentSelectionFacts {
	return CurrentSelectionFacts{
		QuoteVersion:          facts.CurrentQuoteVersion,
		SlotID:                facts.Slot.SlotID,
		SlotVersion:           facts.Slot.SlotVersion,
		Mode:                  facts.Slot.Mode,
		ServiceabilityVersion: facts.CurrentServiceabilityVersion,
		DeliveryServiceable:   facts.DeliveryServiceable,
	}
}

func rejection(problemCode string, current *CurrentSelectionFacts) AdmissionDecision {
	return AdmissionDecision{
		ProblemCode:  problemCode,
		CurrentFacts: current,
	}
}

func validMode(mode Mode) bool {
	return mode == ModeDelivery || mode == ModePickup
}

func validSlotState(state SlotState) bool {
	return state == SlotOpen || state == SlotClosed || state == SlotDisabled
}

func validBookingState(state BookingState) bool {
	return state == BookingActive || state == BookingReleased
}

func validReleaseReason(reason ReleaseReason) bool {
	switch reason {
	case ReleasePaymentExpired, ReleaseCustomerCancelled, ReleaseAllLinesUnavailable:
		return true
	default:
		return false
	}
}

func invalid(field, reason string) error {
	return ValidationError{Field: field, Reason: reason}
}
