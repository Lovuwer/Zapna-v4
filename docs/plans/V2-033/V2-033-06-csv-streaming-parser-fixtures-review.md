# V2-033 CSV Streaming Parser And Fixtures Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently review Plan 05 for strict streaming, row evidence, resource limits, and complete fixture oracles.

**Architecture:** Terra reviews parser semantics and fixture credibility; Luna independently hunts parsing, encoding, memory, and off-by-one defects. Reviewers never edit.

**Tech Stack:** GPT-5.6 Terra/Luna (`high`), Go parser tests, checksum/oracle evidence.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Review Inputs And Artifacts

- Input: active spec, Plans 00/05, diff, fixture manifest, test logs, and verification ledger.
- Create: `docs/release/production-readiness/v2-033/reviews/05-csv/review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/05-csv/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-033/reviews/05-csv/verification-commands.json`

## Tasks

- [ ] Run read-only Terra `high` review for source-row numbering, duplicate semantics, candidate-only behavior, exact limits/codes, and oracle completeness.
- [ ] Run independent Luna `high` reviews for CSV edge cases and streaming/resource behavior; use `xhigh` if memory or raw-value exposure is implicated.
- [ ] Inspect tests for quoted multiline records, CRLF, BOMs, malformed quotes, field-count drift, blank rows, row 50,000/50,001, exact 50 MiB boundary, and deterministic generated fixtures.
- [ ] Confirm fixture checksums/oracles are real and tests fail if a checksum, count, row hash, or expected error drifts.
- [ ] Keep missing pilot data classified as `external_evidence`, not a slice-owned parser bug, while preventing a production-ready claim.
- [ ] Use separate Terra adjudication and owner-applied TDD repairs for material findings, then fresh Terra/Luna re-review and dual verdicts.

## Verification

```powershell
Push-Location services/core; go test ./internal/importparser -run "TestCSV" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] No unresolved CSV correctness, resource, encoding, evidence, privacy, or verifier finding remains.
- [ ] Slice approval does not claim actual pilot-sheet or full production readiness without external evidence.
