import { tokens } from '../../theme/tokens';

/**
 * Calculates the tile width and shared column gap for the category grid.
 * Math.floor is deliberate: it keeps every tile fully inside the available
 * width; the shared gap absorbs the fractional remainder.
 */
export function categoryGridLayout(width: number, columns: number) {
  const safeColumns = Math.max(1, Math.floor(columns));
  const tileWidth = Math.floor(
    (width - tokens.space.feedEdge * 2 - tokens.space.gridColumnGap * (safeColumns - 1)) /
      safeColumns
  );
  const columnGap =
    safeColumns > 1
      ? (width - tokens.space.feedEdge * 2 - tileWidth * safeColumns) / (safeColumns - 1)
      : 0;

  return { tileWidth, columnGap };
}
