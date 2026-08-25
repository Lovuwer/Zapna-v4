export type InventoryTableSheet = Readonly<{
  name: string;
  rows: readonly (readonly string[])[];
  detectedHeaderRowIndex: number;
  score: number;
}>;

export type InventoryTableDetection = Readonly<{
  sourceType: "csv" | "xlsx";
  sheets: readonly InventoryTableSheet[];
  selectedSheetIndex: number | null;
  ambiguous: boolean;
}>;

const HEADER_SCAN_LIMIT = 25;
const PREVIEW_ROW_LIMIT = 12;

const knownHeaders = new Set([
  "itemcode",
  "barcode",
  "itemname",
  "mrp",
  "sellingprice",
  "closingstock",
  "group",
  "sku",
  "title",
  "price",
  "stock",
  "product",
  "productname",
  "description",
  "specifications",
  "category",
  "qty",
  "quantity"
]);

export async function detectInventoryTable(file: File): Promise<InventoryTableDetection> {
  const extension = file.name.toLowerCase().split(".").pop();
  if (extension === "csv" || file.type === "text/csv") {
    const rows = parseCsv(await readFileAsText(file));
    const sheet = analyzeSheet("CSV", rows);
    return {
      sourceType: "csv",
      sheets: [sheet],
      selectedSheetIndex: 0,
      ambiguous: false
    };
  }

  throw new Error("Only CSV table detection is available for this source.");
}

export function dataRowBounds(sheet: InventoryTableSheet, headerRowIndex: number): Readonly<{ start: number; end: number }> {
  const start = headerRowIndex + 1;
  let end = start;
  for (let index = start; index < sheet.rows.length; index += 1) {
    if (sheet.rows[index]?.some((cell) => cell.trim().length > 0)) end = index;
  }
  return { start, end };
}

export function previewRows(sheet: InventoryTableSheet): readonly (readonly string[])[] {
  return sheet.rows.slice(0, PREVIEW_ROW_LIMIT);
}

function analyzeSheet(name: string, rows: readonly (readonly string[])[]): InventoryTableSheet {
  const candidates = rows.slice(0, HEADER_SCAN_LIMIT).map((row, index) => ({
    index,
    score: scoreHeaderCandidate(row, rows, index)
  }));
  candidates.sort((left, right) => right.score - left.score || left.index - right.index);
  const detectedHeaderRowIndex = candidates[0]?.index ?? 0;
  return { name, rows, detectedHeaderRowIndex, score: candidates[0]?.score ?? 0 };
}

function scoreHeaderCandidate(row: readonly string[], rows: readonly (readonly string[])[], rowIndex: number): number {
  const nonEmpty = row.map((cell) => cell.trim()).filter(Boolean);
  if (nonEmpty.length < 2) return 0;

  const normalized = nonEmpty.map(normalizeHeader);
  const knownHitCount = normalized.filter((cell) => knownHeaders.has(cell)).length;
  const uniqueRatio = new Set(normalized).size / normalized.length;
  const textualRatio = nonEmpty.filter((cell) => !looksNumeric(cell)).length / nonEmpty.length;
  const nextRows = rows.slice(rowIndex + 1, rowIndex + 5).filter((candidate) => candidate.some((cell) => cell.trim().length > 0));
  const repeatedRecordEvidence = nextRows.length === 0
    ? 0
    : nextRows.reduce((total, candidate) => {
        const populated = candidate.filter((cell) => cell.trim().length > 0).length;
        return total + Math.min(populated / nonEmpty.length, 1);
      }, 0) / nextRows.length;

  return knownHitCount * 12 + nonEmpty.length * 0.5 + uniqueRatio * 2 + textualRatio * 2 + repeatedRecordEvidence * 5;
}

function normalizeHeader(value: string): string {
  return value.toLowerCase().replace(/[^a-z0-9]+/g, "");
}

function looksNumeric(value: string): boolean {
  return /^[-+]?\d+(?:\.\d+)?$/.test(value.trim());
}

function parseCsv(source: string): string[][] {
  const rows: string[][] = [];
  let row: string[] = [];
  let cell = "";
  let quoted = false;

  for (let index = 0; index < source.length; index += 1) {
    const char = source[index]!;
    if (char === '"') {
      if (quoted && source[index + 1] === '"') {
        cell += '"';
        index += 1;
      } else {
        quoted = !quoted;
      }
      continue;
    }
    if (char === "," && !quoted) {
      row.push(cell);
      cell = "";
      continue;
    }
    if ((char === "\n" || char === "\r") && !quoted) {
      if (char === "\r" && source[index + 1] === "\n") index += 1;
      row.push(cell);
      rows.push(row);
      row = [];
      cell = "";
      continue;
    }
    cell += char;
  }

  if (cell.length > 0 || row.length > 0) {
    row.push(cell);
    rows.push(row);
  }
  return rows;
}

function readFileAsText(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onerror = () => reject(new Error("The selected file could not be read."));
    reader.onload = () => resolve(typeof reader.result === "string" ? reader.result : "");
    reader.readAsText(file);
  });
}
