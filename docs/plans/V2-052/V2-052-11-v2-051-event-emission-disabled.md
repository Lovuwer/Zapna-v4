# V2-052 V2-051 Event Emission Disabled Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Keep V2-052 production event emission disabled until V2-051 event schema registry evidence exists.
**Architecture:** Can-do-now work may validate safe event payloads and fixtures, but production outbox emission and downstream reliance are disabled.
**Tech Stack:** V2-051 event schema registry, V2-052 audit writer, outbox gate tooling.

---

## Status

`DISABLED`

## Blockers

- V2-051 implementation and review must be complete.
- GATE-052-007 must have V2-051 event schema rows, PII classifications, fixtures, validate-only pass, and replay contract.

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion` before changing event emission behavior.
- [ ] Use `superpowers:requesting-code-review` for schema and outbox integration changes.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for every event payload and fixture.
- [ ] Use `superpowers:zapna-idempotency-pattern` for event replay and producer idempotency checks.

## Scope Guard

- [ ] Do not publish V2-052 production outbox events while this plan is disabled.
- [ ] Do not let V2-027, V2-030, V2-053, V2-061, dashboards, or warehouse consumers rely on V2-052 production events.
- [ ] Do not emit event payloads containing raw PII, raw object locators, query text, support notes, or secrets.

## Activation Criteria

- [ ] Every event listed in the V2-052 spec has a V2-051 schema, PII class, success fixture, denial fixture, replay contract, producer, and consumer downgrade behavior.
- [ ] Validate-only fixtures pass under V2-051 gates.
- [ ] Downstream consumers reconcile from V2-052 source-of-truth tables when events are delayed or missing.

## Verification Commands

```powershell
corepack pnpm repo:observability -- --spec V2-052 --report json
corepack pnpm repo:test:unit --report json
Push-Location services/core; go test ./internal/retention -run "TestV2052EventSchemas|TestV2052OutboxReplay" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- Event validation remains blocked until V2-051 registry evidence exists.

## Acceptance Criteria

- [ ] V2-052 events are validate-only while this plan is disabled.
- [ ] No production consumer depends on V2-052 event emission.
