import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { readFile } from "node:fs/promises";
import test from "node:test";
import { resolve } from "node:path";
import {
  buildApp,
  createMemoryImportModule,
  operatorWebOriginFromEnvironment,
  pilotAuthorityProviderFromEnvironment,
  type PilotAuthorityProvider,
} from "./app.js";
import {
  createMemoryImportModuleForTest,
  createPostgresImportModuleForTest,
} from "./import-snapshot-test-support.js";

const PILOT_AUTHORITY = {
  actorId: "owner:pilot",
  storeId: "store:pilot",
  outletId: "outlet:pilot",
  capabilities: [
    "catalog.import.run.create",
    "catalog.import.run.read",
    "catalog.import.validate",
  ],
} as const;

const pilotAuthorityProvider: PilotAuthorityProvider = async () => PILOT_AUTHORITY;

test("POST import-snapshots accepts a raw CSV and returns server-owned table detection", async () => {
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  const csv = [
    "Item Code,Commodity/Item,MRP,Quantity,Rate",
    "100482,Toned Milk 500 ml,28,14,27",
    "100483,Brown Bread 400 g,45,7,42",
  ].join("\n");
  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "stock.csv",
        "idempotency-key": "owner-first-upload",
      },
      payload: csv,
    });

    assert.equal(response.statusCode, 201, response.body);
    const body = response.json();
    assert.match(body.snapshotId, /^[0-9a-f-]{36}$/);
    assert.equal(body.version, 1);
    assert.equal(body.state, "awaiting_table_selection");
    assert.deepEqual(body.scope, {
      storeId: "store:pilot",
      outletId: "outlet:pilot",
    });
    assert.equal(body.file.name, "stock.csv");
    assert.equal(body.file.contentType, "text/csv");
    assert.equal(body.file.sizeBytes, Buffer.byteLength(csv));
    assert.match(body.file.sha256, /^sha256:[0-9a-f]{64}$/);
    assert.deepEqual(body.detection.tables, [
      {
        sheetName: "CSV",
        suggestedHeaderRowNumber: 1,
        headers: ["Item Code", "Commodity/Item", "MRP", "Quantity", "Rate"],
        detectedRowCount: 2,
      },
    ]);
  } finally {
    await app.close();
  }
});

test("POST import-snapshots detects the real supermarket-scale XLSX without preprocessing", async () => {
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  const workbook = await readFile(resolve(process.cwd(), "../../fixtures/catalog/40-real-pilot-export.xlsx"));
  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "40-real-pilot-export.xlsx",
        "idempotency-key": "owner-xlsx-upload",
      },
      payload: workbook,
    });

    assert.equal(response.statusCode, 201, response.body);
    const body = response.json();
    assert.equal(body.file.sizeBytes, workbook.length);
    assert.deepEqual(body.detection.tables, [
      {
        sheetName: "FRESH637",
        suggestedHeaderRowNumber: 1,
        headers: [
          "Slno",
          "Item Code",
          "Commodity/Item",
          "MRP",
          "Tx%",
          "Quantity",
          "Rate",
          "Stk. Value",
        ],
        detectedRowCount: 6144,
      },
    ]);
  } finally {
    await app.close();
  }
});

