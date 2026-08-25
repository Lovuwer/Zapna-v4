import React from "react";
import { describe, expect, it } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { ImportControlRoomView } from "./import-control-room-view";
import type { ImportControlRoomProjection } from "./import-control-room-model";

describe("import control room view", () => {
  it("renders a backend-owned empty state without fake progress", () => {
    render(<ImportControlRoomView model={model({ kind: "empty", serverVersion: 0 })} onIntent={() => {}} />);
    expect(screen.getByRole("heading", { name: "Import control room" })).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Start with a supplier sheet" })).toBeTruthy();
    expect(screen.getByText("No local state has been inferred.")).toBeTruthy();
    expect(screen.getByRole("list", { name: "Import run progress" }).getAttribute("tabindex")).toBe("0");
  });

  it("golden 01 detects a clean CSV table before upload", async () => {
    const intents: unknown[] = [];
    const view = render(<ImportControlRoomView model={model({ kind: "empty", serverVersion: 0 })} onIntent={(intent) => intents.push(intent)} />);

    const file = new File([
      "SKU,Title,Price,Specifications\n",
      "GRILL-001,Compact Gas Grill,12999,2 burner\n",
      "GRILL-002,Family Gas Grill,18999,4 burner\n"
    ], "golden-01.csv", { type: "text/csv" });
    const fileInput = view.container.querySelector<HTMLInputElement>('input[type="file"]');
    expect(fileInput).not.toBeNull();

    fireEvent.change(fileInput!, { target: { files: [file] } });

    expect(await view.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();
    expect(view.getByText("Header row 1")).toBeTruthy();
    expect(view.getByText("Data rows 2–3")).toBeTruthy();
    expect(intents).toEqual([]);
  });

  it("renders repair state without revealing raw evidence", () => {
    render(<ImportControlRoomView model={model({ kind: "repair_required", serverVersion: 4, importRunId: "run-123456789", applyLedgerId: "ledger-123456789", reasonCode: "apply_failed" })} onIntent={() => {}} />);
    expect(screen.getByRole("heading", { name: "Repair required" })).toBeTruthy();
    expect(screen.queryByText("raw recovery evidence")).toBeNull();
  });

  it("keeps workspace metadata out of nested complementary landmarks", () => {
    const { container } = render(<ImportControlRoomView model={model({ kind: "validation_blocked", serverVersion: 9, importRunId: "run-123456789", previewHash: `sha256:${"a".repeat(64)}`, blockingIssueCount: 3 })} onIntent={() => {}} />);
    expect(container.querySelector(".workspace aside")).toBeNull();
  });
});

function model(projection: ImportControlRoomProjection) {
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
