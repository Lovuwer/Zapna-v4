import assert from "node:assert/strict";
import test from "node:test";
import { buildApp } from "./app.js";

const buildAuthorizedApp = () => buildApp({
  authorizeMappingProfile: async () => ({ ok: true as const }),
});

test("detected-table mapping draft survives owner-session resume before provider review", async () => {
  const app = buildAuthorizedApp();
  const draft = {
    parseRunId: "parse-draft-1",
    parseRunVersion: 3,
    sheetName: "Stock",
    headerRowNumber: 2,
    headers: ["ITEMCODE", "ITEMNAME", "STOCK"],
    rows: [["100482", "Coca-Cola 750ml", "14"]],
    sourceProductIdentity: "ITEMCODE",
  };
  try {
    const saved = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/owner-import-session/mapping-draft",
      payload: draft,
    });
    assert.equal(saved.statusCode, 201, saved.body);
    assert.deepEqual(saved.json(), {
      sheetName: draft.sheetName,
      headerRowNumber: draft.headerRowNumber,
      headers: draft.headers,
      rows: draft.rows,
      sourceProductIdentity: draft.sourceProductIdentity,
    });

    const resumed = await app.inject({
      method: "GET",
      url: `/api/v1/stores/store-1/outlets/outlet-1/operator/owner-import-session?parseRunId=${draft.parseRunId}&parseRunVersion=${draft.parseRunVersion}`,
    });
    assert.equal(resumed.statusCode, 200, resumed.body);
    assert.deepEqual(resumed.json().mappingDraft, saved.json());
    assert.equal(resumed.json().mappingProposal, null);
    assert.equal(resumed.json().mappingProfile, null);

    const replay = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/owner-import-session/mapping-draft",
      payload: draft,
    });
    assert.equal(replay.statusCode, 200, replay.body);

    const conflict = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/owner-import-session/mapping-draft",
      payload: { ...draft, sourceProductIdentity: "ITEMNAME" },
    });
    assert.equal(conflict.statusCode, 409, conflict.body);
    assert.equal(conflict.json().code, "mapping.parse_coordinates_changed");
  } finally {
    await app.close();
  }
});

test("mapping-profile routes fail closed before provider use when authorization is missing", async () => {
  const originalFetch = globalThis.fetch;
  let providerCallCount = 0;
  globalThis.fetch = async () => {
    providerCallCount += 1;
    return new Response("{}", { status: 200, headers: { "content-type": "application/json" } });
  };
  const app = buildApp();

  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      payload: {
        aiSampleDisclosureAcknowledged: true,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: ["ITMCODE", "ITMDESC"],
        rows: [["100482", "Coca-Cola 750ml"]],
        sourceProductIdentity: "ITMCODE"
      }
    });

    assert.equal(response.statusCode, 401);
    assert.equal(response.json().code, "auth.operator_required");
    assert.equal(providerCallCount, 0);
  } finally {
    globalThis.fetch = originalFetch;
    await app.close();
  }
});

test("mapping review requires AI sample disclosure before provider use", async () => {
  const originalFetch = globalThis.fetch;
  let providerCallCount = 0;
  globalThis.fetch = async () => {
    providerCallCount += 1;
    return new Response("{}", { status: 200, headers: { "content-type": "application/json" } });
  };
  const app = buildAuthorizedApp();

  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      payload: {
        aiSampleDisclosureAcknowledged: false,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: ["ITMCODE", "ITMDESC", "NRPRICE", "BALQTY"],
        rows: [["100482", "Coca-Cola 750ml", "42", "14"]],
        sourceProductIdentity: "ITMCODE"
      }
    });

    assert.equal(response.statusCode, 400);
    assert.equal(response.json().code, "mapping.ai_disclosure_required");
    assert.equal(providerCallCount, 0);
  } finally {
    globalThis.fetch = originalFetch;
    await app.close();
  }
});

