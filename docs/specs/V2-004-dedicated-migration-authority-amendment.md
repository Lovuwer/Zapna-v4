spec_id: V2-004
title: V2-004 Dedicated Schema And All-Tenant Data-Migration Authority Amendment
contract_status: accepted_by_project_owner_for_exact_hash
production_enablement_status: BLOCKED_PENDING_ACCEPTANCE_IMPLEMENTATION_VERIFICATION_AND_INDEPENDENT_REVIEW
base_spec: specs/V2-004-storefront-api-base-scaffold.md
proposal_base_commit: 6a1b5f77b6225a72f0aca30583aa4c2a610f2a24
updated_at: 2026-07-30

# V2-004 Dedicated Migration Authority Amendment Proposal

## Status And Acceptance Boundary

This document proposes an additive amendment to the V2-004 Storefront API
foundation. It is not accepted merely because it is committed. The Commerce
Platform, Security, and SRE owners must explicitly accept this exact proposal
before it is merged into the accepted trunk or used by Plan 08 implementation.
Any material change after acceptance requires a new source hash and owner
review.

Until that acceptance and the independent Plan 09 review are complete, no
deployment migration may rely on the authority described here. This proposal
does not change V2-004's existing production-readiness status and does not make
V2-004 or V2-068 production ready.

## Problem And Scope

V2-004 requires forced RLS and forbids `BYPASSRLS` in interactive request,
admin, and worker pools. That is correct for runtime, but the accepted
foundation does not define how a Goose migration can perform a deliberately
bounded all-tenant data step over a forced-RLS source. A `NOBYPASSRLS`
migration connection without tenant context sees no cross-tenant rows, while a
single tenant context cannot prove complete coverage.

V2-004 owns the missing deployment interface because it already owns Postgres,
RLS, the migration runner, release evidence, and runtime credential separation.
The amendment adds only:

- one non-login, non-bypass object owner;
- one deployment-only bypass login whose authentication is restricted to the
  target database;
- one admin-owned cutover for fresh and existing databases;
- one owner-switching Goose runner with a narrowly bounded all-tenant block;
- dedicated-database migration testing and a full-head Goose AST gate; and
- secret-safe deployment evidence, retry, rollback, and incident behavior.

Every V2-004 route, tenant-context, RLS, idempotency, audit, privacy,
observability, rollback, and per-tenant isolation rule remains unchanged. The
historical one-supermarket cardinality phrase is superseded only as clarified
in the V2-074 section below.

## Role, Membership, Credential, And Connection Contract

| Principal | Exact attributes | Membership and authority |
| --- | --- | --- |
| `zapna_core_owner` | `NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT` | Owns the target database, `public` schema, `goose_db_version`, the cut-over V2-024 source, V2-029 upload tables, the V2-050 namespace and route registries, and new post-cutover objects. It has no memberships. Forced RLS applies when it executes security-definer code. Its only non-reference privileges on application-owned dependencies are the exact non-grantable `SELECT` on `public.auth_actor_capability` required by the closed V2-033 raw-value function and the exact column ACL on `public.auth_step_up_action` required by the immutable V2-026 import-control-room registry migration. |
| `zapna_core_migrator` | `LOGIN NOSUPERUSER BYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT` | Has only `zapna_core_owner WITH ADMIN FALSE, INHERIT FALSE, SET TRUE`. It is an authenticated one-shot deployment identity, never an object or function owner. |
| `zapna_core_runtime` | `NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT` | Existing runtime ACL group. It is not a member of owner or migrator. |
| Application login | `LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION INHERIT` | Inherits only `zapna_core_runtime WITH ADMIN FALSE, INHERIT TRUE, SET FALSE`; it cannot assume runtime, owner, or migrator. |

No principal may be a member of `zapna_core_migrator`. No principal other than
the migrator may have membership in `zapna_core_owner`. Request, admin, worker,
webhook, job, readiness, and other long-running processes remain
`NOBYPASSRLS`, cannot assume either privileged role, and receive neither the
admin nor migrator credential.

The target database and `public` schema privileges are exact:

- revoke target-database `CONNECT,TEMPORARY` from `PUBLIC`;
- grant the migrator direct target `CONNECT` and grant the runtime group
  `CONNECT,TEMPORARY`;
