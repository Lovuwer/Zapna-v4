package fulfilmentwindows

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestFreezeWindow(t *testing.T) {
	serviceDate := time.Date(2026, time.July, 20, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name            string
		startMinute     int
		capacity        int
		preparationLead time.Duration
		mode            Mode
		wantStart       string
		wantEnd         string
		wantCutoff      string
		wantPicking     string
		wantLabel       string
		wantErr         bool
	}{
		{
			name:            "midnight delivery",
			startMinute:     0,
			capacity:        10,
			preparationLead: time.Hour,
			mode:            ModeDelivery,
			wantStart:       "2026-07-19T18:30:00Z",
			wantEnd:         "2026-07-19T20:30:00Z",
			wantCutoff:      "2026-07-19T17:30:00Z",
			wantPicking:     "2026-07-19T17:30:00Z",
			wantLabel:       "12:00 AM-2:00 AM",
		},
		{
			name:            "latest pickup window",
			startMinute:     22 * 60,
			capacity:        4,
			preparationLead: time.Hour,
			mode:            ModePickup,
			wantStart:       "2026-07-20T16:30:00Z",
			wantEnd:         "2026-07-20T18:30:00Z",
			wantCutoff:      "2026-07-20T15:30:00Z",
			wantPicking:     "2026-07-20T15:30:00Z",
			wantLabel:       "10:00 PM-12:00 AM",
		},
		{
			name:            "custom preparation lead does not change picking lead",
			startMinute:     15 * 60,
			capacity:        1,
			preparationLead: 30 * time.Minute,
			mode:            ModeDelivery,
			wantStart:       "2026-07-20T09:30:00Z",
			wantEnd:         "2026-07-20T11:30:00Z",
			wantCutoff:      "2026-07-20T09:00:00Z",
			wantPicking:     "2026-07-20T08:30:00Z",
			wantLabel:       "3:00 PM-5:00 PM",
		},
		{name: "rejects 23:00", startMinute: 23 * 60, capacity: 1, preparationLead: time.Hour, mode: ModeDelivery, wantErr: true},
		{name: "rejects negative minute", startMinute: -1, capacity: 1, preparationLead: time.Hour, mode: ModeDelivery, wantErr: true},
		{name: "rejects negative capacity", startMinute: 0, capacity: -1, preparationLead: time.Hour, mode: ModeDelivery, wantErr: true},
		{name: "rejects negative preparation lead", startMinute: 0, capacity: 1, preparationLead: -time.Minute, mode: ModeDelivery, wantErr: true},
		{name: "rejects unknown mode", startMinute: 0, capacity: 1, preparationLead: time.Hour, mode: Mode("express"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FreezeWindow(serviceDate, tt.startMinute, tt.capacity, tt.preparationLead, tt.mode)
			if tt.wantErr {
				if err == nil {
					t.Fatal("FreezeWindow() error = nil, want validation error")
				}
				return
			}
			if err != nil {
				t.Fatalf("FreezeWindow() error = %v", err)
			}
			if got.LocalServiceDate != "2026-07-20" {
				t.Errorf("LocalServiceDate = %q, want 2026-07-20", got.LocalServiceDate)
			}
			assertRFC3339(t, "StartsAt", got.StartsAt, tt.wantStart)
			assertRFC3339(t, "EndsAt", got.EndsAt, tt.wantEnd)
			assertRFC3339(t, "CutoffAt", got.CutoffAt, tt.wantCutoff)
			assertRFC3339(t, "PickingReleaseAt", got.PickingReleaseAt, tt.wantPicking)
			if got.EndsAt.Sub(got.StartsAt) != 2*time.Hour {
				t.Errorf("duration = %s, want 2h", got.EndsAt.Sub(got.StartsAt))
			}
			if got.DisplayLabel != tt.wantLabel {
				t.Errorf("DisplayLabel = %q, want %q", got.DisplayLabel, tt.wantLabel)
			}
			if got.Capacity != tt.capacity || got.Mode != tt.mode || got.State != SlotOpen {
				t.Errorf("frozen facts = %#v, want capacity=%d mode=%q state=%q", got, tt.capacity, tt.mode, SlotOpen)
			}
		})
	}
}

