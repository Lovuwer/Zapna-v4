# Run the Zapna Phase 1 demo

This guide runs the complete Phase 1 supermarket flow in demo mode and
installs the Android applications produced by GitHub Actions.

The demo covers all 16 golden stages: deployment, owner setup, store
configuration, staff provisioning, catalog upload and publication, customer
ordering, picking, delivery, COD collection, delivered status, and final
stock readback.

## What you need

- Node.js `22.16.0` and Corepack.
- Docker Compose on the single-VM target.
- The retained Zapna Compose project, or an explicitly isolated fresh demo
  project.
- An Android phone with USB debugging, or the configured `zapna_pixel`
  emulator.
- A private directory outside the repository for demo identities, the demo
  code, workbook, image, state, and session material.

Demo credentials, codes, cookies, device proofs, workbooks, and provider
credentials must never be committed to Git.

## 1. Install dependencies

From the repository root:

```bash
corepack enable
corepack pnpm install --frozen-lockfile
```

## 2. Create the private demo configuration

Copy the example to a private location outside the checkout:

```bash
install -d -m 0700 /srv/zapna/golden-private
cp tools/phase1-golden/config.example.json \
  /srv/zapna/golden-private/config.json
chmod 0600 /srv/zapna/golden-private/config.json
```

Edit the copied file and replace every `<...>` placeholder. In particular,
bind it to:

- the retained Compose project and Core container;
- the deployed Core image digest;
- the repository migration head;
- the runtime configuration digest;
- the public HTTPS API origin;
- private files for the allowlisted demo identities and non-delivering demo
  code;
- a safe catalog workbook and product image; and
- the emulator or Android device selected for the run.

Every path under `secret_files` must be absolute, outside the checkout, and
readable only by the operator. The runner does not accept OTP or demo codes as
command-line arguments.

## 3. Check the application and deployment inputs

Run the fast changed-module checks:

```bash
corepack pnpm verify:fast
```

Inspect the runner configuration without exposing private values:

```bash
corepack pnpm phase1:golden:status -- \
  --config /srv/zapna/golden-private/config.json
```

## 4. Run or resume the demo

```bash
corepack pnpm phase1:golden -- \
  --mode demo \
  --resume \
  --catalog-mode sampled \
  --device-mode android \
  --device zapna_pixel \
  --target single-vm \
  --config /srv/zapna/golden-private/config.json
```

The default path preserves the existing VM, Compose project, containers, and
volumes. It does not stop, prune, delete, or recreate the retained stack.

Exit codes:

- `0`: every requested stage passed;
- `1`: a product, deployment, or runtime check failed;
- `2`: masked human input is required.

To iterate on the backend without driving Android, add `--api-only`. An
API-only run is not final acceptance.

## 5. Verify all 16 stages

Use the run ID printed by the runner:

```bash
corepack pnpm phase1:golden:check -- \
  --run <run-id> \
  --config /srv/zapna/golden-private/config.json
```

The check passes only when all 16 stages share one runtime identity and one
chain of server-issued identifiers.

## Download the demo APKs from GitHub

The `demo-android-apk` workflow builds three standalone APKs:

- `zapna-customer-demo.apk`
- `zapna-picker-demo.apk`
- `zapna-rider-demo.apk`

It runs automatically for relevant pull requests and changes merged to
`main`. It can also be started manually from **Actions → demo-android-apk →
Run workflow**. For a non-default demo server, enter its HTTPS API and Kratos
origins in the workflow form, or define the repository variables
`ZAPNA_DEMO_API_URL` and `ZAPNA_DEMO_KRATOS_URL`.

Download each workflow artifact and verify the adjacent checksum:

```bash
sha256sum -c zapna-customer-demo.apk.sha256
```

Install an APK with Android Debug Bridge:

```bash
adb install -r zapna-customer-demo.apk
```

The APKs are standalone release builds signed with a generated debug key.
They are intended for internal demos and direct installation only. They are
not Play Store production artifacts.

## Fresh demo projects

The runner never creates a fresh project accidentally. A fresh demo must use
an isolated Compose project and both explicit flags:

```bash
corepack pnpm phase1:golden -- \
  --mode demo \
  --fresh \
  --confirm-fresh <isolated-compose-project> \
  --config /srv/zapna/golden-private/config.json
```

Set `deployment.fresh_isolated` to `true` only for that disposable project.
Do not point a fresh run at the retained supermarket project.

## Production is different

Do not use demo authentication or these debug-signed APKs for customers.
Production requires real DNS and TLS, external provider credentials,
production-mode configuration, masked human OTP entry, backup and restore
preparation, and a separate production golden run.
