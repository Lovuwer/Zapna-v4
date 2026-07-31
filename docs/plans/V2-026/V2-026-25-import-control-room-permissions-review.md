# V2-026 Plan 25: Import Control Room Permissions Review

## Purpose

Independently prove that Plan 24 adds the minimum exact import-control-room
authorization surface without weakening V2-026 tenant scope, step-up, target
binding, or role separation.

## Required independent review

Every fresh or repeated queue review uses one independent `gpt-5.6-luna`
reviewer at reasoning effort `max`. That reviewer is the sole reviewer and
adjudicator for privilege escalation, tenant/outlet isolation, target-hash and
expected-version binding, replay/expiry, provisioning negatives, test quality,
evidence, V2-026 source authority, V2-013/V2-025/V2-035/V2-039 boundaries,
permission sufficiency/minimality, and protected-action classification. The
Plan 24 implementation owner cannot perform or adjudicate this review.

Earlier review packets remain historical evidence only. They do not satisfy,
replace, approve, or adjudicate a fresh/repeated queue review.

## Mandatory checks

- Exact capability strings are declared once in V2-026.
- Owner/operator grants match Plan 24; operator is denied profile
  activate/revoke and picker/rider receive none.
- Read capability grants no mutation.
- Commercial activation is granted only to the accepted owner/operator
  assignments.
- All six exact protected actions—profile activation/revoke, approval, apply,
  repair, and commercial activation—use the existing
  protected route/action registry and shared proof validation.
- Capability possession never bypasses tenant/outlet/object predicates.
- No product persistence, route, OpenAPI, generated client, or UI is added.
- All Plan 24 focused verification ran through `zapna-cloud-worker`.

Reproduce each proposed P0-P2 before repair. Repair confirmed P0-P2, rerun
affected focused gates, and repeat the independent Luna-max review until clear.
Record P3 without blocking.

The reviewer returns exactly `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`.
Conditional approval equals `BLOCK_SLICE_SCOPE`. This slice review does not
self-approve production readiness; the inherited verdict remains
`BLOCK_NOT_PRODUCTION_READY`.
