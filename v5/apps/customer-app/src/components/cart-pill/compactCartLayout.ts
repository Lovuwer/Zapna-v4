export const COMPACT_CART_CONTENT = {
  paddingLeft: 12,
  paddingRight: 10,
  textBlockHeight: 28,
  textOpticalOffsetY: 0,
  titleFontSize: 13,
  titleLineHeight: 16,
  titleLetterSpacing: -0.18,
  itemFontSize: 10,
  itemLineHeight: 12,
  itemOpacity: 0.75,
  thumbnailRailWidth: 64,
  thumbnailFrameSize: 28.5,
  thumbnailImageSize: 26.5,
  thumbnailOverlap: 10.75,
  thumbnailFrameRadius: 6,
  thumbnailImageRadius: 5,
  thumbnailBorderWidth: 1,
  thumbnailChevronGap: 4,
  chevronSize: 12,
  chevronOpacity: 0.92,
} as const;

export const compactCartTextBlockHeight = (fontScale: number): number =>
  COMPACT_CART_CONTENT.textBlockHeight * Math.max(fontScale, 1);
