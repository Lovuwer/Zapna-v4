# V2-071 Advisory And Configuration Behavior Implementation Plan

> **For agentic workers:** Use `executing-plans` or `subagent-driven-development`; use `ponytail:ponytail` at `full` intensity and checkbox tracking.

**Goal:** Implement customer/operator advisory reads and idempotent future configuration/close behavior behind unregistered HTTP adapters.

**Bounded scope:** Own only `services/core/internal/fulfilmentwindows/**`. Publish handler constructors and DTOs for later integration, but do not edit central route records, OpenAPI, generated clients, shared problems/capabilities, runtime wiring, or order admission.

**Architecture:** A transaction-free service receives trusted identity/quote facts from narrow ports, calls the tenant store, and returns safe DTOs. Customer results are advisory; V2-068 alone makes the final capacity decision. Mutations compose V2-004 stored-response idempotency and audit in one tenant transaction.

**Tech Stack:** Go 1.26.4, Huma v2 DTOs, pgx v5, V2-004 idempotency/audit/problem helpers, table-driven and Postgres integration tests.

---

## Dependencies, Foundations, And Skills

- Requires Plan 04 `APPROVE_SLICE_SCOPE`.
- Uses V2-004 idempotency/audit/problem envelope, V2-026 trusted authorization facts, V2-050 route conventions, and merged Plan 01/03 contracts.
- V2-014 quote/serviceability adapter and V2-068 order selection remain forbidden until merged. Customer service accepts a data-only `QuoteWindowFacts` port implemented by later wiring.
- Required skills: `ponytail:ponytail`, `codebase-design`, `test-driven-development`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, `requesting-code-review`.

## Exact Files

- Modify: `services/core/internal/fulfilmentwindows/store.go`
- Create: `services/core/internal/fulfilmentwindows/service.go`
- Create: `services/core/internal/fulfilmentwindows/service_test.go`
- Create: `services/core/internal/fulfilmentwindows/mutation.go`
- Create: `services/core/internal/fulfilmentwindows/mutation_integration_test.go`
- Create: `services/core/internal/fulfilmentwindows/http.go`
- Create: `services/core/internal/fulfilmentwindows/http_test.go`

No other file is owned by this slice.

`store.go` is included only to split the accepted Plan 03 configuration helper
into private row-insert and event-append helpers. This lets Plan 05 preserve
the required `template -> already-materialized slots -> event/audit -> stored
response` ordering without duplicating persistence SQL or creating another
store authority. The existing Plan 03 method remains behavior-compatible.

## Published Interfaces

Publish narrow data DTOs for the five operations from Plan 00. Customer input contains trusted `TenantID`, `StoreID`, `OutletID`, `QuoteID`, `QuoteVersion`, mode, and serviceability result; no address or coordinates. Customer output returns only currently available windows with the safe snapshot, selected quote version, and `advisory=true`; it has no invented `limited` band or raw counter.

Constructors:

```go
NewService(clock Clock, database db.Beginner, quoteFacts QuoteFactsReader, idempotencyStore *idempotency.PostgresStore, auditWriter audit.TxWriter, observer Observer) *Service
NewHTTPHandlers(service *Service, authorize Authorize, problems ProblemWriter) HTTPHandlers
```

`NewService` constructs the private Postgres store from `database`; runtime code never names an unexported type. `Observer` accepts only enum-validated advisory/configuration/materialization facts and is invoked after a read result or successful transaction. Observer/exporter failure is best-effort and recorded by the existing observability health path; it never changes the HTTP/business result.

```go
type Observer interface {
    ObserveAdvisory(mode Mode, result AdvisoryResult)
    ObserveConfiguration(action ConfigurationAction, result MutationResult)
    ObserveMaterializationFailure()
}
```

The three enum types have closed constants only; no identifier or arbitrary string is accepted.

