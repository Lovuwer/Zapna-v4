# Legacy Phase 1 golden runner

For a start-to-finish operator walkthrough, including GitHub-built Android
APKs, see
[`docs/runbooks/phase1-demo.md`](../../docs/runbooks/phase1-demo.md).

This runner is retained legacy supporting automation. It can still exercise and diagnose the older 16-stage retained-stack flow, but it is **not** the v5 Phase 1 completion authority.

Current v5 Phase 1 acceptance is the real Owner Run in `v5/docs/PHASE1_CATALOG_ACCEPTANCE.md`; the deterministic supporting cases live in `v5/docs/PHASE1_REGRESSION_CORPUS.md`. A successful command from this tool cannot substitute for that Owner Run.

The runner's runtime identity is only:

- the deployed Core image digest;
- the repository migration head; and
- the private runtime-configuration digest.

Documentation, test-only fixtures, and evidence tooling do not change that
identity.

Copy `config.example.json` to an absolute private path outside the checkout,
replace every angle-bracket placeholder, and keep the file readable only by
the current operator. The runner stores resumable safe state and secret
material in separate directories under `private_root`. Its JSON report and
root `progress.md` contain only safe identifiers, versions, counts, states,
and hashes.

```bash
pnpm phase1:golden -- --mode demo --resume --catalog-mode sampled \
  --device zapna_pixel --config /srv/zapna/golden/config.json

pnpm phase1:golden:status -- --config /srv/zapna/golden/config.json

pnpm phase1:golden:check -- --run <run-id> \
  --config /srv/zapna/golden/config.json
```

`--api-only` is intended for backend iteration. For this legacy runner, its own complete retained-stack receipt requires Android-backed evidence; that receipt is still supporting evidence rather than v5 Phase 1 acceptance. Demo codes and allowlisted demo phone numbers are read
from private files. Production OTP is read only through the runner's hidden
TTY prompt; it is never a CLI argument, report field, or persisted secret.

The default path preserves the retained Compose project and its volumes. A
Core failure can rebind only `core`, followed by `variant-cache`; databases,
SeaweedFS, Kratos, and OpenBao are not restarted. A stopped worker can be
started, but the runner exposes no stop, delete, teardown, prune, or recreate
operation.

For a dedicated production VM, set `deployment.remote` to its exact GCP
project, zone, and instance. The runner then performs status and bounded remote
commands against that VM through IAP instead of the retained demo worker.
`deployment.remote.sudo` may be enabled when Docker is root-only.

The deployment writes `runtime_identity_file` as exactly three newline-ended
lines:

```text
image_digest=sha256:<digest>
migration_head=<repository-head.sql>
configuration_digest=sha256:<digest>
```

Before stage 1 can pass, the runner checks those three deployed facts, the
Core image repository digest, Compose project label, container health, and
the public Core health endpoint.

`--fresh` is deliberately separate. It requires both
`--confirm-fresh <compose-project>` and `deployment.fresh_isolated: true`, and
may target only the explicitly named isolated Compose project.

Android stages use `agent-device` selectors of the form
`id='golden-…'` or stable accessibility labels. `${identifier}` placeholders
inside stage selectors are replaced from the same run's server-issued
identifier chain.
