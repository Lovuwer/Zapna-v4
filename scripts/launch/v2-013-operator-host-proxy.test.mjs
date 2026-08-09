import assert from "node:assert/strict";
import { createHash, createHmac } from "node:crypto";
import { createServer } from "node:http";
import test from "node:test";
import * as proxyModule from "./v2-013-operator-host-proxy.mjs";

const {
  APPROVAL_REFERENCE_PATTERN,
  HOST_CALLBACK_PATHS,
  buildApprovalReference,
  buildOperatorHostBootstrap,
  createCoreApprovalInputSource,
  createKratosTotpProofEvidenceSource,
  createOperatorHostProxy
} = proxyModule;

test("operator host bootstrap exposes callbacks without embedding private handoff values", () => {
  const bootstrap = buildOperatorHostBootstrap({
    session_token: "session-secret-sentinel",
    device_binding_proof: "device-secret-sentinel"
  });

  assert.match(bootstrap, /__ZAPNA_OPERATOR_AUTH_TOKEN_SOURCE__/);
  assert.match(bootstrap, /deviceBindingProofSource/);
  assert.match(bootstrap, /stepUpProofEvidenceSource/);
  assert.match(bootstrap, /approvalInputSource/);
  assert.doesNotMatch(bootstrap, /session-secret-sentinel/);
  assert.doesNotMatch(bootstrap, /device-secret-sentinel/);
  assert.doesNotMatch(bootstrap, /<\/script><script>/);
  assert.match(bootstrap, new RegExp(HOST_CALLBACK_PATHS.session.replaceAll("/", "\\/")));
});

test("operator host bootstrap rejects missing protected material", () => {
  assert.throws(
    () => buildOperatorHostBootstrap({ session_token: "", device_binding_proof: "device-proof" }),
    /missing session_token/
  );
});

test("approval references use the exact NUL-delimited host HMAC tuple", () => {
  const input = {
    key: Buffer.alloc(32, 7),
    tenantId: "11111111-1111-4111-8111-111111111111",
    storeId: "22222222-2222-4222-8222-222222222222",
    outletId: "33333333-3333-4333-8333-333333333333",
    actorId: "44444444-4444-4444-8444-444444444444",
    importRunId: "55555555-5555-4555-8555-555555555555",
    expectedRunVersion: 9,
    previewHash: `SHA256:${"a".repeat(64)}`
  };
  const reference = buildApprovalReference(input);
  assert.match(reference, APPROVAL_REFERENCE_PATTERN);
  assert.equal(reference, buildApprovalReference(input));
  assert.notEqual(reference, buildApprovalReference({ ...input, expectedRunVersion: 10 }));
  assert.notEqual(reference, buildApprovalReference({ ...input, previewHash: `sha256:${"b".repeat(64)}` }));
  assert.equal(reference.length <= 128, true);
  assert.equal(reference.includes("="), false);
});

