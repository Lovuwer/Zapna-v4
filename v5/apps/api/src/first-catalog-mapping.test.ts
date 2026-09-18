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
  actorId: "owner-1",
  storeId: "store-1",
  outletId: "outlet-1",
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

const CSV = [
  "ITEMCODE,BARCODE,ITEMNAME,MRP,SELLINGPRICE,STOCK",
  "100482,8901234567890,Coca-Cola 750ml,45.00,42.00,17",
  "100483,8901234567891,Pepsi 1L,80.00,72.00,32",
  "100484,8901234567892,Milk 1L,60.00,42.00,-2",
  "100485,8901234567893,Broken source row",
].join("\n");

test("first catalog mapping uses the durable Import Snapshot and requires confirmation before Source SKU materialization", async () => {
  const provider = stubGemini();
  const importModule = createMemoryImportModule();
  const app = buildApp({
    importModule,
    pilotAuthorityProvider: async () => AUTHORITY,
  });

  try {
    const snapshot = await uploadAndSelect(app, AUTHORITY, "issue-95-first-catalog");
    assert.deepEqual(snapshot.selection.counts, {
      detected: 4,
      parseValid: 3,
      parserError: 1,
    });

    const initialMappingState = await app.inject({
      method: "GET",
      url: `/api/v1/stores/store-1/outlets/outlet-1/operator/import-snapshot-mapping?importSnapshotId=${encodeURIComponent(snapshot.snapshotId)}&importSnapshotVersion=${snapshot.version}`,
    });
    assert.equal(initialMappingState.statusCode, 200, initialMappingState.body);
    assert.equal(initialMappingState.json().mappingProposal, null);
    assert.equal(initialMappingState.json().mappingProfile, null);
    assert.deepEqual(initialMappingState.json().sourceProductIdentityRecommendation, {
      sourceHeader: "ITEMCODE",
      recommendation: "Recommended: Item Code",
      explanation: "Use this stable store identifier to recognize the same sellable product across exports. You can change it before AI review.",
      example: "Example from this export: 100482",
    });
    assert.equal(provider.callCount, 0);

    const undisclosed = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      payload: {
        aiSampleDisclosureAcknowledged: false,
        importSnapshotId: snapshot.snapshotId,
        importSnapshotVersion: snapshot.version,
        sourceProductIdentity: "ITEMCODE",
      },
    });
    assert.equal(undisclosed.statusCode, 400, undisclosed.body);
    assert.equal(undisclosed.json().code, "mapping.ai_disclosure_required");
    assert.equal(provider.callCount, 0);

    const proposalResponse = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      payload: {
        aiSampleDisclosureAcknowledged: true,
        importSnapshotId: snapshot.snapshotId,
        importSnapshotVersion: snapshot.version,
        sourceProductIdentity: "ITEMCODE",
      },
    });
    assert.equal(proposalResponse.statusCode, 201, proposalResponse.body);
    const proposal = proposalResponse.json();
    assert.equal(proposal.sourceProductIdentity.sourceHeader, "ITEMCODE");

    assert.ok(provider.providerInput);
    assert.deepEqual(provider.providerInput.headers, snapshot.selection.headers);
    assert.equal((provider.providerInput.representativeRows as unknown[]).length, 3);
    assert.equal(JSON.stringify(provider.providerInput).includes("Broken source row"), false);
    assert.equal(JSON.stringify(provider.providerInput).includes(CSV), false);
    assert.equal(JSON.stringify(provider.providerInput).includes("store-1"), false);
    assert.equal(JSON.stringify(provider.providerInput).includes("outlet-1"), false);

    const proposedState = await app.inject({
      method: "GET",
      url: `/api/v1/stores/store-1/outlets/outlet-1/operator/import-snapshot-mapping?importSnapshotId=${encodeURIComponent(snapshot.snapshotId)}&importSnapshotVersion=${snapshot.version}`,
    });
    assert.equal(proposedState.statusCode, 200, proposedState.body);
    assert.equal(proposedState.json().mappingProposal.proposalId, proposal.proposalId);
    assert.equal(proposedState.json().mappingProfile, null);

    const beforeConfirmation = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews",
      payload: {
        mappingProfileId: "not-confirmed",
        importSnapshotId: snapshot.snapshotId,
        importSnapshotVersion: snapshot.version,
        pageSize: 100,
      },
    });
    assert.equal(beforeConfirmation.statusCode, 404, beforeConfirmation.body);

    const profile = await confirmProfile(app, proposal.proposalId);
    assert.deepEqual(profile.importSnapshot, {
      snapshotId: snapshot.snapshotId,
      version: snapshot.version,
      sourceShapeHash: snapshot.selection.sourceShapeHash,
    });

    const confirmedState = await app.inject({
      method: "GET",
      url: `/api/v1/stores/store-1/outlets/outlet-1/operator/import-snapshot-mapping?importSnapshotId=${encodeURIComponent(snapshot.snapshotId)}&importSnapshotVersion=${snapshot.version}`,
    });
    assert.equal(confirmedState.statusCode, 200, confirmedState.body);
    assert.equal(confirmedState.json().mappingProposal.proposalId, proposal.proposalId);
    assert.deepEqual(confirmedState.json().mappingProfile, profile);

    const materialized = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews",
      payload: {
        mappingProfileId: profile.mappingProfileId,
        importSnapshotId: snapshot.snapshotId,
        importSnapshotVersion: snapshot.version,
        pageSize: 100,
      },
    });
    assert.equal(materialized.statusCode, 200, materialized.body);
    const body = materialized.json();
    assert.equal(body.importSnapshotId, snapshot.snapshotId);
    assert.equal(body.importSnapshotVersion, snapshot.version);
    assert.deepEqual(body.reconciliation, {
      detected: 4,
      parseValid: 3,
      parserError: 1,
      materialized: 4,
      ready: 3,
      errors: 1,
    });
    assert.equal(body.rows.length, 4);
    assert.equal(body.rows[0].status, "ready");
    assert.equal(body.rows[2].status, "ready");
    assert.equal(body.rows[2].normalized.stockQuantity, -2);
    assert.equal(body.rows[2].normalized.onlineStockQuantity, 0);
    assert.match(JSON.stringify(body.rows[2].warnings), /online availability is set to zero/i);
    assert.equal(body.rows[3].status, "error");
    assert.match(JSON.stringify(body.rows[3].errors), /source row|column/i);
    assert.deepEqual(body.rows[0].sourceFacts, {
      sourceProductIdentity: "100482",
      itemCode: "100482",
      barcode: "8901234567890",
      rawName: "Coca-Cola 750ml",
      mrp: "45.00",
      sellingPrice: "42.00",
      stock: "17",
    });
  } finally {
    provider.restore();
    await app.close();
  }
});