test("table selection persists complete source evidence and honest parser counts", async () => {
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const created = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "issues.csv",
        "idempotency-key": "issues-upload",
      },
      payload: [
        "Item Code,Name,Rate",
        "1001,Milk,27",
        "1002,Bread,42,unexpected",
      ].join("\n"),
    });
    assert.equal(created.statusCode, 201, created.body);
    const snapshotId = created.json().snapshotId as string;

    const selected = await app.inject({
      method: "PUT",
      url: `/api/v1/operator/import-snapshots/${snapshotId}/table-selection`,
      headers: { "content-type": "application/json" },
      payload: {
        expectedVersion: 1,
        sheetName: "CSV",
        headerRowNumber: 1,
      },
    });
    assert.equal(selected.statusCode, 200, selected.body);
    assert.equal(selected.json().version, 2);
    assert.equal(selected.json().state, "ready_for_mapping");
    assert.deepEqual(selected.json().selection, {
      sheetName: "CSV",
      headerRowNumber: 1,
      headers: ["Item Code", "Name", "Rate"],
      sourceShapeHash: selected.json().selection.sourceShapeHash,
      counts: {
        detected: 2,
        parseValid: 1,
        parserError: 1,
      },
    });
    assert.match(selected.json().selection.sourceShapeHash, /^sha256:[0-9a-f]{64}$/);
    assert.equal(
      selected.json().selection.counts.detected,
      selected.json().selection.counts.parseValid +
        selected.json().selection.counts.parserError,
    );

    const current = await app.inject({
      method: "GET",
      url: "/api/v1/operator/import-snapshots/current",
    });
    assert.equal(current.statusCode, 200, current.body);
    assert.equal(current.json().snapshotId, snapshotId);
    assert.equal(current.json().state, "ready_for_mapping");

    const byId = await app.inject({
      method: "GET",
      url: `/api/v1/operator/import-snapshots/${snapshotId}`,
    });
    assert.equal(byId.statusCode, 200, byId.body);
    assert.deepEqual(byId.json(), current.json());

    const evidence = [];
    for await (const row of importModule.scanSourceEvidence({
      authority: PILOT_AUTHORITY,
      snapshotId,
      expectedVersion: 2,
    })) {
      evidence.push(row);
    }
    assert.equal(evidence.length, 2);
    assert.deepEqual(evidence[0], {
      sourceRowNumber: 2,
      values: ["1001", "Milk", "27"],
      rowHash: evidence[0]?.rowHash,
      issues: [],
    });
    assert.match(evidence[0]!.rowHash, /^sha256:[0-9a-f]{64}$/);
    assert.equal(evidence[1]!.sourceRowNumber, 3);
    assert.deepEqual(evidence[1]!.values, ["1002", "Bread", "42", "unexpected"]);
    assert.deepEqual(
      evidence[1]!.issues.map((issue) => issue.code),
      ["import_snapshot.column_count_mismatch"],
    );
  } finally {
    await app.close();
  }
});

test("production ImportModule runtime surface does not expose source-evidence scanning", async () => {
  const importModule = createMemoryImportModule();
  try {
    assert.equal("scanSourceEvidence" in importModule, false);
  } finally {
    await importModule.close();
  }
});

test("ready source evidence is immutable and short source rows stay in parser-error accounting", async () => {
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const created = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "immutable.csv",
        "idempotency-key": "immutable-upload",
      },
      payload: [
        "Report generated 2026-09-16",
        "Item Code,Name,Rate",
        "1001,Milk,27",
        "1002,Bread",
      ].join("\n"),
    });
    assert.equal(created.statusCode, 201, created.body);
    const snapshotId = created.json().snapshotId as string;
    assert.equal(created.json().detection.tables[0].suggestedHeaderRowNumber, 2);

    const selected = await app.inject({
      method: "PUT",
      url: `/api/v1/operator/import-snapshots/${snapshotId}/table-selection`,
      headers: { "content-type": "application/json" },
      payload: { expectedVersion: 1, sheetName: "CSV", headerRowNumber: 2 },
    });
    assert.equal(selected.statusCode, 200, selected.body);
    assert.deepEqual(selected.json().selection.counts, {
      detected: 2,
      parseValid: 1,
      parserError: 1,
    });

    const rewrite = await app.inject({
      method: "PUT",
      url: `/api/v1/operator/import-snapshots/${snapshotId}/table-selection`,
      headers: { "content-type": "application/json" },
      payload: { expectedVersion: 2, sheetName: "CSV", headerRowNumber: 1 },
    });
    assert.equal(rewrite.statusCode, 409, rewrite.body);
    assert.equal(rewrite.json().code, "import_snapshot.selection_immutable");

    const lostResponseReplay = await app.inject({
      method: "PUT",
      url: `/api/v1/operator/import-snapshots/${snapshotId}/table-selection`,
      headers: { "content-type": "application/json" },
      payload: { expectedVersion: 1, sheetName: "CSV", headerRowNumber: 2 },
    });
    assert.equal(lostResponseReplay.statusCode, 200, lostResponseReplay.body);
    assert.equal(lostResponseReplay.json().version, 2);

    const evidence = [];
    for await (const row of importModule.scanSourceEvidence({
      authority: PILOT_AUTHORITY,
      snapshotId,
      expectedVersion: 2,
    })) evidence.push(row);
    assert.deepEqual(evidence[1]!.issues.map((issue) => issue.code), [
      "import_snapshot.column_count_mismatch",
    ]);
  } finally {
    await app.close();
  }
});

