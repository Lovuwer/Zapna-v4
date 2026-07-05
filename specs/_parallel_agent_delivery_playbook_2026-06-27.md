# Parallel Agent Delivery Playbook

Generated: 2026-06-27

Status: research and delivery-planning playbook only. This file does not
supersede numbered specs and does not claim production readiness.

Companion documents:

- `specs/_mvp_merged_spec_set.md`
- `specs/_oss_repository_research_addendum_2026-06-27.md`
- `specs/_oss_repository_integration_report_2026-06-27.md`

## Intent

Use many agents to finish Zapna specs faster without turning the codebase into
an unmergeable, bug-prone swarm. The key is not "more agents everywhere." The
key is:

1. Freeze shared contracts first.
2. Give each worker a small owned package.
3. Let workers build fake-backed slices in parallel.
4. Keep generated artifacts, registries, migrations, and route/event names under
   a small number of stewards.
5. Require verification gates before merge.

No process can guarantee zero bugs. This playbook is designed to reduce bug
probability by making ownership, dependencies, stop conditions, and tests
explicit.

## Parallel Research Split

Five read-only agents researched independent implementation lanes.

| Lane | Specs | Main output |
|---|---|---|
| Foundation/API/events/readiness | V2-001, V2-004, V2-023, V2-050, V2-051 | Critical path, contract stewardship, route/event/codegen gates |
| Security/auth/flags/audit/upload | V2-026, V2-048, V2-052, V2-029 | Auth context, default-off flags, safe audit, upload ownership |
| Catalog/search/import/AI mapping | V2-018, V2-024, V2-025, V2-033, V2-035 | Runtime sequence and split points for import-to-search |
| Customer/operator/onboarding/QR | V2-010, V2-013, V2-017, V2-037, V2-064 | UI/package split, generated-client discipline, QA harness |
| Provider/integration heavy work | V2-014, V2-032, V2-012, V2-003 | Maps, Razorpay, BYO wording, reservation/payment boundaries |

## Core Thesis

Zapna can run many agents safely only after Wave 0 contracts are in place. The
first parallelism should be between stewards, not feature builders:

- contract/codegen steward
- migration steward
- registry steward
- security/privacy steward
- QA/fixture steward

Once those lanes establish contracts, feature workers can proceed in parallel
against typed interfaces, fakes, fixtures, and default-off flags.

## Non-Negotiable Sequencing

These dependencies must stay sequential even in a parallel-agent build.

| Must land first | Unblocks | Why |
|---|---|---|
| V2-001 repo/toolchain/CI conventions | Everyone | Agents need common commands, output formats, dependencies, and ownership rules. |
| V2-004 Go API/RLS/idempotency base | Backend workers | Tenant access, `withTenant`, problem envelope, audit hooks, and idempotency must be common. |
| Migration convention and reserved ranges | DB workers | Prevents migration conflicts and enum/table drift. |
| V2-050 OpenAPI/codegen path | UI/API workers | Prevents hand-written clients and route shape drift. |
| Route, flag, action, error, event, fixture registries | Feature workers | Prevents stringly-typed collisions across packages. |
| V2-051 event schema skeleton | Event producers | Event names and payload versions need owners before producers emit them. |
| V2-026 `AuthContext` and protected-action registry | Admin/support/high-risk routes | Prevents every package inventing its own permission checks. |
| V2-052 safe audit writer | Mutating routes | State changes must fail closed if audit cannot be written. |
| V2-048 flag evaluator/default-off seed policy | Provider and risky features | New behavior must ship disabled until gates pass. |
| V2-029 upload kinds and scan-clean proof | Import/catalog workers | Downstream packages should consume `upload_id`, never object keys. |
| Razorpay/PhonePe alignment | Payment route/client workers | Avoids generated clients and registries encoding the wrong provider. |
| QR route ownership | Customer/operator QR workers | Separates `/store-suggestion/:suggestionId` from canonical `/store/select`. |
| Catalog import source taxonomy | Catalog/import workers | Prevents V2-024 and V2-025 enum mismatch from becoming code. |

## Safe Parallelism After Wave 0

Once contracts and shared stewards exist, these lanes can run in parallel:

