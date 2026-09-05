import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { test } from "node:test";
import {
  VERSION_POLICY_FOREGROUND_REFRESH_AFTER_MS,
  ZAPNA_VERSION_POLICY_I18N_KEYS,
  ZapnaMobileVersionPolicyController,
  createZapnaApiClient,
  logoutZapnaSession,
  mobileHeadersFromMetadata,
  mobileNativeRuntimeMetadataFromExpoModules,
  protectedApiCallsAllowedByPolicy,
  requestAbortError,
  resolveMobileAppMetadata,
  shouldFetchVersionPolicy
} from "./client.ts";

const metadata = {
  app: "customer",
  platformSource: "runtime_platform",
  nativeVersion: "1.0.0",
  buildNumber: "100",
  runtimeVersion: "1.0.0",
  updateChannel: "production",
  apiClientVersion: "1.0.0"
};

test("request aborts do not require the browser DOMException global", () => {
  const error = requestAbortError();
  assert.equal(error instanceof Error, true);
  assert.equal(error.name, "AbortError");
  assert.equal(error.message, "Request aborted");
  const explicit = new Error("explicit abort");
  assert.equal(requestAbortError(explicit), explicit);
});

test("V2-033 generated client publishes the exact closed import kind union", async () => {
  const generated = await readFile(new URL("./generated/core.ts", import.meta.url), "utf8");
  const importKindDeclarations = generated.match(/^\s+import_kind: [^;]+;/gm) ?? [];
  assert.ok(importKindDeclarations.length >= 3);
  assert.deepEqual(
    new Set(importKindDeclarations.map((declaration) => declaration.trim())),
    new Set(['import_kind: "stock_sheet" | "fresh_produce_sheet";'])
  );
  assert.doesNotMatch(generated, /CreateImportParseRunRequest: \{[^}]*import_kind:/);
});

test("version policy helpers use exact V2-041 keys", () => {
  assert.deepEqual(Object.values(ZAPNA_VERSION_POLICY_I18N_KEYS), [
    "mobile.update.soft.title",
    "mobile.update.soft.body",
    "mobile.update.deadline.title",
    "mobile.update.deadline.body",
    "mobile.update.force.title",
    "mobile.update.force.body",
    "mobile.update.open_store",
    "mobile.update.check_again",
    "mobile.update.support"
  ]);
});

test("version policy fetch triggers include cold start login deep link and 12 hour foreground resume", () => {
  assert.equal(shouldFetchVersionPolicy("cold_start", Date.now()), true);
  assert.equal(shouldFetchVersionPolicy("login_complete", Date.now()), true);
  assert.equal(shouldFetchVersionPolicy("protected_deep_link", Date.now()), true);
  assert.equal(shouldFetchVersionPolicy("foreground_resume", 1_000, 1_000 + VERSION_POLICY_FOREGROUND_REFRESH_AFTER_MS - 1), false);
  assert.equal(shouldFetchVersionPolicy("foreground_resume", 1_000, 1_000 + VERSION_POLICY_FOREGROUND_REFRESH_AFTER_MS), true);
});

test("mobile version policy controller gates protected calls from latest policy decision", async () => {
  const calls = [];
  const client = {
    async GET(path, init) {
      calls.push({ path, init });
      return { data: { decision: calls.length === 1 ? "force_upgrade" : "allow" } };
    }
  };
  const controller = new ZapnaMobileVersionPolicyController(client, metadata, { platform: "ios" });

  const blocked = await controller.refresh("cold_start", 10_000);
  assert.equal(blocked.protectedCallsAllowed, false);
  assert.equal(controller.canCallProtectedAPI(), false);
  assert.equal(calls[0].init.params.query.platform, "ios");

  await controller.refresh("foreground_resume", 10_000 + 60_000);
  assert.equal(calls.length, 1);

  const allowed = await controller.refresh("foreground_resume", 10_000 + VERSION_POLICY_FOREGROUND_REFRESH_AFTER_MS);
  assert.equal(allowed.protectedCallsAllowed, true);
  assert.equal(controller.canCallProtectedAPI(), true);
});

test("mobile app metadata prefers native runtime values over stale config fallbacks", () => {
  const resolved = resolveMobileAppMetadata({
    app: "customer",
    fallback: {
      nativeVersion: "0.0.0",
      buildNumber: "100",
      runtimeVersion: "0.0.0",
      updateChannel: "production",
      apiClientVersion: "0.0.0"
    },
    runtime: {
      nativeApplicationVersion: "2.7.1",
      nativeBuildVersion: "207010",
      runtimeVersion: "2.7.1",
      updateChannel: "production"
    }
  });

  assert.equal(resolved.nativeVersion, "2.7.1");
  assert.equal(resolved.buildNumber, "207010");
  assert.equal(resolved.runtimeVersion, "2.7.1");
  assert.equal(resolved.apiClientVersion, "0.0.0");
});

