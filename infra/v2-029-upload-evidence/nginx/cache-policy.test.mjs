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

  assert.match(root, /location ~ "\^\/variants\/staging\/\(\[0-9a-f\]\{64\}\)\$"\s*\{/);
  assert.match(prefixed, /location ~ "\^\/assets\/variants\/staging\/\(\[0-9a-f\]\{64\}\)\$"\s*\{/);
  assert.doesNotMatch(root, /\[A-F\]|\{1,64\}|\[\^\/\]/);
  assert.doesNotMatch(prefixed, /location ~ "\^\/variants\/staging/);
  assert.ok(root.includes('location ~ "^/variants/staging/([0-9a-f]{64})$" {'));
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
    "https://images.example.test/.",
    "https://images.example.test/..",
    "https://images.example.test/assets/.",
    "https://images.example.test/assets/..",
    "https://images.example.test/assets/",
    "https://images.example.test/assets/%23stable",
  ]) assert.notEqual(render(invalid).status, 0, invalid);
});

test("proxies each opaque variant request directly to the authenticated origin without shared caching", async () => {
  const config = await source("nginx.conf");
  const variant = config.slice(config.indexOf('location ~ "^/variants/staging'), config.indexOf("location /"));

  assert.match(variant, /if \(\$args != ""\) \{ return 400; \}/);
  assert.match(variant, /proxy_cache off;/);
  assert.match(variant, /proxy_pass https:\/\/zapna_variant_origin\/v1\/internal\/uploads\/variant-origin\/\$1;/);
  assert.doesNotMatch(config, /proxy_cache_path|proxy_cache_key|proxy_cache_lock|proxy_cache_bypass|proxy_no_cache|X-Zapna-Cache-Status/);
  assert.doesNotMatch(config, /auth_request|variant-authorize|__v2_029_variant_authorize/);
});

test("isolates public variant allowance by the actual client connection", async () => {
  const config = await source("nginx.conf");
  const variantStart = config.indexOf('location ~ "^/variants/staging');
  const variant = config.slice(variantStart, config.indexOf("location /", variantStart));
  const zone = /limit_req_zone \$binary_remote_addr zone=v2_029_variant_clients:(\d+)m rate=(\d+)r\/s;/.exec(config);
  const requestLimit = /limit_req zone=v2_029_variant_clients burst=(\d+) nodelay;/.exec(variant);

  assert.ok(zone, "variant edge limit must key the socket peer address");
  assert.ok(requestLimit, "variant location must consume the per-client zone");
  assert.match(variant, /limit_req_status 429;/);
  assert.doesNotMatch(config, /limit_req_zone \$(?:http_x_forwarded_for|http_x_real_ip|remote_user)/);
  const hostileClientMinuteAllowance = Number(zone[2]) * 60 + Number(requestLimit[1]);
  assert.ok(hostileClientMinuteAllowance < 12000, "one client must not exhaust the internal pilot aggregate");
});

test("centralizes the authenticated origin boundary and strips caller identity", async () => {
  const [config, common] = await Promise.all([source("nginx.conf"), source("origin-proxy-common.conf")]);

  assert.equal((config.match(/include \/etc\/nginx\/conf\.d\/v2-029-origin-proxy-common\.conf;/g) ?? []).length, 1);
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
  for (const tempPath of ["client_body_temp_path /tmp/client-body;", "proxy_temp_path /tmp/proxy;", "fastcgi_temp_path /tmp/fastcgi;", "uwsgi_temp_path /tmp/uwsgi;", "scgi_temp_path /tmp/scgi;"]) {
    assert.ok(config.includes(tempPath), `read-only runtime must redirect ${tempPath.split(" ", 1)[0]} into tmpfs`);
  }
  assert.doesNotMatch(config + common, /seaweed|s3[_-]?(?:credential|key)|object[_-]?key|\/raw\/|finali[sz]ed/i);
});

