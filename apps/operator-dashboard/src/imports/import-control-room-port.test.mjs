import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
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
  "createMappingProfile",
  "readMappingProfile",
  "activateMappingProfile",
  "revokeMappingProfile",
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
  "activateCommercialConfiguration"
];

const hashA = `sha256:${"a".repeat(64)}`;
const hashB = `sha256:${"b".repeat(64)}`;
const hashC = `sha256:${"c".repeat(64)}`;

const incompatibleProblem = {
  code: "contract.incompatible",
  title: "The server returned an unsupported import state.",
  retryable: false
};

test("typed port publishes one explicit method for every accepted operation", () => {
  assert.deepEqual(IMPORT_CONTROL_ROOM_PORT_METHODS, expectedMethods);
  const fake = new InMemoryImportControlRoomPort({});
  for (const method of expectedMethods) assert.equal(typeof fake[method], "function", method);
  assert.equal("request" in fake, false);
  assert.equal("fetch" in fake, false);
  assert.equal("url" in fake, false);
  assert.equal("readPublishedCatalogStockConfirmation" in fake, false);
  assert.equal("activateCommercialFacts" in fake, false);
});

test("commercial reads preserve the exact configured and unconfigured states", async () => {
  const unconfigured = {
    ok: true,
    data: { configured: false, version: 0 },
    serverVersion: 0
  };
  const configured = {
    ok: true,
    data: {
      configured: true,
      version: 4,
      minimumOrderSubtotalPaise: 10000,
      deliveryFeePaise: 2500,
      freeDeliverySubtotalThresholdPaise: 25000
    },
    serverVersion: 4
  };
  const fake = new InMemoryImportControlRoomPort({
    readCurrentCommercialFacts: [unconfigured, configured]
  });

  assert.equal(await fake.readCurrentCommercialFacts({}), unconfigured);
  assert.equal(await fake.readCurrentCommercialFacts({}), configured);
  assert.deepEqual(fake.callsFor("readCurrentCommercialFacts"), [
    { method: "readCurrentCommercialFacts" },
    { method: "readCurrentCommercialFacts" }
  ]);
});

test("commercial state validation fails closed without applying monetary policy", async () => {
  const invalidResponses = [
    {
      ok: true,
      data: { configured: false, version: 0, deliveryFeePaise: undefined },
      serverVersion: 1
    },
    {
      ok: true,
      data: {
        configured: true,
        version: 0,
        minimumOrderSubtotalPaise: 100,
        deliveryFeePaise: 0,
        freeDeliverySubtotalThresholdPaise: 100
      },
      serverVersion: 2
    },
    {
      ok: true,
      data: {
        configured: true,
        version: -1,
        minimumOrderSubtotalPaise: 100,
        deliveryFeePaise: 0,
        freeDeliverySubtotalThresholdPaise: 100
      },
      serverVersion: 3
    },
    {
      ok: true,
      data: {
        configured: true,
        version: Number.MAX_SAFE_INTEGER + 1,
        minimumOrderSubtotalPaise: 100,
        deliveryFeePaise: 0,
        freeDeliverySubtotalThresholdPaise: undefined
      },
      serverVersion: 4
    },
    {
      ok: true,
      data: {
        configured: true,
        version: 1,
        minimumOrderSubtotalPaise: 100,
        deliveryFeePaise: 0
      },
      serverVersion: 5
    }
  ];
  const fake = new InMemoryImportControlRoomPort({ readCurrentCommercialFacts: invalidResponses });

  for (const [index] of invalidResponses.entries()) {
    assert.deepEqual(await fake.readCurrentCommercialFacts({}), {
      ok: false,
      problem: incompatibleProblem,
      serverVersion: index + 1
    });
  }
});

