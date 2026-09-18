import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { readFile } from "node:fs/promises";
import test from "node:test";
import { resolve } from "node:path";
import ExcelJS from "exceljs";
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

test("CSV parsing rejects characters after a closing quote without breaking valid quoted fields", async () => {
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const valid = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "quoted.csv",
        "idempotency-key": "quoted-csv-valid",
      },
      payload: [
        "Item Code,Name,Rate",
        '1001,"Milk, toned",27',
        '1002,"Bread ""Brown""",42',
      ].join("\r\n"),
    });
    assert.equal(valid.statusCode, 201, valid.body);
    assert.equal(valid.json().detection.tables[0].detectedRowCount, 2);

    const closesAtEof = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "quoted-eof.csv",
        "idempotency-key": "quoted-csv-eof",
      },
      payload: 'Item Code,Name\n1003,"Curd"',
    });
    assert.equal(closesAtEof.statusCode, 201, closesAtEof.body);
    assert.equal(closesAtEof.json().detection.tables[0].detectedRowCount, 1);

    const malformed = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "malformed.csv",
        "idempotency-key": "quoted-csv-malformed",
      },
      payload: [
        "Item Code,Name,Rate",
        '1001,"Milk"x,27',
      ].join("\n"),
    });
    assert.equal(malformed.statusCode, 422, malformed.body);
    assert.equal(malformed.json().code, "import_snapshot.malformed_csv");

    const unterminated = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "unterminated.csv",
        "idempotency-key": "quoted-csv-unterminated",
      },
      payload: 'Item Code,Name\n1004,"Paneer',
    });
    assert.equal(unterminated.statusCode, 422, unterminated.body);
    assert.equal(unterminated.json().code, "import_snapshot.malformed_csv");
  } finally {
    await app.close();
  }
});

test("CSV parsing enforces row, column, and cell-count limits before later malformed content", async () => {
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const cases = [
      {
        fileName: "too-many-rows.csv",
        idempotencyKey: "csv-row-limit",
        payload: `Item Code,Name\n${"1001,Milk\n".repeat(200_000)}1002,"Milk"x`,
      },
      {
        fileName: "too-many-columns.csv",
        idempotencyKey: "csv-column-limit",
        payload: `${"Header,".repeat(256)}Header\n1002,"Milk"x`,
      },
      {
        fileName: "too-many-cells.csv",
        idempotencyKey: "csv-cell-limit",
        payload: `${(`${",".repeat(255)}\n`).repeat(19_532)}1002,"Milk"x`,
      },
    ] as const;

    for (const testCase of cases) {
      const response = await app.inject({
        method: "POST",
        url: "/api/v1/operator/import-snapshots",
        headers: {
          "content-type": "text/csv",
          "x-zapna-file-name": testCase.fileName,
          "idempotency-key": testCase.idempotencyKey,
        },
        payload: testCase.payload,
      });
      assert.equal(response.statusCode, 422, `${testCase.fileName}: ${response.body}`);
      assert.equal(response.json().code, "import_snapshot.table_too_large");
    }
  } finally {
    await app.close();
  }
});

test("CSV source values containing NUL are rejected before a snapshot is written", async () => {
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "nul-source.csv",
        "idempotency-key": "nul-source",
      },
      payload: "Item Code,Name\n1001,Milk\u0000",
    });
    assert.equal(response.statusCode, 422, response.body);
    assert.equal(response.json().code, "import_snapshot.invalid_source_character");

    const current = await app.inject({
      method: "GET",
      url: "/api/v1/operator/import-snapshots/current",
    });
    assert.equal(current.statusCode, 404, current.body);
    assert.equal(current.json().code, "import_snapshot.not_found");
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

test("XLSX worksheet bounds are enforced before ExcelJS workbook materialization", async () => {
  const oversizedWorksheet = Buffer.from(
    `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>${"<row/>".repeat(200_001)}</sheetData></worksheet>`,
  );
  const bytes = storedZipArchive("xl/worksheets/sheet1.xml", oversizedWorksheet);
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "too-many-xlsx-rows.xlsx",
        "idempotency-key": "too-many-xlsx-rows",
      },
      payload: bytes,
    });

    assert.equal(response.statusCode, 422, response.body);
    assert.equal(response.json().code, "import_snapshot.table_too_large");
  } finally {
    await app.close();
  }
});

