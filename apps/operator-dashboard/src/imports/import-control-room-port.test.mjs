import assert from "node:assert/strict";
import { test } from "node:test";
import {
  IMPORT_CONTROL_ROOM_PORT_METHODS,
  InMemoryImportControlRoomPort
} from "./import-control-room-port.ts";

const expectedMethods = [
  "createUpload",
  "finalizeUpload",
  "readUploadMetadata",
  "createParseRun",
  "readParseRunSummary",
  "listParseRows",
  "createMappingRun",
  "readMappingRun",
  "listMappingSuggestions",
  "writeMappingDecision",
  "createImportRun",
  "readImportRun",
  "validateImportRun",
  "readImportPreview",
  "writeImportRowDecision",
  "approveImportRun",
  "applyImportRun",
  "repairImportRun",
  "readPublishedImportResult",
  "readCurrentCommercialFacts",
  "activateCommercialFacts",
  "readPublishedCatalogStockConfirmation"
];

test("typed port publishes one explicit method for every accepted operation", () => {
  assert.deepEqual(IMPORT_CONTROL_ROOM_PORT_METHODS, expectedMethods);
  const fake = new InMemoryImportControlRoomPort({});
  for (const method of expectedMethods) assert.equal(typeof fake[method], "function", method);
  assert.equal("request" in fake, false);
  assert.equal("fetch" in fake, false);
  assert.equal("url" in fake, false);
});

test("deterministic fake pages mapping suggestions only with the backend cursor", async () => {
  const fake = new InMemoryImportControlRoomPort({
    listMappingSuggestions: [
      {
        ok: true,
        data: {
          items: [{ suggestionId: "suggestion-1", suggestionType: "column_mapping", sourceRef: "column:1", targetField: "display_name", confidence: 95, reasonCode: "header.exact", status: "suggested" }],
          nextCursor: "opaque-server-cursor"
        },
        serverVersion: 7
      },
      {
        ok: true,
        data: {
          items: [{ suggestionId: "suggestion-2", suggestionType: "column_mapping", sourceRef: "column:2", targetField: "selling_price_paise", editedValue: "price_paise", confidence: 80, reasonCode: "header.alias", status: "edited" }]
        },
        serverVersion: 7
      }
    ]
  });

  const first = await fake.listMappingSuggestions({
    mappingRunId: "mapping-run-1",
    pageSize: 1
  });
  assert.equal(first.ok, true);
  const second = await fake.listMappingSuggestions({
    mappingRunId: "mapping-run-1",
    pageSize: 1,
    cursor: first.ok ? first.data.nextCursor : undefined
  });

  assert.equal(second.ok, true);
  assert.equal(second.ok && second.data.items[0].status, "edited");
  assert.equal(second.ok && second.data.items[0].editedValue, "price_paise");
  assert.deepEqual(fake.callsFor("listMappingSuggestions"), [
    { method: "listMappingSuggestions", resourceId: "mapping-run-1", pageSize: 1 },
    { method: "listMappingSuggestions", resourceId: "mapping-run-1", pageSize: 1, cursor: "opaque-server-cursor" }
  ]);
});

test("mapping decisions close the lifecycle and require an allowlisted edited value", async () => {
  const response = {
    ok: true,
    data: {
      mappingRunId: "mapping-run-1",
      parseRunId: "parse-run-1",
      importKind: "stock_sheet",
      state: "review_ready"
    },
    serverVersion: 3
  };
  const fake = new InMemoryImportControlRoomPort({
    writeMappingDecision: [response]
  });
  const control = {
    mappingRunId: "mapping-run-1",
    suggestionId: "suggestion-1",
    expectedVersion: 2,
    idempotencyKey: "mapping-decision-1"
  };

  for (const decision of [
    "edit",
    { kind: "edit", targetField: "display_name", editedValue: "" },
    { kind: "edit", targetField: "not_allowed", editedValue: "Rice 1 kg" },
    { kind: "accept", editedValue: "not allowed" }
  ]) {
    await assert.rejects(
      fake.writeMappingDecision({ ...control, decision }),
      /requires an accept|requires a non-empty|requires an allowlisted|Only an edit/
    );
  }
  assert.deepEqual(fake.callsFor("writeMappingDecision"), []);
  assert.equal(
    await fake.writeMappingDecision({
      ...control,
      decision: {
        kind: "edit",
        targetField: "display_name",
        editedValue: "Rice 1 kg"
      }
    }),
    response
  );
  assert.deepEqual(fake.callsFor("writeMappingDecision"), [{
    method: "writeMappingDecision",
    resourceId: "mapping-run-1",
    expectedVersion: 2,
    idempotencySupplied: true
  }]);
});

