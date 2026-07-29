# V2-004 Dedicated Schema And Data-Migration Authority Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` or `executing-plans`; apply `ponytail:ponytail` at `full` intensity, `test-driven-development`, `systematic-debugging`, `golang-database`, `golang-security`, `golang-testing`, `zapna-with-tenant`, `review-failure-invariants`, `verification-before-completion`, and `requesting-code-review`. Track every checkbox.

**Goal:** Add the smallest V2-004-owned deployment contract that can apply V2-068 DDL as a non-bypass object owner and perform its explicitly bounded all-tenant data step as a separate bypass login, without adding either authority to runtime.

**Architecture:** A `NOLOGIN NOBYPASSRLS` owner role owns the database, `public` schema, Goose metadata, the cut-over V2-024 stock source, and V2-068 objects. The one-shot `NOINHERIT BYPASSRLS` migrator may `SET ROLE` only to that owner, and cluster authentication permits that cluster-global bypass login to reach exactly the target database. `core-migrate` authenticates as the migrator, proves exact session/current identities and memberships, takes the advisory lock, switches to owner for Goose, and returns to migrator only inside V2-068's bounded global-data block. An admin-only cutover upgrades existing databases while runtime is stopped. This is not generic authority to alter every legacy relation: a later consumer must add a reviewed per-object cutover/ACL extension before touching another legacy-owned object.

**Tech Stack:** Go 1.26.4, PostgreSQL 16.8 role-membership options, Goose v3, pgx v5/`database/sql`, Node.js Testcontainers, Docker Compose evidence, PowerShell and repository gates.

---

## Source Authority And Blocking Prerequisite

- V2-004 owns Postgres, RLS, migrations, and the migration runner. Existing FR-005 forbids `BYPASSRLS` in request/admin pools but does not explicitly authorize a deployment principal.
- Source specs are `specs/V2-004-storefront-api-base-scaffold.md` at SHA-256 `9B30B9E1B21E1E9CC89BD330970D891BAAC683A4C033105DB3BC9EE1C1DB36D6` and `docs/specs/V2-004-dedicated-migration-authority-amendment.md` at current accepted SHA-256 `A66FB21D1EF3D857E9443016DF9895F11F98C36AF2683A3EC7EFD264EC0314AA`.
- `docs/specs/V2-004-dedicated-migration-authority-acceptance.json` is the authority record. Its coordinator-authorized sole-owner deviation replaces the obsolete three-organizational-owner gate with one hash-specific `project_owner` decision by Joel. It preserves accepted history for SHA-256 values `5B8E281E8B5E30D1C14392CB3AD3897C2D411D95ADBC46BCAFD37AA74C52E3BE`, `76813DE345A787E6637AA928B41AECD1D5EFB933ED5E09C38B2DBF564DACEE70`, and `8B1450AC66648AA3E33A2C53907417C88A060433347E00409A0CB069600DCBE2`; the current bounded V2-033 adoption decision is bound to the amended hash above. No agent may restore or fabricate separate Commerce Platform, Security, or SRE identities.
- A changed amendment hash requires plan synchronization and a fresh hash-specific project-owner decision. This plan does not create foundation authority by itself.
- Current code has no migrator role, tenant registry, signed complete tenant manifest, or maintenance function. `core-migrate` uses the runtime URL and performs no role preflight.
- The original V2-029 adapter created the application login as database/object owner and `NOBYPASSRLS`. The accepted cutover now adopts the exact named V2-024, V2-029, V2-050, and closed V2-033 inventories below while leaving unrelated legacy objects untouched.
- V2-068 proves the consumer gap: tenant-scoped fixture seed can commit, but a later Goose transaction without tenant context sees zero source rows.

## Exact Owned Files

