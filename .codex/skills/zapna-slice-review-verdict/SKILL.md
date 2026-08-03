---
name: zapna-slice-review-verdict
description: Use when reviewing Zapna V2 implementation slices, final reports, or production-readiness evidence where slice-local quality may be confused with full-spec or release-gate readiness.
---

# Zapna Slice Review Verdict

## Overview

Keep Zapna slice reviews from collapsing different kinds of blockers into one verdict. A slice can be sound for its declared plan while the full spec remains blocked by inherited repo security findings, missing staging evidence, external approvals, or later-slice release gates.

## Required Inputs

- Original spec and slice plan.
- Diff or file list for the reviewed slice.
- Fresh verification evidence, including exact commands, exit codes, summaries, and artifact paths.
- Independent review notes or final report text when available.
- Known global blockers, upstream dependencies, and full-spec production-readiness gates.

If any required input is missing, say which input is missing and classify the review as evidence-limited. Do not infer production readiness from confidence.

## Workflow

1. Read the original slice plan before judging the implementation.
2. Build a short requirement checklist from that plan.
3. Review the diff against only the declared slice scope.
4. Attribute every blocker to exactly one class:
   - `slice_owned`: introduced by, missing from, or required by this slice.
   - `inherited_global`: pre-existing repo, security, dependency, CI, or platform blocker outside this slice.
   - `external_evidence`: missing staging drill, provider credential, approval, dashboard export, runbook, or operational artifact.
   - `future_full_spec_gate`: required by a later slice or final production-readiness packet.
5. Separate test gaps from confirmed production bugs.
6. Require fresh verification evidence before any positive claim.
7. Use `review-failure-invariants` when the same failure class appears more than once.
8. Use `receiving-code-review` before applying external reviewer suggestions that may be technically wrong or out of scope.

## Capsule Verdict Contract

For ordinary plan or capsule review, emit:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE | BLOCK_SLICE_SCOPE
repository_completion: REPO_COMPLETE | BLOCK_REPOSITORY_SCOPE
release_status: NOT_ASSESSED | RELEASE_BLOCKED | EXTERNAL_E2E_BLOCKED
```

Rules:

- `APPROVE_SLICE_SCOPE` means no unresolved slice-owned blocker remains for the declared plan.
- `BLOCK_SLICE_SCOPE` means at least one slice-owned blocker, required test gap, plan mismatch, migration risk, security/privacy bug, rollback gap, or verifier gap remains.
- `REPO_COMPLETE` means the declared repository capsule passed its assigned
  verification and independent review and is safe to merge.
- `RELEASE_BLOCKED` means repository work is complete while staging, rollback,
  telemetry, approval or other release evidence remains.
- `EXTERNAL_E2E_BLOCKED` means repository work is complete while credentials
  or an external system prevent E2E verification.
- Do not emit a production-readiness verdict for an ordinary capsule.

Only when the invocation explicitly assigns a milestone/release production-
readiness review, additionally emit:

```text
production_readiness_verdict: APPROVE_PRODUCTION_READY | BLOCK_NOT_PRODUCTION_READY
```

`APPROVE_PRODUCTION_READY` requires complete full-scope evidence. Conditional
production approval is blocking.

## Output Shape

Lead with findings. If there are no findings, say so explicitly.

```text
Findings
- [P0/P1/P2] file:line - Finding title
  Class: slice_owned | inherited_global | external_evidence | future_full_spec_gate
  Evidence: command/report/artifact or exact code reference
  Required fix or unblock condition: ...

Verdicts
slice_scope_verdict: ...
repository_completion: ...
release_status: ...

Verification Reviewed
- command: ...
  exit_code: ...
  result: ...
  artifacts: ...

Residual Risks
- ...
```

## Review Prompt

Use this wording for independent reviewers:

```text
Review this Zapna V2 slice against the original plan.

Your job is production-risk review for the declared slice scope.
Find bugs, security/privacy issues, behavioral regressions, missing tests,
migration risks, rollback gaps, observability gaps, and verifier gaps.

Do not comment on style unless it can cause production risk.
Do not treat inherited/global blockers as slice-owned.
Do not evaluate full production readiness unless this is an explicitly
assigned milestone/release review.

Return:
- findings first, ordered by severity, with file/line references
- blocker class for every finding
- slice_scope_verdict
- repository_completion
- release_status
- verification evidence reviewed
```

## Common Mistakes

- Reporting only `BLOCK_NOT_PRODUCTION_READY` when the useful answer is whether the slice itself is complete.
- Marking repo-wide security findings as slice-owned without artifact matches or code-path evidence.
- Treating missing staging credentials or later-slice packets as code quality failures.
- Approving a slice because tests pass while plan requirements, rollback, audit, privacy, or observability evidence is missing.
- Saying production ready from local tests alone.
- Running production-readiness review for every implementation capsule.
