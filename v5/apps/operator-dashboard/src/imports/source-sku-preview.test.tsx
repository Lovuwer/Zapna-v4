import React from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import "@testing-library/jest-dom/vitest";
import { ImportControlRoomView } from "./import-control-room-view";
import type { ImportControlRoomProjection } from "./import-control-room-model";
import type { HumanConfirmedMappingProfile, MappingProfileProposal } from "./mapping-profile-review";
import type { SourceSkuPreviewResponse } from "./source-sku-preview";

afterEach(cleanup);

const projection: ImportControlRoomProjection = {
  kind: "staged",
  serverVersion: 7,
  uploadId: "upload-1",
  parseRunId: "parse-1",
  rowCount: 2,
  parseRunVersion: 7
};

const model = {
  projection,
  tenantLabel: "tenant",
  storeLabel: "store",
  outletLabel: "outlet",
  deviceEpoch: "device",
  parseRunId: "parse-1",
  parseRunVersion: 7,
  actions: ["start_mapping"] as const,
  busy: false
};

const profile: HumanConfirmedMappingProfile = {
  mappingProfileId: "profile-1",
  profileVersion: 1,
  confirmationState: "human_confirmed",
  sourceShape: { sheetName: "Stock", headerRowNumber: 1, headers: ["ITEMCODE", "BARCODE", "ITEMNAME", "MRP", "SELLINGPRICE", "STOCK"] },
  sourceProductIdentity: { sourceHeader: "ITEMCODE", mappedFact: "item_code" },
  mappings: [
    { sourceHeader: "ITEMCODE", targetField: "item_code", ignored: false },
    { sourceHeader: "BARCODE", targetField: "barcode", ignored: false },
    { sourceHeader: "ITEMNAME", targetField: "display_name", ignored: false },
    { sourceHeader: "MRP", targetField: "mrp_paise", ignored: false },
    { sourceHeader: "SELLINGPRICE", targetField: "selling_price_paise", ignored: false },
    { sourceHeader: "STOCK", targetField: "stock_quantity", ignored: false }
  ]
};

const freshProposal: MappingProfileProposal = {
  proposalId: "proposal-fresh",
  mappingRows: [{
    sourceHeader: "ITEMCODE",
    examples: ["100482"],
    valueShape: "text",
    suggestedField: "item_code",
    providerSuggestedField: "item_code",
    explanation: "Stable item code.",
    providerExplanation: "Stable item code.",
    needsReview: false,
    canIgnore: true,
  }],
  sourceProductIdentity: {
    sourceHeader: "ITEMCODE",
    recommendedSourceHeader: "ITEMCODE",
    recommendation: "Recommended: Item Code",
    explanation: "Stable source identity.",
    example: "100482",
  },
};

const preview: SourceSkuPreviewResponse = {
  mappingProfileId: "profile-1",
  parseRunId: "parse-1",
  parseRunVersion: 7,
  summary: { total: 102, ready: 101, errors: 1, warnings: 1 },
  rows: [
    {
      sourceRowNumber: 2,
      status: "ready",
      sourceFacts: { sourceProductIdentity: "100482", itemCode: "100482", barcode: "8901234567890", rawName: "Coca-Cola 750ml", mrp: "45.00", sellingPrice: "42.00", stock: "17.000" },
      normalized: { itemCode: "100482", barcode: "8901234567890", rawName: "Coca-Cola 750ml", mrpPaise: 4500, sellingPricePaise: 4200, stockQuantity: 17, onlineStockQuantity: 17 },
      errors: [],
      warnings: []
    },
    {
      sourceRowNumber: 3,
      status: "error",
      sourceFacts: { sourceProductIdentity: "", itemCode: "", barcode: "8901234567891", rawName: "Pepsi 1L", mrp: "80", sellingPrice: "72", stock: "-2" },
      normalized: { itemCode: null, barcode: "8901234567891", rawName: "Pepsi 1L", mrpPaise: 8000, sellingPricePaise: 7200, stockQuantity: -2, onlineStockQuantity: 0 },
      errors: [{ code: "catalog_import.missing_required_field", field: "sourceProductIdentity", message: "This row has no value in the chosen product identifier column." }],
      warnings: [{ code: "catalog_import.negative_stock_clamped", field: "stock", message: "The source stock is retained, while online availability is set to zero." }]
    }
  ],
  page: { pageSize: 100, nextCursor: "offset:100" }
};

