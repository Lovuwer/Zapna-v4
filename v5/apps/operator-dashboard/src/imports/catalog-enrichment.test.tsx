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
  taxonomy: [
    { categoryId: "chips-namkeens", displayName: "Chips and Namkeens", parentCategoryId: "snacks-drinks" },
    { categoryId: "sweet-corner", displayName: "Sweet Corner", parentCategoryId: "snacks-drinks" },
  ],
  products: {
    summary: { ready: 2, attention: 2, excluded: 1 },
    readyExamples: [
      { sourceProductIdentity: "1001", sourceName: "COCACOLA PET 750ML", displayName: "Coca-Cola 750 ml", categoryId: "cold-drinks-juices", familyName: "Coca-Cola Original", variantLabel: "750 ml" },
      { sourceProductIdentity: "1004", sourceName: "MYSORE PAK 200GM", displayName: "Mysore Pak 200 gm", categoryId: "sweet-corner", familyName: "Mysore Pak", variantLabel: "200 gm" },
    ],
    excludedExamples: [
      { sourceRowNumber: 8, sourceProductIdentity: null, sourceName: "BROKEN ROW", issueCodes: ["catalog_import.missing_required_field"] },
    ],
  },
  names: {
    summary: { ready: 2, attention: 1 },
    examples: [
      { sourceProductIdentity: "1001", sourceName: "COCACOLA PET 750ML", displayName: "Coca-Cola 750 ml", confidence: 0.99, status: "ready", canAcceptProposal: true },
      { sourceProductIdentity: "1003", sourceName: "LOCAL MIX", displayName: "Local Mix Organic", confidence: 0.99, status: "attention", canAcceptProposal: false, reason: "The proposed customer name adds or changes source meaning and needs review." },
    ],
    attention: [
      { sourceProductIdentity: "1003", sourceName: "LOCAL MIX", displayName: "Local Mix Organic", confidence: 0.99, status: "attention", canAcceptProposal: false, reason: "The proposed customer name adds or changes source meaning and needs review." },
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
  families: {
    summary: {
      sourceSkus: 4,
      proposedProducts: 3,
      additionalVariants: 1,
      confidentFamilies: 2,
      attentionFamilies: 1,
    },
    examples: [
      {
        familyRef: "family-coke",
        displayName: "Coca-Cola Original",
        confidence: 0.99,
        status: "ready",
        canAcceptProposal: true,
        members: [
          { sourceProductIdentity: "1001", sourceName: "COCACOLA PET 250ML", variantLabel: "250 ml", packBaseQuantity: 250, canSeparate: true },
          { sourceProductIdentity: "1006", sourceName: "COCACOLA PET 750ML", variantLabel: "750 ml", packBaseQuantity: 750, canSeparate: true },
        ],
      },
    ],
    attention: [
      {
        familyRef: "family-local",
        displayName: "Local Mix",
        confidence: 0.55,
        status: "attention",
        canAcceptProposal: true,
        members: [
          { sourceProductIdentity: "1003", sourceName: "LOCAL MIX 1 PC", variantLabel: "1 pc", packBaseQuantity: 1, canSeparate: true },
          { sourceProductIdentity: "1007", sourceName: "LOCAL MIX 2 PC", variantLabel: "2 pc", packBaseQuantity: 2, canSeparate: true },
        ],
        reason: "This proposed Product family is not confident enough for bulk acceptance.",
      },
    ],
  },
  references: {
    summary: { matching: 0, conflicts: 0 },
    examples: [],
    conflicts: [],
  },
};

function openPreparedEvidence() {
  fireEvent.click(screen.getByRole("button", { name: /inspect prepared examples and evidence/i }));
}

describe("catalog enrichment review", () => {
  it("keeps safe category review representative rather than rendering the complete supermarket", () => {
    const manyCategories = Array.from({ length: 200 }, (_, index) => ({ sourceProductIdentity: `safe-${index}`, sourceName: `Safe product ${index}`, categoryId: "sweet-corner", confidence: 0.99, status: "ready" as const }));
    render(<CatalogEnrichmentPanel enabled state={{ proposal: { ...proposal, categories: { ...proposal.categories, individualMappings: manyCategories } } }} onReview={() => {}} onAcceptReady={() => {}} onReviewAttention={() => {}} />);
    openPreparedEvidence();
    expect(screen.getByText("Safe product 0")).toBeTruthy();
    expect(screen.queryByText("Safe product 199")).toBeNull();
    expect(screen.getByText(/showing 5 of 200 product category matches/i)).toBeTruthy();
  });
  it("shows durable product preparation progress and retries failed work", () => {
    const onReview = vi.fn();
    const { container } = render(<CatalogEnrichmentPanel
      enabled
      state={{
        progress: {
          stage: "preparing_products",
          totalProducts: 6_000,
          completedProducts: 5_800,
          failedProducts: 100,
          totalBatches: 60,
          completedBatches: 58,
          failedBatches: 1,
          retriedBatches: 0,
          remainingBatches: 2,
        },
        problem: { code: "catalog.enrichment_provider_invalid_response", title: "One preparation batch needs retry.", retryable: true },
      }}
      onReview={onReview}
      onAcceptReady={() => {}}
      onReviewAttention={() => {}}
    />);

    expect(screen.getByRole("heading", { name: /preparing your catalog/i })).toBeTruthy();
    expect(container.textContent).toContain("Preparing product details");
    expect(container.textContent).toContain("5,800 of 6,000 products prepared and saved");
    expect(container.textContent).toContain("58 of 60 preparation groups saved");
    expect(container.textContent).toContain("100 products need another try");
    expect(container.textContent).not.toMatch(/zapna will keep preparing your catalog/i);
    expect(container.textContent).not.toMatch(/\bgemini\b|\bbatches?\b/i);
    expect(container.textContent).not.toContain("One preparation batch needs retry.");
    fireEvent.click(screen.getByRole("button", { name: /try preparation again/i }));
    expect(onReview).toHaveBeenCalledTimes(1);
  });

  it("shows the persisted final-check stage after every preparation group is saved", () => {
    const { container } = render(<CatalogEnrichmentPanel
      enabled
      state={{
        busy: true,
        progress: {
          stage: "final_checks",
          totalProducts: 6_000,
          completedProducts: 6_000,
          failedProducts: 0,
          totalBatches: 60,
          completedBatches: 60,
          failedBatches: 0,
          retriedBatches: 0,
          remainingBatches: 0,
        },
      }}
      onReview={() => {}}
      onAcceptReady={() => {}}
      onReviewAttention={() => {}}
    />);

    expect(container.textContent).toContain("Final catalog checks");
    expect(container.textContent).toContain("60 of 60 preparation groups saved");
    expect(container.textContent).not.toMatch(/\bbatches?\b/i);
  });

  it("preserves specific non-preparation failures and does not offer a futile preparation retry", () => {
    const onReview = vi.fn();
    render(<CatalogEnrichmentPanel
      enabled
      state={{
        problem: {
          code: "auth.session_required",
          title: "The operator session is unavailable.",
          retryable: false,
        },
      }}
      onReview={onReview}
      onAcceptReady={() => {}}
      onReviewAttention={() => {}}
    />);

    expect(screen.getByRole("alert")).toHaveTextContent("The operator session is unavailable.");
    expect(screen.queryByText(/completed work is saved/i)).not.toBeInTheDocument();
    const action = screen.getByRole("button", { name: "Preparation unavailable" });
    expect(action).toBeDisabled();
    fireEvent.click(action);
    expect(onReview).not.toHaveBeenCalled();
  });

  it("shows product outcomes before decision details and continues only the Ready subset", () => {
    const onAcceptReady = vi.fn();
    const { container } = render(<CatalogEnrichmentPanel enabled state={{ proposal }} onReview={() => {}} onAcceptReady={onAcceptReady} onReviewAttention={() => {}} />);

    expect(screen.getByRole("heading", { name: /review products/i })).toBeTruthy();
    expect(screen.getByLabelText("Catalog product outcomes")).toHaveTextContent("2 products");
    expect(screen.getByLabelText("Catalog product outcomes")).toHaveTextContent("Needs attention");
    expect(screen.getByLabelText("Catalog product outcomes")).toHaveTextContent("Excluded");
    expect(screen.getByText("What customers will recognise")).toBeTruthy();
    expect(screen.getByText(/row 8 · broken row/i)).toBeTruthy();
    openPreparedEvidence();
    expect(screen.getByText("COCACOLA PET 750ML")).toBeTruthy();
    expect(screen.getAllByText("Coca-Cola 750 ml").length).toBeGreaterThan(0);
    expect(container.textContent).toContain("2 ready");
    expect(container.textContent).toContain("1 attention");
    expect(screen.getByText("COOLDRINK")).toBeTruthy();
    expect(screen.getByText("cold-drinks-juices")).toBeTruthy();
    expect(screen.getByText("Uncategorized")).toBeTruthy();
    expect(screen.getByText(/adds or changes source meaning/i)).toBeTruthy();
    expect(screen.getByText(/products that need attention stay in the exception queue/i)).toBeTruthy();
    expect(container.textContent).toContain("4 Source SKUs");
    expect(container.textContent).toContain("3 proposed Products");
    expect(container.textContent).toContain("1 additional Variant");
    expect(container.textContent).toContain("2 confident families");
    expect(container.textContent).toContain("1 family needing attention");
    expect(screen.getByText("Coca-Cola Original")).toBeTruthy();
    expect(screen.getByText(/250 ml · 750 ml/i)).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: /continue with 2 ready products/i }));
    expect(onAcceptReady).toHaveBeenCalledTimes(1);
  });

  it("puts product outcomes and genuine exceptions before the Ready continuation and secondary evidence", () => {
    render(<CatalogEnrichmentPanel enabled state={{ proposal }} onReview={() => {}} onAcceptReady={() => {}} onReviewAttention={() => {}} />);

    const outcome = screen.getByLabelText("Catalog product outcomes");
    const accept = screen.getByRole("button", { name: /continue with 2 ready products/i });
    const nameExceptions = screen.getByText("Name exceptions");
    const inspect = screen.getByRole("button", { name: /inspect prepared examples and evidence/i });

    expect(inspect).toHaveAttribute("aria-expanded", "false");
    expect(outcome.compareDocumentPosition(nameExceptions) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(nameExceptions.compareDocumentPosition(accept) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(accept.compareDocumentPosition(inspect) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(screen.getByText(/source: cocacola pet 750ml/i)).toBeTruthy();
  });

  it("surfaces conflicting Open Food Facts evidence instead of silently applying it", () => {
    const proposalWithReferenceConflict = {
      ...proposal,
      references: {
        summary: { matching: 0, conflicts: 1 },
        examples: [],
        conflicts: [{
          sourceProductIdentity: "1002",
          status: "conflict",
          gtin: "3017624010701",
          metadata: { name: "Nutella", brand: "Ferrero", quantity: "350 g" },
          provenance: {
            source: "Open Food Facts",
            sourceRecordId: "3017624010701",
            dataLicense: "ODbL-1.0",
            attribution: "Open Food Facts contributors",
          },
          reason: "The OFF product identity conflicts with the trusted store product evidence.",
        }],
      },
    } as CatalogEnrichmentProposal;

    render(
      <CatalogEnrichmentPanel
        enabled
        state={{ proposal: proposalWithReferenceConflict }}
        onReview={() => {}}
        onAcceptReady={() => {}}
        onReviewAttention={() => {}}
      />,
    );

    openPreparedEvidence();
    expect(screen.getByText(/open food facts conflicts/i)).toBeTruthy();
    expect(screen.getByText(/1002/)).toBeTruthy();
    expect(screen.getByText(/nutella/i)).toBeTruthy();
    expect(screen.getByText(/product identity conflicts with the trusted store product evidence/i)).toBeTruthy();
  });

  it("shows bounded matching Open Food Facts examples as external reference evidence", () => {
    const proposalWithMatchingReference = {
      ...proposal,
      references: {
        summary: { matching: 1, conflicts: 0 },
        examples: [{
          sourceProductIdentity: "1001",
          status: "matching",
          gtin: "8901234567890",
          metadata: { name: "Coca-Cola Original", brand: "Coca-Cola", quantity: "750 ml" },
          provenance: {
            source: "Open Food Facts",
            sourceRecordId: "8901234567890",
            dataLicense: "ODbL-1.0",
            attribution: "Open Food Facts contributors",
          },
        }],
        conflicts: [],
      },
    } as CatalogEnrichmentProposal;

    const { container } = render(
      <CatalogEnrichmentPanel
        enabled
        state={{ proposal: proposalWithMatchingReference }}
        onReview={() => {}}
        onAcceptReady={() => {}}
        onReviewAttention={() => {}}
      />,
    );

    openPreparedEvidence();
    expect(screen.getByText(/matching open food facts evidence/i)).toBeTruthy();
    expect(container.textContent).toContain("1 matching external reference");
    expect(screen.getByText(/1001/)).toBeTruthy();
    expect(screen.getByText(/8901234567890/)).toBeTruthy();
    expect(container.textContent).toContain("Coca-Cola Original");
  });

  it("shows canonical-locked family members as known GTIN catalog reuse", () => {
    const proposalWithVerifiedReuse: CatalogEnrichmentProposal = {
      ...proposal,
      families: {
        ...proposal.families,
        examples: [{
          ...proposal.families.examples[0]!,
          members: [
            { sourceProductIdentity: "1001", sourceName: "COCACOLA PET 750ML", variantLabel: "750 ml", packBaseQuantity: 750, canSeparate: false },
          ],
        }],
      },
    };

    const { container } = render(<CatalogEnrichmentPanel enabled state={{ proposal: proposalWithVerifiedReuse }} onReview={() => {}} onAcceptReady={() => {}} onReviewAttention={() => {}} />);

    openPreparedEvidence();
    expect(screen.getByText(/known gtin reuse/i)).toBeTruthy();
    expect(container.textContent).toContain("COCACOLA PET 750ML");
    expect(container.textContent).toContain("Confirmed Verified catalog Product");
  });

  it("keeps ambiguous family proposals in an exception queue with opaque family decisions", () => {
    const onReviewAttention = vi.fn();
    render(<CatalogEnrichmentPanel enabled state={{ proposal }} onReview={() => {}} onAcceptReady={() => {}} onReviewAttention={onReviewAttention} />);

    expect(screen.getByText(/family exceptions/i)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: /keep local mix separate/i }));
    expect(onReviewAttention).toHaveBeenCalledWith({
      kind: "family",
      familyRef: "family-local",
      decision: "keep_separate",
    });
  });

  it("lets the operator separate one ambiguous Source SKU without rewriting the whole proposed family", () => {
    const onReviewAttention = vi.fn();
    render(<CatalogEnrichmentPanel enabled state={{ proposal }} onReview={() => {}} onAcceptReady={() => {}} onReviewAttention={onReviewAttention} />);

    fireEvent.click(screen.getByRole("button", { name: /keep local mix 1 pc separate from local mix/i }));
    expect(onReviewAttention).toHaveBeenCalledWith({
      kind: "family_member",
      familyRef: "family-local",
      sourceProductIdentity: "1003",
      decision: "keep_separate",
    });
  });

  it("does not call a product Ready when its category still needs attention", () => {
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
      products: {
        ...proposal.products,
        summary: { ready: 0, attention: 4, excluded: proposal.products.summary.excluded },
        readyExamples: [],
      },
    };
    render(<CatalogEnrichmentPanel enabled state={{ proposal: namesReadyCategoriesUncertain }} onReview={() => {}} onAcceptReady={onAcceptReady} onReviewAttention={() => {}} />);

    const accept = screen.getByRole("button", { name: /continue with 0 ready products/i });
    expect(accept).toBeDisabled();
    fireEvent.click(accept);
    expect(onAcceptReady).not.toHaveBeenCalled();
  });

  it("explains that commerce truth is excluded before review", () => {
    const onReview = vi.fn();
    render(<CatalogEnrichmentPanel enabled state={{}} onReview={onReview} onAcceptReady={() => {}} onReviewAttention={() => {}} />);

    expect(screen.getByText(/item code, gtin, price, mrp, stock/i)).toBeTruthy();
    expect(screen.getByRole("heading", { name: /preparing your catalog/i })).toBeTruthy();
    expect(screen.queryByText(/gemini/i)).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: /prepare catalog/i }));
    expect(onReview).toHaveBeenCalledTimes(1);
  });

  it("lets the operator directly resolve uncertain names and source categories", () => {
    const onReviewAttention = vi.fn();
    render(
      <CatalogEnrichmentPanel
        enabled
        state={{ proposal }}
        onReview={() => {}}
        onAcceptReady={() => {}}
        onReviewAttention={onReviewAttention}
      />,
    );

    const useProposal = screen.getByRole("button", { name: /use proposed name for local mix/i });
    expect(useProposal).toBeDisabled();
    fireEvent.click(screen.getByRole("button", { name: /keep source name for local mix/i }));
    expect(onReviewAttention).toHaveBeenCalledWith({
      kind: "name",
      sourceProductIdentity: "1003",
      decision: "keep_source",
    });

    fireEvent.click(screen.getByRole("combobox", { name: /category for local mix/i }));
    fireEvent.pointerDown(screen.getByRole("option", { name: "Chips and Namkeens" }));
    fireEvent.click(screen.getByRole("option", { name: "Chips and Namkeens" }));
    fireEvent.click(screen.getByRole("button", { name: /apply category for local mix/i }));
    expect(onReviewAttention).toHaveBeenCalledWith({
      kind: "source_category",
      sourceCategory: "LOCAL MIX",
      categoryId: "chips-namkeens",
    });
  });

  it("lets the operator resolve an uncertain per-product category from the fixed taxonomy", () => {
    const onReviewAttention = vi.fn();
    const individualAttention: CatalogEnrichmentProposal = {
      ...proposal,
      categories: {
        summary: { ready: 2, attention: 1 },
        sourceCategoryMappings: proposal.categories.sourceCategoryMappings.filter((item) => item.status === "ready"),
        individualMappings: [{
          sourceProductIdentity: "1005",
          sourceName: "MYSTERY SNACK 100GM",
          categoryId: null,
          confidence: 0.45,
          status: "attention",
          reason: "No existing Phase 1 taxonomy category was safe to choose for this product.",
        }],
        attention: [{
          sourceProductIdentity: "1005",
          sourceName: "MYSTERY SNACK 100GM",
          categoryId: null,
          confidence: 0.45,
          status: "attention",
          reason: "No existing Phase 1 taxonomy category was safe to choose for this product.",
        }],
      },
    };
    render(<CatalogEnrichmentPanel enabled state={{ proposal: individualAttention }} onReview={() => {}} onAcceptReady={() => {}} onReviewAttention={onReviewAttention} />);

    fireEvent.click(screen.getByRole("combobox", { name: /category for mystery snack 100gm/i }));
    fireEvent.pointerDown(screen.getByRole("option", { name: "Chips and Namkeens" }));
    fireEvent.click(screen.getByRole("option", { name: "Chips and Namkeens" }));
    fireEvent.click(screen.getByRole("button", { name: /apply category for mystery snack 100gm/i }));
    expect(onReviewAttention).toHaveBeenCalledWith({
      kind: "category",
      sourceProductIdentity: "1005",
      categoryId: "chips-namkeens",
    });
  });
});
