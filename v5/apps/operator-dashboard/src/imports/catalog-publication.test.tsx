import React from "react";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { CatalogPublicationPanel } from "./catalog-publication-panel";
import type { CatalogPublicationPreview } from "./catalog-publication";

const preview: CatalogPublicationPreview = {
  importId: "a".repeat(64),
  previewToken: "b".repeat(64),
  mappingProfileId: "profile-1",
  parseRunId: "parse-1",
  parseRunVersion: 7,
  summary: {
    createdListings: 1,
    priceMrpChanges: 2,
    stockChanges: 1,
    newlyUnavailable: 0,
    enrichmentExceptions: 0,
    validationFailures: 0,
    quarantinedConflicts: 0,
    anomalies: 1,
  },
  customerPreview: {
    readyListingCount: 1,
    products: [{
      id: "product-1",
      name: "Coca-Cola Original",
      images: [],
      categoryId: "snacks-drinks",
      subcategoryId: "cold-drinks-juices",
      etaMins: 0,
      soldOut: false,
      variants: [
        { id: "listing-1", label: "750 ml", price: 4200, mrp: 4500, displayPrice: "₹42", displayOriginalPrice: "₹45", displayDiscount: "7% OFF", unitLabel: "750 ml", inStock: true },
        { id: "listing-2", label: "2 L", price: 7600, mrp: 8000, displayPrice: "₹76", displayOriginalPrice: "₹80", displayDiscount: "5% OFF", unitLabel: "2 L", inStock: false },
      ],
    }],
  },
  rows: [{
    sourceRowNumber: 2,
    sourceProductIdentity: "100482",
    kind: "listing_change",
    before: { sellingPricePaise: 4000, mrpPaise: 4500, stockQuantity: 8, onlineStockQuantity: 8, available: true },
    after: { sellingPricePaise: 400, mrpPaise: 4500, stockQuantity: 8, onlineStockQuantity: 8, available: true },
    changes: ["price_mrp"],
    anomalies: [{ code: "catalog_import.extreme_price_change", message: "Large price change compared with the current listing." }],
  }],
};

afterEach(cleanup);

