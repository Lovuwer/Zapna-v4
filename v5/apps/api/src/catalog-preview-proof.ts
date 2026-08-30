import { createHash } from "node:crypto";
import type { CanonicalVariantRecord } from "./catalog-state.js";

export function catalogPreviewBindingToken(input: Readonly<{
  importId: string;
  baselinePublicationKey: string | null;
  relevantGtins: readonly string[];
  canonicalVariants: ReadonlyMap<string, CanonicalVariantRecord>;
}>): string {
  const canonicalState = [...new Set(input.relevantGtins)].sort().map((gtin) => {
    const record = input.canonicalVariants.get(gtin);
    if (!record) return { gtin, record: null };
    return {
      gtin,
      record: {
        canonicalVariantId: record.canonicalVariantId,
        verificationState: record.verificationState,
        product: {
          id: record.product.id,
          name: record.product.name,
          images: [...record.product.images],
          categoryId: record.product.categoryId,
          subcategoryId: record.product.subcategoryId ?? null,
          brand: record.product.brand ?? null,
          isVeg: record.product.isVeg ?? null,
          tagline: record.product.tagline ?? null,
        },
        variant: {
          label: record.variant.label,
          unitLabel: record.variant.unitLabel,
          packBaseQuantity: record.variant.packBaseQuantity ?? null,
        },
      },
    };
  });
  return createHash("sha256").update(JSON.stringify({
    version: "v5-t12-preview-v2",
    importId: input.importId,
    baselinePublicationKey: input.baselinePublicationKey,
    canonicalState,
  })).digest("hex");
}