test("activation accepts only a configured positive-version result", async () => {
  const activationControl = {
    expectedVersion: 0,
    idempotencyKey: "activate-commercial-1",
    minimumOrderSubtotalPaise: 10000,
    deliveryFeePaise: 2500,
    freeDeliverySubtotalThresholdPaise: 25000,
    stepUpProof: {
      opaqueProof: "opaque-proof",
      action: "commercial_configuration_activate",
      actorReference: "actor",
      scopeReference: "scope",
      targetHash: "target-hash",
      expectedVersion: 0,
      expiresAt: "2026-08-01T10:05:00.000Z"
    }
  };
  const valid = {
    ok: true,
    data: {
      configured: true,
      version: 1,
      minimumOrderSubtotalPaise: 10000,
      deliveryFeePaise: 2500,
      freeDeliverySubtotalThresholdPaise: 25000
    },
    serverVersion: 1
  };
  const fake = new InMemoryImportControlRoomPort({
    activateCommercialConfiguration: [
      { ok: true, data: { configured: false, version: 0 }, serverVersion: 0 },
      { ok: true, data: { configured: true, version: 1, minimumOrderSubtotalPaise: 10000 }, serverVersion: 1 },
      { ok: true, data: { configured: true, version: 0, minimumOrderSubtotalPaise: 10000, deliveryFeePaise: 2500, freeDeliverySubtotalThresholdPaise: 25000 }, serverVersion: 2 },
      valid
    ]
  });

  assert.deepEqual(await fake.activateCommercialConfiguration(activationControl), {
    ok: false,
    problem: incompatibleProblem,
    serverVersion: 0
  });
  assert.deepEqual(await fake.activateCommercialConfiguration(activationControl), {
    ok: false,
    problem: incompatibleProblem,
    serverVersion: 1
  });
  assert.deepEqual(await fake.activateCommercialConfiguration(activationControl), {
    ok: false,
    problem: incompatibleProblem,
    serverVersion: 2
  });
  assert.equal(await fake.activateCommercialConfiguration(activationControl), valid);
});

test("import-run summaries enforce named hash presence and the frozen identity matrix", async () => {
  const base = { importRunId: "import-run-1", version: 1 };
  const validSummaries = [
    { ...base, state: "created" },
    { ...base, state: "validating" },
    { ...base, state: "validation_failed" },
    { ...base, state: "cancelled" },
    { ...base, state: "superseded" },
    { ...base, state: "preview_ready", previewHash: hashA },
    { ...base, state: "review_in_progress", previewHash: hashA, identityBindingSetHash: hashB },
    { ...base, state: "approval_revoked", previewHash: hashA },
    { ...base, state: "approved", previewHash: hashA, approvedDecisionSetHash: hashB, identityBindingSetHash: hashC },
    { ...base, state: "applying", previewHash: hashA, approvedDecisionSetHash: hashB, identityBindingSetHash: hashC },
    { ...base, state: "applied", previewHash: hashA, approvedDecisionSetHash: hashB, identityBindingSetHash: hashC },
    { ...base, state: "apply_failed", previewHash: hashA, approvedDecisionSetHash: hashB, identityBindingSetHash: hashC },
    { ...base, state: "repair_required", previewHash: hashA, approvedDecisionSetHash: hashB, identityBindingSetHash: hashC }
  ];
  const fake = new InMemoryImportControlRoomPort({
    readImportRun: validSummaries.map((data) => ({ ok: true, data, serverVersion: 1 }))
  });

  for (const expected of validSummaries) {
    const result = await fake.readImportRun({ importRunId: "import-run-1" });
    assert.deepEqual(result, { ok: true, data: expected, serverVersion: 1 });
  }

  const invalid = [
    { ...base, state: "created", previewHash: hashA },
    { ...base, state: "preview_ready" },
    { ...base, state: "preview_ready", previewHash: "sha256:ABC" },
    { ...base, state: "approved", previewHash: hashA, approvedDecisionSetHash: hashB },
    { ...base, state: "approved", previewHash: hashA, approvedDecisionSetHash: hashB, identityBindingSetHash: "sha256:ABC" },
    { ...base, state: "approved", version: 0, previewHash: hashA, approvedDecisionSetHash: hashB, identityBindingSetHash: hashC },
    { ...base, state: "future_state" }
  ];
  const invalidFake = new InMemoryImportControlRoomPort({
    readImportRun: invalid.map((data) => ({ ok: true, data, serverVersion: 9 }))
  });
  for (const _ of invalid) {
    assert.deepEqual(await invalidFake.readImportRun({ importRunId: "import-run-1" }), {
      ok: false,
      problem: incompatibleProblem,
      serverVersion: 9
    });
  }
});

