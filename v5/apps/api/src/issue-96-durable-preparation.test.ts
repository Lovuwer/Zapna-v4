import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import test from "node:test";
import {
  buildApp,
  createMemoryImportModule,
  createPostgresCatalogState,
  createPostgresImportModule,
  type PilotAuthority,
} from "./app.js";

const TEST_DATABASE_URL = process.env.ZAPNA_V5_TEST_DATABASE_URL;
const AUTHORITY: PilotAuthority = {
  actorId: "owner-issue-96",
  storeId: "store-issue-96",
  outletId: "outlet-issue-96",
  capabilities: [
    "catalog.import.run.create",
    "catalog.import.run.read",
    "catalog.import.validate",
    "mapping.run.create",
    "mapping.suggestion.review",
    "mapping.profile.create",
    "mapping.profile.read",
  ],
};

test("V5 Import Snapshot preparation handles 6,000 Source SKUs in bounded ~100-product batches with concurrency <= 3", async () => {
  const provider = installProvider();
  const app = buildApp({
    importModule: createMemoryImportModule(),
    pilotAuthorityProvider: async () => AUTHORITY,
  });
  try {
    const { snapshot, profile } = await uploadSelectAndConfirm(
      app,
      AUTHORITY,
      csvProducts(6_000),
      "issue-96-6000",
    );
    const result = await prepareUntilDone(app, AUTHORITY, snapshot, profile.mappingProfileId);
    assert.ok(result.statusCode === 200 || result.statusCode === 201, result.body);
    const body = result.json();
    assert.deepEqual(body.progress, {
      stage: "ready_for_review",
      totalProducts: 6_000,
      completedProducts: 6_000,
      failedProducts: 0,
      totalBatches: 60,
      completedBatches: 60,
      failedBatches: 0,
      retriedBatches: 0,
      remainingBatches: 0,
    });
    assert.equal(provider.batchSizes.length, 60);
    assert.ok(provider.batchSizes.every((size) => size > 0 && size <= 100));
    assert.equal(Math.max(...provider.batchSizes), 100);
    assert.ok(provider.maxConcurrent <= 3, `provider concurrency was ${provider.maxConcurrent}`);
  } finally {
    provider.restore();
    await app.close();
  }
});

test("a failed V5 Source SKU provider batch stays durable and retries without corrupting completed work", async () => {
  const provider = installProvider({ failFirstEnrichment: true });
  const app = buildApp({
    importModule: createMemoryImportModule(),
    pilotAuthorityProvider: async () => AUTHORITY,
  });
  try {
    const { snapshot, profile } = await uploadSelectAndConfirm(
      app,
      AUTHORITY,
      csvProducts(101),
      "issue-96-retry",
    );
    const first = await app.inject({
      method: "POST",
      url: scopePath(AUTHORITY) + "/catalog-enrichment-proposals",
      payload: snapshotPreparationPayload(snapshot, profile.mappingProfileId),
    });
    assert.equal(first.statusCode, 502, first.body);
    assert.equal(first.json().progress.failedBatches, 1);
    assert.equal(first.json().progress.retriedBatches, 0);
    assert.ok(first.json().progress.completedBatches >= 1);

    const completedRefsBeforeRetry = new Map(
      [...provider.productRefCalls.entries()].filter(([ref]) => !provider.failedProductRefs.has(ref)),
    );
    const result = await prepareUntilDone(app, AUTHORITY, snapshot, profile.mappingProfileId);
    assert.ok(result.statusCode === 200 || result.statusCode === 201, result.body);
    assert.equal(result.json().progress.failedBatches, 0);
    assert.equal(result.json().progress.retriedBatches, 1);
    assert.equal(result.json().progress.remainingBatches, 0);
    for (const [ref, calls] of completedRefsBeforeRetry) {
      assert.equal(provider.productRefCalls.get(ref), calls, `${ref} was rerun after already completing`);
    }
  } finally {
    provider.restore();
    await app.close();
  }
});