test("pre-provider Source Product Identity recommendation prefers Item Code over an earlier Barcode column", async () => {
  const provider = stubGemini();
  const app = buildApp({
    importModule: createMemoryImportModule(),
    pilotAuthorityProvider: async () => AUTHORITY,
  });
  try {
    const barcodeFirstCsv = [
      "BARCODE,ITEMCODE,ITEMNAME,MRP,SELLINGPRICE,STOCK",
      "8901234567890,100482,Coca-Cola 750ml,45.00,42.00,17",
      "8901234567891,100483,Pepsi 1L,80.00,72.00,32",
    ].join("\n");
    const snapshot = await uploadAndSelect(
      app,
      AUTHORITY,
      "issue-95-item-code-priority",
      barcodeFirstCsv,
    );
    const state = await app.inject({
      method: "GET",
      url: `/api/v1/stores/store-1/outlets/outlet-1/operator/import-snapshot-mapping?importSnapshotId=${encodeURIComponent(snapshot.snapshotId)}&importSnapshotVersion=${snapshot.version}`,
    });
    assert.equal(state.statusCode, 200, state.body);
    assert.deepEqual(state.json().sourceProductIdentityRecommendation, {
      sourceHeader: "ITEMCODE",
      recommendation: "Recommended: Item Code",
      explanation: "Use this stable store identifier to recognize the same sellable product across exports. You can change it before AI review.",
      example: "Example from this export: 100482",
    });
    assert.equal(provider.callCount, 0);
  } finally {
    provider.restore();
    await app.close();
  }
});

