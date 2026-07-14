import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { parse, stringify } from "yaml";

import { verifyComposeModel } from "./upload-rc-stack.ts";
import { uploadRCCaddyFailureMarker, uploadRCCoreSyntheticRuntimeEnvironment, uploadRCDeploymentSecretEnvironment, uploadRCImages, uploadRCProductionServices, uploadRCRequiredServices, uploadRCS3Endpoint, uploadRCServiceSecretMounts, uploadRCStorageIngressHealthcheck } from "./upload-rc-contract.ts";
import { uploadRCSeaweedPatchedImage } from "./upload-rc-seaweed-patch.ts";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const cliPath = join(repoRoot, "scripts/v2-029/upload-rc-stack.ts");
const activeComposePath = join(repoRoot, "infra/v2-029-upload-evidence/compose.yaml");
const digest = `sha256:${"a".repeat(64)}`;
const storageIngressHealthcheck = [...uploadRCStorageIngressHealthcheck];

function service(image, networks) {
  return {
    image: `${image}:1.0@${digest}`,
    platform: "linux/amd64",
    environment: {},
    healthcheck: { test: ["CMD", "true"] },
    deploy: { resources: { limits: { cpus: "1", memory: "1G" } } },
    networks,
  };
}

function productionService(image, networks) {
  return { ...service(image, networks), restart: "unless-stopped" };
}

function validComposeModel() {
  const services = {
    postgres: { ...productionService("example/postgres", ["data"]), secrets: ["postgres_password", "postgres_app_password"] },
    openbao: {
      ...productionService("example/openbao", ["kms"]),
      mem_limit: "1G",
      memswap_limit: "1G",
      tmpfs: ["/tmp:size=16m,mode=1770,uid=100,gid=1000"],
      secrets: ["internal_ca_cert", "openbao_tls_cert", "openbao_tls_key"],
    },
    seaweed: {
      ...productionService("example/seaweed", ["kms", "storage-origin"]),
      image: uploadRCSeaweedPatchedImage,
      build: {
        context: "C:/repo/infra/v2-029-upload-evidence/seaweed-patched",
        dockerfile: "Dockerfile",
        args: { SOURCE_DATE_EPOCH: "1779774085" },
        provenance: "false",
      },
      secrets: ["internal_ca_cert", "openbao_transit_token", "upload_s3_credentials", "upload_provider_environment", "seaweed_tls_cert", "seaweed_tls_key"],
    },
    "seaweed-bootstrap": { ...service("example/seaweed", ["storage-bootstrap"]), image: uploadRCSeaweedPatchedImage, secrets: ["internal_ca_cert", "seaweed_tls_cert", "seaweed_tls_key"] },
    "storage-ingress": { ...productionService("example/caddy", ["storage-client", "storage-origin"]), healthcheck: { test: storageIngressHealthcheck }, secrets: ["storage_ingress_tls_cert", "storage_ingress_tls_key", "internal_ca_cert"] },
    clamd: { ...productionService("example/clamd", ["data"]), secrets: [] },
    "database-migrate": {
      build: { context: ".", dockerfile: "core.Dockerfile" },
      platform: "linux/amd64",
      environment: { ZAPNA_CORE_MIGRATIONS_DIR: "/workspace/services/core/migrations" },
      healthcheck: { test: ["CMD", "true"] },
      deploy: { resources: { limits: { cpus: "1", memory: "1G" } } },
      networks: ["data"],
      secrets: ["postgres_app_password"],
      restart: "no",
      depends_on: { postgres: { condition: "service_healthy" } },
    },
    "upload-cache-candidate": {
      build: { context: ".", dockerfile: "core.Dockerfile" },
      platform: "linux/amd64",
      profiles: ["verification"],
      environment: {
        ZAPNA_UPLOAD_RC_SYNTHETIC: "true",
        ZAPNA_CORE_UPLOAD_S3_ENDPOINT: uploadRCS3Endpoint,
      },
      healthcheck: { test: ["CMD", "true"] },
      deploy: { resources: { limits: { cpus: "1", memory: "1G" } } },
      networks: ["data", "storage-client"],
      secrets: ["postgres_app_password", "internal_ca_cert", "upload_provider_environment", "upload_s3_credentials", "upload_storage_ref_keyring"],
      restart: "no",
      depends_on: {
        "database-migrate": { condition: "service_completed_successfully" },
        "storage-ingress": { condition: "service_healthy" },
      },
    },
    core: {
      build: { context: ".", dockerfile: "core.Dockerfile" },
      platform: "linux/amd64",
      environment: {
        ZAPNA_CORE_PUBLIC_LISTEN_ADDR: ":8080",
        ZAPNA_CORE_INTERNAL_LISTEN_ADDR: ":8443",
        ZAPNA_CORE_INTERNAL_TLS_REQUIRED_SERVER_DNS_NAME: "zapna-variant-origin.internal",
        ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL: "https://images.example.test",
      },
      expose: ["8080", "8443"],
      healthcheck: { test: ["CMD", "true"] },
      deploy: { resources: { limits: { cpus: "1", memory: "1G" } } },
      networks: ["data", "storage-client", "variant-origin"],
      secrets: ["postgres_app_password", "internal_ca_cert", "core_internal_tls_cert", "core_internal_tls_key", "upload_provider_environment", "upload_s3_credentials", "upload_storage_ref_keyring", "upload_variant_origin_token"],
      restart: "unless-stopped",
      depends_on: {
        "database-migrate": { condition: "service_completed_successfully" },
        "upload-cache-candidate": { condition: "service_completed_successfully", required: false },
      },
    },
    "variant-cache": {
      ...productionService("example/nginx", ["edge", "variant-origin"]),
      image: uploadRCImages.variantCache,
      user: "101:101",
      ports: ["443:8443"],
      read_only: true,
      cap_drop: ["ALL"],
      security_opt: ["no-new-privileges:true"],
      environment: { ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL: "https://images.example.test" },
      volumes: ["v2_029_variant_cache:/var/cache/nginx"],
      tmpfs: ["/etc/nginx/conf.d:size=1m,mode=0700,uid=101,gid=101"],
      secrets: ["internal_ca_cert", "nginx_public_tls_cert", "nginx_public_tls_key", "nginx_origin_client_cert", "nginx_origin_client_key", "upload_variant_origin_token"],
    },
    "core-test": {
      build: { context: ".", dockerfile: "core.Dockerfile" },
      platform: "linux/amd64",
      environment: {
        AWS_SHARED_CREDENTIALS_FILE: "/run/secrets/upload_s3_credentials",
        ZAPNA_TEST_S3_ENDPOINT: uploadRCS3Endpoint,
      },
      healthcheck: { test: ["CMD", "true"] },
      deploy: { resources: { limits: { cpus: "1", memory: "1G" } } },
      networks: ["data", "storage-client"],
      secrets: ["postgres_app_password", "internal_ca_cert", "upload_provider_environment", "upload_s3_credentials", "upload_storage_ref_keyring"],
    },
    "storage-provision": {
      build: { context: ".", dockerfile: "core.Dockerfile" },
      platform: "linux/amd64",
      environment: {},
      healthcheck: { test: ["CMD", "true"] },
      deploy: { resources: { limits: { cpus: "1", memory: "1G" } } },
      networks: ["storage-bootstrap"],
      secrets: ["internal_ca_cert", "upload_provider_environment"],
    },
    "provider-verify": {
      build: { context: ".", dockerfile: "core.Dockerfile" },
      platform: "linux/amd64",
      environment: {},
      healthcheck: { test: ["CMD", "true"] },
      deploy: { resources: { limits: { cpus: "1", memory: "1G" } } },
      networks: ["storage-client"],
      secrets: ["internal_ca_cert", "upload_provider_environment", "upload_s3_credentials", "upload_storage_ref_keyring"],
    },
  };
  return {
    name: "v2-029-test",
    services,
    secrets: Object.fromEntries(Object.keys(uploadRCDeploymentSecretEnvironment).map((name) => [name, { file: activeComposePath }])),
    volumes: { v2_029_variant_cache: {} },
    networks: { data: { internal: true }, "storage-client": { internal: true }, "storage-origin": { internal: true }, kms: { internal: true }, "storage-bootstrap": { internal: true }, edge: {}, "variant-origin": { internal: true } },
  };
}

function validUnresolvedSecretComposeModel() {
  const model = validComposeModel();
  model.secrets = Object.fromEntries(Object.entries(uploadRCDeploymentSecretEnvironment).map(([name, variable]) => [
    name,
    { file: `\${${variable}:?absolute deployment secret path required}` },
  ]));
  return model;
}