describe("catalog publication review", () => {
  it("renders the real customer projection first, publishes with a consequence label, and confirms the live result", () => {
    const onPreview = vi.fn();
    const onApply = vi.fn();
    const onRollback = vi.fn();
    const { rerender } = render(<CatalogPublicationPanel enabled state={{ preview }} onPreview={onPreview} onApply={onApply} onRollback={onRollback} />);

    expect(screen.getByText("Preview your customer store")).toBeTruthy();
    expect(screen.getByText("Coca-Cola Original")).toBeTruthy();
    expect(screen.getByText("₹42")).toBeTruthy();
    expect(screen.getByText("In stock")).toBeTruthy();
    expect(screen.getByText("2 L")).toBeTruthy();
    expect(screen.getByText("₹76")).toBeTruthy();
    expect(screen.getByText("Out of stock")).toBeTruthy();
    expect(screen.getByText("Snacks Drinks")).toBeTruthy();
    expect(screen.getAllByText("Cold Drinks Juices").length).toBeGreaterThan(0);
    expect(screen.getByText("Check these unusual changes")).toBeTruthy();
    expect(screen.getByText(/Large price change/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: /approve row/i })).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Publish 1 product" }));
    expect(onApply).toHaveBeenCalledTimes(1);

    rerender(<CatalogPublicationPanel enabled state={{ preview, applied: { importId: preview.importId } }} onPreview={onPreview} onApply={onApply} onRollback={onRollback} />);
    expect(screen.getByText("1 product is live")).toBeTruthy();
    expect(screen.getByText(/customers now see the reviewed catalog/i)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Undo this import" }));
    expect(onRollback).toHaveBeenCalledTimes(1);

    rerender(<CatalogPublicationPanel enabled state={{ preview, applied: { importId: preview.importId }, rollback: { importId: preview.importId, state: "rolled_back" } }} onPreview={onPreview} onApply={onApply} onRollback={onRollback} />);
    expect(screen.getByText("Import undone")).toBeTruthy();
    expect(screen.getByText(/record that this import happened is retained/i)).toBeTruthy();
  });

  it("uses phone chrome for the mobile customer preview", () => {
    const { container } = render(<CatalogPublicationPanel enabled state={{ preview }} onPreview={() => {}} onApply={() => {}} onRollback={() => {}} />);
    fireEvent.click(screen.getByRole("button", { name: "Mobile" }));
    expect(container.querySelector(".customer-preview-phone-bar")).not.toBeNull();
    expect(container.querySelector(".customer-preview-browser-bar")).toBeNull();
    expect(screen.getByRole("region", { name: "Mobile customer catalog preview" })).toBeTruthy();
  });

  it("keeps an ordinary batch simple when there are no anomalies", () => {
    const ordinary = {
      ...preview,
      summary: { ...preview.summary, anomalies: 0 },
      rows: [{
        ...preview.rows[0]!,
        after: { ...preview.rows[0]!.after!, sellingPricePaise: 3900, stockQuantity: 7, onlineStockQuantity: 7 },
        changes: ["price_mrp", "stock"] as const,
        anomalies: [],
      }],
    };
    render(<CatalogPublicationPanel enabled state={{ preview: ordinary }} onPreview={() => {}} onApply={() => {}} onRollback={() => {}} />);
    expect(screen.getByText("No unusual commercial changes were detected.")).toBeTruthy();
    expect(screen.getByText(/price ₹40 → ₹39/)).toBeTruthy();
    expect(screen.getByText(/stock 8 → 7/)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Publish 1 product" })).toBeTruthy();
  });

  it("summarizes mass disappearance once instead of rendering every missing row", () => {
    const missingRows = Array.from({ length: 25 }, (_, index) => ({
      sourceRowNumber: null,
      sourceProductIdentity: `MISSING-${index + 1}`,
      kind: "newly_unavailable" as const,
      before: { sellingPricePaise: 4000, mrpPaise: 4500, stockQuantity: 8, onlineStockQuantity: 8, available: true },
      after: { sellingPricePaise: 4000, mrpPaise: 4500, stockQuantity: 8, onlineStockQuantity: 0, available: false },
      changes: ["availability"] as const,
      anomalies: [{ code: "catalog_import.mass_disappearance", message: "Most current listings would become unavailable." }],
    }));
    render(<CatalogPublicationPanel enabled state={{ preview: {
      ...preview,
      summary: { ...preview.summary, newlyUnavailable: 25, anomalies: 1 },
      rows: missingRows,
      disappearance: {
        count: 25,
        suspiciousMassDisappearance: true,
        confirmationToken: "c".repeat(64),
        massDisappearanceConfirmationToken: "d".repeat(64),
      },
    } }} onPreview={() => {}} onApply={() => {}} onRollback={() => {}} />);
    expect(screen.getByRole("alert").textContent).toContain("25 current listings");
    expect(screen.getByRole("alert").textContent).toContain("Product MISSING-1");
    expect(screen.queryByText(/Product MISSING-25/)).toBeNull();
    expect(screen.queryByText("Check these unusual changes")).toBeNull();
  });

  it("bounds unusual-change details for very large anomalous batches", () => {
    const anomalyRows = Array.from({ length: 25 }, (_, index) => ({
      ...preview.rows[0]!,
      sourceRowNumber: index + 2,
      sourceProductIdentity: `ANOMALY-${index + 1}`,
      anomalies: [{
        code: "catalog_import.extreme_price_change" as const,
        message: `Anomaly ${index + 1}`,
      }],
    }));
    render(<CatalogPublicationPanel enabled state={{ preview: {
      ...preview,
      summary: { ...preview.summary, anomalies: 25 },
      rows: anomalyRows,
    } }} onPreview={() => {}} onApply={() => {}} onRollback={() => {}} />);
    expect(screen.getAllByText("Product ANOMALY-20").length).toBeGreaterThan(0);
    expect(screen.queryByText("Product ANOMALY-21")).toBeNull();
    expect(screen.getByText("Showing 20 of 25 unusual changes.")).toBeTruthy();
  });
});