`HTTPHandlers` exposes the five named handler values for Plan 09/11. It does not register routes. `Service` is the exported transaction-free behavior seam. The two mutation handlers use `idempotency.ValidateKey` and `CanonicalRequestHash` but **must not** be wrapped by ordinary `idempotency.Middleware`. Private `runMutation` calls `BeginTx` exactly once inside one `db.WithTenant`, then unexported Plan 03 `db.Tx` helpers, event insert, `audit.RequiredWriteTx`, and `CompleteStoredResponseTx` on that same transaction. Exact replay/key-reuse/in-progress results exit before domain writes and write required safe audit facts in that transaction. No independently transacting `Store`, `Idempotency`, or `Audit` interface is allowed.

Private sequence in `mutation.go`:

```go
func (s *Service) runMutation(ctx context.Context, cmd mutationCommand, apply func(context.Context, db.Tx) (mutationResponse, error)) (mutationResponse, error) {
    if err := cmd.Validate(); err != nil { return mutationResponse{}, err }
    var out mutationResponse
    err := db.WithTenant(ctx, s.database, cmd.TenantContext(), func(ctx context.Context, tx db.Tx) error {
        begin, err := s.idempotencyStore.BeginTx(ctx, tx, cmd.IdempotencyRecord())
        if err != nil { return err }
        if begin.Outcome == idempotency.BeginReplay {
            out = responseFromStored(begin.Record)
            return audit.RequiredWriteTx(ctx, s.auditWriter, tx, out.ReplayAuditEntry)
        }
        if begin.Outcome == idempotency.BeginKeyReuse || begin.Outcome == idempotency.BeginInProgress {
            out = problemResponseForBegin(begin)
            return audit.RequiredWriteTx(ctx, s.auditWriter, tx, out.DenialAuditEntry)
        }
        if begin.Outcome != idempotency.BeginStarted { return idempotency.ErrStoreUnavailable }
        out, err = apply(ctx, tx)
        if err != nil { return err }
        if err = audit.RequiredWriteTx(ctx, s.auditWriter, tx, out.AuditEntry); err != nil { return err }
        return s.idempotencyStore.CompleteStoredResponseTx(ctx, tx, out.StoredResponse(cmd))
    })
    return out, err
}
```

## Tasks

### Task 1: Customer advisory service

- [ ] RED tests: own-quote required; stale quote; unserviceable delivery; pickup bypass; delivery/pickup guards; today/tomorrow only; disabled/closed/cutoff/full windows excluded; tomorrow remains visible while store is closed; Kolkata boundaries; deterministic materialization.
- [ ] Implement `ListCustomerWindows` using server time and trusted quote facts. It may materialize the bounded horizon through Plan 03, then reads canonical slots. It must not reserve, increment, or promise capacity.
- [ ] Map exact stable problem codes and never return tenant/store/internal event fields.

### Task 2: Operator reads

- [ ] RED tests for assigned outlet derivation, role/capability denial, tenant isolation, paging/order stability, and safe counts.
- [ ] Implement template/slot reads. Sort by local service date, start time, then mode. Expose `booked_count` only to authorized operator output.

### Task 3: Future template mutation

- [ ] RED tests for capability `fulfilment_windows.owner.configure`, request-body scope injection, invalid two-hour shape, started/past windows, a later-today window, capacity below existing bookings, duplicate/replayed/conflicting idempotency keys, audit rollback, and delivery/pickup toggle independence.
- [ ] Add route/service tests proving ordinary pre-begin middleware is absent, `BeginTx` runs once, replay preserves the exact stored status/body and reconstructs only the fixed cache/idempotency headers, key reuse/in-progress fail safely, and timeout-after-commit retries replay without another domain event, success audit, or configuration write. The required replay audit remains append-only.
- [ ] Decode `preparation_lead_minutes` as `*int`: omitted defaults to 60, explicit `0` remains zero, and negative values fail validation. Persist the resolved non-null value and test cutoff freezing for omitted and zero.
- [ ] Implement one V2-004 tenant transaction ordered `idempotency -> template/slots -> event/audit -> stored response`. Use existing fingerprint canonicalization and `CompleteStoredResponseTx`; exact replay returns the original status/body.
- [ ] For not-started slots, permit capacity changes when `new_capacity >= booked_count`, including later-today increases/reductions. State disable/enable affects later admission only. A booked slot's time/mode cannot be retimed, removed, or changed; destructive edits and below-floor capacity return `confirmed_orders_present`. Booking snapshots remain immutable.

