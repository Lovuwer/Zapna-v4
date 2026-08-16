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