test("golden 06 and 41 create a bounded independently-reviewed mapping proposal", async () => {
  const originalFetch = globalThis.fetch;
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  let providerBody: Record<string, unknown> | undefined;

  globalThis.fetch = async (_input, init) => {
    providerBody = JSON.parse(String(init?.body)) as Record<string, unknown>;
    return new Response(JSON.stringify({
      candidates: [{
        content: {
          parts: [{
            text: JSON.stringify({
              mappings: [
                { sourceHeader: "ITMCODE", targetField: "item_code", confidence: 0.99, explanation: "Stable item identifier." },
                { sourceHeader: "ITMDESC", targetField: "display_name", confidence: 0.99, explanation: "Product description." },
                { sourceHeader: "NRPRICE", targetField: "selling_price_paise", confidence: 0.98, explanation: "Retail selling price." },
                { sourceHeader: "MAXPRICE", targetField: "mrp_paise", confidence: 0.98, explanation: "Maximum retail price." },
                { sourceHeader: "BALQTY", targetField: "stock_quantity", confidence: 0.98, explanation: "Closing balance quantity." },
                { sourceHeader: "GRPCODE", targetField: "category", confidence: 0.95, explanation: "Source category code." }
              ],
              uncertainties: []
            })
          }]
        }
      }]
    }), { status: 200, headers: { "content-type": "application/json" } });
  };

  const app = buildAuthorizedApp();
  const rows = [
    ["100482", "Coca-Cola 750ml", "42", "45", "14", "BEVERAGES"],
    ["100483", "Pepsi 1L", "72", "80", "32", "BEVERAGES"],
    ["100484", "Sprite 750ml", "40", "45", "8", "BEVERAGES"],
    ["100485", "Milk 1L", "54", "56", "21", "DAIRY"],
    ["100486", "Bread 400g", "38", "40", "11", "BAKERY"],
    ["100487", "Curd 500g", "35", "36", "17", "DAIRY"],
    ["100488", "Rice 5kg", "410", "450", "6", "GROCERY"]
  ];

  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      payload: {
        aiSampleDisclosureAcknowledged: true,
        sheetName: "Stock",
        headerRowNumber: 5,
        headers: ["ITMCODE", "ITMDESC", "NRPRICE", "MAXPRICE", "BALQTY", "GRPCODE"],
        rows,
        sourceProductIdentity: "ITMCODE"
      }
    });

    assert.equal(response.statusCode, 201);
    const body = response.json();
    assert.equal(typeof body.proposalId, "string");
    assert.equal(body.sourceProductIdentity.sourceHeader, "ITMCODE");
    assert.deepEqual(
      body.mappingRows.map((row: { sourceHeader: string; suggestedField: string | null }) => [row.sourceHeader, row.suggestedField]),
      [
        ["ITMCODE", "item_code"],
        ["ITMDESC", "display_name"],
        ["NRPRICE", "selling_price_paise"],
        ["MAXPRICE", "mrp_paise"],
        ["BALQTY", "stock_quantity"],
        ["GRPCODE", "category"]
      ]
    );
    assert.deepEqual(body.mappingRows[0].examples, ["100482", "100483", "100484"]);
    assert.equal(body.mappingRows[0].valueShape, "integer-like");
    assert.equal(body.sourceProductIdentity.recommendedSourceHeader, "ITMCODE");
    assert.match(body.sourceProductIdentity.explanation, /same product the next time/i);
    assert.match(body.sourceProductIdentity.example, /100482/);

    assert.ok(providerBody);
    const contents = providerBody.contents as Array<{ parts: Array<{ text: string }> }>;
    const providerInput = JSON.parse(contents[0].parts[0].text) as Record<string, unknown>;
    assert.deepEqual(Object.keys(providerInput).sort(), [
      "allowedTargetSchema",
      "columnStats",
      "deterministicProposal",
      "headers",
      "representativeRows",
      "sheetMetadata"
    ]);
    assert.deepEqual(providerInput.sheetMetadata, { sheetName: "Stock", headerRowNumber: 5 });
    assert.equal((providerInput.representativeRows as unknown[]).length, 5);
    assert.deepEqual(providerInput.headers, ["ITMCODE", "ITMDESC", "NRPRICE", "MAXPRICE", "BALQTY", "GRPCODE"]);
    assert.equal(JSON.stringify(providerInput).includes("store-1"), false);
    assert.equal(JSON.stringify(providerInput).includes("outlet-1"), false);
    const generationConfig = providerBody.generationConfig as Record<string, any>;
    assert.equal(generationConfig.responseMimeType, "application/json");
    assert.equal(generationConfig.responseSchema?.type, "OBJECT");
    assert.deepEqual(generationConfig.responseSchema?.required, ["mappings", "uncertainties"]);
    assert.deepEqual(
      generationConfig.responseSchema?.properties?.mappings?.items?.properties?.sourceHeader?.enum,
      ["ITMCODE", "ITMDESC", "NRPRICE", "MAXPRICE", "BALQTY", "GRPCODE"],
    );
    assert.deepEqual(
      generationConfig.responseSchema?.properties?.mappings?.items?.properties?.targetField?.enum,
      providerInput.allowedTargetSchema,
    );
  } finally {
    globalThis.fetch = originalFetch;
    if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
    else process.env.GEMINI_API_KEY = originalApiKey;
    if (originalModel === undefined) delete process.env.GEMINI_MODEL;
    else process.env.GEMINI_MODEL = originalModel;
    await app.close();
  }
});