test("first catalog mapping uses only server-owned pilot scope and strict configured Operator CORS", async () => {
  const provider = stubGemini();
  const app = buildApp({
    importModule: createMemoryImportModule(),
    pilotAuthorityProvider: async () => AUTHORITY,
    operatorWebOrigin: "https://operator.example.test",
  });

  try {
    const snapshot = await uploadAndSelect(app, AUTHORITY, "issue-95-cors-scope");

    const preflight = await app.inject({
      method: "OPTIONS",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      headers: {
        origin: "https://operator.example.test",
        "access-control-request-method": "POST",
        "access-control-request-headers": "content-type",
      },
    });
    assert.equal(preflight.statusCode, 204, preflight.body);
    assert.equal(preflight.headers["access-control-allow-origin"], "https://operator.example.test");
    assert.match(String(preflight.headers["access-control-allow-methods"]), /POST/);

    const wrongOrigin = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      headers: { origin: "https://evil.example.test" },
      payload: mappingRequest(snapshot),
    });
    assert.equal(wrongOrigin.statusCode, 403, wrongOrigin.body);
    assert.equal(wrongOrigin.json().code, "mapping.operator_origin_not_allowed");
    assert.equal(provider.callCount, 0);

    const browserScope = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      headers: {
        origin: "https://operator.example.test",
        "x-zapna-store-id": "store-1",
      },
      payload: mappingRequest(snapshot),
    });
    assert.equal(browserScope.statusCode, 400, browserScope.body);
    assert.equal(browserScope.json().code, "pilot_authority.browser_scope_not_allowed");
    assert.equal(provider.callCount, 0);

    const wrongScope = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-other/outlets/outlet-1/operator/mapping-profile-proposals",
      headers: { origin: "https://operator.example.test" },
      payload: mappingRequest(snapshot),
    });
    assert.equal(wrongScope.statusCode, 403, wrongScope.body);
    assert.equal(wrongScope.json().code, "auth.scope_forbidden");
    assert.equal(provider.callCount, 0);

    const allowed = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      headers: { origin: "https://operator.example.test" },
      payload: mappingRequest(snapshot),
    });
    assert.equal(allowed.statusCode, 201, allowed.body);
    assert.equal(allowed.headers["access-control-allow-origin"], "https://operator.example.test");
    assert.equal(provider.callCount, 1);
  } finally {
    provider.restore();
    await app.close();
  }
});

test("snapshot-bound mapping rejects stale revisions and cross-snapshot Source SKU materialization", async () => {
  const provider = stubGemini();
  const app = buildApp({
    importModule: createMemoryImportModule(),
    pilotAuthorityProvider: async () => AUTHORITY,
  });

  try {
    const first = await uploadAndSelect(app, AUTHORITY, "issue-95-binding-first");
    const proposalResponse = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      payload: mappingRequest(first),
    });
    assert.equal(proposalResponse.statusCode, 201, proposalResponse.body);
    const profile = await confirmProfile(app, proposalResponse.json().proposalId);

    const staleProposal = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      payload: {
        ...mappingRequest(first),
        importSnapshotVersion: first.version + 1,
      },
    });
    assert.equal(staleProposal.statusCode, 409, staleProposal.body);
    assert.equal(staleProposal.json().code, "import_snapshot.version_conflict");

    const second = await uploadAndSelect(app, AUTHORITY, "issue-95-binding-second");
    const mismatched = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews",
      payload: {
        mappingProfileId: profile.mappingProfileId,
        importSnapshotId: second.snapshotId,
        importSnapshotVersion: second.version,
        pageSize: 100,
      },
    });
    assert.equal(mismatched.statusCode, 409, mismatched.body);
    assert.equal(mismatched.json().code, "mapping.profile_snapshot_mismatch");
  } finally {
    provider.restore();
    await app.close();
  }
});

test("Postgres first Mapping Profile and Source SKUs survive API-process recreation", {
  skip: TEST_DATABASE_URL ? false : "ZAPNA_V5_TEST_DATABASE_URL is required",
}, async () => {
  const databaseUrl = TEST_DATABASE_URL!;
  const scope = randomUUID();
  const authority: PilotAuthority = {
    ...AUTHORITY,
    actorId: `owner:${scope}`,
    storeId: `store:${scope}`,
    outletId: `outlet:${scope}`,
  };
  const provider = stubGemini();
  let firstApp = buildApp({
    importModule: createPostgresImportModule(databaseUrl),
    catalogState: createPostgresCatalogState(databaseUrl),
    pilotAuthorityProvider: async () => authority,
  });

  let snapshot: any;
  let profile: any;
  try {
    snapshot = await uploadAndSelect(firstApp, authority, `issue-95-postgres-${scope}`);
    const proposalResponse = await firstApp.inject({
      method: "POST",
      url: `/api/v1/stores/${encodeURIComponent(authority.storeId)}/outlets/${encodeURIComponent(authority.outletId)}/operator/mapping-profile-proposals`,
      payload: mappingRequest(snapshot),
    });
    assert.equal(proposalResponse.statusCode, 201, proposalResponse.body);
    profile = await confirmProfile(firstApp, proposalResponse.json().proposalId, authority);
  } finally {
    await firstApp.close();
  }

  const providerCallsBeforeRecreation = provider.callCount;
  const secondApp = buildApp({
    importModule: createPostgresImportModule(databaseUrl),
    catalogState: createPostgresCatalogState(databaseUrl),
    pilotAuthorityProvider: async () => authority,
  });
  try {
    const state = await secondApp.inject({
      method: "GET",
      url: `/api/v1/stores/${encodeURIComponent(authority.storeId)}/outlets/${encodeURIComponent(authority.outletId)}/operator/import-snapshot-mapping?importSnapshotId=${encodeURIComponent(snapshot.snapshotId)}&importSnapshotVersion=${snapshot.version}`,
    });
    assert.equal(state.statusCode, 200, state.body);
    assert.deepEqual(state.json().mappingProfile, profile);
    assert.equal(provider.callCount, providerCallsBeforeRecreation);

    const materialized = await secondApp.inject({
      method: "POST",
      url: `/api/v1/stores/${encodeURIComponent(authority.storeId)}/outlets/${encodeURIComponent(authority.outletId)}/operator/source-sku-previews`,
      payload: {
        mappingProfileId: profile.mappingProfileId,
        importSnapshotId: snapshot.snapshotId,
        importSnapshotVersion: snapshot.version,
        pageSize: 100,
      },
    });
    assert.equal(materialized.statusCode, 200, materialized.body);
    assert.deepEqual(materialized.json().reconciliation, {
      detected: 4,
      parseValid: 3,
      parserError: 1,
      materialized: 4,
      ready: 3,
      errors: 1,
    });
    assert.equal(provider.callCount, providerCallsBeforeRecreation);
  } finally {
    provider.restore();
    await secondApp.close();
  }
});