| Parallel lane | Can run concurrently with | Shared contracts consumed |
|---|---|---|
| CI/security gates | Core API, DB tenant, codegen | V2-001 gate output schemas |
| Core API health/OpenAPI shell | DB tenant helpers | Huma route metadata convention |
| Auth token/step-up helpers | Flags, audit, upload storage | `AuthContext`, action registry |
| Flags evaluator | Audit writer, upload storage | typed flag registry |
| Audit safe writer | Auth, flags, upload API | event/audit safe payload rules |
| Upload storage/API | Upload scan/process, UI upload shell | upload kind seeds and scan state model |
| Catalog foundation | Parser/staging, fake mapping | source taxonomy and catalog helper contract |
| Parser/staging | Catalog foundation, fake AI mapping | V2-029 scan-clean proof and V2-033 DTO |
| Fake AI mapping/profile | Deterministic validators | target allowlist and staging snapshots |
| Search projection fake | Catalog foundation | V2-024 event/source version shape |
| Customer app shell | Operator shell, QA harness | generated clients and fixture schema |
| QR backend | Customer QR UI, operator QR panel | signed URL, event, route, flag contracts |
| Location providers | Polygon editor UI | fake provider fixtures, no-live-egress policy |
| Razorpay fake adapter | Reservation boundary | fake `PaymentHandoffV1`, default-off payment flags |
| QA harness | All feature lanes | route-state and fixture ownership rules |

## Work Package Matrix

Each row is a bounded agent package. A worker should own only the listed module
family and should stop rather than guessing across package boundaries.

