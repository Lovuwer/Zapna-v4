# V2-004 Dedicated Migration Authority Independent Review Plan

> **For agentic reviewers:** REQUIRED SUB-SKILL: Use `ponytail:ponytail` full, `code-review`, `golang-database`, `golang-concurrency`, `golang-security`, `golang-testing`, `zapna-with-tenant`, `review-failure-invariants`, and `verification-before-completion`. This plan is read-only; use the independent GPT-5.6 Terra/Luna surfaces below at `xhigh`.

**Goal:** Independently prove Plan 08's owner/migrator/runtime split upgrades both fresh and existing databases without leaking bypass, ownership, credentials, ACLs, tenant data, or unsafe security-definer execution.

**Architecture:** Review the accepted V2-004 spec amendment and exact Plan 08 diff, then reproduce pre-cutover, cutover, Goose role switching, bounded global work, hostile role/session paths, and runtime continuity on a dedicated PostgreSQL 16.8 cluster. Return a slice verdict only.

**Tech Stack:** PostgreSQL 16.8 role-membership options, Go 1.26.4, Goose v3, pgx v5, Node Testcontainers, Docker Compose, catalog/ACL evidence.

---

## Required Review Surface

- `docs/specs/V2-004-dedicated-migration-authority-amendment.md` at current accepted SHA-256 `A66FB21D1EF3D857E9443016DF9895F11F98C36AF2683A3EC7EFD264EC0314AA`; `docs/specs/V2-004-dedicated-migration-authority-acceptance.json` with exactly six accepted `project_owner` hash entries and its coordinator-authorized sole-owner deviation; the unchanged base spec at SHA-256 `9B30B9E1B21E1E9CC89BD330970D891BAAC683A4C033105DB3BC9EE1C1DB36D6`; Plans 00/01/06/07/08/09; and the foundation/model guides. The five prior acceptances for `5B8E281E8B5E30D1C14392CB3AD3897C2D411D95ADBC46BCAFD37AA74C52E3BE`, `76813DE345A787E6637AA928B41AECD1D5EFB933ED5E09C38B2DBF564DACEE70`, `8B1450AC66648AA3E33A2C53907417C88A060433347E00409A0CB069600DCBE2`, `863AC1115CE1E1E2B376CE85CE58DDE219AFD4200267E74BB50F334302C64B96`, and `591083F8FF344A9133B18D6C2E04177A7ACA4FB7641E48211A5FFB3D181EC325` remain historical and valid only for those bytes. Do not restore or demand separate Commerce Platform, Security, or SRE acceptances. A missing/malformed entry, duplicate decision, conditional decision, current hash mismatch, acceptance-path mismatch, or acceptance count other than six blocks review.
- `docs/release/production-readiness/v2-004/evidence/migration-authority/supersession/56768a6d9f083856ebf7c8268f8af26c46a4cd1b.json`, with the eight fixed historical implementation/review artifacts byte-identical to their recorded hashes and treated only as invalidated history.
- Exact owner decisions: V2-029 Plan 11 commit `839ed91f099ffa81237d63fbb729a995b6b0d2cc`; V2-071 Plans 03–04 source `1c5df2f2e2c15e985be4b636f7f5d5365fe67fb0` and decision `9bc9d99733186b78646ba84d9faad1e5d49f2523`; V2-012 Plan 01 repair/ownership `5027a1722e384c5857fabd835956e14a250b617d`; and V2-004 Plan 11 authority repair `f1210f72187086696440653ac548f049973fbd6b`.
- `databasemigrate`, `core-migrate`, `core-db-authority`, Testcontainers runner, role/init/compose/runbook files, and complete reviewed-base-to-head diff.
- Real V2-024 `stock_snapshot`, `outlet`, `listing`, `goose_db_version`, V2-033 role prerequisites/security-definer functions, and V2-068 Plan 03 as read-only consumer evidence.

## Owned Artifacts And Commit Order

- Plan 15 first creates immutable `NEW_SOURCE_CANDIDATE`, then runs all final verification from its clean detached worker checkout and creates `NEW_IMPLEMENTATION_EVIDENCE` containing only `docs/release/production-readiness/v2-004/evidence/migration-authority/candidates/<NEW_SOURCE_CANDIDATE>/implementation/{authority.json,migration.json,integration.json,verification-commands.json}`. Reject any non-evidence path changed by that commit or any artifact whose embedded candidate differs from `NEW_SOURCE_CANDIDATE`.
- The independent Plan 09 reviewers create and commit only `docs/release/production-readiness/v2-004/evidence/migration-authority/candidates/<NEW_SOURCE_CANDIDATE>/review/{review.md,finding-resolution.json,verification-commands.json,integration.json}`. Review `verification-commands.json` binds both `NEW_SOURCE_CANDIDATE` and `NEW_IMPLEMENTATION_EVIDENCE`, hashes all four implementation artifacts and the other three review artifacts, and excludes its own self-hash. Exact-schema validation rejects unknown fields. All artifacts exclude credentials, URLs, database/tenant identifiers, row/SQL/provider payloads, salts, and per-tenant counts.
- Reviewers reuse the fresh final ledger and do not rerun `--suite foundation` for confidence. Review `integration.json` is a byte-identical copy of implementation `integration.json`, retaining its candidate-only schema; it is not edited to add a second binding. A suspected material finding may be reproduced only with the smallest focused worker command. A valid source P0–P2 invalidates the candidate, implementation evidence, and review artifacts; batch repairs, repeat pre-candidate review, create a replacement candidate, and generate its evidence once.

