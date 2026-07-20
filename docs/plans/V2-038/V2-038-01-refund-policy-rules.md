# V2-038 Refund Policy Rules Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement one pure Go rule module that validates an accepted owning fact and returns the exact immutable refund-obligation decision for the four Phase 1 reasons.

**Architecture:** `refundintents.Decide` is the sole interface. It accepts only data owned by V2-003/V2-016/V2-012 plus the locked V2-068 captured-liability snapshot, uses integer-paise arithmetic after validating the partition, and returns no side effects. The module has no persistence, provider, tenant, HTTP, worker, logging, clock, or configuration dependency.

**Tech Stack:** Go 1.26.4, existing `internal/domainvalidation`, standard-library `testing`, JSON fixture oracle.

---

## Spec And Foundation Bounds

- Owning spec: `docs/specs/V2-038-post-delivery-returns-and-refunds.md`.
- Read before execution: the Plan 00 source list, `AGENTS.md`, and `docs/agent-guides/v2-foundation-spec-usage.md`.
- Existing module reused: `services/core/internal/domainvalidation/result.go`.
- Forbidden imports: `catalog`, `db`, `idempotency`, `jobs`, `webhooks`, `httpserver`, `api`, any Razorpay package, and any unmerged V2-003/V2-012/V2-016/V2-068 source.
- Owning foundation specs: V2-004 for later runtime, V2-026 for later authorization/audit, V2-050 for later route contracts, V2-001 for gates.
- Forbidden dependencies: V2-048, PhonePe, broad returns, substitutions, failed-delivery automation, wallet/store credit, 3PL, POS/ERP, and all generated/runtime integration paths listed by Plan 00.
- Reserved migration: None. Creating `202607200038` or any SQL file fails this slice.

## Current Implementation Evidence And Gap

- The indexed base has no `services/core/internal/refundintents` directory and no refund policy implementation.
- No current code publishes the four reason constants or the amount/partition fixture.
- Existing `catalog.ParsePaise` is intentionally not reused because importing the catalog authority into refund policy would invert module ownership. This module accepts already-typed `int64` paise from trusted persisted facts.
- The unmerged V2-003 plan proposes matching trigger strings, but its source and fixtures are a forbidden donor dependency until merged.

## Required Skills

- `using-git-worktrees`
- `ponytail:ponytail` at `full`
- `codebase-design`
- `test-driven-development`
- `golang-testing`
- `zapna-paise-discipline`
- `systematic-debugging` for any unexpected RED/GREEN/gate failure
- `verification-before-completion`
- `requesting-code-review`
- `zapna-slice-review-verdict`

Ponytail rule for this plan: create exactly four owned files, reuse `domainvalidation`, add no dependency, no repository/interface/factory/configuration, and keep all four reasons behind the one `Decide` interface.

## Files

- Create: `services/core/internal/refundintents/policy.go`
- Create: `services/core/internal/refundintents/policy_test.go`
- Create: `services/core/internal/refundintents/architecture_test.go`
- Create: `services/core/internal/refundintents/testdata/contract.json`

No other file belongs to this slice.

## Start Gate

Before editing, create/switch to `codex/v2-038-policy` in its own worktree and
run `git status --short`. Stop unless the reconciled implementation base is
recorded, the worktree is clean except for this slice, `internal/domainvalidation`
is present, and none of the four owned paths is being edited in another
worktree. Do not copy any type or fixture from an unmerged V2-003/V2-012/V2-016
worktree.

## Published Facts, Interface, Fixture, And Codes

The exact interface is:

```go
func Decide(fact OwningFact, liability CapturedLiability) (ObligationDecision, ValidationResult)
```

The exact private module problem is:

```text
refund_intent.invalid_fact
```

`ReasonCode` values are bounded and never include rejected input:

```text
unknown_fact_kind
unknown_payment_mode
line_identity_required
line_identity_forbidden
negative_frozen_line_total
negative_captured
negative_allocated
allocated_exceeds_captured
line_total_exceeds_remaining
late_capture_requires_razorpay_capture
manual_review_only
```