- Modify `services/core/internal/databasemigrate/migrate.go`
- Create `services/core/internal/databasemigrate/migrate_test.go`
- Create `services/core/internal/databasemigrate/migrate_integration_test.go`
- Create `services/core/internal/databasemigrate/authority.go`
- Create `services/core/internal/databasemigrate/authority_test.go`
- Create `services/core/internal/databasemigrate/authority_integration_test.go`
- Modify `services/core/internal/testsupport/integrationdb/postgres.go` and create `postgres_test.go`
- Modify `services/core/cmd/core-migrate/main.go` and `main_test.go`
- Create `services/core/cmd/core-db-authority/main.go` and `main_test.go`
- Modify `services/core/internal/db/v2_033_privilege_test_helpers_test.go`, `rls_integration_test.go`, and `v2_033_privileges_integration_test.go`
- Modify `services/core/internal/importparser/enqueue_postgres_integration_test.go`
- Modify `services/core/cmd/core/parse_run_runtime_integration_test.go`
- Modify `services/core/cmd/core/upload_public_postgres_integration_test.go`
- Modify `services/core/internal/jobs/upload_process_postgres_integration_test.go`
- Modify `services/core/internal/uploads/postgres_integration_test.go`
- Modify `services/core/internal/idempotency/postgres_store_integration_test.go`
- Modify `services/core/cmd/core/main_test.go`
- Modify `services/core/internal/webhooks/receipt_store_postgres_integration_test.go`
- Modify `services/core/internal/apiversioning/registry_store_integration_test.go`
- Modify `services/core/internal/catalog/postgres_store_integration_test.go`
- Modify `services/core/internal/authstepup/store_integration_test.go`
- Modify `services/core/internal/authstepup/security_event_integration_test.go`
- Modify `services/core/internal/sourcetruth/store_integration_test.go`
- Modify `services/core/internal/jobs/jobs_test.go`
- Modify `services/core/internal/fulfilmentwindows/store_integration_test.go`
- Modify `services/core/internal/storepayments/store_postgres_test.go`
- Create `scripts/v2-004/migration-authority-integration.mjs` and `migration-authority-integration.test.mjs`
- Modify `infra/v2-029-upload-evidence/core.Dockerfile`, `compose.yaml`, `compose.test.yaml`, `postgres/init/01-create-test-role.sh`, `run-core-migrate.sh`, and `lib/core-runtime-environment.lib`
- Modify `scripts/v2-029/upload-rc-contract.ts` and `upload-rc-stack.test.mjs`
- Modify `scripts/v2-029/upload-rc-synthetic-contract.ts`, `upload-rc-synthetic.ts`, and `upload-rc-synthetic.test.mjs`
- Modify `scripts/v2-029/upload-rc-preflight.ts` and `upload-rc-preflight.test.mjs`
- Modify `ops/runbooks/storefront-api-base.md`
- Create candidate-addressed replacement implementation evidence at `docs/release/production-readiness/v2-004/evidence/migration-authority/candidates/<NEW_SOURCE_CANDIDATE>/implementation/{authority.json,migration.json,integration.json,verification-commands.json}`. The fixed `migration-authority/implementation` directory is byte-immutable, invalidated historical evidence only.

The following table is the complete authorization for paths that cross the
V2-004 implementation boundary. No unlisted path gains transitive
authorization.

| Path | Decision | Owning spec/plan | Decision commit/reference | Authorized invariant | Forbidden widening |
| --- | --- | --- | --- | --- | --- |
| `scripts/v2-029/upload-rc-synthetic-contract.ts` | Retain prior narrow coordinator authorization | V2-004 transitive fixture input | source `03f50e5f92a50f7474e97625bec91c6963b665c2`; retention decision `a507270071695e55d5a95200d35f02c1e519c106` | Generate and validate only migration-authority synthetic fields | No V2-029 runtime, provider, Compose, or production behavior |
| `scripts/v2-029/upload-rc-synthetic.ts` | Retain prior narrow coordinator authorization | V2-004 transitive fixture input | source `03f50e5f92a50f7474e97625bec91c6963b665c2`; retention decision `a507270071695e55d5a95200d35f02c1e519c106` | Generate only the distinct migrator password, candidate SHA, release ID, and evidence-hash salt fixture values | No credential fallback, persistence, logging, or V2-029 behavior |
| `scripts/v2-029/upload-rc-synthetic.test.mjs` | Narrow fixture-validation authorization | V2-029 test ownership under the forward-remediation decision | source `03f50e5f92a50f7474e97625bec91c6963b665c2`; decision `a507270071695e55d5a95200d35f02c1e519c106` | Test only the exact synthetic migration-authority fields and separation rules | No production acceptance, provider behavior, or broader synthetic-stack ownership |
| `services/core/internal/db/v2_033_privileges_integration_test.go` | Narrow fixture-pool substitution authorization | V2-033 test ownership under the forward-remediation decision | source `4cda549faa06292a94c3d62330bed0fb39bc1809`; decision `a507270071695e55d5a95200d35f02c1e519c106` | Replace only BYPASS fixture-pool access with the NOBYPASS baseline fixture pool while preserving assertions | No production privilege, V2-033 behavior, schema, or migration change |
| `scripts/v2-029/upload-rc-preflight.ts` | Adopted and reviewed | V2-029 Plan 11 | owner decision `839ed91f099ffa81237d63fbb729a995b6b0d2cc`; source `4cda549faa06292a94c3d62330bed0fb39bc1809` | Reject canonical-path or credential-value reuse across admin, runtime, and migrator inputs before Compose | No fallback, preflight refactor, router, Compose-policy, or production-readiness widening |
| `scripts/v2-029/upload-rc-preflight.test.mjs` | Adopted and reviewed with source | V2-029 Plan 11 | owner decision `839ed91f099ffa81237d63fbb729a995b6b0d2cc`; source `4cda549faa06292a94c3d62330bed0fb39bc1809` | Prove same-path and same-value rejection before the Compose runner | No unrelated V2-029 gate or provider coverage |
| `services/core/internal/fulfilmentwindows/store_integration_test.go` | Repaired, adopted, and reviewed | V2-071 Plans 03–04 | source `1c5df2f2e2c15e985be4b636f7f5d5365fe67fb0`; owner/review decision `9bc9d99733186b78646ba84d9faad1e5d49f2523` | Private 39-entry baseline-plus-V2-071 disposable-database fixture with exact-head rollback and role-isolation proof | No full-head discovery, V2-012/V2-068 inclusion, shared database, schema-only isolation, or allocator widening |
| `services/core/internal/storepayments/store_postgres_test.go` | Former blanket skip rejected and superseded by exact-head repair | V2-012 Plan 01 | repair and ownership `5027a1722e384c5857fabd835956e14a250b617d` | Private 39-entry baseline-plus-V2-012 disposable-database fixture restoring five PostgreSQL tests plus hostile runtime-role reachability proof | No full-head discovery, V2-068/V2-071 inclusion, product behavior change, production migration authority, or shared allocator widening |

