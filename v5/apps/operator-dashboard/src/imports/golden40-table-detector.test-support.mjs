import { readFile } from "node:fs/promises";
import { basename } from "node:path";
import { fileURLToPath } from "node:url";

export function createGolden40TableDetector({ JSDOM, detectInventoryTable }) {
  return async function detectGolden40Table(fixtureUrl) {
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
  };
}
