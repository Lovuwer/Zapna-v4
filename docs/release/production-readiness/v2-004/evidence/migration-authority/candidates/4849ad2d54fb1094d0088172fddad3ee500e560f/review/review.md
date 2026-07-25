# V2-004 Plans 08-09 Independent Review

## Verdict

- Reviewed source candidate: `4849ad2d54fb1094d0088172fddad3ee500e560f`
- Reviewed implementation evidence: `017f3a6e46d657f5afd215981352ab11b18abbd0`
- Authority contract: `4ba7ab7`
- `slice_scope_verdict: APPROVE_SLICE_SCOPE`
- `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`

Four independent read-only GPT-5.6 review surfaces ran at `xhigh`: Terra
source/evidence authority, Luna PostgreSQL/security, Luna fixtures/runner/AST,
and Luna evidence/privacy/operations. No reviewer edited the repository.
No valid P0-P2 finding remains.

## Scope And Foundations

The review covers the accepted V2-004 amendment, owner acceptance, Plan 08/09,
the complete forward history through the immutable source candidate, and the
four candidate-addressed implementation artifacts. The old fixed
`migration-authority/implementation` and `migration-authority/review` chains
remain historical and superseded. Owner acceptance is satisfied for the
current accepted bytes.

The slice does not add a parallel foundation, product migration authority,
V2-068 implementation, or production approval. V2-004 owns the runtime,
PostgreSQL, RLS, migration, and evidence boundaries; downstream product
migrations retain their explicit consumer ownership.

## Findings First

All findings below were resolved or withdrawn by adjudication before this
final artifact. Their classifications identify the failure class; no open
P0-P2 remains.

- P1 `evidence_custody_atomicity`: evidence custody, 0700 handling, symlink
  rejection, lock discipline, and atomic writes were tightened and verified.
- P2 `ledger_metadata_parity`: Go/Node duration, version, and null-field
  parity was corrected and checked against the candidate ledger.
- P1 `fixture_layout`: candidate fixture layout and exact bounded ownership
  were restored.
- P2 `crash_stale_lock`: crash and stale-lock cleanup behavior was verified.
- P1 `top_level_promotion`: promotion is bound to the exact candidate and
  implementation-evidence commit.
- P1 `migration_prerequisite`: migration requires the database-authority
  prerequisite before promotion.
- P2 `concurrent_promotion`: concurrent promotion is serialized and fails
  closed on collision.
- P2 `windows_mode_special_bits`: Windows mode handling and exact special-bit
  checks were recorded without weakening the Unix custody invariant.
- P2 `runner_release_binding`: runner symlink protection and release binding
  were verified.
- Withdrawn after Terra adjudication: generic relation-ACL inventory scope
  expansion; admin cutover advisory-lock ordering.
- P3 `nonverbose_skip_counts`: non-verbose/foundation skip counts are
  `not_reported`; this is accepted nonblocking evidence debt, with a future
  runner change to persist structured counts. No second foundation run was
  performed.

An invalid pre-candidate diagnostic and validator-harness/setup failures were
excluded as non-source execution issues; they do not change the candidate
verdict.

## Independent Review

The Terra authority surface checked source ownership, accepted hashes,
forward history, candidate/evidence ancestry, and Plan 08/09 synchronization.
The PostgreSQL surface checked role flags, memberships, ACLs, default ACLs,
RLS, search path, temporary-schema behavior, cutover, rollback, and credential
boundaries. The fixtures surface checked the runner, AST allowlist, V2-012,
V2-029, and V2-071 bounded callers. The evidence surface checked privacy,
hashes, atomicity, failure classes, rollback, operations, and exact artifact
ownership. Each surface remained read-only and independent.

## Verification Evidence

The review verification ledger records the candidate/evidence bindings,
reviewer runs, exact artifact hashes, schema checks, privacy checks, and
history checks. `review/integration.json` is a byte-identical copy of the one
final foundation report from implementation evidence; reviewers did not run a
second foundation suite. Any focused reproduction would be recorded as a
review command and would stop with the worker terminated.

The implementation ledger reports one final foundation invocation with exit
`0`; its non-verbose child skip count is honestly marked `not_reported`, not
silently treated as zero.

## Deferred Gates

Production remains blocked by trusted staging and rollback proof, preserved
unrelated legacy-owner debt, and the future V2-068 consumer gate. These are
 outside the Plan 08/09 slice and are not silently approved here.
