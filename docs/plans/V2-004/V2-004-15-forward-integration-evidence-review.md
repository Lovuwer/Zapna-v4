# V2-004 Forward Integration, Evidence Replacement, And Review Plan

> **Execution mode:** Final integration owner only. Use
> `executing-plans`, `using-git-worktrees`, `ponytail:ponytail` at `full`,
> `codebase-design`, `golang-database`, `golang-testing`, `golang-security`,
> `zapna-with-tenant`, `dispatching-parallel-agents`,
> `review-failure-invariants`, `verification-before-completion`,
> `requesting-code-review`, and `zapna-slice-review-verdict`. All builds,
> tests, Docker operations, and diagnostics run on `zapna-cloud-worker`.

**Goal:** Establish accepted source authority, integrate the four disjoint
owner slices without rewriting history, replace retroactive scope claims,
invalidate the old commit-bound review, generate a new immutable candidate
evidence chain, and obtain a clean Plan 09 scoped verdict.

**Architecture:** One long-lived final integration worktree owns all shared
spec/Plan/runbook/evidence surfaces. It creates two prerequisite source-authority
commits, receives four `--no-ff` owner branches, then creates one immutable
combined candidate. A detached cloud-worker checkout generates four
candidate-addressed implementation artifacts. Independent read-only reviewers
consume that immutable source/evidence pair and add four review artifacts.
Existing evidence remains byte-identical and addressable as superseded history.

---

## Exact Shared Ownership

Only this worktree may modify/create:

- `docs/specs/V2-004-dedicated-migration-authority-amendment.md`
- `docs/specs/V2-004-dedicated-migration-authority-acceptance.json`
- `docs/plans/V2-004/V2-004-08-dedicated-migration-authority.md`
- `docs/plans/V2-004/V2-004-09-dedicated-migration-authority-review.md`
- `ops/runbooks/storefront-api-base.md`
- `docs/release/production-readiness/v2-004/evidence/migration-authority/supersession/56768a6d9f083856ebf7c8268f8af26c46a4cd1b.json`
- `docs/release/production-readiness/v2-004/evidence/migration-authority/candidates/<NEW_SOURCE_CANDIDATE>/implementation/{authority.json,migration.json,integration.json,verification-commands.json}`
- `docs/release/production-readiness/v2-004/evidence/migration-authority/candidates/<NEW_SOURCE_CANDIDATE>/review/{review.md,finding-resolution.json,integration.json,verification-commands.json}`

Do not modify/delete any file in the existing
`migration-authority/implementation` or `migration-authority/review`
directories. Product owners do not edit the shared paths above. This plan does
not edit V2-068, the dependency router, migrations, generated clients, OpenAPI,
SQLC, or unrelated product code.

## Task 1: Create and validate the final integration worktree

- [ ] Create the exact Plan 10 final integration worktree from
  `56768a6d9f083856ebf7c8268f8af26c46a4cd1b`.
- [ ] Verify:

```powershell
git rev-parse HEAD
git branch --show-current
git status --short
git log --oneline --no-merges 4d29f1b151f61e8dcdda5a7a8500f16f0a5f438e..HEAD
```

Expected: exact base head, branch `codex/v2-004-forward-integration`, clean
worktree, and the existing 22 linear commits untouched.

- [ ] Recompute and record SHA-256 for all eight old implementation/review
  artifacts. Stop if any differs from the audit:

```text
authority.json              0f805d42d364bf9545ce7de218b8c908213b5d6e372df20568933b061e027a52
migration.json              e27fe21a767aff74e5913eb273b20a4a6c785b63af44560face05c79dccf54c6
implementation/integration  7ac6d36367b014d0b5d99968724227f40bfa83c4a622594dc3afaae174d99d53
implementation/verification bce28ce0093d147e89331ab816681c62348aebc6c46c7ace9a677d6a571e82f1
review.md                    dfe2f1634363c2c7f5005f7d417c352bf6d9536525877018648edf7b041e7b12
finding-resolution.json     eb3f2a7e4f0401c410e6267c1cb467022902a19849beb1f744eac07c6e8eba57
review/integration          39f6cc292b63fb94d045b807a473a028c2fa17827733927a30ea3afeaceb8dab
review/verification         2c19a3c204099c53b11298af32e41e3d5e7a58e0bcc088b238f5f90d18954f28
```

