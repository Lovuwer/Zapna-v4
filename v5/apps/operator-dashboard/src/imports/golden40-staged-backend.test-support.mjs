import { createHash } from "node:crypto";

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