| WP | Package | Primary specs | Owned area | Inputs | Output | Stop condition |
|---|---|---|---|---|---|---|
| WP0 | Delivery coordinator | all | worktree/branch board, owner matrix, merge order | all specs/reports | task graph, assignments, integration checklist | any package lacks owner or gate |
| WP1 | Repo/release foundation | V2-001 | root workspace config, `.github/**`, release manifests | V2-001, OSS reports | report-only CI, dependency/license/SBOM gates | schemas/examples validate |
| WP2 | Core API shell | V2-004, V2-050 | `services/core/internal/http/**`, `internal/api/**` | route metadata contract | chi/Huma base, problem envelope, health/OpenAPI | stable OpenAPI emitted |
| WP3 | DB/tenant/idempotency | V2-004 | `internal/db/**`, migrations, sqlc | migration range | `withTenant`, RLS, idempotency, audit/webhook/rate tables | real Postgres RLS/idempotency tests pass |
| WP4 | Contract/codegen steward | V2-050 | OpenAPI snapshots, generated TS clients, Redocly/Spectral/oasdiff | Huma source routes | deterministic generated clients and drift gates | clients compile; no hand edits |
| WP5 | Event steward | V2-051 | `contracts/events/**`, event registry, publisher helper | V2-004 tenant/idempotency | schema registry and validate-only dispatcher | event fixtures pass |
| WP6 | Readiness gate runner | V2-023 | launch scripts, waiver policy, evidence templates | CI/evidence artifacts | gate runner and fail-closed GO model | placeholders rejected for GO |
| WP7 | Observability steward | V2-001, V2-023, V2-052 | metrics/tracing/log redaction helpers | safe payload rules | low-cardinality metrics and PII denylist | no tenant/customer/provider IDs as labels |
| WP8 | Auth context and step-up | V2-026 | `internal/auth/**`, action registry, token guard | V2-004 base | `AuthContext`, authorizer, JOSE step-up proof | revoked/expired/freshness tests pass |
| WP9 | Feature flags | V2-048 | `internal/flags/**`, SDK parity fixtures | typed registry | Postgres-backed evaluator and default-off core flags | Go/TS parity vectors pass |
| WP10 | Audit safe writer | V2-052 | `internal/audit/**`, safe-field validator | V2-051 event rules | append-only audit writer, fail-closed mutation hook | unsafe fields rejected |
| WP11 | Retention dry-run | V2-052 | `internal/retention/**`, legal-calendar fixtures | audit writer | classify API and dry-run retention decisions | no destructive action without approval |
| WP12 | Upload storage/API | V2-029 | `internal/uploads/api`, `storage`, upload migrations | upload kinds | request/finalize/read/download for MVP kinds | no signed URL/object key persistence |
| WP13 | Upload scan/process | V2-029 | `internal/uploads/scan`, `process`, image/scanner adapters | WP12 upload states | MIME sniff, ClamAV lane, EXIF strip, quarantine | no `ready` before scan clean |
| WP14 | Catalog foundation | V2-024 | `internal/catalog/**`, catalog migrations/sqlc | source taxonomy | canonical tables, RLS, mutation helper | helper fixtures pass |
| WP15 | ERP parser/staging | V2-033, V2-032 | `internal/erpimport/**`, parser fixtures | V2-029 scan-clean proof | CSV/XLSX staging rows, digests, parser errors | no canonical writes or live ERP surfaces |
| WP16 | AI mapping/profile | V2-035 | `internal/erpmapping/**`, fake provider | staging snapshots, target allowlist | proposal/review/profile activation | live provider flags off |
| WP17 | Import/moderation/apply | V2-025 | `internal/catalog/imports/**`, validators, dedup fixtures | active profile, catalog helper | dry-run/apply ledger, quarantine, moderation | canonical apply waits for helper/event gates |
| WP18 | Search projection | V2-018 | `internal/catalog/search/**`, Meili adapter/fake | V2-024 events/source versions | outbox, shadow docs, rebuild/DLQ, fallback API | Meili disabled until log canary |
| WP19 | Customer app foundation | V2-010 | `apps/customer-app/**` | generated client/route registry | Expo shell, auth guards, disabled states | mobile smoke, no raw HTTP |
| WP20 | Customer QR explicit choice | V2-010, V2-064 | customer QR screens/hooks | QR suggestion contract | confirm/skip/choose-another/undo UX | non-confirm paths never mutate preference |
| WP21 | Operator dashboard foundation | V2-013 | `apps/operator-dashboard/**`, web shell | route/capability fixtures | dense shell, guards, Storybook route states | axe/long text/zoom gates pass |
| WP22 | Operator QR panels | V2-013, V2-064 | operator QR campaign pages | aggregate QR clients | campaign list/create/print/analytics states | no raw touch/customer/order exposure |
| WP23 | BYO onboarding backend | V2-017, V2-037 | `internal/onboarding/**`, BYO state workers | upload/mapping/apply fake contracts | Act 1-6 state machine and rollback gates | tenant cannot become orderable without gate |
| WP24 | BYO wizard UI | V2-037 | onboarding routes/grids | generated BYO clients | upload, mapping, dry-run, signoff UI | keyboard/long column/error-focus gates pass |
| WP25 | QR backend | V2-064 | `internal/qr/**`, public `/s/{code}` route | signing/flag/event contracts | signed URLs, campaigns, touches, suggestions | forged/expired/suspended codes fail early |
| WP26 | Location authority | V2-014 | `internal/location/domain`, spatial migrations | PostGIS/H3 rules | zones, versions, quotes, `ST_Covers` authority | no H3/cache authority |
| WP27 | Location providers | V2-014 | `internal/location/providers/{mappls,osrm}` | provider fake harness | fake Mappls/OSRM, parser tests, no-demo-url lint | no live egress needed |
| WP28 | Polygon editor | V2-014, V2-013 | operator service-area editor | location APIs/MSW | mock-backed editor and vertex-table fallback | no map token required for basic validation |
| WP29 | Razorpay core | V2-012 | `internal/payments/razorpay`, webhook route | payment alignment, raw webhook support | fake/sandbox adapter, ledger, refund idempotency | no live credentials or live money |
| WP30 | Reservation boundary | V2-003, V2-012 | `internal/commerce/checkout`, saga tests | fake payment handoff | order-before-payment and active reservation guard | no provider order before durable order |
| WP31 | QA harness | all active MVP | `packages/test-fixtures`, Storybook, E2E, axe/MSW | fixture owner matrix | visual/a11y/mobile/stale-state suites | production smoke proves no mock leakage |

## Wave Plan

### Wave 0: Contracts And Stewards

Goal: create the shared rails before feature agents run.

Parallel agents:

| Agent | Task |
|---|---|
| Contract/codegen steward | Set route metadata, OpenAPI generation, generated-client ownership, query-key factory rules. |
| Migration steward | Reserve migration ranges, enum-change policy, expand-only convention, rollback notes. |
| Registry steward | Freeze route, flag, action, event, problem-code, upload-kind, source-type, QR, and payment names. |
| Security/privacy steward | Define redaction denylist, audit safe fields, no-raw-payload lint rules, default-off invariant list. |
| QA/fixture steward | Define fixture IDs, route-state matrix, golden fixture naming, Playwright/axe/MSW conventions. |

