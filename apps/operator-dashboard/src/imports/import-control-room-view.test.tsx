import React from "react";
import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { ImportControlRoomView } from "./import-control-room-view";

describe("import control room view", () => {
  it("renders a backend-owned empty state without fake progress", () => {
    render(<ImportControlRoomView projection={{ kind: "empty", serverVersion: 0 }} />);
    expect(screen.getByRole("heading", { name: "Import control room" })).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Start with a supplier sheet" })).toBeTruthy();
    expect(screen.getByText("No local state has been inferred.")).toBeTruthy();
  });

  it("renders repair state without revealing raw evidence", () => {
    render(<ImportControlRoomView projection={{ kind: "repair_required", serverVersion: 4, importRunId: "run-123456789", applyLedgerId: "ledger-123456789", reasonCode: "apply_failed" }} />);
    expect(screen.getByRole("heading", { name: "Repair required" })).toBeTruthy();
    expect(screen.queryByText("raw recovery evidence")).toBeNull();
  });
});