test("release candidate provides one isolated pinned OSS variant cache", async () => {
  const compose = parse(await readFile(activeComposePath, "utf8"));
  const cache = compose.services?.["variant-cache"];

  assert.ok(cache, "variant-cache service is required");
  assert.match(cache.image, /^nginx:1\.30(?:\.0)?-alpine@sha256:[0-9a-f]{64}$/);
  const cacheNetworks = Array.isArray(cache.networks) ? cache.networks : Object.keys(cache.networks ?? {});
  assert.deepEqual(new Set(cacheNetworks), new Set(["edge", "variant-origin"]));
  assert.deepEqual(cache.ports, ["443:8443"], "only the intended HTTPS edge is host-published");
  assert.ok(cache.healthcheck?.test, "variant-cache healthcheck is required");
  assert.match(cache.healthcheck.test.join(" "), /nginx -t -c \/run\/zapna-nginx\/nginx\.conf/);
  assert.doesNotMatch(cache.healthcheck.test.join(" "), /no-check-certificate|-k\b/);
  assert.ok(cache.volumes?.some((mount) => /v2_029_variant_cache:\/var\/cache\/nginx/.test(mount)), "bounded cache volume is required");
  assert.ok(cache.tmpfs?.some((mount) => /^\/etc\/nginx\/conf\.d:/.test(mount)), "runtime config must be generated on tmpfs");
  assert.equal(cache.environment?.ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL, compose.services.core.environment.ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL);
  assert.ok(cache.volumes?.some((mount) => /nginx\/render-cache-config\.sh:\/opt\/zapna\/render-cache-config\.sh:ro/.test(mount)), "the shared runtime renderer must be mounted read-only");
  assert.deepEqual(new Set(cache.secrets ?? []), new Set([
    "internal_ca_cert",
    "nginx_public_tls_cert",
    "nginx_public_tls_key",
    "nginx_origin_client_cert",
    "nginx_origin_client_key",
    "upload_variant_origin_token",
  ]));
  assert.ok(!cache.secrets.some((name) => /s3|seaweed|object/i.test(name)));
  for (const [name, service] of Object.entries(compose.services)) {
    if (name !== "variant-cache") assert.equal(service.ports, undefined, `${name} must not publish a host port`);
  }
  assert.equal(compose.networks["variant-origin"].internal, true);
  assert.ok(Object.hasOwn(compose.networks, "edge"));
  assert.deepEqual(new Set(compose.services.core.networks), new Set(["data", "storage-client", "variant-origin"]));
  for (const name of ["postgres", "clamd", "seaweed", "storage-ingress", "openbao"]) {
    const networks = Array.isArray(compose.services[name].networks) ? compose.services[name].networks : Object.keys(compose.services[name].networks ?? {});
    assert.ok(!networks.includes("edge") && !networks.includes("variant-origin"), `${name} is isolated from the cache boundary`);
  }
});

