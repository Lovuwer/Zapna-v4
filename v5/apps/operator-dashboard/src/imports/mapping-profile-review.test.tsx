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
    const intents: unknown[] = [];

    render(<ImportControlRoomView model={model} onIntent={(intent) => intents.push(intent)} />);

    expect(screen.getByText(/only the selected sheet headers and a small sample of rows/i)).toBeTruthy();
    const reviewButton = screen.getByRole("button", { name: /review mapping with ai/i });
    expect(reviewButton).toBeDisabled();
    expect(intents).toEqual([]);

    fireEvent.click(screen.getByRole("checkbox", { name: /i understand/i }));
    expect(reviewButton).not.toBeDisabled();
    fireEvent.click(reviewButton);

    expect(intents).toEqual([{ type: "start_mapping", providerMode: "provider_if_available" }]);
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
      model={model}
      onIntent={() => {}}
      mappingProfileReview={{
        state: { proposal },
        onSample: () => {},
        onReview: () => {},
        onConfirm: (sourceProductIdentity, mappings) => confirmations.push({ sourceProductIdentity, mappings })
      }}
    />);

    expect(screen.getByRole("heading", { name: /we think we understood your inventory file/i })).toBeTruthy();
    expect(screen.getByText(/100482, 100483/)).toBeTruthy();
    expect(screen.getByText(/ai review suggests selling price/i)).toBeTruthy();
    expect(screen.queryByText("selling_price_paise")).toBeNull();

    const identity = screen.getByLabelText("Source Product Identity") as HTMLSelectElement;
    expect(identity.value).toBe("ITEMCODE");
    expect(screen.getByText(/recommended: item code/i)).toBeTruthy();
    expect(screen.getByText(/recognize the same product the next time/i)).toBeTruthy();
    expect(screen.getByText(/100482 every time/i)).toBeTruthy();

    const confirm = screen.getByRole("button", { name: /confirm mapping/i });
    expect(confirm).toBeDisabled();
    fireEvent.change(screen.getByLabelText("RATE meaning"), { target: { value: "selling_price_paise" } });
    fireEvent.change(screen.getByLabelText("COMMENT meaning"), { target: { value: "__ignore__" } });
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
});
