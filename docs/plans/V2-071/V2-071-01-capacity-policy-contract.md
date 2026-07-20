# V2-071 Capacity Policy Contract Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` or `executing-plans`. Use `ponytail:ponytail` at `full` intensity. Steps use checkbox (`- [ ]`) syntax.

**Goal:** Publish deterministic, side-effect-free window generation, admission, and release rules that V2-071 and future V2-068 code can test through data-only facts.

**Architecture:** `fulfilmentwindows` uses Go's standard `time` package and a fixed `Asia/Kolkata` location. The policy interface accepts trusted facts and returns typed decisions; it never opens a transaction, calls a provider, reads a repository, or mutates counters.

**Tech Stack:** Go 1.26.4, standard `time`/`encoding/json`, `github.com/google/uuid` already installed, table-driven tests.

---

## Source Authority Rule

The active V2-071 spec wins. V2-003/V2-014/V2-068 inputs are stable data facts only; do not import an unmerged package or invent order/serviceability persistence.

## Files

- Create: `services/core/internal/fulfilmentwindows/policy.go`
- Create: `services/core/internal/fulfilmentwindows/policy_test.go`
- Create: `services/core/internal/fulfilmentwindows/testdata/v2_071_policy_cases.json`

## Required Skills

| Task | Required skills |
| --- | --- |
| Interface and time rules | `ponytail:ponytail`, `codebase-design`, `test-driven-development`, `golang-testing` |
| Admission/release rules | `golang-security`, `golang-testing`, `systematic-debugging` on failure |
| Completion/review | `verification-before-completion`, `requesting-code-review` |

## Published Types

Implement these names and fields; keep them in one file until file size or independent change pressure proves a split is useful:

```go
package fulfilmentwindows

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
    ReleasePaymentExpired       ReleaseReason = "payment_expired"
    ReleaseCustomerCancelled    ReleaseReason = "customer_cancelled_pre_pick"
    ReleaseAllLinesUnavailable  ReleaseReason = "all_lines_unavailable"
)

type WindowSnapshot struct {
    SlotID             string    `json:"slot_id"`
    SlotVersion        int64     `json:"slot_version"`
    LocalServiceDate   string    `json:"local_service_date"`
    StartsAt           time.Time `json:"starts_at"`
    EndsAt             time.Time `json:"ends_at"`
    Mode               Mode      `json:"mode"`
    Capacity           int       `json:"capacity"`
    CutoffAt           time.Time `json:"cutoff_at"`
    PickingReleaseAt   time.Time `json:"picking_release_at"`
    State              SlotState `json:"state"`
    DisplayLabel       string    `json:"display_label"`
}

type WindowSelection struct {
    SlotID      string `json:"slot_id"`
    SlotVersion int64  `json:"slot_version"`
    Mode        Mode   `json:"mode"`
}

type CurrentSelectionFacts struct {
    QuoteVersion          int64 `json:"quote_version"`
    SlotID                string `json:"slot_id"`
    SlotVersion           int64 `json:"slot_version"`
    Mode                  Mode   `json:"mode"`
    ServiceabilityVersion int64 `json:"serviceability_version,omitempty"`
    DeliveryServiceable   bool  `json:"delivery_serviceable"`
}

type AdmissionFacts struct {
    NowAfterLock                 time.Time
    OutletTimezone               string
    Quoted                       WindowSelection
    QuotedQuoteVersion           int64
    QuotedServiceabilityVersion  int64
    CurrentQuoteVersion          int64
    CurrentServiceabilityVersion int64
    DeliveryServiceable          bool
    DeliveryEnabled              bool
    PickupEnabled                bool
    BookedCount                  int
    Slot                         WindowSnapshot
}

type AdmissionDecision struct {
    Accepted    bool                   `json:"accepted"`
    ProblemCode string                 `json:"problem_code,omitempty"`
    CurrentFacts *CurrentSelectionFacts `json:"current_facts,omitempty"`
}

type ReleaseFacts struct {
    BookingState BookingState
    Legal        bool
    Reason       ReleaseReason
}

type ReleaseDecision struct {
    Decrement bool `json:"decrement"`
    Replay    bool `json:"replay"`
}
```

`WindowSelection` travels unchanged in the merged V2-068 checkout quote response and V2-003 order-create request. Quote version remains the canonical quote precondition outside this selection; serviceability version is loaded from the trusted stored quote and is never customer-authored. `CurrentSelectionFacts` is safe `Problem.meta.current_facts`, and its `delivery_serviceable=false` is always encoded explicitly. It contains no tenant, customer, address, coordinates, cart contents, or counter. `WindowSnapshot` is immutable once attached to a booking/order.

## Tasks

### Task 1: Freeze two-hour local windows

- [ ] Write failing table-driven tests in `policy_test.go` for `Asia/Kolkata`, `00:00`, `22:00`, invalid `23:00`, exact two-hour duration, default 60-minute preparation lead, and fixed 60-minute `picking_release_at`.
- [ ] Run:

```powershell
Push-Location services/core
go test ./internal/fulfilmentwindows -run TestFreezeWindow -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw "expected RED failure before FreezeWindow exists" }
```

Expected: compile/test failure naming missing `FreezeWindow`.

- [ ] Implement the smallest standard-library function:

```go
func FreezeWindow(serviceDate time.Time, localStartMinute int, capacity int, preparationLead time.Duration, mode Mode) (WindowSnapshot, error)
```