func TestFreezeWindowTreatsServiceDateAsDateOnly(t *testing.T) {
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	serviceDate := time.Date(2026, time.July, 20, 23, 0, 0, 0, newYork)
	got, err := FreezeWindow(serviceDate, 0, 1, time.Hour, ModeDelivery)
	if err != nil {
		t.Fatal(err)
	}
	if got.LocalServiceDate != "2026-07-20" {
		t.Errorf("LocalServiceDate = %q, want date-only input 2026-07-20", got.LocalServiceDate)
	}
}

func TestInBookingHorizon(t *testing.T) {
	tests := []struct {
		name        string
		now         string
		serviceDate string
		want        bool
		wantErr     bool
	}{
		{name: "Kolkata midnight includes today", now: "2026-07-19T18:30:00Z", serviceDate: "2026-07-20", want: true},
		{name: "Kolkata midnight includes tomorrow", now: "2026-07-19T18:30:00Z", serviceDate: "2026-07-21", want: true},
		{name: "Kolkata 23:59:59 includes today", now: "2026-07-20T18:29:59Z", serviceDate: "2026-07-20", want: true},
		{name: "Kolkata 23:59:59 includes tomorrow", now: "2026-07-20T18:29:59Z", serviceDate: "2026-07-21", want: true},
		{name: "rejects yesterday", now: "2026-07-20T18:29:59Z", serviceDate: "2026-07-19", want: false},
		{name: "rejects day after tomorrow", now: "2026-07-20T18:29:59Z", serviceDate: "2026-07-22", want: false},
		{name: "rejects malformed date", now: "2026-07-20T18:29:59Z", serviceDate: "20-07-2026", wantErr: true},
		{name: "rejects unknown timezone", now: "2026-07-20T18:29:59Z", serviceDate: "2026-07-20", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			timezone := "Asia/Kolkata"
			if tt.name == "rejects unknown timezone" {
				timezone = "Mars/Olympus"
			}
			got, err := InBookingHorizon(mustTime(t, tt.now), tt.serviceDate, timezone)
			if tt.wantErr {
				if err == nil {
					t.Fatal("InBookingHorizon() error = nil, want validation error")
				}
				return
			}
			if err != nil {
				t.Fatalf("InBookingHorizon() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("InBookingHorizon() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDecideAdmission(t *testing.T) {
	tests := []struct {
		name        string
		mutate      func(*AdmissionFacts)
		wantCode    string
		wantCurrent bool
		wantErr     bool
	}{
		{name: "accepts current delivery"},
		{name: "delivery disabled before horizon", mutate: func(f *AdmissionFacts) {
			f.DeliveryEnabled = false
			moveSlotToDayAfterTomorrow(t, f)
		}, wantCode: ProblemDisabled},
		{name: "pickup disabled", mutate: func(f *AdmissionFacts) {
			f.Quoted.Mode, f.Slot.Mode = ModePickup, ModePickup
			f.QuotedServiceabilityVersion, f.CurrentServiceabilityVersion = 0, 0
			f.PickupEnabled = false
		}, wantCode: ProblemPickupDisabled},
		{name: "quote version stale", mutate: func(f *AdmissionFacts) {
			f.CurrentQuoteVersion++
		}, wantCode: ProblemQuoteStale, wantCurrent: true},
		{name: "slot selection stale", mutate: func(f *AdmissionFacts) {
			f.Quoted.SlotID = "00000000-0000-0000-0000-000000000099"
		}, wantCode: ProblemQuoteStale, wantCurrent: true},
		{name: "mode stale", mutate: func(f *AdmissionFacts) {
			f.Quoted.Mode = ModePickup
			f.QuotedServiceabilityVersion, f.CurrentServiceabilityVersion = 0, 0
		}, wantCode: ProblemQuoteStale, wantCurrent: true},
		{name: "serviceability version stale", mutate: func(f *AdmissionFacts) {
			f.CurrentServiceabilityVersion++
		}, wantCode: ProblemQuoteStale, wantCurrent: true},
		{name: "delivery became unserviceable", mutate: func(f *AdmissionFacts) {
			f.DeliveryServiceable = false
		}, wantCode: ProblemUnserviceable, wantCurrent: true},
		{name: "outside horizon", mutate: func(f *AdmissionFacts) {
			moveSlotToDayAfterTomorrow(t, f)
		}, wantCode: ProblemOutsideBookingHorizon},
		{name: "disabled slot", mutate: func(f *AdmissionFacts) {
			f.Slot.State = SlotDisabled
		}, wantCode: ProblemDisabled},
		{name: "closed precedes version conflict", mutate: func(f *AdmissionFacts) {
			f.Slot.State = SlotClosed
			f.Slot.SlotVersion++
		}, wantCode: ProblemClosed},
		{name: "version conflict precedes cutoff", mutate: func(f *AdmissionFacts) {
			f.Slot.SlotVersion++
			f.NowAfterLock = f.Slot.CutoffAt
		}, wantCode: ProblemVersionConflict},
		{name: "cutoff equality precedes full", mutate: func(f *AdmissionFacts) {
			f.NowAfterLock = f.Slot.CutoffAt
			f.BookedCount = f.Slot.Capacity
		}, wantCode: ProblemCutoffPassed},
		{name: "full", mutate: func(f *AdmissionFacts) {
			f.BookedCount = f.Slot.Capacity
		}, wantCode: ProblemFull},
		{name: "pickup bypasses delivery serviceability", mutate: func(f *AdmissionFacts) {
			f.Quoted.Mode, f.Slot.Mode = ModePickup, ModePickup
			f.QuotedServiceabilityVersion, f.CurrentServiceabilityVersion = 0, 0
			f.DeliveryServiceable = false
		}},
		{name: "pickup rejects negative quoted serviceability version", mutate: func(f *AdmissionFacts) {
			f.Quoted.Mode, f.Slot.Mode = ModePickup, ModePickup
			f.QuotedServiceabilityVersion, f.CurrentServiceabilityVersion = -1, 0
		}, wantErr: true},
		{name: "pickup rejects negative current serviceability version", mutate: func(f *AdmissionFacts) {
			f.Quoted.Mode, f.Slot.Mode = ModePickup, ModePickup
			f.QuotedServiceabilityVersion, f.CurrentServiceabilityVersion = 0, -1
		}, wantErr: true},
		{name: "tomorrow preorder remains eligible after hours", mutate: func(f *AdmissionFacts) {
			f.NowAfterLock = mustTime(t, "2026-07-20T17:30:00Z")
			f.Slot.LocalServiceDate = "2026-07-21"
			f.Slot.StartsAt = mustTime(t, "2026-07-21T09:30:00Z")
			f.Slot.EndsAt = mustTime(t, "2026-07-21T11:30:00Z")
			f.Slot.CutoffAt = mustTime(t, "2026-07-21T08:30:00Z")
			f.Slot.PickingReleaseAt = mustTime(t, "2026-07-21T08:30:00Z")
		}},
		{name: "delivery rejects zero serviceability version", mutate: func(f *AdmissionFacts) {
			f.QuotedServiceabilityVersion = 0
		}, wantErr: true},
		{name: "rejects negative booked count", mutate: func(f *AdmissionFacts) {
			f.BookedCount = -1
		}, wantErr: true},
		{name: "rejects booked count above capacity as corruption", mutate: func(f *AdmissionFacts) {
			f.BookedCount = f.Slot.Capacity + 1
		}, wantErr: true},
		{name: "rejects impossible slot time", mutate: func(f *AdmissionFacts) {
			f.Slot.EndsAt = f.Slot.StartsAt
		}, wantErr: true},
		{name: "rejects service date that differs from Kolkata start date", mutate: func(f *AdmissionFacts) {
			f.Slot.StartsAt = mustTime(t, "2026-07-21T09:30:00Z")
			f.Slot.EndsAt = mustTime(t, "2026-07-21T11:30:00Z")
			f.Slot.CutoffAt = mustTime(t, "2026-07-21T08:30:00Z")
			f.Slot.PickingReleaseAt = mustTime(t, "2026-07-21T08:30:00Z")
		}, wantErr: true},
		{name: "rejects nonpositive quote version", mutate: func(f *AdmissionFacts) {
			f.QuotedQuoteVersion = 0
		}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			facts := validAdmissionFacts(t)
			if tt.mutate != nil {
				tt.mutate(&facts)
			}
			got, err := DecideAdmission(facts)
			if tt.wantErr {
				var validationErr ValidationError
				if !errors.As(err, &validationErr) {
					t.Fatalf("DecideAdmission() error = %v, want ValidationError", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("DecideAdmission() error = %v", err)
			}
			if got.ProblemCode != tt.wantCode {
				t.Errorf("ProblemCode = %q, want %q", got.ProblemCode, tt.wantCode)
			}
			if got.Accepted != (tt.wantCode == "") {
				t.Errorf("Accepted = %v, want %v", got.Accepted, tt.wantCode == "")
			}
			if (got.CurrentFacts != nil) != tt.wantCurrent {
				t.Errorf("CurrentFacts present = %v, want %v", got.CurrentFacts != nil, tt.wantCurrent)
			}
			if got.CurrentFacts != nil && !got.CurrentFacts.DeliveryServiceable && !strings.Contains(tt.name, "unserviceable") {
				t.Errorf("CurrentFacts.DeliveryServiceable = false unexpectedly: %#v", got.CurrentFacts)
			}
		})
	}
}

func TestDecideRelease(t *testing.T) {
	tests := []struct {
		name    string
		facts   ReleaseFacts
		want    ReleaseDecision
		wantErr bool
	}{
		{name: "payment expiry decrements", facts: ReleaseFacts{BookingState: BookingActive, Legal: true, Reason: ReleasePaymentExpired}, want: ReleaseDecision{Decrement: true}},
		{name: "customer cancellation decrements", facts: ReleaseFacts{BookingState: BookingActive, Legal: true, Reason: ReleaseCustomerCancelled}, want: ReleaseDecision{Decrement: true}},
		{name: "all lines unavailable decrements", facts: ReleaseFacts{BookingState: BookingActive, Legal: true, Reason: ReleaseAllLinesUnavailable}, want: ReleaseDecision{Decrement: true}},
		{name: "released booking replays", facts: ReleaseFacts{BookingState: BookingReleased, Reason: ReleasePaymentExpired}, want: ReleaseDecision{Replay: true}},
		{name: "released booking still requires an accepted reason", facts: ReleaseFacts{BookingState: BookingReleased}, wantErr: true},
		{name: "illegal transition rejected", facts: ReleaseFacts{BookingState: BookingActive, Legal: false, Reason: ReleasePaymentExpired}, wantErr: true},
		{name: "unknown reason rejected", facts: ReleaseFacts{BookingState: BookingActive, Legal: true, Reason: ReleaseReason("operator_override")}, wantErr: true},
		{name: "unknown booking state rejected", facts: ReleaseFacts{BookingState: BookingState("pending"), Legal: true, Reason: ReleasePaymentExpired}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DecideRelease(tt.facts)
			if tt.wantErr {
				var validationErr ValidationError
				if !errors.As(err, &validationErr) {
					t.Fatalf("DecideRelease() error = %v, want ValidationError", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("DecideRelease() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("DecideRelease() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestPolicyFixture(t *testing.T) {
	fixture := loadPolicyFixture(t)
	problemCodes := make(map[string]bool)
	releaseReasons := make(map[ReleaseReason]bool)
	hasReplay := false
	for _, tc := range fixture.AdmissionCases {
		t.Run("admission/"+tc.Name, func(t *testing.T) {
			if err := validateFixtureAdmissionEnums(tc.Facts); err != nil {
				t.Fatal(err)
			}
			got, err := DecideAdmission(tc.Facts)
			if err != nil {
				t.Fatalf("DecideAdmission() error = %v", err)
			}
			if !decisionsEqual(got, tc.Want) {
				t.Errorf("DecideAdmission() = %#v, want %#v", got, tc.Want)
			}
			problemCodes[tc.Want.ProblemCode] = true
		})
	}
	for _, problemCode := range []string{
		ProblemDisabled,
		ProblemPickupDisabled,
		ProblemQuoteStale,
		ProblemUnserviceable,
		ProblemFull,
		ProblemCutoffPassed,
		ProblemVersionConflict,
		ProblemClosed,
		ProblemOutsideBookingHorizon,
	} {
		if !problemCodes[problemCode] {
			t.Errorf("fixture has no admission case for %s", problemCode)
		}
	}
	for _, tc := range fixture.ReleaseCases {
		t.Run("release/"+tc.Name, func(t *testing.T) {
			if err := validateFixtureReleaseEnums(tc.Facts); err != nil {
				t.Fatal(err)
			}
			got, err := DecideRelease(tc.Facts)
			if err != nil {
				t.Fatalf("DecideRelease() error = %v", err)
			}
			if got != tc.Want {
				t.Errorf("DecideRelease() = %#v, want %#v", got, tc.Want)
			}
			releaseReasons[tc.Facts.Reason] = true
			hasReplay = hasReplay || tc.Want.Replay
		})
	}
	for _, reason := range []ReleaseReason{
		ReleasePaymentExpired,
		ReleaseCustomerCancelled,
		ReleaseAllLinesUnavailable,
	} {
		if !releaseReasons[reason] {
			t.Errorf("fixture has no release case for %s", reason)
		}
	}
	if !hasReplay {
		t.Error("fixture has no released-booking replay case")
	}
}

func TestFixtureValidationRejectsUnknownEnums(t *testing.T) {
	facts := validAdmissionFacts(t)
	facts.Slot.Mode = Mode("drone")
	if err := validateFixtureAdmissionEnums(facts); err == nil {
		t.Fatal("unknown admission mode accepted")
	}

	release := ReleaseFacts{BookingState: BookingActive, Legal: true, Reason: ReleaseReason("manual")}
	if err := validateFixtureReleaseEnums(release); err == nil {
		t.Fatal("unknown release reason accepted")
	}
	release.BookingState = BookingReleased
	if err := validateFixtureReleaseEnums(release); err == nil {
		t.Fatal("unknown replay release reason accepted")
	}
}

func TestPolicyFixtureContainsNoPII(t *testing.T) {
	body, err := os.ReadFile("testdata/v2_071_policy_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	lower := strings.ToLower(string(body))
	for _, forbidden := range []string{
		`"phone"`, `"phone_number"`, `"address"`, `"coordinates"`, `"latitude"`,
		`"longitude"`, `"customer_id"`, `"idempotency_key"`, `"otp"`, `"fcm_token"`,
	} {
		if strings.Contains(lower, forbidden) {
			t.Errorf("fixture contains forbidden PII/secret field %s", forbidden)
		}
	}
}

type policyFixture struct {
	AdmissionCases []struct {
		Name  string            `json:"name"`
		Facts AdmissionFacts    `json:"facts"`
		Want  AdmissionDecision `json:"want"`
	} `json:"admission_cases"`
	ReleaseCases []struct {
		Name  string          `json:"name"`
		Facts ReleaseFacts    `json:"facts"`
		Want  ReleaseDecision `json:"want"`
	} `json:"release_cases"`
}

func loadPolicyFixture(t *testing.T) policyFixture {
	t.Helper()
	body, err := os.ReadFile("testdata/v2_071_policy_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture policyFixture
	decoder := json.NewDecoder(strings.NewReader(string(body)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&fixture); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	if len(fixture.AdmissionCases) == 0 || len(fixture.ReleaseCases) == 0 {
		t.Fatal("fixture must publish admission and release cases")
	}
	return fixture
}

func validateFixtureAdmissionEnums(facts AdmissionFacts) error {
	if !validMode(facts.Quoted.Mode) || !validMode(facts.Slot.Mode) || !validSlotState(facts.Slot.State) {
		return errors.New("fixture contains unknown admission enum")
	}
	return nil
}

func validateFixtureReleaseEnums(facts ReleaseFacts) error {
	if !validBookingState(facts.BookingState) {
		return errors.New("fixture contains unknown booking state")
	}
	if !validReleaseReason(facts.Reason) {
		return errors.New("fixture contains unknown release reason")
	}
	return nil
}

func validAdmissionFacts(t *testing.T) AdmissionFacts {
	t.Helper()
	return AdmissionFacts{
		NowAfterLock:                 mustTime(t, "2026-07-20T08:00:00Z"),
		OutletTimezone:               "Asia/Kolkata",
		Quoted:                       WindowSelection{SlotID: "00000000-0000-0000-0000-000000000001", SlotVersion: 7, Mode: ModeDelivery},
		QuotedQuoteVersion:           11,
		QuotedServiceabilityVersion:  13,
		CurrentQuoteVersion:          11,
		CurrentServiceabilityVersion: 13,
		DeliveryServiceable:          true,
		DeliveryEnabled:              true,
		PickupEnabled:                true,
		BookedCount:                  2,
		Slot: WindowSnapshot{
			SlotID:           "00000000-0000-0000-0000-000000000001",
			SlotVersion:      7,
			LocalServiceDate: "2026-07-20",
			StartsAt:         mustTime(t, "2026-07-20T09:30:00Z"),
			EndsAt:           mustTime(t, "2026-07-20T11:30:00Z"),
			Mode:             ModeDelivery,
			Capacity:         3,
			CutoffAt:         mustTime(t, "2026-07-20T08:30:00Z"),
			PickingReleaseAt: mustTime(t, "2026-07-20T08:30:00Z"),
			State:            SlotOpen,
			DisplayLabel:     "3:00 PM-5:00 PM",
		},
	}
}

func moveSlotToDayAfterTomorrow(t *testing.T, facts *AdmissionFacts) {
	t.Helper()
	facts.Slot.LocalServiceDate = "2026-07-22"
	facts.Slot.StartsAt = mustTime(t, "2026-07-22T09:30:00Z")
	facts.Slot.EndsAt = mustTime(t, "2026-07-22T11:30:00Z")
	facts.Slot.CutoffAt = mustTime(t, "2026-07-22T08:30:00Z")
	facts.Slot.PickingReleaseAt = mustTime(t, "2026-07-22T08:30:00Z")
}

func decisionsEqual(got, want AdmissionDecision) bool {
	if got.Accepted != want.Accepted || got.ProblemCode != want.ProblemCode {
		return false
	}
	if got.CurrentFacts == nil || want.CurrentFacts == nil {
		return got.CurrentFacts == nil && want.CurrentFacts == nil
	}
	return *got.CurrentFacts == *want.CurrentFacts
}

func assertRFC3339(t *testing.T, field string, got time.Time, want string) {
	t.Helper()
	if got.UTC().Format(time.RFC3339) != want {
		t.Errorf("%s = %s, want %s", field, got.UTC().Format(time.RFC3339), want)
	}
}

func mustTime(t *testing.T, value string) time.Time {
	t.Helper()
	got, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatal(err)
	}
	return got
}