test("pilot import authority fails closed and browser scope cannot replace it", async () => {
  const csv = "Item Code,Name\n1001,Milk";

  const missingAuthorityApp = buildApp({
    importModule: createMemoryImportModuleForTest(),
  });
  try {
    const response = await missingAuthorityApp.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "stock.csv",
        "idempotency-key": "missing-authority",
      },
      payload: csv,
    });
    assert.equal(response.statusCode, 503, response.body);
    assert.equal(response.json().code, "pilot_authority.unavailable");
  } finally {
    await missingAuthorityApp.close();
  }

  const missingCapabilityApp = buildApp({
    importModule: createMemoryImportModuleForTest(),
    pilotAuthorityProvider: async () => ({
      ...PILOT_AUTHORITY,
      capabilities: ["catalog.import.run.read"],
    }),
  });
  try {
    const response = await missingCapabilityApp.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "stock.csv",
        "idempotency-key": "missing-capability",
      },
      payload: csv,
    });
    assert.equal(response.statusCode, 403, response.body);
    assert.equal(response.json().code, "pilot_authority.capability_required");
  } finally {
    await missingCapabilityApp.close();
  }

  const scopedApp = buildApp({
    importModule: createMemoryImportModuleForTest(),
    pilotAuthorityProvider,
  });
  try {
    const response = await scopedApp.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "stock.csv",
        "idempotency-key": "browser-scope",
        "x-zapna-actor-id": "owner:attacker",
        "x-zapna-store-id": "store:attacker",
        "x-zapna-outlet-id": "outlet:attacker",
      },
      payload: csv,
    });
    assert.equal(response.statusCode, 400, response.body);
    assert.equal(response.json().code, "pilot_authority.browser_scope_not_allowed");
  } finally {
    await scopedApp.close();
  }
});

test("pilot authority environment parsing is explicit and fail closed", async () => {
  const missing = pilotAuthorityProviderFromEnvironment({});
  assert.equal(await missing(), null);

  const configured = pilotAuthorityProviderFromEnvironment({
    ZAPNA_V5_PILOT_ACTOR_ID: "owner:pilot",
    ZAPNA_V5_PILOT_STORE_ID: "store:pilot",
    ZAPNA_V5_PILOT_OUTLET_ID: "outlet:pilot",
    ZAPNA_V5_PILOT_CAPABILITIES:
      "catalog.import.run.create,catalog.import.run.read,catalog.import.validate",
  });
  assert.deepEqual(await configured(), PILOT_AUTHORITY);

  const duplicateCapability = pilotAuthorityProviderFromEnvironment({
    ZAPNA_V5_PILOT_ACTOR_ID: "owner:pilot",
    ZAPNA_V5_PILOT_STORE_ID: "store:pilot",
    ZAPNA_V5_PILOT_OUTLET_ID: "outlet:pilot",
    ZAPNA_V5_PILOT_CAPABILITIES:
      "catalog.import.run.create,catalog.import.run.create",
  });
  assert.equal(await duplicateCapability(), null);
});

