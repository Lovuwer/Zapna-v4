import { createHash, createHmac } from "node:crypto";
import { createServer } from "node:http";
import { readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";

export const storageProxyPrefix = "/__zapna_upload_storage__/";
export const HOST_CALLBACK_PATHS = Object.freeze({
  session: "/__zapna_operator_host__/session",
  deviceBindingProof: "/__zapna_operator_host__/device-binding-proof",
  stepUpProofEvidence: "/__zapna_operator_host__/step-up-proof",
  approvalInput: "/__zapna_operator_host__/approval-input"
});
export const APPROVAL_REFERENCE_PATTERN = /^approval:host_[A-Za-z0-9][A-Za-z0-9_-]{0,127}$/;
const APPROVAL_REFERENCE_MAX_LENGTH = 128;
const CALLBACK_BODY_LIMIT = 32 * 1024;
const UPSTREAM_BODY_LIMIT = 16 * 1024 * 1024;
const MAX_STEP_UP_SECONDS = 900;
const DEFAULT_PROVIDER_TIMEOUT_MS = 10_000;
const ALLOWED_PROOF_METHODS = new Set(["totp", "webauthn", "passkey"]);
const ALLOWED_PROTECTED_ACTIONS = new Set([
  "mapping_profile_activate",
  "mapping_profile_revoke",
  "catalog_import_approve",
  "catalog_import_apply",
  "catalog_import_repair"
]);
const DASHBOARD_RUNTIME_HEADERS = Object.freeze({
  apiOrigin: "x-zapna-operator-host-api-origin",
  uploadOrigin: "x-zapna-operator-host-upload-origin",
  authMode: "x-zapna-operator-host-auth-mode",
  storeId: "x-zapna-operator-host-store-id",
  outletId: "x-zapna-operator-host-outlet-id"
});

/**
 * Return the browser bootstrap for the loopback host.  It contains callback
 * paths only: bearer/device/factor material remains in the private host
 * closure and is never serialized into the dashboard document.
 */
export function buildOperatorHostBootstrap(handoff, { callbackPaths = HOST_CALLBACK_PATHS } = {}) {
  requireTransientString(handoff?.session_token, "session_token");
  requireTransientString(handoff?.device_binding_proof, "device_binding_proof");
  const paths = JSON.stringify(callbackPaths).replaceAll("<", "\\u003c").replaceAll("\u2028", "\\u2028").replaceAll("\u2029", "\\u2029");
  return `<script>(function(){const paths=${paths};const read=async(path,init={})=>{const response=await fetch(path,{...init,credentials:"same-origin",cache:"no-store",headers:{Accept:"application/json",...(init.headers||{})}});if(!response.ok)throw new Error("operator_host_callback_unavailable");const value=await response.json();if(!value||typeof value!=="object")throw new Error("operator_host_callback_invalid");return value;};Object.assign(globalThis,{__ZAPNA_OPERATOR_AUTH_TOKEN_SOURCE__:async()=>{const value=await read(paths.session);return typeof value.sessionToken==="string"&&value.sessionToken.trim()!==""?value.sessionToken:null},__ZAPNA_OPERATOR_IMPORT_HOST__:{deviceBindingProofSource:async(signal)=>{const value=await read(paths.deviceBindingProof,{signal});if(typeof value.deviceBindingProof!=="string"||value.deviceBindingProof.trim()==="")throw new Error("device_binding_proof_unavailable");return value.deviceBindingProof},stepUpProofEvidenceSource:async(input)=>{const value=await read(paths.stepUpProofEvidence,{method:"POST",signal:input?.signal,headers:{"Content-Type":"application/json"},body:JSON.stringify(input)});if(typeof value.proofMethod!=="string"||typeof value.proofEvidenceRef!=="string")throw new Error("step_up_proof_unavailable");return value},approvalInputSource:async(input)=>{const value=await read(paths.approvalInput,{method:"POST",signal:input?.signal,headers:{"Content-Type":"application/json"},body:JSON.stringify(input)});if(typeof value.expected_run_version!=="number"||typeof value.expected_preview_hash!=="string"||typeof value.approval_evidence_ref!=="string")throw new Error("approval_input_unavailable");return value}}});})();</script>`;
}

/**
 * Build a deterministic host-only approval attestation.  The key is a
 * run-local 32-byte value and the canonical tuple is deliberately private.
 */
export function buildApprovalReference({ key, tenantId, storeId, outletId, actorId, importRunId, expectedRunVersion, previewHash }) {
  if (!Buffer.isBuffer(key) || key.length !== 32) throw new Error("approval_attestation_key_invalid");
  const fields = [tenantId, storeId, outletId, actorId, importRunId];
  if (fields.some((value) => !isSafeTupleField(value))) throw new Error("approval_tuple_invalid");
  if (!Number.isSafeInteger(expectedRunVersion) || expectedRunVersion <= 0) throw new Error("approval_run_version_invalid");
  if (typeof previewHash !== "string" || !/^sha256:[a-f0-9]{64}$/i.test(previewHash)) throw new Error("approval_preview_hash_invalid");
  const canonical = ["v2-013.operator-review.v1", ...fields, String(expectedRunVersion), previewHash.toLowerCase()].join("\0");
  const digest = createHmac("sha256", key).update(canonical, "utf8").digest("base64url");
  const reference = `approval:host_${digest}`;
  if (reference.length > APPROVAL_REFERENCE_MAX_LENGTH || !APPROVAL_REFERENCE_PATTERN.test(reference)) throw new Error("approval_reference_invalid");
  return reference;
}

export function isApprovalReference(value) {
  return typeof value === "string" && value.length <= APPROVAL_REFERENCE_MAX_LENGTH && APPROVAL_REFERENCE_PATTERN.test(value);
}

/**
 * Adapt the accepted V2-026 native Kratos TOTP flow into the opaque current
 * session proof reference consumed by Core. Raw session, TOTP, and reference
 * key material remain in this server-side closure.
 */
export function createKratosTotpProofEvidenceSource({
  handoff,
  proofState,
  kratosPublicOrigin,
  fetch: request = globalThis.fetch,
  now = () => new Date(),
  requestTimeoutMs = DEFAULT_PROVIDER_TIMEOUT_MS
}) {
  requireTransientString(handoff?.session_token, "session_token");
  requireTransientString(handoff?.actor_id, "actor_id");
  requireTransientString(handoff?.tenant_id, "tenant_id");
  requireTransientString(handoff?.device_binding_id, "device_binding_id");
  requireTransientString(proofState?.totp_seed, "totp_seed");
  requireTransientString(proofState?.kratos_session_id, "kratos_session_id");
  requireTransientString(proofState?.authenticated_at, "authenticated_at");
  requireTransientString(proofState?.reference_hmac_key, "reference_hmac_key");
  if (Buffer.byteLength(proofState.reference_hmac_key, "utf8") < 32) throw new Error("operator host reference key is invalid");
  if (typeof request !== "function" || typeof now !== "function" || !isBoundedTimeout(requestTimeoutMs)) throw new Error("operator host proof source is invalid");
  const origin = requireLoopbackOrigin(kratosPublicOrigin, "kratos_public_origin");

  return async (input) => {
    if (!isRecord(input) || !Array.isArray(input.requiredProofMethods) || !input.requiredProofMethods.includes("totp")) {
      throw new HostCallbackError("operator_host_callback_invalid");
    }
    const previousAuthenticatedAt = normalizeRFC3339Nano(proofState.authenticated_at);
    const previousAuthenticatedAtMs = Date.parse(previousAuthenticatedAt);
    const startedAtMs = now().getTime();
    const sessionToken = handoff.session_token;
    const flow = await fetchHostJSON(request, new URL("/self-service/login/api?aal=aal2&refresh=true", origin), {
      headers: { accept: "application/json", "x-session-token": sessionToken },
      signal: input.signal
    }, requestTimeoutMs);
    if (!isRecord(flow) || !isOpaqueReference(flow.id)) throw new HostCallbackError("operator_host_callback_unavailable");
    const completed = await fetchHostJSON(request, new URL(`/self-service/login?flow=${encodeURIComponent(flow.id)}`, origin), {
      method: "POST",
      headers: { accept: "application/json", "content-type": "application/json", "x-session-token": sessionToken },
      body: JSON.stringify({ method: "totp", totp_code: currentTOTP(proofState.totp_seed, now()) }),
      signal: input.signal
    }, requestTimeoutMs);
    const refreshedToken = isRecord(completed) && typeof completed.session_token === "string" && completed.session_token.trim() !== ""
      ? completed.session_token
      : sessionToken;
    const who = await fetchHostJSON(request, new URL("/sessions/whoami", origin), {
      headers: { accept: "application/json", "x-session-token": refreshedToken },
      signal: input.signal
    }, requestTimeoutMs);
    const rawSessionID = isRecord(who) && typeof who.id === "string" ? who.id : "";
    const authenticatedAt = isRecord(who) && typeof who.authenticated_at === "string"
      ? normalizeRFC3339Nano(who.authenticated_at)
      : "";
    const authenticatedAtMs = Date.parse(authenticatedAt);
    const methods = isRecord(who) && Array.isArray(who.authentication_methods) ? who.authentication_methods : [];
    if (
      rawSessionID !== proofState.kratos_session_id ||
      who.authenticator_assurance_level !== "aal2" ||
      !methods.some((method) => isRecord(method) && method.method === "totp") ||
      !Number.isFinite(authenticatedAtMs) ||
      authenticatedAtMs <= previousAuthenticatedAtMs ||
      authenticatedAtMs < startedAtMs - 1_000 ||
      authenticatedAtMs > now().getTime() + 5_000
    ) {
      throw new HostCallbackError("operator_host_callback_invalid");
    }
    handoff.session_token = refreshedToken;
    proofState.authenticated_at = authenticatedAt;
    const sessionID = deriveZapnaSessionID(proofState.reference_hmac_key, rawSessionID);
    const material = [
      input.challengeId,
      handoff.actor_id,
      handoff.tenant_id,
      sessionID,
      handoff.device_binding_id,
      "totp",
      authenticatedAt
    ].join("\0");
    return {
      proofMethod: "totp",
      proofEvidenceRef: `sha256:${createHash("sha256").update(`step_up_current_session_proof:${material}`, "utf8").digest("hex")}`
    };
  };
}

/**
 * Attest only a V2-025 run coordinate that Core currently owns. The browser's
 * tuple is a lookup assertion, never the source of run version or preview
 * authority.
 */
export function createCoreApprovalInputSource({
  handoff,
  coreOrigin,
  approvalAttestationKey,
  fetch: request = globalThis.fetch,
  requestTimeoutMs = DEFAULT_PROVIDER_TIMEOUT_MS
}) {
  for (const field of ["session_token", "actor_id", "tenant_id", "store_id", "outlet_id"]) {
    requireTransientString(handoff?.[field], field);
  }
  if (!Buffer.isBuffer(approvalAttestationKey) || approvalAttestationKey.length !== 32) throw new Error("approval_attestation_key_invalid");
  if (typeof request !== "function" || !isBoundedTimeout(requestTimeoutMs)) throw new Error("operator host approval source is invalid");
  const origin = requireLoopbackOrigin(coreOrigin, "core_origin");
  const approvableStates = new Set(["preview_ready", "review_in_progress"]);

  return async (input) => {
    const approval = validateApprovalInput(input);
    const run = await fetchHostJSON(request, new URL(`/v1/catalog-import/runs/${encodeURIComponent(approval.importRunId)}`, origin), {
      headers: {
        accept: "application/json",
        authorization: `Bearer ${handoff.session_token}`,
        "x-zapna-store-id": handoff.store_id,
        "x-zapna-outlet-id": handoff.outlet_id
      },
      signal: input?.signal
    }, requestTimeoutMs);
    const data = run.data;
    if (
      !isRecord(data) ||
      data.import_run_id !== approval.importRunId ||
      data.version !== approval.expectedRunVersion ||
      data.preview_hash !== approval.expectedPreviewHash ||
      !approvableStates.has(data.state)
    ) {
      throw new HostCallbackError("operator_host_callback_invalid");
    }
    return {
      expected_run_version: data.version,
      expected_preview_hash: data.preview_hash,
      approval_evidence_ref: buildApprovalReference({
        key: approvalAttestationKey,
        tenantId: handoff.tenant_id,
        storeId: handoff.store_id,
        outletId: handoff.outlet_id,
        actorId: handoff.actor_id,
        importRunId: data.import_run_id,
        expectedRunVersion: data.version,
        previewHash: data.preview_hash
      })
    };
  };
}

function deriveZapnaSessionID(referenceKey, rawSessionID) {
  const digest = createHmac("sha256", referenceKey).update(`kratos_session_id\0${rawSessionID}`, "utf8").digest("hex").slice(0, 32);
  return `zs_${digest.slice(0, 8)}-${digest.slice(8, 16)}-${digest.slice(16, 24)}-${digest.slice(24, 32)}`;
}

async function fetchHostJSON(request, url, init, timeoutMs) {
  const controller = new AbortController();
  const externalSignal = init?.signal;
  const abort = () => controller.abort();
  if (externalSignal?.aborted) controller.abort();
  else externalSignal?.addEventListener("abort", abort, { once: true });
  const timeout = setTimeout(abort, timeoutMs);
  let response;
  try {
    response = await request(url, { ...init, redirect: "manual", signal: controller.signal });
  } catch {
    throw new HostCallbackError("operator_host_callback_unavailable");
  } finally {
    clearTimeout(timeout);
    externalSignal?.removeEventListener("abort", abort);
  }
  if (!response.ok || (response.status >= 300 && response.status < 400)) throw new HostCallbackError("operator_host_callback_unavailable");
  try {
    const value = await response.json();
    if (!isRecord(value)) throw new Error("invalid");
    return value;
  } catch {
    throw new HostCallbackError("operator_host_callback_unavailable");
  }
}

function currentTOTP(secret, at) {
  const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";
  const normalized = secret.toUpperCase().replace(/[^A-Z2-7]/g, "");
  let bits = "";
  for (const character of normalized) {
    const index = alphabet.indexOf(character);
    if (index < 0) throw new HostCallbackError("operator_host_callback_invalid");
    bits += index.toString(2).padStart(5, "0");
  }
  const bytes = [];
  for (let offset = 0; offset + 8 <= bits.length; offset += 8) bytes.push(Number.parseInt(bits.slice(offset, offset + 8), 2));
  const message = Buffer.alloc(8);
  message.writeBigUInt64BE(BigInt(Math.floor(at.getTime() / 30_000)));
  const digest = createHmac("sha1", Buffer.from(bytes)).update(message).digest();
  const offset = digest[digest.length - 1] & 0x0f;
  const value = ((digest[offset] & 0x7f) << 24) | (digest[offset + 1] << 16) | (digest[offset + 2] << 8) | digest[offset + 3];
  return String(value % 1_000_000).padStart(6, "0");
}

function normalizeRFC3339Nano(value) {
  const match = typeof value === "string" ? value.match(/^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})(?:\.(\d{1,9}))?Z$/) : undefined;
  if (!match || !Number.isFinite(Date.parse(value))) throw new HostCallbackError("operator_host_callback_invalid");
  const fractional = (match[2] ?? "").replace(/0+$/, "");
  return `${match[1]}${fractional ? `.${fractional}` : ""}Z`;
}

