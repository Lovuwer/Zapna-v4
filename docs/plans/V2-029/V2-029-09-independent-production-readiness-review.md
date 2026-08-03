# V2-029 Independent Production Readiness Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently determine whether V2-029 is production ready for its
declared tenant-isolated, one-store-per-tenant stock-sheet,
fresh-produce-sheet, and product-image upload scope.

**Architecture:** This is a review/evidence slice, not feature implementation. Independent Luna reviewers provide forensic security/failure/evidence input, while an independent Terra reviewer evaluates source authority, the original slices plus amendment/compatibility Plans 10–16, verified implementation `V0`, reviewed evidence commit `S0`, Plan 00's single pre-review output set, exact-version no-cache variant-origin evidence, rollback/restore, dependency contracts, and prohibited scope before recording exactly one production-readiness verdict. Pre-review runs only after Plans 01–08 and 10–16 are frozen. Plan 09 then owns the SHA-bound final evaluation and exact-commit validation passes.

**Tech Stack:** Existing production-readiness tooling, repository gates, independent GPT-5.6 Luna forensic reviews, independent Terra production-readiness review, and `zapna-slice-review-verdict`.

---

## Source Inputs

- Primary spec: `docs/specs/V2-029-upload-service.md`
- Plan index: `docs/plans/V2-029/V2-029-00-plan-index.md`
- Implementation plans: `V2-029-01-v2-032-negative-test-guardrail-repair.md` through `V2-029-08-observability-privacy-rollback-evidence.md`, plus `V2-029-10-provider-neutral-s3-contract.md` through `V2-029-16-fresh-produce-contract-runtime-integration.md`
- Approved amendment design: `docs/superpowers/specs/2026-07-13-v2-029-provider-neutral-self-hosted-storage-design.md`
- Reviewer packet: `docs/release/production-readiness/v2-029/reviewer-packet.md`
- Required foundations: V2-004, V2-026, V2-050, V2-032.

## Mandatory Worker Skills

- [ ] Use `verification-before-completion`.
- [ ] Read and apply `docs/agent-guides/model-orchestration.md` before reviewer dispatch, finding adjudication, and either verdict.
- [ ] Use `requesting-code-review` for independent implementation findings.
- [ ] Use Luna xhigh for bounded forensic implementation/security/evidence reviews and `zapna-slice-review-verdict` as review input.
- [ ] Use an independent Terra reviewer for the only final `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY` decision.
- [ ] Use `zapna-with-tenant`, `zapna-idempotency-pattern`, and `zapna-pii-scrubber-india` when evaluating scope, replay, audit, and evidence.

## Owned Files And Directories

- Create or modify: `docs/release/production-readiness/v2-029/reviewer-packet.md`
- Create: `docs/release/production-readiness/v2-029/independent-review.md`
- Create: `docs/release/production-readiness/v2-029/production-readiness-verdict.json`
- Create: `docs/release/production-readiness/v2-029/verification-commands.json`
- Create: `docs/release/production-readiness/v2-029/pre-review-output.json`
- Create: `docs/release/production-readiness/v2-029/plan-09-verification.md`
- Create: `docs/release/production-readiness/v2-029/final-gate-evaluation.json`

## Follow-Up PR Continuity

- [ ] Review the follow-up V2-029 draft PR created from merged `main`; do not
  create a review-only PR. Original PR #3 is merged historical evidence.
- [ ] Convert the follow-up PR from draft to ready only after an
  `APPROVE_PRODUCTION_READY` verdict, zero final evaluation, retained exact-S2
  validation, the status-only `S3`, and exact-S3 validation all succeed. A
  verdict alone is insufficient; otherwise keep it draft with exact blockers.

## Tasks

- [ ] After Plans 01–08 and 10–16 are committed with a clean tree, fetch the
  configured PR target and freeze its tip as `T0`. If the target advanced or is
  not already an ancestor of the candidate, first incorporate it through the
  normal branch workflow, resolve conflicts, choose a new clean `V0`, run every
  affected verification command, rerun Plan 08 only when the candidate or bound
  runtime evidence changed, and create a new evidence/status `S0`. Do not require
  `S0`-bound verification before that new `S0` exists.