test("operator browser origin parsing and CORS are explicit and fail closed", async () => {
  assert.equal(operatorWebOriginFromEnvironment({}), null);
  assert.equal(operatorWebOriginFromEnvironment({
    ZAPNA_V5_OPERATOR_WEB_ORIGIN: "https://operator.zapna.test",
  }), "https://operator.zapna.test");
  assert.equal(operatorWebOriginFromEnvironment({
    ZAPNA_V5_OPERATOR_WEB_ORIGIN: "http://127.0.0.1:3107",
  }), "http://127.0.0.1:3107");
  assert.equal(operatorWebOriginFromEnvironment({
    ZAPNA_V5_OPERATOR_WEB_ORIGIN: "http://operator.zapna.test",
  }), null);
  assert.equal(operatorWebOriginFromEnvironment({
    ZAPNA_V5_OPERATOR_WEB_ORIGIN: "https://operator.zapna.test/path",
  }), null);

  const operatorWebOrigin = "https://operator.zapna.test";
  const app = buildApp({
    importModule: createMemoryImportModuleForTest(),
    pilotAuthorityProvider,
    operatorWebOrigin,
  });
  try {
    const preflight = await app.inject({
      method: "OPTIONS",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        origin: operatorWebOrigin,
        "access-control-request-method": "POST",
        "access-control-request-headers":
          "content-type,idempotency-key,x-zapna-file-name",
      },
    });
    assert.equal(preflight.statusCode, 204, preflight.body);
    assert.equal(preflight.headers["access-control-allow-origin"], operatorWebOrigin);
    assert.match(String(preflight.headers["access-control-allow-methods"]), /POST/);

    const disallowedMethod = await app.inject({
      method: "OPTIONS",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        origin: operatorWebOrigin,
        "access-control-request-method": "DELETE",
      },
    });
    assert.equal(disallowedMethod.statusCode, 405, disallowedMethod.body);
    assert.equal(
      disallowedMethod.json().code,
      "import_snapshot.cors_method_not_allowed",
    );

    const disallowedHeader = await app.inject({
      method: "OPTIONS",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        origin: operatorWebOrigin,
        "access-control-request-method": "POST",
        "access-control-request-headers": "content-type,x-zapna-store-id",
      },
    });
    assert.equal(disallowedHeader.statusCode, 403, disallowedHeader.body);
    assert.equal(
      disallowedHeader.json().code,
      "import_snapshot.cors_header_not_allowed",
    );

    const created = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        origin: operatorWebOrigin,
        "content-type": "text/csv",
        "x-zapna-file-name": "cors.csv",
        "idempotency-key": "cors-upload",
      },
      payload: "Item Code,Name\n1001,Milk",
    });
    assert.equal(created.statusCode, 201, created.body);
    assert.equal(created.headers["access-control-allow-origin"], operatorWebOrigin);

    const wrongOrigin = await app.inject({
      method: "GET",
      url: "/api/v1/operator/import-snapshots/current",
      headers: { origin: "https://attacker.example" },
    });
    assert.equal(wrongOrigin.statusCode, 403, wrongOrigin.body);
    assert.equal(wrongOrigin.json().code, "import_snapshot.operator_origin_not_allowed");
  } finally {
    await app.close();
  }

  const missingOriginApp = buildApp({
    importModule: createMemoryImportModuleForTest(),
    pilotAuthorityProvider,
  });
  try {
    const response = await missingOriginApp.inject({
      method: "GET",
      url: "/api/v1/operator/import-snapshots/current",
      headers: { origin: operatorWebOrigin },
    });
    assert.equal(response.statusCode, 503, response.body);
    assert.equal(response.json().code, "import_snapshot.operator_origin_unavailable");
  } finally {
    await missingOriginApp.close();
  }
});

test("upload rejects mismatched file metadata and unsafe XLSX expansion before workbook parsing", async () => {
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const mismatched = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "stock.xlsx",
        "idempotency-key": "mismatch",
      },
      payload: "Item Code,Name\n1001,Milk",
    });
    assert.equal(mismatched.statusCode, 415, mismatched.body);
    assert.equal(mismatched.json().code, "import_snapshot.file_type_mismatch");

    const unsafe = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "bomb.xlsx",
        "idempotency-key": "unsafe-xlsx",
      },
      payload: Buffer.from(declaredZipEntry("xl/workbook.xml", 1, 33 * 1024 * 1024)),
    });
    assert.equal(unsafe.statusCode, 422, unsafe.body);
    assert.equal(unsafe.json().code, "import_snapshot.unsafe_xlsx");
  } finally {
    await app.close();
  }
});

test("snapshot reads never cross the configured server-owned authority", async () => {
  const importModule = createMemoryImportModuleForTest();
  const otherAuthority = {
    ...PILOT_AUTHORITY,
    actorId: "owner:other",
    storeId: "store:other",
    outletId: "outlet:other",
  };
  const other = await importModule.submit({
    authority: otherAuthority,
    fileName: "other.csv",
    contentType: "text/csv",
    idempotencyKey: "other-upload",
    bytes: Buffer.from("Item Code,Name\n9001,Other"),
  });
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const response = await app.inject({
      method: "GET",
      url: `/api/v1/operator/import-snapshots/${other.snapshotId}`,
    });
    assert.equal(response.statusCode, 404, response.body);
    assert.equal(response.json().code, "import_snapshot.not_found");
  } finally {
    await app.close();
  }
});

