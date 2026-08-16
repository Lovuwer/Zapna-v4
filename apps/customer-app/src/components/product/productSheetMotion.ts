/**
 * Pure motion math for the product sheet's variant→PDP cross-fade, extracted so it
 * can be unit-tested off-device and shared by the sheet's worklets. Each function is
 * a Reanimated worklet (callable from `useAnimatedStyle`/`useAnimatedReaction`) and,
 * being pure, is also directly callable on the JS thread in tests.
 *
 * `index` is the sheet's live `animatedIndex` (−1 = closed, 0 = variant layer,
 * 1 = full PDP). `variantActive` is the entry-intent gate (1 for a variant-chip
 * entry, 0 for a direct PDP open) so a direct open never flashes the variant layer
 * as the index sweeps −1 → 0 → 1 on the way up.
 */

/** Ignore the −1→0 entry sweep; only the 0→1 morph drives the cross-fade. */
export function clampIndex(index: number): number {
  'worklet';
  return Math.min(Math.max(index, 0), 1);
}

/** Variant overlay (and its ✕ FAB): solid at the variant layer, fades out on morph. */
export function variantLayerOpacity(index: number, variantActive: number): number {
  'worklet';
  return variantActive * (1 - clampIndex(index));
}

/** PDP base layer: solid for a direct open; fades in during the morph for a variant entry. */
export function pdpLayerOpacity(index: number, variantActive: number): number {
  'worklet';
  return variantActive > 0.5 ? clampIndex(index) : 1;
}

/**
 * Whether the variant overlay currently owns interaction. The overlay stays mounted
 * across the whole lifecycle (per the bottom-sheet always-mount rule); this gates its
 * `pointerEvents`/accessibility and, inverted, the PDP layer's. True only for a variant
 * entry (`variantActive`) while the sheet sits below the morph midpoint.
 */
export function isVariantInteractive(index: number, variantActive: number): boolean {
  'worklet';
  return variantActive > 0.5 && index < 0.5;
}
