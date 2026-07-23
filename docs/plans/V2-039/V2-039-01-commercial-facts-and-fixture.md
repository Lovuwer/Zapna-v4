# V2-039 Plan 01: Commercial Facts and Shared Fixture

## Outcome and boundaries

Create the smallest domain contract for three outlet-scoped integer-paise facts
and one fixture that the later V2-068 decision tests can consume. Do not add SQL,
HTTP, mutation, calculation, a generic configuration abstraction, or a pricing
engine.

Required skills: `writing-plans`, `codebase-design`, Ponytail `full`,
`domain-modeling`, `golang-security`, `golang-testing`,
`zapna-paise-discipline`, `zapna-with-tenant`, and
`verification-before-completion`.

## Owned files

Create only:

- `services/core/internal/commercialconfig/doc.go`
- `services/core/internal/commercialconfig/facts.go`
- `services/core/internal/commercialconfig/facts_test.go`
- `services/core/internal/commercialconfig/fixture_test.go`
- `services/core/internal/commercialconfig/testdata/v2_039_commercial_configuration_cases.json`

Plan 02 is read-only. Plans 03 and 05 must not modify these files.

## Exact contract

`facts.go` defines:

```go
package commercialconfig

type Paise = catalog.Paise

type Facts struct {
    Scope                               tenantscope.Scope
    Version                             uint64
    MinimumOrderSubtotalPaise           Paise
    DeliveryFeePaise                    Paise
    FreeDeliverySubtotalThresholdPaise  Paise
    EffectiveAt                         time.Time
}
```

Add `func (f Facts) Validate() error`. Validation is pure and enforces:

- `f.Scope.CanonicalUUIDs()` returns true;
- `Version > 0` and `Version <= math.MaxInt64`, matching PostgreSQL `BIGINT`;
- `MinimumOrderSubtotalPaise > 0`;
- `DeliveryFeePaise >= 0`;
- `FreeDeliverySubtotalThresholdPaise >=
  MinimumOrderSubtotalPaise`;
- `EffectiveAt` is non-zero.

Define stable sentinel errors for invalid scope, version, each paise constraint,
and effective time. Errors contain no tenant, outlet, money value, or raw input.
Use the existing `catalog.Paise`; do not define a struct, float conversion,
currency code, arithmetic helper, quote result, or fulfillment-mode decision.

## Shared fixture schema

The JSON file is an array with these exact fields:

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

Include at least:

- delivery below threshold;
- delivery exactly at threshold;
- pickup below threshold with expected fee zero;
- threshold exactly equal to minimum;
- minimum equal to zero;
- negative delivery fee;
- threshold below minimum.

The last three have `valid:false`; their expected fee field is omitted. This
package verifies only fact validity and fixture shape. The later Plan 07 makes
V2-068 consume the same fixture and assert the expected fee. That prevents
V2-039 from becoming a duplicate calculator.

`fixture_test.go` uses `json.Decoder.DisallowUnknownFields`, rejects trailing
JSON, requires unique non-empty case names, and bounds all fixture integers to
`int64`. It converts valid cases into `Facts` with fixed canonical scope,
version 1, and a fixed UTC timestamp and calls `Validate`.

## RED/GREEN tasks

1. **RED — fact shape and valid boundary.** Write
   `TestFactsValidate/threshold_equals_minimum` first. Expected result:
   `go test ./internal/commercialconfig -run
   '^TestFactsValidate/threshold_equals_minimum$'` fails to compile because
   `Facts` does not exist. Add only the type alias, struct, and enough validation
   for this case; rerun and expect `PASS`.
2. **RED — one invariant at a time.** Add named tests for invalid scope,
   version zero, minimum zero, negative fee, threshold below minimum, and zero
   time. Each must fail before its one validation branch is added, then pass.
   Assert `errors.Is`, never full internal error text.
3. **RED — strict fixture.** Add `TestCommercialConfigurationFixture` before
   the JSON file; expect `open ... no such file`. Add the fixture and strict
   decoder; expect `PASS`.
4. **GREEN — negative architecture checks.** Confirm there is no
   `Calculate`, `Quote`, `Discount`, `Promotion`, `Coupon`, `Rule`, `Currency`,
   or `float` declaration under this package.

## Verification and checkpoint

Run through `zapna-cloud-worker`, one command at a time:

```sh
go test ./services/core/internal/commercialconfig -run '^(TestFactsValidate|TestCommercialConfigurationFixture)$' -count=1
go test ./services/core/internal/commercialconfig -count=1
go vet ./services/core/internal/commercialconfig
git diff --check
```

Expected: exit 0 for every command, named tests `PASS`, no vet output, and no
diff errors. Record command, exit code, pass summary, and worker run artifact.
Commit only owned files with:

```sh
git commit -m "feat(v2-039): define commercial facts"
```

Do not merge until Plan 02 returns no valid P0-P2 finding.
