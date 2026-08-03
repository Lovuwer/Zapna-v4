# V2-013 Retry-Safe Operator Host Connection Review

## Purpose

Independently determine whether Plan 11 is the minimum safe completion of
Plans 08-09 and connects the already implemented import-control-room
authorities without duplicating them.

## Reviewer

Use one read-only `gpt-5.6-luna` reviewer at reasoning effort `max` for plan
review and a different Luna-max reviewer for the final implementation
candidate. Reviewers reproduce or prove every material finding before
reporting it and never repair their own findings.

## Plan review

- [ ] The plan changes only disposable fixture/host lifecycle code and package
  invocation, not a product authority.
- [ ] Retry convergence is exact-key and marker-gated; it cannot mutate an
  unknown/shared/production database.
- [ ] Upserts refresh only the disposable actor identity and same-actor device
  proof material needed by the newly created Kratos identities. A conflicting
  actor type or device owner fails closed rather than being rebound.
- [ ] Upserts are disabled on a fresh start. Retry convergence is authorized
  only by the same failed run or exactly recovered stale start, exact captured
  target bindings, and the same non-secret tenant/store/outlet/actor/device
  fingerprint.
- [ ] Capability retry cannot add wildcard or unplanned grants, and the exact
  post-seed set plus tenant-membership source, null case, and non-expired
  authority remain verified.
- [ ] Failure diagnostics are a closed non-secret stage code, not raw
  exceptions or logs persisted into state.
- [ ] Preflight failures mutate nothing; partial integrated launch failures
  remove exact marker-owned resources before provider restoration.
- [ ] A hard process/worker stop during seed or presentation leaves a
  mode-0600 safe-stage journal plus supervisor ownership markers written before
  child spawn. The next start recovers matching process groups and marker-owned
  integrated resources, restores the exact original provider ID/state, scrubs
  proofs, persists the explicitly defined recovered-failed state, and only
  then retries. Unknown or reused PIDs fail closed.
- [ ] An atomic launcher lease prevents a live concurrent `start` from being
  mistaken for a stale crash. Dead-owner takeover is atomic, exact-record
  validated, and limited to host-private lease directories.
- [ ] Docker mutation uses the immutable container ID captured by the
  immediately preceding validated inspection. Rebinding a reusable container
  name cannot redirect stop/start/remove to a replacement.
- [ ] Provider Postgres seeding and provider/auth Core environment reads use
  their captured IDs. The Kratos resource's current ID is revalidated before
  identity mutation. A same-name Postgres/Core/Kratos replacement fails before
  reading credentials or writing fixture rows.
- [ ] Startup rollback still restores the original provider Core and removes
  only exact marker-owned host resources.
- [ ] The package command uses an ignored config path but never commits or
  prints config/secret contents.
- [ ] The plan reuses Plan 09's generated-client dashboard and one integrated
  Core/product database; no internal HTTP apply or nested transaction appears.
- [ ] V2-024 Plan 12B and production rollout remain a release-only blocker.

## Implementation review

Review the complete Plan 09/11 candidate for:

1. exact retry/restart behavior after failure at every startup boundary;
2. actor/device/session/TOTP separation and least-privilege capabilities;
3. tenant/store/outlet confinement and unchanged RLS/ACL behavior;
4. secret containment in source, process arguments, state, logs, responses,
   screenshots, and bundle;
5. one active product scheduler/Core and exact failure rollback;
6. documented start/status behavior from a fresh reviewed checkout plus the
   private ignored config; and
7. live server-owned state progression through published confirmation.

## Root-owned final gates and walkthrough

- [ ] After the implementation review is clear, run `corepack pnpm repo:spec`
  and `corepack pnpm repo:docs` once from the final candidate. Run local
  `git diff --check`.
- [ ] Read the complete `computer-use:computer-use` skill before controlling
  the rendered host.
- [ ] Use `ITEMS NEW.xlsx` at the creator origin, then the distinct approver
  origin, through upload, scan, parse/stage, mapping, row decisions,
  validate/preview, protected approval, atomic apply, refresh, and V2-024
  catalog/stock confirmation.
- [ ] Record only safe IDs, hashes, statuses, timestamps, screenshots, console
  summary, and network pass/fail. Never record secrets, signed fields, raw
  prompts/responses, workbook bytes, or row contents.
- [ ] Leave the dashboard, supporting stacks, and worker running for the user.

## Verdicts

Record:

- `slice_scope_verdict: APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`
- repository state: `REPO_COMPLETE`, `RELEASE_BLOCKED`, or
  `EXTERNAL_E2E_BLOCKED`
- production-readiness verdict only if explicitly assigned as a milestone
  reviewer.

Confirmed P0/P1 findings receive focused repair, verification, and affected
rereview. Confirmed P2 findings receive focused repair and narrow
confirmation. P3 findings are recorded and nonblocking.
