import { randomUUID } from "node:crypto";
import { readFile } from "node:fs/promises";
import { setTimeout as delay } from "node:timers/promises";
import { Agent, buildConnector } from "undici";

export class GoldenHTTPClient {
  constructor({ origin, secretStore, actor, dispatcher }) {
    this.origin = new URL(origin);
    this.secretStore = secretStore;
    this.actor = actor;
    this.dispatcher = dispatcher;
  }

  async request(method, pathname, options = {}) {
    const url = new URL(pathname, this.origin);
    if (url.origin !== this.origin.origin) throw new Error("golden HTTP requests must remain same-origin");
    const headers = new Headers(options.headers);
    headers.set("Accept", "application/json");
    headers.set("X-Request-ID", options.requestId ?? randomUUID());
    if (options.body !== undefined) headers.set("Content-Type", "application/json");
    if (options.idempotent !== false && !["GET", "HEAD"].includes(method)) {
      headers.set("Idempotency-Key", options.idempotencyKey ?? randomUUID());
    }
    const cookieName = `${this.actor}.cookie`;
    if (await this.secretStore.has(cookieName)) headers.set("Cookie", await this.secretStore.read(cookieName));
    const proofName = `${this.actor}.device-proof`;
    if (await this.secretStore.has(proofName)) {
      headers.set("X-Device-Binding-Proof", await this.secretStore.read(proofName));
    }
    const bearerName = `${this.actor}.bearer`;
    if (await this.secretStore.has(bearerName)) {
      headers.set("Authorization", `Bearer ${await this.secretStore.read(bearerName)}`);
    }
    const requestBody = options.body === undefined ? undefined : JSON.stringify(options.body);
    const rateLimitRetries = options.rateLimitRetries ?? 3;
    for (let attempt = 0; ; attempt += 1) {
      const response = await fetch(url, {
        method,
        headers,
        body: requestBody,
        redirect: "error",
        signal: options.signal,
        dispatcher: this.dispatcher,
      });
      await this.captureSession(response);
      const body = await boundedJSON(response, options.maxBytes ?? 8 * 1024 * 1024);
      if (response.status === 429 && attempt < rateLimitRetries) {
        await delay(rateLimitDelayMs(response.headers.get("retry-after"), attempt));
        continue;
      }
      if (!response.ok) {
        const error = new Error(
          safeProblemMessage(body) ?? `${method} ${pathname} failed with HTTP ${response.status}`,
        );
        error.code = body?.code ?? `http.${response.status}`;
        error.safeMessage = safeProblemMessage(body);
        error.safeMeta = safeProblemMeta(body);
        error.status = response.status;
        throw error;
      }
      return { status: response.status, data: body?.data ?? body, meta: body?.meta, headers: response.headers };
    }
  }

  async poll(pathname, predicate, options = {}) {
    const timeoutMs = options.timeoutMs ?? 120_000;
    const intervalMs = options.intervalMs ?? 2_000;
    const deadline = Date.now() + timeoutMs;
    while (Date.now() < deadline) {
      const result = await this.request("GET", pathname, { idempotent: false, headers: options.headers });
      if (predicate(result.data)) return result;
      await delay(intervalMs);
    }
    throw new Error(`timed out waiting for ${pathname}`);
  }

  async captureSession(response) {
    const cookies = typeof response.headers.getSetCookie === "function"
      ? response.headers.getSetCookie()
      : [response.headers.get("set-cookie")].filter(Boolean);
    if (cookies.length > 0) {
      const value = cookies.map((cookie) => cookie.split(";", 1)[0]).join("; ");
      await this.secretStore.write(`${this.actor}.cookie`, value);
    }
    const nativeSession = response.headers.get("x-zapna-native-session");
    if (nativeSession) await this.secretStore.write(`${this.actor}.bearer`, nativeSession);
  }
}

export function rateLimitDelayMs(retryAfter, attempt) {
  if (typeof retryAfter === "string" && /^\d{1,3}$/.test(retryAfter)) {
    return Math.min(Number(retryAfter) * 1_000, 60_000);
  }
  return Math.min(1_000 * (2 ** attempt), 30_000);
}

