export interface ImageInfoCollectionMetrics {
  columns: number;
  itemWidth: number;
}

/**
 * Derives one wrapping collection from the server's GridWidget column count.
 *
 * The collection is deliberately a plain flex row: it lives inside the screen's outer FlashList,
 * so mounting another same-axis virtualized list here would break measurement and recycling.
 */
export function imageInfoCollectionMetrics(
  viewportWidth: number,
  requestedColumns: number | undefined,
  paddingLeft: number,
  paddingRight: number,
  columnGap: number
): ImageInfoCollectionMetrics {
  const columns =
    typeof requestedColumns === 'number' && Number.isFinite(requestedColumns)
      ? Math.max(1, Math.floor(requestedColumns))
      : 1;
  const innerWidth = Math.max(0, viewportWidth - paddingLeft - paddingRight);
  const gaps = Math.max(0, columns - 1) * Math.max(0, columnGap);

  return {
    columns,
    itemWidth: Math.max(0, (innerWidth - gaps) / columns),
  };
}
