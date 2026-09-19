import "@testing-library/jest-dom/vitest";
import React from "react";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { CatalogEnrichmentProposal } from "./catalog-enrichment";
import type { CatalogPublicationPreview } from "./catalog-publication";
import { ImportSnapshotRoute } from "./import-snapshot-route";
import type { ImportSnapshot, ImportSnapshotClient } from "./import-snapshot-client";

const awaiting: ImportSnapshot = {
  snapshotId: "11111111-1111-4111-8111-111111111111",
  version: 1,
  state: "awaiting_table_selection",
  scope: { storeId: "store:pilot", outletId: "outlet:pilot" },
  file: {
    name: "stock.csv",
    contentType: "text/csv",
    sizeBytes: 40,
    sha256: `sha256:${"a".repeat(64)}`,
  },
  detection: {
    suggestedSheetName: "CSV",
    ambiguous: false,
    tables: [{
      sheetName: "CSV",
      suggestedHeaderRowNumber: 1,
      headers: ["Item Code", "Commodity/Item", "MRP", "Quantity", "Rate"],
      detectedRowCount: 2,
    }],
  },
};

const ready: ImportSnapshot = {
  ...awaiting,
  version: 2,
  state: "ready_for_mapping",
  selection: {
    sheetName: "CSV",
    headerRowNumber: 1,
    headers: ["Item Code", "Commodity/Item", "MRP", "Quantity", "Rate"],
    sourceShapeHash: `sha256:${"b".repeat(64)}`,
    counts: { detected: 2, parseValid: 1, parserError: 1 },
  },
};

const suggestedPreview = {
  sheetName: "CSV",
  headerRowNumber: 1,
  headers: ["Item Code", "Commodity/Item", "MRP", "Quantity", "Rate"],
  detectedRowCount: 2,
} as const;

function mappingClientDefaults(): Pick<
  ImportSnapshotClient,
  "readMappingState" | "proposeMapping" | "confirmMapping" | "materializeSourceSkus" | "readPreparation" | "prepareCatalog" |
  "reviewCatalogAttention" | "acceptCatalogReady" | "previewCatalogPublication" | "publishCatalogPublication"
> {
  return {
    readMappingState: vi.fn(async ({ snapshot }) => ({
      ok: true as const,
      data: {
        importSnapshotId: snapshot.snapshotId,
        importSnapshotVersion: snapshot.version,
        sourceProductIdentityRecommendation: {
          sourceHeader: "Item Code",
          recommendation: "Recommended: Item Code",
          explanation: "Use this stable store identifier to recognize the same sellable product across exports. You can change it before AI review.",
          example: "Example from this export: 1001",
        },
        mappingProposal: null,
        mappingProfile: null,
      },
    })),
    proposeMapping: vi.fn(async () => { throw new Error("unexpected mapping proposal"); }),
    confirmMapping: vi.fn(async () => { throw new Error("unexpected mapping confirmation"); }),
    materializeSourceSkus: vi.fn(async () => { throw new Error("unexpected Source SKU materialization"); }),
    readPreparation: vi.fn(async ({ snapshot, mappingProfileId }) => ({
      ok: true as const,
      data: {
        state: "not_started" as const,
        mappingProfileId,
        importSnapshotId: snapshot.snapshotId,
        importSnapshotVersion: snapshot.version,
        progress: null,
      },
    })),
    prepareCatalog: vi.fn(async () => { throw new Error("unexpected catalog preparation"); }),
    reviewCatalogAttention: vi.fn(async () => { throw new Error("unexpected catalog attention review"); }),
    acceptCatalogReady: vi.fn(async () => { throw new Error("unexpected Ready acceptance"); }),
    previewCatalogPublication: vi.fn(async () => { throw new Error("unexpected catalog preview"); }),
    publishCatalogPublication: vi.fn(async () => { throw new Error("unexpected catalog publication"); }),
  };
}

const mappingProposal = {
  proposalId: "proposal-95",
  mappingRows: [
    { sourceHeader: "Item Code", examples: ["1001", "1002"], valueShape: "integer-like", suggestedField: "item_code", providerSuggestedField: "item_code", explanation: "Stable item code.", providerExplanation: "Stable item code.", needsReview: false, canIgnore: true },
    { sourceHeader: "Commodity/Item", examples: ["Milk", "Bread"], valueShape: "text", suggestedField: "display_name", providerSuggestedField: "display_name", explanation: "Product name.", providerExplanation: "Product name.", needsReview: false, canIgnore: true },
    { sourceHeader: "MRP", examples: ["30", "45"], valueShape: "integer-like", suggestedField: "mrp_paise", providerSuggestedField: "mrp_paise", explanation: "MRP.", providerExplanation: "MRP.", needsReview: false, canIgnore: true },
    { sourceHeader: "Quantity", examples: ["4", "2"], valueShape: "integer-like", suggestedField: "stock_quantity", providerSuggestedField: "stock_quantity", explanation: "Current stock.", providerExplanation: "Current stock.", needsReview: false, canIgnore: true },
    { sourceHeader: "Rate", examples: ["28", "42"], valueShape: "integer-like", suggestedField: "selling_price_paise", providerSuggestedField: "selling_price_paise", explanation: "Selling price.", providerExplanation: "Selling price.", needsReview: false, canIgnore: true },
  ],
  sourceProductIdentity: {
    sourceHeader: "Item Code",
    recommendedSourceHeader: "Item Code",
    recommendation: "Confirmed: Item Code",
    explanation: "Zapna uses this to recognize the same product the next time you upload inventory.",
    example: "1001",
  },
} as const;

