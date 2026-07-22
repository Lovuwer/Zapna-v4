# V2-003 Plan 04 Independent Payment Review

## Findings

No P0-P2 findings remain.

## Review Binding

- Reviewed base SHA: `04b3d1db79da0e59f5d3ebb15795080827b9cbce`
- Reviewed head SHA: `4e602a783d4170cfaa86d45a136508196f25e548`
- Reviewed code source SHA: `7f836693827182b32b5453ba35e9c3ec204f47bd`
- Plan 03 initial source SHA: `18e4898457180d4c22b0e000a2b4cb275c74a52f`
- Source manifest SHA-256: `1d907ef940c25448148cae4651cbebf618e2e5c49132850b16b5973a606cabe9`
- Canonical spec: `docs/specs/V2-003-reservation-saga.md`
- Plans: `V2-003-01`, `V2-003-03`, and `V2-003-04`
- Reviewer: independent `gpt-5.6 Luna`, reasoning effort `xhigh`

The worker retained the planning-base checkout and the reviewed package as
copied untracked source. All seven remote blob IDs matched the files under the
reviewed code source SHA, so the remote results are bound to the reviewed
source rather than the worker checkout SHA.

## Review Results

- All money is integer paise. The slice compares verified facts with frozen
  paise values but performs no refund-liability arithmetic.
- Only verified `v2-012` payment facts can change capture, failure, or refund
  projections. Expiry remains a separate V2-068-owned command path.
- Capture before the persisted deadline records
  `awaiting_payment -> confirmed -> scheduled`. Capture at or after the exact
  deadline closes and releases the order atomically, records capture, and emits
  only the typed `late_capture_after_closed_order` refund trigger.
- Expiry accepts the exact deadline and later, rejects one nanosecond before,
  and rejects impossible manual, captured, or refund projections without
  effects.
- Cancellation remains open through picking only while
  `first_picked_at` is absent. The opposite race ordering returns
  `order.cancellation_window_closed`; Plan 05 owns the later Picked-side
  rejection after cancellation.
- Exact replay is absorbed by V2-004/V2-068 idempotency and advanced snapshots
  emit no duplicate effects. Closed orders accept only the allowed late-capture
  projection and never reopen fulfilment.
- Capture, failure, refund, expiry, cancellation, and sequence tests assert
  exact decisions and complete resulting immutable snapshots.
- V2-038 remains refund eligibility and allocation authority. V2-068 remains
  persistence, transaction, locking, idempotency-result, stock, capacity,
  refund-obligation, audit, outbox, and runtime authority.
- No provider adapter, provider payload, secret, PII, retry engine,
  idempotency store, transaction code, refund arithmetic, configurable expiry,
  registry, factory, or speculative abstraction was introduced.
- Ponytail full is satisfied: the implementation uses focused functions,
  ordinary structs, a single shared projection validator, and standard-library
  tests.

## Prior Finding Resolution

- Exact-deadline closure, malformed payment projections, full sequence
  snapshots, and cancellation projection validation were repaired in
  `981011329545b076b2678774f84739776c6c9b93`.
- Impossible expiry projections and terminal replay precedence were repaired
  in `0528bd4ca1dc1dd2e9ad2383242fe32b2d49fb57`.
- The missing `v2-012` producer gate and incomplete exact
  decision/full-snapshot assertions were repaired in
  `7f836693827182b32b5453ba35e9c3ec204f47bd`.

## Verdicts

`slice_scope_verdict: APPROVE_SLICE_SCOPE`

`production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`

Blocker class: `future_full_spec_gate`. Full readiness still requires the later
V2-068 order-root persistence, transaction, locking, RLS, idempotency, API,
security, observability, rollback, staging, and dependent-spec evidence.

## Verification

- Remote source manifest: exit `0`; SHA-256
  `1d907ef940c25448148cae4651cbebf618e2e5c49132850b16b5973a606cabe9`;
  all seven remote blob IDs matched code source `7f83669`.
- Focused payment/race suite: exit `0`; package `0.012s`, elapsed `0.39s`.
- Identical focused suite: exit `0`; result `(cached)`, elapsed `0.17s`.
- Fresh focused suite with `-count=1`: exit `0`; package `0.010s`, elapsed
  `0.39s`.
- Fresh full package with `-count=1`: exit `0`; package `0.007s`, elapsed
  `0.39s`.
- `gofmt -l internal/orderlifecycle/*.go`: exit `0`; no files reported.
- `go vet ./internal/orderlifecycle`: exit `0`; no findings, elapsed `0.16s`.
- Go caches remained enabled:
  `GOMODCACHE=/home/jtkongogle25_gmail_com/go/pkg/mod` (`7.1G`) and
  `GOCACHE=/home/jtkongogle25_gmail_com/.cache/go-build` (`7.8G`).
- BuildKit `v2-029-remote` was running at v0.31.2 with `30.44GB` retained;
  no cache clean or prune ran.
- `worker.ps1 stop` and the following status check both reported
  `TERMINATED`.

## Residual Risks

- This is a pure-rule slice. It is intentionally not evidence for real
  Razorpay execution, Postgres/RLS behavior, order-root atomicity, runtime
  idempotency, API wiring, observability, rollback, or production readiness.
