# V5-001 — TypeScript reboot foundation

## Problem Statement

Zapna v4 contains valuable product behavior and frontend work, but its production architecture makes iteration expensive. A line-for-line Go-to-TypeScript conversion would preserve the wrong complexity.

## Solution

Create an isolated `v5/` workspace inside the repository. Keep v4 untouched. Clone only proven product surfaces and TypeScript client/tooling needed for the first commerce slice, then introduce a minimal TypeScript HTTP backend seam. Port behavior vertically from v4 instead of mechanically translating the Go implementation.

## User Stories

1. As a Zapna developer, I want v5 isolated from v4 so prototype work cannot destabilize the existing implementation.
2. As a Zapna developer, I want the customer app cloned into v5 so validated customer UX is not rebuilt from scratch.
3. As a Zapna operator, I want the operator dashboard cloned into v5 so catalog and order operations retain existing UI work.
4. As a Zapna developer, I want the TypeScript API client cloned into v5 so frontend integration knowledge is retained.
5. As a Zapna developer, I want one small backend interface so new behavior can be implemented without recreating v4 infrastructure.
6. As a Zapna developer, I want migration decisions documented as CLONE, PORT, REFERENCE, or DEFER so sunk-cost pressure does not decide architecture.
7. As a Zapna developer, I want vertical-slice tests so behavior, not implementation shape, determines completeness.
8. As a founder, I want the first v5 milestone to prove the supermarket commerce loop rather than production-readiness machinery.

## Implementation Decisions

- `v5/` is a self-contained pnpm workspace and does not modify the existing v4 workspace layout.
- The initial cloned product surfaces are the customer app and operator dashboard.
- The initial cloned shared package is the TypeScript API client plus the shared TypeScript configuration it requires.
- Picker, rider, admin, onboarding, production deployment, Go Core, route registry, queueing, OpenBao/Kratos, backup certification, and other production infrastructure remain in v4 as reference.
- The v5 backend is TypeScript and begins with one deep HTTP application module. Additional seams are introduced only when real variation requires them.
- Go code is behavioral source material. Pure rules may be ported; framework, concurrency, repository, deployment, and service topology are not mechanically translated.
- The first full product slice after foundation is catalog import -> publish -> customer browse -> cart -> COD order -> operator fulfilment -> delivered -> stock reflected.

## Testing Decisions

- Tests observe behavior through public interfaces, not private implementation details.
- The highest initial seam is the HTTP application interface using Fastify injection.
- Migration proceeds in vertical tracer bullets: one behavior test, minimal implementation, then the next behavior.
- Existing v4 golden-run behavior is prior art and the primary source for the eventual v5 commerce acceptance test.
- Typechecking is run for migrated TypeScript packages and the full v5 test command is run before completion.

## Out of Scope

- Production deployment redesign.
- Whole-repository Go-to-TypeScript conversion.
- Payment gateway production integration.
- Dedicated picker/rider migration.
- Full authentication hardening, TOTP step-up, secret-management infrastructure, route attestation, or production backup certification.
- Replacing or deleting v4 code.

## Further Notes

This foundation optimizes for learning speed and product proof. v4 remains the source archive for behavior and production lessons while v5 earns complexity only when a real requirement appears.
