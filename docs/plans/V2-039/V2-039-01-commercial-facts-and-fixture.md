# V2-039 Plan 01: Commercial Facts and Shared Fixture

> **For agentic workers:** REQUIRED SUB-SKILL: use `executing-plans` or
> `subagent-driven-development`, `using-git-worktrees`,
> `ponytail:ponytail` at `full`, `codebase-design`, `domain-modeling`,
> `golang-security`, `golang-testing`, `zapna-paise-discipline`,
> `zapna-with-tenant`, and `verification-before-completion`.

**Goal:** Create the smallest pure Go contract for the three V2-039 facts and a
strict shared fixture for later V2-068 commercial-decision tests.

**Architecture:** One `Facts` value reuses `catalog.Paise` and
`tenantscope.Scope`; `Validate` is pure. The JSON fixture contains both fact
validity and expected V2-068 delivery-fee cases, but V2-039 production code
does not calculate a quote.

**Tech Stack:** Go 1.26.4, standard-library validation/testing, existing
catalog and tenant-scope modules.

---

## Preconditions and owned files

Start from the reviewed Plan 00 base. Create only:

- `services/core/internal/commercialconfig/doc.go`
- `services/core/internal/commercialconfig/facts.go`
- `services/core/internal/commercialconfig/facts_test.go`
- `services/core/internal/commercialconfig/fixture_test.go`
- `services/core/internal/commercialconfig/testdata/v2_039_commercial_configuration_cases.json`

Plan 02 is read-only. Plans 03, 05, and 09 must extend the package through new
files and must not edit these files without a reproduced contract defect.

## Exact production contract

`facts.go` uses this exact shape:

```go
package commercialconfig

import (
	"errors"

	"github.com/zapna/core/internal/catalog"
	"github.com/zapna/core/internal/tenantscope"
)

type Paise = catalog.Paise

type Facts struct {
	Scope                              tenantscope.Scope
	Version                            int64
	MinimumOrderSubtotalPaise          Paise
	DeliveryFeePaise                   Paise
	FreeDeliverySubtotalThresholdPaise Paise
}

var (
	ErrInvalidScope                 = errors.New("commercial configuration scope is invalid")
	ErrInvalidVersion               = errors.New("commercial configuration version is invalid")
	ErrInvalidMinimumOrderSubtotal  = errors.New("commercial configuration minimum is invalid")
	ErrInvalidDeliveryFee           = errors.New("commercial configuration delivery fee is invalid")
	ErrInvalidFreeDeliveryThreshold = errors.New("commercial configuration free-delivery threshold is invalid")
)

func (facts Facts) Validate() error {
	switch {
	case !facts.Scope.CanonicalUUIDs():
		return ErrInvalidScope
	case facts.Version <= 0:
		return ErrInvalidVersion
	case facts.MinimumOrderSubtotalPaise <= 0:
		return ErrInvalidMinimumOrderSubtotal
	case facts.DeliveryFeePaise < 0:
		return ErrInvalidDeliveryFee
	case facts.FreeDeliverySubtotalThresholdPaise < facts.MinimumOrderSubtotalPaise:
		return ErrInvalidFreeDeliveryThreshold
	default:
		return nil
	}
}
```

`doc.go` describes only the three commercial facts and their ownership. Do not
add a repository interface, calculator, currency, schedule, default, generic
configuration type, or promotion vocabulary.

## Shared fixture

The JSON root is an array. Every case has exactly:

```json
{
  "name": "delivery_below_free_threshold",
  "minimum_order_subtotal_paise": 10000,
  "delivery_fee_paise": 500,
  "free_delivery_subtotal_threshold_paise": 25000,
  "subtotal_paise": 15000,
  "fulfilment_mode": "delivery",
  "expected_applied_delivery_fee_paise": 500,
  "valid": true
}
```

For invalid fact cases,
`expected_applied_delivery_fee_paise` is omitted. Include exactly these
behavioral boundaries at minimum:

- delivery below threshold;
- delivery exactly at threshold;
- pickup below threshold with expected fee zero;
- subtotal exactly at the minimum;
- threshold exactly equal to the minimum;
- minimum zero;
- negative delivery fee;
- threshold below minimum.

`fixture_test.go`:

- opens the fixture relative to the package;
- uses `json.Decoder.DisallowUnknownFields`;
- rejects a second JSON value/trailing data;
- requires unique non-empty names;
- accepts only `delivery` or `pickup`;
- requires non-negative subtotal;
- creates `Facts` with fixed canonical scope and `Version: 1`;
- requires `Validate()` success iff `valid` is true;
- requires expected fee for every valid case and forbids it for invalid cases.

All numeric fixture fields use `int64`/`Paise`; JSON floats are impossible
because decoding targets integer fields.

## RED/GREEN tasks

1. Add `TestFactsValidate/threshold_equals_minimum` before `facts.go`. Run the
   exact selector and record the compile failure for missing `Facts`.
2. Add only the alias, struct, sentinel errors, and validation shown above.
   Rerun the selector and require `PASS`.
3. Add table rows for invalid canonical scope, version zero, minimum zero,
   negative delivery fee, and threshold below minimum. Temporarily omit each
   corresponding validation branch once, prove its row fails, restore the
   branch, and prove the table passes. Assertions use `errors.Is`.
4. Add `TestCommercialConfigurationFixture` before the JSON file and prove the
   missing-file failure.
5. Add the strict decoder and fixture cases, then require the fixture test to
   pass.
6. Add a test-only negative architecture check over production `.go` files
   that rejects declarations or identifiers containing `Calculate`, `Quote`,
   `Discount`, `Promotion`, `Coupon`, `Currency`, `float32`, or `float64`.

## Focused verification and checkpoint

Run Go commands only through `zapna-cloud-worker`, from `services/core`:

```sh
go test ./internal/commercialconfig -run '^(TestFactsValidate|TestCommercialConfigurationFixture|TestCommercialConfigurationArchitecture)$' -count=1
go test ./internal/commercialconfig -count=1
go vet ./internal/commercialconfig
```

Run `git diff --check` locally. Expected: every command exits `0`, named tests
pass, vet emits no findings, and the diff check is clean. Record exact command,
exit, duration, pass/fail/skip summary, worker snapshot, and artifact path.

Commit only the five owned paths:

```sh
git add services/core/internal/commercialconfig
git commit -m "feat(v2-039): define commercial facts"
```

Do not merge until Plan 02 returns `APPROVE_PLAN_01`.
