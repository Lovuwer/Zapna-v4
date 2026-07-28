# V2-050 V2-033 Required-Response Exception Independent Review Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans` and `zapna-slice-review-verdict` for this review checkpoint. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently prove that Plan 09 is a source-authorized, fail-closed, non-emergency exception for only the exact atomic V2-033 `import_kind` response addition, with bound synthetic and sealed-client proof, before V2-033 Plan 28 may start.

**Architecture:** The coordinator dispatches two read-only reviewers concurrently against one immutable Plan 09 head/base: `codex-auto-review` at `xhigh` owns forensic classifier, hostile mutation, old-client, and frozen-artifact review; Terra at `xhigh` owns V2-050 source authority, exception scope, dependency, and policy review. Confirmed P0-P2 findings return to the Plan 09 owner for minimal repair, fresh bounded verification, and a new concurrent review of the replacement head.

**Tech Stack:** `codex-auto-review` (`xhigh`), Terra (`xhigh`), existing V2-050/V2-033 API gates, canonical OpenAPI projection diffs, sealed old generated-client module, response-only adapter, `zapna-slice-review-verdict`.

---

## Preconditions And Read-Only Scope

- [ ] V2-033 Plan 27 records `slice_scope_verdict: APPROVE_SLICE_SCOPE` for the runtime head named in Plan 09 evidence.
- [ ] Plan 09 has one exact commit, base SHA, diff, cloud verification ledger, synthetic comparator results, two live compatibility JSON reports with `required_response_exception_state: "not_applicable"`, `required_response_exception_ids: []`, and `required_response_exception_changes: []`, separately recorded/digested ordinary compatibility sets, sealed-client and three-baseline hash output, and local `git diff --check` evidence.
- [ ] Both reviewers receive the same active V2-050 spec, active V2-033 spec, foundation guide, V2-050 Plans 00/03/09/10, V2-033 Plans 27-29, exact Plan 09 diff, and evidence ledger.
- [ ] Reviewers are read-only. They do not edit, stage, commit, regenerate, refresh baselines, run broad suites, or approve their own implementation.
- [ ] V2-033 Plan 28 remains blocked until the coordinator records both review-clean slice verdicts against the same head.

## Exact Coordinator Artifacts

The coordinator creates only after immutable reviewer outputs return:

- `docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception/forensic-review.md`
- `docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception/authority-review.md`
- `docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception/finding-resolution.json`
- `docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception/verification-commands.json`
- `docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception/review-verdict.json`

`review-verdict.json` records `schema_version`, reviewed base/head, both reviewer model/effort identities, artifact paths, unresolved finding counts by severity, and exactly:

```json
{
  "forensic_slice_scope_verdict": "APPROVE_SLICE_SCOPE",
  "authority_slice_scope_verdict": "APPROVE_SLICE_SCOPE",
  "combined_slice_scope_verdict": "APPROVE_SLICE_SCOPE",
  "production_readiness_verdict": "BLOCK_NOT_PRODUCTION_READY",
  "v2_033_plan_28_gate": "OPEN"
}
```

Any missing input, conditional approval, reviewer disagreement, unresolved P0-P2, head mismatch, or non-zero required verification changes `combined_slice_scope_verdict` to `BLOCK_SLICE_SCOPE` and `v2_033_plan_28_gate` to `BLOCKED`. Full V2-050/V2-033 production readiness is never approved by this checkpoint.

## Task 1: Run Concurrent Independent Reviews