test("mobile app metadata reads concrete Expo runtime modules before config fallbacks", () => {
  const runtime = mobileNativeRuntimeMetadataFromExpoModules(
    {
      nativeApplicationVersion: "2.7.1",
      nativeBuildVersion: "207010"
    },
    {
      runtimeVersion: "2.7.1",
      channel: "production"
    }
  );
  const resolved = resolveMobileAppMetadata({
    app: "customer",
    fallback: {
      nativeVersion: "0.0.0",
      buildNumber: "100",
      runtimeVersion: "0.0.0",
      updateChannel: "staging",
      apiClientVersion: "1.0.0"
    },
    runtime
  });

  assert.deepEqual(runtime, {
    nativeApplicationVersion: "2.7.1",
    nativeBuildVersion: "207010",
    runtimeVersion: "2.7.1",
    updateChannel: "production"
  });
  assert.equal(resolved.nativeVersion, "2.7.1");
  assert.equal(resolved.buildNumber, "207010");
  assert.equal(resolved.runtimeVersion, "2.7.1");
  assert.equal(resolved.updateChannel, "production");
});

test("mobile app metadata rejects absent Expo runtime values when production bootstrap requires native metadata", () => {
  assert.throws(
    () => mobileNativeRuntimeMetadataFromExpoModules(null, null, { app: "customer", requireComplete: true }),
    /Expo native modules/
  );
  assert.throws(
    () => mobileNativeRuntimeMetadataFromExpoModules(
      { nativeApplicationVersion: "2.7.1", nativeBuildVersion: null },
      { runtimeVersion: "2.7.1", channel: "production" },
      { app: "customer", requireComplete: true }
    ),
    /Application\.nativeBuildVersion/
  );
});

test("version policy controller keeps cached allow for fetch failures under 12 hours", async () => {
  let mode = "allow";
  const client = {
    async GET() {
      if (mode === "throw") {
        throw new Error("version policy unavailable");
      }
      if (mode === "empty") {
        return {};
      }
      return { data: { decision: "allow" } };
    }
  };
  const controller = new ZapnaMobileVersionPolicyController(client, metadata, { platform: "ios" });

  const allowed = await controller.refresh("cold_start", 1_000);
  assert.equal(allowed.protectedCallsAllowed, true);

  mode = "throw";
  const cached = await controller.refresh("foreground_resume", 1_000 + VERSION_POLICY_FOREGROUND_REFRESH_AFTER_MS);
  assert.equal(cached.protectedCallsAllowed, true);
  assert.equal(cached.decision, "allow");

  mode = "empty";
  const closed = await controller.refresh("protected_deep_link", 1_000 + VERSION_POLICY_FOREGROUND_REFRESH_AFTER_MS + 1);
  assert.equal(closed.protectedCallsAllowed, false);
  assert.equal(closed.decision, null);
});

test("protected call decisions fail closed for blocking policy states", () => {
  assert.equal(protectedApiCallsAllowedByPolicy("allow"), true);
  assert.equal(protectedApiCallsAllowedByPolicy("soft_upgrade"), true);
  assert.equal(protectedApiCallsAllowedByPolicy("deadline_upgrade"), true);
  assert.equal(protectedApiCallsAllowedByPolicy("force_upgrade"), false);
  assert.equal(protectedApiCallsAllowedByPolicy("runtime_blocked"), false);
  assert.equal(protectedApiCallsAllowedByPolicy("unsupported_api_client"), false);
  assert.equal(protectedApiCallsAllowedByPolicy("kill_switch_blocked"), false);
});

test("generated client blocks protected requests through latest version policy state", async () => {
  let networkCalled = false;
  let observedMetadata = null;
  const client = createZapnaApiClient({
    baseUrl: "https://api.zapna.invalid",
    fetch: async () => {
      networkCalled = true;
      return new Response("{}", { status: 200 });
    },
    mobileHeaders: mobileHeadersFromMetadata(metadata, { platform: "android" }),
    versionPolicyState: () => ({
      decision: "force_upgrade",
      lastFetchedAtMs: 10_000,
      lastTrigger: "cold_start",
      protectedCallsAllowed: false
    }),
    onMetadata: metadata => {
      observedMetadata = metadata;
    }
  });

  const result = await client.GET(["", "v1", "_meta", "routes"].join("/"));

  assert.equal(networkCalled, false);
  assert.equal(result.response.status, 426);
  assert.equal(result.response.headers.get("X-Zapna-Compatibility-Decision"), "force_upgrade");
  assert.equal(observedMetadata.block_kind, "force_upgrade");
});