function mappingRequest(snapshot: any) {
  return {
    aiSampleDisclosureAcknowledged: true,
    importSnapshotId: snapshot.snapshotId,
    importSnapshotVersion: snapshot.version,
    sourceProductIdentity: "ITEMCODE",
  };
}

async function uploadAndSelect(
  app: ReturnType<typeof buildApp>,
  authority: PilotAuthority,
  idempotencyKey: string,
  csv = CSV,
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
  const uploadedSnapshot = upload.json();
  assert.deepEqual(uploadedSnapshot.scope, {
    storeId: authority.storeId,
    outletId: authority.outletId,
  });

  const selected = await app.inject({
    method: "PUT",
    url: `/api/v1/operator/import-snapshots/${uploadedSnapshot.snapshotId}/table-selection`,
    payload: {
      expectedVersion: uploadedSnapshot.version,
      sheetName: "CSV",
      headerRowNumber: 1,
    },
  });
  assert.equal(selected.statusCode, 200, selected.body);
  const snapshot = selected.json();
  assert.equal(snapshot.state, "ready_for_mapping");
  return snapshot;
}

async function confirmProfile(
  app: ReturnType<typeof buildApp>,
  proposalId: string,
  authority: PilotAuthority = AUTHORITY,
) {
  const response = await app.inject({
    method: "POST",
    url: `/api/v1/stores/${encodeURIComponent(authority.storeId)}/outlets/${encodeURIComponent(authority.outletId)}/operator/mapping-profiles`,
    payload: {
      proposalId,
      humanConfirmed: true,
      mappings: [
        { sourceHeader: "ITEMCODE", targetField: "item_code" },
        { sourceHeader: "BARCODE", targetField: "barcode" },
        { sourceHeader: "ITEMNAME", targetField: "display_name" },
        { sourceHeader: "MRP", targetField: "mrp_paise" },
        { sourceHeader: "SELLINGPRICE", targetField: "selling_price_paise" },
        { sourceHeader: "STOCK", targetField: "stock_quantity" },
      ],
    },
  });
  assert.equal(response.statusCode, 201, response.body);
  return response.json();
}

function stubGemini(): {
  providerInput: Record<string, unknown> | null;
  callCount: number;
  restore(): void;
} {
  const originalFetch = globalThis.fetch;
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  const state = {
    providerInput: null as Record<string, unknown> | null,
    callCount: 0,
    restore() {
      globalThis.fetch = originalFetch;
      if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
      else process.env.GEMINI_API_KEY = originalApiKey;
      if (originalModel === undefined) delete process.env.GEMINI_MODEL;
      else process.env.GEMINI_MODEL = originalModel;
    },
  };
  globalThis.fetch = async (_input, init) => {
    state.callCount += 1;
    const body = JSON.parse(String(init?.body)) as Record<string, unknown>;
    const contents = body.contents as Array<{ parts: Array<{ text: string }> }>;
    state.providerInput = JSON.parse(contents[0]!.parts[0]!.text) as Record<string, unknown>;
    const headers = state.providerInput.headers as string[];
    const targets: Record<string, string> = {
      ITEMCODE: "item_code",
      BARCODE: "barcode",
      ITEMNAME: "display_name",
      MRP: "mrp_paise",
      SELLINGPRICE: "selling_price_paise",
      STOCK: "stock_quantity",
    };
    return new Response(JSON.stringify({
      candidates: [{
        content: {
          parts: [{
            text: JSON.stringify({
              mappings: headers.map((sourceHeader) => ({
                sourceHeader,
                targetField: targets[sourceHeader] ?? null,
                confidence: 0.99,
                explanation: "The source column matches this commerce fact.",
              })),
              uncertainties: [],
            }),
          }],
        },
      }],
    }), { status: 200, headers: { "content-type": "application/json" } });
  };
  return state;
}
