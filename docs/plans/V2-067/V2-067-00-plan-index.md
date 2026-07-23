# V2-067 Customer Context Core Plan Index

> **For agentic workers:** REQUIRED SUB-SKILL: use `subagent-driven-development`
> or `executing-plans`, `using-git-worktrees`, `ponytail:ponytail` at `full`,
> `codebase-design`, `domain-modeling`, `golang-database`, `golang-security`,
> `golang-testing`, `zapna-with-tenant`, `zapna-idempotency-pattern`,
> `zapna-india-otp-dlt`, `zapna-pii-scrubber-india`, and
> `verification-before-completion`. All Go, Node, database, and Docker commands
> run through `scripts/worker.ps1`; local commands are limited to source
> inspection, editing, and Git.

**Goal:** Publish the smallest stable V2-067 customer/profile/address/selection/
receiver core needed by V2-068 without creating a second identity, OTP, route,
serviceability, order, or runtime authority.

**Architecture:** One deep `services/core/internal/customercontext` module
accepts a V2-026-authenticated customer context and publishes typed facts. Two
additive V2-067 migrations own forced tenant-and-customer-actor RLS
persistence: the first owns customer/profile/address/selection rows; the
second owns insert-only receiver snapshots. HTTP, OpenAPI, generated clients, central runtime wiring,
V2-068 composition, rider reveal, and account-deletion retention composition
remain explicit later adapters.

**Tech Stack:** Go 1.26.4, pgx v5, PostgreSQL 16.8, Goose v3, existing V2-004
tenant/audit/idempotency modules, existing V2-026 auth/phone modules, standard
library validation, table-driven and real-role integration tests.

---

## Planning Baseline

- Base branch: `main`
- Base commit: `56768a6d9f083856ebf7c8268f8af26c46a4cd1b`
- Planning branch: `codex/v2-067-customer-address-plans`
- Planning worktree:
  `C:\Users\Joel\.config\superpowers\worktrees\Zapna-v3-master\V2-067-customer-address-plans`
- Plan directory: `docs/plans/V2-067`
- The worktree was created at the exact base because it did not previously
  exist. The main checkout's untracked
  `docs/plans/phase1-dependency-wave-router.md` is user-owned source input and
  is not copied, changed, or committed by this plan set.

## Foundation Usage Evidence

- Owning product/spec slice: V2-067 customer context, Wave 2.3.
- API/runtime/RLS owner: V2-004.
- Auth/session/OTP/capability/audit-policy owner: V2-026.
- Route lifecycle/OpenAPI/generated-client owner: V2-050.
- Serviceability/provider-normalization owner: V2-014.
- Cart/quote/order owner: V2-068.
- Release evidence owner: V2-001.
- Forbidden/deferred specs: V2-048; unmerged V2-068; live V2-011 MSG91;
  V2-010 UI; V2-014/V2-070 Google composition; V2-028 rider reveal; completed
  order/delivery retention integration.
- Existing foundations extended: `authstepup.AuthContext`,
  `authstepup.IndiaPhoneNormalizer`, `db.WithTenant`, `audit.RequiredWriteTx`,
  `idempotency.PostgresStore`, and the existing object-hidden problem behavior.
- New foundation introduced: No.

## Source And Ownership Findings

| Concern | State at the pinned base | Plan decision |
| --- | --- | --- |
| Customer actor identity | Exists in `auth_actor_identity`; V2-026 publishes `authstepup.AuthContext` and `ActorTypeCustomer` | `customer_actor_id` is the V2-026 `actor_id`; no V2-067 auth/customer-account ID |
| Session/OTP authority | Exists under `internal/authstepup`, including Kratos context, session revocation, enumeration defenses, India phone normalization | Import and validate V2-026 facts; never implement session, challenge, OTP, MSG91, or capability policy |
| Profile/address/selection/receiver core | No owning module or tables found on the pinned base | Create only `internal/customercontext` and the two reserved migrations |
| Tenant/RLS | `db.WithTenant` sets transaction-local tenant/request/actor context; base tables use forced RLS | Every V2-067 policy requires both the transaction tenant and customer actor, RLS is enabled/forced, and every query repeats customer ownership |
| Audit/privacy | V2-004 transactional audit writer and V2-026 safe auth audit fields exist | Mutations and protected reads fail closed on audit failure and never place PII in audit fields |
| Idempotency | One V2-004 `idempotency_record` framework exists | Use it transactionally; do not add a V2-067 dedupe table |
| Deletion/retention | V2-026 has protected-action policy, but completed order/delivery retention authority is not merged | Schema permits later minimization; no account-delete execution in this tranche |
| V2-004 migration authority | Current remediation is unmerged and unverified | Product migration execution is forbidden until that remediation is merged and verified |

