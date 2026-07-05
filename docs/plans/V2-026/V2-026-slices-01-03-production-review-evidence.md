# V2-026 Slices 01-03 Production Review Evidence

Date: 2026-06-29

Scope: V2-026 slices 01-03 identity boundary, capability/device schema, proof-send phone-risk data.

## Fixed Production Blockers

- Capability snapshots now must match the active actor, actor type, tenant, load time, and expiry before protected-action readiness can pass.
- Proof-send policy now requires explicit rate-limit and India SMS DLT sender/template gate evidence before provider dispatch can be queued.
- Provider error classes are allowlist-scrubbed before being persisted or surfaced in policy decisions.
- Generic device status updates can only move active devices into non-active risk states; reactivation requires a future explicit proof/audit path.
- Kratos identity, phone, provider-reference, device-secret, and IP hash fields have digest shape checks at Go and database boundaries.
- Phone-risk reason codes are allowlisted for safe telemetry/support use.
- Locked phone-risk states cannot be lowered by generic helper calls or direct SQL updates.
- Device access has a tenant-filtered view and tenant-context checks for tenant-member device posture reads.

## Verification Commands

| Command | Exit Code | Summary | Artifacts |
|---|---:|---|---|
| `node --experimental-strip-types --test scripts/repo/db-gate.test.mjs` | 0 | 34 tests passed, including V2-026 negative drift tests for Kratos digest constraints, device tenant view/reactivation trigger, phone-risk reason/locked-state guards, and repair constraints left `NOT VALID`. | None |
| `Push-Location services/core; go test ./internal/authstepup ./internal/db -run "TestAuthorizer\|TestStore\|TestPhoneRisk\|TestProofSend\|TestPhoneDigest" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | `authstepup` and `db` focused tests passed after the fixture-order fix. | None |
| `corepack pnpm db:migration:check --report json --spec V2-026` | 0 | Gate passed: 22 passed, 0 failed, 0 warnings. V2-026 checks include auth tables, safe columns, capability RLS, device posture, phone-risk tables, and proof-send RLS. | None |
| Disposable Docker Postgres command shown below | 0 | Fresh Postgres 16.8 container passed V2-026 DB-backed integration tests. Goose applied migrations `202606280001` through `202606290056` from zero under a non-superuser `zapna_test` role; proof-send RLS, tenant capability RLS, tenant device posture, risky device denial, and locked phone-risk downgrade checks passed. | Docker container removed after run |
| `Push-Location services/core; go test ./internal/authstepup ./internal/ratelimit ./internal/db ./internal/authz -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | Slice-adjacent Go packages passed. | None |
| `Push-Location services/core; go test ./internal/... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | All `services/core/internal/...` packages passed. | None |
| `corepack pnpm repo:security -- --spec V2-026 --report json` | 50 | Blocking repo-level scanner failures remain: Gitleaks 13 findings, OSV unused ignore `GHSA-fixture`, pnpm advisory `1119441`, and gosec 9 G115 findings. Fresh artifact search found no slice 01-03 matches in failing artifacts; Syft includes `nyaruka/phonenumbers` and Grype did not flag it. | `artifacts/security/gitleaks.json`, `artifacts/security/osv-scanner.json`, `artifacts/security/pnpm-audit.json`, `artifacts/security/syft.cyclonedx.json`, `artifacts/security/grype.json`, `artifacts/security/gosec.json` |
| `Push-Location services/core; go list -m -json github.com/nyaruka/phonenumbers; $code=$LASTEXITCODE; Pop-Location; exit $code` | 0 | Resolved `github.com/nyaruka/phonenumbers v1.8.0` with expected module sums. | `services/core/config/auth_phone_normalizer_dependency.v1.json` |
| `Push-Location services/core; go test ./internal/authstepup -run TestPhoneNormalizer -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code` | 0 | Phone normalizer tests passed. | `services/core/config/auth_phone_normalizer_dependency.v1.json` |

Disposable Docker Postgres command:

```powershell
$ErrorActionPreference = 'Stop'; $name = ('zapna-v2026-verify-{0}-{1}' -f $PID, [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()); $container = $null; Push-Location services/core; try { $container = docker run -d --rm --name $name -e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=postgres -p 127.0.0.1::5432 postgres:16.8-alpine; for ($i = 0; $i -lt 60; $i++) { docker exec $name pg_isready -U postgres -d postgres | Out-Null; if ($LASTEXITCODE -eq 0) { break }; Start-Sleep -Seconds 1 }; if ($LASTEXITCODE -ne 0) { throw 'postgres container did not become ready' }; docker exec $name psql -U postgres -d postgres -v ON_ERROR_STOP=1 -c "CREATE ROLE zapna_test LOGIN PASSWORD 'zapna_test' NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT" | Out-Null; docker exec $name psql -U postgres -d postgres -v ON_ERROR_STOP=1 -c "CREATE DATABASE zapna_test OWNER zapna_test" | Out-Null; $portLine = docker port $name 5432/tcp; $port = ($portLine -split ':')[-1]; $env:ZAPNA_TEST_DATABASE_URL = "postgres://zapna_test:zapna_test@127.0.0.1:$port/zapna_test?sslmode=disable"; go test ./internal/authstepup -run "TestStoreIntegration|TestPhoneRiskIntegration" -count=1 -v; $code = $LASTEXITCODE } finally { Pop-Location; if ($container) { docker rm -f $name | Out-Null } }; if ($code -ne 0) { exit $code }
```

## Diagnostic Attempts

- Fresh database creation through the local `zapna_test` role failed with `permission denied to create database`; this is why the final fresh migration evidence uses disposable Docker Postgres instead.
- Running the new `VALIDATE CONSTRAINT` statements directly against the shared `zapna_test` database failed on `auth_proof_send_decision_phone_hmac_len_check` because that shared database contains historical invalid rows from earlier weak-schema test runs. The clean disposable Postgres run is the release evidence for the current migrations.

## Security Artifact Attribution

Fresh artifact search terms: `authstepup`, `auth_phone`, `auth_actor`, `phone_risk`, `proof_send`, `v2_026`, `202606290053`, `202606290054`, `202606290055`, `202606290056`, `nyaruka`, `phonenumbers`.

- Failing artifacts with no slice 01-03 match: `gitleaks.json`, `osv-scanner.json`, `pnpm-audit.json`, `gosec.json`.
- Passing SBOM artifact with expected dependency match: `syft.cyclonedx.json` contains `nyaruka` and `phonenumbers`.
- Passing vulnerability artifact with no slice dependency match: `grype.json`.

## Current Release Verdict

Slice-attributable production blockers found by independent review were fixed and verified. The required repo security gate still fails on pre-existing repo-level findings outside the V2-026 slices 01-03 file set, so the overall release verdict remains `BLOCK_NOT_PRODUCTION_READY` until those global security findings are resolved or policy-approved.
