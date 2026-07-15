import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync } from "node:fs";
import { mkdtemp, readFile, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const nginxRoot = dirname(fileURLToPath(import.meta.url));

async function source(name) {
  return readFile(join(nginxRoot, name), "utf8").catch(() => "");
}

function render(publicBaseURL) {
  const root = mkdtempSync(join(tmpdir(), "v2-029-cache-render-sync-"));
  try {
    const target = join(root, "nginx.conf");
    const result = spawnSync("sh", [
      shellPath(join(nginxRoot, "render-cache-config.sh")),
      publicBaseURL,
      shellPath(join(nginxRoot, "nginx.conf")),
      shellPath(target),
    ], { encoding: "utf8" });
    return { ...result, config: result.status === 0 ? readFileSync(target, "utf8") : "" };
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
}

function shellPath(value) {
  if (process.platform !== "win32") return value;
  return `/${value[0].toLowerCase()}${value.slice(2).replaceAll("\\", "/")}`;
}

test("renders only the exact opaque variant path for root and prefixed public bases", () => {
  const rootResult = render("https://images.example.test");
  const prefixedResult = render("https://images.example.test/assets");
  assert.equal(rootResult.status, 0, rootResult.stderr);
  assert.equal(prefixedResult.status, 0, prefixedResult.stderr);
  const root = rootResult.config;
  const prefixed = prefixedResult.config;
  const token = "a".repeat(64);

  assert.match(root, /location ~ \^\/variants\/staging\/\(\[0-9a-f\]\{64\}\)\$\s*\{/);
  assert.match(prefixed, /location ~ \^\/assets\/variants\/staging\/\(\[0-9a-f\]\{64\}\)\$\s*\{/);
  assert.doesNotMatch(root, /\[A-F\]|\{1,64\}|\[\^\/\]/);
  assert.doesNotMatch(prefixed, /location ~ \^\/variants\/staging/);
  assert.ok(root.includes("location ~ ^/variants/staging/([0-9a-f]{64})$ {"));
  assert.ok(!root.includes(token), "configuration must express the token as an exact pattern, not a fixture value");
});

test("fails closed for public bases outside the existing HTTPS origin contract", () => {
  for (const invalid of [
    "http://images.example.test",
    "https://user@images.example.test",
    "https://images.example.test/assets?token=secret",
    "https://images.example.test/assets#fragment",
    "https://localhost/assets",
    "https://127.0.0.1/assets",
    " https://images.example.test/assets",
    "https://images.example.test/assets/%23stable",
  ]) assert.notEqual(render(invalid).status, 0, invalid);
});

test("authorizes every cache HIT and MISS before using a bounded locked uri cache", async () => {
  const config = await source("nginx.conf");
  const variant = config.slice(config.indexOf("location ~ ^/variants/staging"), config.indexOf("location ~ ^/__v2_029_variant_authorize"));

  assert.match(variant, /if \(\$args != ""\) \{ return 400; \}/);
  assert.match(variant, /auth_request \/__v2_029_variant_authorize\/\$1;/);
  assert.ok(variant.indexOf("auth_request") < variant.indexOf("proxy_cache v2_029_variants"));
  assert.match(variant, /proxy_cache_key \$uri;/);
  assert.match(variant, /proxy_cache_lock on;/);
  assert.match(variant, /proxy_cache_bypass \$zapna_cache_bypass;/);
  assert.match(variant, /proxy_no_cache \$zapna_cache_bypass;/);
  assert.match(variant, /add_header X-Zapna-Cache-Status \$upstream_cache_status always;/);
  assert.match(config, /proxy_cache_path\s+\S+[^;]*max_size=\d+[mMgG][^;]*inactive=\d+[mMhHdD][^;]*;/);
  assert.doesNotMatch(variant, /proxy_cache_key[^;]*(?:\$args|\$query_string|\$cookie|\$http_authorization)/i);
});

test("uses an internal non-cached bodyless authorization subrequest", async () => {
  const config = await source("nginx.conf");
  const authorize = config.slice(config.indexOf("location ~ ^/__v2_029_variant_authorize"), config.indexOf("location /"));

  assert.match(authorize, /internal;/);
  assert.match(authorize, /proxy_pass_request_body off;/);
  assert.match(authorize, /proxy_set_header Content-Length "";/);
  assert.match(authorize, /proxy_cache off;/);
  assert.match(authorize, /\/v1\/internal\/uploads\/variant-authorize\/\$1;/);
});

test("centralizes the authenticated origin boundary and strips caller identity", async () => {
  const [config, common] = await Promise.all([source("nginx.conf"), source("origin-proxy-common.conf")]);

  assert.equal((config.match(/include \/etc\/nginx\/conf\.d\/v2-029-origin-proxy-common\.conf;/g) ?? []).length, 2);
  for (const rule of [
    /proxy_ssl_verify on;/,
    /proxy_ssl_server_name on;/,
    /proxy_ssl_name zapna-variant-origin\.internal;/,
    /proxy_ssl_trusted_certificate \/run\/secrets\/internal_ca_cert;/,
    /proxy_ssl_certificate \/run\/secrets\/nginx_origin_client_cert;/,
    /proxy_ssl_certificate_key \/run\/secrets\/nginx_origin_client_key;/,
    /proxy_connect_timeout 2s;/,
    /proxy_read_timeout 3s;/,
    /proxy_send_timeout 3s;/,
    /proxy_set_header Authorization "Bearer \$\{ORIGIN_SERVICE_TOKEN\}";/,
    /proxy_set_header X-Internal-API-Version "1";/,
    /proxy_set_header Cookie "";/,
    /proxy_set_header X-Zapna-Tenant-ID "";/,
    /proxy_set_header X-Zapna-Store-ID "";/,
    /proxy_set_header X-Zapna-Outlet-ID "";/,
    /proxy_set_header X-Zapna-Support-Case-ID "";/,
  ]) assert.match(common, rule);
  assert.match(common, /proxy_pass_request_headers off;/);
  const sentinel = "task5-secret-sentinel";
  assert.doesNotMatch(config + common, new RegExp(sentinel));
  assert.match(common, /\$\{ORIGIN_SERVICE_TOKEN\}/);
  const rendered = render("https://images.example.test");
  assert.equal(rendered.status, 0, rendered.stderr);
  assert.doesNotMatch(rendered.config, /Bearer [^$]/);
});

test("keeps ordinary public traffic non-cacheable and cannot address storage", async () => {
  const [config, common] = await Promise.all([source("nginx.conf"), source("origin-proxy-common.conf")]);
  assert.match(config, /location \/\s*\{[^}]*proxy_cache off;[^}]*proxy_pass http:\/\/zapna_core_public;/s);
  assert.doesNotMatch(config + common, /seaweed|s3[_-]?(?:credential|key)|object[_-]?key|\/raw\/|finali[sz]ed/i);
});

test("launcher renders the one bearer secret into tmpfs without logging it", async () => {
  const launcher = await source("run-cache.sh");
  assert.match(launcher, /^#!\/bin\/sh\nset -eu/m);
  assert.match(launcher, /read_bounded_file_secret \/run\/secrets\/upload_variant_origin_token 32 512/);
  assert.match(launcher, /envsubst '\$\{ORIGIN_SERVICE_TOKEN\}'/);
  assert.match(launcher, /unset ORIGIN_SERVICE_TOKEN token/);
  assert.match(launcher, /nginx -t -c \/run\/zapna-nginx\/nginx\.conf >\/dev\/null 2>&1/);
  assert.match(launcher, /exec nginx -c \/run\/zapna-nginx\/nginx\.conf -g 'daemon off;'/);
  assert.match(launcher, /render-cache-config\.sh.*ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL.*\/run\/zapna-nginx\/nginx\.conf/);
  assert.doesNotMatch(launcher, /cp \/opt\/zapna\/nginx\.conf \/run\/zapna-nginx\/nginx\.conf/);
  assert.match(launcher, /cache-on\)/);
  assert.match(launcher, /cache-off\)/);
  assert.match(launcher, /find \/var\/cache\/nginx\/v2-029 -type f -delete/);
  assert.doesNotMatch(launcher, /set -x|echo|tee|logger|cat \/run\/secrets/);
  assert.doesNotMatch(launcher, /printf[^\n]*(?:token|ORIGIN_SERVICE_TOKEN)/i);
});

test("runtime renderer writes the active prefixed policy and rejects unsafe public bases", async (t) => {
  const root = await mkdtemp(join(tmpdir(), "v2-029-cache-render-"));
  t.after(() => rm(root, { recursive: true, force: true }));
  const renderer = join(nginxRoot, "render-cache-config.sh");
  const template = join(nginxRoot, "nginx.conf");
  const prefixedTarget = join(root, "prefixed.conf");
  const prefixed = spawnSync("sh", [shellPath(renderer), "https://images.example.test/assets", shellPath(template), shellPath(prefixedTarget)], { encoding: "utf8" });
  assert.equal(prefixed.status, 0, prefixed.stderr);
  const rendered = await readFile(prefixedTarget, "utf8");
  assert.match(rendered, /location ~ \^\/assets\/variants\/staging\/\(\[0-9a-f\]\{64\}\)\$\s*\{/);
  assert.doesNotMatch(rendered, /location ~ \^\/variants\/staging/);

  const rejectedTarget = join(root, "rejected.conf");
  const rejected = spawnSync("sh", [shellPath(renderer), "https://images.example.test/assets?token=secret", shellPath(template), shellPath(rejectedTarget)], { encoding: "utf8" });
  assert.notEqual(rejected.status, 0);
  await assert.rejects(readFile(rejectedTarget, "utf8"), { code: "ENOENT" });
});

test("operational cache modes are fixed checked-in policy and cannot bypass authorization", async () => {
  const [config, enabled, disabled] = await Promise.all([source("nginx.conf"), source("cache-mode-on.conf"), source("cache-mode-off.conf")]);
  assert.equal(enabled.trim(), "set $zapna_cache_bypass 0;");
  assert.equal(disabled.trim(), "set $zapna_cache_bypass 1;");
  assert.match(config, /include \/run\/zapna-nginx\/cache-mode\.conf;/);
  const variant = config.slice(config.indexOf("location ~ ^/variants/staging"), config.indexOf("location ~ ^/__v2_029_variant_authorize"));
  assert.ok(variant.indexOf("auth_request") < variant.indexOf("proxy_cache_bypass"));
});