## Branch, Worktree, And Migration Inventory

- No pre-existing V2-067 branch, worktree, module, table, migration, test, or
  plan was found at the pinned base.
- The registered V2-068 worktree is clean and contains no consumable V2-068
  implementation; no commit or file from it is a prerequisite.
- The V2-004 migration-authority implementation worktree is clean at the same
  base. A separate V2-004 remediation-planning worktree contains unmerged
  planning documents, including its migration-authority repair route; those
  documents are read-only evidence, not an implemented prerequisite.
- Existing committed migrations end at
  `202607200071_v2_071_fulfilment_windows.sql`.
  `202607200068` remains reserved to V2-068 and is never reused.
- The knowledge-graph project for this exact worktree is
  `C-Users-Joel-.config-superpowers-worktrees-Zapna-v3-master-V2-067-customer-address-plans`;
  its full index recorded 35,834 nodes and 127,346 edges at the planning
  baseline.

## Domain Language

- **Customer reference:** `(tenant_id, customer_actor_id)` where
  `customer_actor_id` is an active V2-026 customer actor.
- **Profile facts:** English (`language_code = "en"`) display name and canonical
  `+91` E.164 phone used as contact/profile data, never as a second login
  authority.
- **Confirmed address version:** immutable structured Indian address text,
  pincode, E6 latitude/longitude, confirmation reference, confirmation time,
  and positive version under a stable address ID.
- **Selected address facts:** one customer's current address ID, immutable
  address-version ID/version, and monotonic selection version.
- **Receiver snapshot:** private insert-only alternate receiver material plus
  the already selected immutable address-version reference. The published fact
  is only the opaque snapshot/address/version/selection identity and
  `alternate_receiver = true`; there is no raw lookup, public read route, or
  rider reveal path in this tranche.
- **Minimization:** a later retention-authorized transition that clears direct
  identifiers while preserving the minimum opaque transaction facts. It is
  not ordinary editability.

## Exact Migration Reservations

| ID | File | Owner | Starts only after |
| --- | --- | --- | --- |
| `202607230067` | `services/core/migrations/202607230067_v2_067_customer_context.sql` | Plan 03 | V2-004 migration-authority remediation is `MERGED_VERIFIED`; Plan 02 approves |
| `202607230167` | `services/core/migrations/202607230167_v2_067_receiver_snapshot.sql` | Plan 05 | Migration `202607230067` and Plan 04 approve |

`202607200068` is V2-068-owned and forbidden. Before either V2-067 migration is
created or merged, scan every registered worktree for both reserved IDs. More
than one matching path, a different owner, or an unreviewed V2-004 authority
state blocks execution.

## Ordered Plans And Merge Route

| Order | Plan | Result | Parallelism |
| --- | --- | --- | --- |
| 1 | `V2-067-01-facts-and-validation.md` | Pure customer/address/selection/receiver types, validation, and PII-free contract fixture | Starts now; no migration |
| 2 | `V2-067-02-facts-review.md` | Independent identity/source/privacy review | After 01 |
| 3 | `V2-067-03-profile-address-store.md` | First migration plus tenant-safe profile/address/selection store | After V2-004 blocker clears and 02 approves |
| 4 | `V2-067-04-store-review.md` | Independent auth/RLS/privacy/database review | After 03 |
| 5 | `V2-067-05-module-and-receiver-snapshot.md` | Second migration and deep idempotent/audited module interface | After 04 |
| 6 | `V2-067-06-bounded-core-review.md` | Terra plus distinct Luna reviews and bounded tranche verdict | After 05 |
| later | `V2-067-07-later-integrations.md` | Explicit, non-executable-until-prerequisites integration route | Never part of Wave 2.3 core |

Plans 01, 03, and 05 have disjoint created files and separate commits. Review
plans are read-only. Merge in numeric order with no squash so each approved
slice remains independently revertible. No V2-068 worktree commit is merged or
cherry-picked into this branch.

## Collision Map