test("clean RC startup migrates then seeds through a verification-only product workflow before core", async () => {
  const compose = parse(await readFile(activeComposePath, "utf8"));
  const migration = compose.services?.["database-migrate"];
  const candidate = compose.services?.["upload-cache-candidate"];
  const core = compose.services?.core;

  assert.ok(migration, "one-shot database migration service is required");
  assert.deepEqual(migration.networks, ["data"]);
  assert.deepEqual(migration.secrets, ["postgres_app_password"]);
  assert.equal(migration.restart, "no");
  assert.ok(candidate, "verification candidate service is required");
  assert.deepEqual(candidate.profiles, ["verification"]);
  assert.deepEqual(new Set(candidate.networks), new Set(["data", "storage-client"]));
  assert.equal(candidate.restart, "no");
  assert.deepEqual(core.depends_on["database-migrate"], { condition: "service_completed_successfully" });
  assert.deepEqual(core.depends_on["upload-cache-candidate"], { condition: "service_completed_successfully", required: false });

  const [candidateSource, migrationSource, migrationImplementation] = await Promise.all([
    readFile(join(repoRoot, "services/core/internal/uploadrc/candidate.go"), "utf8"),
    readFile(join(repoRoot, "services/core/cmd/core-migrate/main.go"), "utf8"),
    readFile(join(repoRoot, "services/core/internal/databasemigrate/migrate.go"), "utf8"),
  ]);
  assert.match(candidateSource, /NewUploadService|\.Create\(/);
  assert.match(candidateSource, /NewUploadFinalizer|\.Finalize\(/);
  assert.doesNotMatch(candidateSource, /INSERT\s+INTO\s+(?:upload_object|product_image_variant)/i);
  assert.doesNotMatch(candidateSource, /PutProcessedVariant|product_image_variant\s*\(/i);
  assert.match(migrationSource, /databasemigrate\.Up/);
  assert.match(migrationImplementation, /goose\.UpContext/);
});

test("variant cache image and secret ownership have one canonical contract", () => {
  assert.match(uploadRCImages.variantCache, /^nginx:1\.30(?:\.0)?-alpine@sha256:[0-9a-f]{64}$/);
  assert.ok(uploadRCRequiredServices.includes("variant-cache"));
  assert.ok(uploadRCProductionServices.includes("variant-cache"));
  assert.deepEqual(uploadRCServiceSecretMounts["variant-cache"], [
    "internal_ca_cert",
    "nginx_public_tls_cert",
    "nginx_public_tls_key",
    "nginx_origin_client_cert",
    "nginx_origin_client_key",
    "upload_variant_origin_token",
  ]);
  assert.equal(uploadRCDeploymentSecretEnvironment.nginx_public_tls_cert, "ZAPNA_V2_029_NGINX_PUBLIC_TLS_CERT_FILE");
  assert.equal(uploadRCDeploymentSecretEnvironment.nginx_public_tls_key, "ZAPNA_V2_029_NGINX_PUBLIC_TLS_KEY_FILE");
  assert.equal(uploadRCDeploymentSecretEnvironment.nginx_origin_client_cert, "ZAPNA_V2_029_NGINX_ORIGIN_CLIENT_CERT_FILE");
  assert.equal(uploadRCDeploymentSecretEnvironment.nginx_origin_client_key, "ZAPNA_V2_029_NGINX_ORIGIN_CLIENT_KEY_FILE");
  assert.equal(new Set(Object.values(uploadRCDeploymentSecretEnvironment)).size, Object.values(uploadRCDeploymentSecretEnvironment).length);
});

test("compose policy centrally enforces the variant cache boundary", () => {
  const ruleIDs = verifyComposeModel(validComposeModel()).checks.map((check) => check.rule_id);
  for (const ruleID of [
    "variant_cache.service_contract",
    "variant_cache.secret_authority",
    "variant_cache.network_boundary",
    "variant_cache.only_public_edge",
  ]) assert.ok(ruleIDs.includes(ruleID), `${ruleID} policy rule is required`);
});

test("core synthetic runtime authority is denied by production policy and exact in synthetic context", () => {
  const model = validComposeModel();
  model.services.core.environment[uploadRCCoreSyntheticRuntimeEnvironment] = "true";
  assert.ok(failedRuleIDs(model).includes("core.synthetic_runtime_contract"));

  const synthetic = verifyComposeModel(model, { syntheticRuntime: true });
  assert.equal(synthetic.ok, true, JSON.stringify(synthetic));

  for (const invalid of ["false", "1", " true ", true]) {
    model.services.core.environment[uploadRCCoreSyntheticRuntimeEnvironment] = invalid;
    const report = verifyComposeModel(model, { syntheticRuntime: true });
    assert.ok(report.failed_rule_ids.includes("core.synthetic_runtime_contract"), JSON.stringify(report));
  }
});

function failedRuleIDs(model) {
  return verifyComposeModel(model).checks.filter((check) => !check.ok).map((check) => check.rule_id);
}

test("deployment secret environment contract stays canonical and shared", () => {
  assert.deepEqual(uploadRCStorageIngressHealthcheck, [
    "CMD-SHELL",
    "SSL_CERT_FILE=/run/secrets/internal_ca_cert exec wget -q --spider https://storage-ingress:8333/healthz",
  ]);
  assert.deepEqual(uploadRCDeploymentSecretEnvironment, {
    upload_s3_credentials: "ZAPNA_V2_029_UPLOAD_S3_CREDENTIALS_FILE",
    upload_provider_environment: "ZAPNA_V2_029_UPLOAD_PROVIDER_ENVIRONMENT_FILE",
    seaweed_tls_cert: "ZAPNA_V2_029_SEAWEED_TLS_CERT_FILE",
    seaweed_tls_key: "ZAPNA_V2_029_SEAWEED_TLS_KEY_FILE",
    storage_ingress_tls_cert: "ZAPNA_V2_029_STORAGE_INGRESS_TLS_CERT_FILE",
    storage_ingress_tls_key: "ZAPNA_V2_029_STORAGE_INGRESS_TLS_KEY_FILE",
    internal_ca_cert: "ZAPNA_V2_029_INTERNAL_CA_CERT_FILE",
    core_internal_tls_cert: "ZAPNA_V2_029_CORE_INTERNAL_TLS_CERT_FILE",
    core_internal_tls_key: "ZAPNA_V2_029_CORE_INTERNAL_TLS_KEY_FILE",
    openbao_tls_cert: "ZAPNA_V2_029_OPENBAO_TLS_CERT_FILE",
    openbao_tls_key: "ZAPNA_V2_029_OPENBAO_TLS_KEY_FILE",
    openbao_transit_token: "ZAPNA_V2_029_OPENBAO_TRANSIT_TOKEN_FILE",
    upload_storage_ref_keyring: "ZAPNA_V2_029_UPLOAD_STORAGE_REF_KEYRING_FILE",
    postgres_password: "ZAPNA_V2_029_POSTGRES_PASSWORD_FILE",
    postgres_app_password: "ZAPNA_V2_029_POSTGRES_APP_PASSWORD_FILE",
    upload_variant_origin_token: "ZAPNA_V2_029_UPLOAD_VARIANT_ORIGIN_TOKEN_FILE",
    nginx_public_tls_cert: "ZAPNA_V2_029_NGINX_PUBLIC_TLS_CERT_FILE",
    nginx_public_tls_key: "ZAPNA_V2_029_NGINX_PUBLIC_TLS_KEY_FILE",
    nginx_origin_client_cert: "ZAPNA_V2_029_NGINX_ORIGIN_CLIENT_CERT_FILE",
    nginx_origin_client_key: "ZAPNA_V2_029_NGINX_ORIGIN_CLIENT_KEY_FILE",
  });
});

test("active release-candidate Compose runs core with unexposed public and private listeners", async () => {
  const compose = parse(await readFile(activeComposePath, "utf8"));
  const core = compose.services?.core;
  assert.ok(core, "long-running core service is required");
  assert.equal(core.profiles, undefined);
  assert.equal(core.ports, undefined, "core listeners must not be host-published");
  assert.deepEqual((core.expose ?? []).map(String).sort(), ["8080", "8443"]);
  assert.deepEqual(core.networks, ["data", "storage-client", "variant-origin"]);
  assert.equal(core.environment?.ZAPNA_CORE_PUBLIC_LISTEN_ADDR, ":8080");
  assert.equal(core.environment?.ZAPNA_CORE_INTERNAL_LISTEN_ADDR, ":8443");
  assert.deepEqual(new Set(core.secrets ?? []), new Set([
    "postgres_app_password",
    "internal_ca_cert",
    "core_internal_tls_cert",
    "core_internal_tls_key",
    "upload_provider_environment",
    "upload_s3_credentials",
    "upload_storage_ref_keyring",
    "upload_variant_origin_token",
  ]));
});

test("Task 2 Compose uses separate persistent secret authorities and real provisioners", async () => {
  const compose = parse(await readFile(activeComposePath, "utf8"));
  assert.equal(compose.secrets.seaweed_s3_config, undefined);
  assert.equal(compose.secrets.openbao_provision_token, undefined);
  assert.equal(compose.secrets.core_database_url, undefined);
  for (const name of ["openbao_transit_token", "upload_s3_credentials", "postgres_app_password"]) assert.ok(compose.secrets[name], name);
  assert.deepEqual(new Set(compose.services.seaweed.secrets), new Set([
    "internal_ca_cert", "openbao_transit_token", "upload_s3_credentials", "upload_provider_environment", "seaweed_tls_cert", "seaweed_tls_key",
  ]));
  assert.notDeepEqual(compose.services["storage-provision"].entrypoint, ["/bin/false"]);
  assert.match(compose.services.seaweed.entrypoint.join(" "), /render-seaweed-config\.sh/);
  assert.ok(compose.services.postgres.secrets.includes("postgres_app_password"));
  assert.deepEqual(compose.services["seaweed-bootstrap"].profiles, ["operator-bootstrap"]);
  assert.deepEqual(Object.keys(compose.services["seaweed-bootstrap"].networks), ["storage-bootstrap"]);
  assert.deepEqual(compose.services["seaweed-bootstrap"].networks["storage-bootstrap"].aliases, ["seaweed"]);
  assert.equal(compose.services["seaweed-bootstrap"].ports, undefined);
  assert.doesNotMatch(compose.services["seaweed-bootstrap"].command.join(" "), /-iam=true|-s3\.config=/);
  assert.deepEqual(compose.services["storage-provision"].networks, ["storage-bootstrap"]);
  assert.equal(compose.services["storage-provision"].environment.ZAPNA_STORAGE_BOOTSTRAP_ENDPOINT, "https://seaweed:8333");
  assert.ok(!compose.services["storage-provision"].secrets?.includes("upload_s3_credentials"));
  assert.ok(!compose.services["storage-ingress"].depends_on?.["seaweed-bootstrap"]);
});

test("OpenBao runs as the pinned image user with writable image-owned persistent mount targets", async () => {
  const [compose, config] = await Promise.all([
    readFile(activeComposePath, "utf8").then(parse),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/openbao/openbao.hcl"), "utf8"),
  ]);
  const openbao = compose.services.openbao;
  assert.equal(openbao.user, "100:1000");
  assert.equal(openbao.environment.SKIP_CHOWN, "1");
  assert.equal(openbao.environment.BAO_SKIP_DROP_ROOT, undefined);
  assert.ok(openbao.volumes.includes("openbao-data:/openbao/file"));
  assert.ok(openbao.volumes.includes("openbao-audit:/openbao/logs"));
  assert.deepEqual(openbao.cap_drop, ["ALL"]);
  assert.deepEqual(openbao.tmpfs, ["/tmp:size=16m,mode=1770,uid=100,gid=1000"]);
  assert.match(config, /file_path\s*=\s*"\/openbao\/logs\/audit\.log"/);
  assert.match(config, /path\s*=\s*"\/openbao\/file"/);
  assert.doesNotMatch(config, /\/openbao\/(?:data|audit)/);
});

test("Seaweed bootstrap and runtime use the pinned image data owner without startup capabilities", async () => {
  const compose = parse(await readFile(activeComposePath, "utf8"));
  for (const serviceName of ["seaweed-bootstrap", "seaweed"]) {
    const service = compose.services[serviceName];
    assert.equal(service.user, "1000:1000", serviceName);
    assert.ok(service.volumes.includes("seaweed-data:/data"), serviceName);
    assert.deepEqual(service.cap_drop, ["ALL"], serviceName);
    assert.equal(service.cap_add, undefined, serviceName);
    assert.ok(service.tmpfs.some((mount) => mount === "/tmp:size=64m,mode=1770,uid=1000,gid=1000"), serviceName);
  }
  assert.ok(compose.services.seaweed.tmpfs.includes("/run/seaweed-config:size=1m,mode=0700,uid=1000,gid=1000"));
});

test("Seaweed bootstrap and runtime share one clean-volume data preparation boundary", async () => {
  const [compose, renderer, preparer] = await Promise.all([
    readFile(activeComposePath, "utf8").then(parse),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/seaweed/render-seaweed-config.sh"), "utf8"),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/seaweed/prepare-data.sh"), "utf8"),
  ]);
  const mount = "./seaweed/prepare-data.sh:/opt/zapna/prepare-seaweed-data.sh:ro";
  assert.ok(compose.services.seaweed.volumes.includes(mount));
  assert.ok(compose.services["seaweed-bootstrap"].volumes.includes(mount));
  assert.deepEqual(compose.services["seaweed-bootstrap"].entrypoint, ["/bin/sh", "/opt/zapna/prepare-seaweed-data.sh"]);
  assert.match(renderer, /exec \/bin\/sh \/opt\/zapna\/prepare-seaweed-data\.sh "\$@"/);
  assert.match(preparer, /mkdir -p \/data\/master/);
  assert.match(preparer, /chmod 0700 \/data\/master/);
  assert.match(preparer, /exec \/entrypoint\.sh "\$@"/);
  assert.doesNotMatch(preparer, /sudo|su-exec|chown|chmod 777/);
});

test("production services pin image-native non-root identities without startup capabilities", async () => {
  const compose = parse(await readFile(activeComposePath, "utf8"));
  const expected = {
    postgres: "70:70",
    clamd: "100:101",
    "storage-ingress": "1001:1001",
    core: "1000:1000",
  };
  for (const [serviceName, user] of Object.entries(expected)) {
    const service = compose.services[serviceName];
    assert.equal(service.user, user, serviceName);
    assert.deepEqual(service.cap_drop, ["ALL"], serviceName);
    assert.equal(service.cap_add, undefined, serviceName);
  }
  for (const mount of ["/config:size=8m,mode=0700,uid=1001,gid=1001", "/data:size=8m,mode=0700,uid=1001,gid=1001", "/tmp:size=8m,mode=1770,uid=1001,gid=1001", "/run/caddy-bin:size=64m,mode=0700,uid=1001,gid=1001,exec"]) {
    assert.ok(compose.services["storage-ingress"].tmpfs.includes(mount), mount);
  }
});

test("Caddy strips its unnecessary file capability inside owned tmpfs before non-root exec", async () => {
  const [compose, wrapper] = await Promise.all([
    readFile(activeComposePath, "utf8").then(parse),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/storage-ingress/run-unprivileged.sh"), "utf8"),
  ]);
  const ingress = compose.services["storage-ingress"];
  assert.deepEqual(ingress.entrypoint, ["/bin/sh", "/opt/zapna/run-caddy-unprivileged.sh"]);
  assert.deepEqual(ingress.command, ["run", "--config", "/etc/caddy/Caddyfile", "--adapter", "caddyfile"]);
  assert.ok(ingress.volumes.includes("./storage-ingress/run-unprivileged.sh:/opt/zapna/run-caddy-unprivileged.sh:ro"));
  assert.match(wrapper, /cp \/usr\/bin\/caddy \/run\/caddy-bin\/caddy-unprivileged/);
  assert.match(wrapper, /chmod 0500 \/run\/caddy-bin\/caddy-unprivileged/);
  assert.match(wrapper, /exec \/run\/caddy-bin\/caddy-unprivileged "\$@"/);
  assert.doesNotMatch(wrapper, /setcap|cap_add|sudo|su-exec/);
});

test("Postgres init mounts avoid nested bind targets under a read-only parent", async () => {
  const compose = parse(await readFile(activeComposePath, "utf8"));
  const mounts = compose.services.postgres.volumes;
  assert.ok(mounts.includes("./postgres/init/01-create-test-role.sh:/docker-entrypoint-initdb.d/01-create-test-role.sh:ro"));
  assert.ok(mounts.includes("./lib/file-secret.lib:/docker-entrypoint-initdb.d/file-secret.lib:ro"));
  assert.equal(mounts.includes("./postgres/init:/docker-entrypoint-initdb.d:ro"), false);
});

test("Seaweed runtime renderer validates source secrets before tmpfs-only config rendering", async () => {
  const [source, dataPreparation] = await Promise.all([
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/seaweed/render-seaweed-config.sh"), "utf8"),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/seaweed/prepare-data.sh"), "utf8"),
  ]);
  assert.match(source, /\/run\/secrets\/openbao_transit_token/);
  assert.match(source, /\/run\/secrets\/upload_s3_credentials/);
  assert.match(source, /\/run\/seaweed-config\/s3\.json/);
  assert.match(source, /umask 077/);
  assert.match(source, /exec \/bin\/sh \/opt\/zapna\/prepare-seaweed-data\.sh \"\$@\"/);
  assert.match(dataPreparation, /exec \/entrypoint\.sh \"\$@\"/);
  assert.doesNotMatch(source, /echo .*token|echo .*access|echo .*secret/i);
});

test("Postgres app role and core launchers share one SCRAM password authority", async () => {
  const [composeSource, initSource, launcherSource, librarySource, runtimeLibrarySource, rendererSource] = await Promise.all([
    readFile(activeComposePath, "utf8"),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/postgres/init/01-create-test-role.sh"), "utf8"),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/run-core-tests.sh"), "utf8"),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/lib/file-secret.lib"), "utf8"),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/lib/core-runtime-environment.lib"), "utf8"),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/seaweed/render-seaweed-config.sh"), "utf8"),
  ]);
  assert.match(composeSource, /POSTGRES_INITDB_ARGS:\s*--auth-local=peer --auth-host=scram-sha-256/);
  assert.match(initSource, /\/run\/secrets\/postgres_app_password/);
  assert.match(initSource, /PASSWORD :'role_password'/);
  assert.match(launcherSource, /\/run\/secrets\/postgres_app_password/);
  assert.match(launcherSource, /load_zapna_database_environment \/run\/secrets\/postgres_app_password/);
  assert.match(runtimeLibrarySource, /postgres:\/\/zapna_v2029_test:/);
  assert.match(launcherSource, /ZAPNA_TEST_TERMINAL_EVENT/);
  assert.match(launcherSource, /terminal_event_status=\$\(mktemp\)/);
  assert.match(launcherSource, /printf '%s\\n' "\$test_status" >"\$terminal_event_status"/);
  assert.match(launcherSource, /"Action\\":\\"pass/);
  assert.match(launcherSource, /"Action\\":\\"skip/);
  assert.match(launcherSource, /trap 'rm -f/);
  assert.doesNotMatch(launcherSource, /terminal_event_source|ulimit -f/);
  assert.match(librarySource, /read_bounded_file_secret/);
  assert.match(initSource, /read_bounded_file_secret \/run\/secrets\/postgres_app_password 32 128/);
  assert.match(runtimeLibrarySource, /read_bounded_file_secret "\$1" 32 128/);
  assert.match(rendererSource, /read_bounded_file_secret \/run\/secrets\/openbao_transit_token 16 4096/);
  assert.doesNotMatch(initSource + launcherSource, /\*\[!A-Za-z0-9\._-\]\*/);
  assert.doesNotMatch(composeSource + initSource + launcherSource + runtimeLibrarySource, /trust|core_database_url/i);
});

test("Postgres init explicitly requires peer local auth and SCRAM host auth", async () => {
  const compose = parse(await readFile(activeComposePath, "utf8"));
  assert.equal(compose.services.postgres.environment.POSTGRES_INITDB_ARGS, "--auth-local=peer --auth-host=scram-sha-256");
});

test("ClamAV retains bounded CPU and memory reservations below its hard limits", async () => {
  const compose = parse(await readFile(activeComposePath, "utf8"));
  assert.deepEqual(compose.services.clamd.deploy.resources.reservations, { cpus: "0.5", memory: "2G" });
  assert.deepEqual(compose.services.clamd.deploy.resources.limits, { cpus: "2.0", memory: "4G" });
});

test("valid Plan 11 topology satisfies the reusable Compose policy", () => {
  const report = verifyComposeModel(validComposeModel());
  assert.equal(report.ok, true, JSON.stringify(report));
  assert.deepEqual(report.failed_rule_ids, []);
});

test("every service mount exactly matches its executable file-secret consumers", async () => {
  const compose = parse(await readFile(activeComposePath, "utf8"));
  const sourceRoot = join(repoRoot, "infra/v2-029-upload-evidence");
  const associatedSources = {
    postgres: ["postgres/init/01-create-test-role.sh"],
    openbao: ["openbao/openbao.hcl", "openbao/operator-command.sh"],
    seaweed: ["seaweed/render-seaweed-config.sh"],
    "seaweed-bootstrap": [],
    "storage-ingress": ["storage-ingress/Caddyfile"],
    "variant-cache": ["nginx/nginx.conf", "nginx/render-cache-config.sh", "nginx/origin-proxy-common.conf", "nginx/cache-mode-on.conf", "nginx/cache-mode-off.conf", "nginx/run-cache.sh"],
    clamd: [],
    "database-migrate": ["run-core-migrate.sh", "lib/core-runtime-environment.lib"],
    "upload-cache-candidate": ["run-cache-candidate.sh", "lib/core-runtime-environment.lib"],
    core: ["run-core-service.sh"],
    "core-test": ["run-core-tests.sh"],
    "storage-provision": [],
    "provider-verify": ["run-s3-tests.sh"],
  };
  assert.deepEqual(Object.keys(uploadRCServiceSecretMounts).sort(), Object.keys(associatedSources).sort());
  for (const [serviceName, files] of Object.entries(associatedSources)) {
    const source = [JSON.stringify(compose.services[serviceName])];
    for (const file of files) source.push(await readFile(join(sourceRoot, file), "utf8"));
    const consumed = [...new Set(source.flatMap((value) => [...value.matchAll(/\/run\/secrets\/([A-Za-z0-9_]+)/g)].map((match) => match[1])))].sort();
    assert.deepEqual(consumed, [...uploadRCServiceSecretMounts[serviceName]].sort(), serviceName);
    assert.deepEqual([...(compose.services[serviceName].secrets ?? [])].sort(), consumed, `${serviceName} mounts`);
  }
});

const mutations = [
  ["forbidden service", "service.forbidden", (model) => { model.services.minio = service("example/minio", ["data"]); }],
  ["missing required service", "service.required", (model) => { delete model.services.seaweed; }],
  ["missing private storage ingress", "service.required", (model) => { delete model.services["storage-ingress"]; }],
  ["unpinned image", "image.digest_pinned", (model) => { model.services.openbao.image = "example/openbao:1.0"; }],
  ["unapproved local image", "image.digest_pinned", (model) => { model.services.openbao.image = uploadRCSeaweedPatchedImage; }],
  ["missing Seaweed patch build", "seaweed.patch_build_contract", (model) => { delete model.services.seaweed.build; }],
  ["wrong Seaweed patch build context", "seaweed.patch_build_contract", (model) => { model.services.seaweed.build.context = "C:/repo/infra/unreviewed"; }],
  ["missing Seaweed reproducible epoch", "seaweed.patch_build_contract", (model) => { delete model.services.seaweed.build.args; }],
  ["wrong Seaweed reproducible epoch", "seaweed.patch_build_contract", (model) => { model.services.seaweed.build.args.SOURCE_DATE_EPOCH = "0"; }],
  ["Seaweed default provenance enabled", "seaweed.patch_build_contract", (model) => { model.services.seaweed.build.provenance = "true"; }],
  ["bootstrap build override", "seaweed.patch_build_contract", (model) => { model.services["seaweed-bootstrap"].build = model.services.seaweed.build; }],
  ["bootstrap image drift", "seaweed.patch_build_contract", (model) => { model.services["seaweed-bootstrap"].image = `example/seaweed:1.0@${digest}`; }],
  ["non-amd64 image platform", "image.linux_amd64_required", (model) => { model.services.seaweed.platform = "linux/arm64"; }],
  ["published admin port", "service.admin_ports_private", (model) => { model.services.openbao.ports = ["8200:8200"]; }],
  ["host networking", "service.host_network_forbidden", (model) => { model.services.seaweed.network_mode = "host"; }],
  ["shared service network namespace", "service.network_namespace_share_forbidden", (model) => {
    model.services.sidecar = service("example/sidecar", ["data"]);
    delete model.services.sidecar.networks;
    model.services.sidecar.network_mode = "service:seaweed";
  }],
  ["privileged service", "service.privileged_forbidden", (model) => { model.services.seaweed.privileged = true; }],
  ["added Linux capability", "service.cap_add_forbidden", (model) => { model.services.openbao.cap_add = ["IPC_LOCK"]; }],
  ["literal secret environment", "secret.literal_environment_forbidden", (model) => { model.services["core-test"].environment.AWS_SECRET_ACCESS_KEY = "literal"; }],
  ["literal OpenBao unseal share", "secret.literal_environment_forbidden", (model) => { model.services.openbao.environment.OPENBAO_UNSEAL_SHARE = "synthetic-share"; }],
  ["missing healthcheck", "service.healthcheck_required", (model) => { delete model.services.clamd.healthcheck; }],
  ["disabled healthcheck", "service.healthcheck_required", (model) => { model.services.clamd.healthcheck = { disable: true }; }],
  ["storage ingress healthcheck that bypasses the pinned TLS probe", "storage_ingress.healthcheck_contract", (model) => { model.services["storage-ingress"].healthcheck.test = ["CMD", "wget", "--no-check-certificate", "https://storage-ingress:8333/healthz"]; }],
  ["published core listener", "core.listener_contract", (model) => { model.services.core.ports = ["8443:8443"]; }],
  ["missing private core listener", "core.listener_contract", (model) => { model.services.core.expose = ["8080"]; }],
  ["profile-gated production core", "core.listener_contract", (model) => { model.services.core.profiles = ["verification"]; }],
  ["missing core migration prerequisite", "core.prerequisite_contract", (model) => { delete model.services.core.depends_on["database-migrate"]; }],
  ["variant cache public-base authority drift", "variant_cache.service_contract", (model) => { model.services["variant-cache"].environment.ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL = "https://images.other.test/assets"; }],
  ["additive service without a healthcheck", "service.healthcheck_required", (model) => {
    model.services.sidecar = service("example/sidecar", ["data"]);
    delete model.services.sidecar.healthcheck;
  }],
  ["secret file outside the Compose secret mount", "secret.literal_environment_forbidden", (model) => { model.services["core-test"].environment.AWS_SHARED_CREDENTIALS_FILE = "C:/deployment/credentials"; }],
  ["missing resource limit", "service.resource_limits_required", (model) => { delete model.services.postgres.deploy.resources.limits.memory; }],
  ["additive service without resource limits", "service.resource_limits_required", (model) => {
    model.services.sidecar = service("example/sidecar", ["data"]);
    delete model.services.sidecar.deploy;
  }],
  ["OpenBao swap access", "openbao.swap_forbidden", (model) => { model.services.openbao.memswap_limit = "2G"; }],
  ["OpenBao swap access hidden by zero swappiness", "openbao.swap_forbidden", (model) => { model.services.openbao.memswap_limit = "2G"; model.services.openbao.mem_swappiness = 0; }],
  ["OpenBao root-owned tmpfs", "openbao.tmpfs_authority", (model) => { model.services.openbao.tmpfs = ["/tmp:size=16m,mode=1770"]; }],
  ["non-internal network", "network.internal_required", (model) => { model.networks.kms.internal = false; }],
  ["missing production restart policy", "service.restart_policy_required", (model) => { delete model.services.seaweed.restart; }],
  ["wrong data membership", "network.data_membership", (model) => { model.services.postgres.networks = ["kms"]; }],
  ["additive service on data", "network.data_membership", (model) => { model.services.intruder = service("example/intruder", ["data"]); }],
  ["additive service on storage client", "network.storage_client_membership", (model) => { model.services.intruder = service("example/intruder", ["storage-client"]); }],
  ["core direct storage-origin reach", "network.storage_origin_membership", (model) => { model.services["core-test"].networks = ["data", "storage-origin"]; }],
  ["additive service on storage origin", "network.storage_origin_membership", (model) => { model.services.intruder = service("example/intruder", ["storage-origin"]); }],
  ["ingress KMS reach", "network.kms_membership", (model) => { model.services["storage-ingress"].networks = ["data", "kms", "storage-origin"]; }],
  ["wrong KMS membership", "network.kms_membership", (model) => { model.services["core-test"].networks = ["data", "kms"]; }],
  ["unlisted service on KMS", "network.kms_membership", (model) => { model.services.intruder = service("example/intruder", ["kms"]); }],
  ["additive service on storage bootstrap", "network.storage_bootstrap_membership", (model) => { model.services.intruder = service("example/intruder", ["storage-bootstrap"]); }],
  ["missing consumed Seaweed provider environment mount", "secret.consumer_mounts_required", (model) => { model.services.seaweed.secrets = model.services.seaweed.secrets.filter((name) => name !== "upload_provider_environment"); }],
  ["extra unconsumed OpenBao secret mount", "secret.consumer_mounts_required", (model) => { model.services.openbao.secrets.push("upload_s3_credentials"); }],
  ["extra secret mount on a zero-secret service", "secret.consumer_mounts_required", (model) => { model.services.clamd.secrets.push("internal_ca_cert"); }],
  ["direct core OpenBao dependency", "core_test.openbao_forbidden", (model) => { model.services["core-test"].depends_on = ["openbao"]; }],
  ["direct production core OpenBao dependency", "core.openbao_forbidden", (model) => { model.services.core.depends_on = ["openbao"]; }],
];

for (const [name, ruleID, mutate] of mutations) {
  test(`Compose policy rejects ${name}`, () => {
    const model = validComposeModel();
    mutate(model);
    assert.ok(failedRuleIDs(model).includes(ruleID), JSON.stringify(verifyComposeModel(model)));
  });
}

test("CLI renders Compose through Docker and emits a bounded JSON report", async (t) => {
  const docker = spawnSync("docker", ["compose", "version"], { cwd: repoRoot, encoding: "utf8" });
  assert.equal(docker.status, 0, "Docker Compose is required for the Plan 11 policy gate");
  const temp = await mkdtemp(join(tmpdir(), "v2-029-compose-policy-"));
  t.after(() => rm(temp, { recursive: true, force: true }));
  const composePath = join(temp, "compose.yaml");
  await writeFile(composePath, stringify(validComposeModel()), "utf8");

  const result = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "verify-compose", "--compose", composePath, "--report", "json"], {
    cwd: repoRoot,
    encoding: "utf8",
  });
  assert.equal(result.status, 0, `${result.stderr}\n${result.stdout}`);
  const report = JSON.parse(result.stdout);
  assert.equal(report.ok, true);
  assert.deepEqual(report.failed_rule_ids, []);
  assert.deepEqual(new Set(report.service_names), new Set(Object.keys(validComposeModel().services)));
  assert.deepEqual(Object.keys(report).sort(), ["checks", "failed_rule_ids", "image_refs", "ok", "schema_version", "service_names"]);
});

