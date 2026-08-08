import React from "react";
import { describe, expect, it, vi } from "vitest";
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

  it("renders repair state without revealing raw evidence", () => {
    render(<ImportControlRoomView model={model({ kind: "repair_required", serverVersion: 4, importRunId: "run-123456789", applyLedgerId: "ledger-123456789", reasonCode: "apply_failed" })} onIntent={() => {}} />);
    expect(screen.getByRole("heading", { name: "Repair required" })).toBeTruthy();
    expect(screen.queryByText("raw recovery evidence")).toBeNull();
  });

  it("keeps workspace metadata out of nested complementary landmarks", () => {
    const { container } = render(<ImportControlRoomView model={model({ kind: "validation_blocked", serverVersion: 9, importRunId: "run-123456789", previewHash: `sha256:${"a".repeat(64)}`, blockingIssueCount: 3 })} onIntent={() => {}} />);
    expect(container.querySelector(".workspace aside")).toBeNull();
  });

  it("renders accessible safe mapping decisions without raw or opaque suggestion material", () => {
    const onIntent = vi.fn();
    render(<ImportControlRoomView model={{
      ...model({ kind: "mapping", serverVersion: 7, parseRunId: "parse-private", mappingRunId: "mapping-private", reviewedCount: 0, suggestionCount: 2, mappingState: "review_ready" }),
      actions: ["review_mapping_suggestion"],
      suggestions: [
        { ordinal: 1, suggestionType: "category", targetField: "category", confidence: 91, reasonCode: "provider_normalized_value_v1", status: "suggested", provider: "gemini", editable: true },
        { ordinal: 2, suggestionType: "column_mapping", targetField: "display_name", confidence: 100, reasonCode: "header_dictionary_exact_v1", status: "suggested", provider: "none", editable: false }
      ]
    }} onIntent={onIntent} />);

    expect(screen.getByRole("table", { name: "Mapping suggestion review" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Accept suggestion 2" }));
    expect(onIntent).toHaveBeenCalledWith({ type: "review_mapping_suggestion", suggestionIndex: 1, decision: "accept" });
    const edit = screen.getByRole("textbox", { name: "Edit suggestion 1" });
    fireEvent.change(edit, { target: { value: "Produce" } });
    fireEvent.click(screen.getByRole("button", { name: "Save edit for suggestion 1" }));
    expect(onIntent).toHaveBeenCalledWith({ type: "review_mapping_suggestion", suggestionIndex: 0, decision: "edit", editedValue: "Produce" });
    expect(document.body.textContent).not.toContain("mapping-private");
    expect(document.body.textContent).not.toContain("parse-private");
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