export function createOperatorHostProxy({
  handoff,
  nextOrigin,
  coreOrigin,
  storageOrigin,
  storageAdvertisedOrigin = storageOrigin,
  publicOrigin,
  approvalAttestationKey,
  stepUpProofEvidenceSource,
  approvalInputSource,
  deviceBindingProofSource,
  closeTransientState
}) {
  requireTransientString(handoff?.session_token, "session_token");
  requireTransientString(handoff?.device_binding_proof, "device_binding_proof");
  const approvedNextOrigin = requireHTTPOrigin(nextOrigin, "next_origin");
  const approvedCoreOrigin = requireHTTPOrigin(coreOrigin, "core_origin");
  const approvedPublicOrigin = requireLoopbackOrigin(publicOrigin, "public_origin");
  const approvedStorageOrigin = storageOrigin === undefined ? undefined : requireHTTPOrigin(storageOrigin, "storage_origin");
  const approvedAdvertisedStorageOrigin = storageAdvertisedOrigin === undefined ? undefined : requireHTTPOrigin(storageAdvertisedOrigin, "storage_advertised_origin");
  if (approvedStorageOrigin && !approvedAdvertisedStorageOrigin) throw new Error("storage_advertised_origin_required");
  if (approvalAttestationKey !== undefined && (!Buffer.isBuffer(approvalAttestationKey) || approvalAttestationKey.length !== 32)) throw new Error("approval_attestation_key_invalid");
  const dashboardRuntime = isUUID(handoff?.store_id) && isUUID(handoff?.outlet_id)
    ? {
        apiOrigin: approvedPublicOrigin,
        uploadOrigin: approvedPublicOrigin,
        authMode: "bearer",
        storeId: handoff.store_id,
        outletId: handoff.outlet_id
      }
    : undefined;
  const consumedChallenges = new Set();
  const inFlightChallenges = new Set();
  const storageTransfers = new Map();
  const inFlightStorageTransfers = new Set();
  let closed = false;
  let bootstrap = "";

  const server = createServer(async (request, response) => {
    if (closed) {
      writeJSON(response, 503, { code: "operator_host_closed" });
      return;
    }
    const requestURL = safeRequestURL(request.url);
    if (!requestURL || !isLoopbackAddress(request.socket.remoteAddress)) {
      writeJSON(response, 403, { code: "operator_host_loopback_required" });
      return;
    }
    try {
      const callback = callbackNameForPath(requestURL.pathname);
      if (callback) {
        await handleCallback(callback, request, response, requestURL, {
          handoff,
          publicOrigin: approvedPublicOrigin,
          consumedChallenges,
          inFlightChallenges,
          stepUpProofEvidenceSource,
          approvalInputSource,
          deviceBindingProofSource,
          approvalAttestationKey
        });
        return;
      }
      if (requestURL.pathname.startsWith(storageProxyPrefix)) {
        if (!approvedStorageOrigin || request.method !== "POST") {
          writeJSON(response, 404, { code: "operator_host_path_not_found" });
          return;
        }
        const transferKey = storageTransferKey(requestURL);
        if (!storageTransfers.has(transferKey) || inFlightStorageTransfers.has(transferKey)) throw new HostCallbackError("operator_host_storage_path_invalid");
        inFlightStorageTransfers.add(transferKey);
        try {
          const target = storageTarget(storageTransfers.get(transferKey), approvedStorageOrigin);
          const upstream = await fetchUpstream(request, target, { storage: true });
          const payload = Buffer.from(await upstream.arrayBuffer());
          if (upstream.ok) storageTransfers.delete(transferKey);
          forwardUpstream(response, upstream, payload);
        } finally {
          inFlightStorageTransfers.delete(transferKey);
        }
        return;
      }
      const targetOrigin = isCorePath(requestURL.pathname)
        ? approvedCoreOrigin
        : isDashboardPath(requestURL.pathname)
          ? approvedNextOrigin
          : undefined;
      if (!targetOrigin) {
        writeJSON(response, 404, { code: "operator_host_path_not_found" });
        return;
      }
      const upstream = await fetchUpstream(
        request,
        new URL(requestURL.pathname + requestURL.search, targetOrigin),
        { dashboardRuntime: targetOrigin === approvedNextOrigin ? dashboardRuntime : undefined }
      );
      let payload = Buffer.from(await upstream.arrayBuffer());
      const contentType = upstream.headers.get("content-type") ?? "";
      if (targetOrigin === approvedNextOrigin && contentType.includes("text/html")) {
        const html = payload.toString("utf8");
        payload = Buffer.from(html.includes("</head>") ? html.replace("</head>", `${bootstrap || (bootstrap = buildOperatorHostBootstrap(handoff))}</head>`) : html, "utf8");
      } else if (targetOrigin === approvedCoreOrigin && contentType.includes("application/json") && approvedStorageOrigin) {
        payload = rewriteStorageTransfer(payload, approvedAdvertisedStorageOrigin, approvedPublicOrigin, storageTransfers);
      }
      forwardUpstream(response, upstream, payload, targetOrigin === approvedNextOrigin && contentType.includes("text/html"));
    } catch (error) {
      const code = error instanceof HostCallbackError ? error.code : "operator_host_upstream_unavailable";
      writeJSON(response, hostErrorStatus(code), { code });
    }
  });

  server.closeHost = () => {
    closed = true;
    consumedChallenges.clear();
    inFlightChallenges.clear();
    storageTransfers.clear();
    inFlightStorageTransfers.clear();
    if (Buffer.isBuffer(approvalAttestationKey)) approvalAttestationKey.fill(0);
    clearTransientHandoff(handoff);
    if (typeof closeTransientState === "function") closeTransientState();
  };
  const listen = server.listen.bind(server);
  server.listen = (...args) => {
    const host = typeof args[0] === "object" && args[0] !== null ? args[0].host : args[1];
    if (!isLoopbackHostname(host)) throw new Error("operator host listen address must be loopback");
    return listen(...args);
  };
  server.hostPublicOrigin = approvedPublicOrigin;
  return server;
}

