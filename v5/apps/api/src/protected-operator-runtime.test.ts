import assert from "node:assert/strict";
import test from "node:test";
import { createProtectedOperatorRuntimeBridge } from "./protected-operator-runtime.js";

const COOKIE = "ory_kratos_session=pilot-session";
const DEVICE_PROOF = "v1:88888888-8888-4888-8888-888888888888:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb";

test("protected runtime bridge authorizes the exact server-issued workspace and capabilities", async () => {
  const requests: Request[] = [];
  const bridge = createProtectedOperatorRuntimeBridge({
    origin: "https://protected.example.test",
    now: () => Date.parse("2026-09-13T04:30:00.000Z"),
    fetch: async (input, init) => {
      const request = input instanceof Request ? input : new Request(input, init);
      requests.push(request.clone());
      const url = new URL(request.url);
      if (url.pathname === "/v1/auth/session/context") {
        return envelope({
          actor_id: "actor-1",
          actor_type: "tenant_member",
          assurance_level: "aal2",
          capabilities: ["mapping.run.create", "mapping.suggestion.review"],
          device_binding_id: "88888888-8888-4888-8888-888888888888",
          expires_at: "2026-09-13T05:30:00.000Z",
          tenant_id: "tenant-1",
        });
      }
      if (url.pathname === "/v1/operator/workspace") {
        return envelope({
          actor_id: "actor-1",
          tenant_id: "tenant-1",
          store_id: "store-1",
          outlet_id: "outlet-1",
        });
      }
      throw new Error(`unexpected request ${url.pathname}`);
    },
  });

  const result = await bridge.authorizeMappingProfile({
    storeId: "store-1",
    outletId: "outlet-1",
    requiredCapabilities: ["mapping.run.create", "mapping.suggestion.review"],
    headers: { cookie: COOKIE, "x-device-binding-proof": DEVICE_PROOF },
  });

  assert.deepEqual(result, { ok: true });
  assert.deepEqual(requests.map((request) => new URL(request.url).pathname), [
    "/v1/auth/session/context",
    "/v1/operator/workspace",
  ]);
  assert.equal(requests[0]!.headers.get("cookie"), COOKIE);
  assert.equal(requests[1]!.headers.get("x-device-binding-proof"), DEVICE_PROOF);
  assert.deepEqual(await requests[0]!.json(), {
    client_surface: "operator_web",
    device_binding_proof: DEVICE_PROOF,
  });
});

test("protected runtime bridge denies a mismatched store/outlet even with a valid session", async () => {
  const bridge = createProtectedOperatorRuntimeBridge({
    origin: "https://protected.example.test",
    fetch: async (input, init) => {
      const request = input instanceof Request ? input : new Request(input, init);
      const path = new URL(request.url).pathname;
      if (path === "/v1/auth/session/context") {
        return envelope({
          actor_id: "actor-1",
          actor_type: "tenant_member",
          assurance_level: "aal2",
          capabilities: ["mapping.run.create"],
          device_binding_id: "device-1",
          expires_at: new Date(Date.now() + 60_000).toISOString(),
          tenant_id: "tenant-1",
        });
      }
      return envelope({ actor_id: "actor-1", tenant_id: "tenant-1", store_id: "store-owned", outlet_id: "outlet-owned" });
    },
  });

  const result = await bridge.authorizeMappingProfile({
    storeId: "store-other",
    outletId: "outlet-other",
    requiredCapabilities: ["mapping.run.create"],
    headers: { cookie: COOKIE, "x-device-binding-proof": DEVICE_PROOF },
  });

  assert.deepEqual(result, {
    ok: false,
    statusCode: 403,
    code: "auth.scope_denied",
    title: "The requested store and outlet are outside this operator workspace.",
  });
});

test("protected runtime bridge fails closed without credentials or a device proof", async () => {
  let calls = 0;
  const bridge = createProtectedOperatorRuntimeBridge({
    origin: "https://protected.example.test",
    fetch: async () => {
      calls += 1;
      return envelope({});
    },
  });

  const withoutCredential = await bridge.authorizeMappingProfile({
    storeId: "store-1",
    outletId: "outlet-1",
    requiredCapabilities: [],
    headers: { "x-device-binding-proof": DEVICE_PROOF },
  });
  assert.equal(withoutCredential.ok, false);
  if (!withoutCredential.ok) assert.equal(withoutCredential.statusCode, 401);

  const withoutProof = await bridge.authorizeMappingProfile({
    storeId: "store-1",
    outletId: "outlet-1",
    requiredCapabilities: [],
    headers: { cookie: COOKIE },
  });
  assert.equal(withoutProof.ok, false);
  if (!withoutProof.ok) assert.equal(withoutProof.statusCode, 401);
  assert.equal(calls, 0);
});

test("protected runtime bridge enforces every requested capability", async () => {
  const bridge = createProtectedOperatorRuntimeBridge({
    origin: "https://protected.example.test",
    fetch: async () => envelope({
      actor_id: "actor-1",
      actor_type: "tenant_member",
      assurance_level: "aal2",
      capabilities: ["mapping.run.create"],
      device_binding_id: "device-1",
      expires_at: new Date(Date.now() + 60_000).toISOString(),
      tenant_id: "tenant-1",
    }),
  });

  const result = await bridge.authorizeMappingProfile({
    storeId: "store-1",
    outletId: "outlet-1",
    requiredCapabilities: ["mapping.run.create", "mapping.suggestion.review"],
    headers: { cookie: COOKIE, "x-device-binding-proof": DEVICE_PROOF },
  });
  assert.deepEqual(result, {
    ok: false,
    statusCode: 403,
    code: "auth.capability_denied",
    title: "This operator cannot perform the requested catalog action.",
  });
});

