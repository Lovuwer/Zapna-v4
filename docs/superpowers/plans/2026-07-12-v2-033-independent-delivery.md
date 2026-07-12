# V2-033 Independent Delivery Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Complete and review the V2-033 work that is independent of V2-029, open the draft PR, and stop after Plan 08 without implementing or mocking the upload-readiness boundary.

**Architecture:** Activate `MODEL-ORCHESTRATION`, finish the blocked Plan 02B/02 review gates, then execute the existing authoritative implementation/review pairs `03→04`, `05→06`, and `07→08`. Existing V2-033 plans remain the technical source of truth; this document owns sequencing, agent routing, PR continuity, and the independent stop boundary.

**Tech Stack:** GPT-5.6 implementation agents, Terra architecture/adjudication/readiness reviewers, Luna forensic reviewers, Go 1.26.4, PostgreSQL 16.8, Node.js gates, CSV, OOXML/Excelize, GitHub draft PR.

---

## Non-Negotiable Scope

- Worktree: `C:\Users\Joel\.config\superpowers\worktrees\Zapna-v3-master\codex-v2-033-parser-staging`.
- Branch: `codex/v2-033-parser-staging`.
- Complete only Plans 02B, 02, 03, 04, 05, 06, 07, and 08.
- Do not merge V2-029, create a production upload mock, or start Plan 09.
- Preserve V2-004, V2-026, and V2-050 ownership and every forbidden scope in Plan 00.
- Use one GPT-5.6 editor per slice. Reviewers are read-only.
- Confirm material reviewer findings before repair. Ignore stylistic perfection.
- Serialize exhaustive SQL-contract runs and other resource-contended commands.

### Task 1: Activate MODEL-ORCHESTRATION

**Files:**
- Execute: `docs/superpowers/plans/2026-07-12-model-orchestration-workflow.md`

- [ ] **Step 1: Execute every task in the model-orchestration implementation plan**

Expected: `AGENTS.md` links `docs/agent-guides/model-orchestration.md`; GPT-5.6/Terra/Luna routing is active; GPT-5.4 and GPT-5.5 are prohibited.

- [ ] **Step 2: Record the activation commit in `progress.md`**

Add the activation commit SHA to the current resume point without changing historical V2-033 evidence.

### Task 2: Align pending Plan 02 reviews with MODEL-ORCHESTRATION

**Files:**
- Modify: `docs/plans/V2-033/V2-033-02B-current-source-sql-contract-verifier-review.md`
- Modify: `docs/plans/V2-033/V2-033-02-schema-rls-immutable-staging-review.md`

- [ ] **Step 1: Add the keyword and command ownership to Plan 02B**

State that `MODEL-ORCHESTRATION` applies. Assign the full uncontended exhaustive command to the Luna coverage reviewer once. Assign focused worker-error/watchdog/cleanup tests to the Luna maintainability reviewer. Assign source-integrity hashes and evidence reconciliation to Terra. All reviewers consume the authoritative machine-readable exhaustive artifact; they do not duplicate the same CPU-heavy run without a specific freshness or dispute reason.

- [ ] **Step 2: Add the keyword and command ownership to Plan 02**

State that one authoritative combined verification run is recorded before review. Terra reviews schema/spec/ownership and evidence, one Luna reviews RLS/ACL/security, and one Luna reviews migration/query/concurrency/verifier integrity. Reviewers may run focused probes but must not launch simultaneous exhaustive or PostgreSQL environments.

- [ ] **Step 3: Verify and commit the plan correction**

Run:

```powershell
rg -n "MODEL-ORCHESTRATION|authoritative|Luna|Terra|serialize|simultaneous" docs/plans/V2-033/V2-033-02B-current-source-sql-contract-verifier-review.md docs/plans/V2-033/V2-033-02-schema-rls-immutable-staging-review.md
git diff --check
git add -- docs/plans/V2-033/V2-033-02B-current-source-sql-contract-verifier-review.md docs/plans/V2-033/V2-033-02-schema-rls-immutable-staging-review.md
git commit -m "docs: route V2-033 reviews by risk"
```

### Task 3: Complete Plan 02B review

**Files:**
- Read: `docs/plans/V2-033/V2-033-02B-current-source-sql-contract-verifier-review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/02b-current-source-verifier/review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/02b-current-source-verifier/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-033/reviews/02b-current-source-verifier/verification-commands.json`
- Create: `docs/release/production-readiness/v2-033/reviews/02b-current-source-verifier/exhaustive-review.json`