The module publishes no HTTP problem code. A later adapter maps invalid internal facts through the existing V2-004 problem envelope.

### Task 1: Define the contract with a failing compilation test

- [ ] **Step 1: Create `policy_test.go` with the wished-for interface**

Start with this complete contract test:

```go
package refundintents

import "testing"

func TestDecidePublishesExactReasonAndLineIdentity(t *testing.T) {
	got, validation := Decide(
		OwningFact{
			Kind:                 FactPickerLineUnavailable,
			LineID:               "line-2",
			LineRevision:         7,
			FrozenLineTotalPaise: 12_500,
		},
		CapturedLiability{
			PaymentMode:             PaymentModeRazorpay,
			CapturedPaise:           50_000,
			AllocatedObligationPaise: 5_000,
		},
	)
	if !validation.OK() {
		t.Fatalf("Decide() validation = %#v, want OK", validation)
	}
	want := ObligationDecision{
		CreateObligation: true,
		Reason:           ReasonPickerLineUnavailable,
		LineID:           "line-2",
		LineRevision:     7,
		AmountPaise:      12_500,
	}
	if got != want {
		t.Fatalf("Decide() = %#v, want %#v", got, want)
	}
}
```

- [ ] **Step 2: Confirm this table was part of the combined RED**

```powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Push-Location services/core
go test ./internal/refundintents -run TestDecidePublishesExactReasonAndLineIdentity -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw "RED test unexpectedly passed" }
```

Expected: FAIL because `refundintents` and its contract do not exist.

- [ ] **Step 3: Create the declarations and first vertical slice**

Pause here and add the complete Task 2 amount table and Task 3 invalid-fact
table before creating production code. Run one combined RED command:

```powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Push-Location services/core
go test ./internal/refundintents -run 'TestDecide' -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw "RED policy tests unexpectedly passed" }
```

Then create `policy.go` from the exact final listing below and run the combined
GREEN command from Task 3. This is one table-driven TDD increment; do not infer
or manufacture intermediate implementations:

```go
// Package refundintents owns the deterministic Phase 1 refund-obligation
// eligibility and amount rules. It performs no I/O and returns no side effects.
package refundintents

import (
	"strings"

	"github.com/zapna/core/internal/domainvalidation"
)

type OwningFactKind string

const (
	FactCustomerCancellation        OwningFactKind = "accepted_customer_cancellation"
	FactPickerLineUnavailable       OwningFactKind = "accepted_picker_line_unavailable"
	FactAllLinesUnavailable         OwningFactKind = "accepted_all_lines_unavailable"
	FactLateCaptureAfterClosedOrder OwningFactKind = "verified_late_capture_after_closed_order"
)

type RefundReason string

const (
	ReasonCustomerCancelBeforeFirstPicked RefundReason = "customer_cancel_before_first_picked"
	ReasonPickerLineUnavailable            RefundReason = "picker_line_unavailable"
	ReasonAllLinesUnavailable              RefundReason = "all_lines_unavailable"
	ReasonLateCaptureAfterClosedOrder      RefundReason = "late_capture_after_closed_order"
)

type PaymentMode string

const (
	PaymentModeRazorpay    PaymentMode = "razorpay"
	PaymentModeCOD         PaymentMode = "cod"
	PaymentModePayAtPickup PaymentMode = "pay_at_pickup"
)

type ProblemCode string

const ProblemInvalidFact ProblemCode = "refund_intent.invalid_fact"

func (code ProblemCode) Error() string {
	return string(code)
}

type ValidationResult = domainvalidation.Result[ProblemCode]

type OwningFact struct {
	Kind                 OwningFactKind
	LineID               string
	LineRevision         int64
	FrozenLineTotalPaise int64
}

type CapturedLiability struct {
	PaymentMode              PaymentMode
	CapturedPaise            int64
	AllocatedObligationPaise int64
}

type ObligationDecision struct {
	CreateObligation bool
	Reason           RefundReason
	LineID           string
	LineRevision     int64
	AmountPaise      int64
}

func Decide(fact OwningFact, liability CapturedLiability) (ObligationDecision, ValidationResult) {
	reason, validation := validate(fact, liability)
	decision := ObligationDecision{
		Reason:       reason,
		LineID:       fact.LineID,
		LineRevision: fact.LineRevision,
	}
	if !validation.OK() {
		return decision, validation
	}
	if liability.PaymentMode != PaymentModeRazorpay || liability.CapturedPaise == 0 {
		return decision, domainvalidation.OK[ProblemCode]()
	}

	remaining := liability.CapturedPaise - liability.AllocatedObligationPaise
	amount := remaining
	if fact.Kind == FactPickerLineUnavailable {
		amount = fact.FrozenLineTotalPaise
		if amount > remaining {
			return decision, invalid("frozen_line_total_paise", "line_total_exceeds_remaining")
		}
	}
	if amount == 0 {
		return decision, domainvalidation.OK[ProblemCode]()
	}

	decision.CreateObligation = true
	decision.AmountPaise = amount
	return decision, domainvalidation.OK[ProblemCode]()
}

func validate(fact OwningFact, liability CapturedLiability) (RefundReason, ValidationResult) {
	reason, ok := reasonFor(fact.Kind)
	if !ok {
		return "", invalid("kind", "unknown_fact_kind")
	}
	switch liability.PaymentMode {
	case PaymentModeRazorpay, PaymentModeCOD, PaymentModePayAtPickup:
	default:
		return reason, invalid("payment_mode", "unknown_payment_mode")
	}
	if liability.CapturedPaise < 0 {
		return reason, invalid("captured_paise", "negative_captured")
	}
	if liability.AllocatedObligationPaise < 0 {
		return reason, invalid("allocated_obligation_paise", "negative_allocated")
	}
	if liability.AllocatedObligationPaise > liability.CapturedPaise {
		return reason, invalid("allocated_obligation_paise", "allocated_exceeds_captured")
	}
	if liability.PaymentMode != PaymentModeRazorpay &&
		(liability.CapturedPaise != 0 || liability.AllocatedObligationPaise != 0) {
		return reason, invalid("captured_paise", "manual_review_only")
	}

	if fact.Kind == FactPickerLineUnavailable {
		if strings.TrimSpace(fact.LineID) == "" ||
			strings.TrimSpace(fact.LineID) != fact.LineID ||
			fact.LineRevision <= 0 {
			return reason, invalid("line_id", "line_identity_required")
		}
		if fact.FrozenLineTotalPaise < 0 {
			return reason, invalid("frozen_line_total_paise", "negative_frozen_line_total")
		}
	} else if fact.LineID != "" || fact.LineRevision != 0 || fact.FrozenLineTotalPaise != 0 {
		return reason, invalid("line_id", "line_identity_forbidden")
	}

	if fact.Kind == FactLateCaptureAfterClosedOrder &&
		(liability.PaymentMode != PaymentModeRazorpay || liability.CapturedPaise <= 0) {
		return reason, invalid("captured_paise", "late_capture_requires_razorpay_capture")
	}
	return reason, domainvalidation.OK[ProblemCode]()
}

func reasonFor(kind OwningFactKind) (RefundReason, bool) {
	switch kind {
	case FactCustomerCancellation:
		return ReasonCustomerCancelBeforeFirstPicked, true
	case FactPickerLineUnavailable:
		return ReasonPickerLineUnavailable, true
	case FactAllLinesUnavailable:
		return ReasonAllLinesUnavailable, true
	case FactLateCaptureAfterClosedOrder:
		return ReasonLateCaptureAfterClosedOrder, true
	default:
		return "", false
	}
}

func invalid(field, reason string) ValidationResult {
	return domainvalidation.Problem(ProblemInvalidFact, field, reason)
}
```

Do not add a `Policy` struct or an interface around `Decide`; nothing varies.

- [ ] **Step 4: Run GREEN**

Run the Step 2 test command without the explicit RED inversion.

