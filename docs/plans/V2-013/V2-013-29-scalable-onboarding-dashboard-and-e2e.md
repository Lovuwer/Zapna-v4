# V2-013 Plan 29: Scalable Onboarding Dashboard And E2E

## Goal

Consume the review-clean Plan 28 generated client in `/operator/imports`, add
the explicit stock attestation and “Accept all clean rows as new catalog
items” action, then complete the retained 6,300-row Chrome walkthrough.

## Preconditions

- V2-025 Plan 14 and V2-013 Plan 28 implementation/review SHAs are ancestors.
- The retained worker, host, synthetic V2-029 database/object storage,
  creator/approver identities, and Windows tunnels remain test-only and
  running.
- Plan 23's workbook rejection, value-only CSV provenance, real Gemini, and
  recoverable validation evidence remain valid.

The checked-in capsule uses the planning base only. Before execution, replace
its V2-025/V2-013/V2-050 dependencies and `base_sha` with the exact
review-clean Plan 28 integration SHA, rerun `repo:spec-ready`, and require
`READY`. Executing the planning-base capsule unchanged is forbidden.

## Dashboard behavior

Extend only the existing import port/adapter/controller/view:

- add one generated-client-backed port method;
- render the action only for `preview_ready` or `review_in_progress` when the
  backend summary reports rows needing review;
- require the operator to enter the stock-count observation, choose the IANA
  timezone and precision, and require the exact explicit confirmation:
  `The catalog is empty. For every clean row, create a separate new category,
  product, listing, and stock record.`;
- default the timezone from deployment-approved outlet configuration when
  available, never from host-local inference; do not default observation time;
- bind exact current run version and preview hash;
- create one fresh idempotency key, call the generated operation once, clear
  transient attestation input, and refresh server-owned run/preview state;
- disable duplicate submission while in flight and surface retry/replay
  problems without inferring success;
- retain row-level accept/edit/reject/hold for exceptions and
  existing-identity selection;
- show aggregate accepted/remaining counts and safe provenance language, not
  raw rows or generated IDs.

The action must explain that repeated labels are not grouped or matched and
that any row with prior identity history remains on the row-level review path.
The backend proves empty catalog scope atomically on submission, not through a
racy browser preflight, and also owns the 10,000-row ceiling.

The browser must not paginate and script thousands of row mutations, raise
the row-decision rate limit, auto-click rows, compute catalog IDs, fabricate
observation evidence, or persist attestation/proof material.

## TDD and verification

Run through `zapna-cloud-worker`:

```text
corepack pnpm --filter @zapna/operator-dashboard exec vitest run src/imports/import-control-room-controller.test.ts src/imports/import-control-room-view.test.tsx
corepack pnpm --filter @zapna/operator-dashboard typecheck
corepack pnpm --filter @zapna/operator-dashboard build
corepack pnpm repo:verify:changed --base 499a27993e0fdf374e68173241f0771c9a677623
```

RED/GREEN coverage must prove explicit confirmation and observation,
current-preview binding, one submission, transient-input clearing, retry and
restart behavior, action absence outside review states, retained row-level
exceptions, accessible labels/focus/in-flight state, 44px targets, narrow
layout, and secret/raw-row absence.

## Retained-host completion

Deploy the exact reviewed candidate without deleting V2-029 synthetic database
or object storage. Use Chrome to resume the existing 6,300-row preview,
provide a non-future stock observation, invoke the new action, and verify:

1. the backend proves an empty catalog and history-free eligible rows, then all
   6,300 clean held rows become accepted in one bounded request inside the
   Plan 14 runtime budget;
2. the run advances once and persists after refresh/reopen;
3. distinct creator and approver identities complete protected approval and
   atomic apply;
4. V2-024 published category, product, listing, and stock confirmation counts
   reflect the explicitly confirmed separate category/product/listing/stock
   set per accepted row and no label grouping;
5. the recoverable validation failure/correction required by Plan 23 is
   preserved;
6. no raw rows, credentials, device/step-up proofs, signed transfer fields,
   Gemini prompt/response, or provider secret appears in DOM, console,
   network evidence, logs, or screenshots.

Audit 375/390/768/1024/1440 widths, 200% zoom/text, keyboard/focus, retry
behavior, and browser console/network. Leave the worker, host, and Windows
tunnels running and report their URLs and stop command.

## Review and landing

Commit dashboard/evidence changes separately. Obtain the independent
final-diff review emitted by `repo:context`, repair confirmed P0-P2 findings,
and narrowly rereview. Selectively land review-clean Plans 14, 28, and 29 into
the import-only baseline. Do not merge unrelated V2-013 routes or V2-004 Plan
25.
