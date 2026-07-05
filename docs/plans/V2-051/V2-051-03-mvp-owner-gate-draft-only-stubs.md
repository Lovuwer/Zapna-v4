# V2-051 MVP Owner Gate Draft Only Stubs Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Record the eight MVP event identities as non-activatable blocked metadata records and enforce the `BD-051-001` owner gate.
**Architecture:** Blocked records capture the required future event identities without inventing domain payload fields. The generated registry can list them only as blocked, never active.
**Tech Stack:** YAML, JSON Schema Draft 2020-12, Node.js 22.16.0, pnpm 10.12.1.

---

## Source Inputs

- Primary spec: `specs/V2-051-outbox-event-schema-registry-and-versioning.md`
- Required sections: Initial MVP Event Versions, MVP Payload Contract Gate, BLOCKED DECISION `BD-051-001`
- Existing reference: `specs/_event_schema_registry.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:systematic-debugging`.
- [ ] Use `superpowers:requesting-code-review`.

## Owned Files And Directories

- Create: `contracts/events/_blocked-mvp/order.created/v1.meta.yaml`
- Create: `contracts/events/_blocked-mvp/order.confirmed/v1.meta.yaml`
- Create: `contracts/events/_blocked-mvp/order.cancelled/v1.meta.yaml`
- Create: `contracts/events/_blocked-mvp/payment.captured/v1.meta.yaml`
- Create: `contracts/events/_blocked-mvp/payment.refunded/v1.meta.yaml`
- Create: `contracts/events/_blocked-mvp/delivery.rider-assigned/v1.meta.yaml`
- Create: `contracts/events/_blocked-mvp/delivery.delivered/v1.meta.yaml`
- Create: `contracts/events/_blocked-mvp/notification.dispatched/v1.meta.yaml`
- Modify: `scripts/repo/events-validate.ts`
- Modify: `scripts/repo/events-generate.ts`
- Modify: `scripts/repo/events-compatibility.ts`
- Modify: `scripts/repo/events-contracts.test.mjs`

## Tasks

- [ ] Add blocked metadata records.
  - Each record uses the exact event type from V2-051 and schema version `1`.
  - Each record sets `lifecycle_state: blocked_pending_owner_decision`.
  - Each record sets `activation_allowed: false`.
  - Each record sets `owner_spec_id: BD-051-001`.
  - Each record sets `owning_service: owner_decision_required`.
  - Each record lists required future consumers from the V2-051 Initial MVP Event Versions table with `status: owner_decision_required`.
  - Each record sets rollout note to `Blocked until BD-051-001 provides exact owner spec, payload schema, fixtures, consumer contracts, and approvals.`

- [ ] Block fake activation.
  - Fail if a blocked MVP record includes `activation_allowed: true`.
  - Fail if a blocked MVP record is emitted into active generated registry output.
  - Fail if an MVP event attempts to activate without exact owner spec id, schema file, fixture paths, consumer contracts, PII classification, and reviewer approval references.
  - Use stable error code `EVENT_MVP_SCHEMA_OWNER_BLOCKED`.

- [ ] Prevent inferred payloads.
  - Do not create active `v1.schema.json` files for the eight MVP events in this slice.
  - Reject catch-all object payload schemas for MVP event activation.
  - Reject metadata that claims owner approval from a placeholder owner, role-only owner, or inferred service name.

## Verification Commands

```powershell
corepack pnpm events:validate -- --spec V2-051 --report json
corepack pnpm events:generate -- --spec V2-051 --check --report json
corepack pnpm events:compatibility -- --spec V2-051 --report json
node --experimental-strip-types --test scripts/repo/events-contracts.test.mjs
```

Expected output:

- Blocked MVP metadata validates as blocked records.
- Generated registry includes the eight MVP event identities only in a blocked section.
- Changing any blocked record to active fails with `EVENT_MVP_SCHEMA_OWNER_BLOCKED`.

## Acceptance Criteria

- [ ] The eight MVP event identities are recorded without invented payload fields.
- [ ] The owner gate blocks activation until `BD-051-001` is resolved.
- [ ] Generic object schemas and inferred consumers cannot activate MVP events.
