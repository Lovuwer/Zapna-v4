# V2-033 XLSX Safety And Streaming Parser Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently review Plan 07 for adversarial OOXML safety, bounded streaming, cleanup, and dependency risk.

**Architecture:** Terra `xhigh` reviews the safety design and Luna `xhigh` reviewers independently inspect OOXML bypasses, resource abuse, and fixture strength. Reviewers remain read-only.

**Tech Stack:** GPT-5.6 Terra/Luna (`xhigh`), Excelize/OOXML tests, repository security gate.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Review Inputs And Artifacts

- Input: active spec, Plans 00/07, dependency diff/SBOM, OOXML fixtures, test logs, security report, and verification ledger.
- Create: `docs/release/production-readiness/v2-033/reviews/07-xlsx/review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/07-xlsx/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-033/reviews/07-xlsx/verification-commands.json`

## Tasks

- [ ] Run read-only Terra `xhigh` review for preflight completeness, parser-library containment, exact limits, whole-run failure, and cleanup/rollback behavior.
- [ ] Run independent Luna `xhigh` reviews split across OOXML security and streaming/resource correctness.
- [ ] Adversarially inspect content-type aliases, relationship targets, case/path normalization, ZIP traversal/duplicates, compressed-size abuse, formulas in uncommon worksheet locations, hidden states, external connections, embedded objects, and iterator/temp cleanup.
- [ ] Confirm tests demonstrate that every unsafe fixture reaches `unsafe_xlsx_features` or the correct limit problem and exposes no raw file, cell, path, formula, relationship, or object key.
- [ ] Validate Excelize pin/license/security evidence and ensure its default 16 GiB unzip limit is never used.
- [ ] Route findings through separate Terra adjudication, Plan 07 owner TDD repair, repeated-failure invariants, fresh verification, and fresh Terra/Luna review.
- [ ] Record dual verdicts; missing pilot fixture remains external evidence and full production remains blocked.

## Verification

```powershell
Push-Location services/core; go test ./internal/importparser -run "TestXLSX" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:security -- --spec V2-033 --report json
```

## Acceptance Criteria

- [ ] No unresolved XLSX safety, resource, dependency, privacy, cleanup, or verifier finding remains.
- [ ] `APPROVE_SLICE_SCOPE` is recorded before Plan 09; production remains blocked.
