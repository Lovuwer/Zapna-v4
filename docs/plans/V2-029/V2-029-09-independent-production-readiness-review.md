# V2-029 Independent Production Readiness Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently determine whether V2-029 is production ready for its declared one-supermarket stock-sheet and product-image upload scope.

**Architecture:** This is a review/evidence slice, not feature implementation. Independent Luna reviewers provide forensic security/failure/evidence input, while an independent Terra reviewer evaluates source authority, the original slices plus self-hosted amendment Plans 10–13, verified implementation `V0`, reviewed evidence commit `S0`, verification ledger, release-candidate drills, rollback/restore, dependency contracts, and prohibited scope before recording exactly one production-readiness verdict. Pre-review runs only after Plans 01–08 and 10–13 are frozen. A SHA-bound final evaluation is then recorded in an allowlisted status commit and a second validation pass checks that exact commit.

**Tech Stack:** Existing production-readiness tooling, repository gates, independent GPT-5.6 Luna forensic reviews, independent Terra production-readiness review, and `zapna-slice-review-verdict`.

---

## Source Inputs

- Primary spec: `docs/specs/V2-029-upload-service.md`
- Plan index: `docs/plans/V2-029/V2-029-00-plan-index.md`
- Implementation plans: `V2-029-01-v2-032-negative-test-guardrail-repair.md` through `V2-029-08-observability-privacy-rollback-evidence.md`, plus `V2-029-10-provider-neutral-s3-contract.md` through `V2-029-13-backup-restore-operations-evidence.md`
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
- [ ] Keep it draft if the verdict is `BLOCK_NOT_PRODUCTION_READY`. Convert it to ready only after the independent verdict is `APPROVE_PRODUCTION_READY`.

## Tasks

- [ ] After Plans 01–08 and 10–13 plus all implementation/evidence/status files
  are committed with a clean tree, fetch configured PR target `origin/main`
  before running any candidate verification and freeze its tip as `T0`. The
  candidate `S0` must contain `T0`; require `git merge-base --is-ancestor T0 S0`
  and `B0=merge-base(T0,S0)=T0`. Derive `V0=parent(S0)`, require the candidate
  manifest's `verified_implementation_sha` to equal `V0`, and require `S0^..S0`
  to contain only the Plan 08 evidence/status allowlist. If the branch diverges
  or target advanced,
  first incorporate T0 through the normal branch workflow, resolve conflicts,
  rerun every affected slice command plus Plan 00's full pre-review suite,
  recommit any refreshed evidence/status, and only then choose a new S0. Rerun
  the consolidated Docker session only when the implementation candidate or its
  bound runtime evidence changed. Record `T0`, `B0`, `V0`, and `S0`. Any later
  implementation change, force-push/lineage change, or fetched target drift
  invalidates the packet and restarts Plan 09.