test("XLSX workbook bounds reject cumulative worksheet expansion before ExcelJS materialization", async () => {
  const cellHeavyWorksheet = Buffer.from(
    `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="A1"/></row></sheetData><mergeCells><mergeCell ref="A1:IV10000"/></mergeCells></worksheet>`,
  );
  const rowHeavyWorksheet = Buffer.from(
    `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>${"<row/>".repeat(100_001)}</sheetData></worksheet>`,
  );
  const cases = [
    {
      id: "cells",
      worksheet: cellHeavyWorksheet,
    },
    {
      id: "rows",
      worksheet: rowHeavyWorksheet,
    },
  ] as const;

  for (const testCase of cases) {
    const bytes = storedZipArchiveEntries([
      ["xl/worksheets/sheet1.xml", testCase.worksheet],
      ["xl/worksheets/sheet2.xml", testCase.worksheet],
    ]);
    const importModule = createMemoryImportModuleForTest();
    const app = buildApp({ importModule, pilotAuthorityProvider });
    try {
      const response = await app.inject({
        method: "POST",
        url: "/api/v1/operator/import-snapshots",
        headers: {
          "content-type":
            "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
          "x-zapna-file-name": `too-many-workbook-${testCase.id}.xlsx`,
          "idempotency-key": `too-many-workbook-${testCase.id}`,
        },
        payload: bytes,
      });

      assert.equal(response.statusCode, 422, `${testCase.id}: ${response.body}`);
      assert.equal(response.json().code, "import_snapshot.table_too_large");
    } finally {
      await app.close();
    }
  }
});

test("XLSX workbook bounds include sparse row and cell extents before ExcelJS materialization", async () => {
  const sparseRowWorksheet = Buffer.from(
    `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="200000"><c r="A200000"/></row></sheetData></worksheet>`,
  );
  const sparseCellRows = Array.from(
    { length: 10_000 },
    (_, index) => {
      const row = index + 1;
      return `<row r="${row}"><c r="IV${row}"/></row>`;
    },
  ).join("");
  const sparseCellWorksheet = Buffer.from(
    `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>${sparseCellRows}</sheetData></worksheet>`,
  );
  const cases = [
    {
      id: "sparse-rows",
      worksheet: sparseRowWorksheet,
    },
    {
      id: "sparse-cells",
      worksheet: sparseCellWorksheet,
    },
  ] as const;

  for (const testCase of cases) {
    const bytes = storedZipArchiveEntries([
      ["xl/worksheets/sheet1.xml", testCase.worksheet],
      ["xl/worksheets/sheet2.xml", testCase.worksheet],
    ]);
    const importModule = createMemoryImportModuleForTest();
    const app = buildApp({ importModule, pilotAuthorityProvider });
    try {
      const response = await app.inject({
        method: "POST",
        url: "/api/v1/operator/import-snapshots",
        headers: {
          "content-type":
            "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
          "x-zapna-file-name": `too-many-workbook-${testCase.id}.xlsx`,
          "idempotency-key": `too-many-workbook-${testCase.id}`,
        },
        payload: bytes,
      });

      assert.equal(response.statusCode, 422, `${testCase.id}: ${response.body}`);
      assert.equal(response.json().code, "import_snapshot.table_too_large");
    } finally {
      await app.close();
    }
  }
});

test("XLSX worksheet bounds ignore tag-shaped text in XML non-document markup", async () => {
  const cases = [
    {
      id: "comment",
      markup: `<!-- <c r="XFD1"/> -->`,
    },
    {
      id: "cdata",
      markup: `<![CDATA[<c r="XFD1"/>]]>`,
    },
    {
      id: "processing-instruction",
      markup: `<?zapna <c r="XFD1"/>?>`,
    },
  ] as const;

  for (const testCase of cases) {
    const bytes = minimalStoredXlsx(
      `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">${testCase.markup}<sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>Item Code</t></is></c><c r="B1" t="inlineStr"><is><t>Name</t></is></c></row><row r="2"><c r="A2" t="inlineStr"><is><t>1001</t></is></c><c r="B2" t="inlineStr"><is><t>Milk</t></is></c></row></sheetData></worksheet>`,
    );
    const importModule = createMemoryImportModuleForTest();
    const app = buildApp({ importModule, pilotAuthorityProvider });
    try {
      const response = await app.inject({
        method: "POST",
        url: "/api/v1/operator/import-snapshots",
        headers: {
          "content-type":
            "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
          "x-zapna-file-name": `${testCase.id}-markup.xlsx`,
          "idempotency-key": `${testCase.id}-markup`,
        },
        payload: bytes,
      });

      assert.equal(response.statusCode, 201, `${testCase.id}: ${response.body}`);
      assert.equal(response.json().detection.tables[0]?.detectedRowCount, 1);
    } finally {
      await app.close();
    }
  }
});

test("XLSX ZIP end detection ignores EOCD signatures inside the archive comment", async () => {
  const source = new ExcelJS.Workbook();
  const worksheet = source.addWorksheet("Sheet1");
  worksheet.addRow(["Item Code", "Commodity/Item", "MRP", "Quantity", "Rate"]);
  worksheet.addRow(["1001", "Milk", 28, 4, 27]);
  const workbook = Buffer.from(await source.xlsx.writeBuffer());
  const comment = Buffer.alloc(32, 0x41);
  comment.writeUInt32LE(0x06054b50, 0);
  const bytes = withZipComment(workbook, comment);
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "zip-comment-signature.xlsx",
        "idempotency-key": "zip-comment-signature",
      },
      payload: bytes,
    });

    assert.equal(response.statusCode, 201, response.body);
    assert.equal(response.json().detection.tables[0]?.detectedRowCount, 1);
  } finally {
    await app.close();
  }
});