const confirmedProfile = {
  mappingProfileId: "profile-95",
  profileVersion: 1,
  confirmationState: "human_confirmed",
  importSnapshot: {
    snapshotId: ready.snapshotId,
    version: ready.version,
    sourceShapeHash: ready.selection!.sourceShapeHash,
  },
  sourceShape: {
    sheetName: "CSV",
    headerRowNumber: 1,
    headers: ["Item Code", "Commodity/Item", "MRP", "Quantity", "Rate"],
  },
  sourceProductIdentity: { sourceHeader: "Item Code", mappedFact: "item_code" },
  mappings: [
    { sourceHeader: "Item Code", targetField: "item_code", ignored: false },
    { sourceHeader: "Commodity/Item", targetField: "display_name", ignored: false },
    { sourceHeader: "MRP", targetField: "mrp_paise", ignored: false },
    { sourceHeader: "Quantity", targetField: "stock_quantity", ignored: false },
    { sourceHeader: "Rate", targetField: "selling_price_paise", ignored: false },
  ],
} as const;

const sourceSkuPreview = {
  mappingProfileId: "profile-95",
  mappingProfileVersion: 1,
  importSnapshotId: ready.snapshotId,
  importSnapshotVersion: ready.version,
  sourceShapeHash: ready.selection!.sourceShapeHash,
  reconciliation: {
    detected: 2,
    parseValid: 1,
    parserError: 1,
    materialized: 2,
    ready: 1,
    errors: 1,
  },
  summary: { total: 2, ready: 1, errors: 1, warnings: 0 },
  rows: [
    {
      sourceRowNumber: 2,
      sourceRowHash: "sha256:row-2",
      status: "ready",
      sourceFacts: { sourceProductIdentity: "1001", itemCode: "1001", barcode: null, rawName: "Milk", mrp: "30", sellingPrice: "28", stock: "4" },
      normalized: { itemCode: "1001", barcode: null, rawName: "Milk", mrpPaise: 3000, sellingPricePaise: 2800, stockQuantity: 4, onlineStockQuantity: 4 },
      errors: [],
      warnings: [],
    },
    {
      sourceRowNumber: 3,
      sourceRowHash: "sha256:row-3",
      status: "error",
      sourceFacts: { sourceProductIdentity: "1002", itemCode: "1002", barcode: null, rawName: "Bread", mrp: "45", sellingPrice: null, stock: null },
      normalized: { itemCode: "1002", barcode: null, rawName: "Bread", mrpPaise: 4500, sellingPricePaise: null, stockQuantity: null, onlineStockQuantity: null },
      errors: [{ code: "import_snapshot.source_row_column_count_mismatch", field: "sourceRow", message: "Source row has fewer columns than the confirmed inventory table." }],
      warnings: [],
    },
  ],
  page: { pageSize: 100 },
} as const;

const completedCatalogProposal = {
  proposalId: "catalog-proposal-97",
  mappingProfileId: confirmedProfile.mappingProfileId,
  parseRunId: ready.snapshotId,
  parseRunVersion: ready.version,
  taxonomy: [{
    categoryId: "chips-namkeens",
    displayName: "Chips & Namkeens",
    parentCategoryId: null,
  }],
  products: {
    summary: { ready: 1, attention: 0, excluded: 1 },
    readyExamples: [{
      sourceProductIdentity: "1001",
      sourceName: "Milk",
      displayName: "Milk",
      categoryId: "chips-namkeens",
      familyName: "Milk",
      variantLabel: "Milk",
    }],
    excludedExamples: [{
      sourceRowNumber: 3,
      sourceProductIdentity: "1002",
      sourceName: "Bread",
      issueCodes: ["import_snapshot.source_row_column_count_mismatch"],
    }],
  },
  names: {
    summary: { ready: 1, attention: 0 },
    examples: [{
      sourceProductIdentity: "1001",
      sourceName: "Milk",
      displayName: "Milk",
      confidence: 0.99,
      status: "ready",
      canAcceptProposal: true,
    }],
    attention: [],
  },
  categories: {
    summary: { ready: 1, attention: 0 },
    sourceCategoryMappings: [],
    individualMappings: [{
      sourceProductIdentity: "1001",
      sourceName: "Milk",
      categoryId: "chips-namkeens",
      confidence: 0.99,
      status: "ready",
    }],
    attention: [],
  },
  families: {
    summary: {
      sourceSkus: 1,
      proposedProducts: 1,
      additionalVariants: 0,
      confidentFamilies: 1,
      attentionFamilies: 0,
    },
    examples: [{
      familyRef: "family-1",
      displayName: "Milk",
      confidence: 0.99,
      status: "ready",
      canAcceptProposal: true,
      members: [{
        sourceProductIdentity: "1001",
        sourceName: "Milk",
        variantLabel: "Milk",
        canSeparate: true,
      }],
    }],
    attention: [],
  },
  references: {
    summary: { matching: 0, conflicts: 0 },
    examples: [],
    conflicts: [],
  },
  progress: {
    stage: "ready_for_review",
    totalProducts: 1,
    completedProducts: 1,
    failedProducts: 0,
    totalBatches: 1,
    completedBatches: 1,
    failedBatches: 0,
    retriedBatches: 0,
    remainingBatches: 0,
  },
} satisfies CatalogEnrichmentProposal;

const acceptedCatalogReview = {
  enrichmentReviewId: "review-97",
  accepted: { names: 1, categories: 1, families: 1, publishableProducts: 1 },
  attention: { names: 0, categories: 0, families: 0 },
} as const;