test("cross-batch family reconciliation remains whole-import correct on the V5 Source SKU path", async () => {
  const provider = installProvider();
  const rows = Array.from({ length: 101 }, (_, index) => {
    const number = index + 1;
    const name = index === 0
      ? "COLA ORIGINAL 250ML"
      : index === 100
        ? "COLA ORIGINAL 750ML"
        : `SNACK ${String(number).padStart(4, "0")} 100G`;
    return productRow(number, name);
  });
  const app = buildApp({
    importModule: createMemoryImportModule(),
    pilotAuthorityProvider: async () => AUTHORITY,
  });
  try {
    const { snapshot, profile } = await uploadSelectAndConfirm(
      app,
      AUTHORITY,
      csvFromRows(rows),
      "issue-96-cross-batch",
    );
    const result = await prepareUntilDone(app, AUTHORITY, snapshot, profile.mappingProfileId);
    assert.ok(result.statusCode === 200 || result.statusCode === 201, result.body);
    const merged = result.json().families.examples.find((family: any) =>
      family.members.some((member: any) => member.sourceProductIdentity === "SKU-1") &&
      family.members.some((member: any) => member.sourceProductIdentity === "SKU-101")
    );
    assert.ok(merged, "expected opposite sides of the batch boundary to reconcile into one Product family");
    assert.equal(merged.members.length, 2);
  } finally {
    provider.restore();
    await app.close();
  }
});

test("#96 preparation and durable restore allow only the configured Operator browser origin", async () => {
  const operatorWebOrigin = "https://operator.example.test";
  const app = buildApp({
    importModule: createMemoryImportModule(),
    pilotAuthorityProvider: async () => AUTHORITY,
    operatorWebOrigin,
  });
  try {
    for (const [method, path] of [
      ["POST", `${scopePath(AUTHORITY)}/catalog-enrichment-proposals`],
      ["GET", `${scopePath(AUTHORITY)}/owner-import-session`],
    ] as const) {
      const preflight = await app.inject({
        method: "OPTIONS",
        url: path,
        headers: {
          origin: operatorWebOrigin,
          "access-control-request-method": method,
          ...(method === "POST" ? { "access-control-request-headers": "content-type" } : {}),
        },
      });
      assert.equal(preflight.statusCode, 204, `${method} ${path}: ${preflight.body}`);
      assert.equal(preflight.headers["access-control-allow-origin"], operatorWebOrigin);
    }

    const denied = await app.inject({
      method: "GET",
      url: `${scopePath(AUTHORITY)}/owner-import-session?importSnapshotId=${randomUUID()}&importSnapshotVersion=1`,
      headers: { origin: "https://evil.example.test" },
    });
    assert.equal(denied.statusCode, 403, denied.body);
    assert.equal(denied.json().code, "mapping.operator_origin_not_allowed");
  } finally {
    await app.close();
  }
});

test("Postgres API-process recreation resumes V5 preparation without rerunning completed batches", {
  skip: TEST_DATABASE_URL ? false : "ZAPNA_V5_TEST_DATABASE_URL is required",
}, async () => {
  const databaseUrl = TEST_DATABASE_URL!;
  const suffix = randomUUID();
  const authority: PilotAuthority = {
    ...AUTHORITY,
    actorId: `owner:${suffix}`,
    storeId: `store:${suffix}`,
    outletId: `outlet:${suffix}`,
  };
  const provider = installProvider({ blockAfterEnrichmentCalls: 3 });
  let firstApp = buildApp({
    importModule: createPostgresImportModule(databaseUrl),
    catalogState: createPostgresCatalogState(databaseUrl),
    pilotAuthorityProvider: async () => authority,
  });
  let snapshot: any;
  let profile: any;
  try {
    ({ snapshot, profile } = await uploadSelectAndConfirm(
      firstApp,
      authority,
      csvProducts(301),
      `issue-96-restart-${suffix}`,
    ));
    const first = await firstApp.inject({
      method: "POST",
      url: scopePath(authority) + "/catalog-enrichment-proposals",
      payload: snapshotPreparationPayload(snapshot, profile.mappingProfileId),
    });
    assert.equal(first.statusCode, 202, first.body);
    assert.equal(first.json().progress.completedBatches, 3);
    assert.equal(first.json().progress.remainingBatches, 1);
  } finally {
    await firstApp.close();
  }

  const completedBeforeRestart = new Map([
    ["p1", provider.productRefCalls.get("p1") ?? 0],
    ["p101", provider.productRefCalls.get("p101") ?? 0],
    ["p201", provider.productRefCalls.get("p201") ?? 0],
  ]);
  provider.releaseBlockedCalls();

  const secondApp = buildApp({
    importModule: createPostgresImportModule(databaseUrl),
    catalogState: createPostgresCatalogState(databaseUrl),
    pilotAuthorityProvider: async () => authority,
  });
  try {
    const restored = await secondApp.inject({
      method: "GET",
      url: `${scopePath(authority)}/owner-import-session?importSnapshotId=${encodeURIComponent(snapshot.snapshotId)}&importSnapshotVersion=${snapshot.version}`,
    });
    assert.equal(restored.statusCode, 200, restored.body);
    assert.equal(restored.json().enrichmentProgress.completedBatches, 3);
    assert.equal(restored.json().enrichmentProgress.remainingBatches, 1);

    const result = await prepareUntilDone(secondApp, authority, snapshot, profile.mappingProfileId);
    assert.ok(result.statusCode === 200 || result.statusCode === 201, result.body);
    assert.equal(result.json().progress.completedBatches, 4);
    assert.equal(result.json().progress.remainingBatches, 0);
    for (const [ref, calls] of completedBeforeRestart) {
      assert.equal(provider.productRefCalls.get(ref), calls, `${ref} reran after API-process recreation`);
    }
  } finally {
    provider.restore();
    await secondApp.close();
  }
});