test("allows only the catalog validation route to carry the bounded golden workbook payload", async () => {
  const config = await source("nginx.conf");
  const start = config.indexOf('location ~ "^/v1/catalog-import/runs/');
  const validation = config.slice(start, config.indexOf("location /", start));

  assert.ok(start >= 0, "catalog validation body-size location must exist");
  assert.match(validation, /\[0-9a-f\]\{8\}/);
  assert.match(validation, /\/validate\$"\s*\{/);
  assert.match(validation, /limit_except POST \{ deny all; \}/);
  assert.match(validation, /client_max_body_size 8m;/);
  assert.match(validation, /proxy_cache off;/);
  assert.match(validation, /proxy_pass http:\/\/zapna_core_public;/);
  assert.equal((config.match(/client_max_body_size 8m;/g) ?? []).length, 1);
});

test("streams only signed bucket POSTs to the pinned storage ingress without browser authority", async () => {
  const config = await source("nginx.conf");
  const start = config.indexOf("location = /zapna-private-uploads");
  const storage = config.slice(start, config.indexOf("location ^~ /schemas/", start));

  assert.ok(start >= 0, "public signed-upload location must exist");
  assert.match(config, /upstream zapna_storage_ingress\s*\{[^}]*server storage-ingress:8333;/s);
  assert.match(config, /limit_req_zone \$binary_remote_addr zone=v2_029_upload_clients:10m rate=2r\/s;/);
  assert.match(config, /limit_conn_zone \$binary_remote_addr zone=v2_029_upload_connections:10m;/);
  assert.match(storage, /limit_except POST \{ deny all; \}/);
  assert.match(storage, /limit_req zone=v2_029_upload_clients burst=4 nodelay;/);
  assert.match(storage, /limit_req_status 429;/);
  assert.match(storage, /limit_conn v2_029_upload_connections 2;/);
  assert.match(storage, /limit_conn_status 429;/);
  assert.match(storage, /client_max_body_size 16m;/);
  assert.match(storage, /client_body_timeout 2m;/);
  assert.match(storage, /proxy_request_buffering off;/);
  assert.match(storage, /proxy_buffering off;/);
  assert.match(storage, /proxy_pass https:\/\/zapna_storage_ingress\/zapna-private-uploads;/);
  assert.match(storage, /proxy_ssl_verify on;/);
  assert.match(storage, /proxy_ssl_name storage-ingress;/);
  assert.match(storage, /proxy_ssl_trusted_certificate \/run\/secrets\/internal_ca_cert;/);
  assert.match(storage, /proxy_set_header Host storage-ingress:8333;/);
  for (const header of ["Cookie", "Authorization", "X-Device-Binding-Proof", "X-Zapna-Tenant-ID", "X-Zapna-Store-ID", "X-Zapna-Outlet-ID", "X-Zapna-Support-Case-ID"]) {
    assert.match(storage, new RegExp(`proxy_set_header ${header} "";`));
  }
  assert.doesNotMatch(storage, /proxy_pass_request_headers off;/);
});

test("launcher renders the one bearer secret into tmpfs without cache controls or logging it", async () => {
  const launcher = await source("run-cache.sh");
  assert.match(launcher, /^#!\/bin\/sh\nset -eu/m);
  assert.match(launcher, /read_bounded_file_secret \/run\/secrets\/upload_variant_origin_token 32 512/);
  assert.match(launcher, /envsubst '\$\{ORIGIN_SERVICE_TOKEN\}'/);
  assert.match(launcher, /unset ORIGIN_SERVICE_TOKEN token/);
  assert.match(launcher, /\nnginx -t -c \/run\/zapna-nginx\/nginx\.conf\n/);
  assert.match(launcher, /exec nginx -c \/run\/zapna-nginx\/nginx\.conf -g 'daemon off;'/);
  assert.match(launcher, /render-cache-config\.sh.*ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL.*\/run\/zapna-nginx\/nginx\.conf/);
  assert.doesNotMatch(launcher, /cp \/opt\/zapna\/nginx\.conf \/run\/zapna-nginx\/nginx\.conf/);
  assert.doesNotMatch(launcher, /cache-on|cache-off|set_cache_mode|\/var\/cache\/nginx/);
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
  assert.match(rendered, /location ~ "\^\/assets\/variants\/staging\/\(\[0-9a-f\]\{64\}\)\$"\s*\{/);
  assert.match(rendered, /location = \/assets\/zapna-private-uploads\s*\{/);
  assert.match(rendered, /proxy_pass https:\/\/zapna_storage_ingress\/zapna-private-uploads;/);
  assert.doesNotMatch(rendered, /location ~ "\^\/variants\/staging/);
  assert.doesNotMatch(rendered, /location = \/zapna-private-uploads/);

  const rejectedTarget = join(root, "rejected.conf");
  const rejected = spawnSync("sh", [shellPath(renderer), "https://images.example.test/assets?token=secret", shellPath(template), shellPath(rejectedTarget)], { encoding: "utf8" });
  assert.notEqual(rejected.status, 0);
  await assert.rejects(readFile(rejectedTarget, "utf8"), { code: "ENOENT" });
});