## Task 2: Record real owner acceptance before implementation

### 2A. Accept the old proposal hash

- [ ] Obtain actual Commerce Platform, Security, and SRE decisions for exact
  amendment SHA-256
  `5b8e281e8b5e30d1c14392cb3ad3897c2d411d95adbc46bcafd37aa74c52e3be`.
- [ ] Create the Plan 10 exact acceptance JSON only after all three decisions
  exist. Use real owner identities, UTC RFC3339 decision times, and immutable
  decision references. No agent may fill, guess, or normalize a missing value.
- [ ] Validate exact keys, exact three roles, unique decisions, `ACCEPT`, and
  the actual file hash with a fail-closed inline Node check in Plan 10
  development-snapshot mode on the cloud worker. The remote base-plus-manifest
  and every overlaid file hash must match before validation.
- [ ] Commit only the acceptance JSON:
  `docs(v2-004): record migration authority owner acceptance`.

If any owner is missing or conditional, stop. This is an
`external_evidence` blocker.

### 2B. Make and accept the smallest forward amendment

- [ ] Modify only the amendment with these normative additions:
  1. creation namespace is `public` only;
  2. every non-system schema owner/ACL/effective application-runtime-migrator
     and `zapna_core_owner` privilege is inventoried;
  3. non-public schema inventory is preserved exactly and additive schemas or
     relations outside `public` fail;
  4. every `pg_default_acl` row and possibly empty entry list is inventoried
     with grantor; migrator/runtime-owned and every non-owner grant fail;
     cutover accepts only the exact legacy-absent or exact already-safe owner
     default phase, then establishes owner-global function/type defaults with
     no implicit `PUBLIC` authority; explicit per-object ACLs remain mandatory;
  5. exact cutover/Goose path is `pg_catalog, public, pg_temp`, with `pg_temp`
     explicit and last to prevent implicit temp-first relation/type resolution;
  6. preflight drift fails without mutation; post-Goose drift blocks runtime
     and uses the existing committed-evidence-pending forward-repair behavior.
- [ ] Do not change the role model, bounded all-tenant block, migration
  transaction semantics, V2-068 behavior, or legacy function inventory.
- [ ] Compute the amended file's lowercase SHA-256.
- [ ] Obtain fresh real Commerce Platform, Security, and SRE `ACCEPT` decisions
  for that exact new hash. Append a second complete acceptance entry. Do not
  treat acceptance of the old bytes as acceptance of the new bytes.
- [ ] Validate both entries and the current amendment hash through the worker
  in the same base-plus-manifest development-snapshot mode.
- [ ] Create the supersession JSON with exact schema:

```json
{
  "schema_version": "v2-004.migration-authority-supersession.v1",
  "invalidated_source_sha": "8aebbd8b7bd7442df681bb9c16c27739d35ddf9e",
  "invalidated_implementation_evidence_sha": "9f9162ce43b1c75d9a43e68adfcd5f757adc0d7b",
  "invalidated_review_head_sha": "56768a6d9f083856ebf7c8268f8af26c46a4cd1b",
  "status": "invalidated_by_forward_remediation",
  "reason_codes": [
    "non_public_namespace_boundary",
    "temporary_schema_shadowing",
    "v2_012_postgres_coverage_disabled",
    "missing_owner_acceptance",
    "retroactive_scope_authorization"
  ],
  "findings": [
    {
      "id": "V2-004-FWD-001",
      "severity": "P1",
      "classification": "slice_owned",
      "reason_code": "non_public_namespace_boundary"
    },
    {
      "id": "V2-004-FWD-002",
      "severity": "P1",
      "classification": "slice_owned",
      "reason_code": "temporary_schema_shadowing"
    },
    {
      "id": "V2-004-FWD-003",
      "severity": "P2",
      "classification": "slice_owned",
      "reason_code": "v2_012_postgres_coverage_disabled"
    },
    {
      "id": "V2-004-FWD-004",
      "severity": "P1",
      "classification": "external_evidence",
      "reason_code": "missing_owner_acceptance"
    },
    {
      "id": "V2-004-FWD-005",
      "severity": "P2",
      "classification": "slice_owned",
      "reason_code": "retroactive_scope_authorization"
    }
  ]
}
```