test("CLI rejects KMS reachability inherited through a shared service network namespace", async (t) => {
  const docker = spawnSync("docker", ["compose", "version"], { cwd: repoRoot, encoding: "utf8" });
  assert.equal(docker.status, 0, "Docker Compose is required for the Plan 11 policy gate");
  const temp = await mkdtemp(join(tmpdir(), "v2-029-compose-namespace-"));
  t.after(() => rm(temp, { recursive: true, force: true }));
  const composePath = join(temp, "compose.yaml");
  const model = validComposeModel();
  model.services.sidecar = service("example/sidecar", ["data"]);
  delete model.services.sidecar.networks;
  model.services.sidecar.network_mode = "service:seaweed";
  await writeFile(composePath, stringify(model), "utf8");

  const result = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "verify-compose", "--compose", composePath, "--report", "json"], {
    cwd: repoRoot,
    encoding: "utf8",
  });
  assert.equal(result.status, 1);
  assert.ok(JSON.parse(result.stdout).failed_rule_ids.includes("service.network_namespace_share_forbidden"));
});

test("active Task 2 Compose passes with bounded unresolved deployment secret paths", async () => {
  const result = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "verify-compose", "--compose", activeComposePath, "--allow-unresolved-deployment-secret-paths", "--report", "json"], {
    cwd: repoRoot,
    encoding: "utf8",
  });
  assert.equal(result.status, 0, `${result.stderr}\n${result.stdout}`);
  const report = JSON.parse(result.stdout);
  assert.equal(report.ok, true);
  assert.ok(report.service_names.includes("storage-ingress"));
  assert.ok(report.image_refs.includes(uploadRCImages.storageIngress));
  assert.doesNotMatch(result.stdout + result.stderr, /deployment-secrets|ZAPNA_V2_029_.*_FILE/i);
});