Expected: PASS, one test.

### Task 2 (pre-production subtask): Add all amount and no-obligation RED cases

- [ ] **Step 1: Add a failing table test to `policy_test.go`**

Append the following test. Keep each case named and independently diagnosable:

```go
func TestDecideAmountRules(t *testing.T) {
	tests := []struct {
		name      string
		fact      OwningFact
		liability CapturedLiability
		want      ObligationDecision
	}{
		{
			name: "customer cancellation allocates remaining captured liability",
			fact: OwningFact{Kind: FactCustomerCancellation},
			liability: CapturedLiability{
				PaymentMode:              PaymentModeRazorpay,
				CapturedPaise:            50_000,
				AllocatedObligationPaise: 12_500,
			},
			want: ObligationDecision{
				CreateObligation: true,
				Reason:           ReasonCustomerCancelBeforeFirstPicked,
				AmountPaise:      37_500,
			},
		},
		{
			name: "unavailable line uses frozen line total",
			fact: OwningFact{
				Kind:                 FactPickerLineUnavailable,
				LineID:               "line-1",
				LineRevision:         2,
				FrozenLineTotalPaise: 12_500,
			},
			liability: CapturedLiability{
				PaymentMode:   PaymentModeRazorpay,
				CapturedPaise: 50_000,
			},
			want: ObligationDecision{
				CreateObligation: true,
				Reason:           ReasonPickerLineUnavailable,
				LineID:           "line-1",
				LineRevision:     2,
				AmountPaise:      12_500,
			},
		},
		{
			name: "all unavailable allocates remainder including frozen fee",
			fact: OwningFact{Kind: FactAllLinesUnavailable},
			liability: CapturedLiability{
				PaymentMode:              PaymentModeRazorpay,
				CapturedPaise:            50_000,
				AllocatedObligationPaise: 30_000,
			},
			want: ObligationDecision{
				CreateObligation: true,
				Reason:           ReasonAllLinesUnavailable,
				AmountPaise:      20_000,
			},
		},
		{
			name: "late capture keeps order closed and allocates remainder",
			fact: OwningFact{Kind: FactLateCaptureAfterClosedOrder},
			liability: CapturedLiability{
				PaymentMode:              PaymentModeRazorpay,
				CapturedPaise:            50_000,
				AllocatedObligationPaise: 5_000,
			},
			want: ObligationDecision{
				CreateObligation: true,
				Reason:           ReasonLateCaptureAfterClosedOrder,
				AmountPaise:      45_000,
			},
		},
		{
			name:      "uncaptured cancellation creates no obligation",
			fact:      OwningFact{Kind: FactCustomerCancellation},
			liability: CapturedLiability{PaymentMode: PaymentModeRazorpay},
			want:      ObligationDecision{Reason: ReasonCustomerCancelBeforeFirstPicked},
		},
		{
			name: "fully allocated terminal liability is a no-op",
			fact: OwningFact{Kind: FactAllLinesUnavailable},
			liability: CapturedLiability{
				PaymentMode:              PaymentModeRazorpay,
				CapturedPaise:            50_000,
				AllocatedObligationPaise: 50_000,
			},
			want: ObligationDecision{Reason: ReasonAllLinesUnavailable},
		},
		{
			name:      "cod creates no provider obligation",
			fact:      OwningFact{Kind: FactAllLinesUnavailable},
			liability: CapturedLiability{PaymentMode: PaymentModeCOD},
			want:      ObligationDecision{Reason: ReasonAllLinesUnavailable},
		},
		{
			name:      "pay at pickup creates no provider obligation",
			fact:      OwningFact{Kind: FactCustomerCancellation},
			liability: CapturedLiability{PaymentMode: PaymentModePayAtPickup},
			want:      ObligationDecision{Reason: ReasonCustomerCancelBeforeFirstPicked},
		},
		{
			name: "max int64 subtraction stays exact",
			fact: OwningFact{Kind: FactCustomerCancellation},
			liability: CapturedLiability{
				PaymentMode:              PaymentModeRazorpay,
				CapturedPaise:            int64(^uint64(0) >> 1),
				AllocatedObligationPaise: int64(^uint64(0)>>1) - 1,
			},
			want: ObligationDecision{
				CreateObligation: true,
				Reason:           ReasonCustomerCancelBeforeFirstPicked,
				AmountPaise:      1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, validation := Decide(tt.fact, tt.liability)
			if !validation.OK() {
				t.Fatalf("validation = %#v, want OK", validation)
			}
			if got != tt.want {
				t.Fatalf("Decide() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
```

