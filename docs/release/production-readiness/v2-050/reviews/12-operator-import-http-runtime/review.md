# V2-050 Plan 12 Operator Import HTTP Runtime Review

Reviewed implementation candidate:
`12644448c6d385ceca7247a9a8669b8ec48e1f15`

Verified merge candidate:
`65de2e87e269403f4835a47efdd12280115591ce`

Reviewer: `/root/v2050_plan12_review`, `gpt-5.6-luna`, reasoning effort
`max`, read-only.

## Findings and repairs

- P1: apply and repair could replay raw product bodies instead of the public
  `{data,meta}` envelope. Repaired by sealing exact public response bytes while
  retaining the raw domain response for in-process callers.
- P2: the seven catalog-import mutations did not consistently project both
  replay headers. Repaired with one typed replay state and exhaustive
  first-call/replay coverage.
- P1: confirmed-committed recovery decoded a stored apply envelope as a raw
  response and could nest it inside a repair response. Repaired by hashing the
  exact stored bytes before strict envelope decoding, preserving legacy raw
  bodies, and storing a typed repair envelope.
- Replay now validates repair coordinates, state, classification, versions,
  and the original apply record independently. The integration test proves
  byte-stable replay and proves the original apply body/hash do not change.
- The final independent rereview found no remaining P0-P2 finding.

The post-review merge preserved both later server-issued action-coordinate
coverage and the reviewed replay/envelope behavior. Its focused Plan 12 Go gate
passed at the exact merge candidate. The same independent Luna-max reviewer
then inspected only the two merge-conflict resolutions and returned
`APPROVE_MERGE_RESOLUTION`.

## Verification

All builds and tests ran on `zapna-v2-029-test` through the cloud-worker
wrapper. The PostgreSQL authority fixture was a disposable container labeled
`zapna.test-only=true`; its restrictive migrator HBA boundary remained active.

- Confirmed committed-repair integration test: exit `0`, package passed in
  `4.072s`; artifact
  `/var/tmp/v2-050-plan12-final-12644448/confirmed-repair.log`, SHA-256
  `4c38e28bdbaf7e1d47ecd750079e6b316421e88e99328a35e62e2f3b8efa386d`.
- Exact Plan 12 focused Go gate at the reviewed implementation candidate:
  exit `0`; all eight packages passed; artifact
  `/var/tmp/v2-050-plan12-final-12644448/focused-go.log`, SHA-256
  `841c250be95d3258d30b54ebbbd823092aa0ea0e6cf805156289c9f197ca56e5`.
- `api:check-drift --spec V2-050`: exit `0`, 9 passed, 0 failed; artifact
  `/var/tmp/v2-050-plan12-final-12644448/api-check-drift.json`, SHA-256
  `a39b3d4fd35f48563ad281b0e9153d2417ba578d6faefe03556134637f8136d8`.
- `api:compat --spec V2-050`: exit `0`, 2 passed, 0 failed; artifact
  `/var/tmp/v2-050-plan12-final-12644448/api-compat.json`, SHA-256
  `130fb068c733221d65f4d20347055a1f1e6e67f6ff4fe8651f526ac04df96e1a`.
- `storefront-api:usage --spec V2-050`: exit `0`, 1 passed, 0 failed;
  artifact
  `/var/tmp/v2-050-plan12-final-12644448/storefront-api-usage.json`, SHA-256
  `351fccb277eabd8c48156c143da1a856afa61e9632328cc839a7b3d2fcdf636b`.
- Exact Plan 12 focused Go gate at the merged candidate: exit `0`; all eight
  packages passed; artifact
  `/var/tmp/v2-050-plan12-merged-65de2e87/focused-go-retry.log`, SHA-256
  `40de4f1b5d82ae4dd060845d31c8a35fbf1aaeb7d61610547f14bebeecc88cb1`.
- `git diff --check`: exit `0`; implementation and evidence worktrees clean at
  their recorded checkpoints.

An earlier merged-candidate attempt used stale disposable-fixture credentials
and was rejected by PostgreSQL before exercising product behavior. The
test-only authority password was reset inside the labeled disposable
container, and the exact gate was rerun successfully. That infrastructure
attempt is not counted as product evidence.

`slice_scope_verdict: APPROVE_SLICE_SCOPE`

`production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`

The production-readiness block is limited to deferred V2-024 external
cutover/rollout evidence and does not block this bounded operator-import
runtime slice.
