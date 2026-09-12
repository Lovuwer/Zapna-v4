import React from "react";
import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import "@testing-library/jest-dom/vitest";
import { ImportControlRoomView } from "./import-control-room-view";
import type { ImportControlRoomProjection } from "./import-control-room-model";
import type { MappingDecision, MappingProfileProposal } from "./mapping-profile-review";

afterEach(cleanup);

const projection: ImportControlRoomProjection = {
  kind: "staged",
  serverVersion: 7,
  uploadId: "upload-1",
  parseRunId: "parse-1",
  rowCount: 12,
  parseRunVersion: 7
};

const model = {
  projection,
  tenantLabel: "tenant",
  storeLabel: "store",
  outletLabel: "outlet",
  deviceEpoch: "device",
  actions: ["start_mapping"] as const,
  busy: false
};

describe("mapping profile review", () => {
  it("golden 41 requires the operator to acknowledge the AI sample disclosure before review", () => {
    const reviews: boolean[] = [];
    const intents: unknown[] = [];

    render(<ImportControlRoomView
      model={model}
      onIntent={(intent) => intents.push(intent)}
      mappingProfileReview={{
        state: {},
        onSample: () => {},
        onReview: (acknowledged) => reviews.push(acknowledged),
        onConfirm: () => {}
      }}
    />);

    expect(screen.getByText(/only the selected sheet headers and a small sample of rows/i)).toBeTruthy();
    const reviewButton = screen.getByRole("button", { name: /review mapping with ai/i });
    expect(reviewButton).toBeDisabled();
    expect(reviews).toEqual([]);
    expect(intents).toEqual([]);

    fireEvent.click(screen.getByRole("checkbox", { name: /i understand/i }));
    expect(reviewButton).not.toBeDisabled();
    fireEvent.click(reviewButton);

    expect(reviews).toEqual([true]);
    expect(intents).toEqual([]);
  });

  it("golden 07 and 08 let the operator edit ambiguity, ignore extras, and keep Item Code separate from barcode", () => {
    const proposal: MappingProfileProposal = {
      proposalId: "proposal-1",
      mappingRows: [
        { sourceHeader: "ITEMCODE", examples: ["100482", "100483"], valueShape: "integer-like", suggestedField: "item_code", providerSuggestedField: "item_code", explanation: "This looks like the store item code.", providerExplanation: "Stable item code.", needsReview: false, canIgnore: true },
        { sourceHeader: "BARCODE", examples: ["8901234567890", "8901234567891"], valueShape: "barcode-like", suggestedField: "barcode", providerSuggestedField: "barcode", explanation: "This looks like a barcode.", providerExplanation: "Barcode-shaped source fact.", needsReview: false, canIgnore: true },
        { sourceHeader: "ITEMNAME", examples: ["Coca-Cola 750ml", "Pepsi 1L"], valueShape: "text", suggestedField: "display_name", providerSuggestedField: "display_name", explanation: "This looks like the product name.", providerExplanation: "Product name.", needsReview: false, canIgnore: true },
        { sourceHeader: "RATE", examples: ["42", "72"], valueShape: "integer-like", suggestedField: null, providerSuggestedField: "selling_price_paise", explanation: "RATE is ambiguous; choose what this column means.", providerExplanation: "Likely selling price.", needsReview: true, canIgnore: true },
        { sourceHeader: "COMMENT", examples: ["promo"], valueShape: "text", suggestedField: null, providerSuggestedField: null, explanation: "No safe automatic meaning was found.", providerExplanation: null, needsReview: true, canIgnore: true },
        { sourceHeader: "CLOSING STOCK", examples: ["14", "32"], valueShape: "integer-like", suggestedField: "stock_quantity", providerSuggestedField: "stock_quantity", explanation: "This looks like current stock.", providerExplanation: "Current stock.", needsReview: false, canIgnore: true }
      ],
      sourceProductIdentity: {
        recommendedSourceHeader: "ITEMCODE",
        recommendation: "Recommended: Item Code",
        explanation: "Zapna uses this to recognize the same product the next time you upload inventory.",
        example: "If Coca-Cola has item code 100482 every time your software exports it, choose Item Code."
      }
    };
    const confirmations: Array<{ sourceProductIdentity: string; mappings: readonly MappingDecision[] }> = [];

    render(<ImportControlRoomView
      model={{ ...model, actions: ["start_mapping", "create_import_run"] as const }}
      onIntent={() => {}}
      mappingProfileReview={{
        state: { proposal },
        onSample: () => {},
        onReview: () => {},
        onConfirm: (sourceProductIdentity, mappings) => confirmations.push({ sourceProductIdentity, mappings })
      }}
    />);

    expect(screen.getByRole("heading", { name: /we think we understood your inventory file/i })).toBeTruthy();
    expect(screen.getAllByText(/matched 4 of 6 columns/i).length).toBeGreaterThan(0);
    expect(screen.queryByText(/100482, 100483/)).toBeNull();
    expect(screen.getByText(/ai review suggests selling price/i)).toBeTruthy();
    expect(screen.queryByText("selling_price_paise")).toBeNull();
    expect(screen.queryByText(/integer-like/i)).toBeNull();
    expect(screen.queryByRole("button", { name: /create import run/i })).toBeNull();

    const identity = screen.getByLabelText("Source Product Identity");
    expect(identity).toHaveTextContent("ITEMCODE");
    expect(screen.getByText(/recommended: item code/i)).toBeTruthy();
    expect(screen.getByText(/recognize the same product the next time/i)).toBeTruthy();
    expect(screen.getByText(/100482 every time/i)).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: /review all columns/i }));
    expect(screen.getByText(/100482, 100483/)).toBeTruthy();

    const confirm = screen.getByRole("button", { name: /confirm mapping/i });
    expect(confirm).toBeDisabled();
    fireEvent.click(screen.getByLabelText("RATE meaning"));
    fireEvent.pointerDown(screen.getByRole("option", { name: "Selling price" }));
    fireEvent.click(screen.getByRole("option", { name: "Selling price" }));
    fireEvent.click(screen.getByLabelText("COMMENT meaning"));
    fireEvent.pointerDown(screen.getByRole("option", { name: "Ignore this column" }));
    fireEvent.click(screen.getByRole("option", { name: "Ignore this column" }));
    expect(confirm).not.toBeDisabled();
    fireEvent.click(confirm);

    expect(confirmations).toEqual([{
      sourceProductIdentity: "ITEMCODE",
      mappings: [
        { sourceHeader: "ITEMCODE", targetField: "item_code" },
        { sourceHeader: "BARCODE", targetField: "barcode" },
        { sourceHeader: "ITEMNAME", targetField: "display_name" },
        { sourceHeader: "RATE", targetField: "selling_price_paise" },
        { sourceHeader: "COMMENT", targetField: null },
        { sourceHeader: "CLOSING STOCK", targetField: "stock_quantity" }
      ]
    }]);
  });

  it("allows another explicitly selected stable field to be used only as Source Product Identity", () => {
    const proposal: MappingProfileProposal = {
      proposalId: "proposal-local",
      mappingRows: [
        { sourceHeader: "LOCALKEY", examples: ["A-100", "A-101"], valueShape: "text", suggestedField: null, providerSuggestedField: null, explanation: "No safe automatic meaning was found.", providerExplanation: null, needsReview: true, canIgnore: true },
        { sourceHeader: "ITEMNAME", examples: ["Store-made Bread", "Store-made Bun"], valueShape: "text", suggestedField: "display_name", providerSuggestedField: "display_name", explanation: "Product name.", providerExplanation: "Product name.", needsReview: false, canIgnore: true },
        { sourceHeader: "NRPRICE", examples: ["38", "12"], valueShape: "integer-like", suggestedField: "selling_price_paise", providerSuggestedField: "selling_price_paise", explanation: "Selling price.", providerExplanation: "Selling price.", needsReview: false, canIgnore: true },
        { sourceHeader: "BALQTY", examples: ["11", "18"], valueShape: "integer-like", suggestedField: "stock_quantity", providerSuggestedField: "stock_quantity", explanation: "Current stock.", providerExplanation: "Current stock.", needsReview: false, canIgnore: true }
      ],
      sourceProductIdentity: {
        recommendedSourceHeader: null,
        recommendation: "Choose a stable product identifier",
        explanation: "Zapna uses this to recognize the same product the next time you upload inventory.",
        example: "Choose a column whose value stays the same for the same sellable product across exports."
      }
    };
    const confirmations: Array<{ sourceProductIdentity: string; mappings: readonly MappingDecision[] }> = [];

    render(<ImportControlRoomView
      model={model}
      onIntent={() => {}}
      mappingProfileReview={{
        state: { proposal },
        onSample: () => {},
        onReview: () => {},
        onConfirm: (sourceProductIdentity, mappings) => confirmations.push({ sourceProductIdentity, mappings })
      }}
    />);

    const confirm = screen.getByRole("button", { name: /confirm mapping/i });
    expect(confirm).toBeDisabled();
    fireEvent.click(screen.getByLabelText("Source Product Identity"));
    fireEvent.pointerDown(screen.getByRole("option", { name: "LOCALKEY" }));
    fireEvent.click(screen.getByRole("option", { name: "LOCALKEY" }));
    expect(screen.getByLabelText("LOCALKEY meaning")).toHaveTextContent("Product identifier only");
    expect(confirm).not.toBeDisabled();
    fireEvent.click(confirm);


    expect(confirmations).toEqual([{
      sourceProductIdentity: "LOCALKEY",
      mappings: [
        { sourceHeader: "LOCALKEY", targetField: null },
        { sourceHeader: "ITEMNAME", targetField: "display_name" },
        { sourceHeader: "NRPRICE", targetField: "selling_price_paise" },
        { sourceHeader: "BALQTY", targetField: "stock_quantity" }
      ]
    }]);
  });
});
