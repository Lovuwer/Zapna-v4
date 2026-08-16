# V2-013 Retained Import Host Final Evidence and Review Plan

## Purpose

Independently determine whether Plan 22 safely recovers the retained
`/operator/imports` host and whether the real non-production flow reaches
backend-owned V2-024 catalog/stock confirmation without secret leakage.

## Required independent reviewer

Use the task-brief-emitted read-only `zapna-critical-reviewer`
(`gpt-5.6-sol`, reasoning effort `high`). The reviewer cannot approve its own
work, must prove material findings, and reviews the final diff plus fresh
evidence.

## Review surface

- [ ] X.509 validation runs before `start()` performs prepare, provider
  quiesce, integrated-host creation, seed, or presentation mutation. Exact
  stale-host cleanup and original-provider restoration remain available while
  TLS is expired so a broken retained host can be recovered safely.
- [ ] Certificate failures are redacted and cannot persist PEM material,
  paths, subjects, fingerprints, provider keys, sessions, TOTP, device proofs,
  signed fields, workbook content, or raw exceptions.
- [ ] V2-013 validates but never issues V2-026 TLS/session/device material.
- [ ] Stale stored `running` state is reconciled against actual Core and
  supervisor liveness.
- [ ] Recovery signals/removes only exact immutable/marker-owned resources.
- [ ] Refresh targets only marker-classified disposable resources and
  preserves V2-029 product storage/database state.
- [ ] The retained V2-026 fixture hydrates and attests exactly the existing
  four V2-033 parser guard rows for the synthetic tenant/store/outlet. It does
  not change secure defaults, introduce a second feature-flag authority, or
  touch production data.
- [ ] Upload transfer retries remain connected to the same server-owned import
  run and do not infer success locally.
- [ ] Creator and approver remain distinct; tenant/store/outlet scope,
  expected versions, idempotency, step-up, one-use proof, and RLS remain
  backend-owned.
- [ ] Gemini is advisory, backend-only, allowlisted, structured, and receives
  no publish/apply authority or sensitive workbook rows.
- [ ] No product API, migration, OpenAPI, generated client, route registry, or
  unrelated dashboard route is changed.
- [ ] The accepted Plan 02 mapping workspace exposes safe suggestion metadata
  and generated-client accept/edit/reject controls while keeping suggestion
  IDs, versions, source references, suggested values, and provider material
  out of the safe model and DOM.

## Safe evidence ledger

Record only:

- Git SHAs, source manifests, job IDs, fixture digests, timestamps, durations,
  exit codes, and pass/fail/skip counts.
- Non-secret run/import IDs and SHA-256 digests.
- Provider/model identifier, schema version, latency, and pass/fail for the
  real provider smoke.
- Redacted HTTP status/operation names, visible backend states, browser console
  error counts, and screenshot paths.
- Final creator and approver loopback URLs plus explicit stop command.

Never record raw workbook rows/bytes, signed forms/URLs, credentials, session
cookies, TOTP, device/step-up proofs, Gemini request/response bodies, prompts,
or provider secrets.

## Real milestone walkthrough

- [ ] Read the complete `computer-use:computer-use` skill and confirmation/API
  guidance before controlling the browser.
- [ ] Start the real retained test stack through the worker and tunnel creator
  and approver origins to Windows loopback.
- [ ] Use the test creator identity to upload
  `C:\Users\Joel\Downloads\ITEMS NEW.xlsx` as `stock_sheet`; verify its local
  SHA-256 is
  `fbbf36c3e3782d4d29cc1c4571a5b7fe004ef187956c2b28fb617227a2238b2d`.
  Require the server scan to complete cleanly and the parser to reject the
  workbook with its existing safe worksheet-formula classification. The
  approved workbook contains one formula at `sheet1!C6314`; never weaken or
  bypass that parser invariant.