test("owned implementation sources contain no deleted generic hash or confirmation surface", () => {
  const sources = [
    readFileSync(new URL("./import-control-room-port.ts", import.meta.url), "utf8"),
    readFileSync(new URL("./import-control-room-model.ts", import.meta.url), "utf8")
  ];
  for (const forbidden of ["projectionHash", "projection_hash", "PublishedCatalogStockConfirmation"]) {
    assert.equal(sources.some((source) => source.includes(forbidden)), false, forbidden);
  }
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

test("mapping profile mutations retain state/profile versions and protected controls", async () => {
  const profile = {
    mappingProfileId: "11111111-1111-4111-8111-111111111111",
    parseRunId: "22222222-2222-4222-8222-222222222222",
    importKind: "stock_sheet",
    profileVersion: 3,
    fieldMap: {
      display_name: "column:1",
      selling_price_paise: "column:2",
      stock_quantity: "column:3"
    },
    createdFromRunId: "33333333-3333-4333-8333-333333333333",
    state: "active",
    stateVersion: 8,
    createdAt: "2026-08-01T10:00:00.000Z",
    updatedAt: "2026-08-01T10:01:00.000Z"
  };
  const createResponse = { ok: true, data: { profile: { ...profile, state: "approved", stateVersion: 1 } }, serverVersion: 1 };
  const readResponse = { ok: true, data: { profile }, serverVersion: 8 };
  const activateResponse = { ok: true, data: { profile: { ...profile, state: "active", stateVersion: 9 } }, serverVersion: 9 };
  const revokeResponse = { ok: true, data: { profile: { ...profile, state: "revoked", stateVersion: 10 } }, serverVersion: 10 };
  const fake = new InMemoryImportControlRoomPort({
    createMappingProfile: [createResponse],
    readMappingProfile: [readResponse],
    activateMappingProfile: [activateResponse],
    revokeMappingProfile: [revokeResponse]
  });
  const control = {
    mappingProfileId: profile.mappingProfileId,
    expectedVersion: 8,
    idempotencyKey: "secret-profile-key",
    stepUpProof: {
      opaqueProof: "secret-profile-proof",
      action: "mapping_profile_activate",
      actorReference: "actor-reference",
      scopeReference: "scope-reference",
      targetHash: "hash-1",
      expectedVersion: 8,
      expiresAt: "2026-08-01T10:02:00.000Z"
    }
  };
  assert.equal((await fake.createMappingProfile({ mappingRunId: profile.createdFromRunId, idempotencyKey: "profile-create-1" })).ok, true);
  assert.equal((await fake.readMappingProfile({ mappingProfileId: profile.mappingProfileId })).ok, true);
  assert.equal((await fake.activateMappingProfile(control)).ok, true);
  assert.equal((await fake.revokeMappingProfile({ ...control, expectedVersion: 9, idempotencyKey: "profile-revoke-1", stepUpProof: { ...control.stepUpProof, action: "mapping_profile_revoke", expectedVersion: 9 } })).ok, true);
  assert.deepEqual(fake.callsFor("activateMappingProfile"), [{
    method: "activateMappingProfile",
    resourceId: profile.mappingProfileId,
    expectedVersion: 8,
    idempotencySupplied: true,
    stepUpProofSupplied: true
  }]);
  assert.equal(JSON.stringify(fake.calls()).includes("secret-profile-key"), false);
  assert.equal(JSON.stringify(fake.calls()).includes("secret-profile-proof"), false);
});

test("fake returns only scripted backend facts and never manufactures success or scope", async () => {
  const queued = {
    ok: true,
    data: { importRunId: "import-run-1", state: "preview_ready", version: 11, previewHash: hashA },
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
      data: {
        importRunId: "import-run-1",
        state: "approved",
        version: 12,
        previewHash: hashA,
        approvedDecisionSetHash: hashB,
        identityBindingSetHash: hashC
      },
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