function hostErrorStatus(code) {
  if (code === "operator_host_callback_replay") return 409;
  if (code === "operator_host_callback_forbidden") return 403;
  if (code === "operator_host_callback_method_not_allowed") return 405;
  if (code === "operator_host_request_too_large") return 413;
  if (code === "operator_host_callback_invalid" || code.startsWith("operator_host_storage_")) return 400;
  return 502;
}

async function handleCallback(kind, request, response, requestURL, context) {
  if (!sameOrigin(request.headers.origin, context.publicOrigin)) throw new HostCallbackError("operator_host_callback_forbidden");
  const expectedMethod = kind === "session" || kind === "device" ? "GET" : "POST";
  if (request.method !== expectedMethod) throw new HostCallbackError("operator_host_callback_method_not_allowed");
  let input = undefined;
  if (expectedMethod === "POST") input = await readJSONBody(request);
  if (kind === "session") {
    writeJSON(response, 200, { sessionToken: context.handoff.session_token });
    return;
  }
  if (kind === "device") {
    const proof = await withRequestAbort(request, (signal) => context.deviceBindingProofSource
      ? context.deviceBindingProofSource({ handoff: context.handoff, signal })
      : context.handoff.device_binding_proof);
    if (typeof proof !== "string" || proof.trim() === "") throw new HostCallbackError("operator_host_callback_unavailable");
    writeJSON(response, 200, { deviceBindingProof: proof.trim() });
    return;
  }
  if (kind === "stepUp") {
    const challenge = validateStepUpInput(input);
    if (context.consumedChallenges.has(challenge.challengeId) || context.inFlightChallenges.has(challenge.challengeId)) throw new HostCallbackError("operator_host_callback_replay");
    const source = context.stepUpProofEvidenceSource;
    if (typeof source !== "function") throw new HostCallbackError("operator_host_callback_unavailable");
    context.inFlightChallenges.add(challenge.challengeId);
    try {
      const evidence = await withRequestAbort(request, (signal) => source({ ...challenge, signal }, { handoff: context.handoff }));
      if (!isFreshStepUpEvidence(evidence, challenge.requiredProofMethods)) throw new HostCallbackError("operator_host_callback_invalid");
      context.consumedChallenges.add(challenge.challengeId);
      writeJSON(response, 200, { proofMethod: evidence.proofMethod, proofEvidenceRef: evidence.proofEvidenceRef });
    } finally {
      context.inFlightChallenges.delete(challenge.challengeId);
    }
    return;
  }
  const approval = validateApprovalInput(input);
  const source = context.approvalInputSource;
  if (typeof source !== "function") throw new HostCallbackError("operator_host_callback_unavailable");
  const body = await withRequestAbort(request, (signal) => source({ ...approval, signal }, { handoff: context.handoff }));
  if (!isApprovalBody(body, approval)) throw new HostCallbackError("operator_host_callback_invalid");
  writeJSON(response, 200, body);
}