- [ ] At the final clean `S0`, derive `V0=parent(S0)`, require the candidate
  manifest to bind `V0`, require `S0^..S0` to contain only the Plan 08
  evidence/status allowlist, and require `T0` ancestry with
  `B0=merge-base(T0,S0)=T0`. Any later implementation, lineage, force-push, or
  fetched-target drift invalidates the boundary and restarts Plan 09.
- [ ] Execute Plan 00's sole **Pre-Review Verification For The Plan Set** block
  exactly once at that `S0`. Do not maintain a second packet/pre-review command
  sequence here, restart Docker, or repeat provider/KMS/origin/backup/restore/
  smoke work.
- [ ] Verify the outputs produced by that one Plan 00 block: the atomic packet and
  ledger bind `T0`, `B0`, `V0`, `S0`, the complete independently checked
  add/modify/delete/rename manifest, governing documents, candidate manifest,
  external artifact root, and ledger hash; retained `pre-review-output.json`
  binds the same lineage and all required technical/evidence gates. Missing,
  stale, partial, divergent, dirty, or mismatched outputs block review rather
  than triggering a second execution.
- [ ] Confirm the frozen evidence proves exactly `stock_sheet`,
  `fresh_produce_sheet`, and `product_image`; separate fresh-produce create guard
  and idempotency scope with cross-kind replay rejection; tenant/store/outlet
  forced RLS; exact states/guards; authenticated AEAD storage
  authority and rotation; exact-version full-container MIME checks; scanner
  fail-closed behavior; safe V2-033/V2-025/V2-024 DTOs; and central problem,
  idempotency, audit, support-bind, worker, and quarantine controls.
- [ ] Confirm the production-shaped evidence proves the approved design's upload
  network boundary, private/versioned S3, exact SSE-KMS, bounded scanner freshness
  and limits, authenticated exact-version variant origin with full bounded spool
  and shared caching disabled, independent backup, maintenance fencing,
  Postgres/OpenBao clean-room restore, re-sealing, credential separation,
  rollback, and no raw storage exposure.
- [ ] Confirm the retained existing-mode reports contain every Plan 16 fresh
  scenario ID: `fresh_csv_create_finalize_ready_source`,
  `fresh_xlsx_create_finalize_ready_source`, `fresh_guard_isolation`,
  `fresh_idempotency_scope_isolation`, `fresh_create_blocked`,
  `fresh_finalize_blocked`, `fresh_processing_blocked`, and
  `fresh_readiness_preserved`. A seventh smoke mode, a renamed artifact, or a
  missing/duplicate/unknown scenario blocks review.
- [ ] Confirm emergency pause/rollback stop creation, finalization,
  processing-to-ready transitions, and public-variant publication while existing
  ready stock-sheet and fresh-produce-sheet metadata/readiness remains readable
  unless maintenance or an incident-specific read pause is active.
- [ ] Confirm no generic file manager, public raw bucket, customer upload,
  provider/generated materialization route, source/lineage field, service
  capability/guard, external stock authority, live POS/ERP integration,
  local-agent path, or unapproved AI-originated publishing behavior entered the
  candidate. V2-066 remains a production-disabled future seam under its own
  plan/gates.
- [ ] Confirm closed frozen-evidence schemas comply with Plan 00's fixed
  named-integrity-field policy and reject every non-allowlisted identifier/hash.
- [ ] Have independent Luna xhigh reviewers examine separable security, failure,
  privacy, and evidence surfaces. Repair and freshly rereview every confirmed
  P0-P2 finding before Terra evaluates the exact frozen implementation and
  artifacts.
- [ ] Record `independent-review.md` and exactly one Terra verdict
  `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`, bound to `T0`,
  `B0`, `V0`, `S0`, and the exact candidate-manifest/packet/ledger/pre-review
  hashes. Any lineage/hash mismatch or missing scanner, object-store, KMS,
  origin, backup/restore, RLS, review, ownership, rollback, or evidence
  prerequisite requires the blocking verdict.