- revoke all `public` schema privileges from `PUBLIC`, runtime, migrator, and
  the application login, then grant runtime and migrator only `USAGE`;
- nobody except the schema owner has `CREATE`; and
- the migrator receives no permanent table privilege for an all-tenant scan.

The creation namespace is `public` only. Catalog preflight, cutover, and
postflight inventory every non-system schema: `pg_catalog`,
`information_schema`, `pg_toast*`, and `pg_temp_*` are excluded, and every
other namespace is included. Each schema record contains its exact name, owner,
normalized non-owner ACL, effective `USAGE` and `CREATE` for the application,
runtime, migrator, and `zapna_core_owner` roles, and the schema owner's
`BYPASSRLS` state.

`public` must be owned by `zapna_core_owner`. Its only direct non-owner ACLs are
migrator and runtime `USAGE`; neither receives `CREATE`, and `PUBLIC` receives
neither privilege. Every pre-existing non-public schema retains its exact owner
and ACL inventory and confers no direct or effective authority on `PUBLIC`, the
application role, runtime, migrator, or `zapna_core_owner`. In particular, the
role assumed by Goose can neither use nor create in a non-public schema.
Cutover rejects any such pre-existing authority before mutation. Postflight
rejects an additive non-system schema, any additive relation outside `public`,
or any additive relation not owned by `zapna_core_owner`; existing relation
identity and owner pairs remain unchanged.

Catalog inventory also records every row in `pg_catalog.pg_default_acl`,
including database-global rows with `defaclnamespace = 0`, represented with the
namespace sentinel `<global>`. Each default-ACL row remains distinct and
records its owner, namespace, object type, and a possibly empty ordered entry
list; each entry records grantor, grantee, privilege, and grantability.
Migrator- or runtime-owned rows fail, and every exploded grant whose grantee is
not the default owner fails, including grants to `PUBLIC`, application,
runtime, migrator, raw executor, maintenance, or an unknown non-owner role.

Cutover accepts only two owner-default phases: the exact legacy state with both
reviewed `zapna_core_owner` rows absent, whether or not the exact owner role
already exists, or the exact already-safe state with both rows present. A
partial pair, owner per-schema row, altered entry, or unrelated unsafe row
fails before mutation. Cutover establishes the exact owner-global safe
defaults that remove implicit `PUBLIC EXECUTE` from future owner functions and
`PUBLIC USAGE` from future owner types and domains. Effective global plus
per-schema defaults for owner-created tables, sequences, functions,
types/domains, and schemas grant authority only to the owner. Explicit
per-object grants remain mandatory; default privileges do not replace them.
Every unrelated pre-cutover row is preserved byte-semantically, the reviewed
owner transition is exact, and a migration may not add, remove, or change any
default-ACL row or entry, including empty rows or grantor identity.

Because PostgreSQL role attributes are cluster-wide, target database ACLs are
not sufficient isolation. The deployment authentication policy must admit
`zapna_core_migrator` only to the intended database and deny authentication to
`postgres`, every template-connectable database, and every sibling database.
The negative proof must include a sibling that deliberately retains default
`PUBLIC CONNECT`, so an ACL denial cannot masquerade as an authentication
boundary. A platform that cannot enforce an equivalent per-database rule must
use a dedicated single-application cluster.

## Ownership And Existing-Database Cutover

The cutover is an admin-authenticated, one-shot command. It runs in one
transaction behind V2-004 advisory lock `202607140029`, with application and
migration sessions stopped. It must fail before mutation on an unexpected
Goose version, owner, ACL, role setting, membership edge, active session,
missing object, unknown function signature, or security-definer owned by a
bypass role.

At the reviewed boundary `202607190050`, the cutover:

- transfers only the current database, `public`, `goose_db_version`, and
  `stock_snapshot` to `zapna_core_owner` without changing rows;
- preserves every accepted-baseline function/procedure owner, body,
  configuration, security mode, and ACL and requires each owner to remain
  `NOBYPASSRLS`;
- grants owner only the legacy reference privileges required by the first
  reviewed consumer;
- revokes `stock_snapshot` privileges from `PUBLIC` and runtime, then grants
  runtime exactly `SELECT,INSERT,UPDATE`;
