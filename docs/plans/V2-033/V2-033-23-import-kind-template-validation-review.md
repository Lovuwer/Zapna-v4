# V2-033 Import-Kind Template Validation Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to execute this read-only review plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently decide whether Plan 22 implements the current V2-033 kind-specific parser contract without losing evidence or acquiring upload, mapping, catalog, or stock authority.

**Architecture:** One read-only `codex-auto-review` reviewer performs the equivalent Luna forensic pass at `xhigh` against the exact Plan 22 commit and fresh evidence. Confirmed P0-P2 findings return to the Plan 22 owner for minimal TDD repair and a fresh full review; the reviewer never edits.

**Tech Stack:** `codex-auto-review` (`xhigh`), Go parser tests, deterministic fixture manifests, `zapna-slice-review-verdict`.

---

## Review Inputs And Artifacts

- Read: `AGENTS.md`; active V2-029/V2-033 specs; V2 foundation guide; Plans 00, 03-08, 22-23; exact Plan 22 base/head diff; cloud verification logs; fixture manifests.
- Coordinator records after the read-only review:
  `docs/release/production-readiness/v2-033/reviews/23-import-kind-template/review.md`,
  `finding-resolution.json`, and `verification-commands.json`.
- Reviewer is read-only and must not modify repository files, fixtures, or evidence.

## Tasks

- [ ] Verify exact review base/head SHAs, clean expected worktree state, scoped diff, and fresh Plan 22 command evidence before reviewing behavior.
- [ ] Trace kind through the additive kind-aware identity, header analysis,
  CSV/XLSX assembly, row errors, digests, and manifests. Prove
  missing/unknown/product-image kinds fail before consumer side effects, while
  historical entry points remain compile-compatible and cannot select fresh
  produce before Plan 26.
- [ ] Prove kind changes validation only: no second parser, upload/readiness authority, route/client input, mapper, catalog/stock table, publish decision, or V2-048 dependency exists.
- [ ] Adversarially test ordinary/fresh MRP behavior, `Rate/Bal/ItemDesc`, ambiguous aliases, unknown headers, absent MRP cells, invalid MRP, missing quantity, fractional/negative/large quantities, error ordering, and raw-value redaction.
- [ ] Prove ordinary missing recognized MRP evidence remains staged with
  bounded policy `conditional`, fresh missing MRP remains staged with policy
  `optional`, and neither absence creates a parser error. Reject any invented
  applicability decision or pilot-specific mandatory header inventory.
- [ ] Prove fractional resolved quantity remains unchanged and receives `whole_pack_quantity_required`; the parser does not round, publish, or treat an unresolved unknown header as stock.
- [ ] Prove row hashes are kind-independent source evidence, candidate digests are kind-bound, fixture manifests bind kind/checksum/outcomes, and mutation tests fail for every claimed oracle field.
- [ ] Report findings first with severity, path/line, failure class, proof, and required invariant. Classify blockers as `slice_owned`, `inherited_global`, `external_evidence`, or `future_full_spec_gate`.
- [ ] Reproduce or prove every proposed P0-P2 before repair. The Plan 22 owner applies the smallest TDD repair, reruns affected and required focused cloud verification, and requests a fresh `codex-auto-review` `xhigh` pass.
- [ ] Record `slice_scope_verdict` exactly `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`; record `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`. Conditional approval blocks.
- [ ] After the reviewer returns, the coordinator transcribes the immutable
  reviewer output and command ledger into the named artifacts without changing
  the verdict or presenting the recorder as the reviewer.

## Verification

Run only through `scripts/worker.ps1 run -RemoteCommand`:

```powershell
Push-Location services/core; go test ./internal/importparser -run "Test.*(ImportKind|Template|WholePack|CandidateDigest)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/importparser -run "Test(CSV|XLSX).*(Manifest|Kind|Fixture|Determinism)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/importparser -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Local deterministic check:

```powershell
git diff --check
```

## Acceptance Criteria

- [ ] No valid P0-P2 spec, trust-boundary, evidence-preservation, MRP, whole-pack, privacy, determinism, fixture, or scope finding remains.
- [ ] The exact reviewed commit and fresh command artifacts are recorded, and the reviewer made no edits.
- [ ] `slice_scope_verdict: APPROVE_SLICE_SCOPE` exists before Plan 24 begins.
- [ ] Missing real pilot fixtures remain `external_evidence`; the bounded parser slice and full production readiness are not conflated.