- The implementation ledger contains exactly Plan 08's nine required scopes:
  (1) the ten-test `internal/databasemigrate` PostgreSQL authority/default-ACL
  selector; (2) the two Goose-entrypoint/bounded-fixture contract tests;
  (3) the six V2-012 store-payment tests; (4) the V2-029 upload preflight
  test; (5) the three V2-071 fulfilment tests; (6) the migration-authority
  runner unit test; (7) `repo:spec`; (8) `repo:docs`; and (9) exactly one
  foundation runner invocation writing the candidate-addressed
  `integration.json`. Every scope must record its literal command, opaque cwd,
  duration, exit, and pass/fail/skip summary. Package, lockfile, input, reused
  ledger, and artifact hashes must be exact. A focused synthetic ledger may be
  reused only when every bound input plus package and lockfile hash is
  byte-identical; otherwise the exact focused synthetic test runs once and is
  recorded separately. A stale five-scope ledger, duplicate foundation run,
  placeholder path, worker identity, or unbound reused ledger blocks review.
- Review the replacement candidate produced after this Plan 09 synchronization,
  not superseded candidate `48d8255f91ce924d8a7641b9b27a5552eda9b1ed`
  or its evidence commit `8389c16969fc64b0e63e3a7c9d889aad7256ef34`, and not
  infrastructure-interrupted candidate
  `410cfb83f9c99c8c37c5ea07231c02199bcaa069`, whose sole foundation
  invocation was terminated with its worker before producing a status or
  artifact.
  The replacement source commit must precede one evidence-only commit containing
  exactly the four candidate-addressed implementation artifacts; no source,
  plan, test, or config byte may change between those commits.

## Review Tasks