No product table/migration, tenant registry/manifest, generic maintenance function, route, worker, stock algorithm, or runtime pool is created. V2-068 alone owns the final source bytes of its still-unmerged reserved migration after this follow-up is accepted, implemented, reviewed, and merged.

## Exact Role, Membership, Ownership, And ACL Contract

| Principal | Attributes | Exact memberships | Scope |
| --- | --- | --- | --- |
| `zapna_core_owner` | `NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT` | none | Owns current database, `public`, `goose_db_version`, `stock_snapshot`, and V2-068 objects created after cutover; FORCE RLS applies to its security-definer functions. |
| `zapna_core_migrator` | `LOGIN NOSUPERUSER BYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT` | only `zapna_core_owner WITH ADMIN FALSE, INHERIT FALSE, SET TRUE` | Authenticated one-shot identity; direct target-database `CONNECT` and `public` `USAGE`, never object/function owner or runtime member, and authentication denied to every sibling database. |
| `zapna_core_runtime` | `NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT` | none | Existing exact runtime ACL group. |
| application login | `LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION INHERIT` | only `zapna_core_runtime WITH ADMIN FALSE, INHERIT TRUE, SET FALSE` | Long-running API/jobs; cannot `SET ROLE` to runtime, owner, or migrator. |
| `zapna_import_parser_raw_executor` / `zapna_import_parser_maintenance` | `NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT` | none here | Existing V2-033 precondition groups; created/reconciled without granting them to the application login. |
| unprivileged verification login | `LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT` | none | Negative tests only. |

No role may be a member of `zapna_core_migrator`; no principal other than the migrator may have membership in `zapna_core_owner`. Before mutation, the admin cutover rejects every unexpected membership edge and every role/database `SET` option. It may add a missing exact owner-to-migrator edge for an older accepted baseline, but never silently repairs privilege drift.

The creation namespace is `public` only. Preflight, cutover, and postflight
inventory every non-system schema, its exact owner and normalized non-owner ACL,
effective `USAGE`/`CREATE` for application, runtime, migrator, and
`zapna_core_owner`, and the schema owner's BYPASSRLS state. Every pre-existing
non-public schema must retain its exact inventory and confer no direct or
effective authority on those principals or `PUBLIC`. Additive schemas,
additive relations outside `public`, additive relations not owned by
`zapna_core_owner`, or preflight non-public authority fail closed before
mutation.

The same snapshots inventory every `pg_catalog.pg_default_acl` row, including
`defaclnamespace = 0` as `<global>`, and preserve distinct rows, possibly empty
entry lists, grantor, grantee, privilege, and grantability. Migrator- or
runtime-owned rows and every non-owner grant fail. Cutover accepts only the
exact legacy-absent owner pair or the exact already-safe owner pair, then
establishes owner-global function/type defaults without implicit `PUBLIC`
authority. Effective owner defaults for tables, sequences, functions,
types/domains, and schemas grant only the owner. Explicit per-object ACLs remain
mandatory; every unrelated row is preserved byte-semantically, and Goose may
not add, remove, or change a default-ACL row or entry.

The bounded existing-database cutover, in one admin transaction behind advisory lock `202607140029` and with zero other application/migration sessions, is exact:

- transfer current database, `public`, `goose_db_version`, its sequence,
  `stock_snapshot`, `upload_object`, and `upload_guard_policy` ownership to
  `zapna_core_owner` without changing rows;
- accept the exact later registry-adoption phase where only
  `api_namespace_registry` and `api_route_version` remain application-owned,
  then transfer those two tables without changing rows; reject a partial or
  otherwise mixed owner phase;
- accept only the amendment's exact V2-033-adoption and registry-readoption
  phase orderings, then transfer exactly `stock_import_parse_run`,
  `stock_import_staged_row`, `import_parser_guard_policy`, and the fourteen
  amendment-listed `public` regprocedure identities; reject prefix/name
  matches, future overloads, and a partial relation or function group;
