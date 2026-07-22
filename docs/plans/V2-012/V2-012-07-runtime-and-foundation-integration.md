# V2-012 Runtime And Foundation Integration Plan

> **For agentic workers:** Use `using-git-worktrees`, `executing-plans`, `test-driven-development`, `ponytail:ponytail`, `codebase-design`, `golang-database`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`, and `verification-before-completion`. This is the only plan allowed to wire shared V2-004/V2-026/V2-050 runtime surfaces.

**Goal:** Compose reviewed storepayments behavior into the server, the canonical V2-004 receipt ledger, tenant-safe jobs, and the merged V2-068 orderroot without creating a second authority.

**Bounded scope:** Integration adapters and runtime registration only. No new business decision, schema model, refund rule, generated contract, provider framework, or mobile UI belongs here.

**Architecture:** Huma handlers pass identity, order ID, callback data, request ID, and idempotency key only. The Razorpay webhook handler resolves the opaque path binding to a server-owned provider configuration, verifies the exact bounded raw body, and records one V2-004 receipt. A transaction-aware receipt adapter lets Plan 04 atomically apply receipt/payment/fact. Worker phases that call Razorpay claim and commit before HTTP; `jobs.RunWorkerUnit` is used only for transaction-contained claim/finalize/audit phases. The orderroot adapter delegates all order reads/fact mutations to the merged V2-068 interface.

**Foundation evidence and gaps:** Current `api.RawBodyCaptureHTTPMiddleware` uses unbounded `io.ReadAll`, while `webhooks.CaptureRawBody` is bounded to 1 MiB. Current `PostgresReceiptStore.UpdateState` opens its own transaction, so it cannot atomically join payment/outbox application. Current receipt lookup omits account scope. These are repaired here in V2-004 rather than worked around in a parallel ledger.

**Owning files:**

- Create `services/core/migrations/202607210014_v2_012_webhook_receipt_account_scope.sql`
- Create `services/core/internal/api/storepayments_handler.go`
- Create `services/core/internal/api/storepayments_handler_test.go`
- Modify `services/core/internal/api/request_id.go`
- Modify `services/core/internal/api/request_id_test.go`
- Modify `services/core/internal/webhooks/receipt_store.go`
- Modify `services/core/internal/webhooks/receipt_store_postgres.go`
- Modify `services/core/internal/webhooks/receipt_store_test.go`
- Create `services/core/internal/webhooks/razorpay_adapter.go`
- Create `services/core/internal/webhooks/razorpay_adapter_test.go`
- Create `services/core/internal/storepayments/orderroot_adapter.go`
- Create `services/core/internal/storepayments/orderroot_adapter_test.go`
- Create `services/core/internal/storepayments/credential_resolver.go`
- Create `services/core/internal/storepayments/credential_resolver_env.go`
- Create `services/core/internal/storepayments/credential_resolver_test.go`
- Create `services/core/internal/storepayments/config_activation.go`
- Create `services/core/internal/storepayments/config_activation_test.go`
- Create `services/core/cmd/storepayments-config/main.go`
- Create `services/core/cmd/storepayments-config/main_test.go`
- Create `services/core/internal/jobs/storepayments.go`
- Create `services/core/internal/jobs/storepayments_test.go`
- Modify `services/core/internal/httpserver/server.go`
- Modify `services/core/internal/httpserver/server_test.go`
- Modify `services/core/cmd/core/main.go`
- Modify `services/core/cmd/core/main_test.go`

## Task 1: Repair Exact Raw-Body And Receipt Seams

- [ ] Replace unbounded API raw-body capture with one bounded exact-byte owner using the V2-004 1 MiB limit; return a safe problem before signature verification when exceeded.
- [ ] In one commit, apply `202607210014_v2_012_webhook_receipt_account_scope.sql` and its code: detect conflicting legacy rows, replace global event uniqueness with `(provider, provider_account_ref, provider_event_id)`, and make every lookup/update require account scope. Never merge the schema ahead of the account-aware code.
- [ ] Enforce globally unique opaque `(provider, store_webhook_binding)` and an audited pre-tenant lookup restricted to `service:webhook-receipt-store`; it returns only tenant/store/config/account refs.
- [ ] Add column-level receipt UPDATE grants/policy for that service identity only when `resolved_tenant_id` equals the active `db.TenantContext`, plus an immutable-field trigger. The same tenant transaction locks/updates receipt, payment attempt, and outbox; test rollback of all three, illegal state transition, cross-tenant/account denial, and owner bypass.
- [ ] Make the migration `Down` refuse to restore global event uniqueness when cross-account collisions exist; otherwise remove only the new policy/trigger/index and preserve every receipt. Add DB-gate tests for both refusal and collision-free restoration.
- [ ] Implement Razorpay `SignatureVerifier`, event-ID extractor from `x-razorpay-event-id`, and binding/account resolver behind existing V2-004 interfaces.
- [ ] Extend receipt lookup/dedupe to include provider-account scope and add a transaction-aware lock/apply method that accepts caller `db.Tx`.
- [ ] Require verified state before handing raw bytes to storepayments; invalid signatures never parse business fields.
- [ ] Resolve tenant/store only from `store_webhook_binding` or persisted provider refs. Ignore/reject tenant/store from body, bearer, headers, or query.
- [ ] Prove invalid, unknown-binding, duplicate, cross-account, oversized, replay, and dead-letter paths.

## Task 2: Implement Thin Handlers

- [ ] Add the five Plan 00 handlers against the generated Plan 06 schemas.
- [ ] Customer endpoints derive actor and order ownership; operator read requires `payments.razorpay.diagnostics.read` plus outlet/order scope; webhook has provider-signature auth only.
- [ ] Apply V2-004 HTTP idempotency to both customer POSTs with canonical request hash and stored response.
- [ ] Map Plan 00 problems to stable statuses without leaking provider IDs/bodies/secrets.
- [ ] Keep GET routes available during rollback and return a safe recovery state for unknown/manual-review attempts.

## Task 3: Compose Credentials, Orderroot, And Jobs

- [ ] Implement the missing production credential resolver as a narrow storepayments port plus deterministic fake. The Phase 1 production adapter resolves only allowlisted deployment-injected environment secret handles from the persisted store/environment config, returns short-lived byte copies, and never accepts plaintext configuration through HTTP, logs, or audit.
- [ ] Register the private `storepayments.provider_config.activate` command behind `payments.razorpay.credentials.manage`, fresh step-up, store/environment scope, request ID, and safe audit; it stores only validated secret references and key ID, never secret bytes.
- [ ] Implement that command through `config_activation.go` and the non-interactive private `cmd/storepayments-config` entry point. It verifies actor capability and step-up event, canonical request idempotency, server-generates the opaque webhook binding, calls Plan 01 config compare-and-swap methods, and commits config version + audit + idempotency result atomically.
- [ ] Fail closed when a secret handle is missing, empty, wrong-mode, wrong-store, or not in the allowlist; prove test/live isolation and secret scrubbing. A future secret-manager backend is out of scope until an accepted foundation publishes it.
- [ ] Do not cache secret bytes. Pin config version/account/secret handles onto the logical attempt; rotation creates a new active config only for future orders, while unknown/replayed attempts resolve their original version. Offboarding disables new work but retains recovery access under audited break-glass policy until all unknown attempts settle.
- [ ] Make `payments.razorpay.live_mode.enabled` additionally require an active live config and explicit release evidence; test mode cannot use live refs and vice versa.
- [ ] Implement the production `OrderRootPort` adapter using only merged V2-068 `payment.describe`, payment authorization/fact application, and refund `claim_due`/describe/reserve/outcome commands plus V2-004 idempotency. Do not query order/balance tables directly, expose a transaction, or open a nested transaction.
- [ ] Register bounded commands for provider-order reconciliation, verified receipt apply, payment fact dispatch, V2-068 outstanding-obligation claim, refund execute, and refund reconciliation.
- [ ] Split provider jobs into claim transaction → provider call → finalize transaction. Never invoke HTTP inside `RunWorkerUnit`'s transaction.
- [ ] Preserve webhook ingest, apply, reconcile, fact dispatch, existing reservation recovery, and safe reads when new order/refund guards are rolled back.

## Task 4: End-To-End Runtime Tests

- [ ] Exercise create → callback capture → fact apply, create timeout → receipt reconcile, webhook-first capture, callback/webhook duplicate, late capture → obligation, and all four refund reasons with deterministic fakes.
- [ ] Exercise server restart after each durable boundary and two concurrent workers.
- [ ] Assert no direct order SQL, no second receipt/outbox, no provider call while a tx is open, no cross-tenant read, and no raw payload/secret log.

Run:

```powershell
Push-Location services/core
go test ./internal/storepayments ./internal/webhooks ./internal/jobs ./internal/api ./internal/httpserver ./internal/authz -run 'Test.*(V2012|Razorpay|StorePayment)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
Push-Location services/core
go test ./internal/storepayments ./internal/webhooks ./internal/jobs ./internal/api ./internal/httpserver ./internal/authz -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

