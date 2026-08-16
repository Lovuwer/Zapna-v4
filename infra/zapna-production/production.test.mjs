import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import YAML from "yaml";

const composeSource = readFileSync(new URL("./compose.yaml", import.meta.url), "utf8");
const compose = YAML.parse(composeSource);
const caddy = readFileSync(new URL("./Caddyfile", import.meta.url), "utf8");
const dockerfile = readFileSync(
  new URL("../../apps/operator-dashboard/Dockerfile", import.meta.url),
  "utf8"
);

test("production images are supplied by immutable digest variables", () => {
  assert.match(composeSource, /ZAPNA_CORE_IMAGE:\?digest-pinned Core image required/);
  assert.match(composeSource, /ZAPNA_OPERATOR_IMAGE:\?digest-pinned operator image required/);
  assert.match(composeSource, /ZAPNA_SEAWEED_IMAGE:\?digest-pinned Seaweed image required/);
  assert.equal(compose.services.core.image, "${ZAPNA_CORE_IMAGE:?digest-pinned Core image required}");
  assert.equal(
    compose.services["operator-dashboard"].image,
    "${ZAPNA_OPERATOR_IMAGE:?digest-pinned operator image required}"
  );
  assert.deepEqual(compose.services["variant-cache"].ports, []);
});

test("production-local bind mounts resolve from the base Compose directory", () => {
  assert.deepEqual(compose.services.openbao.volumes, [
    "../v2-029-upload-evidence/openbao:/openbao/config:ro",
    "../zapna-production/openbao.production.hcl:/openbao/config/openbao.hcl:ro",
    "openbao-data:/openbao/file",
    "openbao-audit:/openbao/logs"
  ]);
  assert.equal(
    compose.services["kratos-migrate"].volumes[0],
    "../zapna-production/kratos.production.template.yaml:/etc/kratos/kratos.template.yaml:ro"
  );
  assert.equal(
    compose.services.kratos.volumes[0],
    "../zapna-production/kratos.production.template.yaml:/etc/kratos/kratos.template.yaml:ro"
  );
  assert.equal(
    compose.services["public-edge"].volumes[0],
    "../zapna-production/Caddyfile:/etc/caddy/Caddyfile:ro"
  );
});

test("only Caddy publishes host ports and it fronts exact production names", () => {
  assert.deepEqual(compose.services["public-edge"].ports, ["80:80", "443:443"]);
  for (const host of [
    "api.zapna.shop",
    "identity.zapna.shop",
    "images.zapna.shop",
    "operator.zapna.shop"
  ]) {
    assert.match(caddy, new RegExp(`${host.replaceAll(".", "\\.")} \\{`));
  }
  assert.match(caddy, /@backend path \/v1\/\*/);
  assert.match(caddy, /identity\.zapna\.shop \{\s+import zapna_kratos_public/s);
  assert.match(caddy, /reverse_proxy https:\/\/kratos:4433/);
  assert.match(caddy, /reverse_proxy https:\/\/variant-cache:8443/);
  assert.match(caddy, /tls_trust_pool file \/run\/secrets\/internal_ca_cert/);
  assert.doesNotMatch(caddy, /tls_insecure_skip_verify/);
});

test("operator dashboard uses a pinned reproducible standalone image", () => {
  assert.match(dockerfile, /^FROM node:[^@\s]+@sha256:[a-f0-9]{64} AS build/m);
  assert.match(dockerfile, /pnpm --filter @zapna\/operator-dashboard build/);
  assert.match(dockerfile, /USER zapna/);
  assert.match(dockerfile, /apps\/operator-dashboard\/server\.js/);
});

test("production auth defaults stay pilot-safe and demo OTP is absent", () => {
  const environment = compose.services.core.environment;
  assert.equal(environment.ZAPNA_CORE_ENVIRONMENT, "production");
  assert.equal(
    environment.ZAPNA_CORE_OPERATOR_STEP_UP_MODE,
    "${ZAPNA_OPERATOR_STEP_UP_MODE:-recent_session}"
  );
  assert.equal(
    environment.ZAPNA_CORE_CATALOG_APPROVAL_MODE,
    "${ZAPNA_CATALOG_APPROVAL_MODE:-owner}"
  );
  assert.equal(environment.ZAPNA_CORE_AUTH_OTP_DEMO_ENABLED, undefined);
});

test("parser sample and publish handoff use distinct scoped service identities", () => {
  const environment = compose.services.core.environment;
  assert.equal(
    environment.ZAPNA_CORE_IMPORT_PARSER_MAPPING_SAMPLE_SERVICE_TOKEN_SHA256,
    "${ZAPNA_IMPORT_PARSER_MAPPING_SAMPLE_TOKEN_SHA256:?mapping sample token hash required}"
  );
  assert.equal(
    environment.ZAPNA_CORE_IMPORT_PARSER_PUBLISH_HANDOFF_SERVICE_TOKEN_SHA256,
    "${ZAPNA_IMPORT_PARSER_PUBLISH_HANDOFF_TOKEN_SHA256:?publish handoff token hash required}"
  );
  assert.notEqual(
    environment.ZAPNA_CORE_IMPORT_PARSER_MAPPING_SAMPLE_ACTOR_ID,
    environment.ZAPNA_CORE_IMPORT_PARSER_PUBLISH_HANDOFF_ACTOR_ID
  );
  for (const suffix of ["TENANT_ID", "STORE_ID", "OUTLET_ID"]) {
    assert.equal(
      environment[`ZAPNA_CORE_IMPORT_PARSER_MAPPING_SAMPLE_${suffix}`],
      environment[`ZAPNA_CORE_IMPORT_PARSER_PUBLISH_HANDOFF_${suffix}`]
    );
  }
});