function callbackNameForPath(pathname) {
  if (pathname === HOST_CALLBACK_PATHS.session) return "session";
  if (pathname === HOST_CALLBACK_PATHS.deviceBindingProof) return "device";
  if (pathname === HOST_CALLBACK_PATHS.stepUpProofEvidence) return "stepUp";
  if (pathname === HOST_CALLBACK_PATHS.approvalInput) return "approval";
  return undefined;
}

function validateStepUpInput(input) {
  if (!isRecord(input) || typeof input.actionKey !== "string" || !ALLOWED_PROTECTED_ACTIONS.has(input.actionKey) || !isSafeTupleField(input.challengeId) || !isSafeTupleField(input.nonce)) throw new HostCallbackError("operator_host_callback_invalid");
  if (
    !Array.isArray(input.requiredProofMethods) ||
    input.requiredProofMethods.length === 0 ||
    !input.requiredProofMethods.includes("totp") ||
    input.requiredProofMethods.some((method) => typeof method !== "string" || !ALLOWED_PROOF_METHODS.has(method))
  ) throw new HostCallbackError("operator_host_callback_invalid");
  if (!Number.isSafeInteger(input.expiresInSeconds) || input.expiresInSeconds <= 0 || input.expiresInSeconds > MAX_STEP_UP_SECONDS) throw new HostCallbackError("operator_host_callback_invalid");
  return input;
}

