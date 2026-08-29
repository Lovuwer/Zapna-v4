import React from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import "@testing-library/jest-dom/vitest";
import { CatalogEnrichmentPanel } from "./catalog-enrichment-panel";
import type { CatalogEnrichmentProposal } from "./catalog-enrichment";

afterEach(cleanup);

const proposal: CatalogEnrichmentProposal = {
  proposalId: "proposal-1",
  mappingProfileId: "profile-1",
  parseRunId: "parse-1",
  parseRunVersion: 7,
  names: {
    summary: { ready: 2, attention: 1 },
    examples: [
      { sourceProductIdentity: "1001", sourceName: "COCACOLA PET 750ML", displayName: "Coca-Cola 750 ml", confidence: 0.99, status: "ready" },
      { sourceProductIdentity: "1003", sourceName: "LOCAL MIX", displayName: "Local Mix Organic", confidence: 0.99, status: "attention", reason: "The proposed customer name adds or changes source meaning and needs review." },
    ],
    attention: [
      { sourceProductIdentity: "1003", sourceName: "LOCAL MIX", displayName: "Local Mix Organic", confidence: 0.99, status: "attention", reason: "The proposed customer name adds or changes source meaning and needs review." },
    ],
  },
  categories: {
    summary: { ready: 2, attention: 1 },
    sourceCategoryMappings: [
      { sourceCategory: "COOLDRINK", categoryId: "cold-drinks-juices", confidence: 0.99, status: "ready" },
      { sourceCategory: "LOCAL MIX", categoryId: null, confidence: 0.55, status: "attention", reason: "No existing Phase 1 taxonomy category was safe to choose." },
    ],
    individualMappings: [
      { sourceProductIdentity: "1004", sourceName: "MYSORE PAK 200GM", categoryId: "sweet-corner", confidence: 0.95, status: "ready" },
    ],
    attention: [
      { sourceCategory: "LOCAL MIX", categoryId: null, confidence: 0.55, status: "attention", reason: "No existing Phase 1 taxonomy category was safe to choose." },
    ],
  },
};

describe("catalog enrichment review", () => {
  it("shows before/after examples, ready and attention counts, and bulk acceptance", () => {
    const onAcceptReady = vi.fn();
    render(<CatalogEnrichmentPanel enabled state={{ proposal }} onReview={() => {}} onAcceptReady={onAcceptReady} />);

    expect(screen.getByRole("heading", { name: /review names and categories/i })).toBeTruthy();
    expect(screen.getByText("COCACOLA PET 750ML")).toBeTruthy();
    expect(screen.getByText("Coca-Cola 750 ml")).toBeTruthy();
    expect(screen.getAllByText(/2 ready/i).length).toBeGreaterThan(0);
    expect(screen.getAllByText(/1 attention/i).length).toBeGreaterThan(0);
    expect(screen.getByText("COOLDRINK")).toBeTruthy();
    expect(screen.getByText("cold-drinks-juices")).toBeTruthy();
    expect(screen.getByText("Uncategorized")).toBeTruthy();
    expect(screen.getByText(/adds or changes source meaning/i)).toBeTruthy();
    expect(screen.getByText(/uncertain names and categories stay out of bulk acceptance/i)).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: /accept 2 ready names/i }));
    expect(onAcceptReady).toHaveBeenCalledTimes(1);
  });

  it("keeps ordinary name acceptance available even when every category needs attention", () => {
    const onAcceptReady = vi.fn();
    const namesReadyCategoriesUncertain: CatalogEnrichmentProposal = {
      ...proposal,
      categories: {
        ...proposal.categories,
        summary: { ready: 0, attention: 1 },
        sourceCategoryMappings: [
          { sourceCategory: "LOCAL MIX", categoryId: null, confidence: 0.55, status: "attention", reason: "No existing Phase 1 taxonomy category was safe to choose." },
        ],
        individualMappings: [],
      },
    };
    render(<CatalogEnrichmentPanel enabled state={{ proposal: namesReadyCategoriesUncertain }} onReview={() => {}} onAcceptReady={onAcceptReady} />);

    const accept = screen.getByRole("button", { name: /accept 2 ready names/i });
    expect(accept).toBeEnabled();
    fireEvent.click(accept);
    expect(onAcceptReady).toHaveBeenCalledTimes(1);
  });

  it("explains that commerce truth is excluded before review", () => {
    const onReview = vi.fn();
    render(<CatalogEnrichmentPanel enabled state={{}} onReview={onReview} onAcceptReady={() => {}} />);

    expect(screen.getByText(/item code, gtin, price, mrp, stock/i)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: /review names and categories/i }));
    expect(onReview).toHaveBeenCalledTimes(1);
  });
});