Exit gates:

- no unresolved owner for generated clients, migrations, registries, or fixtures
- Razorpay/PhonePe cleanup plan exists before payment routes
- QR route ownership is explicit
- catalog import source taxonomy is explicit
- upload MVP kinds are explicit
- all new provider/search/payment/live behavior has default-off flags

### Wave 1: Foundation Packages

Goal: land the common runtime base and fake-backed service boundaries.

Parallel groups:

| Group | Packages |
|---|---|
| Platform base | WP1, WP2, WP3, WP4, WP5, WP6, WP7 |
| Security base | WP8, WP9, WP10, WP11 |
| Upload base | WP12, WP13 |
| Location/provider base | WP26, WP27 |
| UI skeletons | WP19, WP21, WP31 |

Exit gates:

- core API emits stable OpenAPI
- generated TS clients compile
- RLS/idempotency tests pass
- audit writer fails closed
- flags default off and parity vectors pass
- upload cannot reach `ready` before scan clean
- provider tests run without live credentials
- UI smoke uses generated clients or MSW fixtures only

### Wave 2: Vertical MVP Slices

Goal: build fake-backed end-to-end product slices without production activation.

Parallel groups:

| Slice | Runtime path |
|---|---|
| Import-to-catalog | upload scan-clean -> parser/staging -> fake mapping -> profile activation -> deterministic dry-run/apply -> catalog event |
| Search | catalog event -> search shadow doc -> fake/Postgres projection -> customer/operator read |
| QR | campaign -> signed public route -> touch/suggestion -> explicit customer decision -> aggregate operator panel |
| Serviceability | PostGIS zone/version -> fake OSRM quote -> QR/discovery eligibility -> support-safe diagnostics |
| Payments deferred/sandbox | reservation boundary -> Razorpay fake/sandbox order -> raw webhook ledger -> refund idempotency |
| Onboarding | tenant/outlet -> QR evidence -> BYO review -> Act 6 gate -> rollback/status views |

Exit gates:

- every slice has fake-provider CI tests
- every mutating endpoint has idempotency tests
- no raw ERP rows, provider payloads, signed URLs, object keys, phone, OTP, address, GSTIN/PAN, or payment details in logs/events/metrics/support
- UI has accessibility, visual, long-text, stale-state, and explicit-choice tests
- search is proven non-authoritative
- QR cannot override serviceability or canonical store selection
- payments cannot move live money

### Wave 3: Hardening And Launch Evidence

Goal: turn fake-backed slices into reliable, reviewable release candidates.

Parallel groups:

| Group | Hardening focus |
|---|---|
| Reliability | crash/replay, lease concurrency, DLQ/rebuild, idempotency storms |
| Security/privacy | PII scans, audit safe-field enforcement, support-case gates, redaction lint |
| Provider safety | no-live/no-demo lint, sandbox smoke, provider outage fail-closed tests |
| UI quality | Playwright/axe/mobile smoke, screenshots, 200 percent zoom, long text, reduced motion |
| Readiness | CUE/OPA gates, evidence hashing, waiver policy, rollback drills, smoke artifacts |
| Integration | regenerate clients once, run full contract suite, merge wave branches in dependency order |

Exit gates:

- no Wave 0 alignment blocker remains open for the activated slice
- release evidence is generated, hashed, scrubbed, and owned
- readiness GO path rejects placeholders
- rollback drill exists for every live/provider-facing slice

## Shared Artifact Ownership Rules

| Shared artifact | Owner | Worker rule |
|---|---|---|
| Generated TS clients | contract/codegen steward | never hand-edit; request regeneration at integration checkpoint |
| OpenAPI snapshots | contract/codegen steward | feature workers edit Huma source routes only |
| Migrations | migration steward plus package owner | reserve ranges; never edit merged migration files |
| Enums | registry/migration steward | no ad hoc enum mutation without owner approval |
| Event schemas | event steward | own by event type; active schema bytes immutable |
| Feature flags | flags steward | use typed constants; default off; never weaken invariants |
| Protected actions | auth steward | no handwritten action strings |
| Audit payload shapes | audit/security steward | safe fields only; no raw free text or sensitive IDs |
| Upload object keys/buckets | upload steward | downstream stores `upload_id` only |
| Query keys | UI contract steward | use factories; no raw array keys in components |
| Fixtures | QA steward plus domain owner | append new versioned fixtures; do not rewrite shared fixtures mid-wave |
| CI workflows/lockfiles | repo/release steward | changes require coordination and isolated verification |
| Payment provider names/routes | payment alignment steward | Razorpay canonical; PhonePe legacy cleanup before generated payment clients |