function isFreshStepUpEvidence(value, methods) {
  return isRecord(value) &&
    Object.keys(value).length === 2 &&
    Object.keys(value).every((key) => key === "proofMethod" || key === "proofEvidenceRef") &&
    typeof value.proofMethod === "string" &&
    methods.includes(value.proofMethod) &&
    value.proofMethod === "totp" &&
    isOpaqueReference(value.proofEvidenceRef);
}

function validateApprovalInput(input) {
  if (!isRecord(input) || !isSafeTupleField(input.importRunId) || !Number.isSafeInteger(input.expectedRunVersion) || input.expectedRunVersion <= 0 || typeof input.expectedPreviewHash !== "string" || !/^sha256:[a-f0-9]{64}$/i.test(input.expectedPreviewHash)) throw new HostCallbackError("operator_host_callback_invalid");
  return { importRunId: input.importRunId, expectedRunVersion: input.expectedRunVersion, expectedPreviewHash: input.expectedPreviewHash.toLowerCase() };
}

function isApprovalBody(value, input) {
  return isRecord(value) && value.expected_run_version === input.expectedRunVersion && value.expected_preview_hash === input.expectedPreviewHash && isApprovalReference(value.approval_evidence_ref) && Object.keys(value).every((key) => ["expected_run_version", "expected_preview_hash", "approval_evidence_ref"].includes(key));
}

