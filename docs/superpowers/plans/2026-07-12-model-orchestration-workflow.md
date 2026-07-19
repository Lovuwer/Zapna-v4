# Model Orchestration Workflow Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the existing GPT-5.4/GPT-5.5 review policy with the linked `MODEL-ORCHESTRATION` workflow for GPT-5.6 implementation, Terra judgment, Luna forensic review, and risk-proportional verification.

**Architecture:** The root `AGENTS.md` contains a concise mandatory trigger and routing summary. `docs/agent-guides/model-orchestration.md` is the single detailed source for risk tiers, agent independence, finding confirmation, concurrency, and production-readiness decisions.

**Tech Stack:** Markdown policy files, PowerShell deterministic validation, Git.

---

### Task 1: Create the detailed model-orchestration guide

**Files:**
- Create: `docs/agent-guides/model-orchestration.md`
- Reference: `docs/superpowers/specs/2026-07-12-model-orchestration-workflow-design.md`

- [ ] **Step 1: Prove the linked guide does not exist**

Run:

```powershell
if (Test-Path docs/agent-guides/model-orchestration.md) { exit 1 }
```

Expected: exit `0` because the implementation file has not been created.

- [ ] **Step 2: Create the guide with this complete policy**

```markdown
# Model Orchestration Workflow

Keyword: `MODEL-ORCHESTRATION`

Read this guide before choosing models, dispatching implementation or review agents, adjudicating findings, or deciding production readiness.

## Prohibited Models

Never use GPT-5.4 or GPT-5.5 for planning, implementation, review, adjudication, verification, or readiness decisions. If a required permitted model is unavailable, report the unavailable role as a blocker rather than substituting a prohibited model.

## Model Responsibilities

### GPT-5.6

GPT-5.6 is the default implementation owner. It reads the authoritative spec and plan, searches existing foundations and shared modules, writes tests at meaningful behavioral seams, implements the bounded change, verifies it, and records evidence. It cannot approve its own slice or production readiness.

### Terra

Use Terra for architecture, dependency and ownership boundaries, source-authority and spec-alignment review, adjudication of disputed or material findings, minimal repair briefs, and independent production-readiness decisions. Terra is read-only while reviewing and cannot approve work it implemented.

### Luna

Use Luna for forensic implementation review: security, RLS, ACLs, privacy, fail-closed behavior, concurrency, cancellation, timeouts, locks, cleanup, tests, generated artifacts, hashes, mutation coverage, and live hostile-path reproduction. Multiple Luna reviewers are allowed only for genuinely separable high-risk surfaces and must receive distinct scopes.

## Risk-Proportional Routing

### Trivial changes

For exact-text documentation, comments, and mechanical non-behavioral configuration, use deterministic checks only: exact-content validation, relevant format or syntax checks, scoped diff inspection, and clean-worktree confirmation. Do not launch agent reviews for facts deterministic tooling can prove.

### Ordinary implementation

Use one GPT-5.6 implementation owner and one independent Luna reviewer. Add Terra only if architecture, ownership, source authority, or accepted scope changes.

### High-risk implementation

Use one GPT-5.6 implementation owner, Luna reviewers split by distinct material surfaces, and Terra for architecture, adjudication, and production readiness. High-risk work includes auth, authorization, RLS, migrations, payments, privacy, destructive operations, production gates, and repeated failure classes.

## Finding Confirmation

Reviewer findings are inputs, not facts. Before repair, reproduce the behavior with a focused test or live check, or prove it directly from authoritative source and plan. Confirmed material findings follow this loop:

1. Classify the failure and required invariant.
2. Record a failing test or reproducible proof.
3. Apply the smallest maintainable repair.
4. Rerun scoped and required verification.
5. Run a fresh independent review of the repaired surface.

Only material P0-P2 findings restart the loop. Formatting preferences, speculative refactors, and low-value perfection do not block completion.

## Orchestration And Speed

- Parallelize independent discovery, implementation, and review surfaces.
- Assign one implementation owner per file or module surface; never run overlapping editors concurrently.
- Serialize CPU-heavy or environment-contended verification.
- Open a draft PR after the first coherent verified slice when the governing plan permits it.
- Use focused tests during implementation, affected-package gates at slice boundaries, and full gates once at the appropriate final boundary.
- Reuse machine-readable evidence; rerun expensive commands only for a stated freshness or independence reason.
- Use Terra adjudication only for disputed, material, or repeated findings.

## Readiness

Implementation agents cannot self-approve. An independent Terra reviewer decides only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY` after security, privacy, rollback, observability, release evidence, ownership, and failure behavior are addressed. Conditional approval is blocking.
```

- [ ] **Step 3: Validate the guide structure**

Run:

```powershell
$guide = Get-Content -Raw docs/agent-guides/model-orchestration.md
$required = @('MODEL-ORCHESTRATION','GPT-5.6','### Terra','### Luna','## Risk-Proportional Routing','## Finding Confirmation','## Orchestration And Speed','## Readiness')
foreach ($value in $required) { if (-not $guide.Contains($value)) { throw "missing guide section: $value" } }
```

Expected: exit `0`.

- [ ] **Step 4: Commit the guide**

```powershell
git add -- docs/agent-guides/model-orchestration.md
git commit -m "docs: add model orchestration guide"
```

### Task 2: Replace the root model policy and link the guide

**Files:**
- Modify: `AGENTS.md`

- [ ] **Step 1: Record the current policy failure**

Run:

```powershell
$agents = Get-Content -Raw AGENTS.md
if ($agents.Contains('MODEL-ORCHESTRATION')) { exit 1 }
if (-not ($agents -match 'GPT-5\.4|GPT-5\.5|gpt-5\.4|gpt-5\.5')) { exit 1 }
```

Expected: exit `0`; the new trigger is absent and prohibited models are still present.

- [ ] **Step 2: Replace the complete `Code Review Model Policy` section**

Replace everything from `## Code Review Model Policy` up to, but not including, `## Independent Production Readiness Review` with:

