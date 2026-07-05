# V2-001 Production Readiness Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Require fresh verification evidence and independent reviewer approval before any V2-001 implementation slice is called production ready.
**Architecture:** Implementation agents produce evidence packets after running `superpowers:verification-before-completion`. Independent reviewer agents receive only the relevant plans, spec excerpts, diffs, and evidence, then return a strict production-readiness verdict.
**Tech Stack:** `superpowers:verification-before-completion`, `superpowers:requesting-code-review`, Git, pnpm, Go, GitHub Actions artifacts, JSON gate evidence, production-readiness reviewer packets.

---

## Owned Files And Directories

- `docs/release/production-readiness/v2-001/README.md`
- `docs/release/production-readiness/v2-001/reviewer-packet.md`
- `docs/release/production-readiness/v2-001/evidence/`
- `docs/release/production-readiness/v2-001/reviews/`
- `scripts/repo/production-readiness-pack.ts`
- `scripts/repo/production-readiness-gate.ts`
- `package.json`

## Production Ready Definition

For V2-001, `production ready` means the repo infrastructure and release-engineering baseline is safe to merge and use as the production release foundation for its declared scope.

- [ ] All V2-001 acceptance criteria that are in scope for the implemented slice are met with fresh evidence.
- [ ] All required commands for the slice pass or the slice is explicitly blocked.
- [ ] No report-only, placeholder, fake, skipped, or manually asserted evidence is used to claim production readiness.
- [ ] Security, privacy, release, rollback, CODEOWNERS, artifact immutability, generated-client drift, and observability requirements fail closed.
- [ ] BD-001 remains a production store-submission blocker until resolved, and this blocker is enforced by gates rather than hidden in prose.
- [ ] No implementation introduces paused Frappe/POSNext scope, legacy payment-provider naming, or product/domain behavior outside V2-001.

## Tasks

- [ ] Create the production-readiness evidence packet format.
  - Add `docs/release/production-readiness/v2-001/reviewer-packet.md`.
  - Required sections: implemented slice, plan file, spec references, changed files, verification commands, command outputs, artifact paths, acceptance checklist, known blockers, and rollback/waiver state.
  - The packet must contain enough context for a reviewer who has not seen the implementation chat.

- [ ] Add completion evidence collection.
  - Add `scripts/repo/production-readiness-pack.ts`.
  - Add root script `production-readiness:pack`.
  - It must collect `git status --short`, `git diff --stat`, changed file list, plan checklist state, and command evidence JSON from each slice.
  - It must fail if any slice claims completion without command, exit code, and output summary.
  - Run: `corepack pnpm production-readiness:pack -- --spec V2-001 --out docs/release/production-readiness/v2-001/reviewer-packet.md`
  - Expected: reviewer packet is created and every claimed slice has fresh evidence.

- [ ] Add strict reviewer prompts.
  - Create reviewer packet sections for these independent reviewers:
    - Production readiness lead: full V2-001 scope, no conditional approvals.
    - Security/privacy reviewer: secrets, PII, scanner suppressions, CODEOWNERS, artifact scrubbers.
    - SRE/release reviewer: CI gates, branch protection, immutable artifacts, rollback, emergency waiver flow.
    - API/generated-client reviewer: Huma OpenAPI, client generation, drift, compatibility, direct transport blocks.
    - Mobile/release reviewer: Expo/EAS profiles, runtime/channel mapping, BD-001 fail-closed behavior, mobile rollback.
  - Each prompt must say: `Your only requirement is production readiness. Return APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY. Do not return conditional approval.`

- [ ] Require independent review after implementation verification.
  - Use `superpowers:requesting-code-review` or equivalent reviewer subagents after each completed slice and again after the full V2-001 integration.
  - Reviewers must not be the implementation agents for the slice being reviewed.
  - Reviewers receive only the packet, the relevant plan file, the primary spec excerpts, diffs, and verification evidence.
  - Reviewer output must list blockers first, with file paths and commands where applicable.

- [ ] Add production-readiness gate.
  - Add `scripts/repo/production-readiness-gate.ts`.
  - Add root script `repo:production-ready`.
  - Add root script `repo:production-ready:test`.
  - The gate passes only when all required reviewers return `APPROVE_PRODUCTION_READY`, all required verification commands pass, and there are no unresolved `BLOCK_NOT_PRODUCTION_READY` findings.
  - Run: `corepack pnpm repo:production-ready -- --spec V2-001 --packet docs/release/production-readiness/v2-001/reviewer-packet.md --report json`
  - Expected: schema-valid JSON with `result: "passed"` only when all reviews approve.

- [ ] Add negative review fixtures.
  - Fixture 1: missing verification command output must block.
  - Fixture 2: report-only gate used as production evidence must block.
  - Fixture 3: BD-001 not enforced as fail-closed must block.
  - Fixture 4: stale mobile path or legacy payment-provider naming must block.
  - Fixture 5: missing rollback pointer or artifact hash must block.

- [ ] Close the review loop.
  - If any reviewer blocks, return findings to the owning implementation slice.
  - Re-run the affected verification commands after fixes.
  - Rebuild the reviewer packet.
  - Re-run only the affected reviewers plus the production readiness lead.
  - Do not mark V2-001 production ready until all blockers are resolved.

## Verification Commands

```powershell
corepack pnpm production-readiness:pack -- --spec V2-001 --out docs/release/production-readiness/v2-001/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-001 --packet docs/release/production-readiness/v2-001/reviewer-packet.md --report json
corepack pnpm repo:production-ready:test
```

Expected output:

- `production-readiness:pack` fails if any completed slice lacks fresh command evidence.
- `repo:production-ready` fails if any reviewer blocks, any reviewer is missing, any command evidence is stale, or any production blocker is unresolved.
- `repo:production-ready:test` proves all negative fixtures block.

## Reviewer Verdict Contract

Reviewers must use exactly one verdict:

- `APPROVE_PRODUCTION_READY`: The reviewed scope is production ready with no unresolved blockers.
- `BLOCK_NOT_PRODUCTION_READY`: The reviewed scope is not production ready.

Reviewer output format:

```markdown
Verdict: BLOCK_NOT_PRODUCTION_READY

Blockers:
- [P0] <file/path>: <production-readiness failure and required fix>

Evidence Reviewed:
- Plan: <path>
- Spec: <path>
- Verification: <command and exit code>
```

## Acceptance Criteria

- [ ] Every implementation slice requires `superpowers:verification-before-completion` before completion claims.
- [ ] Independent reviewers are separate from implementation agents.
- [ ] Reviewers judge only production readiness.
- [ ] Conditional approvals are treated as blocks.
- [ ] `repo:production-ready` fails unless all required reviewers approve and all fresh verification evidence is present.
- [ ] The production-readiness packet is sufficient for reviewers who have not seen the implementation chat.

## Blockers

- A reviewer system or subagent role must be available before automated independent review can run.
- If GitHub, artifact, or CI credentials are unavailable, production readiness must remain blocked rather than simulated.
