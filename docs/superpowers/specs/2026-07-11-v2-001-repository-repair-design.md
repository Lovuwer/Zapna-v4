# V2-001 Repository Repair Design

## Goal

Repair the repository-owned V2-001 infrastructure so required gates execute real checks, fail closed, and remain compatible with V2-004, V2-026, V2-032, and V2-050 consumers.

## Scope

- Replace V2-001 placeholder format, lint, unit, integration, build, spec, and docs gates with executable checks.
- Make the branch-protection source match status contexts emitted by CI while retaining spec-specific API checks.
- Validate the complete pinned toolchain, scanner versions, runner provenance shape, and security scanner inventory.
- Convert the three canonical mobile workspaces from metadata-only declarations to installable Expo Router workspaces and make Expo validation inspect resolved dependencies and release evidence.
- Make V2-001 smoke, artifact, observability, and production-readiness evidence fail closed when only fixtures or missing provider evidence are available.
- Correct the narrow V2-032 false-positive that prevents the repository unit gate from passing while preserving all forbidden-scope negatives.

## Compatibility Contract

- Existing root script names and gate IDs remain stable.
- V2-004 and V2-050 API commands and suffixed CI contexts remain present.
- Generic V2-001 API status contexts are added rather than replacing downstream contexts.
- No product routes, schemas, migrations, auth behavior, catalog behavior, checkout behavior, payment behavior, or tenant behavior are changed.
- V2-048 remains non-foundational; the repair does not add runtime flag infrastructure.
- External provider absence remains visible as a blocking result. The repair never invents GitHub, S3, GHCR, observability, EAS, or app-store evidence.

## Architecture

The repair uses the existing gate-output contract as the single result format. Each root command delegates to a focused checker that returns concrete checks and a non-zero process exit when a required invariant fails. CI publishes both the canonical V2-001 contexts and downstream spec-specific contexts, and a local verifier compares workflow contexts to the committed ruleset before attempting credentialed live verification.

Mobile validation reads actual package dependencies, Expo configuration, EAS profiles, and evidence records. Fixture IDs and absent development/preview builds cannot satisfy release readiness. Local structural validation can pass independently, while the production-readiness gate continues to block until trusted external evidence exists.

## Error Handling

- Parse or filesystem errors produce a schema-valid failed gate output.
- Unknown files or dependency mappings trigger the full affected gate set.
- Missing external credentials never become a success; they are blocking for production readiness and explicit for local diagnostics.
- Scanner and formatter tools must be invoked from pinned workspace or CI paths. Missing tools fail with an owner/action message.

## Verification

- Targeted tests cover every repaired gate and prove invalid fixtures fail.
- `corepack pnpm repo:test:unit` must pass completely.
- `go test ./...` must pass from `services/core`.
- Layout, toolchain, format, lint, typecheck, integration, build, security-policy, spec, docs, Expo, affected-change, API drift, migration, release dry-run, observability, and production-readiness tests run with exact exit codes recorded.
- Production readiness is expected to remain blocked when real provider evidence is unavailable; that is a successful fail-closed verification, not release approval.

## External Blockers

The PR cannot provision or approve GitHub rulesets, the runner image digest, GHCR/S3 Object Lock, observability backends, EAS builds, CODEOWNERS teams, or BD-001. It must make each missing item machine-detectable and impossible to confuse with approval.