- [ ] **Step 2: Run RED**

Add this table before extending Task 1's line-unavailable vertical slice to
the other facts and no-obligation modes, then run:

```powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Push-Location services/core
go test ./internal/refundintents -run TestDecideAmountRules -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw "RED amount test unexpectedly passed" }
```

This command is the combined RED already required before creating `policy.go`;
do not rerun it after the final listing exists. Expected then: FAIL on the
first unsupported fact. Do not weaken a correct expected value to manufacture
RED.

- [ ] **Step 3: Run GREEN**

```powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Push-Location services/core
go test ./internal/refundintents -run 'TestDecide(Publishes|Amount)' -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

Expected: PASS.

### Task 3 (pre-production subtask): Add all invalid-fact RED cases

- [ ] **Step 1: Add the complete invalid-fact table**

Append:

```go
func TestDecideRejectsInvalidFactsWithoutReturningAnAmount(t *testing.T) {
	tests := []struct {
		name      string
		fact      OwningFact
		liability CapturedLiability
		reason    string
	}{
		{"unknown fact", OwningFact{Kind: "failed_delivery"}, CapturedLiability{PaymentMode: PaymentModeRazorpay}, "unknown_fact_kind"},
		{"unknown payment mode", OwningFact{Kind: FactCustomerCancellation}, CapturedLiability{PaymentMode: "wallet"}, "unknown_payment_mode"},
		{"line id required", OwningFact{Kind: FactPickerLineUnavailable, LineRevision: 1, FrozenLineTotalPaise: 100}, CapturedLiability{PaymentMode: PaymentModeRazorpay, CapturedPaise: 100}, "line_identity_required"},
		{"line revision required", OwningFact{Kind: FactPickerLineUnavailable, LineID: "line-1", FrozenLineTotalPaise: 100}, CapturedLiability{PaymentMode: PaymentModeRazorpay, CapturedPaise: 100}, "line_identity_required"},
		{"negative line revision rejected", OwningFact{Kind: FactPickerLineUnavailable, LineID: "line-1", LineRevision: -1, FrozenLineTotalPaise: 100}, CapturedLiability{PaymentMode: PaymentModeRazorpay, CapturedPaise: 100}, "line_identity_required"},
		{"order reason forbids line identity", OwningFact{Kind: FactAllLinesUnavailable, LineID: "line-1", LineRevision: 1}, CapturedLiability{PaymentMode: PaymentModeRazorpay, CapturedPaise: 100}, "line_identity_forbidden"},
		{"negative line total", OwningFact{Kind: FactPickerLineUnavailable, LineID: "line-1", LineRevision: 1, FrozenLineTotalPaise: -1}, CapturedLiability{PaymentMode: PaymentModeRazorpay, CapturedPaise: 100}, "negative_frozen_line_total"},
		{"negative captured", OwningFact{Kind: FactCustomerCancellation}, CapturedLiability{PaymentMode: PaymentModeRazorpay, CapturedPaise: -1}, "negative_captured"},
		{"negative allocated", OwningFact{Kind: FactCustomerCancellation}, CapturedLiability{PaymentMode: PaymentModeRazorpay, CapturedPaise: 100, AllocatedObligationPaise: -1}, "negative_allocated"},
		{"allocated exceeds capture", OwningFact{Kind: FactCustomerCancellation}, CapturedLiability{PaymentMode: PaymentModeRazorpay, CapturedPaise: 100, AllocatedObligationPaise: 101}, "allocated_exceeds_captured"},
		{"line exceeds remaining", OwningFact{Kind: FactPickerLineUnavailable, LineID: "line-1", LineRevision: 1, FrozenLineTotalPaise: 51}, CapturedLiability{PaymentMode: PaymentModeRazorpay, CapturedPaise: 100, AllocatedObligationPaise: 50}, "line_total_exceeds_remaining"},
		{"late capture requires capture", OwningFact{Kind: FactLateCaptureAfterClosedOrder}, CapturedLiability{PaymentMode: PaymentModeRazorpay}, "late_capture_requires_razorpay_capture"},
		{"late capture forbids cod", OwningFact{Kind: FactLateCaptureAfterClosedOrder}, CapturedLiability{PaymentMode: PaymentModeCOD}, "late_capture_requires_razorpay_capture"},
		{"late capture forbids pay at pickup", OwningFact{Kind: FactLateCaptureAfterClosedOrder}, CapturedLiability{PaymentMode: PaymentModePayAtPickup}, "late_capture_requires_razorpay_capture"},
		{"cod cannot carry captured liability", OwningFact{Kind: FactCustomerCancellation}, CapturedLiability{PaymentMode: PaymentModeCOD, CapturedPaise: 100}, "manual_review_only"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, validation := Decide(tt.fact, tt.liability)
			if validation.OK() {
				t.Fatalf("validation = OK, want %q", tt.reason)
			}
			if got.CreateObligation || got.AmountPaise != 0 {
				t.Fatalf("invalid fact returned obligation: %#v", got)
			}
			if len(validation.Issues) != 1 ||
				validation.Issues[0].ProblemCode != ProblemInvalidFact ||
				validation.Issues[0].ReasonCode != tt.reason {
				t.Fatalf("validation = %#v, want invalid_fact/%s", validation, tt.reason)
			}
		})
	}
}
```

- [ ] **Step 2: Confirm the invalid table was part of the combined RED**

Run this together with the Task 2 table before creating `policy.go`, as directed
by Task 1:

```powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Push-Location services/core
go test ./internal/refundintents -run TestDecideRejectsInvalidFactsWithoutReturningAnAmount -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw "RED invalid-fact test unexpectedly passed before its branch was implemented" }
```

- [ ] **Step 3: Create the exact final listing from Task 1 and rerun GREEN**

Expected: all named invalid cases pass, and no error text includes a line ID, amount, provider reference, or rejected payment mode.

### Task 4: Publish the JSON fixture oracle

- [ ] **Step 1: Create `testdata/contract.json`**

Use this exact three-case downstream interoperability oracle. Exhaustive
behavior remains in the named Go tables from Tasks 2 and 3; the JSON fixture
freezes serialization for one terminal remainder, one line identity, and one
invalid partition:

```json
{
  "schema_version": 1,
  "cases": [
    {
      "name": "partial line then terminal remainder",
      "fact": {
        "kind": "accepted_all_lines_unavailable",
        "line_id": "",
        "line_revision": 0,
        "frozen_line_total_paise": 0
      },
      "liability": {
        "payment_mode": "razorpay",
        "captured_paise": 50000,
        "allocated_obligation_paise": 12500
      },
      "want": {
        "create_obligation": true,
        "reason": "all_lines_unavailable",
        "line_id": "",
        "line_revision": 0,
        "amount_paise": 37500
      },
      "want_problem_reason": ""
    },
    {
      "name": "unavailable line exact frozen amount",
      "fact": {
        "kind": "accepted_picker_line_unavailable",
        "line_id": "line-2",
        "line_revision": 7,
        "frozen_line_total_paise": 12500
      },
      "liability": {
        "payment_mode": "razorpay",
        "captured_paise": 50000,
        "allocated_obligation_paise": 5000
      },
      "want": {
        "create_obligation": true,
        "reason": "picker_line_unavailable",
        "line_id": "line-2",
        "line_revision": 7,
        "amount_paise": 12500
      },
      "want_problem_reason": ""
    },
    {
      "name": "failed delivery is not allowlisted",
      "fact": {
        "kind": "failed_delivery",
        "line_id": "",
        "line_revision": 0,
        "frozen_line_total_paise": 0
      },
      "liability": {
        "payment_mode": "razorpay",
        "captured_paise": 50000,
        "allocated_obligation_paise": 0
      },
      "want": {
        "create_obligation": false,
        "reason": "",
        "line_id": "",
        "line_revision": 0,
        "amount_paise": 0
      },
      "want_problem_reason": "unknown_fact_kind"
    }
  ]
}
```

- [ ] **Step 2: Add a fixture loader test**

The loader uses `encoding/json`, `os`, and `testing`; it unmarshals directly into the published types and compares the complete decision plus expected problem reason. Do not add a production fixture abstraction.

```go
func TestContractFixture(t *testing.T) {
	type fixtureCase struct {
		Name              string                 `json:"name"`
		Fact              OwningFact             `json:"fact"`
		Liability         CapturedLiability      `json:"liability"`
		Want              ObligationDecision     `json:"want"`
		WantProblemReason string                 `json:"want_problem_reason"`
	}
	var fixture struct {
		SchemaVersion int           `json:"schema_version"`
		Cases         []fixtureCase `json:"cases"`
	}
	raw, err := os.ReadFile("testdata/contract.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.SchemaVersion != 1 || len(fixture.Cases) != 3 {
		t.Fatalf("fixture header = version %d/cases %d", fixture.SchemaVersion, len(fixture.Cases))
	}
	for _, tt := range fixture.Cases {
		t.Run(tt.Name, func(t *testing.T) {
			got, validation := Decide(tt.Fact, tt.Liability)
			if got != tt.Want {
				t.Fatalf("decision = %#v, want %#v", got, tt.Want)
			}
			if tt.WantProblemReason == "" {
				if !validation.OK() {
					t.Fatalf("validation = %#v, want OK", validation)
				}
				return
			}
			if validation.OK() || len(validation.Issues) != 1 ||
				validation.Issues[0].ReasonCode != tt.WantProblemReason {
				t.Fatalf("validation = %#v, want reason %q", validation, tt.WantProblemReason)
			}
		})
	}
}
```

Add `encoding/json` and `os` to the test imports. Add JSON tags to the production structs exactly matching the fixture field names:

```go
type OwningFact struct {
	Kind                 OwningFactKind `json:"kind"`
	LineID               string         `json:"line_id"`
	LineRevision         int64          `json:"line_revision"`
	FrozenLineTotalPaise int64          `json:"frozen_line_total_paise"`
}
```

```go
type CapturedLiability struct {
	PaymentMode              PaymentMode `json:"payment_mode"`
	CapturedPaise            int64       `json:"captured_paise"`
	AllocatedObligationPaise int64       `json:"allocated_obligation_paise"`
}

