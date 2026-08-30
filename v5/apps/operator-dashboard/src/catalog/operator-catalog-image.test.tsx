import React from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import {
  OperatorCatalogImageView,
} from "./operator-catalog-image-route";
import type {
  ProductImageryProduct,
  ProductImageryProposal,
} from "./product-imagery-client";

const product: ProductImageryProduct = {
  productId: "product:store-bread",
  listingId: "listing:store-bread",
  sourceProductIdentity: "BAKERY-42",
  displayName: "Store-made Bread",
  brand: "In-house Bakery",
  variantLabel: "400 g",
  image: { source: "placeholder", ref: null, provenance: null },
};

const proposal: ProductImageryProposal = {
  proposalId: "proposal-1",
  state: "ready_for_review",
  productId: product.productId,
  listingId: product.listingId!,
  displayName: product.displayName,
  original: {
    ref: "private://operator-images/original/store-bread.jpg",
    sha256: `sha256:${"a".repeat(64)}`,
    filename: "bread.jpg",
    contentType: "image/jpeg",
  },
  processed: {
    ref: `/media/product-images/${"b".repeat(64)}.webp`,
    sha256: `sha256:${"b".repeat(64)}`,
    contentType: "image/webp",
    previewDataUrl: "data:image/webp;base64,UklGRgQAAABXRUJQ",
  },
  policy: {
    version: "v5-002-image-cleanup-v1",
    allowedEdits: ["crop_or_straighten", "remove_shelf_clutter"],
    prohibitedEdits: ["change_printed_text", "redesign_packaging"],
  },
};

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("operator catalogue image workflow", () => {
  it("identifies the exact imported product and keeps missing imagery on the safe placeholder", () => {
    render(<OperatorCatalogImageView
      client={clientStub()}
      initialProducts={[product]}
      scope={{ storeId: "store-1", outletId: "outlet-1" }}
    />);

    expect(screen.getByRole("heading", { name: "Store-made Bread" })).toBeTruthy();
    expect(screen.getAllByText("BAKERY-42").length).toBeGreaterThan(0);
    expect(screen.getByText("Safe placeholder")).toBeTruthy();
    expect(screen.getByLabelText("Store-made Bread has no accepted image")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Process photo for review" })).toBeTruthy();
  });

  it("stages the genuine photo for side-by-side review and Retake discards it without acceptance", async () => {
    const propose = vi.fn(async () => ({ ok: true as const, data: proposal }));
    const accept = vi.fn();
    vi.stubGlobal("URL", {
      ...URL,
      createObjectURL: vi.fn(() => "blob:operator-original"),
      revokeObjectURL: vi.fn(),
    });
    render(<OperatorCatalogImageView
      client={clientStub({ propose, accept })}
      initialProducts={[product]}
      scope={{ storeId: "store-1", outletId: "outlet-1" }}
    />);

    const file = new File([new Uint8Array([0xff, 0xd8, 0xff, 0xd9])], "bread.jpg", { type: "image/jpeg" });
    const input = screen.getByLabelText("Photo for Store-made Bread");
    fireEvent.change(input, { target: { files: [file] } });
    fireEvent.submit(input.closest("form")!);

    await waitFor(() => expect(screen.getByRole("heading", { name: "Store-made Bread", level: 2 })).toBeTruthy());
    expect(screen.getByAltText("Original Store-made Bread").getAttribute("src")).toBe("blob:operator-original");
    expect(screen.getByAltText("Processed Store-made Bread").getAttribute("src")).toBe(proposal.processed.previewDataUrl);
    expect(screen.getByRole("button", { name: "Retake" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Accept processed image" })).toBeTruthy();
    expect(propose).toHaveBeenCalledWith(expect.objectContaining({
      productId: product.productId,
      listingId: product.listingId,
      file,
    }));

    fireEvent.click(screen.getByRole("button", { name: "Retake" }));
    expect(screen.queryByRole("button", { name: "Accept processed image" })).toBeNull();
    expect(accept).not.toHaveBeenCalled();
    expect(screen.getByText(/Photo discarded/i)).toBeTruthy();
  });

  it("requires explicit acceptance before replacing the placeholder with the processed customer image", async () => {
    const propose = vi.fn(async () => ({ ok: true as const, data: proposal }));
    const accept = vi.fn(async () => ({
      ok: true as const,
      data: {
        state: "accepted" as const,
        productId: product.productId,
        listingId: product.listingId!,
        image: {
          source: "operator_photo" as const,
          ref: proposal.processed.ref,
          provenance: { original: proposal.original, processed: proposal.processed },
        },
      },
    }));
    vi.stubGlobal("URL", {
      ...URL,
      createObjectURL: vi.fn(() => "blob:operator-original"),
      revokeObjectURL: vi.fn(),
    });
    render(<OperatorCatalogImageView
      client={clientStub({ propose, accept })}
      initialProducts={[product]}
      scope={{ storeId: "store-1", outletId: "outlet-1" }}
    />);

    const file = new File([new Uint8Array([0xff, 0xd8, 0xff, 0xd9])], "bread.jpg", { type: "image/jpeg" });
    const input = screen.getByLabelText("Photo for Store-made Bread");
    fireEvent.change(input, { target: { files: [file] } });
    fireEvent.submit(input.closest("form")!);
    await screen.findByRole("button", { name: "Accept processed image" });

    expect(screen.getByText("Safe placeholder")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Accept processed image" }));

    await waitFor(() => expect(screen.getByText("Accepted operator photo")).toBeTruthy());
    expect(accept).toHaveBeenCalledWith(expect.objectContaining({
      proposalId: proposal.proposalId,
    }));
    expect(screen.getByRole("img", { name: "Store-made Bread" }).getAttribute("src")).toBe(proposal.processed.ref);
    expect(screen.getByText(/Customers can now see the genuine product image/i)).toBeTruthy();
  });

  it("does not offer an operator-photo override when a Verified or validated OFF image is already present", () => {
    render(<OperatorCatalogImageView
      client={clientStub()}
      initialProducts={[{
        ...product,
        image: {
          source: "canonical_or_off",
          ref: "https://images.openfoodfacts.org/product.webp",
          provenance: null,
        },
      }]}
      scope={{ storeId: "store-1", outletId: "outlet-1" }}
    />);

    expect(screen.queryByRole("button", { name: "Process photo for review" })).toBeNull();
    expect(screen.getByText(/higher-precedence Verified or validated OFF image/i)).toBeTruthy();
  });
});

function clientStub(overrides: Record<string, unknown> = {}) {
  return {
    list: async () => ({ ok: true as const, data: { products: [product] } }),
    propose: async () => ({ ok: false as const, problem: { code: "unused", title: "unused", retryable: false } }),
    accept: async () => ({ ok: false as const, problem: { code: "unused", title: "unused", retryable: false } }),
    ...overrides,
  } as ReturnType<typeof import("./product-imagery-client").createProductImageryClient>;
}
