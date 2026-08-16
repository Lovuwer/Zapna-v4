/**
 * Single source of truth for the demo delivery address.
 * Consumed by HomeHeader and the cart header so the two never drift.
 */
export const DEMO_ADDRESS = {
  label: 'Home',
  line: 'Flat 4B, Marian Residency, Chungam Junction Road',
} as const;