- preserve the exact phase order `legacy`, `registry_adoption`,
  `v2_033_adoption`, `registry_readoption`, `complete`; require no owner
  dependency privilege through `v2_033_adoption`, then grant and require
  exactly non-grantable `SELECT` on `public.auth_actor_capability` to
  `zapna_core_owner` in `registry_readoption` and `complete`, solely for the
  closed security-definer
  `list_import_parser_raw_values_v1(uuid,uuid,uuid,uuid,uuid,text,text,integer,uuid,integer)`;
  require the dependency table to remain application-owned with RLS enabled
  and forced, and attest the complete normalized two-policy inventory
  (`auth_actor_capability_tenant_isolation` plus
  `auth_actor_capability_v2029_upload_lifecycle_select`) before cutover, after
  cutover, and in every migration snapshot; reject owner, RLS, policy count,
  policy mode/role/command, or predicate drift before mutation and prove a
  restored retry succeeds; grant
  no direct dependency privilege to runtime/application/migrator/raw/maintenance,
  and reject a missing, excess, or grantable owner dependency ACL;
- preserve the closed V2-033 inventory's forced RLS, policies, triggers,
  function bodies/security/configuration, exact function ACLs, exact relation
  ACLs, and the staged-row per-column matrix: runtime-only non-grantable
  `SELECT` on every listed column except `raw_values_json`, runtime-only
  non-grantable `INSERT` on every listed input column except `created_at`, and
  no relation-level staged-row grant;
- preserve every accepted-baseline function/procedure owner, body, configuration, security mode, and ACL; require each existing owner to be `NOBYPASSRLS`, reject an unknown/missing signature or bypass owner, and never transfer a legacy function to the migrator;
- grant owner `REFERENCES` only on `store`, `outlet`, and `listing`, required by V2-068's foreign keys;
- revoke every privilege on `stock_snapshot` from `PUBLIC` and `zapna_core_runtime`, then grant runtime exactly `SELECT,INSERT,UPDATE`; grant no `DELETE,TRUNCATE,REFERENCES,TRIGGER`;
- grant runtime exactly `SELECT` on `goose_db_version` for readiness and no mutation privilege;
- grant runtime exactly `SELECT,INSERT` on `api_namespace_registry` and exactly
  `SELECT,INSERT,UPDATE` on `api_route_version`; require zero other non-owner
  registry ACLs before and after adoption;
- revoke database `CONNECT,TEMPORARY` from `PUBLIC`; grant migrator direct `CONNECT`; grant runtime group `CONNECT,TEMPORARY` so the application inherits them; revoke all schema privileges from `PUBLIC`, runtime, migrator, and the application login, then grant exactly `USAGE` on `public` to runtime and migrator. `PUBLIC` schema `USAGE` is deliberately not retained, nobody except the schema owner has `CREATE`, and every unexpected schema grantee fails cutover;
- require the deployment authentication policy (`pg_hba.conf` role-plus-database rules or a managed-service equivalent) to allow `zapna_core_migrator` to authenticate to exactly the target database and reject it for `postgres`, every template-connectable database, and every sibling database even when that database still grants `PUBLIC CONNECT`. The deployment adapter must fail closed if it cannot attest this target-only rule; a platform without equivalent per-database authentication isolation must use a dedicated single-application cluster. Production unprivileged/sibling roles receive no target connection, while the dedicated test cluster grants its negative-test login direct target `CONNECT` only;
- preserve all other legacy relation/function owners and ACLs. This focused cutover removes application ownership only from the exact named database/schema/Goose/stock/upload/registry objects; its sole application-owned dependency ACL change is the exact V2-033 owner `SELECT` above, and it does not silently redesign unrelated product privileges.

The application login may therefore remain owner of unrelated pre-cutover relations/functions. That inherited foundation debt is not widened or called production-ready here; it is recorded for the V2-004 readiness owner. For this scope, the login loses ownership of the exact database/schema/Goose/stock/upload/registry inventory and the closed three-relation/fourteen-regprocedure V2-033 inventory, and cannot alter any owner-created post-cutover object. A broader legacy-object owner/ACL conversion requires each owning product plan's exact privilege matrix and is deliberately not guessed in this focused follow-up.

Every migration after the cutover boundary must pass a static/live compatibility gate before it is admitted: it may create new owner-owned objects, but must include exact runtime/group ACLs for those objects and exact owner privileges for any legacy reference. V2-068 is the first bounded consumer proved here. V2-012, V2-071, and every other unmerged owner must add exact ACLs in their own plans before a deployable runtime candidate; those later gates are not Plan 08 acceptance dependencies. Missing ACLs block that consumer and cannot be replaced by blanket grants.

