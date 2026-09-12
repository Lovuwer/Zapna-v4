import React from "react";
import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import "@testing-library/jest-dom/vitest";
import { ImportControlRoomView } from "./import-control-room-view";
import type { ImportControlRoomProjection } from "./import-control-room-model";

afterEach(cleanup);

describe("import control room view", () => {
  it("keeps the active catalog task inside one focused setup canvas", () => {
    const view = render(<ImportControlRoomView model={model({ kind: "staged", serverVersion: 2, uploadId: "upload-1", parseRunId: "parse-1", rowCount: 3 })} setupStage="approval" onIntent={() => {}}>
      <section aria-label="Active catalog review">Ready products and genuine exceptions</section>
    </ImportControlRoomView>);
    const journey = screen.getByRole("region", { name: "Catalog setup journey" });
    const task = screen.getByRole("region", { name: "Current catalog setup task" });
    expect(journey).toContainElement(task);
    expect(task).toContainElement(screen.getByRole("region", { name: "Active catalog review" }));
    expect(screen.getByLabelText("Catalog setup progress")).toBeTruthy();
    expect(screen.queryByText(/products are ready for mapping/)).toBeNull();
    expect(view.container.querySelector('[aria-current="step"]')).toHaveTextContent("Review");
    expect(view.container.querySelector(".control-room")).toBeNull();
    expect(view.container.querySelector(".workspace")).toBeNull();
  });

  it("uploads supermarket stock without asking the owner to choose an internal import kind", async () => {
    const intents: unknown[] = [];
    const samples: unknown[] = [];
    const view = render(<ImportControlRoomView
      model={model({ kind: "empty", serverVersion: 0 })}
      onIntent={(intent) => intents.push(intent)}
      mappingProfileReview={{ state: {}, onSample: (sample) => samples.push(sample), onReview: () => {}, onConfirm: () => {} }}
    />);
    const file = new File(["Item Code,Item Name,MRP,Selling Price,Stock\n1000,Milk,30,28,3"], "inventory.csv", { type: "text/csv" });
    expect(screen.queryAllByRole("radio")).toHaveLength(0);
    chooseFile(view.container, file);
    expect(await screen.findByRole("combobox", { name: "Source Product Identity" })).toHaveTextContent("Item Code");
    expect(screen.getByText(/recommended from this table/i)).toBeTruthy();
    fireEvent.click(await screen.findByRole("button", { name: "Use this table and upload" }));
    expect(intents).toEqual([{ type: "upload", file, importKind: "stock_sheet", tableSelection: { sourceSheetName: "CSV", headerRowNumber: 1 } }]);
    expect(samples).toEqual([expect.objectContaining({ sourceProductIdentity: "Item Code" })]);
  });

  it("requires an explicit stable Source Product Identity before upload when no safe Item Code is detected", async () => {
    const intents: unknown[] = [];
    const view = render(<ImportControlRoomView model={model({ kind: "empty", serverVersion: 0 })} onIntent={(intent) => intents.push(intent)} />);
    const file = new File(["Local Ref,Item Name,Price,Stock\nA-100,Store Bread,38,11\nA-101,Store Bun,12,18"], "local-products.csv", { type: "text/csv" });
    chooseFile(view.container, file);

    const identity = await screen.findByRole("combobox", { name: "Source Product Identity" });
    expect(identity).toHaveTextContent("Choose a stable product identifier");
    expect(screen.getByRole("button", { name: "Use this table and upload" })).toBeDisabled();

    fireEvent.click(identity);
    fireEvent.pointerDown(screen.getByRole("option", { name: "Local Ref" }));
    fireEvent.click(screen.getByRole("option", { name: "Local Ref" }));
    expect(screen.getByRole("button", { name: "Use this table and upload" })).toBeEnabled();
    expect(intents).toEqual([]);
  });

  it("renders a server-authored empty state as the focused first setup task without fake progress", () => {
    render(<ImportControlRoomView model={model({ kind: "empty", serverVersion: 0 })} onIntent={() => {}} />);
    expect(screen.queryByRole("heading", { name: "Set up your customer catalog" })).toBeNull();
    expect(screen.getByRole("heading", { level: 1, name: "Upload your inventory" })).toBeTruthy();
    expect(screen.getByText(/upload a current inventory export to begin/i)).toBeTruthy();
    expect(screen.getByRole("list", { name: "Catalog setup progress" }).getAttribute("tabindex")).toBe("0");
  });

  it("keeps backend lifecycle coordinates out of the primary first-catalog surface", () => {
    const view = render(<ImportControlRoomView model={model({ kind: "empty", serverVersion: 42 })} onIntent={() => {}} />);
    const primary = screen.getByRole("region", { name: "Catalog setup journey" }).textContent ?? "";
    expect(primary).not.toMatch(/import control room|server version|preview hash|apply ledger|provider mode|parse run|mapping run|server-owned|backend-owned|v2-\d+/i);
    expect(primary).not.toContain("42");
    expect(view.getByText("Technical details")).toBeTruthy();
  });

  it("golden 02 detects a clean CSV table before upload", async () => {
    const intents: unknown[] = [];
    const view = render(<ImportControlRoomView model={model({ kind: "empty", serverVersion: 0 })} onIntent={(intent) => intents.push(intent)} />);
    const file = new File([
      "Item Code,Barcode,Item Name,MRP,Selling Price,Closing Stock,Group\n",
      "100482,8901234567890,Coca Cola 750ml,45,42,14,BEVERAGES\n",
      "100483,8901234567891,Pepsi 1L,80,72,32,BEVERAGES\n"
    ], "02-clean-standard.csv", { type: "text/csv" });
    chooseFile(view.container, file);
    expect(await view.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();
    expect(view.getByText("Header row 1")).toBeTruthy();
    expect(view.getByText("Data rows 2–3")).toBeTruthy();
    expect(intents).toEqual([]);
  });

  it("golden 01 accepts a clean standard XLSX before upload", async () => {
    const intents: unknown[] = [];
    const view = render(<ImportControlRoomView model={model({ kind: "empty", serverVersion: 0 })} onIntent={(intent) => intents.push(intent)} />);
    const file = new File([makeXlsx([{
      name: "Inventory",
      rows: [
        ["Item Code", "Barcode", "Item Name", "MRP", "Selling Price", "Closing Stock", "Group"],
        ["100482", "8901234567890", "Coca Cola 750ml", "45", "42", "14", "BEVERAGES"],
        ["100483", "8901234567891", "Pepsi 1L", "80", "72", "32", "BEVERAGES"]
      ]
    }])], "01-clean-standard.xlsx", { type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" });
    chooseFile(view.container, file);
    expect(await view.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();
    expect(view.getByText("Sheet Inventory")).toBeTruthy();
    expect(view.getByText("Header row 1")).toBeTruthy();
    expect(view.getByText("Data rows 2–3")).toBeTruthy();
    expect(intents).toEqual([]);
  });

  it("golden 03 skips report rows and lets the operator correct the header", async () => {
    const view = render(<ImportControlRoomView model={model({ kind: "empty", serverVersion: 0 })} onIntent={() => {}} />);
    const file = new File([makeXlsx([{
      name: "Stock Report",
      rows: [
        ["Kottayam Pilot Supermarket"],
        ["Inventory closing balance report"],
        ["Generated 25 August 2026"],
        [],
        ["Item Code", "Barcode", "Item Name", "MRP", "Selling Price", "Closing Stock", "Group"],
        ["100482", "8901234567890", "Coca Cola 750ml", "45", "42", "14", "BEVERAGES"],
        ["100483", "8901234567891", "Pepsi 1L", "80", "72", "32", "BEVERAGES"]
      ]
    }])], "03-junk-before-header.xlsx", { type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" });
    chooseFile(view.container, file);
    expect(await view.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();
    expect(view.getByText("Header row 5")).toBeTruthy();
    expect(view.getByText("Data rows 6–7")).toBeTruthy();

    const headerSelector = view.getByRole("combobox", { name: "Header row" });
    fireEvent.click(headerSelector);
    fireEvent.pointerDown(screen.getByRole("option", { name: /Row 1 — Kottayam/ }));
    fireEvent.click(screen.getByRole("option", { name: /Row 1 — Kottayam/ }));
    expect(view.getByText("Header row 1")).toBeTruthy();
    expect(view.getByText("Data rows 2–7")).toBeTruthy();

    fireEvent.click(headerSelector);
    fireEvent.pointerDown(screen.getByRole("option", { name: /Row 5 — Item Code/ }));
    fireEvent.click(screen.getByRole("option", { name: /Row 5 — Item Code/ }));
    expect(view.getByText("Header row 5")).toBeTruthy();
  });

  it("golden 04 preselects Stock and never joins worksheet previews", async () => {
    const view = render(<ImportControlRoomView model={model({ kind: "empty", serverVersion: 0 })} onIntent={() => {}} />);
    const file = new File([makeXlsx([
      { name: "Summary", rows: [["Metric", "Value"], ["Total Items", "2"], ["Stock Value", "500"]] },
      { name: "Stock", rows: [["Item Code", "Barcode", "Item Name", "MRP", "Selling Price", "Closing Stock", "Group"], ["100482", "8901234567890", "Coca Cola 750ml", "45", "42", "14", "BEVERAGES"], ["100483", "8901234567891", "Pepsi 1L", "80", "72", "32", "BEVERAGES"]] },
      { name: "Sales", rows: [["Date", "Invoice", "Total"], ["25-08-2026", "S-1", "114"]] },
      { name: "Purchase", rows: [["Date", "Supplier", "Total"], ["24-08-2026", "Vendor", "250"]] }
    ])], "04-multi-sheet-clear.xlsx", { type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" });
    chooseFile(view.container, file);
    expect(await view.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();

    const sheetSelector = view.getByRole("combobox", { name: "Product sheet" });
    expect(sheetSelector).toHaveTextContent("Stock");
    expect(view.getByText("Sheet Stock")).toBeTruthy();
    expect(view.getByText("Coca Cola 750ml")).toBeTruthy();
    expect(view.queryByText("Total Items")).toBeNull();

    fireEvent.click(sheetSelector);
    fireEvent.pointerDown(screen.getByRole("option", { name: "Summary" }));
    fireEvent.click(screen.getByRole("option", { name: "Summary" }));
    expect(view.getByText("Sheet Summary")).toBeTruthy();
    expect(view.getByText("Total Items")).toBeTruthy();
    expect(view.queryByText("Coca Cola 750ml")).toBeNull();

    fireEvent.click(sheetSelector);
    fireEvent.pointerDown(screen.getByRole("option", { name: "Stock" }));
    fireEvent.click(screen.getByRole("option", { name: "Stock" }));
    expect(view.getByText("Coca Cola 750ml")).toBeTruthy();
    expect(view.queryByText("Total Items")).toBeNull();
  });

  it("golden 05 blocks ambiguous workbooks until the operator chooses one sheet", async () => {
    const intents: unknown[] = [];
    const view = render(<ImportControlRoomView model={model({ kind: "empty", serverVersion: 0 })} onIntent={(intent) => intents.push(intent)} />);
    const headers = ["Item Code", "Barcode", "Item Name", "MRP", "Selling Price", "Closing Stock", "Group"];
    const file = new File([makeXlsx([
      { name: "Stock North", rows: [headers, ["N-1", "8901000000001", "North Cola", "45", "42", "9", "BEVERAGES"]] },
      { name: "Stock South", rows: [headers, ["S-1", "8901000000002", "South Cola", "45", "42", "11", "BEVERAGES"]] }
    ])], "05-multi-sheet-ambiguous.xlsx", { type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" });
    chooseFile(view.container, file);

    expect(await view.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();
    expect(view.getByText("Choose which sheet contains products before continuing.")).toBeTruthy();
    const sheetSelector = view.getByRole("combobox", { name: "Product sheet" });
    const confirmButton = view.getByRole("button", { name: "Use this table and upload" });
    expect(sheetSelector).toHaveTextContent("Choose a product sheet");
    expect(view.queryByText("North Cola")).toBeNull();
    expect(view.queryByText("South Cola")).toBeNull();
    expect(confirmButton).toBeDisabled();
    expect(intents).toEqual([]);

    fireEvent.click(sheetSelector);
    fireEvent.pointerDown(screen.getByRole("option", { name: "Stock South" }));
    fireEvent.click(screen.getByRole("option", { name: "Stock South" }));
    expect(view.getByText("Sheet Stock South")).toBeTruthy();
    expect(view.getByText("South Cola")).toBeTruthy();
    expect(view.queryByText("North Cola")).toBeNull();
    expect(confirmButton).not.toBeDisabled();
    expect(intents).toEqual([]);

    fireEvent.click(confirmButton);
    expect(intents).toEqual([{ type: "upload", file, importKind: "stock_sheet", tableSelection: { sourceSheetName: "Stock South", headerRowNumber: 1 } }]);
  });

  it("Gate J keeps backend scan, stage, and parser lifecycle names out of the primary uploaded-file UX", () => {
    const intents: unknown[] = [];
    const uploadedModel = {
      ...model({ kind: "uploaded", serverVersion: 1, uploadId: "upload-1" }),
      actions: ["start_parse"] as const,
    };
    const view = render(<ImportControlRoomView model={uploadedModel} onIntent={(intent) => intents.push(intent)} />);

    expect(view.getByRole("heading", { level: 1, name: "File ready" })).toBeTruthy();
    fireEvent.click(view.getByRole("button", { name: "Prepare products" }));
    expect(intents).toEqual([{ type: "start_parse" }]);

    const primary = view.getByRole("region", { name: "Catalog setup journey" }).textContent ?? "";
    expect(primary).not.toMatch(/scan\s*&?\s*stage|start parsing|staging run|server-owned|backend-owned|v2-029/i);
  });

  it("golden 40 accepts the sanitized real pilot stock-export shape without preprocessing", async () => {
    const intents: unknown[] = [];
    const xlsx = await readFile(resolve(process.cwd(), "../../fixtures/catalog/40-real-pilot-export.xlsx"));
    const file = new File([xlsx], "40-real-pilot-export.xlsx", {
      type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
    });
    const view = render(<ImportControlRoomView model={model({ kind: "empty", serverVersion: 0 })} onIntent={(intent) => intents.push(intent)} />);

    chooseFile(view.container, file);
    expect(await view.findByRole(
      "heading",
      { name: "Detected inventory table" },
      { timeout: 30_000 },
    )).toBeTruthy();
    expect(view.getByText("Sheet FRESH637")).toBeTruthy();
    expect(view.getByText("Header row 1")).toBeTruthy();
    expect(view.getByText("Data rows 2–6145")).toBeTruthy();
    expect(view.getByText("Commodity/Item")).toBeTruthy();
    expect(view.getByText("Quantity")).toBeTruthy();
    expect(view.getByText("Rate")).toBeTruthy();
    expect(intents).toEqual([]);

    fireEvent.click(view.getByRole("button", { name: "Use this table and upload" }));
    expect(intents).toEqual([{
      type: "upload",
      file,
      importKind: "stock_sheet",
      tableSelection: { sourceSheetName: "FRESH637", headerRowNumber: 1 },
    }]);
  }, 30_000);

  it("renders repair state without revealing raw evidence", () => {
    render(<ImportControlRoomView model={model({ kind: "repair_required", serverVersion: 4, importRunId: "run-123456789", applyLedgerId: "ledger-123456789", reasonCode: "apply_failed" })} onIntent={() => {}} />);
    expect(screen.getByRole("heading", { name: "Repair required" })).toBeTruthy();
    expect(screen.queryByText("raw recovery evidence")).toBeNull();
  });

  it("keeps server metadata out of the current catalog task", () => {
    render(<ImportControlRoomView model={model({ kind: "validation_blocked", serverVersion: 9, importRunId: "run-123456789", previewHash: `sha256:${"a".repeat(64)}`, blockingIssueCount: 3 })} onIntent={() => {}} />);
    const task = within(screen.getByRole("region", { name: "Current catalog setup task" }));
    expect(task.queryByText("State version")).toBeNull();
    expect(task.queryByText("Preview hash")).toBeNull();
  });
});

function chooseFile(container: HTMLElement, file: File) {
  const fileInput = container.querySelector<HTMLInputElement>('input[type="file"]');
  expect(fileInput).not.toBeNull();
  fireEvent.change(fileInput!, { target: { files: [file] } });
}

function model(projection: ImportControlRoomProjection) {
  return { projection, tenantLabel: "tenant", storeLabel: "store", outletLabel: "outlet", deviceEpoch: "device", actions: ["upload"] as const, busy: false };
}

type FixtureSheet = Readonly<{ name: string; rows: readonly (readonly string[])[] }>;
type ZipEntry = Readonly<{ name: string; data: Uint8Array }>;

function makeXlsx(sheets: readonly FixtureSheet[]): Uint8Array {
  const workbookSheets = sheets.map((sheet, index) => `<sheet name="${xmlEscape(sheet.name)}" sheetId="${index + 1}" r:id="rId${index + 1}"/>`).join("");
  const workbookRels = sheets.map((_, index) => `<Relationship Id="rId${index + 1}" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet${index + 1}.xml"/>`).join("");
  const entries: ZipEntry[] = [
    textEntry("xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>${workbookSheets}</sheets></workbook>`),
    textEntry("xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">${workbookRels}</Relationships>`)
  ];
  sheets.forEach((sheet, index) => entries.push(textEntry(`xl/worksheets/sheet${index + 1}.xml`, worksheetXml(sheet.rows))));
  return storedZip(entries);
}

function worksheetXml(rows: readonly (readonly string[])[]): string {
  const body = rows.map((row, rowIndex) => `<row r="${rowIndex + 1}">${row.map((value, columnIndex) => `<c r="${columnLetters(columnIndex)}${rowIndex + 1}" t="inlineStr"><is><t>${xmlEscape(value)}</t></is></c>`).join("")}</row>`).join("");
  return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>${body}</sheetData></worksheet>`;
}

function columnLetters(index: number): string {
  let value = index + 1;
  let result = "";
  while (value > 0) { value -= 1; result = String.fromCharCode(65 + (value % 26)) + result; value = Math.floor(value / 26); }
  return result;
}

function textEntry(name: string, value: string): ZipEntry { return { name, data: new TextEncoder().encode(value) }; }

function storedZip(entries: readonly ZipEntry[]): Uint8Array {
  const encoder = new TextEncoder();
  const localParts: Uint8Array[] = [];
  const centralParts: Uint8Array[] = [];
  let offset = 0;
  for (const entry of entries) {
    const name = encoder.encode(entry.name);
    const local = new Uint8Array(30 + name.length + entry.data.length);
    const localView = new DataView(local.buffer);
    localView.setUint32(0, 0x04034b50, true); localView.setUint16(4, 20, true); localView.setUint16(8, 0, true); localView.setUint32(18, entry.data.length, true); localView.setUint32(22, entry.data.length, true); localView.setUint16(26, name.length, true);
    local.set(name, 30); local.set(entry.data, 30 + name.length); localParts.push(local);
    const central = new Uint8Array(46 + name.length);
    const centralView = new DataView(central.buffer);
    centralView.setUint32(0, 0x02014b50, true); centralView.setUint16(4, 20, true); centralView.setUint16(6, 20, true); centralView.setUint16(10, 0, true); centralView.setUint32(20, entry.data.length, true); centralView.setUint32(24, entry.data.length, true); centralView.setUint16(28, name.length, true); centralView.setUint32(42, offset, true);
    central.set(name, 46); centralParts.push(central); offset += local.length;
  }
  const centralSize = centralParts.reduce((total, part) => total + part.length, 0);
  const end = new Uint8Array(22);
  const endView = new DataView(end.buffer);
  endView.setUint32(0, 0x06054b50, true); endView.setUint16(8, entries.length, true); endView.setUint16(10, entries.length, true); endView.setUint32(12, centralSize, true); endView.setUint32(16, offset, true);
  return concatBytes([...localParts, ...centralParts, end]);
}

function concatBytes(parts: readonly Uint8Array[]): Uint8Array {
  const output = new Uint8Array(parts.reduce((total, part) => total + part.length, 0));
  let offset = 0;
  for (const part of parts) { output.set(part, offset); offset += part.length; }
  return output;
}

function xmlEscape(value: string): string { return value.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;").replaceAll('"', "&quot;"); }