test("Gemini review must account for every supplied source header", async () => {
  const originalFetch = globalThis.fetch;
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  globalThis.fetch = async () => new Response(JSON.stringify({
    candidates: [{ content: { parts: [{ text: JSON.stringify({
      mappings: [
        { sourceHeader: "ITMCODE", targetField: "item_code", confidence: 0.99, explanation: "Stable item identifier." }
      ],
      uncertainties: []
    }) }] } }]
  }), { status: 200, headers: { "content-type": "application/json" } });
  const app = buildAuthorizedApp();

  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      payload: {
        aiSampleDisclosureAcknowledged: true,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: ["ITMCODE", "ITMDESC"],
        rows: [["100482", "Coca-Cola 750ml"]],
        sourceProductIdentity: "ITMCODE"
      }
    });

    assert.equal(response.statusCode, 502);
    assert.equal(response.json().code, "mapping.provider_invalid_response");
  } finally {
    globalThis.fetch = originalFetch;
    if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
    else process.env.GEMINI_API_KEY = originalApiKey;
    if (originalModel === undefined) delete process.env.GEMINI_MODEL;
    else process.env.GEMINI_MODEL = originalModel;
    await app.close();
  }
});

test("golden 07 and 08 require human confirmation while allowing edits and ignored columns", async () => {
  const originalFetch = globalThis.fetch;
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";

  globalThis.fetch = async () => new Response(JSON.stringify({
    candidates: [{
      content: {
        parts: [{
          text: JSON.stringify({
            mappings: [
              { sourceHeader: "ITEMCODE", targetField: "item_code", confidence: 0.99, explanation: "Stable item code." },
              { sourceHeader: "BARCODE", targetField: "barcode", confidence: 0.99, explanation: "Barcode-shaped source fact." },
              { sourceHeader: "ITEMNAME", targetField: "display_name", confidence: 0.99, explanation: "Product name." },
              { sourceHeader: "RATE", targetField: "selling_price_paise", confidence: 0.7, explanation: "Likely a price, but ambiguous." },
              { sourceHeader: "COMMENT", targetField: null, confidence: 0.99, explanation: "Not needed for catalog import." },
              { sourceHeader: "CLOSING STOCK", targetField: "stock_quantity", confidence: 0.99, explanation: "Current stock." }
            ],
            uncertainties: ["RATE"]
          })
        }]
      }
    }]
  }), { status: 200, headers: { "content-type": "application/json" } });

  const app = buildAuthorizedApp();
  try {
    const proposalResponse = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      payload: {
        aiSampleDisclosureAcknowledged: true,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: ["ITEMCODE", "BARCODE", "ITEMNAME", "RATE", "COMMENT", "CLOSING STOCK"],
        rows: [
          ["100482", "8901234567890", "Coca-Cola 750ml", "42", "promo", "14"],
          ["100483", "8901234567891", "Pepsi 1L", "72", "", "32"]
        ],
        sourceProductIdentity: "ITEMCODE"
      }
    });
    assert.equal(proposalResponse.statusCode, 201);
    const proposal = proposalResponse.json();
    const rate = proposal.mappingRows.find((row: { sourceHeader: string }) => row.sourceHeader === "RATE");
    assert.equal(rate.suggestedField, null);
    assert.equal(rate.providerSuggestedField, "selling_price_paise");
    assert.equal(rate.needsReview, true);
    const comment = proposal.mappingRows.find((row: { sourceHeader: string }) => row.sourceHeader === "COMMENT");
    assert.equal(comment.canIgnore, true);

    const decisions = [
      { sourceHeader: "ITEMCODE", targetField: "item_code" },
      { sourceHeader: "BARCODE", targetField: "barcode" },
      { sourceHeader: "ITEMNAME", targetField: "display_name" },
      { sourceHeader: "RATE", targetField: "selling_price_paise" },
      { sourceHeader: "COMMENT", targetField: null },
      { sourceHeader: "CLOSING STOCK", targetField: "stock_quantity" }
    ];

    const rejected = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profiles",
      payload: {
        proposalId: proposal.proposalId,
        humanConfirmed: false,
        mappings: decisions
      }
    });
    assert.equal(rejected.statusCode, 400);
    assert.equal(rejected.json().code, "mapping.human_confirmation_required");

    const confirmed = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profiles",
      payload: {
        proposalId: proposal.proposalId,
        humanConfirmed: true,
        mappings: decisions
      }
    });
    assert.equal(confirmed.statusCode, 201);
    const profile = confirmed.json();
    assert.equal(profile.profileVersion, 1);
    assert.equal(profile.confirmationState, "human_confirmed");
    assert.deepEqual(profile.sourceShape, {
      sheetName: "Stock",
      headerRowNumber: 1,
      headers: ["ITEMCODE", "BARCODE", "ITEMNAME", "RATE", "COMMENT", "CLOSING STOCK"]
    });
    assert.deepEqual(profile.sourceProductIdentity, {
      sourceHeader: "ITEMCODE",
      mappedFact: "item_code"
    });
    assert.deepEqual(
      profile.mappings.filter((mapping: { sourceHeader: string }) => ["ITEMCODE", "BARCODE", "RATE", "COMMENT"].includes(mapping.sourceHeader)),
      [
        { sourceHeader: "ITEMCODE", targetField: "item_code", ignored: false },
        { sourceHeader: "BARCODE", targetField: "barcode", ignored: false },
        { sourceHeader: "RATE", targetField: "selling_price_paise", ignored: false },
        { sourceHeader: "COMMENT", targetField: null, ignored: true }
      ]
    );

    const replayed = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profiles",
      payload: {
        proposalId: proposal.proposalId,
        humanConfirmed: true,
        mappings: decisions
      }
    });
    assert.equal(replayed.statusCode, 200);
    assert.equal(replayed.json().mappingProfileId, profile.mappingProfileId);

    const changedReplay = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profiles",
      payload: {
        proposalId: proposal.proposalId,
        humanConfirmed: true,
        mappings: decisions.map((decision) => decision.sourceHeader === "RATE"
          ? { ...decision, targetField: "mrp_paise" }
          : decision)
      }
    });
    assert.equal(changedReplay.statusCode, 409);
    assert.equal(changedReplay.json().code, "mapping.confirmation_conflict");

    const readBack = await app.inject({
      method: "GET",
      url: `/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profiles/${profile.mappingProfileId}`
    });
    assert.equal(readBack.statusCode, 200);
    assert.deepEqual(readBack.json(), profile);

    const otherStore = await app.inject({
      method: "GET",
      url: `/api/v1/stores/store-2/outlets/outlet-2/operator/mapping-profiles/${profile.mappingProfileId}`
    });
    assert.equal(otherStore.statusCode, 404);
  } finally {
    globalThis.fetch = originalFetch;
    if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
    else process.env.GEMINI_API_KEY = originalApiKey;
    if (originalModel === undefined) delete process.env.GEMINI_MODEL;
    else process.env.GEMINI_MODEL = originalModel;
    await app.close();
  }
});