- [ ] **Step 1: Run one authoritative exhaustive verification**

```powershell
node --test --test-name-pattern="current V2-033 manifest inventory and exhaustive reparsing" tools/gate-runner/src/sql-contract/sql-contract.test.mjs
node --test --test-concurrency=1 tools/gate-runner/src/sql-contract/sql-contract.test.mjs
```

Expected: 89 units, 6,939 tokens, 11 blocks, 24 annotations, 28,254 real parses and owning-code observations, zero synthetic attempts, shards `7064/7064/7063/7063`, cleanup `4/4/0`, and runtime below 240 seconds.

- [ ] **Step 2: Dispatch the three independent read-only scopes**

- Luna coverage verifies inventory arithmetic, exact-once shards, owning-code proof, and evidence totals from the authoritative run.
- Luna maintainability runs focused modulo, malformed-result, worker-error, watchdog, and cleanup probes and checks the private-module boundary.
- Terra verifies current checked-in sources, forbidden-source hashes, historical evidence preservation, and ledger fidelity.

Each returns findings first plus exact `slice_scope_verdict` and `production_readiness_verdict`.

- [ ] **Step 3: Confirm findings before repair**

For a material finding, use Terra adjudication only when the proof is disputed or the minimal invariant is unclear. The GPT-5.6 Plan 02A owner records RED, applies the bounded repair, reruns required verification, and requests a fresh review of the repaired surface.

- [ ] **Step 4: Record and commit unanimous approval**

Validate every JSON artifact, run `git diff --check`, update `progress.md`, and commit only Plan 02B evidence. Plan 02B must record `APPROVE_SLICE_SCOPE` and `BLOCK_NOT_PRODUCTION_READY` before continuing.

### Task 4: Complete the Plan 02 umbrella review

**Files:**
- Read: `docs/plans/V2-033/V2-033-02-schema-rls-immutable-staging-review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/02-schema-umbrella/review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/02-schema-umbrella/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-033/reviews/02-schema-umbrella/verification-commands.json`
- Create: `docs/release/production-readiness/v2-033/reviews/02-schema-umbrella/live-acl-review.json`

- [ ] **Step 1: Run the authoritative combined verification once**

Run every command in the Plan 02 verification block. Use one disposable PostgreSQL 16.8 environment with four distinct identities; remove it afterward. Record exact commands, exits, durations, hashes, and artifact paths.

- [ ] **Step 2: Dispatch bounded high-risk reviews**

- Terra: active-spec fidelity, schema, immutability, ownership, rollback, and evidence.
- Luna security: RLS, ACLs, all function privileges, raw/maintenance boundaries, and hostile scope.
- Luna migration/concurrency: migration up/down, finalization, locks, keysets, SQLC provenance, and verifier integrity.

Reviewers consume the authoritative evidence and run only focused independent probes. No overlapping database containers or exhaustive runs.

- [ ] **Step 3: Resolve only confirmed material findings**

Use focused reproduction, the original GPT-5.6 implementation owner, scoped verification, and fresh review. Do not change production code for unconfirmed suggestions.

- [ ] **Step 4: Record Plan 02 approval**

Commit the four review artifacts and `progress.md` after unanimous `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY`.

### Task 5: Push the branch and open the draft PR

**Files:**
- Verify: clean worktree and committed Plan 02 approval

- [ ] **Step 1: Push the branch**

```powershell
git status --short
git push -u origin codex/v2-033-parser-staging
```

Expected: clean status and successful upstream configuration.

- [ ] **Step 2: Open the draft PR**

```powershell
gh pr create --draft --base main --head codex/v2-033-parser-staging --title "feat: implement V2-033 parser staging" --body "Implements the independent V2-033 parser-staging foundation. Authoritative spec and plans are under docs/specs and docs/plans/V2-033. V2-029 remains external in PR #3; this branch does not integrate it or start Plan 09. Completed: Plans 01, 01A-01H, 01C-01D, 02A-02B, and 02. Pending on this draft PR: Plans 03-08. Production readiness remains blocked by later plans and external evidence."
```

Expected: one draft PR targeting `main`. Do not mark ready or enable auto-merge.

