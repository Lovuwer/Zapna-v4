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

- [x] The plan changes only disposable fixture/host lifecycle code and package
  invocation, not a product authority.
- [x] Retry convergence is exact-key and marker-gated; it cannot mutate an
  unknown/shared/production database.
- [x] Upserts refresh only the disposable actor identity and same-actor device
  proof material needed by the newly created Kratos identities. A conflicting
  actor type or device owner fails closed rather than being rebound.
- [x] Upserts are disabled on a fresh start. Retry convergence is authorized
  only by the same failed run or exactly recovered stale start, exact captured
  target bindings, and the same non-secret tenant/store/outlet/actor/device
  fingerprint.
- [x] Capability retry cannot add wildcard or unplanned grants, and the exact
  post-seed set plus tenant-membership source, null case, and non-expired
  authority remain verified.
- [x] Failure diagnostics are a closed non-secret stage code, not raw
  exceptions or logs persisted into state.
- [x] Preflight failures mutate nothing; partial integrated launch failures
  remove exact marker-owned resources before provider restoration.
- [x] A hard process/worker stop during seed or presentation leaves a
  mode-0600 safe-stage journal plus supervisor ownership markers written before
  child spawn. The next start recovers matching process groups and marker-owned
  integrated resources, restores the exact original provider ID/state, scrubs
  proofs, persists the explicitly defined recovered-failed state, and only
  then retries. Unknown or reused PIDs fail closed.
- [x] An atomic launcher lease prevents a live concurrent `start` from being
  mistaken for a stale crash. Dead-owner takeover is atomic, exact-record
  validated, and limited to host-private lease directories.
- [x] Docker mutation uses the immutable container ID captured by the
  immediately preceding validated inspection. Rebinding a reusable container
  name cannot redirect stop/start/remove to a replacement.
- [x] Provider Postgres seeding and provider/auth Core environment reads use
  their captured IDs. The Kratos resource's current ID is revalidated before
  identity mutation. A same-name Postgres/Core/Kratos replacement fails before
  reading credentials or writing fixture rows.
- [x] Startup rollback still restores the original provider Core and removes
  only exact marker-owned host resources.
- [x] The package command uses an ignored config path but never commits or
  prints config/secret contents.
- [x] The plan reuses Plan 09's generated-client dashboard and one integrated
  Core/product database; no internal HTTP apply or nested transaction appears.
- [x] V2-024 Plan 12B and production rollout remain a release-only blocker.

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
- [x] Read the complete `computer-use:computer-use` skill before controlling
  the rendered host.
- [ ] Use `ITEMS NEW.xlsx` at the creator origin, then the distinct approver
  origin, through upload, scan, parse/stage, mapping, row decisions,
  validate/preview, protected approval, atomic apply, refresh, and V2-024
  catalog/stock confirmation.
- [x] Record only safe IDs, hashes, statuses, timestamps, screenshots, console
  summary, and network pass/fail. Never record secrets, signed fields, raw
  prompts/responses, workbook bytes, or row contents.
- [x] Leave the dashboard, supporting stacks, and worker running for the user.

## Execution evidence

The final implementation reviewer was a read-only, independent Luna reviewer at
reasoning effort `max`. The reviewer confirmed no P0, P1, P2, or P3 findings on
the complete Plan 09/11 candidate and specifically proved:

- the proxy replaces spoofable incoming host-coordinate headers and injects
  only allowlisted, non-secret coordinates for approved dashboard targets;
- production dashboard configuration remains unchanged unless explicit
  disposable host mode is enabled;
- stopped-state retry requires the exact fixture fingerprint and captured
  bindings, while a fresh or mismatched state fails closed;
- browser digests are converted from `sha256:<64hex>` to the raw V2-029
  declaration form only at the generated-client adapter boundary, leaving the
  prefixed verifier representation unchanged; and
- no new upload, authorization, route, migration, catalog, stock, approval, or
  apply authority was introduced.

Focused cloud-worker evidence:

- `job-20260803T231311309Z-714cd80c`: both Plan 09 and Plan 11 execution
  capsules reported `READY`, exit `0`.
- `job-20260803T231427777Z-fa3efe12`: dashboard API-client tests passed
  `11/11` and TypeScript typecheck passed, exit `0`.
- `job-20260803T220842635Z-e9a267e4`: unchanged affected host lifecycle tests
  passed `51/51`, dashboard tests passed `23/23`, dashboard typecheck passed,
  and the focused Core runtime, step-up, and catalog-import Go packages passed,
  exit `0`.
- The checksum regression test first failed as expected, then passed `11/11`
  after the narrow representation fix.

The creator and approver origins and integrated Core health endpoint were live
and returned HTTP `200`. Computer Use reached the rendered dashboard, selected
the ordinary-stock flow, and opened the native chooser for `ITEMS NEW.xlsx`.
The browser automation boundary then denied the attachment: Computer Use
exposed the file control as read-only and Chrome returned
`fileChooser.setFiles: Not allowed`. No upload row was created. Chrome's own
troubleshooting guidance identifies the missing extension permission,
**Allow access to file URLs**, as the required external action. The permission
was not changed or bypassed. Therefore the end-to-end visual walkthrough is
truthfully recorded as externally blocked rather than passed.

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

Final recorded verdicts:

- `slice_scope_verdict: APPROVE_SLICE_SCOPE`
- repository state: `REPO_COMPLETE`
- milestone walkthrough state: `EXTERNAL_E2E_BLOCKED`
- production readiness: `BLOCK_NOT_PRODUCTION_READY`

The production verdict remains blocked by the deferred V2-024 legacy HTTP
cutover/release-evidence lane and by the uncompleted external browser
attachment walkthrough. Neither condition invalidates the bounded,
review-clean repository slice.