async function uploadSelectAndConfirm(
  app: ReturnType<typeof buildApp>,
  authority: PilotAuthority,
  csv: string,
  idempotencyKey: string,
) {
  const upload = await app.inject({
    method: "POST",
    url: "/api/v1/operator/import-snapshots",
    headers: {
      "content-type": "text/csv",
      "x-zapna-file-name": "stock.csv",
      "idempotency-key": idempotencyKey,
    },
    payload: csv,
  });
  assert.equal(upload.statusCode, 201, upload.body);
  const uploaded = upload.json();
  const selected = await app.inject({
    method: "PUT",
    url: `/api/v1/operator/import-snapshots/${encodeURIComponent(uploaded.snapshotId)}/table-selection`,
    payload: {
      expectedVersion: uploaded.version,
      sheetName: "CSV",
      headerRowNumber: 1,
    },
  });
  assert.equal(selected.statusCode, 200, selected.body);
  const snapshot = selected.json();

  const proposal = await app.inject({
    method: "POST",
    url: scopePath(authority) + "/mapping-profile-proposals",
    payload: {
      aiSampleDisclosureAcknowledged: true,
      importSnapshotId: snapshot.snapshotId,
      importSnapshotVersion: snapshot.version,
      sourceProductIdentity: "ITEMCODE",
    },
  });
  assert.equal(proposal.statusCode, 201, proposal.body);

  const profileResponse = await app.inject({
    method: "POST",
    url: scopePath(authority) + "/mapping-profiles",
    payload: {
      proposalId: proposal.json().proposalId,
      humanConfirmed: true,
      mappings: [
        { sourceHeader: "ITEMCODE", targetField: "item_code" },
        { sourceHeader: "ITEMNAME", targetField: "display_name" },
        { sourceHeader: "CATEGORY", targetField: "category" },
        { sourceHeader: "MRP", targetField: "mrp_paise" },
        { sourceHeader: "SELLINGPRICE", targetField: "selling_price_paise" },
        { sourceHeader: "STOCK", targetField: "stock_quantity" },
      ],
    },
  });
  assert.equal(profileResponse.statusCode, 201, profileResponse.body);
  return { snapshot, profile: profileResponse.json() };
}

async function prepareUntilDone(
  app: ReturnType<typeof buildApp>,
  authority: PilotAuthority,
  snapshot: any,
  mappingProfileId: string,
) {
  for (let attempt = 0; attempt < 500; attempt += 1) {
    const response = await app.inject({
      method: "POST",
      url: scopePath(authority) + "/catalog-enrichment-proposals",
      payload: snapshotPreparationPayload(snapshot, mappingProfileId),
    });
    if (response.statusCode !== 202) return response;
    await new Promise((resolve) => setTimeout(resolve, 1));
  }
  throw new Error("catalog preparation did not complete within the bounded test loop");
}

function snapshotPreparationPayload(snapshot: any, mappingProfileId: string) {
  return {
    mappingProfileId,
    importSnapshotId: snapshot.snapshotId,
    importSnapshotVersion: snapshot.version,
  };
}

function scopePath(authority: PilotAuthority): string {
  return `/api/v1/stores/${encodeURIComponent(authority.storeId)}/outlets/${encodeURIComponent(authority.outletId)}/operator`;
}

function csvProducts(count: number): string {
  return csvFromRows(Array.from({ length: count }, (_, index) =>
    productRow(index + 1, `PRODUCT ${String(index + 1).padStart(5, "0")} 100G`)));
}

function csvFromRows(rows: readonly string[]): string {
  return ["ITEMCODE,ITEMNAME,CATEGORY,MRP,SELLINGPRICE,STOCK", ...rows].join("\n");
}