test("fake rejects unbounded page requests before consuming backend state", async () => {
  const response = {
    ok: true,
    data: { items: [] },
    serverVersion: 1
  };
  const fake = new InMemoryImportControlRoomPort({
    listParseRows: [response, response]
  });

  await assert.rejects(
    fake.listParseRows({ parseRunId: "parse-run-1" }),
    /requires a page size from 1 through 100/
  );
  for (const pageSize of [
    undefined,
    null,
    "10",
    -1,
    0,
    101,
    Number.MAX_SAFE_INTEGER,
    1.5,
    Number.NaN,
    Number.NEGATIVE_INFINITY,
    Number.POSITIVE_INFINITY
  ]) {
    await assert.rejects(
      fake.listParseRows({ parseRunId: "parse-run-1", pageSize }),
      /requires a page size from 1 through 100/
    );
  }
  assert.deepEqual(fake.callsFor("listParseRows"), []);
  assert.equal(
    await fake.listParseRows({ parseRunId: "parse-run-1", pageSize: 1 }),
    response
  );
  assert.equal(
    await fake.listParseRows({ parseRunId: "parse-run-1", pageSize: 100 }),
    response
  );
});

test("mapping run creation derives import kind from its trusted parse run", async () => {
  const response = {
    ok: true,
    data: {
      mappingRunId: "mapping-run-1",
      parseRunId: "parse-run-1",
      importKind: "fresh_produce_sheet",
      state: "created"
    },
    serverVersion: 1
  };
  const fake = new InMemoryImportControlRoomPort({
    createMappingRun: [response]
  });

  assert.equal(
    await fake.createMappingRun({
      parseRunId: "parse-run-1",
      providerMode: "provider_if_available",
      expectedVersion: 0,
      idempotencyKey: "mapping-create-1"
    }),
    response
  );
  assert.deepEqual(fake.callsFor("createMappingRun"), [{
    method: "createMappingRun",
    resourceId: "parse-run-1",
    expectedVersion: 0,
    idempotencySupplied: true
  }]);
});

test("fake returns only scripted backend facts and never manufactures success or scope", async () => {
  const queued = {
    ok: true,
    data: { importRunId: "import-run-1", state: "awaiting_approval", projectionHash: "hash-1" },
    serverVersion: 11
  };
  const fake = new InMemoryImportControlRoomPort({ readImportRun: [queued] });

  assert.equal(await fake.readImportRun({ importRunId: "import-run-1" }), queued);
  await assert.rejects(
    fake.readImportRun({ importRunId: "import-run-1" }),
    /No scripted response for readImportRun/
  );
  assert.deepEqual(fake.callsFor("readImportRun"), [
    { method: "readImportRun", resourceId: "import-run-1" },
    { method: "readImportRun", resourceId: "import-run-1" }
  ]);
  assert.equal(JSON.stringify(fake.calls()).includes("tenant"), false);
  assert.equal(JSON.stringify(fake.calls()).includes("outlet"), false);
});

test("mutation calls retain concurrency controls while the fake call log redacts keys and proof", async () => {
  const fake = new InMemoryImportControlRoomPort({
    approveImportRun: [{
      ok: true,
      data: { importRunId: "import-run-1", state: "approved", projectionHash: "hash-1" },
      serverVersion: 12
    }]
  });

  await fake.approveImportRun({
    importRunId: "import-run-1",
    expectedVersion: 11,
    idempotencyKey: "secret-idempotency-key",
    stepUpProof: {
      opaqueProof: "secret-step-up-proof",
      action: "catalog.import.approve",
      actorReference: "actor-reference",
      scopeReference: "scope-reference",
      targetHash: "hash-1",
      expectedVersion: 11,
      expiresAt: "2026-07-30T10:05:00.000Z"
    }
  });

  const serialized = JSON.stringify(fake.callsFor("approveImportRun"));
  assert.deepEqual(fake.callsFor("approveImportRun"), [{
    method: "approveImportRun",
    resourceId: "import-run-1",
    expectedVersion: 11,
    idempotencySupplied: true,
    stepUpProofSupplied: true
  }]);
  assert.equal(serialized.includes("secret-idempotency-key"), false);
  assert.equal(serialized.includes("secret-step-up-proof"), false);
  assert.equal(serialized.includes("actor-reference"), false);
  assert.equal(serialized.includes("scope-reference"), false);
});

test("fake honors an already-aborted signal without consuming backend state", async () => {
  const controller = new AbortController();
  controller.abort();
  const fake = new InMemoryImportControlRoomPort({
    readUploadMetadata: [{
      ok: true,
      data: { uploadId: "upload-1", state: "uploaded" },
      serverVersion: 1
    }]
  });

  await assert.rejects(
    fake.readUploadMetadata({ uploadId: "upload-1", signal: controller.signal }),
    (error) => error?.name === "AbortError"
  );
  assert.equal(fake.callsFor("readUploadMetadata").length, 0);
  const result = await fake.readUploadMetadata({ uploadId: "upload-1" });
  assert.equal(result.ok, true);
});
