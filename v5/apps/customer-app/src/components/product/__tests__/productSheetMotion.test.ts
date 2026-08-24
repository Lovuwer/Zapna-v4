import { expect, test } from 'bun:test';
import {
  clampIndex, isVariantInteractive, pdpLayerOpacity, variantLayerOpacity,
} from '../productSheetMotion';

// These are the pure cross-fade/interactivity worklets the product sheet drives its
// variant→PDP morph from. Extracting them lets us verify the surface logic off-device
// (the sheet itself needs a renderer + gorhom, which we don't exercise here).

test('clampIndex ignores the −1→0 entry sweep and caps at 1', () => {
  expect(clampIndex(-1)).toBe(0);
  expect(clampIndex(-0.4)).toBe(0);
  expect(clampIndex(0)).toBe(0);
  expect(clampIndex(0.5)).toBe(0.5);
  expect(clampIndex(1)).toBe(1);
  expect(clampIndex(1.3)).toBe(1);
});

test('variant entry: overlay solid at the variant layer, faded out at the PDP', () => {
  // variantActive = 1 (chip entry).
  expect(variantLayerOpacity(0, 1)).toBe(1); // variant layer → fully visible
  expect(variantLayerOpacity(0.5, 1)).toBe(0.5); // mid-morph → half
  expect(variantLayerOpacity(1, 1)).toBe(0); // PDP settled → gone
  expect(variantLayerOpacity(-1, 1)).toBe(1); // entry sweep clamps → still solid
});

test('variant entry: PDP layer fades in as the overlay fades out', () => {
  expect(pdpLayerOpacity(0, 1)).toBe(0);
  expect(pdpLayerOpacity(0.5, 1)).toBe(0.5);
  expect(pdpLayerOpacity(1, 1)).toBe(1);
});

test('direct PDP open (variantActive 0): overlay never shows, PDP solid throughout', () => {
  expect(variantLayerOpacity(0, 0)).toBe(0);
  expect(variantLayerOpacity(1, 0)).toBe(0);
  // PDP stays solid across the whole −1→0→1 entry sweep (no flash of the variant layer).
  expect(pdpLayerOpacity(-1, 0)).toBe(1);
  expect(pdpLayerOpacity(0, 0)).toBe(1);
  expect(pdpLayerOpacity(1, 0)).toBe(1);
});

test('isVariantInteractive: only a variant entry sitting below the morph midpoint', () => {
  // Variant entry (variantActive 1).
  expect(isVariantInteractive(0, 1)).toBe(true);
  expect(isVariantInteractive(0.49, 1)).toBe(true);
  expect(isVariantInteractive(0.5, 1)).toBe(false); // past midpoint → PDP owns it
  expect(isVariantInteractive(1, 1)).toBe(false);
  // Direct PDP open (variantActive 0) → overlay is never interactive.
  expect(isVariantInteractive(0, 0)).toBe(false);
  expect(isVariantInteractive(-1, 0)).toBe(false);
});