const customerCatalogPreview = {
  importId: "a".repeat(64),
  previewToken: "b".repeat(64),
  mappingProfileId: confirmedProfile.mappingProfileId,
  parseRunId: ready.snapshotId,
  parseRunVersion: ready.version,
  summary: {
    createdListings: 1,
    priceMrpChanges: 0,
    stockChanges: 0,
    newlyUnavailable: 0,
    enrichmentExceptions: 0,
    validationFailures: 1,
    quarantinedConflicts: 0,
    anomalies: 0,
  },
  customerPreview: {
    readyListingCount: 1,
    products: [{
      id: "product-1",
      name: "Milk",
      images: [],
      categoryId: "chips-namkeens",
      etaMins: 20,
      soldOut: false,
      variants: [{
        id: "variant-1",
        label: "Milk",
        price: 2800,
        mrp: 3000,
        displayPrice: "₹28",
        displayOriginalPrice: "₹30",
        displayDiscount: "7% off",
        unitLabel: "Milk",
        inStock: true,
      }],
    }],
  },
  rows: [{
    sourceRowNumber: 2,
    sourceProductIdentity: "1001",
    kind: "created_listing",
    before: null,
    after: {
      sellingPricePaise: 2800,
      mrpPaise: 3000,
      stockQuantity: 4,
      onlineStockQuantity: 4,
      available: true,
    },
    changes: ["price_mrp", "stock", "availability"],
    anomalies: [],
  }, {
    sourceRowNumber: 3,
    sourceProductIdentity: "1002",
    kind: "validation_failure",
    before: null,
    after: null,
    changes: [],
    anomalies: [],
  }],
} satisfies CatalogPublicationPreview;

