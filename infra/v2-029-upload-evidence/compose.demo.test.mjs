import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import test from "node:test";

import YAML from "yaml";

const basePath = new URL("./compose.yaml", import.meta.url);
const demoPath = new URL("./compose.demo.yaml", import.meta.url);

test("demo OTP compose override is isolated and file-backed", async () => {
  const [baseSource, demoSource] = await Promise.all([
    readFile(basePath, "utf8"),
    readFile(demoPath, "utf8"),
  ]);
  const base = YAML.parse(baseSource);
  const demo = YAML.parse(demoSource.replaceAll(": !override", ":"));
  const baseEnvironment = base.services.core.environment;
  const demoEnvironment = demo.services.core.environment;

  assert.equal(baseEnvironment.ZAPNA_CORE_AUTH_OTP_DEMO_ENABLED, undefined);
  assert.equal(baseEnvironment.ZAPNA_CORE_AUTH_OTP_DEMO_CODE, undefined);
  assert.equal(baseEnvironment.ZAPNA_CORE_AUTH_OTP_DEMO_CODE_FILE, undefined);
  assert.equal(baseEnvironment.ZAPNA_CORE_AUTH_OTP_DEMO_PHONE_E164S, undefined);
  assert.equal(baseEnvironment.ZAPNA_CORE_AUTH_OTP_DEMO_PHONE_E164S_FILE, undefined);

  assert.equal(demoEnvironment.ZAPNA_CORE_AUTH_OTP_DEMO_ENABLED, "true");
  assert.equal(
    demoEnvironment.ZAPNA_CORE_AUTH_OTP_DEMO_CODE_FILE,
    "/run/secrets/auth_otp_demo_code",
  );
  assert.equal(
    demoEnvironment.ZAPNA_CORE_AUTH_OTP_DEMO_PHONE_E164S_FILE,
    "/run/secrets/auth_otp_demo_phone_e164s",
  );
  assert.equal(demoEnvironment.ZAPNA_CORE_AUTH_OTP_DEMO_CODE, undefined);
  assert.equal(demoEnvironment.ZAPNA_CORE_AUTH_OTP_DEMO_PHONE_E164S, undefined);
  assert.deepEqual(demo.services.core.secrets, [
    "auth_otp_demo_code",
    "auth_otp_demo_phone_e164s",
  ]);
  assert.equal(
    demo.secrets.auth_otp_demo_code.file,
    "${ZAPNA_PHASE1_DEMO_OTP_CODE_FILE:?absolute demo secret path required}",
  );
  assert.equal(
    demo.secrets.auth_otp_demo_phone_e164s.file,
    "${ZAPNA_PHASE1_DEMO_OTP_PHONE_E164S_FILE:?absolute demo secret path required}",
  );
  assert.equal(
    base.secrets.core_google_maps_api_key.file,
    "${ZAPNA_V2_029_CORE_GOOGLE_MAPS_API_KEY_FILE:?absolute deployment secret path required}",
  );
  assert.equal(
    demo.secrets.core_google_maps_api_key.file,
    "${ZAPNA_PHASE1_DEMO_GOOGLE_MAPS_API_KEY_FILE:?absolute real Google key path required for demo journey}",
  );
  assert.ok(base.services.seaweed.command.includes("-master.volumeSizeLimitMB=1024"));
  assert.ok(base.services.seaweed.command.includes("-volume.max=32"));
  assert.equal(
    base.services.seaweed.command.some((value) => value.startsWith("-volume.minFreeSpace=")),
    false,
  );
  assert.ok(demo.services.seaweed.command.includes("-master.volumeSizeLimitMB=128"));
  assert.ok(demo.services.seaweed.command.includes("-volume.max=4"));
  assert.ok(demo.services.seaweed.command.includes("-volume.minFreeSpace=512MiB"));
  assert.deepEqual(demo.services["variant-cache"].ports, ["15443:8443"]);
  assert.match(demoSource, /variant-cache:\s+ports: !override\s+- "15443:8443"/);
  const demoAuthConfiguration = JSON.stringify({
    environment: demoEnvironment,
    secrets: demo.secrets,
  });
  assert.doesNotMatch(demoAuthConfiguration, /\+91[0-9]{10}/);
  assert.doesNotMatch(
    demoAuthConfiguration,
    /(?:^|[^A-Z0-9_])[0-9]{4,8}(?:$|[^A-Z0-9_])/m,
  );
});