- [ ] **Step 1: Dispatch the forensic reviewer.**

  Use `codex-auto-review` with reasoning effort `xhigh`. Require findings first with severity, exact file/line, blocker class, proof/reproducer, violated invariant, and minimal unblock condition. Its bounded surface is:

  - semantic comparison against the synthetic pre-change fixture;
  - exact `reviewed_head`/approval binding from `docs/release/production-readiness/v2-033/reviews/26-import-kind-runtime/finding-resolution.json`;
  - Git object reads of the two canonical service/storefront source paths at that head, deterministic projection/digest, semantic and byte equality, full operation metadata, and complete reachable-schema closure;
  - exact five-service/three-storefront atomic inventory;
  - required string/exact closed enum enforcement;
  - exactly eight named/tagged additions in the synthetic `required_response_exception_changes` subset and `not_applicable` with empty IDs/exception changes from both live reports;
  - ordinary frozen-baseline changes remain separately visible and equal the recorded canonical pre-Plan-28 sets/digests;
  - hostile existing-property removal/type/format/requiredness, response-status, route/method/operation-ID/security/metadata, request, parameter, reachable-schema, partial, extra, optional, enum, cursor, job, row, generic, emergency, malformed-fixture, head/digest/reference-closure, unrelated-change, and self-consistent-but-source-divergent mutations;
  - executable old-client parsing of all three public responses through the response-only adapter without request/parser authority;
  - byte-identical `api-client-ts-1.0.0.mjs` at SHA-256 `7d09fdd5109d980c526d21ab129d30626f55b446b1b80d9926903f9cbdc5304a`;
  - unchanged baselines and SHA constants;
  - gate false positives, false negatives, mutation leakage, nondeterminism, and evidence-binding gaps.

- [ ] **Step 2: Dispatch the authority reviewer concurrently.**

  Use Terra with reasoning effort `xhigh`. Require findings first with the same evidence shape. Its bounded surface is:

  - whether the active V2-050 amendment is sufficient source authority;
  - whether the exception is genuinely non-emergency, named, non-reusable, and additive only with old-client proof;
  - whether the full applicable set and forbidden surfaces match V2-033 Plans 27-29;
  - whether V2-004/V2-026/V2-050 ownership remains intact;
  - whether V2-048, ERP/POS/local agent, upload authority, catalog/stock authority, route, runtime, generated-client, or production-enable scope was reopened;
  - whether the synthetic fixture is mechanically derived through Git object reads of the exact two source paths at the approved Plan 27 head, semantically and byte-equivalent to the deterministic complete projection, rather than an author-controlled or self-consistent-but-source-divergent projection;
  - whether live Plan 09 exception subsets correctly remain `not_applicable`, empty, and ID-free while ordinary baseline additions remain separately visible, and the first actual exception-subset proof is owned by V2-033 Plans 28-29;
  - whether the separate adapter preserves the sealed generated client's exact identity, request behavior, and parser behavior;
  - whether Plan 09 completion correctly gates V2-033 Plan 28.

- [ ] **Step 3: Preserve reviewer independence.**

  Do not share one reviewer's draft with the other before both immutable outputs return. Record exact model, effort, start/end timestamps, reviewed base/head, read-only declaration, and output digest in each review artifact.

## Task 2: Reproduce And Adjudicate Findings

- [ ] **Step 1: Classify every finding.**

  Use only `slice_owned`, `inherited_global`, `external_evidence`, or `future_full_spec_gate`. P0-P2 findings are inputs, not facts: reproduce with the narrow existing test command or prove directly from the active specs/fixture/diff before repair.

- [ ] **Step 2: Keep reviewers read-only and return repairs to the owner.**

  The coordinator records confirmed/rejected status and proof in `finding-resolution.json`. Confirmed P0-P2 findings return to the Plan 09 implementation owner for the smallest repair. Reviewer agents never patch files.

- [ ] **Step 3: Repeat only the material loop.**

  After repair, rerun the focused reproducer, all Plan 09 required verification affected by the repair, and baseline hashes on the replacement exact head. Then dispatch fresh concurrent `codex-auto-review xhigh` and Terra `xhigh` reviews. P3 observations do not restart the loop.

## Task 3: Review Verification Evidence

- [ ] **Step 1: Reuse the Plan 09 ledger.**

  Both reviewers inspect the exact commands, exits, JSON artifacts, source binding, and three-baseline hashes. Broad reruns are forbidden unless a concrete material hypothesis cannot be resolved from recorded evidence.

  The coordinator copies the exact V2-050/V2-033
  `ordinary_compatibility_changes` arrays, their RFC 8785 SHA-256 digests,
  source head, and remote artifact paths from
  `/var/tmp/v2-050-plan09/api-compat-v2-050.json` and
  `/var/tmp/v2-050-plan09/api-compat-v2-033.json` into
  `verification-commands.json`. This is the durable pre-Plan-28 comparison
  authority; do not summarize or omit entries.

