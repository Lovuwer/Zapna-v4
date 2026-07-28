# V2-033 Import Kind Observability And Evidence Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans` for the review checkpoint. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently review Plan 30 for telemetry privacy/cardinality, fixture provenance, hostile evidence verification, rollback credibility, and honest blocker classification.

**Architecture:** An independent read-only `codex-auto-review` reviewer at `xhigh` inspects the observability, fixture, smoke, and readiness diff plus fresh cloud evidence. Confirmed material defects return to the Plan 30 owner; unavailable protected pilot/staging artifacts remain explicit production blockers rather than repository repair findings.

**Tech Stack:** `codex-auto-review` (`xhigh`), observability/security/readiness tests, fixture hashes, `zapna-slice-review-verdict`.

---

## Review Inputs And Artifacts

- Input: active V2-029/V2-033 specs, Plans 26-30, exact Plan 30 commit/base, fixture ledger, metrics output, readiness packet, hostile-test logs, and blocker inventory.
- Coordinator records after the read-only review:
  `docs/release/production-readiness/v2-033/reviews/30-import-kind-evidence/review.md`,
  `finding-resolution.json`, and `verification-commands.json`.

## Review Tasks

- [ ] Record independent model `codex-auto-review`, effort `xhigh`, exact reviewed head/base, and read-only scope.
- [ ] Confirm only run/duration/row metrics receive `import_kind`, values are exactly the two closed kinds, and invalid/missing input cannot emit `unknown`, identifiers, raw data, or unbounded labels.
- [ ] Search metrics, logs, traces, audit, dashboards, alerts, fixtures, ledgers, runbooks, packets, and review files for raw headers/values, normalized product text, PII, object references, signed URLs, paths, formulas, secrets, or high-cardinality identifiers.
- [ ] Recompute every repository fixture checksum/oracle binding and prove the ledger has exactly one stock/fresh entry for each CSV/XLSX review case without path traversal, duplicates, or relabeling.
- [ ] Mutate each verifier class: missing kind, unknown kind, kind swap, stale digest, altered counts/hashes, one-kind-only packet, evidence-supplied key, unknown signed-manifest field, synthetic/self-attested pilot result, stale checkout, and self/conditional review.
- [ ] Confirm rollback assertions cover both kinds, preserve staged evidence, block new/partial handoff, and never alter V2-024 published authority.
- [ ] Confirm code/config rollback drains traffic/workers and retains the
  additive database schema. `Down` is never invoked as rollback and always
  fails with `v2_033_import_kind_expand_only` without mutation.
- [ ] Inspect compatibility-mode review registries and group membership for
  exact Plan 23/25/27/29/31 paths, Plan 32 final path/verdict handling, and
  unchanged historical Plan 21 default mode. Prove every non-allowlisted
  failure remains a slice blocker.
- [ ] Confirm external pilot/V2-029/role/staging/final-attestation gaps are classified and cannot pass production readiness, but do not cause a false `BLOCK_SLICE_SCOPE` when repository-owned work is complete.
- [ ] Report findings first with severity, exact file/line, proof, failure class, and required invariant. Prove or reproduce P0-P2 before repair, rerun affected cloud verification, and obtain fresh `codex-auto-review`.
- [ ] Record P3 findings without blocking.
- [ ] After the reviewer returns, the coordinator transcribes the immutable
  reviewer output and evidence ledger into the named artifacts without
  changing the verdict or reviewer identity.

## Focused Cloud Verification

Reuse Plan 30's ledger unless reproducing a material hypothesis. The bounded checkpoint is:

```powershell
node --experimental-strip-types --test --test-name-pattern "V2-033|import_kind" scripts/repo/observability-gate.test.mjs scripts/repo/production-readiness-evidence.test.mjs scripts/repo/production-readiness.test.mjs scripts/launch/smoke.test.mjs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:observability -- --spec V2-033 --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:security -- --spec V2-033 --report json
exit $LASTEXITCODE
```

Every reproduction runs through `zapna-cloud-worker` and records source/artifact bindings.

## Verdict And Acceptance Criteria

- [ ] No valid unresolved P0-P2 telemetry, privacy, fixture, provenance, rollback, verifier, or blocker-classification finding remains.
- [ ] Record `slice_scope_verdict: APPROVE_SLICE_SCOPE` when the bounded repository evidence slice is review-clean, even if protected pilot/staging evidence is unavailable.
- [ ] Record `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY` until every external/protected artifact is present and independently accepted.
- [ ] Plan 32 may start only against the exact approved head.