type ObligationDecision struct {
	CreateObligation bool         `json:"create_obligation"`
	Reason           RefundReason `json:"reason"`
	LineID           string       `json:"line_id"`
	LineRevision     int64        `json:"line_revision"`
	AmountPaise      int64        `json:"amount_paise"`
}
```

- [ ] **Step 3: Run fixture GREEN**

```powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Push-Location services/core
go test ./internal/refundintents -run TestContractFixture -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

Expected: PASS for every fixture case.

### Task 5: Prove the module has no forbidden authority

- [ ] **Step 1: Create `architecture_test.go`**

```go
package refundintents

import (
	"os"
	"strings"
	"testing"
)

func TestPolicyHasNoPersistenceProviderOrRuntimeDependency(t *testing.T) {
	raw, err := os.ReadFile("policy.go")
	if err != nil {
		t.Fatal(err)
	}
	source := string(raw)
	for _, forbidden := range []string{
		"internal/db",
		"internal/api",
		"internal/audit",
		"internal/catalog",
		"internal/idempotency",
		"internal/jobs",
		"internal/observability",
		"internal/orderroot",
		"internal/storepayments",
		"internal/webhooks",
		"internal/httpserver",
		"github.com/razorpay",
		"pgx",
		"database/sql",
		"net/http",
		"time.Now",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("policy.go contains forbidden dependency %q", forbidden)
		}
	}
}

func TestPolicyAllowlistExcludesDeferredRefundBehavior(t *testing.T) {
	for _, kind := range []OwningFactKind{
		"failed_delivery",
		"customer_return",
		"exchange",
		"wallet_credit",
		"store_credit",
	} {
		decision, validation := Decide(kindFact(kind), CapturedLiability{
			PaymentMode:   PaymentModeRazorpay,
			CapturedPaise: 10_000,
		})
		if validation.OK() || decision.CreateObligation {
			t.Fatalf("Decide(%q) = %#v/%#v, want rejected", kind, decision, validation)
		}
	}
}

func kindFact(kind OwningFactKind) OwningFact {
	return OwningFact{Kind: kind}
}
```