Fresh databases first apply the accepted pre-cutover baseline through `202607190050` with the existing non-bypass application owner before any runtime starts, then run the same cutover. Existing databases must be exactly at that reviewed boundary. Any other Goose version, unexpected owner/ACL, active session, object absence, or security-definer owned by a bypass role fails without mutation and requires re-planning; the command never guesses.

## Exact Commands And Role Switching

Admin-only cutover interface, available only to a one-shot deployment job:

```text
ZAPNA_DATABASE_ADMIN_URL=postgres://<admin>:<secret>@<host>/<database>?sslmode=<mode>
ZAPNA_MIGRATOR_PASSWORD=<secret>
ZAPNA_APPLICATION_ROLE=<validated-existing-role-name>
ZAPNA_CANDIDATE_SHA=<40-lowercase-hex>
ZAPNA_RELEASE_ID=<validated-safe-identifier>
ZAPNA_EVIDENCE_HASH_SALT=<secret-random-salt>
ZAPNA_AUTHORITY_EVIDENCE_OUT=<absolute-json-path>
core-db-authority cutover
```

Migration interface:

```text
ZAPNA_MIGRATOR_DATABASE_URL=postgres://zapna_core_migrator:<secret>@<host>/<database>?sslmode=<mode>
ZAPNA_CORE_MIGRATIONS_DIR=<absolute-path>
ZAPNA_CANDIDATE_SHA=<40-lowercase-hex>
ZAPNA_RELEASE_ID=<validated-safe-identifier>
ZAPNA_EVIDENCE_HASH_SALT=<secret-random-salt>
ZAPNA_MIGRATION_EVIDENCE_OUT=<absolute-json-path>
core-migrate
```

Neither command falls back to `ZAPNA_DATABASE_URL`. URL validation rejects `options`, `role`, `session_authorization`, and unknown startup parameters; only ordinary host/database/TLS/connect-timeout/application-name fields are accepted. The admin URL/credential exists only in `database-authority`. `ZAPNA_MIGRATOR_PASSWORD` reaches both one-shot jobs: `database-authority` uses it only to provision/rotate the login and never receives or constructs the migrator URL, while `database-migrate` uses it only inside `ZAPNA_MIGRATOR_DATABASE_URL` and never receives the admin URL. Neither persists or logs the password; runtime receives only `ZAPNA_DATABASE_URL`. The deployment adapter owns a target-database-only authentication rule for the migrator and records a live denied-login probe against a sibling database that deliberately retains `PUBLIC CONNECT`; catalog ACL checks alone are insufficient evidence. Runtime starts only after both one-shot jobs and that connection-boundary probe exit `0`.

Before locking or Goose, `core-migrate` uses one catalog query to require:

- `session_user = current_user = 'zapna_core_migrator'`;
- exact migrator attributes above and no per-role/per-database settings;
- exactly one outbound membership: owner with `admin_option=false`, `inherit_option=false`, `set_option=true`;
- zero inbound memberships to migrator, zero runtime membership, and exact owner attributes;
- database/schema/Goose/source owners, exact source/runtime ACLs, exact `public` schema ACLs (`USAGE` only for runtime and migrator, no `PUBLIC USAGE`, no non-owner `CREATE`), and the unchanged accepted function-owner inventory from the cutover contract;
- the full accepted function-signature/owner inventory is unchanged, and every `pg_proc.prosecdef=true` owner is `NOBYPASSRLS`.

All preflight catalog names are `pg_catalog`-qualified. The runner rejects startup role/options and role/database settings, executes `SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL READ COMMITTED`, and proves exact `pg_catalog, public, pg_temp`, `row_security=on`, and `transaction_isolation='read committed'` on the same single connection. `pg_temp` is explicit and last so PostgreSQL cannot implicitly place the active temporary namespace before `public` for relation or type resolution. It takes advisory lock `202607140029`, executes `SET ROLE zapna_core_owner`, reproves the isolation level, `session_user='zapna_core_migrator'`, `current_user='zapna_core_owner'`, `rolbypassrls=false`, exact search path, and `row_security=on`, then calls Goose on that connection. A same-physical-connection hostile temporary-schema fixture must prove an unqualified collision resolves to `public`. A bounded consumer block must reprove `READ COMMITTED` before grants/source access; a hostile non-default-isolation attempt fails closed. After Goose, the runner `RESET ROLE`s, reruns all owner/ACL/security-definer/schema/default-ACL checks, writes evidence, and unlocks.

A cross-tenant consumer migration must, in its one Goose transaction: preflight owner/session identities; lock its forced-RLS source while owner; grant the migrator only the temporary source/target privileges required; `SET LOCAL ROLE NONE`; require `session_user=current_user='zapna_core_migrator'` and direct `rolbypassrls=true`; run the bounded global statement and coverage check; `SET LOCAL ROLE zapna_core_owner`; revoke the temporary grants; install the continuous-coverage trigger; and commit. Any step failure rolls back role/ACL changes, DDL, data, trigger, coverage, and Goose version.

