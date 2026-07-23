# V2-067 Profile And Address Store Independent Review Plan

> **Reviewer mode:** Read-only. Use independent GPT-5.6 Luna at `xhigh` for
> this security/privacy/database surface. Use Ponytail full,
> `golang-database`, `golang-security`, `golang-testing`,
> `zapna-with-tenant`, and `zapna-pii-scrubber-india`. The reviewer does not
> edit files and cannot approve production readiness.

**Goal:** Establish that Plan 03's migration and repository are an isolated,
reversible V2-067 persistence slice and cannot cross either tenant or customer
actor boundaries.

## Entry Gate And Exact Inputs

The review is blocked unless:

- the V2-004 migration-authority remediation is merged to the integration
  base and its recorded verification is accepted;
- Plan 02 recorded `APPROVE_SLICE_SCOPE`;
- the Plan 03 implementation commit is immutable and its evidence includes
  every command, exit code, pass count, and worker termination state; and
- the migration collision scan found only the Plan 03-owned reservation.

Set `BASE_SHA` to the approved Plan 01 commit and `HEAD_SHA` to the Plan 03
commit:

```powershell
git rev-parse --verify "$env:BASE_SHA^{commit}"
git rev-parse --verify "$env:HEAD_SHA^{commit}"
$allowed=@(
  'services/core/migrations/202607230067_v2_067_customer_context.sql',
  'services/core/internal/customercontext/store.go',
  'services/core/internal/customercontext/store_test.go',
  'services/core/internal/customercontext/store_integration_test.go'
)
$unexpected=@(git diff --name-only "$env:BASE_SHA...$env:HEAD_SHA" |
  Where-Object { $_ -notin $allowed })
if ($unexpected.Count) { throw "Out-of-scope paths: $($unexpected -join ', ')" }
git diff "$env:BASE_SHA...$env:HEAD_SHA" -- $allowed
```

Read the applicable AGENTS, V2 foundation guide, V2-004 and V2-026 Plan 00,
V2-067 spec, Plans 00-03, the verified V2-004 migration-authority evidence,
and the exact diff.

## Required Review Matrix

Required skills for this review task: `dispatching-parallel-agents`, Ponytail
full, `golang-database`, `golang-security`, `golang-testing`,
`zapna-with-tenant`, and `zapna-pii-scrubber-india`.

### Migration authority and schema

- [ ] Only `202607230067_v2_067_customer_context.sql` is added; its ID and
  filename are unique across every registered worktree.
- [ ] The migration has exactly four V2-067 tables, the specified composite
  keys/checks/FKs, immutable address versions, monotonic selection facts, and
  an empty-only Down.
- [ ] V2-026's actor is referenced without creating customer-account,
  session, OTP, phone-normalization, or capability authority.
- [ ] Runtime grants follow the verified V2-004 owner/runtime split and do not
  alter default privileges.
- [ ] No receiver, cart, quote, order, serviceability, route, SQLC, generated,
  HTTP, or central-runtime surface is present.

### Auth and forced RLS

- [ ] Every table enables and forces RLS.
- [ ] `USING` and `WITH CHECK` require both `app.tenant_id` and
  `app.actor_id = customer_actor_id`; absent/malformed settings fail closed.
- [ ] Tests use a real NOBYPASSRLS runtime role and prove forced RLS, not only
  query predicates, hides same-tenant other-customer rows and cross-tenant
  rows.
- [ ] Store SQL repeats tenant plus customer ownership, parameterizes every
  value, checks affected-row counts, and returns non-enumerating not-found
  errors.
- [ ] Repository interface, constructor, concrete type, and every load/write
  method are unexported and require a caller-supplied transaction; no
  importable Store/mutator can bypass Plan 05 audit/idempotency.

### Privacy, concurrency, and rollback

- [ ] Profile phone is created only from V2-026 normalized authenticated
  phone, cannot resolve identity, and is immutable through rename.
- [ ] No PII appears in logs, metrics, traces, audit fields, fixtures, errors,
  command output, or evidence.
- [ ] Address-version and selection changes lock the right roots, enforce
  exact expected versions, and roll back fully on conflict or injected error.
- [ ] No ordinary mutation can minimize or delete records; schema support
  does not activate an unowned retention policy.
- [ ] Migration rollback refuses non-empty tables, while application rollback
  requires no destructive database action.

## Focused Reproduction

Reuse Plan 03 evidence unless a concrete P0-P2 needs reproduction. If needed,
start the worker once, run only:

```powershell
scripts/worker.ps1 start
scripts/worker.ps1 run -RemoteCommand 'cd services/core && go test -tags=integration ./internal/customercontext -run "^(TestV2067CustomerContextMigration|TestStoreOwnershipIsolation|TestStoreAddressSelectionConcurrency)$" -count=1'
scripts/worker.ps1 stop
scripts/worker.ps1 status
```

The last status must be `TERMINATED`. Record exact command, exit code, and
test summary.

## Verdict And Repair Loop

Record each finding with priority, exact path/line, reproducible evidence,
violated invariant, and owning slice. Emit:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE | BLOCK_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

Conditional approval is blocking. Confirm every P0-P2 against the source and
evidence before repair. A valid material finding returns to Plan 03 for a
focused failing regression and minimum repair, followed by fresh verification
and a new independent review. Plan 05 starts only after no valid P0-P2 remains.