function storageTransferKey(requestURL) {
  const suffix = requestURL.pathname.slice(storageProxyPrefix.length);
  if (!suffix || suffix.includes("\\") || suffix.split("/").some((part) => part === "..")) throw new HostCallbackError("operator_host_storage_path_invalid");
  return `/${suffix}${requestURL.search}`;
}

function storageTarget(advertisedPath, storageOrigin) {
  if (typeof advertisedPath !== "string" || !advertisedPath.startsWith("/")) throw new HostCallbackError("operator_host_storage_path_invalid");
  const target = new URL(advertisedPath, storageOrigin);
  if (target.username || target.password || target.hash || target.origin !== storageOrigin) throw new HostCallbackError("operator_host_storage_origin_invalid");
  return target;
}

async function fetchUpstream(request, target, { storage = false, dashboardRuntime } = {}) {
  const controller = new AbortController();
  const onAbort = () => controller.abort();
  request.once("aborted", onAbort);
  try {
    const headers = requestHeaders(request.headers, { storage, dashboardRuntime });
    const chunks = [];
    let size = 0;
    for await (const chunk of request) {
      size += chunk.length;
      if (size > UPSTREAM_BODY_LIMIT) throw new HostCallbackError("operator_host_request_too_large");
      chunks.push(chunk);
    }
    const method = request.method ?? "GET";
    const upstream = await fetch(target, {
      method,
      headers,
      body: method === "GET" || method === "HEAD" || chunks.length === 0 ? undefined : Buffer.concat(chunks),
      redirect: "manual",
      signal: controller.signal
    });
    if (upstream.status >= 300 && upstream.status < 400) throw new HostCallbackError("operator_host_redirect_denied");
    return upstream;
  } finally {
    request.off("aborted", onAbort);
  }
}