- [ ] Reject unknown fields and any credential, URL, salt, database/tenant
  identity, row/SQL/provider payload, invented owner, or replacement success
  claim.
- [ ] Commit only the amended spec, updated acceptance JSON, and supersession
  JSON: `docs(v2-004): tighten migration authority contract`.
- [ ] Record this commit as `AUTHORITY_CONTRACT_SHA`; Plan 11 branches from it.

The supersession record invalidates the old active review claim without
deleting or modifying its historical artifacts. It does not claim a replacement
exists yet.

## Task 3: Receive the four reviewed owner slices

- [ ] Require each branch to be clean, scoped to its plan, freshly verified on
  the worker, and independently review-approved.
- [ ] Review each diff before merge:

```powershell
$ownerHead = git rev-parse $ownerBranch
git diff --name-status 56768a6d9f083856ebf7c8268f8af26c46a4cd1b..$ownerHead
git diff --check 56768a6d9f083856ebf7c8268f8af26c46a4cd1b..$ownerHead
```

- [ ] Merge with `--no-ff` in exact order:

```powershell
git merge --no-ff codex/v2-029-preflight-owner-review
git merge --no-ff codex/v2-071-bounded-fixture-owner-review
git merge --no-ff codex/v2-012-exact-head-fixture-remediation
git merge --no-ff codex/v2-004-authority-boundary-remediation
```

- [ ] Stop on any unexpected path or conflict; do not resolve by discarding an
  owner's changes.
- [ ] Confirm V2-029 and V2-071 owner plans record actual decisions and
  reviewed commit SHAs; V2-012 has removed both skips; Plan 11's AST gate admits
  only the exact literal V2-012/V2-071 fixture calls.

## Task 4: Replace Plan 08/09 retroactive scope wording

- [ ] In Plan 08's Exact Owned Files, replace every transitive `approved`
  statement with a table containing:
  `path`, `decision`, `owning spec/plan`, `decision commit/reference`,
  `authorized invariant`, and `forbidden widening`.
- [ ] Record exact decisions:
  - two synthetic source files: prior coordinator authorization;
  - synthetic test: narrow fixture-validation authorization from Plan 10;
  - V2-033 privilege integration test: narrow NOBYPASS fixture-pool
    substitution from Plan 10;
  - preflight source/test: merged V2-029 Plan 11 owner decision;
  - fulfilment test: merged V2-071 Plan 03/04 owner decision;
  - storepayments test: merged V2-012 Plan 01 repair/ownership.
- [ ] State explicitly that the former V2-012 blanket skip is rejected and
  superseded, not approved.
- [ ] State that no unlisted path is authorized.
- [ ] Replace old amendment hash prerequisites with the current accepted hash
  and acceptance-record path while retaining the old-hash acceptance history.
- [ ] Change Plan 08/09 namespace/default-ACL/temp requirements to the accepted
  amended contract.
- [ ] Change canonical evidence output to the candidate-addressed replacement
  paths. Mark the old fixed directories historical/superseded and immutable.
- [ ] In Plan 09, require reviewers to validate both acceptance entries, the
  exact current amendment hash, supersession record, owner decision commits,
  namespace/default ACL/temp hostile tests, the five restored V2-012 tests plus
  the hostile membership test, and new candidate/evidence binding.
- [ ] Update the runbook with:
  public-only namespace checks, all-schema/default-ACL preflight, explicit
  `pg_temp` last, failure classification, old-chain invalidation, replacement
  evidence location, and no long-running privileged URL.
- [ ] Do not alter the base V2-004 spec, V2-068, router, generated output, or
  unrelated runbook behavior.

## Task 5: Pre-candidate combined-source review

- [ ] Dispatch three independent read-only reviewers in parallel:
  - Terra `xhigh`: architecture, source authority, owner decisions, merge
    history, exact files, spec/Plan synchronization;
  - Luna `xhigh`: PostgreSQL schema/relation/default-ACL/temp/RLS/role/cutover;
  - Luna `xhigh`: V2-012/V2-029/V2-071 fixtures, AST gate, failure behavior,
    commands, evidence design.
- [ ] Record exact model role/effort and correct every valid P0–P2 before
  declaring a source candidate.
