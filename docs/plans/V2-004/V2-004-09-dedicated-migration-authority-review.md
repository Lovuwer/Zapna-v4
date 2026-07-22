# V2-004 Dedicated Migration Authority Independent Review Plan

> **For agentic reviewers:** REQUIRED SUB-SKILL: Use `ponytail:ponytail` full, `code-review`, `golang-database`, `golang-concurrency`, `golang-security`, `golang-testing`, `zapna-with-tenant`, `review-failure-invariants`, and `verification-before-completion`. This plan is read-only; use an independent GPT-5.6 Luna reviewer at `xhigh`.

**Goal:** Independently prove Plan 08's owner/migrator/runtime split upgrades both fresh and existing databases without leaking bypass, ownership, credentials, ACLs, tenant data, or unsafe security-definer execution.

**Architecture:** Review the accepted V2-004 spec amendment and exact Plan 08 diff, then reproduce pre-cutover, cutover, Goose role switching, bounded global work, hostile role/session paths, and runtime continuity on a dedicated PostgreSQL 16.8 cluster. Return a slice verdict only.

**Tech Stack:** PostgreSQL 16.8 role-membership options, Go 1.26.4, Goose v3, pgx v5, Node Testcontainers, Docker Compose, catalog/ACL evidence.

---

## Required Review Surface

- Explicitly owner-accepted `docs/specs/V2-004-dedicated-migration-authority-amendment.md` at SHA-256 `5B8E281E8B5E30D1C14392CB3AD3897C2D411D95ADBC46BCAFD37AA74C52E3BE`, the unchanged base spec at SHA-256 `9B30B9E1B21E1E9CC89BD330970D891BAAC683A4C033105DB3BC9EE1C1DB36D6`, Plans 00/01/06/07/08/09, foundation/model guides, and the external dependency router read-only. A missing acceptance record, unmerged amendment, or hash mismatch blocks review.
- `databasemigrate`, `core-migrate`, `core-db-authority`, Testcontainers runner, role/init/compose/runbook files, and complete reviewed-base-to-head diff.
- Real V2-024 `stock_snapshot`, `outlet`, `listing`, `goose_db_version`, V2-033 role prerequisites/security-definer functions, and V2-068 Plan 03 as read-only consumer evidence.

## Owned Artifacts And Commit Order

- Plan 08 first creates a source-only implementation commit, then runs all verification from a fresh detached worktree at that immutable `candidate_sha`, and creates a second evidence-only commit containing `docs/release/production-readiness/v2-004/evidence/migration-authority/implementation/{authority.json,migration.json,integration.json,verification-commands.json}`. Reject any non-evidence path changed by the second commit or any artifact whose embedded candidate does not equal the first commit.
- The independent Plan 09 reviewer creates and commits only `docs/release/production-readiness/v2-004/evidence/migration-authority/review/{review.md,finding-resolution.json,verification-commands.json,integration.json}` after reviewing that immutable implementation commit. `verification-commands.json` records exact command, exit, duration, engine/pnpm version, reviewed commit, root `package.json` and `pnpm-lock.yaml` SHA-256, and SHA-256 of every implementation/review artifact; the schemas reject unknown fields and the content excludes credentials, URLs, database/tenant identifiers, row/SQL/provider payloads, and salts.
- The reviewer reviews both Plan 08 commits, reruns `--suite foundation` from the source-only candidate with the report path set to the review-owned `integration.json`, and never overwrites Plan 08 evidence. Any repair creates a new source-only candidate plus evidence-only commit and invalidates all four review artifacts before a fresh independent pass.

## Review Tasks

