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
const MIN_PRODUCT_LIKE_SHEET_SCORE = 24;
const AMBIGUOUS_SHEET_SCORE_MARGIN = 8;
const AMBIGUOUS_SHEET_RELATIVE_MARGIN = 0.08;
const MAX_XLSX_FILE_BYTES = 50 * 1024 * 1024;
const MAX_XLSX_ENTRIES = 4096;
const MAX_XLSX_ENTRY_UNCOMPRESSED_BYTES = 32 * 1024 * 1024;
const MAX_XLSX_TOTAL_UNCOMPRESSED_BYTES = 128 * 1024 * 1024;
const MAX_XLSX_ENTRY_EXPANSION_RATIO = 20;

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

  if (extension === "xlsx" || file.type === "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet") {
    const sheets = await readXlsxSheets(await readFileAsBytes(file));
    if (sheets.length === 0) throw new Error("The workbook contains no readable worksheets.");
    const analyzedSheets = sheets.map((sheet) => analyzeSheet(sheet.name, sheet.rows));
    const selection = selectBestSheet(analyzedSheets);
    return {
      sourceType: "xlsx",
      sheets: analyzedSheets,
      selectedSheetIndex: selection.selectedSheetIndex,
      ambiguous: selection.ambiguous
    };
  }

  throw new Error("Only CSV and XLSX table exports are supported.");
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

