# V2-013 Plan 08: Operator Import Host Composition

> **Execution contract:** use `V2-013-09` task by task, then complete
> `V2-013-10`. This plan connects accepted modules; it does not recreate them.

## Goal

Provide one disposable, loopback-only test host that composes the already
merged `/operator/imports` product chain and leaves it running for the user:

```text
upload -> scan -> parse/stage -> mapping -> validate/preview
       -> protected approval -> atomic apply -> catalog/stock confirmation
```

The host must run the actual generated-client dashboard against one Core
process and one tenant transaction boundary. The first walkthrough input is
`ITEMS NEW.xlsx` as `stock_sheet`.

## Audited baseline

- Candidate and `main`: `67a55eaddba5909cb68ee0c625abbf5df71b78cd`.
- Worktree: `C:\tmp\zapna-operator-host-auth-bridge`.
- Branch: `codex/operator-host-auth-bridge`.
- V2-004's accepted consumer audit permits caller-owned `BeginTx` and
  `CompleteStoredResponseTx`; no new idempotency authority is required.
- `services/core/cmd/core/operator_import_runtime.go` already composes V2-035,
  V2-025, V2-024, V2-068, V2-039, and V2-026 over the same Core pool.
- `services/core/cmd/core/main.go` already starts the V2-029 process scheduler,
  V2-033 parse worker, and V2-035 provider worker.
- V2-050 routes, OpenAPI, generated TypeScript client, and central runtime
  registration are merged. This plan edits none of them.
- V2-024's deferred staging attestations and legacy HTTP cutover remain a
  production-release gate, not a blocker for this in-process test host.

## Authority matrix

| Concern | Reused authority | Host responsibility |
| --- | --- | --- |
| Upload, scan, object storage | V2-029 | Start its synthetic provider stack and seed only scoped test guards. |
| Immutable import kind, parse/stage | V2-033 | Start the merged parse worker; never synthesize parse state. |
| Mapping and Gemini advisory results | V2-035 | Configure the merged worker/provider boundary; never publish from Gemini. |
| Approval, intent, ledger, atomic apply | V2-025 | Supply operator input and protected proof; never write product rows directly. |
| Catalog publishing | V2-024 | Use the in-process transaction seam already consumed by V2-025. |
| Stock locks/rebase | V2-068 | Use the existing in-process apply composition. |
| Session, capability, device, step-up | V2-026 | Create a disposable real Kratos/TOTP/device fixture and retain private proof state. |
| Routes, generated client, runtime | V2-050 | Configure the existing surface; add no route or client. |
| UI and deployment callbacks | V2-013 | Compose the loopback host and the three accepted callback types. |

## Closed ownership and security boundary

- The host binds only to `127.0.0.1` on the worker. A Windows tunnel may expose
  that loopback endpoint to the same user, but the credential-injecting proxy
  must never listen on a public interface.
- Every Docker/database target must carry the exact synthetic/test marker from
  its existing harness. Unknown, production, shared, or unlabeled resources are
  rejected before mutation.
- The V2-029 synthetic database is the single product database. The host asks
  the existing V2-026 retained-fixture seeding primitive to create only its
  two disposable actor/capability/device sets plus their shared store/outlet
  facts directly in
  that validated already migrated database; it does not copy rows between
  databases.
- V2-025 requires creator/approver separation. The host creates two distinct
  active `tenant_member` identities in the same tenant/store/outlet: a creator
  session for upload through row decisions and an approver session for
  protected approval/apply. Each has its own verified `operator_web` device,
  TOTP factor, Kratos session, private proof state, and exact non-wildcard
  capability rows. Two loopback proxy origins keep the bearer/device/factor
  material separated. The approver opens the same backend run through the
  server-issued `import_run_id`; no product state is copied into the browser.
- Before the integrated Core starts, the launcher quiesces only the exact
  marker-validated V2-029 synthetic Core that otherwise owns the same database
  workers. Startup failure restarts that original Core; retained success keeps
  it stopped until explicit host teardown restores it. Two schedulers/provider
  workers must never run against the same product database.
- No migration is run as the application login. The untracked
  `services/core/host_migrate_fixture.go` is rejected and removed before the
  implementation commit; it is not replaced.
- No blanket schema/table/function/sequence grant is allowed. Fixture inserts
  use the existing disposable owner/migrator authority and leave the runtime
  ACL/RLS matrix unchanged.
- The browser never receives a TOTP seed, reference-HMAC key, database URL,
  Gemini key, storage credential, raw prompt/response, or database authority.
- The bearer session and device proof remain transient. The host may serve
  them to the local browser only from a same-origin, no-store host endpoint.
- A server-side proof callback performs native Kratos TOTP after the challenge
  exists. It returns only the exact V2-026 current-session evidence reference.
  It must prove the Kratos session ID remains the challenge-bound session and
  that `authenticated_at` is later than challenge creation.