test("Task 2 source configuration pins TLS-only SeaweedFS, bounded Caddy ingress, and least-privilege OpenBao", async () => {
  const [composeSource, caddyfile, openbaoConfig, transitPolicy, provisionPolicy, seaweedSchemaSource, openbaoOperator, startDrainTest, stopDrainTest] = await Promise.all([
    readFile(activeComposePath, "utf8"),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/storage-ingress/Caddyfile"), "utf8"),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/openbao/openbao.hcl"), "utf8"),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/openbao/transit-policy.hcl"), "utf8"),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/openbao/provision-policy.hcl"), "utf8"),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/seaweed/s3-config.schema.json"), "utf8"),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/openbao/operator-command.sh"), "utf8"),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/storage-ingress/start-drain-test.sh"), "utf8"),
    readFile(join(repoRoot, "infra/v2-029-upload-evidence/storage-ingress/stop-drain-test.sh"), "utf8"),
  ]);
  const compose = parse(composeSource);
  assert.equal(compose.services.seaweed.image, uploadRCImages.seaweed);
  assert.equal(compose.services["seaweed-bootstrap"].image, uploadRCImages.seaweed);
  assert.deepEqual(compose.services.seaweed.build, {
    context: "./seaweed-patched",
    dockerfile: "Dockerfile",
    args: { SOURCE_DATE_EPOCH: "1779774085" },
    provenance: false,
  });
  assert.equal(compose.services["seaweed-bootstrap"].build, undefined);
  assert.equal(compose.services.openbao.image, uploadRCImages.openbao);
  assert.equal(compose.services.postgres.image, uploadRCImages.postgres);
  assert.equal(compose.services.clamd.image, uploadRCImages.clamd);
  assert.equal(compose.services["storage-ingress"].image, uploadRCImages.storageIngress);
  for (const service of ["postgres", "openbao", "seaweed", "storage-ingress", "clamd", "database-migrate", "upload-cache-candidate", "core", "variant-cache", "core-test", "storage-provision", "provider-verify"]) {
    assert.equal(compose.services[service].platform, "linux/amd64", service);
  }
  const seaweedCommand = compose.services.seaweed.command.join(" ");
  const bootstrapCommand = compose.services["seaweed-bootstrap"].command.join(" ");
  assert.match(seaweedCommand, /-iam=true\b/);
  assert.match(seaweedCommand, /-s3\.port=8333\b/);
  assert.match(seaweedCommand, /-s3\.port\.https=0\b/);
  assert.match(bootstrapCommand, /-s3\.port=8333\b/);
  assert.match(bootstrapCommand, /-s3\.port\.https=0\b/);
  assert.match(seaweedCommand, /-s3\.cert\.file=\/run\/secrets\/seaweed_tls_cert\b/);
  assert.match(seaweedCommand, /-s3\.key\.file=\/run\/secrets\/seaweed_tls_key\b/);
  assert.match(seaweedCommand, /-s3\.config=\/run\/seaweed-config\/s3\.json\b/);
  assert.equal(compose.services["core-test"].environment.ZAPNA_TEST_S3_ENDPOINT, uploadRCS3Endpoint);
  assert.deepEqual(compose.services["core-test"].networks, ["data", "storage-client"]);
  assert.deepEqual(compose.services["provider-verify"].networks, ["storage-client"]);
  assert.equal(compose.services["provider-verify"].secrets.includes("postgres_app_password"), false);
  assert.deepEqual(compose.services["storage-ingress"].networks, ["storage-client", "storage-origin"]);
  assert.deepEqual(compose.services.seaweed.networks, ["storage-origin", "kms"]);
  assert.deepEqual(compose.services.openbao.networks, ["kms"]);
  assert.deepEqual(new Set(compose.services["storage-ingress"].secrets), new Set(["storage_ingress_tls_cert", "storage_ingress_tls_key", "internal_ca_cert"]));
  assert.deepEqual(compose.services["storage-ingress"].healthcheck.test, storageIngressHealthcheck);
  for (const name of ["postgres", "openbao", "seaweed", "storage-ingress", "clamd", "core", "variant-cache"]) {
    assert.equal(compose.services[name].restart, "unless-stopped", name);
  }

  assert.match(caddyfile, /admin off/);
  assert.match(caddyfile, /auto_https off/);
  assert.match(caddyfile, /metrics/);
  assert.match(caddyfile, /servers :\{\$ZAPNA_STORAGE_PORT:8333\}[\s\S]*name storage_ingress/);
  assert.match(caddyfile, /read_body \{\$ZAPNA_STORAGE_REQUEST_BODY_TIMEOUT:15m\}/);
  assert.match(caddyfile, /https:\/\/:\{\$ZAPNA_STORAGE_DRAIN_PORT:9443\}[\s\S]*metrics \/internal\/storage-drain\/metrics/);
  assert.match(caddyfile, /@not_drain_metrics not path \/internal\/storage-drain\/metrics[\s\S]*respond @not_drain_metrics 404/);
  assert.match(caddyfile, /reverse_proxy https:\/\/seaweed:8333/);
  assert.match(caddyfile, /header_up Host \{hostport\}/);
  assert.match(caddyfile, /tls_trust_pool file \/run\/secrets\/internal_ca_cert/);
  assert.match(caddyfile, /tls_server_name seaweed/);
  assert.match(caddyfile, /X-Amz-Server-Side-Encryption-Bucket-Key-Enabled/i);
  assert.match(caddyfile, /respond @bucket_key_requested 400/);
  assert.match(caddyfile, /exclude http\.log\.error/);
  assert.match(caddyfile, /include http\.log\.error/);
  assert.match(caddyfile, /request delete/);
  assert.match(caddyfile, new RegExp(`event ${uploadRCCaddyFailureMarker}`));
  assert.doesNotMatch(caddyfile, /credential|access[_-]?key|secret[_-]?key|log_append/i);
  assert.match(startDrainTest, /ZAPNA_STORAGE_PORT.*18333/);
  assert.match(startDrainTest, /ZAPNA_STORAGE_DRAIN_PORT.*19443/);
  assert.match(startDrainTest, /ZAPNA_STORAGE_REQUEST_BODY_TIMEOUT.*2s/);
  assert.match(startDrainTest, /exec \/run\/caddy-bin\/caddy-unprivileged run --config \/etc\/caddy\/Caddyfile --adapter caddyfile/);
  assert.match(stopDrainTest, /kill "\$pid"/);
  assert.doesNotMatch(startDrainTest + stopDrainTest, /credential|token|secret|curl|wget/i);

  assert.match(openbaoConfig, /storage "raft"[\s\S]*path\s*=\s*"\/openbao\/file"[\s\S]*node_id\s*=\s*"zapna-v2-029-single-node"/);
  assert.match(openbaoConfig, /listener "tcp"[\s\S]*tls_cert_file\s*=\s*"\/run\/secrets\/openbao_tls_cert"[\s\S]*tls_key_file\s*=\s*"\/run\/secrets\/openbao_tls_key"[\s\S]*tls_client_ca_file\s*=\s*"\/run\/secrets\/internal_ca_cert"/);
  assert.match(openbaoConfig, /ui\s*=\s*false/);
  assert.match(openbaoConfig, /audit "file" "zapna-v2-029"[\s\S]*file_path\s*=\s*"\/openbao\/logs\/audit\.log"[\s\S]*log_raw\s*=\s*"false"/);
  assert.doesNotMatch(openbaoConfig, /disable_mlock|IPC_LOCK|tls_disable\s*=\s*true/i);
  assert.match(transitPolicy, /path "transit\/encrypt\/zapna-v2-029-upload"[\s\S]*capabilities\s*=\s*\["update"\]/);
  assert.match(transitPolicy, /path "transit\/decrypt\/zapna-v2-029-upload"[\s\S]*capabilities\s*=\s*\["update"\]/);
  assert.doesNotMatch(transitPolicy, /transit\/keys|sys\/policies|auth\/token/i);
  assert.doesNotMatch(provisionPolicy, /sys\/audit|auth\/token\/create"/);
  for (const path of ["sys/mounts/transit", "transit/keys/zapna-v2-029-upload", "sys/policies/acl/zapna-v2-029-upload-runtime", "auth/token/create/zapna-v2-029-upload-runtime"]) {
    assert.match(provisionPolicy, new RegExp(path.replaceAll("/", "\\/")));
  }
  assert.match(openbaoOperator, /read_operation_id/);
  assert.equal((openbaoOperator.match(/-metadata=zapna_operation="\$operation_id"/g) ?? []).length, 2);
  assert.doesNotMatch(openbaoOperator, /zapna_operation=.*\$\{?[A-Z_]+/);
  const openbaoSchema = JSON.parse(seaweedSchemaSource).properties.kms.properties.providers.properties.openbao;
  assert.equal(openbaoSchema.properties.type.const, "openbao");
  assert.equal(openbaoSchema.properties.address.const, "https://openbao:8200");
  assert.equal(openbaoSchema.properties.transit_path.const, "transit");
  assert.equal(openbaoSchema.properties.ca_cert.const, "/run/secrets/internal_ca_cert");
  assert.equal(openbaoSchema.properties.tls_skip_verify.const, false);
  assert.equal(openbaoSchema.properties.cache_enabled, undefined);
  assert.equal(openbaoSchema.properties.cache_ttl, undefined);
  assert.equal(openbaoSchema.properties.max_cache_size, undefined);
  const actions = JSON.parse(seaweedSchemaSource).properties.identities.items.properties.actions.items.enum;
  assert.deepEqual(actions, ["Read:zapna-private-uploads/raw/*", "Write:zapna-private-uploads/raw/*", "Read:zapna-private-uploads/variants/*", "Write:zapna-private-uploads/variants/*"]);
});

