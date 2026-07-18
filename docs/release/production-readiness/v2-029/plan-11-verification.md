# V2-029 Plan 11 Verification

**Slice:** `V2-029-11-seaweedfs-openbao-release-candidate`

**Status:** Complete and independent-review clean for Plan 11 slice scope.
Luna and Terra reported no P0-P2 finding and both returned
`APPROVE_SLICE_SCOPE`. Full V2-029 production readiness remains blocked only by
the `future_full_spec_gate` work in Plans 12, 13, reopened Plan 08, and final
Plan 09.

**Verified at (UTC):** `2026-07-14T03:51:20Z`

**Review reconciled at (UTC):** `2026-07-14T04:22:30Z`

**Delivery branch:** `codex/v2-029-upload`

**Draft PR:** [#3 feat: implement V2-029 uploads](https://github.com/Lovuwer/Zapna-v4/pull/3)

**Tasks 1-2 implementation:** `adbea301e163b806a883be97742ee9eb0e1c00c1`

**Tasks 1-2 status:** `b7db2b4f3556d2592d39f1cf3104af047210b204`

**Task 3 implementation:** `d57aedefc9b2b3b8e2155a2b4927cd1421d41a10`

**Task 3 status:** `e35d6639456dfb2c67bf09cea4ab17c1b729f107`

**Task 4 implementation and live evidence:** `f8e9f55759e0b4883dae699b78bda921ebfb1250`

**Task 4 status/base for this evidence delta:** `5a582b1dc56540bdec458fbd2409c14f2234c3b5`

**Task 5 source materialization:** `3b16045f1f30174492f18b9876440c7a520111d8`
whose parent is `5a582b1dc56540bdec458fbd2409c14f2234c3b5`; immutable source binding
`5a582b1dc56540bdec458fbd2409c14f2234c3b5..3b16045f1f30174492f18b9876440c7a520111d8`

**Task 5 status/evidence follow-up:** `62043c0d869b2726815bb606db5edc784cd327f4`

## Foundation And Scope Evidence

- V2-001 owns the Compose and release-evidence conventions extended here.
  V2-004's runtime/PostgreSQL/RLS foundation, V2-026's credential and
  capability authority, and V2-050's route/generated-client lifecycle are not
  replaced or broadened.
- The existing `internal/uploads.UploadStorage` and AWS SDK for Go v2 S3 wire
  client remain the application seam. No SeaweedFS/OpenBao branch exists in
  handlers, workers, domain policy, V2-033, V2-025, or V2-024 contracts.
- V2-048, POS/ERP/Tally, local agents, Frappe-family runtime, public raw
  storage, cloud-account identity, and a parallel route/auth/client foundation
  remain forbidden or outside this slice.
- This is a single-node private-storage release candidate. Plan 12 owns the
  authenticated public processed-variant cache. Plan 13 owns the independent
  backup target and clean-room restore. This evidence does not claim complete
  V2-029 production readiness.

## Reviewed Implementation Boundaries

| Boundary | Commit or range | Evidence state |
| --- | --- | --- |
| Structured Compose policy, pinned private topology, external file-secret preflight, TLS, OpenBao controller, storage bootstrap, and Caddy policy | `adbea301e163b806a883be97742ee9eb0e1c00c1`; status `b7db2b4f3556d2592d39f1cf3104af047210b204` | Committed before synthetic/live evidence; fresh Compose, Caddy, operator, preflight, shell, Core, and repository gates below are green. |
| Synthetic secret authority, frozen Compose authority, teardown, and bounded artifact policy | `d57aedefc9b2b3b8e2155a2b4927cd1421d41a10`; status `e35d6639456dfb2c67bf09cea4ab17c1b729f107` | Committed before Task 4; fresh unit, Compose, artifact, and cleanup gates below are green. |
| Provider/KMS capability runner, verified integration seams, slow-upload drain, and authorized SeaweedFS patch | `f8e9f55759e0b4883dae699b78bda921ebfb1250`; status `5a582b1dc56540bdec458fbd2409c14f2234c3b5` | Live artifact was produced at the implementation commit, then independently revalidated from disk during Task 5. |
| Task 5 runbook, immutable source authority, attended OpenBao initialization/rotation controller, security-gate reconciliation, and evidence/ledger delta | Historical working diff from parent `5a582b1dc56540bdec458fbd2409c14f2234c3b5`; source materialized in `3b16045f1f30174492f18b9876440c7a520111d8`; immutable binding `5a582b1dc56540bdec458fbd2409c14f2234c3b5..3b16045f1f30174492f18b9876440c7a520111d8`; status/evidence follow-up `62043c0d869b2726815bb606db5edc784cd327f4` | Historical deterministic verification and Luna/Terra rereviews ran against the parent plus working Task 5 diff. The later source materialization preserves that source binding without relabeling those historical reviews as SHA reviews. No P0-P2 issue remained, and both reviewers approved Plan 11 slice scope. |

The Task 5 repair adds operator-only OpenBao initialization/rotation tooling,
an explicit hardened listener value, and an exact temporary maintenance
override. It does not change the application S3 adapter, SeaweedFS patch,
bucket policy, object/KMS data path, Caddy ingress, PostgreSQL, or the retained
Task 4 capability artifact. The pinned OpenBao 2.5.5 contract test executes the
new root-authenticated prior-token lookup and replacement transit operation.
The retained live artifact was reparsed; the full deterministic RC suite and
proportionate pinned live operator contract were rerun. A second pinned
OpenBao 2.5.5 contract reseals the initialized server, proves generate-root
initialization is blocked while sealed, threshold-unseals through stdin,
proves `sealed=false`, and only then permits generate-root initialization. A
third pinned-image proof runs with the production UID/GID, read-only root,
dropped capabilities, `no-new-privileges`, and bounded tmpfs options; it proves
the OpenBao user can create/remove the PGP staging directory while an unrelated
UID/GID cannot write the mount.

## Live Release-Candidate Artifact

**Operator evidence root:**
`C:\Users\Joel\AppData\Local\Temp\zapna-v2-029-task4-acl-provider-20260714074219\artifacts`

The artifact-root verifier reopened that directory and accepted exactly these
regular bounded JSON files:

- `rc-stack-report.json`;
- `provider-capabilities.json`;
- `rc-stack-cleanup.json`.

All eight artifact rules passed: bounded inventory, exact file inventory,
regular bounded JSON, no secret material, successful test-up, successful
cleanup, provider-capability presence, and one synthetic-instance binding.
The shared synthetic instance is
`syn-676d202c6ff1b099dd113905f9cf7b04`; it is an evidence correlation value,
not a credential or resource path.

The live run started at `2026-07-14T02:19:44.105Z`, finished at
`2026-07-14T02:25:09.755Z`, and recorded `ok: true` with no failed rule IDs.
All capability booleans were true:

| Capability rule | Result |
| --- | --- |
| `provider.stack_instance_bound` | `true` |
| `provider.lifecycle_provenance` | `true` |
| `provider.seaweed_patch_verified` | `true` |
| `provider.presigned_constraints` | `true` |
| `provider.anonymous_denied` | `true` |
| `provider.prefix_denied` | `true` |
| `provider.version_pinned` | `true` |
| `provider.checksum_preserved` | `true` |
| `provider.sse_kms_authority` | `true` |
| `provider.kms_outage_fail_closed` | `true` |
| `provider.kms_recovered` | `true` |
| `provider.slow_upload_drained` | `true` |

All 17 bounded command exits were zero: source-build, image, rebuilt/running
binary, complete integration suite, each of the three named no-skip test
proofs, KMS fixture, OpenBao pause/outage/unpause/recovery, and slow-ingress
start/check/stop.

The exact no-skip proofs were:

- `TestS3StorageIntegration` in `github.com/zapna/core/internal/uploads`;
- `TestReadyStockSheetSourcePostgresS3Integration` in
  `github.com/zapna/core/internal/uploads`;
- `TestUploadPromotedRegressionsCrossPublicHTTPAndPostgres` in
  `github.com/zapna/core/cmd/core`.

Each was rerun as an exact `-run ^TestName$ -json` command inside the frozen
`core-test` authority. The verifier required a structured terminal `pass`
event for the exact package/test and rejected a green process containing a
skip. This closes Plan 10's named live PostgreSQL/S3 safe-source gate.

`rc-stack-cleanup.json` recorded successful cleanup-authority validation,
stack stop, and synthetic-secret removal. A fresh Docker inventory of
container, network, and volume names matching the exact
`zapna-v2-029-synthetic-` prefix returned count `0`.

## Image, Source, Patch, And Binary Provenance

Registry images recorded by the live capability artifact:

- `caddy:2.11.4-alpine@sha256:98eb57d882ccd5213d1688764db10c1ca2c58a1ca3a6717a3411ad798f7a423a`;
- `clamav/clamav:1.4.5@sha256:48eaad9644475c2d466ce6d4ba2da892dbd4dcd47713201d31b665364655cc3c`;
- `postgres:16.8-alpine@sha256:b0193ab17e40d8292932955de12d15f065ac9520ac382f6e661a52068e4c27b1`;
- `quay.io/openbao/openbao:2.5.5@sha256:e59b4c73cfce6875363d25548222819433c6ce0af9c6d3ec9ede220e905723f9`.

The sole authorized local image is
`zapna/seaweedfs:4.29-postpolicy-auth-v1`. Its content authorities are:

- source commit `1355c7a102194d6c461baf090eff50367b575afb`;
- source archive SHA-256
  `d4ec97a7eda952296913fbfdcb3aefc62546fb80da7ad06f8e0c85f59474c6ed`;
- patch SHA-256
  `428972ea2b2529a659e0e74f3ddbafa691b3b1e717873d0fff0bf06e0a5fd258`;
- Dockerfile SHA-256
  `822d2fcb4557ef47a70e456e27b2f4810295dcf43bb6f24396d15781e1ca0b4f`;
- digest-pinned builder
  `golang:1.25.9-bookworm@sha256:1a1408bf8d2d3077f9508880caf0e8bb0fde195fe3c890e7ea480dfb66dc7827`;
- digest-pinned runtime base
  `chrislusf/seaweedfs:4.29@sha256:f16591b02e7a1d79dca57801405eec2c784711436edf65c0aa6394ef52800a3e`;
- rebuilt image ID
  `sha256:1ba57e415c2062377c6ee4b1de5401ec13947e3e14d8a8aa9bbbcf70a9617999`;
- running image ID
  `sha256:ff6d5a6c2d2c2a017a46bdec4aed772c271331195b37f6b3b607ee9aced8ae91`;
- rebuilt/running `weed` binary SHA-256
  `01425cec0dddcba8bed95077a0a6e485630c74d19b09a9da70303e3231132f1f`.

The two image IDs need not be equal because the running image is a Compose
materialization. Acceptance binds the exact OCI labels and the byte-identical
`weed` binary, not a mutable local tag alone.

## Fresh Deterministic Verification

All commands below ran on 2026-07-14 against code head `5a582b1` plus the Task
5 working diff. That source was later materialized in `3b16045`, whose parent
is `5a582b1`; the immutable source binding is `5a582b1..3b16045`, with
status/evidence follow-up `62043c0`. This provenance correction does not
relabel the historical verification or reviews as SHA reviews.

| Exact command | Working directory | Exit | Summary |
| --- | --- | ---: | --- |
| `node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-compose --compose infra/v2-029-upload-evidence/compose.yaml --allow-unresolved-deployment-secret-paths --report json` | repository root | 0 | Base model: 26/26 policy rules passed. |
| `node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-compose --compose infra/v2-029-upload-evidence/compose.yaml --test-compose infra/v2-029-upload-evidence/compose.test.yaml --report json` | repository root | 0 | Base plus synthetic override: 55/55 policy rules passed. |
| `node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-caddy-config --caddyfile infra/v2-029-upload-evidence/storage-ingress/Caddyfile --report json` | repository root | 0 | 5/5 bounded/redacted Caddy logging rules passed. |
| `node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-artifact-root --root 'C:\Users\Joel\AppData\Local\Temp\zapna-v2-029-task4-acl-provider-20260714074219\artifacts' --reject-secret-material --report json` | repository root | 0 | Exact three-file inventory; 8/8 artifact rules passed. |
| `node --experimental-strip-types --test scripts/v2-029/upload-rc-seaweed-patch.test.mjs` | repository root | 0 | 6/6 source/patch/image provenance tests passed, including coordinated authority drift. |
| `node --experimental-strip-types --test scripts/v2-029/upload-rc-capabilities.test.mjs scripts/v2-029/upload-rc-synthetic.test.mjs` | repository root | 0 | 26/26 focused capability, artifact, authority, and cleanup tests passed. |
| `node --experimental-strip-types --test scripts/v2-029/upload-rc-caddy-contract.test.mjs scripts/v2-029/upload-rc-capabilities.test.mjs scripts/v2-029/upload-rc-helpers.test.mjs scripts/v2-029/upload-rc-openbao-contract.test.mjs scripts/v2-029/upload-rc-operator.test.mjs scripts/v2-029/upload-rc-preflight.test.mjs scripts/v2-029/upload-rc-seaweed-patch.test.mjs scripts/v2-029/upload-rc-stack.test.mjs scripts/v2-029/upload-rc-synthetic.test.mjs` | repository root | 0 | Full upload-RC suite: 150 passed, 0 failed, 0 skipped. |
| `node --experimental-strip-types --test scripts/v2-029/upload-rc-helpers.test.mjs scripts/v2-029/upload-rc-operator.test.mjs scripts/v2-029/upload-rc-preflight.test.mjs scripts/v2-029/upload-rc-openbao-contract.test.mjs scripts/v2-029/openbao-root-maintenance.test.mjs` | repository root | 0 | Post-maintenance-workflow focused suite: 57 passed, 0 failed, 0 skipped; includes three pinned OpenBao 2.5.5 container contracts and both attended-controller race tests. |
| `node --experimental-strip-types --test scripts/v2-029/upload-rc-stack.test.mjs` | repository root | 0 | 66/66 Compose-source, reusable-policy, hostile-drift, and CLI tests passed. |
| `node --experimental-strip-types --test scripts/v2-029/openbao-root-maintenance.test.mjs` | repository root | 0 | 4/4 exact config-generation, ambiguous-state rejection, override-boundary, and runbook ordering tests passed. |
| `go test ./... -count=1` | `services/core` | 0 | All Core packages passed or reported no test files. |
| `node --test tools/gate-runner/src/security-gate.test.mjs` | repository root | 0 | 29/29 security-gate tests passed. |
| `corepack pnpm repo:lint -- --spec V2-029 --report json` | repository root | 0 | 1 passed, 0 failed, 0 warnings. |
| `corepack pnpm repo:typecheck -- --spec V2-029 --report json` | repository root | 0 | 1 passed, 0 failed, 0 warnings. |
| `corepack pnpm repo:security -- --spec V2-029 --report json` | repository root | 0 | 41 passed, 0 failed, 0 warnings; scanner artifacts are under ignored `artifacts/security/`. |
| `node --experimental-strip-types scripts/repo/observability-gate.ts --spec V2-029 --report json` | repository root | 0 | 53 passed, 0 failed, 0 warnings. |
| `bash -n` over the nine `.sh` files under `infra/v2-029-upload-evidence` | repository root | 0 | 9/9 shell files parsed. |
| PowerShell parser over `scripts/v2-029/openbao-attended-input.ps1` | repository root | 0 | Attended JSON and single-secret stdin modes parsed without syntax errors. |
| `docker compose --profile operator-bootstrap -f infra/v2-029-upload-evidence/compose.yaml -f infra/v2-029-upload-evidence/compose.openbao-root-maintenance.yaml config --format json` with path-only placeholder variables | repository root | 0 | The exact temporary maintenance override rendered successfully. |
| Docker container/network/volume inventory filtered to names beginning `zapna-v2-029-synthetic-` | repository root | 0 | Zero matching residual resources. |
| `git diff --check` | repository root | 0 | No whitespace errors; Windows line-ending notices only. |

## Confirmed Security-Gate Repair

The first fresh `repo:security` run exited 1 with 39 passed and 2 failed. The
failures were reproduced and bounded:

1. the pre-amendment scanner required every Compose `image:` value to carry a
   registry digest and therefore rejected the authorized local SeaweedFS
   source build; and
2. Gitleaks reported the exact historical hostile URL-credential fixture at
   `f8e9f55:services/core/internal/testsupport/providerfixture/fixture_test.go:generic-api-key:56`.

A RED test for the local-image exception exited 1 before repair. The security
gate now accepts only the exact local SeaweedFS image and rehashes its patch and
Dockerfile/README while importing one immutable authority contract for the
exact source commit/archive, license, local image, and digest-pinned
builder/runtime base. Hostile tests coherently change the source, archive,
builder, runtime, patch, Dockerfile, and provenance and require failure. No
broad local-image exception was added. The Gitleaks change is one exact
historical fingerprint; current and future findings remain active. Focused
GREEN was 3/3, the complete security-gate suite was 29/29, and the final
repository security run was 41/41.

## Confirmed Task 5 P2 Repairs

The first Luna review identified two material P2 findings, both repaired
test-first without expanding the product scope:

1. SeaweedFS patch provenance had treated mutable `provenance.json` fields as
   authority. `upload-rc-seaweed-patch-contract.mjs` is now the single
   immutable source imported by both the build verifier and repository
   security gate. Coordinated self-consistent drift is rejected by both test
   surfaces.
2. The runbook named an undefined stdin broker and did not provide an
   executable OpenBao PGP/root rotation. The checked-in PowerShell 7 helper now
   emits the exact bounded stdin JSON or one native CLI share, the normal
   OpenBao 2.5.5 listener explicitly disables unauthenticated generate-root
   endpoints, and a bounded generator plus Compose override creates only the
   temporary internal-TLS maintenance config. `rotate-openbao` binds the exact
   prior runtime accessor with the ephemeral root, reconciles and proves the
   replacement against the pinned transit key, persists it to an absent file,
   revokes the prior accessor, and attempts root self-revocation on every
   outcome. Cleanup uncertainty remains a blocking report.

## Confirmed Task 5 P1 Repair

The follow-up review found that the temporary maintenance recreate leaves
OpenBao sealed while the runbook proceeded directly to generate-root. The
runbook now has each custodian send exactly one unseal share through the bounded
PowerShell `SingleSecret` stdin mode and exact maintenance Compose context. It
then parses a bounded `bao status -format=json` response and refuses to start
generate-root unless `sealed` is exactly `false`. The hardened recreate still
precedes the rotation controller, whose own threshold-unseal step remains the
authority for that later phase.

The same review loop exposed a post-attended-input filesystem race in both
initial provisioning and rotation. Both flows now use one internal attended
session boundary for threshold unseal and idempotent root finalization. If the
initial output appears, the prior runtime disappears, or the replacement
output appears after preflight, the controller writes nothing, records the
failed authority check, and still attempts exact root self-revocation.
Adversarial RED failed before the repair; focused GREEN passed 2/2. The full
operator suite passed 35/35, the combined focused suite passed 57/57, and the
pinned OpenBao 2.5.5 sealed/unsealed proof passed against the production image
digest.

The final reproduced P1 was a mount-ownership mismatch: the pinned image runs
as `100:1000`, but `/tmp:size=16m,mode=1770` materialized as root-owned and
blocked `mkdir /tmp/openbao-root-pgp`. Compose now binds the exact bounded
tmpfs as `uid=100,gid=1000`; the reusable `openbao.tmpfs_authority` rule rejects
ownership drift or additional tmpfs mounts. This preserves the read-only root,
`noexec`, `nosuid`, `nodev`, capability-drop, and no-new-privileges posture.
The deterministic hostile case and pinned owner/unrelated-user proof were RED
before repair and GREEN after it.

## Final Independent Review

Findings: none. Luna and Terra reported no unresolved P0-P2 implementation,
security, privacy, failure-behavior, source-authority, architecture, rollback,
evidence, or verifier finding for Plan 11's declared scope.

| Reviewer | Result | Fresh verification reviewed or rerun |
| --- | --- | --- |
| Luna xhigh security/failure review | `LUNA_REVIEW_CLEAN`; no P0-P2; `APPROVE_SLICE_SCOPE`; `BLOCK_NOT_PRODUCTION_READY` only for `future_full_spec_gate` | Maintenance/OpenBao/operator selection 42/42; full stack policy 66/66; `git diff --check` clean. |
| Terra architecture/source-authority review | No P0-P2; `APPROVE_SLICE_SCOPE`; `BLOCK_NOT_PRODUCTION_READY` only for later full V2-029 gates | Operator 35/35; OpenBao/maintenance/operator 41/41; security gate 29/29; typecheck 1/1; retained artifact 8/8; `git diff --check` clean. |

The repaired runbook, attended authority lifecycle, exact source authority,
owned tmpfs contract, provider-neutral boundary, Plan 10 live-gate closure,
and sanitized evidence are therefore review-clean for this slice. The only
remaining blocker class is `future_full_spec_gate`: Plan 12 must add the
authenticated processed-variant cache, Plan 13 must add independent backup and
clean-room restore, Plan 08 must close the amended observability/operations
packet, and Plan 09 must perform the final independent production-readiness
review. PR #3 remains draft.

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```