test("native Kratos TOTP produces the exact fresh current-session proof reference", async (t) => {
  const requests = [];
  const kratosSessionID = "kratos-session-1";
  const kratos = createServer(async (request, response) => {
    const chunks = [];
    for await (const chunk of request) chunks.push(chunk);
    requests.push({ method: request.method, url: request.url, body: Buffer.concat(chunks).toString("utf8") });
    response.setHeader("content-type", "application/json");
    if (request.url?.startsWith("/self-service/login/api")) {
      response.end(JSON.stringify({ id: "flow-1" }));
    } else if (request.url?.startsWith("/self-service/login?flow=")) {
      response.end(JSON.stringify({ session_token: "refreshed-session-token" }));
    } else {
      response.end(JSON.stringify({
        id: kratosSessionID,
        authenticator_assurance_level: "aal2",
        authentication_methods: [{ method: "totp" }],
        authenticated_at: "2026-08-03T14:00:01.500000000Z"
      }));
    }
  });
  const kratosOrigin = await listen(kratos);
  t.after(() => close(kratos));
  const referenceKey = "reference-key-material-32-bytes!!";
  const handoff = {
    session_token: "initial-session-token",
    actor_id: "44444444-4444-4444-8444-444444444444",
    tenant_id: "11111111-1111-4111-8111-111111111111",
    device_binding_id: "55555555-5555-4555-8555-555555555555"
  };
  const proofState = {
    totp_seed: "JBSWY3DPEHPK3PXP",
    kratos_session_id: kratosSessionID,
    authenticated_at: "2026-08-03T14:00:00Z",
    reference_hmac_key: referenceKey
  };
  const source = createKratosTotpProofEvidenceSource({
    handoff,
    proofState,
    kratosPublicOrigin: kratosOrigin,
    now: () => new Date("2026-08-03T14:00:01Z")
  });
  const result = await source({
    actionKey: "catalog_import_approve",
    challengeId: "challenge-1",
    nonce: "nonce-1",
    requiredProofMethods: ["totp"],
    expiresInSeconds: 120
  });

  const digest = createHmac("sha256", referenceKey).update(`kratos_session_id\0${kratosSessionID}`, "utf8").digest("hex").slice(0, 32);
  const sessionID = `zs_${digest.slice(0, 8)}-${digest.slice(8, 16)}-${digest.slice(16, 24)}-${digest.slice(24, 32)}`;
  const material = [
    "challenge-1",
    handoff.actor_id,
    handoff.tenant_id,
    sessionID,
    handoff.device_binding_id,
    "totp",
    "2026-08-03T14:00:01.5Z"
  ].join("\0");
  assert.deepEqual(result, {
    proofMethod: "totp",
    proofEvidenceRef: `sha256:${createHash("sha256").update(`step_up_current_session_proof:${material}`, "utf8").digest("hex")}`
  });
  assert.equal(handoff.session_token, "refreshed-session-token");
  assert.equal(proofState.authenticated_at, "2026-08-03T14:00:01.5Z");
  assert.deepEqual(requests.map(({ method, url }) => ({ method, url })), [
    { method: "GET", url: "/self-service/login/api?aal=aal2&refresh=true" },
    { method: "POST", url: "/self-service/login?flow=flow-1" },
    { method: "GET", url: "/sessions/whoami" }
  ]);
  assert.match(JSON.parse(requests[1].body).totp_code, /^\d{6}$/);
  assert.doesNotMatch(requests[1].body, new RegExp(proofState.totp_seed));
});

test("native Kratos TOTP fails closed when the provider does not answer before the bounded timeout", async () => {
  const source = createKratosTotpProofEvidenceSource({
    handoff: {
      session_token: "initial-session-token",
      actor_id: "44444444-4444-4444-8444-444444444444",
      tenant_id: "11111111-1111-4111-8111-111111111111",
      device_binding_id: "55555555-5555-4555-8555-555555555555"
    },
    proofState: {
      totp_seed: "JBSWY3DPEHPK3PXP",
      kratos_session_id: "kratos-session-1",
      authenticated_at: "2026-08-03T14:00:00Z",
      reference_hmac_key: "reference-key-material-32-bytes!!"
    },
    kratosPublicOrigin: "http://127.0.0.1:4433",
    fetch: (_url, init) => new Promise((_resolve, reject) => {
      init.signal.addEventListener("abort", () => reject(init.signal.reason), { once: true });
    }),
    requestTimeoutMs: 10
  });

  await assert.rejects(() => source({
    actionKey: "catalog_import_approve",
    challengeId: "challenge-timeout",
    nonce: "nonce-timeout",
    requiredProofMethods: ["totp"],
    expiresInSeconds: 120
  }), /operator_host_callback_unavailable/);
});