## Merge And Review Model

1. Workers branch from the current integration base or separate worktree.
2. Each worker owns one package and one narrow behavioral slice.
3. Workers write tests and fixtures before implementation where possible.
4. Workers do not run codegen unless assigned as steward.
5. Coordinator waits for a lane batch, reviews summaries, then integrates in
   dependency order.
6. Stewards regenerate shared artifacts once per checkpoint.
7. Integration reviewer runs package tests plus cross-package gates.
8. Security/privacy reviewer checks redaction, flags, audit, provider defaults,
   and no-secret/no-live behavior before merge.

Recommended merge order:

1. Repo/release and CI report-only gates
2. Core API, DB/tenant/idempotency, migration conventions
3. Contract/codegen, event registry, readiness skeleton
4. Auth, flags, audit, retention
5. Upload storage and scan-clean
6. Catalog foundation and parser/staging
7. AI mapping/profile, import/moderation/apply
8. Search projection
9. QR/backend/location/serviceability
10. Customer/operator/onboarding UI
11. Razorpay fake/sandbox and reservation boundary
12. QA hardening and readiness evidence

## Bug-Prevention Gates

| Gate | Applies to | Required checks |
|---|---|---|
| RLS isolation | all tenant data | cross-tenant deny, hidden-object 404, no `BYPASSRLS` |
| Idempotency | all mutating endpoints/workers | first/replay/conflict/concurrent/storm tests |
| Audit fail-closed | all state changes | mutation aborts if required audit fails |
| Feature default-off | risky/new/provider behavior | prod defaults false, stale/unknown high-risk flags fail closed |
| Redaction | logs, audit, traces, metrics, events, support | deny raw phone, OTP, token, signed URL, object key, address, provider payload, ERP row |
| Upload safety | upload/import/catalog | MIME sniff beats declared type, scan-clean required before ready, no object key persistence |
| Parser determinism | CSV/XLSX/import | golden fixtures for formulas, invalid money/quantity, duplicates, PII rejection |
| AI safety | V2-035 | fake provider in CI, no RAG/web/tools/write access, provider flag default off, promptfoo/eval fixtures |
| Search non-authority | V2-018 | stale search cannot checkout/apply; Postgres fallback and catalog re-read pass |
| Provider fake | maps/payments/AI/upload | CI passes without live credentials or public demo endpoints |
| Razorpay webhook | V2-012 | raw-body signature before parse, duplicate/hash-mismatch/replay tests |
| Money movement | V2-012/V2-003 | live flags off, no provider order before durable order/reservation, manifest required |
| QR explicit choice | V2-064/V2-010 | skip/dismiss/choose-another do not mutate preference; confirm calls canonical mutation only |
| UI accessibility | web/mobile UI | Playwright + axe, keyboard, focus return, 200 percent zoom, long text |
| Generated drift | API/UI/event | OpenAPI lint, oasdiff, generated TS compile, no manual generated edits |
| Readiness evidence | V2-023 | hashes, scrubbed artifacts, non-waivable gates, rollback drill, placeholder rejection |

## Agent Dispatch Rules

Use these rules when creating worker prompts:

1. One agent gets one package, not "all backend" or "all UI."
2. Give exact owned paths and exact forbidden paths.
3. Name the upstream contracts it consumes.
4. Name the generated artifacts it must not edit.
5. Name stop conditions before implementation starts.
6. Require tests for success, denial, replay, stale state, and forbidden paths.
7. Require fakes for provider paths.
8. Require default-off flags for provider/live/risky behavior.
9. Require changed files, verification commands, and remaining gates in the
   worker final note.
10. Stop rather than guessing when a shared contract is missing.

## Generic Worker Prompt Template

