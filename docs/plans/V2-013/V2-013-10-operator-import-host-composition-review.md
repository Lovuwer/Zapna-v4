# V2-013 Plan 10: Operator Import Host Composition Review

## Purpose

Independently decide whether Plans 08-09 produce a safe, executable,
test-hosted `/operator/imports` slice without duplicating or weakening an
accepted product or foundation authority.

## Reviewer

Use one independent read-only `gpt-5.6-luna` reviewer at reasoning effort
`max`. The reviewer did not implement the plan or code. A later implementation
review must use another independent Luna-max turn or agent.

Reviewer findings are inputs, not facts. The reviewer must reproduce a claimed
behavior with the narrowest focused test/live probe or prove it directly from
the authoritative source/plan. Only confirmed P0-P2 findings enter the repair
loop. Batch repairs by owning surface, rerun affected verification, and request
a fresh bounded review.

## Plan review checklist

- [ ] The plan reuses the merged V2-029, V2-033, V2-035, V2-025, V2-024,
  V2-068, V2-039, V2-026, V2-050, and V2-004 modules and creates no parallel
  product runtime.
- [ ] One migrated product database and one Core own the import transaction;
  there is no internal HTTP apply, nested transaction, domain-local
  idempotency, or direct product-row fixture write.
- [ ] The rejected app-login migration helper and broad grants cannot land.
- [ ] Synthetic/test resource classification is exact and precedes mutation.
- [ ] Browser, logs, evidence, and source cannot expose TOTP seed, session
  reference key, Gemini key, database/storage credentials, signed transfer
  fields, raw prompts/responses, or sensitive workbook rows.
- [ ] Fresh TOTP evidence is created after the challenge, bound to the same
  actor/tenant/session/device/challenge, and verified by unchanged V2-026.
- [ ] Creator and approver are distinct active `tenant_member` actors in the
  same tenant/store/outlet, each with an independent device/session/TOTP
  handoff. The creator performs run creation; only the distinct approver
  performs approval/apply.
- [ ] Operator approval evidence is a genuine host-owned disposable
  attestation bound to the exact V2-025 run/version/preview/scope inputs, not a
  constant or a screen-inferred success. Exact-tuple retry is deterministic,
  changed tuples cannot reuse the reference, V2-026 fixture setup creates
  none, unchanged V2-025 owns approval replay/idempotency, and every emitted
  value matches the accepted `approval:` safe-reference constraint.
- [ ] `tenant_member` compatibility does not grant backend authority; every
  action remains capability checked and protected server-side.
- [ ] Storage rewriting is exact-origin, presigned-field preserving,
  redirect-denying, no-store, and loopback-only.
- [ ] Commands are focused, runnable through the cloud worker, and contain a
  real red/green seam plus an executable live walkthrough.

## Implementation review surfaces

1. Security and privacy: session/device/TOTP/step-up lifecycle, origin
   confinement, secrets, signed uploads, prompt/provider privacy.
2. Tenant and authority: exact scope rows, RLS/ACL preservation, capability
   denial, creator/approver separation, no direct catalog/stock writes, no
   duplicate migration/runtime.
3. Idempotency/concurrency/failure: exact retry keys, one-use proofs, upload
   retry, restart-safe workers, approval/apply replay, transaction and lock
   boundaries, crash/recovery behavior.
4. Test-host lifecycle: disposable classification, startup rollback,
   retained-success status, exactly one active product worker owner, original
   Core restoration, explicit bounded teardown, safe evidence.
5. Constructibility: a fresh reviewed checkout plus worker prerequisites can
   execute every command without relying on ignored `.codex-local` files.

## Required verdicts

Record both:

- `slice_scope_verdict: APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`
- `production_readiness_verdict: APPROVE_PRODUCTION_READY` or
  `BLOCK_NOT_PRODUCTION_READY`

The bounded slice may receive `APPROVE_SLICE_SCOPE` while production readiness
remains blocked by V2-024 legacy cutover/staging attestations or external
release evidence. Those release-only gates do not invalidate a review-clean
loopback operator milestone.

## Completion evidence

- [ ] Exact candidate SHA and scoped diff inventory.
- [ ] Exact cloud-worker commands, exit codes, pass/fail/skip counts, and
  durations or artifact paths.
- [ ] Fresh-factor live proof with safe metadata only.
- [ ] Workbook walkthrough screenshots and safe state transition evidence.
- [ ] Confirmed findings, focused reproductions, repairs, reruns, and final
  verdicts.
- [ ] Worktree/branch status and retained host URL/tunnel instructions.
- [ ] Worker status `RUNNING` and retained-host status, per the user's current
  request.