- grants runtime exactly `SELECT` on `goose_db_version` for readiness; and
- installs the exact database, schema, role, membership, and connection
  privileges above while preserving unrelated legacy owners and ACLs.

This focused cutover does not claim a complete legacy-owner conversion. A later
consumer that touches another legacy object must publish its exact ownership,
reference, runtime ACL, and live compatibility contract. Blanket or default
grants are forbidden.

The reviewed V2-029 and V2-033 adoptions extend that same focused cutover
without creating a second authority. The V2-033 extension is closed to exactly
these three relations:

- `stock_import_parse_run`;
- `stock_import_staged_row`; and
- `import_parser_guard_policy`.

It is also closed to exactly these fourteen `public` regprocedure identities;
matching by function-name prefix, accepting another overload, or converting an
unnamed future function is forbidden:

1. `import_parser_jsonb_string_array(jsonb)`
2. `import_parser_jsonb_string_object(jsonb)`
3. `import_parser_errors_are_safe(jsonb)`
4. `seed_import_parser_guards_for_outlet()`
5. `enforce_stock_import_parse_run_initial_state()`
6. `protect_stock_import_parse_run_immutable_fields()`
7. `lock_stock_import_staged_row_parent()`
8. `transition_import_parse_run_v1(uuid,uuid,uuid,uuid,text,text,bigint)`
9. `claim_import_parse_run_for_parsing_v1(uuid,uuid,uuid)`
10. `finalize_import_parse_run_v1(uuid,uuid,uuid,uuid,bigint,integer)`
11. `list_import_parser_raw_values_v1(uuid,uuid,uuid,uuid,uuid,text,text,integer,uuid,integer)`
12. `reject_stock_import_staged_row_mutation()`
13. `cleanup_import_parser_staged_rows_v1(uuid,uuid,uuid,uuid,text)`
14. `resolve_import_parse_run_worker_scope_v1(uuid)`

Cutover accepts exactly five ownership phases:

1. the complete legacy phase, where every focused object, both registries, and
   the closed V2-033 inventory are application-owned;
2. the registry-adoption phase, where the database, `public`,
   `goose_db_version`, its sequence, `stock_snapshot`, `upload_object`, and
   `upload_guard_policy` are `zapna_core_owner`-owned while both registries and
   the complete closed V2-033 inventory remain application-owned;
3. the V2-033-adoption phase, where the focused foundation and both registries
   are `zapna_core_owner`-owned while all three V2-033 relations and all
   fourteen exact regprocedures remain application-owned;
4. the registry-readoption phase, where the focused foundation and the complete
   closed V2-033 inventory are `zapna_core_owner`-owned while exactly both
   registries remain application-owned, and the exact dependency privilege
   described below is present; and
5. the complete phase, where every named object and exact regprocedure is
   `zapna_core_owner`-owned and the exact dependency privilege is present.

Legacy, registry-adoption, V2-033-adoption, and registry-readoption are exact
preflight states that converge transactionally to complete. Every other
partial, mixed, missing, overloaded, or unknown owner state fails before
mutation. The registry adoption/readoption phases require both registries to
have zero non-owner ACLs before transfer. Cutover transfers only those two
registries, grants runtime exactly `SELECT,INSERT` on
`api_namespace_registry` and exactly `SELECT,INSERT,UPDATE` on
`api_route_version`, and revokes all registry authority from `PUBLIC`, the
application login, and the permanent migrator.