test("XLSX worksheet bounds cannot be bypassed with namespace-prefixed row tags", async () => {
  const oversizedWorksheet = Buffer.from(
    `<?xml version="1.0" encoding="UTF-8"?><x:worksheet xmlns:x="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><x:sheetData>${"<x:row/>".repeat(200_001)}</x:sheetData></x:worksheet>`,
  );
  const bytes = storedZipArchive("xl/worksheets/sheet1.xml", oversizedWorksheet);
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "prefixed-too-many-xlsx-rows.xlsx",
        "idempotency-key": "prefixed-too-many-xlsx-rows",
      },
      payload: bytes,
    });

    assert.equal(response.statusCode, 422, response.body);
    assert.equal(response.json().code, "import_snapshot.table_too_large");
  } finally {
    await app.close();
  }
});

test("XLSX worksheet reference bounds tolerate legal XML whitespace around equals", async () => {
  const cases = [
    {
      id: "sparse-row",
      xml: `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r = "200001"><c r = "A200001"/></row></sheetData></worksheet>`,
    },
    {
      id: "wide-cell",
      xml: `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r = "1"><c r = "AAA1"/></row></sheetData></worksheet>`,
    },
  ] as const;

  for (const testCase of cases) {
    const bytes = storedZipArchive(
      "xl/worksheets/sheet1.xml",
      Buffer.from(testCase.xml),
    );
    const importModule = createMemoryImportModuleForTest();
    const app = buildApp({ importModule, pilotAuthorityProvider });
    try {
      const response = await app.inject({
        method: "POST",
        url: "/api/v1/operator/import-snapshots",
        headers: {
          "content-type":
            "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
          "x-zapna-file-name": `${testCase.id}.xlsx`,
          "idempotency-key": `xlsx-ref-${testCase.id}`,
        },
        payload: bytes,
      });
      assert.equal(response.statusCode, 422, `${testCase.id}: ${response.body}`);
      assert.equal(response.json().code, "import_snapshot.table_too_large");
    } finally {
      await app.close();
    }
  }
});

test("XLSX worksheet reference bounds decode XML character references before loading", async () => {
  const cases = [
    {
      id: "encoded-row",
      xml: `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="20000&#49;"><c r="A20000&#49;"/></row></sheetData></worksheet>`,
    },
    {
      id: "encoded-column",
      xml: `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="AA&#x41;1"/></row></sheetData></worksheet>`,
    },
  ] as const;

  for (const testCase of cases) {
    const bytes = storedZipArchive(
      "xl/worksheets/sheet1.xml",
      Buffer.from(testCase.xml),
    );
    const importModule = createMemoryImportModuleForTest();
    const app = buildApp({ importModule, pilotAuthorityProvider });
    try {
      const response = await app.inject({
        method: "POST",
        url: "/api/v1/operator/import-snapshots",
        headers: {
          "content-type":
            "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
          "x-zapna-file-name": `${testCase.id}.xlsx`,
          "idempotency-key": `xlsx-ref-${testCase.id}`,
        },
        payload: bytes,
      });
      assert.equal(response.statusCode, 422, `${testCase.id}: ${response.body}`);
      assert.equal(response.json().code, "import_snapshot.table_too_large");
    } finally {
      await app.close();
    }
  }
});

test("XLSX row bounds follow ExcelJS parseInt semantics before loading", async () => {
  const cases = [
    { id: "leading-space", rowReference: " 200001" },
    { id: "leading-plus", rowReference: "+200001" },
    { id: "numeric-prefix", rowReference: "200001ignored" },
  ] as const;

  for (const testCase of cases) {
    const xml = `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="${testCase.rowReference}"><c r="A1"/></row></sheetData></worksheet>`;
    const bytes = storedZipArchive("xl/worksheets/sheet1.xml", Buffer.from(xml));
    const importModule = createMemoryImportModuleForTest();
    const app = buildApp({ importModule, pilotAuthorityProvider });
    try {
      const response = await app.inject({
        method: "POST",
        url: "/api/v1/operator/import-snapshots",
        headers: {
          "content-type":
            "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
          "x-zapna-file-name": `${testCase.id}.xlsx`,
          "idempotency-key": `xlsx-row-${testCase.id}`,
        },
        payload: bytes,
      });
      assert.equal(response.statusCode, 422, `${testCase.id}: ${response.body}`);
      assert.equal(response.json().code, "import_snapshot.table_too_large");
    } finally {
      await app.close();
    }
  }
});

test("XLSX worksheet reference bounds ignore greater-than signs inside quoted attributes", async () => {
  const xml = `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row probe=">" r="200001"><c r="A200001"/></row></sheetData></worksheet>`;
  const bytes = storedZipArchive("xl/worksheets/sheet1.xml", Buffer.from(xml));
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "quoted-greater-than.xlsx",
        "idempotency-key": "quoted-greater-than",
      },
      payload: bytes,
    });
    assert.equal(response.statusCode, 422, response.body);
    assert.equal(response.json().code, "import_snapshot.table_too_large");
  } finally {
    await app.close();
  }
});

