# V2 Foundation Spec Usage Guide

This guide is navigation only. The specs and accepted plans remain the source of
truth.

Use this guide before implementing or reviewing V2 work so the change extends
the accepted foundations instead of creating parallel foundations.

## Source Documents To Read

- `AGENTS.md`
- `docs/specs/00-phase1-workflow-map.md`
- `docs/plans/phase1-execution-program.md`
- `docs/specs/_spec-id-registry.json`
- `docs/plans/V2-001-00-plan-index.md`
- `docs/plans/V2-004/V2-004-00-plan-index.md`
- `docs/plans/V2-026/V2-026-00-plan-index.md`
- `docs/plans/V2-050/V2-050-00-plan-index.md`
- `docs/plans/V2-048-feature-flags-kill-switches/V2-048-00-plan-index.md`
- `docs/specs/V2-074-self-service-supermarket-onboarding-and-activation.md`
- `docs/specs/V2-075-private-fleetops-vroom-logistics-subsystem.md`

## Foundation Ownership Map

| Concern | Owning foundation | Agent rule |
| --- | --- | --- |
| Repo layout, workspace tooling, CI, release evidence, canonical mobile app paths | `V2-001` | Extend the established workspace and release gates. Do not add product-domain behavior under V2-001. |
| Go API base, Postgres, RLS, tenant/outlet context, API envelope, idempotency, workers, webhooks | `V2-004` | Use the existing backend/runtime patterns before adding routes, tables, RLS, jobs, or request context. |
| Auth, roles, capabilities, step-up, protected actions, support recovery, audit discipline | `V2-026` | Use existing capability and authorization contracts before inventing roles, auth middleware, or approval flows. |
| `/v1` route lifecycle, OpenAPI, generated TypeScript clients, mobile compatibility, rollout/version policy | `V2-050` | Use the existing route registry, OpenAPI, generated-client, and compatibility gates for public or app-facing APIs. |
| Feature flags and kill switches | `V2-048` is partial/non-default for active Phase 1 | Do not use V2-048 as a Phase 1 dependency unless an accepted future spec explicitly reopens that scope. |
| Supermarket tenant onboarding, one-outlet activation and exclusive serviceability | `V2-074` | Extend the accepted tenant/auth/location foundations. Do not create a chain, multi-outlet, second identity or alternate platform-admin authority. |
| Private logistics computation and VROOM integration | `V2-075` | Keep assignment/route/tracking computation behind the Core adapter. Core owns delivery state; apps never call FleetOps. |

## Phase 1 Decision Rules

- If adding or changing an API route, first identify the V2-004 runtime pattern
  and V2-050 route/generated-client contract to extend.
- If adding Postgres tables, RLS, tenant/outlet scoping, idempotency, jobs, or
  webhooks, first identify the V2-004-owned pattern and tests.
- If adding protected behavior, support access, role checks, step-up, audit, or
  approval requirements, first identify the V2-026 capability and audit model.
- If adding generated clients, route metadata, OpenAPI snapshots, API lint, API
  compatibility, or mobile app API access, first use V2-050 tooling.
- If adding release evidence, production-readiness packets, CI gates, or repo
  infrastructure, first check V2-001 conventions and existing gate runners.
- If adding flags or emergency controls for active Phase 1 work, do not assume
  V2-048 is available. Use the current owning spec's accepted flag contract, or
  record that a future accepted spec must reopen V2-048 scope.
- If touching mobile apps, use the canonical V2-001 paths:
  `apps/customer-app`, `apps/picker-app`, and `apps/rider-app`.
- If onboarding a supermarket, use V2-074's one-tenant/one-outlet lifecycle and
  V2-026 capabilities. Platform-owner mutations use V2-050's `/v1/admin`
  namespace; private CLI commands call the same service boundary.
- If computing assignments, grouped routes or tracking, use V2-075's private
  adapter and versioned facts. Do not let FleetOps, VROOM, mobile apps or
  dashboards mutate canonical delivery state.
- If a dependency is complete, load its registered completion contract before
  code discovery. See `spec-completion-contracts.md`.
- If an older or future spec looks useful, check whether the Phase 1 workflow map
  marks it active, reference-only, deferred, or retired before using it.

## Forbidden Parallel Foundations

Do not introduce these unless an accepted future spec explicitly reopens them:

- Parallel route stacks, API envelopes, OpenAPI generators, or TypeScript
  clients.
- Parallel auth systems, role models, support access paths, audit systems, or
  approval flows.
- Parallel flag systems, rollout APIs, experiment scaffolds, SDKs, or
  kill-switch platforms for Phase 1.
- Live POS/ERP adapters, local agents, Tally writeback, public ERP endpoints,
  connector marketplaces, automatic reconciliation, or POS checkout authority.
- Frappe, ERPNext, POSNext, native ERP runtime scaffolding, or platform-admin
  products outside accepted Phase 1 scope.
- Legacy payment-provider naming or new payment-provider abstractions when
  Razorpay/manual payment is the active direction.
- Multi-outlet chains, shared worker pools across supermarkets, cross-store
  carts, overlapping active service areas, or a second supermarket-routing
  authority.
- Direct mobile/dashboard access to FleetOps or imports of Fleetbase IAM,
  catalog, customer, order, payment or administration authority.

## Pre-Implementation Checklist

Paste this checklist into V2 slice plans, repair backlogs, or review notes when
the work touches foundation-owned behavior:

```markdown
## Foundation Usage Evidence

- Owning product/spec slice:
- Foundation dependencies read:
- Foundation owner for API/runtime/RLS:
- Foundation owner for auth/capability/audit:
- Foundation owner for OpenAPI/generated clients:
- Foundation owner for release evidence/gates:
- Forbidden or deferred specs considered:
- Existing files/routes/gates extended:
- New foundation introduced: No
- If any new foundation is proposed, accepted spec that reopens the scope:
- Dependency completion contracts loaded:
```

The expected default for "New foundation introduced" is `No`. If the answer is
anything else, stop and get explicit user/spec approval before implementing.