### Task 4: Close mutation

- [ ] RED tests for `operator.close`, trusted outlet, slot/version mismatch, already closed replay, a close with confirmed orders, cutoff lowered to database close time, structural version increment, idempotency conflict, audit failure rollback, and concurrent close.
- [ ] Implement close through the Plan 03 store and same stored-response transaction pattern. Closing with confirmed orders succeeds, blocks only later admissions, and does not cancel, hide, or release accepted orders/capacity.
- [ ] Add slot-lock/policy interleaving tests for both orderings without creating an order or capacity writer here: an admission-side slot lock/decision before close can complete before the close, while a committed close makes the later policy decision return `closed`. Plan 07 owns the end-to-end assertions that the first ordering retains an accepted order and the second creates no order or stock commitment.

### Task 5: Unregistered HTTP adapters and privacy

- [ ] Build request/response decoding for the five operations and use existing V2-004 problem writer semantics. Reject unknown fields, malformed UUIDs, body tenant/store/outlet/actor fields, and unsupported modes.
- [ ] Prove handlers are not reachable from the current router until Plan 11.
- [ ] Scrub logs/audit/metrics: no quote body, address, phone, coordinates, raw token, raw idempotency key, or customer ID. Audit contains safe actor/outlet/slot/action/result/correlation facts.
- [ ] Add compile-time assertions that adapters satisfy the later integration shape; do not create a second router.
- [ ] Test `Observer` after advisory/config success, materialization failure, rollback suppression, and exporter failure. Observer facts contain no IDs or free-form labels.

### Task 6: Verify and commit

```powershell
Push-Location services/core
go test ./internal/fulfilmentwindows -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
if ([string]::IsNullOrWhiteSpace($env:ZAPNA_TEST_DATABASE_URL)) { throw 'ZAPNA_TEST_DATABASE_URL is required' }
go test -v -tags=integration ./internal/fulfilmentwindows ./internal/db -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
go test -race ./internal/fulfilmentwindows -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
rg -n "\\+91[6-9][0-9]{9}|Bearer [A-Za-z0-9._-]+|\"(phone|address|latitude|longitude|raw_idempotency_key)\"\\s*:" services/core/internal/fulfilmentwindows
if ($LASTEXITCODE -eq 0) { throw 'privacy scan found forbidden fixture or payload data' }
if ($LASTEXITCODE -ne 1) { exit $LASTEXITCODE }
git diff --check
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

- [ ] Expected: all commands exit `0`; the privacy scan finds no unsafe fixture/log/audit field. The central V2-071 security gate belongs to Plan 11 and is not claimed here.
- [ ] Commit only owned package paths as `feat(v2-071): add window advisory and configuration`.
- [ ] Request Plan 06; do not begin Plan 07 based on this unmerged worktree.

## Failure, Retry, Rollback, And Observability

- Reads may be safely retried and return advisory truth at request time.
- Mutation retries require the same idempotency key/fingerprint. Timeout after commit is recovered by stored-response replay.
- Database/audit/idempotency failure rolls back the whole mutation.
- Local guards stop new advisory/config actions as specified but never block accepted booking reads/release.
- Product code records safe result/reason facts through an injected observer; Plan 11 registers central metrics. No slot/order/tenant IDs become metric labels.

## Acceptance Criteria

- [ ] All five behaviors exist as testable but unregistered handlers.
- [ ] Reads are advisory and never consume capacity.
- [ ] Mutations use the accepted V2-004 idempotency/audit authorities atomically.
- [ ] No shared/generated file, order transaction, hold, PII, new client, or central route was introduced.