test("XLSX merge ranges are bounded before ExcelJS expands merged cells", async () => {
  const cases = [
    {
      id: "merged-row-limit",
      xml: `<?xml version="1.0" encoding="UTF-8"?><x:worksheet xmlns:x="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><x:sheetData><x:row r="1"><x:c r="A1"/></x:row></x:sheetData><x:mergeCells><x:mergeCell probe=">" ref = "A1:A20000&#49;"/></x:mergeCells></x:worksheet>`,
    },
    {
      id: "merged-cell-budget",
      xml: `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="A1"/></row></sheetData><mergeCells><mergeCell ref="A1:IV20000"/></mergeCells></worksheet>`,
    },
    {
      id: "merged-extra-segment",
      xml: `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="A1"/></row></sheetData><mergeCells><mergeCell ref="A1:A200001:ignored"/></mergeCells></worksheet>`,
    },
  ] as const;

  for (const testCase of cases) {
    const bytes = storedZipArchive(
      "xl/worksheets/sheet1.xml",
      Buffer.from(testCase.xml),
    );
    const importModule = createMemoryImportModuleForTest();
    const app = buildApp({ importModule, pilotAuthorityProvider });
    try {
      const response = await app.inject({
        method: "POST",
        url: "/api/v1/operator/import-snapshots",
        headers: {
          "content-type":
            "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
          "x-zapna-file-name": `${testCase.id}.xlsx`,
          "idempotency-key": `xlsx-${testCase.id}`,
        },
        payload: bytes,
      });
      assert.equal(response.statusCode, 422, `${testCase.id}: ${response.body}`);
      assert.equal(response.json().code, "import_snapshot.table_too_large");
    } finally {
      await app.close();
    }
  }
});

test("XLSX column definition ranges are bounded before ExcelJS expands columns", async () => {
  const xml = `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><cols><col min="1" max="100000" width="10"/></cols><sheetData><row r="1"><c r="A1"><v>1001</v></c></row><row r="2"><c r="A2"><v>1002</v></c></row></sheetData></worksheet>`;
  const bytes = storedZipArchive("xl/worksheets/sheet1.xml", Buffer.from(xml));
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "oversized-column-definition.xlsx",
        "idempotency-key": "oversized-column-definition",
      },
      payload: bytes,
    });
    assert.equal(response.statusCode, 422, response.body);
    assert.equal(response.json().code, "import_snapshot.table_too_large");
  } finally {
    await app.close();
  }
});

test("XLSX trailing blank cells remain empty values instead of parser errors", async () => {
  const workbook = new ExcelJS.Workbook();
  const stock = workbook.addWorksheet("Stock");
  stock.addRow(["Item Code", "Name", "Rate", "Quantity"]);
  stock.addRow(["1001", "Milk", "27"]);
  const bytes = Buffer.from(await workbook.xlsx.writeBuffer());
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const created = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "optional-trailing-cell.xlsx",
        "idempotency-key": "optional-trailing-cell",
      },
      payload: bytes,
    });
    assert.equal(created.statusCode, 201, created.body);

    const selected = await app.inject({
      method: "PUT",
      url: `/api/v1/operator/import-snapshots/${created.json().snapshotId}/table-selection`,
      headers: { "content-type": "application/json" },
      payload: {
        expectedVersion: 1,
        sheetName: "Stock",
        headerRowNumber: 1,
      },
    });
    assert.equal(selected.statusCode, 200, selected.body);
    assert.deepEqual(selected.json().selection.counts, {
      detected: 1,
      parseValid: 1,
      parserError: 0,
    });

    const evidence = [];
    for await (const row of importModule.scanSourceEvidence({
      authority: PILOT_AUTHORITY,
      snapshotId: created.json().snapshotId,
      expectedVersion: 2,
    })) evidence.push(row);
    assert.deepEqual(evidence[0]?.values, ["1001", "Milk", "27"]);
    assert.deepEqual(evidence[0]?.issues, []);
  } finally {
    await app.close();
  }
});

test("XLSX detection ignores non-table worksheets when another sheet has a stock table", async () => {
  const workbook = new ExcelJS.Workbook();
  const cover = workbook.addWorksheet("Instructions");
  cover.addRow(["Inventory export"]);
  cover.addRow(["Generated by Example ERP"]);
  cover.addRow(["Open the Stock sheet to review inventory"]);
  const stock = workbook.addWorksheet("Stock");
  stock.addRow(["Item Code", "Name", "Price", "Quantity"]);
  stock.addRow(["1001", "Milk", "27", "12"]);
  stock.addRow(["1002", "Bread", "42", "7"]);
  const bytes = Buffer.from(await workbook.xlsx.writeBuffer());

  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "stock-with-cover.xlsx",
        "idempotency-key": "stock-with-cover",
      },
      payload: bytes,
    });

    assert.equal(response.statusCode, 201, response.body);
    assert.deepEqual(response.json().detection.tables, [{
      sheetName: "Stock",
      suggestedHeaderRowNumber: 1,
      headers: ["Item Code", "Name", "Price", "Quantity"],
      detectedRowCount: 2,
    }]);
    assert.equal(response.json().detection.suggestedSheetName, "Stock");
    assert.equal(response.json().detection.ambiguous, false);

    const forgedIgnoredSheetSelection = await app.inject({
      method: "PUT",
      url:
        `/api/v1/operator/import-snapshots/${response.json().snapshotId}/table-selection`,
      headers: { "content-type": "application/json" },
      payload: {
        expectedVersion: 1,
        sheetName: "Instructions",
        headerRowNumber: 1,
      },
    });
    assert.equal(
      forgedIgnoredSheetSelection.statusCode,
      422,
      forgedIgnoredSheetSelection.body,
    );
    assert.equal(
      forgedIgnoredSheetSelection.json().code,
      "import_snapshot.table_not_found",
    );
  } finally {
    await app.close();
  }
});

