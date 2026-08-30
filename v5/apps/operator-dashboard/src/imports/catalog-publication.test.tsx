import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { CatalogPublicationPanel } from "./catalog-publication-panel";
import type { CatalogPublicationPreview } from "./catalog-publication";

const preview: CatalogPublicationPreview = {
  importId: "a".repeat(64),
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

describe("catalog publication review", () => {
  it("shows the batch diff, calls out only unusual changes, applies once, and offers a dedicated undo", () => {
    const onPreview = vi.fn();
    const onApply = vi.fn();
    const onRollback = vi.fn();
    const { rerender } = render(<CatalogPublicationPanel enabled state={{ preview }} onPreview={onPreview} onApply={onApply} onRollback={onRollback} />);

    expect(screen.getByText("Changes in this import")).toBeTruthy();
    expect(screen.getByText("1 new listing")).toBeTruthy();
    expect(screen.getByText("2 price / MRP changes")).toBeTruthy();
    expect(screen.getByText("1 stock change")).toBeTruthy();
    expect(screen.getByText("Check these unusual changes")).toBeTruthy();
    expect(screen.getByText(/Large price change/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: /approve row/i })).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Apply import" }));
    expect(onApply).toHaveBeenCalledTimes(1);

    rerender(<CatalogPublicationPanel enabled state={{ preview, applied: { importId: preview.importId } }} onPreview={onPreview} onApply={onApply} onRollback={onRollback} />);
    expect(screen.getByText("Import applied")).toBeTruthy();
    expect(screen.getByText(/restores only the store listing price, stock and availability/i)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Undo this import" }));
    expect(onRollback).toHaveBeenCalledTimes(1);

    rerender(<CatalogPublicationPanel enabled state={{ preview, applied: { importId: preview.importId }, rollback: { importId: preview.importId, state: "rolled_back" } }} onPreview={onPreview} onApply={onApply} onRollback={onRollback} />);
    expect(screen.getByText("Import undone")).toBeTruthy();
    expect(screen.getByText(/record that this import happened is retained/i)).toBeTruthy();
  });

  it("keeps an ordinary batch simple when there are no anomalies", () => {
    render(<CatalogPublicationPanel enabled state={{ preview: { ...preview, summary: { ...preview.summary, anomalies: 0 }, rows: [] } }} onPreview={() => {}} onApply={() => {}} onRollback={() => {}} />);
    expect(screen.getByText("No unusual commercial changes were detected.")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Apply import" })).toBeTruthy();
  });
});