test("CLI resolves only exact required top-level deployment secret paths", async (t) => {
  const temp = await mkdtemp(join(tmpdir(), "v2-029-compose-secrets-"));
  t.after(() => rm(temp, { recursive: true, force: true }));
  const composePath = join(temp, "compose.yaml");
  await writeFile(composePath, stringify(validUnresolvedSecretComposeModel()), "utf8");

  const allowed = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "verify-compose", "--compose", composePath, "--allow-unresolved-deployment-secret-paths", "--report", "json"], {
    cwd: repoRoot,
    encoding: "utf8",
  });
  assert.equal(allowed.status, 0, `${allowed.stderr}\n${allowed.stdout}`);
  assert.doesNotMatch(allowed.stdout + allowed.stderr, /deployment-secrets|ZAPNA_V2_029_.*_FILE/i);

  const unsafeModel = validUnresolvedSecretComposeModel();
  unsafeModel.secrets.upload_s3_credentials.file = "${ZAPNA_V2_029_UPLOAD_S3_CREDENTIALS_FILE:-committed-default}";
  await writeFile(composePath, stringify(unsafeModel), "utf8");
  const rejected = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "verify-compose", "--compose", composePath, "--allow-unresolved-deployment-secret-paths", "--report", "json"], {
    cwd: repoRoot,
    encoding: "utf8",
  });
  assert.equal(rejected.status, 1);
  assert.deepEqual(JSON.parse(rejected.stdout).failed_rule_ids, ["compose.render"]);
  assert.doesNotMatch(rejected.stdout + rejected.stderr, /committed-default/i);
});