test("XLSX detection keeps ambiguity when two worksheets are valid table candidates", async () => {
  const workbook = new ExcelJS.Workbook();
  for (const sheetName of ["Store A", "Store B"]) {
    const sheet = workbook.addWorksheet(sheetName);
    sheet.addRow(["Item Code", "Name", "Price", "Quantity"]);
    sheet.addRow(["1001", "Milk", "27", "12"]);
    sheet.addRow(["1002", "Bread", "42", "7"]);
  }
  const bytes = Buffer.from(await workbook.xlsx.writeBuffer());

  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "ambiguous-stock.xlsx",
        "idempotency-key": "ambiguous-stock",
      },
      payload: bytes,
    });
    assert.equal(response.statusCode, 201, response.body);
    assert.deepEqual(
      response.json().detection.tables.map(
        (table: { sheetName: string }) => table.sheetName,
      ),
      ["Store A", "Store B"],
    );
    assert.equal(response.json().detection.suggestedSheetName, null);
    assert.equal(response.json().detection.ambiguous, true);
  } finally {
    await app.close();
  }
});

test("XLSX detection ignores a recognizable header-only template beside populated stock", async () => {
  const workbook = new ExcelJS.Workbook();
  workbook.addWorksheet("Template").addRow(["Item Code", "Name", "Price", "Quantity"]);
  const stock = workbook.addWorksheet("Stock");
  stock.addRow(["Item Code", "Name", "Price", "Quantity"]);
  stock.addRow(["1001", "Milk", "27", "12"]);
  stock.addRow(["1002", "Bread", "42", "7"]);
  const bytes = Buffer.from(await workbook.xlsx.writeBuffer());

  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "template-and-stock.xlsx",
        "idempotency-key": "template-and-stock",
      },
      payload: bytes,
    });
    assert.equal(response.statusCode, 201, response.body);
    assert.deepEqual(response.json().detection.tables, [{
      sheetName: "Stock",
      suggestedHeaderRowNumber: 1,
      headers: ["Item Code", "Name", "Price", "Quantity"],
      detectedRowCount: 2,
    }]);
    assert.equal(response.json().detection.suggestedSheetName, "Stock");
    assert.equal(response.json().detection.ambiguous, false);
  } finally {
    await app.close();
  }
});

test("XLSX detection rejects a workbook containing only a recognizable header template", async () => {
  const workbook = new ExcelJS.Workbook();
  workbook.addWorksheet("Template").addRow(["Item Code", "Name", "Price", "Quantity"]);
  const bytes = Buffer.from(await workbook.xlsx.writeBuffer());

  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "header-only.xlsx",
        "idempotency-key": "header-only",
      },
      payload: bytes,
    });
    assert.equal(response.statusCode, 422, response.body);
    assert.equal(response.json().code, "import_snapshot.no_table_detected");
  } finally {
    await app.close();
  }
});

test("Unicode upload filename metadata decodes to exact durable provenance and stays idempotent", async () => {
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  const fileName = "किराना.xlsx";
  const encoded = "zapna-utf8/%E0%A4%95%E0%A4%BF%E0%A4%B0%E0%A4%BE%E0%A4%A8%E0%A4%BE.xlsx";
  const workbook = new ExcelJS.Workbook();
  const stock = workbook.addWorksheet("Stock");
  stock.addRow(["Item Code", "Name", "Price"]);
  stock.addRow(["1001", "Milk", "27"]);
  const bytes = Buffer.from(await workbook.xlsx.writeBuffer());
  try {
    const first = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": encoded,
        "idempotency-key": "unicode-file",
      },
      payload: bytes,
    });
    assert.equal(first.statusCode, 201, first.body);
    assert.equal(first.json().file.name, fileName);

    const retry = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": encoded,
        "idempotency-key": "unicode-file",
      },
      payload: bytes,
    });
    assert.equal(retry.statusCode, 201, retry.body);
    assert.equal(retry.json().snapshotId, first.json().snapshotId);
    assert.equal(retry.json().file.name, fileName);

    const rawAsciiPrefixLikeName = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "UTF-8''stock.xlsx",
        "idempotency-key": "raw-ascii-prefix-like-file",
      },
      payload: bytes,
    });
    assert.equal(rawAsciiPrefixLikeName.statusCode, 201, rawAsciiPrefixLikeName.body);
    assert.equal(rawAsciiPrefixLikeName.json().file.name, "UTF-8''stock.xlsx");

    const encodedPath = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "zapna-utf8/..%2Fstock.xlsx",
        "idempotency-key": "unicode-path",
      },
      payload: bytes,
    });
    assert.equal(encodedPath.statusCode, 400, encodedPath.body);
    assert.equal(encodedPath.json().code, "import_snapshot.upload_metadata_invalid");

    const malformedEncoding = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "zapna-utf8/%E0%A4.xlsx",
        "idempotency-key": "unicode-malformed",
      },
      payload: bytes,
    });
    assert.equal(malformedEncoding.statusCode, 400, malformedEncoding.body);
    assert.equal(malformedEncoding.json().code, "import_snapshot.upload_metadata_invalid");
  } finally {
    await app.close();
  }
});

