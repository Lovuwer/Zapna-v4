import React from "react";
import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import "@testing-library/jest-dom/vitest";
import {
  MappingDisclosureAction,
  MappingProfileReviewPanel,
  type SafeMappingReviewSuggestion
} from "./mapping-profile-workflow";

afterEach(cleanup);

describe("V5-002/T03 mapping profile workflow", () => {
  it("discloses bounded sample sharing before the first Gemini request", () => {
    const starts: string[] = [];
    render(<MappingDisclosureAction onStart={() => starts.push("gemini")} />);

    expect(screen.getByText(/Gemini will receive only a bounded sample/i)).toBeTruthy();
    expect(screen.getByText(/source headers, representative rows, per-column statistics, the deterministic proposal/i)).toBeTruthy();
    expect(starts).toEqual([]);
    fireEvent.click(screen.getByRole("button", { name: /review mapping with gemini/i }));
    expect(starts).toEqual(["gemini"]);
  });

  it("covers golden 06-09 with human-readable mapping review and distinct identity facts", () => {
    const decisions: unknown[] = [];
    render(<MappingProfileReviewPanel
      suggestions={suggestions()}
      loading={false}
      error={null}
      busyIndex={null}
      profileConfirmed={false}
      canSave={false}
      onConfirm={(index) => decisions.push({ index, kind: "accept" })}
      onIgnore={(index) => decisions.push({ index, kind: "reject" })}
      onEdit={(index, targetField) => decisions.push({ index, kind: "edit", targetField })}
      onProfileConfirmation={() => {}}
      onSave={() => {}}
    />);

    expect(screen.getByText("Which column uniquely identifies a product in your software?")).toBeTruthy();
    expect(screen.getByText("Zapna uses this to recognize the same product the next time you upload inventory.")).toBeTruthy();
    expect(screen.getByText(/if Coca-Cola has item code/i)).toBeTruthy();
    expect(screen.getAllByText(/Item Code.*recommended/i).length).toBeGreaterThan(0);
    expect(screen.getByText("100482 · 100483")).toBeTruthy();
    expect(screen.getByText("8901234567890 · 8901234567891")).toBeTruthy();
    expect(screen.getAllByText("Barcode / GTIN").length).toBeGreaterThan(0);

    fireEvent.click(screen.getAllByRole("button", { name: "Confirm" })[0]!);
    fireEvent.click(screen.getAllByRole("button", { name: "Ignore" })[1]!);
    expect(decisions).toEqual([{ index: 0, kind: "accept" }, { index: 1, kind: "reject" }]);
  });

  it("persists only after every mapping is reviewed and the operator explicitly confirms reuse", () => {
    const saves: string[] = [];
    const view = render(<MappingProfileReviewPanel
      suggestions={suggestions().map((item) => ({ ...item, status: "accepted" as const }))}
      loading={false}
      error={null}
      busyIndex={null}
      profileConfirmed={false}
      canSave
      onConfirm={() => {}}
      onIgnore={() => {}}
      onEdit={() => {}}
      onProfileConfirmation={() => {}}
      onSave={() => saves.push("saved")}
    />);

    expect(view.getByRole("button", { name: /save confirmed mapping/i })).toBeDisabled();
    expect(saves).toEqual([]);
  });

  it("golden 41 keeps an ambiguous normalized-header collision unresolved until the operator chooses", () => {
    const ambiguous: SafeMappingReviewSuggestion = {
      index: 0,
      sourceColumn: "Column 3",
      targetField: "display_name",
      targetLabel: "Product name",
      examples: ["Coca Cola 750ml"],
      status: "suggested",
      provider: "none",
      needsClarification: true
    };
    render(<MappingProfileReviewPanel
      suggestions={[ambiguous]}
      loading={false}
      error={null}
      busyIndex={null}
      profileConfirmed={false}
      canSave={false}
      onConfirm={() => {}}
      onIgnore={() => {}}
      onEdit={() => {}}
      onProfileConfirmation={() => {}}
      onSave={() => {}}
    />);

    expect(screen.getByText(/needs your choice/i)).toBeTruthy();
    expect(screen.getByRole("button", { name: /save confirmed mapping/i })).toBeDisabled();
    expect(screen.getByRole("button", { name: "Confirm" })).toBeDisabled();
  });
});

function suggestions(): readonly SafeMappingReviewSuggestion[] {
  return [
    { index: 0, sourceColumn: "Column 1", targetField: "item_code", targetLabel: "Item Code", examples: ["100482", "100483"], status: "suggested", provider: "gemini", needsClarification: false },
    { index: 1, sourceColumn: "Column 2", targetField: "barcode", targetLabel: "Barcode / GTIN", examples: ["8901234567890", "8901234567891"], status: "suggested", provider: "gemini", needsClarification: false }
  ];
}
