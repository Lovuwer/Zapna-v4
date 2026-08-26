import React from "react";
import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import "@testing-library/jest-dom/vitest";
import { ImportControlRoomView } from "./import-control-room-view";

afterEach(cleanup);

describe("V5-002/T03 mapping profile workflow", () => {
  it("discloses bounded sample sharing before the first Gemini request", () => {
    const intents: unknown[] = [];
    render(<ImportControlRoomView model={model({
      projection: { kind: "staged", serverVersion: 3, uploadId: "upload", parseRunId: "parse", rowCount: 2, parseRunVersion: 1 },
      actions: ["start_mapping"]
    })} onIntent={(intent) => intents.push(intent)} />);

    expect(screen.getByText(/Gemini will receive only a bounded sample/i)).toBeTruthy();
    expect(intents).toEqual([]);
    fireEvent.click(screen.getByRole("button", { name: /review mapping with gemini/i }));
    expect(intents).toEqual([{ type: "start_mapping", providerMode: "provider_if_available" }]);
  });

  it("covers golden 06-09 with human-readable mapping review and distinct identity facts", () => {
    const intents: unknown[] = [];
    render(<ImportControlRoomView model={model({
      projection: { kind: "mapping", serverVersion: 4, parseRunId: "parse", mappingRunId: "mapping", reviewedCount: 0, suggestionCount: 2, mappingState: "review_ready" },
      actions: ["record_mapping_decision", "create_mapping_profile"],
      mappingSuggestions: [
        { index: 0, sourceColumn: "Column 1", targetField: "item_code", targetLabel: "Item Code", examples: ["100482", "100483"], status: "suggested", provider: "gemini" },
        { index: 1, sourceColumn: "Column 2", targetField: "barcode", targetLabel: "Barcode / GTIN", examples: ["8901234567890", "8901234567891"], status: "suggested", provider: "gemini" }
      ]
    })} onIntent={(intent) => intents.push(intent)} />);

    expect(screen.getByText("Which column uniquely identifies a product in your software?")).toBeTruthy();
    expect(screen.getByText("Zapna uses this to recognize the same product the next time you upload inventory.")).toBeTruthy();
    expect(screen.getByText(/if Coca-Cola has item code `100482` every time your software exports it, choose Item Code\./i)).toBeTruthy();
    expect(screen.getByText(/Item Code.*recommended/i)).toBeTruthy();
    expect(screen.getByText("100482 · 100483")).toBeTruthy();
    expect(screen.getByText("8901234567890 · 8901234567891")).toBeTruthy();
    expect(screen.getByText("Barcode / GTIN")).toBeTruthy();

    fireEvent.click(screen.getAllByRole("button", { name: "Confirm" })[0]!);
    fireEvent.click(screen.getAllByRole("button", { name: "Ignore" })[1]!);
    expect(intents).toEqual([
      { type: "record_mapping_decision", suggestionIndex: 0, decision: { kind: "accept" } },
      { type: "record_mapping_decision", suggestionIndex: 1, decision: { kind: "reject" } }
    ]);
  });

  it("golden 41 keeps an ambiguous normalized-header collision unresolved until the operator chooses", () => {
    render(<ImportControlRoomView model={model({
      projection: { kind: "mapping", serverVersion: 7, parseRunId: "parse", mappingRunId: "mapping", reviewedCount: 0, suggestionCount: 1, mappingState: "review_ready" },
      actions: ["record_mapping_decision", "create_mapping_profile"],
      mappingSuggestions: [
        { index: 0, sourceColumn: "Column 3", targetField: "display_name", targetLabel: "Product name", examples: ["Coca Cola 750ml"], status: "suggested", provider: "none", needsClarification: true }
      ]
    })} onIntent={() => {}} />);

    expect(screen.getByText(/needs your choice/i)).toBeTruthy();
    expect(screen.getByRole("button", { name: /save confirmed mapping/i })).toBeDisabled();
  });
});

function model(input: { projection: Record<string, unknown>; actions: readonly string[]; mappingSuggestions?: readonly Record<string, unknown>[] }) {
  return {
    projection: input.projection,
    tenantLabel: "tenant",
    storeLabel: "store",
    outletLabel: "outlet",
    deviceEpoch: "device",
    actions: input.actions,
    busy: false,
    ...(input.mappingSuggestions ? { mappingSuggestions: input.mappingSuggestions } : {})
  } as any;
}
