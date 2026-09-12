# Issue 81 — prototype alignment checkpoint

## Scope and source

Worktree: `.tmp-tests/issue-81-local`, branch `codex/v5-issue-81-local`.
Base for the existing issue-81 implementation: `82b916bc` (integrated issue 80).
This follow-up starts at `72b9247b`.

Read `CONTEXT.md`, `v5/AGENTS.md`, the V5-002 catalog contract, both V5-003
contracts, Phase 1 acceptance, and the approved prototype primitive registry.
Used Matt Pocock's ask-matt / implement / TDD / codebase-design guidance.
Changes are restricted to v5; no v4 implementation or deployment was copied.

## Changes

- Focused Variant A presentation: dark Zapna chrome, white task canvas,
  restrained amber primary action, one responsive setup-progress primitive.
- Preparation, review and publication occupy the same task canvas instead of
  a second full-height control-room panel below the old workflow.
- Main supermarket upload uses ordinary stock semantics; no internal import-kind
  choice and no accidental Fresh produce default.
- Shared accessible file, dropdown, progress and preview-frame primitives.
  Dropdowns use the same Base UI library as the prototype, not prototype state.
- Stage changes move keyboard focus to the current task heading.
- Owners can return to product exceptions before and after publication;
  source-product evidence remains inspectable through secondary disclosure.
- Category examples are bounded to five, without dropping the full exception
  queue or changing bulk-acceptance authority.
- A production UI guard prevents new raw dropdown/file/progress/preview
  implementations on these catalog screens.
- Pinned `nwsapi` to 2.2.22: CPU profiling of the real dropdown test exposed
  recursive `Element.matches(':fullscreen')` evaluation in 2.2.27 with jsdom 26.
  The fix is dependency resolution, not mocked selection or suppressed tests.

## Verification evidence

- Node 22.16.0, pnpm 10.12.1.
- Fresh PostgreSQL 17 full `pnpm check`: exit 0; API 178, generated client 42,
  Customer contract 19 and Customer integration 3, Operator model 19 and rendered
  tests 172 (see retained check logs for the exact run).
- Production Next build and ten Playwright cases pass, including laptop/tablet/
  mobile fit, keyboard dropdowns, publication, actual projection contract,
  partial publication, persisted progress/retry/re-entry, and axe accessibility.
- Focused latest rendered regression run: 32 tests pass.
- Production and unchanged prototype UI guards pass.
- Final exact-source validation: `check-checkpoint.log` ends in `CHECK_EXIT=0`;
  `browser-checkpoint.log` ends in `10 passed` and `BROWSER_EXIT=0`.

These are deterministic supporting regressions, **not** the real Owner Run.
The browser cases deliberately substitute external HTTP responses. Do not use
their fixture count or screenshots as real-supermarket acceptance evidence.

## Standards review

The follow-up keeps business authority in existing server/generated-client seams,
has no demo business state, preserves protected transport and tenant scope, and
does not add infrastructure. The shared interaction module is the production
subset of the prototype vocabulary; no entire prototype architecture is imported.
Review performed locally, not by an independent parallel reviewer.

## Spec review — still open

- Visual pixel-level comparison remains unverified: browser/image connectors in
  this session failed with `CALLER_IDENTITY_REQUIRED` / `sandboxCwd must use the
  file URI scheme`. Playwright layout assertions and screenshots are available,
  but do not substitute for visual review against the approved prototype.
- The inherited review still summarizes individual name/category/family decisions
  before acceptance. The definitive Ready / Needs attention / Excluded product
  counts appear in the server-authored publication preview. A complete issue-81
  review must verify this ordering against the exception-first contract.
- The inherited runtime gateway still expects an existing protected Operator
  upload/parser backend. Standalone `apps/api/src/server.ts` does not supply an
  owner authorizer or staged-source backend. Its default is deny, not a bypass.
- Separate uncommitted `issue-83-runtime` authentication/provider changes were
  inspected only and left untouched. They are not verified by this checkpoint.
- `docs/agents/issue-tracker.md` is absent; Matt's repository setup is incomplete.
  GitHub issues were accessed directly with the user-requested `gh` CLI.

## Issue status / required inputs

- #80: restoration PR #91 remains open; its description explicitly requires a
  fresh external Codex review after the earlier review quota failure. Do not
  silently merge it or claim that requirement passed.
- #81: locally improved and regression-tested, not declared complete or closed.
- #83: not run. Need the selected real owner inventory file, the intended pilot
  Operator/Customer runtime URLs, and an interactive protected owner session.
  OTP entry must remain human-controlled and out of commands/logs.
- #82: deferred by its own issue until #83 passes. No implementation started.

No issues were closed, no production catalog published, and no user worktrees
or uncommitted runtime changes were overwritten by this checkpoint.
