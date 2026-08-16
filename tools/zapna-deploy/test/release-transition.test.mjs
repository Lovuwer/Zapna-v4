import assert from "node:assert/strict";
import { mkdtempSync, mkdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { spawnSync } from "node:child_process";
import test from "node:test";

const script = path.resolve(
  new URL("../bin/zapna", import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, "$1")
);

function bashPath(value) {
  return value.replaceAll("\\", "/");
}

test(
  "GCP registry authentication streams a short-lived service-account token",
  {
    skip:
      process.platform === "win32"
        ? "Bash path behavior is exercised by Linux CI"
        : false
  },
  () => {
    const root = mkdtempSync(path.join(tmpdir(), "zapna-registry-auth-"));
    try {
      const calls = path.join(root, "docker-calls");
      const command = `
        set -eu
        export ZAPNA_LIBRARY_ONLY=1
        . '${bashPath(script)}'
        ZAPNA_REGISTRY_AUTH_MODE=gcp
        ZAPNA_REGISTRY_HOST=asia-south1-docker.pkg.dev
        ZAPNA_PRIVATE_ROOT='${bashPath(root)}'
        gcloud() {
          test "$1 $2" = "auth print-access-token"
          printf 'ephemeral-access-token'
        }
        docker() {
          printf '%s\\n' "$*" >> '${bashPath(calls)}'
          test "$(cat)" = "ephemeral-access-token"
          printf '{"auths":{}}\\n' > "$DOCKER_CONFIG/config.json"
        }
        prepare_registry_auth
        registry_auth_dir=$DOCKER_CONFIG
        authenticate_registry
        grep -Fx 'login asia-south1-docker.pkg.dev --username oauth2accesstoken --password-stdin' '${bashPath(
          calls
        )}'
        test -f "$registry_auth_dir/config.json"
        cleanup_registry_auth
        test ! -e "$registry_auth_dir"
        test -z "\${DOCKER_CONFIG+x}"
      `;
      const result = spawnSync("bash", ["-c", command], {
        encoding: "utf8"
      });
      assert.equal(result.status, 0, `${result.stdout}\n${result.stderr}`);
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  }
);

test(
  "fresh deploy selects the staged immutable release and rollback selects its predecessor",
  { skip: process.platform === "win32" ? "symlink behavior is exercised by Linux CI" : false },
  () => {
    const root = mkdtempSync(path.join(tmpdir(), "zapna-release-transition-"));
    try {
      const state = path.join(root, "state");
      const releases = path.join(root, "releases");
      const current = path.join(root, "current");
      const first = "a".repeat(40);
      const second = "b".repeat(40);
      for (const release of [first, second]) {
        mkdirSync(path.join(releases, release, "infra", "zapna-production"), {
          recursive: true
        });
        writeFileSync(
          path.join(releases, release, "infra", "zapna-production", "compose.yaml"),
          "services: {}\n"
        );
      }

      const command = `
        set -eu
        export ZAPNA_LIBRARY_ONLY=1
        export ZAPNA_ROOT='${bashPath(state)}'
        export ZAPNA_RELEASES_ROOT='${bashPath(releases)}'
        export ZAPNA_RELEASE_ROOT='${bashPath(current)}'
        . '${bashPath(script)}'
        ZAPNA_RELEASE_SHA='${first}'
        prepare_release_transition
        test "$(readlink '${bashPath(current)}')" = '${bashPath(path.join(releases, first))}'
        mkdir -p '${bashPath(path.join(state, "runtime"))}' '${bashPath(
          path.join(state, "releases", first)
        )}'
        printf '{"release_sha":"${first}"}\\n' > '${bashPath(
          path.join(state, "runtime", "identity.json")
        )}'
        printf 'ZAPNA_RELEASE_SHA=${first}\\n' > '${bashPath(
          path.join(state, "releases", first, "production.env")
        )}'
        ZAPNA_RELEASE_SHA='${second}'
        prepare_release_transition
        test "$(cat '${bashPath(path.join(state, "releases", "previous-release"))}')" = '${first}'
        printf 'ZAPNA_RELEASE_SHA=${first}\\n' > '${bashPath(
          path.join(state, "releases", first, "production.env")
        )}'
        expected='${bashPath(path.join(state, "releases", first, "production.env"))}'
        require_root() { :; }
        deploy() { test "$ZAPNA_CONFIG" = "$expected"; }
        rollback
      `;
      const result = spawnSync("bash", ["-c", command], {
        encoding: "utf8"
      });
      assert.equal(result.status, 0, `${result.stdout}\n${result.stderr}`);
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  }
);

test(
  "migration orchestration imports a proven legacy baseline and preserves fresh bootstrap",
  { skip: process.platform === "win32" ? "Bash behavior is exercised by Linux CI" : false },
  () => {
    const root = mkdtempSync(path.join(tmpdir(), "zapna-migration-resume-"));
    try {
      const calls = path.join(root, "compose-calls");
      const command = `
        set -eu
        export ZAPNA_LIBRARY_ONLY=1
        export ZAPNA_ROOT='${bashPath(root)}'
        . '${bashPath(script)}'
        mkdir -p '${bashPath(path.join(root, "runtime"))}'

        compose() {
          printf '%s\\n' "$*" >> '${bashPath(calls)}'
          if [ "$*" = "run --rm --no-deps database-authority" ]; then
            authority_calls=$(grep -Fc 'run --rm --no-deps database-authority' '${bashPath(
              calls
            )}')
            if [ "\${DATABASE_STATE:-legacy}" = legacy ] || [ "$authority_calls" -gt 1 ]; then
              return 0
            fi
            return 1
          fi
        }

        DATABASE_STATE=legacy
        run_database_migrations
        test "$(cat "$ZAPNA_DATABASE_BASELINE_MARKER")" = "schema_version=zapna.database-baseline.v1
version=202607190050"
        test "$(cat '${bashPath(calls)}')" = "run --rm --no-deps database-authority
run --rm --no-deps database-migrate"

        rm -f "$ZAPNA_DATABASE_BASELINE_MARKER"
        : > '${bashPath(calls)}'
        DATABASE_STATE=fresh
        run_database_migrations
        test "$(cat "$ZAPNA_DATABASE_BASELINE_MARKER")" = "schema_version=zapna.database-baseline.v1
version=202607190050"
        test "$(cat '${bashPath(calls)}')" = "run --rm --no-deps database-authority
run --rm --no-deps database-baseline
run --rm --no-deps database-authority
run --rm --no-deps database-migrate"

        : > '${bashPath(calls)}'
        DATABASE_STATE=fresh
        run_database_migrations
        test "$(cat '${bashPath(calls)}')" = "run --rm --no-deps database-authority
run --rm --no-deps database-migrate"
      `;
      const result = spawnSync("bash", ["-c", command], {
        encoding: "utf8"
      });
      assert.equal(result.status, 0, `${result.stdout}\n${result.stderr}`);
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  }
);
