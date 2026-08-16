import React from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen } from "@testing-library/react";
import type { components } from "@zapna/api-client-ts";
import type { OperatorDashboardApiClient } from "../api-client";
import {
  attachProductImage,
  OperatorCatalogImageView
} from "./operator-catalog-image-route";

const listing: components["schemas"]["OperatorCatalogListing"] = {
  listing_id: "44444444-4444-4444-8444-444444444444",
  product_id: "55555555-5555-4555-8555-555555555555",
  category_id: "66666666-6666-4666-8666-666666666666",
  category_name: "Staples",
  display_name: "Pilot rice",
  pack_size: "1",
  unit_of_measure: "kg",
  local_sku: "PILOT-1",
  available_stock: "4.000",
  stock_state: "in_stock",
  primary_image_state: "pending",
  status: "published",
  is_orderable: false,
  version: 42,
  source_import_run_id: "77777777-7777-4777-8777-777777777777"
};

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("operator catalogue image boundary", () => {
  it("transfers, waits for safety processing, and attaches the server-issued upload", async () => {
    const calls: Array<{ name: string; input: unknown }> = [];
    let metadataReads = 0;
    const api = {
      createUpload: async (input: unknown) => {
        calls.push({ name: "create", input });
        return {
          ok: true as const,
          status: 201,
          data: {
            upload_id: "88888888-8888-4888-8888-888888888888",
            transfer: {
              url: "https://storage.example.test/upload",
              expires_at: new Date(Date.now() + 30_000).toISOString(),
              fields: { policy: "signed-policy" }
            }
          }
        };
      },
      finalizeUpload: async (input: unknown) => {
        calls.push({ name: "finalize", input });
        return { ok: true as const, status: 200, data: uploadMetadata("scan_queued", "queued", "not_started") };
      },
      readUploadMetadata: async (input: unknown) => {
        calls.push({ name: "metadata", input });
        metadataReads += 1;
        return metadataReads === 1
          ? { ok: true as const, status: 200, data: uploadMetadata("processing", "clean", "in_progress") }
          : { ok: true as const, status: 200, data: uploadMetadata("ready", "clean", "complete") };
      },
      attachCatalogPrimaryImage: async (input: unknown) => {
        calls.push({ name: "attach", input });
        return {
          ok: true as const,
          status: 200,
          data: {
            listing: {
              listing_id: listing.listing_id,
              product_id: listing.product_id,
              image_upload_id: "88888888-8888-4888-8888-888888888888",
              primary_image_ref: "images/products/safe.webp",
              primary_image_state: "ready" as const,
              status: "published" as const,
              is_orderable: true,
              version: 43,
              source_import_run_id: listing.source_import_run_id
            },
            audit_event_ref: `sha256:${"a".repeat(64)}`
          }
        };
      }
    } as unknown as OperatorDashboardApiClient;
    const transfers: Request[] = [];
    vi.stubGlobal("fetch", async (request: RequestInfo | URL, init?: RequestInit) => {
      transfers.push(new Request(request, init));
      return new Response(null, { status: 204 });
    });
    const file = new File(["real-image-bytes"], "rice.jpg", { type: "image/jpeg" });
    Object.defineProperty(file, "arrayBuffer", {
      value: async () => new TextEncoder().encode("real-image-bytes").buffer
    });

    const result = await attachProductImage({
      api,
      file,
      listing,
      scope: { storeId: "store-1", outletId: "outlet-1" },
      storageOrigins: new Set(["https://storage.example.test"]),
      production: true,
      wait: async () => undefined
    });

    expect(result.ok).toBe(true);
    if (result.ok) expect(result.listing.is_orderable).toBe(true);
    expect(calls.map((call) => call.name)).toEqual(["create", "finalize", "metadata", "metadata", "attach"]);
    expect(calls[0]?.input).toMatchObject({ kind: "product_image", filename: "rice.jpg" });
    expect(calls[4]?.input).toMatchObject({
      listingId: listing.listing_id,
      imageUploadId: "88888888-8888-4888-8888-888888888888",
      expectedListingVersion: 42
    });
    expect(transfers).toHaveLength(1);
    expect(transfers[0]?.credentials).toBe("omit");
  });

  it("renders imported image-pending products without pretending they are visible", () => {
    render(<OperatorCatalogImageView
      api={{} as OperatorDashboardApiClient}
      initialListings={[listing]}
      scope={{ storeId: "store-1", outletId: "outlet-1" }}
      storageOrigins={new Set(["https://storage.example.test"])}
      production
    />);

    expect(screen.getByRole("heading", { name: "Pilot rice" })).toBeTruthy();
    expect(screen.getByText("Hidden until ready")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Upload and approve image" })).toBeTruthy();
  });

  it("does not offer image attachment for terminal listing states", () => {
    render(<OperatorCatalogImageView
      api={{} as OperatorDashboardApiClient}
      initialListings={[{ ...listing, status: "archived" }]}
      scope={{ storeId: "store-1", outletId: "outlet-1" }}
      storageOrigins={new Set(["https://storage.example.test"])}
      production
    />);

    expect(screen.queryByRole("button", { name: /image/i })).toBeNull();
    expect(screen.getByText("Restore this listing to published or hidden before attaching an image.")).toBeTruthy();
  });
});

function uploadMetadata(
  state: string,
  scanState: string,
  processingState: string
): components["schemas"]["SafeMetadata"] {
  return {
    upload_id: "88888888-8888-4888-8888-888888888888",
    kind: "product_image",
    original_filename: "rice.jpg",
    declared_content_type: "image/jpeg",
    final_size_bytes: 16,
    state,
    scan_state: scanState,
    processing_state: processingState,
    created_at: "2026-08-12T00:00:00Z",
    updated_at: "2026-08-12T00:00:00Z",
    uploaded_by_actor_id: "11111111-1111-4111-8111-111111111111",
    scope: {
      tenant_id: "22222222-2222-4222-8222-222222222222",
      store_id: "33333333-3333-4333-8333-333333333333",
      outlet_id: "44444444-4444-4444-8444-444444444444"
    }
  };
}