- [ ] Generate the packet and verification ledger atomically with explicit `--target-sha T0 --base-sha B0 --reviewed-sha S0 --out <packet> --ledger-out <ledger>`. The packer must read exact Git trees, reject `B0!=T0`, `parent(S0)!=V0`, a non-ancestor/divergent target, or a different/dirty head, and include a complete independently verified `T0..S0` manifest with add/modify/delete/rename status, old/new path, mode, Git blob OID, and SHA-256 content identity for every extant side. It must bind the governing spec, plans, evidence hashes, candidate-manifest hash, external artifact-root hash, and `V0`; write `T0`/`B0=T0`/`V0`/`S0` into both artifacts; embed the completed ledger SHA-256 in the packet; and publish neither on partial failure. Exactly that unchanged pair remains the only allowed uncommitted delta before pre-review.
- [ ] Run `repo:production-ready --phase pre-review --target-sha T0 --base-sha B0 --reviewed-sha S0` against the bound packet/ledger pair and atomically retain `pre-review-output.json`. It must require all technical, staging, security, privacy, observability, rollback, capability, guard, and slice evidence from S0; independently reconstruct and compare the complete `T0..S0` manifest; verify `T0` ancestry, `B0=T0`, both artifact hashes, and current target lineage; allow only the packet, ledger, and its own output; and not require a verdict. Omitted files, divergent/non-ancestor target, `B0!=T0`, rename/delete mismatch, stale packet, target drift, or failure is a blocker, never a reason to skip ahead.
- [ ] Confirm Plan 01 has fresh test-first evidence that the aggregate V2-032 baseline repair passes and still rejects active forbidden claims.
- [ ] Confirm schema/storage evidence proves the two permitted kinds, tenant/store/outlet scope, forced RLS, exact constrained states, guard defaults, image-variant lineage, context/phase-bound AEAD envelopes, and primary/decrypt-only key rotation.
- [ ] Confirm API/security evidence proves creation/finalization/read/cancel and readiness contracts, idempotency, capability enforcement, canonical V2-026 registration/generated parity for the exact non-HTTP support-bind operation, atomic single-use approval consumption with binding/audit/rollback/retry/revocation tests, durable exact-case/upload binding plus canonical-header production resolver/hidden denials, central problem status/retryability, version-pinned full-container MIME validation and adversarial spoof/polyglot rejection, authenticated AEAD key-ID inventory, internal route versioning, safe examples, the separate full-service contract, preserved V2-050 storefront aliases, visibility-signal consistency, and V2-024/V2-050 generated-client regression checks.
- [ ] Confirm worker evidence proves tenant is reloaded from source; scanner outage and stale/malformed/excessively-future-skewed signatures fail closed; sanitized effective clamd `StreamMaxLength`/scan-size/file-size/recursion/file-count/`AlertExceedsMax` plus container resources match the pinned contract; real limit/partial-scan fixtures remain failed-validation/non-ready and never clean; infected objects quarantine; unsafe sheets do not enter parsing; image metadata is stripped; and retries preserve idempotency/audit semantics.
- [ ] Confirm readiness evidence proves V2-033, V2-025, and V2-024 receive only safe clean DTOs and cannot use V2-029 to approve, publish, or establish checkout authority.
- [ ] Confirm observability and privacy evidence proves no raw objects, rows, scanner/version responses, transfer URLs, key material, EXIF, customer data, or high-cardinality upload labels appear in logs, metrics, traces, fixtures, runbooks, or review artifacts, while bounded signature freshness and key-rotation evidence is present.
- [ ] Confirm emergency-pause and rollback evidence preserves recovery/audit/quarantine metadata while stopping new unsafe creation/finalization/public-variant behavior.
- [ ] Confirm no generic file manager, public raw bucket, customer upload, external stock authority, live POS/ERP integration, local-agent path, or unapproved AI-originated publishing behavior was added.
- [ ] Execute Plan 00's authoritative **Pre-Review Verification For The Plan
  Set** exactly once at frozen `S0`, reusing and hash-validating the immutable
  external Plan 08 artifact root and its `V0` candidate manifest. Do not keep a
  second command copy in this plan, restart Docker, or repeat
  provider/KMS/cache/backup/restore/smoke drills. Do not run Plan 00's post-review
  final gate before the independent verdict exists.