test("generated client reads the bearer token for every request", async () => {
  const authorizations = [];
  let token = "first-session";
  const client = createZapnaApiClient({
    baseUrl: "https://api.zapna.invalid",
    headers: { Authorization: "Bearer stale-session" },
    authToken: async () => token,
    fetch: async request => {
      authorizations.push(request.headers.get("Authorization"));
      return new Response("{}", { status: 200 });
    }
  });

  await client.GET(["", "v1", "_meta", "routes"].join("/"));
  token = "refreshed-session";
  await client.GET(["", "v1", "_meta", "routes"].join("/"));

  assert.deepEqual(authorizations, ["Bearer first-session", "Bearer refreshed-session"]);
});

test("generated catalog client serializes repeated product exclusions", async () => {
  let observedUrl = "";
  const client = createZapnaApiClient({
    baseUrl: "https://api.zapna.invalid",
    fetch: async request => {
      observedUrl = request.url;
      return new Response(JSON.stringify({
        data: {
          products: [],
          total: 0,
          browse: [],
          facets: { brands: [], priceCaps: [], priceDropCount: 0 },
          page: { has_more: false, next_cursor: null }
        }
      }), {
        status: 200,
        headers: { "Content-Type": "application/json" }
      });
    }
  });

  await client.GET("/v1/catalog/products", {
    params: {
      header: {
        "X-Zapna-Store-ID": "store-1",
        "X-Zapna-Outlet-ID": "outlet-1"
      },
      query: {
        limit: 8,
        sort: "discount",
        in_stock: true,
        price_drop: true,
        exclude_product_id: ["product:one", "product:two"]
      }
    }
  });

  const url = new URL(observedUrl);
  assert.deepEqual(url.searchParams.getAll("exclude_product_id"), ["product:one", "product:two"]);
  assert.equal(url.searchParams.get("limit"), "8");
  assert.equal(url.searchParams.get("in_stock"), "true");
  assert.equal(url.searchParams.get("price_drop"), "true");
});

test("generated client strips stale bearer state when the current session is absent", async () => {
  let authorization = "not-observed";
  const client = createZapnaApiClient({
    baseUrl: "https://api.zapna.invalid",
    headers: { Authorization: "Bearer stale-session" },
    authToken: async () => null,
    fetch: async request => {
      authorization = request.headers.get("Authorization");
      return new Response("{}", { status: 200 });
    }
  });

  await client.GET(["", "v1", "_meta", "routes"].join("/"));
  assert.equal(authorization, null);
});

test("generated client reads the device binding proof for every protected request", async () => {
  const proofs = [];
  let proof = "v1:device:first-secret";
  const client = createZapnaApiClient({
    baseUrl: "https://api.zapna.invalid",
    headers: { "X-Device-Binding-Proof": "stale-proof" },
    deviceBindingProof: async () => proof,
    fetch: async request => {
      proofs.push(request.headers.get("X-Device-Binding-Proof"));
      return new Response("{}", { status: 200 });
    }
  });

  await client.GET(["", "v1", "_meta", "routes"].join("/"));
  proof = "v1:device:rotated-secret";
  await client.GET(["", "v1", "_meta", "routes"].join("/"));

  assert.deepEqual(proofs, [
    "v1:device:first-secret",
    "v1:device:rotated-secret"
  ]);
});

test("generated client propagates request cancellation", async () => {
  const controller = new AbortController();
  let observedSignal;
  const client = createZapnaApiClient({
    baseUrl: "https://api.zapna.invalid",
    fetch: request => new Promise((resolve, reject) => {
      observedSignal = request.signal;
      if (request.signal.aborted) {
        reject(request.signal.reason);
        return;
      }
      request.signal.addEventListener("abort", () => reject(request.signal.reason), { once: true });
    })
  });

  const pending = client.GET(["", "v1", "_meta", "routes"].join("/"), { signal: controller.signal });
  controller.abort(new Error("cancelled"));
  await assert.rejects(pending, /cancelled/);
  assert.equal(observedSignal.aborted, true);
  assert.match(String(observedSignal.reason), /cancelled/);
});

test("generated client cancels while asynchronous session lookup is pending", async () => {
  const controller = new AbortController();
  let resolveToken;
  let fetchCalled = false;
  const client = createZapnaApiClient({
    baseUrl: "https://api.zapna.invalid",
    authToken: () => new Promise(resolve => {
      resolveToken = resolve;
    }),
    fetch: async () => {
      fetchCalled = true;
      return new Response("{}", { status: 200 });
    }
  });

  const pending = client.GET(["", "v1", "_meta", "routes"].join("/"), { signal: controller.signal });
  controller.abort(new Error("cancelled during session lookup"));
  await assert.rejects(pending, /cancelled during session lookup/);
  assert.equal(fetchCalled, false);
  resolveToken?.("late-session");
});

test("logout always purges the local session", async () => {
  let purged = false;
  const client = {
    async POST() {
      throw new Error("network unavailable");
    }
  };

  await assert.rejects(
    logoutZapnaSession(client, "logout-intent-1", async () => {
      purged = true;
    }),
    /network unavailable/
  );
  assert.equal(purged, true);
});