- [ ] Commit only the unchanged bound packet, ledger, pre-review output,
  independent review, verdict, and Plan 09 evidence through the verdict as `S1`;
  prove `T0 -> S0 -> S1` and the review-artifact allowlist.
- [ ] Run Plan 09's authoritative `--phase final --mode evaluate` at `S1`, record
  its exact exit/artifact/hash/bindings, and commit only the evaluation, Plan 09
  evidence, and Plan 00/09 review-procedure status as `S2`. Production readiness
  remains unchecked for both verdicts.
- [ ] Run Plan 09's authoritative `--phase final --mode validate` against exact
  `S2`; refetch and require unchanged `T0`, reconstruct `T0..S0`, prove
  `T0 -> S0 -> S1 -> S2`, verify all bindings, and retain
  `v2-029-final-gate-validation-<S2>` outside the reviewed tree.
- [ ] Only after an approving verdict, zero evaluation, and exact-S2 retained
  validation succeed, create `S3` changing only Plan 00's production-ready
  status/pointer and validate exact S3 against the immutable S2 artifact.
  Otherwise keep the PR draft and production readiness unchecked.

## Frozen Boundary Command Authority

Plan 00 contains the sole pre-review command sequence. Plan 09 executes that
block once at `S0` and records its exact exits/artifacts; it does not maintain or
run a second local copy.

The protected producer workflow must first land unchanged on the trusted `main` default branch and the external `v2-029-independent-review` environment must
have at least one required reviewer. Until that bootstrap is merged and
configured, Plan 09 is blocked and the follow-up V2-029 PR remains draft. After
independent review records `reviewed_implementation_sha`, dispatch the
trusted-main `.github/workflows/v2-029-independent-review.yml` with the exact
follow-up PR and GitHub review IDs. Missing or unprotected environment
configuration, a non-main workflow ref, a changed workflow blob, or a signer
mismatch blocks readiness.

In the gate's canonical wording, the current V2-029 PR remains draft; here that
means the follow-up PR, never merged PR #3.

Before creating `S1`, download and verify the exact producer artifact and create the external `trusted-review-metadata.json`. Set `$reviewRunId` to the completed protected workflow run and `$reviewId` to the exact GitHub PR review; no local JSON substitute is permitted:

