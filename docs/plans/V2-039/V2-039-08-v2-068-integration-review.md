# V2-039 Plan 08: V2-068 Handoff Review

## Purpose

Independently verify that the reconciled V2-068 plan consumes V2-039 without
duplicating its persistence or lock ownership. This is a handoff review, not a
second implementation checkpoint.

## Independent review split

Run these read-only reviews against the reconciled V2-068 quote and admission
checkpoints:

- Luna `xhigh`: lock order, concurrent activation/quote/admission, stale
  version, idempotent replay, partial-write rollback, deadlines, and cleanup.
- Terra `xhigh`: specification authority, applied-state reconciliation,
  table/query/lock ownership, transaction reader use, and phase-program order.

## Mandatory evidence

- An applied-state audit covers the complete stale V2-068 migration history,
  especially `202607200068_v2_068_order_root.sql`, with an environment
  disposition and forward-only repair for any retained applied bytes.
- V2-039 is the only table, query, activation-persistence, and lock owner.
- V2-068 owns calculations, quote/admission orchestration, and version
  snapshots, without direct commercial table access.
- Consumer tests seed revisions only through the integration-tagged
  V2-039-owned `commercialconfigtest.SeedRevision`; no V2-068 commercial SQL or
  second seeder exists.
- An accepted source-hashed V2-068 contract owns the complete global lock
  order; quote and admission call the same V2-039 `LockScope` exactly once at
  its accepted position before the same transaction-bound read.
- Quote snapshots exactly one version; admission creates no order or children
  after a version mismatch.
- Pickup, threshold equality, minimum equality, underflow/overflow, replay,
  and rollback cases are explicit.
- Accepted V2-004 safe-restart/prepared-commit/digest behavior proves atomic
  success, no durable success after rollback, and safe ambiguous replay.
- Quote persistence and responses prove the absence of promotion/coupon
  adjustments, fields, redemptions, and execution paths.
- Concurrency tests use two real connections, barriers, bounded contexts, and
  cleanup rather than sleeps.
- No HTTP, generated contract, V2-048, runtime wiring, or promotion scope was
  added.
- Exact accepted-source, review-head, authority-contract, and merge SHAs exist
  for the V2-068 reconciliation and V2-004 follow-up, and fresh
  `git merge-base --is-ancestor` checks pass before implementation and merge.

Focused reproductions, if required, use only the commands owned by the
reconciled V2-068 plan and run through `zapna-cloud-worker`.

## Verdict

Reviewers return the verdict required by the owning reconciled V2-068
checkpoint. Conditional approval is a block. Every reproduced P0-P2 finding
returns to that V2-068 owner for minimum repair, fresh affected gates, and
fresh independent review. Plan 08 itself changes no V2-068 or production file.