test("XLSX detection rejects a workbook only when no worksheet has a detectable table", async () => {
  const workbook = new ExcelJS.Workbook();
  workbook.addWorksheet("Cover").addRow(["Inventory export"]);
  workbook.addWorksheet("Instructions").addRow(["Read these instructions"]);
  const bytes = Buffer.from(await workbook.xlsx.writeBuffer());

  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "no-stock-table.xlsx",
        "idempotency-key": "no-stock-table",
      },
      payload: bytes,
    });
    assert.equal(response.statusCode, 422, response.body);
    assert.equal(response.json().code, "import_snapshot.no_table_detected");
  } finally {
    await app.close();
  }
});

test("valid CSV may begin with PK while a real XLSX mislabeled as CSV is rejected", async () => {
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const validCsv = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "pk-header.csv",
        "idempotency-key": "pk-header",
      },
      payload: "PK,Name,Price\n1001,Milk,27\n1002,Bread,42",
    });
    assert.equal(validCsv.statusCode, 201, validCsv.body);
    assert.deepEqual(validCsv.json().detection.tables[0].headers, [
      "PK",
      "Name",
      "Price",
    ]);

    const workbook = new ExcelJS.Workbook();
    const stock = workbook.addWorksheet("Stock");
    stock.addRow(["Item Code", "Name", "Price"]);
    stock.addRow(["1001", "Milk", "27"]);
    const xlsx = Buffer.from(await workbook.xlsx.writeBuffer());
    const mislabeled = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "fake.csv",
        "idempotency-key": "xlsx-as-csv",
      },
      payload: xlsx,
    });
    assert.equal(mislabeled.statusCode, 415, mislabeled.body);
    assert.equal(mislabeled.json().code, "import_snapshot.file_type_mismatch");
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

test("table preview reads the operator-selected header from stored source bytes without mutating the snapshot", async () => {
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const created = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "preview.csv",
        "idempotency-key": "preview-selected-header",
      },
      payload: [
        "Item Code,Name,MRP,Quantity",
        "Store SKU,Item Name,Price,Stock",
        "1001,Milk,30,4",
      ].join("\n"),
    });
    assert.equal(created.statusCode, 201, created.body);
    const snapshotId = created.json().snapshotId as string;
    assert.deepEqual(created.json().detection.tables[0].headers, [
      "Item Code",
      "Name",
      "MRP",
      "Quantity",
    ]);

    const preview = await app.inject({
      method: "GET",
      url: `/api/v1/operator/import-snapshots/${snapshotId}/table-preview?expectedVersion=1&sheetName=CSV&headerRowNumber=2`,
    });
    assert.equal(preview.statusCode, 200, preview.body);
    assert.deepEqual(preview.json(), {
      sheetName: "CSV",
      headerRowNumber: 2,
      headers: ["Store SKU", "Item Name", "Price", "Stock"],
      detectedRowCount: 1,
    });

    const invalidPreview = await app.inject({
      method: "GET",
      url: `/api/v1/operator/import-snapshots/${snapshotId}/table-preview?expectedVersion=1&sheetName=CSV&headerRowNumber=3`,
    });
    assert.equal(invalidPreview.statusCode, 422, invalidPreview.body);
    assert.equal(invalidPreview.json().code, "import_snapshot.invalid_header_row");

    const current = await app.inject({
      method: "GET",
      url: "/api/v1/operator/import-snapshots/current",
    });
    assert.equal(current.statusCode, 200, current.body);
    assert.equal(current.json().snapshotId, snapshotId);
    assert.equal(current.json().version, 1);
    assert.equal(current.json().state, "awaiting_table_selection");
    assert.equal(current.json().selection, undefined);
  } finally {
    await app.close();
  }
});

