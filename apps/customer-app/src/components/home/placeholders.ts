/** Rotating search-bar placeholder strings and the pure cycle helper (no RN imports
 * so it stays unit-testable under bun). */
export const PLACEHOLDERS = [
  "Search for 'Shower Gel'",
  "Search for 'Cold Pressed...'",
  "Search for 'Healthy Snacks'",
  "Search for 'Fruits'",
  "Search for 'Atta, Tshirts...'",
  "Search for 'Triply Kadai'",
  "Search for 'Organic Milk'",
  "Search for 'Safe Toys'",
];

export const SEARCH_PLACEHOLDER_CADENCE_MS = 2000;

/** Next placeholder index, wrapping at the end. */
export function nextPlaceholderIndex(i: number, len: number): number {
  return (i + 1) % len;
}