test("protected runtime bridge fails closed for unsupported actors and incomplete device assurance", async () => {
  for (const session of [
    { actor_type: "service_account", assurance_level: "aal2", device_binding_id: "device-1" },
    { actor_type: "tenant_member", assurance_level: "", device_binding_id: "device-1" },
    { actor_type: "tenant_member", assurance_level: "aal2", device_binding_id: "" },
  ]) {
    let calls = 0;
    const bridge = createProtectedOperatorRuntimeBridge({
      origin: "https://protected.example.test",
      fetch: async () => {
        calls += 1;
        return envelope({
          actor_id: "actor-1",
          actor_type: session.actor_type,
          assurance_level: session.assurance_level,
          capabilities: ["mapping.run.create"],
          device_binding_id: session.device_binding_id,
          expires_at: new Date(Date.now() + 60_000).toISOString(),
          tenant_id: "tenant-1",
        });
      },
    });

    const result = await bridge.authorizeMappingProfile({
      storeId: "store-1",
      outletId: "outlet-1",
      requiredCapabilities: ["mapping.run.create"],
      headers: { cookie: COOKIE, "x-device-binding-proof": DEVICE_PROOF },
    });
    assert.equal(result.ok, false);
    if (!result.ok) assert.equal(result.statusCode, 401);
    assert.equal(calls, 1, "invalid session facts must fail before workspace lookup");
  }
});

test("protected runtime bridge treats malformed protected responses as dependency failures", async () => {
  const bridge = createProtectedOperatorRuntimeBridge({
    origin: "https://protected.example.test",
    fetch: async () => envelope({ parse_run_id: "parse-1", version: "not-a-version" }),
  });
  const result = await bridge.sourceSkuPreviewBackend.readParseRunSummary({
    storeId: "store-1",
    outletId: "outlet-1",
    parseRunId: "parse-1",
    headers: { cookie: COOKIE, "x-device-binding-proof": DEVICE_PROOF },
  });
  assert.deepEqual(result, {
    ok: false,
    problem: {
      statusCode: 503,
      code: "system.dependency_unready",
      title: "The protected import parser returned an invalid response.",
    },
  });
});

test("protected runtime bridge reads staged parse facts without moving parser authority into V5", async () => {
  const requests: Request[] = [];
  const bridge = createProtectedOperatorRuntimeBridge({
    origin: "https://protected.example.test",
    fetch: async (input, init) => {
      const request = input instanceof Request ? input : new Request(input, init);
      requests.push(request.clone());
      const url = new URL(request.url);
      if (url.pathname.endsWith("/rows")) {
        return envelope({
          rows: [{
            staged_row_id: "row-1",
            source_sheet_name: "Stock",
            source_columns: ["ITEMCODE", "EMPTY", "ITEMNAME"],
            source_row_number: 2,
            row_hash: "row-hash",
            normalized_values: { "column:1": "SKU-1", "column:2": null, "column:3": "Cola" },
            raw_values: { "column:1": " SKU-1 ", "column:2": "", "column:3": "COLA" },
            parser_errors: [{ code: "example.warning" }],
          }],
          page: { next_cursor: "cursor-2" },
        });
      }
      return envelope({
        parse_run_id: "parse-1",
        version: 7,
        state: "staged",
        row_count_staged: 1,
        created_at: "2026-09-13T04:00:00.000Z",
      });
    },
  });
  const headers = { cookie: COOKIE, "x-device-binding-proof": DEVICE_PROOF };

  const summary = await bridge.sourceSkuPreviewBackend.readParseRunSummary({
    storeId: "store-1",
    outletId: "outlet-1",
    parseRunId: "parse-1",
    headers,
  });
  assert.deepEqual(summary, {
    ok: true,
    data: {
      parseRunId: "parse-1",
      version: 7,
      state: "staged",
      stagedRowCount: 1,
      createdAt: "2026-09-13T04:00:00.000Z",
    },
  });

  const rows = await bridge.sourceSkuPreviewBackend.listParseRows({
    storeId: "store-1",
    outletId: "outlet-1",
    parseRunId: "parse-1",
    pageSize: 100,
    includeRaw: true,
    headers,
  });
  assert.deepEqual(rows, {
    ok: true,
    data: {
      items: [{
        stagedRowId: "row-1",
        sourceSheetName: "Stock",
        sourceColumns: ["ITEMCODE", "EMPTY", "ITEMNAME"],
        rowNumber: 2,
        rowHash: "row-hash",
        normalizedValues: { "column:1": "SKU-1", "column:3": "Cola" },
        rawValues: { "column:1": " SKU-1 ", "column:2": "", "column:3": "COLA" },
        issueCodes: ["example.warning"],
      }],
      nextCursor: "cursor-2",
    },
  });

  for (const request of requests) {
    assert.equal(request.headers.get("cookie"), COOKIE);
    assert.equal(request.headers.get("x-device-binding-proof"), DEVICE_PROOF);
    assert.equal(request.headers.get("x-zapna-store-id"), "store-1");
    assert.equal(request.headers.get("x-zapna-outlet-id"), "outlet-1");
  }
});

function envelope(data: unknown, status = 200): Response {
  return Response.json({ data }, { status });
}