The V2-033 adoption transfers only the three relations and fourteen exact
regprocedures above. It preserves relation rows, forced-RLS settings, policies,
triggers, function bodies, security mode, configuration (including the
accepted pinned search path), and all ACLs. The legacy, registry-adoption, and
V2-033-adoption phases require no `zapna_core_owner` privilege on
`public.auth_actor_capability`. Transferring the closed V2-033 inventory
atomically grants `zapna_core_owner` exactly non-grantable `SELECT` on that
table because
`list_import_parser_raw_values_v1(uuid,uuid,uuid,uuid,uuid,text,text,integer,uuid,integer)`
is a security definer that reads it. No other transferred V2-033 function has
an application-owned relation dependency. The dependency table remains owned
by the exact application role with RLS enabled and forced. Preflight,
postflight, and every migration snapshot attest the complete normalized policy
inventory: exactly the permissive, `PUBLIC`
`auth_actor_capability_tenant_isolation` policy for all commands with its
accepted tenant/platform predicate as both `USING` and `WITH CHECK`, plus the
permissive, `PUBLIC`, SELECT-only
`auth_actor_capability_v2029_upload_lifecycle_select` policy with its accepted
support-case lifecycle predicate and no `WITH CHECK`. The security fingerprint
includes the dependency owner, RLS/FORCE-RLS flags, and both normalized policy
definitions. An unexpected owner, disabled or unforced RLS, missing or excess
policy, altered permissiveness/roles/command, or altered predicate fails before
mutation and remains covered by postflight preservation. The owner remains
`NOBYPASSRLS`, so the function's tenant, actor, request, and capability checks
continue to constrain access. `PUBLIC`, runtime, the application login, the
permanent migrator, raw executor, and maintenance receive no direct privilege
on this dependency, and the owner receives no grant option or other privilege.
Missing, excess, or grantable dependency authority fails preflight and
postflight. Its exact runtime grant matrix is:

- `stock_import_parse_run`: relation-level `SELECT,INSERT`, non-grantable;
- `stock_import_staged_row`: no relation-level grant; column-level
  non-grantable `SELECT` on `tenant_id`, `store_id`, `outlet_id`,
  `parse_run_id`, `staged_row_id`, `source_sheet_name`, `source_row_number`,
  `source_columns_json`, `normalized_values_json`, `parser_errors_json`,
  `row_hash`, `row_state`, and `created_at`; column-level non-grantable
  `INSERT` on the same identity/source/normalized/error/hash/state columns plus
  `raw_values_json`, but not `created_at`;
- `import_parser_guard_policy`: relation-level `SELECT,INSERT,UPDATE`,
  non-grantable; and
- no grant to `PUBLIC`, the application login, the permanent migrator, an
  unknown role, or any unlisted relation/column/function privilege. The
  owner-only dependency privilege above is not a runtime grant.

All three relations remain forced-RLS. Complete-phase preflight and postflight
require the exact owners, relation ACLs, per-column ACLs, RLS/policy/trigger
fingerprints, and exact-regprocedure function inventory. Existing registry and
V2-033 rows, constraints, triggers, function behavior, and lifecycle history
remain unchanged. This is not blanket legacy ownership conversion and grants
no authority over another existing or future object other than the single
closed, non-grantable owner dependency privilege above.

### V2-026 application-owned protected-action registry

The V2-026 import-control-room permissions migration
`202607300026_v2_026_import_control_room_permissions.sql` is accepted at exact
SHA-256
`3D32E403308478494454703274644E3F8F7ED3654E164326A5A6C4B5D87729D8`.
Its bytes remain unchanged. V2-026 retains ownership of
`public.auth_step_up_action`, its rows, constraints, indexes, activation
semantics, and consumer behavior. V2-004 owns only the deployment authority
needed for the non-bypass `zapna_core_owner` to execute that immutable
consumer migration.

The cutover accepts exactly two authority phases for
`public.auth_step_up_action`. In the legacy phase the application-owned table
has RLS disabled, FORCE RLS false, zero policies, and no non-owner relation or
column ACL for `zapna_core_owner`. In the exact phase it has RLS enabled,
FORCE RLS false, the single exact row policy below, zero non-owner relation
ACL, and the exact column ACL below. Any partial, excess, broad, grantable,
differently granteed, default-derived, or policy/RLS-drifted authority fails
before mutation. The legacy phase converges transactionally to the exact
phase; the exact phase is idempotent.

The only permanent `zapna_core_owner` authority on this application-owned
table is non-grantable:

- `INSERT` on `action_key`, `owner_spec_id`, `capability`,
  `allowed_actor_types`, `proof_policy`, `ttl_seconds`, `target_binding`,
  `two_person_policy`, `route_patterns`, `audit_event`, `enabled`,
  `enforcement_mode`, and `registry_version`;
- `UPDATE` on `owner_spec_id`, `capability`, `allowed_actor_types`,
  `proof_policy`, `ttl_seconds`, `target_binding`, `two_person_policy`,
  `route_patterns`, `audit_event`, `enabled`, `enforcement_mode`,
  `registry_version`, `disabled_at`, `disabled_reason`, and
  `disabled_by_actor_id`; and