## Failure, Retry, Rollback, Observability, And Evidence

- Cutover database mutations are one transaction. A pre-commit failure preserves legacy state. If database commit succeeds but postflight/evidence writing fails, classify `committed_evidence_pending`, keep runtime blocked, and retry idempotently to revalidate catalog state and atomically re-emit evidence; never claim legacy state was preserved.
- Migration retry reruns the same one-shot command. No RLS disablement, compensating delete, destructive down, or credential fallback is allowed.
- If Goose commits but RESET ROLE/postflight/evidence fails, classify `migration_committed_evidence_pending`, close the connection, keep runtime blocked, and retry. The retry observes the committed version, reruns postflight, and emits evidence without reapplying SQL.
- Two authority/migration jobs serialize on the same advisory lock. A two-second lock timeout in tests turns collision into a deterministic failure; production waits under the deployment timeout.
- Evidence schemas are exact JSON objects: `{schema_version:string,candidate_sha:string,release_id:string,command_kind:"authority_cutover"|"migration_up",started_at:string,ended_at:string,duration_ms:integer,prior_goose_version:integer|null,final_goose_version:integer|null,endpoint_sha256:string,role_contract:"passed"|"failed",connection_boundary_contract:"passed"|"failed",owner_acl_contract:"passed"|"failed",security_definer_contract:"passed"|"failed",exit_code:integer,error_class:null|"preflight_failed"|"connection_boundary_failed"|"database_failed"|"committed_evidence_pending"|"migration_committed_evidence_pending"|"postflight_failed"}` with `schema_version` respectively `v2-004.migration-authority.v1` or `v2-004.migration-run.v1`. The connection-boundary field is `passed` only after the target login and sibling-denial probes both behave as required. Timestamps are UTC RFC3339Nano, hashes lowercase 64-hex, and unknown fields are rejected. They exclude URLs, passwords, salts, database names, tenant IDs, row payloads, SQL/provider text, and per-tenant counts.
- `core-db-authority` and `core-migrate` write JSON atomically to their required `*_EVIDENCE_OUT` paths. The canonical committed replacement paths are `docs/release/production-readiness/v2-004/evidence/migration-authority/candidates/<NEW_SOURCE_CANDIDATE>/implementation/{authority.json,migration.json,integration.json,verification-commands.json}`; every artifact binds the immutable candidate and the verification ledger hashes the other three artifacts. The fixed `migration-authority/implementation` and `migration-authority/review` directories remain byte-identical, historical, and superseded by `migration-authority/supersession/56768a6d9f083856ebf7c8268f8af26c46a4cd1b.json`. Production mounts an external artifact directory and does not mutate a checkout.
- Suspected secret exposure stops runtime, rotates/revokes the affected login, proves runtime still cannot assume owner/migrator, and preserves catalog/version evidence before retry or forward repair.

## RED/GREEN Tasks

### Task 1: Role and runner contract

- [ ] RED exact unit tests for session/current mismatch, startup `SET ROLE`, every wrong role flag, settings, inbound/outbound membership edge/option, wrong owner, schema/source ACL drift, bypass-owned security definer, and hostile role/database `default_transaction_isolation`. Prove the runner establishes and verifies `READ COMMITTED`; a bounded block at any other isolation level fails before temporary grants, source access, Goose, or evidence success.
- [ ] GREEN private preflight/postflight helpers, same-connection owner switch, dedicated URLs, and atomic evidence writer. Keep `Up` the only Goose seam.
- [ ] Run `Push-Location services/core; go test ./internal/databasemigrate ./cmd/core-migrate ./cmd/core-db-authority -count=1; $c=$LASTEXITCODE; Pop-Location; exit $c`.

### Task 2: Existing-database cutover

- [ ] RED an actual pre-cutover PostgreSQL 16.8 database at `202607190050`: application owns database/schema/Goose/V2-024 and runtime publish/read works. Separately inject stale hostile memberships/settings and prove cutover rejects them before mutation with the catalog unchanged.
- [ ] GREEN `core-db-authority cutover` with exact roles, membership options, focused ownership/ACL changes, active-session rejection, and atomic evidence. Re-run it to prove idempotency.
- [ ] Prove runtime V2-024 publish/read still works for tenant A/B, missing/cross-tenant access fails, runtime cannot create schema objects or alter cut-over/new objects or SET ROLE, `PUBLIC` has neither schema `USAGE` nor `CREATE`, migrator has direct schema `USAGE` but not `CREATE`, migrator cannot own/call a bypass security definer, every legacy function owner/body/config/security/ACL and live V2-033 invocation is unchanged, and all unrelated relation owners/ACLs remain unchanged.
- [ ] Inject failure after each mutation class and prove the entire cutover rolls back. Retry each case to green.