describe("ImportSnapshotRoute", () => {
  afterEach(() => {
    vi.useRealTimers();
    cleanup();
  });

  it("uploads once, renders server detection, saves explicit table selection, and stops ready for mapping", async () => {
    const upload = vi.fn(async (_input: Parameters<ImportSnapshotClient["upload"]>[0]) => ({ ok: true as const, data: awaiting }));
    const selectTable = vi.fn(async (_input: Parameters<ImportSnapshotClient["selectTable"]>[0]) => ({ ok: true as const, data: ready }));
    const readCurrent = vi.fn(async () => ({ ok: true as const, data: null }));
    const client: ImportSnapshotClient = {
      ...mappingClientDefaults(),
      upload,
      selectTable,
      readCurrent,
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
    };
    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { name: "Upload your inventory" })).toBeTruthy();
    const file = new File(["Item Code,Commodity/Item,MRP,Quantity,Rate\n1001,Milk,30,4,28\n1002,Bread,45,2,42\n"], "stock.csv", { type: "text/csv" });
    fireEvent.change(screen.getByLabelText("Inventory file"), { target: { files: [file] } });

    expect(await screen.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();
    expect(screen.getByText("Item Code")).toBeTruthy();
    expect(screen.getByText("Commodity/Item")).toBeTruthy();
    expect(screen.getByText("2 products detected")).toBeTruthy();
    expect(upload).toHaveBeenCalledTimes(1);
    expect(upload.mock.calls[0]?.[0].file).toBe(file);

    fireEvent.change(screen.getByLabelText("Header row"), { target: { value: "1" } });
    fireEvent.click(screen.getByRole("button", { name: "Use this table" }));

    expect(await screen.findByRole("heading", { level: 1, name: "Inventory ready for mapping" })).toBeTruthy();
    expect(screen.getByText("1 product parsed cleanly")).toBeTruthy();
    expect(screen.getByText("1 product has a parser issue")).toBeTruthy();
    expect(selectTable).toHaveBeenCalledWith(expect.objectContaining({
      snapshotId: awaiting.snapshotId,
      expectedVersion: 1,
      sheetName: "CSV",
      headerRowNumber: 1,
    }));
    expect(screen.getByRole("heading", { name: /review the sample-data disclosure/i })).toBeTruthy();
    expect(await screen.findByRole("button", { name: /review mapping with ai/i })).toBeDisabled();
  });

  it("resumes the durable current snapshot after re-entry without re-uploading", async () => {
    const upload = vi.fn(async (_input: Parameters<ImportSnapshotClient["upload"]>[0]) => ({ ok: true as const, data: awaiting }));
    const selectTable = vi.fn(async (_input: Parameters<ImportSnapshotClient["selectTable"]>[0]) => ({ ok: true as const, data: ready }));
    const readCurrent = vi.fn(async () => ({ ok: true as const, data: ready }));
    const client: ImportSnapshotClient = {
      ...mappingClientDefaults(),
      upload,
      selectTable,
      readCurrent,
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
    };
    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { level: 1, name: "Inventory ready for mapping" })).toBeTruthy();
    await waitFor(() => expect(readCurrent).toHaveBeenCalledTimes(1));
    expect(upload).not.toHaveBeenCalled();
    expect(selectTable).not.toHaveBeenCalled();
    expect(screen.getAllByText("stock.csv")).not.toHaveLength(0);
  });

  it("lets the operator replace an immutable saved table with a new inventory file", async () => {
    const replacement: ImportSnapshot = {
      ...awaiting,
      snapshotId: "22222222-2222-4222-8222-222222222222",
      file: { ...awaiting.file, name: "corrected.csv" },
    };
    const upload = vi.fn(async (_input: Parameters<ImportSnapshotClient["upload"]>[0]) => ({ ok: true as const, data: replacement }));
    const client: ImportSnapshotClient = {
      ...mappingClientDefaults(),
      upload,
      readCurrent: vi.fn(async () => ({ ok: true as const, data: ready })),
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
      selectTable: vi.fn(async (_input) => ({ ok: true as const, data: ready })),
    };
    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { level: 1, name: "Inventory ready for mapping" })).toBeTruthy();
    await waitFor(() => expect(screen.getByLabelText("Inventory file")).toBeEnabled());
    const file = new File(
      ["Item Code,Commodity/Item,MRP,Quantity,Rate\n2001,Curd,35,8,33\n"],
      "corrected.csv",
      { type: "text/csv" },
    );
    fireEvent.change(screen.getByLabelText("Inventory file"), { target: { files: [file] } });

    expect(await screen.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();
    expect(screen.getAllByText("corrected.csv")).not.toHaveLength(0);
    expect(upload).toHaveBeenCalledTimes(1);
    expect(upload.mock.calls[0]?.[0].file).toBe(file);
  });

  it("blocks old-snapshot confirmation once replacement upload has started", async () => {
    const replacement: ImportSnapshot = {
      ...awaiting,
      snapshotId: "22222222-2222-4222-8222-222222222222",
      file: { ...awaiting.file, name: "corrected.csv" },
    };
    let resolveUpload!: (value: { ok: true; data: ImportSnapshot }) => void;
    const uploadResult = new Promise<{ ok: true; data: ImportSnapshot }>((resolve) => {
      resolveUpload = resolve;
    });
    const upload = vi.fn(() => uploadResult);
    const confirmMapping = vi.fn(async () => ({ ok: true as const, data: confirmedProfile }));
    const client: ImportSnapshotClient = {
      ...mappingClientDefaults(),
      upload,
      readCurrent: vi.fn(async () => ({ ok: true as const, data: ready })),
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
      selectTable: vi.fn(async (_input) => ({ ok: true as const, data: ready })),
      readMappingState: vi.fn(async () => ({
        ok: true as const,
        data: {
          importSnapshotId: ready.snapshotId,
          importSnapshotVersion: ready.version,
          sourceProductIdentityRecommendation: {
            sourceHeader: "Item Code",
            recommendation: "Recommended: Item Code",
            explanation: "Use this stable store identifier to recognize the same sellable product across exports. You can change it before AI review.",
            example: "Example from this export: 1001",
          },
          mappingProposal,
          mappingProfile: null,
        },
      })),
      confirmMapping,
    };
    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { name: /we think we understood your inventory file/i })).toBeTruthy();
    const confirm = screen.getByRole("button", { name: /confirm mapping/i });
    expect(confirm).toBeEnabled();

    const file = new File(
      ["Item Code,Commodity/Item,MRP,Quantity,Rate\n2001,Curd,35,8,33\n"],
      "corrected.csv",
      { type: "text/csv" },
    );
    fireEvent.change(screen.getByLabelText("Inventory file"), { target: { files: [file] } });

    await waitFor(() => expect(upload).toHaveBeenCalledTimes(1));
    expect(confirm).toBeDisabled();
    fireEvent.click(confirm);
    expect(confirmMapping).not.toHaveBeenCalled();

    resolveUpload({ ok: true, data: replacement });
    expect(await screen.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: /confirm mapping/i })).toBeNull();
    expect(confirmMapping).not.toHaveBeenCalled();
  });

  it("starts a fresh idempotency attempt when the exact same file replaces a confirmed table", async () => {
    const replacement: ImportSnapshot = {
      ...awaiting,
      snapshotId: "22222222-2222-4222-8222-222222222222",
    };
    const upload = vi.fn(async (_input: Parameters<ImportSnapshotClient["upload"]>[0]) => ({
      ok: true as const,
      data: upload.mock.calls.length === 1 ? awaiting : replacement,
    }));
    const client: ImportSnapshotClient = {
      ...mappingClientDefaults(),
      upload,
      readCurrent: vi.fn(async () => ({ ok: true as const, data: null })),
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
      selectTable: vi.fn(async (_input) => ({ ok: true as const, data: ready })),
    };
    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { name: "Upload your inventory" })).toBeTruthy();
    const file = new File(
      ["Item Code,Commodity/Item,MRP,Quantity,Rate\n1001,Milk,30,4,28\n1002,Bread,45,2,42\n"],
      "stock.csv",
      { type: "text/csv", lastModified: 1_725_000_000_000 },
    );
    fireEvent.change(screen.getByLabelText("Inventory file"), { target: { files: [file] } });
    expect(await screen.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Use this table" }));
    expect(await screen.findByRole("heading", { level: 1, name: "Inventory ready for mapping" })).toBeTruthy();
    await waitFor(() => expect(screen.getByLabelText("Inventory file")).toBeEnabled());
    fireEvent.change(screen.getByLabelText("Inventory file"), { target: { files: [file] } });

    expect(await screen.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();
    expect(upload).toHaveBeenCalledTimes(2);
    expect(upload.mock.calls[0]?.[0].file).toBe(file);
    expect(upload.mock.calls[1]?.[0].file).toBe(file);
    expect(upload.mock.calls[1]?.[0].idempotencyKey).not.toBe(upload.mock.calls[0]?.[0].idempotencyKey);
  });

  it("previews the currently selected header row from server-owned source evidence before confirmation", async () => {
    const rowTwoPreview = {
      sheetName: "CSV",
      headerRowNumber: 2,
      headers: ["Store SKU", "Item Name", "Price", "Stock"],
      detectedRowCount: 1,
    } as const;
    const readTablePreview = vi.fn(async (_input: Parameters<ImportSnapshotClient["readTablePreview"]>[0]) => ({
      ok: true as const,
      data: rowTwoPreview,
    }));
    const selectTable = vi.fn(async (_input: Parameters<ImportSnapshotClient["selectTable"]>[0]) => ({ ok: true as const, data: ready }));
    const client: ImportSnapshotClient = {
      ...mappingClientDefaults(),
      upload: vi.fn(async (_input) => ({ ok: true as const, data: awaiting })),
      readCurrent: vi.fn(async () => ({ ok: true as const, data: awaiting })),
      readTablePreview,
      selectTable,
    };
    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Header row"), { target: { value: "2" } });

    expect(await screen.findByText("Store SKU")).toBeTruthy();
    expect(screen.getByText("Item Name")).toBeTruthy();
    expect(screen.getByText("1 product detected")).toBeTruthy();
    expect(screen.queryByText("Item Code")).toBeNull();
    expect(readTablePreview).toHaveBeenCalledWith(expect.objectContaining({
      snapshotId: awaiting.snapshotId,
      expectedVersion: awaiting.version,
      sheetName: "CSV",
      headerRowNumber: 2,
    }));

    fireEvent.click(screen.getByRole("button", { name: "Use this table" }));
    await waitFor(() => expect(selectTable).toHaveBeenCalledWith(expect.objectContaining({ headerRowNumber: 2 })));
  });

  it("debounces rapid header changes and serializes full table previews", async () => {
    const firstPreview = {
      sheetName: "CSV",
      headerRowNumber: 4,
      headers: ["Row 4 SKU", "Row 4 Name"],
      detectedRowCount: 1,
    } as const;
    let resolveFirstPreview!: (value: { ok: true; data: typeof firstPreview }) => void;
    const firstPreviewResult = new Promise<{ ok: true; data: typeof firstPreview }>((resolve) => {
      resolveFirstPreview = resolve;
    });
    const readTablePreview = vi.fn((input: Parameters<ImportSnapshotClient["readTablePreview"]>[0]) => {
      if (readTablePreview.mock.calls.length === 1) return firstPreviewResult;
      return Promise.resolve({
        ok: true as const,
        data: {
          sheetName: "CSV",
          headerRowNumber: input.headerRowNumber,
          headers: [`Row ${input.headerRowNumber} SKU`, `Row ${input.headerRowNumber} Name`],
          detectedRowCount: 1,
        },
      });
    });
    const client: ImportSnapshotClient = {
      ...mappingClientDefaults(),
      upload: vi.fn(async (_input) => ({ ok: true as const, data: awaiting })),
      readCurrent: vi.fn(async () => ({ ok: true as const, data: awaiting })),
      readTablePreview,
      selectTable: vi.fn(async (_input) => ({ ok: true as const, data: ready })),
    };
    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { name: "Detected inventory table" })).toBeTruthy();
    vi.useFakeTimers();
    const headerRow = screen.getByLabelText("Header row");

    fireEvent.change(headerRow, { target: { value: "2" } });
    fireEvent.change(headerRow, { target: { value: "3" } });
    fireEvent.change(headerRow, { target: { value: "4" } });
    expect(readTablePreview).not.toHaveBeenCalled();

    await vi.advanceTimersByTimeAsync(250);
    expect(readTablePreview).toHaveBeenCalledTimes(1);
    expect(readTablePreview.mock.calls[0]?.[0]).toEqual(expect.objectContaining({ headerRowNumber: 4 }));

    fireEvent.change(headerRow, { target: { value: "5" } });
    fireEvent.change(headerRow, { target: { value: "6" } });
    await vi.advanceTimersByTimeAsync(250);
    expect(readTablePreview).toHaveBeenCalledTimes(1);

    resolveFirstPreview({ ok: true, data: firstPreview });
    await vi.advanceTimersByTimeAsync(0);
    expect(readTablePreview).toHaveBeenCalledTimes(2);
    expect(readTablePreview.mock.calls[1]?.[0]).toEqual(expect.objectContaining({ headerRowNumber: 6 }));
  });

  it("reviews, confirms, and materializes Source SKUs only through the durable snapshot flow", async () => {
    const proposeMapping = vi.fn(async () => ({ ok: true as const, data: { kind: "proposal" as const, proposal: mappingProposal } }));
    const confirmMapping = vi.fn(async () => ({ ok: true as const, data: confirmedProfile }));
    const materializeSourceSkus = vi.fn(async () => ({ ok: true as const, data: sourceSkuPreview }));
    const client: ImportSnapshotClient = {
      ...mappingClientDefaults(),
      upload: vi.fn(async (_input) => ({ ok: true as const, data: awaiting })),
      readCurrent: vi.fn(async () => ({ ok: true as const, data: ready })),
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
      selectTable: vi.fn(async (_input) => ({ ok: true as const, data: ready })),
      proposeMapping,
      confirmMapping,
      materializeSourceSkus,
    };

    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { name: /review the sample-data disclosure/i })).toBeTruthy();
    expect(await screen.findByText("Recommended: Item Code")).toBeTruthy();
    expect(screen.getByText("Example from this export: 1001")).toBeTruthy();
    expect(screen.getByRole("combobox", { name: "Source Product Identity" })).toHaveTextContent(/Item Code/);
    const review = await screen.findByRole("button", { name: /review mapping with ai/i });
    expect(review).toBeDisabled();
    fireEvent.click(screen.getByRole("checkbox", { name: /i understand what sample data will be sent/i }));
    expect(review).toBeEnabled();
    fireEvent.click(review);

    expect(await screen.findByRole("heading", { name: /we think we understood your inventory file/i })).toBeTruthy();
    expect(screen.getAllByText(/matched 5 of 5 columns/i).length).toBeGreaterThan(0);
    expect(proposeMapping).toHaveBeenCalledWith(expect.objectContaining({
      snapshot: ready,
      sourceProductIdentity: "Item Code",
      aiSampleDisclosureAcknowledged: true,
    }));

    const confirm = screen.getByRole("button", { name: /confirm mapping/i });
    expect(confirm).toBeEnabled();
    fireEvent.click(confirm);

    expect(await screen.findByRole("heading", { name: /preview validated source skus/i })).toBeTruthy();
    expect(screen.getByText(/1 ready/i)).toBeTruthy();
    expect(screen.getByText(/1 needs attention/i)).toBeTruthy();
    expect(screen.getByText(/Source row has fewer columns/i)).toBeTruthy();
    expect(screen.getByText(/AI does not create or change item identity, price, MRP, or stock/i)).toBeTruthy();
    expect(confirmMapping).toHaveBeenCalledTimes(1);
    await waitFor(() => expect(materializeSourceSkus).toHaveBeenCalledWith(expect.objectContaining({
      snapshot: ready,
      mappingProfileId: "profile-95",
      pageSize: 100,
    })));
  });

  it("resumes a confirmed Mapping Profile and deterministic Source SKUs after re-entry", async () => {
    const readMappingState = vi.fn(async () => ({
      ok: true as const,
      data: {
        importSnapshotId: ready.snapshotId,
        importSnapshotVersion: ready.version,
        sourceProductIdentityRecommendation: {
          sourceHeader: "Item Code",
          recommendation: "Recommended: Item Code",
          explanation: "Use this stable store identifier to recognize the same sellable product across exports. You can change it before AI review.",
          example: "Example from this export: 1001",
        },
        mappingProposal,
        mappingProfile: confirmedProfile,
      },
    }));
    const materializeSourceSkus = vi.fn(async () => ({ ok: true as const, data: sourceSkuPreview }));
    const proposeMapping = vi.fn(async () => { throw new Error("provider review must not repeat"); });
    const client: ImportSnapshotClient = {
      ...mappingClientDefaults(),
      upload: vi.fn(async (_input) => ({ ok: true as const, data: awaiting })),
      readCurrent: vi.fn(async () => ({ ok: true as const, data: ready })),
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
      selectTable: vi.fn(async (_input) => ({ ok: true as const, data: ready })),
      readMappingState,
      proposeMapping,
      materializeSourceSkus,
    };

    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { name: /this export format is confirmed/i })).toBeTruthy();
    expect(screen.getByRole("heading", { name: /preview validated source skus/i })).toBeTruthy();
    expect(readMappingState).toHaveBeenCalledWith(expect.objectContaining({ snapshot: ready }));
    expect(materializeSourceSkus).toHaveBeenCalledTimes(1);
    expect(proposeMapping).not.toHaveBeenCalled();
    expect(screen.queryByRole("checkbox", { name: /sample data/i })).toBeNull();
  });

  it("requires an explicit sheet choice when server detection is ambiguous", async () => {
    const ambiguous: ImportSnapshot = {
      ...awaiting,
      detection: {
        suggestedSheetName: null,
        ambiguous: true,
        tables: [
          awaiting.detection.tables[0]!,
          {
            sheetName: "Archive",
            suggestedHeaderRowNumber: 2,
            headers: ["Code", "Name"],
            detectedRowCount: 9,
          },
        ],
      },
    };
    const client: ImportSnapshotClient = {
      ...mappingClientDefaults(),
      upload: vi.fn(async (_input) => ({ ok: true as const, data: ambiguous })),
      readCurrent: vi.fn(async () => ({ ok: true as const, data: ambiguous })),
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
      selectTable: vi.fn(async (_input) => ({ ok: true as const, data: ready })),
    };
    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    const confirm = await screen.findByRole("button", { name: "Use this table" });
    expect(confirm).toBeDisabled();
    expect(screen.getByRole("combobox", { name: "Product sheet" })).toHaveTextContent("Choose a product sheet");
    expect(screen.getByText("Choose which sheet contains products.")).toBeTruthy();
  });

  it("restores 6,000+ server-owned preparation counts and resumes only active nonfailed work", async () => {
    const readMappingState = vi.fn(async () => ({
      ok: true as const,
      data: {
        importSnapshotId: ready.snapshotId,
        importSnapshotVersion: ready.version,
        sourceProductIdentityRecommendation: {
          sourceHeader: "Item Code",
          recommendation: "Recommended: Item Code",
          explanation: "Stable store identity.",
          example: "Example from this export: 1001",
        },
        mappingProposal,
        mappingProfile: confirmedProfile,
      },
    }));
    const materializeSourceSkus = vi.fn(async () => ({
      ok: true as const,
      data: {
        ...sourceSkuPreview,
        reconciliation: {
          detected: 6_144,
          parseValid: 6_144,
          parserError: 0,
          materialized: 6_144,
          ready: 6_144,
          errors: 0,
        },
      },
    }));
    const progress = {
      stage: "preparing_products" as const,
      totalProducts: 6_144,
      completedProducts: 5_800,
      failedProducts: 0,
      totalBatches: 62,
      completedBatches: 58,
      failedBatches: 0,
      retriedBatches: 0,
      remainingBatches: 4,
    };
    const readPreparation = vi.fn(async () => ({
      ok: true as const,
      data: {
        state: "processing" as const,
        mappingProfileId: confirmedProfile.mappingProfileId,
        importSnapshotId: ready.snapshotId,
        importSnapshotVersion: ready.version,
        progress,
      },
    }));
    const prepareCatalog = vi.fn(() => new Promise<never>(() => {}));
    const client: ImportSnapshotClient = {
      ...mappingClientDefaults(),
      upload: vi.fn(async () => ({ ok: true as const, data: awaiting })),
      readCurrent: vi.fn(async () => ({ ok: true as const, data: ready })),
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
      selectTable: vi.fn(async () => ({ ok: true as const, data: ready })),
      readMappingState,
      materializeSourceSkus,
      readPreparation,
      prepareCatalog,
    };

    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { level: 1, name: /preparing your catalog/i })).toBeTruthy();
    const preparationProgress = screen.getByLabelText("Catalog preparation progress");
    expect(preparationProgress).toHaveTextContent(/5,800\s*of\s*6,144\s*products prepared and saved/i);
    expect(preparationProgress).toHaveTextContent(/58\s*of\s*62\s*preparation groups saved/i);
    expect(screen.getByText(/you can leave or close this page/i)).toBeTruthy();
    expect(readPreparation).toHaveBeenCalledTimes(1);
    await waitFor(() => expect(prepareCatalog).toHaveBeenCalledTimes(1));
    expect(screen.getByLabelText("Inventory file")).toBeDisabled();
    expect(screen.queryByRole("heading", { name: /review products/i })).toBeNull();
    expect(screen.queryByRole("button", { name: /continue with .* ready/i })).toBeNull();
  });

  it("keeps failed durable preparation idle until the operator explicitly retries it", async () => {
    const readMappingState = vi.fn(async () => ({
      ok: true as const,
      data: {
        importSnapshotId: ready.snapshotId,
        importSnapshotVersion: ready.version,
        sourceProductIdentityRecommendation: {
          sourceHeader: "Item Code",
          recommendation: "Recommended: Item Code",
          explanation: "Stable store identity.",
          example: "Example from this export: 1001",
        },
        mappingProposal,
        mappingProfile: confirmedProfile,
      },
    }));
    const materializeSourceSkus = vi.fn(async () => ({ ok: true as const, data: sourceSkuPreview }));
    const failedProgress = {
      stage: "preparing_products" as const,
      totalProducts: 6_000,
      completedProducts: 5_900,
      failedProducts: 100,
      totalBatches: 60,
      completedBatches: 59,
      failedBatches: 1,
      retriedBatches: 0,
      remainingBatches: 1,
    };
    const completeProgress = {
      ...failedProgress,
      stage: "ready_for_review" as const,
      completedProducts: 6_000,
      failedProducts: 0,
      completedBatches: 60,
      failedBatches: 0,
      retriedBatches: 1,
      remainingBatches: 0,
    };
    const readPreparation = vi.fn(async () => ({
      ok: true as const,
      data: {
        state: "retry_required" as const,
        mappingProfileId: confirmedProfile.mappingProfileId,
        importSnapshotId: ready.snapshotId,
        importSnapshotVersion: ready.version,
        progress: failedProgress,
        problem: {
          code: "catalog.enrichment_retry_required",
          title: "Some catalog preparation work needs another try.",
          retryable: true,
        },
      },
    }));
    const prepareCatalog = vi.fn(async () => ({
      ok: true as const,
      data: {
        state: "complete" as const,
        mappingProfileId: confirmedProfile.mappingProfileId,
        importSnapshotId: ready.snapshotId,
        importSnapshotVersion: ready.version,
        progress: completeProgress,
      },
    }));
    const client: ImportSnapshotClient = {
      ...mappingClientDefaults(),
      upload: vi.fn(async () => ({ ok: true as const, data: awaiting })),
      readCurrent: vi.fn(async () => ({ ok: true as const, data: ready })),
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
      selectTable: vi.fn(async () => ({ ok: true as const, data: ready })),
      readMappingState,
      materializeSourceSkus,
      readPreparation,
      prepareCatalog,
    };

    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    const retry = await screen.findByRole("button", { name: /try preparation again/i });
    expect(prepareCatalog).not.toHaveBeenCalled();
    expect(screen.getByLabelText("Catalog preparation progress")).toHaveTextContent(/100\s*products?\s*need another try/i);
    fireEvent.click(retry);

    expect(await screen.findByText(/catalog preparation is complete and saved for the next catalog step/i)).toBeTruthy();
    expect(screen.getByLabelText("Catalog preparation progress")).toHaveTextContent(/1\s*preparation group\s*retried from saved progress/i);
    expect(prepareCatalog).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole("heading", { name: /review products/i })).toBeNull();
  });

  it("restores completed preparation into the summary-first catalog review", async () => {
    const client: ImportSnapshotClient = {
      ...mappingClientDefaults(),
      upload: vi.fn(async () => ({ ok: true as const, data: awaiting })),
      readCurrent: vi.fn(async () => ({ ok: true as const, data: ready })),
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
      selectTable: vi.fn(async () => ({ ok: true as const, data: ready })),
      readMappingState: vi.fn(async () => ({
        ok: true as const,
        data: {
          importSnapshotId: ready.snapshotId,
          importSnapshotVersion: ready.version,
          sourceProductIdentityRecommendation: {
            sourceHeader: "Item Code",
            recommendation: "Recommended: Item Code",
            explanation: "Stable store identity.",
            example: "Example from this export: 1001",
          },
          mappingProposal,
          mappingProfile: confirmedProfile,
        },
      })),
      materializeSourceSkus: vi.fn(async () => ({ ok: true as const, data: sourceSkuPreview })),
      readPreparation: vi.fn(async () => ({
        ok: true as const,
        data: {
          state: "complete" as const,
          mappingProfileId: confirmedProfile.mappingProfileId,
          importSnapshotId: ready.snapshotId,
          importSnapshotVersion: ready.version,
          progress: completedCatalogProposal.progress!,
          proposal: completedCatalogProposal,
        },
      })),
    };

    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    expect(await screen.findByRole("heading", { level: 2, name: "Review products" })).toBeTruthy();
    expect(screen.getByLabelText("Catalog product outcomes")).toHaveTextContent(/Ready\s*1 product/i);
    expect(screen.getByLabelText("Catalog product outcomes")).toHaveTextContent(/Needs attention\s*0 products/i);
    expect(screen.getByLabelText("Catalog product outcomes")).toHaveTextContent(/Excluded\s*1 row/i);
    expect(screen.getAllByText(/source row has fewer columns than the confirmed inventory table/i).length).toBeGreaterThan(0);
    expect(screen.getByRole("button", { name: "Continue with 1 Ready product" })).toBeEnabled();
  });

  it("bulk-accepts Ready products, previews the real customer projection, and publishes the Ready subset", async () => {
    const acceptCatalogReady = vi.fn(async () => ({ ok: true as const, data: acceptedCatalogReview }));
    const previewCatalogPublication = vi.fn(async () => ({ ok: true as const, data: customerCatalogPreview }));
    const publishCatalogPublication = vi.fn(async () => ({
      ok: true as const,
      data: { importId: customerCatalogPreview.importId },
    }));
    const client = {
      ...mappingClientDefaults(),
      upload: vi.fn(async () => ({ ok: true as const, data: awaiting })),
      readCurrent: vi.fn(async () => ({ ok: true as const, data: ready })),
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
      selectTable: vi.fn(async () => ({ ok: true as const, data: ready })),
      readMappingState: vi.fn(async () => ({
        ok: true as const,
        data: {
          importSnapshotId: ready.snapshotId,
          importSnapshotVersion: ready.version,
          sourceProductIdentityRecommendation: {
            sourceHeader: "Item Code",
            recommendation: "Recommended: Item Code",
            explanation: "Stable store identity.",
            example: "Example from this export: 1001",
          },
          mappingProposal,
          mappingProfile: confirmedProfile,
        },
      })),
      materializeSourceSkus: vi.fn(async () => ({ ok: true as const, data: sourceSkuPreview })),
      readPreparation: vi.fn(async () => ({
        ok: true as const,
        data: {
          state: "complete" as const,
          mappingProfileId: confirmedProfile.mappingProfileId,
          importSnapshotId: ready.snapshotId,
          importSnapshotVersion: ready.version,
          progress: completedCatalogProposal.progress!,
          proposal: completedCatalogProposal,
        },
      })),
      acceptCatalogReady,
      reviewCatalogAttention: vi.fn(async () => ({ ok: true as const, data: completedCatalogProposal })),
      previewCatalogPublication,
      publishCatalogPublication,
    } as unknown as ImportSnapshotClient;

    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    const continueReady = await screen.findByRole("button", { name: "Continue with 1 Ready product" });
    expect(continueReady).toBeEnabled();
    fireEvent.click(continueReady);
    await waitFor(() => expect(acceptCatalogReady).toHaveBeenCalledWith(expect.objectContaining({
      snapshot: ready,
      proposalId: completedCatalogProposal.proposalId,
    })));

    expect(await screen.findByRole("heading", { name: "Preview your customer store" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Preview customer catalog" }));
    await waitFor(() => expect(previewCatalogPublication).toHaveBeenCalledWith(expect.objectContaining({
      snapshot: ready,
      mappingProfileId: confirmedProfile.mappingProfileId,
      enrichmentReviewId: acceptedCatalogReview.enrichmentReviewId,
    })));

    await waitFor(() => expect(screen.getAllByText("Milk").length).toBeGreaterThan(0));
    expect(screen.getByText("₹28")).toBeTruthy();
    expect(screen.getByText("In stock")).toBeTruthy();
    expect(screen.getByLabelText("Catalog review summary")).toHaveTextContent(/Ready\s*1/i);
    expect(screen.getByLabelText("Catalog review summary")).toHaveTextContent(/Excluded\s*1/i);

    fireEvent.click(screen.getByRole("button", { name: "Publish 1 product" }));
    await waitFor(() => expect(publishCatalogPublication).toHaveBeenCalledWith(expect.objectContaining({
      snapshot: ready,
      preview: customerCatalogPreview,
      enrichmentReviewId: acceptedCatalogReview.enrichmentReviewId,
    })));
    expect(await screen.findByText("1 product is live")).toBeTruthy();
  });

  it("restores a successfully published catalog after reload without republishing", async () => {
    const previewCatalogPublication = vi.fn(async () => ({ ok: true as const, data: customerCatalogPreview }));
    const publishCatalogPublication = vi.fn(async () => {
      throw new Error("reload must not publish again");
    });
    const client: ImportSnapshotClient = {
      ...mappingClientDefaults(),
      upload: vi.fn(async () => ({ ok: true as const, data: awaiting })),
      readCurrent: vi.fn(async () => ({ ok: true as const, data: ready })),
      readTablePreview: vi.fn(async () => ({ ok: true as const, data: suggestedPreview })),
      selectTable: vi.fn(async () => ({ ok: true as const, data: ready })),
      readMappingState: vi.fn(async () => ({
        ok: true as const,
        data: {
          importSnapshotId: ready.snapshotId,
          importSnapshotVersion: ready.version,
          sourceProductIdentityRecommendation: {
            sourceHeader: "Item Code",
            recommendation: "Recommended: Item Code",
            explanation: "Stable store identity.",
            example: "Example from this export: 1001",
          },
          mappingProposal,
          mappingProfile: confirmedProfile,
        },
      })),
      materializeSourceSkus: vi.fn(async () => ({ ok: true as const, data: sourceSkuPreview })),
      readPreparation: vi.fn(async () => ({
        ok: true as const,
        data: {
          state: "complete" as const,
          mappingProfileId: confirmedProfile.mappingProfileId,
          importSnapshotId: ready.snapshotId,
          importSnapshotVersion: ready.version,
          progress: completedCatalogProposal.progress!,
          proposal: completedCatalogProposal,
          accepted: acceptedCatalogReview,
          currentPublication: { importId: customerCatalogPreview.importId },
        },
      })),
      previewCatalogPublication,
      publishCatalogPublication,
    };

    render(<ImportSnapshotRoute runtimeInput={{ apiOrigin: "https://api.example.test" }} client={client} />);

    await waitFor(() => expect(previewCatalogPublication).toHaveBeenCalledWith(expect.objectContaining({
      snapshot: ready,
      mappingProfileId: confirmedProfile.mappingProfileId,
      enrichmentReviewId: acceptedCatalogReview.enrichmentReviewId,
    })));
    expect(await screen.findByText("1 product is live")).toBeTruthy();
    expect(screen.getByRole("heading", { level: 1, name: "Your catalog is live" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Publish 1 product" })).toBeNull();
    expect(publishCatalogPublication).not.toHaveBeenCalled();
  });

});