- [ ] **Step 2: Run only a focused reproduction when justified.**

  Every reviewer reproduction uses `zapna-cloud-worker` and the exact reviewed head. The maximum default reproduction is:

  ```powershell
  node --experimental-strip-types --test --test-name-pattern "V2-033 import_kind|required-response exception|old-client fixture parses all V2-033" scripts/repo/api-gate.test.mjs
  corepack pnpm api:compat --report json --spec V2-050
  corepack pnpm api:compat --report json --spec V2-033
  sha256sum packages/api-contracts/fixtures/old-clients/api-client-ts-1.0.0.mjs
  sha256sum packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json packages/api-contracts/openapi/core-service.v1.compat-baseline.json packages/api-contracts/openapi/core.v1.compat-baseline.json
  ```

  Record the exact remote command, exit code, summary, source SHA, artifact paths, and reason for rerun in `verification-commands.json`.

## Task 4: Record Coordinator Verdicts

- [ ] **Step 1: Transcribe immutable outputs.**

  Copy the complete forensic and authority outputs into their named Markdown artifacts without changing findings, reviewer identity, or verdicts.

- [ ] **Step 2: Emit the combined verdict mechanically.**

  `combined_slice_scope_verdict` is `APPROVE_SLICE_SCOPE` only when both independent slice verdicts are exactly `APPROVE_SLICE_SCOPE`, no unresolved P0-P2 remains, all required Plan 09 commands exited `0`, artifact/head bindings agree, and baseline hashes are unchanged. Otherwise it is `BLOCK_SLICE_SCOPE`.

- [ ] **Step 3: Keep production readiness blocked.**

  Always record `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`. If combined scope approves, set `v2_033_plan_28_gate: OPEN`; otherwise set it to `BLOCKED`. Conditional language is a block.

## Task 5: Commit Coordinator Review Evidence

- [ ] **Step 1: Verify the final coordinator-only diff.**

  After both immutable reviewer outputs, finding adjudication, verification
  ledger, and `review-verdict.json` are complete, run local
  `git diff --check`, inspect `git status --short`, and confirm the only
  uncommitted paths are these five coordinator-owned artifacts:

  ```text
  docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception/forensic-review.md
  docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception/authority-review.md
  docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception/finding-resolution.json
  docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception/verification-commands.json
  docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception/review-verdict.json
  ```

  Any other dirty path blocks this commit; preserve it and resolve ownership
  rather than staging it.

- [ ] **Step 2: Stage only the five named artifacts and commit.**

  Run `git add --` with the five literal paths above, then
  `git diff --cached --check` and inspect `git diff --cached --name-only`.
  Commit with the exact message:

  ```text
  docs(v2-050): record required response exception review
  ```

  Record the resulting commit SHA as the exact V2-050 Plan 10 evidence commit.
  Do not amend Plan 09, implementation source, or reviewer output during this
  step.

- [ ] **Step 3: Prove the checkpoint is clean.**

  Run `git status --short` and require no output. Verify
  `git log -1 --format=%H --
  docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception/review-verdict.json`
  equals the recorded Plan 10 evidence commit. V2-033 Plan 28 remains blocked
  until this exact commit is an ancestor of its checkout.

## Acceptance Criteria

- [ ] Both reviewers are independent, concurrent, read-only, `xhigh`, and bound to one exact Plan 09 base/head.
- [ ] No valid unresolved P0-P2 classifier, fixture, old-client, frozen-artifact, source-authority, dependency, or evidence finding remains.
- [ ] Synthetic proof has exactly eight tagged exception changes with the exact ID; both live Plan 09 exception subsets are `not_applicable` and empty; ordinary baseline additions remain separately visible and equal the pre-Plan-28 recorded sets; the actual live exception-subset assertion remains assigned to V2-033 Plans 28-29.
- [ ] The adapter is response-only and the frozen client module's fixed SHA, request semantics, parser semantics, identity, package/version, exports, and generated hash are unchanged.
- [ ] The exact coordinator artifacts exist and preserve immutable reviewer outputs.
- [ ] The five coordinator artifacts are committed together with exact message `docs(v2-050): record required response exception review`; the recorded Plan 10 evidence commit is clean and is the last commit touching `review-verdict.json`.
- [ ] Both slice verdicts and the combined verdict are explicit; production readiness remains `BLOCK_NOT_PRODUCTION_READY`.
- [ ] V2-033 Plan 28 opens only for the exact review-clean Plan 09 head and exact clean Plan 10 evidence commit.
