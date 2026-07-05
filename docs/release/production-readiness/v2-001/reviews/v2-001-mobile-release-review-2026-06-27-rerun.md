# V2-001 Mobile Release Re-Review

Reviewer: independent subagent `019f0a47-5853-7260-859b-8aded6ac6d3c`
Reviewed scope: V2-001 mobile/release evidence after local gate fixes
Review date: 2026-06-27

## Verdict

BLOCK_NOT_PRODUCTION_READY

## Blockers

- [P0] `scripts/repo/expo-gate.ts` and the three app configs accept fixture EAS/update IDs and mark EAS build evidence `not_applicable`.
- [P0] `scripts/repo/release-dry-run.ts`: release dry-run writes fixture evidence and treats missing immutable artifact storage as report-only.
- [P0] `scripts/repo/observability-gate.ts`: live observability backend blocker is report-only.
- [P0] `scripts/launch/smoke.ts`: smoke result is hardcoded to `passed` without verifying rollback/dashboard artifacts.
- [P0] `.github/workflows/mobile-release.yml`: production store submission remains hard-blocked by BD-001.

## Evidence Reviewed

- `corepack pnpm repo:expo --report json`: exit `0`, result `passed`, summary `39` passed, with `EVIDENCE-EAS-BUILD-IDS: not_applicable`.
- `corepack pnpm repo:observability --report json`: exit `0`, result `report_only_failed`, failed `PROVIDER-OBSERVABILITY-BACKEND`.
- `corepack pnpm launch:smoke ... --mode rollback ...`: exit `0`, result `passed` from hardcoded script behavior.
- `rg -n "exit 1|BD-001|store-submission" .github/workflows/mobile-release.yml`: exit `0`, workflow records the BD-001 hard block.