- [ ] Record the reviewed combined tree hash and exact changed-file manifest.
  If a reviewer needs reproduction, the verification coordinator may run only
  its smallest focused command from a manifest-addressed remote snapshot; that
  development result is not final evidence.
- [ ] Run `git diff --check` locally. Do not run a build, test, Docker, docs,
  spec, or diagnostic gate locally.

## Task 6: Create the immutable replacement source candidate

- [ ] After all fixes, verify clean intended diff and exact path ownership.
- [ ] Commit the shared Plan 08/09/runbook changes:
  `docs(v2-004): synchronize migration authority remediation`.
- [ ] This final combined source/config/test/spec/plan/runbook HEAD is
  `NEW_SOURCE_CANDIDATE`.
- [ ] Record:

```powershell
$env:NEW_SOURCE_CANDIDATE = git rev-parse HEAD
git status --short
git diff --check 56768a6d9f083856ebf7c8268f8af26c46a4cd1b..$env:NEW_SOURCE_CANDIDATE
git diff --name-status 56768a6d9f083856ebf7c8268f8af26c46a4cd1b..$env:NEW_SOURCE_CANDIDATE
```

Expected: clean; no forbidden path; old evidence files byte-identical.

No source/config/test/spec/plan/runbook change is permitted after this point. A
change requires a new candidate and invalidates every generated replacement
artifact.

## Task 7: Generate replacement implementation evidence once

- [ ] Use the Plan 10 absolute `$worker`, `$remoteRepo`, and `$remoteEnv`
  protocol. Start the worker, create a fresh detached remote worktree at exactly
  `NEW_SOURCE_CANDIDATE`, and prove clean status, matching SHA, matching reviewed
  tree hash, and matching changed-file manifest.
- [ ] Reuse dependency/compiler/BuildKit caches only with matching toolchain and
  lockfile fingerprints. Do not reuse a generated artifact as new evidence.
- [ ] Provision the one pinned loopback PostgreSQL 16.8 container and its
  mode-`0600` ephemeral environment file. From the detached candidate, run all
  five exact affected commands in Plan 10, the affected runner contract, and
  the changed-doc/spec gates:

```powershell
& $worker run -RemoteCommand "cd '$remoteRepo' && node --experimental-strip-types --test scripts/v2-004/migration-authority-integration.test.mjs"
& $worker run -RemoteCommand "cd '$remoteRepo' && corepack pnpm repo:spec"
& $worker run -RemoteCommand "cd '$remoteRepo' && corepack pnpm repo:docs"
```

  Database/shared-state lanes are serial. Verbose Go output must show every
  selected test ran with zero skips. Do not rerun
  `upload-rc-synthetic.test.mjs` when its source/test hashes still match the old
  verified ledger SHA-256
  `bce28ce0093d147e89331ab816681c62348aebc6c46c7ace9a677d6a571e82f1`;
  record that ledger hash and current input hashes. The foundation run below
  freshly exercises the V2-033 fixture path.
- [ ] Do not run `repo:test:unit`, repository-wide typecheck/test, all-package
  Go, V2-068, or unrelated product tests.
- [ ] If an affected gate fails because of source, config, test, spec, plan, or
  runbook bytes, stop before foundation evidence, make a forward fix, repeat
  Task 5, create a replacement candidate, and rerun the final affected gates
  from that replacement. Never edit the existing candidate.
- [ ] Run the final foundation integration exactly once:

```powershell
& $worker run -RemoteCommand "cd '$remoteRepo' && node scripts/v2-004/migration-authority-integration.mjs --suite foundation --report 'docs/release/production-readiness/v2-004/evidence/migration-authority/candidates/$candidate/implementation/integration.json'"
```

This run must include the ten authority/default selectors and the existing
V2-033 preservation selectors. It must not run orderroot/all or product-owned
V2-012/V2-071 migrations.

- [ ] Generate fresh `authority.json` and `migration.json` through the existing
  cutover/migration CLI evidence outputs inside that same detached candidate.
- [ ] Create
  `verification-commands.json` schema
  `v2-004.migration-authority-remediation-verification.v1` containing:
  candidate SHA; generated time; exact engine versions; lockfile/package
  hashes; exact fresh affected/foundation commands, exits, durations, and
  summaries; reused old-ledger hash plus unchanged input file hashes; and
  SHA-256 of `authority.json`, `migration.json`, and `integration.json`.