function selectBestSheet(sheets: readonly InventoryTableSheet[]): Readonly<{ selectedSheetIndex: number | null; ambiguous: boolean }> {
  if (sheets.length === 1) return { selectedSheetIndex: 0, ambiguous: false };

  const ranked = sheets
    .map((sheet, index) => ({ index, score: sheet.score }))
    .sort((left, right) => right.score - left.score || left.index - right.index);
  const best = ranked[0];
  if (!best) return { selectedSheetIndex: null, ambiguous: true };
  const runnerUp = ranked[1];
  if (!runnerUp) return { selectedSheetIndex: best.index, ambiguous: false };

  const allowedMargin = Math.max(AMBIGUOUS_SHEET_SCORE_MARGIN, best.score * AMBIGUOUS_SHEET_RELATIVE_MARGIN);
  const comparableProductSheets = runnerUp.score >= MIN_PRODUCT_LIKE_SHEET_SCORE && best.score - runnerUp.score <= allowedMargin;
  return comparableProductSheets
    ? { selectedSheetIndex: null, ambiguous: true }
    : { selectedSheetIndex: best.index, ambiguous: false };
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

type RawSheet = Readonly<{ name: string; rows: string[][] }>;
type ZipDirectoryEntry = Readonly<{ method: number; compressedSize: number; uncompressedSize: number; localHeaderOffset: number }>;

async function readXlsxSheets(bytes: Uint8Array): Promise<RawSheet[]> {
  const zip = readZipDirectory(bytes);
  const workbookXml = decodeXml(await readZipEntry(bytes, zip, "xl/workbook.xml"));
  const relationshipsXml = decodeXml(await readZipEntry(bytes, zip, "xl/_rels/workbook.xml.rels"));
  const sharedStrings = zip.has("xl/sharedStrings.xml")
    ? readSharedStrings(decodeXml(await readZipEntry(bytes, zip, "xl/sharedStrings.xml")))
    : [];

  const relationshipTargets = new Map<string, string>();
  for (const relationship of Array.from(relationshipsXml.getElementsByTagName("Relationship"))) {
    const id = relationship.getAttribute("Id");
    const target = relationship.getAttribute("Target");
    if (id && target) relationshipTargets.set(id, normalizeWorkbookTarget(target));
  }

  const sheets: RawSheet[] = [];
  for (const sheetNode of Array.from(workbookXml.getElementsByTagName("sheet"))) {
    const name = sheetNode.getAttribute("name") ?? `Sheet ${sheets.length + 1}`;
    const relationshipId = sheetNode.getAttribute("r:id") ?? sheetNode.getAttributeNS("http://schemas.openxmlformats.org/officeDocument/2006/relationships", "id");
    const path = relationshipId ? relationshipTargets.get(relationshipId) : undefined;
    if (!path || !zip.has(path)) continue;
    const worksheetXml = decodeXml(await readZipEntry(bytes, zip, path));
    sheets.push({ name, rows: readWorksheetRows(worksheetXml, sharedStrings) });
  }
  return sheets;
}

function readSharedStrings(document: XMLDocument): string[] {
  return Array.from(document.getElementsByTagName("si")).map((node) => node.textContent ?? "");
}

function readWorksheetRows(document: XMLDocument, sharedStrings: readonly string[]): string[][] {
  const rows: string[][] = [];
  let fallbackRowIndex = 0;
  for (const rowNode of Array.from(document.getElementsByTagName("row"))) {
    const declaredRow = Number(rowNode.getAttribute("r"));
    const rowIndex = Number.isFinite(declaredRow) && declaredRow > 0 ? declaredRow - 1 : fallbackRowIndex;
    fallbackRowIndex = rowIndex + 1;
    while (rows.length <= rowIndex) rows.push([]);
    const row = rows[rowIndex]!;
    let fallbackColumnIndex = 0;
    for (const cellNode of Array.from(rowNode.getElementsByTagName("c"))) {
      const reference = cellNode.getAttribute("r");
      const columnIndex = reference ? columnIndexFromReference(reference) : fallbackColumnIndex;
      fallbackColumnIndex = columnIndex + 1;
      while (row.length <= columnIndex) row.push("");
      row[columnIndex] = readCellValue(cellNode, sharedStrings);
    }
  }
  return rows;
}

function readCellValue(cell: Element, sharedStrings: readonly string[]): string {
  const type = cell.getAttribute("t");
  if (type === "inlineStr") return cell.getElementsByTagName("is")[0]?.textContent ?? "";
  const rawValue = cell.getElementsByTagName("v")[0]?.textContent ?? "";
  if (type === "s") return sharedStrings[Number(rawValue)] ?? "";
  if (type === "b") return rawValue === "1" ? "TRUE" : "FALSE";
  return rawValue;
}

function columnIndexFromReference(reference: string): number {
  const letters = reference.match(/^[A-Za-z]+/)?.[0]?.toUpperCase() ?? "A";
  let value = 0;
  for (const letter of letters) value = value * 26 + letter.charCodeAt(0) - 64;
  return Math.max(0, value - 1);
}

function normalizeWorkbookTarget(target: string): string {
  const withoutLeadingSlash = target.replace(/^\//, "");
  if (withoutLeadingSlash.startsWith("xl/")) return withoutLeadingSlash;
  return `xl/${withoutLeadingSlash.replace(/^\.\//, "")}`;
}

function decodeXml(bytes: Uint8Array): XMLDocument {
  const source = new TextDecoder().decode(bytes);
  const document = new DOMParser().parseFromString(source, "application/xml");
  if (document.getElementsByTagName("parsererror").length > 0) throw new Error("Invalid workbook XML.");
  return document;
}

function readZipDirectory(bytes: Uint8Array): Map<string, ZipDirectoryEntry> {
  if (bytes.byteLength === 0 || bytes.byteLength > MAX_XLSX_FILE_BYTES) throw new Error("Unsafe XLSX ZIP size.");
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  const endOffset = findEndOfCentralDirectory(view);
  const entryCount = view.getUint16(endOffset + 10, true);
  if (entryCount === 0 || entryCount > MAX_XLSX_ENTRIES) throw new Error("Unsafe XLSX ZIP entry count.");
  let offset = view.getUint32(endOffset + 16, true);
  const entries = new Map<string, ZipDirectoryEntry>();
  let totalUncompressedSize = 0;

  for (let index = 0; index < entryCount; index += 1) {
    if (offset < 0 || offset + 46 > view.byteLength || view.getUint32(offset, true) !== 0x02014b50) {
      throw new Error("Invalid XLSX ZIP directory.");
    }
    const method = view.getUint16(offset + 10, true);
    const compressedSize = view.getUint32(offset + 20, true);
    const uncompressedSize = view.getUint32(offset + 24, true);
    if (uncompressedSize > MAX_XLSX_ENTRY_UNCOMPRESSED_BYTES) throw new Error("Unsafe XLSX ZIP entry size.");
    if (compressedSize === 0 ? uncompressedSize > 0 : uncompressedSize > compressedSize * MAX_XLSX_ENTRY_EXPANSION_RATIO) {
      throw new Error("Unsafe XLSX ZIP expansion ratio.");
    }
    totalUncompressedSize += uncompressedSize;
    if (totalUncompressedSize > MAX_XLSX_TOTAL_UNCOMPRESSED_BYTES) throw new Error("Unsafe XLSX ZIP expansion size.");
    const nameLength = view.getUint16(offset + 28, true);
    const extraLength = view.getUint16(offset + 30, true);
    const commentLength = view.getUint16(offset + 32, true);
    const localHeaderOffset = view.getUint32(offset + 42, true);
    const nextOffset = offset + 46 + nameLength + extraLength + commentLength;
    if (nextOffset > view.byteLength) throw new Error("Invalid XLSX ZIP directory.");
    const name = new TextDecoder().decode(bytes.slice(offset + 46, offset + 46 + nameLength));
    if (!name || entries.has(name)) throw new Error("Invalid XLSX ZIP directory.");
    entries.set(name, { method, compressedSize, uncompressedSize, localHeaderOffset });
    offset = nextOffset;
  }
  return entries;
}
function findEndOfCentralDirectory(view: DataView): number {
  const minimumOffset = Math.max(0, view.byteLength - 65_557);
  for (let offset = view.byteLength - 22; offset >= minimumOffset; offset -= 1) {
    if (view.getUint32(offset, true) === 0x06054b50) return offset;
  }
  throw new Error("Invalid XLSX ZIP file.");
}

async function readZipEntry(bytes: Uint8Array, directory: ReadonlyMap<string, ZipDirectoryEntry>, path: string): Promise<Uint8Array> {
  const entry = directory.get(path);
  if (!entry) throw new Error(`Missing workbook entry: ${path}`);
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  const localOffset = entry.localHeaderOffset;
  if (localOffset < 0 || localOffset + 30 > view.byteLength || view.getUint32(localOffset, true) !== 0x04034b50) {
    throw new Error("Invalid XLSX ZIP entry.");
  }
  const nameLength = view.getUint16(localOffset + 26, true);
  const extraLength = view.getUint16(localOffset + 28, true);
  const dataStart = localOffset + 30 + nameLength + extraLength;
  const dataEnd = dataStart + entry.compressedSize;
  if (dataStart < 0 || dataEnd > bytes.byteLength) throw new Error("Invalid XLSX ZIP entry.");
  const compressed = bytes.slice(dataStart, dataEnd);
  if (entry.method === 0) {
    if (compressed.byteLength !== entry.uncompressedSize) throw new Error("Invalid XLSX ZIP entry size.");
    return compressed;
  }
  if (entry.method === 8) {
    const inflated = await inflateRaw(compressed, entry.uncompressedSize);
    if (inflated.byteLength !== entry.uncompressedSize || inflated.byteLength > MAX_XLSX_ENTRY_UNCOMPRESSED_BYTES) {
      throw new Error("Invalid XLSX ZIP expanded size.");
    }
    return inflated;
  }
  throw new Error("Unsupported XLSX ZIP compression.");
}
async function inflateRaw(bytes: Uint8Array, expectedBytes: number): Promise<Uint8Array> {
  if (typeof DecompressionStream === "undefined") throw new Error("XLSX decompression is not available in this browser.");
  const compressedStream = new Response(bytes).body;
  if (!compressedStream) throw new Error("XLSX decompression is not available in this browser.");
  const stream = compressedStream.pipeThrough(new DecompressionStream("deflate-raw"));
  const reader = stream.getReader();
  const chunks: Uint8Array[] = [];
  let totalBytes = 0;
  try {
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      totalBytes += value.byteLength;
      if (totalBytes > expectedBytes || totalBytes > MAX_XLSX_ENTRY_UNCOMPRESSED_BYTES) {
        await reader.cancel("XLSX entry expanded beyond its validated size.");
        throw new Error("Invalid XLSX ZIP expanded size.");
      }
      chunks.push(value);
    }
  } finally {
    reader.releaseLock();
  }
  const output = new Uint8Array(totalBytes);
  let offset = 0;
  for (const chunk of chunks) {
    output.set(chunk, offset);
    offset += chunk.byteLength;
  }
  return output;
}

function readFileAsText(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onerror = () => reject(new Error("The selected file could not be read."));
    reader.onload = () => resolve(typeof reader.result === "string" ? reader.result : "");
    reader.readAsText(file);
  });
}

function readFileAsBytes(file: File): Promise<Uint8Array> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onerror = () => reject(new Error("The selected file could not be read."));
    reader.onload = () => {
      if (!(reader.result instanceof ArrayBuffer)) {
        reject(new Error("The selected file could not be read as bytes."));
        return;
      }
      resolve(new Uint8Array(reader.result));
    };
    reader.readAsArrayBuffer(file);
  });
}
