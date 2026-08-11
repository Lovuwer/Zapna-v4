import type { DimensionValue, ItemStyleValue, PaddingValue } from '../../api/envelope';

/**
 * Decodes one `swiggy.gandalf.widgets.v2.Dimension` against the box it is measured in.
 *
 * `undefined` means "the server did not size this axis" — the caller keeps intrinsic layout. That
 * is deliberately also the answer for references this build has never seen on the wire
 * (`DEVICE_WIDTH`, `DEVICE_HEIGHT`, `HEIGHT`, `DEVICE_FULL_HEIGHT`): guessing which box they
 * measure against would be inventing wire semantics, and a wrong guess silently mis-sizes a card
 * instead of falling back to a layout that still reads.
 *
 * @param containerWidth width of the padded container the card sits in
 * @param selfWidth resolved width of the card itself — `RELATIVE_DIMENSION_REFERENCE_WIDTH`
 *   measures height against the item's own width, which is how an aspect ratio arrives
 */
export function resolveDimension(
  dimension: DimensionValue | undefined,
  containerWidth: number,
  selfWidth: number
): number | undefined {
  const factor = dimension?.value_;
  if (typeof factor !== 'number' || !Number.isFinite(factor) || factor <= 0) return undefined;

  if (dimension?.type === 'TYPE_ABSOLUTE') return factor;
  if (dimension?.type !== 'TYPE_RELATIVE') return undefined;

  switch (dimension.reference) {
    case 'RELATIVE_DIMENSION_REFERENCE_CONTAINER_WIDTH':
      return containerWidth * factor;
    case 'RELATIVE_DIMENSION_REFERENCE_WIDTH':
      return selfWidth * factor;
    default:
      return undefined;
  }
}

/** Width first, then height against the resolved width, because `WIDTH` references it. */
export function resolveItemSize(
  style: ItemStyleValue | undefined,
  containerWidth: number
): { width: number; height: number | undefined } {
  const width = resolveDimension(style?.width, containerWidth, containerWidth) ?? containerWidth;
  return { width, height: resolveDimension(style?.height, containerWidth, width) };
}

/**
 * Is this wire box a control rather than a piece of creative?
 *
 * `ImageCardInfo` carries both on one `type_url`: Wishlist sends its hero at 1.352751 × width and
 * its "Browse the store" action at 0.142395 × width (`wishlist.md` §C.3), and a card sized like a
 * button must render as one instead of a gradient strip. The server's own geometry is the signal —
 * selecting on a screen, campaign or card id is what the one rule forbids (00-FORMAT.md §6).
 *
 * An unsized height is not a control: the caller keeps its intrinsic banner layout.
 *
 * @param controlHeight the token control height; the allowance above it absorbs the wire's own
 *   rounding without letting a half-height banner through
 */
export function isControlScale(
  height: number | undefined,
  controlHeight: number
): height is number {
  return height !== undefined && height <= controlHeight * 1.5;
}

/**
 * Server padding wins over the caller's token default per edge, so a widget that sizes only its
 * top inset keeps token side insets rather than collapsing to zero.
 */
export function resolvePadding(
  padding: PaddingValue | undefined,
  fallback: { horizontal: number; top: number; bottom: number }
) {
  const edge = (value: number | undefined, byDefault: number) =>
    typeof value === 'number' && Number.isFinite(value) && value >= 0 ? value : byDefault;

  return {
    paddingLeft: edge(padding?.left, fallback.horizontal),
    paddingRight: edge(padding?.right, fallback.horizontal),
    paddingTop: edge(padding?.top, fallback.top),
    paddingBottom: edge(padding?.bottom, fallback.bottom),
  };
}
