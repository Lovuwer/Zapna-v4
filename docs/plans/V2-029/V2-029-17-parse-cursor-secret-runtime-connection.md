# V2-029 Plan 17: Parse Cursor Secret Runtime Connection

> **For agentic workers:** REQUIRED SUB-SKILL: Use
> `superpowers:executing-plans` to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver the already-required V2-024/V2-033 cursor secret through the
established V2-029 upload Core composition.

**Architecture:** Extend only the closed V2-029 file-secret inventory and Core
launcher. Generate one purpose-bound secret in the disposable synthetic fixture,
mount it only into Core, and load it through the existing bounded file-secret
reader before starting the unchanged Core binary.

**Tech stack:** Node.js/TypeScript fixture tooling, POSIX shell, Docker Compose,
and the existing Go Core runtime.

---

## Goal and authority

Connect the existing V2-024/V2-033 catalog/parse cursor secret contract to the
established V2-029 upload Core composition. Current V2-029 Core startup creates
the accepted V2-033 parse reader whenever the upload runtime is configured, but
the V2-029 launcher does not mount or load
`ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET`. A freshly migrated synthetic stack
therefore reaches migration `202608030050` and then fails closed before Core
health with:

`ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET must be at least 32 bytes when the V2-033 parse reader is configured`

This plan supplies that already-required runtime secret. It does not add a
cursor codec, parse behavior, upload authority, catalog behavior, route,
OpenAPI operation, generated client, permission, feature flag, or migration.

## Foundation usage evidence

- Owning product/spec slice: V2-029 upload runtime composition.
- Foundation dependencies read: V2-004, V2-024, V2-033, and V2-050.
- Foundation owner for API/runtime/RLS: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Foundation owner for release evidence/gates: V2-001.
- Forbidden or deferred specs considered: V2-048 remains forbidden.
- Existing files/routes/gates extended: V2-029 file-secret loader, Compose
  secret inventory, synthetic fixture generator, and their focused tests.
- New foundation introduced: No.

## Owned files

- `docs/plans/V2-029/V2-029-00-plan-index.md`
- this plan and its execution capsule
- `infra/v2-029-upload-evidence/compose.yaml`
- `infra/v2-029-upload-evidence/compose.test.yaml`
- `infra/v2-029-upload-evidence/run-core-service.sh`
- `scripts/v2-029/upload-rc-contract.ts`
- `scripts/v2-029/upload-rc-synthetic-contract.ts`
- `scripts/v2-029/upload-rc-synthetic.ts`
- `scripts/v2-029/upload-rc-helpers.test.mjs`
- `scripts/v2-029/upload-rc-synthetic.test.mjs`
- `scripts/v2-029/upload-rc-stack.test.mjs`

Do not edit Core product behavior, migrations, V2-024/V2-033 source, routes,
OpenAPI, generated clients, or production/user data.

## Task 1: RED the missing secret delivery

- [ ] Extend the Core launcher test with a distinct synthetic cursor secret.
- [ ] Require the fake Core process to observe the exact secret only in
  `ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET`.
- [ ] Prove a missing, shorter-than-32-byte, multiline, or oversized secret fails
  before Core starts and that stderr never contains the value.
- [ ] Extend synthetic fixture/contract assertions so the new secret is generated,
  mode `0644` in the disposable external fixture like the existing Compose
  file secrets, included in the frozen fixture authority, and mounted only
  where required.
- [ ] Add `catalog_read_cursor_secret` to the exact
  `generatedFixtureFiles` expectation in
  `scripts/v2-029/upload-rc-synthetic.test.mjs`; assert its value differs from
  `upload_variant_origin_token`, every database password, and
  `migration_evidence_hash_salt`.
- [ ] Update the exact deployment-environment map and active Core secret-mount
  expectations in `scripts/v2-029/upload-rc-stack.test.mjs`, including both
  `validComposeModel()`'s fake Core secret list and the parsed active-Compose
  Core list. Require the new secret to be absent from unrelated service mount
  sets.
- [ ] Run through `zapna-cloud-worker`:

```powershell
node --experimental-strip-types --test `
  scripts/v2-029/upload-rc-helpers.test.mjs `
  scripts/v2-029/upload-rc-preflight.test.mjs `
  scripts/v2-029/upload-rc-synthetic.test.mjs `
  scripts/v2-029/upload-rc-stack.test.mjs
```

The first run must fail on the absent cursor-secret contract, not setup or zero
selection.

## Task 2: GREEN the established composition

- [ ] Add `catalog_read_cursor_secret` to the closed V2-029 deployment-secret map,
  synthetic filename map, and Core-only service mount list.
- [ ] Generate a cryptographically independent 48-byte synthetic secret. Require it
  to be distinct from database passwords, migration salt, upload origin token,
  and every other purpose-bound secret checked by the fixture.
- [ ] Declare the secret in base and synthetic Compose and mount it only into Core.
- [ ] In `run-core-service.sh`, use the existing bounded file-secret reader with a
  32-byte minimum and 128-byte maximum, export only
  `ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET`, clear the temporary shell variable,
  and fail with a generic secret-safe error.
- [ ] Implement the launcher addition exactly as:

```sh
zapna_catalog_read_cursor_secret=$(
  read_bounded_file_secret /run/secrets/catalog_read_cursor_secret 32 128
) || {
  printf '%s\n' "Catalog read cursor secret is invalid" >&2
  exit 78
}
export ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET=$zapna_catalog_read_cursor_secret
unset zapna_catalog_read_cursor_secret
```

- [ ] Never reuse the upload variant token, migration salt, database password, API
  key, or another purpose-bound secret.

## Task 3: Focused verification and live disposable proof

- [ ] Run the Task 1 Node command again through `zapna-cloud-worker`, followed by:

```powershell
corepack pnpm repo:spec
git diff --check
```

- [ ] Then use the accepted V2-029 synthetic lifecycle with candidate
`59f0ae82031145cbfd9b3df5e75736a5cda71631`:

```text
corepack pnpm v2-029:upload-rc-stack generate-test-secrets ...
corepack pnpm v2-029:upload-rc-stack test-up ...
```

Require:

- authority and migration one-shots exit `0`;
- Goose reaches `202608030050`;
- Core is healthy with startup route reconciliation passing;
- no secret value appears in command output, logs, reports, or Git;
- the retained test-only provider marker identifies the new synthetic stack.

Retain the healthy provider for V2-013 host composition. Do not run full or
unrelated repository suites.

## Independent review

A read-only Luna-max reviewer checks purpose separation, file permissions,
secret leakage, fail-closed startup, exact mount scope, synthetic authority
binding, absence of product behavior, and executable verification. Confirmed
P0-P2 findings are reproduced, repaired, reverified, and freshly reviewed.
P3 findings are recorded without blocking.

Acceptance is `APPROVE_SLICE_SCOPE` with no valid P0-P2 findings. V2-029 Plan
08 production evidence and Plan 09 production-readiness remain separate.
