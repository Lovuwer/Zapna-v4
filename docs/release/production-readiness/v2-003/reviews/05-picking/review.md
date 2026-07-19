# V2-003 Plan 06 Independent Picker Review

## Findings

No P0-P2 findings remain.

## Review Binding

- Reviewed base SHA: `26d6da5400117865be4e4455c3cb345fa3095dcb`
- Reviewed head SHA: `310b0e8406ace24a194dd7b27d3895c8098c85fe`
- Reviewed code source SHA: `2e28f0d1327ace26cb934cb1f1ecc9c84254569f`
- Plan 05 initial source SHA: `b02fb4afc5e161614ada3caf496acd514095d8e2`
- Source manifest SHA-256:
  `913ac30be6ac151421b3cfad7b2fd81e43d2a0c38a1e3bd89af96d453d66d906`
- Canonical spec: `docs/specs/V2-003-reservation-saga.md`
- Plans: `V2-003-01`, `V2-003-03`, `V2-003-05`, and `V2-003-06`
- Reviewer: independent `gpt-5.6 Luna`, reasoning effort `xhigh`

The worker retained the planning-base checkout with the reviewed package copied
into its source snapshot. The six-file remote manifest matched the Plan 05
verification manifest exactly, binding the remote results to the reviewed code
source rather than the worker checkout SHA.

## Review Results

- Only trusted `v2-016` facts with a matching order version and valid source
  metadata reach picker decisions. Picker capability, assignment, task
  availability, and release time remain V2-016/V2-068 prerequisites.
- Claim records only `scheduled -> picking`. First `Picked` requests the exact
  line-state/revision and stock-consume effects, and records
  `first_picked_at` exactly once.
- Both cancellation race orderings are fixture-backed. Cancellation-first
  leaves the closed snapshot unchanged on a later picker fact; first-Picked
  first returns `order.cancellation_window_closed` without effects.
- Partial unavailable requests exact line release, availability-zero, and
  either the typed `picker_line_unavailable` trigger or the positive frozen
  line-total due decrement. It does not alter the frozen delivery fee,
  recompute minimum-order eligibility, or close the remaining order.
- The final unavailable line emits only `all_lines_unavailable` for captured
  Razorpay, or closes the exact remaining manual amount due. It releases only
  the current line plus any present window/task resources and ends
  `unable_to_fulfil`.
- Packing requires `picking`, every line terminal, and at least one Picked
  line. It is mode-neutral and requests no rider assignment or operator
  approval.
- Exact decisions, rejection purity, immutable input snapshots, line
  revisions, timelines, amount due, window/task projections, and the four
  sequence fixtures are asserted.
- V2-038 remains refund eligibility and exact obligation-allocation authority.
  V2-068 remains transaction, locking, idempotency-result, stock, window,
  refund-obligation, audit, outbox, and runtime authority.
- No picker repository, stock adapter, refund calculator, substitution,
  barcode, offline queue, provider call, transaction scaffold, dependency,
  registry, factory, or speculative abstraction was introduced.
- Ponytail full is satisfied: one focused decision function, plain data, and
  standard-library tests cover the declared behavior.

## Prior Finding Resolution

- Deep immutable fixture snapshots, exact status timelines and line revisions,
  rejection purity, and malformed financial-projection coverage were repaired
  in `2e28f0d1327ace26cb934cb1f1ecc9c84254569f`.
- Replacement fresh verification and the repaired six-file source manifest
  were bound in `310b0e8406ace24a194dd7b27d3895c8098c85fe`.

## Verdicts

`slice_scope_verdict: APPROVE_SLICE_SCOPE`

`production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`

Blocker class: `future_full_spec_gate`. Full readiness still requires the later
V2-068 order-root persistence, transaction, locking, RLS, idempotency, API,
security, observability, rollback, staging, and dependent-spec evidence.

## Verification

- Worker source manifest: exit `0`; six files; SHA-256
  `913ac30be6ac151421b3cfad7b2fd81e43d2a0c38a1e3bd89af96d453d66d906`.
- Focused picker/race suite: exit `0`; package `0.009s`, elapsed `0.37s`.
- Identical focused suite: exit `0`; result `(cached)`, elapsed `0.17s`.
- Fresh focused suite with `-count=1`: exit `0`; package `0.009s`, elapsed
  `0.42s`.
- Fresh full package with `-count=1`: exit `0`; package `0.011s`, elapsed
  `0.36s`.
- `gofmt -l internal/orderlifecycle/*.go`: exit `0`; no files reported.
- `go vet ./internal/orderlifecycle`: exit `0`; no findings, elapsed `0.15s`.
- Go caches remained enabled:
  `GOMODCACHE=/home/jtkongogle25_gmail_com/go/pkg/mod` (`7.1G`) and
  `GOCACHE=/home/jtkongogle25_gmail_com/.cache/go-build` (`7.8G`).
- BuildKit `v2-029-remote` was running at v0.31.2 with `24.85GB` retained;
  no cache clean or prune ran.
- The first combined final command used `cd ..` from `services/core`, so its
  trailing integrity substep addressed nonexistent paths and produced an empty
  manifest. Tests, formatting, and vet in that command passed, but that
  integrity result was rejected. A corrected fail-fast six-file integrity
  command then passed with the expected manifest above.
- `git diff --check 26d6da5..310b0e8`: exit `0`; no whitespace errors.

## Residual Risks

- This pure-rule slice is intentionally not evidence for real order-root
  locking, Postgres/RLS behavior, stock/window writes, refund allocation,
  idempotent persistence, API wiring, observability, rollback, or production
  readiness.
