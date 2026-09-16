# V5-001 — TypeScript reboot foundation

## Problem Statement

Zapna V5 needs a small, coherent product architecture that can prove the supermarket commerce loop without inheriting unrelated complexity. The architecture must be derived from current V5 product requirements and must remain easy to change as real pilot behavior teaches us more.

## Solution

Maintain `v5/` as a self-contained TypeScript workspace with the Customer app, Operator app, shared client contracts, and one deep HTTP application as the initial backend boundary. Add modules and seams only when current V5 behavior requires them, and implement the product in vertical slices from observable behavior inward.

Historical implementations are not V5 architecture authority. They may explain product history, but V5 services, persistence, APIs, auth, queues, workers, deployment topology, concurrency, repositories, adapters, and module boundaries must be designed from V5 requirements and current V5 code.

## User Stories

1. As a Zapna developer, I want V5 self-contained so its architecture can evolve from current product requirements.
2. As a Customer, I want the V5 Customer app to remain the real acceptance surface for customer catalog and commerce behavior.
3. As a supermarket Operator, I want the V5 Operator app to remain the real operating surface for catalog and order work.
4. As a Zapna developer, I want V5-owned TypeScript contracts between product surfaces and the backend so integration remains explicit.
5. As a Zapna developer, I want one small backend boundary initially so new behavior does not create speculative distributed architecture.
6. As a Zapna developer, I want vertical-slice tests so observable behavior, not implementation shape, determines completeness.
7. As a founder, I want the first V5 milestones to prove the supermarket commerce loop rather than production-readiness machinery that has not yet been required.

## Implementation Decisions

- `v5/` is a self-contained pnpm workspace.
- The Customer app and Operator app are V5 product surfaces and are evolved as V5 code.
- Shared TypeScript client/contracts used by those surfaces are V5-owned and may be simplified as product slices require.
- The V5 backend is TypeScript and begins with one deep HTTP application module. Additional seams are introduced only when real variation or operational requirements prove they are necessary.
- V5 architecture is designed from V5 requirements, V5 specs, V5 domain language, and current V5 code. Historical services or infrastructure are not implementation dependencies or preferred design patterns.
- The first full product slice after foundation is catalog import -> publish -> customer browse -> cart -> COD order -> operator fulfilment -> delivered -> stock reflected.
- State and infrastructure stay as simple as the accepted V5 behavior allows.

## Testing Decisions

- Tests observe behavior through public interfaces, not private implementation details.
- The highest initial backend seam is the V5 HTTP application interface.
- Development proceeds in vertical tracer bullets: one behavior test, minimal implementation, then the next behavior.
- Acceptance behavior comes from current V5 specs and binding V5 acceptance documents, not from a historical implementation or runner.
- Run the smallest relevant tests while implementing and the full V5 verification command before completion.

## Out of Scope

- Production deployment redesign without a demonstrated V5 requirement.
- Recreating historical service, queue, worker, auth, repository, persistence, or deployment topology.
- Payment gateway production integration before the relevant commerce slice requires it.
- Dedicated picker/rider applications before operational testing proves separate surfaces are necessary.
- Full authentication hardening, step-up auth, secret-management infrastructure, route attestation, or production backup certification before current V5 requirements select them.
- Replacing or deleting historical code merely as part of V5 work.

## Further Notes

This foundation optimizes for learning speed and product proof. V5 earns complexity only when a current requirement or observed operating need justifies it.