```markdown
## MODEL-ORCHESTRATION: Agent And Model Workflow

Before selecting models, dispatching implementation or review agents,
adjudicating findings, or deciding production readiness, read
[`docs/agent-guides/model-orchestration.md`](docs/agent-guides/model-orchestration.md).

- GPT-5.6 is the default implementation owner.
- Terra owns architecture, source authority, material-finding adjudication, and
  independent production-readiness decisions.
- Luna owns forensic code, security, concurrency, failure-path, test, and
  evidence review.
- Never use GPT-5.4 or GPT-5.5 for any repository task.
- Use deterministic checks without agent review for trivial non-behavioral
  changes.
- Reviewer findings must be reproduced or proven before repair.
- Reviewers cannot approve their own implementation.
- Parallelize independent work, but serialize overlapping edits and
  resource-contended verification.
- Only material P0-P2 findings restart a repair and fresh-review loop.
```

- [ ] **Step 3: Validate the link and prohibition**

Run:

```powershell
$agents = Get-Content -Raw AGENTS.md
if (-not $agents.Contains('## MODEL-ORCHESTRATION: Agent And Model Workflow')) { exit 1 }
if (-not $agents.Contains('docs/agent-guides/model-orchestration.md')) { exit 1 }
if ($agents -match 'GPT-5\.4|GPT-5\.5|gpt-5\.4|gpt-5\.5') {
  $allowed = 'Never use GPT-5.4 or GPT-5.5 for any repository task.'
  $matches = [regex]::Matches($agents, '.*(?:GPT-5\.4|GPT-5\.5|gpt-5\.4|gpt-5\.5).*') | ForEach-Object Value
  if (($matches.Count -ne 1) -or ($matches[0].Trim() -ne $allowed)) { exit 1 }
}
if (-not (Test-Path docs/agent-guides/model-orchestration.md)) { exit 1 }
```

Expected: exit `0`; prohibited models appear only in the explicit prohibition.

- [ ] **Step 4: Commit the active policy**

```powershell
git add -- AGENTS.md
git commit -m "docs: activate model orchestration policy"
```

### Task 3: Run final deterministic policy verification

**Files:**
- Verify: `AGENTS.md`
- Verify: `docs/agent-guides/model-orchestration.md`

- [ ] **Step 1: Verify the active files, scoped diff, and clean tree**

Run:

```powershell
$files = @('AGENTS.md','docs/agent-guides/model-orchestration.md')
foreach ($file in $files) {
  if (-not (Test-Path $file)) { throw "missing $file" }
  $text = Get-Content -Raw $file
  if (-not $text.Contains('MODEL-ORCHESTRATION')) { throw "missing keyword in $file" }
}
git diff --check HEAD~2 HEAD
git diff --name-only HEAD~2 HEAD
git status --short
```

Expected: diff check exits `0`; changed files are exactly `AGENTS.md` and `docs/agent-guides/model-orchestration.md`; status is clean.

- [ ] **Step 2: Confirm no separate agent review is launched**

This is a deterministic documentation-policy change. Under the newly activated workflow, exact-content and diff verification are sufficient; do not dispatch Luna or Terra solely to re-read the wording.