Required Postgres integration:

```powershell
if (-not $env:ZAPNA_TEST_DATABASE_URL) { throw 'ZAPNA_TEST_DATABASE_URL is required for V2-012 runtime verification' }
Push-Location services/core
go test ./internal/storepayments ./internal/webhooks ./internal/jobs -run 'Test.*(Postgres|RLS|Atomic|Crash|Concurrent)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

## Task 5: Independent Review

- [ ] Ask three independent `gpt-5.6 Luna` reviewers with `xhigh` reasoning: V2-004 receipt/raw-body/tenant security, V2-068 transaction/orderroot ownership, and runtime worker/provider failure behavior.
- [ ] Fix all valid P0–P2 findings; repeat verification/review until `REVIEW_CLEAN`.
- [ ] Store commands, exits, restart/crash timelines, tenant-denial evidence, and verdicts under `docs/release/production-readiness/v2-012/evidence/07-runtime/`.

**Acceptance criteria:** Thin handlers expose five routes; V2-004 remains the only receipt/idempotency/tenant foundation; V2-068 remains the only order mutation authority; provider calls never run in transactions; rollback recovery remains operational.

**Dependencies and concurrency:** Requires Plans 03–06 plus merged and independently reviewed V2-003/V2-038/V2-068. V2-012 is the sole provider refund execution/reconciliation worker owner; V2-038 must not register a duplicate refund worker in `cmd/core/main.go`. Must use a dedicated integration worktree after shared V2-033 work merges. Do not run concurrently with another change to the listed shared runtime files.