- `SELECT` on `action_key`, `owner_spec_id`, `capability`,
  `allowed_actor_types`, `proof_policy`, `ttl_seconds`, `target_binding`,
  `two_person_policy`, `route_patterns`, `audit_event`, `enabled`,
  `enforcement_mode`, and `registry_version`.

The exact row barrier is one permissive `FOR ALL` policy named
`auth_step_up_action_v2026_import_control_room_owner`, granted only to
`zapna_core_owner`. Its normalized `USING` and `WITH CHECK` predicates are
identical and each allows exactly these six `action_key` literals:

1. `catalog_import_apply`
2. `catalog_import_approve`
3. `catalog_import_repair`
4. `commercial_configuration_activate`
5. `mapping_profile_activate`
6. `mapping_profile_revoke`

No wildcard, prefix, owner-spec, capability, route-pattern, registry-version,
or caller-supplied predicate is equivalent. The V2-026 application role
remains table owner; because FORCE RLS stays false, that owner retains its
pre-cutover owner behavior and is not constrained by the deployment-only
policy. `zapna_core_owner` is not the table owner and is therefore constrained
by the exact policy.

`zapna_core_owner` receives no table-level privilege and no column privilege
outside that matrix. In particular it receives no broad relation `SELECT`,
`INSERT`, or `UPDATE`, and no `DELETE`, `TRUNCATE`, `REFERENCES`, `TRIGGER`, or
grant option. `PUBLIC`, the runtime group, the application login, the
permanent migrator, raw executor, maintenance, and unknown roles receive no
new relation, column, schema, role, or default privilege. Existing V2-026
application-role ownership and authority remain unchanged.

Cutover preflight, postflight, every migration snapshot, and the unmanaged
authority validator inventory the registry owner, relation ACL, ordered
column ACL, RLS/FORCE-RLS flags, constraints, indexes, triggers, and exact
application-owner identity. They also inventory the complete normalized policy
set: exact name, permissiveness, `FOR ALL` command, sole
`zapna_core_owner` role, and exact normalized `USING` and `WITH CHECK`
expressions. The non-RLS catalog security fingerprint and registry rows must
be unchanged by cutover; the only accepted security transition is the legacy
RLS/policy state to the exact state above. A missing table, unexpected owner,
relation-level grant, column-order/type drift, constraint/index/trigger drift,
missing or extra policy, wrong policy role/command/permissiveness/predicate,
FORCE RLS, default ACL, or authority outside the exact matrix fails closed.
The owner-wide unmanaged-authority query treats only this exact column matrix
as managed and rejects every other owner relation or column privilege.

The policy, RLS enablement, and grants are installed inside the existing
one-transaction authority cutover. Failure before commit rolls back all three
plus evidence state; retry from the legacy phase converges once, and retry from
the exact phase is a no-op after validation. Post-commit evidence failure
retains the existing `committed_evidence_pending` behavior and must revalidate
the exact RLS, policy, and ACL matrix before evidence is re-emitted. Two
independent repository-head fixtures must execute the unchanged V2-026
migration through the existing V2-004 owner-switching runner. The first starts
at the legacy boundary and proves head application creates the six exact
protected-action rows. The second starts at the legacy boundary, pre-seeds
those six keys as the V2-026 application owner with deliberately stale but
constraint-valid values, performs cutover, and proves head application
converges every row through the real `ON CONFLICT DO UPDATE` path. A direct
owner-session attempt to insert, update, select, or conflict-update any
unrelated action key must be denied and must mutate zero rows. Both paths must
leave the permanent RLS, policy, and ACL matrix exact and must prove the V2-026
application login's behavior is unchanged.

Fresh databases apply the accepted pre-cutover baseline through
`202607190050` with the existing non-bypass application owner before runtime
starts, then execute the same cutover. Existing databases must already be at
that exact boundary. The command never guesses how to upgrade drifted state.

## Goose And Bounded All-Tenant Execution Contract

The migration job authenticates only with a dedicated migrator URL and never
falls back to the runtime URL. Before taking the lock or invoking Goose, the
runner uses one connection and `pg_catalog`-qualified checks to prove:

- `session_user = current_user = 'zapna_core_migrator'`;
- exact role attributes, role settings, and PostgreSQL 16 membership options;
- zero inbound memberships to the migrator and zero runtime membership in
  owner or migrator;
- exact database, schema, source, Goose, owner, and runtime ACLs; and
- every security-definer owner is `NOBYPASSRLS` and the accepted function
  signature/owner inventory is unchanged.

Before Goose begins, the same connection executes
`SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL READ COMMITTED`.
It pins `search_path` to exactly `pg_catalog, public, pg_temp`, with `pg_temp`
explicit and last so PostgreSQL cannot implicitly place the active temporary
namespace before `public` for relation or type resolution. It keeps
`row_security = on`, rejects any role/database default or startup attempt that
could restore a different path or isolation level, attests the exact path
before Goose on the same physical connection, takes advisory lock
`202607140029`, and executes `SET ROLE zapna_core_owner`. All catalog queries
remain `pg_catalog`-qualified. Ordinary Goose DDL runs as that non-bypass owner,
so newly created relations and functions are never migrator-owned.

An owning consumer migration may return to the authenticated migrator only for
one explicitly reviewed all-tenant statement sequence inside its Goose
transaction:

1. as owner, preflight identities and lock the exact forced-RLS source against
   concurrent writes;
2. grant the migrator only the temporary source and target table privileges
   required by that scan;
3. use `SET LOCAL ROLE NONE` and prove
   `session_user = current_user = 'zapna_core_migrator'` with direct
   `rolbypassrls = true`;
4. execute the deterministic scan and fail closed unless inserted coverage and
   final target coverage equal the complete source;
5. use `SET LOCAL ROLE zapna_core_owner`, revoke every temporary table grant,
   and prove the grants are absent; and
6. install any required continuous-coverage trigger with pinned search path
   before the source lock can release, then commit DDL, ACLs, data, trigger,
   coverage, and Goose version together.

The Goose transaction and the bounded block must both prove
`current_setting('transaction_isolation') = 'read committed'` before the source
scan. Under `READ COMMITTED`, a publisher that acquires the conflicting lock
first and commits while the migration waits is visible to the post-lock scan;
a publisher that loses the lock executes only after the continuous-coverage
trigger exists. Any non-default-isolation attempt fails before temporary grants
or source access.

The migration must remain safe to retry and must define whether a concurrent
publisher wins the source lock, waits for the continuous-coverage trigger, or
rolls back independently. A role, parity, trigger, ACL-revocation, or catalog
postflight failure fails closed. Runtime never receives the ability to invoke
this sequence.

## Failure, Retry, Rollback, And Evidence

- Namespace, relation, default-ACL, or search-path drift found during preflight
  fails before mutation. The same drift found after Goose blocks runtime and
  follows the existing `migration_committed_evidence_pending` forward-repair
  behavior; it never widens authority or treats committed drift as success.
- A pre-commit cutover failure preserves legacy state. A post-commit evidence
  failure is `committed_evidence_pending`; runtime stays blocked and an
  idempotent retry revalidates the committed catalog before re-emitting
  evidence.
- A migration failure before commit rolls back DDL, temporary ACLs, data,
  trigger, coverage, and Goose version. RLS is never disabled and compensating
  deletes or destructive downs are forbidden.
- If Goose committed but role reset, postflight, or evidence writing failed,
  the result is `migration_committed_evidence_pending`; the connection closes,
  runtime stays blocked, and retry validates the committed version without
  reapplying SQL.
- Concurrent authority and migration jobs serialize on the same advisory lock.
  Test runs use a deterministic bounded lock timeout; production uses the
  deployment timeout.
- Evidence records command kind, immutable candidate SHA, release ID,
  timestamps, duration, prior/final Goose version, a salted endpoint hash,
  role/connection/owner-ACL/security-definer contract results, exit code, and
  the exact failure class. It excludes URLs, credentials, salts, database and
  tenant identifiers, row payloads, SQL/provider text, and per-tenant counts.
- Evidence is written atomically to a deployment-owned path. Production never
  mutates a source checkout.
- Suspected credential exposure blocks runtime, revokes or rotates the affected
  login, preserves catalog/version evidence, and re-proves that runtime cannot
  assume owner or migrator before retry or forward repair.