describe("validated Source SKU preview", () => {
  it("shows source facts, normalized values, and honest row counts after mapping confirmation", () => {
    render(<ImportControlRoomView
      model={model}
      onIntent={() => {}}
      mappingProfileReview={{ state: { confirmed: profile }, onSample: () => {}, onReview: () => {}, onConfirm: () => {} }}
      sourceSkuPreview={{ enabled: true, state: { data: preview }, onPreview: () => {} }}
    />);

    expect(screen.getByRole("heading", { name: /preview validated source skus/i })).toBeTruthy();
    expect(screen.getByText(/101 ready/i)).toBeTruthy();
    expect(screen.getByText(/1 needs attention/i)).toBeTruthy();
    expect(screen.getByText(/17\.000 \(17\)/i)).toBeTruthy();
    expect(screen.getByText(/4,500 paise/i)).toBeTruthy();
    expect(screen.getByText(/online availability is set to zero/i)).toBeTruthy();
    expect(screen.getByText(/chosen product identifier/i)).toBeTruthy();
    expect(screen.queryByRole("button", { name: /publish|import products/i })).toBeNull();
  });

  it("lets the operator request the next bounded page", () => {
    const onPreview = vi.fn();
    render(<ImportControlRoomView
      model={model}
      onIntent={() => {}}
      mappingProfileReview={{ state: { confirmed: profile }, onSample: () => {}, onReview: () => {}, onConfirm: () => {} }}
      sourceSkuPreview={{ enabled: true, state: { data: preview }, onPreview }}
    />);

    fireEvent.click(screen.getByRole("button", { name: /next page/i }));
    expect(onPreview).toHaveBeenCalledWith("offset:100");
  });

  it("returns a drifted trusted profile to the AI-assisted mapping review flow", () => {
    const onReview = vi.fn();
    render(<ImportControlRoomView
      model={model}
      onIntent={() => {}}
      mappingProfileReview={{ state: { confirmed: profile }, onSample: () => {}, onReview, onConfirm: () => {} }}
      sourceSkuPreview={{
        enabled: true,
        state: {
          problem: {
            code: "mapping.profile_drift_requires_review",
            title: "The inventory shape changed. Review the mapping again.",
            retryable: false,
            mappingReviewRequired: true,
          },
        },
        onPreview: () => {},
      }}
    />);

    expect(screen.getByText(/inventory shape changed/i)).toBeTruthy();
    const review = screen.getByRole("button", { name: /review mapping with ai/i });
    expect(review).toBeDisabled();
    fireEvent.click(screen.getByRole("checkbox", { name: /understand what sample data will be sent/i }));
    expect(review).toBeEnabled();
    fireEvent.click(review);
    expect(onReview).toHaveBeenCalledWith(true);
  });

  it("shows a fresh mapping proposal even while the old preview drift problem is still present", () => {
    render(<ImportControlRoomView
      model={model}
      onIntent={() => {}}
      mappingProfileReview={{ state: { proposal: freshProposal }, onSample: () => {}, onReview: () => {}, onConfirm: () => {} }}
      sourceSkuPreview={{
        enabled: true,
        state: {
          problem: {
            code: "mapping.profile_drift_requires_review",
            title: "The inventory shape changed. Review the mapping again.",
            retryable: false,
            mappingReviewRequired: true,
          },
        },
        onPreview: () => {},
      }}
    />);

    expect(screen.getByRole("heading", { name: /we think we understood your inventory file/i })).toBeTruthy();
    expect(screen.queryByRole("heading", { name: /review the sample-data disclosure/i })).toBeNull();
  });
});
