import React from "react";
import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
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
    actions: [],
    busy: false
  };
}