Validate `0 <= localStartMinute <= 1320`, duration exactly two hours, `capacity >= 0`, `preparationLead >= 0`, and mode membership. Load `Asia/Kolkata`; build UTC start/end from the outlet-local service date. Initial cutoff is `starts_at-preparationLead`; the persisted close operation may later lower it to database close time. Use `starts_at-time.Hour` for picking release. Derive a stable local label such as `3:00 PM-5:00 PM` from the frozen start/end without locale/provider dependencies.

- [ ] Re-run the targeted test; expected PASS.

### Task 2: Enforce the today/tomorrow horizon

- [ ] Add RED cases for Kolkata midnight, 23:59:59, today, tomorrow, yesterday, and day-after-tomorrow.
- [ ] Implement:

```go
func InBookingHorizon(nowUTC time.Time, localServiceDate string, outletTimezone string) (bool, error)
```

Compare date-only values after converting `nowUTC` into the trusted outlet location. Do not compare UTC calendar dates.

- [ ] Run:

```powershell
Push-Location services/core
go test ./internal/fulfilmentwindows -run TestInBookingHorizon -count=1
$code=$LASTEXITCODE
Pop-Location
exit $code
```

Expected: PASS, including both midnight boundary cases.

### Task 3: Publish deterministic admission precedence

- [ ] Add one named RED case for every stable admission problem and combinations that prove precedence: disabled before horizon, every quoted/current quote-slot-mode-serviceability-version mismatch, current delivery unserviceable, closed before version, version before cutoff, cutoff before full, pickup bypasses delivery serviceability, and after-hours tomorrow preorder remains eligible.
- [ ] Add explicit validation cases: pickup with zero serviceability versions remains eligible; delivery with either zero serviceability version returns a typed validation error.
- [ ] Implement:

```go
func DecideAdmission(facts AdmissionFacts) (AdmissionDecision, error)
```

Use the exact precedence from Plan 00. A quote/cart/address/selection/version change returns `fulfilment_window.quote_stale`; a still-current delivery decision that is false returns `fulfilment_window.unserviceable`. Both include safe current facts. Treat `NowAfterLock >= CutoffAt` as cutoff passed and `BookedCount >= Capacity` as full. Return a typed validation error for malformed trusted facts such as negative counters, impossible times, invalid modes, or nonpositive versions; do not misreport internal corruption as a customer version conflict, panic, or silently accept it.

Quote and slot versions must be positive for both modes. Delivery additionally requires positive quoted/current serviceability versions. Pickup ignores delivery serviceability and accepts zero serviceability versions because it requires no delivery address.

- [ ] Run:

```powershell
Push-Location services/core
go test ./internal/fulfilmentwindows -run TestDecideAdmission -count=1
$code=$LASTEXITCODE
Pop-Location
exit $code
```

Expected: PASS for every exact problem code and precedence case.

### Task 4: Publish exact-once release decisions

- [ ] Add RED tests for the three accepted reasons, an already released replay, `Legal=false`, and an unknown reason.
- [ ] Implement:

```go
func DecideRelease(facts ReleaseFacts) (ReleaseDecision, error)
```

Return `{Replay:true}` for an already released booking. Return `{Decrement:true}` only for an active booking, `Legal=true`, and one exact accepted reason. Reject every other input without changing state.

- [ ] Run the targeted release tests; expected PASS.

### Task 5: Lock the cross-worktree fixture

- [ ] Populate `testdata/v2_071_policy_cases.json` with synthetic UUIDs and at least: today delivery accepted, tomorrow pickup after-hours accepted, each stale cause with current facts, current unserviceable delivery, cutoff equality rejected, full rejected, closed/version precedence, same structural version after a counter-only booking, and released-booking replay.
- [ ] Add a test that decodes every fixture case into the published Go types and compares the exact decision. The fixture schema itself must reject unknown mode/state/reason values in the test loader.
- [ ] Scan the fixture and Go output for address, phone, coordinates, customer IDs, or raw idempotency keys.
- [ ] Run:

```powershell
Push-Location services/core
go test ./internal/fulfilmentwindows -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
go test -race ./internal/fulfilmentwindows -count=1
$code=$LASTEXITCODE
Pop-Location
exit $code
```

Expected: both commands exit `0`; no network, database, sleeps, or wall-clock dependency.

### Task 6: Commit and request review

- [ ] Run `gofmt -w services/core/internal/fulfilmentwindows/*.go`.
- [ ] Record exact command evidence in the draft PR.
- [ ] Stage only the three owned paths and commit:

```powershell
git add services/core/internal/fulfilmentwindows/policy.go services/core/internal/fulfilmentwindows/policy_test.go services/core/internal/fulfilmentwindows/testdata/v2_071_policy_cases.json
git commit -m "feat(v2-071): define fulfilment window policy"
```

- [ ] Request Plan 02 independent review before Plan 03.

## Acceptance Criteria

- [ ] The interface is data-only, deterministic, transaction-free, and testable without V2-003/V2-014/V2-068 code.
- [ ] Kolkata horizon, cutoff equality, closed-store preorder, separate modes, and picking release are executable facts.
- [ ] Every stable decision code and exact-once release outcome is fixture-backed.
- [ ] No hold, repository, HTTP route, worker, provider, cache, or new dependency exists.
