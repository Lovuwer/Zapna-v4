# V2-026 Docker Evidence Harness

This harness runs a disposable, Docker-backed V2-026 staging emulator with Postgres, Redis, Ory Kratos, Toxiproxy, OpenTelemetry Collector, core, and k6.

It is useful for repeatable engineering evidence, outage drills, and capacity checks. It does not replace trusted staging evidence or the independent production-readiness approval required by `docs/plans/V2-026/V2-026-23-production-readiness-review.md`.

Run the static plan:

```powershell
corepack pnpm launch:v2-026:docker-evidence -- --plan-json
```

Run the disposable stack and probes:

```powershell
corepack pnpm launch:v2-026:testcontainers-probe
corepack pnpm launch:v2-026:docker-evidence
```

The runner generates a temporary `.env` file under `docs/release/production-readiness/v2-026/evidence/docker-emulation/<run-id>/` during execution, removes it after teardown, and leaves only the ignored sanitized result JSON.