test("CLI never interpolates or reports caller environment secrets", async (t) => {
  const temp = await mkdtemp(join(tmpdir(), "v2-029-compose-interpolation-"));
  t.after(() => rm(temp, { recursive: true, force: true }));
  const composePath = join(temp, "compose.yaml");
  const model = validComposeModel();
  model.services.seaweed.image = `\${REVIEW_SENTINEL}:1.0@${digest}`;
  await writeFile(composePath, stringify(model), "utf8");
  const sentinel = "top-secret-review-sentinel";

  const result = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "verify-compose", "--compose", composePath, "--report", "json"], {
    cwd: repoRoot,
    encoding: "utf8",
    env: { ...process.env, REVIEW_SENTINEL: sentinel },
  });
  assert.equal(result.status, 1);
  assert.deepEqual(JSON.parse(result.stdout).failed_rule_ids, ["compose.render"]);
  assert.doesNotMatch(result.stdout + result.stderr, new RegExp(sentinel, "i"));
});

const cacheVerificationPhaseIDs = [
  "cache.preflight_healthy",
  "cache.miss_verified",
  "cache.hit_authorized_each_request",
  "cache.revocation_denied",
  "cache.origin_outage_denied",
  "cache.mtls_sni_denied",
  "cache.public_boundary_denied",
  "cache.disabled_still_authorized",
];

