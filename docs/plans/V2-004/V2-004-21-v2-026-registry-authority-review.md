# V2-004 V2-026 Registry Authority Repair Review Plan

> **For agentic workers:** REQUIRED SUB-SKILL: use
> `verification-before-completion`, `requesting-code-review`,
> `golang-database`, and `golang-security`. Reviewers are read-only.

**Goal:** Independently prove the Plan 20 repair grants exactly enough
authority for the immutable V2-026 migration and no broader authority.

**Architecture:** One independent `codex-auto-review` reviewer performs the
forensic ACL/failure/evidence review. One independent Terra reviewer performs
source-authority, ownership, and readiness adjudication. Both bind their
verdict to the same immutable implementation head and reuse Plan 20 evidence.

**Tech Stack:** Read-only Git/catalog inspection, focused Go/PostgreSQL
reproductions only for proposed material findings, SHA-256 evidence.

---

## Immutable review inputs

The coordinator supplies:

- `IMPLEMENTATION_BASE_SHA`
- `IMPLEMENTATION_HEAD`
- four-file source manifest and SHA-256
- Plan 20 command ledger and disposable-database cleanup record
- amended contract SHA-256
  `74E8DA854006E5AFA111C6801192471EBF4FFCC9C1D92515982ED17130BB0F4D`
- immutable migration SHA-256
  `3D32E403308478494454703274644E3F8F7ED3654E164326A5A6C4B5D87729D8`

Reject review if ancestry fails, the worktree is dirty on an owned path, or
the implementation diff contains anything except:

```text
services/core/internal/databasemigrate/authority.go
services/core/internal/databasemigrate/authority_test.go
services/core/internal/databasemigrate/authority_integration_test.go
services/core/internal/testsupport/integrationdb/postgres_test.go
```

The migration must have no diff and must hash exactly. Plans/spec/evidence
commits are not implementation paths and cannot be substituted for the
implementation head.

## Independent forensic review — `codex-auto-review` xhigh

- [ ] Verify the exact INSERT/UPDATE/SELECT column sets, non-grantability, and
  absence of relation-level authority.
- [ ] Verify the single exact permissive `FOR ALL` policy is solely for
  `zapna_core_owner`, has identical normalized six-key `USING`/`WITH CHECK`
  predicates, RLS is enabled, and FORCE RLS is false.
- [ ] Hunt privilege escalation through partial/excess column ACL, relation
  ACL, default ACL, `PUBLIC`, runtime, migrator, application, raw executor,
  maintenance, unknown grantee, ownership, role membership, or grant option.
- [ ] Verify preflight accepts only legacy/exact phases and hostile drift fails
  before mutation.
- [ ] Verify one dedicated state loader/validator is used by cutover,
  snapshots, fingerprints, postflight, and unmanaged-authority enforcement;
  no checker has a weaker duplicate matrix.
- [ ] Verify rollback removes policy/RLS/ACL changes, retry converges,
  exact-state retry is idempotent, and committed-evidence-pending revalidates
  before success.
- [ ] Verify both repository-head paths run the unchanged migration through
  the existing V2-004 owner-switching runner: fresh six-row insertion and
  application-owner preseeded `ON CONFLICT` convergence. Both must preserve
  application ownership/behavior and security and deny unrelated keys with
  zero mutation.
- [ ] Check tests actually mutate each hostile ACL class and prove no mutation,
  rather than merely matching error text.
- [ ] Reuse recorded evidence. Run only the smallest Plan 20 selector needed
  to reproduce a proposed P0-P2.

## Independent authority review — Terra xhigh

- [ ] Confirm the amended V2-004 source contract hash is explicitly accepted
  by project owner/root coordinator Joel and is the review authority.
- [ ] Confirm V2-004 owns deployment authority only; V2-026 retains
  `auth_step_up_action` ownership, schema, rows, registry semantics, and
  consumer behavior.
- [ ] Confirm the unchanged migration hash and six protected-action rows match
  reviewed V2-026 Plans 24–25.
- [ ] Confirm no second authority, migration rewrite, V2-048 dependency,
  runtime privilege, OpenAPI/generated-client/runtime change, or broad legacy
  conversion was introduced.
- [ ] Confirm the exact matrix is sufficient for the immutable
  `INSERT ... ON CONFLICT DO UPDATE ...` statement and is minimal: INSERT and
  SELECT first 13 columns, UPDATE first 13 except `action_key` plus the three
  disabled metadata columns.
- [ ] Confirm the row-blind authority defect is closed by the exact six-key
  policy without FORCE RLS, so the application owner remains unchanged and
  the migration owner cannot inspect or mutate unrelated registry rows.
- [ ] Adjudicate reproduced material findings and record the sole scoped
  verdict plus independent production-readiness verdict.

## Finding and repair loop

Each finding records priority P0-P3, classification (`slice_owned`,
`inherited_global`, `external_evidence`, or `future_full_spec_gate`), exact
file/line, proof or focused selector, violated invariant, and minimal repair.

- [ ] Reproduce or prove every proposed P0-P2 before repair.
- [ ] The Plan 20 implementation owner repairs confirmed P0-P2 only within
  the four reserved files.
- [ ] Rerun the affected focused Plan 20 commands and refresh the immutable
  implementation head/manifest.
- [ ] Both reviewers rereview the complete repaired surface. Repeat until no
  valid P0-P2 remains.
- [ ] Record P3 without blocking.

## Final verdicts

The review record must include:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE | BLOCK_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

`APPROVE_SLICE_SCOPE` requires exact hashes, four-file scope, every required
Plan 20 command exit zero, zero skipped required tests, cleanup proof, and no
confirmed P0-P2. Production remains blocked only on the existing V2-004
external staging and rollback evidence; that does not block merging or
consuming this bounded review-clean authority repair.
