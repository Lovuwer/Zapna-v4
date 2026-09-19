import assert from "node:assert/strict";
import test from "node:test";
import {
  buildApp,
  createMemoryImportModule,
  type PilotAuthority,
} from "./app.js";

const AUTHORITY: PilotAuthority = {
  actorId: "owner-issue-97",
  storeId: "store-issue-97",
  outletId: "outlet-issue-97",
  capabilities: [
    "catalog.import.run.create",
    "catalog.import.run.read",
    "catalog.import.validate",
    "catalog.import.apply",
    "mapping.run.create",
    "mapping.suggestion.review",
    "mapping.profile.create",
    "mapping.profile.read",
  ],
};

test("V5 Import Snapshot review previews and publishes only Ready products while preserving Excluded source rows", async () => {
  const provider = installProvider();
  const app = buildApp({
    importModule: createMemoryImportModule(),
    pilotAuthorityProvider: async () => AUTHORITY,
  });
  try {
    const uploaded = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "stock.csv",
        "idempotency-key": "issue-97-review-publish",
      },
      payload: [
        "ITEMCODE,ITEMNAME,CATEGORY,MRP,SELLINGPRICE,STOCK",
        "SKU-1,MILK 500ML,DAIRY,30.00,28.00,4",
        "SKU-2,BREAD 400G,BAKERY,45.00,42.00,2",
        "SKU-3,BROKEN SOURCE ROW",
      ].join("\n"),
    });
    assert.equal(uploaded.statusCode, 201, uploaded.body);

    const selected = await app.inject({
      method: "PUT",
      url: `/api/v1/operator/import-snapshots/${encodeURIComponent(uploaded.json().snapshotId)}/table-selection`,
      payload: {
        expectedVersion: uploaded.json().version,
        sheetName: "CSV",
        headerRowNumber: 1,
      },
    });
    assert.equal(selected.statusCode, 200, selected.body);
    const snapshot = selected.json();

    const proposal = await app.inject({
      method: "POST",
      url: scopePath() + "/mapping-profile-proposals",
      payload: {
        aiSampleDisclosureAcknowledged: true,
        importSnapshotId: snapshot.snapshotId,
        importSnapshotVersion: snapshot.version,
        sourceProductIdentity: "ITEMCODE",
      },
    });
    assert.equal(proposal.statusCode, 201, proposal.body);

    const profile = await app.inject({
      method: "POST",
      url: scopePath() + "/mapping-profiles",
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
    assert.equal(profile.statusCode, 201, profile.body);

    const prepared = await app.inject({
      method: "POST",
      url: scopePath() + "/catalog-enrichment-proposals",
      payload: {
        mappingProfileId: profile.json().mappingProfileId,
        importSnapshotId: snapshot.snapshotId,
        importSnapshotVersion: snapshot.version,
      },
    });
    assert.equal(prepared.statusCode, 201, prepared.body);
    assert.deepEqual(prepared.json().products.summary, {
      ready: 2,
      attention: 0,
      excluded: 1,
    });
    assert.equal(prepared.json().products.excludedExamples[0].sourceRowNumber, 4);

    const accepted = await app.inject({
      method: "POST",
      url: `${scopePath()}/catalog-enrichment-proposals/${encodeURIComponent(prepared.json().proposalId)}/accept-ready`,
      payload: {
        acceptReadyNames: true,
        acceptReadyCategories: true,
        acceptReadyFamilies: true,
      },
    });
    assert.equal(accepted.statusCode, 201, accepted.body);
    assert.equal(accepted.json().accepted.publishableProducts, 2);

    const publicationPayload = {
      mappingProfileId: profile.json().mappingProfileId,
      importSnapshotId: snapshot.snapshotId,
      importSnapshotVersion: snapshot.version,
      enrichmentReviewId: accepted.json().enrichmentReviewId,
    };
    const preview = await app.inject({
      method: "POST",
      url: scopePath() + "/catalog-publication-previews",
      payload: publicationPayload,
    });
    assert.equal(preview.statusCode, 200, preview.body);
    assert.equal(preview.json().customerPreview.readyListingCount, 2);
    assert.equal(preview.json().customerPreview.products.length, 2);
    assert.equal(preview.json().summary.validationFailures, 1);
    assert.ok(
      preview.json().rows.some((row: any) =>
        row.sourceRowNumber === 4 &&
        row.kind === "validation_failure" &&
        row.sourceProductIdentity === "SKU-3"
      ),
      "the invalid source row must remain visible in review evidence",
    );

    const published = await app.inject({
      method: "POST",
      url: scopePath() + "/catalog-publications",
      payload: {
        ...publicationPayload,
        previewToken: preview.json().previewToken,
      },
    });
    assert.equal(published.statusCode, 201, published.body);
    assert.deepEqual(published.json().summary, {
      total: 3,
      published: 2,
      unpublished: 1,
    });
    assert.equal(
      published.json().rows.find((row: any) => row.sourceRowNumber === 4)?.status,
      "unpublished",
    );

    const customerCatalog = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: {
        "x-zapna-store-id": AUTHORITY.storeId,
        "x-zapna-outlet-id": AUTHORITY.outletId,
      },
    });
    assert.equal(customerCatalog.statusCode, 200, customerCatalog.body);
    assert.equal(customerCatalog.json().data.products.length, 2);

    const restored = await app.inject({
      method: "GET",
      url: `${scopePath()}/owner-import-session?importSnapshotId=${encodeURIComponent(snapshot.snapshotId)}&importSnapshotVersion=${snapshot.version}`,
    });
    assert.equal(restored.statusCode, 200, restored.body);
    assert.equal(restored.json().currentPublication.importId, preview.json().importId);
    assert.deepEqual(restored.json().enrichmentProposal.products.summary, {
      ready: 2,
      attention: 0,
      excluded: 1,
    });
  } finally {
    provider.restore();
    await app.close();
  }
});