export async function createGoldenDispatcher(tls) {
  if (!tls) return undefined;
  const connector = buildConnector({
    ca: await readFile(tls.ca_file),
    servername: tls.server_name,
  });
  return new Agent({
    connect(options, callback) {
      connector({
        ...options,
        hostname: tls.connect_host,
        host: tls.connect_host,
        port: String(tls.connect_port),
        servername: tls.server_name,
      }, callback);
    },
  });
}

async function boundedJSON(response, maxBytes) {
  const buffer = Buffer.from(await response.arrayBuffer());
  if (buffer.length > maxBytes) throw new Error("HTTP response exceeded the golden runner limit");
  if (buffer.length === 0) return null;
  try {
    return JSON.parse(buffer.toString("utf8"));
  } catch {
    throw new Error("HTTP response was not valid JSON");
  }
}

const safeProblemFields = new Set([
  "accepted_rows",
  "active",
  "address_id",
  "address_version",
  "approved_candidate",
  "barcode",
  "brand",
  "candidate_field",
  "category_hint",
  "cart",
  "catalog_kind",
  "challenge_id",
  "client_surface",
  "decision_version",
  "delivery_radius_meters",
  "device_binding_proof",
  "duplicate_candidates",
  "expected_preview_hash",
  "expected_row_version",
  "expected_run_version",
  "expected_version",
  "fulfilment_window",
  "idempotency_key",
  "identity_selection",
  "image_readiness",
  "image_readiness_hash",
  "image_upload_id",
  "import_run_id",
  "issue_code",
  "item_code",
  "listing_id",
  "mapping_profile",
  "mapping_profile_version",
  "mapping_run_id",
  "mrp_paise",
  "observation",
  "order_id",
  "otp_code",
  "parse_run_id",
  "parse_run_version",
  "phone_e164",
  "preview_hash",
  "primary_image_state",
  "product_name",
  "proof_flow_ref",
  "reject_unlisted",
  "request",
  "rows",
  "scope",
  "selling_price_paise",
  "serviceability",
  "signup_attempt_id",
  "staged_row_id",
  "stock_mutation_mode",
  "stock_quantity",
  "store_id",
  "tax_hint",
  "tenant_id",
  "unit_of_measure",
  "upload_id",
  "window_slot_id",
]);

const safeProblemReasons = new Set([
  "binding_row_mismatch",
  "catalog_only_contains_stock",
  "capability_denied",
  "conflict",
  "duplicate_staged_row",
  "empty_preview",
  "expired",
  "field_too_large",
  "invalid",
  "invalid_binding",
  "invalid_catalog_kind",
  "invalid_format",
  "invalid_json",
  "invalid_parse_version_or_stock_mode",
  "invalid_primary_image_state",
  "invalid_provenance",
  "invalid_quantity",
  "invalid_sha256",
  "invalid_uuid",
  "invalid_v2_024_paise",
  "key_reuse",
  "missing",
  "must_be_positive",
  "must_be_true",
  "not_found",
  "out_of_range",
  "required",
  "scope_mismatch",
  "stale",
  "too_many_rows",
  "unknown_decision",
  "unknown_field",
  "unknown_issue",
  "unknown_mode",
  "unsafe",
  "whole_pack_quantity_required",
  "zero_version",
  "address_persistence_unavailable",
  "audit_write_unavailable",
  "idempotency_begin_unavailable",
  "idempotency_complete_unavailable",
  "idempotency_replay_unavailable",
  "selected_address_read_unavailable",
  "tenant_transaction_unavailable",
]);

export function safeProblemMessage(body) {
  const meta = safeProblemMeta(body);
  if (typeof body?.code === "string" && meta) {
    return `${body.code}: ${meta.field} ${meta.reason_code}`;
  }
  return typeof body?.code === "string" ? body.code : null;
}

export function safeProblemMeta(body) {
  const field = body?.meta?.field;
  const reason = body?.meta?.reason_code;
  if (safeProblemFields.has(field) && safeProblemReasons.has(reason)) {
    return { field, reason_code: reason };
  }
  return undefined;
}