```powershell
function Invoke-CheckedNative { param([scriptblock]$Command) & $Command; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }
$repository = "Lovuwer/Zapna-v4"; $workflowPath = ".github/workflows/v2-029-independent-review.yml"
$prNumber = [int](gh pr view --repo $repository --json number --jq '.number')
if ($LASTEXITCODE -ne 0 -or $prNumber -le 0) { throw 'current follow-up branch has no open pull request' }
$authorityRoot = Join-Path $env:TEMP "v2-029-trusted-review"; $apiRoot = Join-Path $authorityRoot "github-api"
New-Item -ItemType Directory -Force $authorityRoot, $apiRoot | Out-Null
$verificationCommands = Get-Content -LiteralPath "docs/release/production-readiness/v2-029/verification-commands.json" -Raw | ConvertFrom-Json
$targetSha = [string]$verificationCommands.target_sha
$reviewedSha = [string]$verificationCommands.reviewed_implementation_sha
if ($targetSha -notmatch '^[0-9A-Fa-f]{40}$' -or $reviewedSha -notmatch '^[0-9A-Fa-f]{40}$') { throw 'frozen T0 and S0 must be 40-hex Git SHAs' }
$currentHead = (git rev-parse HEAD).Trim(); if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
if ($currentHead -ne $reviewedSha) { throw 'current HEAD must equal frozen S0 from verification-commands.json' }
$artifactName = "v2-029-independent-review-$reviewedSha"
Invoke-CheckedNative { gh api "repos/$repository/actions/runs/$reviewRunId" > (Join-Path $apiRoot "workflow-run.json") }
$artifactId = (gh api "repos/$repository/actions/runs/$reviewRunId/artifacts" --jq ".artifacts[] | select(.name == `"$artifactName`") | .id").Trim(); if ($LASTEXITCODE -ne 0 -or !$artifactId) { throw 'exact producer artifact not found' }
Invoke-CheckedNative { gh api "repos/$repository/actions/artifacts/$artifactId" > (Join-Path $apiRoot "artifact.json") }
Invoke-CheckedNative { gh run download $reviewRunId --name $artifactName --dir $authorityRoot }
Invoke-CheckedNative { gh api "repos/$repository" > (Join-Path $apiRoot "repository.json") }
Invoke-CheckedNative { gh api "repos/$repository/pulls/$prNumber" > (Join-Path $apiRoot "pull-request.json") }
Invoke-CheckedNative { gh api "repos/$repository/pulls/$prNumber/reviews/$reviewId" > (Join-Path $apiRoot "review.json") }
$reviewerLogin = (Get-Content (Join-Path $apiRoot "review.json") -Raw | ConvertFrom-Json).user.login
Invoke-CheckedNative { gh api "users/$reviewerLogin" > (Join-Path $apiRoot "actor.json") }
Invoke-CheckedNative { gh api "repos/$repository/environments/v2-029-independent-review" > (Join-Path $apiRoot "environment.json") }
Invoke-CheckedNative { git fetch --no-tags --force origin "+refs/heads/main:refs/remotes/v2-029-trust/main" }
$trustedWorkflowSha = (git rev-parse refs/remotes/v2-029-trust/main).Trim(); if ($trustedWorkflowSha -ne $targetSha) { throw 'trusted producer commit must equal frozen T0' }
$trustedWorkflowBlobOid = (git rev-parse "$trustedWorkflowSha`:$workflowPath").Trim()
$trustedWorkflowContentSha256 = (node -e "const{execFileSync}=require('child_process'),c=require('crypto');process.stdout.write('sha256:'+c.createHash('sha256').update(execFileSync('git',['cat-file','blob',process.argv[1]])).digest('hex'))" "$trustedWorkflowSha`:$workflowPath").Trim()
$signer = "$repository/$workflowPath"
Invoke-CheckedNative { gh attestation verify (Join-Path $authorityRoot "trusted-review-attestation.json") --repo $repository --signer-workflow $signer --source-ref refs/heads/main --signer-digest $trustedWorkflowSha --source-digest $trustedWorkflowSha --deny-self-hosted-runners }
Invoke-CheckedNative { gh attestation verify (Join-Path $authorityRoot "trusted-review-api-metadata.json") --repo $repository --signer-workflow $signer --source-ref refs/heads/main --signer-digest $trustedWorkflowSha --source-digest $trustedWorkflowSha --deny-self-hosted-runners }
$mergeBaseSha = (git merge-base $targetSha $reviewedSha).Trim()
Invoke-CheckedNative { node --experimental-strip-types scripts/repo/v2-029-independent-review.ts verify --repository-json (Join-Path $apiRoot "repository.json") --pull-request-json (Join-Path $apiRoot "pull-request.json") --review-json (Join-Path $apiRoot "review.json") --actor-json (Join-Path $apiRoot "actor.json") --environment-json (Join-Path $apiRoot "environment.json") --workflow-run-json (Join-Path $apiRoot "workflow-run.json") --artifact-json (Join-Path $apiRoot "artifact.json") --merge-base-sha $mergeBaseSha --attestation (Join-Path $authorityRoot "trusted-review-attestation.json") --api-metadata (Join-Path $authorityRoot "trusted-review-api-metadata.json") --trusted-default-branch main --trusted-workflow-ref refs/heads/main --trusted-workflow-sha $trustedWorkflowSha --trusted-workflow-blob-oid $trustedWorkflowBlobOid --trusted-workflow-content-sha256 $trustedWorkflowContentSha256 --out-dir $authorityRoot }
Copy-Item -LiteralPath (Join-Path $authorityRoot "independent-review.md") -Destination docs/release/production-readiness/v2-029/independent-review.md
Copy-Item -LiteralPath (Join-Path $authorityRoot "production-readiness-verdict.json") -Destination docs/release/production-readiness/v2-029/production-readiness-verdict.json
```

Commit the exact review artifacts as `S1`, then evaluate:

```powershell
function Invoke-CheckedNative { param([scriptblock]$Command) & $Command; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }
$trustedAttestation = "$env:TEMP/v2-029-trusted-review/trusted-review-attestation.json"
$trustedAttestationMetadata = "$env:TEMP/v2-029-trusted-review/trusted-review-metadata.json"
Invoke-CheckedNative { corepack pnpm repo:production-ready -- --spec V2-029 --phase final --mode evaluate --trusted-attestation $trustedAttestation --trusted-attestation-metadata $trustedAttestationMetadata --packet docs/release/production-readiness/v2-029/reviewer-packet.md --out docs/release/production-readiness/v2-029/final-gate-evaluation.json --report json }
```

For a blocking verdict, invoke the same evaluation without the fail-fast wrapper so its required nonzero exit and emitted artifact can be recorded. After committing only the evaluation/evidence/review-procedure status delta as `S2`, run the required PR workflow validation (the local command is a diagnostic mirror, not a substitute for the retained exact-SHA check):

```powershell
function Invoke-CheckedNative { param([scriptblock]$Command) & $Command; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }
$trustedAttestation = "$env:TEMP/v2-029-trusted-review/trusted-review-attestation.json"
$trustedAttestationMetadata = "$env:TEMP/v2-029-trusted-review/trusted-review-metadata.json"
Invoke-CheckedNative { corepack pnpm repo:production-ready -- --spec V2-029 --phase final --mode validate --trusted-attestation $trustedAttestation --trusted-attestation-metadata $trustedAttestationMetadata --packet docs/release/production-readiness/v2-029/reviewer-packet.md --evaluation docs/release/production-readiness/v2-029/final-gate-evaluation.json --out "$env:TEMP/v2-029-final-gate-validation.json" --report json }
```

For an approved exact-S2 result, create only the status-confirmation `S3` and run the same validation command through the required PR workflow against exact S3. The workflow must retrieve and verify `v2-029-final-gate-validation-<S2>`; a fresh local file is not sufficient.

## Evidence Recording

Plan 00's ledger is the sole mutable status/commit/blocker authority. Plan 09's
verification file records the immutable procedure outputs below without
maintaining a competing status history.

- [ ] Record fetched PR-target tip `T0`, `B0`, `V0`, `S0`, `S1`, the candidate
  manifest/root hashes, complete Git-manifest verification result, every fresh
  command/exit code through evaluation, packet/ledger/pre-review/verdict/
  evaluation hash and path, reviewer identity, verdict, both allowlisted diffs,
  and the final-evaluation result in
  `docs/release/production-readiness/v2-029/plan-09-verification.md`; identify the
  exact-S2 required check/artifact name that retains the post-recording
  validation result.
- [ ] Update Plan 00's ledger and Plan 09 review-procedure boxes only in the
  allowlisted `S2` status commit. A blocking verdict may mark review procedure
  tasks complete but must leave production-ready acceptance/status unchecked
  and the follow-up PR draft. The separate production-ready row changes only in
  S3 after exact-S2 approval and is authoritative only after exact-S3
  validation.

## Acceptance Criteria

- [ ] The final reviewer is independent from the implementation agent.
- [ ] The review covers security, privacy, tenant isolation, per-kind idempotency, fresh-produce route/guard/readiness/source behavior, exact-version no-cache origin delivery, recovery, ownership, failure behavior, operations, rollback, and forbidden scope.
- [ ] The verdict is one of the two permitted values and contains exact blockers when it is not approved.
- [ ] Production readiness is assessed only for the declared V2-029 Phase 1 upload scope; V2-066 provider/generated behavior and shared caching are excluded.
- [ ] The reviewer packet and verdict bind the fetched PR-target tip, trusted merge-base, reviewed tree, complete base-to-reviewed change manifest, ledger, and pre-review output; omission, target/lineage/base drift, stale artifacts, or force-push fails closed.
- [ ] Final evaluation, exact-S2 validation, and (for approval) exact-S3 status confirmation prove the reviewer evaluated the frozen implementation, only allowlisted review/evidence/status files changed afterward, and the required PR check ran against the commit whose production status is displayed.