- [ ] Prove exact role flags and PostgreSQL 16 membership options: owner is NOLOGIN/NOBYPASS; migrator is LOGIN/BYPASS/NOINHERIT and has only SET-not-INHERIT owner membership; application is INHERIT/NOBYPASS and inherits only runtime with SET false; all V2-033 groups exist; nobody can assume migrator and runtime cannot assume owner. Prove deployment authentication admits the migrator only to the target database and denies a sibling that retains `PUBLIC CONNECT`; target database ACLs alone are insufficient.
- [ ] Mutate `session_user`, `current_user`, startup role, every flag, role/database setting, inbound/outbound membership edge/option, owner, ACL, and security-definer owner. Each must fail before advisory lock or Goose and emit no secret/provider text.
- [ ] Mutate startup/search-path options and temporary schemas. Prove the runner uses one connection, `pg_catalog`-qualified preflight, and exact `pg_catalog, public, pg_temp` with `pg_temp` explicit and last for owner-role Goose. On the same physical connection, create colliding temporary/public names and prove unqualified resolution stays in `public`; no object may resolve/create outside `public`.
- [ ] Inventory every non-system schema and every relation owner before/after. Prove `public` is the only creation namespace, every pre-existing non-public schema preserves its exact owner/ACL inventory and grants no direct or effective application/runtime/migrator/owner/`PUBLIC` authority, and additive schemas or relations outside `public` fail.
- [ ] Inventory every distinct `pg_catalog.pg_default_acl` row, including `<global>` and empty rows, plus grantor/grantee/privilege/grantability and effective owner defaults. Prove cutover accepts only exact legacy-absent or exact already-safe owner defaults, rejects partial/altered/non-owner/migrator/runtime authority before mutation, installs only the reviewed owner-global function/type defaults, preserves unrelated rows byte-semantically, and rejects any Goose default-ACL change.
- [ ] Start with hostile non-default transaction isolation. Prove the runner establishes and verifies `READ COMMITTED` before Goose and inside the bounded block, a non-`READ COMMITTED` block fails before grants/source access, and a publisher that commits while migration waits is present in the post-lock source and target key sets.
- [ ] Starting from an actual application-owned database at exactly `202607190050`, prove cutover refuses active sessions/version/owner/ACL/function-inventory drift; adopts only the exact database/schema/Goose/stock/upload inventory plus the separately validated two-table registry-adoption phase; installs exact stock/upload/registry/runtime and Goose/readiness ACLs; preserves every row, every legacy function owner/body/config/security/ACL, and unrelated relation owner/ACL; and is idempotent.
- [ ] Enumerate every function and every `pg_proc.prosecdef=true` function before/after. Existing owners are unchanged and NOBYPASS, no bypass role owns one, and hostile/live V2-033 calls preserve tenant/RLS behavior and relation access. Prove every new object/function created after cutover is owner-owned, not migrator-owned.
- [ ] Re-run V2-024 publish/read through real runtime paths for tenant A and B after cutover. Runtime has exact `stock_snapshot SELECT,INSERT,UPDATE`; `PUBLIC` has no `public` schema privilege; runtime and migrator have `USAGE` only; no non-owner has schema `CREATE`; missing/cross-tenant context fails; and FORCE RLS/owner/policies remain correct.
- [ ] Confirm unrelated pre-cutover relation ownership is unchanged, introduces no new privilege, and is explicitly carried as V2-004 production-readiness debt rather than silently approved. Reject any claim that Plan 08 is a full legacy-owner conversion or V2-004 production approval.
- [ ] Reproduce clean and upgraded deployments. The Testcontainers runner must create a unique dedicated cluster, exact role names, loopback-only exposure, safe teardown, and no shared DSN/database mutation.
- [ ] Inspect every shared full-migration test path. `integrationdb` and V2-033 helpers must allocate a dedicated public-schema database and call `databasemigrate`; no temp-schema/direct-Goose or NOBYPASS fixture DSN may masquerade as production migration evidence. Prove the V2-012 fixture contains exactly the 38 accepted baseline migrations plus only `202607200012_v2_012_store_payments.sql`, uses literal head 39, and restores `TestPostgresRLSAndConcurrentLogicalAttempt`, `TestPostgresConfigRotationStoreScopeAndAttemptCAS`, `TestPostgresReconciliationLeaseRecovery`, `TestPostgresFactOutcomeIdentityAndLeaseFencing`, and `TestPostgresDownRefusesDurableEvidence`, plus `TestV2012ExactHeadFixtureRejectsRuntimeSetRoleReachability`, with zero skips.
- [ ] Prove V2-029 credential preflight is exactly the owner-adopted path/value-distinctness behavior and V2-071 is the owner-reviewed bounded 39-entry disposable-database fixture. The AST gate may admit only the exact literal V2-012/V2-071 callers and the accepted V2-029 exact-head rollback/reapply fixtures; variables, sibling callers, V2-068, future migrations, full-head discovery, and broader rollback remain rejected.
- [ ] Run the foundation-owned `TestBoundedGlobalMigrationAuthorityCompatibility` synthetic fixture only. Confirm Plan 08/09 acceptance neither reads nor applies V2-068, V2-012, V2-071, or other product-owned migration bytes; those migrations retain explicit later-owner consumer gates.
- [ ] Reproduce the synthetic owner→temporary-migrator→owner role sequence inside one transaction. Prove direct schema `USAGE` is the migrator's only permanent schema privilege, only temporary exact table ACLs exist during the global block, they are absent at commit, and any role/coverage failure rolls back ACL/DDL/data.
- [ ] Reproduce synthetic two-tenant fill, no-context/cross-tenant denial, source fencing, rollback/retry, concurrent runner serialization, and target-only connection authentication. Product-specific trigger, preservation/repair, and Goose-version behavior remains for the downstream V2-068 consumer review.
- [ ] Inspect cutover/migration JSON evidence schema, atomic write, safe endpoint hash, timestamps/versions/exit/error class, and required review artifact paths. Reject URLs, secrets, tenant IDs, row payloads, SQL/provider text, and per-tenant counts.
- [ ] Review the fresh Plan 15 affected-command ledger and the one final `--suite foundation` report, verify every command/exit/duration/pass/fail/skip summary and artifact hash, and return P0-P3 findings with path/line/proof/failure class/invariant. Do not rerun broad/foundation tests merely for confidence and do not require `--suite orderroot`, `--suite all`, V2-068, repository-wide, all-package Go, race, or unrelated product tests.

The final review is split across four independent read-only GPT-5.6 surfaces at
`xhigh`: Terra owns complete source/evidence authority and the final readiness
decision; Luna owns PostgreSQL/security; Luna owns fixtures/runner/AST/tests;
and Luna owns evidence privacy/hashes/rollback/operations/Plan 08–09
compliance. An independent GPT-5.6 Sol performing a Luna forensic role remains
valid input and is not repeated merely to change its label.

Allowed slice verdicts are `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`; production remains `BLOCK_NOT_PRODUCTION_READY`. Conditional approval blocks.

## Acceptance

No valid P0-P2 remains; the reviewed implementation matches the current
hash-specific sole-project-owner acceptance and supersession record; all nine
required affected scopes, runner contract, spec/docs gates, candidate/hash/schema
validators, and the one final foundation run exit `0`; existing/fresh cutover,
complete schema/relation/default-ACL inventory, exact
`pg_catalog, public, pg_temp`, identities/memberships/ACLs, security-definer
ownership, hostile SET ROLE/temp/isolation, restored V2-012 coverage,
publisher-first snapshot visibility, two-tenant forced-RLS work, one-shot
credential custody, rollback/retry, concurrent paths, evidence privacy,
candidate/evidence binding, and runtime publish/read continuity are proven.
The final scoped decision may be `APPROVE_SLICE_SCOPE`; production remains
`BLOCK_NOT_PRODUCTION_READY` because trusted staging/rollback is inherited and
V2-068 is a future full-spec gate.