test("approval input is attested only after Core confirms the exact run version and preview hash", async () => {
  assert.equal(typeof createCoreApprovalInputSource, "function");
  const key = Buffer.alloc(32, 5);
  const handoff = {
    session_token: "approver-session",
    actor_id: "44444444-4444-4444-8444-444444444444",
    tenant_id: "11111111-1111-4111-8111-111111111111",
    store_id: "22222222-2222-4222-8222-222222222222",
    outlet_id: "33333333-3333-4333-8333-333333333333"
  };
  const requests = [];
  const source = createCoreApprovalInputSource({
    handoff,
    coreOrigin: "http://127.0.0.1:8080",
    approvalAttestationKey: key,
    fetch: async (url, init) => {
      requests.push({ url: String(url), headers: new Headers(init.headers) });
      return new Response(JSON.stringify({
        data: {
          import_run_id: "55555555-5555-4555-8555-555555555555",
          state: "review_in_progress",
          version: 9,
          preview_hash: `sha256:${"a".repeat(64)}`
        }
      }), { status: 200, headers: { "content-type": "application/json" } });
    }
  });
  const input = {
    importRunId: "55555555-5555-4555-8555-555555555555",
    expectedRunVersion: 9,
    expectedPreviewHash: `sha256:${"a".repeat(64)}`
  };

  const result = await source(input);
  assert.deepEqual(result, {
    expected_run_version: 9,
    expected_preview_hash: input.expectedPreviewHash,
    approval_evidence_ref: buildApprovalReference({
      key,
      tenantId: handoff.tenant_id,
      storeId: handoff.store_id,
      outletId: handoff.outlet_id,
      actorId: handoff.actor_id,
      importRunId: input.importRunId,
      expectedRunVersion: input.expectedRunVersion,
      previewHash: input.expectedPreviewHash
    })
  });
  assert.equal(requests[0].url, `http://127.0.0.1:8080/v1/catalog-import/runs/${input.importRunId}`);
  assert.equal(requests[0].headers.get("authorization"), "Bearer approver-session");
  assert.equal(requests[0].headers.get("x-zapna-store-id"), handoff.store_id);
  assert.equal(requests[0].headers.get("x-zapna-outlet-id"), handoff.outlet_id);

  const stale = createCoreApprovalInputSource({
    handoff,
    coreOrigin: "http://127.0.0.1:8080",
    approvalAttestationKey: key,
    fetch: async () => new Response(JSON.stringify({
      data: { import_run_id: input.importRunId, state: "review_in_progress", version: 10, preview_hash: input.expectedPreviewHash }
    }), { status: 200, headers: { "content-type": "application/json" } })
  });
  await assert.rejects(() => stale(input), /operator_host_callback_invalid/);
});

test("operator host proxies a bounded storage transfer without exposing the internal origin", async (t) => {
  const storageAdvertisedOrigin = "https://storage-ingress:8333";
  const storageRequests = [];
  const storage = createServer(async (request, response) => {
    const chunks = [];
    for await (const chunk of request) chunks.push(chunk);
    storageRequests.push({
      method: request.method,
      url: request.url,
      authorization: request.headers.authorization,
      cookie: request.headers.cookie,
      idempotencyKey: request.headers["idempotency-key"],
      storeID: request.headers["x-zapna-store-id"],
      body: Buffer.concat(chunks).toString("utf8")
    });
    response.writeHead(204);
    response.end();
  });
  const storageOrigin = await listen(storage);
  t.after(() => close(storage));

  const next = createServer((_request, response) => {
    response.writeHead(404);
    response.end("next");
  });
  const nextOrigin = await listen(next);
  t.after(() => close(next));

  const core = createServer((_request, response) => {
    response.writeHead(201, { "content-type": "application/json" });
    response.end(JSON.stringify({
      data: {
        upload_id: "11111111-1111-4111-8111-111111111111",
        transfer: {
          url: `${storageAdvertisedOrigin}/zapna-stock-sheets?signature=opaque`,
          fields: { policy: "opaque" },
          expires_at: "2026-08-03T14:00:00.000Z"
        }
      }
    }));
  });
  const coreOrigin = await listen(core);
  t.after(() => close(core));

  const proxy = createOperatorHostProxy({
    handoff: {
      session_token: "session-secret",
      device_binding_proof: "device-proof"
    },
    nextOrigin,
    coreOrigin,
    storageOrigin,
    storageAdvertisedOrigin,
    publicOrigin: "http://127.0.0.1:31337"
  });
  const proxyOrigin = await listen(proxy);
  t.after(() => close(proxy));

  const createResponse = await fetch(`${proxyOrigin}/v1/uploads/stock-sheets`, {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: "{}"
  });
  assert.equal(createResponse.status, 201);
  const created = await createResponse.json();
  assert.equal(
    created.data.transfer.url,
    "http://127.0.0.1:31337/__zapna_upload_storage__/zapna-stock-sheets?signature=opaque"
  );
  assert.doesNotMatch(JSON.stringify(created), /storage-ingress/);

  const unexpected = await fetch(
    `${proxyOrigin}/__zapna_upload_storage__/admin?signature=opaque`,
    { method: "POST", body: "forbidden" }
  );
  assert.equal(unexpected.status, 400);

  const transferResponse = await fetch(
    `${proxyOrigin}/__zapna_upload_storage__/zapna-stock-sheets?signature=opaque`,
    {
      method: "POST",
      headers: {
        "content-type": "multipart/form-data; boundary=fixture",
        authorization: "Bearer must-not-reach-storage",
        cookie: "session=must-not-reach-storage",
        "idempotency-key": "must-not-reach-storage",
        "x-zapna-store-id": "must-not-reach-storage"
      },
      body: "--fixture--"
    }
  );
  assert.equal(transferResponse.status, 204);
  assert.deepEqual(storageRequests, [{
    method: "POST",
    url: "/zapna-stock-sheets?signature=opaque",
    authorization: undefined,
    cookie: undefined,
    idempotencyKey: undefined,
    storeID: undefined,
    body: "--fixture--"
  }]);
  const replay = await fetch(
    `${proxyOrigin}/__zapna_upload_storage__/zapna-stock-sheets?signature=opaque`,
    { method: "POST", body: "--fixture--" }
  );
  assert.equal(replay.status, 400);
});