test("production Operator CORS covers the complete #97 review and publication HTTP surface", async () => {
  const operatorWebOrigin = "https://operator.example.test";
  const app = buildApp({
    importModule: createMemoryImportModule(),
    pilotAuthorityProvider: async () => AUTHORITY,
    operatorWebOrigin,
  });
  try {
    const paths = [
      scopePath() + "/catalog-enrichment-proposals/proposal-97/review-attention",
      scopePath() + "/catalog-enrichment-proposals/proposal-97/accept-ready",
      scopePath() + "/catalog-publication-previews",
      scopePath() + "/catalog-publications",
    ];
    for (const path of paths) {
      const preflight = await app.inject({
        method: "OPTIONS",
        url: path,
        headers: {
          origin: operatorWebOrigin,
          "access-control-request-method": "POST",
          "access-control-request-headers": "content-type",
        },
      });
      assert.equal(preflight.statusCode, 204, `OPTIONS ${path}: ${preflight.body}`);
      assert.equal(preflight.headers["access-control-allow-origin"], operatorWebOrigin);
      assert.match(String(preflight.headers["access-control-allow-methods"]), /POST/);

      const wrongOrigin = await app.inject({
        method: "POST",
        url: path,
        headers: {
          origin: "https://wrong.example.test",
          "content-type": "application/json",
        },
        payload: {},
      });
      assert.equal(wrongOrigin.statusCode, 403, `POST ${path}: ${wrongOrigin.body}`);
      assert.equal(wrongOrigin.json().code, "mapping.operator_origin_not_allowed");
    }
  } finally {
    await app.close();
  }
});

function scopePath(): string {
  return `/api/v1/stores/${encodeURIComponent(AUTHORITY.storeId)}/outlets/${encodeURIComponent(AUTHORITY.outletId)}/operator`;
}

function installProvider() {
  const originalFetch = globalThis.fetch;
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "issue-97-test-key";
  process.env.GEMINI_MODEL = "gemini-test";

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
          explanation: "The source column matches this confirmed catalog fact.",
        })),
        uncertainties: [],
      });
    }

    const products = Array.isArray(input.products) ? input.products as Record<string, any>[] : [];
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
        displayName: product.sourceName,
        confidence: 0.99,
        members: [{ productRef: product.productRef, variantLabel: product.sourceName }],
      })),
    });
  };

  return {
    restore() {
      globalThis.fetch = originalFetch;
      if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
      else process.env.GEMINI_API_KEY = originalApiKey;
      if (originalModel === undefined) delete process.env.GEMINI_MODEL;
      else process.env.GEMINI_MODEL = originalModel;
    },
  };
}

function geminiResponse(payload: Record<string, unknown>): Response {
  return new Response(JSON.stringify({
    candidates: [{ content: { parts: [{ text: JSON.stringify(payload) }] } }],
  }), { status: 200, headers: { "content-type": "application/json" } });
}
