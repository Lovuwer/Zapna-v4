/** Pure server-enum variant selection shared by the feed registry and its contract tests. */
export const FALLBACK_TILE_VARIANT = () => null;

export function resolveTileVariant<T>(
  viewType: string,
  variants: Record<string, T>,
  fallback: T
): T {
  return variants[viewType] ?? fallback;
}