- [ ] Exact-schema validation rejects unknown fields, non-zero/missing commands,
  wrong SHA, stale input hashes, and sensitive content.
- [ ] In `finally`, remove the focused PostgreSQL container and credential
  environment file, stop the worker, and confirm exact status `TERMINATED`.
- [ ] Transfer only the four generated files to the same candidate-addressed
  local path. Verify embedded SHA and hashes locally without editing them.
- [ ] Commit only those four files:
  `docs(v2-004): record replacement migration authority evidence`.
- [ ] Record this commit as `NEW_IMPLEMENTATION_EVIDENCE`.

## Task 8: Execute independent Plan 09 review

- [ ] Reviewers are read-only. Dispatch in parallel:
  - Terra `xhigh`: accepted amendment/acceptance, ownership, architecture,
    complete base-to-head forward history, candidate/evidence chain;
  - Luna `xhigh`: PostgreSQL roles/RLS/schema/default ACL/temp/cutover and
    credentials;
  - Luna `xhigh`: runner/AST/V2-012/V2-029/V2-071 fixture isolation and tests;
  - Luna `xhigh`: evidence privacy, hashes, failure/rollback, operations, Plan
    08/09 compliance.
- [ ] Every reviewer records exact model role/effort, source candidate,
  implementation-evidence commit, independence/read-only status, findings
  first, and failure classification.
- [ ] Reuse the fresh final ledger. Do not rerun broad/foundation tests merely
  for confidence. Reproduce a suspected material finding only with the smallest
  focused worker command. Stop and confirm `TERMINATED`.
- [ ] A valid source P0–P2 invalidates Tasks 6–8: batch fixes, create a new
  candidate, and regenerate replacement evidence once. A review-artifact-only
  defect does not authorize source edits.
- [ ] Create exactly four candidate-addressed review artifacts:
  - `review.md`;
  - `finding-resolution.json`;
  - `integration.json` (the one final foundation report copied/hashed for
    review, not a second confidence run);
  - `verification-commands.json`.
- [ ] Review artifacts bind `NEW_SOURCE_CANDIDATE` and
  `NEW_IMPLEMENTATION_EVIDENCE` at chain level through review
  `verification-commands.json`. That file hashes all four implementation
  artifacts—including the byte-identical copied `integration.json`—and the
  other three review artifacts; it excludes its own self-hash. The copied
  integration report remains byte-identical and therefore retains only its
  candidate binding; do not edit it to add the implementation commit.
- [ ] Evidence contains no credentials, URLs, salts, database/tenant
  identities, row payloads, SQL/provider contents, or per-tenant counts.
- [ ] Commit only the four review files:
  `docs(v2-004): record replacement migration authority review`.

## Task 9: Final decision report

Report:

- worktree/branch;
- old 22-commit chain and every forward commit in order;
- `AUTHORITY_CONTRACT_SHA`, all four owner heads/merge commits,
  `NEW_SOURCE_CANDIDATE`, `NEW_IMPLEMENTATION_EVIDENCE`, and review head;
- changed files grouped by Plans 11–15;
- every remote command, exit, duration, pass/fail/skip summary, cache/snapshot
  identity, artifact path/hash, and final worker `TERMINATED`;
- real acceptance record status without inventing identities;
- reviewer models/efforts, findings/resolutions, and final verdicts;
- inherited trusted-staging/rollback blocker and V2-068 future gate;
- merge order/collision notes and an explicit no-squash recommendation.

Final allowed decisions:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE | BLOCK_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

Do not return `APPROVE_PRODUCTION_READY`, claim V2-004 overall readiness, merge,
or push.

## Acceptance Criteria

- [ ] Old and amended hashes each have real three-owner acceptance.
- [ ] Old evidence bytes remain intact and its active claim is explicitly
  invalidated.
- [ ] Product ownership comes from V2-012/V2-029/V2-071 decisions, not Plan 08
  self-authorization.
- [ ] Namespace/default ACL/temp and five-test repairs are integrated and
  focused-verification clean.
- [ ] New source, implementation evidence, and review commits form an
  unambiguous immutable forward chain.
- [ ] No valid P0–P2 remains and scoped review is explicit.
- [ ] Production readiness remains blocked by inherited/external/future gates.