```markdown
You are a bounded worker agent in a separate Zapna worktree.

Package: <WP name>
Owned paths:
- <exact path 1>
- <exact path 2>

Do not edit:
- generated clients or OpenAPI snapshots
- migrations outside your assigned range
- shared registries unless explicitly assigned
- shared UI primitives/tokens unless explicitly assigned
- live credentials, provider settings, or unrelated specs/modules

Read first:
- specs/_mvp_merged_spec_set.md
- specs/_oss_repository_integration_report_2026-06-27.md
- specs/_parallel_agent_delivery_playbook_2026-06-27.md
- specs/<relevant numbered specs>

Inputs:
- <upstream contracts, flags, event schemas, fixture IDs>

Build:
- <specific behavior slice>
- Use typed constants, generated clients, fakes, and fixtures.
- Keep provider/live/risky behavior default off.
- Add focused tests for success, denial, idempotency/replay, stale/conflict,
  cross-tenant denial, and forbidden live/provider paths where relevant.

Safety rules:
- Use `withTenant` for tenant DB access.
- Use shared idempotency for mutating endpoints/workers.
- Fail closed on missing auth proof, audit, retention binding, scan-clean proof,
  or high-risk flag state.
- Do not log/audit/trace raw PII, provider payloads, object keys, signed URLs,
  ERP rows, OTPs, tokens, addresses, or payment details.

Stop immediately if:
- a needed shared contract is missing or conflicting
- implementation requires live credentials or public demo endpoints
- implementation would move live money or access live ERP
- generated files must be edited by hand
- a feature flag would weaken RLS, audit, retention, step-up, or tenant isolation

Verify:
- run package unit/integration tests
- run contract/codegen/drift checks relevant to the package
- run PII/redaction/default-off checks for touched surfaces
- run Playwright/axe/mobile smoke if UI is touched

Return:
- changed paths
- verification commands and results
- remaining gates/blockers
- merge-risk notes
```

## Reviewer Prompt Template

```markdown
You are reviewing a bounded Zapna worker package.

Review scope:
- <worker package>
- <changed paths>

Read:
- specs/_parallel_agent_delivery_playbook_2026-06-27.md
- specs/_mvp_merged_spec_set.md
- relevant numbered specs

Check:
- worker stayed inside owned paths
- generated artifacts were not hand-edited
- no shared registry/migration/event conflict
- tests cover success, denial, replay/idempotency, stale/conflict, tenant
  isolation, and forbidden provider/live paths
- no raw PII/provider/upload/payment/ERP details leak into logs, audit, metrics,
  traces, events, examples, fixtures, or support output
- provider/live/risky behavior is default off
- verification commands are real and sufficient

Return:
- blocking findings first with file/path references
- missing tests or gates
- merge readiness: ready, needs fixes, or blocked by contract
```

## Coordinator Checklist

Before dispatching a wave:

- [ ] Every package has one owner and one merge target.
- [ ] Shared artifacts have named stewards.
- [ ] Migration ranges or naming rules are reserved.
- [ ] Generated clients and OpenAPI snapshots have one owner.
- [ ] Event schemas and fixture IDs have owners.
- [ ] Provider/live behavior has default-off flags.
- [ ] Work packages list exact paths and stop conditions.
- [ ] Worker prompts include verification commands.

Before integrating a wave:

- [ ] Worker summaries list changed paths and verification evidence.
- [ ] No two workers edited the same generated/shared artifact.
- [ ] Stewards regenerated shared outputs once.
- [ ] Full relevant test suite and drift checks ran after integration.
- [ ] Security/privacy gates passed for touched surfaces.
- [ ] Remaining blockers are recorded instead of guessed around.

## First Recommended Swarm

Do not start with every MVP spec at once. Start with the stewards and a thin
vertical thread.

Round 1, parallel stewards:

1. Repo/release foundation
2. Core API shell
3. DB/tenant/idempotency
4. Contract/codegen steward
5. Security/privacy and fixture steward

Round 2, parallel foundations:

1. Auth context and step-up
2. Feature flags
3. Audit safe writer
4. Upload storage/API
5. Event/readiness skeleton

Round 3, first product thread:

1. Upload scan-clean
2. ERP parser/staging
3. Catalog foundation
4. Fake AI mapping/profile
5. Customer/operator fixture harness

Round 4, product surfaces:

1. Import/moderation/apply
2. Search projection
3. QR backend
4. Customer QR explicit choice
5. Operator QR/BYO panels

Round 5, provider and deferred-safe work:

1. Location authority and fake OSRM
2. Polygon editor
3. Razorpay fake/sandbox adapter
4. Reservation/payment boundary
5. Hardening/readiness evidence
