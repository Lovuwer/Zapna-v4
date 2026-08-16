import assert from "node:assert/strict";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { spawnSync } from "node:child_process";
import test from "node:test";
import { fileURLToPath } from "node:url";

const script = fileURLToPath(
  new URL("../lib/configure-android-signing.py", import.meta.url)
);

function pythonCommand() {
  const candidates =
    process.platform === "win32"
      ? [
          { command: "py", args: ["-3"] },
          { command: "python", args: [] },
        ]
      : [
          { command: "python3", args: [] },
          { command: "python", args: [] },
        ];
  for (const candidate of candidates) {
    const probe = spawnSync(candidate.command, [...candidate.args, "--version"], {
      encoding: "utf8",
    });
    if (probe.status === 0) {
      return candidate;
    }
  }
  throw new Error("Python 3 is required for the Android signing test");
}

test("release signing rewrite leaves the debug build on the debug key", () => {
  const directory = mkdtempSync(join(tmpdir(), "zapna-android-signing-"));
  const gradle = join(directory, "build.gradle");
  try {
    writeFileSync(
      gradle,
      `android {
    signingConfigs {
        debug {
            storeFile file("debug.keystore")
        }
    }
    buildTypes {
        debug {
            signingConfig signingConfigs.debug
        }
        release {
            signingConfig signingConfigs.debug
            minifyEnabled false
        }
    }
}
`,
      "utf8"
    );

    const python = pythonCommand();
    const result = spawnSync(
      python.command,
      [...python.args, script, gradle],
      { encoding: "utf8" }
    );
    assert.equal(result.status, 0, result.stderr);

    const rewritten = readFileSync(gradle, "utf8");
    assert.match(
      rewritten,
      /debug \{\s*signingConfig signingConfigs\.debug\s*\}/
    );
    assert.match(
      rewritten,
      /release \{\s*signingConfig signingConfigs\.release/
    );
    assert.equal(
      rewritten.match(/signingConfig signingConfigs\.release/g)?.length,
      1
    );
    assert.match(rewritten, /storeFile file\(ZAPNA_UPLOAD_STORE_FILE\)/);
  } finally {
    rmSync(directory, { recursive: true, force: true });
  }
});