The admin URL and credential exist only in the authority-cutover job. The
migrator password is injected into both one-shot jobs: the authority-cutover
job may use it only to provision or rotate the login, while the migration job
uses it only inside the dedicated migrator URL. The authority job never
receives or constructs the migrator URL, the migration job never receives the
admin URL, neither job persists or logs the password, and no runtime or other
long-running process receives either privileged credential. The runtime
credential exists only in long-running services. URLs reject startup `role`,
`session_authorization`, `options`, and unknown startup parameters.

## Test And Release Acceptance

The smallest authoritative test seam is the V2-004 migration runner against a
dedicated PostgreSQL 16.8 database, not direct full-head Goose calls from each
product package.

- The shared integration allocator creates a cryptographically unique database
  only on a dedicated authority-test cluster, provisions the exact roles and
  cutover, runs migrations through the owner-switching runner, returns only a
  runtime pool, closes all pools, and drops only that database.
- Missing dedicated-cluster configuration blocks the test instead of mutating a
  shared DSN or using a temporary schema.
- A deterministic Go AST gate rejects direct full-head `goose.Up`,
  `goose.UpTo`, and equivalent calls outside the V2-004 migration package. An
  allowlist may contain only version-bounded fixture tests with exact file,
  selector, maximum version, and reason; no allowlisted caller may reach a
  migration that requires the dedicated authority.
- A disposable dedicated-database fixture may exercise one immutable
  post-cutover migration's expand-only down/up compatibility only through the
  V2-004 `integrationdb` seam. That seam proves the exact starting head, runs
  only one down or one down/up step, verifies the restored head, and keeps raw
  Goose entrypoints out of product packages. It never operates on a shared,
  staging, production, or caller-supplied database.
- Foundation acceptance uses a synthetic two-tenant forced-RLS source and
  target to prove the owner-to-migrator-to-owner sequence, source-write fence,
  parity, temporary grant cleanup, rollback/retry, advisory-lock serialization,
  target-only authentication, and missing/cross-tenant runtime denial. It does
  not consume product-owned migration bytes.
- A hostile isolation regression starts with a non-default
  `default_transaction_isolation`, proves the runner restores and verifies
  `READ COMMITTED` before Goose, and proves any bounded block that is not
  `READ COMMITTED` fails before grants or source access. The publisher-first
  race must commit while the migration waits and still be present in the
  post-lock source and target key sets.
- Each consumer separately proves its real source/target semantics, runtime
  ACLs, at least two tenant scopes, publisher races, and unchanged source RLS
  and security properties before its migration can merge.

Implementation is accepted only after every Plan 08 command exits zero, its
source-only candidate and evidence-only commit ordering is proven, an
independent GPT-5.6 Luna xhigh Plan 09 review reports no valid P0-P2 and
`APPROVE_SLICE_SCOPE`, and the reviewed commits are merged into the accepted
reconciled trunk. Production remains `BLOCK_NOT_PRODUCTION_READY` until the
existing V2-004 staging and rollback evidence gates are separately satisfied.

## Explicitly Out Of Scope

- Runtime, request, admin, worker, webhook, or job `BYPASSRLS`.
- Disabling or weakening RLS, changing tenant policies, or using one tenant as
  evidence for all-tenant coverage.
- A generic maintenance route, function, service, command interface, or SDK.
- A global tenant registry, caller-supplied tenant manifest, second stock
  authority, or V2-068-owned deployment role.
- Catalog, checkout, stock-account, payment, reservation, notification, or
  other product behavior under V2-004.
- Broad conversion of unrelated legacy ownership or blanket future-object
  grants.

## V2-074 Multi-Supermarket Cardinality Clarification

The historical “one-supermarket Phase 1” wording selected the launch workflow;
it did not limit the database, RLS, or runtime to one global tenant. V2-074 now
permits multiple independent supermarket tenants, each with exactly one outlet.
This clarification supersedes only that historical product-cardinality phrase.

Every V2-004 transaction, tenant context, RLS, idempotency, migration,
credential, audit, security, and rollback rule remains unchanged. No global
tenant registry, runtime bypass, or second authority is introduced. The active
direction remains BYO upload/import/validate/approve/publish for each isolated
supermarket tenant, with every existing Phase 1 forbidden dependency preserved.