test("golden 09 rejects duplicate normalized headers before provider review", async () => {
  const originalFetch = globalThis.fetch;
  let providerCallCount = 0;
  globalThis.fetch = async () => {
    providerCallCount += 1;
    return new Response("{}", { status: 200, headers: { "content-type": "application/json" } });
  };
  const app = buildAuthorizedApp();

  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      payload: {
        aiSampleDisclosureAcknowledged: true,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: ["ITEM CODE", "ITEM_CODE", "ITEMNAME", "BALQTY"],
        rows: [["100482", "100482", "Coca-Cola 750ml", "14"]],
        sourceProductIdentity: "ITEM CODE"
      }
    });

    assert.equal(response.statusCode, 422);
    assert.equal(response.json().code, "mapping.duplicate_normalized_header");
    assert.equal(providerCallCount, 0);
  } finally {
    globalThis.fetch = originalFetch;
    await app.close();
  }
});

test("source product identity must be chosen from the detected table before provider review", async () => {
  const originalFetch = globalThis.fetch;
  let providerCallCount = 0;
  globalThis.fetch = async () => {
    providerCallCount += 1;
    return new Response("{}", { status: 200, headers: { "content-type": "application/json" } });
  };
  const app = buildAuthorizedApp();

  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      payload: {
        aiSampleDisclosureAcknowledged: true,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: ["ITEMCODE", "ITEMNAME"],
        rows: [["100482", "Coca-Cola 750ml"]],
        sourceProductIdentity: "NOT_A_SOURCE_COLUMN"
      }
    });

    assert.equal(response.statusCode, 400);
    assert.equal(response.json().code, "mapping.invalid_sample");
    assert.equal(providerCallCount, 0);
  } finally {
    globalThis.fetch = originalFetch;
    await app.close();
  }
});