test("host callbacks are same-origin, no-store, transient, and reject replay or malformed input", async (t) => {
  let dashboardHeaders;
  const next = createServer((request, response) => {
    dashboardHeaders = request.headers;
    response.writeHead(200, { "content-type": "text/html" });
    response.end("<html><head></head><body>dashboard</body></html>");
  });
  const nextOrigin = await listen(next);
  t.after(() => close(next));

  const core = createServer((_request, response) => {
    response.writeHead(200, { "content-type": "application/json" });
    response.end(JSON.stringify({ data: { ok: true } }));
  });
  const coreOrigin = await listen(core);
  t.after(() => close(core));

  const key = Buffer.alloc(32, 9);
  const publicOrigin = "http://127.0.0.1:31338";
  const proxy = createOperatorHostProxy({
    handoff: {
      session_token: "session-secret",
      device_binding_proof: "device-proof",
      actor_id: "44444444-4444-4444-8444-444444444444",
      tenant_id: "11111111-1111-4111-8111-111111111111",
      store_id: "22222222-2222-4222-8222-222222222222",
      outlet_id: "33333333-3333-4333-8333-333333333333",
      import_run_id: "55555555-5555-4555-8555-555555555555"
    },
    nextOrigin,
    coreOrigin,
    publicOrigin,
    approvalAttestationKey: key,
    stepUpProofEvidenceSource: async (input) => ({ proofMethod: "totp", proofEvidenceRef: `proof-${input.challengeId}` }),
    approvalInputSource: async (input) => ({
      expected_run_version: input.expectedRunVersion,
      expected_preview_hash: input.expectedPreviewHash,
      approval_evidence_ref: buildApprovalReference({
        key,
        tenantId: "11111111-1111-4111-8111-111111111111",
        storeId: "22222222-2222-4222-8222-222222222222",
        outletId: "33333333-3333-4333-8333-333333333333",
        actorId: "44444444-4444-4444-8444-444444444444",
        importRunId: input.importRunId,
        expectedRunVersion: input.expectedRunVersion,
        previewHash: input.expectedPreviewHash
      })
    })
  });
  const proxyOrigin = await listen(proxy);
  t.after(() => close(proxy));

  const documentResponse = await fetch(`${proxyOrigin}/operator/imports`, {
    headers: {
      "x-zapna-operator-host-api-origin": "https://spoofed.example",
      "x-zapna-operator-host-store-id": "spoofed-store"
    }
  });
  assert.equal(documentResponse.status, 200);
  const html = await documentResponse.text();
  assert.doesNotMatch(html, /session-secret|device-proof/);
  assert.equal(documentResponse.headers.get("cache-control"), "no-store");
  assert.equal(dashboardHeaders["x-zapna-operator-host-api-origin"], publicOrigin);
  assert.equal(dashboardHeaders["x-zapna-operator-host-upload-origin"], publicOrigin);
  assert.equal(dashboardHeaders["x-zapna-operator-host-auth-mode"], "bearer");
  assert.equal(dashboardHeaders["x-zapna-operator-host-store-id"], "22222222-2222-4222-8222-222222222222");
  assert.equal(dashboardHeaders["x-zapna-operator-host-outlet-id"], "33333333-3333-4333-8333-333333333333");

  const session = await fetch(`${proxyOrigin}${HOST_CALLBACK_PATHS.session}`);
  assert.equal(session.status, 200);
  assert.equal(session.headers.get("cache-control"), "no-store");
  assert.deepEqual(await session.json(), { sessionToken: "session-secret" });

  const device = await fetch(`${proxyOrigin}${HOST_CALLBACK_PATHS.deviceBindingProof}`);
  assert.equal(device.status, 200);
  assert.deepEqual(await device.json(), { deviceBindingProof: "device-proof" });

  const stepUpInput = {
    actionKey: "catalog_import_approve",
    challengeId: "challenge-1",
    nonce: "nonce-1",
    requiredProofMethods: ["totp", "webauthn", "passkey"],
    expiresInSeconds: 120
  };
  const stepUp = await fetch(`${proxyOrigin}${HOST_CALLBACK_PATHS.stepUpProofEvidence}`, {
    method: "POST",
    headers: { "content-type": "application/json", origin: publicOrigin },
    body: JSON.stringify(stepUpInput)
  });
  assert.equal(stepUp.status, 200);
  assert.deepEqual(await stepUp.json(), { proofMethod: "totp", proofEvidenceRef: "proof-challenge-1" });
  const replay = await fetch(`${proxyOrigin}${HOST_CALLBACK_PATHS.stepUpProofEvidence}`, {
    method: "POST",
    headers: { "content-type": "application/json", origin: publicOrigin },
    body: JSON.stringify(stepUpInput)
  });
  assert.equal(replay.status, 409);
  const unsupportedStepUp = await fetch(`${proxyOrigin}${HOST_CALLBACK_PATHS.stepUpProofEvidence}`, {
    method: "POST",
    headers: { "content-type": "application/json", origin: publicOrigin },
    body: JSON.stringify({
      ...stepUpInput,
      challengeId: "challenge-without-totp",
      nonce: "nonce-without-totp",
      requiredProofMethods: ["webauthn", "passkey"]
    })
  });
  assert.equal(unsupportedStepUp.status, 400);

  const approvalInput = {
    importRunId: "55555555-5555-4555-8555-555555555555",
    expectedRunVersion: 9,
    expectedPreviewHash: `sha256:${"a".repeat(64)}`
  };
  const approval = await fetch(`${proxyOrigin}${HOST_CALLBACK_PATHS.approvalInput}`, {
    method: "POST",
    headers: { "content-type": "application/json", origin: publicOrigin },
    body: JSON.stringify(approvalInput)
  });
  assert.equal(approval.status, 200);
  const approvalBody = await approval.json();
  assert.deepEqual(Object.keys(approvalBody).sort(), ["approval_evidence_ref", "expected_preview_hash", "expected_run_version"]);
  assert.match(approvalBody.approval_evidence_ref, APPROVAL_REFERENCE_PATTERN);

  const crossOrigin = await fetch(`${proxyOrigin}${HOST_CALLBACK_PATHS.session}`, { headers: { origin: "https://evil.example" } });
  assert.equal(crossOrigin.status, 403);
  const wrongMethod = await fetch(`${proxyOrigin}${HOST_CALLBACK_PATHS.approvalInput}`);
  assert.equal(wrongMethod.status, 405);
  const unknown = await fetch(`${proxyOrigin}/__zapna_operator_host__/secrets`);
  assert.equal(unknown.status, 404);
});