- [ ] Continue the complete progression with the existing value-only,
  product-table-only CSV derivative at
  `C:\tmp\zapna-v2013-workbook-inspect\outputs\operator-import-e2e\ITEMS NEW - safe import.csv`.
  Require SHA-256
  `7dffc6be6b93ec0d886d12c39b2ad2b0fb63170213abf04fdd4f6c6476dff91c`,
  exactly 6301 rows by 8 columns, and zero formula-like CSV values. Record only
  those provenance facts and hashes; never record raw rows.
- [ ] Observe server-owned upload, security scan, parse/stage, deterministic
  mapping, real Gemini suggestion, row decisions, and validation preview from
  that derivative.
- [ ] For the large clean onboarding preview, use only the reviewed V2-025
  Plan 14 / V2-013 Plans 28-29 explicit `accept-clean-as-new` action. Enter the
  operator-attested stock-count time, timezone, and precision; confirm exactly
  that the catalog is empty and every clean row creates a separate new
  category, product, listing, and stock record. Prove the action binds the
  current preview and accepts/allocates identities in one idempotent tenant
  transaction inside the reviewed 6,300-row runtime budget. Do not script
  thousands of row routes,
  raise their rate limit, auto-accept rows, or bypass observation and identity
  authority.
- [ ] Intentionally create one recoverable mapping validation failure, confirm
  the backend blocks progression, correct it, and obtain a new valid preview.
- [ ] Use the distinct approver identity and fresh device/step-up proof to
  approve and apply exactly the frozen preview.
- [ ] Observe applying/repair state if present and final V2-024 catalog/stock
  confirmation. Refresh/reopen and prove the server preserves the run.
- [ ] Inspect keyboard operation, focus, console, network failures, responsive
  layouts at 375/390/768/1024/1440 pixels, and 200% zoom/text.
- [ ] Verify no secret, signed field, raw prompt/response, workbook row, or
  proof token appears in the DOM, console, network evidence, logs, or
  screenshots.

## Walkthrough correction authority

- [ ] Resume the unfinished accepted Plan 02 mapping-review workspace because
  the live walkthrough proved that the current controller drops suggestions
  and never calls the existing generated `reviewMappingSuggestion` operation.
- [ ] Preserve the backend-issued import run in the URL query after creation
  so creator/approver handoff and refresh recovery reopen backend state. Keep
  unrelated query parameters and fragments; never put credentials or proof
  material in the URL.
- [ ] Launch the final built dashboard through `next start` when
  `.next/BUILD_ID` exists. Development fallback is allowed only for a source
  snapshot without a production build.
- [ ] Treat V2-004 Plan 25 as an unrelated deferred foundation lane. Its
  independent review found a transaction-ID wraparound P1, and it does not
  repair the reproduced parse guard denial; do not land it into this milestone.
- [ ] Do not redesign product API, OpenAPI, generated clients, persistence,
  migrations, authorization, or mapping authority. Any additional reproduced
  contract defect is classified and repaired at its existing owner.

## Final gates and landing

- [ ] Run every Plan 22 capsule gate from the exact final source snapshot.
- [ ] Run one changed-path combined gate from the final candidate.
- [ ] Run `git diff --check`, exact ancestry checks, and verify the integration
  worktree is clean.
- [ ] Obtain the independent Sol-high verdict. Repair all confirmed P0-P2 in
  one batch; narrowly rereview P0/P1 and directly confirm P2.
- [ ] Commit safe evidence separately.
- [ ] Fast-forward `main` only from the clean review-approved integration head
  when its unrelated untracked paths do not overlap.
- [ ] Leave the worker, retained host, and Windows tunnel running for the user.
  Do not push or deploy.

## Verdicts

The reviewer records:

- `slice_scope_verdict: APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`
- `repository_completion: REPO_COMPLETE` or `REPO_INCOMPLETE`
- `milestone_e2e: PASS` or `BLOCKED`
- `production_readiness: BLOCK_NOT_PRODUCTION_READY`

V2-024 Plan 12B staging telemetry/attestations remain a later production
cutover blocker and do not block this non-production import-control-room
milestone.
