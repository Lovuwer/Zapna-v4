import type { Product } from '../../api/types';

export interface PdpSectionFlags {
  hasRating: boolean;
  hasTagline: boolean;
  hasHighlights: boolean;
  hasKeyFeatures: boolean;
  hasReturns: boolean;
  hasSeller: boolean;
  /** Whether the "View product details" block has structured content to reveal. */
  hasAnyDetails: boolean;
}

const filled = (s?: string): boolean => !!s && s.trim().length > 0;

/** Which PDP sections have real per-SKU data (drives graceful fallback). */
export function pdpSections(product: Product): PdpSectionFlags {
  const hasHighlights = !!product.highlights?.length;
  const hasKeyFeatures = !!product.keyFeatures?.length;
  return {
    hasRating: !!product.rating && product.rating.count > 0,
    hasTagline: filled(product.tagline),
    hasHighlights,
    hasKeyFeatures,
    hasReturns: filled(product.returnsPolicy),
    hasSeller: filled(product.seller?.name),
    hasAnyDetails: hasHighlights || hasKeyFeatures,
  };
}