test("step-up callback reserves concurrent challenges and emits only the closed evidence shape", async (t) => {
  const next = createServer((_request, response) => {
    response.writeHead(200, { "content-type": "text/html" });
    response.end("<html><head></head><body></body></html>");
  });
  const nextOrigin = await listen(next);
  t.after(() => close(next));
  const core = createServer((_request, response) => {
    response.writeHead(200, { "content-type": "application/json" });
    response.end("{}");
  });
  const coreOrigin = await listen(core);
  t.after(() => close(core));
  let calls = 0;
  let release;
  let entered;
  const enteredPromise = new Promise((resolve) => { entered = resolve; });
  const source = async (input) => {
    calls += 1;
    if (input.challengeId === "challenge-extra") {
      return { proofMethod: "totp", proofEvidenceRef: "opaque-proof", rawToken: "must-not-leak" };
    }
    entered();
    await new Promise((resolve) => { release = resolve; });
    return { proofMethod: "totp", proofEvidenceRef: "opaque-proof" };
  };
  const publicOrigin = "http://127.0.0.1:31339";
  const proxy = createOperatorHostProxy({
    handoff: { session_token: "session", device_binding_proof: "device" },
    nextOrigin,
    coreOrigin,
    publicOrigin,
    stepUpProofEvidenceSource: source
  });
  const proxyOrigin = await listen(proxy);
  t.after(() => close(proxy));
  const bodyFor = (challengeId) => JSON.stringify({
    actionKey: "catalog_import_approve",
    challengeId,
    nonce: `nonce-${challengeId}`,
    requiredProofMethods: ["totp"],
    expiresInSeconds: 120
  });
  const first = fetch(`${proxyOrigin}${HOST_CALLBACK_PATHS.stepUpProofEvidence}`, {
    method: "POST",
    headers: { "content-type": "application/json", origin: publicOrigin },
    body: bodyFor("challenge-concurrent")
  });
  await enteredPromise;
  const second = await fetch(`${proxyOrigin}${HOST_CALLBACK_PATHS.stepUpProofEvidence}`, {
    method: "POST",
    headers: { "content-type": "application/json", origin: publicOrigin },
    body: bodyFor("challenge-concurrent")
  });
  release();
  const firstResponse = await first;
  assert.deepEqual([firstResponse.status, second.status], [200, 409]);
  assert.equal(calls, 1);

  const widened = await fetch(`${proxyOrigin}${HOST_CALLBACK_PATHS.stepUpProofEvidence}`, {
    method: "POST",
    headers: { "content-type": "application/json", origin: publicOrigin },
    body: bodyFor("challenge-extra")
  });
  assert.equal(widened.status, 400);
  assert.doesNotMatch(await widened.text(), /must-not-leak/);
});

