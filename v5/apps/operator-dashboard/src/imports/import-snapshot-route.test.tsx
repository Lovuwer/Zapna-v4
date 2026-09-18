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

const suggestedPreview = {
  sheetName: "CSV",
  headerRowNumber: 1,
  headers: ["Item Code", "Commodity/Item", "MRP", "Quantity"],
  detectedRowCount: 2,
} as const;

describe("ImportSnapshotRoute", () => {
  afterEach(() => {
    vi.useRealTimers();
    cleanup();
  });

  it("uploads once, renders server detection, saves explicit table selection, and stops ready for mapping", async () => {
    const upload = vi.fn(async (_input: Parameters<ImportSnapshotClient["upload"]>[0]) => ({ ok: true as const, data: awaiting }));
    const selectTable = vi.fn(async (_input: Parameters<ImportSnapshotClient["selectTable"]>[0]) => ({ ok: true as const, data: ready }));
    const readCurrent = vi.fn(async () => ({ ok: true as const, data: null }));
    const client: ImportSnapshotClient = {
      upload,
      selectTable,
      readCurrent,
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
    };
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
    const client: ImportSnapshotClient = {
      upload,
      selectTable,
      readCurrent,
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
    };
    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { level: 1, name: "Inventory ready for mapping" })).toBeTruthy();
    await waitFor(() => expect(readCurrent).toHaveBeenCalledTimes(1));
    expect(upload).not.toHaveBeenCalled();
    expect(selectTable).not.toHaveBeenCalled();
    expect(screen.getAllByText("stock.csv")).not.toHaveLength(0);
  });

  it("lets the operator replace an immutable saved table with a new inventory file", async () => {
    const replacement: ImportSnapshot = {
      ...awaiting,
      snapshotId: "22222222-2222-4222-8222-222222222222",
      file: { ...awaiting.file, name: "corrected.csv" },
    };
    const upload = vi.fn(async (_input: Parameters<ImportSnapshotClient["upload"]>[0]) => ({ ok: true as const, data: replacement }));
    const client: ImportSnapshotClient = {
      upload,
      readCurrent: vi.fn(async () => ({ ok: true as const, data: ready })),
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
      selectTable: vi.fn(async (_input) => ({ ok: true as const, data: ready })),
    };
    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { level: 1, name: "Inventory ready for mapping" })).toBeTruthy();
    const file = new File(
      ["Item Code,Commodity/Item,MRP,Quantity\n2001,Curd,35,8\n"],
      "corrected.csv",
      { type: "text/csv" },
    );
    fireEvent.change(screen.getByLabelText("Inventory file"), { target: { files: [file] } });

    expect(await screen.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();
    expect(screen.getAllByText("corrected.csv")).not.toHaveLength(0);
    expect(upload).toHaveBeenCalledTimes(1);
    expect(upload.mock.calls[0]?.[0].file).toBe(file);
  });

  it("starts a fresh idempotency attempt when the exact same file replaces a confirmed table", async () => {
    const replacement: ImportSnapshot = {
      ...awaiting,
      snapshotId: "22222222-2222-4222-8222-222222222222",
    };
    const upload = vi.fn(async (_input: Parameters<ImportSnapshotClient["upload"]>[0]) => ({
      ok: true as const,
      data: upload.mock.calls.length === 1 ? awaiting : replacement,
    }));
    const client: ImportSnapshotClient = {
      upload,
      readCurrent: vi.fn(async () => ({ ok: true as const, data: null })),
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
      selectTable: vi.fn(async (_input) => ({ ok: true as const, data: ready })),
    };
    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { name: "Upload your inventory" })).toBeTruthy();
    const file = new File(
      ["Item Code,Commodity/Item,MRP,Quantity\n1001,Milk,30,4\n1002,Bread,45,2\n"],
      "stock.csv",
      { type: "text/csv", lastModified: 1_725_000_000_000 },
    );
    fireEvent.change(screen.getByLabelText("Inventory file"), { target: { files: [file] } });
    expect(await screen.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Use this table" }));
    expect(await screen.findByRole("heading", { level: 1, name: "Inventory ready for mapping" })).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Inventory file"), { target: { files: [file] } });

    expect(await screen.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();
    expect(upload).toHaveBeenCalledTimes(2);
    expect(upload.mock.calls[0]?.[0].file).toBe(file);
    expect(upload.mock.calls[1]?.[0].file).toBe(file);
    expect(upload.mock.calls[1]?.[0].idempotencyKey).not.toBe(upload.mock.calls[0]?.[0].idempotencyKey);
  });

  it("previews the currently selected header row from server-owned source evidence before confirmation", async () => {
    const rowTwoPreview = {
      sheetName: "CSV",
      headerRowNumber: 2,
      headers: ["Store SKU", "Item Name", "Price", "Stock"],
      detectedRowCount: 1,
    } as const;
    const readTablePreview = vi.fn(async (_input: Parameters<ImportSnapshotClient["readTablePreview"]>[0]) => ({
      ok: true as const,
      data: rowTwoPreview,
    }));
    const selectTable = vi.fn(async (_input: Parameters<ImportSnapshotClient["selectTable"]>[0]) => ({ ok: true as const, data: ready }));
    const client: ImportSnapshotClient = {
      upload: vi.fn(async (_input) => ({ ok: true as const, data: awaiting })),
      readCurrent: vi.fn(async () => ({ ok: true as const, data: awaiting })),
      readTablePreview,
      selectTable,
    };
    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Header row"), { target: { value: "2" } });

    expect(await screen.findByText("Store SKU")).toBeTruthy();
    expect(screen.getByText("Item Name")).toBeTruthy();
    expect(screen.getByText("1 product detected")).toBeTruthy();
    expect(screen.queryByText("Item Code")).toBeNull();
    expect(readTablePreview).toHaveBeenCalledWith(expect.objectContaining({
      snapshotId: awaiting.snapshotId,
      expectedVersion: awaiting.version,
      sheetName: "CSV",
      headerRowNumber: 2,
    }));

    fireEvent.click(screen.getByRole("button", { name: "Use this table" }));
    await waitFor(() => expect(selectTable).toHaveBeenCalledWith(expect.objectContaining({ headerRowNumber: 2 })));
  });

  it("debounces rapid header changes and serializes full table previews", async () => {
    const firstPreview = {
      sheetName: "CSV",
      headerRowNumber: 4,
      headers: ["Row 4 SKU", "Row 4 Name"],
      detectedRowCount: 1,
    } as const;
    let resolveFirstPreview!: (value: { ok: true; data: typeof firstPreview }) => void;
    const firstPreviewResult = new Promise<{ ok: true; data: typeof firstPreview }>((resolve) => {
      resolveFirstPreview = resolve;
    });
    const readTablePreview = vi.fn((input: Parameters<ImportSnapshotClient["readTablePreview"]>[0]) => {
      if (readTablePreview.mock.calls.length === 1) return firstPreviewResult;
      return Promise.resolve({
        ok: true as const,
        data: {
          sheetName: "CSV",
          headerRowNumber: input.headerRowNumber,
          headers: [`Row ${input.headerRowNumber} SKU`, `Row ${input.headerRowNumber} Name`],
          detectedRowCount: 1,
        },
      });
    });
    const client: ImportSnapshotClient = {
      upload: vi.fn(async (_input) => ({ ok: true as const, data: awaiting })),
      readCurrent: vi.fn(async () => ({ ok: true as const, data: awaiting })),
      readTablePreview,
      selectTable: vi.fn(async (_input) => ({ ok: true as const, data: ready })),
    };
    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();
    vi.useFakeTimers();
    const headerRow = screen.getByLabelText("Header row");

    fireEvent.change(headerRow, { target: { value: "2" } });
    fireEvent.change(headerRow, { target: { value: "3" } });
    fireEvent.change(headerRow, { target: { value: "4" } });
    expect(readTablePreview).not.toHaveBeenCalled();

    await vi.advanceTimersByTimeAsync(250);
    expect(readTablePreview).toHaveBeenCalledTimes(1);
    expect(readTablePreview.mock.calls[0]?.[0]).toEqual(expect.objectContaining({ headerRowNumber: 4 }));

    fireEvent.change(headerRow, { target: { value: "5" } });
    fireEvent.change(headerRow, { target: { value: "6" } });
    await vi.advanceTimersByTimeAsync(250);
    expect(readTablePreview).toHaveBeenCalledTimes(1);

    resolveFirstPreview({ ok: true, data: firstPreview });
    await vi.advanceTimersByTimeAsync(0);
    expect(readTablePreview).toHaveBeenCalledTimes(2);
    expect(readTablePreview.mock.calls[1]?.[0]).toEqual(expect.objectContaining({ headerRowNumber: 6 }));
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
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
      selectTable: vi.fn(async (_input) => ({ ok: true as const, data: ready })),
    };
    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    const confirm = await screen.findByRole("button", { name: "Use this table" });
    expect(confirm).toBeDisabled();
    expect(screen.getByRole("combobox", { name: "Product sheet" })).toHaveTextContent("Choose a product sheet");
    expect(screen.getByText("Choose which sheet contains products.")).toBeTruthy();
  });
});
