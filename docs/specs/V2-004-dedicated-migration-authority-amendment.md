spec_id: V2-004
title: V2-004 Dedicated Schema And All-Tenant Data-Migration Authority Amendment
contract_status: accepted_by_project_owner_for_exact_hash
production_enablement_status: BLOCKED_PENDING_ACCEPTANCE_IMPLEMENTATION_VERIFICATION_AND_INDEPENDENT_REVIEW
base_spec: specs/V2-004-storefront-api-base-scaffold.md
proposal_base_commit: 6a1b5f77b6225a72f0aca30583aa4c2a610f2a24
updated_at: 2026-07-27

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
observability, rollback, and one-supermarket Phase 1 rule remains unchanged.

## Role, Membership, Credential, And Connection Contract

| Principal | Exact attributes | Membership and authority |
| --- | --- | --- |
| `zapna_core_owner` | `NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT` | Owns the target database, `public` schema, `goose_db_version`, the cut-over V2-024 source, V2-029 upload tables, the V2-050 namespace and route registries, and new post-cutover objects. It has no memberships. Forced RLS applies when it executes security-definer code. |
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

The reviewed V2-029 adoption extends that same focused cutover without creating
a second authority. Cutover accepts exactly three ownership phases:

1. the complete legacy phase, where every focused object is application-owned;
2. the registry-adoption phase, where the database, `public`,
   `goose_db_version`, its sequence, `stock_snapshot`, `upload_object`, and
   `upload_guard_policy` are already `zapna_core_owner`-owned while exactly
   `api_namespace_registry` and `api_route_version` remain application-owned;
3. the complete phase, where every named object is `zapna_core_owner`-owned.

Every other mixed or unknown owner state fails before mutation. The adoption
phase requires both registries to have zero non-owner ACLs. Cutover transfers
only those two registries, grants runtime exactly `SELECT,INSERT` on
`api_namespace_registry` and exactly `SELECT,INSERT,UPDATE` on
`api_route_version`, and revokes all registry authority from `PUBLIC`, the
application login, and the permanent migrator. Complete-phase preflight and
postflight require those exact owners and ACLs, including zero grant options or
unknown-role grants. Existing registry rows, constraints, triggers, functions,
and route lifecycle history remain unchanged.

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

This amendment preserves the one-supermarket BYO upload/import/validate/approve/
publish direction and every existing Phase 1 forbidden dependency.