### Task 3: Fresh and upgraded deployment adapters

- [ ] Reconcile all five exact group/login roles in the init/evidence adapter, including PostgreSQL 16 membership options; never rely on initdb scripts for an existing volume.
- [ ] Add a one-shot `database-authority` service that runs the cutover command with only the admin URL/credential plus `ZAPNA_MIGRATOR_PASSWORD` for login provisioning/rotation; it must never receive or construct `ZAPNA_MIGRATOR_DATABASE_URL`. Make `database-migrate` depend on it and runtime depend on migration. Build both binaries in the existing image.
- [ ] Extend compose/contract tests to reject shared admin/migrator/runtime secrets, runtime owner/CREATE/BYPASS, any long-running service receiving privileged URLs, missing dependencies, incomplete role groups, or a migrator authentication policy wider than the target database. In a cluster with a sibling database retaining default `PUBLIC CONNECT`, prove the migrator connects to the target and authentication to the sibling is denied before SQL; database ACL denial alone does not satisfy this test.
- [ ] Split test DSN semantics explicitly. `ZAPNA_TEST_MIGRATOR_DATABASE_URL` is the exact BYPASS migrator and may run Goose only through `databasemigrate`; legacy V2-033 NOBYPASS fixture setup uses `ZAPNA_TEST_NOBYPASS_BASELINE_DATABASE_URL` only before cutover. Route every listed direct full-head Goose caller through the dedicated public-schema database allocator and `databasemigrate`, then run integration regressions for `./internal/apiversioning ./internal/authstepup ./internal/catalog ./internal/db ./internal/idempotency ./internal/importparser ./internal/jobs ./internal/sourcetruth ./internal/webhooks ./cmd/core`. In particular, bound `security_event_integration_test.go`'s stale-migration fixture at its declared pre-cutover version or move it to a dedicated allocator fixture. Version-specific replay/stale-migration tests may not cross 068 through direct Goose, mutate a public/shared database, or masquerade as production migration evidence.
- [ ] Add a deterministic Go-AST gate (with an `rg` discovery report as human-readable evidence) over `services/core` that rejects direct full-head `goose.Up`, `goose.UpTo`, or equivalent calls outside the migration package and an exact allowlist of version-bounded fixture tests. The allowlist records file, selector, maximum version, and reason; entries that can reach 068 fail the gate. Run this gate in the foundation suite so future callers cannot silently bypass the allocator.
- [ ] Replace `integrationdb.OpenMigrated`'s temp-schema/direct-Goose behavior with a dedicated-cluster database allocator. Under `ZAPNA_AUTHORITY_TEST_CLUSTER_URL`, it creates only a validated `zapna_it_<128-bit>` database, establishes the exact roles/cutover, invokes `databasemigrate` through the owner-switching migrator, returns a runtime pool, closes every pool, and drops only that database. The four callers keep isolated databases; a missing dedicated-cluster URL blocks rather than mutating a shared DSN.
- [ ] Add exact foundation-owned `TestBoundedGlobalMigrationAuthorityCompatibility` in `authority_integration_test.go`. Starting from the cut-over `202607190050` baseline, create two test-only forced-RLS source/target relations as owner, exact tenant policies and runtime ACLs, seed tenant A/B through runtime transactions, then execute a synthetic owner→temporary-migrator→owner global block with source lock, direct schema `USAGE`, temporary table grants, parity assertion, ACL revocation, injected rollback, and retry. It must not read, apply, copy, or require migration `202607200068`, V2-012, V2-071, or any product-owned source bytes.
- [ ] Add named subtests `TestBoundedGlobalMigrationAuthorityCompatibility/non_read_committed_fails_before_grants` and `TestBoundedGlobalMigrationAuthorityCompatibility/publisher_first_commit_is_visible_after_lock`. The first proves a non-`READ COMMITTED` bounded block fails before grants or source access. The second uses barriers, lets a publisher commit while migration waits, and proves the publisher's key appears in both post-lock source and target key sets.

### Task 4: Fresh hostile integration evidence

- [ ] `scripts/v2-004/migration-authority-integration.mjs --suite foundation|orderroot|all --report <absolute-or-repo-path>` launches its own pinned PostgreSQL 16.8 container with a random 128-bit project/password, loopback-only port, exact production role names, and teardown in `finally`; parallel runs never share a cluster/database/role namespace. It rejects unknown suites/paths and records the exact Go selectors it ran.
- [ ] It applies the baseline through `202607190050` as the legacy non-bypass owner, runs cutover, then runs the dedicated migrator fixture. Seed tenant A and B only through runtime `WithTenant` transactions.
- [ ] In `--suite foundation`, prove the synthetic two-tenant bounded-global protocol, hostile non-default-isolation rejection before grants/source access, publisher-first post-lock visibility, source-write fencing, rollback/retry, concurrent runner serialization, hostile SET ROLE/startup options, target-only migrator authentication, runtime publish/read continuity, and source/security-definer catalog invariants. Product-specific preservation/repair behavior remains in the owning consumer suite.
- [ ] Missing Docker/Testcontainers is an exact blocker, not a skipped pass.
- [ ] `--suite foundation` runs the exact authority/cutover/shared-allocator/V2-033/AST-gate selectors plus `TestBoundedGlobalMigrationAuthorityCompatibility`, all serially with `-p=1`; environment-free `go test` compiles every modified caller package. `--suite orderroot` is a downstream consumer suite that exists only after V2-068 implementation and runs Plan 03's exact selectors; `--suite all` runs both only at that downstream gate. The JSON report records every command and exit.