- [ ] **Step 2: Run architecture tests**

```powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Push-Location services/core
go test ./internal/refundintents -run 'TestPolicy' -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

Expected: PASS. The pure package has no runtime authority and rejects deferred cases.

### Task 6: Verify, review, and commit

- [ ] **Step 1: Run exact slice verification**

```powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Push-Location services/core
$unformatted = Get-ChildItem ./internal/refundintents -Filter *.go -Recurse |
  ForEach-Object { gofmt -l $_.FullName }
if ($unformatted) { $unformatted; Pop-Location; exit 1 }
go test ./internal/refundintents -count=1
if ($LASTEXITCODE -ne 0) { $code = $LASTEXITCODE; Pop-Location; exit $code }
go vet ./internal/refundintents
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
git diff --check
```

Expected: exit `0`; all refund policy tests pass; `gofmt -l` prints nothing; `go vet` and `git diff --check` are clean.

- [ ] **Step 2: Prove forbidden paths are unchanged**

```powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
git diff --name-only -- services/core/migrations services/core/internal/orderroot services/core/internal/storepayments services/core/internal/api services/core/internal/httpserver services/core/internal/jobs services/core/internal/observability packages/api-contracts packages/api-client-ts/src/generated
```

Expected: no output.

- [ ] **Step 3: Request independent review**

Dispatch independent GPT-5.6 Luna review at `xhigh` because this is money-allocation policy. Give the reviewer the V2-038/V2-012/V2-068 specs, Plan 00, this plan, the merge-base diff, and fresh verification output. Require findings first and the `zapna-slice-review-verdict` output shape.

Fix every valid P0–P2 with a new RED test, rerun Step 1, and repeat review until:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

The production verdict must remain blocked on Plans 02–05.

- [ ] **Step 4: Commit only the four owned files**

```powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
git status --short
git add services/core/internal/refundintents/policy.go `
  services/core/internal/refundintents/policy_test.go `
  services/core/internal/refundintents/architecture_test.go `
  services/core/internal/refundintents/testdata/contract.json
git diff --cached --check
git commit -m "feat(v2-038): decide narrow refund obligations"
```

Expected: one scoped commit; no migration, runtime, generated, or documentation evidence file is staged.

## Acceptance Criteria

- [ ] All four fact-kind-to-reason mappings are exact and fixture-backed.
- [ ] Every amount uses integer paise; subtraction occurs only after `0 <= allocated <= captured`.
- [ ] Line obligations carry non-empty `line_id` and positive `line_revision`; order reasons carry neither.
- [ ] The final unavailable case allocates only the remaining captured liability after all earlier obligations.
- [ ] COD/pay-at-pickup and uncaptured cancellation return valid no-obligation decisions.
- [ ] Failed delivery and every deferred reason fail closed.
- [ ] Provider attempt state is absent from the interface.
- [ ] No persistence, transaction, RLS, idempotency, provider, HTTP, job, telemetry, migration, or generated-client behavior exists in this slice.
- [ ] Fresh independent review reports no P0–P2 slice-owned finding.