test("supermarket-scale XLSX stays bounded at HTTP and complete through trusted import-module reads", async () => {
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  const workbook = await readFile(resolve(process.cwd(), "../../fixtures/catalog/40-real-pilot-export.xlsx"));
  try {
    const created = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "40-real-pilot-export.xlsx",
        "idempotency-key": "scale-upload",
      },
      payload: workbook,
    });
    assert.equal(created.statusCode, 201, created.body);
    assert.ok(created.body.length < 10_000, "upload response must stay bounded");
    const snapshotId = created.json().snapshotId as string;

    const selected = await app.inject({
      method: "PUT",
      url: `/api/v1/operator/import-snapshots/${snapshotId}/table-selection`,
      headers: { "content-type": "application/json" },
      payload: {
        expectedVersion: 1,
        sheetName: "FRESH637",
        headerRowNumber: 1,
      },
    });
    assert.equal(selected.statusCode, 200, selected.body);
    assert.ok(selected.body.length < 10_000, "selection response must not return source rows");
    assert.equal(selected.json().selection.counts.detected, 6144);
    assert.equal(
      selected.json().selection.counts.detected,
      selected.json().selection.counts.parseValid +
        selected.json().selection.counts.parserError,
    );

    const mappingInput = await importModule.readMappingInput({
      authority: PILOT_AUTHORITY,
      snapshotId,
      expectedVersion: 2,
      maxRows: 12,
    });
    assert.deepEqual(mappingInput.sourceShape.headers, [
      "Slno",
      "Item Code",
      "Commodity/Item",
      "MRP",
      "Tx%",
      "Quantity",
      "Rate",
      "Stk. Value",
    ]);
    assert.equal(mappingInput.sampleRows.length, 12);
    assert.equal(mappingInput.sampleRows[0]!.sourceRowNumber, 2);
    assert.equal(mappingInput.sampleRows.at(-1)!.sourceRowNumber, 6145);

    const evidence = [];
    for await (const row of importModule.scanSourceEvidence({
      authority: PILOT_AUTHORITY,
      snapshotId,
      expectedVersion: 2,
    })) {
      evidence.push(row);
    }
    assert.equal(evidence.length, 6144);
    assert.equal(evidence[0]!.sourceRowNumber, 2);
    assert.equal(evidence[Math.floor(evidence.length / 2)]!.sourceRowNumber, 3074);
    assert.equal(evidence.at(-1)!.sourceRowNumber, 6145);
  } finally {
    await app.close();
  }
});

const TEST_DATABASE_URL = process.env.ZAPNA_V5_TEST_DATABASE_URL;

test("Postgres supermarket-scale XLSX persists complete bounded evidence through HTTP", {
  skip: !TEST_DATABASE_URL,
}, async () => {
  assert.ok(TEST_DATABASE_URL);
  const suffix = randomUUID();
  const authority = {
    actorId: `owner:scale-test:${suffix}`,
    storeId: `store:scale-test:${suffix}`,
    outletId: `outlet:scale-test:${suffix}`,
    capabilities: [...PILOT_AUTHORITY.capabilities],
  };
  const provider: PilotAuthorityProvider = async () => authority;
  const importModule = createPostgresImportModuleForTest(TEST_DATABASE_URL);
  const app = buildApp({ importModule, pilotAuthorityProvider: provider });
  const workbook = await readFile(resolve(
    process.cwd(),
    "../../fixtures/catalog/40-real-pilot-export.xlsx",
  ));
  try {
    const created = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "40-real-pilot-export.xlsx",
        "idempotency-key": `postgres-scale-${suffix}`,
      },
      payload: workbook,
    });
    assert.equal(created.statusCode, 201, created.body);
    assert.ok(created.body.length < 10_000);
    const snapshotId = created.json().snapshotId as string;

    const selected = await app.inject({
      method: "PUT",
      url: `/api/v1/operator/import-snapshots/${snapshotId}/table-selection`,
      headers: { "content-type": "application/json" },
      payload: {
        expectedVersion: 1,
        sheetName: "FRESH637",
        headerRowNumber: 1,
      },
    });
    assert.equal(selected.statusCode, 200, selected.body);
    assert.ok(selected.body.length < 10_000);
    assert.equal(selected.json().selection.counts.detected, 6144);
    assert.equal(
      selected.json().selection.counts.detected,
      selected.json().selection.counts.parseValid +
        selected.json().selection.counts.parserError,
    );

    const mappingInput = await importModule.readMappingInput({
      authority,
      snapshotId,
      expectedVersion: 2,
      maxRows: 12,
    });
    assert.equal(mappingInput.sampleRows.length, 12);
    assert.equal(mappingInput.sampleRows[0]!.sourceRowNumber, 2);
    assert.equal(mappingInput.sampleRows.at(-1)!.sourceRowNumber, 6145);

    let evidenceCount = 0;
    let firstRow = 0;
    let middleRow = 0;
    let lastRow = 0;
    for await (const row of importModule.scanSourceEvidence({
      authority,
      snapshotId,
      expectedVersion: 2,
    })) {
      evidenceCount += 1;
      if (evidenceCount === 1) firstRow = row.sourceRowNumber;
      if (evidenceCount === 3073) middleRow = row.sourceRowNumber;
      lastRow = row.sourceRowNumber;
    }
    assert.equal(evidenceCount, 6144);
    assert.equal(firstRow, 2);
    assert.equal(middleRow, 3074);
    assert.equal(lastRow, 6145);
  } finally {
    await app.close();
  }
});