| Shared surface | Wave 2.3 owner | Collision rule |
| --- | --- | --- |
| `services/core/migrations` | Plans 03/05 only, exact reserved files | Serialize after V2-004 remediation; scan all worktrees |
| `internal/customercontext` | V2-067 only | Files are disjoint by plan; no other module copies its rules |
| `internal/authstepup` | V2-026 | Read/import only; no edits |
| `internal/db`, SQLC output, `sqlc.yaml` | V2-004/shared | Forbidden in this tranche |
| `internal/api`, `internal/httpserver`, `cmd/core` | later Plan 07 | Forbidden in Plans 01-06 |
| OpenAPI and generated TypeScript | V2-050/later Plan 07 | Forbidden in Plans 01-06 |
| V2-068 cart/quote/order paths | V2-068 | Facts only; integration deferred |
| observability registry/dashboard/runbook | later runtime integration | Core emits bounded existing telemetry only; no central file edits |

## Stable Problems And Retry Contract

The module returns typed errors with these exact codes:

- `customer_context.identity_required`
- `customer_context.identity_not_customer`
- `customer_context.tenant_mismatch`
- `customer_context.profile_invalid`
- `customer_context.profile_version_conflict`
- `customer_context.address_invalid`
- `customer_context.address_not_found`
- `customer_context.address_version_conflict`
- `customer_context.address_not_confirmed`
- `customer_context.selection_not_found`
- `customer_context.selection_version_conflict`
- `customer_context.receiver_invalid`
- existing `idempotency.in_progress`
- existing `idempotency.key_reuse`
- `system.internal`

Validation, hidden/not-found, and expected-version conflicts are not retried.
Serialization/deadlock/connection failures are retryable only with the same
idempotency key and canonical request hash. A failed transaction never
completes its idempotency record or writes an accepted audit. Exact replay
returns the original opaque IDs/versions; stored idempotency responses never
contain names, phones, address text, pincode, or coordinates.

## Privacy, Deletion, And Disclosure Boundary

- Raw profile/address/receiver data is permitted only in the owning tables and
  in memory while serving an authorized mutation. The profile phone is a
  V2-067-owned contact/display copy derived from a V2-026 normalized
  authenticated phone; it is never an identity, session, OTP, lookup, or
  phone-change authority.
- Logs, metrics, traces, analytics, notifications, audit safe maps, fixtures,
  review packets, command ledgers, and evidence contain no receiver name,
  receiver phone, structured address text, pincode, latitude, or longitude.
- Static fixtures contain opaque UUIDs, versions, presence booleans, and safe
  decision codes only. Privacy tests construct synthetic sensitive values in
  memory and use non-echoing assertions.
- Audit entries use hashed actor identity and safe IDs/versions, plus
  `privacy_class = "restricted_customer_context"`.
- No raw receiver lookup/reveal interface is exported. The Plan 05 create
  result publishes only opaque IDs/versions and the alternate-receiver
  boolean until V2-028 order assignment and delivery interval facts exist.
- Rider reveal requires exact assigned rider, pickup-complete lower bound, and
  delivered/failed/cancelled upper bound; each reveal is audited and terminal
  state purges cache. Plan 07 records this invariant but cannot implement it.
- Account deletion cannot execute until completed order/delivery retention
  decisions are merged. The bounded schema supports later nulling/minimization,
  but Plans 01-06 expose no deletion command and claim no deletion completion.

## Verification Discipline

Implementation plans use focused RED/GREEN commands and affected-package gates
only, all through `scripts/worker.ps1 run -RemoteCommand`. The root coordinator
owns one final required implementation gate after all prerequisites exist.
Reviewers reuse recorded evidence and run only focused reproductions for
confirmed P0-P2 findings.

For this planning-only branch, run only:

```powershell
scripts/worker.ps1 start
scripts/worker.ps1 run -RemoteCommand 'corepack pnpm repo:spec --report json'
scripts/worker.ps1 run -RemoteCommand 'corepack pnpm repo:docs --report json'
scripts/worker.ps1 stop
scripts/worker.ps1 status
git diff --check
```

Expected: both remote documentation/specification gates exit `0`, final worker
status is exactly `TERMINATED`, and local `git diff --check` exits `0`. Do not
run repository, Go, Docker, provider, OTP, or app suites while planning.

## Bounded Completion Condition

Wave 2.3 is implementation-complete only when Plans 01-06 are merged and
reviewed, both migrations were executed under the verified V2-004 authority,
the module publishes authenticated profile/confirmed-address/selection/
receiver-snapshot facts, and no valid P0-P2 remains. That is a slice-scope
statement only. It is not V2-067 full-spec completion and never authorizes
`APPROVE_PRODUCTION_READY`.
