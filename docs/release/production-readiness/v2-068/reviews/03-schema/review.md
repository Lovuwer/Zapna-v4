# V2-068 Plan 04 Schema And RLS Review

Reviewer: `codex-gpt-5.6-luna-plan04`

Model: `gpt-5.6-luna`

Reasoning effort: `xhigh`

Reviewed base: `15e33b4321967fbe6fdea837838eccd62b64bf03`

Reviewed head: `771eb4ab9a5ce3db987bdda275a824b6c62693bb`

Reviewed at: `2026-07-21T19:59:48Z`

## Verdict

`slice_scope_verdict: APPROVE_SLICE_SCOPE`

`production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`

The independent Luna review found no current P0-P2 `slice_owned` or `inherited_global` finding. This approval covers only Plan 03's order-root migration, applied catalog behavior, forced RLS, exact runtime ACLs, commercial serialization primitive, and owned integration tests. It does not approve the complete V2-068 implementation or production readiness.

## Scope reviewed

- Active V2-068 specification, repository and foundation guidance, Plan 03, Plan 04, and the complete base-to-head diff.
- Tenant/customer/store/outlet composite keys, uniqueness, immutable history and snapshots, lifecycle fact round-trip, state-machine constraints, paise and whole-pack checks, required indexes, and the non-destructive down path.
- Forced tenant RLS, security-invoker projection, closed-cart mutation enforcement under hostile `search_path`, exact table/view/function privileges, and absence of sequence privileges.
- Tenant- and runtime-role-bound commercial advisory locking, including denial before lock acquisition for missing or mismatched tenant context and unprivileged callers.
- Cross-order exact-once source-fact contention with a barrier-controlled race, one committed winner, `order_applied_fact_pkey` loser, and no unrelated timeline or line mutation.
- Goose statement delimiters and generated outbox payload-hash integrity.

## Historical finding-resolution ledger

1. `goose_statement_delimiting` (P1): Goose split PL/pgSQL function bodies and PostgreSQL returned SQLSTATE `42601`. Commit `316854a` added paired statement annotations and the contract count; the exact migration and live apply tests pass.
2. `generated_outbox_hash_ordering` (P1): a generated payload hash was checked before PostgreSQL generated it. Commit `fa60e7a` moved integrity enforcement to the generated-column-safe shape and added live regression coverage.
3. `rollback_refusal` (P2): the destructive down behavior was not executable evidence. Plan 03 now uses the annotated refusal function and `TestSchemaIntegrationDownRefusesDestructiveRollback` proves the migration cannot erase live order data.
4. `closed_cart_search_path_shadow` (P1): an attacker-controlled temporary `customer_cart` could shadow the real parent lookup. Commits `d8a17e1` and `771eb4a` pin `pg_catalog, public`, qualify `public.customer_cart`, and prove update/delete denial with a hostile temporary table.
5. `commercial_lock_authorization` (P2): the lock helper was callable through default PUBLIC execute privilege without exact tenant-context or runtime-role binding. Commits `d8a17e1` and `771eb4a` make it security-invoker, pin its search path, validate `app.tenant_id`, require membership in `zapna_core_runtime`, revoke defaults, grant only the runtime role, and prove denied calls acquire no advisory lock.
6. `production_acl_fidelity` (P2): integration setup used blanket grants that could hide production privilege failures. Commits `d8a17e1` and `771eb4a` install and inspect the exact Plan 03 table/view/function privilege matrix, prohibit blanket grants and sequence privileges, and use only runtime-role membership for integration access.
7. `cross_order_source_fact_race` (P2): the original test covered same-order duplication but not concurrent cross-order ownership of the same producer/source-fact identity. Commit `771eb4a` adds a barrier-controlled two-order race and asserts exactly one applied-fact row plus zero unrelated child changes.
8. `global_db_gate_candidate_binding` (P2, inherited): `db:migration:check --spec V2-068` currently ignores the selector and reports repository-wide checks. The bounded architecture adjudication assigned the dedicated V2-068 candidate verifier to Plan 15. Plan 03 and this review record the command only as an inherited regression gate; it is not evidence for migration `202607200068` and creates no Plan 15/16/17 circular dependency.

## Verification

The authoritative Plan 03 commands ran on cached worker `zapna-v2-029-test` against the four files whose SHA-256 values exactly matched reviewed commit `771eb4a`. The focused security and concurrency reproductions, exact live selector, package tests, vet, specification gate, formatting, and whitespace/marker scans passed. The final inherited global regression command completed with 89 passed, 0 failed in 345.278 seconds; its check count is not V2-068 evidence.

A Luna-requested optional second DB-required focused rerun encountered a transient SSH/IAP connection failure before command execution. Luna did not treat a preceding environment-free skipped run as evidence and based approval on the exact-content green ledger, hash match, catalog evidence, and source review. The failure did not invalidate the completed authoritative run and is recorded here rather than hidden.

The fresh collision scan covered 26 registered worktrees and 31 local/remote refs. It found exactly one `202607200068*.sql` file, owned by this worktree at `services/core/migrations/202607200068_v2_068_order_root.sql`.

## Remaining production blockers

Cart/quote behavior, stock rebase and commitments, atomic admission and refund integration, HTTP/shared contracts, runtime jobs and observability, candidate-refresh reviews, staging/provider evidence, rollback drills, and the final production-readiness packet remain owned by later plans. The reviewed slice is approved; V2-068 remains not production-ready.