- If native Kratos reauthentication changes the session ID, the protected
  action lane stops. The implementation must not backdate evidence, change the
  action registry, insert a verification row, or weaken V2-026.
- V2-026 Plan 29 remains unchanged: its authentication fixture creates no
  V2-025 approval reference and approval/apply still fail closed when the
  independent V2-013 deployment-host callback is absent.
- Only after the human operator invokes the rendered approval action, the
  V2-013 deployment-host callback creates a deterministic operator-review
  attestation
  reference bound by a host-only HMAC to tenant, store, outlet, actor,
  import-run ID, expected run version, and preview hash. It is not seeded by
  the V2-026 fixture or created during stack startup. V2-025 remains the sole
  authority that validates protected approval, hashes/freezes the opaque
  reference, binds idempotency/replay, creates the apply ledger, and decides
  whether approval succeeds. Exact retries of the same tuple yield the same
  opaque reference; different tuples cannot reuse it.
- The host generates a separate random 32-byte run-local approval-attestation
  key; it never reuses the V2-026 reference key, step-up signer, Gemini key, or
  a browser value. Canonical HMAC material is the UTF-8, NUL-delimited sequence
  `v2-013.operator-review.v1`, tenant ID, store ID, outlet ID, actor ID,
  import-run ID, decimal expected run version, and lowercase preview hash.
  Encode the HMAC-SHA256 digest as unpadded base64url and emit exactly
  `approval:host_<digest>`. This satisfies the accepted V2-024
  `^approval:[A-Za-z0-9][A-Za-z0-9_-]{0,127}$` constraint without exposing the
  key or tuple. The actor field is always the distinct approver actor, never
  the creator.
- Real Gemini credentials, when present through the established worker secret
  path, stay backend-only. Missing real-provider authority does not permit
  exposing a key to the browser.

## Current prototype disposition

| Current path | Disposition |
| --- | --- |
| `apps/operator-dashboard/src/api-client.ts` and test | Keep the stock upload scope-header repair if focused tests prove parity with fresh produce. |
| `apps/operator-dashboard/src/auth/operator-access.ts` and bootstrap test | Keep `tenant_member` compatibility. Treat owner/operator as presentation only and require exact server capabilities for actions; do not invent backend authority. |
| `scripts/launch/v2-026-docker-evidence.ts` and test | Extend its existing retained real-operator fixture with a separate mode-0600 server-only proof handoff. |
| `scripts/launch/v2-013-operator-host-proxy.mjs` and test | Repair into the bounded same-origin host proxy and all three accepted callbacks. |
| `services/core/host_migrate_fixture.go` | Delete; the accepted V2-004 migration sequence and the migrated V2-029 database replace it. |
| `.codex-local/**` | Prototype evidence only. Do not commit; replace hard-coded commands with the tracked parameterized harness. |

## Execution order

1. RED the host contract, secret containment, target classification, callback
   behavior, and stock upload scope.
2. Prove native Kratos TOTP can freshen the retained challenge-bound session.
3. Implement the parameterized stack assembler by invoking the accepted
   V2-029 and V2-026 harnesses.
4. Start one integrated Core over the V2-029 database with V2-026 Kratos
   configuration and the merged operator-import runtime enabled.
5. Seed the exact disposable auth/scope/guard rows; assert row counts and
   tenant IDs without printing secret material.
6. Start the dashboard and loopback proxy; prove session bootstrap.
7. Execute the real workbook flow, using only dashboard or generated-client
   operations, until the V2-024 catalog/stock confirmation is read back.
8. Run `V2-013-10` independent review, repair confirmed P0-P2 findings, and
   leave the reviewed host running.

## Non-goals

- No new product service, route, OpenAPI operation, generated client, runtime
  module, schema, migration, auth role, capability, idempotency ledger, catalog
  writer, stock writer, or HTTP apply path.
- No V2-024 Plan 12B legacy cutover or production rollout claim.
- No public deployment, push, pull request, production data, or cache pruning.
- No claim that full V2-013 or all of Zapna is production ready.

## Acceptance

- A fresh disposable run can be assembled without the rejected migration
  helper and without broad grants.
- Exactly one Core owns upload/parse/mapping/import workers for the product
  database throughout startup, retained hosting, failure rollback, and
  teardown.
- The real V2-026 `tenant_member` session bootstraps with the exact required
  capabilities and verified `operator_web` device for both creator and
  approver, and V2-025 proves their actor IDs are distinct.
- Upload transfer, scan, parse, mapping, validation, approval, atomic apply,
  and published confirmation are all server-confirmed after refresh.
- Protected actions consume fresh challenge-bound TOTP evidence and one-use
  step-up tokens; no security contract is bypassed.
- No secret appears in source, HTML, logs, safe evidence, API responses,
  screenshots, or the frontend bundle.
- Focused cloud-worker tests, the live workbook walkthrough, and independent
  Luna-max review are clear.
- The worker and host remain running because the current user explicitly wants
  to test them.