test("proxy refuses any non-loopback listen address", async (t) => {
  const next = createServer((_request, response) => response.end("next"));
  const nextOrigin = await listen(next);
  t.after(() => close(next));
  const core = createServer((_request, response) => response.end("{}"));
  const coreOrigin = await listen(core);
  t.after(() => close(core));
  const proxy = createOperatorHostProxy({
    handoff: { session_token: "session", device_binding_proof: "device" },
    nextOrigin,
    coreOrigin,
    publicOrigin: "http://127.0.0.1:31340",
    stepUpProofEvidenceSource: async () => ({ proofMethod: "totp", proofEvidenceRef: "proof" }),
    approvalInputSource: async () => ({
      expected_run_version: 1,
      expected_preview_hash: `sha256:${"a".repeat(64)}`,
      approval_evidence_ref: "approval:host_fixture"
    })
  });

  assert.throws(() => proxy.listen(0, "0.0.0.0"), /loopback/i);
  const origin = await listen(proxy);
  assert.match(origin, /^http:\/\/127\.0\.0\.1:/);
  t.after(() => close(proxy));
});

async function listen(server) {
  await new Promise((resolve, reject) => {
    server.once("error", reject);
    server.listen(0, "127.0.0.1", resolve);
  });
  const address = server.address();
  assert(address && typeof address === "object");
  return `http://127.0.0.1:${address.port}`;
}

async function close(server) {
  if (!server.listening) return;
  await new Promise((resolve, reject) => server.close((error) => error ? reject(error) : resolve()));
}