### Task 6: Execute and approve Plans 03 and 04

**Files:**
- Execute: `docs/plans/V2-033/V2-033-03-parser-domain-normalization-guards.md`
- Review: `docs/plans/V2-033/V2-033-04-parser-domain-normalization-guards-review.md`

- [ ] **Step 1: Dispatch one GPT-5.6 Plan 03 implementation owner**

The owner must read the active spec, Plan 00, Plans 03/04, `MODEL-ORCHESTRATION`, and the required paise/privacy/TDD skills. Execute every Plan 03 checkbox with RED/GREEN evidence and scoped commits.

- [ ] **Step 2: Run Plan 03 verification**

```powershell
Push-Location services/core; go test ./internal/importparser ./internal/authz -run "Test.*(Domain|Normalize|Header|Hash|Capability)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

- [ ] **Step 3: Run the Plan 04 review**

Use Terra for domain/spec/ownership and one Luna for implementation, numeric safety, determinism, privacy, and adversarial tests. Confirm findings before repair. Record and commit Plan 04 artifacts only after `APPROVE_SLICE_SCOPE`.

### Task 7: Execute and approve Plans 05 and 06

**Files:**
- Execute: `docs/plans/V2-033/V2-033-05-csv-streaming-parser-fixtures.md`
- Review: `docs/plans/V2-033/V2-033-06-csv-streaming-parser-fixtures-review.md`

- [ ] **Step 1: Dispatch one GPT-5.6 Plan 05 implementation owner**

Execute every Plan 05 checkbox. Reuse the Plan 03 domain module; do not duplicate normalization or hashing. Use Go `encoding/csv` streaming and the exact fixture/limit contract. Missing pilot data remains `external_evidence`.

- [ ] **Step 2: Run Plan 05 verification**

```powershell
Push-Location services/core; go test ./internal/importparser -run "TestCSV" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/importparser -run "TestCSV.*(Limit|Encoding|Determinism)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

- [ ] **Step 3: Run the Plan 06 review**

Use Terra for parser semantics/oracle credibility and one Luna for encoding, streaming, limits, privacy, and off-by-one defects. Record and commit approval evidence before Plan 07.

### Task 8: Execute and approve Plans 07 and 08

**Files:**
- Execute: `docs/plans/V2-033/V2-033-07-xlsx-safety-streaming-parser.md`
- Review: `docs/plans/V2-033/V2-033-08-xlsx-safety-streaming-parser-review.md`

- [ ] **Step 1: Dispatch one GPT-5.6 Plan 07 implementation owner**

Execute every Plan 07 checkbox. Reuse Plan 03 normalization and Plan 05 row semantics. Keep Excelize internal, pin v2.11.0, and preflight OOXML before opening the workbook.

- [ ] **Step 2: Run Plan 07 verification**

```powershell
Push-Location services/core; go test ./internal/importparser -run "TestXLSX" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/importparser -run "TestXLSX.*(Hidden|Formula|Macro|External|Limit|Cleanup)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:security -- --spec V2-033 --report json
```

- [ ] **Step 3: Run the Plan 08 high-risk review**

Use Terra `xhigh` for safety architecture/dependency boundaries, one Luna `xhigh` for OOXML bypasses, and one Luna `xhigh` for streaming/resource/cleanup behavior. Serialize resource-heavy checks. Confirm findings before repair and commit unanimous approval evidence.

### Task 9: Close the independent boundary and stop

**Files:**
- Modify: `progress.md`
- Update: draft PR body/checklist

- [ ] **Step 1: Run the independent combined package checks**

```powershell
Push-Location services/core; go test ./internal/importparser ./internal/authz ./internal/db -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
git diff --check
git status --short
```

- [ ] **Step 2: Record the stop boundary**

Update `progress.md` and the draft PR with Plans 03-08 verdicts, verification evidence, the missing pilot fixture classification, and the explicit blocker: do not integrate V2-029 or start Plan 09.

- [ ] **Step 3: Commit and push the independent completion evidence**

```powershell
git add -- progress.md docs/release/production-readiness/v2-033
git commit -m "docs: record V2-033 independent parser evidence"
git push
```

Expected: branch and draft PR contain the complete independent V2-033 tranche; production readiness remains `BLOCK_NOT_PRODUCTION_READY`; execution stops before Plan 09.
