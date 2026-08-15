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
    const response = await fetch(url, {
      method,
      headers,
      body: options.body === undefined ? undefined : JSON.stringify(options.body),
      redirect: "error",
      signal: options.signal,
      dispatcher: this.dispatcher,
    });
    await this.captureSession(response);
    const body = await boundedJSON(response, options.maxBytes ?? 8 * 1024 * 1024);
    if (!response.ok) {
      const error = new Error(
        safeProblemMessage(body) ?? `${method} ${pathname} failed with HTTP ${response.status}`,
      );
      error.code = body?.code ?? `http.${response.status}`;
      error.safeMessage = safeProblemMessage(body);
      error.status = response.status;
      throw error;
    }
    return { status: response.status, data: body?.data ?? body, meta: body?.meta, headers: response.headers };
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
  "address_id",
  "address_version",
  "approved_candidate",
  "cart",
  "catalog_kind",
  "challenge_id",
  "client_surface",
  "decision_version",
  "delivery_radius_meters",
  "device_binding_proof",
  "expected_preview_hash",
  "expected_row_version",
  "expected_run_version",
  "expected_version",
  "fulfilment_window",
  "idempotency_key",
  "identity_selection",
  "import_run_id",
  "listing_id",
  "mapping_run_id",
  "observation",
  "order_id",
  "otp_code",
  "parse_run_id",
  "phone_e164",
  "preview_hash",
  "proof_flow_ref",
  "reject_unlisted",
  "request",
  "rows",
  "scope",
  "serviceability",
  "signup_attempt_id",
  "staged_row_id",
  "store_id",
  "tenant_id",
  "upload_id",
  "window_slot_id",
]);

const safeProblemReasons = new Set([
  "binding_row_mismatch",
  "capability_denied",
  "conflict",
  "duplicate_staged_row",
  "expired",
  "field_too_large",
  "invalid",
  "invalid_binding",
  "invalid_format",
  "invalid_provenance",
  "invalid_quantity",
  "invalid_uuid",
  "key_reuse",
  "missing",
  "must_be_true",
  "not_found",
  "out_of_range",
  "required",
  "scope_mismatch",
  "stale",
  "too_many_rows",
  "unknown_mode",
  "unsafe",
  "whole_pack_quantity_required",
  "zero_version",
]);

export function safeProblemMessage(body) {
  const field = body?.meta?.field;
  const reason = body?.meta?.reason_code;
  if (
    typeof body?.code === "string"
    && safeProblemFields.has(field)
    && safeProblemReasons.has(reason)
  ) {
    return `${body.code}: ${field} ${reason}`;
  }
  return typeof body?.code === "string" ? body.code : null;
}
