# V2-013 Import Control Room Plan Index

## Goal

Deliver only the bounded `/operator/imports` milestone:

`upload -> parse/stage -> deterministic/Gemini mapping -> operator decisions
-> validate/preview -> protected approval -> atomic apply -> published
catalog/stock confirmation`.

This plan set does not implement the rest of V2-013.

## Accepted design

The user preapproved the design consultation result stored outside Git at:

`~/.gstack/projects/Lovuwer-Zapna-v4/designs/operator-imports-20260730/approved-direction.md`

The direction is an industrial, table-first control room with a warm neutral
canvas, one restrained green action color, a single primary workspace,
backend-state rail, and visible provenance/audit details. The later
`design-html` artifact is a reference, not a production dependency.

## Execution order

1. **Plan 01 — typed transport adapters and exact V2-039 handoff.**
   Implement no route/OpenAPI/generated-client/runtime files.
2. **Plan 04 — compatibility correction.** Align the typed port with the
   appended V2-039 current-facts, V2-026 read-permission, and V2-025 run-detail
   contracts before generated-client integration.
3. **V2-050 serialized integration.** After V2-035, V2-025, V2-026, and
   V2-039 contracts stabilize, one V2-050 owner adds all routes/OpenAPI/client
   generation/runtime composition.
4. **Plan 02 — framework-native `/operator/imports` UI.**
5. **Plan 03 — design review, accessibility, live walkthrough, and independent
   review.**

## Dependencies

- V2-029 upload and V2-033 parse/staging are merged and reused.
- V2-035 owns advisory mapping.
- V2-025 owns validation, row decisions, approval, apply intent, apply ledger,
  and recovery.
- V2-024 owns catalog publish; its Plan 14 in-process seam is required.
- V2-068 owns stock locks/rebase/commitments.
- V2-026 owns exact capabilities and protected-action proof.
- V2-004 owns idempotency.
- V2-039 owns commercial facts/activation persistence.
- V2-050 owns routes, OpenAPI, generated clients, and central runtime wiring.

## Forbidden scope

No product persistence, SQL, local state machine, capability string,
authorization middleware, internal HTTP composition, hand-written parallel API
client, V2-048 dependency, full V2-013 dashboard, production deployment, or
V2-024 Plan 12B cutover.

## Plan files

- `V2-013-01-import-control-room-adapters.md`
- `V2-013-02-import-control-room-ui.md`
- `V2-013-03-import-control-room-review-and-walkthrough.md`
- `V2-013-04-import-control-room-contract-compatibility.md`