function rewriteStorageTransfer(payload, advertisedOrigin, publicOrigin, storageTransfers) {
  let parsed;
  try {
    parsed = JSON.parse(payload.toString("utf8"));
  } catch {
    return payload;
  }
  const transfer = parsed?.data?.transfer;
  if (!transfer || typeof transfer.url !== "string") return payload;
  const advertised = new URL(transfer.url);
  if (advertised.origin !== advertisedOrigin || advertised.username || advertised.password || advertised.hash) throw new HostCallbackError("operator_host_storage_origin_invalid");
  const transferKey = `${advertised.pathname}${advertised.search}`;
  if (storageTransfers.size >= 64 && !storageTransfers.has(transferKey)) storageTransfers.delete(storageTransfers.keys().next().value);
  storageTransfers.set(transferKey, transferKey);
  const publicURL = new URL(publicOrigin);
  publicURL.pathname = `${storageProxyPrefix}${advertised.pathname.replace(/^\/+/, "")}`;
  publicURL.search = advertised.search;
  transfer.url = publicURL.href;
  return Buffer.from(JSON.stringify(parsed));
}

function forwardUpstream(response, upstream, payload, document = false) {
  const body = payload ?? Buffer.from([]);
  response.statusCode = upstream.status;
  upstream.headers.forEach((value, name) => {
    if (!["connection", "content-length", "content-encoding", "transfer-encoding", "set-cookie"].includes(name)) response.setHeader(name, value);
  });
  if (document) response.setHeader("cache-control", "no-store");
  response.setHeader("content-length", String(body.length));
  response.end(body);
}

function writeJSON(response, status, value) {
  const body = Buffer.from(JSON.stringify(value));
  response.statusCode = status;
  response.setHeader("content-type", "application/json; charset=utf-8");
  response.setHeader("cache-control", "no-store");
  response.setHeader("content-length", String(body.length));
  response.end(body);
}

async function readJSONBody(request) {
  const chunks = [];
  let size = 0;
  for await (const chunk of request) {
    size += chunk.length;
    if (size > CALLBACK_BODY_LIMIT) throw new HostCallbackError("operator_host_callback_invalid");
    chunks.push(chunk);
  }
  if (!(request.headers["content-type"] ?? "").toLowerCase().includes("application/json")) throw new HostCallbackError("operator_host_callback_invalid");
  try {
    const value = JSON.parse(Buffer.concat(chunks).toString("utf8"));
    return value;
  } catch {
    throw new HostCallbackError("operator_host_callback_invalid");
  }
}

function requestHeaders(source, { storage = false, dashboardRuntime } = {}) {
  const headers = new Headers();
  if (storage) {
    const contentType = source["content-type"];
    if (contentType !== undefined) headers.set("content-type", Array.isArray(contentType) ? contentType.join(", ") : contentType);
    return headers;
  }
  for (const [name, value] of Object.entries(source)) {
    const blocked = [
      "host", "connection", "content-length", "accept-encoding", "origin",
      ...Object.values(DASHBOARD_RUNTIME_HEADERS)
    ];
    if (value !== undefined && !blocked.includes(name)) headers.set(name, Array.isArray(value) ? value.join(", ") : value);
  }
  if (dashboardRuntime) {
    for (const [field, header] of Object.entries(DASHBOARD_RUNTIME_HEADERS)) {
      headers.set(header, dashboardRuntime[field]);
    }
  }
  return headers;
}

async function withRequestAbort(request, operation) {
  const controller = new AbortController();
  const abort = () => controller.abort();
  if (request.aborted) controller.abort();
  else request.once("aborted", abort);
  try {
    return await operation(controller.signal);
  } finally {
    request.off("aborted", abort);
  }
}

function clearTransientHandoff(handoff) {
  for (const field of ["session_token", "device_binding_proof", "totp_seed", "kratos_session_id", "reference_hmac_key"]) {
    if (field in handoff) handoff[field] = "";
  }
}

function safeRequestURL(value) {
  try {
    return new URL(value ?? "/", "http://operator-host.invalid");
  } catch {
    return undefined;
  }
}

function isCorePath(pathname) {
  return pathname === "/v1" || pathname.startsWith("/v1/");
}

