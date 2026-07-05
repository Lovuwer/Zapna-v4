# V2-051 Schema Validation Generated Registry Drift Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add deterministic CLI tooling for event schema validation, generated registry output, catalog output, and compatibility/drift checks.
**Architecture:** Node tools parse `contracts/events`, validate JSON Schema and metadata, generate stable JSON artifacts under `packages/api-contracts/events`, and fail drift checks when generated files differ from source.
**Tech Stack:** Node.js 22.16.0, pnpm 10.12.1, TypeScript/strip-types, Ajv, YAML parser, JSON canonicalization.

---

## Source Inputs

- Primary spec: `specs/V2-051-outbox-event-schema-registry-and-versioning.md`
- Required sections: Event Contract Release Bundle, Testing Plan Contract Tests, Acceptance Criteria, Rollout Plan items 2 and 4
- Upstream tooling style: `scripts/repo/api-gate.ts`, `scripts/repo/db-gate.ts`, `tools/gate-runner`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:systematic-debugging`.
- [ ] Use `superpowers:requesting-code-review`.

## Owned Files And Directories

- Create: `scripts/repo/events-contracts.ts`
- Create: `scripts/repo/events-validate.ts`
- Create: `scripts/repo/events-generate.ts`
- Create: `scripts/repo/events-compatibility.ts`
- Create: `scripts/repo/events-contracts.test.mjs`
- Create: `scripts/repo/events-compatibility.test.mjs`
- Create: `packages/api-contracts/events/registry.generated.json`
- Create: `packages/api-contracts/events/catalog.generated.json`
- Modify: `package.json`

## Tasks

- [ ] Implement source loading and canonical hashing.
  - Read all `contracts/events/**/v*.schema.json` files outside `_blocked-mvp`.
  - Read all `contracts/events/**/v*.meta.yaml` files, including `_blocked-mvp`.
  - Canonicalize JSON using sorted object keys and deterministic formatting.
  - Compute SHA-256 hashes for schema JSON and metadata YAML.

- [ ] Implement `events:validate`.
  - Validate `envelope.schema.json`.
  - Validate metadata files against `metadata.schema.json`.
  - Validate active payload schemas as Draft 2020-12.
  - Validate each fixture path named by active metadata.
  - Reject raw PII-looking values in fixtures and generated catalog examples.
  - Reject blocked MVP metadata if `activation_allowed` is not `false`.

- [ ] Implement `events:generate`.
  - Generate `packages/api-contracts/events/registry.generated.json`.
  - Include active and draft non-MVP schemas only when schema files and valid metadata exist.
  - Include blocked MVP records only in a `blocked_mvp_events` section with `activation_allowed: false`.
  - Generate `packages/api-contracts/events/catalog.generated.json` from synthetic examples only.
  - Support `--check` to compare generated output with checked-in files without writing.

- [ ] Implement `events:compatibility`.
  - Compare active schema hash and metadata hash against the previous generated snapshot when available.
  - Fail active schema-byte edits with `EVENT_ACTIVE_SCHEMA_IMMUTABLE`.
  - Fail active events without active consumers.
  - Fail consumer accepted versions that do not exist.
  - Fail wildcard, range, or `latest` accepted versions.
  - Fail blocked MVP activation with `EVENT_MVP_SCHEMA_OWNER_BLOCKED`.

## Verification Commands

```powershell
corepack pnpm events:validate -- --spec V2-051 --report json
corepack pnpm events:generate -- --spec V2-051 --report json
corepack pnpm events:generate -- --spec V2-051 --check --report json
corepack pnpm events:compatibility -- --spec V2-051 --report json
node --experimental-strip-types --test scripts/repo/events-contracts.test.mjs scripts/repo/events-compatibility.test.mjs
corepack pnpm repo:test:unit --report json
```

Expected output:

- Validation exits `0` for source files that are valid and blocked as required.
- Generate exits `0` and writes deterministic registry/catalog outputs.
- Generate check exits `0` after generation.
- Compatibility exits `0` only when active schema bytes are unchanged and blocked MVP records remain inactive.

## Acceptance Criteria

- [ ] V2-051 has deterministic event validation, generation, and compatibility commands.
- [ ] Generated artifacts include hashes and source paths.
- [ ] Generated catalog examples are synthetic only.
- [ ] Active schema edits and blocked MVP activation are blocking failures.
