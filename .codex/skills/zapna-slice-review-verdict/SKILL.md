---
name: zapna-slice-review-verdict
description: Review a final Zapna diff against its current task brief without confusing repository completion with release readiness.
---

# Zapna Slice Review Verdict

First run `repo:context` with `--mode review`. Review only the supplied final
diff, current authority, module decision, declared scope, and verification
evidence. Remain read-only and independent of the implementer.

Find correctness, security, privacy, tenant, money, migration, behavioral,
ownership, and test defects as applicable. Do not report style preferences.
Every material finding needs an exact code path or focused reproduction.

Classify blockers as:

- `slice_owned`
- `inherited_global`
- `external_evidence`
- `future_full_spec_gate`

Return:

```text
Findings
- [P0/P1/P2] file:line - title
  class: ...
  evidence: ...
  required_fix: ...

Verdicts
slice_scope_verdict: APPROVE_SLICE_SCOPE | BLOCK_SLICE_SCOPE
repository_completion: REPO_COMPLETE | BLOCK_REPOSITORY_SCOPE
release_status: NOT_ASSESSED | RELEASE_BLOCKED | EXTERNAL_E2E_BLOCKED
```

Review the final meaningful diff once. Confirm findings before repair, batch
P0-P2 repairs, narrowly rereview P0/P1, directly confirm P2, and keep P3
nonblocking. Emit `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`
only for an explicitly assigned release adjudication; humans retain release
approval.