test("Postgres Import Snapshot survives API recreation without re-upload", {
  skip: !TEST_DATABASE_URL,
}, async () => {
  assert.ok(TEST_DATABASE_URL);
  const suffix = randomUUID();
  const authority = {
    actorId: `owner:import-test:${suffix}`,
    storeId: `store:import-test:${suffix}`,
    outletId: `outlet:import-test:${suffix}`,
    capabilities: [...PILOT_AUTHORITY.capabilities],
  };
  const provider: PilotAuthorityProvider = async () => authority;

  const firstModule = createPostgresImportModuleForTest(TEST_DATABASE_URL);
  const firstApp = buildApp({ importModule: firstModule, pilotAuthorityProvider: provider });
  let snapshotId: string;
  try {
    const created = await firstApp.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "restart.csv",
        "idempotency-key": "restart-upload",
      },
      payload: "Item Code,Name,Rate\n1001,Milk,27\n1002,Bread,42",
    });
    assert.equal(created.statusCode, 201, created.body);
    snapshotId = created.json().snapshotId;
    const selected = await firstApp.inject({
      method: "PUT",
      url: `/api/v1/operator/import-snapshots/${snapshotId}/table-selection`,
      headers: { "content-type": "application/json" },
      payload: {
        expectedVersion: 1,
        sheetName: "CSV",
        headerRowNumber: 1,
      },
    });
    assert.equal(selected.statusCode, 200, selected.body);
    const lostResponseReplay = await firstApp.inject({
      method: "PUT",
      url: `/api/v1/operator/import-snapshots/${snapshotId}/table-selection`,
      headers: { "content-type": "application/json" },
      payload: {
        expectedVersion: 1,
        sheetName: "CSV",
        headerRowNumber: 1,
      },
    });
    assert.equal(lostResponseReplay.statusCode, 200, lostResponseReplay.body);
    assert.equal(lostResponseReplay.json().version, 2);
  } finally {
    await firstApp.close();
  }

  const secondModule = createPostgresImportModuleForTest(TEST_DATABASE_URL);
  const secondApp = buildApp({ importModule: secondModule, pilotAuthorityProvider: provider });
  try {
    const current = await secondApp.inject({
      method: "GET",
      url: "/api/v1/operator/import-snapshots/current",
    });
    assert.equal(current.statusCode, 200, current.body);
    assert.equal(current.json().snapshotId, snapshotId!);
    assert.equal(current.json().state, "ready_for_mapping");
    assert.deepEqual(current.json().selection.counts, {
      detected: 2,
      parseValid: 2,
      parserError: 0,
    });

    const evidence = [];
    for await (const row of secondModule.scanSourceEvidence({
      authority,
      snapshotId: snapshotId!,
      expectedVersion: 2,
    })) {
      evidence.push(row);
    }
    assert.equal(evidence.length, 2);
  } finally {
    await secondApp.close();
  }
});

function declaredZipEntry(
  name: string,
  compressedSize: number,
  uncompressedSize: number,
): Uint8Array {
  const encoded = new TextEncoder().encode(name);
  const centralSize = 46 + encoded.length;
  const bytes = new Uint8Array(centralSize + 22);
  const view = new DataView(bytes.buffer);
  view.setUint32(0, 0x02014b50, true);
  view.setUint16(10, 8, true);
  view.setUint32(20, compressedSize, true);
  view.setUint32(24, uncompressedSize, true);
  view.setUint16(28, encoded.length, true);
  bytes.set(encoded, 46);
  const end = centralSize;
  view.setUint32(end, 0x06054b50, true);
  view.setUint16(end + 8, 1, true);
  view.setUint16(end + 10, 1, true);
  view.setUint32(end + 12, centralSize, true);
  view.setUint32(end + 16, 0, true);
  return bytes;
}