- [ ] Prove exact role flags and PostgreSQL 16 membership options: owner is NOLOGIN/NOBYPASS; migrator is LOGIN/BYPASS/NOINHERIT and has only SET-not-INHERIT owner membership; application is INHERIT/NOBYPASS and inherits only runtime with SET false; all V2-033 groups exist; nobody can assume migrator and runtime cannot assume owner. Prove deployment authentication admits the migrator only to the target database and denies a sibling that retains `PUBLIC CONNECT`; target database ACLs alone are insufficient.
- [ ] Mutate `session_user`, `current_user`, startup role, every flag, role/database setting, inbound/outbound membership edge/option, owner, ACL, and security-definer owner. Each must fail before advisory lock or Goose and emit no secret/provider text.
- [ ] Mutate startup/search-path options and temp schemas. Prove the runner uses one connection, `pg_catalog`-qualified preflight, and exact `pg_catalog, public` for owner-role Goose; no object may resolve/create outside `public`.
- [ ] Start with hostile non-default transaction isolation. Prove the runner establishes and verifies `READ COMMITTED` before Goose and inside the bounded block, a non-`READ COMMITTED` block fails before grants/source access, and a publisher that commits while migration waits is present in the post-lock source and target key sets.
- [ ] Starting from an actual application-owned database at exactly `202607190050`, prove cutover refuses active sessions/version/owner/ACL/function-inventory drift; transfers only database/schema/Goose/stock ownership; installs exact stock/runtime and Goose/readiness ACLs; preserves every row, every legacy function owner/body/config/security/ACL, and unrelated relation owner/ACL; and is idempotent.
- [ ] Enumerate every function and every `pg_proc.prosecdef=true` function before/after. Existing owners are unchanged and NOBYPASS, no bypass role owns one, and hostile/live V2-033 calls preserve tenant/RLS behavior and relation access. Prove every new object/function created after cutover is owner-owned, not migrator-owned.
- [ ] Re-run V2-024 publish/read through real runtime paths for tenant A and B after cutover. Runtime has exact `stock_snapshot SELECT,INSERT,UPDATE`; `PUBLIC` has no `public` schema privilege; runtime and migrator have `USAGE` only; no non-owner has schema `CREATE`; missing/cross-tenant context fails; and FORCE RLS/owner/policies remain correct.
- [ ] Confirm unrelated pre-cutover relation ownership is unchanged, introduces no new privilege, and is explicitly carried as V2-004 production-readiness debt rather than silently approved. Reject any claim that Plan 08 is a full legacy-owner conversion or V2-004 production approval.
- [ ] Reproduce clean and upgraded deployments. The Testcontainers runner must create a unique dedicated cluster, exact role names, loopback-only exposure, safe teardown, and no shared DSN/database mutation.
- [ ] Inspect every shared full-migration test path. `integrationdb` and V2-033 helpers must allocate a dedicated public-schema database and call `databasemigrate`; no temp-schema/direct-Goose or NOBYPASS fixture DSN may masquerade as production migration evidence. Run all affected packages from Plan 08.
- [ ] Run the foundation-owned `TestBoundedGlobalMigrationAuthorityCompatibility` synthetic fixture only. Confirm Plan 08/09 acceptance neither reads nor applies V2-068, V2-012, V2-071, or other product-owned migration bytes; those migrations retain explicit later-owner consumer gates.
- [ ] Reproduce the synthetic owner→temporary-migrator→owner role sequence inside one transaction. Prove direct schema `USAGE` is the migrator's only permanent schema privilege, only temporary exact table ACLs exist during the global block, they are absent at commit, and any role/coverage failure rolls back ACL/DDL/data.
- [ ] Reproduce synthetic two-tenant fill, no-context/cross-tenant denial, source fencing, rollback/retry, concurrent runner serialization, and target-only connection authentication. Product-specific trigger, preservation/repair, and Goose-version behavior remains for the downstream V2-068 consumer review.
- [ ] Inspect cutover/migration JSON evidence schema, atomic write, safe endpoint hash, timestamps/versions/exit/error class, and required review artifact paths. Reject URLs, secrets, tenant IDs, row payloads, SQL/provider text, and per-tenant counts.
- [ ] Run every Plan 08 command fresh, including only `--suite foundation`, record exact command/exit/duration/artifact hashes, and return P0-P3 findings with path/line/proof/failure class/invariant. Do not require `--suite orderroot` or `--suite all` for Plan 08/09 acceptance.

Allowed slice verdicts are `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`; production remains `BLOCK_NOT_PRODUCTION_READY`. Conditional approval blocks.

## Acceptance

No valid P0-P2 remains; the reviewed implementation matches the explicitly owner-accepted amendment hash; every Plan 08 command exits `0`; existing/fresh cutover, exact identities/memberships/ACLs, security-definer ownership, hostile SET ROLE and isolation, publisher-first snapshot visibility, two-tenant forced-RLS work, one-shot credential custody, rollback/retry, concurrent paths, evidence privacy, and runtime publish/read continuity are proven. V2-068 remains blocked until this reviewed implementation is merged and its own accepted spec/Plan 04 prerequisites pass.