test("table selection rejects a header row that leaves no source evidence and remains recoverable", async () => {
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const created = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type": "text/csv",
        "x-zapna-file-name": "header-correction.csv",
        "idempotency-key": "header-correction",
      },
      payload: [
        "Report generated 2026-09-17",
        "Item Code,Name,Rate",
        "1001,Milk,27",
        "1002,Bread",
      ].join("\n"),
    });
    assert.equal(created.statusCode, 201, created.body);
    const snapshotId = created.json().snapshotId as string;
    assert.equal(created.json().version, 1);
    assert.equal(created.json().state, "awaiting_table_selection");

    const emptySelection = await app.inject({
      method: "PUT",
      url: `/api/v1/operator/import-snapshots/${snapshotId}/table-selection`,
      headers: { "content-type": "application/json" },
      payload: { expectedVersion: 1, sheetName: "CSV", headerRowNumber: 4 },
    });
    assert.equal(emptySelection.statusCode, 422, emptySelection.body);
    assert.equal(emptySelection.json().code, "import_snapshot.invalid_header_row");

    const current = await app.inject({
      method: "GET",
      url: "/api/v1/operator/import-snapshots/current",
    });
    assert.equal(current.statusCode, 200, current.body);
    assert.equal(current.json().snapshotId, snapshotId);
    assert.equal(current.json().version, 1);
    assert.equal(current.json().state, "awaiting_table_selection");
    assert.equal(current.json().selection, undefined);

    const corrected = await app.inject({
      method: "PUT",
      url: `/api/v1/operator/import-snapshots/${snapshotId}/table-selection`,
      headers: { "content-type": "application/json" },
      payload: { expectedVersion: 1, sheetName: "CSV", headerRowNumber: 2 },
    });
    assert.equal(corrected.statusCode, 200, corrected.body);
    assert.equal(corrected.json().version, 2);
    assert.equal(corrected.json().state, "ready_for_mapping");
    assert.deepEqual(corrected.json().selection.counts, {
      detected: 2,
      parseValid: 1,
      parserError: 1,
    });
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

test("upload accepts bounded XLSX entries even when repetition compresses beyond 20 to 1", async () => {
  const workbook = new ExcelJS.Workbook();
  const stock = workbook.addWorksheet("Stock");
  stock.addRow(["Item Code", "Name", "Description", "Quantity"]);
  for (let index = 1; index <= 1_000; index += 1) {
    stock.addRow([
      String(1_000 + index),
      "Milk",
      `${"A".repeat(500)}${index}`,
      String(index),
    ]);
  }
  const bytes = Buffer.from(await workbook.xlsx.writeBuffer());
  const importModule = createMemoryImportModuleForTest();
  const app = buildApp({ importModule, pilotAuthorityProvider });
  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/operator/import-snapshots",
      headers: {
        "content-type":
          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "x-zapna-file-name": "high-compression.xlsx",
        "idempotency-key": "high-compression-xlsx",
      },
      payload: bytes,
    });

    assert.equal(response.statusCode, 201, response.body);
    assert.equal(response.json().detection.tables[0]?.detectedRowCount, 1_000);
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

    const materialized = await importModule.materializeSourceSkus({
      authority: PILOT_AUTHORITY,
      snapshotId,
      expectedVersion: 2,
      mappingProfile: {
        mappingProfileId: "mapping-profile-scale",
        profileVersion: 1,
        confirmationState: "human_confirmed",
        importSnapshot: {
          snapshotId,
          version: 2,
          sourceShapeHash: selected.json().selection.sourceShapeHash as string,
        },
        sourceShape: {
          sheetName: "FRESH637",
          headerRowNumber: 1,
          headers: mappingInput.sourceShape.headers,
        },
        sourceProductIdentity: {
          sourceHeader: "Item Code",
          mappedFact: "item_code",
        },
        mappings: [
          { sourceHeader: "Slno", targetField: null, ignored: true },
          { sourceHeader: "Item Code", targetField: "item_code", ignored: false },
          { sourceHeader: "Commodity/Item", targetField: "display_name", ignored: false },
          { sourceHeader: "MRP", targetField: "mrp_paise", ignored: false },
          { sourceHeader: "Tx%", targetField: null, ignored: true },
          { sourceHeader: "Quantity", targetField: "stock_quantity", ignored: false },
          { sourceHeader: "Rate", targetField: "selling_price_paise", ignored: false },
          { sourceHeader: "Stk. Value", targetField: null, ignored: true },
        ],
      },
    });
    assert.equal(materialized.rows.length, 6144);
    assert.equal(materialized.summary.total, 6144);
    assert.equal(materialized.reconciliation.detected, 6144);
    assert.equal(materialized.reconciliation.materialized, 6144);
    assert.equal(
      materialized.reconciliation.ready + materialized.reconciliation.errors,
      6144,
    );
    assert.equal(materialized.rows[0]!.sourceRowNumber, 2);
    assert.equal(
      materialized.rows[Math.floor(materialized.rows.length / 2)]!.sourceRowNumber,
      3074,
    );
    assert.equal(materialized.rows.at(-1)!.sourceRowNumber, 6145);
    assert.equal(
      materialized.rows[0]!.sourceFacts.sourceProductIdentity,
      evidence[0]!.values[1],
    );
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

    const preview = await app.inject({
      method: "GET",
      url: `/api/v1/operator/import-snapshots/${snapshotId}/table-preview?expectedVersion=1&sheetName=FRESH637&headerRowNumber=1`,
    });
    assert.equal(preview.statusCode, 200, preview.body);
    assert.deepEqual(preview.json().headers, [
      "Slno",
      "Item Code",
      "Commodity/Item",
      "MRP",
      "Tx%",
      "Quantity",
      "Rate",
      "Stk. Value",
    ]);
    assert.equal(preview.json().detectedRowCount, 6144);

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