function productRow(index: number, name: string): string {
  return `SKU-${index},${name},SNACK,100.00,95.00,${index % 31}`;
}

function installProvider(options: Readonly<{
  failFirstEnrichment?: boolean;
  blockAfterEnrichmentCalls?: number;
}> = {}) {
  const originalFetch = globalThis.fetch;
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "issue-96-test-key";
  process.env.GEMINI_MODEL = "gemini-test";

  let active = 0;
  let maxConcurrent = 0;
  let enrichmentCallCount = 0;
  let failed = false;
  let releaseBlocked = false;
  const batchSizes: number[] = [];
  const productRefCalls = new Map<string, number>();
  const failedProductRefs = new Set<string>();

  const state = {
    batchSizes,
    productRefCalls,
    failedProductRefs,
    get maxConcurrent() { return maxConcurrent; },
    releaseBlockedCalls() { releaseBlocked = true; },
    restore() {
      globalThis.fetch = originalFetch;
      if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
      else process.env.GEMINI_API_KEY = originalApiKey;
      if (originalModel === undefined) delete process.env.GEMINI_MODEL;
      else process.env.GEMINI_MODEL = originalModel;
    },
  };

  globalThis.fetch = async (_url, init) => {
    const request = JSON.parse(String(init?.body ?? "{}")) as {
      contents?: readonly { parts?: readonly { text?: string }[] }[];
    };
    const input = JSON.parse(request.contents?.[0]?.parts?.[0]?.text ?? "{}") as Record<string, any>;
    if (Array.isArray(input.headers)) {
      const targets: Record<string, string> = {
        ITEMCODE: "item_code",
        ITEMNAME: "display_name",
        CATEGORY: "category",
        MRP: "mrp_paise",
        SELLINGPRICE: "selling_price_paise",
        STOCK: "stock_quantity",
      };
      return geminiResponse({
        mappings: input.headers.map((sourceHeader: string) => ({
          sourceHeader,
          targetField: targets[sourceHeader] ?? null,
          confidence: 0.99,
          explanation: "The source column matches this confirmed commerce fact.",
        })),
        uncertainties: [],
      });
    }

    enrichmentCallCount += 1;
    const thisCall = enrichmentCallCount;
    active += 1;
    maxConcurrent = Math.max(maxConcurrent, active);
    try {
      const products = Array.isArray(input.products) ? input.products as Record<string, any>[] : [];
      batchSizes.push(products.length);
      for (const product of products) {
        const ref = String(product.productRef);
        productRefCalls.set(ref, (productRefCalls.get(ref) ?? 0) + 1);
      }

      if (
        options.blockAfterEnrichmentCalls !== undefined &&
        thisCall > options.blockAfterEnrichmentCalls &&
        !releaseBlocked
      ) {
        await waitForAbort(init?.signal);
      }

      if (options.failFirstEnrichment && !failed) {
        failed = true;
        for (const product of products) failedProductRefs.add(String(product.productRef));
        return geminiResponse({ names: [], sourceCategories: [], individualCategories: [], families: [] });
      }

      const sourceCategories = Array.isArray(input.sourceCategories)
        ? input.sourceCategories as string[]
        : [];
      return geminiResponse({
        names: products.map((product) => ({
          productRef: product.productRef,
          displayName: product.sourceName,
          confidence: 0.99,
        })),
        sourceCategories: sourceCategories.map((sourceCategory) => ({
          sourceCategory,
          categoryId: "chips-namkeens",
          confidence: 0.99,
        })),
        individualCategories: [],
        families: products.map((product) => ({
          displayName: String(product.sourceName).startsWith("COLA ORIGINAL")
            ? "Cola Original"
            : product.sourceName,
          confidence: 0.99,
          members: [{
            productRef: product.productRef,
            variantLabel: product.sourceName,
          }],
        })),
      });
    } finally {
      active -= 1;
    }
  };
  return state;
}

function geminiResponse(payload: Record<string, unknown>): Response {
  return new Response(JSON.stringify({
    candidates: [{ content: { parts: [{ text: JSON.stringify(payload) }] } }],
  }), { status: 200, headers: { "content-type": "application/json" } });
}

function waitForAbort(signal: AbortSignal | null | undefined): Promise<never> {
  return new Promise((_, reject) => {
    if (signal?.aborted) {
      const error = new Error("aborted");
      error.name = "AbortError";
      reject(error);
      return;
    }
    signal?.addEventListener("abort", () => {
      const error = new Error("aborted");
      error.name = "AbortError";
      reject(error);
    }, { once: true });
  });
}