- [ ] Have independent Luna xhigh reviewers examine the frozen implementation's separable security/failure/evidence surfaces and record confirmed material findings. After all confirmed P0-P2 findings are repaired and freshly rereviewed, have an independent Terra reviewer evaluate the exact `T0..S0` manifest, `V0` candidate manifest, packet, ledger, retained pre-review output, Luna reports, source authority, and production-shaped Docker evidence. Record `independent-review.md` and verdict JSON with `target_sha=T0`, `base_sha=B0`, `verified_implementation_sha=V0`, `reviewed_implementation_sha=S0`, exact candidate-manifest/packet/ledger/pre-review-output SHA-256 values, and exactly one `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`. Any hash/lineage mismatch or missing scanner, object-store, KMS, cache-origin, backup/restore, RLS, review, ownership, rollback, or evidence prerequisite requires the blocking verdict.
- [ ] Commit only the unchanged bound reviewer packet, verification ledger, pre-review output, independent review, verdict, and Plan 09 evidence through the verdict as review-artifact commit `S1`. The gate must prove all recorded hashes, require the fetched PR target to remain `T0`, re-prove `B0=T0`, reconstruct `T0..S0`, confirm `T0 -> S0 -> S1` ancestry, and require `S0..S1` to contain only those allowlisted review/evidence files.
- [ ] Run `--phase final --mode evaluate` at `S1`. It must rerun pre-review, verify `T0` ancestry and `B0=T0`, then verify the verdict/reviewer binding to `T0`, `B0`, `S0`, packet, ledger, and pre-review hashes plus the allowlisted post-freeze diff, and atomically write `final-gate-evaluation.json` even when a blocking verdict makes the command nonzero. Record the exact command, exit, artifact hash, evaluated `S1`, `T0`, `B0`, `S0`, and result in Plan 09 evidence.
- [ ] Commit only `final-gate-evaluation.json`, the recorded Plan 09 evidence, and Plan 00/Plan 09 review-procedure status as `S2`. Leave the distinct V2-029 production-ready row unchecked for both verdicts at this point. A valid blocking verdict may still mark the Plan 09 review procedure complete.
- [ ] Run `--phase final --mode validate` against `S2`. It must refetch the PR target, require its tip to remain `T0`, re-prove `T0` is an ancestor of `S0` and `B0=T0`, reconstruct the complete `T0..S0` manifest, prove `T0 -> S0 -> S1 -> S2` ancestry, require `S1..S2` to contain only the evaluation/evidence/status allowlist, and verify the committed evaluation is hash-valid and bound to `S1`, `T0`, `B0`, `S0`, packet, ledger, pre-review output, and unchanged verdict. Production readiness remains unchecked and every pre-review gate still passes. The required PR check retains `v2-029-final-gate-validation-<S2>` outside the reviewed tree with command/exit metadata.
- [ ] Only after verdict `APPROVE_PRODUCTION_READY`, zero evaluation, and the exact-S2 retained validation check all succeed, create `S3` changing only Plan 00's production-ready checkbox/status and a pointer to the immutable S2 validation artifact. Rerun the required validation check for exact `S3`; it must verify the S2 artifact and reject any other `S2..S3` change. With a blocking verdict or any failed check, do not create S3.
- [ ] Convert the follow-up PR from draft to ready only when the required
  validation check for exact `S3` exits zero. With
  `BLOCK_NOT_PRODUCTION_READY`, keep it draft, record exact blockers, and leave
  the Plan 00 production-ready row unchecked. Performing a valid blocking review
  may complete the review task, but it does not complete V2-029 production
  readiness.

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
$reviewedSha = (git rev-parse HEAD).Trim(); $artifactName = "v2-029-independent-review-$reviewedSha"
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

## Slice Completion Record

**Execution status (2026-07-15):** Blocked before candidate freeze because
reopened Plan 08 and Plans 12–13 are incomplete. Original PR #3 is merged. The
latest `main` GitHub Actions run failed every job before any step began, so the
follow-up PR must also prove that trusted CI can execute normally. The protected
independent-review producer prerequisites remain mandatory. See
`docs/release/production-readiness/v2-029/plan-09-verification.md`. No packet or
verdict may be generated until the amended implementation/evidence is frozen.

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
- [ ] The review covers security, privacy, tenant isolation, idempotency, ownership, failure behavior, operations, rollback, and forbidden scope.
- [ ] The verdict is one of the two permitted values and contains exact blockers when it is not approved.
- [ ] Production readiness is assessed only for the declared V2-029 Phase 1 upload scope.
- [ ] The reviewer packet and verdict bind the fetched PR-target tip, trusted merge-base, reviewed tree, complete base-to-reviewed change manifest, ledger, and pre-review output; omission, target/lineage/base drift, stale artifacts, or force-push fails closed.
- [ ] Final evaluation, exact-S2 validation, and (for approval) exact-S3 status confirmation prove the reviewer evaluated the frozen implementation, only allowlisted review/evidence/status files changed afterward, and the required PR check ran against the commit whose production status is displayed.
