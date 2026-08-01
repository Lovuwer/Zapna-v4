# V2-025 Plan 13 Decision Coordinate Resolver Review

Reviewed source: `6cc5c13fbec21687fbc234ddfa9d4e745d8ab372`

Integrated source: `4baf0850427bafefca1cf365f3dc45997856bca3`

Reviewer: `/root/v2025_decision_resolver_final_review`,
`gpt-5.6-luna`, reasoning effort `max`, read-only.

## Findings and proof

- No confirmed P0-P2 findings remain.
- One non-blocking P3 records the minimal test-only ownership expansion in
  `services/core/internal/db/v2_025_catalog_import_schema_test.go`: it updates
  a stale `ON CONFLICT` assertion and changes no production, route, migration,
  or persistence behavior.
- Resolver-bound fingerprints hash `decision_id` before
  `reopen_revoked_approval`, candidate, and observation fields. The legacy
  pair-only ordering is unchanged, and exact-vector tests cover both paths.
- Resolution is read-only and tenant/store/outlet scoped, conceals missing and
  cross-scope objects identically, and validates cardinality, UUIDs, and parse
  coherence.
- The public decision coordinate is locked and rechecked after the import-run
  lock and before mutation, including the revoked-approval reopen path.

## Verification evidence

- Focused fingerprint regression: 1 selected, 1 passed, 0 failed, 0 skipped;
  `/tmp/v2025-decision-resolver-fingerprint-repair.jsonl`.
- Exact resolver selector: 34 selected, 34 passed, 0 failed, 0 skipped;
  `/tmp/v2025-decision-resolver-unit-repair.jsonl`.
- Real PostgreSQL integration: 14 selected, 14 passed, 0 failed, 0 skipped.
- `go vet ./internal/catalogimport`: exit `0`.
- SQLC output was byte-stable at
  `dc78c331033bd55c899b3945c4314c276626270b47719074882eafaecfb6af08`.
- `git diff --check 3b7a204f..6cc5c13f`: exit `0`; implementation worktree
  clean.

`slice_scope_verdict: APPROVE_SLICE_SCOPE`

`production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`

Production readiness remains blocked only on downstream shared HTTP/runtime
integration and later milestone/release evidence, not on this bounded slice.
