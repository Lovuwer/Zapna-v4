# V2-029 Migration-Credential Preflight Ownership Plan

> **Owner/reviewer mode:** V2-029 owner only. Use `using-git-worktrees`,
> `ponytail:ponytail` at `full`, `codebase-design`, `golang-security`,
> `verification-before-completion`, `requesting-code-review`, and a read-only
> independent Luna `xhigh` reviewer. Run Node tests/diagnostics only on
> `zapna-cloud-worker`.

**Goal:** Replace Plan 08's retroactive self-authorization with an explicit
V2-029 owner decision for the production deployment preflight that rejects
administrative/runtime/migrator credential path or value reuse.

**Architecture:** Keep the existing typed `upload-rc-preflight.ts` seam and its
virtual filesystem test. Do not move credential validation into Compose,
synthetic fixtures, a router, or a fallback path. The expected result is owner
adoption of the existing narrow diff; source repair is permitted only for a
valid material finding inside the two exact files.

---

## Exact Files And Forbidden Scope

Read V2-029 spec, Plans 00/11, V2-004 Plans 08/10/13, and the base-to-head diff.

Owned decision file:

- `docs/plans/V2-029/V2-029-11-seaweedfs-openbao-release-candidate.md`

Only if review finds a valid P0–P2, repair:

- `scripts/v2-029/upload-rc-preflight.ts`
- `scripts/v2-029/upload-rc-preflight.test.mjs`

No other file may change. In particular, do not edit Compose/policy, contract,
synthetic, router, secret-generation, runtime, migration, V2-004 Plan/spec, or
evidence files.

## Task 1: Forensic owner review

- [ ] Create the Plan 10 V2-029 worktree from the exact fixed base; verify HEAD,
  branch, and clean status.
- [ ] Review the complete diff in the two preflight files, not Plan 08's
  `approved` wording.
- [ ] Prove the source:
  - checks exactly the three database credentials only for `start-stack`;
  - canonicalizes and rejects duplicate paths before Compose render;
  - reads bounded credential syntax and rejects duplicate values before
    Compose render;
  - never prints, returns, hashes, caches, or stores secret values;
  - has no fallback to caller environment or another secret name;
  - keeps phase-specific inventory exact;
  - does not widen filesystem reads beyond already validated secret paths.
- [ ] Prove the test mutates only virtual secret entries, asserts no Compose
  command ran on rejection, and covers same-path and same-value independently.

## Task 2: Focused cloud test

- [ ] Run exactly:

```powershell
& $worker run -RemoteCommand "cd '$remoteRepo' && node --experimental-strip-types --test scripts/v2-029/upload-rc-preflight.test.mjs"
```

Expected: all tests in that file pass. This slice does not rerun stack,
synthetic, Compose, or repository suites merely for confidence.

- [ ] If a suspected material issue needs reproduction, add the smallest
  failing case to `upload-rc-preflight.test.mjs`, run this same file, and make
  the minimum source change. No refactor is authorized.

## Task 3: Record the real V2-029 decision

- [ ] Add a section to V2-029 Plan 11 named
  `V2-004 Migration Credential Preflight Ownership Decision` recording:
  - the two exact source/test paths;
  - the reviewed base and exact immutable source SHA;
  - the invariant above;
  - the exact Node command/exit/summary;
  - independent reviewer model role `GPT-5.6 Luna`, effort `xhigh`, read-only;
  - findings/resolutions and `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`;
  - explicit prohibition on fallback, refactor, router, Compose-policy, or
    credential reuse.
- [ ] Do not claim V2-004, V2-029, or production readiness. Production verdict
  remains `BLOCK_NOT_PRODUCTION_READY`.

## Task 4: Commit and hand off

- [ ] Run `git diff --check`.
- [ ] If no material source defect exists, commit only the Plan 11 owner
  decision, which cites the already-reviewed source SHA:
  `docs(v2-029): own migration credential preflight`.
- [ ] If repair was required, first commit only the two source/test files with
  `fix(v2-029): enforce distinct migration credentials`, verify/review that
  immutable source commit, then commit Plan 11 separately citing it.
- [ ] Hand the source SHA, the later owner-decision commit SHA, and reviewer
  verdict to Plan 15. The owner plan never attempts to embed its own resulting
  commit SHA. Plan 15 may cite the decision; it may not reinterpret or widen it.

## Acceptance Criteria

- [ ] V2-029—not V2-004 Plan wording—owns the production preflight.
- [ ] The exact test passes on the cloud worker.
- [ ] No credential value is exposed or reused and no fallback exists.
- [ ] No unrelated V2-029 surface changes.
- [ ] Final scoped verdict is explicit and production readiness remains
  blocked.