### Task 5: Operations and verification

- [ ] Amend the runbook with pre-cutover quiescence, accepted version, owner/ACL diff, secrets/rotation, failure classes, evidence schema/path, retry, forward-repair decision, and an explicit prohibition on privileged URLs in long-running services.
- [ ] Plan 15 integrates the four reviewed owner slices and commits the shared Plan 08/09/runbook synchronization as `docs(v2-004): synchronize migration authority remediation`; that immutable combined head is `NEW_SOURCE_CANDIDATE`. From a fresh detached worktree at exactly that SHA, run only the forward-remediation focused gates and one foundation evidence run, copy only the four generated secret-safe candidate-addressed implementation artifacts back, verify every binding/hash, and create `docs(v2-004): record replacement migration authority evidence` containing only those four files. No source/config/test/spec/plan/runbook path may change after candidate creation. Then request the independent Plan 09 Terra/Luna xhigh review surfaces.

## Verification

Plan 15 runs the following affected scopes only, through the cloud worker, from
the immutable candidate. Database lanes are serial and every verbose selector
must run with zero skips:

1. the ten-test `internal/databasemigrate` PostgreSQL authority/default-ACL/temp
   selector;
2. `TestGooseEntrypointsUseMigrationAuthority` and
   `TestBoundedFixtureRollbackGateRequiresExactCallerAndLiteralHead`;
3. the five restored V2-012 PostgreSQL tests plus
   `TestV2012ExactHeadFixtureRejectsRuntimeSetRoleReachability`;
4. `scripts/v2-029/upload-rc-preflight.test.mjs`;
5. the three V2-071 bounded-fixture selectors;
6. `scripts/v2-004/migration-authority-integration.test.mjs`;
7. `corepack pnpm repo:spec`;
8. `corepack pnpm repo:docs`; and
9. exactly one
   `migration-authority-integration.mjs --suite foundation --report
   docs/release/production-readiness/v2-004/evidence/migration-authority/candidates/<NEW_SOURCE_CANDIDATE>/implementation/integration.json`
   run.

Do not run `repo:test:unit`, repository-wide typecheck/test, all-package Go,
race, V2-068, `--suite orderroot`, `--suite all`, or unrelated product tests.
Do not rerun `upload-rc-synthetic.test.mjs` when its three input hashes remain
bound to the historical verification ledger SHA-256
`bce28ce0093d147e89331ab816681c62348aebc6c46c7ace9a677d6a571e82f1`;
record that ledger and the unchanged inputs instead. Every required command
must exit `0`. `verification-commands.json` records the exact versions,
lockfile/package hashes, commands, exits, durations, summaries, reused-ledger
binding, and artifact SHA-256 values. Plan 09 must prove the implementation
matches the current accepted amendment and project-owner record, return no
valid P0-P2, and return `APPROVE_SLICE_SCOPE`. This foundation follow-up and
its evidence do not make V2-004 or V2-068 production-ready.

## Consumer Handoff And Collision Rules

- V2-068 remains blocked until the V2-004 spec amendment and Plans 08/09 implementation/review are merged into the accepted reconciled trunk and the external dependency router owner records that fact.
- Candidate ancestry containing `202607200068` is not accepted-trunk merge. V2-068 may amend its final bytes in a new commit only after a fresh ref and persistent/shared/deployable environment audit proves it is still unmerged/unapplied. Otherwise it must reserve a fresh forward repair.
- The V2-068 harness consumes the merged Testcontainers runner and exact roles. Its fixture uses runtime plus `WithTenant`; only the migration transaction enters the bounded bypass block. The admin URL never reaches product tests or runtime.
- After Plans 08/09 merge, V2-068 alone owns and runs `--suite orderroot`; only its later combined consumer gate may run `--suite all`. Plan 08/09 neither edits nor approves V2-012, V2-068, or V2-071 migration/product behavior; the exact fixture-only test dependencies listed in the owned-file section are the only exceptions.
- V2-012 and V2-071 owners must add exact runtime ACLs and run their real store tests before their migrations enter a deployable candidate. That later consumer gate does not block the bounded V2-004→V2-068 authority prerequisite and cannot use blanket/default grants.