test("cache verification reuses one bounded ordered live-drill plan", async () => {
  const stack = await import("./upload-rc-stack.ts");
  assert.equal(typeof stack.buildCacheVerificationPlan, "function");
  const mergedAuthority = "C:/synthetic/secrets/synthetic-compose-merged.snapshot.json";
  const composeEnvironment = { ZAPNA_V2_029_TEST_SECRETS_ROOT: "C:/synthetic/secrets" };
  const plan = stack.buildCacheVerificationPlan({
    composePath: activeComposePath,
    composePaths: [mergedAuthority],
    projectName: "zapna-v2-029-synthetic-0123456789ab",
    composeProfiles: ["synthetic-test"],
    composeEnvironment,
    reportFile: "C:/evidence/cache-drill.json",
    requireHitAuthorization: true,
  });
  assert.deepEqual(plan.map((phase) => phase.phase_id), cacheVerificationPhaseIDs);
  const commands = plan.flatMap((phase) => [...phase.commands, ...phase.cleanup]);
  assert.ok(commands.length > cacheVerificationPhaseIDs.length);
  assert.ok(commands.every((command) => command.executable === "docker" && command.argv[0] === "compose"));
  assert.ok(commands.every((command) => command.argv.includes("--project-name") && command.argv.includes("zapna-v2-029-synthetic-0123456789ab")));
  assert.ok(commands.every((command) => command.argv.filter((value) => value === "--profile").length === 2));
  assert.ok(commands.every((command) => command.argv.includes("synthetic-test") && command.argv.includes("verification")));
  assert.ok(commands.every((command) => command.argv.filter((value) => value === "-f").length === 1 && command.argv.includes(mergedAuthority)));
  assert.ok(commands.every((command) => !command.argv.includes(activeComposePath)));
  assert.ok(commands.every((command) => command.environment === composeEnvironment));
  assert.ok(commands.every((command) => !command.argv.join(" ").includes("a".repeat(64))), "public refs are carried over stdin, not argv");
  const candidatePoll = plan[0].commands.find((command) => command.phase_id === "cache.preflight_candidate");
  assert.match(candidatePoll.argv.join(" "), /attempt.*-lt 90/);
  assert.match(candidatePoll.argv.join(" "), /sleep 1/);
  assert.match(candidatePoll.argv.join(" "), /candidate unavailable after bounded wait/);
  assert.deepEqual(plan.find((phase) => phase.phase_id === "cache.revocation_denied").cleanup.map((command) => command.phase_id), ["cache.revocation_restore"]);
  const revocationSQL = plan.find((phase) => phase.phase_id === "cache.revocation_denied").commands[0].argv.at(-1);
  assert.match(revocationSQL, /^WITH changed AS \(UPDATE /);
  assert.match(revocationSQL, /\) SELECT CASE count\(\*\) WHEN 1 THEN 'disabled'/);
  assert.doesNotMatch(revocationSQL, /RETURNING 'disabled'/);
  assert.deepEqual(plan.find((phase) => phase.phase_id === "cache.origin_outage_denied").cleanup.map((command) => command.phase_id), ["cache.origin_resume"]);
  assert.deepEqual(plan.find((phase) => phase.phase_id === "cache.disabled_still_authorized").cleanup.map((command) => command.phase_id), ["cache.disabled_restore"]);
  for (const command of [
    plan.find((phase) => phase.phase_id === "cache.disabled_still_authorized").commands[0],
    plan.find((phase) => phase.phase_id === "cache.disabled_still_authorized").cleanup[0],
  ]) {
    assert.deepEqual(command.argv.slice(-3, -1), ["/bin/sh", "/opt/zapna/run-cache.sh"], "bind-mounted launchers run through the pinned shell");
  }
});

test("cache verification runner emits only bounded phase evidence and fails closed", async () => {
  const stack = await import("./upload-rc-stack.ts");
  assert.equal(typeof stack.executeCacheVerification, "function");
  const calls = [];
  const reports = [];
  const reference = "a".repeat(64);
  const outputByCommand = new Map([
    ["cache.preflight_services", "core\nvariant-cache\n"],
    ["cache.preflight_candidate", `${reference}|40\n`],
    ["cache.miss_request", "MISS\n"],
    ["cache.hit_request", "HIT\n"],
    ["cache.hit_audit", "42\n"],
    ["cache.revocation_disable", "disabled\n"],
    ["cache.revocation_request", "DENIED\n"],
    ["cache.origin_pause", "paused\n"],
    ["cache.origin_request", "DENIED\n"],
    ["cache.mtls_sni_request", "DENIED\n"],
    ["cache.public_boundary_request", "DENIED\n"],
    ["cache.disabled_off", "disabled\n"],
    ["cache.disabled_audit_before", "42\n"],
    ["cache.disabled_request", "BYPASS\n"],
    ["cache.disabled_audit_after", "43\n"],
  ]);
  const report = stack.executeCacheVerification({
    composePath: activeComposePath,
    reportFile: "C:/evidence/cache-drill.json",
    requireHitAuthorization: true,
  }, {
    run(command) {
      calls.push(command.phase_id);
      return { exitCode: 0, stdout: outputByCommand.get(command.phase_id) ?? "", stderr: "sensitive-response-body-must-not-enter-report" };
    },
    writeReport(_path, value) { reports.push(value); },
  });
  assert.equal(report.schema_version, "v2-029.cache-verification.v1");
  assert.equal(report.ok, true);
  assert.deepEqual(calls, [
    "cache.preflight_services", "cache.preflight_candidate",
    "cache.miss_request", "cache.hit_request", "cache.hit_audit",
    "cache.revocation_disable", "cache.revocation_request", "cache.revocation_restore",
    "cache.origin_pause", "cache.origin_request", "cache.origin_resume",
    "cache.mtls_sni_request", "cache.public_boundary_request",
    "cache.disabled_off", "cache.disabled_audit_before", "cache.disabled_request", "cache.disabled_audit_after", "cache.disabled_restore",
    "cache.cleanup",
  ]);
  assert.deepEqual(report.phases.map((phase) => Object.keys(phase).sort()), cacheVerificationPhaseIDs.map(() => ["exit_code", "ok", "phase_id"]));
  assert.doesNotMatch(JSON.stringify(report), /sensitive-response-body/);
  assert.doesNotMatch(JSON.stringify(report), new RegExp(reference));
  assert.deepEqual(reports, [report]);
});

test("cache verification restores mutations when a live phase fails", async () => {
  const stack = await import("./upload-rc-stack.ts");
  const calls = [];
  const reference = "b".repeat(64);
  const report = stack.executeCacheVerification({
    composePath: activeComposePath,
    reportFile: "C:/evidence/cache-drill.json",
    requireHitAuthorization: true,
  }, {
    run(command) {
      calls.push(command.phase_id);
      if (command.phase_id === "cache.preflight_services") return { exitCode: 0, stdout: "core\nvariant-cache\n" };
      if (command.phase_id === "cache.preflight_candidate") return { exitCode: 0, stdout: `${reference}|10\n` };
      if (command.phase_id === "cache.miss_request") return { exitCode: 0, stdout: "MISS\n" };
      if (command.phase_id === "cache.hit_request") return { exitCode: 0, stdout: "HIT\n" };
      if (command.phase_id === "cache.hit_audit") return { exitCode: 0, stdout: "12\n" };
      if (command.phase_id === "cache.revocation_disable") return { exitCode: 0, stdout: "disabled\n" };
      if (command.phase_id === "cache.revocation_request") return { exitCode: 1, stdout: "" };
      return { exitCode: 0, stdout: "" };
    },
    writeReport() {},
  });
  assert.equal(report.ok, false);
  assert.deepEqual(calls.slice(-2), ["cache.revocation_restore", "cache.cleanup"]);
  assert.deepEqual(report.failed_phase_ids, ["cache.revocation_denied"]);
});

test("verify-cache CLI requires the exact synthetic lifecycle authority contract", async () => {
  const stack = await import("./upload-rc-stack.ts");
  assert.equal(typeof stack.parseCacheVerificationArgs, "function");
  const testComposePath = join(repoRoot, "infra/v2-029-upload-evidence/compose.test.yaml");
  const exact = [
    "verify-cache", "--require-hit-authorization", "--compose", activeComposePath,
    "--test-compose", testComposePath, "--secrets-root", "C:/synthetic/secrets",
    "--report-file", "C:/evidence/cache-drill.json",
  ];
  assert.deepEqual(stack.parseCacheVerificationArgs(exact), {
    composePath: activeComposePath,
    testComposePath,
    secretsRoot: "C:/synthetic/secrets",
    reportFile: "C:/evidence/cache-drill.json",
    requireHitAuthorization: true,
  });
  for (const invalid of [
    exact.slice(0, -2),
    [...exact, "--extra"],
    exact.filter((value) => value !== "--require-hit-authorization"),
    exact.filter((value) => value !== "--test-compose" && value !== testComposePath),
    exact.filter((value) => value !== "--secrets-root" && value !== "C:/synthetic/secrets"),
  ]) {
    assert.throws(() => stack.parseCacheVerificationArgs(invalid), /cache verification arguments are invalid/);
  }
});

test("CLI rejects image interpolation hidden behind a YAML merge", async (t) => {
  const temp = await mkdtemp(join(tmpdir(), "v2-029-compose-merge-"));
  t.after(() => rm(temp, { recursive: true, force: true }));
  const composePath = join(temp, "compose.yaml");
  await writeFile(composePath, [
    "x-seaweed: &seaweed",
    `  image: "\${REVIEW_SENTINEL:-merge-default-secret}:1.0@${digest}"`,
    "  command: [\"true\"]",
    "services:",
    "  seaweed:",
    "    <<: *seaweed",
    "",
  ].join("\n"), "utf8");

  const result = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "verify-compose", "--compose", composePath, "--report", "json"], {
    cwd: repoRoot,
    encoding: "utf8",
    env: { ...process.env, REVIEW_SENTINEL: "merged-secret" },
  });
  assert.equal(result.status, 1);
  assert.deepEqual(JSON.parse(result.stdout).failed_rule_ids, ["compose.render"]);
  assert.doesNotMatch(result.stdout + result.stderr, /merged-secret|merge-default-secret/i);
});