function storedZipArchive(name: string, payload: Buffer): Buffer {
  return storedZipArchiveEntries([[name, payload]]);
}

function minimalStoredXlsx(worksheetXml: string): Buffer {
  return storedZipArchiveEntries([
    [
      "[Content_Types].xml",
      Buffer.from(
        `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`,
      ),
    ],
    [
      "_rels/.rels",
      Buffer.from(
        `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
      ),
    ],
    [
      "xl/workbook.xml",
      Buffer.from(
        `<?xml version="1.0" encoding="UTF-8"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Sheet1" sheetId="1" r:id="rId1"/></sheets></workbook>`,
      ),
    ],
    [
      "xl/_rels/workbook.xml.rels",
      Buffer.from(
        `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`,
      ),
    ],
    ["xl/worksheets/sheet1.xml", Buffer.from(worksheetXml)],
  ]);
}

function withZipComment(archive: Buffer, comment: Buffer): Buffer {
  assert.ok(comment.length <= 0xffff);
  const endOffset = archive.length - 22;
  assert.equal(archive.readUInt32LE(endOffset), 0x06054b50);
  assert.equal(archive.readUInt16LE(endOffset + 20), 0);
  const bytes = Buffer.concat([archive, comment]);
  bytes.writeUInt16LE(comment.length, endOffset + 20);
  return bytes;
}

function storedZipArchiveEntries(
  entries: readonly (readonly [name: string, payload: Buffer])[],
): Buffer {
  const encodedEntries = entries.map(([name, payload]) => ({
    name: Buffer.from(name, "utf8"),
    payload,
  }));
  const localSize = encodedEntries.reduce(
    (total, entry) => total + 30 + entry.name.length + entry.payload.length,
    0,
  );
  const centralSize = encodedEntries.reduce(
    (total, entry) => total + 46 + entry.name.length,
    0,
  );
  const bytes = Buffer.alloc(localSize + centralSize + 22);
  const localOffsets: number[] = [];
  let offset = 0;

  for (const entry of encodedEntries) {
    localOffsets.push(offset);
    bytes.writeUInt32LE(0x04034b50, offset);
    bytes.writeUInt16LE(20, offset + 4);
    bytes.writeUInt16LE(0, offset + 6);
    bytes.writeUInt16LE(0, offset + 8);
    bytes.writeUInt32LE(0, offset + 14);
    bytes.writeUInt32LE(entry.payload.length, offset + 18);
    bytes.writeUInt32LE(entry.payload.length, offset + 22);
    bytes.writeUInt16LE(entry.name.length, offset + 26);
    bytes.writeUInt16LE(0, offset + 28);
    entry.name.copy(bytes, offset + 30);
    entry.payload.copy(bytes, offset + 30 + entry.name.length);
    offset += 30 + entry.name.length + entry.payload.length;
  }

  const centralOffset = offset;
  for (let index = 0; index < encodedEntries.length; index += 1) {
    const entry = encodedEntries[index]!;
    bytes.writeUInt32LE(0x02014b50, offset);
    bytes.writeUInt16LE(20, offset + 4);
    bytes.writeUInt16LE(20, offset + 6);
    bytes.writeUInt16LE(0, offset + 8);
    bytes.writeUInt16LE(0, offset + 10);
    bytes.writeUInt32LE(0, offset + 16);
    bytes.writeUInt32LE(entry.payload.length, offset + 20);
    bytes.writeUInt32LE(entry.payload.length, offset + 24);
    bytes.writeUInt16LE(entry.name.length, offset + 28);
    bytes.writeUInt16LE(0, offset + 30);
    bytes.writeUInt16LE(0, offset + 32);
    bytes.writeUInt16LE(0, offset + 34);
    bytes.writeUInt16LE(0, offset + 36);
    bytes.writeUInt32LE(0, offset + 38);
    bytes.writeUInt32LE(localOffsets[index]!, offset + 42);
    entry.name.copy(bytes, offset + 46);
    offset += 46 + entry.name.length;
  }

  bytes.writeUInt32LE(0x06054b50, offset);
  bytes.writeUInt16LE(0, offset + 4);
  bytes.writeUInt16LE(0, offset + 6);
  bytes.writeUInt16LE(encodedEntries.length, offset + 8);
  bytes.writeUInt16LE(encodedEntries.length, offset + 10);
  bytes.writeUInt32LE(centralSize, offset + 12);
  bytes.writeUInt32LE(centralOffset, offset + 16);
  bytes.writeUInt16LE(0, offset + 20);
  return bytes;
}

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
