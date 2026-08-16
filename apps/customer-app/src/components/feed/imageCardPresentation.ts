export type ImageCardPresentation = 'banner' | 'compact-tile';

/**
 * ImageCardInfo is shared by full-width promotional creative and compact taxonomy cells.
 * The server-owned GridWidget geometry is the discriminator; content identities never are.
 */
export function resolveImageCardPresentation(
  collectionColumns: number | undefined
): ImageCardPresentation {
  return typeof collectionColumns === 'number' &&
    Number.isFinite(collectionColumns) &&
    collectionColumns > 1
    ? 'compact-tile'
    : 'banner';
}
