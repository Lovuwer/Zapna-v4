import React from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import "@testing-library/jest-dom/vitest";
import type { ImportControlRoomProjection } from "./import-control-room-model";
import type { InventoryTableDetection } from "./inventory-table-detector";

const detectorMocks = vi.hoisted(() => ({
  detectInventoryTable: vi.fn()
}));

vi.mock("./inventory-table-detector", async (importOriginal) => {
  const actual = await importOriginal<typeof import("./inventory-table-detector")>();
  return {
    ...actual,
    detectInventoryTable: detectorMocks.detectInventoryTable
  };
});

import { ImportControlRoomView } from "./import-control-room-view";

afterEach(() => {
  cleanup();
  detectorMocks.detectInventoryTable.mockReset();
});

describe("Matt code-review regressions", () => {
  it("clears the previous trusted review as soon as a replacement file starts inspection", async () => {
    detectorMocks.detectInventoryTable.mockResolvedValueOnce(detection("First", [["Item Code", "Item Name"], ["A-1", "First product"]]));
    const replacement = deferred<InventoryTableDetection>();
    detectorMocks.detectInventoryTable.mockReturnValueOnce(replacement.promise);

    const view = render(<ImportControlRoomView model={model()} onIntent={() => {}} />);
    chooseFile(view.container, new File(["first"], "first.csv", { type: "text/csv" }));
    expect(await view.findByText("First product")).toBeInTheDocument();

    chooseFile(view.container, new File(["replacement"], "replacement.csv", { type: "text/csv" }));
    expect(view.queryByText("First product")).not.toBeInTheDocument();
    expect(view.queryByRole("button", { name: "Use this table and upload" })).not.toBeInTheDocument();

    replacement.resolve(detection("Replacement", [["Item Code", "Item Name"], ["B-1", "Replacement product"]]));
    expect(await view.findByText("Replacement product")).toBeInTheDocument();
  });

  it("ignores a stale inspection result that finishes after the newer file", async () => {
    const first = deferred<InventoryTableDetection>();
    const second = deferred<InventoryTableDetection>();
    detectorMocks.detectInventoryTable.mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);

    const view = render(<ImportControlRoomView model={model()} onIntent={() => {}} />);
    chooseFile(view.container, new File(["first"], "first.csv", { type: "text/csv" }));
    chooseFile(view.container, new File(["second"], "second.csv", { type: "text/csv" }));

    second.resolve(detection("Second", [["Item Code", "Item Name"], ["B-1", "Second product"]]));
    expect(await view.findByText("Second product")).toBeInTheDocument();

    await act(async () => {
      first.resolve(detection("First", [["Item Code", "Item Name"], ["A-1", "First product"]]));
      await Promise.resolve();
    });

    expect(view.getByText("Second product")).toBeInTheDocument();
    expect(view.queryByText("First product")).not.toBeInTheDocument();
  });

  it("keeps a late detected header visible while bounding preview columns", async () => {
    const rows = Array.from({ length: 32 }, (_, rowIndex) => {
      if (rowIndex === 19) return Array.from({ length: 30 }, (_, columnIndex) => columnIndex === 0 ? "Item Code" : `Header ${columnIndex + 1}`);
      if (rowIndex === 20) return Array.from({ length: 30 }, (_, columnIndex) => columnIndex === 0 ? "SKU-1" : `Value ${columnIndex + 1}`);
      return [`Junk ${rowIndex + 1}`];
    });
    detectorMocks.detectInventoryTable.mockResolvedValueOnce(detection("Late header", rows, 19));

    const view = render(<ImportControlRoomView model={model()} onIntent={() => {}} />);
    chooseFile(view.container, new File(["late"], "late.csv", { type: "text/csv" }));

    expect(await view.findByText("Header row 20")).toBeInTheDocument();
    expect(view.getByRole("rowheader", { name: "20" })).toBeInTheDocument();
    expect(view.getAllByText("Item Code").length).toBeGreaterThan(0);
    expect(view.getByText("Header 20")).toBeInTheDocument();
    expect(view.queryByText("Header 21")).not.toBeInTheDocument();
    expect(view.container.querySelectorAll("table td").length).toBeLessThanOrEqual(12 * 20);
  });
});

function chooseFile(container: HTMLElement, file: File) {
  const input = container.querySelector<HTMLInputElement>('input[type="file"]');
  expect(input).not.toBeNull();
  fireEvent.change(input!, { target: { files: [file] } });
}

function detection(name: string, rows: readonly (readonly string[])[], detectedHeaderRowIndex = 0): InventoryTableDetection {
  return {
    sourceType: "csv",
    sheets: [{ name, rows, detectedHeaderRowIndex, score: 100 }],
    selectedSheetIndex: 0,
    ambiguous: false
  };
}

function model() {
  const projection: ImportControlRoomProjection = { kind: "empty", serverVersion: 0 };
  return {
    projection,
    tenantLabel: "tenant",
    storeLabel: "store",
    outletLabel: "outlet",
    deviceEpoch: "device",
    actions: ["upload"] as const,
    busy: false
  };
}

function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((resolver) => {
    resolve = resolver;
  });
  return { promise, resolve };
}