test("Unicode and symbol-only source headers remain distinct during mapping review", async () => {
  const originalFetch = globalThis.fetch;
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  globalThis.fetch = async () => new Response(JSON.stringify({
    candidates: [{ content: { parts: [{ text: JSON.stringify({
      mappings: [
        { sourceHeader: "????", targetField: "item_code", confidence: 0.99, explanation: "Stable item identifier." },
        { sourceHeader: "?", targetField: "selling_price_paise", confidence: 0.99, explanation: "Selling price." },
        { sourceHeader: "Item Name", targetField: "display_name", confidence: 0.99, explanation: "Product name." },
      ],
      uncertainties: [],
    }) }] } }],
  }), { status: 200, headers: { "content-type": "application/json" } });
  const app = buildAuthorizedApp();

  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      payload: {
        aiSampleDisclosureAcknowledged: true,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: ["????", "?", "Item Name"],
        rows: [
          ["100482", "42", "Coca-Cola 750ml"],
          ["100483", "72", "Pepsi 1L"],
          ["100484", "40", "Sprite 750ml"],
        ],
        sourceProductIdentity: "????",
      },
    });
    assert.equal(response.statusCode, 201, response.body);
    assert.deepEqual(response.json().mappingRows.map((row: { sourceHeader: string }) => row.sourceHeader), ["????", "?", "Item Name"]);
  } finally {
    globalThis.fetch = originalFetch;
    if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
    else process.env.GEMINI_API_KEY = originalApiKey;
    if (originalModel === undefined) delete process.env.GEMINI_MODEL;
    else process.env.GEMINI_MODEL = originalModel;
    await app.close();
  }
});

test("a human may choose another explicitly stable source field when Item Code and barcode are unavailable", async () => {
  const originalFetch = globalThis.fetch;
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  globalThis.fetch = async () => new Response(JSON.stringify({
    candidates: [{ content: { parts: [{ text: JSON.stringify({
      mappings: [
        { sourceHeader: "LOCALKEY", targetField: null, confidence: 0.4, explanation: "Unknown local identifier." },
        { sourceHeader: "ITEMNAME", targetField: "display_name", confidence: 0.99, explanation: "Product name." },
        { sourceHeader: "NRPRICE", targetField: "selling_price_paise", confidence: 0.99, explanation: "Selling price." },
        { sourceHeader: "BALQTY", targetField: "stock_quantity", confidence: 0.99, explanation: "Current stock." }
      ],
      uncertainties: ["LOCALKEY"]
    }) }] } }]
  }), { status: 200, headers: { "content-type": "application/json" } });
  const app = buildAuthorizedApp();

  try {
    const proposalResponse = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      payload: {
        aiSampleDisclosureAcknowledged: true,
        sheetName: "Products",
        headerRowNumber: 3,
        headers: ["LOCALKEY", "ITEMNAME", "NRPRICE", "BALQTY"],
        rows: [["A-100", "Store-made Bread", "38", "11"], ["A-101", "Store-made Bun", "12", "18"]],
        sourceProductIdentity: "LOCALKEY"
      }
    });
    assert.equal(proposalResponse.statusCode, 201);
    const proposal = proposalResponse.json();
    assert.equal(proposal.sourceProductIdentity.recommendedSourceHeader, null);
    assert.equal(proposal.sourceProductIdentity.sourceHeader, "LOCALKEY");

    const confirmed = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profiles",
      payload: {
        proposalId: proposal.proposalId,
        humanConfirmed: true,
        mappings: [
          { sourceHeader: "LOCALKEY", targetField: null },
          { sourceHeader: "ITEMNAME", targetField: "display_name" },
          { sourceHeader: "NRPRICE", targetField: "selling_price_paise" },
          { sourceHeader: "BALQTY", targetField: "stock_quantity" }
        ]
      }
    });
    assert.equal(confirmed.statusCode, 201);
    const profile = confirmed.json();
    assert.deepEqual(profile.sourceProductIdentity, { sourceHeader: "LOCALKEY", mappedFact: "source_field" });
    assert.deepEqual(profile.mappings[0], { sourceHeader: "LOCALKEY", targetField: null, ignored: false });
    assert.deepEqual(profile.sourceShape, {
      sheetName: "Products",
      headerRowNumber: 3,
      headers: ["LOCALKEY", "ITEMNAME", "NRPRICE", "BALQTY"]
    });
  } finally {
    globalThis.fetch = originalFetch;
    if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
    else process.env.GEMINI_API_KEY = originalApiKey;
    if (originalModel === undefined) delete process.env.GEMINI_MODEL;
    else process.env.GEMINI_MODEL = originalModel;
    await app.close();
  }
});
