import "@testing-library/jest-dom/vitest";
import React from "react";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ImportSnapshotRoute } from "./import-snapshot-route";
import type { ImportSnapshot, ImportSnapshotClient } from "./import-snapshot-client";

const awaiting: ImportSnapshot = {
  snapshotId: "11111111-1111-4111-8111-111111111111",
  version: 1,
  state: "awaiting_table_selection",
  scope: { storeId: "store:pilot", outletId: "outlet:pilot" },
  file: {
    name: "stock.csv",
    contentType: "text/csv",
    sizeBytes: 40,
    sha256: `sha256:${"a".repeat(64)}`,
  },
  detection: {
    suggestedSheetName: "CSV",
    ambiguous: false,
    tables: [{
      sheetName: "CSV",
      suggestedHeaderRowNumber: 1,
      headers: ["Item Code", "Commodity/Item", "MRP", "Quantity"],
      detectedRowCount: 2,
    }],
  },
};

const ready: ImportSnapshot = {
  ...awaiting,
  version: 2,
  state: "ready_for_mapping",
  selection: {
    sheetName: "CSV",
    headerRowNumber: 1,
    headers: ["Item Code", "Commodity/Item", "MRP", "Quantity"],
    sourceShapeHash: `sha256:${"b".repeat(64)}`,
    counts: { detected: 2, parseValid: 1, parserError: 1 },
  },
};

describe("ImportSnapshotRoute", () => {
  afterEach(cleanup);

  it("uploads once, renders server detection, saves explicit table selection, and stops ready for mapping", async () => {
    const upload = vi.fn(async (_input: Parameters<ImportSnapshotClient["upload"]>[0]) => ({ ok: true as const, data: awaiting }));
    const selectTable = vi.fn(async (_input: Parameters<ImportSnapshotClient["selectTable"]>[0]) => ({ ok: true as const, data: ready }));
    const readCurrent = vi.fn(async () => ({ ok: true as const, data: null }));
    const client: ImportSnapshotClient = { upload, selectTable, readCurrent };
    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { name: "Upload your inventory" })).toBeTruthy();
    const file = new File(["Item Code,Commodity/Item,MRP,Quantity\n1001,Milk,30,4\n1002,Bread,45,2\n"], "stock.csv", { type: "text/csv" });
    fireEvent.change(screen.getByLabelText("Inventory file"), { target: { files: [file] } });

    expect(await screen.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();
    expect(screen.getByText("Item Code")).toBeTruthy();
    expect(screen.getByText("Commodity/Item")).toBeTruthy();
    expect(screen.getByText("2 products detected")).toBeTruthy();
    expect(upload).toHaveBeenCalledTimes(1);
    expect(upload.mock.calls[0]?.[0].file).toBe(file);

    fireEvent.change(screen.getByLabelText("Header row"), { target: { value: "1" } });
    fireEvent.click(screen.getByRole("button", { name: "Use this table" }));

    expect(await screen.findByRole("heading", { level: 1, name: "Inventory ready for mapping" })).toBeTruthy();
    expect(screen.getByText("1 product parsed cleanly")).toBeTruthy();
    expect(screen.getByText("1 product has a parser issue")).toBeTruthy();
    expect(selectTable).toHaveBeenCalledWith(expect.objectContaining({
      snapshotId: awaiting.snapshotId,
      expectedVersion: 1,
      sheetName: "CSV",
      headerRowNumber: 1,
    }));
    expect(screen.queryByRole("button", { name: /mapping/i })).toBeNull();
  });

  it("resumes the durable current snapshot after re-entry without re-uploading", async () => {
    const upload = vi.fn(async (_input: Parameters<ImportSnapshotClient["upload"]>[0]) => ({ ok: true as const, data: awaiting }));
    const selectTable = vi.fn(async (_input: Parameters<ImportSnapshotClient["selectTable"]>[0]) => ({ ok: true as const, data: ready }));
    const readCurrent = vi.fn(async () => ({ ok: true as const, data: ready }));
    const client: ImportSnapshotClient = { upload, selectTable, readCurrent };
    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { level: 1, name: "Inventory ready for mapping" })).toBeTruthy();
    await waitFor(() => expect(readCurrent).toHaveBeenCalledTimes(1));
    expect(upload).not.toHaveBeenCalled();
    expect(selectTable).not.toHaveBeenCalled();
    expect(screen.getByText("stock.csv")).toBeTruthy();
  });

  it("requires an explicit sheet choice when server detection is ambiguous", async () => {
    const ambiguous: ImportSnapshot = {
      ...awaiting,
      detection: {
        suggestedSheetName: null,
        ambiguous: true,
        tables: [
          awaiting.detection.tables[0]!,
          {
            sheetName: "Archive",
            suggestedHeaderRowNumber: 2,
            headers: ["Code", "Name"],
            detectedRowCount: 9,
          },
        ],
      },
    };
    const client: ImportSnapshotClient = {
      upload: vi.fn(async (_input) => ({ ok: true as const, data: ambiguous })),
      readCurrent: vi.fn(async () => ({ ok: true as const, data: ambiguous })),
      selectTable: vi.fn(async (_input) => ({ ok: true as const, data: ready })),
    };
    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    const confirm = await screen.findByRole("button", { name: "Use this table" });
    expect(confirm).toBeDisabled();
    expect(screen.getByRole("combobox", { name: "Product sheet" })).toHaveTextContent("Choose a product sheet");
    expect(screen.getByText("Choose which sheet contains products.")).toBeTruthy();
  });
});
