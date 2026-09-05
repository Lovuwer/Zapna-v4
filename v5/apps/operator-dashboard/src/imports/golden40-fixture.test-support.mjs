import { createHash } from "node:crypto";
import { readFile } from "node:fs/promises";
import { basename } from "node:path";
import { fileURLToPath } from "node:url";
import { JSDOM } from "jsdom";
import { detectInventoryTable } from "./inventory-table-detector.ts";

export async function detectGolden40Table(fixtureUrl) {
  const bytes = await readFile(fixtureUrl);
  const dom = new JSDOM("");
  const browserGlobals = ["DOMParser", "FileReader", "File", "Blob"];
  const previous = new Map(
    browserGlobals.map((key) => [key, Object.getOwnPropertyDescriptor(globalThis, key)]),
  );

  try {
    Object.defineProperties(globalThis, {
      DOMParser: { configurable: true, writable: true, value: dom.window.DOMParser },
      FileReader: { configurable: true, writable: true, value: dom.window.FileReader },
      File: { configurable: true, writable: true, value: dom.window.File },
      Blob: { configurable: true, writable: true, value: dom.window.Blob },
    });
    const file = new dom.window.File(
      [bytes],
      basename(fileURLToPath(fixtureUrl)),
      { type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" },
    );
    const detection = await detectInventoryTable(file);
    if (detection.sourceType !== "xlsx" || detection.selectedSheetIndex === null || detection.ambiguous) {
      throw new Error("Golden 40 XLSX did not resolve to one unambiguous inventory table.");
    }
    const sheet = detection.sheets[detection.selectedSheetIndex];
    if (!sheet) throw new Error("Golden 40 XLSX selected an unavailable worksheet.");
    const headerRowNumber = sheet.detectedHeaderRowIndex + 1;
    const headers = sheet.rows[sheet.detectedHeaderRowIndex];
    if (!headers) throw new Error("Golden 40 XLSX did not contain its detected header row.");
    const rows = sheet.rows
      .slice(sheet.detectedHeaderRowIndex + 1)
      .filter((row) => row.some((cell) => cell.trim().length > 0));
    return {
      sourceType: "xlsx",
      sheetName: sheet.name,
      headerRowNumber,
      headers: [...headers],
      rows: rows.map((row) => [...row]),
    };
  } finally {
    for (const key of browserGlobals) {
      const descriptor = previous.get(key);
      if (descriptor) Object.defineProperty(globalThis, key, descriptor);
      else Reflect.deleteProperty(globalThis, key);
    }
    dom.window.close();
  }
}

export function detectedGolden40Backend(input) {
  return detectedGolden40SnapshotsBackend({
    scope: input.scope,
    snapshots: new Map([
      [input.parseRunId, {
        table: input.table,
        parseRunVersion: input.parseRunVersion,
        createdAt: input.createdAt,
      }],
    ]),
  });
}

export function detectedGolden40SnapshotsBackend(input) {
  return {
    readParseRunSummary: async ({ parseRunId, storeId, outletId }) => {
      requireScope(input.scope, storeId, outletId);
      const snapshot = input.snapshots.get(parseRunId);
      if (!snapshot) throw new Error(`Unexpected Golden 40 parse run ${parseRunId}`);
      return {
        ok: true,
        data: {
          parseRunId,
          version: snapshot.parseRunVersion,
          state: "staged",
          stagedRowCount: snapshot.table.rows.length,
          createdAt: snapshot.createdAt ?? "2026-08-31T00:00:00.000Z",
        },
      };
    },
    listParseRows: async ({ parseRunId, storeId, outletId, pageSize, cursor }) => {
      requireScope(input.scope, storeId, outletId);
      const snapshot = input.snapshots.get(parseRunId);
      if (!snapshot) throw new Error(`Unexpected Golden 40 parse run ${parseRunId}`);
      const offset = cursor === undefined ? 0 : Number(cursor);
      if (!Number.isSafeInteger(offset) || offset < 0 || offset > snapshot.table.rows.length) {
        throw new Error(`Unexpected Golden 40 staged cursor ${String(cursor)}`);
      }
      const rows = snapshot.table.rows.slice(offset, offset + pageSize);
      const nextOffset = offset + rows.length;
      return {
        ok: true,
        data: {
          items: rows.map((values, index) => stagedRow(snapshot.table, values, offset + index)),
          ...(nextOffset < snapshot.table.rows.length ? { nextCursor: String(nextOffset) } : {}),
        },
      };
    },
  };
}

function stagedRow(table, values, rowIndex) {
  const rawValues = Object.fromEntries(
    table.headers.map((_, columnIndex) => [`column:${columnIndex + 1}`, values[columnIndex] ?? ""]),
  );
  return {
    stagedRowId: `golden40-row-${rowIndex + 1}`,
    sourceSheetName: table.sheetName,
    sourceColumns: table.headers,
    rowNumber: table.headerRowNumber + rowIndex + 1,
    rowHash: createHash("sha256").update(JSON.stringify(rawValues)).digest("hex"),
    normalizedValues: rawValues,
    rawValues,
    issueCodes: [],
  };
}

function requireScope(scope, storeId, outletId) {
  if (storeId !== scope.storeId || outletId !== scope.outletId) {
    throw new Error(`Unexpected Golden 40 staged scope ${storeId}/${outletId}`);
  }
}