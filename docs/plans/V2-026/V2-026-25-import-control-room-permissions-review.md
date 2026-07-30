# V2-026 Plan 25: Import Control Room Permissions Review

## Purpose

Independently prove that Plan 24 adds the minimum exact import-control-room
authorization surface without weakening V2-026 tenant scope, step-up, target
binding, or role separation.

## Independent review split

- `codex-auto-review` at `xhigh`: privilege escalation, tenant/outlet
  isolation, target-hash and expected-version binding, replay/expiry,
  provisioning negatives, test quality, and evidence.
- Terra at `xhigh`: V2-026 source authority, V2-013/V2-025/V2-035/V2-039
  boundaries, permission sufficiency/minimality, and protected-action
  classification.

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
affected focused gates, and repeat affected reviews until clear. Record P3
without blocking.

Final verdicts are `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`, plus Terra’s
independent `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY` for the
declared permission slice.