function isDashboardPath(pathname) {
  return pathname === "/" || pathname === "/operator/imports" || pathname.startsWith("/operator/imports/") || pathname.startsWith("/_next/") || pathname === "/favicon.ico";
}

function sameOrigin(origin, publicOrigin) {
  return origin === undefined || origin === "" || origin === publicOrigin;
}

function isLoopbackAddress(value) {
  return value === "127.0.0.1" || value === "::1" || value === "::ffff:127.0.0.1";
}

function requireHTTPOrigin(value, field) {
  let parsed;
  try { parsed = new URL(value); } catch { throw new Error(`${field}_invalid`); }
  if (!/^https?:$/.test(parsed.protocol) || parsed.username || parsed.password || parsed.pathname !== "/" || parsed.search || parsed.hash) throw new Error(`${field}_invalid`);
  return parsed.origin;
}

function requireLoopbackOrigin(value, field) {
  const origin = requireHTTPOrigin(value, field);
  const hostname = new URL(origin).hostname;
  if (!isLoopbackHostname(hostname)) throw new Error(`${field}_must_be_loopback`);
  return origin;
}

function isLoopbackHostname(value) {
  const hostname = typeof value === "string" ? value.replace(/^\[|\]$/g, "").toLowerCase() : "";
  return hostname === "127.0.0.1" || hostname === "localhost" || hostname === "::1";
}

function isBoundedTimeout(value) {
  return Number.isSafeInteger(value) && value > 0 && value <= 60_000;
}

function requireTransientString(value, field) {
  if (typeof value !== "string" || value.trim() === "") throw new Error(`operator host handoff missing ${field}`);
}

function isSafeTupleField(value) {
  return typeof value === "string" && value.trim() !== "" && value.length <= 512 && !/[\u0000\r\n]/.test(value);
}

function isOpaqueReference(value) {
  return typeof value === "string" && value.trim() !== "" && value.length <= 1024 && !/[\u0000\r\n]/.test(value);
}

function isRecord(value) {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isUUID(value) {
  return typeof value === "string" && /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(value);
}

class HostCallbackError extends Error {
  constructor(code) {
    super(code);
    this.code = code;
  }
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) {
  const handoffPath = process.env.ZAPNA_OPERATOR_HOST_HANDOFF_PATH;
  const proofStatePath = process.env.ZAPNA_OPERATOR_HOST_PROOF_STATE_PATH;
  const approvalKeyPath = process.env.ZAPNA_OPERATOR_HOST_APPROVAL_KEY_PATH;
  const nextOrigin = process.env.ZAPNA_OPERATOR_HOST_NEXT_ORIGIN;
  const coreOrigin = process.env.ZAPNA_OPERATOR_HOST_CORE_ORIGIN;
  const kratosPublicOrigin = process.env.ZAPNA_OPERATOR_HOST_KRATOS_PUBLIC_ORIGIN;
  const storageOrigin = process.env.ZAPNA_OPERATOR_HOST_STORAGE_ORIGIN;
  const storageAdvertisedOrigin = process.env.ZAPNA_OPERATOR_HOST_STORAGE_ADVERTISED_ORIGIN;
  const publicOrigin = process.env.ZAPNA_OPERATOR_HOST_PUBLIC_ORIGIN ?? "http://127.0.0.1:3110";
  const port = Number(process.env.ZAPNA_OPERATOR_HOST_PORT ?? "3110");
  if (!handoffPath || !proofStatePath || !approvalKeyPath || !nextOrigin || !coreOrigin || !kratosPublicOrigin || !Number.isSafeInteger(port) || port < 1024 || port > 65535) throw new Error("operator host proxy configuration is invalid");
  const handoff = JSON.parse(readFileSync(handoffPath, "utf8"));
  const proofState = JSON.parse(readFileSync(proofStatePath, "utf8"));
  const key = Buffer.from(readFileSync(approvalKeyPath, "utf8").trim(), "base64url");
  const stepUpProofEvidenceSource = createKratosTotpProofEvidenceSource({ handoff, proofState, kratosPublicOrigin });
  const approvalInputSource = createCoreApprovalInputSource({ handoff, coreOrigin, approvalAttestationKey: key });
  const closeTransientState = () => clearTransientHandoff(proofState);
  const proxy = createOperatorHostProxy({ handoff, nextOrigin, coreOrigin, storageOrigin, storageAdvertisedOrigin, publicOrigin, approvalAttestationKey: key, stepUpProofEvidenceSource, approvalInputSource, closeTransientState });
  const close = () => {
    proxy.closeHost();
    proxy.close(() => process.exit(0));
  };
  process.once("SIGINT", close);
  process.once("SIGTERM", close);
  proxy.listen(port, "127.0.0.1", () => console.log(`operator host ready on http://127.0.0.1:${port}`));
}
