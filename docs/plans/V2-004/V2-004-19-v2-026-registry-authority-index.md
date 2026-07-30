# V2-004 V2-026 Registry Authority Repair Plan Index

> **For agentic workers:** REQUIRED SUB-SKILL: use `executing-plans`,
> `ponytail:ponytail` at `full`, `using-git-worktrees`,
> `verification-before-completion`, `golang-database`, `golang-security`,
> `golang-testing`, `zapna-cloud-worker`, and `requesting-code-review`.
> Track every checkbox.

**Goal:** Let the accepted immutable V2-026 import-control-room registry
migration execute through the existing V2-004 migration authority without
transferring V2-026 ownership or granting broad table authority.

**Architecture:** V2-004 extends its existing cutover, catalog snapshot, and
unmanaged-authority validator with one closed column-ACL dependency contract
and one six-key RLS policy for application-owned
`public.auth_step_up_action`. The application owner retains its existing
behavior because FORCE RLS stays false; the non-owner deployment role is
row-constrained. Plan 20 implements and proves that contract; Plan 21 performs
independent forensic and source-authority review. No migration, route,
registry row, runtime composition, or generated contract changes.

**Tech Stack:** Go 1.26.4, PostgreSQL 16.8 catalogs and column ACLs, existing
V2-004 `databasemigrate` and `integrationdb` seams, Goose v3, PowerShell,
`zapna-cloud-worker`.

---

## Authority and exact accepted inputs

- Planning base:
  `01606f2470d04d03f63792c7a46185642abcef6d`.
- V2-004 owns the migration runner, authority cutover, catalog snapshots,
  deployment evidence, retry, and blocked-startup behavior.
- V2-026 remains the application owner of `public.auth_step_up_action` and
  owns its schema, rows, activation semantics, registry API, and consumer
  behavior.
- Immutable consumer migration:
  `services/core/migrations/202607300026_v2_026_import_control_room_permissions.sql`.
- Immutable consumer SHA-256:
  `3D32E403308478494454703274644E3F8F7ED3654E164326A5A6C4B5D87729D8`.
- Accepted amended V2-004 contract:
  `docs/specs/V2-004-dedicated-migration-authority-amendment.md`, SHA-256
  `74E8DA854006E5AFA111C6801192471EBF4FFCC9C1D92515982ED17130BB0F4D`.
- Hash-specific acceptance:
  `docs/specs/V2-004-dedicated-migration-authority-acceptance.json`, accepted
  by project owner/root coordinator Joel under the queue instruction that
  V2-004 may repair this exact authority gap while V2-026 remains unchanged.

If the planning base, amended contract hash, migration path, or migration hash
differs, stop before implementation and return to Plan 19. No agent may infer
acceptance for another hash.

## Exact ACL matrix

All entries are granted to `zapna_core_owner` without grant option.

| Privilege | Exact columns |
| --- | --- |
| `INSERT` | `action_key`, `owner_spec_id`, `capability`, `allowed_actor_types`, `proof_policy`, `ttl_seconds`, `target_binding`, `two_person_policy`, `route_patterns`, `audit_event`, `enabled`, `enforcement_mode`, `registry_version` |
| `UPDATE` | `owner_spec_id`, `capability`, `allowed_actor_types`, `proof_policy`, `ttl_seconds`, `target_binding`, `two_person_policy`, `route_patterns`, `audit_event`, `enabled`, `enforcement_mode`, `registry_version`, `disabled_at`, `disabled_reason`, `disabled_by_actor_id` |
| `SELECT` | `action_key`, `owner_spec_id`, `capability`, `allowed_actor_types`, `proof_policy`, `ttl_seconds`, `target_binding`, `two_person_policy`, `route_patterns`, `audit_event`, `enabled`, `enforcement_mode`, `registry_version` |

The matrix excludes relation-level `SELECT`, `INSERT`, and `UPDATE`; all
`DELETE`, `TRUNCATE`, `REFERENCES`, and `TRIGGER`; all grant option; and every
column not named for that privilege. It grants nothing to `PUBLIC`, runtime,
migrator, application login, raw executor, maintenance, or an unknown role.
It creates no default ACL and changes no role, membership, schema, constraint,
index, trigger, function, or row.

## Exact row barrier

The legacy phase requires RLS disabled, FORCE RLS false, zero policies, and
zero owner ACL. The exact phase requires RLS enabled, FORCE RLS false, the
column matrix above, zero relation ACL, and exactly one policy:

```sql
CREATE POLICY auth_step_up_action_v2026_import_control_room_owner
ON public.auth_step_up_action
AS PERMISSIVE
FOR ALL
TO zapna_core_owner
USING (action_key IN (
  'catalog_import_apply',
  'catalog_import_approve',
  'catalog_import_repair',
  'commercial_configuration_activate',
  'mapping_profile_activate',
  'mapping_profile_revoke'
))
WITH CHECK (action_key IN (
  'catalog_import_apply',
  'catalog_import_approve',
  'catalog_import_repair',
  'commercial_configuration_activate',
  'mapping_profile_activate',
  'mapping_profile_revoke'
));
```

The implementation validator compares the exact normalized `pg_policy`
inventory, including policy name, permissiveness, `FOR ALL`, sole target role,
and equal normalized `USING`/`WITH CHECK` predicates. It rejects missing,
extra, differently named, wrong-role, wrong-command, restrictive, widened,
FORCE-RLS, or predicate-drifted states before mutation.

## Work order

1. Merge this independently reviewed Plan 19/20/21 set and its exact accepted
   spec hash.
2. From that reviewed planning head, execute Plan 20 in a clean isolated
   worktree.
3. Keep
   `202607300026_v2_026_import_control_room_permissions.sql` byte-identical.
4. Run every Plan 20 focused command through `zapna-cloud-worker`, serially.
5. Commit the verified implementation checkpoint.
6. Run Plan 21 reviewers read-only against the exact implementation head.
7. Reproduce and repair only confirmed P0-P2 findings, rerun affected gates,
   and repeat both reviews until clear.
8. Merge the review-clean V2-004 checkpoint before any consumer depends on the
   repaired authority.

## Exact owned implementation paths

Plan 20 may modify only:

- `services/core/internal/databasemigrate/authority.go`
- `services/core/internal/databasemigrate/authority_test.go`
- `services/core/internal/databasemigrate/authority_integration_test.go`
- `services/core/internal/testsupport/integrationdb/postgres_test.go`

The implementation owner may add no migration, production migration entry
point, raw Goose call, or second fixture allocator and may not modify
`integrationdb/postgres.go`.

## Required invariants

- Cutover accepts only the exact `legacy` or `exact` registry phases.
- Partial, excess, grantable, broad, default-derived, differently granteed,
  missing/extra/wrong policy, RLS-disabled exact state, or FORCE-RLS state
  fails before mutation.
- A dedicated typed snapshot/inventory/validator carries the table owner,
  relation ACL, ordered column ACL, RLS flags, schema shape, constraints,
  indexes, triggers, exact normalized policy inventory, and catalog-security
  fingerprint through preflight and postflight.
- The owner-wide unmanaged-authority validator includes column ACLs and
  allowlists only the exact matrix.
- The cutover preserves V2-026 ownership and rows.
- Injected failure after policy/RLS/ACL mutation rolls all three back; retry
  converges from legacy, and exact-state retry is idempotent.
- Two independent legacy-boundary fixtures execute the unchanged repository
  head through the accepted V2-004 owner-switching runner: one fresh insert
  path and one application-owner preseeded `ON CONFLICT` convergence path.
- The migration owner can UPSERT exactly the six reviewed keys and is denied
  select/insert/update/conflict-update of every unrelated row with zero
  mutation. The V2-026 application owner behavior remains unchanged.
- Production readiness remains blocked on the existing V2-004 external
  staging/rollback evidence, not on this bounded implementation.

## Foundation usage evidence

- Owning product/spec slice: V2-004 migration authority repair.
- Foundation dependencies read: V2-004, V2-026, Phase 1 execution program.
- Foundation owner for API/runtime/RLS: V2-004.
- Foundation owner for auth/capability/audit: V2-026, unchanged consumer.
- Foundation owner for OpenAPI/generated clients: V2-050, untouched.
- Foundation owner for release evidence/gates: V2-001/V2-004.
- Forbidden or deferred specs considered: V2-048 and parallel migration
  authorities are forbidden.
- Existing files/routes/gates extended: V2-004 authority snapshot, validator,
  integration tests only.
- New foundation introduced: No.

## Completion boundary

This set is complete only after Plan 20 focused evidence exits zero, Plan 21
has no confirmed P0-P2, the exact source hashes and four-file diff are bound
to the review head, and Terra records the scoped authority decision.
`production_readiness_verdict` remains `BLOCK_NOT_PRODUCTION_READY`.
